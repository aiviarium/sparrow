package web

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
)

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

// moduleAsset is a web.module manifest entry for a module file under the id.
func moduleAsset(id, version, hostAPI string, file []byte) AssetEntry {
	meta := cbor.AppendMapHead(nil, 3)
	meta = cbor.AppendText(cbor.AppendText(meta, "version"), version)
	meta = cbor.AppendArrayHead(cbor.AppendText(meta, "deps"), 0)
	meta = cbor.AppendText(cbor.AppendText(meta, "hostApi"), hostAPI)
	return AssetEntry{Hash: AssetHash(file), Kind: KindModule, MediaType: "text/javascript",
		Size: uint64(len(file)), Name: id, Meta: meta}
}

// fileAsset is a web.file manifest entry for a file's bytes.
func fileAsset(name string, file []byte) AssetEntry {
	return AssetEntry{Hash: AssetHash(file), Kind: KindFile, MediaType: "text/css",
		Size: uint64(len(file)), Name: name}
}

// moduleWithFiles is a web.module entry whose meta names the given files.
func moduleWithFiles(id, version, hostAPI string, file []byte, files map[string][]byte) AssetEntry {
	e := moduleAsset(id, version, hostAPI, file)
	meta := cbor.AppendMapHead(nil, 4)
	meta = cbor.AppendText(cbor.AppendText(meta, "version"), version)
	meta = cbor.AppendArrayHead(cbor.AppendText(meta, "deps"), 0)
	meta = cbor.AppendText(cbor.AppendText(meta, "hostApi"), hostAPI)
	encoded := cbor.AppendMapHead(nil, len(files))
	for path, b := range files {
		encoded = cbor.AppendBytes(cbor.AppendText(encoded, path), AssetHash(b))
	}
	meta = cbor.AppendRaw(cbor.AppendText(meta, "files"), encoded)
	e.Meta = meta
	return e
}

// facetWithAssets is a facet that names the given manifest bytes, when
// manifest is not nil, in its sparrow.assets annotation.
func facetWithAssets(id uint64, name string, manifest []byte) schema.Facet {
	f := schema.Facet{ID: id, Name: name, Version: "1.0.0", Types: []schema.TypeDef{}, Sigils: []schema.Sigil{},
		Retired: []schema.Retired{}, Annotations: schema.Annotations{},
		Services: []schema.Service{{ID: 0, Name: "S", Annotations: schema.Annotations{}, Methods: []schema.Method{
			{ID: 0, Name: "m", Input: schema.Named(schema.TypeUnit), Output: schema.Named(schema.TypeString), Errors: []uint64{}, Annotations: schema.Annotations{}},
		}}}}
	if manifest != nil {
		f.Annotations[AnnAssets] = cbor.AppendBytes(nil, AssetHash(manifest))
	}
	return f
}

func schemaWith(top schema.Annotations, fs ...schema.Facet) *schema.Schema {
	sc := &schema.Schema{Format: schema.Format, Name: "test", Version: "1", Facets: fs, Annotations: schema.Annotations{}}
	for k, v := range top {
		sc.Annotations[k] = v
	}
	return sc.Canonical()
}

// ---------------------------------------------------------------------------
// Tickets (sparrow.web.tickets)
// ---------------------------------------------------------------------------

type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func newTickets(t *testing.T, clk *fakeClock, aud string) *Tickets {
	seed := make([]byte, 32)
	_, _ = rand.Read(seed)
	return &Tickets{Secret: TicketSecret(seed), Audience: aud, Now: clk.now}
}

func alice(clk *fakeClock) *Login {
	return &Login{Principal: "user:alice", Groups: []string{"group:eng"}, Session: "sid-1", Expires: clk.t.Add(time.Hour)}
}

func TestTickets(t *testing.T) {
	t.Parallel()
	clk := &fakeClock{t: time.Unix(1_800_000_000, 0)}
	tk := newTickets(t, clk, "edge-1")
	tok, c, err := tk.Issue(alice(clk))
	if err != nil {
		t.Fatal(err)
	}
	if c.Expires-c.IssuedAt > 60 || c.Audience != "edge-1" || c.Subject != "user:alice" || c.LoginSession != "sid-1" || c.ID == "" ||
		c.SessionExpires != clk.t.Add(time.Hour).Unix() {
		t.Fatalf("claims %+v", c)
	}
	// The header says HS256, and its kid isn't the secret.
	hb, _ := b64.DecodeString(strings.Split(tok, ".")[0])
	if !strings.Contains(string(hb), `"alg":"HS256"`) || strings.Contains(string(hb), b64.EncodeToString(tk.Secret[:16])) {
		t.Fatalf("header %s", hb)
	}
	if _, err := tk.Verify(tok); err != nil {
		t.Fatal(err)
	}
	// Single use.
	if _, err := tk.Verify(tok); err == nil || !strings.Contains(err.Error(), "already used") {
		t.Fatalf("replay: %v", err)
	}
	// Expiry: exp passed.
	tok2, _, _ := tk.Issue(alice(clk))
	clk.t = clk.t.Add(46 * time.Second)
	if _, err := tk.Verify(tok2); err == nil || !strings.Contains(err.Error(), "expired") {
		t.Fatalf("expired: %v", err)
	}
	// Wrong audience: another edge's ticket.
	other := &Tickets{Secret: tk.Secret, Audience: "edge-2", Now: clk.now}
	tok3, _, _ := other.Issue(alice(clk))
	if _, err := tk.Verify(tok3); err == nil || !strings.Contains(err.Error(), "another edge") {
		t.Fatalf("audience: %v", err)
	}
	// Wrong signature: another key, or a changed payload.
	forger := newTickets(t, clk, "edge-1")
	tok4, _, _ := forger.Issue(alice(clk))
	if _, err := tk.Verify(tok4); err == nil || !strings.Contains(err.Error(), "signature") {
		t.Fatalf("foreign key: %v", err)
	}
	tok5, _, _ := tk.Issue(alice(clk))
	parts := strings.Split(tok5, ".")
	pb, _ := b64.DecodeString(parts[1])
	pb = bytes.Replace(pb, []byte("user:alice"), []byte("user:admin"), 1)
	if _, err := tk.Verify(parts[0] + "." + b64.EncodeToString(pb) + "." + parts[2]); err == nil {
		t.Fatal("tampered payload accepted")
	}
	// alg none.
	none := b64.EncodeToString([]byte(`{"alg":"none"}`)) + "." + parts[1] + "."
	if _, err := tk.Verify(none); err == nil {
		t.Fatal("alg none accepted")
	}
	// A ticket presentable for more than 60 s.
	long := &Tickets{Secret: tk.Secret, Audience: "edge-1", Now: clk.now, Lifetime: 10 * time.Minute}
	tok6, c6, _ := long.Issue(alice(clk))
	if c6.Expires-c6.IssuedAt > 60 {
		t.Fatal("Lifetime is not capped at 60 s")
	}
	_ = tok6
	forged := signClaims(tk.Secret, Claims{Subject: "user:alice", LoginSession: "s", Audience: "edge-1", IssuedAt: clk.t.Unix(),
		Expires: clk.t.Unix() + 120, ID: "x", SessionExpires: clk.t.Unix() + 3600})
	if _, err := tk.Verify(forged); err == nil || !strings.Contains(err.Error(), "60 s") {
		t.Fatalf("long exp: %v", err)
	}
	// The login session ended.
	l := alice(clk)
	l.Expires = clk.t.Add(10 * time.Second)
	tok7, _, _ := tk.Issue(l)
	clk.t = clk.t.Add(11 * time.Second)
	if _, err := tk.Verify(tok7); err == nil {
		t.Fatal("ticket of an ended login session accepted")
	}
}

