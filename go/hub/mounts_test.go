package hub

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/client"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/keyauth"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/websocket"
	"github.com/aiviarium/sparrow/go/web"
	"github.com/aiviarium/sparrow/go/wire"
)

const (
	ada = "user:ada@login.example.com"
	bo  = "user:bo@login.example.com"
	cy  = "user:cy@login.example.com"
	dee = "user:dee@login.example.com"
)

// mountSeed is the seed of the key every key mount of these tests signs in
// with (test only).
var mountSeed = bytes.Repeat([]byte{7}, 32)

func mountKeyPrincipal(t *testing.T) string {
	t.Helper()
	k, err := keyauth.FromSeed(mountSeed)
	if err != nil {
		t.Fatal(err)
	}
	return k.Principal()
}

// upstream is a hub the tests mount: a TLS server with its WebSocket
// session endpoint and the Web Profile (a test issuer: static tokens), and
// a node acme with the facets acme.notes and acme.
type upstream struct {
	f      *fixture
	srv    *httptest.Server
	wss    string
	origin string
	pin    []byte
	tk     *web.Tickets
	web    *web.Server

	acme *nd.Node
	// manifest, when set before the node dials in, is the asset manifest
	// acme.notes names in sparrow.assets, and files what the upstream
	// serves by hash (the manifest's own bytes included).
	manifest *assets.Manifest
	files    fileMap
	public   bool // the anonymous view lists acme.notes
	// override answers /sparrow/assets requests instead of the Web Profile; modAuth
	// records each one's Authorization header.
	override http.HandlerFunc
	modMu    sync.Mutex
	modAuth  []string
	calls    atomic.Int32 // calls that reached the node's methods
	seenMu   sync.Mutex
	seen     []string // "<principal>" of each whoami
}

// newUpstream starts an upstream. Its hub grants the mount's principals
// (the key's, and ada, who signs in with "ada-token") use on acme.*.
func newUpstream(t *testing.T, tune func(*Options)) *upstream {
	return newUpstreamTickets(t, tune, false)
}

// newUpstreamTickets is newUpstream; with split the Web Profile signs the
// tickets with another key than the hub verifies them with, so that every
// ticket is refused at the start of a session.
func newUpstreamTickets(t *testing.T, tune func(*Options), split bool) *upstream {
	return newUpstreamSetup(t, tune, split, nil)
}

// newUpstreamSetup is newUpstreamTickets; setup changes the upstream before
// its web server and node start.
func newUpstreamSetup(t *testing.T, tune func(*Options), split bool, setup func(*upstream)) *upstream {
	t.Helper()
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	tk := &web.Tickets{Key: key, Audience: "test-edge"}
	issuer := tk
	if split {
		_, other, _ := ed25519.GenerateKey(rand.Reader)
		issuer = &web.Tickets{Key: other, Audience: "test-edge"}
	}
	f := newFixture(t, func(o *Options) {
		o.Keys = true
		o.Authenticate = TicketAuth(tk)
		if tune != nil {
			tune(o)
		}
	})
	u := &upstream{f: f, tk: tk, files: fileMap{}}
	if setup != nil {
		setup(u)
	}
	if u.manifest != nil {
		mb := assets.Encode(u.manifest)
		u.files[string(assets.Hash(mb))] = mb
	}
	mux := http.NewServeMux()
	u.srv = httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, web.AssetsPath) {
			u.modMu.Lock()
			u.modAuth = append(u.modAuth, r.Header.Get("Authorization"))
			u.modMu.Unlock()
			if u.override != nil {
				u.override(w, r)
				return
			}
		}
		mux.ServeHTTP(w, r)
	}))
	u.srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	u.srv.StartTLS()
	t.Cleanup(u.srv.Close)
	u.origin = u.srv.URL
	u.wss = "wss" + strings.TrimPrefix(u.srv.URL, "https") + "/sparrow/ws"
	u.pin = PinFor(u.srv.Certificate())
	mux.Handle("/sparrow/ws", f.h.WebSocketHandler(func(*http.Request) bool { return true }))
	auth := &web.StaticTokens{Tokens: []web.StaticToken{{Token: "ada-token", Principal: ada}}, SessionLifetime: time.Hour}
	var err error
	u.web, err = web.NewServer(web.ServerOptions{Tickets: issuer, Auth: auth, Host: f.h, Assets: assets.NewReader(u.files), Endpoints: web.Endpoints{WebSocket: u.wss}})
	if err != nil {
		t.Fatal(err)
	}
	u.web.Mount(mux)

	f.secret("acme-1", "cred-acme")
	gs := policy(grant(mountKeyPrincipal(t), "acme.*", "use"), grant(ada, "acme.*", "use"))
	if u.public {
		gs = append(gs, grant("*", "acme.notes", "use"))
	}
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")}, Grants: gs})
	u.acme, err = dialInNode(t, f, "websocket", "acme", "cred-acme", u.notesFacet(), u.acmeFacet())
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	return u
}

