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
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/viewsiface"
	"github.com/aiviarium/sparrow/go/web"
)

// fileMap is an assets.Source over assets by hash.
type fileMap map[string][]byte

func (m fileMap) Open(_ context.Context, hash []byte) ([]byte, bool) {
	b, ok := m[string(hash)]
	return b, ok
}

// The assets of the upstream's acme.notes: an icon of a kind of its own, and
// its main view and a view named detail as view assets.
var (
	notesIcon   = []byte("<svg xmlns='http://www.w3.org/2000/svg'/>")
	notesMain   = mustEncodeView(&viewsiface.View{Title: "Notes", Body: []viewsiface.Element{text("the notes")}})
	notesDetail = mustEncodeView(&viewsiface.View{Title: "Detail", Body: []viewsiface.Element{text("a note")}})
)

func mustEncodeView(v *viewsiface.View) []byte {
	b, err := viewsiface.Encode(v)
	if err != nil {
		panic(err)
	}
	return b
}

// notesSetup gives the upstream the manifest acme.notes names and the files
// it lists.
func notesSetup(u *upstream) {
	u.manifest = &assets.Manifest{Assets: []assets.Entry{
		{Hash: assets.Hash(notesIcon), Kind: "acme.icons", MediaType: "image/svg+xml", Size: uint64(len(notesIcon)), Name: "icon"},
		viewsiface.AssetEntry("", notesMain),
		viewsiface.AssetEntry("detail", notesDetail),
	}}
	for _, b := range [][]byte{notesIcon, notesMain, notesDetail} {
		u.files[string(assets.Hash(b))] = b
	}
}

// serveFiles answers an asset request from the upstream's files, as its Web
// Profile does for a request that is allowed.
func (u *upstream) serveFiles(w http.ResponseWriter, r *http.Request) {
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

// mountedOffice mounts the upstream as office, by key or by login (with the
// token ada-token), and waits for the facet.
func mountedOffice(t *testing.T, u *upstream, kind string, tune ...func(*Options)) *fixture {
	t.Helper()
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	mnt := mounting(t, nil, srcs, append([]func(*Options){func(o *Options) { o.Web = true }}, tune...)...)
	cfg := u.loginMount("desktop")
	if kind == "key" {
		cfg = u.keyMount()
	}
	mnt.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": cfg},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, mnt)
	waitFacet(t, mnt.client("websocket", aliceToken), "office/acme.notes")
	return mnt
}

// mountingWeb is the Web Profile of the mounting hub, with the hub's assets
// behind it.
func mountingWeb(t *testing.T, m *fixture) *web.Client {
	t.Helper()
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	auth := &web.StaticTokens{Tokens: []web.StaticToken{{Token: aliceToken, Principal: "user:alice"}}, SessionLifetime: time.Hour}
	ws, err := web.NewServer(web.ServerOptions{Tickets: &web.Tickets{Key: key, Audience: "mounting"}, Auth: auth, Host: m.h,
		Assets: m.h.Assets(), Endpoints: web.Endpoints{WebSocket: "wss://unused.example/sparrow/ws"}})
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	ws.Mount(mux)
	srv := httptest.NewTLSServer(mux)
	t.Cleanup(srv.Close)
	return &web.Client{Base: srv.URL, HTTP: srv.Client(), Authorize: func(r *http.Request) { r.Header.Set("Authorization", "Bearer "+aliceToken) }}
}

// listedAssets is what a web client of the mounting hub does: connect, read
// the schema it gets, fetch the manifests its facets name, and load every
// asset of the given kind.
func listedAssets(t *testing.T, wc *web.Client, kind string) ([][]byte, error) {
	t.Helper()
	ctx := tctx(t)
	resp, err := wc.Connect(ctx, web.ClientInfo{Name: "test", Version: "1.0.0"}, nil)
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
	var out [][]byte
	for i := range sc.Facets {
		mh, ok, merr := assets.ManifestHash(&sc.Facets[i])
		if merr != nil || !ok {
			continue
		}
		m, merr := wc.Manifest(ctx, mh)
		if merr != nil {
			return out, merr
		}
		for _, e := range m.Assets {
			if e.Kind != kind {
				continue
			}
			b, _, aerr := wc.Asset(ctx, e.Hash)
			if aerr != nil {
				return out, aerr
			}
			out = append(out, b)
		}
	}
	return out, nil
}

// TestMountedAssets: a web client of the mounting hub loads a mounted facet's
// assets through the hub, for a login mount (with the source's token) and a key
// mount (with no credential), and the hub asks the upstream once.
func TestMountedAssets(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"login", "key"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			u := newUpstreamSetup(t, nil, false, func(u *upstream) {
				notesSetup(u)
				u.public = kind == "key"
			})
			mnt := mountedOffice(t, u, kind)
			wc := mountingWeb(t, mnt)

			got, err := listedAssets(t, wc, "acme.icons")
			if err != nil || len(got) != 1 || !bytes.Equal(got[0], notesIcon) {
				t.Fatalf("assets: %q %v", got, err)
			}
			u.modMu.Lock()
			asked := len(u.modAuth)
			u.modMu.Unlock()
			// Served again from the hub's cache.
			if got, err := listedAssets(t, wc, "acme.icons"); err != nil || len(got) != 1 {
				t.Fatalf("again: %q %v", got, err)
			}
			u.modMu.Lock()
			defer u.modMu.Unlock()
			if len(u.modAuth) != asked {
				t.Fatalf("the hub asked the upstream %d times more for assets it holds", len(u.modAuth)-asked)
			}
			wantAuth := "Bearer ada-token"
			if kind == "key" {
				wantAuth = ""
			}
			if len(u.modAuth) == 0 {
				t.Fatal("the upstream's asset requests carried nothing")
			}
			for _, a := range u.modAuth {
				if a != wantAuth {
					t.Fatalf("the upstream's asset requests carried %q, want %q", a, wantAuth)
				}
			}
		})
	}
}

