package httphost_test

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/bridge/httphost"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/internal/parcels"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// sensor is a second facet, whose streams fail: after an item, and before one.
func sensor() *nd.Facet {
	b := nd.NewFacet("acme.sensor", "1.0.0")
	reading := b.Struct("Reading", nd.Field("n", nd.Uint))
	svc := b.Service("sensor")
	svc.Method("readings", nd.Unit, nd.Stream(reading), func(ctx context.Context, c *session.ServerCall) (any, error) {
		if err := c.Send(ctx, value.Struct{0: uint64(1)}); err != nil {
			return nil, err
		}
		return nil, &session.Error{Code: status.Unavailable, Message: "sensor offline"}
	})
	svc.Method("broken", nd.Unit, nd.Stream(reading), func(ctx context.Context, c *session.ServerCall) (any, error) {
		return nil, &session.Error{Code: status.NotReady, Message: "warming up"}
	})
	// Byte methods: an upload with a name beside its bytes, a download and
	// one whose download fails before its first byte.
	snapshot := b.Struct("Snapshot", nd.Field("name", nd.String), nd.Field("data", nd.ByteStream()))
	svc.Method("saveSnapshot", snapshot, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		st := in.(value.Struct)
		data, err := io.ReadAll(c.Reader(uint64(st[1].(value.Token))))
		return fmt.Sprintf("%s:%s", st[0], data), err
	})
	svc.Method("exportReadings", nd.Uint, nd.ByteStream(), func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil {
			return nil, err
		}
		return nil, c.Writer(ctx, 0).WriteAll([]byte(strings.Repeat("r", int(in.(uint64)))))
	}, nd.Annotate(viewsiface.AnnotationMediaType, cbor.AppendText(nil, "text/csv")))
	svc.Method("exportBroken", nd.Unit, nd.ByteStream(), func(ctx context.Context, c *session.ServerCall) (any, error) {
		return nil, &session.Error{Code: status.NotReady, Message: "warming up"}
	})
	// A download beside a name, whose bytes are left out where its input is
	// false.
	archive := b.Struct("Archive", nd.Field("name", nd.String), nd.OptionalField("data", nd.ByteStream()))
	svc.Method("exportArchive", nd.Bool, archive, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, err := c.Input()
		if err != nil || !in.(bool) {
			return value.Struct{0: "Zürich"}, err
		}
		if err := c.Respond(ctx, value.Struct{0: "Zürich", 1: value.Token(1)}); err != nil {
			return nil, err
		}
		return nil, c.Writer(ctx, 1).WriteAll([]byte("zip"))
	})
	return b.MustBuild()
}

// env is a hub with the parcels and sensor nodes, whose HTTP bridge serves
// over a test server. Alice may call both; no one else may call anything.
type env struct {
	hub *hub.Hub
	url string
}

func hosting(rate uint64, forwarded bool) *admin.Hosting {
	return &admin.Hosting{Protocols: []admin.Protocol{admin.HTTP}, AnonymousRate: &rate, TrustForwarded: &forwarded}
}