// notesFacet is acme.notes: ping answers, whoami says who the hub says the
// caller is, and danger needs manage.
func (u *upstream) notesFacet() *nd.Facet {
	b := nd.NewFacet("acme.notes", "1.0.0")
	if u.manifest != nil {
		b.Annotation(assets.Annotation, cbor.AppendBytes(nil, assets.Hash(assets.Encode(u.manifest))))
	}
	svc := b.Service("Notes")
	svc.Method("ping", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		u.calls.Add(1)
		return "pong", nil
	})
	svc.Method("whoami", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		u.calls.Add(1)
		p, _, _ := c.Metadata().Principal()
		return p, nil
	})
	svc.Method("danger", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		u.calls.Add(1)
		return "done", nil
	}, nd.Annotate(adminiface.LevelAnnotation, cbor.AppendText(nil, "manage")))
	return b.MustBuild()
}

func (u *upstream) acmeFacet() *nd.Facet {
	b := nd.NewFacet("acme", "1.0.0")
	b.Service("Acme").Method("ping", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		return "pong", nil
	})
	return b.MustBuild()
}

func (u *upstream) keyMount() *admin.NodeConfig {
	return &admin.NodeConfig{Link: admin.Mounted(admin.Mount{Key: &admin.MountKey{URL: u.wss, Secret: "office-key", Pin: u.pin}})}
}

func (u *upstream) loginMount(source string) *admin.NodeConfig {
	return &admin.NodeConfig{Link: admin.Mounted(admin.Mount{Login: &admin.MountLogin{Origin: u.origin, Source: source, Pin: u.pin}})}
}

// sources are the credential sources a mounting hub has, changeable by a
// test.
type sources struct {
	mu sync.Mutex
	m  map[string]client.TokenSource
}

func (s *sources) set(name string, src client.TokenSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]client.TokenSource{}
	}
	if src == nil {
		delete(s.m, name)
		return
	}
	s.m[name] = src
}

func (s *sources) lookup(name string) (client.TokenSource, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	src, ok := s.m[name]
	return src, ok
}

// mounting starts the hub that mounts: its own clock when clk is given, the
// credential sources srcs, and users bo, cy and dee.
func mounting(t *testing.T, clk *testutil.FakeClock, srcs *sources, tune ...func(*Options)) *fixture {
	t.Helper()
	m := newFixture(t, func(o *Options) {
		if clk != nil {
			o.Clock = clk
		}
		if srcs != nil {
			o.CredentialSources = srcs.lookup
		}
		o.Tokens = append(o.Tokens,
			Credential{Token: "bo-token", Principal: bo},
			Credential{Token: "cy-token", Principal: cy},
			Credential{Token: "dee-token", Principal: dee})
		for _, f := range tune {
			f(o)
		}
	})
	m.secret("office-key", string(mountSeed))
	return m
}

func officeConnected(t *testing.T, m *fixture) {
	t.Helper()
	testutil.Eventually(t, 15*time.Second, func() bool {
		return m.h.Admin().NodeStates()["office"].State == admin.Connected
	}, "the mount office did not connect: %+v", m.h.Admin().NodeStates()["office"])
}

func peerFacetNames(cli *nd.Node) []string {
	var out []string
	for _, f := range cli.Session().PeerSchema().Schema().Facets {
		out = append(out, f.Name)
	}
	return out
}

// TestMountListsAndCalls: a key mount and a login mount (against the Web
// Profile of a test issuer) list the upstream's facets as office/<name>,
// without any facet of the upstream's own, and calls through them are made
// as the mount principal.
func TestMountListsAndCalls(t *testing.T) {
	t.Parallel()
	for _, kind := range []string{"key", "login"} {
		t.Run(kind, func(t *testing.T) {
			t.Parallel()
			u := newUpstream(t, nil)
			srcs := &sources{}
			srcs.set("desktop", client.StaticToken("ada-token"))
			m := mounting(t, nil, srcs)
			want, cfg := mountKeyPrincipal(t), u.keyMount()
			if kind == "login" {
				want, cfg = ada, u.loginMount("desktop")
			}
			m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": cfg},
				Grants: policy(grant("user:alice", "office/*", "use"))})
			officeConnected(t, m)

			cli := m.client("websocket", aliceToken)
			waitFacet(t, cli, "office/acme.notes")
			waitFacet(t, cli, "office/acme")
			for _, n := range peerFacetNames(cli) {
				if strings.HasPrefix(n, "office/sparrow") {
					t.Fatalf("the mount lists %q", n)
				}
			}
			if v, err := cli.Call(tctx(t), "office/acme.notes", "ping", nil); err != nil || v != "pong" {
				t.Fatalf("ping: %v %v", v, err)
			}
			// The upstream decides by the mount's principal, never alice.
			if v, err := cli.Call(tctx(t), "office/acme.notes", "whoami", nil); err != nil || v != want {
				t.Fatalf("whoami: %v %v, want %s", v, err, want)
			}
			if ep := m.h.LinkEndpoint("office"); ep != u.wss {
				t.Fatalf("LinkEndpoint %q, want %q", ep, u.wss)
			}
			if m.h.LinkEndpoint("nope") != "" {
				t.Fatal("an endpoint for a node that is no mount")
			}
			// A mount is one way: the upstream sees no node, and has nothing to call.
			if st := u.f.h.Stats(); len(st.Nodes) != 1 {
				t.Fatalf("the upstream's nodes: %+v", st.Nodes)
			}
		})
	}
}

