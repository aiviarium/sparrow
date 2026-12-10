package oracle

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/internal/bridgetest"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	rpb "google.golang.org/grpc/reflection/grpc_reflection_v1"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/reflect/protoregistry"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/emptypb"
)

// grpcClient dials the hub's gRPC host with grpc-go, presenting the token as a bearer credential.
func grpcClient(t *testing.T, env *bridgetest.Env, token string) *grpc.ClientConn {
	t.Helper()
	pool := x509.NewCertPool()
	pool.AddCert(env.Server.Certificate())
	conn, err := grpc.NewClient(env.Server.Listener.Addr().String(),
		grpc.WithTransportCredentials(credentials.NewTLS(&tls.Config{RootCAs: pool})),
		grpc.WithPerRPCCredentials(bearerToken(token)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}

// bearerToken presents a bearer credential, where there is one.
type bearerToken string

func (b bearerToken) GetRequestMetadata(ctx context.Context, uri ...string) (map[string]string, error) {
	if b == "" {
		return nil, nil
	}
	return map[string]string{"authorization": "Bearer " + string(b)}, nil
}
func (bearerToken) RequireTransportSecurity() bool { return true }

// registry resolves files by path and name among the ones it holds and
// protobuf's own.
type registry struct{ protoregistry.Files }

func (r *registry) FindFileByPath(p string) (protoreflect.FileDescriptor, error) {
	if d, err := r.Files.FindFileByPath(p); err == nil {
		return d, nil
	}
	return protoregistry.GlobalFiles.FindFileByPath(p)
}

func (r *registry) FindDescriptorByName(n protoreflect.FullName) (protoreflect.Descriptor, error) {
	if d, err := r.Files.FindDescriptorByName(n); err == nil {
		return d, nil
	}
	return protoregistry.GlobalFiles.FindDescriptorByName(n)
}

// reflected is what a client learns of a server by its reflection service:
// the services it lists, and the files that define them.
func reflected(t *testing.T, conn *grpc.ClientConn) (services []string, files *registry) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	stream, err := rpb.NewServerReflectionClient(conn).ServerReflectionInfo(ctx)
	if err != nil {
		t.Fatal(err)
	}
	ask := func(req *rpb.ServerReflectionRequest) *rpb.ServerReflectionResponse {
		if err := stream.Send(req); err != nil {
			t.Fatal(err)
		}
		rsp, err := stream.Recv()
		if err != nil {
			t.Fatal(err)
		}
		if e := rsp.GetErrorResponse(); e != nil {
			t.Fatalf("reflection: %s", e.ErrorMessage)
		}
		return rsp
	}
	for _, s := range ask(&rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_ListServices{}}).GetListServicesResponse().Service {
		services = append(services, s.Name)
	}
	protos := map[string]*descriptorpb.FileDescriptorProto{}
	var fetch func(req *rpb.ServerReflectionRequest)
	fetch = func(req *rpb.ServerReflectionRequest) {
		for _, raw := range ask(req).GetFileDescriptorResponse().FileDescriptorProto {
			fdp := &descriptorpb.FileDescriptorProto{}
			if err := proto.Unmarshal(raw, fdp); err != nil {
				t.Fatal(err)
			}
			if _, ok := protos[fdp.GetName()]; ok {
				continue
			}
			protos[fdp.GetName()] = fdp
			for _, dep := range fdp.Dependency {
				if _, err := protoregistry.GlobalFiles.FindFileByPath(dep); err != nil {
					fetch(&rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_FileByFilename{FileByFilename: dep}})
				}
			}
		}
	}
	for _, s := range services {
		fetch(&rpb.ServerReflectionRequest{MessageRequest: &rpb.ServerReflectionRequest_FileContainingSymbol{FileContainingSymbol: s}})
	}
	files = &registry{}
	var build func(name string)
	build = func(name string) {
		fdp, ok := protos[name]
		if !ok {
			return
		}
		delete(protos, name)
		for _, dep := range fdp.Dependency {
			build(dep)
		}
		fd, err := protodesc.NewFile(fdp, files)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := files.RegisterFile(fd); err != nil {
			t.Fatal(err)
		}
	}
	for name := range protos {
		build(name)
	}
	return services, files
}

// grpcPeer is a connection to a gRPC server, with the files its reflection serves.
type grpcPeer struct {
	t     *testing.T
	conn  *grpc.ClientConn
	files *registry
}

// types resolves the messages inside an Any.
func (p *grpcPeer) types() *dynamicpb.Types { return dynamicpb.NewTypes(&p.files.Files) }

