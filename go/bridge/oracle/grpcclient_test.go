package oracle

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/bufbuild/protocompile"
	"google.golang.org/genproto/googleapis/rpc/errdetails"
	spb "google.golang.org/genproto/googleapis/rpc/status"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	gstatus "google.golang.org/grpc/status"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/anypb"
)

// parcelsProto is the protobuf of a parcels service as its authors wrote it: a
// `.proto` file, which knows nothing of Sparrow.
const parcelsProto = `
syntax = "proto3";
package acme.parcels.v1;
import "google/protobuf/timestamp.proto";

service ParcelsService {
  rpc GetParcel(GetParcelRequest) returns (GetParcelResponse);
  rpc CreateLabel(CreateLabelRequest) returns (CreateLabelResponse);
  rpc WatchParcel(WatchParcelRequest) returns (stream WatchParcelResponse);
  rpc UploadScans(stream UploadScansRequest) returns (UploadScansResponse);
  rpc Navigate(stream NavigateRequest) returns (stream NavigateResponse);
}

enum State { STATE_UNSPECIFIED = 0; STATE_IN_TRANSIT = 1; STATE_DELIVERED = 2; }
message Address { string street = 1; string city = 2; }
message Parcel { string id = 1; State state = 2; uint64 weight_grams = 3; Address address = 4; }
message ParcelNotFound { string id = 1; }
message GetParcelRequest { string id = 1; }
message GetParcelResponse { Parcel parcel = 1; }
message Label { string id = 1; string service = 2; }
message LabelRequest { Address address = 1; }
message CreateLabelRequest { LabelRequest request = 1; }
message CreateLabelResponse { Label label = 1; }
message ParcelEvent { google.protobuf.Timestamp at = 1; string what = 2; }
message WatchParcelRequest { string id = 1; }
message WatchParcelResponse { ParcelEvent parcel_event = 1; }
message UploadScansRequest { string code = 1; }
message UploadResult { uint64 accepted = 1; }
message UploadScansResponse { UploadResult upload_result = 1; }
message Waypoint { int64 lat = 1; int64 lon = 2; }
message NavigateRequest { int64 lat = 1; int64 lon = 2; }
message NavigateResponse { Waypoint waypoint = 1; }
`

