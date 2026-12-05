package hub

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/keyauth"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

var (
	rookeryScope = []string{"rookery.*", "host.*"}
	magpieScope  = []string{"magpie.*"}
)

func sliceDefs(kv ...any) map[string]*admin.Slice {
	m := map[string]*admin.Slice{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i].(string)] = &admin.Slice{Scope: kv[i+1].([]string)}
	}
	return m
}

func nodesOf(kv ...string) map[string]*admin.NodeConfig {
	m := map[string]*admin.NodeConfig{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i]] = dialInConfig(kv[i+1])
	}
	return m
}

func problemPaths(err error) []string {
	var out []string
	for _, p := range admin.ProblemsOf(err) {
		out = append(out, strings.Join(p.Path, "/"))
	}
	sort.Strings(out)
	return out
}

// sliceHub is a hub with no listeners, for tests of the managers and the
// merge.
func sliceHub(t *testing.T, dir string, tune func(*Options)) *Hub {
	t.Helper()
	store, err := admin.OpenStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	o := Options{Store: store, Bootstrap: []Credential{{Token: adminToken, Principal: "user:admin"}}, Logger: testLogger(t)}
	if tune != nil {
		tune(&o)
	}
	h, err := New(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { h.Close(time.Second) })
	return h
}

func commitDoc(t *testing.T, m *admin.Manager, cfg *admin.Config, windowMs uint64) uint64 {
	t.Helper()
	rev, _, _ := m.Applied()
	rev, err := m.Commit(&admin.CommitRequest{Base: rev, Config: cfg, ConfirmWithinMs: windowMs})
	if err != nil {
		t.Fatalf("commit: %v %v", err, problemPaths(err))
	}
	return rev
}

func sliceMgr(t *testing.T, h *Hub, id string) *admin.Manager {
	t.Helper()
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.slices[id]
	if s == nil {
		t.Fatalf("no slice %q", id)
	}
	return s.mgr
}

func waitState(t *testing.T, h *Hub, id string, st admin.NodeState) {
	t.Helper()
	testutil.Eventually(t, 10*time.Second, func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		n := h.nodes[id]
		return n != nil && n.state == st
	}, "node %s is not %v", id, st)
}

func sliceFacetName(id string) string { return adminiface.SliceFacetPrefix + id }

// controller connects as a key client and returns its admin client for a
// slice.
func controller(t *testing.T, f *fixture, k *keyauth.Key, slice string) (*admin.Client, *nd.Node) {
	t.Helper()
	n := keyClient(t, f, k)
	waitFacet(t, n, sliceFacetName(slice))
	c, err := admin.NewClient(n.Session(), sliceFacetName(slice))
	if err != nil {
		t.Fatal(err)
	}
	return c, n
}

func sliceCommit(t *testing.T, c *admin.Client, cfg *admin.Config, window uint64) uint64 {
	t.Helper()
	ctx := tctx(t)
	snap, err := c.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	rev, err := c.Commit(ctx, snap.Revision, cfg, window)
	if err != nil {
		t.Fatalf("slice commit: %v %v", err, problemPaths(err))
	}
	return rev
}

func keyOptions(o *Options) { o.Keys = true }

// ---------------------------------------------------------------------------
// controller_bootstrap, out_of_scope_node
// ---------------------------------------------------------------------------

// TestControllerBootstrap: the hub administrator commits a slice and the
// grant of manage on its facet for a key; the controller signs in with that
// key, stores its node's credential as a secret of the slice, commits its node
// and a grant, and the node dials in. The controller changes nothing outside
// its slice.
func TestControllerBootstrap(t *testing.T) {
	t.Parallel()
	f := newFixture(t, keyOptions)
	k, _ := keyauth.Generate()
	hubRev := f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope),
		Grants: policy(grant(k.Principal(), sliceFacetName("rookery"), "manage"))})
	c, kn := controller(t, f, k, "rookery")
	// The controller sees its slice facet and nothing of the hub's own.
	if kn.Session().PeerFacet(adminiface.Name) != nil {
		t.Fatal("the controller sees sparrow.hub.admin")
	}
	ctx := tctx(t)
	if err := c.SetSecret(ctx, "rookery-link", []byte("rookery-cred")); err != nil {
		t.Fatal(err)
	}
	if err := c.SetSecret(ctx, "host-1-link", []byte("host-cred")); err != nil {
		t.Fatal(err)
	}
	doc := &admin.Config{Nodes: nodesOf("rookery", "rookery-link", "host.1", "host-1-link"),
		Grants: policy(grant("group:eng", "rookery.*", "use"), grant("user:alice", "host.*", "use"))}
	// What lies outside the slice is refused with the problem at its path.
	if err := c.SetSecret(ctx, "magpie-link", []byte("magpie-cred")); err != nil {
		t.Fatal(err)
	}
	bad := doc.Clone()
	bad.Nodes["magpie"] = dialInConfig("magpie-link")
	snap, err := c.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.Commit(ctx, snap.Revision, bad, 0)
	mustCode(t, err, status.FailedPrecondition)
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"nodes/magpie"}) {
		t.Fatalf("problems %v", got)
	}
	rev := sliceCommit(t, c, doc, 0)
	rec := &recorder{reply: []byte{0x41, 1}}
	if _, err := dialInNode(t, f, "websocket", "rookery", "rookery-cred", rec.facet("rookery")); err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "rookery", true)
	alice := f.client("websocket", aliceToken)
	waitFacet(t, alice, "rookery")
	// Controlling a slice is an ordinary grant: nobody else sees its facet.
	if alice.Session().PeerFacet(sliceFacetName("rookery")) != nil {
		t.Fatal("alice sees the slice facet")
	}
	// The hub's own document did not change, and its watch reports the
	// slice's nodes with the slice's revision.
	if snap := f.h.Admin().Get(); snap.Revision != hubRev || len(snap.Config.Nodes) != 0 {
		t.Fatalf("the hub's document changed: %+v", snap)
	}
	ev := f.h.Admin().NodeStates()["rookery"]
	if ev.Slice != "rookery" || ev.Revision != rev || ev.State != admin.Connected {
		t.Fatalf("event %+v, slice revision %d", ev, rev)
	}
	// The controller's secrets are its own: the hub's list has none of them.
	if names := f.h.Admin().ListSecrets(); len(names) != 0 {
		t.Fatalf("hub secrets %v", names)
	}
	// And it can neither see nor call the hub's administration.
	if _, err := admin.NewClient(kn.Session(), ""); err == nil {
		t.Fatal("a client of sparrow.hub.admin for a slice controller")
	}
}

