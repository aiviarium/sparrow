package hub

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
)

// docNode dials a node in that publishes the facet name implementing
// iface, bringing the interface document when it is asked to.
func docNode(t *testing.T, f *fixture, id, cred, facet string, iface *schema.Interface, bring bool) (*nd.Node, error) {
	t.Helper()
	o := nd.Options{ID: id, Auth: linkAuth(cred), Logger: testLogger(t)}
	if bring {
		o.Interfaces = []*schema.Interface{iface}
	}
	n := nd.New(o)
	ctx := tctx(t)
	if _, err := n.Add(ctx, &nd.Facet{Def: *implFacet(0, facet, iface)}); err != nil {
		t.Fatal(err)
	}
	err := n.Dial(ctx, f.url("websocket"), nd.DialOptions{CertHashes: [][]byte{f.certHash}})
	if err == nil {
		f.onCleanup(n.Close)
	}
	return n, err
}

func ifaceHash(t *testing.T, i *schema.Interface) []byte {
	t.Helper()
	h, err := i.Hash()
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func (h *Hub) holds(hash []byte) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.docs.lookup(hash) != nil
}

func quarantinedNames(h *Hub, node string) []string {
	var out []string
	for _, q := range h.Admin().NodeStates()[node].Quarantined {
		out = append(out, q.Facet)
	}
	return out
}

// TestInterfaceDocumentsInBand: a node whose interface the hub knows
// nothing of is admitted from its annotation; the document is served to
// every principal, stays with the node's last known facets across a
// restart, and leaves with the node.
func TestInterfaceDocumentsInBand(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	f := startFixture(t, dir, func(o *Options) { o.Anonymous = true })
	r := renderer()
	hash := ifaceHash(t, r)
	f.secret("acme-1", "cred-one")
	cfg := &admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Grants: policy(grant("*", "acme.*", "use"))}
	f.commit(cfg)
	if f.h.holds(hash) {
		t.Fatal("the hub holds the document before any node brought it")
	}
	node, err := docNode(t, f, "acme", "cred-one", "acme.charts", r, true)
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	if q := quarantinedNames(f.h, "acme"); len(q) != 0 {
		t.Fatalf("quarantined %v", q)
	}
	if got := node.Quarantined(); len(got) != 0 {
		t.Fatalf("the node was told %v", got)
	}
	if !f.h.holds(hash) {
		t.Fatal("the hub did not gain the document")
	}
	want, _ := r.CanonicalBytes()

	// Every principal may ask, an anonymous one too; an unknown hash is
	// not_found.
	for name, cli := range map[string]*nd.Node{
		"alice":     f.client("websocket", aliceToken),
		"anonymous": f.client("webtransport", "", func(o *nd.Options) { o.Auth = nil }),
	} {
		waitFacet(t, cli, "acme.charts")
		waitFacet(t, cli, interfacesiface.FacetName)
		v, err := cli.Call(tctx(t), interfacesiface.FacetName, "get", hash)
		if err != nil || !bytes.Equal(v.([]byte), want) {
			t.Fatalf("%s: get: %v %v", name, v, err)
		}
		_, err = cli.Call(tctx(t), interfacesiface.FacetName, "get", append([]byte{0x01}, bytes.Repeat([]byte{0x7a}, 32)...))
		mustCode(t, err, status.NotFound)
		v, err = cli.Call(tctx(t), interfacesiface.FacetName, "get", interfacesiface.InterfaceHash())
		if want, _ := interfacesiface.Interface().CanonicalBytes(); err != nil || !bytes.Equal(v.([]byte), want) {
			t.Fatalf("%s: the hub's own interface: %v %v", name, v, err)
		}
	}

	// The node leaves, and the hub restarts: its facets still list, with
	// their document held.
	node.Close()
	waitNode(t, f.h, "acme", false)
	f.stop()
	g := startFixtureOn(t, dir, f.wsAddr, func(o *Options) { o.Anonymous = true })
	if st := g.h.Stats().Nodes["acme"]; st.Connected {
		t.Fatal("acme connected?")
	}
	if !g.h.holds(hash) {
		t.Fatal("the document did not survive the restart")
	}
	cli := g.client("websocket", aliceToken)
	waitFacet(t, cli, "acme.charts")
	if f := cli.Session().PeerFacet("acme.charts"); !bytes.Equal(f.Implements, hash) {
		t.Fatal("implements changed")
	}
	if _, ok := cli.Session().PeerSchema().Schema().Annotations[InterfacesAnnotation]; !ok {
		t.Fatal("the schema names no interface for the claim")
	}

	// A node that leaves the configuration takes its documents with it.
	g.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: cfg.Grants})
	testutil.Eventually(t, 5*time.Second, func() bool { return !g.h.holds(hash) }, "the document is still held")
	b, err := os.ReadFile(filepath.Join(dir, fileInterfaces))
	if err != nil || !bytes.Equal(b, cbor.AppendArrayHead(nil, 0)) {
		t.Fatalf("%s: %x %v", fileInterfaces, b, err)
	}
}

