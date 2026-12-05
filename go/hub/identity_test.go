package hub

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/wire"
)

const (
	loginIssuer = "login.example.com"
	keyFP       = "key:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
)

var manageLevel = nd.Annotate("sparrow.level", cbor.AppendText(nil, "manage"))

// callerOf is the part of a forwarded call a node sees: the principal the
// hub names and the groups it passes on.
func callerOf(c *session.ServerCall) string {
	p, _, _ := c.Metadata().Principal()
	g, _, _ := c.Metadata().Groups()
	return p + "|" + strings.Join(g, ",")
}

// whoFacet is a node facet whose methods report who the hub says called:
// who needs use, admin needs manage.
func whoFacet(name string) *nd.Facet {
	b := nd.NewFacet(name, "1.0.0")
	s := b.Service("Acme")
	h := func(ctx context.Context, c *session.ServerCall) (any, error) { return callerOf(c), nil }
	s.Method("who", nd.String, nd.String, h)
	s.Method("admin", nd.String, nd.String, h, manageLevel)
	return b.MustBuild()
}

// peerFixture is a hub that trusts issuers, a node "acme" (and "beta")
// and a peer hub "hub-b" that dials in and lists no facets of its own.
type peerFixture struct {
	f    *fixture
	peer *nd.Node
}

func newPeerFixture(t *testing.T, issuers []string, gs ...admin.Grant) *peerFixture {
	t.Helper()
	f := newFixture(t, func(o *Options) { o.TrustedIssuers = issuers })
	f.secret("acme-1", "acme-cred")
	f.secret("beta-1", "beta-cred")
	f.secret("b-1", "b-cred")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{
		"acme": dialInConfig("acme-1"), "beta": dialInConfig("beta-1"), "hub-b": peerDialIn("b-1"),
	}, Grants: gs})
	for _, id := range []string{"acme", "beta"} {
		if _, err := dialInNode(t, f, "websocket", id, id+"-cred", whoFacet(id)); err != nil {
			t.Fatal(err)
		}
		waitNode(t, f.h, id, true)
	}
	peer, err := dialInNode(t, f, "websocket", "hub-b", "b-cred")
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "hub-b", true)
	return &peerFixture{f: f, peer: peer}
}

// call is a call from the peer that names principal (if not "") and groups.
func (pf *peerFixture) call(t *testing.T, facet, method, principal string, groups ...string) (string, error) {
	t.Helper()
	ctx := tctx(t)
	waitFacet(t, pf.peer, facet)
	md := wire.Metadata{}
	if principal != "" {
		md.SetPrincipal(principal)
	}
	if len(groups) > 0 {
		md.SetGroups(groups)
	}
	cl, err := pf.peer.Open(ctx, facet, method, "x", &session.CallOptions{Metadata: md})
	if err != nil {
		return "", err
	}
	v, err := cl.Response(ctx)
	if err != nil {
		return "", err
	}
	s, _ := v.(string)
	return s, nil
}

