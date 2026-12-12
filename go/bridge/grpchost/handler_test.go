package grpchost_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"connectrpc.com/connect"
	"connectrpc.com/grpcreflect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/internal/bridgetest"
	"github.com/aiviarium/sparrow/go/internal/parcels"
	"github.com/aiviarium/sparrow/go/internal/testutil"
)

const (
	pkg     = "acme.parcels.v1"
	service = pkg + ".ParcelsService"
)

var allProtocols = []admin.Protocol{admin.GRPC, admin.GRPCWeb, admin.Connect}

type obj = map[string]any

func jsonOf(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("not JSON: %q: %v", s, err)
	}
	return v
}

// connectCall makes a Connect unary call with a JSON body as token's bearer
// and returns the response and its body.
func connectCall(t *testing.T, e *bridgetest.Env, method, token, body string, headers ...string) (*http.Response, string) {
	t.Helper()
	req, _ := http.NewRequest("POST", e.URL+"/"+service+"/"+method, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Connect-Protocol-Version", "1")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	resp, err := e.Client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func TestConnectJSON(t *testing.T) {
	e := bridgetest.New(t, allProtocols, false, nil)
	parcel := obj{"parcel": obj{"id": "p_1042", "state": "STATE_IN_TRANSIT", "weightGrams": "1250",
		"address": obj{"street": "1 Main St", "city": "Springfield"}}}

	resp, body := connectCall(t, e, "GetParcel", "alice", `{"id": "p_1042"}`, "Tenant", "acme")
	if resp.StatusCode != 200 || !reflect.DeepEqual(jsonOf(t, body), any(parcel)) {
		t.Fatalf("GetParcel: %d %s", resp.StatusCode, body)
	}

	// A method with no side effects is served by GET too.
	q := url.Values{"connect": {"v1"}, "encoding": {"json"}, "message": {`{"id": "p_1042"}`}}
	req, _ := http.NewRequest("GET", e.URL+"/"+service+"/GetParcel?"+q.Encode(), nil)
	req.Header.Set("Authorization", "Bearer alice")
	resp, err := e.Client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != 200 || !reflect.DeepEqual(jsonOf(t, string(b)), any(parcel)) {
		t.Fatalf("GET GetParcel: %d %s", resp.StatusCode, b)
	}
	q.Set("message", `{"request": {"address": {"city": "Springfield"}}}`)
	req, _ = http.NewRequest("GET", e.URL+"/"+service+"/CreateLabel?"+q.Encode(), nil)
	req.Header.Set("Authorization", "Bearer alice")
	if resp, err = e.Client.Do(req); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET of a method with side effects: %d", resp.StatusCode)
	}
}

func TestConnectErrors(t *testing.T) {
	e := bridgetest.New(t, allProtocols, false, nil)
	for _, c := range []struct {
		name, method, token, body string
		status                    int
		code, reason              string
		details                   []string
	}{
		{"an error with details", "GetParcel", "alice", `{"id": "p_9"}`, 404, "not_found", "not_found", []string{pkg + ".ParcelNotFound"}},
		{"an error of the facet", "CreateLabel", "alice", `{"request": {"address": {"city": "Nowhere"}}}`, 400, "invalid_argument", "InvalidAddress", nil},
		{"no token", "GetParcel", "", `{"id": "p_1042"}`, 401, "unauthenticated", "unauthenticated", nil},
		{"a bad token", "GetParcel", "mallory", `{"id": "p_1042"}`, 401, "unauthenticated", "unauthenticated", nil},
		{"a facet the caller doesn't see", "GetParcel", "bob", `{"id": "p_1042"}`, 501, "unimplemented", "unimplemented", nil},
		{"a method that isn't carried", "Acknowledge", "alice", `{"id": "p_1042"}`, 501, "unimplemented", "unimplemented", nil},
		{"a field of the wrong type", "GetParcel", "alice", `{"id": 5}`, 400, "invalid_argument", "", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			resp, body := connectCall(t, e, c.method, c.token, c.body)
			var out struct {
				Code    string
				Message string
				Details []struct{ Type, Value string }
			}
			if err := json.Unmarshal([]byte(body), &out); err != nil {
				t.Fatalf("%s", body)
			}
			if resp.StatusCode != c.status || out.Code != c.code {
				t.Fatalf("%d %s", resp.StatusCode, body)
			}
			if c.token == "" && resp.Header.Get("WWW-Authenticate") == "" {
				t.Error("no WWW-Authenticate")
			}
			if c.reason == "" {
				return
			}
			if len(out.Details) == 0 || out.Details[0].Type != "google.rpc.ErrorInfo" {
				t.Fatalf("details: %s", body)
			}
			info, _ := base64.RawStdEncoding.DecodeString(out.Details[0].Value)
			if reason, _ := bridge.ReadErrorInfo(out.Details[0].Type, info); reason != c.reason {
				t.Errorf("reason %q, want %q", reason, c.reason)
			}
			var types []string
			for _, d := range out.Details[1:] {
				types = append(types, d.Type)
			}
			if !reflect.DeepEqual(types, c.details) {
				t.Errorf("details %v, want %v", types, c.details)
			}
		})
	}
}

