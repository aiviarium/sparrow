package hub

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/web"
)

// fileMap is a web.ModuleSource over files by hash.
type fileMap map[string][]byte

func (m fileMap) Open(hash []byte) ([]byte, bool) { b, ok := m[string(hash)]; return b, ok }

// moduleEntry is a module entry for a file under the id, and the file's hash.
func moduleEntry(id string, file []byte) (cbor.Raw, []byte) {
	h := web.FileHash(file)
	b := cbor.AppendMapHead(nil, 6)
	b = cbor.AppendText(cbor.AppendText(b, "id"), id)
	b = cbor.AppendText(cbor.AppendText(b, "url"), web.FileName(h, "js"))
	b = cbor.AppendArrayHead(cbor.AppendText(b, "deps"), 0)
	b = cbor.AppendBytes(cbor.AppendText(b, "hash"), h)
	b = cbor.AppendText(cbor.AppendText(b, "hostApi"), "^3")
	b = cbor.AppendText(cbor.AppendText(b, "version"), "1.0.0")
	return b, h
}

// mountingWeb is the Web Profile of the mounting hub, with the mounted
// modules in front.
func mountingWeb(t *testing.T, m *fixture) (*web.Client, *httptest.Server) {
	t.Helper()
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	auth := &web.StaticTokens{Tokens: []web.StaticToken{{Token: aliceToken, Principal: "user:alice"}}, SessionLifetime: time.Hour}
	ws, err := web.NewServer(web.ServerOptions{Tickets: &web.Tickets{Key: key, Audience: "mounting"}, Auth: auth, Host: m.h,
		Modules: m.h.ModuleSource(nil), Endpoints: web.Endpoints{WebSocket: "wss://unused.example/sparrow/ws"}})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	ws.Mount(mux)
	srv := httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)
	wc := &web.Client{Base: srv.URL, HTTP: srv.Client(), Authorize: func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+aliceToken) }}
	return wc, srv
}

// loadModule is what a web client of the mounting hub does: connect, read
// the schema it gets and load the module of office/acme.notes.
func loadModule(t *testing.T, wc *web.Client) ([]byte, error) {
	t.Helper()
	ctx := tctx(t)
	resp, err := wc.Connect(ctx, web.ClientInfo{Name: "test", Version: "1.0.0", HostAPI: "3.1.0"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	hash, err := web.DecodeHash(resp.SchemaHash)
	if err != nil {
		t.Fatal(err)
	}
	sc, _, err := wc.Schema(ctx, resp.SchemaURL, hash)
	if err != nil {
		t.Fatal(err)
	}
	es, _ := web.SchemaEntries(sc)
	for _, e := range es {
		if e.Facet == "office/acme.notes" {
			b, _, err := wc.File(ctx, e.URL, e.Hash)
			return b, err
		}
	}
	t.Fatalf("the schema holds no module of office/acme.notes: %v", es)
	return nil, nil
}

// TestMountedModules: a web client of the mounting hub loads a mounted
// facet's signed module, for a login mount (with the source's token, a
// module that needs a login) and a key mount (with no credential, a public
// one).
func TestMountedModules(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"login", "key"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			file := []byte("export default 'notes ui';")
			entry, hash := moduleEntry("acme.notes.ui", file)
			u := newUpstreamSetup(t, nil, false, func(u *upstream) {
				u.modules = []cbor.Raw{entry}
				u.files[string(hash)] = file
				u.public = kind == "key"
			})
			srcs := &sources{}
			srcs.set("desktop", client.StaticToken("ada-token"))
			m := mounting(t, nil, srcs, func(o *Options) { o.Web = true })
			cfg := u.loginMount("desktop")
			if kind == "key" {
				cfg = u.keyMount()
			}
			m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": cfg},
				Grants: policy(grant("user:alice", "office/*", "use"))})
			officeConnected(t, m)
			cli := m.client("websocket", aliceToken)
			waitFacet(t, cli, "office/acme.notes")
			wc, _ := mountingWeb(t, m)

			got, err := loadModule(t, wc)
			if err != nil || string(got) != string(file) {
				t.Fatalf("module: %q %v", got, err)
			}
			// Served again from the hub's cache.
			if _, err := loadModule(t, wc); err != nil {
				t.Fatal(err)
			}
			u.modMu.Lock()
			defer u.modMu.Unlock()
			want := "Bearer ada-token"
			if kind == "key" {
				want = ""
			}
			if len(u.modAuth) != 1 || u.modAuth[0] != want {
				t.Fatalf("the upstream's module requests carried %q, want one with %q", u.modAuth, want)
			}
		})
	}
}

