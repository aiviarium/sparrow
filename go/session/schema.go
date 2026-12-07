package session

import (
	"context"
	"errors"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/wire"
)

// QuarantinedAnnotation is the top-level schema annotation on a node's
// hub schema naming the node's quarantined facets and why each was not
// admitted (sparrow.hub.composition).
const QuarantinedAnnotation = "sparrow.quarantined"

// setLocal installs this side's schema state and records the flags of every
// method in it. Flags 0x2, 0x8 and 0x10 never change for a method, so the
// session can still end calls to a method that was removed (rule 2 of sparrow.schema.canonical_form).
func (s *Session) setLocal(st *schema.State) {
	sc := st.Schema()
	s.mu.Lock()
	s.local = st
	s.localSc = sc
	for i := range sc.Facets {
		f := &sc.Facets[i]
		for j := range f.Services {
			for k := range f.Services[j].Methods {
				m := &f.Services[j].Methods[k]
				s.methodFlags[[2]uint64{f.ID, m.ID}] = m.Flags
			}
		}
	}
	s.mu.Unlock()
}

// LocalSchema returns this side's current schema state (nil for a client
// that published none).
func (s *Session) LocalSchema() *schema.State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.local
}

// PeerSchema returns the peer's current schema state (nil if the peer
// published none, or before Welcome on a client).
func (s *Session) PeerSchema() *schema.State {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.peer
}

// codecFor returns the codec of a facet of the current schema. Codecs of
// sealed facets share their tables with every facet of the same
// definition (value.New).
func codecFor(mu interface {
	Lock()
	Unlock()
}, cache map[*schema.Facet]*value.Codec, f *schema.Facet) (*value.Codec, error) {
	mu.Lock()
	defer mu.Unlock()
	if c, ok := cache[f]; ok {
		return c, nil
	}
	c, err := value.New(f)
	if err != nil {
		return nil, err
	}
	cache[f] = c
	return c, nil
}

// setPeerLocked installs the peer's schema state.
func (s *Session) setPeerLocked(st *schema.State) {
	s.peer = st
	s.peerSc = nil
	if st != nil {
		s.peerSc = st.Schema()
	}
}

// lookupMethod finds a method in a (cached, canonical) schema.
func lookupMethod(sc *schema.Schema, facetID, methodID uint64) (*schema.Facet, *schema.Method) {
	if sc == nil {
		return nil, nil
	}
	f := sc.Facet(facetID)
	if f == nil {
		return nil, nil
	}
	m, _ := f.Method(methodID)
	if m == nil {
		return f, nil
	}
	return f, m
}

// SchemaUpdateOptions tune UpdateSchema.
type SchemaUpdateOptions struct {
	// AckTimeout replaces SchemaAckTimeout for this update. A negative
	// value (or NoAckTimeout) disables the ack timer so a slow peer is
	// never closed for a late SchemaAck.
	AckTimeout time.Duration
	// NoAckTimeout disables the SchemaAck timer for this update.
	NoAckTimeout bool
}

// PendingUpdate is a SchemaUpdate this side sent.
type PendingUpdate struct {
	Epoch uint64
	Hash  []byte
	Delta schema.Delta
	s     *Session
}

// Wait blocks until the peer acknowledged the update's epoch.
func (u *PendingUpdate) Wait(ctx context.Context) error {
	return u.s.waitEpoch(ctx, u.Epoch)
}

// Unacked returns the latest update this side sent that the peer has not
// acknowledged yet, or nil, and gives the peer at most timeout (0: the
// session default) from now to acknowledge it, like UpdateSchema: without
// an ack in time the session closes with GoAway(schema_mismatch). A
// relaying hub uses it when an update already on its way carries the
// change it relays (sparrow.hub.composition).
func (s *Session) Unacked(timeout time.Duration) *PendingUpdate {
	s.updMu.Lock()
	defer s.updMu.Unlock()
	s.mu.Lock()
	if s.closed || s.local == nil || s.localAcked >= s.local.Epoch() {
		s.mu.Unlock()
		return nil
	}
	epoch := s.local.Epoch()
	hash, _ := s.local.Hash()
	s.mu.Unlock()
	s.armAck(epoch, timeout)
	return &PendingUpdate{Epoch: epoch, Hash: hash, s: s}
}

