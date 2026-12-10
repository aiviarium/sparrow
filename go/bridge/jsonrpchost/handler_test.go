package jsonrpchost_test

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
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/bridge/jsonrpchost"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/internal/parcels"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

type obj = map[string]any

// env is a hub with the parcels node, whose JSON-RPC bridge serves over a
// test server. Alice may call the facet; no one else may.
type env struct {
	hub     *hub.Hub
	tickets *web.Tickets
	url     string
}

func newEnv(t *testing.T, protocols []admin.Protocol, anonymous bool) *env {
	t.Helper()
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	tickets := &web.Tickets{Key: key, Audience: "test"}
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin", Principal: "user:admin"}},
		Authenticate: hub.TicketAuth(tickets), Anonymous: anonymous, Web: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	snap := h.Admin().Get()
	doc := snap.Config.Clone()
	doc.Host = &admin.Hosting{Protocols: protocols}
	if err := h.Admin().SetSecret("parcels-cred", []byte("parcels-secret")); err != nil {
		t.Fatal(err)
	}
	doc.Nodes = map[string]*admin.NodeConfig{"acme.parcels": {Link: admin.DialIn("parcels-cred")}}
	doc.Grants = append(doc.Grants, admin.Grant{Principal: "user:alice", Target: "acme.parcels", Level: admin.LevelUse})
	if _, err := h.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	n := nd.New(nd.Options{ID: "acme.parcels", Auth: &wire.Auth{Scheme: "link", Credentials: cbor.AppendText(nil, "parcels-secret")}})
	if _, err := n.Add(context.Background(), parcels.Facet()); err != nil {
		t.Fatal(err)
	}
	cc, sc := mem.Pipe(mem.Options{})
	go h.ServeConn(context.Background(), sc)
	if err := n.Connect(context.Background(), cc, true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)

	auth := &web.StaticTokens{Tokens: []web.StaticToken{{Token: "alice", Principal: "user:alice"}, {Token: "bob", Principal: "user:bob"}}}
	hosted := host.New(host.Options{Hub: h, Auth: auth, Tickets: tickets, Anonymous: anonymous})
	t.Cleanup(hosted.Close)
	mux := http.NewServeMux()
	jsonrpchost.New(hosted, nil).Mount(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	e := &env{h, tickets, srv.URL}
	if slices.Contains(protocols, admin.JSONRPC) {
		e.listed(t)
	}
	return e
}

// listed waits until the hub lists the node's facet, as its link settles.
func (e *env) listed(t *testing.T) {
	t.Helper()
	testutil.Eventually(t, 10*time.Second, func() bool {
		_, body := e.post(t, "/sparrow/jsonrpc", "alice", `{"jsonrpc": "2.0", "id": 1, "method": "rpc.discover"}`)
		return strings.Contains(body, "acme.parcels/parcels.get")
	}, "the hub lists the node's facet")
}

var jsonrpcOnly = []admin.Protocol{admin.JSONRPC}

// post makes a POST of a message and returns the response and its body.
func (e *env) post(t *testing.T, path, token, body string) (*http.Response, string) {
	t.Helper()
	req, err := http.NewRequest("POST", e.url+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, string(b)
}

func jsonOf(t *testing.T, s string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		t.Fatalf("not JSON: %q: %v", s, err)
	}
	return v
}

// answer posts a message as alice and returns the response as JSON.
func (e *env) answer(t *testing.T, path, body string) any {
	t.Helper()
	resp, text := e.post(t, path, "alice", body)
	if resp.StatusCode != 200 {
		t.Fatalf("%d: %s", resp.StatusCode, text)
	}
	return jsonOf(t, text)
}

func request(id int, method, params string) string {
	return fmt.Sprintf(`{"jsonrpc": "2.0", "id": %d, "method": %q, "params": %s}`, id, method, params)
}

const parcel = `{"id": "p_1042", "state": "in_transit", "weight_grams": 1250, "address": {"street": "1 Main St", "city": "Springfield"}}`

// The canonical cases of sparrow.bridges.cases over JSON-RPC.
func TestParcelsCases(t *testing.T) {
	t.Parallel()
	e := newEnv(t, jsonrpcOnly, true)
	for _, tc := range []struct {
		name, path, method, params string
		result                     string // JSON of the result
		code                       int    // or the code of the error
		data                       string // JSON of the error's data
	}{
		{"a method named by its annotation, at the facet's endpoint", "/sparrow/jsonrpc/acme.parcels", "parcels.get", `{"id": "p_1042"}`, parcel, 0, ""},
		{"a method of the hub-wide endpoint", "/sparrow/jsonrpc", "acme.parcels/parcels.get", `{"id": "p_1042"}`, parcel, 0, ""},
		{"an error with details", "/sparrow/jsonrpc/acme.parcels", "parcels.get", `{"id": "p_0000"}`, "", -32004,
			`{"id": "parcels.ParcelNotFound", "details": {"id": "p_0000"}}`},
		{"an error of the facet's own", "/sparrow/jsonrpc", "acme.parcels/createLabel", `{"request": {"address": {"street": "9 Void", "city": "Nowhere"}}}`, "", -32010,
			`{"id": "InvalidAddress"}`},
		{"a method named by its own name", "/sparrow/jsonrpc/acme.parcels", "createLabel", `{"request": {"address": {"street": "1 Main St", "city": "Springfield"}}}`,
			`{"id": "l_7", "service": "standard"}`, 0, ""},
		{"a server stream isn't carried", "/sparrow/jsonrpc/acme.parcels", "watchParcel", `{"id": "p_1042"}`, "", -32601, ""},
		{"a client stream isn't carried", "/sparrow/jsonrpc", "acme.parcels/uploadScans", `[]`, "", -32601, ""},
		{"a bidi stream isn't carried", "/sparrow/jsonrpc", "acme.parcels/navigate", `[]`, "", -32601, ""},
		{"a method by its Sparrow name once it is named", "/sparrow/jsonrpc/acme.parcels", "getParcel", `{"id": "p_1042"}`, "", -32601, ""},
		{"a method of no facet", "/sparrow/jsonrpc", "acme.nothing/get", `{}`, "", -32601, ""},
		{"a method without its facet", "/sparrow/jsonrpc", "parcels.get", `{"id": "p_1042"}`, "", -32601, ""},
		{"a member the input lacks", "/sparrow/jsonrpc/acme.parcels", "parcels.get", `{"id": "p", "extra": 1}`, "", -32602, ""},
		{"a value of the wrong type", "/sparrow/jsonrpc/acme.parcels", "parcels.get", `{"id": 5}`, "", -32602, ""},
		{"params that aren't an object", "/sparrow/jsonrpc/acme.parcels", "parcels.get", `["p_1042"]`, "", -32602, ""},
		{"a notification method asked with an id", "/sparrow/jsonrpc/acme.parcels", "acknowledge", `{"id": "p_1042"}`, "null", 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := e.answer(t, tc.path, request(7, tc.method, tc.params)).(obj)
			if got["jsonrpc"] != "2.0" || got["id"] != float64(7) {
				t.Fatalf("response %v", got)
			}
			if tc.code == 0 {
				if want := jsonOf(t, tc.result); !reflect.DeepEqual(got["result"], want) || got["error"] != nil {
					t.Fatalf("response %v, want result %v", got, want)
				}
				return
			}
			errObj, _ := got["error"].(obj)
			if _, has := got["result"]; has || errObj == nil || errObj["code"] != float64(tc.code) {
				t.Fatalf("response %v, want error %d", got, tc.code)
			}
			if tc.data != "" && !reflect.DeepEqual(errObj["data"], jsonOf(t, tc.data)) {
				t.Fatalf("error %v, want data %s", errObj, tc.data)
			}
		})
	}

	t.Run("the message of an error", func(t *testing.T) {
		got := e.answer(t, "/sparrow/jsonrpc/acme.parcels", request(1, "parcels.get", `{"id": "p_0000"}`)).(obj)
		if got["error"].(obj)["message"] != "No parcel has the id p_0000." {
			t.Fatalf("response %v", got)
		}
	})
	t.Run("the id is kept as it came", func(t *testing.T) {
		got := e.answer(t, "/sparrow/jsonrpc/acme.parcels", `{"jsonrpc": "2.0", "id": "a-1", "method": "parcels.get", "params": {"id": "p_1042"}}`).(obj)
		if got["id"] != "a-1" {
			t.Fatalf("response %v", got)
		}
	})
}

