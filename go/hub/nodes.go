package hub

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"slices"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/quic-go/quic-go"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport"
	"github.com/aiviarium/sparrow/go/transport/websocket"
	"github.com/aiviarium/sparrow/go/transport/webtransport"
	"github.com/aiviarium/sparrow/go/wire"
)

const statusSchemaMismatch = status.SchemaMismatch

type linkKind int

const (
	linkDialIn linkKind = iota // the node dialed in
	linkDial                   // the hub dialed the node
	linkMount                  // the hub is a client of its upstream (hub.mounts)
)

// link is one session with a node (sparrow.hub.node_links).
type link struct {
	n    *node
	sess *session.Session
	v    *viewer // nil on a mount: no schema is published to the upstream
	kind linkKind
	// endpoint is the session endpoint a mount's session uses.
	endpoint string
	// asked holds the interface hashes a mount's session asked its upstream's
	// sparrow.interfaces for, guarded by mu.
	asked map[string]bool
	// dial-in: the credential it presented and the secret it matched.
	cred     []byte
	credName string

	mu         sync.Mutex
	hubToLocal map[uint64]uint64
	routed     bool
}

func (l *link) localID(hubID uint64) (uint64, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	id, ok := l.hubToLocal[hubID]
	return id, ok
}

// node is one configured node.
type node struct {
	h   *Hub
	id  string
	cfg *admin.NodeConfig
	rev uint64 // revision of the document that configures it, that of its slice for a slice node
	// slice is the slice whose document configures the node ("" for the hub's
	// own), guarded by h.mu.
	slice string

	// Guarded by h.mu.
	listed      []uint64                 // hub facet IDs of its last known facets (sparrow.hub.offline)
	quarantined []admin.QuarantinedFacet // failing facets kept out of schemas, sorted by facet name (sparrow.hub.composition)
	link        *link                    // the session calls are routed to
	// upstreamOffline holds the IDs, in the other hub's schema, of the facets
	// of a peer that the peer reports offline over link (node status).
	upstreamOffline map[uint64]bool
	ready           chan struct{}
	state           admin.NodeState
	message         string
	dl              *dialer       // the dial loop of a dialed node
	gone            chan struct{} // closed when the node is removed or disabled (sparrow.hub.offline)

	switching sync.Mutex   // serializes supersedes and schema updates (sparrow.hub.node_links)
	waiting   atomic.Int32 // calls waiting for the node to connect (sparrow.hub.offline)
}

// mount returns the node's mount link, or nil.
func (n *node) mount() *admin.Mount { return n.cfg.Link.Mount }

// client reports whether the hub is the client of the node's server: of
// the upstream of a mount, or of the server a client bridge calls.
func (n *node) client() bool { return n.cfg.Link.Mount != nil || n.cfg.Link.Bridge != nil }

// imported reports whether the node's facets are another hub's, or a bridged
// server's, imported over a peer link, a mount or a bridge: they are listed
// as <id>/<name>.
func (n *node) imported() bool { return n.cfg.IsPeer() || n.client() }

func (n *node) credentialName() string {
	if n.cfg == nil {
		return ""
	}
	return n.cfg.CredentialName()
}

// setState records a node state and reports it to watchers (sparrow.hub_admin.watching).
// h.mu must not be held.
func (n *node) setState(st admin.NodeState, msg string) {
	h := n.h
	h.mu.Lock()
	if h.nodes[n.id] != n && st != admin.Removed {
		h.mu.Unlock()
		return
	}
	n.state, n.message = st, msg
	h.statusChangedLocked()
	rev := n.rev // the revision of its document applied when the event is sent (sparrow.hub_admin.watching)
	slice := n.slice
	var sm *admin.Manager
	if sl := h.slices[slice]; sl != nil {
		sm = sl.mgr
	}
	var q []admin.QuarantinedFacet
	if st == admin.Connected && len(n.quarantined) > 0 {
		q = append([]admin.QuarantinedFacet(nil), n.quarantined...)
	}
	h.mu.Unlock()
	ev := admin.NodeEvent{Node: n.id, Revision: rev, State: st, Quarantined: q, Slice: slice}
	if msg != "" {
		ev.Message = &msg
	}
	h.adm.NodeEvent(ev)
	if sm != nil {
		// A slice's own watch leaves slice out: its document is its own.
		ev.Slice = ""
		sm.NodeEvent(ev)
	}
}

// nodeFacet is a facet a node publishes, mapped to the hub.
type nodeFacet struct {
	local uint64
	key   facetKey
	def   *schema.Facet // with the hub facet ID
	hubID uint64        // 0 until allocated
}