// method returns a method by its service and name.
func (p *grpcPeer) method(service, name string) protoreflect.MethodDescriptor {
	p.t.Helper()
	d, err := p.files.FindDescriptorByName(protoreflect.FullName(service))
	if err != nil {
		p.t.Fatal(err)
	}
	m := d.(protoreflect.ServiceDescriptor).Methods().ByName(protoreflect.Name(name))
	if m == nil {
		p.t.Fatalf("%s has no method %s", service, name)
	}
	return m
}

// message reads a message of a type from its JSON.
func (p *grpcPeer) message(md protoreflect.MessageDescriptor, text string) *dynamicpb.Message {
	t := p.t
	t.Helper()
	m := dynamicpb.NewMessage(md)
	if err := (protojson.UnmarshalOptions{Resolver: p.types()}).Unmarshal([]byte(text), m); err != nil {
		t.Fatalf("%s: %v", text, err)
	}
	return m
}

func path(m protoreflect.MethodDescriptor) string {
	return "/" + string(m.Parent().FullName()) + "/" + string(m.Name())
}

// unary makes a unary call with a request in JSON, and returns the answer
// as protobuf's JSON.
func (p *grpcPeer) unary(m protoreflect.MethodDescriptor, request string) (string, error) {
	p.t.Helper()
	out := dynamicpb.NewMessage(m.Output())
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := p.conn.Invoke(ctx, path(m), p.message(m.Input(), request), out); err != nil {
		return "", err
	}
	return protojson.MarshalOptions{Resolver: p.types()}.Format(out), nil
}

// stream makes a call of a stream: it sends the requests, then reads the answers until the end.
func (p *grpcPeer) stream(m protoreflect.MethodDescriptor, requests ...string) (answers []string, err error) {
	p.t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cs, err := p.conn.NewStream(ctx, &grpc.StreamDesc{ClientStreams: m.IsStreamingClient(), ServerStreams: m.IsStreamingServer()}, path(m))
	if err != nil {
		return nil, err
	}
	for _, r := range requests {
		if err := cs.SendMsg(p.message(m.Input(), r)); err != nil {
			return nil, err
		}
	}
	if err := cs.CloseSend(); err != nil {
		return nil, err
	}
	for {
		out := dynamicpb.NewMessage(m.Output())
		if err := cs.RecvMsg(out); errors.Is(err, io.EOF) {
			return answers, nil
		} else if err != nil {
			return answers, err
		}
		answers = append(answers, protojson.MarshalOptions{Resolver: p.types()}.Format(out))
	}
}