// A request without an id is a notification, which is made and not
// answered; a batch answers each request in order
// (sparrow.bridges.jsonrpc.host.jsonrpc_results, jsonrpc_transports).
func TestNotificationsAndBatches(t *testing.T) {
	t.Parallel()
	e := newEnv(t, jsonrpcOnly, true)
	const path = "/sparrow/jsonrpc/acme.parcels"
	resp, body := e.post(t, path, "alice", `{"jsonrpc": "2.0", "method": "acknowledge", "params": {"id": "p_1042"}}`)
	if resp.StatusCode != 204 || body != "" {
		t.Fatalf("a notification: %d %q", resp.StatusCode, body)
	}
	resp, body = e.post(t, path, "alice", `{"jsonrpc": "2.0", "method": "parcels.get", "params": {"id": "p_0000"}}`)
	if resp.StatusCode != 204 || body != "" {
		t.Fatalf("a request without an id that fails is not answered either: %d %q", resp.StatusCode, body)
	}
	batch := "[" + request(1, "parcels.get", `{"id": "p_1042"}`) +
		`, {"jsonrpc": "2.0", "method": "acknowledge", "params": {"id": "p_1042"}}, ` +
		request(3, "parcels.get", `{"id": "p_0000"}`) + `, 5]`
	got := e.answer(t, path, batch).([]any)
	if len(got) != 3 || got[0].(obj)["id"] != float64(1) || got[1].(obj)["id"] != float64(3) || got[2].(obj)["id"] != nil {
		t.Fatalf("batch answered %v", got)
	}
	if got[0].(obj)["result"] == nil || got[1].(obj)["error"].(obj)["code"] != float64(-32004) || got[2].(obj)["error"].(obj)["code"] != float64(-32600) {
		t.Fatalf("batch answered %v", got)
	}
	resp, body = e.post(t, path, "alice", `[{"jsonrpc": "2.0", "method": "acknowledge", "params": {"id": "p_1042"}}]`)
	if resp.StatusCode != 204 || body != "" {
		t.Fatalf("a batch of notifications: %d %q", resp.StatusCode, body)
	}
}

