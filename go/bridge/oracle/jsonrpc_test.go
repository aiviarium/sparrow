package oracle

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"reflect"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/creachadair/jrpc2"
	"github.com/creachadair/jrpc2/jhttp"
	"github.com/gorilla/websocket"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// bearer adds alice's credential to the requests of a client.
type bearer struct{ http.RoundTripper }

func (b bearer) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer alice")
	return b.RoundTripper.RoundTrip(r)
}

// wsChannel is a WebSocket that carries a JSON-RPC message in each text frame.
type wsChannel struct{ c *websocket.Conn }

func (w wsChannel) Send(b []byte) error { return w.c.WriteMessage(websocket.TextMessage, b) }
func (w wsChannel) Close() error        { return w.c.Close() }
func (w wsChannel) Recv() ([]byte, error) {
	_, b, err := w.c.ReadMessage()
	if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
		return nil, io.EOF
	}
	return b, err
}

// The hosted JSON-RPC, called by jrpc2, a widely used JSON-RPC 2.0 library, over
// HTTP and over a WebSocket (sparrow.bridges.jsonrpc.host).
func TestHostedJSONRPCAnswersAClient(t *testing.T) {
	env := shapes(t, admin.JSONRPC)
	pool := x509.NewCertPool()
	pool.AddCert(env.Server.Certificate())
	httpClient := &http.Client{Transport: bearer{&http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}}}
	dial := map[string]func(path string) *jrpc2.Client{
		"http": func(path string) *jrpc2.Client {
			return jrpc2.NewClient(jhttp.NewChannel(env.URL+path, &jhttp.ChannelOptions{Client: httpClient}), nil)
		},
		"websocket": func(path string) *jrpc2.Client {
			d := websocket.Dialer{TLSClientConfig: &tls.Config{RootCAs: pool}}
			c, _, err := d.Dial("wss"+env.URL[len("https"):]+path, http.Header{"Authorization": {"Bearer alice"}})
			if err != nil {
				t.Fatal(err)
			}
			return jrpc2.NewClient(wsChannel{c}, nil)
		},
	}
	for name, dial := range dial {
		t.Run(name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			cli := dial("/sparrow/jsonrpc/acme.shapes")
			t.Cleanup(func() { cli.Close() })

			// Params by position, and the value of every type as the facet's names give it.
			var found []map[string]any
			if err := cli.CallResult(ctx, "items.find", []any{"ada", []string{"a", "b"}, 5, "2025-12-01T08:00:00Z"}, &found); err != nil {
				t.Fatal(err)
			}
			if want := []map[string]any{normalized(t, recordJSON(vectorFacet(t, "shapes"), "ada", 3, true))}; !reflect.DeepEqual(found, want) {
				t.Errorf("got %v\nwant %v", found, want)
			}

			// A batch answers each request, in the order they were sent, and the notification not at all.
			rsps, err := cli.Batch(ctx, []jrpc2.Spec{
				{Method: "items.search", Params: map[string]any{"owner": "ada"}},
				{Method: "remove", Params: map[string]any{"id": "n1"}, Notify: true},
				{Method: "describe", Params: map[string]any{"id": "missing"}},
				{Method: "items.nonesuch"},
			})
			if err != nil {
				t.Fatal(err)
			}
			if len(rsps) != 3 {
				t.Fatalf("%d responses, want 3", len(rsps))
			}
			var searched []map[string]any
			if err := rsps[0].UnmarshalResult(&searched); err != nil || len(searched) != 1 || searched[0]["id"] != "found" {
				t.Errorf("the first response: %v, %v", searched, err)
			}
			if e := rsps[1].Error(); e == nil || e.Code != -32004 || e.Message != "No item has that id." || string(e.Data) != `{"id":"not_found"}` {
				t.Errorf("the second response, an error object: %+v", e)
			}
			if e := rsps[2].Error(); e == nil || e.Code != -32601 {
				t.Errorf("the third response, a method it doesn't have: %+v", e)
			}
			select {
			case id := <-env.Removed:
				if id != "n1" {
					t.Errorf("the notification removed %q", id)
				}
			case <-ctx.Done():
				t.Error("the notification made no call")
			}

			// A notification alone is answered with nothing, and still made.
			if err := cli.Notify(ctx, "remove", map[string]any{"id": "n2"}); err != nil {
				t.Fatal(err)
			}
			select {
			case id := <-env.Removed:
				if id != "n2" {
					t.Errorf("the notification removed %q", id)
				}
			case <-ctx.Done():
				t.Error("the notification made no call")
			}

			// Params the facet can't read are invalid params.
			var out any
			if err := cli.CallResult(ctx, "items.search", map[string]any{"ownr": "ada"}, &out); !isCode(err, -32602) {
				t.Errorf("params of another shape: %v", err)
			}
		})
	}
}

func isCode(err error, code int32) bool {
	var e *jrpc2.Error
	return errors.As(err, &e) && int32(e.Code) == code
}

// normalized is a value as encoding/json reads it into a map.
func normalized(t *testing.T, v any) map[string]any {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// The OpenRPC document the hub answers `rpc.discover` with is valid by the
// OpenRPC meta-schema (sparrow.bridges.jsonrpc.host.rpc_discover).
func TestHostedOpenRPCIsValid(t *testing.T) {
	env := shapes(t, admin.JSONRPC)
	cli := jrpc2.NewClient(jhttp.NewChannel(env.URL+"/sparrow/jsonrpc/acme.shapes", &jhttp.ChannelOptions{Client: httpsClient(env.Server.Certificate())}), nil)
	t.Cleanup(func() { cli.Close() })
	rsp, err := cli.Call(context.Background(), "rpc.discover", nil)
	if err != nil {
		t.Fatal(err)
	}
	var doc any
	if err := rsp.UnmarshalResult(&doc); err != nil {
		t.Fatal(err)
	}

	// The OpenRPC meta-schema and the JSON Schema meta-schema it refers to, as published, apart from their `$schema`.
	c := jsonschema.NewCompiler()
	c.DefaultDraft(jsonschema.Draft7)
	for file, id := range map[string]string{"openrpc-meta-schema.json": "https://meta.open-rpc.org/", "json-schema-tools-meta-schema.json": "https://meta.json-schema.tools/"} {
		f, err := os.Open("testdata/" + file)
		if err != nil {
			t.Fatal(err)
		}
		meta, err := jsonschema.UnmarshalJSON(f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		delete(meta.(map[string]any), "$schema")
		if err := c.AddResource(id, meta); err != nil {
			t.Fatal(err)
		}
	}
	// Its reference to the other has no slash at the end.
	if err := c.AddResource("https://meta.json-schema.tools", map[string]any{"$ref": "https://meta.json-schema.tools/"}); err != nil {
		t.Fatal(err)
	}
	sch, err := c.Compile("https://meta.open-rpc.org/")
	if err != nil {
		t.Fatal(err)
	}
	if err := sch.Validate(doc); err != nil {
		t.Errorf("the document isn't valid OpenRPC:\n%v", err)
	}
	// The meta-schema is in force: a document without its `info` isn't valid.
	delete(doc.(map[string]any), "info")
	if sch.Validate(doc) == nil {
		t.Error("the meta-schema accepts a document without info")
	}
}

func httpsClient(cert *x509.Certificate) *http.Client {
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	return &http.Client{Transport: bearer{&http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool}}}}
}
