// Package client is what a program needs to reach a Sparrow hub as a
// client: signing in with OIDC or a static token, keeping the sign-in
// fresh, asking the hub's Web Profile for a ticket, dialing WebTransport
// with WebSocket as the fallback, and refreshing the session's
// authentication before the hub ends it.
package client

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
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
	// Pin, when set, is the SHA-256 of the hub's SubjectPublicKeyInfo. It
	// replaces the check of the certificate chain at the Web Profile
	// endpoints and at the session endpoint, WebTransport or WebSocket,
	// and the certificate hashes of the connect answer. HTTP and TLSConfig
	// are then built from it unless set.
	Pin []byte
	// DialTimeout bounds each transport attempt; default 10 s.
	DialTimeout time.Duration
	// OnAuthError is called when the hub or the provider refused the
	// session's sign-in for good, so keeping it fresh has ended; the hub
	// ends the session when the sign-in runs out. A failure that is
	// retried does not call it.
	OnAuthError func(error)
	// OnRefreshError is called for each refresh that failed for a
	// transient reason and will be retried after a backoff.
	OnRefreshError func(error)
	Logger         *slog.Logger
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

// refresh fetches the token into the holder. Only a refused sign-in is an auth error; a source that could not be
// reached (the network, a timeout, the provider failing) leaves the sign-in as it was, to be tried again.
func (t *tokenHolder) refresh(ctx context.Context, src TokenSource, force bool) error {
	rctx, cancel := context.WithTimeout(ctx, tokenTimeout)
	defer cancel()
	h, err := AuthHeader(rctx, src, force)
	if err != nil {
		if IsAuth(err) {
			return fmt.Errorf("%w: %v", ErrAuth, err)
		}
		return fmt.Errorf("fetching the token: %w", err)
	}
	t.mu.Lock()
	t.h = h
	t.mu.Unlock()
	return nil
}

// IsAuth reports whether err is a refused sign-in: HTTP 401 or 403 from the
// hub, an unauthenticated session, a signed-out token source, or a refusal
// by the provider that no retry changes (invalid_grant, 400 and 401 from its
// token endpoint). Everything else, such as a network error, a timeout, a 5xx
// or an unavailable hub, is transient: the caller keeps its sign-in and tries
// again, after Backoff.
func IsAuth(err error) bool {
	if errors.Is(err, ErrAuth) || errors.Is(err, ErrSignedOut) || refusedForGood(err) {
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
	var wsHTTP *http.Client
	if len(o.Pin) > 0 {
		tc := PinnedTLS(o.Pin)
		if o.TLSConfig == nil {
			o.TLSConfig = tc
		}
		if o.HTTP == nil {
			o.HTTP = &http.Client{Transport: &http.Transport{TLSClientConfig: tc}}
		}
		wsHTTP = &http.Client{Transport: &http.Transport{TLSClientConfig: tc, ForceAttemptHTTP2: false}}
	}
	hold := &tokenHolder{}
	if err := hold.refresh(ctx, o.Tokens, false); err != nil {
		return nil, err
	}
	wc := NewWeb(o.Base, o.HTTP, hold.get)
	connect := func() (*web.ConnectResponse, error) {
		rctx, cancel := context.WithTimeout(ctx, requestTimeout)
		defer cancel()
		return wc.Connect(rctx, o.Client, nil)
	}
	resp, err := connect()
	if IsAuth(err) && o.Tokens != nil {
		if err = hold.refresh(ctx, o.Tokens, true); err == nil {
			resp, err = connect()
		}
	}
	if err != nil {
		if IsAuth(err) {
			return nil, fmt.Errorf("%w: %v", ErrAuth, err)
		}
		return nil, err
	}
	dial := resp
	if len(o.Pin) > 0 {
		// The pin is the only check: hashes the answer names would replace it.
		c := *resp
		c.ServerCertificateHashes = nil
		dial = &c
	}
	conn, endpoint, err := dialEndpoints(ctx, dial, o.TLSConfig, wsHTTP, o.DialTimeout)
	if err != nil {
		return nil, err
	}
	kctx, stop := context.WithCancel(context.Background())
	k := &keeper{log: o.Logger, statuses: make(chan time.Time, 4), onErr: o.OnAuthError, onRetry: o.OnRefreshError}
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
		rctx, cancel := context.WithTimeout(ctx, requestTimeout)
		defer cancel()
		return wc.Refresh(rctx, endpoint)
	}, exp)
	return c, nil
}