// The standard errors (sparrow.bridges.jsonrpc.host.jsonrpc_not_carried).
func TestStandardErrors(t *testing.T) {
	t.Parallel()
	e := newEnv(t, jsonrpcOnly, true)
	for _, tc := range []struct {
		name, body string
		code       int
		id         any
	}{
		{"not JSON", `{"jsonrpc": "2.0", "id": 1, "method": `, -32700, nil},
		{"nothing", ``, -32700, nil},
		{"not an object", `5`, -32600, nil},
		{"another version", `{"jsonrpc": "1.0", "id": 1, "method": "parcels.get"}`, -32600, float64(1)},
		{"no method", `{"jsonrpc": "2.0", "id": 1}`, -32600, float64(1)},
		{"a method that isn't text", `{"jsonrpc": "2.0", "id": 1, "method": 1}`, -32600, float64(1)},
		{"an id that isn't text, a number or null", `{"jsonrpc": "2.0", "id": {}, "method": "parcels.get"}`, -32600, nil},
		{"an empty batch", `[]`, -32600, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := e.answer(t, "/sparrow/jsonrpc/acme.parcels", tc.body).(obj)
			if got["error"].(obj)["code"] != float64(tc.code) || got["id"] != tc.id {
				t.Fatalf("response %v", got)
			}
		})
	}
	resp, body := e.post(t, "/sparrow/jsonrpc/acme.parcels", "alice", `{"jsonrpc": "2.0", "id": 1, "method": "parcels.get", "params": {"id": "`+strings.Repeat("x", host.MaxBody)+`"}}`)
	if resp.StatusCode != 413 || jsonOf(t, body).(obj)["error"].(obj)["code"] != float64(-32013) {
		t.Fatalf("too long a body: %d %s", resp.StatusCode, body[:min(len(body), 200)])
	}
	if resp, _ := e.post(t, "/sparrow/jsonrpc/acme.nothing", "alice", `{}`); resp.StatusCode != 404 {
		t.Fatalf("a facet that isn't there: %d", resp.StatusCode)
	}
	if resp, err := http.Get(e.url + "/sparrow/jsonrpc"); err != nil || resp.StatusCode != 405 || resp.Header.Get("Allow") != "GET, POST" {
		t.Fatalf("a GET: %v %v", resp, err)
	}
}