// TestPeerActingPrincipals runs the peer rows of the Hub Profile's table of
// acting principals. A node sees the last acting principal as `principal`
// and its groups as `groups`; the ceiling node:hub-b is checked by the hub.
func TestPeerActingPrincipals(t *testing.T) {
	t.Parallel()
	pf := newPeerFixture(t, []string{loginIssuer},
		grant("*", "acme", "use"), grant("node:hub-b", "acme", "use"))
	for _, tc := range []struct {
		name      string
		principal string
		groups    []string
		want      string // what acme sees, or "" for refused
	}{
		{"none", "", nil, "node:hub-b|"},
		{"none ignores groups", "", []string{"group:ops@" + loginIssuer}, "node:hub-b|"},
		{"recognized person keeps own groups of its issuer", "user:ada@" + loginIssuer,
			[]string{"group:ops@" + loginIssuer, "group:ops@other.example.com"},
			"user:ada@" + loginIssuer + "|group:ops@" + loginIssuer},
		{"person of an untrusted issuer is a guest", "user:eve@other.example.com",
			[]string{"group:ops@other.example.com"}, "peer:hub-b/user:eve@other.example.com|"},
		{"key", keyFP, nil, keyFP + "|"},
		{"key ignores groups", keyFP, []string{"group:ops@" + loginIssuer}, keyFP + "|"},
		{"anon", "anon:public", nil, "peer:hub-b/anon:public|"},
		{"node", "node:x", nil, "peer:hub-b/node:x|"},
		{"user:local", "user:local", nil, "peer:hub-b/user:local|"},
		{"a static user", "user:alice", []string{"group:eng"}, "peer:hub-b/user:alice|"},
		{"a group is not a person", "group:ops@" + loginIssuer, nil, "peer:hub-b/group:ops@" + loginIssuer + "|"},
		{"peer principal", "peer:hub-c/user:x", nil, ""},
		{"not a principal", "admin:root", nil, ""},
	} {
		got, err := pf.call(t, "acme", "who", tc.principal, tc.groups...)
		if tc.want == "" {
			mustCode(t, err, status.PermissionDenied)
			continue
		}
		if err != nil || got != tc.want {
			t.Errorf("%s: got %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}
	// A call that carries a context is refused.
	md := wire.Metadata{}
	md.SetContext(make([]byte, 16))
	cl, err := pf.peer.Open(tctx(t), "acme", "who", "x", &session.CallOptions{Metadata: md})
	if err == nil {
		_, err = cl.Response(tctx(t))
	}
	mustCode(t, err, status.PermissionDenied)
}

// TestPeerGrants: what each acting principal of a peer's call is allowed
// decides, and a guest is named by the peer in grants.
func TestPeerGrants(t *testing.T) {
	t.Parallel()
	ops := "group:ops@" + loginIssuer
	pf := newPeerFixture(t, []string{loginIssuer},
		grant("node:hub-b", "*", "manage"),
		grant("user:ada@"+loginIssuer, "acme", "use"),
		grant(ops, "acme", "manage"),
		grant("user:eve@other.example.com", "acme", "manage"), // not a recognized identity: no effect
		grant("group:ops@other.example.com", "acme", "manage"),
		grant("peer:hub-b/user:eve@other.example.com", "acme", "use"),
		grant(keyFP, "acme", "manage"),
		grant(ops, "beta", "use"),
		grant("peer:hub-b/node:x", "acme", "use"),
		grant("node:x", "acme", "manage"),
		grant("user:local", "acme", "manage"),
		grant("anon:public", "acme", "manage"),
	)
	ok := func(facet, method, principal string, groups ...string) {
		t.Helper()
		if _, err := pf.call(t, facet, method, principal, groups...); err != nil {
			t.Errorf("%s %s as %s %v: %v", facet, method, principal, groups, err)
		}
	}
	denied := func(facet, method, principal string, groups ...string) {
		t.Helper()
		_, err := pf.call(t, facet, method, principal, groups...)
		mustCode(t, err, status.PermissionDenied)
	}
	ada := "user:ada@" + loginIssuer
	// A recognized person keeps own grants, and the groups of its issuer.
	ok("acme", "who", ada)
	denied("acme", "admin", ada)
	ok("acme", "admin", ada, ops)
	// A group of another issuer is dropped.
	denied("acme", "admin", ada, "group:ops@other.example.com")
	// A key keeps its grants, and no groups.
	ok("acme", "admin", keyFP)
	denied("beta", "who", keyFP, ops)
	// A guest has only what grants name by the peer.
	ok("acme", "who", "user:eve@other.example.com", "group:ops@other.example.com")
	denied("acme", "admin", "user:eve@other.example.com", "group:ops@other.example.com")
	ok("acme", "who", "node:x")
	denied("acme", "admin", "node:x")
	denied("acme", "who", "user:local", ops) // no grant by the peer
	denied("acme", "admin", "user:local")
	denied("acme", "admin", "anon:public")
	// The peer itself, naming nobody, acts as node:hub-b.
	ok("acme", "admin", "")
}

// TestPeerCeiling: a peer with use cannot reach a manage method for a
// person who has manage, and with manage it can.
func TestPeerCeiling(t *testing.T) {
	t.Parallel()
	ada := "user:ada@" + loginIssuer
	pf := newPeerFixture(t, []string{loginIssuer},
		grant(ada, "acme", "manage"), grant("node:hub-b", "acme", "use"))
	if _, err := pf.call(t, "acme", "who", ada); err != nil {
		t.Fatal(err)
	}
	_, err := pf.call(t, "acme", "admin", ada)
	mustCode(t, err, status.PermissionDenied)

	// The ceiling raised, the same call is allowed.
	cfgFixture := newPeerFixture(t, []string{loginIssuer},
		grant(ada, "acme", "manage"), grant("node:hub-b", "acme", "manage"))
	if v, err := cfgFixture.call(t, "acme", "admin", ada); err != nil || v != ada+"|" {
		t.Fatalf("%q %v", v, err)
	}
	// The caller bounds the ceiling, too: hub-b with manage, a person
	// without a grant.
	_, err = cfgFixture.call(t, "acme", "who", "user:bo@"+loginIssuer)
	mustCode(t, err, status.PermissionDenied)
}

// TestTwoIssuers: the groups of one issuer get nothing from the grants of
// another's, though the names are the same.
func TestTwoIssuers(t *testing.T) {
	t.Parallel()
	pf := newPeerFixture(t, []string{"a.example.com", "b.example.com"},
		grant("node:hub-b", "*", "manage"),
		grant("group:ops@b.example.com", "acme", "manage"),
		grant("group:ops@a.example.com", "beta", "manage"))
	// A person of a, in a's group ops: the grants of group:ops@b give
	// nothing, those of group:ops@a do.
	a, b := "user:u@a.example.com", "user:u@b.example.com"
	_, err := pf.call(t, "acme", "who", a, "group:ops@a.example.com")
	mustCode(t, err, status.PermissionDenied)
	if _, err := pf.call(t, "beta", "admin", a, "group:ops@a.example.com"); err != nil {
		t.Fatal(err)
	}
	// Naming b's group for a person of a gives nothing either.
	_, err = pf.call(t, "acme", "who", a, "group:ops@b.example.com")
	mustCode(t, err, status.PermissionDenied)
	// b's person with b's group is allowed on acme and not on beta.
	if _, err := pf.call(t, "acme", "admin", b, "group:ops@b.example.com"); err != nil {
		t.Fatal(err)
	}
	_, err = pf.call(t, "beta", "who", b, "group:ops@b.example.com")
	mustCode(t, err, status.PermissionDenied)
}

// TestNoExportOfHubFacets: a peer is never shown sparrow.hub.*, whatever
// the grants say.
func TestNoExportOfHubFacets(t *testing.T) {
	t.Parallel()
	pf := newPeerFixture(t, nil, grant("node:hub-b", "*", "manage"), grant("*", "sparrow.hub.*", "manage"))
	waitFacet(t, pf.peer, "acme")
	for i := range pf.peer.Session().PeerSchema().Schema().Facets {
		if n := pf.peer.Session().PeerSchema().Schema().Facets[i].Name; strings.HasPrefix(n, "sparrow.hub.") {
			t.Fatalf("the peer is shown %s", n)
		}
	}
}

// TestPeerChainWithRecognizedIdentity: a recognized identity carries no
// peer: prefix, yet the call it makes through a node with a context still
// never goes on to another peer link.
func TestPeerChainWithRecognizedIdentity(t *testing.T) {
	t.Parallel()
	ada := "user:ada@" + loginIssuer
	f := newFixture(t, func(o *Options) { o.TrustedIssuers = []string{loginIssuer} })
	f.secret("b-1", "b-cred")
	f.secret("c-1", "c-cred")
	f.secret("proxy-1", "proxy-cred")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"hub-b": peerDialIn("b-1"), "hub-c": peerDialIn("c-1"), "proxy": dialInConfig("proxy-1")},
		Grants: policy(grant("node:hub-c", "proxy", "use"), grant(ada, "proxy", "use"),
			grant(ada, "hub-b/echo", "use"), grant("node:proxy", "hub-b/echo", "use"))})
	var bCalls, cCalls atomic.Int32
	fakePeer(t, f, "hub-b", "b-cred", &bCalls)
	c := fakePeer(t, f, "hub-c", "c-cred", &cCalls)
	newProxyNodeOn(t, f)
	waitFacet(t, c, "proxy")
	ctx := tctx(t)
	md := wire.Metadata{}
	md.SetPrincipal(ada)
	call := func(method string) error {
		cl, err := c.Open(ctx, "proxy", method, "x", &session.CallOptions{Metadata: md})
		if err != nil {
			return err
		}
		_, err = cl.Response(ctx)
		return err
	}
	// Acting as itself, the node's call carries no peer's identity.
	if err := call("asSelf"); err != nil {
		t.Fatalf("as itself: %v", err)
	}
	before := bCalls.Load()
	mustCode(t, call("viaContext"), status.PermissionDenied)
	if bCalls.Load() != before {
		t.Fatal("the refused call reached hub-b")
	}
}