// TestMountOverWebTransport: a key mount over https.
func TestMountOverWebTransport(t *testing.T) {
	t.Parallel()
	u := newUpstream(t, nil)
	m := mounting(t, nil, nil)
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": {Link: admin.Mounted(admin.Mount{
		Key: &admin.MountKey{URL: u.f.wtURL, Secret: "office-key", Pin: u.f.pin}})}},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, m)
	cli := m.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.notes")
	if v, err := cli.Call(tctx(t), "office/acme.notes", "whoami", nil); err != nil || v != mountKeyPrincipal(t) {
		t.Fatalf("whoami: %v %v", v, err)
	}
	if ep := m.h.LinkEndpoint("office"); ep != u.f.wtURL {
		t.Fatalf("LinkEndpoint %q", ep)
	}
}

// A key mount whose secret holds a 64-byte seed signs in to the upstream
// with an mldsa65-ed25519 key (sparrow.hub.mounts.key_mount).
func TestMountCompositeKey(t *testing.T) {
	t.Parallel()
	u := newUpstream(t, nil)
	seed := bytes.Repeat([]byte{9}, 64) // test only
	k, err := keyauth.FromSeed(seed)
	if err != nil || k.Type() != keyauth.MLDSA65Ed25519 {
		t.Fatalf("a 64-byte seed: %v %v", k, err)
	}
	u.f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Grants: policy(grant(k.Principal(), "acme.*", "use"))})
	m := mounting(t, nil, nil)
	m.secret("composite-key", string(seed))
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": {Link: admin.Mounted(admin.Mount{
		Key: &admin.MountKey{URL: u.wss, Secret: "composite-key", Pin: u.pin}})}},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, m)
	cli := m.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.notes")
	if v, err := cli.Call(tctx(t), "office/acme.notes", "whoami", nil); err != nil || v != k.Principal() {
		t.Fatalf("whoami: %v %v, want %s", v, err, k.Principal())
	}
}

// TestMountWrongPin: the pin is checked at the session endpoint of a key
// mount and at both /sparrow/connect and the session endpoint of a login
// mount.
func TestMountWrongPin(t *testing.T) {
	t.Parallel()
	u := newUpstream(t, nil)
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	m := mounting(t, nil, srcs)
	bad := append([]byte{}, u.pin...)
	bad[0] ^= 0xff
	for name, cfg := range map[string]*admin.NodeConfig{
		"key":   {Link: admin.Mounted(admin.Mount{Key: &admin.MountKey{URL: u.wss, Secret: "office-key", Pin: bad}})},
		"login": {Link: admin.Mounted(admin.Mount{Login: &admin.MountLogin{Origin: u.origin, Source: "desktop", Pin: bad}})},
	} {
		m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": cfg}})
		testutil.Eventually(t, 15*time.Second, func() bool {
			st := m.h.Admin().NodeStates()["office"]
			return st.State == admin.Offline && st.Message != nil && strings.Contains(*st.Message, "pin")
		}, "%s: the pin was not checked: %+v", name, m.h.Admin().NodeStates()["office"])
	}
	// The pin is the only check: the answer's certificate hashes do not
	// replace it, and a right pin connects.
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")}})
	officeConnected(t, m)
}

