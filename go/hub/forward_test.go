package hub

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/wire"
)

// worker is a dial-in node with methods for the forwarding edge cases.
type worker struct {
	n       *nd.Node
	mu      sync.Mutex
	md      []wire.Metadata
	causes  chan error
	started chan struct{}
}

func newWorker(t *testing.T, f *fixture, binding string, tune func(*nd.Options), extra ...func(*nd.FacetBuilder)) *worker {
	w := &worker{causes: make(chan error, 10), started: make(chan struct{}, 10)}
	b := nd.NewFacet("work", "1.0.0")
	svc := b.Service("Work")
	svc.Method("meta", nd.Unit, nd.Unit, func(ctx context.Context, c *session.ServerCall) (any, error) {
		w.mu.Lock()
		w.md = append(w.md, c.Metadata().Clone())
		w.mu.Unlock()
		return nil, nil
	})
	svc.Method("big", nd.Uint, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, _ := c.Input()
		return strings.Repeat("x", int(in.(uint64))), nil
	})
	svc.Method("take", nd.String, nd.Uint, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, _ := c.Input()
		return uint64(len(in.(string))), nil
	})
	svc.Method("block", nd.Unit, nd.Unit, func(ctx context.Context, c *session.ServerCall) (any, error) {
		w.started <- struct{}{}
		<-ctx.Done()
		w.causes <- context.Cause(ctx)
		return nil, context.Cause(ctx)
	})
	svc.Notification("note", nd.String, func(ctx context.Context, c *session.ServerCall) error {
		w.mu.Lock()
		w.md = append(w.md, c.Metadata().Clone())
		w.mu.Unlock()
		return nil
	})
	for _, e := range extra {
		e(b)
	}
	o := nd.Options{Auth: linkAuth("work-cred"), Logger: testLogger(t)}
	if tune != nil {
		tune(&o)
	}
	n := nd.New(o)
	if _, err := n.Add(tctx(t), b.MustBuild()); err != nil {
		t.Fatal(err)
	}
	if err := n.Dial(tctx(t), f.url(binding), nd.DialOptions{CertHashes: [][]byte{f.certHash}}); err != nil {
		t.Fatal(err)
	}
	f.onCleanup(n.Close)
	w.n = n
	waitNode(t, f.h, "work", true)
	return w
}

func workHub(t *testing.T, tune func(*Options)) *fixture {
	f := newFixture(t, tune)
	f.secret("work-1", "work-cred")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"work": dialInConfig("work-1")},
		Grants: policy(grant("user:alice", "work", "use"))})
	return f
}

func TestForwardedMetadata(t *testing.T) {
	t.Parallel()
	f := workHub(t, nil)
	w := newWorker(t, f, "websocket", nil)
	for _, b := range transports {
		cli := f.client(b, aliceToken)
		waitFacet(t, cli, "work")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		if _, err := cli.Call(ctx, "work", "meta", nil); err != nil {
			t.Fatal(err)
		}
		cancel()
		// Notifications carry the principal but no context (sparrow.hub.forwarding).
		if err := cli.Notify(tctx(t), "work", "note", "n"); err != nil {
			t.Fatal(err)
		}
		testutil.Eventually(t, 5*time.Second, func() bool { w.mu.Lock(); defer w.mu.Unlock(); return len(w.md) == 2 }, "notification not relayed")
		w.mu.Lock()
		call, note := w.md[0], w.md[1]
		w.md = nil
		w.mu.Unlock()
		dl, ok, _ := call.Deadline()
		if !ok || dl > 5000 || dl < 4000 {
			t.Fatalf("%s: deadline %d: lowered by the time spent, never raised", b, dl)
		}
		cr, ok, _ := call.Credit()
		wantCredit := uint64(64 << 10) // the caller's shared-lane default
		if b == "webtransport" {
			wantCredit = 1 << 20 // its leased stream's default
		}
		if !ok || cr > wantCredit {
			t.Fatalf("%s: credit %d > %d", b, cr, wantCredit)
		}
		if p, _, _ := note.Principal(); p != "user:alice" {
			t.Fatalf("notification principal %q", p)
		}
		if _, ok, _ := note.Context(); ok {
			t.Fatal("a notification got a context")
		}
	}
}

