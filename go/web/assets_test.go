package web

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// ---------------------------------------------------------------------------
// The asset endpoint (sparrow.assets.endpoint)
// ---------------------------------------------------------------------------

// memAssets is an assets.Source over assets by hash.
type memAssets struct {
	mu sync.Mutex
	m  map[string][]byte
}

func (s *memAssets) put(b []byte) []byte {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string][]byte{}
	}
	s.m[string(assets.Hash(b))] = b
	return assets.Hash(b)
}

func (s *memAssets) forget(hash []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, string(hash))
}

func (s *memAssets) set(hash, b []byte) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[string(hash)] = b
}

func (s *memAssets) Open(_ context.Context, hash []byte) ([]byte, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b, ok := s.m[string(hash)]
	return b, ok
}

// entryFor is a manifest entry for bytes of an invented kind.
func entryFor(b []byte, mediaType, name string) assets.Entry {
	return assets.Entry{Hash: assets.Hash(b), Kind: "acme.icons", MediaType: mediaType, Size: uint64(len(b)), Name: name}
}

// facetBringing is a facet whose sparrow.assets names the manifest.
func facetBringing(id uint64, name string, manifest []byte) schema.Facet {
	f := facetNamed(id, name)
	f.Annotations[assets.Annotation] = cbor.AppendBytes(nil, assets.Hash(manifest))
	return f
}

// assetServer serves host's schemas and the assets in src, with the logins
// alice-token and bob-token.
func assetServer(t *testing.T, host *fakeHost, src assets.Source) *httptest.Server {
	t.Helper()
	clk := &fakeClock{t: time.Unix(1_795_737_600, 0)}
	auth := &StaticTokens{Tokens: []StaticToken{{Token: "alice-token", Principal: "user:alice"}, {Token: "bob-token", Principal: "user:bob"}}, Now: clk.now}
	srv, err := NewServer(ServerOptions{Tickets: newTickets(t, clk, "edge-1"), Auth: auth, Host: host, Assets: assets.NewReader(src),
		Endpoints: Endpoints{WebSocket: "wss://edge-1/sparrow/ws"}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	t.Cleanup(ts.Close)
	return ts
}

func getAsset(t *testing.T, ts *httptest.Server, hash []byte, token string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, ts.URL+assets.URL(hash), nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	r, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { r.Body.Close() })
	return r
}

// wantAsset fails unless the response has the status and, when it is not "",
// the Cache-Control.
func wantAsset(t *testing.T, what string, r *http.Response, status int, cacheControl string) {
	t.Helper()
	if r.StatusCode != status || (cacheControl != "" && r.Header.Get("Cache-Control") != cacheControl) {
		t.Fatalf("%s: %d %v", what, r.StatusCode, r.Header)
	}
}

// TestAssetEndpoint: who reaches which hash, and how it is served
// (endpoint.asset_authentication, unreachable_not_found, asset_caching,
// no_sniffing, sandboxed_assets, check_before_serving).
func TestAssetEndpoint(t *testing.T) {
	t.Parallel()
	src := &memAssets{}
	pubFile := []byte("the file everyone sees")
	privFile := []byte("the file only alice sees")
	pubManifest := assets.Encode(&assets.Manifest{Assets: []assets.Entry{entryFor(pubFile, "image/svg+xml", "pub")}})
	privManifest := assets.Encode(&assets.Manifest{Assets: []assets.Entry{entryFor(privFile, "image/png", "priv")}})
	pub, priv := src.put(pubFile), src.put(privFile)
	src.put(pubManifest)
	src.put(privManifest)
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{
		"":           schemaWith(nil, facetBringing(16, "acme.charts", pubManifest)),
		"user:alice": schemaWith(nil, facetBringing(16, "acme.charts", pubManifest), facetBringing(17, "acme.notes", privManifest)),
	}}
	ts := assetServer(t, host, src)
	unknown := append([]byte{1}, make([]byte, 32)...)

	// An asset the anonymous view reaches needs no login, and any cache may keep it.
	r := getAsset(t, ts, pub, "")
	wantAsset(t, "public", r, 200, "public, max-age=31536000, immutable")
	if r.Header.Get("Content-Type") != "image/svg+xml" || r.Header.Get("X-Content-Type-Options") != "nosniff" ||
		r.Header.Get("Content-Security-Policy") != "sandbox" || r.Header.Get("ETag") != `"`+EncodeHash(pub)+`"` {
		t.Fatalf("public headers %v", r.Header)
	}

	// Every other hash needs a login before the host says anything about it,
	// so a request without one learns nothing about which hashes it holds.
	wantAsset(t, "private without a login", getAsset(t, ts, priv, ""), 401, "")
	wantAsset(t, "unknown without a login", getAsset(t, ts, unknown, ""), 401, "")

	// With a login: not found for what the requester's facets do not reach,
	// held or not, and the bytes for what they do, kept by that user's cache only.
	wantAsset(t, "private for bob", getAsset(t, ts, priv, "bob-token"), 404, "no-store")
	wantAsset(t, "unknown for alice", getAsset(t, ts, unknown, "alice-token"), 404, "no-store")
	r = getAsset(t, ts, priv, "alice-token")
	wantAsset(t, "private for alice", r, 200, "private, max-age=31536000, immutable")
	if r.Header.Get("Content-Type") != "image/png" {
		t.Fatalf("media type %q", r.Header.Get("Content-Type"))
	}

	// A manifest is reached by its own hash, as application/cbor.
	r = getAsset(t, ts, assets.Hash(privManifest), "alice-token")
	wantAsset(t, "a manifest", r, 200, "")
	if r.Header.Get("Content-Type") != "application/cbor" {
		t.Fatalf("manifest media type %q", r.Header.Get("Content-Type"))
	}

	// Only GET and HEAD, and only a hash in the hash format.
	req, _ := http.NewRequest(http.MethodPost, ts.URL+assets.URL(pub), nil)
	if r, err := http.DefaultClient.Do(req); err != nil || r.StatusCode != 405 {
		t.Fatalf("POST: %v %v", r, err)
	}
	if r, err := http.Get(ts.URL + assets.Path + "not-a-hash"); err != nil || r.StatusCode != 404 {
		t.Fatalf("a malformed hash: %v %v", r, err)
	}

	// Bytes that do not have the hash are never served.
	src.set(priv, []byte("tampered"))
	wantAsset(t, "tampered bytes", getAsset(t, ts, priv, "alice-token"), 503, "no-store")
	src.forget(priv)
	wantAsset(t, "bytes the host does not hold", getAsset(t, ts, priv, "alice-token"), 503, "no-store")
}

