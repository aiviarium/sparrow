package hub

import (
	"bytes"
	"context"
	"maps"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/wire"
)

// acmeFacet builds facet name at version with ping, and optionally hello
// (a method added in a compatible version) and an incompatible ping.
func acmeFacet(name, version string, hello, incompatible bool) *nd.Facet {
	b := nd.NewFacet(name, version)
	svc := b.Service("Acme")
	in := nd.Unit
	if incompatible {
		in = nd.String
	}
	svc.Method("ping", in, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) { return "pong " + version, nil })
	if hello {
		svc.Method("hello", nd.String, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
			v, _ := c.Input()
			return "hello " + v.(string), nil
		})
	}
	return b.MustBuild()
}

func acmeHub(t *testing.T) *fixture {
	f := newFixture(t, nil)
	f.secret("acme-1", "cred-one")
	f.commit(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Extensions: policy(grant("user:alice", "acme", "use"), grant("user:alice", "acme.*", "use"))})
	return f
}

func TestSchemaUpdateRelayedWithoutBlocking(t *testing.T) {
	t.Parallel()
	f := acmeHub(t)
	n, err := dialInNode(t, f, "webtransport", "acme", "cred-one", acmeFacet("acme", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	// A client that holds back its acknowledgement of the update that
	// adds acme.extra until the test releases it.
	held, release := make(chan struct{}, 1), make(chan struct{})
	defer close(release)
	slow := f.client("websocket", aliceToken, func(o *nd.Options) {
		o.Session = func(c *session.Config) {
			c.OnPeerSchemaUpdate = func(ctx context.Context, s *session.Session, u *session.PeerSchemaUpdate) error {
				for _, op := range u.Delta {
					if op.Op == schema.OpPut && op.Facet.Name == "acme.extra" {
						select {
						case held <- struct{}{}:
						default:
						}
						select {
						case <-release:
						case <-s.Done():
						}
					}
				}
				return nil
			}
		}
	})
	fast := f.client("webtransport", aliceToken)
	waitFacet(t, slow, "acme")
	waitFacet(t, fast, "acme")
	// n.Add returns right away without waiting for the slow viewer.
	if _, err := n.Add(tctx(t), acmeFacet("acme.extra", "1.0.0", true, false)); err != nil {
		t.Fatal(err)
	}
	<-held
	waitFacet(t, fast, "acme.extra")
	if v, err := fast.Call(tctx(t), "acme.extra", "hello", "you"); err != nil || v != "hello you" {
		t.Fatalf("%v %v", v, err)
	}
	// Removing a facet relays a removal without blocking on slow viewers.
	if err := n.Remove(tctx(t), "acme.extra"); err != nil {
		t.Fatal(err)
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		return fast.Session().PeerFacet("acme.extra") == nil
	}, "removed facet still listed on fast client")
}

func TestSupersede(t *testing.T) {
	t.Parallel()
	f := acmeHub(t)
	n1, err := dialInNode(t, f, "webtransport", "acme", "cred-one", acmeFacet("acme", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	cli := f.client("websocket", aliceToken)
	id := waitFacet(t, cli, "acme")
	if v, err := cli.Call(tctx(t), "acme", "ping", nil); err != nil || v != "pong 1.0.0" {
		t.Fatalf("%v %v", v, err)
	}
	s1 := n1.Session()
	// A new session of the same node with a compatible change (an added
	// method) supersedes the old one: the change is relayed first, then
	// the old session gets GoAway(going_away).
	n2, err := dialInNode(t, f, "websocket", "acme", "cred-one", acmeFacet("acme", "1.1.0", true, false))
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-s1.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("old session not ended")
	}
	if g := s1.GoAwayReceived(); g == nil || status.Code(g.Status) != status.GoingAway {
		t.Fatalf("old session got %v", g)
	}
	if got := waitFacet(t, cli, "acme"); got != id {
		t.Fatalf("facet ID changed %d -> %d within a major version", id, got)
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		f := cli.Session().PeerFacet("acme")
		return f != nil && f.Version == "1.1.0"
	}, "client has not seen 1.1.0")
	if v, err := cli.Call(tctx(t), "acme", "hello", "x"); err != nil || v != "hello x" {
		t.Fatalf("%v %v", v, err)
	}
	if v, err := cli.Call(tctx(t), "acme", "ping", nil); err != nil || v != "pong 1.1.0" {
		t.Fatalf("calls still go to the old session: %v %v", v, err)
	}
	// An incompatible version within the same major is quarantined rather
	// than refusing the node, while keeping the last admitted version in
	// the facet table.
	nBad, err := dialInNode(t, f, "websocket", "acme", "cred-one",
		acmeFacet("acme", "1.2.0", true, true), acmeFacet("acme.side", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	if q := nBad.Quarantined(); len(q) != 1 || q["acme"] == "" {
		t.Fatalf("expected acme quarantined, got %v", q)
	}
	waitFacet(t, cli, "acme.side")
	testutil.Eventually(t, 5*time.Second, func() bool {
		return cli.Session().PeerFacet("acme") == nil
	}, "quarantined facet still listed")
	// acme.side may still be the superseded session's until its removal
	// reaches the client; the call succeeds once the new node serves it.
	testutil.Eventually(t, 5*time.Second, func() bool {
		v, err := cli.Call(tctx(t), "acme.side", "ping", nil)
		return err == nil && v == "pong 1.0.0"
	}, "acme.side not served by the new node")
	// A new major version is a new facet with a new ID and is admitted.
	n3, err := dialInNode(t, f, "websocket", "acme", "cred-one", acmeFacet("acme", "2.0.0", false, true))
	if err != nil {
		t.Fatal(err)
	}
	if q := n3.Quarantined(); len(q) != 0 {
		t.Fatalf("unexpected quarantine %v", q)
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		f := cli.Session().PeerFacet("acme")
		return f != nil && f.Version == "2.0.0" && f.ID != id
	}, "no new facet for the new major version")
	_ = n2
	_ = nBad
	// Mid-session: removing the facet and adding an incompatible one under
	// the same name and major quarantines only that facet, keeps the
	// session open, and keeps 2.0.0 in the facet table so a later
	// compatible 2.2.0 heals.
	if err := n3.Remove(tctx(t), "acme"); err != nil {
		t.Fatal(err)
	}
	s3 := n3.Session()
	if _, err := n3.Add(tctx(t), acmeFacet("acme", "2.1.0", false, false)); err != nil {
		t.Fatalf("incompatible update closed session: %v", err)
	}
	select {
	case <-s3.Done():
		t.Fatalf("session closed on incompatible facet: %v", s3.Err())
	default:
	}
	if q := n3.Quarantined(); len(q) != 1 || q["acme"] == "" {
		t.Fatalf("expected acme quarantined after live update, got %v", q)
	}
	if err := n3.Remove(tctx(t), "acme"); err != nil {
		t.Fatal(err)
	}
	if _, err := n3.Add(tctx(t), acmeFacet("acme", "2.2.0", false, true)); err != nil {
		t.Fatal(err)
	}
	if q := n3.Quarantined(); len(q) != 0 {
		t.Fatalf("expected acme to heal on compatible 2.2.0, got %v", q)
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		f := cli.Session().PeerFacet("acme")
		return f != nil && f.Version == "2.2.0"
	}, "healed 2.2.0 not relayed")
}

// TestUnknownInterfaceQuarantined: a claim to an interface the hub holds
// no document for quarantines only that facet; once the document is
// configured (ref.interfaces), the claim is verified and accepted.
func TestUnknownInterfaceQuarantined(t *testing.T) {
	t.Parallel()
	r := renderer()
	h := unitHub(t, &admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": {Link: admin.DialIn("x")}}})
	if err := h.publish(t, "acme", schemaOf(implFacet(16, "acme.png", r))); err != nil {
		t.Fatalf("unknown interface refused node: %v", err)
	}
	if q := h.Admin().NodeStates()["acme"].Quarantined; len(q) != 1 || q[0].Facet != "acme.png" {
		t.Fatalf("quarantined %+v", q)
	}
	rb, _ := r.Encode()
	ifaces := cbor.AppendBytes(cbor.AppendArrayHead(nil, 1), rb)
	h.Apply(&admin.Config{Nodes: map[string]*admin.NodeConfig{"acme": {Link: admin.DialIn("x")}},
		Extensions: map[string][]byte{InterfacesExtension: ifaces}}, 2)
	if err := h.publish(t, "acme", schemaOf(implFacet(16, "acme.png", r))); err != nil {
		t.Fatal(err)
	}
	if q := h.Admin().NodeStates()["acme"].Quarantined; len(q) != 0 {
		t.Fatalf("expected quarantine cleared, got %+v", q)
	}
}

// TestSlowViewerDoesNotBlockOrClose verifies that slow downstream viewers:
//   - never block node updates, peer updates, or superseding sessions;
//   - are never closed for taking arbitrarily long to send SchemaAck;
//   - keep calling unchanged facets normally while an update is unacked;
//   - wait for SchemaAck on changed facets under the call's deadline (failing
//     with DeadlineExceeded on timeout, or succeeding once acked).
func TestSlowViewerDoesNotBlockOrClose(t *testing.T) {
	t.Parallel()
	sclk := testutil.NewFakeClock()
	f := newFixture(t, func(o *Options) {
		o.Session = func(c *session.Config) {
			c.Clock = sclk
			c.Params.Set(wire.ParamIdleTimeoutMs, 3600000)
		}
	})
	f.secret("acme-1", "cred-one")
	f.secret("peer-1", "peer-cred")
	f.commit(&admin.Config{
		Nodes:      map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1"), "hub-b": peerDialIn("peer-1")},
		Extensions: policy(grant("user:alice", "*", "use")),
	})
	n, err := dialInNode(t, f, "websocket", "acme", "cred-one",
		acmeFacet("acme", "1.0.0", false, false),
		acmeFacet("acme.steady", "1.0.0", false, false),
	)
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	peer, err := dialInNode(t, f, "websocket", "hub-b", "peer-cred", acmeFacet("remote", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}

	var mu sync.Mutex
	hold := map[string]chan struct{}{}
	held := map[string]chan struct{}{}
	stall := func(key string) chan struct{} {
		mu.Lock()
		ch := make(chan struct{})
		sig := make(chan struct{}, 1)
		hold[key] = ch
		held[key] = sig
		mu.Unlock()
		return sig
	}
	release := func(key string) {
		mu.Lock()
		ch := hold[key]
		delete(hold, key)
		mu.Unlock()
		if ch != nil {
			close(ch)
		}
	}
	t.Cleanup(func() {
		mu.Lock()
		for k, ch := range hold {
			close(ch)
			delete(hold, k)
		}
		mu.Unlock()
	})

	slow := f.client("websocket", aliceToken, func(o *nd.Options) {
		o.Session = func(c *session.Config) {
			c.OnPeerSchemaUpdate = func(ctx context.Context, s *session.Session, u *session.PeerSchemaUpdate) error {
				for _, op := range u.Delta {
					if op.Op != schema.OpPut {
						continue
					}
					key := op.Facet.Name + "@" + op.Facet.Version
					mu.Lock()
					ch := hold[key]
					sig := held[key]
					mu.Unlock()
					if ch != nil {
						select {
						case sig <- struct{}{}:
						default:
						}
						select {
						case <-ch:
						case <-s.Done():
						}
					}
				}
				return nil
			}
		}
	})
	fast := f.client("websocket", aliceToken)
	acmeID := waitFacet(t, slow, "acme")
	waitFacet(t, slow, "acme.steady")
	waitFacet(t, slow, "hub-b/remote")
	waitFacet(t, fast, "acme")

	// 1. Node update does not wait for slow viewer and never closes it.
	sigExtra := stall("acme.extra@1.0.0")
	if _, err := n.Add(tctx(t), acmeFacet("acme.extra", "1.0.0", true, false)); err != nil {
		t.Fatal(err)
	}
	<-sigExtra
	waitFacet(t, fast, "acme.extra")
	sclk.Advance(30 * time.Second)
	testutil.Never(t, 30*time.Millisecond, func() bool {
		return slow.Session().Stats().Closed || slow.Session().GoAwayReceived() != nil
	}, "slow viewer was closed on unacked node update")
	release("acme.extra@1.0.0")

	// 2. Peer hub update does not wait for slow viewer and never closes it.
	sigPeer := stall("hub-b/remote2@1.0.0")
	if _, err := peer.Add(tctx(t), acmeFacet("remote2", "1.0.0", true, false)); err != nil {
		t.Fatal(err)
	}
	<-sigPeer
	waitFacet(t, fast, "hub-b/remote2")
	sclk.Advance(30 * time.Second)
	testutil.Never(t, 30*time.Millisecond, func() bool {
		return slow.Session().Stats().Closed || slow.Session().GoAwayReceived() != nil
	}, "slow viewer was closed on unacked peer update")
	release("hub-b/remote2@1.0.0")

	// 3. Superseding node session switches immediately while slow viewer stalls;
	// unchanged facets keep working, while calls to changed facet acme wait
	// under their deadline (failing with DeadlineExceeded on timeout, or
	// succeeding once SchemaAck arrives).
	sigSuper := stall("acme@1.1.0")
	f.h.mu.Lock()
	old := f.h.nodes["acme"].link
	f.h.mu.Unlock()
	if _, err := dialInNode(t, f, "websocket", "acme", "cred-one",
		acmeFacet("acme", "1.1.0", true, false),
		acmeFacet("acme.steady", "1.0.0", false, false),
	); err != nil {
		t.Fatal(err)
	}
	<-sigSuper
	testutil.Eventually(t, 5*time.Second, func() bool {
		f.h.mu.Lock()
		defer f.h.mu.Unlock()
		cur := f.h.nodes["acme"].link
		return cur != nil && cur != old
	}, "hub did not switch to superseding session without waiting for slow viewer")
	// Fast client already calls the new version.
	if v, err := fast.Call(context.Background(), "acme", "ping", nil); err != nil || v != "pong 1.1.0" {
		t.Fatalf("fast call to updated facet: %v %v", v, err)
	}
	// Slow viewer still calls unchanged facets (both another node's and
	// the unchanged facet on acme) with zero blocking.
	if v, err := slow.Call(context.Background(), "hub-b/remote", "ping", nil); err != nil || v != "pong 1.0.0" {
		t.Fatalf("unchanged peer facet failed: %v %v", v, err)
	}
	if v, err := slow.Call(context.Background(), "acme.steady", "ping", nil); err != nil || v != "pong 1.0.0" {
		t.Fatalf("unchanged facet on same node failed: %v %v", v, err)
	}

	// Slow viewer calls changed facet acme (at known ID acmeID) with a
	// 200 ms deadline while SchemaAck is still held back.
	callWithDeadline := func(d time.Duration) chan error {
		done := make(chan error, 1)
		go func() {
			var md wire.Metadata
			md.SetDeadline(uint64(d.Milliseconds()))
			cc, err := slow.Session().Call(tctx(t), acmeID, 0, nil, &session.CallOptions{Metadata: md})
			if err != nil {
				done <- err
				return
			}
			_, err = cc.Response(tctx(t))
			done <- err
		}()
		return done
	}
	call1 := callWithDeadline(200 * time.Millisecond)
	testutil.Eventually(t, 5*time.Second, func() bool { return sclk.HasTimer(200 * time.Millisecond) }, "no call deadline timer")
	sclk.Advance(199 * time.Millisecond)
	testutil.Never(t, 20*time.Millisecond, func() bool { return len(call1) > 0 }, "call to changed facet failed before deadline")
	sclk.Advance(1 * time.Millisecond)
	select {
	case err := <-call1:
		mustCode(t, err, status.DeadlineExceeded)
	case <-time.After(5 * time.Second):
		t.Fatal("call to changed facet did not fail at deadline")
	}
	// Even after 30 s, slow viewer is still open and unchanged facets work.
	sclk.Advance(30 * time.Second)
	if slow.Session().Stats().Closed || slow.Session().GoAwayReceived() != nil {
		t.Fatalf("slow viewer closed: err=%v goaway=%+v", slow.Session().Err(), slow.Session().GoAwayReceived())
	}
	if v, err := slow.Call(context.Background(), "acme.steady", "ping", nil); err != nil || v != "pong 1.0.0" {
		t.Fatalf("unchanged facet failed after timeout on changed facet: %v %v", v, err)
	}

	// Another call to changed facet acme waits and succeeds as soon as
	// SchemaAck arrives (testing both wait until ack and cancellation).
	cctx, cancelC := context.WithCancel(context.Background())
	cancelledCall := make(chan error, 1)
	go func() {
		_, err := slow.Call(cctx, "acme", "ping", nil)
		cancelledCall <- err
	}()
	testutil.Never(t, 20*time.Millisecond, func() bool { return len(cancelledCall) > 0 }, "call resolved before SchemaAck")
	cancelC()
	select {
	case err := <-cancelledCall:
		mustCode(t, err, status.Cancelled)
	case <-time.After(5 * time.Second):
		t.Fatal("cancelled call to changed facet did not return")
	}

	call2 := make(chan error, 1)
	go func() {
		cc, err := slow.Session().Call(context.Background(), acmeID, 0, nil, nil)
		if err != nil {
			call2 <- err
			return
		}
		_, err = cc.Response(context.Background())
		call2 <- err
	}()
	testutil.Never(t, 20*time.Millisecond, func() bool { return len(call2) > 0 }, "call resolved before SchemaAck")
	release("acme@1.1.0")
	select {
	case err := <-call2:
		if err != nil {
			t.Fatalf("call to changed facet after ack failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("call to changed facet did not complete after SchemaAck")
	}
	if v, err := slow.Call(context.Background(), "acme", "ping", nil); err != nil || v != "pong 1.1.0" {
		t.Fatalf("subsequent call to acme failed: %v %v", v, err)
	}
}

// TestViewerHandshakeInterleavedWithNodeUpdate verifies that if a node updates
// a facet while a viewer is in its handshake (after Welcome was composed, before
// the session starts serving calls), the viewer's corrective update and pending
// facet state are installed before any call is served: unchanged facets keep
// working, while calls on the changed facet wait for SchemaAck under their
// deadline instead of forwarding and receiving undecodable replies.
func TestViewerHandshakeInterleavedWithNodeUpdate(t *testing.T) {
	t.Parallel()
	sclk := testutil.NewFakeClock()
	f := newFixture(t, func(o *Options) {
		o.Session = func(c *session.Config) {
			c.Clock = sclk
			c.Params.Set(wire.ParamIdleTimeoutMs, 3600000)
		}
	})
	f.secret("acme-1", "cred-one")
	f.commit(&admin.Config{
		Nodes:      map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Extensions: policy(grant("user:alice", "*", "use")),
	})
	n, err := dialInNode(t, f, "websocket", "acme", "cred-one",
		acmeFacet("acme", "1.0.0", false, false),
		acmeFacet("acme.steady", "1.0.0", false, false),
	)
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)

	gotWelcome := make(chan uint64, 1)
	resumeReady := make(chan struct{})
	releaseAck := make(chan struct{})
	var ackOnce sync.Once
	release := func() { ackOnce.Do(func() { close(releaseAck) }) }
	var acked sync.Mutex
	var viewerAcked, called110AfterAck bool
	defer release()

	cliCh := make(chan *nd.Node, 1)
	go func() {
		cliCh <- f.client("websocket", aliceToken, func(o *nd.Options) {
			o.Session = func(c *session.Config) {
				c.OnServerSchema = func(hash []byte, sc *schema.Schema, params wire.Params) {
					var id uint64
					for i := range sc.Facets {
						if sc.Facets[i].Name == "acme" {
							id = sc.Facets[i].ID
						}
					}
					gotWelcome <- id
					<-resumeReady
				}
				c.OnPeerSchemaUpdate = func(ctx context.Context, s *session.Session, u *session.PeerSchemaUpdate) error {
					for _, op := range u.Delta {
						if op.Op == schema.OpPut && op.Facet.Name == "acme" && op.Facet.Version == "1.1.0" {
							select {
							case <-releaseAck:
							case <-s.Done():
							}
							acked.Lock()
							viewerAcked = true
							acked.Unlock()
						}
					}
					return nil
				}
			}
		})
	}()

	acmeID := <-gotWelcome
	if acmeID == 0 {
		t.Fatal("acme facet missing from Welcome")
	}

	// Update acme while cli is between Welcome and Ready: returns right
	// away without waiting on the handshaking viewer.
	b := nd.NewFacet("acme", "1.1.0")
	svc := b.Service("Acme")
	svc.Method("ping", nd.Unit, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		acked.Lock()
		ok := viewerAcked
		if ok {
			called110AfterAck = true
		}
		acked.Unlock()
		if !ok {
			t.Error("node 1.1.0 handler ran before viewer acknowledged SchemaUpdate")
		}
		return "pong 1.1.0", nil
	})
	svc.Method("hello", nd.String, nd.String, func(ctx context.Context, c *session.ServerCall) (any, error) {
		v, _ := c.Input()
		return "hello " + v.(string), nil
	})
	if _, err := n.Add(tctx(t), b.MustBuild()); err != nil {
		t.Fatal(err)
	}

	// Let cli send Ready and run its first calls while SchemaAck is still held.
	close(resumeReady)
	cli := <-cliCh

	if v, err := cli.Call(context.Background(), "acme.steady", "ping", nil); err != nil || v != "pong 1.0.0" {
		t.Fatalf("unchanged facet during unacked update failed: %v %v", v, err)
	}

	// First call on changed facet acme with a 200 ms deadline waits for
	// SchemaAck and fails at the deadline without reaching 1.1.0 handler.
	timedCall := make(chan error, 1)
	go func() {
		var md wire.Metadata
		md.SetDeadline(200)
		cc, err := cli.Session().Call(tctx(t), acmeID, 0, nil, &session.CallOptions{Metadata: md})
		if err != nil {
			timedCall <- err
			return
		}
		_, err = cc.Response(tctx(t))
		timedCall <- err
	}()
	testutil.Eventually(t, 5*time.Second, func() bool { return sclk.HasTimer(200 * time.Millisecond) }, "no call deadline timer")
	sclk.Advance(200 * time.Millisecond)
	select {
	case err := <-timedCall:
		mustCode(t, err, status.DeadlineExceeded)
	case <-time.After(5 * time.Second):
		t.Fatal("call to changed facet did not fail at deadline")
	}

	// A call waiting on changed facet acme succeeds only after SchemaAck.
	waitCall := make(chan error, 1)
	go func() {
		cc, err := cli.Session().Call(context.Background(), acmeID, 0, nil, nil)
		if err != nil {
			waitCall <- err
			return
		}
		_, err = cc.Response(context.Background())
		waitCall <- err
	}()
	testutil.Never(t, 20*time.Millisecond, func() bool { return len(waitCall) > 0 }, "call resolved before SchemaAck")

	sclk.Advance(30 * time.Second)
	if cli.Session().Stats().Closed || cli.Session().GoAwayReceived() != nil {
		t.Fatalf("handshaking viewer closed on slow ack: err=%v goaway=%+v", cli.Session().Err(), cli.Session().GoAwayReceived())
	}

	release()
	select {
	case err := <-waitCall:
		if err != nil {
			t.Fatalf("waiting call after ack failed: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("waiting call did not complete after SchemaAck")
	}
	acked.Lock()
	ran := called110AfterAck
	acked.Unlock()
	if !ran {
		t.Fatal("1.1.0 handler did not run after SchemaAck")
	}
	if v, err := cli.Call(context.Background(), "acme", "hello", "ok"); err != nil || v != "hello ok" {
		t.Fatalf("new 1.1.0 method after ack failed: %v %v", v, err)
	}
}

func renderFacet(name string, iface *schema.Interface, broken bool) *nd.Facet {
	b := nd.NewFacet(name, "1.0.0")
	in := nd.String
	if broken {
		in = nd.Uint
	}
	b.Service("Renderer").Method("render", in, nd.Bytes, func(ctx context.Context, c *session.ServerCall) (any, error) {
		s, _ := c.Input()
		return []byte("rendered:" + s.(string)), nil
	})
	f := b.MustBuild()
	f.Def.Implements, _ = iface.Hash()
	return f
}

// TestQuarantineDialInAndHeal: a dial-in node with one valid facet and one
// claiming an unknown interface is admitted with the valid facet, learns of
// the quarantine in Welcome, reports it via sparrow.hub.admin watch/NodeEvent,
// and heals without a reconnect once the hub gains the interface document.
func TestQuarantineDialInAndHeal(t *testing.T) {
	t.Parallel()
	r := renderer()
	f := newFixture(t, nil)
	f.secret("acme-1", "cred-one")
	f.commit(&admin.Config{
		Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Extensions: policy(
			grant("user:alice", "acme", "use"),
			grant("user:alice", "acme.*", "use"),
		),
	})

	var cbMu sync.Mutex
	var reports []map[string]string
	n := nd.New(nd.Options{
		ID:   "acme",
		Auth: linkAuth("cred-one"),
		OnQuarantine: func(q map[string]string) {
			cbMu.Lock()
			reports = append(reports, maps.Clone(q))
			cbMu.Unlock()
		},
		Logger: testLogger(t),
	})
	if _, err := n.Add(tctx(t), acmeFacet("acme", "1.0.0", false, false)); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Add(tctx(t), renderFacet("acme.png", r, false)); err != nil {
		t.Fatal(err)
	}
	if err := n.Dial(tctx(t), f.wsURL, nd.DialOptions{}); err != nil {
		t.Fatal(err)
	}
	f.onCleanup(n.Close)
	waitNode(t, f.h, "acme", true)

	// Welcome already carried sparrow.quarantined.
	if q := n.Quarantined(); len(q) != 1 || q["acme.png"] == "" {
		t.Fatalf("expected acme.png quarantined in Welcome, got %v", q)
	}
	cbMu.Lock()
	if len(reports) != 1 || reports[0]["acme.png"] == "" {
		t.Fatalf("OnQuarantine reports = %+v", reports)
	}
	cbMu.Unlock()

	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "acme")
	if cli.Session().PeerFacet("acme.png") != nil {
		t.Fatal("quarantined facet visible to client")
	}
	if v, err := cli.Call(tctx(t), "acme", "ping", nil); err != nil || v != "pong 1.0.0" {
		t.Fatalf("%v %v", v, err)
	}

	// Admin watch carries quarantined facets on the connected NodeEvent.
	adm, _ := f.adminClient("websocket")
	aw, err := adm.Watch(tctx(t))
	if err != nil {
		t.Fatal(err)
	}
	defer aw.Close()
	if ev := nextEv(t, aw); ev.Snapshot == nil {
		t.Fatalf("expected Snapshot first, got %+v", ev)
	}
	ev := nextEv(t, aw)
	if ev.Node == nil || ev.Node.Node != "acme" || ev.Node.State != admin.Connected || len(ev.Node.Quarantined) != 1 || ev.Node.Quarantined[0].Facet != "acme.png" {
		t.Fatalf("admin watch initial node event: %+v", ev)
	}

	// Add the interface document without reconnecting acme: acme.png heals.
	rb, _ := r.Encode()
	ifaces := cbor.AppendBytes(cbor.AppendArrayHead(nil, 1), rb)
	f.commit(&admin.Config{
		Nodes: map[string]*admin.NodeConfig{"acme": dialInConfig("acme-1")},
		Extensions: map[string][]byte{
			InterfacesExtension: ifaces,
			PolicyExtension: EncodeGrants([]Grant{
				grant("user:alice", "acme", "use"),
				grant("user:alice", "acme.*", "use"),
			}),
		},
	})

	waitFacet(t, cli, "acme.png")
	if v, err := cli.Call(tctx(t), "acme.png", "render", "hi"); err != nil || !bytes.Equal(v.([]byte), []byte("rendered:hi")) {
		t.Fatalf("%v %v", v, err)
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		return len(n.Quarantined()) == 0
	}, "node sparrow.quarantined not cleared after healing")
	testutil.Eventually(t, 5*time.Second, func() bool {
		cbMu.Lock()
		defer cbMu.Unlock()
		return len(reports) == 2 && len(reports[1]) == 0
	}, "OnQuarantine not called when healed")

	for {
		ev = nextEv(t, aw)
		if ev.Node != nil && ev.Node.Node == "acme" && ev.Node.Revision == 2 {
			if ev.Node.State != admin.Connected || len(ev.Node.Quarantined) != 0 {
				t.Fatalf("expected healed NodeEvent at rev 2, got %+v", ev.Node)
			}
			break
		}
	}
	if st := f.h.Admin().NodeStates()["acme"]; len(st.Quarantined) != 0 {
		t.Fatalf("NodeStates after heal: %+v", st)
	}
}

// TestQuarantineDialedAndLiveUpdate covers dialed-link attach quarantine,
// live SchemaUpdate quarantine (reported before SchemaAck), live healing,
// removal, and structural violations still closing the session.
func TestQuarantineDialedAndLiveUpdate(t *testing.T) {
	t.Parallel()
	r := renderer()
	rb, _ := r.Encode()
	ifaces := cbor.AppendBytes(cbor.AppendArrayHead(nil, 1), rb)
	other := &schema.Interface{
		Name: "acme.other", Version: "1.0.0", Types: []schema.TypeDef{}, Sigils: []schema.Sigil{},
		Services: []schema.Service{{ID: 0, Name: "Other", Annotations: schema.Annotations{}, Methods: []schema.Method{
			{ID: 0, Name: "ping", Input: schema.Named(schema.TypeUnit), Output: schema.Named(schema.TypeString), Errors: []uint64{}, Annotations: schema.Annotations{}},
		}}},
	}

	var cbMu sync.Mutex
	var reports []map[string]string
	n := nd.New(nd.Options{
		ID: "remote",
		OnQuarantine: func(q map[string]string) {
			cbMu.Lock()
			reports = append(reports, maps.Clone(q))
			cbMu.Unlock()
		},
		Logger: testLogger(t),
	})
	if _, err := n.Add(tctx(t), acmeFacet("remote", "1.0.0", false, false)); err != nil {
		t.Fatal(err)
	}
	if _, err := n.Add(tctx(t), renderFacet("remote.broken", r, true)); err != nil {
		t.Fatal(err)
	}
	ln := serveNode(t, "websocket", n, "hub-secret")

	f := newFixture(t, nil)
	f.secret("to-remote", "hub-secret")
	f.commit(&admin.Config{
		Nodes: map[string]*admin.NodeConfig{"remote": dialConfig(ln.url, ln.pin, "to-remote")},
		Extensions: map[string][]byte{
			InterfacesExtension: ifaces,
			PolicyExtension: EncodeGrants([]Grant{
				grant("user:alice", "remote", "use"),
				grant("user:alice", "remote.*", "use"),
			}),
		},
	})
	waitNode(t, f.h, "remote", true)
	nodeSession(t, n)

	// Dialed node receives sparrow.quarantined via SchemaUpdate on attach.
	testutil.Eventually(t, 5*time.Second, func() bool {
		q := n.Quarantined()
		return len(q) == 1 && q["remote.broken"] != ""
	}, "expected remote.broken quarantined on attach, got %v", n.Quarantined())
	cli := f.client("websocket", aliceToken)
	waitFacet(t, cli, "remote")
	if cli.Session().PeerFacet("remote.broken") != nil {
		t.Fatal("broken facet listed")
	}

	// Admin watch carries remote.broken and streams updates as quarantine changes.
	adm, _ := f.adminClient("websocket")
	aw, err := adm.Watch(tctx(t))
	if err != nil {
		t.Fatal(err)
	}
	defer aw.Close()
	if ev := nextEv(t, aw); ev.Snapshot == nil {
		t.Fatalf("expected Snapshot first, got %+v", ev)
	}
	if ev := nextEv(t, aw); ev.Node == nil || ev.Node.Node != "remote" || ev.Node.State != admin.Connected || len(ev.Node.Quarantined) != 1 || ev.Node.Quarantined[0].Facet != "remote.broken" {
		t.Fatalf("expected initial remote NodeEvent with remote.broken, got %+v", ev)
	}

	// Live SchemaUpdate adding an unknown-interface facet: quarantined,
	// reported to the node before SchemaAck (so visible immediately when Add returns).
	if _, err := n.Add(tctx(t), renderFacet("remote.unknown", other, false)); err != nil {
		t.Fatal(err)
	}
	if q := n.Quarantined(); len(q) != 2 || q["remote.broken"] == "" || q["remote.unknown"] == "" {
		t.Fatalf("expected both facets quarantined immediately after Add, got %v", q)
	}
	if ev := nextEv(t, aw); ev.Node == nil || ev.Node.Node != "remote" || len(ev.Node.Quarantined) != 2 {
		t.Fatalf("expected watch NodeEvent with 2 quarantined facets, got %+v", ev)
	}

	// Replacing remote.broken (via Remove+Add so the node uses a fresh local
	// facet ID for the incompatible wire shape) with a conforming
	// implementation heals it.
	if err := n.Remove(tctx(t), "remote.broken"); err != nil {
		t.Fatal(err)
	}
	if ev := nextEv(t, aw); ev.Node == nil || ev.Node.Node != "remote" || len(ev.Node.Quarantined) != 1 || ev.Node.Quarantined[0].Facet != "remote.unknown" {
		t.Fatalf("expected watch NodeEvent with 1 quarantined facet after Remove, got %+v", ev)
	}
	if _, err := n.Add(tctx(t), renderFacet("remote.broken", r, false)); err != nil {
		t.Fatal(err)
	}
	if q := n.Quarantined(); len(q) != 1 || q["remote.unknown"] == "" {
		t.Fatalf("expected only remote.unknown quarantined, got %v", q)
	}
	waitFacet(t, cli, "remote.broken")
	if v, err := cli.Call(tctx(t), "remote.broken", "render", "ok"); err != nil || !bytes.Equal(v.([]byte), []byte("rendered:ok")) {
		t.Fatalf("%v %v", v, err)
	}

	// Removing remote.unknown clears quarantine completely.
	if err := n.Remove(tctx(t), "remote.unknown"); err != nil {
		t.Fatal(err)
	}
	if q := n.Quarantined(); len(q) != 0 {
		t.Fatalf("expected quarantine empty after Remove, got %v", q)
	}
	if ev := nextEv(t, aw); ev.Node == nil || ev.Node.Node != "remote" || ev.Node.State != admin.Connected || len(ev.Node.Quarantined) != 0 {
		t.Fatalf("expected watch NodeEvent with 0 quarantined facets after Remove, got %+v", ev)
	}
	// OnQuarantine runs from the session's async ackQ worker, so the fourth
	// callback (clearing quarantine) can land just after n.Remove sees the
	// hub's SchemaAck.
	testutil.Eventually(t, 5*time.Second, func() bool {
		cbMu.Lock()
		defer cbMu.Unlock()
		return len(reports) == 4 && len(reports[3]) == 0
	}, "expected OnQuarantine callbacks for attach + 3 updates")

	// Structural violation in live SchemaUpdate still closes the session.
	f.secret("bad-1", "bad-cred")
	f.commit(&admin.Config{
		Nodes: map[string]*admin.NodeConfig{
			"remote": dialConfig(ln.url, ln.pin, "to-remote"),
			"bad":    dialInConfig("bad-1"),
		},
	})
	bn, err := dialInNode(t, f, "websocket", "bad", "bad-cred", acmeFacet("bad", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "bad", true)
	bs := bn.Session()
	if _, err := bn.Add(tctx(t), acmeFacet("foreign", "1.0.0", false, false)); err == nil {
		t.Fatal("structural violation accepted")
	}
	<-bs.Done()
	if code := session.Code(bs.Err()); code != status.InvalidArgument {
		t.Fatalf("expected InvalidArgument on structural error, got %v", bs.Err())
	}
}

// TestQuarantineIncompatibleReturn verifies that a node reconnecting with
// an incompatible version of an old facet keeps its valid facets online
// while quarantining only the incompatible one and preserving the prior
// table entry so a later compatible version heals with the same facet ID.
func TestQuarantineIncompatibleReturn(t *testing.T) {
	t.Parallel()
	f := acmeHub(t)
	n1, err := dialInNode(t, f, "websocket", "acme", "cred-one",
		acmeFacet("acme", "1.0.0", false, false), acmeFacet("acme.ok", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	cli := f.client("websocket", aliceToken)
	origID := waitFacet(t, cli, "acme")
	waitFacet(t, cli, "acme.ok")
	n1.Close()
	waitNode(t, f.h, "acme", false)

	// Reconnect with incompatible acme 1.1.0 + valid acme.ok 1.0.0.
	n2, err := dialInNode(t, f, "websocket", "acme", "cred-one",
		acmeFacet("acme", "1.1.0", false, true), acmeFacet("acme.ok", "1.0.0", false, false))
	if err != nil {
		t.Fatal(err)
	}
	waitNode(t, f.h, "acme", true)
	if q := n2.Quarantined(); len(q) != 1 || q["acme"] == "" {
		t.Fatalf("expected acme quarantined on reconnect, got %v", q)
	}
	testutil.Eventually(t, 5*time.Second, func() bool {
		return cli.Session().PeerFacet("acme") == nil
	}, "quarantined acme still listed")
	if v, err := cli.Call(tctx(t), "acme.ok", "ping", nil); err != nil || v != "pong 1.0.0" {
		t.Fatalf("valid sibling facet failed: %v %v", v, err)
	}

	// Publishing compatible 1.2.0 (with Remove+Add for a fresh local ID)
	// heals acme with the original hub facet ID.
	if err := n2.Remove(tctx(t), "acme"); err != nil {
		t.Fatal(err)
	}
	if _, err := n2.Add(tctx(t), acmeFacet("acme", "1.2.0", true, false)); err != nil {
		t.Fatal(err)
	}
	if q := n2.Quarantined(); len(q) != 0 {
		t.Fatalf("expected acme healed, got %v", q)
	}
	if got := waitFacet(t, cli, "acme"); got != origID {
		t.Fatalf("facet ID changed %d -> %d", origID, got)
	}
	if v, err := cli.Call(tctx(t), "acme", "ping", nil); err != nil || v != "pong 1.2.0" {
		t.Fatalf("%v %v", v, err)
	}
}
