package bridgeclient

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/textproto"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/coder/websocket"

	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// rpcCaller calls a JSON-RPC server (sparrow.bridges.jsonrpc.client).
type rpcCaller struct {
	*target
	rpc  *bridge.RPC
	by   map[*bridge.Method]*bridge.RPCMethod
	subs map[*bridge.Method]string // the notification streams, by their JSON-RPC names
	link rpcLink
	id   atomic.Int64
}

// rpcLink moves the messages of one JSON-RPC server.
type rpcLink interface {
	// request sends a request and returns the object that answers it, and
	// the HTTP status where the link has one.
	request(ctx context.Context, id int64, msg []byte) (map[string]any, int, error)
	notify(ctx context.Context, msg []byte) error
	// listen yields the params of the notifications of a name the server
	// sends, until stop is called.
	listen(name string) (items <-chan any, stop func(), err error)
	ended() <-chan struct{}
	close()
}

// newRPC reaches the server by a POST for each message to an https url,
// over one WebSocket to a wss url, or over a command's standard input and
// output (sparrow.bridges.jsonrpc.client.client_endpoints).
func (b *Bridges) newRPC(ctx context.Context, t *target) (*rpcCaller, error) {
	r := &rpcCaller{target: t, rpc: t.bf.RPC(), by: map[*bridge.Method]*bridge.RPCMethod{}, subs: map[*bridge.Method]string{}}
	for _, rm := range r.rpc.Methods {
		r.by[rm.Method] = rm
	}
	for _, s := range r.rpc.Subscriptions() {
		r.subs[s.Method] = s.Name
	}
	var err error
	switch {
	case t.br.At.Command != nil:
		r.link, err = b.startCommand(t, b.Commands[*t.br.At.Command])
	case strings.HasPrefix(*t.br.At.URL, "wss://"):
		r.link, err = dialSocket(ctx, t)
	default:
		t.hc = t.httpClient(true)
		r.link = &postLink{t}
	}
	if err != nil {
		return nil, err
	}
	return r, nil
}

func (r *rpcCaller) ended() <-chan struct{} { return r.link.ended() }
func (r *rpcCaller) close()                 { r.link.close() }

func (r *rpcCaller) call(ctx context.Context, m *bridge.Method, c *session.ServerCall) (any, error) {
	if name, ok := r.subs[m]; ok {
		return nil, r.subscribe(ctx, m, name, c)
	}
	rm := r.by[m]
	if rm == nil {
		return nil, unimplemented("JSON-RPC does not carry " + m.Def.Name)
	}
	in, err := c.Input()
	if err != nil {
		return nil, err
	}
	msg := map[string]any{"jsonrpc": "2.0", "method": rm.Name}
	if p := rm.ToParams(r.rpc.JSON.Write(m.Input, in)); p != nil {
		msg["params"] = p
	}
	if m.Shape == bridge.Notification {
		raw, _ := json.Marshal(msg)
		return nil, r.link.notify(ctx, raw)
	}
	id := r.id.Add(1)
	msg["id"] = id
	raw, _ := json.Marshal(msg)
	reply, st, err := r.link.request(ctx, id, raw)
	if err != nil {
		return nil, unreachable(ctx, err)
	}
	if eo, ok := reply["error"].(map[string]any); ok {
		return nil, r.failure(c, m, eo)
	}
	if _, ok := reply["result"]; !ok {
		return nil, r.failure(c, m, map[string]any{"message": http.StatusText(st)})
	}
	v, err := r.rpc.JSON.Read(m.Output, reply["result"])
	if err != nil {
		return nil, &session.Error{Code: status.Unavailable, Message: "the server's result is not the method's output: " + err.Error()}
	}
	return v, nil
}