// TestAssetMediaTypes: an asset is served with the media type the entries
// reaching it give, application/cbor for a manifest that no entry lists, and
// application/octet-stream where they disagree (endpoint.asset_media_type).
func TestAssetMediaTypes(t *testing.T) {
	t.Parallel()
	src := &memAssets{}
	one := []byte("an asset one facet reaches")
	two := []byte("an asset two entries disagree about")
	same := []byte("an asset two entries agree about")
	mOne := assets.Encode(&assets.Manifest{Assets: []assets.Entry{
		entryFor(one, "text/plain", "a"), entryFor(two, "text/plain", "b"), entryFor(same, "text/plain", "c")}})
	mTwo := assets.Encode(&assets.Manifest{Assets: []assets.Entry{entryFor(two, "image/png", "d"), entryFor(same, "text/plain", "e")}})
	for _, b := range [][]byte{one, two, same, mOne, mTwo} {
		src.put(b)
	}
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{"": schemaWith(nil, facetBringing(16, "acme.one", mOne), facetBringing(17, "acme.two", mTwo))}}
	ts := assetServer(t, host, src)
	for _, c := range []struct {
		what string
		b    []byte
		want string
	}{
		{"one entry", one, "text/plain"},
		{"entries that disagree", two, "application/octet-stream"},
		{"entries that agree", same, "text/plain"},
		{"a manifest no entry lists", mOne, "application/cbor"},
	} {
		r := getAsset(t, ts, assets.Hash(c.b), "")
		wantAsset(t, c.what, r, 200, "")
		if r.Header.Get("Content-Type") != c.want {
			t.Fatalf("%s: %q, want %q", c.what, r.Header.Get("Content-Type"), c.want)
		}
	}
}

// TestAssetInvalidManifest: a manifest that is not valid counts as one with no
// entries: its own bytes are served by its hash, and what it lists is not found
// (endpoint.invalid_manifest_reaches_nothing).
func TestAssetInvalidManifest(t *testing.T) {
	t.Parallel()
	src := &memAssets{}
	listed := []byte("an asset an invalid manifest lists")
	// Not in Core Deterministic Encoding: the keys of the entry are out of order.
	entry := cbor.AppendMapHead(nil, 4)
	entry = cbor.AppendText(cbor.AppendText(entry, "kind"), "acme.icons")
	entry = cbor.AppendBytes(cbor.AppendText(entry, "hash"), assets.Hash(listed))
	entry = cbor.AppendText(cbor.AppendText(entry, "mediaType"), "text/plain")
	entry = cbor.AppendUint(cbor.AppendText(entry, "size"), uint64(len(listed)))
	invalid := cbor.AppendText(cbor.AppendMapHead(nil, 1), "assets")
	invalid = append(append(invalid, cbor.AppendArrayHead(nil, 1)...), entry...)
	if _, err := assets.Decode(invalid); err == nil {
		t.Fatal("the fixture's manifest is valid")
	}
	src.put(invalid)
	src.put(listed)
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{"": schemaWith(nil, facetBringing(16, "acme.broken", invalid))}}
	ts := assetServer(t, host, src)
	wantAsset(t, "its own bytes", getAsset(t, ts, assets.Hash(invalid), ""), 200, "")
	wantAsset(t, "an entry", getAsset(t, ts, assets.Hash(listed), "alice-token"), 404, "no-store")
}