func TestMessageTooLarge(t *testing.T) {
	t.Parallel()
	f := workHub(t, nil)
	// The node accepts at most 16 KiB messages.
	newWorker(t, f, "websocket", func(o *nd.Options) { o.Params.Set(wire.ParamMaxMessageSize, 16384) })
	cli := f.client("webtransport", aliceToken, func(o *nd.Options) { o.Params.Set(wire.ParamMaxMessageSize, 16384) })
	waitFacet(t, cli, "work")
	ctx := tctx(t)
	// Caller -> node: the forwarded Request does not fit the node's limit.
	_, err := cli.Call(ctx, "work", "take", strings.Repeat("y", 15000))
	if err != nil {
		t.Fatalf("small enough: %v", err)
	}
	// A 17 KiB request fits the hub (default 1 MiB) but not the node.
	cc, err := cli.Session().Call(ctx, cli.Session().PeerFacet("work").ID, 2, strings.Repeat("y", 17000), nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = cc.Response(ctx)
	mustCode(t, err, status.MessageTooLarge)
	// Node -> caller: a 20 KiB Response does not fit the client's limit.
	_, err = cli.Call(ctx, "work", "big", uint64(20000))
	mustCode(t, err, status.MessageTooLarge)
	if v, err := cli.Call(ctx, "work", "big", uint64(10)); err != nil || v != strings.Repeat("x", 10) {
		t.Fatalf("%v %v", v, err)
	}
}

func TestLinkDrops(t *testing.T) {
	t.Parallel()
	f := workHub(t, nil)
	w := newWorker(t, f, "webtransport", nil)
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "work")
	ctx := tctx(t)
	// The caller goes away: the node's call is cancelled with unavailable.
	c2 := f.client("webtransport", aliceToken)
	waitFacet(t, c2, "work")
	if _, err := c2.Open(ctx, "work", "block", nil, nil); err != nil {
		t.Fatal(err)
	}
	<-w.started
	c2.Session().Close(status.OK, "bye")
	select {
	case cause := <-w.causes:
		mustCode(t, cause, status.Unavailable)
	case <-time.After(10 * time.Second):
		t.Fatal("node call not cancelled")
	}
	// The node goes away: the caller gets unavailable.
	call, err := cli.Open(ctx, "work", "block", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	<-w.started
	w.n.Session().Close(status.OK, "node crash")
	_, err = call.Response(ctx)
	mustCode(t, err, status.Unavailable)
}

func TestNodeSchemaLimit(t *testing.T) {
	t.Parallel()
	f := workHub(t, nil)
	// A node schema far above 64 KiB is fine between a hub and its nodes
	// (sparrow.hub.node_links).
	doc := cbor.AppendText(nil, strings.Repeat("documentation ", 8000))
	w := newWorker(t, f, "websocket", nil, func(b *nd.FacetBuilder) {
		b.Annotation("doc", doc)
	})
	_ = w
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "work")
	// A client publishing such a schema is refused.
	big := nd.NewFacet("client.big", "1.0.0").Annotation("doc", doc)
	big.Service("S").Method("m", nd.Unit, nd.Unit, nil)
	n := nd.New(nd.Options{Auth: bearer(aliceToken)})
	if _, err := n.Add(tctx(t), big.MustBuild()); err != nil {
		t.Fatal(err)
	}
	err := n.Dial(tctx(t), f.wsURL, nd.DialOptions{})
	mustCode(t, err, status.InvalidArgument)
}