// armAck closes the session with GoAway(schema_mismatch) unless epoch is
// acknowledged within timeout (0: the session default, < 0: disabled).
func (s *Session) armAck(epoch uint64, timeout time.Duration) Timer {
	if timeout < 0 {
		return nil
	}
	if timeout == 0 {
		timeout = dur(s.cfg.SchemaAckTimeout, DefaultSchemaAckTimeout)
	}
	return s.clock.AfterFunc(timeout, func() {
		s.mu.Lock()
		late := s.localAcked < epoch && !s.closed
		s.mu.Unlock()
		if late {
			s.fail(status.SchemaMismatch, "SchemaAck did not arrive in time")
		}
	})
}

// UpdateSchema publishes a new version of this side's schema (sparrow.schema.canonical_form): it
// computes the delta, checks it as the peer will (compatibility, re-added
// facets, validity), sends SchemaUpdate at the next epoch, and holds back
// every later message of a call to a facet the delta adds or replaces
// until the peer acknowledges it (rule 1). Without an ack within the
// timeout the session closes with GoAway(schema_mismatch).
func (s *Session) UpdateSchema(nw *schema.Schema, o SchemaUpdateOptions) (*PendingUpdate, error) {
	s.updMu.Lock()
	defer s.updMu.Unlock()
	s.mu.Lock()
	cur := s.local
	ready := s.welcomeDone || s.role == wire.Client
	closed := s.closed
	s.mu.Unlock()
	if closed {
		return nil, s.closedError()
	}
	if cur == nil {
		return nil, errors.New("session: this side published no schema in the handshake")
	}
	if !ready {
		return nil, errors.New("session: the handshake is not complete")
	}
	d, err := schema.Diff(cur.Schema(), nw)
	if err != nil {
		return nil, err
	}
	next, err := cur.Apply(d)
	if err != nil {
		return nil, err
	}
	hash, err := next.Hash()
	if err != nil {
		return nil, err
	}
	raw, err := cur.EncodeDelta(d)
	if err != nil {
		return nil, err
	}
	epoch := next.Epoch()
	s.setLocal(next)
	s.mu.Lock()
	for _, op := range d {
		if op.Op == schema.OpPut {
			s.pendingFacets[op.Facet.ID] = epoch
		}
	}
	s.mu.Unlock()
	// Armed before the update is written, so the peer never sees an
	// update whose timer is not running yet.
	timeout := o.AckTimeout
	if o.NoAckTimeout {
		timeout = -1
	}
	ackTimer := s.armAck(epoch, timeout)
	if err := s.shared.write((&wire.SchemaUpdate{Epoch: epoch, Hash: hash, Delta: raw}).AppendTo(nil)); err != nil {
		if ackTimer != nil {
			ackTimer.Stop()
		}
		return nil, err
	}
	return &PendingUpdate{Epoch: epoch, Hash: hash, Delta: d, s: s}, nil
}

// NeedsFacetAck reports whether facet has a pending SchemaUpdate waiting
// for SchemaAck.
func (s *Session) NeedsFacetAck(facet uint64) bool {
	return s.needsAck(facet)
}

// WaitFacetAck blocks until every pending SchemaUpdate covering facet has
// been acknowledged by the peer, returning immediately when unchanged.
func (s *Session) WaitFacetAck(ctx context.Context, facet uint64) error {
	return s.waitFacetUntil(ctx, facet, nil)
}

// needsAck reports whether messages of calls to the facet must wait for a
// SchemaAck.
func (s *Session) needsAck(facet uint64) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.pendingFacets[facet]
	return ok && e > s.localAcked
}

func (s *Session) waitAck(ctx context.Context, facet uint64) error {
	return s.waitFacetUntil(ctx, facet, nil)
}

func (s *Session) waitFacetUntil(ctx context.Context, facet uint64, callState func() (<-chan struct{}, error)) error {
	for {
		s.mu.Lock()
		e, ok := s.pendingFacets[facet]
		if !ok || e <= s.localAcked {
			s.mu.Unlock()
			return nil
		}
		if s.closed {
			s.mu.Unlock()
			return s.closedError()
		}
		if s.ackSig == nil {
			s.ackSig = make(chan struct{})
		}
		ch := s.ackSig
		s.mu.Unlock()
		var callCh <-chan struct{}
		if callState != nil {
			var err error
			callCh, err = callState()
			if err != nil {
				return err
			}
		}
		select {
		case <-ch:
		case <-callCh:
		case <-ctx.Done():
			if cause := context.Cause(ctx); cause != nil {
				return cause
			}
			return ctx.Err()
		}
	}
}