// TestMountCallTable: every row of hub.mounts.cases for the calls through a
// mount. The mount signs in as ada; the mounting hub holds the grants
// {bo, office/*, use} and {cy, office/acme.*, manage}, and ada has use on
// acme.* at the upstream.
func TestMountCallTable(t *testing.T) {
	t.Parallel()
	u := newUpstream(t, nil)
	srcs := &sources{}
	srcs.set("desktop", client.StaticToken("ada-token"))
	m := mounting(t, nil, srcs)
	m.secret("proxy-1", "proxy-cred")
	m.secret("c-1", "c-cred")
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{
		"office": u.loginMount("desktop"),
		"proxy":  dialInConfig("proxy-1"),
		"hub-c":  peerDialIn("c-1"),
	}, Grants: policy(
		grant(bo, "office/*", "use"),
		grant(cy, "office/acme.*", "manage"),
		grant("node:hub-c", "*", "use"),
		grant("node:proxy", "office/*", "use"),
		grant("peer:hub-c/user:carol", "proxy", "use"),
		grant("peer:hub-c/user:carol", "office/*", "use"),
	)})
	officeConnected(t, m)
	ctx := tctx(t)
	boC := m.client("websocket", "bo-token")
	cyC := m.client("websocket", "cy-token")
	deeC := m.client("websocket", "dee-token")
	notes := waitFacet(t, boC, "office/acme.notes")
	waitFacet(t, cyC, "office/acme.notes")

	deniedBy := func(err error, who string) {
		t.Helper()
		mustCode(t, err, status.PermissionDenied)
		if !strings.Contains(err.Error(), who) {
			t.Fatalf("denied by the wrong hub: %v (want %s named)", err, who)
		}
	}

	// bo, use: forwarded and answered, as the mount principal.
	if v, err := boC.Call(ctx, "office/acme.notes", "whoami", nil); err != nil || v != ada {
		t.Fatalf("bo use: %v %v", v, err)
	}
	// bo, manage: refused by the mounting hub; the upstream never sees it.
	before := u.calls.Load()
	_, err := boC.Call(ctx, "office/acme.notes", "danger", nil)
	deniedBy(err, bo)
	// cy, manage: forwarded, and refused by the upstream, which decides by ada.
	_, err = cyC.Call(ctx, "office/acme.notes", "danger", nil)
	deniedBy(err, ada)
	// dee, use: no grant at the mounting hub, whom the upstream's grants for
	// ada would have allowed.
	if deeC.Session().PeerFacet("office/acme.notes") != nil {
		t.Fatal("dee sees office/acme.notes")
	}
	// The facet is not in dee's schema, so the call never gets as far as the
	// hub; the hub's own decision is permission_denied.
	m.h.mu.Lock()
	lf, _ := m.h.facetLocked(notes)
	m.h.mu.Unlock()
	if lf == nil || lf.ref.Name != "office/acme.notes" {
		t.Fatalf("facet %d is %+v", notes, lf)
	}
	_, _, code, msg := m.h.authorizeCall(notes, 0, &lf.def.Services[0].Methods[0], []Actor{{Principal: dee}})
	if code != status.PermissionDenied || !strings.Contains(msg, dee) {
		t.Fatalf("dee: %v %s", code, msg)
	}
	if got := u.calls.Load(); got != before {
		t.Fatalf("the upstream saw %d calls it should not have", got-before)
	}

	// A node with the context of a call from a peer: refused by the
	// mounting hub, never forwarded.
	var cCalls atomic.Int32
	c := fakePeer(t, m, "hub-c", "c-cred", &cCalls)
	p := newMountProxy(t, m)
	waitFacet(t, c, "proxy")
	call := func(method string) error {
		md := wire.Metadata{}
		md.SetPrincipal("user:carol")
		cl, err := c.Open(ctx, "proxy", method, "x", &session.CallOptions{Metadata: md})
		if err != nil {
			return err
		}
		_, err = cl.Response(ctx)
		return err
	}
	if err := call("asSelf"); err != nil {
		t.Fatalf("the proxy as itself: %v", err)
	}
	before = u.calls.Load()
	err = call("viaContext")
	mustCode(t, err, status.PermissionDenied)
	if !strings.Contains(err.Error(), "over a mount") {
		t.Fatalf("not refused as a chain over a mount: %v", err)
	}
	if u.calls.Load() != before {
		t.Fatal("the refused call reached the upstream")
	}
	_ = p

	// What the peer sees: no facet of the mount (no_reexport).
	for _, n := range peerFacetNames(c) {
		if strings.HasPrefix(n, "office/") {
			t.Fatalf("the peer sees %q", n)
		}
	}
	if u.calls.Load() != before {
		t.Fatal("a peer's call reached the upstream")
	}
}

// newMountProxy is the dial-in node proxy whose methods call
// office/acme.notes: viaContext for the caller, asSelf as itself.
func newMountProxy(t *testing.T, f *fixture) *nd.Node {
	var n *nd.Node
	b := nd.NewFacet("proxy", "1.0.0")
	svc := b.Service("Proxy")
	svc.Method("viaContext", nd.String, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		return n.CallFor(ctx, c, "office/acme.notes", "ping", nil)
	})
	svc.Method("asSelf", nd.String, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		return n.Call(ctx, "office/acme.notes", "ping", nil)
	})
	var err error
	n, err = dialInNode(t, f, "websocket", "proxy", "proxy-cred", b.MustBuild())
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "proxy", true)
	waitFacet(t, n, "office/acme.notes")
	return n
}

// fakeUpstream is a program that serves a node's facets over a WebSocket
// session endpoint for key mounts, and records what the mounting hub sends.
type fakeUpstream struct {
	n      *nd.Node
	wss    string
	pin    []byte
	mu     sync.Mutex
	auds   []string
	meta   []wire.Metadata
	nconns atomic.Int32
}