// DialEndpoints opens a transport to the endpoints of a connect answer:
// WebTransport first (pinned by the answer's certificate hashes when it
// has them), WebSocket as the fallback. It returns the endpoint it used.
func DialEndpoints(ctx context.Context, resp *web.ConnectResponse, tlsCfg *tls.Config, timeout time.Duration) (transport.Conn, string, error) {
	return dialEndpoints(ctx, resp, tlsCfg, nil, timeout)
}

// PinFor returns the SHA-256 of a certificate's SubjectPublicKeyInfo, the
// value of Options.Pin.
func PinFor(cert *x509.Certificate) []byte {
	sum := sha256.Sum256(cert.RawSubjectPublicKeyInfo)
	return sum[:]
}

// PinnedTLS returns a TLS configuration that accepts a server whose
// SubjectPublicKeyInfo has the SHA-256 pin, whatever its certificate chain.
func PinnedTLS(pin []byte) *tls.Config {
	return &tls.Config{InsecureSkipVerify: true, VerifyConnection: func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return errors.New("client: the hub presented no certificate")
		}
		if subtle.ConstantTimeCompare(PinFor(cs.PeerCertificates[0]), pin) != 1 {
			return errors.New("client: the hub's public key does not match the configured pin")
		}
		return nil
	}}
}

func dialEndpoints(ctx context.Context, resp *web.ConnectResponse, tlsCfg *tls.Config, wsHTTP *http.Client, timeout time.Duration) (transport.Conn, string, error) {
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
		c, err := websocket.Dial(dctx, u, &websocket.DialOptions{HTTPClient: wsHTTP})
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

// tokenTimeout bounds one fetch from a token source, and requestTimeout one request to the hub's Web Profile
// endpoints, so that a half-open connection or a stuck source fails, to be retried, rather than wedging the caller.
var (
	tokenTimeout   = 30 * time.Second
	requestTimeout = 20 * time.Second
)

// Backoff is how long to wait before retry number attempt (0 for the first): 500 ms, doubling up to 30 s, the
// hub's redial schedule, with jitter so that many clients that lost the same network don't return together.
func Backoff(attempt int) time.Duration {
	d := backoffBase << min(max(attempt, 0), 6)
	d = min(d, backoffMax)
	return d/2 + rand.N(d/2+1)
}

// backoffBase and backoffMax are variables for the tests.
var (
	backoffBase = 500 * time.Millisecond
	backoffMax  = 30 * time.Second
)

// renewBefore is how long before the hub ends a session the keeper sends a
// fresh ticket, or half the time left when that is shorter.
const renewBefore = 90 * time.Second

type keeper struct {
	log      *slog.Logger
	statuses chan time.Time
	onErr    func(error)
	onRetry  func(error)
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
// a forced token renewal. A refresh that fails for a transient reason is
// tried again after Backoff, for as long as the session lives; one the hub
// or the provider refused for good ends the keeper, and the session ends
// with the sign-in.
func (k *keeper) run(ctx context.Context, sess *session.Session, ticket func(context.Context, bool) (string, error), exp time.Time) {
	defer func() { _ = recover() }()
	fails := 0
	var retryAt time.Time // when to try again after a transient failure; kept across status reports
	for {
		var wake <-chan time.Time
		var t *time.Timer
		if !retryAt.IsZero() {
			t = time.NewTimer(max(time.Until(retryAt), 0))
			wake = t.C
		} else if !exp.IsZero() {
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
			if time.Until(exp) > renewBefore || time.Now().Before(retryAt) {
				continue
			}
		case <-wake:
		}
		retryAt = time.Time{}
		next, err := k.refresh(ctx, sess, ticket, exp, false)
		if err == nil && !next.After(exp) {
			next, err = k.refresh(ctx, sess, ticket, exp, true)
		}
		if err != nil {
			k.logger().Info("sparrow: refreshing the session's sign-in failed", "err", err)
			if IsAuth(err) {
				if k.onErr != nil {
					k.onErr(err)
				}
				return
			}
			if k.onRetry != nil {
				k.onRetry(err)
			}
			retryAt = time.Now().Add(Backoff(fails))
			fails++
			continue
		}
		fails = 0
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
