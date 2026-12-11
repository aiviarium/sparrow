// Package host runs the calls of the protocols a hub hosts as their callers
// (sparrow.bridges.http.calls): each call goes over an in-process client
// session with the hub, signed in as the login of the request's bearer
// credential or as hub.AnonymousPrincipal, so the hub's grants decide
// exactly as for any other client. Sessions are kept for reuse while they
// are used.
//
// What a hub hosts is its document's `host` (sparrow.bridges.configuration):
// Hosts asks it on every request, so a revision turns a protocol on or off
// without a restart.
package host

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/viewsiface"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// The limits of a hosted call (sparrow.bridges.http.calls.request_limits).
const (
	MaxBody = 1 << 20
	Timeout = 60 * time.Second
)

// Options configure a Host.
type Options struct {
	Hub *hub.Hub
	// Auth checks the bearer credential; Tickets signs the in-process
	// sessions in as the login it gives. Without Auth only anonymous calls
	// are possible.
	Auth    web.Authenticator
	Tickets *web.Tickets
	// Anonymous lets a call without a credential through as
	// hub.AnonymousPrincipal (the hub must accept anonymous sessions).
	Anonymous bool
	Logger    *slog.Logger
}

// Host admits hosted calls and holds their sessions.
type Host struct {
	o     Options
	mu    sync.Mutex
	pool  map[string]*pooled
	rates map[string]*bucket
	stop  chan struct{}
}

type pooled struct {
	s       *session.Session
	lastUse time.Time
}

type bucket struct {
	tokens float64
	at     time.Time
}

// New returns a Host. Close ends its sessions.
func New(o Options) *Host {
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	h := &Host{o: o, pool: map[string]*pooled{}, rates: map[string]*bucket{}, stop: make(chan struct{})}
	go h.sweep()
	return h
}

// Close ends the pooled sessions.
func (h *Host) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	select {
	case <-h.stop:
		return
	default:
		close(h.stop)
	}
	for k, p := range h.pool {
		p.s.Close(status.GoingAway, "host closed")
		delete(h.pool, k)
	}
}

// Hosts reports whether the hub's document lists a protocol
// (sparrow.bridges.configuration.hosting_off).
func (h *Host) Hosts(p admin.Protocol) bool { return h.o.Hub.Hosting().Hosts(p) }

// Anonymous reports whether calls without a credential are let through.
func (h *Host) Anonymous() bool { return h.o.Anonymous }

// ViewAssets is the view assets of a facet by name, as the hub's views
// facet reads them.
func (h *Host) ViewAssets(ctx context.Context, f *schema.Facet) (map[string]assets.Entry, error) {
	return h.o.Hub.ViewAssets(ctx, f)
}

// CodeAssets is the code assets of a facet, which renderers run
// (sparrow.views.code).
func (h *Host) CodeAssets(ctx context.Context, f *schema.Facet) ([]viewsiface.Code, error) {
	return h.o.Hub.CodeAssets(ctx, f)
}

const idle = 2 * time.Minute

func (h *Host) sweep() {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-h.stop:
			return
		case now := <-t.C:
			h.mu.Lock()
			for k, p := range h.pool {
				if now.Sub(p.lastUse) > idle {
					p.s.Close(status.GoingAway, "idle")
					delete(h.pool, k)
				}
			}
			for k, b := range h.rates {
				if now.Sub(b.at) > 10*time.Minute {
					delete(h.rates, k)
				}
			}
			h.mu.Unlock()
		}
	}
}

// Session admits a request and returns the session to call over: the
// caller's login by the bearer credential, or else the anonymous one
// (sparrow.bridges.http.calls.sign_in, anonymous_rate). A refusal is an
// *session.Error, with the header that goes with it set on w.
func (h *Host) Session(ctx context.Context, w http.ResponseWriter, r *http.Request) (*session.Session, error) {
	var login *web.Login
	if h.o.Auth != nil && r.Header.Get("Authorization") != "" {
		l, err := h.o.Auth.Authenticate(r)
		if err != nil {
			w.Header().Set("WWW-Authenticate", "Bearer")
			return nil, &session.Error{Code: status.Unauthenticated, Message: err.Error()}
		}
		login = l
	}
	if login == nil {
		if !h.o.Anonymous || hub.SignInRequired(r.Context()) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			return nil, &session.Error{Code: status.Unauthenticated, Message: "this hub needs a bearer token"}
		}
		if !h.allow(h.source(r), time.Now()) {
			w.Header().Set("Retry-After", "1")
			return nil, &session.Error{Code: status.ResourceExhausted,
				Message: "too many anonymous calls from this source; slow down or sign in"}
		}
	}
	return h.session(ctx, login)
}

// source is the address an anonymous call counts against: the first entry
// of X-Forwarded-For with host.trustForwarded, where no PROXY protocol
// header named the source (sparrow.reference_server).
func (h *Host) source(r *http.Request) string {
	if h.o.Hub.Hosting().Forwarded() && !hub.ProxySource(r.Context()) {
		if f := r.Header.Get("X-Forwarded-For"); f != "" {
			return strings.TrimSpace(strings.Split(f, ",")[0])
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// allow takes one of the anonymous calls a source may start a minute,
// bursts of up to that many included.
func (h *Host) allow(src string, now time.Time) bool {
	rate := float64(h.o.Hub.Hosting().Rate())
	h.mu.Lock()
	defer h.mu.Unlock()
	b := h.rates[src]
	if b == nil {
		b = &bucket{tokens: rate, at: now}
		h.rates[src] = b
	}
	b.tokens = min(rate, b.tokens+now.Sub(b.at).Minutes()*rate)
	b.at = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

func poolKey(l *web.Login) string {
	if l == nil {
		return "\x00anon"
	}
	return l.Principal + "\x00" + strings.Join(l.Groups, ",") + "\x00" + l.Session
}

// session returns a pooled session for the caller, or opens one.
func (h *Host) session(ctx context.Context, l *web.Login) (*session.Session, error) {
	key := poolKey(l)
	now := time.Now()
	h.mu.Lock()
	if p := h.pool[key]; p != nil {
		select {
		case <-p.s.Done():
			delete(h.pool, key)
		default:
			p.lastUse = now
			h.mu.Unlock()
			return p.s, nil
		}
	}
	h.mu.Unlock()
	var auth *wire.Auth
	if l != nil {
		if h.o.Tickets == nil {
			return nil, &session.Error{Code: status.Internal, Message: "the hub has no ticket key"}
		}
		tk, _, err := h.o.Tickets.Issue(l)
		if err != nil {
			return nil, &session.Error{Code: status.Unauthenticated, Message: err.Error()}
		}
		auth = &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, tk)}
	}
	cc, sc := mem.Pipe(mem.Options{})
	go h.o.Hub.ServeConn(context.Background(), sc)
	s, err := session.NewClient(ctx, cc, session.Config{Auth: auth, Logger: h.o.Logger})
	if err != nil {
		_ = cc.Close(status.GoingAway, "")
		return nil, err
	}
	h.mu.Lock()
	if old := h.pool[key]; old != nil {
		old.s.Close(status.GoingAway, "replaced")
	}
	h.pool[key] = &pooled{s: s, lastUse: now}
	h.mu.Unlock()
	return s, nil
}