func serveFake(t *testing.T, n *nd.Node) *fakeUpstream {
	t.Helper()
	fu := &fakeUpstream{n: n}
	srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := websocket.Accept(w, r, &websocket.AcceptOptions{CheckOrigin: func(*http.Request) bool { return true }})
		if err != nil {
			return
		}
		fu.nconns.Add(1)
		_ = n.Serve(context.Background(), c, func(a *wire.Auth) error {
			cl, err := keyauth.Verify(a, nil, time.Now())
			if err != nil {
				return &session.Error{Code: status.Unauthenticated, Message: err.Error()}
			}
			fu.mu.Lock()
			fu.auds = append(fu.auds, cl.Audience)
			fu.mu.Unlock()
			return nil
		})
	}))
	srv.Config.ErrorLog = log.New(io.Discard, "", 0)
	srv.StartTLS()
	t.Cleanup(srv.Close)
	fu.wss = "wss" + strings.TrimPrefix(srv.URL, "https") + "/"
	fu.pin = PinFor(srv.Certificate())
	return fu
}

func (fu *fakeUpstream) record(c *session.ServerCall) {
	fu.mu.Lock()
	fu.meta = append(fu.meta, c.Metadata().Clone())
	fu.mu.Unlock()
}

func (fu *fakeUpstream) mount(secret string) *admin.NodeConfig {
	return &admin.NodeConfig{Link: admin.Mounted(admin.Mount{Key: &admin.MountKey{URL: fu.wss, Secret: secret, Pin: fu.pin}})}
}

// TestMountForwardsNoCallerMetadata: a call forwarded over a mount carries no
// context, principal or groups, whatever the caller sent, and the key
// credential names the URL's origin as its audience. A notification neither.
func TestMountForwardsNoCallerMetadata(t *testing.T) {
	t.Parallel()
	n := nd.New(nd.Options{})
	fu := serveFake(t, n)
	var notified = make(chan struct{}, 1)
	b := nd.NewFacet("acme.notes", "1.0.0")
	svc := b.Service("Notes")
	svc.Method("ping", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		fu.record(c)
		return "pong", nil
	})
	svc.Notification("poke", nd.Unit, func(ctx context.Context, c *session.ServerCall) error {
		fu.record(c)
		notified <- struct{}{}
		return nil
	})
	// Facets the mount must skip, and the one it lists.
	other := nd.NewFacet("sparrow.hub.admin", "1.0.0")
	other.Service("X").Method("m", nd.Unit, nd.Unit, nil)
	for _, f := range []*nd.Facet{b.MustBuild(), other.MustBuild(), plainFacet("sparrow"), plainFacet("sparrow.interfaces"), plainFacet("acme")} {
		if _, err := n.Add(tctx(t), f); err != nil {
			t.Fatal(err)
		}
	}
	m := mounting(t, nil, nil)
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": fu.mount("office-key")},
		Grants: policy(grant("user:alice", "office/*", "use"), grant("group:eng", "office/*", "use"))})
	officeConnected(t, m)
	cli := m.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.notes")
	waitFacet(t, cli, "office/acme")
	var got []string
	for _, f := range peerFacetNames(cli) {
		if strings.HasPrefix(f, "office/") {
			got = append(got, f)
		}
	}
	if len(got) != 2 {
		t.Fatalf("the mount lists %v, want office/acme and office/acme.notes only", got)
	}

	// The caller names a principal, groups and a context of its own.
	md := wire.Metadata{}
	md.SetPrincipal("user:mallory")
	md.SetGroups([]string{"group:root"})
	md.SetContext(bytes.Repeat([]byte{1}, 16))
	cl, err := cli.Open(tctx(t), "office/acme.notes", "ping", nil, &session.CallOptions{Metadata: md})
	if err == nil {
		_, err = cl.Response(tctx(t))
	}
	if err != nil {
		t.Fatalf("ping: %v", err)
	}
	if err := cli.Notify(tctx(t), "office/acme.notes", "poke", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-notified:
	case <-time.After(15 * time.Second):
		t.Fatal("the notification did not arrive")
	}
	fu.mu.Lock()
	defer fu.mu.Unlock()
	if len(fu.meta) != 2 {
		t.Fatalf("%d calls recorded", len(fu.meta))
	}
	for i, md := range fu.meta {
		for _, k := range []uint64{wire.KeyContext, wire.KeyPrincipal, wire.KeyGroups} {
			if _, has := md[wire.SigilKey(k)]; has {
				t.Errorf("call %d carries metadata %d", i, k)
			}
		}
	}
	u := strings.TrimPrefix(fu.wss, "wss://")
	if len(fu.auds) == 0 || fu.auds[0] != "https://"+strings.TrimSuffix(u, "/") {
		t.Fatalf("the credential's audience %v, want the URL's origin", fu.auds)
	}
}

func plainFacet(name string) *nd.Facet {
	b := nd.NewFacet(name, "1.0.0")
	b.Service("P").Method("m", nd.Unit, nd.Unit, func(ctx context.Context, c *session.ServerCall) (any, error) { return nil, nil })
	return b.MustBuild()
}

