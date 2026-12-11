// Package jsonrpchost serves a hub's facets over JSON-RPC 2.0
// (sparrow.bridges.jsonrpc):
//
//	/sparrow/jsonrpc           every facet the caller sees, its methods named <facet>/<method>
//	/sparrow/jsonrpc/<facet>   one facet, its methods named by their JSON-RPC names
//
// Each takes a request, a notification or a batch as the body of a POST, or
// over a WebSocket, and answers `rpc.discover` with an OpenRPC document.
// Serve speaks the same over a byte stream, for `sparrow rpc`. Params and
// results are the JSON form of package value, placed as package bridge says,
// and a call runs as its caller (package host), so the hub's grants decide.
package jsonrpchost

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// Path is where the bridge serves the hub-wide endpoint; a facet's is
// Path + "/" and its listed name.
const Path = "/sparrow/jsonrpc"

// maxParallel is how many messages of one connection run at a time.
const maxParallel = 16

// Handler is the JSON-RPC bridge of a hub, which answers while the hub's
// document hosts `jsonrpc` (sparrow.bridges.jsonrpc.host.jsonrpc_endpoints).
type Handler struct {
	host        *host.Host
	checkOrigin func(*http.Request) bool
}

// New returns the bridge over a Host. checkOrigin admits the origins of
// WebSocket upgrades, by the browser's rule where it is nil.
func New(h *host.Host, checkOrigin func(*http.Request) bool) *Handler {
	return &Handler{h, checkOrigin}
}

// Mount serves the bridge's paths on a mux.
func (b *Handler) Mount(mux *http.ServeMux) {
	mux.Handle(Path, b)
	mux.Handle(Path+"/", b)
}

// ServeHTTP implements http.Handler
// (sparrow.bridges.jsonrpc.host.jsonrpc_transports).
func (b *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !b.host.Hosts(admin.JSONRPC) {
		http.NotFound(w, r)
		return
	}
	socket := r.Method == http.MethodGet && strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
	if r.Method != http.MethodPost && !socket {
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "post a JSON-RPC message, or open a WebSocket", http.StatusMethodNotAllowed)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), host.Timeout)
	s, release, err := b.host.Session(ctx, w, r)
	cancel()
	if err != nil {
		refuse(w, err)
		return
	}
	defer release()
	st := s.PeerSchema()
	if st == nil {
		refuse(w, &session.Error{Code: status.Unavailable, Message: "the hub sent no schema"})
		return
	}
	e := &endpoint{s: s, timeout: host.Timeout, facet: strings.Trim(strings.TrimPrefix(r.URL.Path, Path), "/")}
	if e.facet != "" && facet(st.Schema(), e.facet) == nil {
		refuse(w, &session.Error{Code: status.NotFound, Message: "no such facet (or you may not see it)"})
		return
	}
	if socket {
		b.serveSocket(w, r, e)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, host.MaxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			err = &session.Error{Code: status.MessageTooLarge, Message: "the request body is over 1 MiB"}
		}
		refuse(w, err)
		return
	}
	out := e.message(r.Context(), body)
	if out == nil {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(out)
}

// serveSocket takes one message to a text frame, and answers each in one.
func (b *Handler) serveSocket(w http.ResponseWriter, r *http.Request, e *endpoint) {
	var o websocket.AcceptOptions
	if b.checkOrigin != nil {
		if !b.checkOrigin(r) {
			http.Error(w, "origin not allowed", http.StatusForbidden)
			return
		}
		o.InsecureSkipVerify = true // checked above
	}
	c, err := websocket.Accept(w, r, &o)
	if err != nil {
		return
	}
	defer c.CloseNow()
	c.SetReadLimit(host.MaxBody)
	ctx, cancel := context.WithCancel(r.Context())
	p := newPool()
	defer func() { cancel(); p.wg.Wait() }()
	for {
		_, msg, err := c.Read(ctx)
		if err != nil {
			return
		}
		p.do(func() {
			if out := e.message(ctx, msg); out != nil {
				_ = c.Write(ctx, websocket.MessageText, out)
			}
		})
	}
}

// pool runs the messages of a connection one goroutine each, a few at a time.
type pool struct {
	sem chan struct{}
	wg  sync.WaitGroup
}

func newPool() *pool { return &pool{sem: make(chan struct{}, maxParallel)} }

func (p *pool) do(f func()) {
	p.sem <- struct{}{}
	p.wg.Add(1)
	go func() {
		defer func() { <-p.sem; p.wg.Done() }()
		f()
	}()
}

// endpoint answers the messages of one endpoint over a session: the
// hub-wide one, or one facet's.
type endpoint struct {
	s       *session.Session
	facet   string // the facet's listed name, empty for the hub-wide endpoint
	timeout time.Duration
}

func facet(sc *schema.Schema, name string) *schema.Facet {
	for i := range sc.Facets {
		if sc.Facets[i].Name == name {
			return &sc.Facets[i]
		}
	}
	return nil
}

// message answers one message, a request, a notification or a batch of them;
// nil where nothing is answered.
func (e *endpoint) message(ctx context.Context, raw []byte) []byte {
	raw = bytes.TrimSpace(raw)
	if !json.Valid(raw) {
		return encode(reply(nil, nil, rpcError(bridge.RPCParseError, "the message is not JSON")))
	}
	if raw[0] != '[' {
		if r := e.one(ctx, raw); r != nil {
			return encode(r)
		}
		return nil
	}
	var items []json.RawMessage
	_ = json.Unmarshal(raw, &items)
	if len(items) == 0 {
		return encode(reply(nil, nil, rpcError(bridge.RPCInvalidRequest, "an empty batch")))
	}
	var out []any
	for _, it := range items {
		if r := e.one(ctx, it); r != nil {
			out = append(out, r)
		}
	}
	if out == nil {
		return nil
	}
	return encode(out)
}