// ---------------------------------------------------------------------------
// separate_revisions, one_commit_at_a_time
// ---------------------------------------------------------------------------

// TestControllersCommitConcurrently: two controllers and the hub
// administrator commit at once, a pending commit in one document blocks none
// of the others, and nobody's commit aborts another's.
func TestControllersCommitConcurrently(t *testing.T) {
	t.Parallel()
	f := newFixture(t, keyOptions)
	ka, _ := keyauth.Generate()
	kb, _ := keyauth.Generate()
	hubRev := f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope, "magpie", magpieScope),
		Grants: policy(grant(ka.Principal(), sliceFacetName("rookery"), "manage"), grant(kb.Principal(), sliceFacetName("magpie"), "manage"))})
	ca, _ := controller(t, f, ka, "rookery")
	cb, _ := controller(t, f, kb, "magpie")
	adm, _ := f.adminClient("websocket")
	ctx := tctx(t)

	// A commit pending in one slice blocks a commit in none of the others.
	pendA := sliceCommit(t, ca, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("*", "rookery.x", "view"))}, 60000)
	snapA, _ := ca.Get(ctx)
	if snapA.State != admin.Pending || snapA.Revision != pendA {
		t.Fatalf("%+v", snapA)
	}
	_ = sliceCommit(t, cb, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("*", "magpie.x", "view"))}, 0)
	hubDoc := f.h.Admin().Get().Config.Clone()
	hubDoc.Grants = append(hubDoc.Grants, grant("user:bob", "echo.*", "view"))
	hubRev, err := adm.Commit(ctx, hubRev, hubDoc, 0)
	if err != nil {
		t.Fatalf("hub commit while a slice is pending: %v", err)
	}
	// ...but a second commit in the same document aborts.
	sn, _ := ca.Get(ctx)
	_, err = ca.Commit(ctx, sn.Revision, &admin.Config{Nodes: map[string]*admin.NodeConfig{}}, 0)
	mustCode(t, err, status.Aborted)
	if err := ca.Confirm(ctx, pendA); err != nil {
		t.Fatal(err)
	}

	// Three committers in parallel, each over and over with its own base.
	var wg sync.WaitGroup
	errs := make(chan error, 3)
	run := func(commit func(i int) error) {
		defer wg.Done()
		for i := 0; i < 15; i++ {
			if err := commit(i); err != nil {
				errs <- err
				return
			}
		}
	}
	viaClient := func(c *admin.Client, target string) func(int) error {
		return func(i int) error {
			snap, err := c.Get(ctx)
			if err != nil {
				return err
			}
			doc := &admin.Config{Nodes: map[string]*admin.NodeConfig{}}
			for j := 0; j <= i%4; j++ {
				doc.Grants = append(doc.Grants, grant("*", target+string(rune('a'+j)), "view"))
			}
			_, err = c.Commit(ctx, snap.Revision, doc, 0)
			return err
		}
	}
	wg.Add(3)
	go run(viaClient(ca, "rookery."))
	go run(viaClient(cb, "magpie."))
	go run(func(i int) error {
		snap, err := adm.Get(ctx)
		if err != nil {
			return err
		}
		doc := snap.Config.Clone()
		doc.Grants = doc.Grants[:2]
		for j := 0; j <= i%4; j++ {
			doc.Grants = append(doc.Grants, grant("user:bob", "echo."+string(rune('a'+j)), "view"))
		}
		_, err = adm.Commit(ctx, snap.Revision, doc, 0)
		return err
	})
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Errorf("a commit failed: %v %v", err, problemPaths(err))
	}
	_ = hubRev
}

// ---------------------------------------------------------------------------
// Validation of slice documents, scopes under a pending hub revision
// ---------------------------------------------------------------------------

func TestSliceDocumentRules(t *testing.T) {
	t.Parallel()
	h := sliceHub(t, t.TempDir(), nil)
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope, "magpie", magpieScope)}, 0)
	m := sliceMgr(t, h, "rookery")
	if err := m.SetSecret("s1", []byte("v1")); err != nil {
		t.Fatal(err)
	}
	_ = m.SetSecret("s2", []byte("v2"))
	good, _ := adminiface.Interface().CanonicalBytes()
	cases := []struct {
		name string
		cfg  *admin.Config
		want []string
	}{
		{"a node of the slice", &admin.Config{Nodes: nodesOf("host.1a2b", "s1", "rookery", "s2")}, nil},
		{"a node of another slice", &admin.Config{Nodes: nodesOf("magpie", "s1")}, []string{"nodes/magpie"}},
		{"a node of the hub", &admin.Config{Nodes: nodesOf("hostess", "s1")}, []string{"nodes/hostess"}},
		{"a grant for a group", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("group:ops@login.example.com", "host.*", "use"))}, nil},
		{"a grant for another node's facet", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("node:magpie", "rookery.hosts", "use"))}, nil},
		{"a grant on everything", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("user:ada@login.example.com", "*", "view"))}, []string{"grants/0/target"}},
		{"a grant outside", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("user:ada@login.example.com", "magpie.data", "use"))}, []string{"grants/0/target"}},
		{"a grant on an import over a node's link", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("user:ada@login.example.com", "rookery.office/*", "use"))}, nil},
		{"a grant on an import over another link", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("user:ada@login.example.com", "office/*", "use"))}, []string{"grants/0/target"}},
		{"an interface document", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Interfaces: [][]byte{good}}, nil},
		{"defaults", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Defaults: map[string]string{"x": "y"}}, []string{"defaults"}},
		{"extensions", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Extensions: map[string][]byte{"ref.web": {0xa0}}}, []string{"extensions"}},
		{"slices", &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("x", []string{"x.*"})}, []string{"slices"}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			ps, err := m.Validate(mustRev(m), c.cfg)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, p := range ps {
				got = append(got, strings.Join(p.Path, "/"))
			}
			sort.Strings(got)
			sort.Strings(c.want)
			if strings.Join(got, ",") != strings.Join(c.want, ",") {
				t.Fatalf("problems %v, want %v", got, c.want)
			}
		})
	}
}

func sortedNames(s *schema.Schema) []string {
	out := facetNames(s)
	sort.Strings(out)
	return out
}