// TestMountUpstreamStatus: a facet a mount lists is offline while its link
// has no ready session, and while the upstream reports it offline over its
// own sparrow.nodes.
func TestMountUpstreamStatus(t *testing.T) {
	t.Parallel()
	u := newUpstream(t, nil)
	clk := testutil.NewFakeClock()
	m := mounting(t, clk, nil, func(o *Options) {
		o.RedialBackoff, o.RedialBackoffMax = time.Second, time.Second
	})
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.keyMount()},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, m)
	cli := m.client("websocket", aliceToken)
	notes, plain := waitFacet(t, cli, "office/acme.notes"), waitFacet(t, cli, "office/acme")
	w := watchNodes(t, cli)
	w.next()

	// The upstream's node goes away: the upstream reports its facets
	// offline, and so does the mounting hub.
	dropLink(u.f.h, "acme")
	testutil.Eventually(t, 15*time.Second, func() bool {
		n := nodeOf(m.h, "office")
		m.h.mu.Lock()
		defer m.h.mu.Unlock()
		return len(n.upstreamOffline) == 2
	}, "the upstream's status did not arrive")
	coalesceWait(t, clk)
	clk.Advance(statusCoalesce)
	w.next(min(notes, plain), max(notes, plain))
	// It returns: online again, each as one status.
	if _, err := dialInNode(t, u.f, "websocket", "acme", "cred-acme", u.notesFacet(), u.acmeFacet()); err != nil {
		t.Fatal(err)
	}
	testutil.Eventually(t, 15*time.Second, func() bool {
		n := nodeOf(m.h, "office")
		m.h.mu.Lock()
		defer m.h.mu.Unlock()
		return len(n.upstreamOffline) == 0
	}, "the upstream's status did not return")
	coalesceWait(t, clk)
	clk.Advance(statusCoalesce)
	w.next()

	// The link goes: every mounted facet is offline until it is back.
	dropLink(m.h, "office")
	waitNode(t, m.h, "office", false)
	coalesceWait(t, clk)
	clk.Advance(statusCoalesce)
	w.next(min(notes, plain), max(notes, plain))
	// The backoff runs on the hub's clock: advancing it reconnects.
	testutil.Eventually(t, 15*time.Second, func() bool {
		clk.Advance(time.Second)
		return m.h.Admin().NodeStates()["office"].State == admin.Connected
	}, "the mount did not redial")
	w.nextAdvancing(clk)
}

// TestMountQuarantinesWithoutInterfaces: facets that claim a document the
// hub lacks, over a mount whose upstream lists no sparrow.interfaces, are
// quarantined, and heal when any node supplies the document.
func TestMountQuarantinesWithoutInterfaces(t *testing.T) {
	t.Parallel()
	r := renderer()
	hash := ifaceHash(t, r)
	n := nd.New(nd.Options{})
	if _, err := n.Add(tctx(t), &nd.Facet{Def: *implFacet(0, "acme.charts", r)}); err != nil {
		t.Fatal(err)
	}
	fu := serveFake(t, n)
	m := mounting(t, nil, nil)
	m.secret("acme-1", "cred-one")
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": fu.mount("office-key"), "acme": dialInConfig("acme-1")},
		Grants: policy(grant("user:alice", "office/*", "use"), grant("user:alice", "acme.*", "use"))})
	officeConnected(t, m)
	testutil.Eventually(t, 15*time.Second, func() bool { return len(quarantinedNames(m.h, "office")) == 1 },
		"office is not quarantined: %+v", m.h.Admin().NodeStates()["office"])
	if q := m.h.Admin().NodeStates()["office"].Quarantined; q[0].Facet != "acme.charts" || !bytes.Equal(q[0].Implements, hash) ||
		!strings.Contains(q[0].Reason, "neither this hub nor the node has an interface document") {
		t.Fatalf("%+v", q)
	}
	cli := m.client("websocket", aliceToken)
	if cli.Session().PeerFacet("office/acme.charts") != nil {
		t.Fatal("a quarantined facet is listed")
	}

	// A node brings the document: the mounted facet heals.
	if _, err := docNode(t, m, "acme", "cred-one", "acme.charts", r, true); err != nil {
		t.Fatal(err)
	}
	waitFacet(t, cli, "office/acme.charts")
	testutil.Eventually(t, 15*time.Second, func() bool { return len(quarantinedNames(m.h, "office")) == 0 }, "office stays quarantined")
}

// TestMountFetchesInterfaceDocuments: the mounting hub gets the documents of
// the facets it lists from its upstream's sparrow.interfaces, and serves them
// to its own clients.
func TestMountFetchesInterfaceDocuments(t *testing.T) {
	t.Parallel()
	r := renderer()
	hash := ifaceHash(t, r)
	u := newUpstream(t, nil)
	if _, err := docNode(t, u.f, "acme", "cred-acme", "acme.charts", r, true); err != nil {
		t.Fatal(err)
	}
	u.f.h.mu.Lock()
	held := u.f.h.docs.lookup(hash) != nil
	u.f.h.mu.Unlock()
	if !held {
		t.Fatal("the upstream lacks the document")
	}
	m := mounting(t, nil, nil)
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.keyMount()},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, m)
	cli := m.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.charts")
	if q := quarantinedNames(m.h, "office"); len(q) != 0 {
		t.Fatalf("quarantined %v", q)
	}
	want, _ := r.CanonicalBytes()
	waitFacet(t, cli, interfacesiface.FacetName)
	if v, err := cli.Call(tctx(t), interfacesiface.FacetName, "get", hash); err != nil || !bytes.Equal(v.([]byte), want) {
		t.Fatalf("get: %v %v", v, err)
	}
	// Dropped with the facets that claim it.
	m.commit(&admin.Config{})
	testutil.Eventually(t, 15*time.Second, func() bool { return !m.h.holds(hash) }, "the document stays")
}