func signClaims(secret []byte, c Claims) string {
	h, _ := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	p, _ := json.Marshal(c)
	in := b64.EncodeToString(h) + "." + b64.EncodeToString(p)
	return in + "." + b64.EncodeToString((&Tickets{Secret: secret}).mac(in))
}

// An EdDSA ticket from before HS256 is refused; a caller that still sets
// the Ed25519 Key gets a secret derived from its seed, so its tickets verify
// where the same seed is configured; and a 32-byte seed always gives
// the same secret.
func TestTicketsHS256(t *testing.T) {
	t.Parallel()
	clk := &fakeClock{t: time.Unix(1_800_000_000, 0)}
	seed := bytes.Repeat([]byte{0x42}, 32) // test only
	k := ed25519.NewKeyFromSeed(seed)
	legacy := &Tickets{Key: k, Audience: "edge-1", Now: clk.now}
	tok, _, err := legacy.Issue(alice(clk))
	if err != nil {
		t.Fatal(err)
	}
	current := &Tickets{Secret: TicketSecret(seed), Audience: "edge-1", Now: clk.now}
	if _, err := current.Verify(tok); err != nil {
		t.Fatalf("a ticket of the derived secret: %v", err)
	}
	if !bytes.Equal(TicketSecret(seed), TicketSecret(seed)) || bytes.Equal(TicketSecret(seed), seed) {
		t.Fatal("TicketSecret is not a fixed derivation of the seed")
	}
	h, _ := json.Marshal(jwtHeader{Alg: "EdDSA", Typ: "JWT"})
	p, _ := json.Marshal(Claims{Subject: "user:alice", LoginSession: "s", Audience: "edge-1", IssuedAt: clk.t.Unix(),
		Expires: clk.t.Unix() + 30, ID: "x", SessionExpires: clk.t.Unix() + 3600})
	in := b64.EncodeToString(h) + "." + b64.EncodeToString(p)
	eddsa := in + "." + b64.EncodeToString(ed25519.Sign(k, []byte(in)))
	if _, err := current.Verify(eddsa); err == nil || !strings.Contains(err.Error(), "HS256") {
		t.Fatalf("an EdDSA ticket: %v", err)
	}
	if _, _, err := (&Tickets{Secret: make([]byte, 16), Audience: "edge-1"}).Issue(alice(clk)); err == nil {
		t.Fatal("issued with a 16-byte secret")
	}
	if _, err := (&Tickets{Audience: "edge-1", Now: clk.now}).Parse(tok); err == nil {
		t.Fatal("verified with no secret")
	}
}

// ---------------------------------------------------------------------------
// The HTTP server (sparrow.web.connect, sparrow.web.resources and sparrow.assets.endpoint)
// ---------------------------------------------------------------------------

type fakeHost struct {
	byPrincipal map[string]*schema.Schema
}

func (h *fakeHost) SchemaFor(p string, groups []string) (*schema.Schema, error) {
	if s, ok := h.byPrincipal[p]; ok {
		return s, nil
	}
	return h.byPrincipal[""], nil
}

// memAssets is an AssetSource over assets by hash.
type memAssets map[string][]byte

func (m memAssets) Open(ctx context.Context, hash []byte) ([]byte, bool) {
	b, ok := m[string(hash)]
	return b, ok
}

type webFixture struct {
	srv   *Server
	ts    *httptest.Server
	clk   *fakeClock
	host  *fakeHost
	files memAssets

	private      []byte // a module only alice sees
	public       []byte // a module everyone sees
	asset        []byte // a css file of the private module, by its own kind
	privFacet    uint64 // the facet ID of alice's private facet
	unobtainable []byte // a manifest hash no store holds
	invalid      []byte // a manifest that is not a valid one, served by its hash
	invalidEntry []byte // an entry of the invalid manifest
}