func waitNodeGone(t *testing.T, h *Hub, id string) {
	t.Helper()
	testutil.Eventually(t, 20*time.Second, func() bool {
		_, ok := h.Stats().Nodes[id]
		return !ok
	}, "node %s is still configured", id)
}

func mustRev(m *admin.Manager) uint64 { r, _, _ := m.Applied(); return r }

// TestSliceScopeUnderPendingHubRevision: while a revision of the hub's
// document is pending, a slice document is valid only inside the slice's
// scope in the applied document and in the rollback target, so rolling the
// hub's document back never leaves a slice holding what lies outside its scope;
// and the hub's document can't narrow a scope below the slice's content.
func TestSliceScopeUnderPendingHubRevision(t *testing.T) {
	t.Parallel()
	h := sliceHub(t, t.TempDir(), nil)
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", []string{"rookery.*"})}, 0)
	m := sliceMgr(t, h, "rookery")
	_ = m.SetSecret("s1", []byte("v1"))
	_ = m.SetSecret("s2", []byte("v2"))
	commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1"), Grants: policy(grant("*", "rookery", "view"))}, 0)

	// Widening the scope is pending: the slice can't use the new part yet.
	wide := &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}
	pending := commitDoc(t, h.adm, wide, 60000)
	rev := mustRev(m)
	_, err := m.Commit(&admin.CommitRequest{Base: rev, Config: &admin.Config{Nodes: nodesOf("rookery", "s1", "host.1", "s2"),
		Grants: policy(grant("*", "host.*", "use"))}})
	mustCode(t, err, status.FailedPrecondition)
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"grants/0/target", "nodes/host.1"}) {
		t.Fatalf("problems %v", got)
	}
	// A rollback of the hub's document leaves the slice as it was.
	if _, err := h.adm.Rollback(pending); err != nil {
		t.Fatal(err)
	}
	_, doc, _ := m.Applied()
	if len(doc.Nodes) != 1 || doc.Nodes["rookery"] == nil {
		t.Fatalf("slice holds %v", doc.NodeIDs())
	}
	// Confirmed, the wider scope is the slice's.
	pending = commitDoc(t, h.adm, wide, 60000)
	if err := h.adm.Confirm(pending); err != nil {
		t.Fatal(err)
	}
	commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1", "host.1", "s2")}, 0)

	// Narrowing it below the slice's content is refused, naming what lies
	// outside.
	narrow := &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", []string{"rookery.*"})}
	_, err = h.adm.Commit(&admin.CommitRequest{Base: mustRev(h.adm), Config: narrow})
	mustCode(t, err, status.FailedPrecondition)
	ps := admin.ProblemsOf(err)
	if len(ps) != 1 || strings.Join(ps[0].Path, "/") != "slices/rookery/scope" || !strings.Contains(ps[0].Message, "host.1") {
		t.Fatalf("problems %v", ps)
	}
	// Also while a commit of the slice is pending: its rollback target counts.
	commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1")}, 60000)
	_, err = h.adm.Commit(&admin.CommitRequest{Base: mustRev(h.adm), Config: narrow})
	mustCode(t, err, status.FailedPrecondition)
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"slices/rookery/scope"}) {
		t.Fatalf("problems %v", got)
	}
	// A hub node inside a slice's scope.
	_, err = h.adm.Commit(&admin.CommitRequest{Base: mustRev(h.adm), Config: &admin.Config{Nodes: nodesOf("host.9", "s9"), Slices: wide.Slices}})
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"nodes/host.9", "nodes/host.9/link/credential"}) {
		t.Fatalf("problems %v", got)
	}
}

// ---------------------------------------------------------------------------
// slice_secrets, distinct_across_slices
// ---------------------------------------------------------------------------

func TestSliceSecrets(t *testing.T) {
	t.Parallel()
	h := sliceHub(t, t.TempDir(), nil)
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope, "magpie", magpieScope)}, 0)
	a, b := sliceMgr(t, h, "rookery"), sliceMgr(t, h, "magpie")
	_ = a.SetSecret("link", []byte("va"))
	// The names are resolved among the slice's own secrets only.
	_, err := b.Commit(&admin.CommitRequest{Base: 0, Config: &admin.Config{Nodes: nodesOf("magpie", "link")}})
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"nodes/magpie/link/credential"}) {
		t.Fatalf("problems %v", got)
	}
	_, err = h.adm.Commit(&admin.CommitRequest{Base: mustRev(h.adm), Config: &admin.Config{Nodes: nodesOf("acme", "link"), Slices: h.adm.Get().Config.Slices}})
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"nodes/acme/link/credential"}) {
		t.Fatalf("problems %v", got)
	}
	if names := b.ListSecrets(); len(names) != 0 {
		t.Fatalf("secrets %v", names)
	}
	// The same name may exist in two slices, each with its own value.
	if err := b.SetSecret("link", []byte("vb")); err != nil {
		t.Fatal(err)
	}
	commitDoc(t, a, &admin.Config{Nodes: nodesOf("rookery", "link")}, 0)
	commitDoc(t, b, &admin.Config{Nodes: nodesOf("magpie", "link")}, 0)
	// Each node's credential is looked up in its own slice.
	if n, err := h.nodeForCredential([]byte("va")); err != nil || n.id != "rookery" {
		t.Fatalf("%v %v", n, err)
	}
	if n, err := h.nodeForCredential([]byte("vb")); err != nil || n.id != "magpie" {
		t.Fatalf("%v %v", n, err)
	}
}