// docServer is a fake upstream's sparrow.interfaces: it answers every get
// with the answer function's bytes, or not_found.
func docServer(answer func(hash []byte) ([]byte, bool)) *nd.Facet {
	b := nd.NewFacet(interfacesiface.FacetName, interfacesiface.Version).Implements(interfacesiface.Interface())
	b.Service("Interfaces").Method("get", nd.Bytes, nd.Bytes, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, _ := c.Input()
		if doc, ok := answer(in.([]byte)); ok {
			return doc, nil
		}
		return nil, &session.Error{Code: status.NotFound, Message: "no such document"}
	}, nd.Idempotent())
	return b.MustBuild()
}

// TestMountDocumentFetchRefused: a document only counts when its hash is the
// one asked for; an upstream that answers another one, or not_found, leaves
// the facets quarantined.
func TestMountDocumentFetchRefused(t *testing.T) {
	t.Parallel()
	r := renderer()
	other := &schema.Interface{Name: "acme.other", Version: "1.0.0", Types: []schema.TypeDef{}, Sigils: []schema.Sigil{}, Services: []schema.Service{}}
	otherEnc, err := other.CanonicalBytes()
	if err != nil {
		t.Fatal(err)
	}
	for name, answer := range map[string]func([]byte) ([]byte, bool){
		"wrong hash": func([]byte) ([]byte, bool) { return otherEnc, true },
		"not found":  func([]byte) ([]byte, bool) { return nil, false },
		"garbage":    func([]byte) ([]byte, bool) { return []byte{1, 2, 3}, true },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			n := nd.New(nd.Options{})
			for _, f := range []*nd.Facet{{Def: *implFacet(0, "acme.charts", r)}, docServer(answer)} {
				if _, err := n.Add(tctx(t), f); err != nil {
					t.Fatal(err)
				}
			}
			fu := serveFake(t, n)
			m := mounting(t, nil, nil)
			m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": fu.mount("office-key")}})
			officeConnected(t, m)
			testutil.Eventually(t, 15*time.Second, func() bool { return len(quarantinedNames(m.h, "office")) == 1 },
				"not quarantined: %+v", m.h.Admin().NodeStates()["office"])
			if m.h.holds(ifaceHash(t, other)) {
				t.Fatal("the hub kept a document it did not ask for")
			}
		})
	}

	// And an answer that is right is kept.
	n := nd.New(nd.Options{})
	enc, _ := r.CanonicalBytes()
	hash := ifaceHash(t, r)
	for _, f := range []*nd.Facet{{Def: *implFacet(0, "acme.charts", r)}, docServer(func(h []byte) ([]byte, bool) { return enc, bytes.Equal(h, hash) })} {
		if _, err := n.Add(tctx(t), f); err != nil {
			t.Fatal(err)
		}
	}
	fu := serveFake(t, n)
	m := mounting(t, nil, nil)
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": fu.mount("office-key")},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, m)
	waitFacet(t, m.client("websocket", aliceToken), "office/acme.charts")
	if q := quarantinedNames(m.h, "office"); len(q) != 0 {
		t.Fatalf("quarantined %v", q)
	}
}

// TestMountSchemaUpdate: a facet the upstream adds later is checked and
// listed, and a change of the upstream's schema never closes the mount.
func TestMountSchemaUpdate(t *testing.T) {
	t.Parallel()
	u := newUpstream(t, nil)
	m := mounting(t, nil, nil)
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.keyMount()},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	officeConnected(t, m)
	cli := m.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.notes")
	// A new facet whose interface only the upstream's node brings.
	r := renderer()
	if _, err := u.acme.Add(tctx(t), &nd.Facet{Def: *implFacet(0, "acme.charts", r), Interface: r}); err != nil {
		t.Fatal(err)
	}
	waitFacet(t, cli, "office/acme.charts")
	waitFacet(t, cli, "office/acme.notes")
	if st := m.h.Admin().NodeStates()["office"]; st.State != admin.Connected || len(st.Quarantined) != 0 {
		t.Fatalf("%+v", st)
	}
}