func TestContextGraceCancelsNested(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	f := newFixture(t, func(o *Options) { o.Clock = clk })
	f.secret("work-1", "work-cred")
	f.secret("proxy-1", "proxy-cred")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"work": dialInConfig("work-1"), "proxy": dialInConfig("proxy-1")},
		Grants: policy(grant("user:alice", "proxy", "use"), grant("user:alice", "work", "use"), grant("node:proxy", "work", "use"))})
	w := newWorker(t, f, "websocket", nil)
	nested := make(chan error, 1)
	b := nd.NewFacet("proxy", "1.0.0")
	var p *nd.Node
	b.Service("P").Method("fire", nd.Unit, nd.Unit, func(ctx context.Context, c *session.ServerCall) (any, error) {
		md := wire.Metadata{}
		cc, _ := c.CallContext()
		md.SetContext(cc)
		call, err := p.Open(context.Background(), "work", "block", nil, &session.CallOptions{Metadata: md})
		if err != nil {
			return nil, err
		}
		go func() { _, err := call.Response(context.Background()); nested <- err }()
		<-w.started
		return nil, nil // the parent call ends; the nested one is still running
	})
	var err error
	p, err = dialInNode(t, f, "websocket", "proxy", "proxy-cred", b.MustBuild())
	if err != nil {
		t.Fatal(err)
	}
	waitFacet(t, p, "work")
	cli := f.client("webtransport", aliceToken)
	waitFacet(t, cli, "proxy")
	if _, err := cli.Call(tctx(t), "proxy", "fire", nil); err != nil {
		t.Fatal(err)
	}
	// The parent's context enters its grace period once the hub has
	// relayed the parent's end.
	testutil.Eventually(t, 5*time.Second, func() bool {
		f.h.mu.Lock()
		defer f.h.mu.Unlock()
		for _, cc := range f.h.contexts {
			if !cc.open && len(cc.nested) == 1 {
				return true
			}
		}
		return false
	}, "the parent call's context did not end")
	testutil.Never(t, 50*time.Millisecond, func() bool { return len(nested) > 0 }, "nested call ended within the grace period")
	clk.Advance(2100 * time.Millisecond)
	select {
	case err := <-nested:
		mustCode(t, err, status.PermissionDenied)
	case <-time.After(5 * time.Second):
		t.Fatal("nested call not ended after the grace period")
	}
	select {
	case cause := <-w.causes:
		mustCode(t, cause, status.PermissionDenied)
	case <-time.After(5 * time.Second):
		t.Fatal("the node's nested call was not cancelled")
	}
}

// TestForwardedGroups: the hub names the groups of the principal a call
// acts for (sparrow.hub.context), replacing what the caller sent, on calls, notifications
// and calls a node makes with a context; a principal with no groups gets
// no groups key.
func TestForwardedGroups(t *testing.T) {
	t.Parallel()
	f := newFixture(t, nil)
	f.secret("work-1", "work-cred")
	f.secret("proxy-1", "proxy-cred")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"work": dialInConfig("work-1"), "proxy": dialInConfig("proxy-1")},
		Grants: policy(grant("user:alice", "proxy", "use"), grant("*", "work", "use"), grant("node:proxy", "work", "use"))})
	w := newWorker(t, f, "websocket", nil)
	var seen []string
	var p *nd.Node
	b := nd.NewFacet("proxy", "1.0.0")
	b.Service("P").Method("fire", nd.Unit, nd.Unit, func(ctx context.Context, c *session.ServerCall) (any, error) {
		seen = p.Groups(c)
		_, err := p.CallFor(ctx, c, "work", "meta", nil)
		return nil, err
	})
	var err error
	p, err = dialInNode(t, f, "websocket", "proxy", "proxy-cred", b.MustBuild())
	if err != nil {
		t.Fatal(err)
	}
	waitFacet(t, p, "work")
	forged := wire.Metadata{}
	forged.SetPrincipal("user:root")
	forged.SetGroups([]string{"group:admin"})
	take := func() wire.Metadata {
		testutil.Eventually(t, 5*time.Second, func() bool { w.mu.Lock(); defer w.mu.Unlock(); return len(w.md) == 1 }, "call not relayed")
		w.mu.Lock()
		defer w.mu.Unlock()
		md := w.md[0]
		w.md = nil
		return md
	}
	alice := f.client("websocket", aliceToken)
	waitFacet(t, alice, "work")
	call, err := alice.Open(tctx(t), "work", "meta", nil, &session.CallOptions{Metadata: forged})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := call.Response(tctx(t)); err != nil {
		t.Fatal(err)
	}
	md := take()
	if p, _, _ := md.Principal(); p != "user:alice" {
		t.Fatalf("principal %q", p)
	}
	if g, ok, err := md.Groups(); err != nil || !ok || len(g) != 1 || g[0] != "group:eng" {
		t.Fatalf("groups %v %v %v, want [group:eng]", g, ok, err)
	}
	if err := alice.Notify(tctx(t), "work", "note", "n"); err != nil {
		t.Fatal(err)
	}
	if g, _, _ := take().Groups(); len(g) != 1 || g[0] != "group:eng" {
		t.Fatalf("notification groups %v", g)
	}
	// Through a node acting with the context: alice's groups again.
	waitFacet(t, alice, "proxy")
	if _, err := alice.Call(tctx(t), "proxy", "fire", nil); err != nil {
		t.Fatal(err)
	}
	if len(seen) != 1 || seen[0] != "group:eng" {
		t.Fatalf("the proxy saw groups %v", seen)
	}
	if g, _, _ := take().Groups(); len(g) != 1 || g[0] != "group:eng" {
		t.Fatalf("nested groups %v", g)
	}
	// Bob has none: the forged key is dropped, and none is set.
	bob := f.client("websocket", bobToken)
	waitFacet(t, bob, "work")
	call, err = bob.Open(tctx(t), "work", "meta", nil, &session.CallOptions{Metadata: forged})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := call.Response(tctx(t)); err != nil {
		t.Fatal(err)
	}
	if _, ok, _ := take().Groups(); ok {
		t.Fatal("a principal with no groups got a groups key")
	}
}

