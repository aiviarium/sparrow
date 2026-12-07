package hub

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/web"
)

// fileMap is a web.AssetSource over assets by hash.
type fileMap map[string][]byte

func (m fileMap) Open(ctx context.Context, hash []byte) ([]byte, bool) {
	_ = ctx
	b, ok := m[string(hash)]
	return b, ok
}

// upstreamModule is one web module of the upstream's manifest, with the
// files its meta names.
type upstreamModule struct {
	id      string
	dep     []string
	hostAPI string
	file    []byte
	files   map[string][]byte // path -> bytes
}

// upstreamManifest builds the manifest acme.notes names: the modules with
// their css files, and one asset of a kind of its own.
func upstreamManifest(mods ...upstreamModule) *web.Manifest {
	css := []byte(".acme-notes { color: red; }\n")
	icon := []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")
	m := &web.Manifest{}
	for _, mod := range mods {
		pairs := 3
		if len(mod.files) > 0 {
			pairs = 4
		}
		meta := cbor.AppendMapHead(nil, pairs)
		meta = cbor.AppendText(cbor.AppendText(meta, "version"), "1.0.0")
		meta = cbor.AppendArrayHead(cbor.AppendText(meta, "deps"), len(mod.dep))
		for _, d := range mod.dep {
			meta = cbor.AppendText(meta, d)
		}
		meta = cbor.AppendText(cbor.AppendText(meta, "hostApi"), mod.hostAPI)
		if len(mod.files) > 0 {
			files := cbor.AppendMapHead(nil, len(mod.files))
			for path, b := range mod.files {
				files = cbor.AppendBytes(cbor.AppendText(files, path), web.AssetHash(b))
			}
			meta = cbor.AppendRaw(cbor.AppendText(meta, "files"), files)
		}
		m.Assets = append(m.Assets, web.AssetEntry{
			Hash: web.AssetHash(mod.file), Kind: web.KindModule, MediaType: "text/javascript",
			Size: uint64(len(mod.file)), Name: mod.id, Meta: meta,
		})
		for path, b := range mod.files {
			m.Assets = append(m.Assets, web.AssetEntry{
				Hash: web.AssetHash(b), Kind: web.KindFile, MediaType: "text/css",
				Size: uint64(len(b)), Name: path,
			})
		}
	}
	m.Assets = append(m.Assets, web.AssetEntry{
		Hash: web.AssetHash(css), Kind: "acme.css", MediaType: "text/css",
		Size: uint64(len(css)), Name: "notes.css",
	})
	m.Assets = append(m.Assets, web.AssetEntry{
		Hash: web.AssetHash(icon), Kind: "acme.icon", MediaType: "image/svg+xml",
		Size: uint64(len(icon)), Name: "icon.svg",
	})
	return m
}