func TestHostingOff(t *testing.T) {
	e := bridgetest.New(t, []admin.Protocol{admin.HTTP, admin.GRPC}, false, nil)
	if resp, _ := connectCall(t, e, "GetParcel", "alice", `{"id": "p_1042"}`); resp.StatusCode != 404 {
		t.Errorf("Connect while only gRPC is hosted: %d", resp.StatusCode)
	}
}

// described reads the facet's service from reflection, as a tool does.
func described(t *testing.T, e *bridgetest.Env, token string) protoreflect.ServiceDescriptor {
	t.Helper()
	cs := grpcreflect.NewClient(e.Client, e.URL, connect.WithGRPC()).NewStream(context.Background(),
		grpcreflect.WithRequestHeaders(http.Header{"Authorization": {"Bearer " + token}}))
	defer cs.Close()
	fds, err := cs.FileContainingSymbol(service)
	if err != nil {
		t.Fatal(err)
	}
	set := &descriptorpb.FileDescriptorSet{File: fds}
	files, err := protodesc.NewFiles(set)
	if err != nil {
		t.Fatal(err)
	}
	d, err := files.FindDescriptorByName(service)
	if err != nil {
		t.Fatal(err)
	}
	return d.(protoreflect.ServiceDescriptor)
}

func TestReflection(t *testing.T) {
	e := bridgetest.New(t, allProtocols, true, nil)
	list := func(token string) []string {
		cs := grpcreflect.NewClient(e.Client, e.URL, connect.WithGRPC()).NewStream(context.Background(),
			grpcreflect.WithRequestHeaders(http.Header{"Authorization": {"Bearer " + token}}))
		defer cs.Close()
		names, err := cs.ListServices()
		if err != nil {
			t.Fatal(err)
		}
		var out []string
		for _, n := range names {
			out = append(out, string(n))
		}
		sort.Strings(out)
		return out
	}
	// Everyone sees the hub's own facets, and the services of the ones they
	// may use besides, and the reflection services that list them.
	hub := []string{"grpc.reflection.v1.ServerReflection", "grpc.reflection.v1alpha.ServerReflection",
		"sparrow.interfaces.v1.InterfacesService", "sparrow.nodes.v1.NodesService"}
	if got := list("alice"); !reflect.DeepEqual(got, append([]string{service}, hub...)) {
		t.Errorf("alice sees %v", got)
	}
	if got := list("bob"); !reflect.DeepEqual(got, hub) {
		t.Errorf("bob sees %v", got)
	}
	// What it lists it describes: a tool that asks for the reflection service gets its file.
	rs := grpcreflect.NewClient(e.Client, e.URL, connect.WithGRPC()).NewStream(context.Background(),
		grpcreflect.WithRequestHeaders(http.Header{"Authorization": {"Bearer bob"}}))
	defer rs.Close()
	for _, name := range hub[:2] {
		if fds, err := rs.FileContainingSymbol(protoreflect.FullName(name)); err != nil || len(fds) == 0 {
			t.Errorf("describing %s: %v", name, err)
		}
	}
	svc := described(t, e, "alice")
	if svc.Methods().Len() < 4 || svc.Methods().ByName("GetParcel") == nil || svc.Methods().ByName("Acknowledge") != nil {
		t.Errorf("the service has %d methods", svc.Methods().Len())
	}
	if m := svc.Methods().ByName("WatchParcel"); !m.IsStreamingServer() || m.IsStreamingClient() {
		t.Error("WatchParcel isn't a server stream")
	}
	// The message of a type carries the type's documentation where it has
	// some, and its fields are those of the type.
	in := svc.Methods().ByName("GetParcel").Input()
	if in.Fields().ByName("id") == nil || in.Fields().ByName("tenant") != nil {
		t.Errorf("GetParcelRequest has %v", in.Fields())
	}
}

