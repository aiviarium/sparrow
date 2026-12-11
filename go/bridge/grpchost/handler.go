// Package grpchost serves a hub's facets over gRPC, gRPC-Web and Connect
// (sparrow.bridges.grpc):
//
//	/<package>.<Service>/<Method>   one method of a facet the caller sees
//
// plus gRPC server reflection of the services the caller sees. One handler
// speaks the three protocols; the messages are the protobuf mapping of package
// bridge, made from the facet's schema at run time. A call runs as its caller
// (package host), so the hub's grants decide.
package grpchost

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/grpcreflect"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// The reflection services the handler serves.
const (
	reflectV1      = "/grpc.reflection.v1.ServerReflection/ServerReflectionInfo"
	reflectV1Alpha = "/grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo"
)

// Handler is the gRPC, gRPC-Web and Connect bridge of a hub, which answers a
// protocol while the hub's document hosts it
// (sparrow.bridges.grpc.host.grpc_listeners).
type Handler struct {
	host *host.Host
	next http.Handler // what a request that is no call goes to
	// refuse answers an error before a method is known, by unary calls and
	// by Connect's streams, whose messages it ignores.
	refuseUnary, refuseStream *connect.Handler
}

// New returns the bridge over a Host.
func New(h *host.Host) *Handler {
	ignore := []connect.HandlerOption{connect.WithCodec(ignored("proto")), connect.WithCodec(ignored("json"))}
	return &Handler{
		host: h, next: http.NotFoundHandler(),
		refuseUnary: connect.NewUnaryHandler("/refused", func(ctx context.Context, _ *connect.Request[struct{}]) (*connect.Response[struct{}], error) {
			return nil, ctx.Value(callKey{}).(*call).err
		}, ignore...),
		refuseStream: connect.NewBidiStreamHandler("/refused", func(ctx context.Context, _ *connect.BidiStream[struct{}, struct{}]) error {
			return ctx.Value(callKey{}).(*call).err
		}, ignore...),
	}
}

// ignored is a codec that reads and writes nothing.
type ignored string

func (c ignored) Name() string              { return string(c) }
func (ignored) Marshal(any) ([]byte, error) { return nil, nil }
func (ignored) Unmarshal([]byte, any) error { return nil }

// Mount serves the bridge's paths on a mux: every path of two segments,
// where a request that is no call of these protocols goes to what the mux
// serves at "/".
func (b *Handler) Mount(mux *http.ServeMux) {
	b.next, _ = mux.Handler(&http.Request{Method: http.MethodGet, URL: &url.URL{Path: "/"}})
	mux.Handle("/{service}/{method}", b)
}

// protocolOf tells the protocol of a call by its content type, as Connect's
// own handlers do.
func protocolOf(r *http.Request) (admin.Protocol, bool) {
	ct := r.Header.Get("Content-Type")
	switch {
	case strings.HasPrefix(ct, "application/grpc-web"):
		return admin.GRPCWeb, true
	case strings.HasPrefix(ct, "application/grpc"):
		return admin.GRPC, true
	case strings.HasPrefix(ct, "application/connect+"),
		r.Method == http.MethodPost && (strings.HasPrefix(ct, "application/json") || strings.HasPrefix(ct, "application/proto")),
		r.Method == http.MethodGet && r.URL.Query().Get("connect") == "v1":
		return admin.Connect, true
	}
	return 0, false
}

// call is what a call knows: its caller's session and the method it makes,
// carried by its request's context to the handler of the method.
type call struct {
	s   *session.Session
	f   *schema.Facet
	bf  *bridge.Facet
	p   *bridge.Proto
	m   *bridge.ProtoMethod
	err error // of a refusal
}

type callKey struct{}

// ServeHTTP implements http.Handler.
func (b *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	proto, ok := protocolOf(r)
	if !ok || !b.host.Hosts(proto) {
		b.next.ServeHTTP(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), host.Timeout)
	s, release, err := b.host.Session(ctx, w, r)
	cancel()
	if err != nil {
		b.refuse(w, r, err)
		return
	}
	defer release()
	st := s.PeerSchema()
	if st == nil {
		b.refuse(w, r, &session.Error{Code: status.Unavailable, Message: "the hub sent no schema"})
		return
	}
	services := catalog(st.Schema())
	switch r.URL.Path {
	case reflectV1, reflectV1Alpha:
		b.reflect(w, r, services)
		return
	}
	for _, e := range services {
		if m := e.p.Lookup(r.URL.Path); m != nil {
			c := &call{s: s, f: e.f, bf: e.bf, p: e.p, m: m}
			handler(e.bf, m).ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callKey{}, c)))
			return
		}
	}
	b.refuse(w, r, &session.Error{Code: status.Unimplemented, Message: "no such method (or you may not call it)"})
}