// failure reads an error object (sparrow.bridges.jsonrpc.client.client_error_objects):
// its status from the `id` of its `data`, and its details from its `details`.
func (r *rpcCaller) failure(c *session.ServerCall, m *bridge.Method, eo map[string]any) error {
	num, _ := eo["code"].(json.Number)
	n, _ := num.Int64()
	msg, _ := eo["message"].(string)
	data, _ := eo["data"].(map[string]any)
	name, _ := data["id"].(string)
	code, dt := r.bf.FromFailure(m, bridge.ViaJSONRPC, name, int(n))
	var details *value.Dynamic
	if j, ok := data["details"]; ok && dt != 0 {
		if v, err := r.rpc.JSON.Read(schema.Named(dt), j); err == nil {
			details = &value.Dynamic{Type: dt, Value: v}
		}
	}
	return raise(c, code, msg, details)
}

// subscribe sends, as the items of a call, the notifications the server
// sends of a name, and nothing to the server
// (sparrow.bridges.jsonrpc.client.server_notifications).
func (r *rpcCaller) subscribe(ctx context.Context, m *bridge.Method, name string, c *session.ServerCall) error {
	items, stop, err := r.link.listen(name)
	if err != nil {
		return err
	}
	defer stop()
	for {
		select {
		case p := <-items:
			v, err := r.rpc.JSON.Read(m.Output, p)
			if err != nil {
				continue
			}
			if err := c.Send(ctx, v); err != nil {
				return err
			}
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-r.link.ended():
			return &session.Error{Code: status.Unavailable, Message: "the connection to the server ended"}
		}
	}
}

// postLink sends each message as a POST.
type postLink struct{ t *target }

func (p *postLink) post(ctx context.Context, msg []byte) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, *p.t.br.At.URL, bytes.NewReader(msg))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	p.t.present(req.Header)
	return p.t.hc.Do(req)
}

func (p *postLink) request(ctx context.Context, _ int64, msg []byte) (map[string]any, int, error) {
	resp, err := p.post(ctx, msg)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return nil, 0, err
	}
	j, _ := bridge.DecodeJSON(data)
	reply, _ := j.(map[string]any)
	return reply, resp.StatusCode, nil
}

func (p *postLink) notify(ctx context.Context, msg []byte) error {
	resp, err := p.post(ctx, msg)
	if err == nil {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxAnswer))
		resp.Body.Close()
	}
	return err
}

func (p *postLink) listen(string) (<-chan any, func(), error) {
	return nil, nil, unimplemented("a server's notifications need a WebSocket or a command")
}
func (p *postLink) ended() <-chan struct{} { return nil }
func (p *postLink) close()                 { p.t.hc.CloseIdleConnections() }

// connLink is a link that keeps one connection: it matches the answers to
// the requests by their ids, passes the server's notifications to those
// listening and answers its requests with -32601
// (sparrow.bridges.jsonrpc.client.server_requests).
type connLink struct {
	write func(ctx context.Context, msg []byte) error
	stop  func()
	gone  chan struct{}

	mu      sync.Mutex
	pending map[int64]chan map[string]any
	subs    map[string]map[chan any]bool
}

func newConnLink(write func(context.Context, []byte) error, stop func()) *connLink {
	return &connLink{write: write, stop: stop, gone: make(chan struct{}), pending: map[int64]chan map[string]any{}, subs: map[string]map[chan any]bool{}}
}

// run reads messages until the connection ends.
func (l *connLink) run(read func() ([]byte, error)) {
	defer close(l.gone)
	for {
		msg, err := read()
		if err != nil {
			return
		}
		j, err := bridge.DecodeJSON(msg)
		if err != nil {
			continue
		}
		items, ok := j.([]any)
		if !ok {
			items = []any{j}
		}
		for _, it := range items {
			if o, ok := it.(map[string]any); ok {
				l.dispatch(o)
			}
		}
	}
}

func (l *connLink) dispatch(o map[string]any) {
	method, isCall := o["method"].(string)
	rid, hasID := o["id"]
	switch {
	case isCall && hasID: // a request of the server
		reply, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": rid, "error": map[string]any{"code": bridge.RPCMethodNotFound, "message": "this client serves no method"}})
		go func() { _ = l.write(context.Background(), reply) }()
	case isCall:
		l.mu.Lock()
		for ch := range l.subs[method] {
			select {
			case ch <- o["params"]:
			default: // a listener that doesn't keep up loses items
			}
		}
		l.mu.Unlock()
	case hasID:
		num, _ := rid.(json.Number)
		id, _ := num.Int64()
		l.mu.Lock()
		ch := l.pending[id]
		delete(l.pending, id)
		l.mu.Unlock()
		if ch != nil {
			ch <- o
		}
	}
}