// dynamic returns a client of one of the facet's methods over a protocol.
func dynamic(e *bridgetest.Env, md protoreflect.MethodDescriptor, opts ...connect.ClientOption) *connect.Client[dynamicpb.Message, dynamicpb.Message] {
	opts = append(opts, connect.WithSchema(md), connect.WithResponseInitializer(func(_ connect.Spec, v any) error {
		*v.(*dynamicpb.Message) = *dynamicpb.NewMessage(md.Output())
		return nil
	}))
	return connect.NewClient[dynamicpb.Message, dynamicpb.Message](e.Client, e.URL+"/"+string(md.Parent().FullName())+"/"+string(md.Name()), opts...)
}

func message(t *testing.T, md protoreflect.MessageDescriptor, js string) *dynamicpb.Message {
	t.Helper()
	m := dynamicpb.NewMessage(md)
	if err := protojson.Unmarshal([]byte(js), m); err != nil {
		t.Fatal(err)
	}
	return m
}

func jsonMessage(t *testing.T, m proto.Message) any {
	t.Helper()
	b, err := protojson.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return jsonOf(t, string(b))
}

var protocols = []struct {
	name string
	opts []connect.ClientOption
}{{"grpc", []connect.ClientOption{connect.WithGRPC()}}, {"grpc-web", []connect.ClientOption{connect.WithGRPCWeb()}}, {"connect", nil}}

func authorized(h http.Header) { h.Set("Authorization", "Bearer alice") }