// refuse answers an error that comes before any method runs, in the form of
// the request's protocol.
func (b *Handler) refuse(w http.ResponseWriter, r *http.Request, err error) {
	c := &call{}
	c.err = c.failure(err)
	h := b.refuseUnary
	if strings.HasPrefix(r.Header.Get("Content-Type"), "application/connect+") {
		h = b.refuseStream
	}
	h.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), callKey{}, c)))
}

// entry is a facet the caller sees, with its mapping.
type entry struct {
	f  *schema.Facet
	bf *bridge.Facet
	p  *bridge.Proto
}

// catalog maps the facets of a schema, each under its declared package or,
// where two would have a service of one name, under its derived one
// (sparrow.bridges.grpc.clashing_packages).
func catalog(sc *schema.Schema) []*entry {
	out := make([]*entry, 0, len(sc.Facets))
	count := map[string]int{}
	for i := range sc.Facets {
		f := &sc.Facets[i]
		bf := bridge.For(f)
		e := &entry{f, bf, bf.Proto(f.Name, false)}
		out = append(out, e)
		for _, n := range e.services() {
			count[n]++
		}
	}
	for _, e := range out {
		for _, n := range e.services() {
			if count[n] > 1 {
				e.p = e.bf.Proto(e.f.Name, true)
				break
			}
		}
	}
	return out
}

// services lists the full names of the facet's gRPC services.
func (e *entry) services() []string {
	if e.p.File == nil {
		return nil
	}
	var out []string
	for i := 0; i < e.p.File.Services().Len(); i++ {
		out = append(out, string(e.p.File.Services().Get(i).FullName()))
	}
	return out
}

// handler returns the connect handler of a method, kept with its facet.
func handler(bf *bridge.Facet, m *bridge.ProtoMethod) *connect.Handler {
	return bf.Ext(m, func(*bridge.Facet) any { return newHandler(m) }).(*connect.Handler)
}

type msg = dynamicpb.Message

// newHandler serves one method, as its shape says.
func newHandler(m *bridge.ProtoMethod) *connect.Handler {
	opts := []connect.HandlerOption{
		connect.WithSchema(m.Desc),
		connect.WithRequestInitializer(func(_ connect.Spec, v any) error {
			*v.(*msg) = *dynamicpb.NewMessage(m.Req)
			return nil
		}),
		connect.WithReadMaxBytes(host.MaxBody),
	}
	switch {
	case m.NoSideEffects && m.Shape == bridge.Unary:
		opts = append(opts, connect.WithIdempotency(connect.IdempotencyNoSideEffects))
	case m.Idempotent:
		opts = append(opts, connect.WithIdempotency(connect.IdempotencyIdempotent))
	}
	switch m.Shape {
	case bridge.ServerStream:
		return connect.NewServerStreamHandler(m.Path, serverStream, opts...)
	case bridge.ClientStream:
		return connect.NewClientStreamHandler(m.Path, clientStream, opts...)
	case bridge.BidiStream:
		return connect.NewBidiStreamHandler(m.Path, bidiStream, opts...)
	}
	return connect.NewUnaryHandler(m.Path, unary, opts...)
}

func callOf(ctx context.Context) *call { return ctx.Value(callKey{}).(*call) }

// start makes the call a request names: its input is the request message
// with the metadata of the request's headers, where the method takes one.
// done ends the call, which a caller that is gone leaves running otherwise.
func (c *call) start(ctx context.Context, h http.Header, req *msg) (context.Context, func(), *session.ClientCall, error) {
	var in any
	if req != nil {
		var err error
		if in, err = c.p.DecodeRequest(c.m, req.ProtoReflect(), h.Get); err != nil {
			return nil, nil, nil, connect.NewError(connect.CodeInvalidArgument, err)
		}
	}
	// The caller's deadline stands, else the method's, and a call that
	// ends in one answer is limited as the other bridges' are.
	var cancels []context.CancelFunc
	if _, ok := ctx.Deadline(); !ok && c.m.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(c.m.TimeoutMs)*time.Millisecond)
		cancels = append(cancels, cancel)
	}
	if c.m.Shape == bridge.Unary || c.m.Shape == bridge.ClientStream {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, host.Timeout)
		cancels = append(cancels, cancel)
	}
	cc, err := c.s.Call(ctx, c.f.ID, c.m.Def.ID, in, nil)
	if err != nil {
		for _, cancel := range cancels {
			cancel()
		}
		return nil, nil, nil, c.failure(err)
	}
	return ctx, func() {
		if !cc.Done() {
			_ = cc.Cancel(status.Cancelled)
		}
		for _, cancel := range cancels {
			cancel()
		}
	}, cc, nil
}