// TestMountedViewAssets: the views of a mounted facet that are view assets are
// served by the mounting hub's views facet, from the upstream; an upstream that
// cannot give them fails the call as unavailable.
func TestMountedViewAssets(t *testing.T) {
	t.Parallel()
	u := newUpstreamSetup(t, nil, false, notesSetup)
	mnt := mountedOffice(t, u, "login")
	cli := mnt.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.notes")
	openView(t, cli, "office/acme.notes", "detail").wantView(&viewsiface.View{Title: "Detail", Body: []viewsiface.Element{text("a note")}})
	openView(t, cli, "office/acme.notes", "").wantView(&viewsiface.View{Title: "Notes", Body: []viewsiface.Element{text("the notes")}})
	openView(t, cli, "office/acme.notes", "other").wantEnd(status.NotFound)

	// The upstream stops serving assets.
	mnt2 := mountedOffice(t, newUpstreamSetup(t, nil, false, func(u *upstream) {
		notesSetup(u)
		u.override = func(w http.ResponseWriter, r *http.Request) { http.Error(w, "down", http.StatusServiceUnavailable) }
	}), "login")
	openView(t, mnt2.client("websocket", aliceToken), "office/acme.notes", "detail").wantEnd(status.Unavailable)
}

// TestMountedAssetsTampered: bytes that do not have the hash are refused, and
// a hash no mounted facet reaches is not fetched at all.
func TestMountedAssetsTampered(t *testing.T) {
	t.Parallel()
	u := newUpstreamSetup(t, nil, false, func(u *upstream) {
		notesSetup(u)
		// The icon's bytes are replaced on the way; everything else is
		// served as the upstream holds it.
		u.override = func(w http.ResponseWriter, r *http.Request) {
			if strings.TrimPrefix(r.URL.Path, web.AssetsPath) == web.EncodeHash(assets.Hash(notesIcon)) {
				_, _ = w.Write([]byte("<svg onload='evil()'/>"))
				return
			}
			u.serveFiles(w, r)
		}
	})
	mnt := mountedOffice(t, u, "login")
	if b, err := listedAssets(t, mountingWeb(t, mnt), "acme.icons"); err == nil || len(b) != 0 {
		t.Fatalf("tampered bytes served: %q %v", b, err)
	}
	if b, ok := mnt.h.Assets().Open(tctx(t), assets.Hash(notesIcon)); ok {
		t.Fatalf("Open served %q", b)
	}
	u.modMu.Lock()
	asked := len(u.modAuth)
	u.modMu.Unlock()
	if _, ok := mnt.h.Assets().Open(tctx(t), assets.Hash([]byte("a hash no mounted facet reaches"))); ok {
		t.Fatal("served an unreached asset")
	}
	u.modMu.Lock()
	defer u.modMu.Unlock()
	if len(u.modAuth) != asked {
		t.Fatal("fetched an asset no mounted facet reaches")
	}
}

// TestMountedAssetsOwnStore: a hash no mounted facet reaches comes from the
// hub's own store, and from nowhere when it has none.
func TestMountedAssetsOwnStore(t *testing.T) {
	t.Parallel()
	own := []byte("own file")
	with := mounting(t, nil, &sources{}, func(o *Options) { o.Assets = fileMap{string(assets.Hash(own)): own} })
	if b, ok := with.h.Assets().Open(tctx(t), assets.Hash(own)); !ok || string(b) != string(own) {
		t.Fatal("the hub's own store was not asked")
	}
	if _, ok := mounting(t, nil, &sources{}).h.Assets().Open(tctx(t), assets.Hash(own)); ok {
		t.Fatal("served with no store")
	}
}

// TestMountedAssetsRefreshedToken: a token the upstream refuses is renewed
// once, and a source that cannot give one makes the asset not found.
func TestMountedAssetsRefreshedToken(t *testing.T) {
	t.Parallel()
	u := newUpstreamSetup(t, nil, false, notesSetup)
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	mnt := mounting(t, nil, srcs, func(o *Options) { o.Web = true })
	mnt.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, mnt)
	waitFacet(t, mnt.client("websocket", aliceToken), "office/acme.notes")

	// The first answer is a 401; the retry carries a forced token.
	var mu sync.Mutex
	var forced []bool
	first := true
	u.override = func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		deny := first
		first = false
		mu.Unlock()
		if deny {
			http.Error(w, "log in again", http.StatusUnauthorized)
			return
		}
		u.serveFiles(w, r)
	}
	srcs.set("desktop", client.TokenFunc(func(_ context.Context, force bool) (string, error) {
		mu.Lock()
		defer mu.Unlock()
		forced = append(forced, force)
		return "ada-token", nil
	}))
	if b, ok := mnt.h.Assets().Open(tctx(t), assets.Hash(notesIcon)); !ok || !bytes.Equal(b, notesIcon) {
		t.Fatalf("not served after a refused token: %q %v", b, ok)
	}
	mu.Lock()
	// The manifest was asked for with the normal token, refused, and asked
	// for again with a forced one; the icon then went through with the
	// normal token.
	if len(forced) != 3 || forced[0] || !forced[1] || forced[2] {
		t.Fatalf("token asks %v", forced)
	}
	mu.Unlock()

	// A source that is signed out: an asset not held yet is not found.
	srcs.set("desktop", client.TokenFunc(func(context.Context, bool) (string, error) { return "", errors.New("signed out") }))
	if _, ok := mnt.h.Assets().Open(tctx(t), assets.Hash(notesDetail)); ok {
		t.Fatal("served with no token")
	}
}