func TestSecretValuesDistinctAcrossDocuments(t *testing.T) {
	t.Parallel()
	h := sliceHub(t, t.TempDir(), nil)
	slices := sliceDefs("rookery", rookeryScope, "magpie", magpieScope)
	_ = h.adm.SetSecret("hub-link", []byte("same"))
	_ = h.adm.SetSecret("hub-link-2", []byte("other"))
	commitDoc(t, h.adm, &admin.Config{Nodes: nodesOf("acme", "hub-link"), Slices: slices}, 0)
	a, b := sliceMgr(t, h, "rookery"), sliceMgr(t, h, "magpie")
	_ = a.SetSecret("a-link", []byte("same"))
	_ = a.SetSecret("a-link-2", []byte("a2"))
	_ = b.SetSecret("b-link", []byte("b1"))
	_ = b.SetSecret("b-link-2", []byte("a2"))
	// A slice reusing a value of the hub's document is refused at its node.
	_, err := a.Commit(&admin.CommitRequest{Base: 0, Config: &admin.Config{Nodes: nodesOf("rookery", "a-link")}})
	mustCode(t, err, status.FailedPrecondition)
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"nodes/rookery/link/credential"}) {
		t.Fatalf("problems %v", got)
	}
	commitDoc(t, a, &admin.Config{Nodes: nodesOf("rookery", "a-link-2")}, 0)
	// And so is another slice's.
	_, err = b.Commit(&admin.CommitRequest{Base: 0, Config: &admin.Config{Nodes: nodesOf("magpie", "b-link-2")}})
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"nodes/magpie/link/credential"}) {
		t.Fatalf("problems %v", got)
	}
	commitDoc(t, b, &admin.Config{Nodes: nodesOf("magpie", "b-link")}, 0)
	// The hub's document reusing a slice's value is refused in the hub's.
	_, err = h.adm.Commit(&admin.CommitRequest{Base: mustRev(h.adm), Config: &admin.Config{Nodes: nodesOf("acme", "hub-link", "acme2", "hub-link-2"), Slices: slices}})
	if err != nil {
		t.Fatalf("%v %v", err, problemPaths(err))
	}
	_ = h.adm.SetSecret("hub-link-3", []byte("b1"))
	_, err = h.adm.Commit(&admin.CommitRequest{Base: mustRev(h.adm), Config: &admin.Config{Nodes: nodesOf("acme", "hub-link", "acme2", "hub-link-3"), Slices: slices}})
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"nodes/acme2/link/credential"}) {
		t.Fatalf("problems %v", got)
	}
	// A rollback target counts: the value a pending slice commit gave up
	// comes back if it is rolled back.
	pend := commitDoc(t, a, &admin.Config{Nodes: nodesOf("rookery", "a-link-2")}, 0)
	_ = a.SetSecret("a-link-3", []byte("a3"))
	pend = commitDoc(t, a, &admin.Config{Nodes: nodesOf("rookery", "a-link-3")}, 60000)
	_ = pend
	_ = h.adm.SetSecret("hub-link-4", []byte("a2"))
	_, err = h.adm.Commit(&admin.CommitRequest{Base: mustRev(h.adm), Config: &admin.Config{Nodes: nodesOf("acme", "hub-link", "acme2", "hub-link-4"), Slices: slices}})
	if got := problemPaths(err); !reflect.DeepEqual(got, []string{"nodes/acme2/link/credential"}) {
		t.Fatalf("a rollback target's secret was reusable: %v", got)
	}
}

// ---------------------------------------------------------------------------
// The slice's own revisions, rollback and watch
// ---------------------------------------------------------------------------

func TestSliceDeadlineRollbackAndWatch(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	h := sliceHub(t, t.TempDir(), func(o *Options) { o.Clock = clk })
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}, 0)
	m := sliceMgr(t, h, "rookery")
	_ = m.SetSecret("s1", []byte("v1"))
	confirmed := commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1")}, 0)
	waitState(t, h, "rookery", admin.Offline)
	events, _, cancel := m.Watch()
	defer cancel()
	snap := func() *admin.Event {
		b := <-events
		e, err := admin.DecodeEvent(b)
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	// revision skips the node events between revision events.
	revision := func() *admin.Event {
		for {
			if e := snap(); e.Node == nil {
				return e
			}
		}
	}
	if e := snap(); e.Snapshot == nil || e.Snapshot.Revision != confirmed {
		t.Fatalf("first event %+v", e)
	}
	if e := snap(); e.Node == nil || e.Node.Node != "rookery" || e.Node.Slice != "" || e.Node.Revision != confirmed {
		t.Fatalf("node event %+v", e.Node)
	}
	// A commit with a window is applied, and rolled back at its deadline
	// with the next revision of the slice, whatever the hub's own is.
	hubRev := mustRev(h.adm)
	pend := commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1"), Grants: policy(grant("user:alice", "rookery", "use"))}, 1000)
	if e := revision(); e.Revision == nil || e.Revision.Revision != pend || e.Revision.State != admin.Pending {
		t.Fatalf("%+v", e.Revision)
	}
	if got := len(h.decide.idx.grants); got != 1 {
		t.Fatalf("the pending grants are not applied: %d", got)
	}
	clk.Advance(time.Second)
	if e := revision(); e.Revision == nil || e.Revision.State != admin.RolledBack {
		t.Fatalf("%+v", e.Revision)
	}
	if e := revision(); e.Revision == nil || e.Revision.Revision != pend+1 || e.Revision.State != admin.Confirmed {
		t.Fatalf("%+v", e.Revision)
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		h.mu.Lock()
		defer h.mu.Unlock()
		return len(h.decide.idx.grants) == 0
	}, "the grant of the rolled back revision still applies")
	if mustRev(h.adm) != hubRev {
		t.Fatal("the hub's revision moved")
	}
	// The manager of a removed slice ends the watch with unimplemented.
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}}, 0)
	for range events {
	}
	if !m.Stopped() {
		t.Fatal("the removed slice's manager runs")
	}
}

// ---------------------------------------------------------------------------
// Removal: kept while pending, restored by a rollback, discarded by a
// confirmation
// ---------------------------------------------------------------------------

func dirEntries(t *testing.T, dir string) []string {
	t.Helper()
	es, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range es {
		out = append(out, e.Name())
	}
	return out
}