// The hosted gRPC against grpc-go: the services a client finds by reflection,
// and the calls it makes by what it found (sparrow.bridges.grpc.host).
func TestHostedGRPCAnswersAClient(t *testing.T) {
	env := bridgetest.New(t, []admin.Protocol{admin.GRPC}, false, nil)
	conn := grpcClient(t, env, "alice")
	services, files := reflected(t, conn)
	for _, want := range []string{"acme.parcels.v1.ParcelsService", "grpc.reflection.v1.ServerReflection", "grpc.reflection.v1alpha.ServerReflection"} {
		if !slices.Contains(services, want) {
			t.Fatalf("reflection lists %v, not %s", services, want)
		}
	}
	p := &grpcPeer{t, conn, files}
	const svc = "acme.parcels.v1.ParcelsService"

	t.Run("a unary call", func(t *testing.T) {
		got, err := p.unary(p.method(svc, "GetParcel"), `{"id": "p_1042"}`)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, got, `{"parcel": {"id": "p_1042", "state": "STATE_IN_TRANSIT", "weightGrams": "1250", "address": {"street": "1 Main St", "city": "Springfield"}}}`)
	})
	t.Run("bytes", func(t *testing.T) {
		got, err := p.unary(p.method(svc, "LabelImage"), `{"id": "l_1"}`)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, got, `{"value": "iVBORw=="}`)
	})
	t.Run("a server stream", func(t *testing.T) {
		got, err := p.stream(p.method(svc, "WatchParcel"), `{"id": "p_1042"}`)
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 3 {
			t.Fatalf("%d items: %v", len(got), got)
		}
		sameJSON(t, got[2], `{"parcelEvent": {"at": "2025-12-01T08:00:00Z", "what": "out for delivery"}}`)
	})
	t.Run("a client stream", func(t *testing.T) {
		got, err := p.stream(p.method(svc, "UploadScans"), `{"code": "a"}`, `{"code": "b"}`, `{"code": "c"}`)
		if err != nil || len(got) != 1 {
			t.Fatalf("%v, %v", got, err)
		}
		sameJSON(t, got[0], `{"uploadResult": {"accepted": "3"}}`)
	})
	t.Run("both ways", func(t *testing.T) {
		got, err := p.stream(p.method(svc, "Navigate"), `{"lat": 1, "lon": -2}`, `{"lat": 3, "lon": 4}`)
		if err != nil || len(got) != 2 {
			t.Fatalf("%v, %v", got, err)
		}
		sameJSON(t, got[1], `{"waypoint": {"lat": "3", "lon": "4"}}`)
	})

	// An error is a status with the facet's package as its domain, the error's
	// name as its reason, and its details after them.
	errorCases := []struct {
		name, method, request string
		code                  codes.Code
		message, reason       string
		details               string // the JSON of the details' value, where it has any
	}{
		{"an error with details", "GetParcel", `{"id": "p_9"}`, codes.NotFound, "No parcel has the id p_9.", "not_found", `{"id": "p_9"}`},
		{"an error of the facet", "CreateLabel", `{"request": {"address": {"street": "1 Main St", "city": "Nowhere"}}}`, codes.InvalidArgument,
			"That address can't be delivered to.", "InvalidAddress", ""},
	}
	for _, c := range errorCases {
		t.Run(c.name, func(t *testing.T) {
			_, err := p.unary(p.method(svc, c.method), c.request)
			st, ok := status.FromError(err)
			if !ok || st.Code() != c.code || st.Message() != c.message {
				t.Fatalf("got %v", err)
			}
			raw := st.Proto().Details
			info := &errdetails.ErrorInfo{}
			if len(raw) == 0 || raw[0].UnmarshalTo(info) != nil || info.Reason != c.reason || info.Domain != "acme.parcels.v1" {
				t.Fatalf("the first detail is %v, want an ErrorInfo of reason %q in acme.parcels.v1", raw, c.reason)
			}
			if c.details == "" {
				if len(raw) != 1 {
					t.Errorf("%d details, want only the ErrorInfo", len(raw))
				}
				return
			}
			if len(raw) != 2 || raw[1].TypeUrl != "type.googleapis.com/acme.parcels.v1.ParcelNotFound" {
				t.Fatalf("the details are %v", raw)
			}
			d, err := files.FindDescriptorByName("acme.parcels.v1.ParcelNotFound")
			if err != nil {
				t.Fatal(err)
			}
			got := dynamicpb.NewMessage(d.(protoreflect.MessageDescriptor))
			if err := raw[1].UnmarshalTo(got); err != nil {
				t.Fatal(err)
			}
			sameJSON(t, protojson.Format(got), c.details)
		})
	}
	t.Run("a method it doesn't have", func(t *testing.T) {
		err := conn.Invoke(context.Background(), "/"+svc+"/Nope", &emptypb.Empty{}, &emptypb.Empty{})
		if status.Code(err) != codes.Unimplemented {
			t.Errorf("got %v", err)
		}
	})
	// A caller who may not use the facet doesn't find its methods.
	for _, c := range []struct {
		token string
		code  codes.Code
	}{{"", codes.Unauthenticated}, {"wrong", codes.Unauthenticated}, {"bob", codes.Unimplemented}} {
		t.Run("the credential "+c.token, func(t *testing.T) {
			p := &grpcPeer{t, grpcClient(t, env, c.token), files}
			if _, err := p.unary(p.method(svc, "GetParcel"), `{"id": "p_1042"}`); status.Code(err) != c.code {
				t.Errorf("got %v, want %v", err, c.code)
			}
		})
	}
}

// sameJSON checks that two texts are JSON of one value.
func sameJSON(t *testing.T, got, want string) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal([]byte(got), &g); err != nil {
		t.Fatalf("%q: %v", got, err)
	}
	if err := json.Unmarshal([]byte(want), &w); err != nil {
		t.Fatalf("%q: %v", want, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

// The hosted gRPC answers a value of every type as protobuf maps it: grpc-go reads
// the messages the reflection describes, as protobuf's JSON mapping writes them
// (sparrow.bridges.grpc.messages.scalars).
func TestHostedGRPCTypes(t *testing.T) {
	env := shapes(t, admin.GRPC)
	conn := grpcClient(t, env.Env, "alice")
	_, files := reflected(t, conn)
	p := &grpcPeer{t, conn, files}
	got, err := p.unary(p.method("acme.shapes.v1.ItemsService", "Find"), `{"owner": "ada", "since": "2025-12-01T08:00:00Z"}`)
	if err != nil {
		t.Fatal(err)
	}
	sameJSON(t, got, `{"items": [{
		"id": "ada", "color": "COLOR_RED", "choice": {"count": "7"}, "totalCount": "3", "tags": ["a", "b"], "scores": {"x": "1"}, "grid": {"1": "one"},
		"blob": "AAEC/w==", "at": "2025-12-01T08:00:00Z", "uid": "123e4567-e89b-12d3-a456-426614174000", "ratio": 1.5, "small": 0.25, "tag": "ready",
		"extra": {"@type": "type.googleapis.com/acme.shapes.v1.Described", "etag": "e1", "summary": "s", "count": "1"}, "flag": true, "delta": "-4"}]}`)
}