// A call runs as its caller, who is asked to sign in or not
// (sparrow.bridges.http.calls.sign_in).
func TestSignIn(t *testing.T) {
	t.Parallel()
	e := newEnv(t, jsonrpcOnly, false)
	const msg = `{"jsonrpc": "2.0", "id": 1, "method": "acme.parcels/parcels.get", "params": {"id": "p_1042"}}`
	for _, token := range []string{"", "wrong"} {
		resp, body := e.post(t, "/sparrow/jsonrpc", token, msg)
		if resp.StatusCode != 401 || resp.Header.Get("WWW-Authenticate") != "Bearer" || jsonOf(t, body).(obj)["error"].(obj)["code"] != float64(-32001) {
			t.Fatalf("token %q: %d %s %q", token, resp.StatusCode, body, resp.Header.Get("WWW-Authenticate"))
		}
	}
	if got := e.answer(t, "/sparrow/jsonrpc", msg).(obj); got["result"] == nil {
		t.Fatalf("alice: %v", got)
	}
	// Bob is signed in and granted nothing, so he sees no facet.
	resp, body := e.post(t, "/sparrow/jsonrpc", "bob", msg)
	if got := jsonOf(t, body).(obj); resp.StatusCode != 200 || got["error"].(obj)["code"] != float64(-32601) {
		t.Fatalf("bob: %d %s", resp.StatusCode, body)
	}
	ws := "ws" + strings.TrimPrefix(e.url, "http") + "/sparrow/jsonrpc"
	if _, resp, err := websocket.Dial(context.Background(), ws, nil); err == nil || resp == nil || resp.StatusCode != 401 {
		t.Fatalf("a WebSocket without a credential: %v, %v", resp, err)
	}
}

// The document decides what is hosted, at every request
// (sparrow.bridges.configuration.hosting_off).
func TestHostingFollowsTheDocument(t *testing.T) {
	t.Parallel()
	e := newEnv(t, []admin.Protocol{admin.HTTP}, true)
	resp, _ := e.post(t, "/sparrow/jsonrpc", "alice", request(1, "rpc.discover", `[]`))
	if resp.StatusCode != 404 {
		t.Fatalf("with only http hosted: %d", resp.StatusCode)
	}
	snap := e.hub.Admin().Get()
	doc := snap.Config.Clone()
	doc.Host = &admin.Hosting{Protocols: jsonrpcOnly}
	if _, err := e.hub.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	e.listed(t)
}

