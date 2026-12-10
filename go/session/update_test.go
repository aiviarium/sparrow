package session

import (
	"context"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/testutil"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/wire"
)

// streamForever returns a handler that sends an item every millisecond until
// cancelled, and counts the items it has sent in sent.
func streamForever(sent *atomic.Int64) func(context.Context, *ServerCall) (any, error) {
	return func(ctx context.Context, c *ServerCall) (any, error) {
		for i := uint64(0); ; i++ {
			if err := c.Send(ctx, i); err != nil {
				return nil, err
			}
			sent.Add(1)
			select {
			case <-ctx.Done():
				return nil, context.Cause(ctx)
			case <-time.After(time.Millisecond):
			}
		}
	}
}

func TestSchemaUpdateAckGating(t *testing.T) {
	t.Parallel()
	forBindings(t, func(t *testing.T, b binding) {
		f16 := testFacet(tFacet, "test")
		f17 := testFacet(17, "other")
		sc := testSchema("server", f16, f17)
		m := NewMux()
		var sent16, sent17 atomic.Int64 // items the handlers have sent
		m.HandleFunc(16, mWatch, streamForever(&sent16))
		m.HandleFunc(17, mWatch, streamForever(&sent17))
		m.HandleFunc(16, 100, func(ctx context.Context, c *ServerCall) (any, error) { return c.Input() })
		allow := make(chan struct{})
		var hookCalls atomic.Int64
		ccfg := Config{OnPeerSchemaUpdate: func(ctx context.Context, s *Session, u *PeerSchemaUpdate) error {
			hookCalls.Add(1)
			if u.Epoch != 1 || u.New.Epoch() != 1 {
				t.Errorf("epoch %d", u.Epoch)
			}
			<-allow
			return nil
		}}
		cli, srv := pair(t, b, ccfg, Config{Schema: sc, Handler: m})
		ctx := tctx(t)
		var n16, n17 atomic.Int64
		start := func(f uint64, n *atomic.Int64) *ClientCall {
			cc, err := cli.Call(ctx, f, mWatch, uint64(0), &CallOptions{Lane: LaneLeased})
			if err != nil {
				t.Fatal(err)
			}
			go func() {
				for {
					if _, err := cc.Recv(ctx); err != nil {
						return
					}
					n.Add(1)
				}
			}()
			return cc
		}
		c16, c17 := start(16, &n16), start(17, &n17)
		testutil.Eventually(t, 5*time.Second, func() bool { return n16.Load() > 5 && n17.Load() > 5 }, "streams not flowing")

		// Replace facet 16 (a new method); facet 17 is unchanged.
		g16 := testFacet(tFacet, "test", method(100, "extra", u(schema.TypeString), u(schema.TypeString), 0))
		g16.Version = "1.1.0"
		upd, err := srv.UpdateSchema(testSchema("server", g16, f17), SchemaUpdateOptions{})
		if err != nil {
			t.Fatal(err)
		}
		// Facet 16 is held back from here on, except an item whose send had
		// passed the gate before the update was made: the one call has at
		// most one. What the client has received says nothing of that, since
		// items on their way arrive when its goroutines run.
		held := sent16.Load()
		testutil.Eventually(t, 5*time.Second, func() bool { return hookCalls.Load() == 1 }, "update not received")
		s17 := sent17.Load()
		testutil.Eventually(t, 5*time.Second, func() bool { return sent17.Load() >= s17+20 }, "facet 17 was held back too")
		if d := sent16.Load() - held; d > 1 {
			t.Fatalf("facet 16 sent %d items before the ack", d)
		}
		// The client already applied the delta and may call the new method.
		if cli.PeerSchema().Epoch() != 1 {
			t.Fatal("peer epoch")
		}
		close(allow)
		if err := upd.Wait(ctx); err != nil {
			t.Fatal(err)
		}
		b16 := n16.Load()
		testutil.Eventually(t, 5*time.Second, func() bool { return n16.Load() > b16+5 }, "facet 16 did not resume")
		out, err := cli.Unary(ctx, 16, 100, "new", nil)
		if err != nil || out != "new" {
			t.Fatalf("%v %v", out, err)
		}
		if st := srv.Stats(); st.LocalEpoch != 1 || st.LocalAcked != 1 {
			t.Fatalf("%+v", st)
		}
		_ = c16.Cancel(status.Cancelled)
		_ = c17.Cancel(status.Cancelled)
	})
}