// TestAssetUnavailable: while a manifest the schema needs cannot be obtained,
// no hash it could reach can be decided, and the host answers 503 rather than
// guess; it is not cached, so the bytes are served once they can be had
// (endpoint.unavailable_asset).
func TestAssetUnavailable(t *testing.T) {
	t.Parallel()
	src := &memAssets{m: map[string][]byte{}}
	file := []byte("a file of a manifest the host cannot get yet")
	manifest := assets.Encode(&assets.Manifest{Assets: []assets.Entry{entryFor(file, "text/plain", "f")}})
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{"user:alice": schemaWith(nil, facetBringing(16, "acme.late", manifest))}}
	ts := assetServer(t, host, src)
	wantAsset(t, "the manifest itself", getAsset(t, ts, assets.Hash(manifest), "alice-token"), 503, "no-store")
	wantAsset(t, "an entry of it", getAsset(t, ts, assets.Hash(file), "alice-token"), 503, "no-store")
	wantAsset(t, "without a login", getAsset(t, ts, assets.Hash(manifest), ""), 401, "")

	src.put(manifest)
	src.put(file)
	wantAsset(t, "once it can be had", getAsset(t, ts, assets.Hash(file), "alice-token"), 200, "")
}

// TestAssetSizeLimits: bytes that do not have the size their entry names, and
// bytes over 16 MiB, are not served (endpoint.check_before_serving, large_assets).
func TestAssetSizeLimits(t *testing.T) {
	t.Parallel()
	src := &memAssets{}
	small := []byte("five")
	wrong := entryFor(small, "text/plain", "a")
	wrong.Size = 999
	huge := bytes.Repeat([]byte{7}, assets.MaxAsset+1)
	manifest := assets.Encode(&assets.Manifest{Assets: []assets.Entry{wrong, entryFor(huge, "application/octet-stream", "b")}})
	for _, b := range [][]byte{small, huge, manifest} {
		src.put(b)
	}
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{"": schemaWith(nil, facetBringing(16, "acme.one", manifest))}}
	ts := assetServer(t, host, src)
	wantAsset(t, "wrong size", getAsset(t, ts, assets.Hash(small), ""), 503, "no-store")
	wantAsset(t, "over 16 MiB", getAsset(t, ts, assets.Hash(huge), ""), 503, "no-store")
}

// TestClientAsset: the client checks what it fetches against the hash and the
// manifest it decodes.
func TestClientAsset(t *testing.T) {
	t.Parallel()
	src := &memAssets{}
	file := []byte("a file")
	manifest := assets.Encode(&assets.Manifest{Assets: []assets.Entry{entryFor(file, "text/plain", "f")}})
	src.put(file)
	src.put(manifest)
	// A facet may name bytes that are not a manifest; its own hash still serves them.
	notManifest := []byte("not a manifest")
	src.put(notManifest)
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{"": schemaWith(nil,
		facetBringing(16, "acme.one", manifest), facetBringing(17, "acme.two", notManifest))}}
	ts := assetServer(t, host, src)
	cl := &Client{Base: ts.URL}
	ctx := context.Background()
	if b, hdr, err := cl.Asset(ctx, assets.Hash(file)); err != nil || !bytes.Equal(b, file) || hdr.Get("Cache-Control") == "" {
		t.Fatalf("asset: %q %v %v", b, hdr, err)
	}
	if m, err := cl.Manifest(ctx, assets.Hash(manifest)); err != nil || len(m.Assets) != 1 || m.Assets[0].Name != "f" {
		t.Fatalf("manifest: %+v %v", m, err)
	}
	// A server that answers another asset's bytes is caught.
	liar := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("something else")) }))
	defer liar.Close()
	if _, _, err := (&Client{Base: liar.URL}).Asset(ctx, assets.Hash(file)); err == nil {
		t.Fatal("bytes that do not have the hash accepted")
	}
	// A manifest that has its hash but is not valid is refused.
	if _, err := cl.Manifest(ctx, assets.Hash(notManifest)); err == nil {
		t.Fatal("a manifest that is not valid accepted")
	}
}