func TestSliceRemovalRolledBackRestoresSlice(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := sliceHub(t, dir, nil)
	with := &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}
	commitDoc(t, h.adm, with, 0)
	m := sliceMgr(t, h, "rookery")
	_ = m.SetSecret("s1", []byte("v1"))
	doc := &admin.Config{Nodes: nodesOf("rookery", "s1"), Grants: policy(grant("user:alice", "rookery", "use"))}
	rev := commitDoc(t, m, doc, 0)
	waitState(t, h, "rookery", admin.Offline)
	oldID := h.slices["rookery"].facetID

	// Removed, pending: the slice stops applying and its facet is gone.
	pend := commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}}, 60000)
	h.mu.Lock()
	_, live := h.slices["rookery"]
	_, kept := h.retained["rookery"]
	nNodes, nGrants := len(h.nodes), len(h.decide.idx.grants)
	h.mu.Unlock()
	if live || !kept || nNodes != 0 || nGrants != 0 {
		t.Fatalf("live %v kept %v nodes %d grants %d", live, kept, nNodes, nGrants)
	}
	if !m.Stopped() {
		t.Fatal("the removed slice's manager runs")
	}
	if _, err := m.Commit(&admin.CommitRequest{Base: rev, Config: doc}); session.Code(err) != status.Unimplemented {
		t.Fatalf("commit on a removed slice: %v", err)
	}
	if h.facetIDOf(sliceFacetName("rookery")) != 0 {
		t.Fatal("the facet of a removed slice is listed")
	}
	// Its files stay, with its secrets.
	if got := dirEntries(t, filepath.Join(dir, "slices", "rookery")); !contains(got, "state.cbor") || !contains(got, "secrets") {
		t.Fatalf("files %v", got)
	}
	// Rolling the removal back restores the slice: document, revision and
	// secrets.
	if _, err := h.adm.Rollback(pend); err != nil {
		t.Fatal(err)
	}
	m2 := sliceMgr(t, h, "rookery")
	r2, d2, st := m2.Applied()
	if r2 != rev || !d2.Equal(doc) || st != admin.Confirmed {
		t.Fatalf("restored at %d %v: %v", r2, st, d2)
	}
	if v, ok := m2.SecretValue("s1"); !ok || string(v) != "v1" {
		t.Fatal("the secret was not restored")
	}
	waitState(t, h, "rookery", admin.Offline)
	h.mu.Lock()
	newID, grants := h.slices["rookery"].facetID, len(h.decide.idx.grants)
	h.mu.Unlock()
	if grants != 1 {
		t.Fatalf("grants %d", grants)
	}
	if newID == 0 || newID == oldID {
		t.Fatalf("the facet ID was %d, is %d: a retired ID is never reused", oldID, newID)
	}
	// The restored slice works.
	commitDoc(t, m2, &admin.Config{Nodes: nodesOf("rookery", "s1")}, 0)
}

func (h *Hub) facetIDOf(name string) uint64 {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, f := range h.hubFacetsLocked() {
		if f.ref.Name == name {
			return f.ref.ID
		}
	}
	return 0
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func TestSliceRemovalConfirmedKeepsRevisionsMonotonic(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := sliceHub(t, dir, nil)
	with := &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}
	commitDoc(t, h.adm, with, 0)
	m := sliceMgr(t, h, "rookery")
	_ = m.SetSecret("s1", []byte("v1"))
	commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1")}, 0)
	commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1"), Grants: policy(grant("*", "rookery", "view"))}, 0)
	highest := m.HighWater()
	if highest != 2 {
		t.Fatalf("highwater %d", highest)
	}
	pend := commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}}, 60000)
	if err := h.adm.Confirm(pend); err != nil {
		t.Fatal(err)
	}
	// Only the highest revision stays.
	if got := dirEntries(t, filepath.Join(dir, "slices", "rookery")); !reflect.DeepEqual(got, []string{"highwater"}) {
		t.Fatalf("files %v", got)
	}
	h.mu.Lock()
	_, kept := h.retained["rookery"]
	h.mu.Unlock()
	if kept {
		t.Fatal("the confirmed removal is still kept")
	}
	// A slice with the same ID starts empty and confirmed at that revision;
	// its old secret is gone.
	commitDoc(t, h.adm, with, 0)
	m2 := sliceMgr(t, h, "rookery")
	rev, doc, st := m2.Applied()
	if rev != highest || st != admin.Confirmed || len(doc.Nodes) != 0 || len(doc.Grants) != 0 {
		t.Fatalf("new slice at %d %v %v", rev, st, doc)
	}
	if names := m2.ListSecrets(); len(names) != 0 {
		t.Fatalf("secrets %v", names)
	}
	if got := commitDoc(t, m2, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("*", "rookery", "view"))}, 0); got != highest+1 {
		t.Fatalf("next revision %d, want %d", got, highest+1)
	}
	// The same holds for a removal confirmed at once, and across restarts.
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}}, 0)
	if got := dirEntries(t, filepath.Join(dir, "slices", "rookery")); !reflect.DeepEqual(got, []string{"highwater"}) {
		t.Fatalf("files %v", got)
	}
	h.Close(time.Second)
	h2 := sliceHub(t, dir, nil)
	commitDoc(t, h2.adm, with, 0)
	if rev, _, _ := sliceMgr(t, h2, "rookery").Applied(); rev != highest+1 {
		t.Fatalf("after a restart the slice starts at %d, want %d", rev, highest+1)
	}
}

// A removal that is still pending at a restart is rolled back with the hub's
// document, and the slice is as it was.
func TestRestartPendingSliceRemoval(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := sliceHub(t, dir, nil)
	with := &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}
	commitDoc(t, h.adm, with, 0)
	m := sliceMgr(t, h, "rookery")
	_ = m.SetSecret("s1", []byte("v1"))
	doc := &admin.Config{Nodes: nodesOf("rookery", "s1")}
	rev := commitDoc(t, m, doc, 0)
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}}, 60000)
	h.Close(time.Second)
	h2 := sliceHub(t, dir, nil)
	r2, d2, _ := sliceMgr(t, h2, "rookery").Applied()
	if r2 != rev || !d2.Equal(doc) {
		t.Fatalf("slice at %d: %v", r2, d2)
	}
	if v, ok := sliceMgr(t, h2, "rookery").SecretValue("s1"); !ok || string(v) != "v1" {
		t.Fatal("secret lost")
	}
}

// A commit of a slice that is pending at a restart is rolled back, as the
// hub's own is, as the next revision of the slice.
func TestRestartPendingSliceCommit(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := sliceHub(t, dir, nil)
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}, 0)
	hubRev := mustRev(h.adm)
	m := sliceMgr(t, h, "rookery")
	_ = m.SetSecret("s1", []byte("v1"))
	_ = m.SetSecret("s2", []byte("v2"))
	good := &admin.Config{Nodes: nodesOf("rookery", "s1")}
	rev := commitDoc(t, m, good, 0)
	pend := commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1", "host.1", "s2")}, 60000)
	h.Close(time.Second)

	h2 := sliceHub(t, dir, nil)
	m2 := sliceMgr(t, h2, "rookery")
	snap := m2.Get()
	if snap.Revision != pend+1 || snap.State != admin.Confirmed || !snap.Config.Equal(good) {
		t.Fatalf("after the restart: %d %v (pending %d, confirmed %d) %v", snap.Revision, snap.State, pend, rev, snap.Config.NodeIDs())
	}
	if mustRev(h2.adm) != hubRev {
		t.Fatalf("the hub's own revision is %d, was %d", mustRev(h2.adm), hubRev)
	}
	waitState(t, h2, "rookery", admin.Offline)
	h2.mu.Lock()
	_, other := h2.nodes["host.1"]
	h2.mu.Unlock()
	if other {
		t.Fatal("the rolled back node is configured")
	}
}

