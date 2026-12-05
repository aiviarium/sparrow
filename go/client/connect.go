// Package client is what a program needs to reach a Sparrow hub as a
// client: signing in with OIDC or a static token, keeping the sign-in
// fresh, asking the hub's Web Profile for a ticket, dialing WebTransport
// with WebSocket as the fallback, and refreshing the session's
// authentication before the hub ends it.
package client

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport"
	"github.com/aiviarium/sparrow/go/transport/websocket"
	"github.com/aiviarium/sparrow/go/transport/webtransport"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// ErrAuth wraps a refusal of the client's credential by the hub.
var ErrAuth = errors.New("the hub refused the sign-in")

// Options configure Connect.
type Options struct {
	// Base is the hub's HTTP origin, such as "https://hub.example.com".
	Base string
	// Tokens supplies the bearer token for the Web Profile endpoints; nil
	// sends none (an anonymous hub).
	Tokens TokenSource
	HTTP   *http.Client
	// Client describes this program to the hub.
	Client web.ClientInfo
	// Session is the base session configuration. Connect sets Auth and
	// wraps OnAuthStatus.
	Session session.Config
	// TLSConfig is used for WebTransport when the hub names no
	// certificate hashes.
	TLSConfig *tls.Config
	// DialTimeout bounds each transport attempt; default 10 s.
	DialTimeout time.Duration
	// OnAuthError is called when keeping the session's sign-in fresh
	// failed; the hub ends the session when the sign-in runs out.
	OnAuthError func(error)
	Logger      *slog.Logger
}

// Conn is a client session with a hub whose sign-in is kept fresh.
type Conn struct {
	Session  *session.Session
	Endpoint string
	Response *web.ConnectResponse

	web    *web.Client
	tokens TokenSource
	stop   context.CancelFunc
}

// Close ends the session.
func (c *Conn) Close() {
	c.stop()
	c.Session.Close(status.GoingAway, "client closed")
}

// Web returns the client for the hub's Web Profile endpoints, which sends
// the current token.
func (c *Conn) Web() *web.Client { return c.web }

// Quarantined returns the facets the hub quarantined on this session and
// why, or nil if none.
func (c *Conn) Quarantined() map[string]string { return c.Session.Quarantined() }

// AuthHeader returns "Bearer <token>" for the source's current token, or "".
func AuthHeader(ctx context.Context, src TokenSource, force bool) (string, error) {
	if src == nil {
		return "", nil
	}
	tok, err := src.Token(ctx, force)
	if err != nil {
		return "", err
	}
	if tok == "" {
		return "", nil
	}
	return "Bearer " + tok, nil
}

// NewWeb returns a Web Profile client that sends the source's token,
// fetched once per call of authorize.
func NewWeb(base string, hc *http.Client, header func() string) *web.Client {
	return &web.Client{Base: strings.TrimRight(base, "/"), HTTP: hc, Authorize: func(r *http.Request) {
		if h := header(); h != "" {
			r.Header.Set("Authorization", h)
		}
	}}
}

type tokenHolder struct {
	mu sync.Mutex
	h  string
}

func (t *tokenHolder) get() string { t.mu.Lock(); defer t.mu.Unlock(); return t.h }

// refresh fetches the token into the holder.
func (t *tokenHolder) refresh(ctx context.Context, src TokenSource, force bool) error {
	h, err := AuthHeader(ctx, src, force)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrAuth, err)
	}
	t.mu.Lock()
	t.h = h
	t.mu.Unlock()
	return nil
}

// IsAuth reports whether err is a refused sign-in (HTTP 401 or 403, or an
// unauthenticated session).
func IsAuth(err error) bool {
	if errors.Is(err, ErrAuth) || errors.Is(err, ErrSignedOut) {
		return true
	}
	var he *web.HTTPError
	if errors.As(err, &he) && (he.Status == http.StatusUnauthorized || he.Status == http.StatusForbidden) {
		return true
	}
	return session.Code(err) == status.Unauthenticated
}

// Connect asks the hub for a ticket, dials it and opens a client session,
// then keeps the session's sign-in fresh until it ends. A refused token is
// renewed once (force) before Connect gives up with an error IsAuth
// recognises.
func Connect(ctx context.Context, o Options) (*Conn, error) {
	hold := &tokenHolder{}
	if err := hold.refresh(ctx, o.Tokens, false); err != nil {
		return nil, err
	}
	wc := NewWeb(o.Base, o.HTTP, hold.get)
	resp, err := wc.Connect(ctx, o.Client, nil)
	if IsAuth(err) && o.Tokens != nil {
		if err = hold.refresh(ctx, o.Tokens, true); err == nil {
			resp, err = wc.Connect(ctx, o.Client, nil)
		}
	}
	if err != nil {
		if IsAuth(err) {
			return nil, fmt.Errorf("%w: %v", ErrAuth, err)
		}
		return nil, err
	}
	conn, endpoint, err := DialEndpoints(ctx, resp, o.TLSConfig, o.DialTimeout)
	if err != nil {
		return nil, err
	}
	kctx, stop := context.WithCancel(context.Background())
	k := &keeper{log: o.Logger, statuses: make(chan time.Time, 4), onErr: o.OnAuthError}
	cfg := o.Session
	cfg.Auth = &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, resp.Ticket)}
	prev := cfg.OnAuthStatus
	cfg.OnAuthStatus = func(s *session.Session, m *wire.AuthStatus) {
		if m.ExpiresAt != nil && status.Code(m.Status) == status.OK {
			select {
			case k.statuses <- m.ExpiresAt.Time():
			default:
			}
		}
		if prev != nil {
			prev(s, m)
		}
	}
	sess, err := session.NewClient(ctx, conn, cfg)
	if err != nil {
		stop()
		_ = conn.Close(status.GoingAway, "client closed")
		return nil, err
	}
	c := &Conn{Session: sess, Endpoint: endpoint, Response: resp, web: wc, tokens: o.Tokens, stop: stop}
	exp, _ := time.Parse(time.RFC3339, resp.SessionExpiresAt)
	go k.run(kctx, sess, func(ctx context.Context, force bool) (string, error) {
		if err := hold.refresh(ctx, o.Tokens, force); err != nil {
			return "", err
		}
		rctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		return wc.Refresh(rctx, endpoint)
	}, exp)
	return c, nil
}