// mountingWeb is the Web Profile of the mounting hub, with the mounted
// assets in front.
func mountingWeb(t *testing.T, m *fixture) (*web.Client, *httptest.Server) {
	t.Helper()
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	auth := &web.StaticTokens{Tokens: []web.StaticToken{{Token: aliceToken, Principal: "user:alice"}}, SessionLifetime: time.Hour}
	ws, err := web.NewServer(web.ServerOptions{Tickets: &web.Tickets{Key: key, Audience: "mounting"}, Auth: auth, Host: m.h,
		Assets: m.h.AssetSource(nil), Endpoints: web.Endpoints{WebSocket: "wss://unused.example/sparrow/ws"}})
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

// upstreamAssets is what a web client of the mounting hub does: connect,
// read the schema it gets, fetch the manifests its facets name, and load
// the assets of the given kinds of office/acme.notes.
func upstreamAssets(t *testing.T, wc *web.Client, kinds ...string) ([][]byte, error) {
	t.Helper()
	ctx := tctx(t)
	resp, err := wc.Connect(ctx, web.ClientInfo{Name: "test", Version: "1.0.0", HostAPI: "3.1.0"}, nil)
	if err != nil {
		return nil, err
	}
	hash, err := web.DecodeHash(resp.SchemaHash)
	if err != nil {
		return nil, err
	}
	sc, _, err := wc.Schema(ctx, resp.SchemaURL, hash)
	if err != nil {
		return nil, err
	}
	manifests := map[string]*web.Manifest{}
	var order []string
	for i := range sc.Facets {
		mh, ok, merr := web.ManifestHash(&sc.Facets[i])
		if merr != nil || !ok {
			continue
		}
		m, merr := wc.Manifest(ctx, mh)
		if merr != nil {
			return nil, merr
		}
		manifests[web.EncodeHash(mh)] = m
		order = append(order, web.EncodeHash(mh))
	}
	var out [][]byte
	for _, k := range order {
		for i := range manifests[k].Assets {
			e := &manifests[k].Assets[i]
			for _, want := range kinds {
				if e.Kind != want {
					continue
				}
				b, _, aerr := wc.Asset(ctx, e.Hash)
				if aerr != nil {
					return out, aerr
				}
				out = append(out, b)
			}
		}
	}
	return out, nil
}

// TestMountedAssets: a web client of the mounting hub loads a mounted
// facet's assets through the hub, whatever their kind, for a login mount
// (with the source's token, an asset that needs a login) and a key mount
// (with no credential, a public one).
func TestMountedAssets(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"login", "key"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			file := []byte("export default 'notes ui';")
			cssFile := []byte(".acme-notes { color: red; }\n")
			mf := upstreamManifest(upstreamModule{id: "acme.notes.ui", hostAPI: "^3", file: file, files: map[string][]byte{"notes.css": cssFile}})
			u := newUpstreamSetup(t, nil, false, func(u *upstream) {
				u.manifest = mf
				for i := range mf.Assets {
					u.files[string(mf.Assets[i].Hash)] = assetOf(t, &mf.Assets[i])
				}
				u.public = kind == "key"
			})
			srcs := &sources{}
			srcs.set("desktop", client.StaticToken("ada-token"))
			mnt := mounting(t, nil, srcs, func(o *Options) { o.Web = true })
			cfg := u.loginMount("desktop")
			if kind == "key" {
				cfg = u.keyMount()
			}
			mnt.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": cfg},
				Grants: policy(grant("user:alice", "office/*", "use"))})
			officeConnected(t, mnt)
			cli := mnt.client("websocket", aliceToken)
			waitFacet(t, cli, "office/acme.notes")
			wc, _ := mountingWeb(t, mnt)

			got, err := upstreamAssets(t, wc, web.KindModule, "acme.css", "acme.icon")
			if err != nil {
				t.Fatalf("assets: %v", err)
			}
			want := [][]byte{file, cssFile, []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")}
			if len(got) != len(want) {
				t.Fatalf("got %d assets, want %d", len(got), len(want))
			}
			for i := range want {
				if !bytes.Equal(got[i], want[i]) {
					t.Fatalf("asset %d: %q, want %q", i, got[i], want[i])
				}
			}
			// Served again from the hub's cache.
			if _, err := upstreamAssets(t, wc, web.KindModule); err != nil {
				t.Fatal(err)
			}
			u.modMu.Lock()
			defer u.modMu.Unlock()
			wantAuth := "Bearer ada-token"
			if kind == "key" {
				wantAuth = ""
			}
			// One fetch per asset kind requested, plus the manifest, each
			// with the mount's credential.
			if len(u.modAuth) == 0 {
				t.Fatalf("the upstream's asset requests carried nothing")
			}
			for _, a := range u.modAuth {
				if a != wantAuth {
					t.Fatalf("the upstream's asset requests carried %q, want %q", a, wantAuth)
				}
			}
		})
	}
}

// assetOf returns the bytes of one manifest entry, as the upstream holds
// them.
func assetOf(t *testing.T, e *web.AssetEntry) []byte {
	t.Helper()
	if e.Kind == web.KindModule {
		return []byte("export default 'notes ui';")
	}
	if e.Name == "notes.css" {
		return []byte(".acme-notes { color: red; }\n")
	}
	if e.Name == "icon.svg" {
		return []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")
	}
	t.Fatalf("no bytes for entry %q", e.Name)
	return nil
}