func TestCorruptSliceStateStopsTheHub(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := sliceHub(t, dir, nil)
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}, 0)
	commitDoc(t, sliceMgr(t, h, "rookery"), &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Grants: policy(grant("*", "rookery", "view"))}, 0)
	h.Close(time.Second)
	if err := os.WriteFile(filepath.Join(dir, "slices", "rookery", "state.cbor"), []byte{0xff, 0x00}, 0o600); err != nil {
		t.Fatal(err)
	}
	store, _ := admin.OpenStore(dir)
	_, err := New(Options{Store: store, Bootstrap: []Credential{{Token: "t", Principal: "user:admin"}}})
	if err == nil || !strings.Contains(err.Error(), "rookery") {
		t.Fatalf("New: %v", err)
	}
}

// Slice stores no confirmed document names are cleaned at start.
func TestStaleSliceStoresDiscardedAtStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	h := sliceHub(t, dir, nil)
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}, 0)
	m := sliceMgr(t, h, "rookery")
	_ = m.SetSecret("s1", []byte("v1"))
	commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "s1")}, 0)
	h.Close(time.Second)
	// The hub's document is changed behind its back, as a crash between the
	// confirmation of a removal and its cleanup leaves it.
	store, _ := admin.OpenStore(dir)
	cur, doc := mustState(t, store)
	doc.Slices = nil
	if err := store.Write("state.cbor", stateBytes(cur, doc)); err != nil {
		t.Fatal(err)
	}
	h2 := sliceHub(t, dir, nil)
	_ = h2
	if got := dirEntries(t, filepath.Join(dir, "slices", "rookery")); !reflect.DeepEqual(got, []string{"highwater"}) {
		t.Fatalf("files %v", got)
	}
}

func mustState(t *testing.T, store *admin.Store) (uint64, *admin.Config) {
	t.Helper()
	m, err := admin.NewManager(admin.Options{Store: store})
	if err != nil {
		t.Fatal(err)
	}
	rev, doc, _ := m.Applied()
	return rev, doc
}

func stateBytes(rev uint64, doc *admin.Config) []byte {
	b := cbor.AppendArrayHead(nil, 2)
	b = cbor.AppendUint(b, rev)
	return doc.AppendTo(b)
}

// ---------------------------------------------------------------------------
// Nodes, grants and interface documents merged across slices
// ---------------------------------------------------------------------------

func TestMergedAcrossSlices(t *testing.T) {
	t.Parallel()
	r := renderer()
	rb, _ := r.Encode()
	h := sliceHub(t, t.TempDir(), nil)
	_ = h.adm.SetSecret("acme-link", []byte("acme"))
	hubRev := commitDoc(t, h.adm, &admin.Config{Nodes: nodesOf("acme", "acme-link"), Slices: sliceDefs("rookery", rookeryScope, "magpie", magpieScope),
		Grants: policy(grant("user:alice", "acme", "view"))}, 0)
	a, b := sliceMgr(t, h, "rookery"), sliceMgr(t, h, "magpie")
	_ = a.SetSecret("l1", []byte("1"))
	_ = a.SetSecret("l2", []byte("2"))
	_ = b.SetSecret("l3", []byte("3"))
	revA := commitDoc(t, a, &admin.Config{Nodes: nodesOf("rookery", "l1", "host.1", "l2"), Interfaces: [][]byte{rb},
		Grants: policy(grant("user:alice", "rookery.*", "use"), grant("group:eng", "host.*", "use"))}, 0)
	revB := commitDoc(t, b, &admin.Config{Nodes: nodesOf("magpie", "l3"), Grants: policy(grant("user:alice", "magpie", "use"))}, 0)
	if revA != 1 || revB != 1 {
		t.Fatalf("revisions %d %d", revA, revB)
	}
	// The configured nodes are the union.
	h.mu.Lock()
	var ids []string
	for id := range h.nodes {
		ids = append(ids, id)
	}
	h.mu.Unlock()
	sort.Strings(ids)
	if !reflect.DeepEqual(ids, []string{"acme", "host.1", "magpie", "rookery"}) {
		t.Fatalf("nodes %v", ids)
	}
	// The interface document of a slice verifies a claim of a node of
	// another.
	if err := h.publish(t, "magpie", schemaOf(implFacet(16, "magpie", r))); err != nil {
		t.Fatal(err)
	}
	if q := h.Admin().NodeStates()["magpie"].Quarantined; len(q) != 0 {
		t.Fatalf("quarantined %v", q)
	}
	if err := h.publish(t, "rookery", schemaOf(testFacet(16, "rookery", "1.0.0"), implFacet(17, "rookery.png", r))); err != nil {
		t.Fatal(err)
	}
	if err := h.publish(t, "acme", schemaOf(testFacet(16, "acme", "1.0.0"))); err != nil {
		t.Fatal(err)
	}
	// The grants of every document apply.
	alice := h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: "user:alice"}})
	if got := sortedNames(alice); !reflect.DeepEqual(got, []string{"acme", "magpie", "rookery", "rookery.png", "sparrow.interfaces", "sparrow.nodes"}) {
		t.Fatalf("alice sees %v", got)
	}
	eng := h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: "user:carol", Groups: []string{"group:eng"}}})
	if got := facetNames(withoutInterfaces(eng)); len(got) != 0 {
		t.Fatalf("carol sees %v (host.1 has published nothing)", got)
	}
	// Events carry the slice and its revision; the hub's watch has every
	// node, a slice's only its own.
	states := h.Admin().NodeStates()
	for id, want := range map[string]admin.NodeEvent{
		"acme": {Slice: "", Revision: hubRev}, "rookery": {Slice: "rookery", Revision: revA},
		"host.1": {Slice: "rookery", Revision: revA}, "magpie": {Slice: "magpie", Revision: revB},
	} {
		if got := states[id]; got.Slice != want.Slice || got.Revision != want.Revision {
			t.Errorf("hub event of %s: slice %q revision %d, want %q %d", id, got.Slice, got.Revision, want.Slice, want.Revision)
		}
	}
	if got := a.NodeStates(); len(got) != 2 || got["rookery"].Slice != "" || got["host.1"].Revision != revA {
		t.Fatalf("rookery's events %v", got)
	}
	if got := b.NodeStates(); len(got) != 1 {
		t.Fatalf("magpie's events %v", got)
	}
	// A revision of the hub's document leaves a slice node's revision alone.
	hubRev2 := commitDoc(t, h.adm, &admin.Config{Nodes: nodesOf("acme", "acme-link"), Slices: h.adm.Get().Config.Slices,
		Grants: policy(grant("user:alice", "acme", "view"), grant("user:bob", "acme", "view"))}, 0)
	states = h.Admin().NodeStates()
	if states["acme"].Revision != hubRev2 || states["rookery"].Revision != revA {
		t.Fatalf("after the hub's revision: acme %d (want %d), rookery %d (want %d)", states["acme"].Revision, hubRev2, states["rookery"].Revision, revA)
	}
	// A slice revision removing a node reports it removed, in the slice's
	// revision.
	aliceGrant := policy(grant("user:alice", "rookery.*", "use"))
	revA2 := commitDoc(t, a, &admin.Config{Nodes: nodesOf("rookery", "l1"), Interfaces: [][]byte{rb}, Grants: aliceGrant}, 0)
	testutil.Eventually(t, 5*time.Second, func() bool {
		_, ok := h.Admin().NodeStates()["host.1"]
		return !ok
	}, "host.1 is still reported")
	if h.Admin().NodeStates()["rookery"].Revision != revA2 {
		t.Fatal("rookery does not reflect its slice's revision")
	}
	// A shrinking union quarantines nothing already admitted.
	commitDoc(t, a, &admin.Config{Nodes: nodesOf("rookery", "l1"), Grants: aliceGrant}, 0)
	alice = h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: "user:alice"}})
	if got := sortedNames(alice); !reflect.DeepEqual(got, []string{"acme", "magpie", "rookery", "rookery.png", "sparrow.interfaces", "sparrow.nodes"}) {
		t.Fatalf("alice sees %v after the interface left the union", got)
	}
	if q := h.Admin().NodeStates()["magpie"].Quarantined; len(q) != 0 {
		t.Fatalf("quarantined %v", q)
	}
}