func newWebFixture(t *testing.T) *webFixture {
	t.Helper()
	clk := &fakeClock{t: time.Unix(1_795_737_600, 0)}
	privFile := []byte("export default () => 'private'")
	pubFile := []byte("export default () => 'public'")
	cssFile := []byte(".acme-notes { color: red; }")
	pubEntry := moduleAsset("acme.charts.ui", "1.0.0", "^3.1", pubFile)
	privEntry := moduleWithFiles("acme.notes.ui", "1.0.0", "^3.1", privFile, map[string][]byte{"notes.css": cssFile})
	cssEntry := AssetEntry{Hash: AssetHash(cssFile), Kind: "acme.css", MediaType: "text/css", Size: uint64(len(cssFile)), Name: "notes.css"}
	pubManifest := EncodeManifest(&Manifest{Assets: []AssetEntry{pubEntry}})
	privManifest := EncodeManifest(&Manifest{Assets: []AssetEntry{privEntry, cssEntry}})
	// A manifest that is present but not valid: its own bytes hash to its
	// name, so it is served, but its entries reach nothing.
	h := AssetHash([]byte("entry of an invalid manifest"))
	entry := cbor.AppendMapHead(nil, 3)
	entry = cbor.AppendText(cbor.AppendText(entry, "kind"), "acme.file") // keys not in canonical order
	entry = cbor.AppendBytes(cbor.AppendText(entry, "hash"), h)
	entry = cbor.AppendUint(cbor.AppendText(entry, "size"), 4)
	invalid := cbor.AppendMapHead(nil, 1)
	invalid = cbor.AppendRaw(cbor.AppendText(invalid, "assets"), cbor.AppendRaw(cbor.AppendArrayHead(nil, 1), entry))
	entryHash := AssetHash([]byte("the invalid manifest's asset"))

	everyone := schemaWith(nil, facetWithAssets(16, "acme.charts", pubManifest))
	aliceSc := schemaWith(nil,
		facetWithAssets(16, "acme.charts", pubManifest),
		facetWithAssets(17, "acme.notes", privManifest),
		facetWithAssets(19, "acme.broken", invalid),
	)
	files := memAssets{
		string(AssetHash(pubManifest)): pubManifest, string(AssetHash(privManifest)): privManifest,
		string(AssetHash(privFile)): privFile, string(AssetHash(pubFile)): pubFile,
		string(AssetHash(cssFile)): cssFile, string(AssetHash(invalid)): invalid,
		string(entryHash): []byte("the invalid manifest's asset"),
	}
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{"": everyone, "user:alice": aliceSc}}
	tk := newTickets(t, clk, "edge-1")
	f := &webFixture{clk: clk, host: host, files: files,
		private: AssetHash(privFile), public: AssetHash(pubFile), asset: AssetHash(cssFile),
		invalid: AssetHash(invalid), invalidEntry: entryHash}
	auth := &StaticTokens{Tokens: []StaticToken{{Token: "alice-token", Principal: "user:alice"}, {Token: "bob-token", Principal: "user:bob"}}, Now: clk.now}
	srv, err := NewServer(ServerOptions{Tickets: tk, Auth: auth, Host: host, Assets: files, MinHostAPI: "3.0.0",
		Endpoints:      Endpoints{WebTransport: "https://edge-1/sparrow/wt", WebSocket: "wss://edge-1/sparrow/ws"},
		AllowedOrigins: []string{"https://app.example"}, CertHashes: [][]byte{bytes.Repeat([]byte{7}, 32)}})
	if err != nil {
		t.Fatal(err)
	}
	f.srv = srv
	f.ts = httptest.NewServer(srv)
	t.Cleanup(f.ts.Close)
	return f
}

func (f *webFixture) do(t *testing.T, method, path, token, ctype, origin, body string) *http.Response {
	t.Helper()
	req, _ := http.NewRequest(method, f.ts.URL+path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if ctype != "" {
		req.Header.Set("Content-Type", ctype)
	}
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { resp.Body.Close() })
	return resp
}

func TestConnect(t *testing.T) {
	t.Parallel()
	f := newWebFixture(t)
	const js = "application/json"
	body := `{"client": {"name": "sparrow-web", "version": "1.4.0", "hostApi": "3.2.0"}, "knownSchemaHash": "AbC"}`
	if r := f.do(t, "POST", ConnectPath, "", js, "", body); r.StatusCode != 401 {
		t.Fatalf("no login: %d", r.StatusCode)
	}
	if r := f.do(t, "POST", ConnectPath, "alice-token", "text/plain", "", body); r.StatusCode != 415 {
		t.Fatalf("not JSON: %d", r.StatusCode)
	}
	if r := f.do(t, "GET", ConnectPath, "alice-token", js, "", ""); r.StatusCode != 405 {
		t.Fatalf("GET: %d", r.StatusCode)
	}
	if r := f.do(t, "POST", ConnectPath, "alice-token", js, "https://evil.example", body); r.StatusCode != 403 {
		t.Fatalf("foreign origin: %d", r.StatusCode)
	}
	old := `{"client": {"name": "sparrow-web", "version": "1.0.0", "hostApi": "2.9.0"}}`
	if r := f.do(t, "POST", ConnectPath, "alice-token", js, "", old); r.StatusCode != 426 {
		t.Fatalf("old hostApi: %d", r.StatusCode)
	}
	// A request without client comes from a program that loads no modules,
	// such as a hub's mount sends, is served without the minimum hostApi
	// (no_client_info); one that names a client without a hostApi is still
	// held to it.
	if r := f.do(t, "POST", ConnectPath, "alice-token", js, "", `{}`); r.StatusCode != 200 {
		t.Fatalf("no client: %d", r.StatusCode)
	}
	if r := f.do(t, "POST", ConnectPath, "alice-token", js, "", `{"client": {"name": "x", "version": "1"}}`); r.StatusCode != 400 {
		t.Fatalf("a client without hostApi: %d", r.StatusCode)
	}
	wc := &Client{Base: f.ts.URL, Authorize: func(r *http.Request) { r.Header.Set("Authorization", "Bearer alice-token") }}
	if _, err := wc.Connect(context.Background(), ClientInfo{}, nil); err != nil {
		t.Fatalf("Client.Connect without a client: %v", err)
	}
	r := f.do(t, "POST", ConnectPath, "alice-token", "application/json; charset=utf-8", "https://app.example", body)
	raw, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 {
		t.Fatalf("%d %s", r.StatusCode, raw)
	}
	if r.Header.Get("Access-Control-Allow-Origin") != "https://app.example" || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("headers %v", r.Header)
	}
	// WebTransport first, WebSocket fallback.
	if i, j := bytes.Index(raw, []byte(`"webtransport"`)), bytes.Index(raw, []byte(`"websocket"`)); i < 0 || j < i {
		t.Fatalf("endpoint order: %s", raw)
	}
	var cr ConnectResponse
	if err := json.Unmarshal(raw, &cr); err != nil {
		t.Fatal(err)
	}
	h, _ := f.host.byPrincipal["user:alice"].Hash()
	if cr.SchemaHash != EncodeHash(h) || cr.SchemaURL != SchemaPath+EncodeHash(h) || len(cr.ProtocolVersions) != 1 || cr.ProtocolVersions[0] != session.ProtocolVersion {
		t.Fatalf("response %+v", cr)
	}
	if len(cr.ServerCertificateHashes) != 1 || cr.ServerCertificateHashes[0] != EncodeHash(bytes.Repeat([]byte{7}, 32)) {
		t.Fatalf("cert hashes %v", cr.ServerCertificateHashes)
	}
	c, err := f.srv.Tickets().Verify(cr.Ticket)
	if err != nil {
		t.Fatal(err)
	}
	if c.Subject != "user:alice" || c.Audience != "edge-1" || c.ExpiresAt().UTC().Format(time.RFC3339) != cr.TicketExpiresAt ||
		c.SessionExpiresAt().UTC().Format(time.RFC3339) != cr.SessionExpiresAt {
		t.Fatalf("claims %+v vs %+v", c, cr)
	}
	// The refresh form: only a new ticket, same sub and sid.
	r = f.do(t, "POST", ConnectPath, "alice-token", js, "", `{"refresh": {"endpoint": "wss://edge-1/sparrow/ws"}}`)
	raw, _ = io.ReadAll(r.Body)
	var rr map[string]any
	if err := json.Unmarshal(raw, &rr); err != nil || r.StatusCode != 200 || len(rr) != 1 {
		t.Fatalf("refresh %d %s", r.StatusCode, raw)
	}
	c2, err := f.srv.Tickets().Verify(rr["ticket"].(string))
	if err != nil || c2.Subject != c.Subject || c2.LoginSession != c.LoginSession || c2.ID == c.ID {
		t.Fatalf("refreshed %+v %v", c2, err)
	}
	if r := f.do(t, "POST", ConnectPath, "alice-token", js, "", `{"refresh": {"endpoint": "wss://edge-9/sparrow/ws"}}`); r.StatusCode != 400 {
		t.Fatalf("refresh for another edge: %d", r.StatusCode)
	}
	// CORS preflight.
	if r := f.do(t, "OPTIONS", ConnectPath, "", "", "https://app.example", ""); r.StatusCode != 204 || !strings.Contains(r.Header.Get("Access-Control-Allow-Headers"), "Content-Type") {
		t.Fatalf("preflight %d %v", r.StatusCode, r.Header)
	}
}