// TestInterfaceDocumentsHeal: a node that claims an interface without
// bringing its document is quarantined with its claim, and heals when
// another node brings the document.
func TestInterfaceDocumentsHeal(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	r := renderer()
	hash := ifaceHash(t, r)
	f.secret("acme-1", "cred-one")
	f.secret("beta-1", "cred-two")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1"), "beta": dialInConfig("beta-1")},
		Grants: policy(grant("user:alice", "*", "use"))})
	if _, err := docNode(t, f, "acme", "cred-one", "acme.charts", r, false); err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	// The node counts as connected before its schema is taken in.
	testutil.Eventually(t, 5*time.Second, func() bool { return len(quarantinedNames(f.h, "acme")) > 0 }, "acme.charts is not quarantined")
	if q := f.h.Admin().NodeStates()["acme"].Quarantined; len(q) != 1 || q[0].Facet != "acme.charts" || !bytes.Equal(q[0].Implements, hash) {
		t.Fatalf("quarantined %+v", q)
	}
	cli := f.client("websocket", aliceToken)
	if cli.Session().PeerFacet("acme.charts") != nil {
		t.Fatal("a quarantined facet is listed")
	}
	if _, err := docNode(t, f, "beta", "cred-two", "beta.charts", r, true); err != nil {
		t.Fatal(err)
	}
	waitFacet(t, cli, "acme.charts")
	testutil.Eventually(t, 10*time.Second, func() bool { return len(quarantinedNames(f.h, "acme")) == 0 }, "acme still quarantined")
}

// TestInterfaceDocumentsNeverKeptForNonConforming: a facet that claims a
// hash but doesn't conform to the document is quarantined, and the hub
// doesn't keep the document for it.
func TestInterfaceDocumentsNonConforming(t *testing.T) {
	t.Parallel()
	h := unitHub(t, &admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("s")}})
	r := renderer()
	bad := implFacet(17, "acme.bad", r)
	bad.Services[0].Methods[0].Input = schema.Named(schema.TypeUint)
	sc := schemaOf(testFacet(16, "acme", "1.0.0"), bad)
	raw, err := schema.EncodeInterfaceDocuments([]*schema.Interface{r})
	if err != nil {
		t.Fatal(err)
	}
	sc.Annotations[schema.InterfaceDocumentsAnnotation] = raw
	if err := h.publish(t, "acme", sc); err != nil {
		t.Fatal(err)
	}
	if q := h.Admin().NodeStates()["acme"].Quarantined; len(q) != 1 || q[0].Facet != "acme.bad" {
		t.Fatalf("quarantined %+v", q)
	}
	if h.holds(ifaceHash(t, r)) {
		t.Fatal("the hub kept a document for a facet it quarantined")
	}
}

// TestInterfaceDocumentsFromPeer: a hub imports a facet of a peer whose
// document only the peer held.
func TestInterfaceDocumentsFromPeer(t *testing.T) {
	t.Parallel()
	b := newFixture(t, nil)
	a := newFixture(t, nil)
	r := renderer()
	hash := ifaceHash(t, r)
	b.secret("from-a", "a-to-b")
	b.secret("acme-1", "cred-one")
	b.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1"), "hub-a": peerDialIn("from-a")},
		Grants: policy(grant("node:hub-a", "acme.*", "use"))})
	if _, err := docNode(t, b, "acme", "cred-one", "acme.charts", r, true); err != nil {
		t.Fatal(err)
	}
	waitNode(t, b.h, "acme", true)
	if !b.h.holds(hash) || a.h.holds(hash) {
		t.Fatal("only hub-b should hold the document")
	}
	a.secret("to-b", "a-to-b")
	a.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"hub-b": peerDial(b, "to-b")},
		Grants: policy(grant("user:alice", "hub-b/*", "use"))})
	waitNode(t, a.h, "hub-b", true)
	cli := a.client("websocket", aliceToken)
	waitFacet(t, cli, "hub-b/acme.charts")
	if q := a.h.Admin().NodeStates()["hub-b"].Quarantined; len(q) != 0 {
		t.Fatalf("quarantined %+v", q)
	}
	if !a.h.holds(hash) {
		t.Fatal("hub-a did not gain the document")
	}
	// Another hub's own facets are never listed (other_hubs_facets).
	for _, fc := range cli.Session().PeerSchema().Schema().Facets {
		if fc.Name == "hub-b/"+interfacesiface.FacetName {
			t.Fatalf("hub-a lists %q", fc.Name)
		}
	}
}

func TestInterfacesStaticDocuments(t *testing.T) {
	t.Parallel()
	r := renderer()
	store, _ := admin.OpenStore(t.TempDir())
	h, err := New(Options{Store: store, Bootstrap: []Credential{{Token: "t", Principal: "user:admin"}}, Logger: testLogger(t), Interfaces: []*schema.Interface{r}})
	if err != nil {
		t.Fatal(err)
	}
	defer h.Close(time.Second)
	if !h.holds(ifaceHash(t, r)) {
		t.Fatal("static document not held")
	}
	bad := renderer()
	bad.Services = append(bad.Services, bad.Services[0]) // a service ID twice
	if _, err := New(Options{Store: store, Bootstrap: []Credential{{Token: "t", Principal: "user:admin"}}, Interfaces: []*schema.Interface{bad}}); err == nil {
		t.Fatal("an invalid static document was accepted")
	}
}