// rpc.discover lists the methods its endpoint serves the caller, and no
// others (sparrow.bridges.jsonrpc.host.rpc_discover).
func TestDiscover(t *testing.T) {
	t.Parallel()
	e := newEnv(t, jsonrpcOnly, true)
	names := func(doc obj) []string {
		var out []string
		for _, m := range doc["methods"].([]any) {
			out = append(out, m.(obj)["name"].(string))
		}
		sort.Strings(out)
		return out
	}
	hubWide := e.answer(t, "/sparrow/jsonrpc", request(1, "rpc.discover", `[]`)).(obj)["result"].(obj)
	if hubWide["openrpc"] != "1.3.2" {
		t.Fatalf("document %v", hubWide["openrpc"])
	}
	if got, want := names(hubWide), []string{"acme.parcels/acknowledge", "acme.parcels/createLabel", "acme.parcels/labelImage", "acme.parcels/parcels.get", "sparrow.interfaces/get"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("methods %v, want %v", got, want)
	}
	one := e.answer(t, "/sparrow/jsonrpc/acme.parcels", request(1, "rpc.discover", `{}`)).(obj)["result"].(obj)
	if got, want := names(one), []string{"acknowledge", "createLabel", "labelImage", "parcels.get"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("methods %v, want %v", got, want)
	}
	methods := map[string]obj{}
	for _, m := range one["methods"].([]any) {
		methods[m.(obj)["name"].(string)] = m.(obj)
	}
	get := methods["parcels.get"]
	params := get["params"].([]any)
	if get["paramStructure"] != "by-name" || get["summary"] != "Get parcel" || len(params) != 2 ||
		!reflect.DeepEqual(params[0], jsonOf(t, `{"name": "id", "required": true, "schema": {"type": "string"}}`)) ||
		params[1].(obj)["name"] != "tenant" || params[1].(obj)["required"] != false {
		t.Fatalf("parcels.get: %v", get)
	}
	if !reflect.DeepEqual(get["result"].(obj)["schema"], jsonOf(t, `{"$ref": "#/components/schemas/acme.parcels.Parcel"}`)) {
		t.Fatalf("parcels.get result: %v", get["result"])
	}
	errs := methods["createLabel"]["errors"].([]any)
	if len(errs) != 1 || errs[0].(obj)["code"] != float64(-32010) {
		t.Fatalf("createLabel errors: %v", errs)
	}
	if _, has := methods["acknowledge"]["result"]; has {
		t.Fatalf("a notification has a result: %v", methods["acknowledge"])
	}
	// Types carry the names of their fields over JSON-RPC.
	if _, ok := one["components"].(obj)["schemas"].(obj)["acme.parcels.Parcel"].(obj)["properties"].(obj)["weight_grams"]; !ok {
		t.Fatalf("schemas %v", one["components"])
	}

	// A caller who is granted nothing is served no method of the facet.
	resp, body := e.post(t, "/sparrow/jsonrpc", "bob", request(1, "rpc.discover", `[]`))
	if resp.StatusCode != 200 || strings.Contains(body, "acme.parcels") {
		t.Fatalf("bob: %d %s", resp.StatusCode, body)
	}
}