func (s *Session) waitEpoch(ctx context.Context, epoch uint64) error {
	for {
		s.mu.Lock()
		if s.localAcked >= epoch {
			s.mu.Unlock()
			return nil
		}
		if s.closed {
			s.mu.Unlock()
			return s.closedError()
		}
		if s.ackSig == nil {
			s.ackSig = make(chan struct{})
		}
		ch := s.ackSig
		s.mu.Unlock()
		select {
		case <-ch:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
}

func (s *Session) onSchemaAck(a *wire.SchemaAck) {
	s.mu.Lock()
	if s.local == nil || a.Epoch > s.local.Epoch() {
		s.mu.Unlock()
		s.fail(status.ProtocolError, "SchemaAck for an epoch never sent")
		return
	}
	if a.Epoch > s.localAcked {
		s.localAcked = a.Epoch
		for f, e := range s.pendingFacets {
			if e <= a.Epoch {
				delete(s.pendingFacets, f)
			}
		}
	}
	if s.ackSig != nil {
		close(s.ackSig)
		s.ackSig = nil
	}
	s.mu.Unlock()
}

// onSchemaUpdate applies the peer's update (rule 3 of sparrow.schema.canonical_form) and acks it, after
// Config.OnPeerSchemaUpdate if set.
func (s *Session) onSchemaUpdate(u *wire.SchemaUpdate) {
	s.mu.Lock()
	cur := s.peer
	s.mu.Unlock()
	if cur == nil {
		s.fail(status.SchemaMismatch, "SchemaUpdate from a peer that published no schema")
		return
	}
	d, err := cur.DecodeDelta(u.Delta)
	if err != nil {
		s.fail(status.SchemaMismatch, "malformed delta: "+err.Error())
		return
	}
	next, err := cur.ApplyUpdate(u.Epoch, u.Hash, d)
	if err != nil {
		s.fail(status.SchemaMismatch, err.Error())
		return
	}
	s.mu.Lock()
	s.setPeerLocked(next)
	s.mu.Unlock()
	ack := func() {
		if h := s.cfg.OnPeerSchemaUpdate; h != nil {
			if err := h(s.ctx, s, &PeerSchemaUpdate{Epoch: u.Epoch, Hash: u.Hash, Delta: d, RawDelta: u.Delta, Old: cur, New: next}); err != nil {
				code := status.SchemaMismatch
				var e *Error
				if errors.As(err, &e) {
					code = e.Code
				}
				s.fail(code, err.Error())
				return
			}
		}
		_ = s.shared.write((&wire.SchemaAck{Epoch: u.Epoch}).AppendTo(nil))
	}
	if s.cfg.OnPeerSchemaUpdate == nil {
		ack()
		return
	}
	select {
	case s.ackQ <- ack:
	case <-s.done:
	}
}

// PeerFacet returns the peer's facet with the given name. A facet with a
// reserved ID this spec does not define is never returned: the peer skips
// its checks and calls nothing on it (schema.ids.unknown_reserved_facets).
func (s *Session) PeerFacet(name string) *schema.Facet {
	s.mu.Lock()
	sc := s.peerSc
	s.mu.Unlock()
	if sc == nil {
		return nil
	}
	for i := range sc.Facets {
		if f := &sc.Facets[i]; f.Name == name && f.ID >= schema.FirstFreeFacetID {
			return f
		}
	}
	return nil
}

// Quarantined returns the facets the peer (a hub) quarantined and why, as
// reported in the top-level schema annotation sparrow.quarantined (sparrow.hub.composition).
// Returns nil when none are quarantined or before the peer's schema is known.
func (s *Session) Quarantined() map[string]string {
	s.mu.Lock()
	sc := s.peerSc
	s.mu.Unlock()
	return QuarantinedFromSchema(sc)
}

// QuarantinedFromSchema decodes the sparrow.quarantined top-level schema
// annotation into a facet-name to reason map, or returns nil if absent.
func QuarantinedFromSchema(sc *schema.Schema) map[string]string {
	if sc == nil || sc.Annotations == nil {
		return nil
	}
	raw, ok := sc.Annotations[QuarantinedAnnotation]
	if !ok || len(raw) == 0 {
		return nil
	}
	d := cbor.NewDecoder(raw)
	n, err := d.MapHead()
	if err != nil || n <= 0 {
		return nil
	}
	out := make(map[string]string, n)
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return nil
		}
		v, err := d.Text()
		if err != nil {
			return nil
		}
		out[k] = v
	}
	if !d.Done() {
		return nil
	}
	return out
}