// TestMountRefusedToken: a token the upstream refuses is renewed once at
// once, then the mount backs off like any failed attempt, on the hub's clock.
func TestMountRefusedToken(t *testing.T) {
	t.Parallel()
	for name, split := range map[string]bool{
		// 401 at /sparrow/connect.
		"connect": false,
		// A ticket the hub does not accept: GoAway(unauthenticated) at the start of the session.
		"session": true,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			u := newUpstreamTickets(t, nil, split)
			token := "wrong"
			if name == "session" {
				token = "ada-token"
			}
			asks := make(chan bool, 64)
			srcs := &sources{}
			srcs.set("desktop", client.TokenFunc(func(ctx context.Context, force bool) (string, error) {
				asks <- force
				return token, nil
			}))
			clk := testutil.NewFakeClock()
			m := mounting(t, clk, srcs, func(o *Options) {
				o.RedialBackoff, o.RedialBackoffMax = 10*time.Second, 20*time.Second
			})
			m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")}})
			attemptDone := func(n int64) {
				t.Helper()
				testutil.Eventually(t, 15*time.Second, func() bool {
					m.h.mu.Lock()
					defer m.h.mu.Unlock()
					dl := m.h.nodes["office"].dl
					return dl != nil && dl.attempts.Load() == n && !dl.attempting.Load()
				}, "attempt %d did not end", n)
			}
			drain := func() (got []bool) {
				for {
					select {
					case f := <-asks:
						got = append(got, f)
					default:
						return got
					}
				}
			}
			// The first attempt: the token, then at once a forced one, then nothing.
			attemptDone(1)
			if got := drain(); fmt.Sprint(got) != "[false true]" {
				t.Fatalf("asks of attempt 1: %v", got)
			}
			testutil.Eventually(t, 15*time.Second, func() bool {
				st := m.h.Admin().NodeStates()["office"]
				return st.State == admin.Offline && st.Message != nil
			}, "no failure is reported: %+v", m.h.Admin().NodeStates()["office"])
			// No second attempt before the backoff has passed on the hub's clock.
			clk.Advance(4 * time.Second)
			if got := drain(); len(got) != 0 {
				t.Fatalf("an attempt before the backoff: %v", got)
			}
			clk.Advance(21 * time.Second)
			attemptDone(2)
			if got := drain(); fmt.Sprint(got) != "[false true]" {
				t.Fatalf("asks of attempt 2: %v", got)
			}
		})
	}
}

// TestMountSourceErrors: a source that fails (a signed-out user) fails the
// attempt with its own message, with no retry; Redial tries again at once; a
// source the hub no longer has is an attempt failure too.
func TestMountSourceErrors(t *testing.T) {
	t.Parallel()
	u := newUpstream(t, nil)
	var signedIn atomic.Bool
	var asks atomic.Int32
	srcs := &sources{}
	srcs.set("desktop", client.TokenFunc(func(ctx context.Context, force bool) (string, error) {
		asks.Add(1)
		if !signedIn.Load() {
			return "", client.ErrSignedOut
		}
		return "ada-token", nil
	}))
	clk := testutil.NewFakeClock()
	m := mounting(t, clk, srcs, func(o *Options) { o.RedialBackoff, o.RedialBackoffMax = time.Hour, time.Hour })
	m.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"office": u.loginMount("desktop")},
		Grants: policy(grant("user:alice", "office/*", "use"))})
	msg := func() string {
		if s := m.h.Admin().NodeStates()["office"]; s.State == admin.Offline && s.Message != nil {
			return *s.Message
		}
		return ""
	}
	testutil.Eventually(t, 15*time.Second, func() bool { return strings.Contains(msg(), "signed out") }, "message %q", msg())
	if asks.Load() != 1 {
		t.Fatalf("the source was asked %d times", asks.Load())
	}
	// The user signs in; the application redials.
	signedIn.Store(true)
	m.h.Redial("office")
	officeConnected(t, m)
	cli := m.client("websocket", aliceToken)
	waitFacet(t, cli, "office/acme.notes")
	if ep := m.h.LinkEndpoint("office"); ep != u.wss {
		t.Fatalf("endpoint %q", ep)
	}
	// The source goes (a configuration the hub no longer has); the link
	// ends and the next attempt says so.
	srcs.set("desktop", nil)
	dropLink(m.h, "office")
	waitNode(t, m.h, "office", false)
	// Redial is dropped while an attempt is under way: the link ends before
	// the loop's attempt returns, so wait for it to idle.
	testutil.Eventually(t, 15*time.Second, func() bool {
		m.h.mu.Lock()
		defer m.h.mu.Unlock()
		d := m.h.nodes["office"].dl
		return d != nil && !d.attempting.Load()
	}, "the attempt is still under way")
	m.h.Redial("office")
	testutil.Eventually(t, 15*time.Second, func() bool { return msg() == `credential source "desktop" is not available` }, "message %q", msg())
}

// TestMountRedialUnknown: Redial of a node that is no dialed node is
// harmless.
func TestMountRedialUnknown(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	f.h.Redial("nobody")
}

// nextAdvancing is next for a status whose change may come while the clock
// moves: it advances the clock by the coalescing delay until one arrives.
func (w *statusWatch) nextAdvancing(clk *testutil.FakeClock, want ...uint64) {
	w.t.Helper()
	testutil.Eventually(w.t, 15*time.Second, func() bool {
		clk.Advance(statusCoalesce)
		return len(w.ch) > 0
	}, "no status, want %v", want)
	w.next(want...)
}
