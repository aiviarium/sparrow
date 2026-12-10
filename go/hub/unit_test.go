package hub

import (
	"bytes"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

func TestGrantDecider(t *testing.T) {
	t.Parallel()
	gs := []admin.Grant{
		grant("user:alice", "acme", "view"),
		grant("group:eng", "acme", "use"),
		grant("user:root", "*", "manage"),
		grant("*", "public.*", "use"),
		grant("peer:hub-b/user:bob", "hub-b/echo", "use"),
	}
	p := &decider{idx: newGrantIndex(gs), bootstrap: map[string]bool{"user:admin": true}, enroll: true}
	alice := Actor{Principal: "user:alice"}
	eng := Actor{Principal: "user:carol", Groups: []string{"group:eng"}}
	key := Actor{Principal: "key:" + strings.Repeat("ab", 32)}
	acme := FacetRef{ID: 20, Name: "acme", Node: "acme"}
	use := &schema.Method{Annotations: schema.Annotations{}}
	manage := &schema.Method{Name: "m", Annotations: schema.Annotations{adminiface.LevelAnnotation: cbor.AppendText(nil, "manage")}}
	request := &schema.Method{Name: "request", Annotations: schema.Annotations{}}
	enroll := FacetRef{Name: EnrollFacetName}
	cases := []struct {
		a              Actor
		f              FacetRef
		m              *schema.Method
		visible, allow bool
	}{
		{alice, acme, use, true, false},
		{eng, acme, use, true, true},
		{eng, acme, manage, true, false},
		{Actor{Principal: "user:root"}, acme, manage, true, true},
		{Actor{Principal: "user:x"}, FacetRef{Name: "public.a", Node: "public"}, use, true, true},
		// N.* matches N as well.
		{Actor{Principal: "user:x"}, FacetRef{Name: "public", Node: "public"}, use, true, true},
		{Actor{Principal: "user:x"}, FacetRef{Name: "publicity", Node: "publicity"}, use, false, false},
		{Actor{Principal: "user:x"}, acme, use, false, false},
		{Actor{Principal: "peer:hub-b/user:bob"}, FacetRef{Name: "hub-b/echo", Node: "hub-b", Imported: true}, use, true, true},
		// A target without a link ID matches local names only.
		{Actor{Principal: "peer:hub-b/user:bob"}, FacetRef{Name: "echo", Node: "echo"}, use, false, false},
		// Fixed grants: the bootstrap administrator and enrollment
		// (hub.authorization.fixed_grants).
		{Actor{Principal: "user:admin"}, FacetRef{Name: adminiface.Name}, manage, true, true},
		{Actor{Principal: "user:admin"}, FacetRef{Name: adminiface.SliceFacetPrefix + "fleet"}, manage, true, true},
		{Actor{Principal: "user:admin"}, acme, use, false, false},
		{alice, FacetRef{Name: interfacesiface.FacetName}, use, true, true},
		{alice, FacetRef{Name: adminiface.Name}, manage, false, false},
		{Actor{Principal: "user:admin"}, enroll, manage, true, true},
		{key, enroll, request, true, true},
		{key, enroll, manage, true, false},
		{alice, enroll, request, false, false},
		// A node's facet named like a fixed one gets nothing from them.
		{key, FacetRef{Name: EnrollFacetName, Node: "x"}, request, false, false},
	}
	for i, c := range cases {
		if v := p.Visible(c.a, c.f); v != c.visible {
			t.Errorf("case %d: visible %v", i, v)
		}
		if v := p.Allowed(c.a, c.f, c.m); v != c.allow {
			t.Errorf("case %d: allowed %v", i, v)
		}
		// A decider narrowed to the actor decides the same.
		f := p.For(c.a)
		if f.Visible(c.a, c.f) != c.visible || f.Allowed(c.a, c.f, c.m) != c.allow {
			t.Errorf("case %d: narrowed decider differs", i)
		}
	}
	// Without an enrollment facet, nothing is fixed for it.
	p.enroll = false
	if p.Visible(key, enroll) {
		t.Error("enrollment grants without the facet")
	}
}

func TestFacetTablePersistence(t *testing.T) {
	t.Parallel()
	store, _ := admin.OpenStore(t.TempDir())
	tab, err := newTable(store)
	if err != nil {
		t.Fatal(err)
	}
	k1 := facetKey{"acme", "acme", "1"}
	k2 := facetKey{"acme", "acme", "2"}
	k3 := facetKey{"other", "other", "1"}
	a, b, c := tab.allocate(k1), tab.allocate(k2), tab.allocate(k3)
	if a != 16 || b != 17 || c != 18 || tab.allocate(k1) != 16 {
		t.Fatal(a, b, c)
	}
	f := testFacet(16, "acme", "1.0.0")
	tab.history[a] = f
	tab.known["acme"] = []uint64{a}
	tab.retire("other")
	if err := tab.save(); err != nil {
		t.Fatal(err)
	}
	t2, err := newTable(store)
	if err != nil {
		t.Fatal(err)
	}
	if id, ok := t2.lookup(k1); !ok || id != 16 {
		t.Fatal("ID lost")
	}
	if _, ok := t2.lookup(k3); ok {
		t.Fatal("retired ID kept")
	}
	if !facetEqual(t2.history[16], f) || len(t2.known["acme"]) != 1 {
		t.Fatal("history or known facets lost")
	}
	// A retired ID is never handed out again.
	if id := t2.allocate(k3); id != 19 {
		t.Fatalf("re-added node got %d", id)
	}
}

func testFacet(id uint64, name, version string) *schema.Facet {
	return &schema.Facet{ID: id, Name: name, Version: version, Types: []schema.TypeDef{}, Sigils: []schema.Sigil{},
		Retired: []schema.Retired{}, Annotations: schema.Annotations{},
		Services: []schema.Service{{ID: 0, Name: "S", Annotations: schema.Annotations{}, Methods: []schema.Method{
			{ID: 0, Name: "m", Input: schema.Named(schema.TypeUnit), Output: schema.Named(schema.TypeString), Errors: []uint64{}, Annotations: schema.Annotations{}},
		}}}}
}

// renderer is an interface and facets implementing it.
func renderer() *schema.Interface {
	return &schema.Interface{Name: "acme.renderer", Version: "1.0.0", Types: []schema.TypeDef{}, Sigils: []schema.Sigil{},
		Services: []schema.Service{{ID: 0, Name: "Renderer", Annotations: schema.Annotations{}, Methods: []schema.Method{
			{ID: 0, Name: "render", Input: schema.Named(schema.TypeString), Output: schema.Named(schema.TypeBytes), Errors: []uint64{}, Annotations: schema.Annotations{}},
		}}}}
}

func implFacet(id uint64, name string, iface *schema.Interface) *schema.Facet {
	f := &schema.Facet{ID: id, Name: name, Version: "1.0.0", Types: []schema.TypeDef{}, Sigils: []schema.Sigil{},
		Retired: []schema.Retired{}, Annotations: schema.Annotations{}, Services: iface.Clone().Services}
	f.Implements, _ = iface.Hash()
	return f
}

func schemaOf(fs ...*schema.Facet) *schema.Schema {
	s := &schema.Schema{Format: schema.Format, Name: "n", Version: "1", Facets: []schema.Facet{}, Annotations: schema.Annotations{}}
	for _, f := range fs {
		s.Facets = append(s.Facets, *f)
	}
	return s
}

// unitHub is a hub with no listeners and nodes that "connect" by having
// their schemas checked and committed directly.
func unitHub(t *testing.T, cfg *admin.Config) *Hub {
	t.Helper()
	store, _ := admin.OpenStore(t.TempDir())
	h, err := New(Options{Store: store, Bootstrap: []Credential{{Token: "t", Principal: "user:admin"}}, Logger: testLogger(t)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	h.Apply(cfg, 1)
	return h
}

// holdStatic gives the hub an interface document as its static configuration
// does.
func (h *Hub) holdStatic(i *schema.Interface) {
	doc, hash, err := newDocument(i)
	if err != nil {
		panic(err)
	}
	h.mu.Lock()
	h.docs.static[string(hash)] = doc
	h.mu.Unlock()
}

func (h *Hub) publish(t *testing.T, node string, sc *schema.Schema) error {
	h.mu.Lock()
	n := h.nodes[node]
	fs, q, err := h.checkNodeFacetsLocked(n, sc)
	if err != nil {
		h.mu.Unlock()
		return err
	}
	n.quarantined = q
	h.dropNodeViewsLocked(n)
	h.commitNodeFacetsLocked(n, fs)
	h.settleDocsLocked()
	h.mu.Unlock()
	n.setState(admin.Connected, "")
	return nil
}

func facetNames(s *schema.Schema) []string {
	var out []string
	for _, f := range s.Facets {
		out = append(out, f.Name)
	}
	return out
}

// withoutInterfaces is a view without sparrow.interfaces, sparrow.nodes and
// sparrow.views, which every session sees: for tests of what the grants decide.
func withoutInterfaces(s *schema.Schema) *schema.Schema {
	c := *s
	c.Facets = nil
	for _, f := range s.Facets {
		if f.Name != interfacesiface.FacetName && f.Name != nodesiface.FacetName && f.Name != viewsiface.FacetName {
			c.Facets = append(c.Facets, f)
		}
	}
	return &c
}

func TestComposition(t *testing.T) {
	t.Parallel()
	r := renderer()
	rh, _ := r.Hash()
	cfg := &admin.Config{Nodes: map[string]*admin.NodeConfig{
		"acme":   {Link: admin.DialIn("x")},
		"charts": {Link: admin.DialIn("y")},
		"hub-b":  {Link: admin.DialIn("z"), Peer: boolp(true)},
		"off":    {Link: admin.DialIn("w"), Enabled: boolp(false)},
	}, Defaults: map[string]string{string(rh): "charts.svg"},
		Grants: policy(
			grant("user:alice", "acme", "use"), grant("user:alice", "acme.*", "use"), grant("user:alice", "charts.*", "use"), grant("user:alice", "hub-b/remote", "use"),
			grant("node:acme", "acme", "view"), grant("node:acme", "charts.*", "view"), grant("node:acme", "hub-b/remote", "view"),
			grant("node:hub-b", "acme", "view"), grant("node:hub-b", "acme.*", "view"), grant("node:hub-b", "charts.*", "view"), grant("node:hub-b", "hub-b/remote", "view"),
			grant("user:bob", "acme", "view")),
	}
	h := unitHub(t, cfg)
	h.holdStatic(r)
	if err := h.publish(t, "acme", schemaOf(testFacet(16, "acme", "1.0.0"), implFacet(17, "acme.png", r))); err != nil {
		t.Fatal(err)
	}
	if err := h.publish(t, "charts", schemaOf(implFacet(16, "charts.svg", r))); err != nil {
		t.Fatal(err)
	}
	if err := h.publish(t, "hub-b", schemaOf(testFacet(20, "remote", "1.0.0"))); err != nil {
		t.Fatal(err)
	}
	if err := h.publish(t, "off", schemaOf(testFacet(16, "off", "1.0.0"))); err != nil {
		t.Fatal(err)
	}
	// Naming rules.
	if err := h.publish(t, "acme", schemaOf(testFacet(16, "charts.x", "1.0.0"))); err == nil {
		t.Fatal("foreign name accepted")
	}
	if err := h.publish(t, "hub-b", schemaOf(testFacet(16, "x/y", "1.0.0"))); err == nil {
		t.Fatal("re-exported import accepted")
	}
	// An implements claim that does not hold is quarantined rather than
	// refusing the valid facets.
	broken := implFacet(18, "acme.bad", r)
	broken.Services[0].Methods[0].Input = schema.Named(schema.TypeUint)
	if err := h.publish(t, "acme", schemaOf(testFacet(16, "acme", "1.0.0"), implFacet(17, "acme.png", r), broken)); err != nil {
		t.Fatal(err)
	}
	if q := h.Admin().NodeStates()["acme"].Quarantined; len(q) != 1 || q[0].Facet != "acme.bad" || !bytes.Equal(q[0].Implements, rh) {
		t.Fatalf("quarantined %+v", q)
	}
	// A claim of an interface the hub holds no document for is quarantined
	// with its hash, so a controller can add the document.
	orphan := implFacet(19, "acme.orphan", r)
	orphanHash := append([]byte{0x01}, bytes.Repeat([]byte{0x7a}, 32)...)
	orphan.Implements = orphanHash
	if err := h.publish(t, "acme", schemaOf(testFacet(16, "acme", "1.0.0"), implFacet(17, "acme.png", r), broken, orphan)); err != nil {
		t.Fatal(err)
	}
	if q := h.Admin().NodeStates()["acme"].Quarantined; len(q) != 2 || q[1].Facet != "acme.orphan" || !bytes.Equal(q[1].Implements, orphanHash) || !strings.Contains(q[1].Reason, "has an interface document") {
		t.Fatalf("quarantined %+v", q)
	}
	alice := withoutInterfaces(h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: "user:alice"}}))
	want := []string{"acme", "acme.png", "charts.svg", "hub-b/remote"}
	if got := facetNames(alice); len(got) != 4 || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] || got[3] != want[3] {
		t.Fatalf("alice sees %v", got)
	}
	// Facet IDs: stable per (node, name, major), sorted.
	for i := 1; i < len(alice.Facets); i++ {
		if alice.Facets[i-1].ID >= alice.Facets[i].ID {
			t.Fatal("not sorted")
		}
	}
	// Imported facets keep their hash under the new name.
	h1, _ := testFacet(0, "remote", "1.0.0").Hash()
	h2, _ := alice.Facets[3].Hash()
	if !bytes.Equal(h1, h2) {
		t.Fatal("import changed the facet hash")
	}
	// sparrow.defaults honours the preference.
	d := alice.Annotations[DefaultsAnnotation]
	m, err := cbor.Decode(d, cbor.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := m.(cbor.Map).Get(rh); v != alice.Facets[2].ID {
		t.Fatalf("defaults %v, want facet %d (charts.svg)", m, alice.Facets[2].ID)
	}
	// sparrow.interfaces names the interface the visible facets implement.
	names, err := cbor.Decode(alice.Annotations[InterfacesAnnotation], cbor.Options{})
	if err != nil {
		t.Fatal(err)
	}
	entry, _ := names.(cbor.Map).Get(rh)
	if l, ok := entry.([]any); !ok || len(l) != 2 || l[0] != r.Name || l[1] != r.Version {
		t.Fatalf("interfaces %v, want [%s %s]", names, r.Name, r.Version)
	}
	// A node's own facets are left out; it sees the rest that is visible
	// to node:acme.
	acme := h.viewFor(&viewer{h: h, kind: viewNode, node: h.nodes["acme"]})
	if got := facetNames(withoutInterfaces(acme)); len(got) != 2 || got[0] != "charts.svg" || got[1] != "hub-b/remote" {
		t.Fatalf("acme sees %v", got)
	}
	// A peer never gets imported facets (no re-export), and gets the hub's
	// sparrow.web.assets, which no other session lists.
	peer := h.viewFor(&viewer{h: h, kind: viewPeer, node: h.nodes["hub-b"]})
	if got := facetNames(withoutInterfaces(peer)); !reflect.DeepEqual(got, []string{assets.FacetName, "acme", "acme.png", "charts.svg"}) {
		t.Fatalf("hub-b sees %v", got)
	}
	// bob sees acme only; the interface has no visible implementation, so
	// no defaults.
	bob := h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: "user:bob"}})
	if got := facetNames(withoutInterfaces(bob)); len(got) != 1 || got[0] != "acme" {
		t.Fatalf("bob sees %v", got)
	}
	// Only the hub's own sparrow.interfaces, sparrow.nodes and sparrow.views
	// are named and have a default.
	for _, key := range []string{DefaultsAnnotation, InterfacesAnnotation} {
		m, err := cbor.Decode(bob.Annotations[key], cbor.Options{})
		if err != nil {
			t.Fatal(err)
		}
		mp := m.(cbor.Map)
		if len(mp) != 3 {
			t.Fatalf("%s names %d interfaces without a visible implementation", key, len(mp))
		}
		for _, h := range [][]byte{interfacesiface.InterfaceHash(), nodesiface.InterfaceHash(), viewsiface.InterfaceHash()} {
			if _, ok := mp.Get(h); !ok {
				t.Fatalf("%s names an interface other than the hub's own", key)
			}
		}
	}
	// Without the preferred facet, the lowest ID wins.
	cfg2 := cfg.Clone()
	cfg2.Defaults = map[string]string{string(rh): "nope"}
	h.Apply(cfg2, 2)
	full := h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: "user:alice"}})
	alice = withoutInterfaces(full)
	m, _ = cbor.Decode(full.Annotations[DefaultsAnnotation], cbor.Options{})
	if v, _ := m.(cbor.Map).Get(rh); v != alice.Facets[1].ID {
		t.Fatalf("defaults %v, want the lowest ID %d", m, alice.Facets[1].ID)
	}
	// Compatibility within a major version is checked against the last
	// listed version, across sessions: an incompatible successor is
	// quarantined while keeping the previous definition in the table.
	inc := testFacet(16, "acme", "1.1.0")
	inc.Services[0].Methods[0].Output = schema.Named(schema.TypeUint)
	if err := h.publish(t, "acme", schemaOf(inc)); err != nil {
		t.Fatal(err)
	}
	if q := h.Admin().NodeStates()["acme"].Quarantined; len(q) != 1 || q[0].Facet != "acme" {
		t.Fatalf("quarantined %+v", q)
	}
	if err := h.publish(t, "acme", schemaOf(testFacet(16, "acme", "1.2.0"))); err != nil {
		t.Fatal(err)
	}
	if q := h.Admin().NodeStates()["acme"].Quarantined; len(q) != 0 {
		t.Fatalf("expected acme to heal, got %+v", q)
	}
	if err := h.publish(t, "acme", schemaOf(testFacet(16, "acme", "2.0.0"))); err != nil {
		t.Fatal(err)
	}
	alice = h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: "user:alice"}})
	if alice.Facets[len(alice.Facets)-1].Name != "acme" {
		t.Fatalf("a new major version gets a new ID: %v", facetNames(alice))
	}
	// The views survive a restart of the table: same IDs.
	t2, _ := newTable(h.o.Store)
	if id, _ := t2.lookup(facetKey{"acme", "acme", "1"}); id != 16+1 && id != h.tab.ids[facetKey{"acme", "acme", "1"}] {
		t.Fatal("ID not persisted")
	}
}

