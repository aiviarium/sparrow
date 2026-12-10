package bridgeclient

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// grpcCaller calls a gRPC, gRPC-Web or Connect server
// (sparrow.bridges.grpc.client).
type grpcCaller struct {
	*target
	p       *bridge.Proto
	base    string
	opts    []connect.ClientOption
	mu      sync.Mutex
	clients map[*bridge.ProtoMethod]*connect.Client[dynamicpb.Message, dynamicpb.Message]
}

func newGRPC(t *target) *grpcCaller {
	t.hc = t.httpClient(true)
	g := &grpcCaller{target: t, p: t.bf.Proto(t.f.Name, false), base: strings.TrimRight(*t.br.At.URL, "/"),
		clients: map[*bridge.ProtoMethod]*connect.Client[dynamicpb.Message, dynamicpb.Message]{}}
	switch t.br.Protocol {
	case admin.GRPC:
		g.opts = []connect.ClientOption{connect.WithGRPC()}
	case admin.GRPCWeb:
		g.opts = []connect.ClientOption{connect.WithGRPCWeb()}
	}
	return g
}

func (g *grpcCaller) ended() <-chan struct{} { return nil }
func (g *grpcCaller) close()                 { g.hc.CloseIdleConnections() }

// client returns the client of a method, which calls it at the url followed
// by `/<package>.<Service>/<Method>`.
func (g *grpcCaller) client(pm *bridge.ProtoMethod) *connect.Client[dynamicpb.Message, dynamicpb.Message] {
	g.mu.Lock()
	defer g.mu.Unlock()
	if c := g.clients[pm]; c != nil {
		return c
	}
	opts := append([]connect.ClientOption{connect.WithSchema(pm.Desc), connect.WithResponseInitializer(func(_ connect.Spec, v any) error {
		*v.(*dynamicpb.Message) = *dynamicpb.NewMessage(pm.Resp)
		return nil
	})}, g.opts...)
	c := connect.NewClient[dynamicpb.Message, dynamicpb.Message](g.hc, g.base+pm.Path, opts...)
	g.clients[pm] = c
	return c
}

// call makes a method's call with the request message, its metadata in the
// request's headers and the caller's deadline as the protocol's timeout.
func (g *grpcCaller) call(ctx context.Context, m *bridge.Method, c *session.ServerCall) (any, error) {
	pm := g.p.Method(m)
	if pm == nil {
		return nil, unimplemented("gRPC does not carry " + m.Def.Name)
	}
	cl := g.client(pm)
	switch m.Shape {
	case bridge.ClientStream:
		cs := cl.CallClientStream(ctx)
		g.present(cs.RequestHeader())
		for {
			item, err := c.Recv(ctx)
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				return nil, err
			}
			msg, _, err := g.p.EncodeRequest(pm, item)
			if err != nil {
				return nil, &session.Error{Code: status.InvalidArgument, Message: err.Error()}
			}
			if err := cs.Send(msg); err != nil {
				// The server ended the call: its answer says why.
				if _, rerr := cs.CloseAndReceive(); rerr != nil {
					err = rerr
				}
				return nil, g.failure(ctx, c, m, err)
			}
		}
		resp, err := cs.CloseAndReceive()
		if err != nil {
			return nil, g.failure(ctx, c, m, err)
		}
		return g.p.DecodeResponse(pm, resp.Msg.ProtoReflect())
	case bridge.BidiStream:
		return nil, g.bidi(ctx, c, m, pm, cl)
	}
	in, err := c.Input()
	if err != nil {
		return nil, err
	}
	msg, md, err := g.p.EncodeRequest(pm, in)
	if err != nil {
		return nil, &session.Error{Code: status.InvalidArgument, Message: err.Error()}
	}
	req := connect.NewRequest(msg)
	g.present(req.Header())
	for k, v := range md {
		req.Header().Set(k, v)
	}
	if m.Shape == bridge.ServerStream {
		st, err := cl.CallServerStream(ctx, req)
		if err != nil {
			return nil, g.failure(ctx, c, m, err)
		}
		defer st.Close()
		for st.Receive() {
			v, err := g.p.DecodeResponse(pm, st.Msg().ProtoReflect())
			if err != nil {
				return nil, &session.Error{Code: status.Unavailable, Message: "the server's message is not the method's output: " + err.Error()}
			}
			if err := c.Send(ctx, v); err != nil {
				return nil, err
			}
		}
		return nil, g.failure(ctx, c, m, st.Err())
	}
	resp, err := cl.CallUnary(ctx, req)
	if err != nil {
		return nil, g.failure(ctx, c, m, err)
	}
	return g.p.DecodeResponse(pm, resp.Msg.ProtoReflect())
}

// bidi runs a bidirectional stream: the caller's items go out as they come,
// and the server's come back by c.Send.
func (g *grpcCaller) bidi(ctx context.Context, c *session.ServerCall, m *bridge.Method, pm *bridge.ProtoMethod, cl *connect.Client[dynamicpb.Message, dynamicpb.Message]) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	bs := cl.CallBidiStream(ctx)
	g.present(bs.RequestHeader())
	go func() {
		for {
			item, err := c.Recv(ctx)
			if err != nil {
				if errors.Is(err, io.EOF) {
					_ = bs.CloseRequest()
				} else {
					cancel()
				}
				return
			}
			msg, _, err := g.p.EncodeRequest(pm, item)
			if err != nil || bs.Send(msg) != nil {
				cancel()
				return
			}
		}
	}()
	for {
		msg, err := bs.Receive()
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return g.failure(ctx, c, m, err)
		}
		v, err := g.p.DecodeResponse(pm, msg.ProtoReflect())
		if err != nil {
			return &session.Error{Code: status.Unavailable, Message: "the server's message is not the method's output: " + err.Error()}
		}
		if err := c.Send(ctx, v); err != nil {
			return err
		}
	}
}

// failure reads the failure of a call (sparrow.bridges.grpc.client.client_status):
// its status from the `reason` of its ErrorInfo and its details from the Any
// that follows, and otherwise from its code. nil is no failure.
func (g *grpcCaller) failure(ctx context.Context, c *session.ServerCall, m *bridge.Method, err error) error {
	if err == nil {
		return nil
	}
	var ce *connect.Error
	if !errors.As(err, &ce) {
		return unreachable(ctx, err)
	}
	var reason string
	var details *value.Dynamic
	for _, d := range ce.Details() {
		if r, ok := bridge.ReadErrorInfo(d.Type(), d.Bytes()); ok {
			reason = r
		} else if dyn, ok := g.p.DecodeDetails(protoreflect.FullName(d.Type()), d.Bytes()); ok && details == nil {
			details = &dyn
		}
	}
	code, dt := g.bf.FromFailure(m, bridge.ViaGRPC, reason, int(ce.Code()))
	if dt == 0 {
		details = nil
	}
	return raise(c, code, ce.Message(), details)
}