// checkNodeFacets checks a node's schema (sparrow.hub.node_links and sparrow.hub.composition): structural rules
// (node-ID prefix, no re-exported imports, a valid sparrow.assets reference) return an error
// carrying the GoAway code; per-facet compatibility and implements failures
// quarantine only the offending facet rather than refusing the node.
func (h *Hub) checkNodeFacets(n *node, sc *schema.Schema) ([]nodeFacet, []admin.QuarantinedFacet, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.checkNodeFacetsLocked(n, sc)
}

func (h *Hub) checkNodeFacetsLocked(n *node, sc *schema.Schema) ([]nodeFacet, []admin.QuarantinedFacet, error) {
	if sc == nil {
		return nil, nil, nil
	}
	peer := n.cfg.IsPeer()
	mount := n.client()
	out := make([]nodeFacet, 0, len(sc.Facets))
	var quarantined []admin.QuarantinedFacet
	// The facets the check goes on with, and the documents their claims
	// need: gained before any facet is checked (interface documents).
	checked := make([]*schema.Facet, 0, len(sc.Facets))
	for i := range sc.Facets {
		f := &sc.Facets[i]
		if mount {
			if reason := mountSkips(f.Name); reason != "" {
				// Never a reason to close (mount_imports, other_hubs_facets).
				h.log.Debug("a mount does not list a facet", "node", n.id, "facet", f.Name, "reason", reason)
				continue
			}
		} else if peer {
			if strings.Contains(f.Name, "/") || !names.IsNodeID(f.Name) {
				return nil, nil, &session.Error{Code: status.InvalidArgument, Message: fmt.Sprintf("peer %s exports %q: imported facets are never re-exported (sparrow.hub.federation)", n.id, f.Name)}
			}
			if f.Name == "sparrow" || strings.HasPrefix(f.Name, "sparrow.") {
				continue // another hub's own facets are never listed (other_hubs_facets)
			}
		} else if !names.OwnedBy(n.id, f.Name) {
			return nil, nil, &session.Error{Code: status.InvalidArgument, Message: fmt.Sprintf("facet %q is not named after node %q (sparrow.hub.node_links)", f.Name, n.id)}
		}
		checked = append(checked, f)
	}
	if h.docs.gainFrom(sc, checked) {
		h.invalidateViewsLocked()
		h.docsGained = true
	}
	for _, f := range checked {
		// A facet with a reserved ID this spec does not define is ignored:
		// its checks are skipped and nothing is called on it
		// (schema.ids.unknown_reserved_facets).
		reserved := f.ID < schema.FirstFreeFacetID
		if !reserved {
			if err := assets.CheckFacet(f); err != nil {
				// A facet's manifest reference must be well formed
				// (sparrow.assets.reference.malformed_reference).
				return nil, nil, &session.Error{Code: status.InvalidArgument, Message: err.Error()}
			}
		}
		k := facetKey{node: n.id, name: f.Name, major: schema.Major(f.Version)}
		nf := nodeFacet{local: f.ID, key: k, def: sealed(f)}
		if id, ok := h.tab.lookup(k); ok {
			nf.hubID = id
			nf.def.ID = id
			if old := h.tab.history[id]; old != nil {
				if err := schema.Compatible(old, nf.def); err != nil {
					quarantined = append(quarantined, admin.QuarantinedFacet{
						Facet:      f.Name,
						Reason:     fmt.Sprintf("not a compatible successor: %v", err),
						Implements: f.Implements,
					})
					continue
				}
			}
		}
		if !reserved {
			if reason := h.docs.verifyClaim(f); reason != "" {
				quarantined = append(quarantined, admin.QuarantinedFacet{Facet: f.Name, Reason: reason, Implements: f.Implements})
				continue
			}
		}
		out = append(out, nf)
	}
	sort.Slice(quarantined, func(i, j int) bool { return quarantined[i].Facet < quarantined[j].Facet })
	return out, quarantined, nil
}

// commitNodeFacetsLocked allocates IDs, records the definitions and makes
// them the node's listed facets. It reports whether anything changed and
// returns the sessions whose views may have changed with it.
func (h *Hub) commitNodeFacetsLocked(n *node, fs []nodeFacet) (map[uint64]uint64, bool, []*viewer) {
	before := h.nodeFacetsLocked(n)
	m := map[uint64]uint64{}
	ids := make([]uint64, 0, len(fs))
	changed := false
	for i := range fs {
		f := &fs[i]
		if f.hubID == 0 {
			f.hubID = h.tab.allocate(f.key)
			f.def.ID = f.hubID
		}
		if old := h.tab.history[f.hubID]; old == nil || !facetEqual(old, f.def) {
			h.tab.history[f.hubID] = f.def
			changed = true
		}
		m[f.hubID] = f.local
		ids = append(ids, f.hubID)
	}
	if !sameIDs(n.listed, ids) {
		changed = true
	}
	n.listed = ids
	h.tab.known[n.id] = ids
	if !changed {
		return m, false, nil
	}
	if err := h.tab.save(); err != nil {
		h.log.Error("cannot persist the facet table", "err", err)
	}
	return m, true, h.nodeChangedLocked(n, before)
}