func TestContextExpiryRaceInTrack(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	h := &Hub{
		clock: clk,
		o:     Options{ContextGrace: DefaultContextGrace},
		calls: map[*activeCall]struct{}{},
	}
	cc := &callContext{open: false, endedAt: clk.Now(), nested: map[*activeCall]struct{}{}}
	a1 := &activeCall{ctx: cc}
	if !h.track(a1) {
		t.Fatal("track failed within grace")
	}
	h.untrack(a1)

	// Once expired (whether via flag or elapsed grace), track rejects the
	// call and leaves no orphaned entry in cc.nested or h.calls.
	clk.Advance(DefaultContextGrace)
	a2 := &activeCall{ctx: cc}
	if h.track(a2) {
		t.Fatal("track accepted call after context grace elapsed")
	}
	if !cc.expired || len(cc.nested) != 0 || len(h.calls) != 0 {
		t.Fatalf("unexpected state after rejected track: expired=%v nested=%d calls=%d", cc.expired, len(cc.nested), len(h.calls))
	}

	// End-to-end waitLink race: a nested call enters waitLink while the
	// context is in its grace period, then grace expires before the node
	// reconnects. When the node reconnects, forwarding fails cleanly
	// instead of tracking and orphaning the nested call.
	clk2 := testutil.NewFakeClock()
	f := newFixture(t, func(o *Options) { o.Clock = clk2 })
	f.secret("work-1", "work-cred")
	f.secret("proxy-1", "proxy-cred")
	f.commit(&admin.Config{
		Nodes:  map[string]*admin.NodeConfig{"work": dialInConfig("work-1"), "proxy": dialInConfig("proxy-1")},
		Grants: policy(grant("user:alice", "proxy", "use"), grant("user:alice", "work", "use"), grant("node:proxy", "work", "use")),
	})
	w1 := newWorker(t, f, "websocket", nil)
	saved := make(chan []byte, 1)
	b := nd.NewFacet("proxy", "1.0.0")
	b.Service("P").Method("save", nd.Unit, nd.Unit, func(ctx context.Context, c *session.ServerCall) (any, error) {
		cc, _ := c.CallContext()
		saved <- cc
		return nil, nil
	})
	p, err := dialInNode(t, f, "websocket", "proxy", "proxy-cred", b.MustBuild())
	if err != nil {
		t.Fatal(err)
	}
	waitFacet(t, p, "work")
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "proxy")
	if _, err := cli.Call(tctx(t), "proxy", "save", nil); err != nil {
		t.Fatal(err)
	}
	ctxKey := <-saved
	testutil.Eventually(t, 5*time.Second, func() bool {
		f.h.mu.Lock()
		defer f.h.mu.Unlock()
		c := f.h.contexts[string(ctxKey)]
		return c != nil && !c.open
	}, "parent context did not enter grace")

	// Take work offline, start the nested call so it blocks in waitLink.
	w1.n.Close()
	waitNode(t, f.h, "work", false)
	nestedErr := make(chan error, 1)
	go func() {
		var md wire.Metadata
		md.SetContext(ctxKey)
		call, err := p.Open(tctx(t), "work", "block", nil, &session.CallOptions{Metadata: md})
		if err != nil {
			nestedErr <- err
			return
		}
		_, err = call.Response(tctx(t))
		nestedErr <- err
	}()
	testutil.Eventually(t, 5*time.Second, func() bool {
		return f.h.nodes["work"].waiting.Load() == 1
	}, "nested call never started waiting for offline work node")

	// Expire grace while the nested call is waiting in waitLink.
	clk2.Advance(DefaultContextGrace + 100*time.Millisecond)
	w2 := newWorker(t, f, "websocket", nil)
	select {
	case err := <-nestedErr:
		mustCode(t, err, status.PermissionDenied)
	case <-time.After(5 * time.Second):
		t.Fatal("nested call did not fail after context expired during waitLink")
	}
	select {
	case <-w2.started:
		t.Fatal("work received nested call after context expired")
	default:
	}
}