func encode(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

// one answers a request or a notification: nil for a notification, which is
// never answered (sparrow.bridges.jsonrpc.host.jsonrpc_results).
func (e *endpoint) one(ctx context.Context, raw []byte) map[string]any {
	var m map[string]json.RawMessage
	_ = json.Unmarshal(raw, &m)
	var version, name string
	id := m["id"]
	valid := len(id) == 0 || id[0] == '"' || id[0] == '-' || id[0] >= '0' && id[0] <= '9' || string(id) == "null"
	if !valid {
		id = nil
	}
	if json.Unmarshal(m["jsonrpc"], &version) != nil || version != "2.0" || json.Unmarshal(m["method"], &name) != nil || !valid {
		return reply(id, nil, rpcError(bridge.RPCInvalidRequest, "not a JSON-RPC 2.0 request"))
	}
	var params any
	if p := m["params"]; len(p) > 0 {
		params, _ = bridge.DecodeJSON(p)
	}
	result, errObj := e.dispatch(ctx, name, params)
	if len(id) == 0 {
		return nil
	}
	return reply(id, result, errObj)
}

// reply is a response: the result, or else the error object.
func reply(id json.RawMessage, result any, errObj map[string]any) map[string]any {
	r := map[string]any{"jsonrpc": "2.0", "id": id}
	if errObj != nil {
		r["error"] = errObj
	} else {
		r["result"] = result
	}
	return r
}

func rpcError(code int, msg string) map[string]any {
	return map[string]any{"code": code, "message": msg}
}

// refuse answers a request that is refused before any message is read, with
// the HTTP status of its error and a response with no id
// (sparrow.bridges.http.calls.sign_in).
func refuse(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(bridge.CoreHTTP(session.Code(err)))
	_ = json.NewEncoder(w).Encode(reply(nil, nil, failure(nil, nil, err)))
}

// dispatch makes the call a request names, or answers `rpc.discover`
// (sparrow.bridges.jsonrpc.host.jsonrpc_not_carried, rpc_discover).
func (e *endpoint) dispatch(ctx context.Context, name string, params any) (any, map[string]any) {
	st := e.s.PeerSchema()
	if st == nil {
		return nil, failure(nil, nil, &session.Error{Code: status.Unavailable, Message: "the hub sent no schema"})
	}
	if name == "rpc.discover" {
		return OpenRPC(st.Schema(), e.facet), nil
	}
	f, rpc, m := e.find(st.Schema(), name)
	if m == nil {
		return nil, rpcError(bridge.RPCMethodNotFound, "no method "+name+" that you may call")
	}
	var v any
	in, err := m.FromParams(params)
	if err == nil {
		v, err = rpc.JSON.Read(m.Input, in)
	}
	if err != nil {
		return nil, rpcError(bridge.RPCInvalidParams, err.Error())
	}
	if e.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, e.timeout)
		defer cancel()
	}
	out, err := e.call(ctx, f, rpc, m, v)
	if err != nil {
		return nil, failure(f, rpc, err)
	}
	return out, nil
}

// find resolves a method name: the method's JSON-RPC name at a facet's
// endpoint, and the facet's listed name, a slash and that at the hub's.
func (e *endpoint) find(sc *schema.Schema, name string) (*schema.Facet, *bridge.RPC, *bridge.RPCMethod) {
	for i := range sc.Facets {
		f, n := &sc.Facets[i], name
		if e.facet == "" {
			var ok bool
			if n, ok = strings.CutPrefix(name, f.Name+"/"); !ok {
				continue
			}
		} else if f.Name != e.facet {
			continue
		}
		rpc := bridge.For(f).RPC()
		if m := rpc.Lookup(n); m != nil {
			return f, rpc, m
		}
	}
	return nil, nil, nil
}

// call makes the call of a method with its input, a value, and returns its
// output in the JSON form; a notification has none.
func (e *endpoint) call(ctx context.Context, f *schema.Facet, rpc *bridge.RPC, m *bridge.RPCMethod, v any) (any, error) {
	if m.Shape == bridge.Notification {
		return nil, e.s.Notify(ctx, f.ID, m.Def.ID, v)
	}
	cc, err := e.s.Call(ctx, f.ID, m.Def.ID, v, nil)
	if err != nil {
		return nil, err
	}
	defer func() {
		if !cc.Done() {
			_ = cc.Cancel(status.Cancelled)
		}
	}()
	out, err := cc.Response(ctx)
	if err != nil {
		return nil, err
	}
	return rpc.JSON.Write(m.Output, out), nil
}

// failure is the error object of a failed call; f and rpc are nil before the
// facet is known (sparrow.bridges.jsonrpc.host.jsonrpc_error_objects).
func failure(f *schema.Facet, rpc *bridge.RPC, err error) map[string]any {
	code := session.Code(err)
	if code == status.OK {
		code = status.Unknown
	}
	msg := err.Error()
	var details any
	var detailsType uint64
	var se *session.Error
	if errors.As(err, &se) {
		msg = se.Message
		if f != nil && se.Details != nil {
			if d, ok := bridge.DecodeDetails(f, se.Details); ok {
				details, detailsType = rpc.JSON.Write(schema.Named(d.Type), d.Value), d.Type
			}
		}
	}
	var bf *bridge.Facet
	if f != nil {
		bf = bridge.For(f)
	}
	return bridge.RPCError(bf, code, msg, detailsType, details)
}