func TestConnectCookieNeedsOrigin(t *testing.T) {
	t.Parallel()
	clk := &fakeClock{t: time.Now()}
	auth := AuthenticatorFunc(func(r *http.Request) (*Login, error) {
		if _, err := r.Cookie("session"); err != nil {
			return nil, ErrNoLogin
		}
		return &Login{Principal: "user:alice", Session: "c1", Expires: clk.t.Add(time.Hour), Cookie: true}, nil
	})
	srv, _ := NewServer(ServerOptions{Tickets: newTickets(t, clk, "e"), Auth: auth, Host: &fakeHost{byPrincipal: map[string]*schema.Schema{"": schemaWith(nil)}},
		AllowedOrigins: []string{"https://app.example"}})
	ts := httptest.NewServer(srv)
	defer ts.Close()
	post := func(origin string) int {
		req, _ := http.NewRequest("POST", ts.URL+ConnectPath, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: "session", Value: "x"})
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		return r.StatusCode
	}
	if c := post(""); c != 403 {
		t.Fatalf("cookie login without Origin: %d", c)
	}
	if c := post("https://app.example"); c != 200 {
		t.Fatalf("cookie login with an allowed Origin: %d", c)
	}
}

func TestSchemaResource(t *testing.T) {
	t.Parallel()
	f := newWebFixture(t)
	h, _ := f.host.byPrincipal["user:alice"].Hash()
	path := SchemaPath + EncodeHash(h)
	if r := f.do(t, "GET", path, "", "", "", ""); r.StatusCode != 401 {
		t.Fatalf("no login: %d", r.StatusCode)
	}
	r := f.do(t, "GET", path, "alice-token", "", "", "")
	b, _ := io.ReadAll(r.Body)
	if r.StatusCode != 200 || r.Header.Get("Content-Type") != "application/cbor" || r.Header.Get("Cache-Control") != "private, max-age=31536000, immutable" {
		t.Fatalf("%d %v", r.StatusCode, r.Header)
	}
	sc, err := schema.DecodeSchema(b)
	if err != nil {
		t.Fatal(err)
	}
	if got, _ := sc.Hash(); !bytes.Equal(got, h) {
		t.Fatal("served schema does not match its hash")
	}
	// Alice's schema is never served to bob; unknown hashes are 404.
	if r := f.do(t, "GET", path, "bob-token", "", "", ""); r.StatusCode != 404 {
		t.Fatalf("bob got alice's schema: %d", r.StatusCode)
	}
	if r := f.do(t, "GET", SchemaPath+EncodeHash(append([]byte{1}, make([]byte, 32)...)), "alice-token", "", "", ""); r.StatusCode != 404 {
		t.Fatalf("unknown: %d", r.StatusCode)
	}
	// Through the client, with the hash check.
	cl := &Client{Base: f.ts.URL, Authorize: func(r *http.Request) { r.Header.Set("Authorization", "Bearer alice-token") }}
	if _, _, err := cl.Schema(context.Background(), path, h); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cl.Schema(context.Background(), path, append([]byte{1}, make([]byte, 32)...)); err == nil {
		t.Fatal("hash mismatch not detected by the client")
	}
}