// A WebSocket takes one message to a text frame, and answers in one
// (sparrow.bridges.jsonrpc.host.jsonrpc_transports).
func TestWebSocket(t *testing.T) {
	t.Parallel()
	e := newEnv(t, jsonrpcOnly, true)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(e.url, "http")+"/sparrow/jsonrpc/acme.parcels",
		&websocket.DialOptions{HTTPHeader: http.Header{"Authorization": {"Bearer alice"}}})
	if err != nil {
		t.Fatal(err)
	}
	defer c.CloseNow()
	send := func(text string) {
		t.Helper()
		if err := c.Write(ctx, websocket.MessageText, []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	// The notification is made and not answered, so the next frame is the
	// answer to the request after it.
	send(`{"jsonrpc": "2.0", "method": "acknowledge", "params": {"id": "p_1042"}}`)
	send(request(1, "parcels.get", `{"id": "p_1042"}`))
	typ, msg, err := c.Read(ctx)
	if err != nil || typ != websocket.MessageText {
		t.Fatalf("%v %v", typ, err)
	}
	if got := jsonOf(t, string(msg)).(obj); got["id"] != float64(1) || got["result"] == nil {
		t.Fatalf("answered %s", msg)
	}
	send("[" + request(2, "parcels.get", `{"id": "p_0000"}`) + "]")
	_, msg, err = c.Read(ctx)
	if got, _ := jsonOf(t, string(msg)).([]any); err != nil || len(got) != 1 || got[0].(obj)["error"].(obj)["code"] != float64(-32004) {
		t.Fatalf("answered %s, %v", msg, err)
	}
}

// client opens a session as Alice, as `sparrow rpc` does.
func (e *env) client(t *testing.T) *session.Session {
	t.Helper()
	tk, _, err := e.tickets.Issue(&web.Login{Principal: "user:alice", Session: "test-session", Expires: time.Now().Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	cc, sc := mem.Pipe(mem.Options{})
	go e.hub.ServeConn(context.Background(), sc)
	s, err := session.NewClient(context.Background(), cc, session.Config{Auth: &wire.Auth{Scheme: "bearer", Credentials: cbor.AppendText(nil, tk)}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(status.GoingAway, "") })
	return s
}

// serve runs Serve over pipes: the test writes the input and reads the output.
func serve(t *testing.T, s *session.Session, facet string) (in io.WriteCloser, out *bufio.Reader, done <-chan error) {
	t.Helper()
	ir, iw := io.Pipe()
	or, ow := io.Pipe()
	errc := make(chan error, 1)
	go func() {
		err := jsonrpchost.Serve(context.Background(), s, facet, 30*time.Second, ir, ow)
		_ = ow.Close()
		errc <- err
	}()
	return iw, bufio.NewReader(or), errc
}

// Standard input and output carry a message to a line, or after a
// Content-Length header, whichever the first byte says, and the answers
// come in the framing that was read (sparrow.bridges.jsonrpc.stdio).
func TestStdio(t *testing.T) {
	t.Parallel()
	e := newEnv(t, jsonrpcOnly, true)
	get := request(1, "acme.parcels/parcels.get", `{"id": "p_1042"}`)
	notFound := request(2, "acme.parcels/parcels.get", `{"id": "p_0000"}`)

	t.Run("lines", func(t *testing.T) {
		in, out, done := serve(t, e.client(t), "")
		// Leading white space, a blank line, a batch, and a notification that gets nothing.
		_, _ = io.WriteString(in, "\n  "+get+"\n\n")
		line, err := out.ReadString('\n')
		if err != nil || jsonOf(t, line).(obj)["result"] == nil {
			t.Fatalf("%q %v", line, err)
		}
		_, _ = io.WriteString(in, `{"jsonrpc": "2.0", "method": "acme.parcels/acknowledge", "params": {"id": "p_1042"}}`+"\n["+notFound+"]\n")
		line, err = out.ReadString('\n')
		if got, _ := jsonOf(t, line).([]any); err != nil || len(got) != 1 || got[0].(obj)["error"].(obj)["code"] != float64(-32004) {
			t.Fatalf("%q %v", line, err)
		}
		_ = in.Close()
		if rest, _ := io.ReadAll(out); len(rest) != 0 {
			t.Fatalf("more output: %q", rest)
		}
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})

	t.Run("Content-Length", func(t *testing.T) {
		in, out, done := serve(t, e.client(t), "acme.parcels")
		msg := request(5, "parcels.get", `{"id": "p_1042"}`)
		_, _ = fmt.Fprintf(in, "Content-Length: %d\r\n\r\n%s", len(msg), msg)
		var n int
		for {
			line, err := out.ReadString('\n')
			if err != nil {
				t.Fatal(err)
			}
			if strings.TrimSpace(line) == "" {
				break
			}
			_, _ = fmt.Sscanf(line, "Content-Length: %d", &n)
		}
		body := make([]byte, n)
		if _, err := io.ReadFull(out, body); err != nil {
			t.Fatal(err)
		}
		if got := jsonOf(t, string(body)).(obj); got["id"] != float64(5) || got["result"] == nil {
			t.Fatalf("answered %s", body)
		}
		_ = in.Close()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
	})
}