// The hub removing a slice reports its nodes removed, in the hub's revision,
// with the slice named, to the hub's watch.
func TestSliceRemovalReportsNodesRemoved(t *testing.T) {
	t.Parallel()
	h := sliceHub(t, t.TempDir(), nil)
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)}, 0)
	m := sliceMgr(t, h, "rookery")
	_ = m.SetSecret("l1", []byte("1"))
	commitDoc(t, m, &admin.Config{Nodes: nodesOf("rookery", "l1")}, 0)
	waitState(t, h, "rookery", admin.Offline)
	events, _, cancel := h.adm.Watch()
	defer cancel()
	rev := commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}}, 0)
	deadline := time.After(10 * time.Second)
	for {
		select {
		case b := <-events:
			e, err := admin.DecodeEvent(b)
			if err != nil {
				t.Fatal(err)
			}
			if e.Node != nil && e.Node.State == admin.Removed {
				if e.Node.Node != "rookery" || e.Node.Slice != "rookery" || e.Node.Revision != rev {
					t.Fatalf("%+v", e.Node)
				}
				return
			}
		case <-deadline:
			t.Fatal("no removed event")
		}
	}
}

// ---------------------------------------------------------------------------
// The facets: defaults, exports, fixed grants
// ---------------------------------------------------------------------------

func TestSliceFacetsAndDefaults(t *testing.T) {
	t.Parallel()
	// The admin facet gets a high ID so that the slice facets sort before it.
	h := sliceHub(t, t.TempDir(), func(o *Options) { o.AdminFacetID = 100 })
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope, "magpie", magpieScope)}, 0)
	h.mu.Lock()
	ids := map[string]uint64{"rookery": h.slices["rookery"].facetID, "magpie": h.slices["magpie"].facetID}
	h.mu.Unlock()
	if ids["rookery"] == 0 || ids["magpie"] == 0 || ids["rookery"] == ids["magpie"] || ids["rookery"] >= 100 {
		t.Fatalf("ids %v", ids)
	}
	// The bootstrap administrator has manage on every slice facet.
	admView := h.viewFor(&viewer{h: h, kind: viewClient, actor: Actor{Principal: "user:admin"}})
	if got := facetNames(admView); !reflect.DeepEqual(got, []string{"sparrow.interfaces", "sparrow.nodes", "sparrow.hub.slice.magpie", "sparrow.hub.slice.rookery", "sparrow.hub.admin"}) && !reflect.DeepEqual(got, []string{"sparrow.interfaces", "sparrow.nodes", "sparrow.hub.slice.rookery", "sparrow.hub.slice.magpie", "sparrow.hub.admin"}) {
		t.Fatalf("admin sees %v", got)
	}
	for _, f := range withoutInterfaces(admView).Facets {
		if f.Version != "1.2.0" || !bytes.Equal(f.Implements, adminiface.InterfaceHash()) {
			t.Fatalf("%s %s", f.Name, f.Version)
		}
		for _, m := range f.Services[0].Methods {
			if MethodLevel(&m) != "manage" {
				t.Fatalf("%s.%s is not a manage method", f.Name, m.Name)
			}
		}
	}
	// sparrow.defaults names sparrow.hub.admin for the interface, though the
	// slice facets implement it too.
	d, err := cbor.Decode(admView.Annotations[DefaultsAnnotation], cbor.Options{})
	if err != nil {
		t.Fatal(err)
	}
	if v, _ := d.(cbor.Map).Get(adminiface.InterfaceHash()); v != uint64(100) {
		t.Fatalf("the default of the admin interface is %v", v)
	}
	// Facet IDs stay while the slice exists, across hub revisions.
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: h.adm.Get().Config.Slices, Grants: policy(grant("user:bob", "acme", "view"))}, 0)
	h.mu.Lock()
	same := h.slices["rookery"].facetID == ids["rookery"]
	h.mu.Unlock()
	if !same {
		t.Fatal("the facet ID of a slice changed")
	}
	// A peer never gets a slice facet, whatever the grants say.
	_ = h.adm.SetSecret("peer-link", []byte("p"))
	commitDoc(t, h.adm, &admin.Config{Nodes: map[string]*admin.NodeConfig{"hub-b": {Link: admin.DialIn("peer-link"), Peer: boolp(true)}},
		Slices: h.adm.Get().Config.Slices, Grants: policy(grant("node:hub-b", "*", "manage"))}, 0)
	if err := h.publish(t, "hub-b", schemaOf(testFacet(20, "remote", "1.0.0"))); err != nil {
		t.Fatal(err)
	}
	peer := h.viewFor(&viewer{h: h, kind: viewPeer, node: h.nodes["hub-b"]})
	for _, n := range facetNames(peer) {
		if strings.HasPrefix(n, "sparrow.hub.") {
			t.Fatalf("the peer sees %s", n)
		}
	}
}