// TestMountedAssetsTampered: bytes that do not have the hash are refused,
// and a hash no mounted facet reaches is not fetched at all.
func TestMountedAssetsTampered(t *testing.T) {
	t.Parallel()
	file := []byte("export default 'notes ui';")
	mf := upstreamManifest(upstreamModule{id: "acme.notes.ui", hostAPI: "^3", file: file})
	u := newUpstreamSetup(t, nil, false, func(u *upstream) {
		u.manifest = mf
		for i := range mf.Assets {
			u.files[string(mf.Assets[i].Hash)] = assetOf(t, &mf.Assets[i])
		}
		// The module's bytes are tampered with on the way; everything else
		// is served as the upstream holds it.
		u.override = func(w http.ResponseWriter, r *http.Request) {
			if strings.TrimPrefix(r.URL.Path, web.AssetsPath) == web.EncodeHash(web.AssetHash(file)) {
				w.Header().Set("Content-Type", "text/javascript")
				_, _ = w.Write([]byte("export default 'evil';"))
				return
			}
			hash, err := web.DecodeHash(strings.TrimPrefix(r.URL.Path, web.AssetsPath))
			if err != nil {
				http.NotFound(w, r)
				return
			}
			b, ok := u.files[string(hash)]
			if !ok {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write(b)
		}
	})
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	mnt := mounting(t, nil, srcs, func(o *Options) { o.Web = true })
	mnt.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, mnt)
	cli := mnt.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.notes")
	wc, _ := mountingWeb(t, mnt)
	if b, err := upstreamAssets(t, wc, web.KindModule); err == nil {
		t.Fatalf("tampered bytes were served: %q", b)
	} else if len(b) != 0 {
		t.Fatalf("tampered bytes partly served: %q", b)
	}
	// The hub answers itself, with none of the bytes.
	src := mnt.h.AssetSource(nil)
	hash := web.AssetHash(file)
	if b, ok := src.Open(tctx(t), hash); ok {
		t.Fatalf("Open served %q", b)
	}
	// Not reached from any mounted facet: not fetched.
	u.modMu.Lock()
	n := len(u.modAuth)
	u.modMu.Unlock()
	if _, ok := src.Open(tctx(t), web.AssetHash([]byte("other"))); ok {
		t.Fatal("served an unreached asset")
	}
	u.modMu.Lock()
	defer u.modMu.Unlock()
	if len(u.modAuth) != n {
		t.Fatal("fetched an asset no mounted facet reaches")
	}
}

// TestMountedAssetsNext: hashes no mounted facet reaches go to next.
func TestMountedAssetsNext(t *testing.T) {
	t.Parallel()
	own := []byte("own file")
	next := fileMap{string(web.AssetHash(own)): own}
	mnt := mounting(t, nil, &sources{})
	src := mnt.h.AssetSource(next)
	if b, ok := src.Open(tctx(t), web.AssetHash(own)); !ok || string(b) != string(own) {
		t.Fatal("next not asked")
	}
	if _, ok := mnt.h.AssetSource(nil).Open(tctx(t), web.AssetHash(own)); ok {
		t.Fatal("served with no next")
	}
}