func newEnv(t *testing.T, hosts *admin.Hosting) *env {
	t.Helper()
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	tickets := &web.Tickets{Key: key, Audience: "test"}
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin", Principal: "user:admin"}},
		Authenticate: hub.TicketAuth(tickets), Anonymous: true, Web: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	snap := h.Admin().Get()
	doc := snap.Config.Clone()
	doc.Host = hosts
	doc.Nodes = map[string]*admin.NodeConfig{}
	for _, id := range []string{"acme.parcels", "acme.sensor"} {
		if err := h.Admin().SetSecret(id+"-cred", []byte(id+"-secret")); err != nil {
			t.Fatal(err)
		}
		doc.Nodes[id] = &admin.NodeConfig{Link: admin.DialIn(id + "-cred")}
		doc.Grants = append(doc.Grants, admin.Grant{Principal: "user:alice", Target: id, Level: admin.LevelUse})
	}
	if _, err := h.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	for id, f := range map[string]*nd.Facet{"acme.parcels": parcels.Facet(), "acme.sensor": sensor()} {
		n := nd.New(nd.Options{ID: id, Auth: &wire.Auth{Scheme: "link", Credentials: cbor.AppendText(nil, id+"-secret")}})
		if _, err := n.Add(context.Background(), f); err != nil {
			t.Fatal(err)
		}
		cc, sc := mem.Pipe(mem.Options{})
		go h.ServeConn(context.Background(), sc)
		if err := n.Connect(context.Background(), cc, true); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(n.Close)
	}
	auth := &web.StaticTokens{Tokens: []web.StaticToken{{Token: "alice", Principal: "user:alice"}}}
	hosted := host.New(host.Options{Hub: h, Auth: auth, Tickets: tickets, Anonymous: true})
	t.Cleanup(hosted.Close)
	mux := http.NewServeMux()
	httphost.New(hosted).Mount(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	e := &env{h, srv.URL}
	if hosts != nil {
		// The nodes' facets reach the hub's views as their links settle.
		testutil.Eventually(t, 10*time.Second, func() bool {
			_, body := e.do(t, "GET", "/sparrow/openapi.json", "alice", nil, "")
			return strings.Contains(body, "acme.sensor/readings") && strings.Contains(body, "acme.parcels/getParcel")
		}, "the hub lists the nodes' facets")
	}
	return e
}

// do makes a request and returns the response and its body.
func (e *env) do(t *testing.T, method, path, token string, header map[string]string, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest(method, e.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

// jsonOf decodes a JSON text.
func jsonOf(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("not JSON: %q: %v", s, err)
	}
	return v
}

// problemOf checks a problem+json answer and returns its object.
func problemOf(t *testing.T, resp *http.Response, body string, status int, code string) map[string]any {
	t.Helper()
	if resp.StatusCode != status || resp.Header.Get("Content-Type") != "application/problem+json" {
		t.Fatalf("got %d %s, want %d problem+json: %s", resp.StatusCode, resp.Header.Get("Content-Type"), status, body)
	}
	p := jsonOf(t, body).(map[string]any)
	if p["type"] != "about:blank" || int(p["status"].(float64)) != status || p["code"] != code || p["title"] != http.StatusText(status) {
		t.Fatalf("problem %v, want status %d code %s", p, status, code)
	}
	return p
}

// The canonical cases of sparrow.bridges.cases over HTTP.
func TestParcelsCases(t *testing.T) {
	t.Parallel()
	e := newEnv(t, hosting(60, false))
	const parcel = `{"id": "p_1042", "state": "in_transit", "weightGrams": 1250, "address": {"street": "1 Main St", "city": "Springfield"}}`
	const v1 = "/sparrow/http/acme.parcels/v1"
	for _, tc := range []struct {
		name, method, path, body string
		header                   map[string]string
		status                   int
		want                     string // JSON, or "" for no body
	}{
		{"annotated route", "GET", v1 + "/parcels/p_1042", "", map[string]string{"Tenant": "acme"}, 200, parcel},
		{"default route", "POST", "/sparrow/call/acme.parcels/getParcel", `{"id": "p_1042"}`, nil, 200, parcel},
		{"default route by service name", "POST", "/sparrow/call/acme.parcels/parcels.getParcel", `{"id": "p_1042"}`, nil, 200, parcel},
		{"default route at the facet's root", "POST", "/sparrow/http/acme.parcels/sparrow/call/acme.parcels/getParcel", `{"id": "p_1042"}`, nil, 200, parcel},
		{"the body is the sole struct field", "POST", v1 + "/parcels", `{"address": {"street": "1 Main St", "city": "Springfield"}}`, nil, 201, `{"id": "l_7", "service": "standard"}`},
		{"unit-free notification", "POST", "/sparrow/call/acme.parcels/acknowledge", `{"id": "p_1042"}`, nil, 202, ""},
		{"a client stream from NDJSON", "POST", "/sparrow/call/acme.parcels/uploadScans", "{\"code\": \"a\"}\n{\"code\": \"b\"}\n", nil, 200, `{"accepted": 2}`},
		{"a client stream from an array", "POST", "/sparrow/call/acme.parcels/uploadScans", `[{"code": "a"}, {"code": "b"}, {"code": "c"}]`, nil, 200, `{"accepted": 3}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := e.do(t, tc.method, tc.path, "alice", tc.header, tc.body)
			if resp.StatusCode != tc.status {
				t.Fatalf("status %d, want %d: %s", resp.StatusCode, tc.status, body)
			}
			if tc.want == "" {
				if body != "" {
					t.Fatalf("body %q, want none", body)
				}
				return
			}
			if got, want := jsonOf(t, body), jsonOf(t, tc.want); !reflect.DeepEqual(got, want) {
				t.Fatalf("body %v, want %v", got, want)
			}
		})
	}

	t.Run("raw bytes", func(t *testing.T) {
		resp, body := e.do(t, "GET", v1+"/labels/l_1/image", "alice", nil, "")
		if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "image/png" || body != "\x89PNG" {
			t.Fatalf("%d %s %q", resp.StatusCode, resp.Header.Get("Content-Type"), body)
		}
	})
	t.Run("error with details", func(t *testing.T) {
		resp, body := e.do(t, "GET", v1+"/parcels/p_0000", "alice", nil, "")
		p := problemOf(t, resp, body, 404, "not_found")
		details := p["details"].(map[string]any)
		td := parcels.Facet().Def.Types
		var id float64
		for _, d := range td {
			if d.Name == "ParcelNotFound" {
				id = float64(d.ID)
			}
		}
		if p["detail"] != "No parcel has the id p_0000." || details["type"] != id || !reflect.DeepEqual(details["value"], map[string]any{"id": "p_0000"}) {
			t.Fatalf("problem %v", p)
		}
	})
	t.Run("error of the facet's own", func(t *testing.T) {
		resp, body := e.do(t, "POST", v1+"/parcels", "alice", nil, `{"address": {"street": "9 Void", "city": "Nowhere"}}`)
		p := problemOf(t, resp, body, 422, "InvalidAddress")
		if _, has := p["details"]; has {
			t.Fatalf("details of an error that has none: %v", p)
		}
	})
	t.Run("a method HTTP doesn't carry", func(t *testing.T) {
		resp, body := e.do(t, "POST", "/sparrow/call/acme.parcels/navigate", "alice", nil, "")
		problemOf(t, resp, body, 501, "unimplemented")
	})
	t.Run("a server stream as NDJSON and as events", func(t *testing.T) {
		resp, body := e.do(t, "GET", v1+"/parcels/p_1042/events", "alice", nil, "")
		if resp.Header.Get("Content-Type") != "application/x-ndjson" {
			t.Fatalf("content type %s", resp.Header.Get("Content-Type"))
		}
		var lines []string
		for sc := bufio.NewScanner(strings.NewReader(body)); sc.Scan(); {
			lines = append(lines, sc.Text())
		}
		if len(lines) != 3 || jsonOf(t, lines[0]).(map[string]any)["what"] != "picked up" {
			t.Fatalf("lines %q", lines)
		}
		resp, body = e.do(t, "GET", v1+"/parcels/p_1042/events", "alice", map[string]string{"Accept": "text/event-stream"}, "")
		events := strings.Split(strings.TrimSpace(body), "\n\n")
		if resp.Header.Get("Content-Type") != "text/event-stream" || len(events) != 3 || !strings.HasPrefix(events[2], "data: {") {
			t.Fatalf("%s %q", resp.Header.Get("Content-Type"), body)
		}
	})
}

// An error that ends a stream is a last line or event, or the whole answer
// where nothing was sent yet (sparrow.bridges.http.host.stream_error).
func TestStreamErrors(t *testing.T) {
	t.Parallel()
	e := newEnv(t, hosting(60, false))
	const call = "/sparrow/call/acme.sensor/"
	resp, body := e.do(t, "POST", call+"readings", "alice", nil, "")
	lines := strings.Split(strings.TrimSpace(body), "\n")
	if resp.StatusCode != 200 || len(lines) != 2 || lines[0] != `{"n":1}` {
		t.Fatalf("%d %q", resp.StatusCode, body)
	}
	last := jsonOf(t, lines[1]).(map[string]any)["error"].(map[string]any)
	if last["code"] != "unavailable" || last["status"] != float64(503) || last["detail"] != "sensor offline" {
		t.Fatalf("last line %v", last)
	}
	_, body = e.do(t, "POST", call+"readings", "alice", map[string]string{"Accept": "text/event-stream"}, "")
	if !strings.Contains(body, "data: {\"n\":1}\n\nevent: error\ndata: {") || !strings.Contains(body, "sensor offline") {
		t.Fatalf("events %q", body)
	}
	resp, body = e.do(t, "POST", call+"broken", "alice", nil, "")
	problemOf(t, resp, body, 503, "not_ready")
}

// Byte methods on their default routes (sparrow.bridges.http.host.byte_routes).
func TestByteRoutes(t *testing.T) {
	t.Parallel()
	e := newEnv(t, hosting(60, false))
	const call = "/sparrow/call/acme.sensor/"
	octets := map[string]string{"Content-Type": "application/octet-stream"}
	resp, body := e.do(t, "POST", call+"saveSnapshot?input=%7B%22name%22%3A%22north%22%7D", "alice", octets, "0123")
	if resp.StatusCode != 200 || strings.TrimSpace(body) != `"north:0123"` {
		t.Fatalf("upload: %d %q", resp.StatusCode, body)
	}
	resp, body = e.do(t, "POST", call+"saveSnapshot?input=%7B", "alice", octets, "0123")
	problemOf(t, resp, body, 400, "invalid_argument")
	resp, body = e.do(t, "POST", call+"exportReadings", "alice", nil, "5")
	if resp.StatusCode != 200 || resp.Header.Get("Content-Type") != "text/csv" || body != "rrrrr" {
		t.Fatalf("download: %d %s %q", resp.StatusCode, resp.Header.Get("Content-Type"), body)
	}
	resp, body = e.do(t, "POST", call+"exportBroken", "alice", nil, "")
	problemOf(t, resp, body, 503, "not_ready")
	// The rest of a struct's output is a header, with the bytes or with none.
	resp, body = e.do(t, "POST", call+"exportArchive", "alice", nil, "true")
	if resp.StatusCode != 200 || resp.Header.Get("Sparrow-Output") != `{"name":"Z\u00fcrich"}` || body != "zip" {
		t.Fatalf("download of a field: %d %q %q", resp.StatusCode, resp.Header.Get("Sparrow-Output"), body)
	}
	resp, body = e.do(t, "POST", call+"exportArchive", "alice", nil, "false")
	if resp.StatusCode != 204 || resp.Header.Get("Sparrow-Output") != `{"name":"Z\u00fcrich"}` || body != "" {
		t.Fatalf("download of an absent field: %d %q %q", resp.StatusCode, resp.Header.Get("Sparrow-Output"), body)
	}
	// The document says how (sparrow.bridges.http.openapi.openapi_bytes).
	_, body = e.do(t, "GET", "/sparrow/openapi.json", "alice", nil, "")
	paths := jsonOf(t, body).(map[string]any)["paths"].(map[string]any)
	up := paths[call+"saveSnapshot"].(map[string]any)["post"].(map[string]any)
	if up["x-sparrow-upload"] != "data" || up["x-sparrow-input"].(map[string]any)["$ref"] != "#/components/schemas/acme.sensor.Snapshot" ||
		up["requestBody"].(map[string]any)["content"].(map[string]any)["application/octet-stream"] == nil {
		t.Fatalf("upload %v", up)
	}
	down := paths[call+"exportReadings"].(map[string]any)["post"].(map[string]any)
	if down["responses"].(map[string]any)["200"].(map[string]any)["content"].(map[string]any)["text/csv"] == nil {
		t.Fatalf("download %v", down)
	}
	if down["x-sparrow-download"] != "" || down["x-sparrow-output"] != nil {
		t.Fatalf("download %v", down)
	}
	down = paths[call+"exportArchive"].(map[string]any)["post"].(map[string]any)
	header := down["responses"].(map[string]any)["200"].(map[string]any)["headers"].(map[string]any)["Sparrow-Output"].(map[string]any)
	rest := header["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)["properties"].(map[string]any)
	if down["x-sparrow-download"] != "data" || down["x-sparrow-output"].(map[string]any)["$ref"] != "#/components/schemas/acme.sensor.Archive" ||
		rest["name"] == nil || rest["data"] != nil {
		t.Fatalf("download of a field %v", down)
	}
}

func TestRefusals(t *testing.T) {
	t.Parallel()
	e := newEnv(t, hosting(60, false))
	for _, tc := range []struct {
		name, method, path, body string
		header                   map[string]string
		status                   int
		code                     string
	}{
		{"bad input names its path", "POST", "/sparrow/call/acme.parcels/getParcel", `{"id": 5}`, nil, 400, "invalid_argument"},
		{"a member the struct lacks", "POST", "/sparrow/call/acme.parcels/getParcel", `{"id": "p", "extra": 1}`, nil, 400, "invalid_argument"},
		{"not JSON", "POST", "/sparrow/call/acme.parcels/getParcel", `{"id": `, nil, 400, "invalid_argument"},
		{"a verb the default route doesn't take", "GET", "/sparrow/call/acme.parcels/getParcel", "", nil, 405, "unimplemented"},
		{"a content type it doesn't take", "POST", "/sparrow/call/acme.parcels/getParcel", `{"id": "p"}`, map[string]string{"Content-Type": "application/xml"}, 415, "invalid_argument"},
		{"a route no content type takes", "POST", "/sparrow/http/acme.parcels/v1/parcels", `{}`, map[string]string{"Content-Type": "text/csv"}, 415, "invalid_argument"},
		{"a route whose product isn't accepted", "GET", "/sparrow/http/acme.parcels/v1/labels/l_1/image", "", map[string]string{"Accept": "text/html"}, 406, "invalid_argument"},
		{"no such facet", "POST", "/sparrow/call/acme.nothing/getParcel", "", nil, 404, "not_found"},
		{"no such method", "POST", "/sparrow/call/acme.parcels/nothing", "", nil, 404, "not_found"},
		{"no such route", "GET", "/sparrow/http/acme.parcels/v1/nothing", "", nil, 404, "not_found"},
		{"too long a body", "POST", "/sparrow/call/acme.parcels/getParcel", `{"id": "` + strings.Repeat("x", host.MaxBody) + `"}`, nil, 413, "message_too_large"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resp, body := e.do(t, tc.method, tc.path, "alice", tc.header, tc.body)
			p := problemOf(t, resp, body, tc.status, tc.code)
			if tc.name == "bad input names its path" && !strings.Contains(p["detail"].(string), "$.id") {
				t.Fatalf("detail %q names no path", p["detail"])
			}
			if tc.status == 405 && resp.Header.Get("Allow") != "POST" {
				t.Fatalf("Allow %q", resp.Header.Get("Allow"))
			}
		})
	}
}

// A call runs as its caller, who is asked to sign in or not
// (sparrow.bridges.http.calls.sign_in).
func TestSignIn(t *testing.T) {
	t.Parallel()
	e := newEnv(t, hosting(60, false))
	const call = "/sparrow/call/acme.parcels/getParcel"
	resp, body := e.do(t, "POST", call, "", nil, `{"id": "p_1042"}`)
	problemOf(t, resp, body, 404, "not_found") // anonymous, and granted nothing
	resp, body = e.do(t, "POST", call, "wrong", nil, `{"id": "p_1042"}`)
	problemOf(t, resp, body, 401, "unauthenticated")
	if resp.Header.Get("WWW-Authenticate") != "Bearer" {
		t.Fatalf("WWW-Authenticate %q", resp.Header.Get("WWW-Authenticate"))
	}
	if resp, body = e.do(t, "POST", call, "alice", nil, `{"id": "p_1042"}`); resp.StatusCode != 200 {
		t.Fatalf("alice: %d %s", resp.StatusCode, body)
	}

	// On a listener that requires sign-in, anonymous calls are refused.
	mux := http.NewServeMux()
	hosted := host.New(host.Options{Hub: e.hub, Anonymous: true})
	defer hosted.Close()
	httphost.New(hosted).Mount(mux)
	srv := httptest.NewServer(hub.SignInOnly(mux))
	defer srv.Close()
	r, err := http.Post(srv.URL+call, "application/json", strings.NewReader(`{"id": "p_1042"}`))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != 401 || r.Header.Get("WWW-Authenticate") != "Bearer" {
		t.Fatalf("anonymous call on a sign-in listener: %d", r.StatusCode)
	}
}

// Anonymous calls are limited for each source, and a source is the socket's
// unless the document trusts X-Forwarded-For
// (sparrow.bridges.http.calls.anonymous_rate).
func TestAnonymousRate(t *testing.T) {
	t.Parallel()
	for _, forwarded := range []bool{false, true} {
		e := newEnv(t, hosting(2, forwarded))
		call := func(token, xff string) *http.Response {
			resp, _ := e.do(t, "POST", "/sparrow/call/acme.nothing/getParcel", token, map[string]string{"X-Forwarded-For": xff}, "")
			return resp
		}
		for i := 0; i < 2; i++ {
			if resp := call("", "198.51.100.1"); resp.StatusCode != 404 {
				t.Fatalf("anonymous call %d: %d", i+1, resp.StatusCode)
			}
		}
		resp := call("", "198.51.100.1")
		if resp.StatusCode != 429 || resp.Header.Get("Retry-After") != "1" {
			t.Fatalf("the third anonymous call: %d, Retry-After %q", resp.StatusCode, resp.Header.Get("Retry-After"))
		}
		if resp := call("", "198.51.100.2"); (resp.StatusCode == 404) != forwarded {
			t.Fatalf("a call forwarded for another source with trustForwarded %v: %d", forwarded, resp.StatusCode)
		}
		for i := 0; i < 5; i++ {
			if resp := call("alice", "198.51.100.1"); resp.StatusCode != 404 {
				t.Fatalf("signed-in call %d: %d, not limited", i+1, resp.StatusCode)
			}
		}
	}
}

// The document decides what is hosted, at every request
// (sparrow.bridges.configuration.hosting_off).
func TestHostingFollowsTheDocument(t *testing.T) {
	t.Parallel()
	e := newEnv(t, nil)
	const call = "/sparrow/call/acme.parcels/getParcel"
	for _, path := range []string{call, "/sparrow/openapi.json", "/sparrow/http/acme.parcels/v1/parcels/p_1042"} {
		if resp, _ := e.do(t, "POST", path, "alice", nil, `{"id": "p_1042"}`); resp.StatusCode != 404 || resp.Header.Get("Content-Type") == "application/problem+json" {
			t.Fatalf("%s with nothing hosted: %d", path, resp.StatusCode)
		}
	}
	commit := func(h *admin.Hosting) {
		t.Helper()
		snap := e.hub.Admin().Get()
		doc := snap.Config.Clone()
		doc.Host = h
		if _, err := e.hub.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
			t.Fatal(err)
		}
	}
	commit(hosting(60, false))
	testutil.Eventually(t, 10*time.Second, func() bool {
		resp, _ := e.do(t, "POST", call, "alice", nil, `{"id": "p_1042"}`)
		return resp.StatusCode == 200
	}, "the call is served once the document hosts http")
	commit(nil)
	if resp, _ := e.do(t, "POST", call, "alice", nil, `{"id": "p_1042"}`); resp.StatusCode != 404 {
		t.Fatalf("after the document stops hosting: %d", resp.StatusCode)
	}
}

// The OpenAPI document lists what its caller may call
// (sparrow.bridges.http.openapi).
func TestOpenAPI(t *testing.T) {
	t.Parallel()
	e := newEnv(t, hosting(60, false))
	resp, body := e.do(t, "GET", "/sparrow/openapi.json", "alice", nil, "")
	if resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "private, no-cache" {
		t.Fatalf("%d, Cache-Control %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	doc := jsonOf(t, body).(map[string]any)
	if doc["openapi"] != "3.1.0" {
		t.Fatalf("openapi %v", doc["openapi"])
	}
	// Each method HTTP carries is an operation of its default route, and of
	// its own route besides where it has one.
	ids := map[string]bool{}
	paths := doc["paths"].(map[string]any)
	for _, item := range paths {
		for _, op := range item.(map[string]any) {
			if id := op.(map[string]any)["operationId"].(string); strings.HasPrefix(id, "acme.") {
				ids[id] = true
			} else if !strings.HasPrefix(id, "sparrow.") {
				t.Fatalf("operation %s of no facet the hub lists", id)
			}
		}
	}
	want := []string{"acme.parcels/getParcel", "acme.parcels/getParcel/http", "acme.parcels/createLabel", "acme.parcels/createLabel/http",
		"acme.parcels/watchParcel", "acme.parcels/watchParcel/http", "acme.parcels/uploadScans", "acme.parcels/labelImage",
		"acme.parcels/labelImage/http", "acme.parcels/acknowledge", "acme.sensor/readings", "acme.sensor/broken",
		"acme.sensor/saveSnapshot", "acme.sensor/exportReadings", "acme.sensor/exportBroken", "acme.sensor/exportArchive"}
	if len(ids) != len(want) {
		t.Fatalf("operations %v, want %v", ids, want)
	}
	for _, id := range want {
		if !ids[id] {
			t.Fatalf("no operation %s in %v", id, ids)
		}
	}
	get := paths["/sparrow/http/acme.parcels/v1/parcels/{id}"].(map[string]any)["get"].(map[string]any)
	if get["summary"] != "Get parcel" || len(get["parameters"].([]any)) != 2 {
		t.Fatalf("getParcel route: %v", get)
	}
	create := paths["/sparrow/http/acme.parcels/v1/parcels"].(map[string]any)["post"].(map[string]any)["responses"].(map[string]any)
	for _, st := range []string{"201", "422", "default"} {
		if create[st] == nil {
			t.Fatalf("createLabel has no %s response: %v", st, create)
		}
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	props := schemas["acme.parcels.Parcel"].(map[string]any)["properties"].(map[string]any)
	if props["weightGrams"] == nil {
		t.Fatalf("the Parcel schema has the HTTP names: %v", props)
	}
	// A view names methods and types by id, which the document carries
	// (sparrow.bridges.http.openapi.openapi_ids).
	def := parcels.Facet().Def
	method, err := nd.MethodByName(&def, "getParcel")
	if err != nil {
		t.Fatal(err)
	}
	call := paths["/sparrow/call/acme.parcels/getParcel"].(map[string]any)["post"].(map[string]any)
	if call["x-sparrow-method"] != float64(method.ID) || call["x-sparrow-service"] != def.Services[0].Name {
		t.Fatalf("the MethodId and service of getParcel are %v and %v, not %d and %s", call["x-sparrow-method"], call["x-sparrow-service"], method.ID, def.Services[0].Name)
	}
	parcel := schemas["acme.parcels.Parcel"].(map[string]any)
	names := value.NewJSON(&def, value.HTTPAnnotation)
	for i := range def.Types {
		if td := &def.Types[i]; td.Name == "Parcel" {
			tags := parcel["x-sparrow-tags"].(map[string]any)
			for j := range td.Fields {
				if fd := &td.Fields[j]; tags[names.FieldName(td, fd)] != float64(fd.Tag) {
					t.Fatalf("the tag of %s is %v: %v", fd.Name, tags[names.FieldName(td, fd)], tags)
				}
			}
			if parcel["x-sparrow-type"] != float64(td.ID) {
				t.Fatalf("the TypeId of Parcel is %v, not %d", parcel["x-sparrow-type"], td.ID)
			}
		}
	}

	// Anonymous callers are granted nothing, so they see no facet.
	_, body = e.do(t, "GET", "/sparrow/openapi.json", "", nil, "")
	for path := range jsonOf(t, body).(map[string]any)["paths"].(map[string]any) {
		if strings.Contains(path, "acme.") {
			t.Fatalf("an anonymous document lists %s", path)
		}
	}
	resp, body = e.do(t, "POST", "/sparrow/openapi.json", "alice", nil, "")
	problemOf(t, resp, body, 405, "unimplemented")
}

// The document carries what a renderer lists a facet by and finds its views
// with: its version, title and icon, the names of its views, the methods that
// are idempotent and the titles of enum values
// (sparrow.bridges.http.openapi.openapi_facet, openapi_view_names,
// openapi_idempotent and openapi_enum_titles).
func TestOpenAPIForRenderers(t *testing.T) {
	t.Parallel()
	text := func(s string) []byte {
		b, err := cbor.Encode(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	views, err := viewsiface.AuthoredAnnotation(map[string]*viewsiface.View{"": {}, "track": {}, "audit": {}})
	if err != nil {
		t.Fatal(err)
	}
	crates := nd.NewFacet("acme.crates", "2.1.0").Annotation("sparrow.title", text("Crates")).Annotation("sparrow.icon", text("package")).
		Annotation("sparrow.category", text("Shipping")).Annotation(viewsiface.Annotation, views)
	state, sigils := crates.Enum("State", "packed", "on_the_way")
	svc := crates.Service("crates")
	svc.Method("get", nd.Unit, state, nil, nd.Idempotent())
	svc.Method("send", nd.Unit, nd.Unit, nil)
	plain := nd.NewFacet("acme.plain", "1.0.0")
	plain.Service("plain").Method("ping", nd.Unit, nd.Unit, nil)
	own := nd.NewFacet("acme.own", "1.0.0").Annotation(viewsiface.Annotation, views)
	own.Service("own").Method("ping", nd.Unit, nd.Unit, nil)
	// A facet with nothing to draw and one of the hub's own are left out of
	// the facets to open (sparrow.views.rendering.finding.client_facet).
	pipe := nd.NewFacet("acme.pipe", "1.0.0")
	pipe.Service("pipe").Method("feed", nd.Stream(nd.Uint), nd.Unit, nil)
	nodes := nd.NewFacet("sparrow.nodes", "1.0.0")
	nodes.Service("nodes").Method("offline", nd.Unit, nd.List(nd.String), nil, nd.Idempotent())

	build := func(b *nd.FacetBuilder, edit func(*schema.Facet)) schema.Facet {
		f := b.MustBuild().Def
		if edit != nil {
			edit(&f)
		}
		return f
	}
	sc := (&schema.Schema{Format: schema.Format, Name: "hub", Annotations: schema.Annotations{}, Facets: []schema.Facet{
		build(crates, func(f *schema.Facet) {
			f.Implements = []byte{9, 9}
			for i := range f.Sigils {
				if f.Sigils[i].ID == sigils["on_the_way"] {
					f.Sigils[i].Annotations["sparrow.title"] = text("On the way")
				}
			}
		}),
		build(plain, nil),
		build(own, func(f *schema.Facet) { f.Implements = viewsiface.InterfaceHash() }),
		build(pipe, nil),
		build(nodes, nil),
	}}).Canonical()
	ifaces := cbor.AppendBytes(cbor.AppendMapHead(nil, 1), []byte{9, 9})
	sc.Annotations["sparrow.interfaces"] = cbor.AppendText(cbor.AppendText(cbor.AppendArrayHead(ifaces, 2), "acme.crate"), "1.0.0")

	doc := httphost.OpenAPI(sc, false, func(f *schema.Facet) []string {
		if f.Name == "acme.crates" {
			return []string{"track", "summary", ""} // "track" is in the annotation too
		}
		return nil
	}, func(f *schema.Facet) []viewsiface.Code {
		if f.Name != "acme.plain" {
			return nil
		}
		return []viewsiface.Code{
			{Entry: assets.Entry{Hash: []byte{1, 0xfb}, Kind: viewsiface.WebKind, MediaType: viewsiface.WebMediaType, Size: 9, Name: "board"}},
			{Entry: assets.Entry{Hash: []byte{1, 2}, Kind: viewsiface.ModuleKind, MediaType: viewsiface.ModuleMedia, Size: 4}, Hosts: []string{"vscode"}},
		}
	})
	b, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	doc = jsonOf(t, string(b)).(map[string]any)
	tags := map[string]map[string]any{}
	for _, tag := range doc["tags"].([]any) {
		tags[tag.(map[string]any)["name"].(string)] = tag.(map[string]any)
	}
	if got, want := tags["acme.crates"], map[string]any{"name": "acme.crates", "x-sparrow-version": "2.1.0", "x-sparrow-title": "Crates",
		"x-sparrow-icon": "package", "x-sparrow-category": "Shipping", "x-sparrow-views": []any{"audit", "summary", "track"}, "x-sparrow-interface": "acme.crate"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("the tag of acme.crates is %v, want %v", got, want)
	}
	if got, want := tags["acme.plain"], map[string]any{"name": "acme.plain", "x-sparrow-version": "1.0.0", "x-sparrow-title": "acme.plain", "x-sparrow-code": []any{
		map[string]any{"kind": "sparrow.web", "name": "board", "hash": "Afs", "mediaType": "text/html", "size": 9.0},
		map[string]any{"kind": "sparrow.module", "hash": "AQI", "mediaType": "text/javascript", "size": 4.0, "hosts": []any{"vscode"}},
	}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("the tag of a facet with no descriptions and code is %v, want %v", got, want)
	}
	if got, want := tags["acme.own"], map[string]any{"name": "acme.own", "x-sparrow-version": "1.0.0", "x-sparrow-title": "acme.own", "x-sparrow-own-views": true}; !reflect.DeepEqual(got, want) {
		t.Fatalf("the tag of a facet that builds its own views is %v, want %v", got, want)
	}
	for _, name := range []string{"acme.pipe", "sparrow.nodes"} {
		if tags[name]["x-sparrow-unlisted"] != true {
			t.Fatalf("the tag of %s is %v, want it unlisted", name, tags[name])
		}
	}
	paths := doc["paths"].(map[string]any)
	for path, want := range map[string]any{"/sparrow/call/acme.crates/get": true, "/sparrow/call/acme.crates/send": nil} {
		if got := paths[path].(map[string]any)["post"].(map[string]any)["x-sparrow-idempotent"]; got != want {
			t.Fatalf("x-sparrow-idempotent of %s is %v, want %v", path, got, want)
		}
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	if got, want := schemas["acme.crates.State"].(map[string]any)["x-sparrow-titles"], map[string]any{"on_the_way": "On the way"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("the titles of State are %v, want %v", got, want)
	}
}

// The document carries the meanings a renderer draws by, and the views the
// hub derives for a facet's things
// (sparrow.bridges.http.openapi.openapi_semantics and openapi_view_names).
func TestOpenAPISemantics(t *testing.T) {
	t.Parallel()
	text := func(s string) []byte {
		b, err := cbor.Encode(s)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	b := nd.NewFacet("acme.notes", "1.0.0")
	noteID := b.Alias("NoteId", nd.String)
	state, sigils := b.Enum("NoteState", "open", "failed")
	userID := b.Alias("UserId", nd.String)
	member := b.Alias("Member", nd.String)
	principal := b.Union("Principal", nd.Field("user", userID), nd.Field("group", nd.String))
	note := b.Struct("Note", nd.Field("id", noteID), nd.Field("title", nd.String), nd.Field("size", nd.Int), nd.Field("state", state), nd.Field("owner", userID),
		nd.Field("watcher", member), nd.Field("reader", principal))
	svc := b.Service("notes")
	svc.Method("listNotes", nd.Unit, nd.List(note), nil, nd.Idempotent())
	svc.Method("getNote", b.Struct("GetNote", nd.Field("id", noteID)), note, nil, nd.Idempotent())
	svc.Method("deleteNote", b.Struct("DeleteNote", nd.Field("id", noteID)), nd.Unit, nil)
	f := b.MustBuild().Def
	for i := range f.Sigils {
		if f.Sigils[i].ID == sigils["failed"] {
			f.Sigils[i].Annotations["sparrow.tone"] = text("critical")
			f.Sigils[i].Annotations["sparrow.icon"] = text("circle-alert")
		}
	}
	for i := range f.Types {
		td := &f.Types[i]
		if td.Name == "UserId" {
			td.Annotations[viewsiface.AnnotationRef], _ = cbor.Encode(map[string]any{"facet": "acme.users", "view": "user"})
		}
		if td.Name == "Member" {
			td.Annotations[viewsiface.AnnotationRef], _ = cbor.Encode([]any{
				map[string]any{"facet": "acme.users", "view": "user", "prefix": "user:"},
				map[string]any{"facet": "acme.groups", "view": "group", "prefix": "group:"},
			})
		}
		if td.Name == "Principal" {
			td.Fields[1].Annotations[viewsiface.AnnotationRef], _ = cbor.Encode(map[string]any{"facet": "acme.groups", "view": "group"})
		}
		if td.Name == "Note" {
			td.Annotations["sparrow.icon"] = text("notebook")
			for j := range td.Fields {
				if td.Fields[j].Name == "size" {
					td.Fields[j].Annotations["sparrow.unit"] = text("By")
				}
			}
		}
	}
	for i := range f.Services[0].Methods {
		if m := &f.Services[0].Methods[i]; m.Name == "getNote" {
			m.Annotations["sparrow.icon"] = text("file")
		}
	}
	sc := (&schema.Schema{Format: schema.Format, Name: "hub", Annotations: schema.Annotations{}, Facets: []schema.Facet{f}}).Canonical()
	b2, err := json.Marshal(httphost.OpenAPI(sc, false, nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	doc := jsonOf(t, string(b2)).(map[string]any)
	if got := doc["tags"].([]any)[0].(map[string]any)["x-sparrow-views"]; !reflect.DeepEqual(got, []any{"note"}) {
		t.Errorf("the views of acme.notes are %v, want [note]", got)
	}
	schemas := doc["components"].(map[string]any)["schemas"].(map[string]any)
	n := schemas["acme.notes.Note"].(map[string]any)
	props := n["properties"].(map[string]any)
	for name, want := range map[string]string{"id": "id", "title": "title"} {
		if got := props[name].(map[string]any)["x-sparrow-role"]; got != want {
			t.Errorf("the role of %s is %v, want %s", name, got, want)
		}
	}
	if props["size"].(map[string]any)["x-sparrow-unit"] != "By" || props["size"].(map[string]any)["x-sparrow-role"] != nil {
		t.Errorf("size is %v", props["size"])
	}
	ref := map[string]any{"facet": "acme.users", "view": "user"}
	if got := props["owner"].(map[string]any)["x-sparrow-ref"]; !reflect.DeepEqual(got, ref) {
		t.Errorf("the ref of owner is %v", got)
	}
	if got := schemas["acme.notes.UserId"].(map[string]any)["x-sparrow-ref"]; !reflect.DeepEqual(got, ref) {
		t.Errorf("the ref of UserId is %v", got)
	}
	members := []any{map[string]any{"facet": "acme.users", "view": "user", "prefix": "user:"}, map[string]any{"facet": "acme.groups", "view": "group", "prefix": "group:"}}
	if got := schemas["acme.notes.Member"].(map[string]any)["x-sparrow-ref"]; !reflect.DeepEqual(got, members) {
		t.Errorf("the refs of Member are %v", got)
	}
	variants := schemas["acme.notes.Principal"].(map[string]any)["oneOf"].([]any)
	for i, want := range []any{ref, map[string]any{"facet": "acme.groups", "view": "group"}} {
		for _, p := range variants[i].(map[string]any)["properties"].(map[string]any) {
			if got := p.(map[string]any)["x-sparrow-ref"]; !reflect.DeepEqual(got, want) {
				t.Errorf("the ref of variant %d is %v, want %v", i, got, want)
			}
		}
	}
	if n["x-sparrow-icon"] != "notebook" {
		t.Errorf("the icon of Note is %v", n["x-sparrow-icon"])
	}
	st := schemas["acme.notes.NoteState"].(map[string]any)
	if !reflect.DeepEqual(st["x-sparrow-tones"], map[string]any{"failed": "critical"}) || !reflect.DeepEqual(st["x-sparrow-icons"], map[string]any{"failed": "circle-alert"}) {
		t.Errorf("NoteState is %v", st)
	}
	paths := doc["paths"].(map[string]any)
	for path, want := range map[string][2]any{"listNotes": {"read", nil}, "getNote": {"read", "file"}, "deleteNote": {"delete", nil}} {
		op := paths["/sparrow/call/acme.notes/"+path].(map[string]any)["post"].(map[string]any)
		if op["x-sparrow-effect"] != want[0] || op["x-sparrow-icon"] != want[1] {
			t.Errorf("%s: effect %v and icon %v, want %v", path, op["x-sparrow-effect"], op["x-sparrow-icon"], want)
		}
	}
}

// Two services of a facet with a method of one name: each operation's id,
// like its route, names the service, and no two operations share an id
// (sparrow.bridges.http.openapi.openapi_document).
func TestOpenAPIOperationIds(t *testing.T) {
	t.Parallel()
	b := nd.NewFacet("acme.desk", "1.0.0")
	sessions, files := b.Service("Sessions"), b.Service("Files")
	sessions.Method("open", nd.Unit, nd.Unit, nil)
	sessions.Method("list", nd.Unit, nd.List(nd.String), nil, nd.Idempotent())
	files.Method("list", nd.Unit, nd.List(nd.String), nil, nd.Idempotent())
	files.Method("read", nd.String, nd.String, nil, nd.Idempotent())
	sc := (&schema.Schema{Format: schema.Format, Name: "hub", Annotations: schema.Annotations{}, Facets: []schema.Facet{b.MustBuild().Def}}).Canonical()
	raw, err := json.Marshal(httphost.OpenAPI(sc, false, nil, nil))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string][2]any{}
	for path, item := range jsonOf(t, string(raw)).(map[string]any)["paths"].(map[string]any) {
		op := item.(map[string]any)["post"].(map[string]any)
		got[op["operationId"].(string)] = [2]any{path, op["x-sparrow-service"]}
	}
	want := map[string][2]any{
		"acme.desk/open":          {"/sparrow/call/acme.desk/open", "Sessions"},
		"acme.desk/Sessions.list": {"/sparrow/call/acme.desk/Sessions.list", "Sessions"},
		"acme.desk/Files.list":    {"/sparrow/call/acme.desk/Files.list", "Files"},
		"acme.desk/read":          {"/sparrow/call/acme.desk/read", "Files"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("operations %v, want %v", got, want)
	}
}