// answer encodes the output of a call.
func (c *call) answer(out any) (*msg, error) {
	m, err := c.p.EncodeResponse(c.m, out)
	if err != nil {
		return nil, connect.NewError(connect.CodeInternal, err)
	}
	return m, nil
}

func unary(ctx context.Context, req *connect.Request[msg]) (*connect.Response[msg], error) {
	c := callOf(ctx)
	ctx, done, cc, err := c.start(ctx, req.Header(), req.Msg)
	if err != nil {
		return nil, err
	}
	defer done()
	out, err := cc.Response(ctx)
	if err != nil {
		return nil, c.failure(err)
	}
	m, err := c.answer(out)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(m), nil
}

func serverStream(ctx context.Context, req *connect.Request[msg], st *connect.ServerStream[msg]) error {
	c := callOf(ctx)
	ctx, done, cc, err := c.start(ctx, req.Header(), req.Msg)
	if err != nil {
		return err
	}
	defer done()
	return c.relay(ctx, cc, st.Send)
}

func clientStream(ctx context.Context, st *connect.ClientStream[msg]) (*connect.Response[msg], error) {
	c := callOf(ctx)
	ctx, done, cc, err := c.start(ctx, nil, nil)
	if err != nil {
		return nil, err
	}
	defer done()
	err = c.feed(ctx, cc, func() (*msg, error) {
		if !st.Receive() {
			if err := st.Err(); err != nil {
				return nil, err
			}
			return nil, io.EOF
		}
		return st.Msg(), nil
	})
	if err != nil {
		return nil, err
	}
	out, err := cc.Response(ctx)
	if err != nil {
		return nil, c.failure(err)
	}
	m, err := c.answer(out)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(m), nil
}

func bidiStream(ctx context.Context, st *connect.BidiStream[msg, msg]) error {
	c := callOf(ctx)
	ctx, done, cc, err := c.start(ctx, nil, nil)
	if err != nil {
		return err
	}
	defer done()
	fed := make(chan error, 1)
	go func() { fed <- c.feed(ctx, cc, st.Receive) }()
	if err := c.relay(ctx, cc, st.Send); err != nil {
		return err
	}
	// The call has answered; what the caller still sends is not wanted.
	_ = cc.Cancel(status.Cancelled)
	<-fed
	return nil
}

// feed sends the messages a caller streams as the call's items, and closes
// the call's input at the end of them.
func (c *call) feed(ctx context.Context, cc *session.ClientCall, recv func() (*msg, error)) error {
	for {
		m, err := recv()
		if errors.Is(err, io.EOF) {
			if err = cc.CloseSend(nil); err != nil {
				return c.failure(err)
			}
			return nil
		}
		if err != nil {
			return err
		}
		item, err := c.p.DecodeRequest(c.m, m.ProtoReflect(), func(string) string { return "" })
		if err != nil {
			return connect.NewError(connect.CodeInvalidArgument, err)
		}
		if err = cc.Send(ctx, item); err != nil {
			return c.failure(err)
		}
	}
}

// relay sends the items of a call's output until its end.
func (c *call) relay(ctx context.Context, cc *session.ClientCall, send func(*msg) error) error {
	for {
		out, err := cc.Recv(ctx)
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return c.failure(err)
		}
		m, err := c.answer(out)
		if err != nil {
			return err
		}
		if err = send(m); err != nil {
			return err
		}
	}
}