func TestAssetResources(t *testing.T) {
	t.Parallel()
	f := newWebFixture(t)
	pub := AssetURL(f.public)
	priv := AssetURL(f.private)
	css := AssetURL(f.asset)
	// Public: an asset the anonymous view reaches, no login.
	r := f.do(t, "GET", pub, "", "", "", "")
	if r.StatusCode != 200 || r.Header.Get("Cache-Control") != "public, max-age=31536000, immutable" || r.Header.Get("Content-Type") != "text/javascript" {
		t.Fatalf("public: %d %v", r.StatusCode, r.Header)
	}
	if r.Header.Get("X-Content-Type-Options") != "nosniff" || r.Header.Get("Content-Security-Policy") != "sandbox" ||
		r.Header.Get("ETag") != `"`+EncodeHash(f.public)+`"` {
		t.Fatalf("headers %v", r.Header)
	}
	// A hash only alice sees needs her login, whatever the hash: an
	// unauthenticated request learns nothing about which hashes the host
	// holds (asset_authentication).
	if r := f.do(t, "GET", priv, "", "", "", ""); r.StatusCode != 401 {
		t.Fatalf("private without login: %d", r.StatusCode)
	}
	unknown := AssetURL(append([]byte{1}, make([]byte, 32)...))
	if r := f.do(t, "GET", unknown, "", "", "", ""); r.StatusCode != 401 {
		t.Fatalf("unknown without login: %d", r.StatusCode)
	}
	// Authenticated, but no facet the requester sees reaches it: 404 with
	// no-store (unreachable_not_found).
	if r := f.do(t, "GET", priv, "bob-token", "", "", ""); r.StatusCode != 404 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("private for bob: %d %v", r.StatusCode, r.Header)
	}
	if r := f.do(t, "GET", unknown, "alice-token", "", "", ""); r.StatusCode != 404 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("unknown for alice: %d %v", r.StatusCode, r.Header)
	}
	// Private: an asset a facet of alice's schema reaches.
	r = f.do(t, "GET", priv, "alice-token", "", "", "")
	if r.StatusCode != 200 || r.Header.Get("Cache-Control") != "private, max-age=31536000, immutable" || r.Header.Get("Content-Type") != "text/javascript" {
		t.Fatalf("private for alice: %d %v", r.StatusCode, r.Header)
	}
	// A css asset of its own kind, through the manifest.
	if r := f.do(t, "GET", css, "alice-token", "", "", ""); r.StatusCode != 200 || r.Header.Get("Content-Type") != "text/css" {
		t.Fatalf("css: %d %v", r.StatusCode, r.Header)
	}
	// The manifest itself, served by its own hash as application/cbor.
	if r := f.do(t, "GET", AssetURL(f.invalid), "alice-token", "", "", ""); r.StatusCode != 200 || r.Header.Get("Content-Type") != "application/cbor" {
		t.Fatalf("invalid manifest's own bytes: %d %v", r.StatusCode, r.Header)
	}
	// An invalid manifest's entries reach nothing: 404 (not 503), while the
	// manifest's own bytes are served by its hash.
	if r := f.do(t, "GET", AssetURL(f.invalidEntry), "alice-token", "", "", ""); r.StatusCode != 404 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("an invalid manifest's entry: %d %v", r.StatusCode, r.Header)
	}
	// Bytes that do not match the hash are never served: 503, no-store
	// (check_before_serving).
	f.files[string(f.private)] = []byte("tampered")
	if r := f.do(t, "GET", priv, "alice-token", "", "", ""); r.StatusCode != 503 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("hash mismatch: %d %v", r.StatusCode, r.Header)
	}
	delete(f.files, string(f.private))
	// The client checks too.
	cl := &Client{Base: f.ts.URL, Authorize: func(r *http.Request) { r.Header.Set("Authorization", "Bearer alice-token") }}
	if _, hdr, err := cl.Asset(context.Background(), f.public); err != nil || hdr.Get("Cache-Control") == "" {
		t.Fatal(err)
	}
}

// TestAssetMediaTypes: an asset is served with the media type the entries
// reaching it give, application/cbor for a manifest that no entry lists,
// and application/octet-stream when they disagree.
func TestAssetMediaTypes(t *testing.T) {
	t.Parallel()
	clk := &fakeClock{t: time.Unix(1_795_737_600, 0)}
	one := []byte("an asset one facet reaches")
	two := []byte("an asset two facets disagree about")
	agree := []byte("an asset two facets agree about")
	cssOne := AssetEntry{Hash: AssetHash(one), Kind: "acme.css", MediaType: "text/css", Size: uint64(len(one)), Name: "a.css"}
	cssTwo := AssetEntry{Hash: AssetHash(two), Kind: "acme.css", MediaType: "text/css", Size: uint64(len(two)), Name: "b.css"}
	textTwo := AssetEntry{Hash: AssetHash(two), Kind: "acme.text", MediaType: "text/plain", Size: uint64(len(two)), Name: "b.txt"}
	cssAgreeOne := AssetEntry{Hash: AssetHash(agree), Kind: "acme.css", MediaType: "text/css", Size: uint64(len(agree)), Name: "c.css"}
	cssAgreeTwo := AssetEntry{Hash: AssetHash(agree), Kind: "acme.css", MediaType: "text/css", Size: uint64(len(agree)), Name: "d.css"}
	mOne := EncodeManifest(&Manifest{Assets: []AssetEntry{cssOne, cssTwo, cssAgreeOne}})
	mTwo := EncodeManifest(&Manifest{Assets: []AssetEntry{textTwo, cssAgreeTwo}})
	files := memAssets{string(AssetHash(one)): one, string(AssetHash(two)): two, string(AssetHash(agree)): agree, string(AssetHash(mOne)): mOne, string(AssetHash(mTwo)): mTwo}
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{
		// The anonymous view reaches nothing: every asset below is private.
		"":           schemaWith(nil, facetWithAssets(16, "acme.plain", nil)),
		"user:alice": schemaWith(nil, facetWithAssets(16, "acme.one", mOne), facetWithAssets(17, "acme.two", mTwo)),
	}}
	auth := &StaticTokens{Tokens: []StaticToken{{Token: "alice-token", Principal: "user:alice"}}, Now: clk.now}
	srv, err := NewServer(ServerOptions{Tickets: newTickets(t, clk, "edge-1"), Auth: auth, Host: host, Assets: files,
		Endpoints: Endpoints{WebSocket: "wss://edge-1/sparrow/ws"}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	get := func(path string) *http.Response {
		req, _ := http.NewRequest("GET", ts.URL+path, nil)
		req.Header.Set("Authorization", "Bearer alice-token")
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.Body.Close() })
		return r
	}
	if r := get(AssetURL(AssetHash(one))); r.StatusCode != 200 || r.Header.Get("Content-Type") != "text/css" {
		t.Fatalf("one entry: %d %v", r.StatusCode, r.Header)
	}
	// Entries that disagree about the media type.
	if r := get(AssetURL(AssetHash(two))); r.StatusCode != 200 || r.Header.Get("Content-Type") != "application/octet-stream" {
		t.Fatalf("disagreeing entries: %d %v", r.StatusCode, r.Header)
	}
	// Entries that agree: their common media type.
	if r := get(AssetURL(AssetHash(agree))); r.StatusCode != 200 || r.Header.Get("Content-Type") != "text/css" {
		t.Fatalf("agreeing entries: %d %v", r.StatusCode, r.Header)
	}
	// A manifest that no entry lists.
	if r := get(AssetURL(AssetHash(mOne))); r.StatusCode != 200 || r.Header.Get("Content-Type") != "application/cbor" {
		t.Fatalf("a manifest's own bytes: %d %v", r.StatusCode, r.Header)
	}
}