// TestGroupsGoToPeers: a hub passes the groups of the caller on to a peer,
// and never a node's.
func TestGroupsGoToPeers(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	f.secret("b-1", "b-cred")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"hub-b": peerDialIn("b-1")},
		Grants: policy(grant("group:eng", "hub-b/acme", "use"), grant("user:alice", "hub-b/acme", "use"), grant("node:hub-b", "*", "use"))})
	b := nd.NewFacet("acme", "1.0.0")
	b.Service("Acme").Method("who", nd.String, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		return callerOf(c), nil
	})
	if _, err := dialInNode(t, f, "websocket", "hub-b", "b-cred", b.MustBuild()); err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "hub-b", true)
	alice := f.client("websocket", aliceToken)
	waitFacet(t, alice, "hub-b/acme")
	v, err := alice.Call(tctx(t), "hub-b/acme", "who", "x")
	if err != nil || v != "user:alice|group:eng" {
		t.Fatalf("%v %v", v, err)
	}
}

// TestStaticPrincipalsOfTrustedIssuers: only an issuer vouches for its
// people.
func TestStaticPrincipalsOfTrustedIssuers(t *testing.T) {
	t.Parallel()
	try := func(mut func(*Options)) error {
		o := baseOptions(t, t.TempDir())
		o.TrustedIssuers = []string{loginIssuer}
		mut(&o)
		h, err := New(o)
		if err == nil {
			h.Close(time.Second)
		}
		return err
	}
	if err := try(func(o *Options) {}); err != nil {
		t.Fatal(err)
	}
	if err := try(func(o *Options) {
		o.Tokens = append(o.Tokens, Credential{Token: "t", Principal: "user:ada@example.com"})
	}); err != nil {
		t.Fatalf("a suffix that is no issuer ID: %v", err)
	}
	for name, mut := range map[string]func(*Options){
		"token": func(o *Options) {
			o.Tokens = append(o.Tokens, Credential{Token: "t", Principal: "user:ada@" + loginIssuer})
		},
		"bootstrap": func(o *Options) { o.Bootstrap = []Credential{{Token: "t", Principal: "user:ada@" + loginIssuer}} },
		"group":     func(o *Options) { o.Tokens[0].Groups = []string{"group:ops@" + loginIssuer} },
		"bad id":    func(o *Options) { o.TrustedIssuers = []string{"Login Example"} },
		"dup id":    func(o *Options) { o.TrustedIssuers = []string{loginIssuer, loginIssuer} },
	} {
		if err := try(mut); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