func facetEqual(a, b *schema.Facet) bool {
	return a.ID == b.ID && a.Name == b.Name && a.SameDefinition(b)
}

func sameIDs(a, b []uint64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// attach makes a new node session the one calls go to (sparrow.hub.node_links): if its
// facets differ from those listed, the change is dispatched to affected
// downstream sessions without waiting for acks; new calls go to the new
// session and the old one gets GoAway(going_away).
func (h *Hub) attach(n *node, l *link) {
	n.switching.Lock()
	h.mu.Lock()
	if l.v != nil {
		l.v.link = l
	}
	if h.nodes[n.id] != n || h.closed {
		h.mu.Unlock()
		n.switching.Unlock()
		l.sess.Close(status.GoingAway, "node no longer configured")
		return
	}
	var peerSchema *schema.Schema
	if st := l.sess.PeerSchema(); st != nil {
		peerSchema = st.Schema()
	}
	fs, q, err := h.checkNodeFacetsLocked(n, peerSchema)
	if err != nil {
		// Refused facets: the new session goes, an old one is kept (sparrow.hub.node_links).
		connected := n.link != nil
		h.settleDocsLocked()
		h.mu.Unlock()
		n.switching.Unlock()
		l.sess.Close(session.Code(err), err.Error())
		if !connected {
			n.setState(admin.Offline, "refused: "+err.Error())
		}
		return
	}
	mapping, changed, affected := h.commitNodeFacetsLocked(n, fs)
	heal := h.settleDocsLocked()
	oldQ := n.quarantined
	n.quarantined = q
	if l.v != nil {
		l.v.setAttached()
	}
	qChanged := !slices.EqualFunc(oldQ, q, admin.QuarantinedFacet.Equal)
	if qChanged {
		h.dropNodeViewsLocked(n)
	}
	l.mu.Lock()
	l.hubToLocal = mapping
	l.mu.Unlock()
	h.mu.Unlock()
	h.healAfterGain(heal)
	if changed {
		h.refreshViewers(affected)
	}
	h.mu.Lock()
	if ending(l.sess) || h.nodes[n.id] != n {
		// The session ended, or the node went, while its facets were
		// relayed: never route calls to it (they would fail, and calls
		// waiting for the node would wake for nothing).
		h.mu.Unlock()
		n.switching.Unlock()
		l.sess.Close(status.GoingAway, "node session ended before it was routed")
		return
	}
	old := n.link
	n.link = l
	n.upstreamOffline = nil
	h.statusChangedLocked()
	l.mu.Lock()
	l.routed = true
	l.mu.Unlock()
	select {
	case <-n.ready:
	default:
		close(n.ready)
	}
	h.mu.Unlock()
	n.switching.Unlock()
	if n.imported() && n.cfg.Link.Bridge == nil {
		h.startUpstreamWatch(n, l)
	}
	if old != nil && old != l {
		old.sess.GoAway(status.GoingAway, "superseded by a new session of the node", nil)
	}
	if l.v != nil {
		if l.kind == linkDial && len(q) > 0 {
			l.v.refresh()
		} else {
			go l.v.refresh() // the node's own view may have changed meanwhile
		}
	}
	h.mu.Lock()
	stillRouted := n.link == l
	h.mu.Unlock()
	if stillRouted {
		n.setState(admin.Connected, "")
	}
	go func() {
		<-l.sess.Done()
		h.detach(n, l)
	}()
}

// detach handles the end of a node session.
func (h *Hub) detach(n *node, l *link) {
	if l.v != nil {
		h.removeViewer(l.v)
	}
	h.mu.Lock()
	if n.link != l {
		h.mu.Unlock()
		return
	}
	n.link = nil
	n.upstreamOffline = nil
	h.statusChangedLocked()
	n.ready = make(chan struct{})
	n.quarantined = nil
	enabled := h.nodes[n.id] == n && n.cfg.IsEnabled()
	h.mu.Unlock()
	if enabled && l.kind == linkDialIn {
		// The message is the last connection failure, if any (sparrow.hub_admin.watching).
		n.setState(admin.Offline, sessionReason(l.sess))
	}
}

// ending reports whether a session has ended or is draining.
func ending(s *session.Session) bool {
	select {
	case <-s.Done():
		return true
	default:
	}
	return s.Stats().Draining
}

func sessionReason(s *session.Session) string {
	if err := s.Err(); err != nil {
		return err.Error()
	}
	return ""
}

// nodeSchemaUpdate handles a SchemaUpdate from a node (sparrow.hub.composition): checked as
// at connection, dispatched to affected downstream sessions without
// waiting for their acks, and acknowledged to the node right away.
func (h *Hub) nodeSchemaUpdate(v *viewer, u *session.PeerSchemaUpdate) error {
	n := v.node
	n.switching.Lock()
	defer n.switching.Unlock()
	h.mu.Lock()
	l := v.link
	if h.nodes[n.id] != n || l == nil || n.link != l {
		h.mu.Unlock()
		return nil // a superseded or not yet routed session: nothing is listed from it
	}
	return h.commitSchemaUpdateLocked(n, l, u.New.Schema())
}

// commitSchemaUpdateLocked checks the schema sc of the routed session l of n
// and lists its facets. The caller holds n.switching and h.mu; h.mu is
// released.
func (h *Hub) commitSchemaUpdateLocked(n *node, l *link, sc *schema.Schema) error {
	fs, q, err := h.checkNodeFacetsLocked(n, sc)
	if err != nil {
		h.settleDocsLocked()
		h.mu.Unlock()
		return err
	}
	mapping, changed, affected := h.commitNodeFacetsLocked(n, fs)
	heal := h.settleDocsLocked()
	qChanged := !slices.EqualFunc(n.quarantined, q, admin.QuarantinedFacet.Equal)
	if qChanged {
		n.quarantined = q
		h.dropNodeViewsLocked(n)
	}
	l.mu.Lock()
	// Calls already forwarded keep their node-local IDs; new calls use the
	// new mapping.
	l.hubToLocal = mapping
	l.mu.Unlock()
	h.mu.Unlock()
	h.healAfterGain(heal)
	if changed || qChanged {
		targets := affected
		if qChanged && l.v != nil {
			targets = append(append([]*viewer(nil), affected...), l.v)
		}
		h.refreshViewers(targets)
	}
	if qChanged {
		h.mu.Lock()
		stillRouted := n.link == l
		h.mu.Unlock()
		if stillRouted {
			n.setState(admin.Connected, "")
		}
	}
	return nil
}

// waitLink returns the node's routed session, waiting up to timeout (on
// the hub's clock) for an offline node to connect (sparrow.hub.offline). A dialed node is
// dialed at once unless an attempt is already under way, and then at least
// every Options.WaitingRedial while calls wait, rather than after its
// backoff.
func (h *Hub) waitLink(ctx context.Context, n *node, timeout time.Duration) (*link, error) {
	h.mu.Lock()
	l, ready, gone := n.link, n.ready, n.gone
	h.mu.Unlock()
	if l != nil {
		return l, nil
	}
	// The timer is armed before the call counts as waiting, so that a
	// test seeing it wait can advance a fake clock past it.
	expired := make(chan struct{})
	t := h.clock.AfterFunc(timeout, func() { close(expired) })
	defer t.Stop()
	n.waiting.Add(1)
	defer n.waiting.Add(-1)
	n.kickDial()
	for {
		select {
		case <-ready:
		case <-expired:
			return nil, &session.Error{Code: status.Unavailable, Message: fmt.Sprintf("node %s is not connected", n.id)}
		case <-gone:
			return nil, &session.Error{Code: status.Unimplemented, Message: fmt.Sprintf("node %s was removed or disabled", n.id)}
		case <-ctx.Done():
			return nil, context.Cause(ctx)
		}
		h.mu.Lock()
		l, ready, gone = n.link, n.ready, n.gone
		h.mu.Unlock()
		if l != nil {
			return l, nil
		}
		// The session that became ready has ended again: keep waiting.
	}
}

// ---------------------------------------------------------------------------
// Reconciliation (sparrow.hub_admin.configuration.applying)
// ---------------------------------------------------------------------------

// Apply implements admin.Applier for the hub's own document: it switches to
// the document at once, creates, restores and removes the slices it defines,
// and reconciles nodes in the background.
func (h *Hub) Apply(cfg *admin.Config, rev uint64) {
	h.reconcile.Lock()
	h.mu.Lock()
	h.cfg, h.rev = cfg, rev
	h.mu.Unlock()
	gone := h.syncSlices(cfg)
	h.merge("")
	start := h.unstartedSlices()
	h.reconcile.Unlock()
	h.endFacetCalls(gone)
	for _, s := range start {
		s.mgr.Start(&sliceApplier{h: h, s: s})
	}
}

// Hosting returns what the applied document hosts besides Sparrow
// (sparrow.bridges.configuration.hosting_off), nil for nothing. It is shared:
// callers must not change it.
func (h *Hub) Hosting() *admin.Hosting {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.cfg == nil {
		return nil
	}
	return h.cfg.Host
}

// merge switches the hub to the documents it holds: its own and every
// slice's, whose nodes, grants and interface documents it merges. origin is
// the slice whose revision caused it, or "" for the hub's own document. The
// caller holds h.reconcile.
func (h *Hub) merge(origin string) {
	h.mu.Lock()
	cfg := h.cfg
	type want struct {
		cfg   *admin.NodeConfig
		slice string
		rev   uint64
	}
	desired := map[string]want{}
	grants := append([]admin.Grant(nil), cfg.Grants...)
	for id, nc := range cfg.Nodes {
		desired[id] = want{nc, "", h.rev}
	}
	originRev := h.rev
	for _, sid := range sortedSliceIDs(h.slices) {
		s := h.slices[sid]
		if s.cfg == nil {
			continue
		}
		if sid == origin {
			originRev = s.rev
		}
		for id, nc := range s.cfg.Nodes {
			if _, taken := desired[id]; !taken {
				desired[id] = want{nc, sid, s.rev}
			}
		}
		grants = append(grants, s.cfg.Grants...)
	}
	h.decide = &decider{idx: newGrantIndex(grants), bootstrap: h.decide.bootstrap, enroll: h.decide.enroll, slices: sortedSliceIDs(h.slices)}
	var removed, changed, added, heal []*node
	moved := map[*node]bool{}
	olds := map[*node]*admin.NodeConfig{}
	for id, n := range h.nodes {
		w, ok := desired[id]
		if !ok {
			n.rev = originRev // its removal reflects this revision
			delete(h.nodes, id)
			h.tab.retire(id) // a removed node's facet IDs are retired for good
			n.quarantined = nil
			removed = append(removed, n)
			continue
		}
		if n.slice != w.slice {
			moved[n] = true
			n.slice = w.slice
		}
		if moved[n] || !bytes.Equal(w.cfg.AppendTo(nil), n.cfg.AppendTo(nil)) {
			changed = append(changed, n)
			olds[n] = n.cfg
			n.cfg = w.cfg
			if !w.cfg.IsEnabled() {
				n.quarantined = nil
			}
		}
		n.rev = w.rev
		if w.cfg.IsEnabled() && n.link != nil && len(n.quarantined) > 0 {
			heal = append(heal, n)
		}
	}
	ids := make([]string, 0, len(desired))
	for id := range desired {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if _, ok := h.nodes[id]; ok {
			continue
		}
		w := desired[id]
		n := &node{h: h, id: id, cfg: w.cfg, slice: w.slice, rev: w.rev, ready: make(chan struct{}), gone: make(chan struct{}), state: admin.Offline}
		if ids, ok := h.tab.known[id]; ok {
			n.listed = ids // last known facets survive restarts (sparrow.hub.offline)
		}
		h.nodes[id] = n
		added = append(added, n)
	}
	_ = h.tab.save()
	h.pruneDocsLocked()
	h.invalidateViewsLocked()
	h.mu.Unlock()

	for _, n := range removed {
		n.markGone()
		n.stopLink("node removed from the configuration")
		n.setState(admin.Removed, "")
	}
	for _, n := range changed {
		h.reconfigure(n, olds[n], moved[n])
	}
	for _, n := range added {
		n.begin()
	}
	for _, n := range heal {
		h.recheckQuarantined(n)
	}
	h.mu.Lock()
	unchanged := make([]*node, 0, len(h.nodes))
	for _, n := range h.nodes {
		// After a revision of a slice, only its nodes are reported again.
		if origin == "" || n.slice == origin {
			unchanged = append(unchanged, n)
		}
	}
	h.mu.Unlock()
	for _, n := range unchanged {
		h.mu.Lock()
		st, msg := n.state, n.message
		h.mu.Unlock()
		n.setState(st, msg) // the node now reflects this revision
	}
	h.nApplying.Add(1)
	go func() {
		defer h.nApplying.Add(-1)
		h.refreshAll()
		h.recheckCalls()
	}()
}

// settleDocsLocked ends a check of a node's facets: the gained documents no
// listed facet claims are dropped and the rest persisted. It returns the
// nodes with quarantined facets when the check gained a document the hub
// kept, which may heal them.
func (h *Hub) settleDocsLocked() []*node {
	gained := h.docsGained
	h.docsGained = false
	h.pruneDocsLocked()
	if !gained {
		return nil
	}
	var heal []*node
	for _, n := range h.nodes {
		if n.link != nil && n.cfg.IsEnabled() && len(n.quarantined) > 0 {
			heal = append(heal, n)
		}
	}
	return heal
}

// healAfterGain re-evaluates the nodes that were quarantined while the hub
// lacked a document it has gained since.
func (h *Hub) healAfterGain(nodes []*node) {
	for _, n := range nodes {
		go h.recheckQuarantined(n)
	}
}

// recheckQuarantined re-evaluates a connected node's full schema after the
// hub gained an interface document, admitting facets that now pass so they heal without a reconnect (sparrow.hub.composition).
func (h *Hub) recheckQuarantined(n *node) {
	n.switching.Lock()
	h.mu.Lock()
	l := n.link
	if h.closed || h.nodes[n.id] != n || !n.cfg.IsEnabled() || l == nil || len(n.quarantined) == 0 {
		h.mu.Unlock()
		n.switching.Unlock()
		return
	}
	st := l.sess.PeerSchema()
	if st == nil {
		h.mu.Unlock()
		n.switching.Unlock()
		return
	}
	fs, q, err := h.checkNodeFacetsLocked(n, st.Schema())
	if err != nil {
		h.settleDocsLocked()
		h.mu.Unlock()
		n.switching.Unlock()
		return
	}
	mapping, changed, affected := h.commitNodeFacetsLocked(n, fs)
	h.settleDocsLocked()
	oldQ := n.quarantined
	qChanged := !slices.EqualFunc(oldQ, q, admin.QuarantinedFacet.Equal)
	if qChanged {
		n.quarantined = q
		h.dropNodeViewsLocked(n)
	}
	l.mu.Lock()
	l.hubToLocal = mapping
	l.mu.Unlock()
	h.mu.Unlock()
	n.switching.Unlock()
	if changed || qChanged {
		targets := affected
		if qChanged && l.v != nil {
			targets = append(append([]*viewer(nil), affected...), l.v)
		}
		h.refreshViewers(targets)
	}
	if qChanged {
		h.mu.Lock()
		stillRouted := n.link == l
		h.mu.Unlock()
		if stillRouted {
			n.setState(admin.Connected, "") // the node's event reports what is quarantined
		}
	}
}

// reconfigure applies a changed NodeConfig (sparrow.hub.node_links and sparrow.hub_admin.configuration.applying):
// a node that is disabled, or whose link or peer setting changed, has its
// session ended at once, and is dialed anew or waited for only while it
// is still enabled.
func (h *Hub) reconfigure(n *node, old *admin.NodeConfig, moved bool) {
	nc := n.cfg
	// A node that moved to another document has its credential among
	// another set of secrets.
	linkChanged := moved || !bytes.Equal(old.Link.AppendTo(nil), nc.Link.AppendTo(nil)) || old.IsPeer() != nc.IsPeer()
	switch {
	case !nc.IsEnabled():
		if old.IsEnabled() {
			n.markGone()
			n.stopLink("node disabled")
		}
		n.setState(admin.Disabled, "")
	case !old.IsEnabled():
		n.unmarkGone()
		n.begin()
	case linkChanged:
		n.stopLink("node reconfigured")
		n.begin()
	}
}

// begin starts a new or newly enabled node as its configuration says: a
// dialed node is dialed at once, a dial-in node is waited for (sparrow.hub.offline).
func (n *node) begin() {
	switch {
	case !n.cfg.IsEnabled():
		n.markGone()
		n.setState(admin.Disabled, "")
	case n.cfg.Link.Dial == nil && !n.client():
		n.setState(admin.Offline, "")
	default:
		n.setState(admin.Offline, "")
		n.redial()
	}
}

// markGone fails the calls waiting for the node (removed or disabled) with
// unimplemented (sparrow.hub.offline); unmarkGone re-arms it when the node is enabled.
func (n *node) markGone() {
	n.h.mu.Lock()
	defer n.h.mu.Unlock()
	select {
	case <-n.gone:
	default:
		close(n.gone)
	}
}

func (n *node) unmarkGone() {
	n.h.mu.Lock()
	defer n.h.mu.Unlock()
	select {
	case <-n.gone:
		n.gone = make(chan struct{})
	default:
	}
}

// kickDial makes the dial loop of an offline dialed node try again now,
// unless an attempt is already under way (sparrow.hub.offline).
func (n *node) kickDial() {
	n.h.mu.Lock()
	d := n.dl
	n.h.mu.Unlock()
	if d != nil && !d.attempting.Load() {
		select {
		case d.kick <- struct{}{}:
		default:
		}
	}
}

// stopDial stops the node's dial loop, if any, leaving its session alone.
func (n *node) stopDial() *dialer {
	h := n.h
	h.mu.Lock()
	dl := n.dl
	n.dl = nil
	h.mu.Unlock()
	if dl != nil {
		dl.stop()
	}
	return dl
}

// stopLink stops the dial loop and ends the node's session at once,
// without the grace period of sparrow.session.shutdown (sparrow.hub.node_links); see endLinkNow. Until a new
// session is ready the node is offline.
func (n *node) stopLink(why string) {
	h := n.h
	dl := n.stopDial()
	h.mu.Lock()
	l := n.link
	if l != nil {
		n.link = nil
		n.upstreamOffline = nil
		h.statusChangedLocked()
		n.ready = make(chan struct{})
	}
	h.mu.Unlock()
	if l != nil {
		h.endLinkNow(l, why)
	}
	if dl != nil {
		dl.wait(h.o.DialTimeout + h.o.ShutdownSessionWait)
	}
}

// endLinkNow ends a node session at once (sparrow.hub.node_links): every call running on it
// ends with Error(unavailable) toward its caller (and Cancel toward the
// node), every call the node made through the hub ends too (Cancel
// downstream, Error toward the node), then the node gets
// GoAway(unauthenticated) if it dialed in or GoAway(going_away) if the hub
// dialed it, and the transport closes.
func (h *Hub) endLinkNow(l *link, why string) {
	h.mu.Lock()
	var calls []*activeCall
	for a := range h.calls {
		if a.link == l || a.v == l.v {
			calls = append(calls, a)
		}
	}
	h.mu.Unlock()
	for _, a := range calls {
		a.end(status.Unavailable, why)
	}
	l.sess.Close(endLinkCode(l.kind), why)
}

// endLinkCode is the GoAway status of a node session the configuration
// ended (sparrow.hub.node_links).
func endLinkCode(k linkKind) status.Code {
	if k != linkDialIn {
		return status.GoingAway
	}
	return status.Unauthenticated
}

// redial starts a dial loop for the current configuration of a dialed
// node.
func (n *node) redial() {
	h := n.h
	h.mu.Lock()
	cfg := n.cfg
	if h.nodes[n.id] != n || h.closed || (cfg.Link.Dial == nil && cfg.Link.Mount == nil && cfg.Link.Bridge == nil) || !cfg.IsEnabled() || n.dl != nil {
		h.mu.Unlock()
		return
	}
	d := &dialer{n: n, done: make(chan struct{}), kick: make(chan struct{}, 1)}
	d.ctx, d.cancel = context.WithCancel(h.ctx)
	n.dl = d
	h.mu.Unlock()
	go d.run(cfg.Link)
}

// dialer keeps one dialed node connected (sparrow.hub.node_links), redialing with backoff.
type dialer struct {
	n      *node
	ctx    context.Context
	cancel context.CancelFunc
	done   chan struct{}
	kick   chan struct{} // a waiting call asks for an attempt now (sparrow.hub.offline)
	// attempting is set while an attempt (and the session it made) runs.
	attempting atomic.Bool
	attempts   atomic.Int64 // attempts made, for tests
	mu         sync.Mutex
	sess       *session.Session
}

// stop ends the dial loop; whoever stops it ends its session.
func (s *dialer) stop() { s.cancel() }

func (s *dialer) wait(d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-s.done:
	case <-t.C:
	}
}