// TestAssetUnavailableManifest: while a manifest the schema needs is
// unobtainable, no hash it could have reached can be decided, and the host
// answers 503 rather than guessing (unavailable_asset).
func TestAssetUnavailableManifest(t *testing.T) {
	t.Parallel()
	clk := &fakeClock{t: time.Unix(1_795_737_600, 0)}
	missing := EncodeManifest(&Manifest{Assets: []AssetEntry{}})
	files := memAssets{}
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{
		"user:alice": schemaWith(nil, facetWithAssets(16, "acme.missing", missing)),
	}}
	auth := &StaticTokens{Tokens: []StaticToken{{Token: "alice-token", Principal: "user:alice"}}, Now: clk.now}
	srv, err := NewServer(ServerOptions{Tickets: newTickets(t, clk, "edge-1"), Auth: auth, Host: host, Assets: files,
		Endpoints: Endpoints{WebSocket: "wss://edge-1/sparrow/ws"}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	get := func(path, token string) *http.Response {
		req, _ := http.NewRequest("GET", ts.URL+path, nil)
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
	// The manifest's own hash: its bytes are unobtainable.
	if r := get(AssetURL(AssetHash(missing)), "alice-token"); r.StatusCode != 503 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("the manifest itself: %d %v", r.StatusCode, r.Header)
	}
	// Any other hash: the host cannot decide without the manifest.
	if r := get(AssetURL(AssetHash([]byte("an entry the manifest may name"))), "alice-token"); r.StatusCode != 503 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("an entry of a missing manifest: %d %v", r.StatusCode, r.Header)
	}
	// Without a login the answer is still LoginRequired, whatever the hash.
	if r := get(AssetURL(AssetHash(missing)), ""); r.StatusCode != 401 {
		t.Fatalf("no login: %d", r.StatusCode)
	}
	// No cache keeps the failure: once the bytes are obtainable they are served.
	files[string(AssetHash(missing))] = missing
	if r := get(AssetURL(AssetHash(missing)), "alice-token"); r.StatusCode != 200 {
		t.Fatalf("after the manifest became obtainable: %d", r.StatusCode)
	}
}

// TestAssetSizeLimits: an asset whose bytes do not have the size its entry
// names, and one over 16 MiB, are refused (check_before_serving,
// large_assets).
func TestAssetSizeLimits(t *testing.T) {
	t.Parallel()
	clk := &fakeClock{t: time.Unix(1_795_737_600, 0)}
	small := []byte("five")
	wrongSize := AssetEntry{Hash: AssetHash(small), Kind: "acme.css", MediaType: "text/css", Size: 999, Name: "a.css"}
	huge := bytes.Repeat([]byte{7}, MaxAsset+1)
	hugeEntry := AssetEntry{Hash: AssetHash(huge), Kind: "acme.blob", MediaType: "application/octet-stream", Size: uint64(len(huge)), Name: "a.bin"}
	manifest := EncodeManifest(&Manifest{Assets: []AssetEntry{wrongSize, hugeEntry}})
	files := memAssets{string(AssetHash(small)): small, string(AssetHash(huge)): huge, string(AssetHash(manifest)): manifest}
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{"": schemaWith(nil, facetWithAssets(16, "acme.one", manifest))}}
	auth := &StaticTokens{Tokens: []StaticToken{{Token: "alice-token", Principal: "user:alice"}}, Now: clk.now}
	srv, err := NewServer(ServerOptions{Tickets: newTickets(t, clk, "edge-1"), Auth: auth, Host: host, Assets: files,
		Endpoints: Endpoints{WebSocket: "wss://edge-1/sparrow/ws"}})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(srv)
	defer ts.Close()
	get := func(path string) *http.Response {
		req, _ := http.NewRequest("GET", ts.URL+path, nil)
		r, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { r.Body.Close() })
		return r
	}
	// A wrong size serves like a hash mismatch.
	if r := get(AssetURL(AssetHash(small))); r.StatusCode != 503 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("wrong size: %d %v", r.StatusCode, r.Header)
	}
	// Over 16 MiB.
	if r := get(AssetURL(AssetHash(huge))); r.StatusCode != 503 || r.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("huge: %d %v", r.StatusCode, r.Header)
	}
}

// ---------------------------------------------------------------------------
// Manifests (sparrow.assets.valid_manifest)
// ---------------------------------------------------------------------------