// DialEndpoints opens a transport to the endpoints of a connect answer:
// WebTransport first (pinned by the answer's certificate hashes when it
// has them), WebSocket as the fallback. It returns the endpoint it used.
func DialEndpoints(ctx context.Context, resp *web.ConnectResponse, tlsCfg *tls.Config, timeout time.Duration) (transport.Conn, string, error) {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	var firstErr error
	if u := resp.Endpoints.WebTransport; u != "" {
		var hashes [][]byte
		for _, s := range resp.ServerCertificateHashes {
			if h, err := web.DecodeHash(s); err == nil {
				hashes = append(hashes, h)
			}
		}
		dctx, cancel := context.WithTimeout(ctx, timeout)
		c, err := webtransport.Dial(dctx, u, &webtransport.DialOptions{CertHashes: hashes, TLSConfig: tlsCfg})
		cancel()
		if err == nil {
			return c, u, nil
		}
		firstErr = err
	}
	if u := resp.Endpoints.WebSocket; u != "" {
		dctx, cancel := context.WithTimeout(ctx, timeout)
		c, err := websocket.Dial(dctx, u, nil)
		cancel()
		if err == nil {
			return c, u, nil
		}
		if firstErr == nil {
			firstErr = err
		}
	}
	if firstErr == nil {
		firstErr = errors.New("the hub offers no endpoint")
	}
	return nil, "", firstErr
}

// renewBefore is how long before the hub ends a session the keeper sends a
// fresh ticket, or half the time left when that is shorter.
const renewBefore = 90 * time.Second

type keeper struct {
	log      *slog.Logger
	statuses chan time.Time
	onErr    func(error)
}

func (k *keeper) logger() *slog.Logger {
	if k.log != nil {
		return k.log
	}
	return slog.Default()
}

// run refreshes the session's authentication before exp, and again before
// each later expiry the hub reports in AuthStatus. If a refresh leaves the
// expiry where it was (the token was not renewed), it tries once more with
// a forced token renewal.
func (k *keeper) run(ctx context.Context, sess *session.Session, ticket func(context.Context, bool) (string, error), exp time.Time) {
	defer func() { _ = recover() }()
	for {
		var wake <-chan time.Time
		var t *time.Timer
		if !exp.IsZero() {
			left := time.Until(exp)
			d := left - renewBefore
			if left < 2*renewBefore {
				d = left / 2
			}
			if d < 0 {
				d = 0
			}
			t = time.NewTimer(d)
			wake = t.C
		}
		select {
		case <-ctx.Done():
			stopTimer(t)
			return
		case <-sess.Done():
			stopTimer(t)
			return
		case e := <-k.statuses:
			stopTimer(t)
			// A warning near the end renews now; any other report moves the
			// expiry.
			if !e.After(exp) && time.Until(e) > renewBefore {
				continue
			}
			exp = e
			if time.Until(exp) > renewBefore {
				continue
			}
		case <-wake:
		}
		next, err := k.refresh(ctx, sess, ticket, exp, false)
		if err == nil && !next.After(exp) {
			next, err = k.refresh(ctx, sess, ticket, exp, true)
		}
		if err != nil {
			k.logger().Info("sparrow: refreshing the session's sign-in failed", "err", err)
			if k.onErr != nil {
				k.onErr(err)
			}
			if IsAuth(err) {
				return
			}
			exp = time.Now().Add(2 * renewBefore) // try again in about 90 s
			continue
		}
		exp = next
	}
}

func stopTimer(t *time.Timer) {
	if t != nil {
		t.Stop()
	}
}

// refresh sends AuthRefresh with a new ticket and waits for the hub's
// answer, returning the expiry it reports.
func (k *keeper) refresh(ctx context.Context, sess *session.Session, ticket func(context.Context, bool) (string, error), exp time.Time, force bool) (time.Time, error) {
	tk, err := ticket(ctx, force)
	if err != nil {
		return time.Time{}, err
	}
	for len(k.statuses) > 0 {
		<-k.statuses
	}
	if err := sess.RefreshAuth(wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, tk)}); err != nil {
		return time.Time{}, err
	}
	t := time.NewTimer(15 * time.Second)
	defer t.Stop()
	select {
	case e := <-k.statuses:
		return e, nil
	case <-sess.Done():
		return time.Time{}, sess.Err()
	case <-ctx.Done():
		return time.Time{}, ctx.Err()
	case <-t.C:
		return exp, errors.New("the hub did not answer AuthRefresh")
	}
}