func (s *dialer) setSession(sess *session.Session) {
	s.mu.Lock()
	s.sess = sess
	s.mu.Unlock()
}

// backoff is the wait before redial attempt n, exponential with jitter as
// a client reconnects (sparrow.session.shutdown and sparrow.hub.offline): from about first (500 ms) doubling up
// to about max (30 s). A call waiting for the node cuts it short.
func backoff(attempt int, first, max time.Duration) time.Duration {
	d := first
	for i := 0; i < attempt && d < max; i++ {
		d *= 2
	}
	if d > max {
		d = max
	}
	return d/2 + time.Duration(rand.Int64N(int64(d/2)+1))
}

// run keeps a dialed node or a mount connected (sparrow.hub.node_links): for a node WebTransport
// for https, WebSocket for wss, the SPKI pin verified on every connection,
// and ["link", credential] presented in Hello; for a mount see mountOnce.
func (s *dialer) run(link admin.Link) {
	defer close(s.done)
	n := s.n
	h := n.h
	for attempt := 0; ; attempt++ {
		if s.ctx.Err() != nil {
			return
		}
		s.attempting.Store(true)
		s.attempts.Add(1)
		// A kick that arrived before this attempt is answered by it.
		select {
		case <-s.kick:
		default:
		}
		var err error
		what, where := "a node", ""
		if link.Mount != nil {
			what, where = "a mount", mountTarget(link.Mount)
			err = s.mountOnce(link.Mount)
		} else if link.Bridge != nil {
			what, where = "a bridge", bridgeTarget(link.Bridge)
			err = s.bridgeOnce(link.Bridge)
		} else {
			where = link.Dial.URL
			err = s.dialOnce(link.Dial)
		}
		s.attempting.Store(false)
		if s.ctx.Err() != nil {
			return
		}
		msg := "link ended"
		if err != nil {
			msg = err.Error()
			h.log.Warn("dialing "+what+" failed", "node", n.id, "url", where, "err", err)
		} else {
			attempt = 0
		}
		n.setState(admin.Offline, msg)
		wait := backoff(attempt, h.o.RedialBackoff, h.o.RedialBackoffMax)
		if n.waiting.Load() > 0 && wait > h.o.WaitingRedial {
			wait = h.o.WaitingRedial
		}
		if !s.waitRedial(wait, link.Dial == nil) {
			return
		}
	}
}