func (l *connLink) request(ctx context.Context, id int64, msg []byte) (map[string]any, int, error) {
	ch := make(chan map[string]any, 1)
	l.mu.Lock()
	l.pending[id] = ch
	l.mu.Unlock()
	defer func() {
		l.mu.Lock()
		delete(l.pending, id)
		l.mu.Unlock()
	}()
	if err := l.write(ctx, msg); err != nil {
		return nil, 0, err
	}
	select {
	case reply := <-ch:
		return reply, 0, nil
	case <-ctx.Done():
		return nil, 0, ctx.Err()
	case <-l.gone:
		return nil, 0, errors.New("the connection ended")
	}
}

func (l *connLink) notify(ctx context.Context, msg []byte) error { return l.write(ctx, msg) }

func (l *connLink) listen(name string) (<-chan any, func(), error) {
	ch := make(chan any, 64)
	l.mu.Lock()
	if l.subs[name] == nil {
		l.subs[name] = map[chan any]bool{}
	}
	l.subs[name][ch] = true
	l.mu.Unlock()
	return ch, func() {
		l.mu.Lock()
		delete(l.subs[name], ch)
		l.mu.Unlock()
	}, nil
}

func (l *connLink) ended() <-chan struct{} { return l.gone }
func (l *connLink) close()                 { l.stop() }

// dialSocket opens the WebSocket of a wss url, which carries one message in
// each text frame.
func dialSocket(ctx context.Context, t *target) (*connLink, error) {
	hdr := http.Header{}
	t.present(hdr)
	t.hc = t.httpClient(false)
	c, _, err := websocket.Dial(ctx, *t.br.At.URL, &websocket.DialOptions{HTTPClient: t.hc, HTTPHeader: hdr})
	if err != nil {
		return nil, err
	}
	c.SetReadLimit(maxAnswer)
	l := newConnLink(func(ctx context.Context, msg []byte) error { return c.Write(ctx, websocket.MessageText, msg) },
		func() { _ = c.CloseNow() })
	go l.run(func() ([]byte, error) {
		_, msg, err := c.Read(context.Background())
		return msg, err
	})
	return l, nil
}

// startCommand starts a bridge command, whose standard input and output carry
// the messages framed by Content-Length, and whose standard error goes to
// the log (sparrow.bridges.configuration.bridge_commands).
func (b *Bridges) startCommand(t *target, argv []string) (*connLink, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	errs, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	go func() {
		sc := bufio.NewScanner(errs)
		for sc.Scan() {
			t.log.Info("bridge command", "command", *t.br.At.Command, "stderr", sc.Text())
		}
	}()
	var wmu sync.Mutex
	exited := make(chan struct{})
	l := newConnLink(func(_ context.Context, msg []byte) error {
		wmu.Lock()
		defer wmu.Unlock()
		_, err := fmt.Fprintf(in, "Content-Length: %d\r\n\r\n%s", len(msg), msg)
		return err
	}, func() {
		_ = in.Close()
		_ = cmd.Process.Signal(os.Interrupt)
		grace := b.Grace
		if grace <= 0 {
			grace = 10 * time.Second
		}
		select {
		case <-exited:
		case <-time.After(grace):
			_ = cmd.Process.Kill()
		}
	})
	tp := textproto.NewReader(bufio.NewReaderSize(out, 64<<10))
	go func() {
		l.run(func() ([]byte, error) {
			h, err := tp.ReadMIMEHeader()
			if err != nil {
				return nil, err
			}
			n, err := strconv.Atoi(h.Get("Content-Length"))
			if err != nil || n < 0 || n > maxAnswer {
				return nil, errors.New("a message needs a Content-Length header")
			}
			msg := make([]byte, n)
			_, err = io.ReadFull(tp.R, msg)
			return msg, err
		})
		_ = cmd.Wait()
		close(exited)
	}()
	return l, nil
}