// TestMountedAssetsRefreshedToken: a token the upstream refuses is renewed
// once, and a source error makes the asset not found.
func TestMountedAssetsRefreshedToken(t *testing.T) {
	t.Parallel()
	file := []byte("export default 'notes ui';")
	mf := upstreamManifest(upstreamModule{id: "acme.notes.ui", hostAPI: "^3", file: file})
	var mu sync.Mutex
	var forced []bool
	u := newUpstreamSetup(t, nil, false, func(u *upstream) {
		u.manifest = mf
		for i := range mf.Assets {
			u.files[string(mf.Assets[i].Hash)] = assetOf(t, &mf.Assets[i])
		}
	})
	good := client.TokenFunc(func(ctx context.Context, force bool) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		forced = append(forced, force)
		return "ada-token", nil
	})
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	mnt := mounting(t, nil, srcs, func(o *Options) { o.Web = true })
	mnt.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, mnt)
	waitFacet(t, mnt.client("websocket", aliceToken), "office/acme.notes")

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
		hash, err := web.DecodeHash(strings.TrimPrefix(r.URL.Path, web.AssetsPath))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		b, ok := u.files[string(hash)]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	}
	srcs.set("desktop", good)
	if b, ok := mnt.h.AssetSource(nil).Open(tctx(t), web.AssetHash(file)); !ok || string(b) != string(file) {
		t.Fatalf("not served after a refused token: %q %v", b, ok)
	}
	mu.Lock()
	// The manifest was asked for with the normal token, refused, and asked
	// for again with a forced one; the asset then went through with the
	// normal token.
	if len(forced) != 3 || forced[0] || !forced[1] || forced[2] {
		t.Fatalf("token asks %v", forced)
	}
	mu.Unlock()

	// A signed-out source: not found.
	srcs.set("desktop", client.TokenFunc(func(context.Context, bool) (string, error) { return "", errors.New("signed out") }))
	if _, ok := mnt.h.AssetSource(nil).Open(tctx(t), web.AssetHash(file)); ok {
		t.Fatal("served with no token")
	}
}

// TestMountedAssetsCacheEviction: the hub keeps at most 64 MiB of an
// upstream's assets, least recently used first out.
func TestMountedAssetsCacheEviction(t *testing.T) {
	t.Parallel()
	var c assetCache
	big := bytes.Repeat([]byte{7}, 14<<20) // one buffer, five names
	for i := 0; i < 5; i++ {
		c.put(web.AssetHash([]byte{byte(i)}), big)
	}
	// 5 x 14 MiB = 70 MiB: the first asset went.
	if _, ok := c.get(web.AssetHash([]byte{0})); ok {
		t.Fatal("the least recently used asset was kept")
	}
	for i := 1; i < 5; i++ {
		if _, ok := c.get(web.AssetHash([]byte{byte(i)})); !ok {
			t.Fatalf("asset %d was evicted", i)
		}
	}
}

// TestMountedManifestThroughProxy: a mounted facet's manifest is an asset
// like any other: a web client of the mounting hub fetches it by its hash.
func TestMountedManifestThroughProxy(t *testing.T) {
	t.Parallel()
	file := []byte("export default 'notes ui';")
	mf := upstreamManifest(upstreamModule{id: "acme.notes.ui", hostAPI: "^3", file: file})
	u := newUpstreamSetup(t, nil, false, func(u *upstream) {
		u.manifest = mf
		for i := range mf.Assets {
			u.files[string(mf.Assets[i].Hash)] = assetOf(t, &mf.Assets[i])
		}
	})
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	mnt := mounting(t, nil, srcs, func(o *Options) { o.Web = true })
	mnt.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, mnt)
	waitFacet(t, mnt.client("websocket", aliceToken), "office/acme.notes")
	wc, _ := mountingWeb(t, mnt)
	ctx := tctx(t)
	resp, err := wc.Connect(ctx, web.ClientInfo{Name: "test", Version: "1.0.0", HostAPI: "3.1.0"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	hash, _ := web.DecodeHash(resp.SchemaHash)
	sc, _, err := wc.Schema(ctx, resp.SchemaURL, hash)
	if err != nil {
		t.Fatal(err)
	}
	for i := range sc.Facets {
		mh, ok, merr := web.ManifestHash(&sc.Facets[i])
		if merr != nil || !ok {
			continue
		}
		got, merr := wc.Manifest(ctx, mh)
		if merr != nil {
			t.Fatalf("manifest through the proxy: %v", merr)
		}
		if !bytes.Equal(web.EncodeManifest(got), web.EncodeManifest(mf)) {
			t.Fatalf("manifest bytes differ: %x", web.EncodeManifest(got))
		}
	}
}