// waitRedial waits out a backoff, until a kick, and reports false when the
// loop was stopped. A mount waits on the hub's clock, so that its backoff is
// under the control of whoever drives that clock; a dialed node on the wall
// clock.
func (s *dialer) waitRedial(wait time.Duration, onHubClock bool) bool {
	fired := make(chan struct{})
	var stop func() bool
	if onHubClock {
		t := s.n.h.clock.AfterFunc(wait, func() { close(fired) })
		stop = t.Stop
	} else {
		t := time.AfterFunc(wait, func() { close(fired) })
		stop = t.Stop
	}
	select {
	case <-s.ctx.Done():
		stop()
		return false
	case <-fired:
	case <-s.kick:
		stop()
	}
	return true
}

func (s *dialer) dialOnce(d *admin.Dial) error {
	n := s.n
	h := n.h
	cred, ok := h.nodeSecret(n, d.Credential)
	if !ok {
		return fmt.Errorf("secret %q is missing", d.Credential)
	}
	dctx, cancel := context.WithTimeout(s.ctx, h.o.DialTimeout)
	conn, err := dialPinned(dctx, d.URL, d.Pin, h.o.DialLinger, h.o.DialQUICConfig)
	cancel()
	if err != nil {
		return err
	}
	h.logTLSGroup(conn, "dialed node", "node", n.id)
	v := &viewer{h: h, node: n, kind: kindFor(n), synced: make(chan struct{})}
	h.addViewer(v)
	credRaw := cbor.AppendBytes(nil, cred)
	if utf8.Valid(cred) {
		credRaw = cbor.AppendText(nil, string(cred))
	}
	cfg := session.Config{
		Schema:  h.viewFor(v),
		Handler: &sessHandler{h: h, v: v},
		Auth:    &wire.Auth{Scheme: "link", Credentials: credRaw},
		OnPeerSchemaUpdate: func(ctx context.Context, ss *session.Session, u *session.PeerSchemaUpdate) error {
			return h.nodeSchemaUpdate(v, u)
		},
	}
	h.sessionConfig(&cfg)
	sess, err := session.NewClient(s.ctx, conn, cfg)
	if err != nil {
		close(v.synced)
		h.removeViewer(v)
		return err
	}
	v.setSession(sess)
	s.setSession(sess)
	v.refresh()
	close(v.synced)
	l := &link{n: n, sess: sess, v: v, kind: linkDial}
	h.attach(n, l)
	select {
	case <-sess.Done():
	case <-s.ctx.Done():
		if !h.closing() {
			// Reconfigured or removed: ended at once (sparrow.hub.node_links); stopLink has
			// normally done so already.
			sess.Close(endLinkCode(linkDial), "node link stopped by the hub")
		}
		// At shutdown Close has sent GoAway and waits for the session.
		select {
		case <-sess.Done():
		case <-time.After(h.o.ShutdownSessionWait):
			sess.Close(status.GoingAway, "node link stopped by the hub")
		}
	}
	return sess.Err()
}

