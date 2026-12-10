package gen

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/bridge/httphost"
	"github.com/aiviarium/sparrow/go/bridge/jsonrpchost"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

// hubOf hosts the facets of a model on a hub, over a test server whose
// HTTP and JSON-RPC bridges alice may call, and returns its address.
func hubOf(t *testing.T, m *rpc.Model) string {
	t.Helper()
	st, err := admin.OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	tickets := &web.Tickets{Key: key, Audience: "test"}
	h, err := hub.New(hub.Options{Store: st, Bootstrap: []hub.Credential{{Token: "admin", Principal: "user:admin"}},
		Authenticate: hub.TicketAuth(tickets), Web: true})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	snap := h.Admin().Get()
	doc := snap.Config.Clone()
	doc.Host = &admin.Hosting{Protocols: []admin.Protocol{admin.HTTP, admin.JSONRPC}}
	doc.Nodes = map[string]*admin.NodeConfig{}
	for _, f := range m.Facets {
		if err := h.Admin().SetSecret(f.Name+"-cred", []byte("secret")); err != nil {
			t.Fatal(err)
		}
		doc.Nodes[f.Name] = &admin.NodeConfig{Link: admin.DialIn(f.Name + "-cred")}
		doc.Grants = append(doc.Grants, admin.Grant{Principal: "user:alice", Target: f.Name, Level: admin.LevelUse})
	}
	if _, err := h.Admin().Commit(&admin.CommitRequest{Base: snap.Revision, Config: doc}); err != nil {
		t.Fatal(err)
	}
	for _, f := range m.Facets {
		n := nd.New(nd.Options{ID: f.Name, Auth: &wire.Auth{Scheme: "link", Credentials: cbor.AppendText(nil, "secret")}})
		// The hub answers from the schema alone, so the facet needs no handlers.
		if _, err := n.Add(context.Background(), &nd.Facet{Def: *f.Def}); err != nil {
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
	hosted := host.New(host.Options{Hub: h, Auth: auth, Tickets: tickets})
	t.Cleanup(hosted.Close)
	mux := http.NewServeMux()
	httphost.New(hosted).Mount(mux)
	jsonrpchost.New(hosted, nil).Mount(mux)
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.URL
}

// answer is what the hub says to alice's request, read as JSON, once the hub
// lists a facet whose name the answer holds.
func answer(t *testing.T, method, url, body, lists string) map[string]any {
	t.Helper()
	var last string
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		req, _ := http.NewRequest(method, url, strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer alice")
		req.Header.Set("Content-Type", "application/json")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		last = resp.Status + " " + string(b)
		var doc map[string]any
		if resp.StatusCode == 200 && strings.Contains(string(b), lists) && json.Unmarshal(b, &doc) == nil {
			return doc
		}
	}
	t.Fatalf("the hub never answered %s with %s: %.1500s", url, lists, last)
	return nil
}

// generated runs the targets over the parcels example and reads a file.
func generated(t *testing.T, target string) (*rpc.Model, map[string]any) {
	t.Helper()
	files := map[string]string{}
	for _, name := range []string{"index.heron", "model.heron"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "heron", "examples", "parcels", name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(b)
	}
	res, dir := checked(t, files)
	r := registry.New()
	Register(r)
	if _, err := Run(context.Background(), r, &Input{Tree: res.Tree, Checker: res.Checker, Dir: dir}, []string{target}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, ".heron", target, "acme.parcels.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	return rpc.Build(res.Tree, res.Checker), doc
}

// The OpenAPI file is what the hub's HTTP bridge says of the facet, the
// document's title aside, which the hub names for itself.
func TestGenerateOpenAPIAgreesWithTheHub(t *testing.T) {
	m, file := generated(t, "openapi")
	whole := answer(t, "GET", hubOf(t, m)+"/sparrow/openapi.json", "", "/sparrow/call/acme.parcels/")
	// The hub's document holds its own facets too; keep the facet's part.
	const facet = "acme.parcels"
	part := func(doc map[string]any) map[string]any {
		out := map[string]any{"openapi": doc["openapi"], "security": doc["security"]}
		for _, k := range []string{"tags", "paths", "components"} {
			out[k] = doc[k]
		}
		keep := func(name string) bool {
			return strings.HasPrefix(name, "/sparrow/call/"+facet+"/") || strings.HasPrefix(name, "/sparrow/http/"+facet+"/") ||
				strings.HasPrefix(name, facet+".") || name == "Problem" || name == facet
		}
		tags := []any{}
		for _, tag := range doc["tags"].([]any) {
			if keep(tag.(map[string]any)["name"].(string)) {
				tags = append(tags, tag)
			}
		}
		out["tags"] = tags
		paths := map[string]any{}
		for p, v := range doc["paths"].(map[string]any) {
			if keep(p) {
				paths[p] = v
			}
		}
		out["paths"] = paths
		comp := map[string]any{}
		for k, v := range doc["components"].(map[string]any) {
			comp[k] = v
		}
		schemas := map[string]any{}
		for k, v := range comp["schemas"].(map[string]any) {
			if keep(k) {
				schemas[k] = v
			}
		}
		comp["schemas"] = schemas
		out["components"] = comp
		return out
	}
	if len(part(file)["paths"].(map[string]any)) == 0 {
		t.Fatalf("the file has no routes: %v", file)
	}
	if got, want := part(file), part(whole); !reflect.DeepEqual(got, want) {
		g, _ := json.MarshalIndent(got, "", " ")
		w, _ := json.MarshalIndent(want, "", " ")
		t.Fatalf("the file and the hub's document differ\nfile:\n%s\nhub:\n%s", g, w)
	}
}

// The OpenRPC file is the document the facet's JSON-RPC endpoint answers
// rpc.discover with, the title aside.
func TestGenerateOpenRPCAgreesWithTheHub(t *testing.T) {
	m, file := generated(t, "openrpc")
	reply := answer(t, "POST", hubOf(t, m)+"/sparrow/jsonrpc/acme.parcels", `{"jsonrpc": "2.0", "id": 1, "method": "rpc.discover", "params": {}}`, "parcels")
	hub, ok := reply["result"].(map[string]any)
	if !ok || len(hub["methods"].([]any)) == 0 {
		t.Fatalf("the hub's answer: %v", reply)
	}
	delete(hub, "info")
	delete(file, "info")
	if !reflect.DeepEqual(file, hub) {
		g, _ := json.MarshalIndent(file, "", " ")
		w, _ := json.MarshalIndent(hub, "", " ")
		t.Fatalf("the file and the hub's document differ\nfile:\n%s\nhub:\n%s", g, w)
	}
}
