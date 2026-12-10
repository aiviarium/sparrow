// Package bridgeclient makes a server of another protocol one facet of a hub
// (sparrow.bridges.configuration.client_bridge). A bridge is an in-process
// Sparrow server, over a pipe the hub dials like a mount's upstream, whose
// handler makes each call of the facet as one call of the server's protocol:
// HTTP, JSON-RPC, gRPC, gRPC-Web or Connect. The hub then lists, forwards,
// grants and keeps the bridge offline or online as it does a mount's facets.
package bridgeclient

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/value"
)

// Bridges opens the client bridges of a hub.
type Bridges struct {
	// Commands are the bridge commands of the hub's static configuration:
	// a program and its arguments, by name
	// (sparrow.bridges.configuration.bridge_commands).
	Commands map[string][]string
	// Grace is how long a stopped command has to end before it is killed;
	// default 10 s.
	Grace  time.Duration
	Logger *slog.Logger
}

// Command reports whether the static configuration has a bridge command of
// that name.
func (b *Bridges) Command(name string) bool {
	_, ok := b.Commands[name]
	return ok
}

// target is a bridge as its callers see it.
type target struct {
	f      *schema.Facet
	bf     *bridge.Facet
	br     *admin.Bridge
	secret string
	log    *slog.Logger
	hc     *http.Client
}

// A caller makes the calls of one protocol.
type caller interface {
	// call makes a method's call, whose input and items c holds; a stream's
	// items go back by c.Send.
	call(ctx context.Context, m *bridge.Method, c *session.ServerCall) (any, error)
	// ended is closed when the connection to the server ends, nil for a
	// protocol that keeps none.
	ended() <-chan struct{}
	close()
}

// Connect opens the bridge of a node: the hub's end of a session whose
// server is the bridge's facet, and what stops it. A bridge over a
// WebSocket or a command opens its connection first, so that it fails
// while the server can't be reached, and its session ends with it. A bridge
// of a request for each call never fails here
// (sparrow.bridges.configuration.per_request_bridges).
func (b *Bridges) Connect(ctx context.Context, br *admin.Bridge, secret []byte) (transport.Conn, func(), error) {
	f, err := schema.DecodeFacet(br.Facet)
	if err != nil {
		return nil, nil, err
	}
	f = f.Canonical()
	f.ID = schema.FirstFreeFacetID
	if err := f.Seal(); err != nil {
		return nil, nil, err
	}
	t := &target{f: f, bf: bridge.For(f), br: br, secret: string(secret), log: b.Logger}
	if t.log == nil {
		t.log = slog.New(slog.DiscardHandler)
	}
	var c caller
	switch br.Protocol {
	case admin.HTTP:
		c = newHTTP(t)
	case admin.JSONRPC:
		c, err = b.newRPC(ctx, t)
	case admin.GRPC, admin.GRPCWeb, admin.Connect:
		c = newGRPC(t)
	default:
		err = errors.New("unknown protocol")
	}
	if err != nil {
		return nil, nil, err
	}
	mux := session.NewMux()
	for _, m := range t.bf.Methods {
		mux.Handle(f.ID, m.Def.ID, session.HandlerFunc(func(ctx context.Context, sc *session.ServerCall) (any, error) {
			return c.call(ctx, m, sc)
		}))
	}
	sc := &schema.Schema{Format: schema.Format, Name: f.Name, Version: "1", Facets: []schema.Facet{*f}, Annotations: schema.Annotations{}}
	hubEnd, serverEnd := mem.Pipe(mem.Options{})
	sctx, cancel := context.WithCancel(context.Background())
	go func() {
		s, err := session.NewServer(sctx, serverEnd, session.Config{Schema: sc, Handler: mux, Logger: t.log})
		if err != nil {
			return
		}
		select {
		case <-s.Done():
		case <-c.ended():
			s.Close(status.Unavailable, "the connection to the server ended")
		}
	}()
	return hubEnd, func() { cancel(); c.close() }, nil
}

// present sets the credential of a request, whose headers h are: the secret
// as the whole value of the bridge's header, or as a bearer token
// (sparrow.bridges.configuration.bridge_forwarding).
func (t *target) present(h http.Header) {
	switch {
	case t.secret == "":
	case t.br.Header != "":
		h.Set(t.br.Header, t.secret)
	default:
		h.Set("Authorization", "Bearer "+t.secret)
	}
}

// httpClient is the client of the https and wss servers, which checks the
// server's pin where the bridge has one (sparrow.bridges.configuration.bridge_certificates).
func (t *target) httpClient(h2 bool) *http.Client {
	tr := &http.Transport{ForceAttemptHTTP2: h2, MaxIdleConnsPerHost: 8, IdleConnTimeout: time.Minute}
	if len(t.br.Pin) > 0 {
		tr.TLSClientConfig = client.PinnedTLS(t.br.Pin)
	}
	return &http.Client{Transport: tr}
}

// unreachable is the error of a request that could not be made or got no
// answer, or the caller's own where it ended the call
// (sparrow.bridges.configuration.per_request_bridges, bridge_cancel).
func unreachable(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return context.Cause(ctx)
	}
	return &session.Error{Code: status.Unavailable, Message: "cannot call the server: " + err.Error()}
}

// raise is an Error of the facet with the details a failure carried.
func raise(c *session.ServerCall, code status.Code, msg string, d *value.Dynamic) error {
	e := &session.Error{Code: code, Message: msg}
	if d != nil {
		if raw, err := c.Codec().Encode(schema.Named(schema.TypeDynamic), *d); err == nil {
			e.Details = raw
		}
	}
	return e
}

// unimplemented is the error of a method the protocol doesn't carry.
func unimplemented(what string) error {
	return &session.Error{Code: status.Unimplemented, Message: what}
}
