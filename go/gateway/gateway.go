// Package gateway lets programs that only speak HTTP call a hub's facets:
//
//	POST /sparrow/call/<facet>/<method>
//	Authorization: Bearer <token>        (optional when anonymous calls are on)
//	Content-Type: application/json
//
//	<input as JSON>
//
// The facet is its listed name (<peer>/<name> for imports) and the method
// "method" or "Service.method". The input and output use the JSON form of
// package value. A method with a stream input takes a JSON array or
// newline-delimited JSON; a stream output is answered as newline-delimited
// JSON (application/x-ndjson), one item per line, and an error that ends
// the stream is a last line {"error": {...}}. Errors are
// {"error": {"code": "not_found", "message": "..."}} with an HTTP status
// that matches the code.
//
// Each call runs over an in-process client session with the hub, signed in
// as the caller (a ticket for the bearer's login) or as
// hub.AnonymousPrincipal, so the hub's policy decides exactly as for any
// other client. Sessions are kept for reuse while they are used.
package gateway

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// Path is where the gateway is mounted.
const Path = "/sparrow/call/"

// Options configure a Gateway.
type Options struct {
	Hub *hub.Hub
	// Auth checks the bearer token; Tickets signs the in-process sessions
	// in as the caller. Without Auth only anonymous calls are possible.
	Auth    web.Authenticator
	Tickets *web.Tickets
	// Anonymous lets calls without a credential through as
	// hub.AnonymousPrincipal (the hub must accept anonymous sessions).
	Anonymous bool
	// AnonymousRate is how many anonymous calls one source may start per
	// minute (default 60); bursts of up to that many are allowed.
	AnonymousRate int
	// TrustForwarded takes the source of a call from X-Forwarded-For, for a
	// gateway behind a proxy.
	TrustForwarded bool
	// MaxBody bounds a request body (default 1 MiB); Timeout a call
	// (default 60 s).
	MaxBody int64
	Timeout time.Duration
	Logger  *slog.Logger
}