func TestManifestDecode(t *testing.T) {
	t.Parallel()
	// A canonical round trip.
	css := []byte(".acme-chart { display: block; }\n")
	m := &Manifest{Assets: []AssetEntry{
		{Hash: AssetHash(css), Kind: "acme.css", MediaType: "text/css", Size: uint64(len(css)), Name: "charts.css"},
		moduleWithFiles("acme.charts.ui", "1.4.2", "^3.1", []byte("// module"), map[string][]byte{"charts.css": css}),
	}}
	b := EncodeManifest(m)
	got, err := DecodeManifest(b)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(EncodeManifest(got), b) {
		t.Fatalf("round trip: %x\nwant %x", EncodeManifest(got), b)
	}
	if len(got.Assets) != 2 || got.Assets[0].Kind != "acme.css" || got.Assets[0].Name != "charts.css" ||
		got.Assets[1].Kind != KindModule || got.Assets[1].Name != "acme.charts.ui" || len(got.Assets[1].Meta) == 0 {
		t.Fatalf("decoded %+v", got.Assets)
	}
	// An empty manifest.
	if empty, err := DecodeManifest(EncodeManifest(&Manifest{Assets: []AssetEntry{}})); err != nil || len(empty.Assets) != 0 {
		t.Fatalf("empty: %v", err)
	}
	// Unknown keys are ignored, in the manifest and in its entries.
	unknown := cbor.AppendMapHead(nil, 2)
	unknown = cbor.AppendRaw(cbor.AppendText(unknown, "extra"), cbor.AppendUint(nil, 1))
	unknown = cbor.AppendRaw(cbor.AppendText(unknown, "assets"), cbor.AppendRaw(cbor.AppendArrayHead(nil, 1), func() cbor.Raw {
		e := cbor.AppendMapHead(nil, 5)
		e = cbor.AppendRaw(cbor.AppendText(e, "acme"), cbor.AppendUint(nil, 1))
		e = cbor.AppendBytes(cbor.AppendText(e, "hash"), AssetHash(css))
		e = cbor.AppendText(cbor.AppendText(e, "kind"), "acme.css")
		e = cbor.AppendUint(cbor.AppendText(e, "size"), uint64(len(css)))
		e = cbor.AppendText(cbor.AppendText(e, "mediaType"), "text/css")
		return e
	}()))
	if m, err := DecodeManifest(unknown); err != nil || len(m.Assets) != 1 || m.Assets[0].Name != "" {
		t.Fatalf("unknown keys: %v %+v", err, m)
	}
	// Not in Core Deterministic Encoding.
	nc := cbor.AppendMapHead(nil, 1)
	ncEntry := cbor.AppendMapHead(nil, 3)
	ncEntry = cbor.AppendText(cbor.AppendText(ncEntry, "kind"), "acme.file") // "kind" before "hash": not canonical
	ncEntry = cbor.AppendBytes(cbor.AppendText(ncEntry, "hash"), AssetHash(css))
	ncEntry = cbor.AppendUint(cbor.AppendText(ncEntry, "size"), 4)
	nc = cbor.AppendRaw(cbor.AppendText(nc, "assets"), cbor.AppendRaw(cbor.AppendArrayHead(nil, 1), ncEntry))
	if _, err := DecodeManifest(nc); err == nil {
		t.Fatal("a non-canonical manifest was accepted")
	}
	// Over 1 MiB.
	big := bytes.Repeat([]byte{0x61}, MaxManifest+1)
	if _, err := DecodeManifest(big); err == nil {
		t.Fatal("a manifest over 1 MiB was accepted")
	}
	// A bad hash: 32 bytes, no 0x01.
	entry4 := func(hash []byte, kind string, size func(cbor.Raw) cbor.Raw, media string) cbor.Raw {
		e := cbor.AppendMapHead(nil, 4)
		e = cbor.AppendBytes(cbor.AppendText(e, "hash"), hash)
		e = cbor.AppendText(cbor.AppendText(e, "kind"), kind)
		e = size(cbor.AppendText(e, "size"))
		e = cbor.AppendText(cbor.AppendText(e, "mediaType"), media)
		return e
	}
	withAssets := func(e cbor.Raw) []byte {
		b := cbor.AppendMapHead(nil, 1)
		b = cbor.AppendRaw(cbor.AppendText(b, "assets"), cbor.AppendRaw(cbor.AppendArrayHead(nil, 1), e))
		return b
	}
	if _, err := DecodeManifest(withAssets(entry4(make([]byte, 32), "acme.css", func(k cbor.Raw) cbor.Raw { return cbor.AppendUint(k, 4) }, "text/css"))); err == nil {
		t.Fatal("a 32-byte hash was accepted")
	}
	// A bad kind: outside the grammar of kinds.
	if _, err := DecodeManifest(withAssets(entry4(AssetHash(css), "Acme.Icons", func(k cbor.Raw) cbor.Raw { return cbor.AppendUint(k, 4) }, "image/svg+xml"))); err == nil {
		t.Fatal("a bad kind was accepted")
	}
	// A size that is text.
	if _, err := DecodeManifest(withAssets(entry4(AssetHash(css), "acme.css", func(k cbor.Raw) cbor.Raw { return cbor.AppendText(k, "4") }, "text/css"))); err == nil {
		t.Fatal("a text size was accepted")
	}
	// A required key missing.
	missing := cbor.AppendMapHead(nil, 1)
	missingEntry := cbor.AppendMapHead(nil, 3)
	missingEntry = cbor.AppendBytes(cbor.AppendText(missingEntry, "hash"), AssetHash(css))
	missingEntry = cbor.AppendText(cbor.AppendText(missingEntry, "kind"), "acme.css")
	missingEntry = cbor.AppendUint(cbor.AppendText(missingEntry, "size"), 4)
	missing = cbor.AppendRaw(cbor.AppendText(missing, "assets"), cbor.AppendRaw(cbor.AppendArrayHead(nil, 1), missingEntry))
	if _, err := DecodeManifest(missing); err == nil {
		t.Fatal("an entry without mediaType was accepted")
	}
	// meta is Map(String, Any): a map with text keys.
	withMeta := func(meta cbor.Raw) []byte {
		e := cbor.AppendMapHead(nil, 5)
		e = cbor.AppendBytes(cbor.AppendText(e, "hash"), AssetHash(css))
		e = cbor.AppendText(cbor.AppendText(e, "kind"), "acme.css")
		e = cbor.AppendRaw(cbor.AppendText(e, "meta"), meta)
		e = cbor.AppendUint(cbor.AppendText(e, "size"), uint64(len(css)))
		e = cbor.AppendText(cbor.AppendText(e, "mediaType"), "text/css")
		return withAssets(e)
	}
	if _, err := DecodeManifest(withMeta(cbor.AppendUint(nil, 5))); err == nil {
		t.Fatal("a meta that is not a map was accepted")
	}
	nonTextKey := cbor.AppendMapHead(nil, 1)
	nonTextKey = cbor.AppendUint(nonTextKey, 1)
	nonTextKey = cbor.AppendUint(nonTextKey, 0)
	if _, err := DecodeManifest(withMeta(nonTextKey)); err == nil {
		t.Fatal("a meta with a key that is not text was accepted")
	}
	textKey := cbor.AppendMapHead(nil, 1)
	textKey = cbor.AppendText(textKey, "k")
	textKey = cbor.AppendUint(textKey, 1)
	if _, err := DecodeManifest(withMeta(textKey)); err != nil {
		t.Fatalf("a meta map was refused: %v", err)
	}
}

// ---------------------------------------------------------------------------
// Web modules (sparrow.web.modules)
// ---------------------------------------------------------------------------

func moduleNames(ms []*Module) string {
	var s []string
	for _, m := range ms {
		s = append(s, m.ID+"@"+m.Version)
	}
	return strings.Join(s, ",")
}

func reasons(rs []Rejection) map[string]string {
	m := map[string]string{}
	for _, r := range rs {
		m[r.ID] = r.Reason
	}
	return m
}

func TestModulesOf(t *testing.T) {
	t.Parallel()
	file := []byte("// module")
	css := []byte(".x {}")
	m := &Manifest{Assets: []AssetEntry{
		moduleWithFiles("acme.charts.ui", "1.4.2", "^3.1", file, map[string][]byte{"charts.css": css}),
		fileAsset("charts.css", css),
		// Out of its facet's scope: skipped, not an error.
		moduleAsset("other.ui", "1.0.0", "^3.1", file),
		// A module whose files name no web.file entry of the manifest.
		moduleWithFiles("acme.charts.duo", "1.0.0", "^3.1", file, map[string][]byte{"duo.css": []byte("missing")}),
		// A kind the client does not know: ignored.
		AssetEntry{Hash: AssetHash(css), Kind: "acme.icon", MediaType: "image/svg+xml", Size: uint64(len(css))},
	}}
	mods, rej := ModulesOf("acme.charts", m)
	if moduleNames(mods) != "acme.charts.ui@1.4.2" {
		t.Fatalf("modules %s", moduleNames(mods))
	}
	if len(mods[0].Files) != 1 || !bytes.Equal(mods[0].Files["charts.css"], AssetHash(css)) {
		t.Fatalf("files %v", mods[0].Files)
	}
	if reasons(rej)["other.ui"] == "" || reasons(rej)["acme.charts.duo"] == "" {
		t.Fatalf("rejections %v", rej)
	}
	if len(rej) != 2 {
		t.Fatalf("rejections %v", rej)
	}
}