// ---------------------------------------------------------------------------
// Running calls and watches of a removed slice
// ---------------------------------------------------------------------------

func TestSliceRemovalEndsCallsAndRollbackRestores(t *testing.T) {
	t.Parallel()
	f := newFixture(t, keyOptions)
	k, _ := keyauth.Generate()
	adm, _ := f.adminClient("websocket")
	ctx := tctx(t)
	with := &admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope),
		Grants: policy(grant(k.Principal(), sliceFacetName("rookery"), "manage"))}
	hubRev := f.commit(with)
	c, kn := controller(t, f, k, "rookery")
	if err := c.SetSecret(ctx, "rookery-link", []byte("rookery-cred")); err != nil {
		t.Fatal(err)
	}
	doc := &admin.Config{Nodes: nodesOf("rookery", "rookery-link"), Grants: policy(grant("user:alice", "rookery", "use"))}
	rev := sliceCommit(t, c, doc, 0)
	rec := &recorder{reply: []byte{0x41, 1}}
	if _, err := dialInNode(t, f, "websocket", "rookery", "rookery-cred", rec.facet("rookery")); err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "rookery", true)
	alice := f.client("websocket", aliceToken)
	waitFacet(t, alice, "rookery")
	oldID := kn.Session().PeerFacet(sliceFacetName("rookery")).ID
	w, err := c.Watch(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if e, err := w.Next(ctx); err != nil || e.Snapshot == nil {
		t.Fatalf("%v %v", e, err)
	}

	// Remove the slice, pending.
	pend, err := adm.Commit(ctx, hubRev, &admin.Config{Nodes: map[string]*admin.NodeConfig{},
		Grants: policy(grant(k.Principal(), sliceFacetName("rookery"), "manage"))}, 60000)
	if err != nil {
		t.Fatalf("%v %v", err, problemPaths(err))
	}
	// The running watch ends with unimplemented...
	for {
		_, err := w.Next(ctx)
		if err == nil {
			continue
		}
		mustCode(t, err, status.Unimplemented)
		break
	}
	// ...the facet is gone, so new calls fail, the node's session ended and
	// its grants no longer apply.
	waitNoFacet(t, kn, sliceFacetName("rookery"))
	_, err = c.Get(ctx)
	mustCode(t, err, status.Unimplemented)
	waitNodeGone(t, f.h, "rookery")
	waitNoFacet(t, alice, "rookery")
	if st := f.h.Admin().NodeStates()["rookery"]; st.State == admin.Connected {
		t.Fatalf("node state %+v", st)
	}

	// A rollback restores the slice with its content.
	if _, err := adm.Rollback(ctx, pend); err != nil {
		t.Fatal(err)
	}
	newID := waitFacet(t, kn, sliceFacetName("rookery"))
	if newID == oldID {
		t.Fatal("a retired facet ID came back")
	}
	c2, err := admin.NewClient(kn.Session(), sliceFacetName("rookery"))
	if err != nil {
		t.Fatal(err)
	}
	snap, err := c2.Get(ctx)
	if err != nil || snap.Revision != rev || !snap.Config.Equal(doc) {
		t.Fatalf("restored slice: %+v %v", snap, err)
	}
	if names, _ := c2.ListSecrets(ctx); !reflect.DeepEqual(names, []string{"rookery-link"}) {
		t.Fatalf("secrets %v", names)
	}
	rec2 := &recorder{reply: []byte{0x41, 1}}
	if _, err := dialInNode(t, f, "websocket", "rookery", "rookery-cred", rec2.facet("rookery")); err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "rookery", true)
	waitFacet(t, alice, "rookery")
}

// ---------------------------------------------------------------------------
// The enroll refusal
// ---------------------------------------------------------------------------

func TestEnrollRefusedInSliceScope(t *testing.T) {
	t.Parallel()
	f := enrollFixture(t)
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)})
	k, _ := keyauth.Generate()
	n := keyClient(t, f, k)
	ctx := tctx(t)
	for _, id := range []string{"host.9", "rookery"} {
		c, err := n.Open(ctx, EnrollFacetName, "request", value.Struct{0: id}, nil)
		if err != nil {
			t.Fatal(err)
		}
		recvUpdate(t, c)
		adm := f.client("websocket", adminToken)
		_, err = adm.Call(ctx, EnrollFacetName, "adopt", value.Struct{0: k.Fingerprint(), 1: id})
		mustCode(t, err, status.FailedPrecondition)
		if snap := f.h.Admin().Get(); len(snap.Config.Nodes) != 0 {
			t.Fatalf("the hub's document holds %v", snap.Config.NodeIDs())
		}
		_ = c.Cancel(status.Cancelled)
	}
	// A hub with a controller that takes adopted nodes hands them over.
	var got []string
	g := newFixture(t, func(o *Options) {
		o.Keys = true
		o.Enroll = &EnrollOptions{Adopt: func(ctx context.Context, nodeID, secret string) error { got = append(got, nodeID); return nil }}
	})
	g.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{}, Slices: sliceDefs("rookery", rookeryScope)})
	n2 := keyClient(t, g, k)
	c, err := n2.Open(ctx, EnrollFacetName, "request", value.Struct{0: "host.9"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	recvUpdate(t, c)
	adm := g.client("websocket", adminToken)
	if _, err := adm.Call(ctx, EnrollFacetName, "adopt", value.Struct{0: k.Fingerprint()}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"host.9"}) {
		t.Fatalf("handed to the controller: %v", got)
	}
}

// ---------------------------------------------------------------------------
// Misc
// ---------------------------------------------------------------------------