// TestSchemaUpdateHoldsAnswersToNewIDs: rule 1 of sparrow.schema.canonical_form holds for responses
// and errors too, even on a call whose request already used the new IDs.
// The client applies the update and calls the facet it adds before it
// acks (its hook blocks the ack); the server holds the Response and the
// Error with details until the ack arrives.
func TestSchemaUpdateHoldsAnswersToNewIDs(t *testing.T) {
	t.Parallel()
	forBindings(t, func(t *testing.T, b binding) {
		h := newTestHandlers()
		m := h.mux(tFacet)
		h.register(m, 18)
		allow := make(chan struct{})
		ccfg := Config{OnPeerSchemaUpdate: func(ctx context.Context, s *Session, u *PeerSchemaUpdate) error {
			<-allow
			return nil
		}}
		cli, srv := pair(t, b, ccfg, Config{Schema: testSchema("server"), Handler: m})
		ctx := tctx(t)
		upd, err := srv.UpdateSchema(testSchema("server", testFacet(tFacet, "test"), testFacet(18, "added")), SchemaUpdateOptions{})
		if err != nil {
			t.Fatal(err)
		}
		testutil.Eventually(t, 5*time.Second, func() bool { return cli.PeerSchema().Epoch() == 1 }, "update not applied")
		var echoed, failed atomic.Value
		go func() {
			out, err := cli.Unary(ctx, 18, mEcho, "held", nil)
			echoed.Store(fmt.Sprint(out, err))
		}()
		go func() {
			_, err := cli.Unary(ctx, 18, mFail, "held", nil)
			failed.Store(fmt.Sprint(err))
		}()
		// Both requests reach the server and run; their answers wait.
		testutil.Eventually(t, 5*time.Second, func() bool { return srv.Stats().IncomingCalls == 2 }, "calls not received")
		testutil.Never(t, 50*time.Millisecond, func() bool { return echoed.Load() != nil || failed.Load() != nil }, "an answer was sent before SchemaAck")
		close(allow)
		if err := upd.Wait(ctx); err != nil {
			t.Fatal(err)
		}
		testutil.Eventually(t, 5*time.Second, func() bool { return echoed.Load() != nil && failed.Load() != nil }, "answers not released")
		if e := echoed.Load().(string); e != "held<nil>" {
			t.Fatalf("echo: %s", e)
		}
		if e := failed.Load().(string); !strings.Contains(e, "held") {
			t.Fatalf("fail: %s", e)
		}
	})
}