func TestAccept(t *testing.T) {
	t.Parallel()
	file := []byte("// module")
	charts := EncodeManifest(&Manifest{Assets: []AssetEntry{moduleAsset("acme.charts.ui", "1.4.2", "^3.1", file)}})
	core := EncodeManifest(&Manifest{Assets: []AssetEntry{moduleAsset("acme.core.boot", "3.1.0", "^3.1", []byte("// core"))}})
	other := EncodeManifest(&Manifest{Assets: []AssetEntry{moduleAsset("other.ui", "1.0.0", "^3.1", []byte("// other"))}})
	missing := EncodeManifest(&Manifest{Assets: []AssetEntry{}})
	sc := schemaWith(nil,
		facetWithAssets(16, "acme.charts", charts),
		facetWithAssets(17, "acme.core", core),
		facetWithAssets(18, "acme.third", other),
		facetWithAssets(19, "acme.none", missing),
		facetWithAssets(20, "acme.plain", nil),
		facetWithAssets(1, "sparrow.reserved", charts), // ignored: a reserved ID
	)
	manifests := map[string]*Manifest{}
	for _, b := range [][]byte{charts, core, other, missing} {
		m, err := DecodeManifest(b)
		if err != nil {
			t.Fatal(err)
		}
		manifests[EncodeHash(AssetHash(b))] = m
	}
	acc, rej := Accept(sc, manifests, "3.2.0")
	if moduleNames(acc) != "acme.charts.ui@1.4.2,acme.core.boot@3.1.0" || len(rej) != 1 || reasons(rej)["other.ui"] == "" {
		t.Fatalf("accepted %s, rejected %v", moduleNames(acc), rej)
	}
	// hostApi outside the modules' ranges.
	if _, rej := Accept(sc, manifests, "2.0.0"); len(rej) != 3 ||
		reasons(rej)["acme.charts.ui"] != ReasonHostAPI || reasons(rej)["other.ui"] == ReasonHostAPI {
		t.Fatalf("hostApi: %v", rej)
	}
	// A facet whose manifest the client does not hold contributes nothing
	// (and does not report its modules).
	delete(manifests, EncodeHash(AssetHash(charts)))
	acc, rej = Accept(sc, manifests, "3.2.0")
	if moduleNames(acc) != "acme.core.boot@3.1.0" || len(rej) != 1 || reasons(rej)["other.ui"] == "" {
		t.Fatalf("without the manifest: %s %v", moduleNames(acc), rej)
	}
}

func TestCheckFacet(t *testing.T) {
	t.Parallel()
	f := facetWithAssets(16, "acme.notes", []byte("manifest"))
	if err := CheckFacet(&f); err != nil {
		t.Fatal(err)
	}
	plain := facetWithAssets(16, "acme.notes", nil)
	if err := CheckFacet(&plain); err != nil {
		t.Fatal(err)
	}
	for _, raw := range [][]byte{
		cbor.AppendText(nil, "a hash as text"),
		cbor.AppendBytes(nil, make([]byte, 32)),
		cbor.AppendBytes(nil, append([]byte{2}, make([]byte, 32)...)),
	} {
		bad := facetWithAssets(16, "acme.notes", nil)
		bad.Annotations[AnnAssets] = raw
		if err := CheckFacet(&bad); err == nil {
			t.Fatalf("accepted %x", raw)
		}
		// ManifestHash reports the same shape.
		if _, ok, err := ManifestHash(&bad); ok || err == nil {
			t.Fatalf("ManifestHash accepted %x", raw)
		}
	}
	// A facet with no annotation names no manifest.
	if h, ok, err := ManifestHash(&plain); ok || h != nil || err != nil {
		t.Fatalf("no annotation: %x %v %v", h, ok, err)
	}
}

func TestParseTopLevel(t *testing.T) {
	t.Parallel()
	m := func(kv ...any) []byte {
		b := cbor.AppendMapHead(nil, len(kv)/2)
		for i := 0; i < len(kv); i += 2 {
			b = cbor.AppendRaw(cbor.AppendText(b, kv[i].(string)), kv[i+1].(cbor.Raw))
		}
		return b
	}
	good := m(AnnApply, cbor.Raw(cbor.AppendText(nil, "reload")), "web.layout", cbor.Raw(cbor.AppendUint(nil, 1)))
	anns, err := ParseTopLevel(good)
	if err != nil || len(anns) != 2 {
		t.Fatalf("%v %v", anns, err)
	}
	for _, bad := range [][]byte{
		m("sparrow.x", cbor.Raw(cbor.AppendUint(nil, 1))),
		m(AnnApply, cbor.Raw(cbor.AppendText(nil, "now"))),
	} {
		if _, err := ParseTopLevel(bad); err == nil {
			t.Fatalf("accepted %x", bad)
		}
	}
}

func TestRanges(t *testing.T) {
	t.Parallel()
	cases := []struct {
		r  string
		in []string
		ex []string
	}{
		{"^3.1", []string{"3.1.0", "3.9.9"}, []string{"3.0.9", "4.0.0", "3.2.0-beta"}},
		{"^0.2.3", []string{"0.2.3", "0.2.9"}, []string{"0.3.0"}},
		{"~3.1", []string{"3.1.5"}, []string{"3.2.0"}},
		{">=3.0.0 <4", []string{"3.5.0"}, []string{"4.0.0", "2.9.9"}},
		{"3.x || 5", []string{"3.0.1", "5.2.0"}, []string{"4.0.0"}},
		{"*", []string{"1.0.0"}, nil},
		{"3.2.0-rc.1", []string{"3.2.0-rc.1"}, []string{"3.2.0"}},
	}
	for _, c := range cases {
		r, err := ParseRange(c.r)
		if err != nil {
			t.Fatalf("%s: %v", c.r, err)
		}
		for _, v := range c.in {
			if !r.Contains(v) {
				t.Errorf("%s should contain %s", c.r, v)
			}
		}
		for _, v := range c.ex {
			if r.Contains(v) {
				t.Errorf("%s should not contain %s", c.r, v)
			}
		}
	}
	if _, err := ParseRange("banana"); err == nil {
		t.Fatal("bad range parsed")
	}
}