func TestUnaryAndServerStream(t *testing.T) {
	e := bridgetest.New(t, allProtocols, false, nil)
	svc := described(t, e, "alice")
	for _, p := range protocols {
		t.Run(p.name, func(t *testing.T) {
			md := svc.Methods().ByName("GetParcel")
			req := connect.NewRequest(message(t, md.Input(), `{"id": "p_1042"}`))
			authorized(req.Header())
			req.Header().Set("Tenant", "acme")
			resp, err := dynamic(e, md, p.opts...).CallUnary(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			if got := jsonMessage(t, resp.Msg).(obj)["parcel"].(obj)["id"]; got != "p_1042" {
				t.Errorf("parcel %v", got)
			}

			// An error carries its code, its status and its details.
			req = connect.NewRequest(message(t, md.Input(), `{"id": "p_9"}`))
			authorized(req.Header())
			_, err = dynamic(e, md, p.opts...).CallUnary(context.Background(), req)
			var ce *connect.Error
			if !errors.As(err, &ce) || ce.Code() != connect.CodeNotFound || ce.Message() != "No parcel has the id p_9." || len(ce.Details()) != 2 {
				t.Fatalf("error %v", err)
			}
			if reason, _ := bridge.ReadErrorInfo(ce.Details()[0].Type(), ce.Details()[0].Bytes()); reason != "not_found" {
				t.Errorf("reason %q", reason)
			}
			nf := dynamicpb.NewMessage(svc.ParentFile().Messages().ByName("ParcelNotFound"))
			if d := ce.Details()[1]; d.Type() != pkg+".ParcelNotFound" || proto.Unmarshal(d.Bytes(), nf) != nil || jsonMessage(t, nf).(obj)["id"] != "p_9" {
				t.Errorf("details %s", ce.Details()[1].Type())
			}

			// A server stream.
			md = svc.Methods().ByName("WatchParcel")
			sreq := connect.NewRequest(message(t, md.Input(), `{"id": "p_1042"}`))
			authorized(sreq.Header())
			st, err := dynamic(e, md, p.opts...).CallServerStream(context.Background(), sreq)
			if err != nil {
				t.Fatal(err)
			}
			var what []string
			for st.Receive() {
				what = append(what, jsonMessage(t, st.Msg()).(obj)["parcelEvent"].(obj)["what"].(string))
			}
			if st.Err() != nil || !reflect.DeepEqual(what, []string{"picked up", "sorted", "out for delivery"}) {
				t.Errorf("events %v: %v", what, st.Err())
			}
		})
	}
}

func TestClientAndBidiStreams(t *testing.T) {
	e := bridgetest.New(t, allProtocols, false, nil)
	svc := described(t, e, "alice")

	md := svc.Methods().ByName("UploadScans")
	cs := dynamic(e, md, connect.WithGRPC()).CallClientStream(context.Background())
	authorized(cs.RequestHeader())
	for _, code := range []string{"a", "b", "c"} {
		if err := cs.Send(message(t, md.Input(), `{"code": "`+code+`"}`)); err != nil {
			t.Fatal(err)
		}
	}
	resp, err := cs.CloseAndReceive()
	if err != nil {
		t.Fatal(err)
	}
	if got := jsonMessage(t, resp.Msg); !reflect.DeepEqual(got, any(obj{"uploadResult": obj{"accepted": "3"}})) {
		t.Errorf("uploadScans: %v", got)
	}

	md = svc.Methods().ByName("Navigate")
	bs := dynamic(e, md, connect.WithGRPC()).CallBidiStream(context.Background())
	authorized(bs.RequestHeader())
	for i := 1; i <= 3; i++ {
		if err := bs.Send(message(t, md.Input(), `{"lat": `+strconv.Itoa(i)+`, "lon": -1}`)); err != nil {
			t.Fatal(err)
		}
		m, err := bs.Receive()
		if err != nil {
			t.Fatal(err)
		}
		w := jsonMessage(t, m).(obj)["waypoint"].(obj)
		if w["lat"] != strconv.Itoa(i) || w["lon"] != "-1" {
			t.Errorf("waypoint %v", w)
		}
	}
	if err := bs.CloseRequest(); err != nil {
		t.Fatal(err)
	}
	if _, err := bs.Receive(); !errors.Is(err, io.EOF) {
		t.Errorf("the end of the stream: %v", err)
	}
}

func TestCancelAndDeadline(t *testing.T) {
	var ended atomic.Bool
	e := bridgetest.New(t, allProtocols, false, func() { ended.Store(true) })
	svc := described(t, e, "alice")
	md := svc.Methods().ByName("WatchParcel")

	// A caller that goes away ends the call at the node.
	ctx, cancel := context.WithCancel(context.Background())
	req := connect.NewRequest(message(t, md.Input(), `{"id": "`+parcels.SlowID+`"}`))
	authorized(req.Header())
	st, err := dynamic(e, md, connect.WithGRPC()).CallServerStream(ctx, req)
	if err != nil || !st.Receive() {
		t.Fatalf("first event: %v %v", err, st)
	}
	cancel()
	st.Close()
	testutil.Eventually(t, 5*time.Second, ended.Load, "the node's call ends")

	// Give the host a deadline on the wire (sparrow.bridges.grpc.host.grpc_calls).
	// A matching local timeout can close the stream before its status arrives.
	ctx, cancel = context.WithCancel(context.Background())
	defer cancel()
	stop := time.AfterFunc(5*time.Second, cancel)
	defer stop.Stop()
	req = connect.NewRequest(message(t, md.Input(), `{"id": "`+parcels.SlowID+`"}`))
	authorized(req.Header())
	req.Header().Set("Grpc-Timeout", "300m")
	st, err = dynamic(e, md, connect.WithGRPC()).CallServerStream(ctx, req)
	if err != nil {
		t.Fatal(err)
	}
	for st.Receive() {
	}
	if connect.CodeOf(st.Err()) != connect.CodeDeadlineExceeded {
		t.Errorf("a deadline: %v", st.Err())
	}
}
