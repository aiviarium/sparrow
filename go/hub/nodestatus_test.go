package hub

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/wire"
)

// statusWatch is a client's watch of a hub's sparrow.nodes: the statuses it
// receives, in order.
type statusWatch struct {
	t  *testing.T
	ch chan []uint64
	cc *session.ClientCall
}

func watchNodes(t *testing.T, cli *nd.Node) *statusWatch {
	t.Helper()
	id := waitFacet(t, cli, nodesiface.FacetName)
	ctx, cancel := context.WithCancel(tctx(t))
	t.Cleanup(cancel)
	cc, err := cli.Session().OpenRaw(ctx, session.RawRequest{FacetID: id, MethodID: nodesiface.MethodWatch, Input: []byte{0xf6}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w := &statusWatch{t: t, ch: make(chan []uint64, 64), cc: cc}
	go func() {
		for {
			m, err := cc.RecvRaw(ctx)
			if err != nil {
				return
			}
			item, ok := m.Message.(*wire.Item)
			if !ok {
				return
			}
			ids, err := nodesiface.DecodeNodeStatus(item.Value)
			if err != nil {
				t.Errorf("status: %v", err)
				return
			}
			w.ch <- ids
		}
	}()
	return w
}

// next waits for the next status and requires it to be want.
func (w *statusWatch) next(want ...uint64) {
	w.t.Helper()
	if want == nil {
		want = []uint64{}
	}
	select {
	case got := <-w.ch:
		if !slices.Equal(got, want) {
			w.t.Fatalf("status %v, want %v", got, want)
		}
	case <-time.After(15 * time.Second):
		w.t.Fatalf("no status, want %v", want)
	}
}

// quiet requires that no status is pending.
func (w *statusWatch) quiet() {
	w.t.Helper()
	testutil.Never(w.t, 100*time.Millisecond, func() bool { return len(w.ch) > 0 }, "an unexpected status")
}

func nodeOf(h *Hub, id string) *node {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.nodes[id]
}

// dropLink ends the session of a node, which is then offline.
func dropLink(h *Hub, id string) {
	n := nodeOf(h, id)
	h.mu.Lock()
	l := n.link
	h.mu.Unlock()
	l.sess.Close(status.GoingAway, "test")
}

// coalesceWait waits until a watch of the hub is waiting out its delay.
func coalesceWait(t *testing.T, clk *testutil.FakeClock) {
	t.Helper()
	testutil.Eventually(t, 10*time.Second, func() bool { return clk.HasTimer(statusCoalesce) }, "no watch is waiting to send a status")
}

// TestNodeStatusLocalNode: a client without administration sees a node go
// offline and come back, as the complete set of offline facet IDs, sent
// after the coalescing delay and never as a schema update.
func TestNodeStatusLocalNode(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	f := newFixture(t, func(o *Options) { o.Clock = clk })
	f.secret("acme-1", "cred-one")
	f.secret("zed-1", "cred-zed")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1"), "zed": dialInConfig("zed-1")},
		Grants: policy(grant("user:alice", "acme", "use"), grant("user:alice", "zed", "use"))})
	acme, err := dialInNode(t, f, "websocket", "acme", "cred-one", acmeFacet("acme", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := dialInNode(t, f, "websocket", "zed", "cred-zed", acmeFacet("zed", "1.0.0", false, false)); err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	waitNode(t, f.h, "zed", true)
	cli := f.client("webtransport", aliceToken)
	acmeID, zedID := waitFacet(t, cli, "acme"), waitFacet(t, cli, "zed")
	w := watchNodes(t, cli)
	w.next() // at once, with nothing offline
	_, updatedBefore := f.h.counters()
	hashBefore, _ := cli.Session().PeerSchema().Schema().Hash()

	// A node that goes away and comes back within the delay is not seen.
	acme.Close()
	waitNode(t, f.h, "acme", false)
	coalesceWait(t, clk)
	if _, err := dialInNode(t, f, "websocket", "acme", "cred-one", acmeFacet("acme", "1.0.0", false, false)); err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	clk.Advance(statusCoalesce)
	w.quiet()

	// One that stays away is, after the delay and not before.
	dropLink(f.h, "acme")
	waitNode(t, f.h, "acme", false)
	coalesceWait(t, clk)
	clk.Advance(statusCoalesce - time.Millisecond)
	w.quiet()
	clk.Advance(time.Millisecond)
	w.next(acmeID)

	// Two changes within one delay are one status: the complete set.
	dropLink(f.h, "zed")
	waitNode(t, f.h, "zed", false)
	coalesceWait(t, clk)
	clk.Advance(statusCoalesce)
	w.next(min(acmeID, zedID), max(acmeID, zedID))

	// Both come back; the sets shrink to nothing.
	for _, id := range []string{"acme", "zed"} {
		if _, err := dialInNode(t, f, "websocket", id, map[string]string{"acme": "cred-one", "zed": "cred-zed"}[id], acmeFacet(id, "1.0.0", false, false)); err != nil {
			t.Fatal(err)
		}
		waitNode(t, f.h, id, true)
	}
	coalesceWait(t, clk)
	clk.Advance(statusCoalesce)
	w.next()
	w.quiet()

	if _, updated := f.h.counters(); updated != updatedBefore {
		t.Fatalf("%d schema updates for status changes", updated-updatedBefore)
	}
	if h, _ := cli.Session().PeerSchema().Schema().Hash(); string(h) != string(hashBefore) {
		t.Fatal("the client's schema changed")
	}
}

// TestNodeStatusOnlyOwnSchema: a session's status lists only facets of its
// own schema.
func TestNodeStatusOnlyOwnSchema(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	f := newFixture(t, func(o *Options) { o.Clock = clk })
	f.secret("acme-1", "cred-one")
	f.secret("zed-1", "cred-zed")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1"), "zed": dialInConfig("zed-1")},
		Grants: policy(grant("user:alice", "acme", "use"), grant("user:bob", "zed", "use"))})
	if _, err := dialInNode(t, f, "websocket", "acme", "cred-one", acmeFacet("acme", "1.0.0", false, false)); err != nil {
		t.Fatal(err)
	}
	zed, err := dialInNode(t, f, "websocket", "zed", "cred-zed", acmeFacet("zed", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "zed", true)
	alice := f.client("webtransport", aliceToken)
	w := watchNodes(t, alice)
	w.next()
	zed.Close()
	waitNode(t, f.h, "zed", false)
	coalesceWait(t, clk)
	clk.Advance(statusCoalesce)
	w.quiet() // alice does not see zed
}

// TestNodeStatusPeer: the facets a hub imports from a peer are offline while
// the peer reports them so, and while the link is down; the status crosses
// one link, each hop with its own delay.
func TestNodeStatusPeer(t *testing.T) {
	t.Parallel()
	bClk, aClk := testutil.NewFakeClock(), testutil.NewFakeClock()
	b := newFixture(t, func(o *Options) { o.Clock = bClk })
	a := newFixture(t, func(o *Options) { o.Clock = aClk })

	b.secret("from-a", "a-to-b")
	b.secret("acme-1", "cred-one")
	b.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{
		"acme":  dialInConfig("acme-1"),
		"hub-a": peerDialIn("from-a"),
	}, Grants: policy(grant("node:hub-a", "acme", "use"))})
	acme, err := dialInNode(t, b, "websocket", "acme", "cred-one", acmeFacet("acme", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, b.h, "acme", true)

	a.secret("to-b", "a-to-b")
	a.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"hub-b": peerDial(b, "to-b")},
		Grants: policy(grant("user:alice", "hub-b/acme", "use"))})
	waitNode(t, a.h, "hub-b", true)
	alice := a.client("webtransport", aliceToken)
	id := waitFacet(t, alice, "hub-b/acme")
	w := watchNodes(t, alice)
	w.next()

	// The peer's node goes away: b's status, then a's.
	acme.Close()
	waitNode(t, b.h, "acme", false)
	coalesceWait(t, bClk)
	bClk.Advance(statusCoalesce)
	coalesceWait(t, aClk)
	aClk.Advance(statusCoalesce)
	w.next(id)

	// And comes back.
	if _, err := dialInNode(t, b, "websocket", "acme", "cred-one", acmeFacet("acme", "1.0.0", false, false)); err != nil {
		t.Fatal(err)
	}
	waitNode(t, b.h, "acme", true)
	coalesceWait(t, bClk)
	bClk.Advance(statusCoalesce)
	coalesceWait(t, aClk)
	aClk.Advance(statusCoalesce)
	w.next()

	// The link goes down: the imported facet is offline whatever the peer
	// last said.
	nodeOf(a.h, "hub-b").stopLink("test")
	waitNode(t, a.h, "hub-b", false)
	coalesceWait(t, aClk)
	aClk.Advance(statusCoalesce)
	w.next(id)
	w.quiet()
}

func TestOfflineFacetRules(t *testing.T) {
	for _, c := range []struct {
		own, ready, imported, reported, want bool
	}{
		{true, false, false, false, false},
		{false, true, false, false, false},
		{false, false, false, false, true},
		{false, false, true, false, true},
		{false, true, true, true, true},
		{false, true, true, false, false},
		{false, true, false, true, false}, // a local facet is never imported
	} {
		if got := OfflineFacet(c.own, c.ready, c.imported, c.reported); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