// Gateway serves Path.
type Gateway struct {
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

// New returns a gateway. Close ends its sessions.
func New(o Options) *Gateway {
	if o.AnonymousRate <= 0 {
		o.AnonymousRate = 60
	}
	if o.MaxBody <= 0 {
		o.MaxBody = 1 << 20
	}
	if o.Timeout <= 0 {
		o.Timeout = 60 * time.Second
	}
	if o.Logger == nil {
		o.Logger = slog.New(slog.DiscardHandler)
	}
	g := &Gateway{o: o, pool: map[string]*pooled{}, rates: map[string]*bucket{}, stop: make(chan struct{})}
	go g.sweep()
	return g
}

// Close ends the pooled sessions.
func (g *Gateway) Close() {
	g.mu.Lock()
	defer g.mu.Unlock()
	select {
	case <-g.stop:
		return
	default:
		close(g.stop)
	}
	for k, p := range g.pool {
		p.s.Close(status.GoingAway, "gateway closed")
		delete(g.pool, k)
	}
}

const idle = 2 * time.Minute

func (g *Gateway) sweep() {
	t := time.NewTicker(30 * time.Second)
	defer t.Stop()
	for {
		select {
		case <-g.stop:
			return
		case now := <-t.C:
			g.mu.Lock()
			for k, p := range g.pool {
				if now.Sub(p.lastUse) > idle {
					p.s.Close(status.GoingAway, "idle")
					delete(g.pool, k)
				}
			}
			for k, b := range g.rates {
				if now.Sub(b.at) > 10*time.Minute {
					delete(g.rates, k)
				}
			}
			g.mu.Unlock()
		}
	}
}

func (g *Gateway) source(r *http.Request) string {
	// A PROXY protocol header named the source; X-Forwarded-For is only
	// for a proxy that cannot (sparrow.reference_server).
	if g.o.TrustForwarded && !hub.ProxySource(r.Context()) {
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

func (g *Gateway) allow(src string, now time.Time) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	rate := float64(g.o.AnonymousRate)
	b := g.rates[src]
	if b == nil {
		b = &bucket{tokens: rate, at: now}
		g.rates[src] = b
	}
	b.tokens += now.Sub(b.at).Minutes() * rate
	if b.tokens > rate {
		b.tokens = rate
	}
	b.at = now
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func codeName(c status.Code) string {
	n := c.String()
	var b strings.Builder
	for i, r := range n {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				b.WriteByte('_')
			}
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

func httpStatus(c status.Code) int {
	switch c {
	case status.OK:
		return http.StatusOK
	case status.InvalidArgument, status.OutOfRange, status.SchemaMismatch:
		return http.StatusBadRequest
	case status.Unauthenticated:
		return http.StatusUnauthorized
	case status.PermissionDenied:
		return http.StatusForbidden
	case status.NotFound, status.Unimplemented:
		return http.StatusNotFound
	case status.AlreadyExists, status.Aborted, status.FailedPrecondition:
		return http.StatusConflict
	case status.ResourceExhausted:
		return http.StatusTooManyRequests
	case status.DeadlineExceeded:
		return http.StatusGatewayTimeout
	case status.Unavailable, status.NotReady, status.GoingAway:
		return http.StatusServiceUnavailable
	case status.MessageTooLarge:
		return http.StatusRequestEntityTooLarge
	case status.Cancelled:
		return 499
	}
	return http.StatusInternalServerError
}

func errBody(err error) (int, errorBody) {
	c := session.Code(err)
	if c == status.OK {
		c = status.Unknown
	}
	msg := err.Error()
	var se *session.Error
	if errors.As(err, &se) {
		msg = se.Message
	}
	return httpStatus(c), errorBody{Code: codeName(c), Message: msg}
}

func writeErr(w http.ResponseWriter, err error) {
	st, b := errBody(err)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(st)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": b})
}

func fail(w http.ResponseWriter, c status.Code, format string, a ...any) {
	writeErr(w, &session.Error{Code: c, Message: fmt.Sprintf(format, a...)})
}

// ServeHTTP implements http.Handler.
func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		fail(w, status.Unimplemented, "call a method with POST")
		return
	}
	rest := strings.TrimPrefix(r.URL.Path, Path)
	i := strings.LastIndex(rest, "/")
	if i <= 0 || i == len(rest)-1 {
		fail(w, status.InvalidArgument, "the path is %s<facet>/<method>", Path)
		return
	}
	facetName, method := rest[:i], rest[i+1:]

	var login *web.Login
	if g.o.Auth != nil && r.Header.Get("Authorization") != "" {
		l, err := g.o.Auth.Authenticate(r)
		if err != nil {
			fail(w, status.Unauthenticated, "%v", err)
			return
		}
		login = l
	}
	if login == nil {
		if !g.o.Anonymous || hub.SignInRequired(r.Context()) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			fail(w, status.Unauthenticated, "this hub needs a bearer token")
			return
		}
		if !g.allow(g.source(r), time.Now()) {
			w.Header().Set("Retry-After", "1")
			fail(w, status.ResourceExhausted, "too many anonymous calls from this source; slow down or sign in")
			return
		}
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, g.o.MaxBody))
	if err != nil {
		fail(w, status.MessageTooLarge, "the request body is over %d bytes", g.o.MaxBody)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), g.o.Timeout)
	defer cancel()
	s, err := g.session(ctx, login)
	if err != nil {
		writeErr(w, err)
		return
	}
	g.call(ctx, w, s, facetName, method, body, r.Header.Get("Content-Type"))
}

func poolKey(l *web.Login) string {
	if l == nil {
		return "\x00anon"
	}
	return l.Principal + "\x00" + strings.Join(l.Groups, ",") + "\x00" + l.Session
}

// session returns a pooled session for the caller, or opens one.
func (g *Gateway) session(ctx context.Context, l *web.Login) (*session.Session, error) {
	key := poolKey(l)
	now := time.Now()
	g.mu.Lock()
	if p := g.pool[key]; p != nil {
		select {
		case <-p.s.Done():
			delete(g.pool, key)
		default:
			p.lastUse = now
			g.mu.Unlock()
			return p.s, nil
		}
	}
	g.mu.Unlock()
	var auth *wire.Auth
	if l != nil {
		if g.o.Tickets == nil {
			return nil, &session.Error{Code: status.Internal, Message: "the gateway has no ticket key"}
		}
		tk, _, err := g.o.Tickets.Issue(l)
		if err != nil {
			return nil, &session.Error{Code: status.Unauthenticated, Message: err.Error()}
		}
		auth = &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, tk)}
	}
	cc, sc := mem.Pipe(mem.Options{})
	go g.o.Hub.ServeConn(context.Background(), sc)
	s, err := session.NewClient(ctx, cc, session.Config{Auth: auth, Logger: g.o.Logger})
	if err != nil {
		_ = cc.Close(status.GoingAway, "")
		return nil, err
	}
	g.mu.Lock()
	if old := g.pool[key]; old != nil {
		old.s.Close(status.GoingAway, "replaced")
	}
	g.pool[key] = &pooled{s: s, lastUse: now}
	g.mu.Unlock()
	return s, nil
}

