package oracle

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/creachadair/jrpc2"
	"github.com/creachadair/jrpc2/handler"
	"github.com/creachadair/jrpc2/jhttp"
)

// parcelsRPC is a JSON-RPC server written with jrpc2, with the methods and
// the errors of `acme.parcels`, as a server that knows nothing of Sparrow
// would answer them. A parcel `acks` has as its weight the number of
// acknowledgements it has had.
func parcelsRPC() handler.Map {
	var mu sync.Mutex
	acks := 0
	rpcError := func(code int32, msg, data string) error {
		e := &jrpc2.Error{Code: jrpc2.Code(code), Message: msg}
		if data != "" {
			e.Data = json.RawMessage(data)
		}
		return e
	}
	return handler.Map{
		"parcels.get": handler.New(func(ctx context.Context, in struct {
			ID     string  `json:"id"`
			Tenant *string `json:"tenant"`
		}) (any, error) {
			street, weight := "1 Main St", 1250
			if in.Tenant != nil {
				street = "the office of " + *in.Tenant
			}
			switch in.ID {
			case "p_9":
				return nil, rpcError(-32004, "No parcel here.", `{"id": "parcels.ParcelNotFound", "details": {"id": "p_9"}}`)
			case "p_busy":
				return nil, rpcError(-32603, "overloaded", "")
			case "p_late":
				return nil, rpcError(-32603, "try later", `{"id": "unavailable"}`)
			case "p_dup":
				return nil, rpcError(-32009, "twice", "")
			case "p_odd":
				return nil, rpcError(-32601, "not here", "")
			case "acks":
				mu.Lock()
				defer mu.Unlock()
				weight = acks
			}
			return map[string]any{"id": in.ID, "state": "in_transit", "weight_grams": weight, "address": map[string]any{"street": street, "city": "Springfield"}}, nil
		}),
		"createLabel": handler.New(func(ctx context.Context, in struct {
			Request struct {
				Address struct{ Street, City string } `json:"address"`
			} `json:"request"`
		}) (any, error) {
			if in.Request.Address.City == "Nowhere" {
				return nil, rpcError(-32010, "That address can't be delivered to.", "")
			}
			return map[string]any{"id": "l_7", "service": "standard"}, nil
		}),
		"acknowledge": handler.New(func(ctx context.Context, in struct {
			ID string `json:"id"`
		}) error {
			mu.Lock()
			defer mu.Unlock()
			acks++
			return nil
		}),
	}
}

// The JSON-RPC client bridge calling a server it has no source for, over HTTP
// and over the standard input and output of a program the hub starts
// (sparrow.bridges.jsonrpc.client).
func TestJSONRPCClientBridgeCallsAServer(t *testing.T) {
	f := vectorFacet(t, "parcels")
	t.Run("http", func(t *testing.T) {
		var auth atomic.Value
		rpc := jhttp.NewBridge(parcelsRPC(), nil)
		t.Cleanup(func() { rpc.Close() })
		srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			auth.Store(r.Header.Get("Authorization"))
			rpc.ServeHTTP(w, r)
		}))
		t.Cleanup(srv.Close)
		b := bridge(t, f, admin.Bridge{Protocol: admin.JSONRPC, At: admin.Endpoint{URL: &srv.URL}, Pin: pin(srv)}, "s3cret", nil)
		jsonrpcCases(t, f, b)
		if auth.Load() != "Bearer s3cret" {
			t.Errorf("the server saw the credential %q", auth.Load())
		}
	})
	t.Run("standard input and output", func(t *testing.T) {
		t.Setenv(serverEnv, "1")
		command := "parcels"
		b := bridge(t, f, admin.Bridge{Protocol: admin.JSONRPC, At: admin.Endpoint{Command: &command}}, "", map[string][]string{command: {os.Args[0]}})
		jsonrpcCases(t, f, b)
	})
}

func jsonrpcCases(t *testing.T, f *schema.Facet, b *bridged) {
	t.Helper()
	get := func(id string, tenant any) (any, error) {
		in := value.Struct{0: id}
		if tenant != nil {
			in[1] = tenant
		}
		return b.call("getParcel", in)
	}
	t.Run("params by name", func(t *testing.T) {
		got, err := get("p_1042", nil)
		want := value.Struct{0: "p_1042", 1: sigil(f, "State.in_transit"), 2: uint64(1250), 3: value.Struct{0: "1 Main St", 1: "Springfield"}}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v\nwant %v", got, err, want)
		}
		got, err = get("p_1042", "acme")
		if err != nil || got.(value.Struct)[3].(value.Struct)[0] != "the office of acme" {
			t.Fatalf("with the optional field: %v, %v", got, err)
		}
	})
	t.Run("a nested input", func(t *testing.T) {
		got, err := b.call("createLabel", value.Struct{0: value.Struct{0: value.Struct{0: "1 Main St", 1: "Springfield"}}})
		if want := (value.Struct{0: "l_7", 1: "standard"}); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v", got, err)
		}
	})
	t.Run("a notification", func(t *testing.T) {
		for _, id := range []string{"a", "b"} {
			b.notify("acknowledge", value.Struct{0: id})
		}
		testutil.Eventually(t, 10*time.Second, func() bool {
			got, err := get("acks", nil)
			return err == nil && got.(value.Struct)[2] == uint64(2)
		}, "the server had both acknowledgements")
	})
	for _, c := range []struct {
		name  string
		input value.Struct
		code  status.Code
	}{
		{"an error of the facet by its id, with details", value.Struct{0: "p_9"}, status.NotFound},
		{"a code only", value.Struct{0: "p_busy"}, status.Internal},
		{"a status named in the data", value.Struct{0: "p_late"}, status.Unavailable},
		{"a code of the derived range", value.Struct{0: "p_dup"}, status.AlreadyExists},
		{"method not found", value.Struct{0: "p_odd"}, status.Unimplemented},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, err := b.call("getParcel", c.input)
			code, _ := failed(t, err)
			if code != c.code {
				t.Errorf("status %d, want %d", code, c.code)
			}
		})
	}
	t.Run("details of an error", func(t *testing.T) {
		_, err := get("p_9", nil)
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
		code, msg := failed(t, err)
		if code != status.Code(sigil(f, "InvalidAddress")) || msg != "That address can't be delivered to." {
			t.Errorf("got %d %q", code, msg)
		}
	})
}