// parcelsServer is a gRPC server built with grpc-go, of the service of
// parcelsProto. Its failures are the ones servers send: a code alone, a code
// with an ErrorInfo, and a code with details.
func parcelsServer(t *testing.T) (*httptest.Server, *atomic.Value) {
	t.Helper()
	files, err := (&protocompile.Compiler{Resolver: protocompile.WithStandardImports(&protocompile.SourceResolver{
		Accessor: protocompile.SourceAccessorFromMap(map[string]string{"parcels.proto": parcelsProto})})}).Compile(context.Background(), "parcels.proto")
	if err != nil {
		t.Fatal(err)
	}
	fd := files[0]
	json := func(md protoreflect.MessageDescriptor, text string) *dynamicpb.Message {
		m := dynamicpb.NewMessage(md)
		if err := protojson.Unmarshal([]byte(text), m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	str := func(m protoreflect.Message, name string) string {
		return m.Get(m.Descriptor().Fields().ByName(protoreflect.Name(name))).String()
	}
	// fail is an error of a code, with the details of the status.
	fail := func(code codes.Code, msg string, details ...*anypb.Any) error {
		return gstatus.FromProto(&spb.Status{Code: int32(code), Message: msg, Details: details}).Err()
	}
	info := func(reason string) *anypb.Any {
		a, _ := anypb.New(&errdetails.ErrorInfo{Reason: reason, Domain: "acme.parcels.v1"})
		return a
	}
	var tenant, auth atomic.Value
	method := func(name string) protoreflect.MethodDescriptor {
		return fd.Services().ByName("ParcelsService").Methods().ByName(protoreflect.Name(name))
	}
	unary := func(name string, h func(ctx context.Context, in protoreflect.Message) (string, error)) grpc.MethodDesc {
		m := method(name)
		return grpc.MethodDesc{MethodName: name, Handler: func(_ any, ctx context.Context, dec func(any) error, _ grpc.UnaryServerInterceptor) (any, error) {
			in := dynamicpb.NewMessage(m.Input())
			if err := dec(in); err != nil {
				return nil, err
			}
			md, _ := metadata.FromIncomingContext(ctx)
			auth.Store(first(md, "authorization"))
			tenant.Store(first(md, "tenant"))
			out, err := h(ctx, in)
			if err != nil {
				return nil, err
			}
			return json(m.Output(), out), nil
		}}
	}
	stream := func(name string, h func(ss grpc.ServerStream, m protoreflect.MethodDescriptor) error) grpc.StreamDesc {
		m := method(name)
		return grpc.StreamDesc{StreamName: name, ClientStreams: m.IsStreamingClient(), ServerStreams: m.IsStreamingServer(),
			Handler: func(_ any, ss grpc.ServerStream) error { return h(ss, m) }}
	}
	notFound, _ := anypb.New(json(fd.Messages().ByName("ParcelNotFound"), `{"id": "p_9"}`))
	desc := &grpc.ServiceDesc{ServiceName: string(fd.Services().ByName("ParcelsService").FullName()), HandlerType: (*any)(nil),
		Methods: []grpc.MethodDesc{
			unary("GetParcel", func(ctx context.Context, in protoreflect.Message) (string, error) {
				street := "1 Main St"
				if v, _ := tenant.Load().(string); v != "" {
					street = "the office of " + v
				}
				switch id := str(in, "id"); id {
				case "p_9":
					return "", fail(codes.NotFound, "No parcel here.", info("parcels.ParcelNotFound"), notFound)
				case "p_late":
					return "", fail(codes.Unavailable, "try later")
				case "p_nope":
					return "", fail(codes.PermissionDenied, "not yours")
				case "p_dup":
					return "", fail(codes.AlreadyExists, "twice", info("something.the.facet.doesnt.know"))
				default:
					return `{"parcel": {"id": "` + id + `", "state": "STATE_IN_TRANSIT", "weightGrams": "1250", "address": {"street": "` + street + `", "city": "Springfield"}}}`, nil
				}
			}),
			unary("CreateLabel", func(ctx context.Context, in protoreflect.Message) (string, error) {
				address := in.Get(in.Descriptor().Fields().ByName("request")).Message()
				address = address.Get(address.Descriptor().Fields().ByName("address")).Message()
				if str(address, "city") == "Nowhere" {
					return "", fail(codes.InvalidArgument, "That address can't be delivered to.")
				}
				return `{"label": {"id": "l_7", "service": "standard"}}`, nil
			}),
		},
		Streams: []grpc.StreamDesc{
			stream("WatchParcel", func(ss grpc.ServerStream, m protoreflect.MethodDescriptor) error {
				in := dynamicpb.NewMessage(m.Input())
				if err := ss.RecvMsg(in); err != nil {
					return err
				}
				for _, what := range []string{"picked up", "sorted"} {
					if err := ss.SendMsg(json(m.Output(), `{"parcelEvent": {"at": "2025-12-01T08:00:00Z", "what": "`+what+`"}}`)); err != nil {
						return err
					}
				}
				if str(in, "id") == "p_cut" {
					return fail(codes.Unavailable, "the depot went offline")
				}
				return nil
			}),
			stream("UploadScans", func(ss grpc.ServerStream, m protoreflect.MethodDescriptor) error {
				n := 0
				for {
					if err := ss.RecvMsg(dynamicpb.NewMessage(m.Input())); errors.Is(err, io.EOF) {
						return ss.SendMsg(json(m.Output(), `{"uploadResult": {"accepted": "`+strconv.Itoa(n)+`"}}`))
					} else if err != nil {
						return err
					}
					n++
				}
			}),
			stream("Navigate", func(ss grpc.ServerStream, m protoreflect.MethodDescriptor) error {
				for {
					in := dynamicpb.NewMessage(m.Input())
					if err := ss.RecvMsg(in); errors.Is(err, io.EOF) {
						return nil
					} else if err != nil {
						return err
					}
					out := dynamicpb.NewMessage(m.Output())
					w := out.Mutable(m.Output().Fields().ByName("waypoint")).Message()
					for _, f := range []protoreflect.Name{"lat", "lon"} {
						w.Set(w.Descriptor().Fields().ByName(f), in.Get(in.Descriptor().Fields().ByName(f)))
					}
					if err := ss.SendMsg(out); err != nil {
						return err
					}
				}
			}),
		},
	}
	gs := grpc.NewServer()
	gs.RegisterService(desc, struct{}{})
	srv := httptest.NewUnstartedServer(http.Handler(gs))
	srv.EnableHTTP2 = true
	srv.StartTLS()
	t.Cleanup(srv.Close)
	return srv, &auth
}

func first(md metadata.MD, key string) string {
	if v := md.Get(key); len(v) > 0 {
		return v[0]
	}
	return ""
}

// The gRPC client bridge calling a server built with grpc-go, of a service
// written in protobuf (sparrow.bridges.grpc.client).
func TestGRPCClientBridgeCallsAServer(t *testing.T) {
	f := vectorFacet(t, "parcels")
	srv, auth := parcelsServer(t)
	b := bridge(t, f, admin.Bridge{Protocol: admin.GRPC, At: admin.Endpoint{URL: &srv.URL}, Pin: pin(srv)}, "s3cret", nil)

	t.Run("a unary call, with a field in the metadata", func(t *testing.T) {
		got, err := b.call("getParcel", value.Struct{0: "p_1042", 1: "acme"})
		want := value.Struct{0: "p_1042", 1: sigil(f, "State.in_transit"), 2: uint64(1250), 3: value.Struct{0: "the office of acme", 1: "Springfield"}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v\nwant %v", got, err, want)
		}
		if auth.Load() != "Bearer s3cret" {
			t.Errorf("the server saw the credential %q", auth.Load())
		}
	})
	t.Run("a nested input", func(t *testing.T) {
		got, err := b.call("createLabel", value.Struct{0: value.Struct{0: value.Struct{0: "1 Main St", 1: "Springfield"}}})
		if want := (value.Struct{0: "l_7", 1: "standard"}); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v", got, err)
		}
	})
	t.Run("a server stream", func(t *testing.T) {
		got, err := b.items("watchParcel", value.Struct{0: "p_1042"})
		want := []any{value.Struct{0: cbor.Unix(1764576000), 1: "picked up"}, value.Struct{0: cbor.Unix(1764576000), 1: "sorted"}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v", got, err)
		}
	})
	t.Run("a server stream that fails", func(t *testing.T) {
		got, err := b.items("watchParcel", value.Struct{0: "p_cut"})
		if code, msg := failed(t, err); len(got) != 2 || code != status.Unavailable || msg != "the depot went offline" {
			t.Errorf("%d items, then %d %q", len(got), code, msg)
		}
	})
	t.Run("a client stream", func(t *testing.T) {
		cc := b.open("uploadScans", nil)
		for _, code := range []string{"a", "b", "c"} {
			if err := cc.Send(context.Background(), value.Struct{0: code}); err != nil {
				t.Fatal(err)
			}
		}
		_ = cc.CloseSend(nil)
		got, err := cc.Response(context.Background())
		if want := (value.Struct{0: uint64(3)}); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v", got, err)
		}
	})
	t.Run("both ways", func(t *testing.T) {
		cc := b.open("navigate", nil)
		for _, w := range []value.Struct{{0: int64(1), 1: int64(-2)}, {0: int64(3), 1: int64(4)}} {
			if err := cc.Send(context.Background(), w); err != nil {
				t.Fatal(err)
			}
			if got, err := cc.Recv(context.Background()); err != nil || !reflect.DeepEqual(got, w) {
				t.Fatalf("sent %v, got %v, %v", w, got, err)
			}
		}
		_ = cc.CloseSend(nil)
		if _, err := cc.Recv(context.Background()); !errors.Is(err, io.EOF) {
			t.Errorf("the end of the stream: %v", err)
		}
	})
	for _, c := range []struct {
		name, id string
		code     status.Code
	}{
		{"an ErrorInfo naming an error of the facet, and its details", "p_9", status.NotFound},
		{"a code alone", "p_late", status.Unavailable},
		{"another code alone", "p_nope", status.PermissionDenied},
		{"an ErrorInfo the facet doesn't know", "p_dup", status.AlreadyExists},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := b.call("getParcel", value.Struct{0: c.id})
			if code, _ := failed(t, err); code != c.code {
				t.Errorf("status %d, want %d", code, c.code)
			}
		})
	}
	t.Run("the details of an error", func(t *testing.T) {
		_, err := b.call("getParcel", value.Struct{0: "p_9"})
		code, msg := failed(t, err)
		codec, cerr := value.New(b.f)
		if cerr != nil {
			t.Fatal(cerr)
		}
		details, cerr := codec.Decode(schemaDynamic, err.(*session.Error).Details)
		if cerr != nil {
			t.Fatal(cerr)
		}
		if d := details.(value.Dynamic); code != status.NotFound || msg != "No parcel here." || d.Type != typeID(b.f, "ParcelNotFound") || !reflect.DeepEqual(d.Value, value.Struct{0: "p_9"}) {
			t.Errorf("got %d %q %v", code, msg, details)
		}
	})
	t.Run("an error the method lists, by its code", func(t *testing.T) {
		_, err := b.call("createLabel", value.Struct{0: value.Struct{0: value.Struct{0: "1 Main St", 1: "Nowhere"}}})
		if code, msg := failed(t, err); code != status.Code(sigil(f, "InvalidAddress")) || msg != "That address can't be delivered to." {
			t.Errorf("got %d %q", code, msg)
		}
	})
}