func findFacet(sc *schema.Schema, name string) *schema.Facet {
	for i := range sc.Facets {
		if sc.Facets[i].Name == name {
			return &sc.Facets[i]
		}
	}
	return nil
}

func decodeJSON(b []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	if d.More() {
		return nil, errors.New("more than one JSON value")
	}
	return v, nil
}

// streamItems reads a JSON array or newline-delimited JSON.
func streamItems(b []byte) ([]any, error) {
	t := bytes.TrimSpace(b)
	if len(t) == 0 {
		return nil, nil
	}
	if t[0] == '[' {
		v, err := decodeJSON(t)
		if err != nil {
			return nil, err
		}
		return v.([]any), nil
	}
	var out []any
	sc := bufio.NewScanner(bytes.NewReader(t))
	sc.Buffer(make([]byte, 64<<10), len(t)+1)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		v, err := decodeJSON(line)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, sc.Err()
}

func (g *Gateway) call(ctx context.Context, w http.ResponseWriter, s *session.Session, facetName, method string, body []byte, ctype string) {
	st := s.PeerSchema()
	if st == nil {
		fail(w, status.Unavailable, "the hub sent no schema")
		return
	}
	f := findFacet(st.Schema(), facetName)
	if f == nil {
		fail(w, status.NotFound, "no facet %q (or you may not see it)", facetName)
		return
	}
	m, err := node.MethodByName(f, method)
	if err != nil {
		writeErr(w, err)
		return
	}
	if ct := strings.TrimSpace(strings.Split(ctype, ";")[0]); ct != "" && ct != "application/json" && ct != "application/x-ndjson" && ct != "text/plain" {
		fail(w, status.InvalidArgument, "send application/json, not %s", ct)
		return
	}
	if m.Input.Kind == schema.RefByteStream || m.Output.Kind == schema.RefByteStream || m.InputEnds() && !m.Input.IsStream() || m.OutputEnds() && !m.Output.IsStream() {
		fail(w, status.Unimplemented, "%s.%s carries bytes, which the gateway does not stream", facetName, method)
		return
	}
	var in any
	var items []any
	if m.Input.IsStream() {
		if items, err = streamItems(body); err != nil {
			fail(w, status.InvalidArgument, "the input stream: %v", err)
			return
		}
		for i, it := range items {
			if items[i], err = value.FromJSON(f, m.Input, it); err != nil {
				fail(w, status.InvalidArgument, "%v", err)
				return
			}
		}
	} else {
		var j any
		if len(bytes.TrimSpace(body)) > 0 {
			if j, err = decodeJSON(body); err != nil {
				fail(w, status.InvalidArgument, "the input is not JSON: %v", err)
				return
			}
		}
		if in, err = value.FromJSON(f, m.Input, j); err != nil {
			fail(w, status.InvalidArgument, "%v", err)
			return
		}
	}
	if m.IsNotification() {
		if err := s.Notify(ctx, f.ID, m.ID, in); err != nil {
			writeErr(w, err)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		return
	}
	cc, err := s.Call(ctx, f.ID, m.ID, in, nil)
	if err != nil {
		writeErr(w, err)
		return
	}
	if m.Input.IsStream() {
		for _, it := range items {
			if err := cc.Send(ctx, it); err != nil {
				writeErr(w, err)
				return
			}
		}
		if err := cc.CloseSend(nil); err != nil {
			writeErr(w, err)
			return
		}
	}
	if !m.Output.IsStream() {
		out, err := cc.Response(ctx)
		if err != nil {
			writeErr(w, err)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(value.ToJSON(f, m.Output, out))
		return
	}
	w.Header().Set("Content-Type", "application/x-ndjson")
	enc := json.NewEncoder(w)
	fl, _ := w.(http.Flusher)
	first := true
	for {
		v, err := cc.Recv(ctx)
		if errors.Is(err, io.EOF) {
			if first {
				w.WriteHeader(http.StatusOK)
			}
			return
		}
		if err != nil {
			if first {
				writeErr(w, err)
				return
			}
			_, b := errBody(err)
			_ = enc.Encode(map[string]any{"error": b})
			return
		}
		first = false
		_ = enc.Encode(value.ToJSON(f, m.Output, v))
		if fl != nil {
			fl.Flush()
		}
	}
}
