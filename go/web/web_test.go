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

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
)

// ---------------------------------------------------------------------------
// Fixtures
// ---------------------------------------------------------------------------

// facetNamed is a facet with one method.
func facetNamed(id uint64, name string) schema.Facet {
	return schema.Facet{ID: id, Name: name, Version: "1.0.0", Types: []schema.TypeDef{}, Sigils: []schema.Sigil{},
		Retired: []schema.Retired{}, Annotations: schema.Annotations{},
		Services: []schema.Service{{ID: 0, Name: "S", Annotations: schema.Annotations{}, Methods: []schema.Method{
			{ID: 0, Name: "m", Input: schema.Named(schema.TypeUnit), Output: schema.Named(schema.TypeString), Errors: []uint64{}, Annotations: schema.Annotations{}},
		}}}}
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
// The HTTP server (sparrow.web.connect and sparrow.web.resources)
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

type webFixture struct {
	srv  *Server
	ts   *httptest.Server
	clk  *fakeClock
	host *fakeHost
}

func newWebFixture(t *testing.T) *webFixture {
	t.Helper()
	clk := &fakeClock{t: time.Unix(1_795_737_600, 0)}
	everyone := schemaWith(nil, facetNamed(16, "acme.charts"))
	aliceSc := schemaWith(nil, facetNamed(16, "acme.charts"), facetNamed(17, "acme.notes"))
	host := &fakeHost{byPrincipal: map[string]*schema.Schema{"": everyone, "user:alice": aliceSc}}
	tk := newTickets(t, clk, "edge-1")
	f := &webFixture{clk: clk, host: host}
	auth := &StaticTokens{Tokens: []StaticToken{{Token: "alice-token", Principal: "user:alice"}, {Token: "bob-token", Principal: "user:bob"}}, Now: clk.now}
	srv, err := NewServer(ServerOptions{Tickets: tk, Auth: auth, Host: host,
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
	body := `{"client": {"name": "sparrow-web", "version": "1.4.0"}, "knownSchemaHash": "AbC"}`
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
	// A request without client, such as a hub's mount sends, is served.
	if r := f.do(t, "POST", ConnectPath, "alice-token", js, "", `{}`); r.StatusCode != 200 {
		t.Fatalf("no client: %d", r.StatusCode)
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