func TestSchemaUpdateRemoveFacet(t *testing.T) {
	t.Parallel()
	h := newTestHandlers()
	f16, f17 := testFacet(tFacet, "test"), testFacet(17, "other")
	m := h.mux(16)
	h.register(m, 17)
	cli, srv := pair(t, memBinding(), Config{}, Config{Schema: testSchema("s", f16, f17), Handler: m})
	ctx := tctx(t)
	running, err := cli.Call(ctx, 17, mBlock, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	<-h.started
	upd, err := srv.UpdateSchema(testSchema("s", f16), SchemaUpdateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if err := upd.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	// New calls to the removed facet fail; the running call finishes.
	flags := uint64(0)
	cc, err := cli.OpenRaw(ctx, RawRequest{FacetID: 17, MethodID: mEcho, Input: cbor.AppendText(nil, "x")}, &CallOptions{Flags: &flags})
	if err != nil {
		t.Fatal(err)
	}
	if m, err := cc.RecvRaw(ctx); err != nil || status.Code(m.Message.(*wire.Error).Status) != status.Unimplemented {
		t.Fatalf("%v %v", m, err)
	}
	close(h.block)
	if _, err := running.Response(ctx); err != nil {
		t.Fatal(err)
	}
	// Re-adding facet 17 under the same name and major version works.
	if _, err := srv.UpdateSchema(testSchema("s", f16, f17), SchemaUpdateOptions{}); err != nil {
		t.Fatal(err)
	}
	// An incompatible replacement is refused locally.
	bad := testFacet(tFacet, "test")
	bad.Services[0].Methods[0].Input = u(schema.TypeUint)
	if _, err := srv.UpdateSchema(testSchema("s", bad, f17), SchemaUpdateOptions{}); err == nil {
		t.Fatal("incompatible update accepted")
	}
}

func TestSchemaAckTimeout(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	block := make(chan struct{})
	defer close(block)
	_, srv := pair(t, memBinding(), Config{OnPeerSchemaUpdate: func(ctx context.Context, s *Session, u *PeerSchemaUpdate) error {
		<-block
		return nil
	}}, Config{Schema: testSchema("s"), Clock: clk})
	f := testFacet(tFacet, "test")
	f.Version = "1.0.1"
	if _, err := srv.UpdateSchema(testSchema("s", f), SchemaUpdateOptions{AckTimeout: 5 * time.Second}); err != nil {
		t.Fatal(err)
	}
	clk.Advance(6 * time.Second)
	testutil.Eventually(t, 5*time.Second, func() bool { return srv.Stats().Closed }, "not closed")
	mustCode(t, srv.Err(), status.SchemaMismatch)
}

func TestSchemaNoAckTimeoutAndWaitFacetAck(t *testing.T) {
	t.Parallel()
	clk := testutil.NewFakeClock()
	release := make(chan struct{})
	var released bool
	defer func() {
		if !released {
			close(release)
		}
	}()
	scfg := Config{Schema: testSchema("s", testFacet(tFacet, "test"), testFacet(17, "other")), Clock: clk}
	scfg.Params.Set(wire.ParamIdleTimeoutMs, 3600000)
	ccfg := Config{OnPeerSchemaUpdate: func(ctx context.Context, s *Session, u *PeerSchemaUpdate) error {
		<-release
		return nil
	}}
	ccfg.Params.Set(wire.ParamIdleTimeoutMs, 3600000)
	_, srv := pair(t, memBinding(), ccfg, scfg)
	f := testFacet(tFacet, "test")
	f.Version = "1.0.1"
	if _, err := srv.UpdateSchema(testSchema("s", f, testFacet(17, "other")), SchemaUpdateOptions{NoAckTimeout: true}); err != nil {
		t.Fatal(err)
	}
	clk.Advance(30 * time.Second)
	testutil.Never(t, 20*time.Millisecond, func() bool { return srv.Stats().Closed }, "session closed despite NoAckTimeout")
	if srv.NeedsFacetAck(17) {
		t.Fatal("unchanged facet 17 flagged as needing ack")
	}
	if err := srv.WaitFacetAck(tctx(t), 17); err != nil {
		t.Fatalf("WaitFacetAck on unchanged facet: %v", err)
	}
	if !srv.NeedsFacetAck(tFacet) {
		t.Fatal("changed facet not flagged as needing ack")
	}
	toCtx, cancel := context.WithTimeout(tctx(t), 30*time.Millisecond)
	defer cancel()
	if err := srv.WaitFacetAck(toCtx, tFacet); err == nil {
		t.Fatal("expected deadline error waiting for unacked facet")
	}
	waitDone := make(chan error, 1)
	go func() { waitDone <- srv.WaitFacetAck(tctx(t), tFacet) }()
	released = true
	close(release)
	if err := <-waitDone; err != nil {
		t.Fatalf("WaitFacetAck after ack: %v", err)
	}
}

func TestSchemaUpdateBadHash(t *testing.T) {
	t.Parallel()
	// A raw server whose SchemaUpdate names the wrong hash.
	cc, sc := mem.Pipe(mem.Options{})
	sch := testSchema("s")
	go func() {
		lane, _ := sc.SharedLane(context.Background())
		p := newRawPeer(t, sc, lane)
		if _, ok := p.recv().(*wire.Hello); !ok {
			return
		}
		raw, _ := sch.Canonical().Encode()
		p.send(&wire.Welcome{Version: ProtocolVersion, SessionID: make([]byte, 16), ServerSchema: wire.SchemaOffer{Kind: wire.OfferFull, Hash: schemaHash(t, sch), Schema: raw}})
		p.recv() // Ready
		f := testFacet(tFacet, "test")
		f.Version = "1.0.1"
		d := schema.Delta{{Op: schema.OpPut, Facet: &f}}
		dr, _ := d.Encode()
		p.send(&wire.SchemaUpdate{Epoch: 1, Hash: make([]byte, 33), Delta: dr})
		p.recv()
	}()
	cli, err := NewClient(tctx(t), cc, Config{})
	if err != nil {
		// The raw server sends the update right after Ready, so the
		// session may already have closed when NewClient checks it.
		mustCode(t, err, status.SchemaMismatch)
		return
	}
	<-cli.Done()
	mustCode(t, cli.Err(), status.SchemaMismatch)
}

// TestClientSchemaUpdate: a client publishes a new facet; the server calls it.
func TestClientSchemaUpdate(t *testing.T) {
	t.Parallel()
	h := newTestHandlers()
	m := h.mux(20)
	h.register(m, 21)
	cs := testSchema("client", testFacet(20, "cli"))
	cli, srv := pair(t, memBinding(), Config{Schema: cs, Handler: m}, Config{Schema: testSchema("s")})
	upd, err := cli.UpdateSchema(testSchema("client", testFacet(20, "cli"), testFacet(21, "cli.more")), SchemaUpdateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := tctx(t)
	if err := upd.Wait(ctx); err != nil {
		t.Fatal(err)
	}
	out, err := srv.Unary(ctx, 21, mEcho, "hi", nil)
	if err != nil || out != "hi" {
		t.Fatalf("%v %v", out, err)
	}
	if srv.PeerFacet("cli.more") == nil {
		t.Fatal("PeerFacet")
	}
}

// TestNoLateClientSchema: a client that sent no client schema cannot
// publish one later (sparrow.session.messages): locally refused, and a SchemaUpdate from such a
// client closes the session.
func TestNoLateClientSchema(t *testing.T) {
	t.Parallel()
	cli, _ := pair(t, memBinding(), Config{}, Config{Schema: testSchema("s")})
	if _, err := cli.UpdateSchema(testSchema("late"), SchemaUpdateOptions{}); err == nil {
		t.Fatal("UpdateSchema succeeded without a client schema in Hello")
	}
	p, _, _ := rawClient(t, Config{Schema: testSchema("s")}, mem.Options{})
	p.handshake(nil)
	p.send(&wire.SchemaUpdate{Epoch: 1, Hash: append([]byte{1}, make([]byte, 32)...), Delta: []byte{0x80}})
	if g := p.expectGoAway(); status.Code(g.Status) != status.SchemaMismatch {
		t.Fatalf("got %+v", g)
	}
}