func TestContextSweeperSingleTimerAndClose(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	f := newFixture(t, func(o *Options) { o.Clock = clk })
	f.secret("echo-1", "echo-cred")
	f.commit(&admin.Config{
		Nodes:  map[string]*admin.NodeConfig{"echo": dialInConfig("echo-1")},
		Grants: policy(grant("user:alice", "echo", "use")),
	})
	b := nd.NewFacet("echo", "1.0.0")
	b.Service("S").Method("m", nd.String, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		in, _ := c.Input()
		return in, nil
	})
	if _, err := dialInNode(t, f, "websocket", "echo", "echo-cred", b.MustBuild()); err != nil {
		t.Fatal(err)
	}
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "echo")

	// Five completed unary calls create 5 contexts but only 1 sweeper timer.
	for i := 0; i < 5; i++ {
		if _, err := cli.Call(tctx(t), "echo", "m", "hi"); err != nil {
			t.Fatal(err)
		}
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		f.h.mu.Lock()
		defer f.h.mu.Unlock()
		return len(f.h.contexts) == 5 && len(f.h.ctxHeap) == 5 && clk.Pending() == 1
	}, "expected 5 ended contexts and 1 sweeper timer")

	clk.Advance(DefaultContextGrace + 100*time.Millisecond)
	testutil.Eventually(t, 5*time.Second, func() bool {
		return f.h.Stats().Contexts == 0 && clk.Pending() == 0
	}, "sweeper did not drain ended contexts")

	// Hub.Close stops the sweeper timer and clears pending contexts.
	for i := 0; i < 2; i++ {
		if _, err := cli.Call(tctx(t), "echo", "m", "bye"); err != nil {
			t.Fatal(err)
		}
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		f.h.mu.Lock()
		defer f.h.mu.Unlock()
		return len(f.h.contexts) == 2 && len(f.h.ctxHeap) == 2 && clk.Pending() == 1
	}, "expected 2 contexts and 1 sweeper timer before Close")

	f.h.Close(time.Second)
	if st := f.h.Stats(); st.Contexts != 0 || clk.Pending() != 0 {
		t.Fatalf("after Hub.Close: contexts=%d pending=%d", st.Contexts, clk.Pending())
	}
}