// TestMountedModuleTampered: bytes that do not have the hash are refused,
// and a hash no mounted facet names is not fetched at all.
func TestMountedModuleTampered(t *testing.T) {
	t.Parallel()
	file := []byte("export default 'notes ui';")
	entry, hash := moduleEntry("acme.notes.ui", file)
	u := newUpstreamSetup(t, nil, false, func(u *upstream) {
		u.modules = []cbor.Raw{entry}
		u.override = func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/javascript")
			_, _ = w.Write([]byte("export default 'evil';"))
		}
	})
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	m := mounting(t, nil, srcs, func(o *Options) { o.Web = true })
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, m)
	cli := m.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.notes")
	wc, _ := mountingWeb(t, m)
	if b, err := loadModule(t, wc); err == nil {
		t.Fatalf("a tampered module was served: %q", b)
	}
	// The hub answers 404 itself, with none of the bytes.
	src := m.h.ModuleSource(nil)
	if b, ok := src.Open(hash); ok {
		t.Fatalf("Open served %q", b)
	}
	// Not named by any mounted facet: not fetched.
	u.modMu.Lock()
	n := len(u.modAuth)
	u.modMu.Unlock()
	if _, ok := src.Open(web.FileHash([]byte("other"))); ok {
		t.Fatal("served an unnamed file")
	}
	u.modMu.Lock()
	defer u.modMu.Unlock()
	if len(u.modAuth) != n {
		t.Fatal("fetched a file no mounted facet names")
	}
}

// TestMountedModulesNext: hashes no mounted facet names go to next.
func TestMountedModulesNext(t *testing.T) {
	t.Parallel()
	own := []byte("own file")
	next := fileMap{string(web.FileHash(own)): own}
	m := mounting(t, nil, &sources{})
	src := m.h.ModuleSource(next)
	if b, ok := src.Open(web.FileHash(own)); !ok || string(b) != string(own) {
		t.Fatal("next not asked")
	}
	if _, ok := m.h.ModuleSource(nil).Open(web.FileHash(own)); ok {
		t.Fatal("served with no next")
	}
}

// TestMountedModulesRefreshedToken: a token the upstream refuses is renewed
// once, and a source error makes the file not found.
func TestMountedModulesRefreshedToken(t *testing.T) {
	t.Parallel()
	file := []byte("export default 'notes ui';")
	entry, hash := moduleEntry("acme.notes.ui", file)
	var mu sync.Mutex
	var forced []bool
	u := newUpstreamSetup(t, nil, false, func(u *upstream) {
		u.modules = []cbor.Raw{entry}
		u.files[string(hash)] = file
	})
	good := client.TokenFunc(func(ctx context.Context, force bool) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		forced = append(forced, force)
		return "ada-token", nil
	})
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	m := mounting(t, nil, srcs, func(o *Options) { o.Web = true })
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, m)
	waitFacet(t, m.client("websocket", aliceToken), "office/acme.notes")

	// The first answer is a 401; the retry carries a forced token.
	first := true
	u.override = func(w http.ResponseWriter, r *http.Request) {
		u.modMu.Lock()
		deny := first
		first = false
		u.modMu.Unlock()
		if deny {
			http.Error(w, "log in again", http.StatusUnauthorized)
			return
		}
		_, _ = w.Write(file)
	}
	srcs.set("desktop", good)
	if b, ok := m.h.ModuleSource(nil).Open(hash); !ok || string(b) != string(file) {
		t.Fatalf("not served after a refused token: %q %v", b, ok)
	}
	mu.Lock()
	if len(forced) != 2 || forced[0] || !forced[1] {
		t.Fatalf("token asks %v", forced)
	}
	mu.Unlock()

	// A signed-out source: not found.
	srcs.set("desktop", client.TokenFunc(func(context.Context, bool) (string, error) { return "", errors.New("signed out") }))
	if _, ok := m.h.ModuleSource(nil).Open(hash); ok {
		t.Fatal("served with no token")
	}
}