func TestContextValidity(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	h := &Hub{clock: clk, o: Options{ContextGrace: DefaultContextGrace}}
	cc := &callContext{open: true, deadline: clk.Now().Add(10 * time.Second)}
	if !h.contextValidLocked(cc) {
		t.Fatal("open context invalid")
	}
	cc.open, cc.endedAt = false, clk.Now()
	clk.Advance(1900 * time.Millisecond)
	if !h.contextValidLocked(cc) {
		t.Fatal("invalid within the grace period")
	}
	clk.Advance(200 * time.Millisecond)
	if h.contextValidLocked(cc) {
		t.Fatal("valid after the grace period")
	}
	cc2 := &callContext{open: true, deadline: clk.Now().Add(time.Second)}
	clk.Advance(time.Second)
	if h.contextValidLocked(cc2) {
		t.Fatal("valid after the call's deadline")
	}
	cc3 := &callContext{open: true}
	clk.Advance(time.Hour)
	if !h.contextValidLocked(cc3) {
		t.Fatal("an open call without deadline")
	}
}

// Sessions with the same view key share one composed view, and a change
// of a node's facets reaches only the sessions that see the node.
func TestSharedViews(t *testing.T) {
	t.Parallel()
	cfg := &admin.Config{Nodes: map[string]*admin.NodeConfig{
		"acme":   {Link: admin.DialIn("x")},
		"charts": {Link: admin.DialIn("y")},
	}, Grants: policy(
		grant("user:alice", "*", "use"), grant("user:bob", "charts.*", "use"),
	)}
	h := unitHub(t, cfg)
	if err := h.publish(t, "acme", schemaOf(testFacet(16, "acme", "1.0.0"))); err != nil {
		t.Fatal(err)
	}
	if err := h.publish(t, "charts", schemaOf(testFacet(16, "charts.svg", "1.0.0"))); err != nil {
		t.Fatal(err)
	}
	client := func(p string) *viewer {
		v := &viewer{h: h, kind: viewClient, actor: Actor{Principal: p}}
		h.addViewer(v)
		return v
	}
	a1, a2, b := client("user:alice"), client("user:alice"), client("user:bob")
	c0, _ := h.counters()
	s1, s2 := h.viewFor(a1), h.viewFor(a2)
	if c, _ := h.counters(); c-c0 != 1 || s1 != s2 {
		t.Fatalf("two alice sessions composed %d views", c-c0)
	}
	if got := facetNames(h.viewFor(b)); len(got) != 4 || got[0] != "sparrow.interfaces" || got[1] != "sparrow.nodes" || got[2] != "sparrow.views" || got[3] != "charts.svg" {
		t.Fatalf("bob sees %v", got)
	}
	// acme changes: only alice's sessions are affected, and bob's view is
	// kept.
	h.mu.Lock()
	fs, _, err := h.checkNodeFacetsLocked(h.nodes["acme"], schemaOf(testFacet(16, "acme", "1.0.0"), testFacet(17, "acme.extra", "1.0.0")))
	if err != nil {
		h.mu.Unlock()
		t.Fatal(err)
	}
	_, changed, affected := h.commitNodeFacetsLocked(h.nodes["acme"], fs)
	h.mu.Unlock()
	if !changed || len(affected) != 2 || affected[0] == b || affected[1] == b {
		t.Fatalf("changed %v, affected %d sessions", changed, len(affected))
	}
	c1, _ := h.counters()
	h.viewFor(b)
	if got := facetNames(withoutInterfaces(h.viewFor(a1))); len(got) != 4 || got[3] != "acme.extra" {
		t.Fatalf("alice sees %v", got)
	}
	if c, _ := h.counters(); c-c1 != 1 {
		t.Fatalf("%d views composed after the change, want 1 (alice's)", c-c1)
	}
	// Alice's two sessions hold one definition of each facet.
	if v := h.viewFor(a2); !v.Facets[0].Sealed() || !v.Facets[1].Sealed() {
		t.Fatal("view facets are not sealed")
	}
}