// PinFor returns the SHA-256 of a certificate's SubjectPublicKeyInfo, the
// pin of a dialed node (sparrow.hub_admin.document).
func PinFor(cert *x509.Certificate) []byte {
	sum := sha256.Sum256(cert.RawSubjectPublicKeyInfo)
	return sum[:]
}

func pinVerifier(pin []byte) func(cs tls.ConnectionState) error {
	return func(cs tls.ConnectionState) error {
		if len(cs.PeerCertificates) == 0 {
			return errors.New("hub: the node presented no certificate")
		}
		if subtle.ConstantTimeCompare(PinFor(cs.PeerCertificates[0]), pin) != 1 {
			return errors.New("hub: the node's public key does not match the configured pin")
		}
		return nil
	}
}

// dialPinned connects to a node and verifies its SPKI pin.
func dialPinned(ctx context.Context, url string, pin []byte, linger time.Duration, qc *quic.Config) (transport.Conn, error) {
	return dialSession(ctx, url, &tls.Config{InsecureSkipVerify: true, VerifyConnection: pinVerifier(pin), NextProtos: nil}, linger, qc)
}

// dialSession opens a session endpoint: WebTransport for https, WebSocket for
// wss, with the TLS configuration given (nil checks the system roots).
func dialSession(ctx context.Context, url string, tc *tls.Config, linger time.Duration, qc *quic.Config) (transport.Conn, error) {
	switch {
	case strings.HasPrefix(url, "https://"):
		return webtransport.Dial(ctx, url, &webtransport.DialOptions{TLSConfig: tc, Linger: linger, QUICConfig: qc})
	case strings.HasPrefix(url, "wss://"):
		var hc *http.Client
		if tc != nil {
			hc = &http.Client{Transport: &http.Transport{TLSClientConfig: tc, ForceAttemptHTTP2: false}}
		}
		return websocket.Dial(ctx, url, &websocket.DialOptions{HTTPClient: hc})
	}
	return nil, fmt.Errorf("hub: cannot dial %q", url)
}