// failure is the error of a failed call
// (sparrow.bridges.grpc.host.grpc_status): its gRPC code and message, and as
// details the ErrorInfo that names its status, then its own details.
func (c *call) failure(err error) error {
	var ce *connect.Error
	if errors.As(err, &ce) {
		return ce
	}
	code := session.Code(err)
	if code == status.OK {
		code = status.Unknown
	}
	text := err.Error()
	var details *msg
	var detailsType uint64
	var se *session.Error
	if errors.As(err, &se) {
		text = se.Message
		if c.f != nil && se.Details != nil {
			if d, ok := bridge.DecodeDetails(c.f, se.Details); ok {
				if m, err := c.p.EncodeDetails(d); err == nil {
					details, detailsType = m, d.Type
				}
			}
		}
	}
	name, pkg := code.String(), ""
	if c.bf != nil {
		name, pkg = c.bf.Status(code, detailsType).Name, c.p.Package
	}
	ce = connect.NewError(connect.Code(c.bf.GRPCCode(code, detailsType)), errors.New(text))
	if d, err := connect.NewErrorDetail(bridge.ErrorInfo(name, pkg)); err == nil {
		ce.AddDetail(d)
	}
	if details != nil {
		if d, err := connect.NewErrorDetail(details); err == nil {
			ce.AddDetail(d)
		}
	}
	return ce
}

// reflect serves gRPC server reflection of the services the caller sees, and
// the two reflection services themselves (sparrow.bridges.grpc.host.reflection).
func (b *Handler) reflect(w http.ResponseWriter, r *http.Request, services []*entry) {
	files := &protoregistry.Files{}
	var names namer
	for _, fd := range reflectionFiles() {
		_ = files.RegisterFile(fd)
	}
	for _, e := range services {
		if e.p.File == nil || files.RegisterFile(e.p.File) != nil {
			continue
		}
		names = append(names, e.services()...)
	}
	names = append(names, grpcreflect.ReflectV1ServiceName, grpcreflect.ReflectV1AlphaServiceName)
	rf := grpcreflect.NewReflector(names, grpcreflect.WithDescriptorResolver(resolver{files}))
	h := http.Handler(nil)
	if r.URL.Path == reflectV1 {
		_, h = grpcreflect.NewHandlerV1(rf)
	} else {
		_, h = grpcreflect.NewHandlerV1Alpha(rf)
	}
	h.ServeHTTP(w, r)
}

// reflectionFiles are the files of the two reflection services under their own names, so that
// a client can describe what it lists. The reflection library registers its copy of the
// service under a "connectext." prefix and keeps the two real ones to itself.
var reflectionFiles = sync.OnceValue(func() []protoreflect.FileDescriptor {
	src, err := protoregistry.GlobalFiles.FindFileByPath("connectext/grpc/reflection/v1/reflection.proto")
	if err != nil {
		return nil
	}
	var out []protoreflect.FileDescriptor
	for _, v := range []string{"v1", "v1alpha"} {
		fdp := protodesc.ToFileDescriptorProto(src)
		from, to := ".connectext.grpc.reflection.v1.", ".grpc.reflection."+v+"."
		rename := func(n *string) { *n = strings.Replace(*n, from, to, 1) }
		fdp.Name = proto.String("grpc/reflection/" + v + "/reflection.proto")
		fdp.Package = proto.String("grpc.reflection." + v)
		var walk func(ms []*descriptorpb.DescriptorProto)
		walk = func(ms []*descriptorpb.DescriptorProto) {
			for _, m := range ms {
				for _, f := range m.Field {
					if f.TypeName != nil {
						rename(f.TypeName)
					}
				}
				walk(m.NestedType)
			}
		}
		walk(fdp.MessageType)
		for _, sv := range fdp.Service {
			for _, m := range sv.Method {
				rename(m.InputType)
				rename(m.OutputType)
			}
		}
		if fd, err := protodesc.NewFile(fdp, nil); err == nil {
			out = append(out, fd)
		}
	}
	return out
})

// namer lists the names of the services reflection offers.
type namer []string

func (n namer) Names() []string { return n }

// resolver finds the descriptors of the caller's facets, then the well-known
// ones they import.
type resolver struct{ files *protoregistry.Files }

func (r resolver) FindFileByPath(p string) (protoreflect.FileDescriptor, error) {
	if fd, err := r.files.FindFileByPath(p); err == nil {
		return fd, nil
	}
	return protoregistry.GlobalFiles.FindFileByPath(p)
}

func (r resolver) FindDescriptorByName(n protoreflect.FullName) (protoreflect.Descriptor, error) {
	if d, err := r.files.FindDescriptorByName(n); err == nil {
		return d, nil
	}
	return protoregistry.GlobalFiles.FindDescriptorByName(n)
}
