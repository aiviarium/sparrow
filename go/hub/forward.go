package hub

import (
	"container/heap"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/wire"
)

// callContext is a context the hub issued for a call it forwarded to a
// node (sparrow.hub.context).
type callContext struct {
	key       string
	link      *link // valid only on the link it was issued on
	actor     Actor // the principal the call acts for
	deadline  time.Time
	expiresAt time.Time
	open      bool
	expired   bool // set under h.mu when grace/deadline ends or hub closes
	endedAt   time.Time
	nested    map[*activeCall]struct{} // calls the node made with it
}

type ctxHeap []*callContext

func (h ctxHeap) Len() int           { return len(h) }
func (h ctxHeap) Less(i, j int) bool { return h[i].expiresAt.Before(h[j].expiresAt) }
func (h ctxHeap) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *ctxHeap) Push(x any)        { *h = append(*h, x.(*callContext)) }
func (h *ctxHeap) Pop() any {
	old := *h
	n := len(old)
	x := old[n-1]
	old[n-1] = nil
	*h = old[:n-1]
	return x
}

// activeCall is a call the hub is handling: authorized for its acting
// principals, forwarded or served by the hub.
type activeCall struct {
	v      *viewer
	actors []Actor
	facet  uint64
	method *schema.Method
	in     *session.ServerCall
	out    *session.ClientCall // nil for a call the hub serves itself
	link   *link               // the node link out runs on
	ctx    *callContext        // the context it carries, if any
	once   sync.Once
}

// end finishes both calls with code: Error toward the caller and Cancel
// toward the node (sparrow.hub.authorization and sparrow.hub.context).
func (a *activeCall) end(code status.Code, msg string) {
	a.once.Do(func() {
		_ = a.in.Fail(&session.Error{Code: code, Message: msg})
		if a.out != nil {
			_ = a.out.Cancel(code)
		}
	})
}

// sessHandler serves every call a session makes to the hub (sparrow.hub.authorization and sparrow.hub.forwarding).
type sessHandler struct {
	h *Hub
	v *viewer
}

func (sh *sessHandler) ServeCall(ctx context.Context, c *session.ServerCall) {
	h, v := sh.h, sh.v
	start := time.Now()
	deny := func(code status.Code, msg string) {
		if !c.Notification() {
			_ = c.Fail(&session.Error{Code: code, Message: msg})
		}
	}
	if v.synced != nil {
		select {
		case <-v.synced:
		case <-ctx.Done():
			deny(session.Code(ctx.Err()), ctx.Err().Error())
			return
		}
	}
	actors, cc, err := h.actingPrincipals(v, c)
	if err != nil {
		deny(status.PermissionDenied, err.Error())
		return
	}
	lf, n, code, msg := h.authorizeCall(c.FacetID(), c.MethodID(), c.Method(), actors)
	if code != status.OK {
		deny(code, msg)
		return
	}
	if !c.Notification() {
		if s := c.Session(); s != nil && s.NeedsFacetAck(c.FacetID()) {
			if err := s.WaitFacetAck(ctx, c.FacetID()); err != nil {
				deny(session.Code(err), err.Error())
				return
			}
			// Re-check facet presence and policy in case they changed while waiting.
			lf, n, code, msg = h.authorizeCall(c.FacetID(), c.MethodID(), c.Method(), actors)
			if code != status.OK {
				deny(code, msg)
				return
			}
		}
	}
	if n == nil {
		if v.kind == viewPeer && strings.HasPrefix(lf.ref.Name, hubFacetPrefix) {
			// The hub's own sparrow.hub.* facets are never exported to a
			// peer (sparrow.hub.federation).
			deny(status.PermissionDenied, "a peer hub may not call "+lf.ref.Name+" (sparrow.hub.federation)")
			return
		}
		h.serveOwn(ctx, v, c, actors, cc, lf)
		return
	}
	if n.imported() && viaPeer(actors) {
		// A call that arrived from a peer, or that a node makes with the
		// context of one, never goes on to another peer or over a mount
		// (sparrow.hub.federation, no_peer_chains).
		deny(status.PermissionDenied, "a call that arrived from a peer hub is not forwarded to another peer hub or over a mount (sparrow.hub.federation)")
		return
	}
	if c.Notification() {
		h.forwardNotification(v, c, actors, n, lf)
		return
	}
	h.forward(ctx, start, v, c, actors, cc, n, lf)
}

func (h *Hub) authorizeCall(facetID, methodID uint64, method *schema.Method, actors []Actor) (*listedFacet, *node, status.Code, string) {
	h.mu.Lock()
	lf, n := h.facetLocked(facetID)
	pol := h.decide
	h.mu.Unlock()
	if lf == nil || method == nil {
		return nil, nil, status.Unimplemented, fmt.Sprintf("facet %d is not listed", facetID)
	}
	for _, a := range actors {
		if !pol.Visible(a, lf.ref) || !pol.Allowed(a, lf.ref, method) {
			return nil, nil, status.PermissionDenied, fmt.Sprintf("%s may not call %s method %d", a.Principal, lf.ref.Name, methodID)
		}
	}
	return lf, n, status.OK, ""
}

// actingPrincipals returns the principals a call acts for (sparrow.hub.authorization), and the
// context it carries if it came from a node with a valid one. The hub
// derives them only from the link and from contexts it issued.
func (h *Hub) actingPrincipals(v *viewer, c *session.ServerCall) ([]Actor, *callContext, error) {
	switch v.kind {
	case viewClient:
		return []Actor{v.clientActor()}, nil, nil
	case viewNode:
		self := Actor{Principal: names.NodePrincipal(v.node.id)}
		raw, ok := c.CallContext()
		if !ok {
			if _, has := c.Metadata()[wire.SigilKey(wire.KeyContext)]; has {
				return nil, nil, errors.New("malformed context")
			}
			return []Actor{self}, nil, nil
		}
		h.mu.Lock()
		cc := h.contexts[string(raw)]
		valid := cc != nil && cc.link == v.link && h.contextValidLocked(cc)
		h.mu.Unlock()
		if !valid {
			// Never a fallback to the node's own principal (sparrow.hub.context).
			return nil, nil, errors.New("unknown or expired call context")
		}
		return []Actor{self, cc.actor}, cc, nil
	case viewPeer:
		peer := v.node.id
		if _, has := c.Metadata()[wire.SigilKey(wire.KeyContext)]; has {
			// Contexts are issued per node link; a peer never carries one
			// (sparrow.hub.federation).
			return nil, nil, errors.New("a call from a peer hub may not carry a context (sparrow.hub.federation)")
		}
		p, named, err := c.Metadata().Principal()
		if err != nil {
			return nil, nil, errors.New("malformed principal")
		}
		var groups []string
		if named {
			// Groups that cannot be read count for nothing, as groups
			// that do not apply do.
			groups, _, _ = c.Metadata().Groups()
		}
		actors, err := peerActors(h.trusted, peer, p, named, groups)
		return actors, nil, err
	}
	return nil, nil, errors.New("unknown session")
}

// peerActors returns the principals a call from the peer hub peer acts for
// (sparrow.hub.federation): node:<peer> as the ceiling, and, if the call names a
// principal p, the principal itself with those of the named groups that
// carry its issuer ID when p is a recognized identity (a person of one of
// the trusted issuers, or a key), else the guest peer:<peer>/<p> with no
// groups. A principal that already starts with "peer:", or is no principal,
// is refused.
func peerActors(trusted map[string]struct{}, peer, p string, named bool, groups []string) ([]Actor, error) {
	self := Actor{Principal: names.NodePrincipal(peer), ViaPeer: true}
	if !named {
		return []Actor{self}, nil
	}
	if strings.HasPrefix(p, "peer:") || !names.IsPrincipal(p) {
		return nil, fmt.Errorf("a peer may not act for %q (sparrow.hub.federation)", p)
	}
	if strings.HasPrefix(p, "key:") {
		return []Actor{self, {Principal: p, ViaPeer: true}}, nil
	}
	if issuer, ok := names.IssuerOf(p); ok && strings.HasPrefix(p, "user:") {
		if _, t := trusted[issuer]; t {
			var kept []string
			for _, g := range groups {
				if gi, ok := names.IssuerOf(g); ok && gi == issuer && strings.HasPrefix(g, "group:") {
					kept = append(kept, g)
				}
			}
			return []Actor{self, {Principal: p, Groups: kept, ViaPeer: true}}, nil
		}
	}
	guest, _ := names.PeerPrincipal(peer, p)
	return []Actor{self, {Principal: guest, ViaPeer: true}}, nil
}

// PeerActingPrincipals returns the acting principals of a call from the peer
// hub peer that names principal (if named) and groups, for a hub that
// trusts the issuers with these issuer IDs, and whether the call is allowed
// at all. The conformance vectors use it.
func PeerActingPrincipals(trustedIssuers []string, peer string, named bool, principal string, groups []string) ([]Actor, bool) {
	t := map[string]struct{}{}
	for _, id := range trustedIssuers {
		t[id] = struct{}{}
	}
	a, err := peerActors(t, peer, principal, named, groups)
	return a, err == nil
}

// viaPeer reports whether any of a call's acting principals arrived over a
// peer link (sparrow.hub.federation: no peer chains).
func viaPeer(actors []Actor) bool {
	for _, a := range actors {
		if a.ViaPeer {
			return true
		}
	}
	return false
}

func (h *Hub) contextValidLocked(cc *callContext) bool {
	if cc.expired {
		return false
	}
	now := h.clock.Now()
	if !cc.deadline.IsZero() && !now.Before(cc.deadline) {
		return false
	}
	return cc.open || now.Before(cc.endedAt.Add(h.o.ContextGrace))
}

// forwardActor is the principal a forwarded call acts for (the principal
// key the hub sets, sparrow.hub.context): the context's principal for a node with a
// context, the named peer principal for a peer hub, otherwise the caller
// itself. actingPrincipals puts it last.
func forwardActor(actors []Actor) Actor { return actors[len(actors)-1] }

func (h *Hub) track(a *activeCall) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if a.ctx != nil && !h.contextValidLocked(a.ctx) {
		a.ctx.expired = true
		return false
	}
	h.calls[a] = struct{}{}
	if a.ctx != nil {
		a.ctx.nested[a] = struct{}{}
	}
	return true
}

func (h *Hub) untrack(a *activeCall) {
	h.mu.Lock()
	delete(h.calls, a)
	if a.ctx != nil && a.ctx.nested != nil {
		delete(a.ctx.nested, a)
	}
	h.mu.Unlock()
}

// serveOwn serves a call to one of the hub's own facets.
func (h *Hub) serveOwn(ctx context.Context, v *viewer, c *session.ServerCall, actors []Actor, cc *callContext, lf *listedFacet) {
	switch lf.ref.Name {
	case schema.WebFacetName:
		if c.MethodID() == 0 {
			h.moduleRejected(actors[0].Principal, c)
		}
		return
	}
	if lf.ref.Name == interfacesiface.FacetName {
		h.ifacesH.ServeCall(ctx, c)
		return
	}
	if lf.ref.Name == nodesiface.FacetName {
		h.serveNodes(ctx, v, c)
		return
	}
	handler := h.admH
	if strings.HasPrefix(lf.ref.Name, adminiface.SliceFacetPrefix) {
		if handler = h.sliceHandler(lf.ref.Name); handler == nil {
			_ = c.Fail(&session.Error{Code: status.Unimplemented, Message: "the slice was removed"})
			return
		}
	}
	a := &activeCall{v: v, actors: actors, facet: lf.ref.ID, method: c.Method(), in: c, ctx: cc}
	if !h.track(a) {
		a.end(status.PermissionDenied, "the call context expired")
		return
	}
	defer h.untrack(a)
	if lf.ref.Name == EnrollFacetName && h.enrH != nil {
		h.enrH.ServeCall(context.WithValue(ctx, actorsKey{}, actors), c)
		return
	}
	handler.ServeCall(ctx, c)
}

// moduleRejected handles the moduleRejected notification of facet 1
// (sparrow.web.modules): [id, version, reason], logged and passed to
// Options.OnModuleRejected. Anything else is dropped like a malformed
// notification.
func (h *Hub) moduleRejected(principal string, c *session.ServerCall) {
	in, err := c.Input()
	list, ok := in.([]any)
	if err != nil || !ok || len(list) != 3 {
		h.log.Debug("malformed moduleRejected dropped", "principal", principal)
		return
	}
	var s [3]string
	for i, v := range list {
		if s[i], ok = v.(string); !ok {
			h.log.Debug("malformed moduleRejected dropped", "principal", principal)
			return
		}
	}
	h.mu.Lock()
	h.rejections++
	h.mu.Unlock()
	h.log.Warn("a client rejected a module", "principal", principal, "module", s[0], "version", s[1], "reason", s[2])
	if f := h.o.OnModuleRejected; f != nil {
		f(principal, s[0], s[1], s[2])
	}
}

// forward forwards a call to the node that owns the facet (sparrow.hub.forwarding).
func (h *Hub) forward(ctx context.Context, start time.Time, v *viewer, c *session.ServerCall, actors []Actor, cc *callContext, n *node, lf *listedFacet) {
	fail := func(code status.Code, msg string) { _ = c.Fail(&session.Error{Code: code, Message: msg}) }
	deadline, hasDeadline := c.Deadline()
	wait := h.o.ConnectTimeout
	if hasDeadline {
		if left := time.Until(deadline); left < wait {
			wait = left
		}
	}
	l, err := h.waitLink(ctx, n, wait)
	if err != nil {
		if hasDeadline && !time.Now().Before(deadline) {
			fail(status.DeadlineExceeded, "the deadline passed while waiting for the node to connect")
			return
		}
		if e, ok := err.(*session.Error); ok && e.Code == status.Unimplemented {
			fail(status.Unimplemented, e.Message) // removed or disabled meanwhile (sparrow.hub.offline)
			return
		}
		fail(status.Unavailable, err.Error())
		return
	}
	local, ok := l.localID(lf.ref.ID)
	if !ok {
		fail(status.Unimplemented, fmt.Sprintf("node %s no longer publishes %s", n.id, lf.ref.Name))
		return
	}
	md := c.Metadata().Clone()
	for _, k := range []uint64{wire.KeyDeadline, wire.KeyCredit, wire.KeyContext, wire.KeyPrincipal, wire.KeyGroups} {
		md.Delete(wire.SigilKey(k))
	}
	act := forwardActor(actors)
	nc := &callContext{link: l, actor: act, open: true, nested: map[*activeCall]struct{}{}}
	if hasDeadline {
		// Lowered by the time already spent, including any wait for the
		// node (sparrow.hub.forwarding and sparrow.hub.offline).
		left := time.Until(deadline)
		if left <= 0 {
			fail(status.DeadlineExceeded, "deadline exceeded")
			return
		}
		ms := uint64(left.Milliseconds())
		if ms == 0 {
			ms = 1
		}
		md.SetDeadline(ms)
		nc.deadline = h.clock.Now().Add(left)
	}
	md.SetCredit(c.CallerCredit())
	// Another hub gets no context: a peer could not use one, and refuses a
	// call that carries one (sparrow.hub.federation), and an upstream acts for the mount's
	// principal alone (mount_forwarding).
	toHub := n.imported()
	toMount := n.mount() != nil
	if !toHub {
		key := make([]byte, 16)
		_, _ = rand.Read(key)
		nc.key = string(key)
		md.SetContext(key)
	}
	h.mu.Lock()
	if cc != nil && !h.contextValidLocked(cc) {
		cc.expired = true
		h.mu.Unlock()
		fail(status.PermissionDenied, "unknown or expired call context")
		return
	}
	if !toHub {
		h.contexts[nc.key] = nc
	}
	h.mu.Unlock()
	if !toMount {
		md.SetPrincipal(act.Principal)
		if len(act.Groups) > 0 && !strings.HasPrefix(act.Principal, "node:") {
			md.SetGroups(act.Groups)
		}
	}
	_ = start
	octx := context.WithoutCancel(ctx)
	// At the node's maxConcurrentCalls the call is refused, not queued
	// (sparrow.hub.node_links).
	out, err := l.sess.OpenRaw(octx, session.ForwardRequest(c, local, md), &session.CallOptions{ManualCredit: true, NoWait: true})
	if err != nil {
		if !toHub {
			h.endContext(nc)
		}
		code := session.Code(err)
		if code != status.MessageTooLarge && code != status.ResourceExhausted {
			code = status.Unavailable
		}
		fail(code, "cannot forward the call: "+err.Error())
		return
	}
	a := &activeCall{v: v, actors: actors, facet: lf.ref.ID, method: c.Method(), in: c, out: out, link: l, ctx: cc}
	if !h.track(a) {
		a.end(status.PermissionDenied, "the call context expired")
		if !toHub {
			h.endContext(nc)
		}
		return
	}
	_ = session.Relay(ctx, c, out)
	h.untrack(a)
	if !toHub {
		h.endContext(nc)
	}
}

// endContext starts the grace period of a context (sparrow.hub.context): it stays valid
// for Options.ContextGrace (2 s), then every call still open that carries
// it is ended by the single context sweeper.
func (h *Hub) endContext(cc *callContext) {
	var nested []*activeCall
	h.mu.Lock()
	now := h.clock.Now()
	cc.open = false
	cc.endedAt = now
	exp := now.Add(h.o.ContextGrace)
	if !cc.deadline.IsZero() && cc.deadline.Before(exp) {
		exp = cc.deadline
	}
	cc.expiresAt = exp
	if h.closed || !exp.After(now) {
		nested = h.expireContextLocked(cc)
	} else {
		heap.Push(&h.ctxHeap, cc)
		h.armCtxSweeperLocked(now)
	}
	h.mu.Unlock()
	for _, a := range nested {
		a.end(status.PermissionDenied, "the call context expired")
	}
}

func (h *Hub) expireContextLocked(cc *callContext) []*activeCall {
	cc.expired = true
	delete(h.contexts, cc.key)
	if len(cc.nested) == 0 {
		return nil
	}
	nested := make([]*activeCall, 0, len(cc.nested))
	for a := range cc.nested {
		nested = append(nested, a)
	}
	cc.nested = nil
	return nested
}

func (h *Hub) armCtxSweeperLocked(now time.Time) {
	if h.closed || len(h.ctxHeap) == 0 {
		if h.ctxTimer != nil {
			h.ctxTimer.Stop()
			h.ctxTimer = nil
			h.ctxNext = time.Time{}
			h.ctxGen++
		}
		return
	}
	earliest := h.ctxHeap[0].expiresAt
	if h.ctxTimer != nil && !earliest.Before(h.ctxNext) {
		return
	}
	if h.ctxTimer != nil {
		h.ctxTimer.Stop()
	}
	delay := earliest.Sub(now)
	if delay < 0 {
		delay = 0
	}
	h.ctxGen++
	gen := h.ctxGen
	h.ctxNext = earliest
	h.ctxTimer = h.clock.AfterFunc(delay, func() { h.sweepContexts(gen) })
}

func (h *Hub) sweepContexts(gen uint64) {
	var nested []*activeCall
	h.mu.Lock()
	if h.closed || gen != h.ctxGen {
		h.mu.Unlock()
		return
	}
	now := h.clock.Now()
	for len(h.ctxHeap) > 0 && !h.ctxHeap[0].expiresAt.After(now) {
		cc := heap.Pop(&h.ctxHeap).(*callContext)
		nested = append(nested, h.expireContextLocked(cc)...)
	}
	h.ctxTimer = nil
	h.ctxNext = time.Time{}
	h.armCtxSweeperLocked(now)
	h.mu.Unlock()
	for _, a := range nested {
		a.end(status.PermissionDenied, "the call context expired")
	}
}

func (h *Hub) stopContextsLocked() {
	if h.ctxTimer != nil {
		h.ctxTimer.Stop()
		h.ctxTimer = nil
		h.ctxNext = time.Time{}
		h.ctxGen++
	}
	for _, cc := range h.contexts {
		cc.expired = true
	}
	h.contexts = map[string]*callContext{}
	h.ctxHeap = nil
}

// forwardNotification relays a notification best-effort (sparrow.hub.forwarding): call ID 0
// on both hops, no context, the principal set.
func (h *Hub) forwardNotification(v *viewer, c *session.ServerCall, actors []Actor, n *node, lf *listedFacet) {
	h.mu.Lock()
	l := n.link
	if l == nil {
		h.dropped++ // best-effort: dropped while the node is not connected
	}
	h.mu.Unlock()
	if l == nil {
		return
	}
	local, ok := l.localID(lf.ref.ID)
	if !ok {
		return
	}
	md := c.Metadata().Clone()
	for _, k := range []uint64{wire.KeyDeadline, wire.KeyCredit, wire.KeyContext, wire.KeyPrincipal, wire.KeyGroups} {
		md.Delete(wire.SigilKey(k))
	}
	if n.mount() == nil {
		act := forwardActor(actors)
		md.SetPrincipal(act.Principal)
		if len(act.Groups) > 0 && !strings.HasPrefix(act.Principal, "node:") {
			md.SetGroups(act.Groups)
		}
	}
	_ = l.sess.NotifyRaw(session.ForwardRequest(c, local, md))
}

// recheckCalls ends every running call that one of its acting principals
// is no longer allowed to make (sparrow.hub.authorization).
func (h *Hub) recheckCalls() {
	h.mu.Lock()
	pol := h.decide
	var bad []*activeCall
	for a := range h.calls {
		if a.out == nil && a.method != nil && !a.method.InputEnds() && !a.method.OutputEnds() {
			// A unary call to the hub's own facet was authorized when it
			// arrived and has no stream to stop: it may be the very call
			// whose effect changed the decision (a commit revoking its own
			// grant), already applied, and ending it would report a change
			// that took effect as permission_denied.
			continue
		}
		lf, _ := h.facetLocked(a.facet)
		ok := lf != nil
		for _, act := range a.actors {
			if !ok {
				break
			}
			ok = pol.Visible(act, lf.ref) && pol.Allowed(act, lf.ref, a.method)
		}
		if !ok {
			bad = append(bad, a)
		}
	}
	h.mu.Unlock()
	for _, a := range bad {
		a.end(status.PermissionDenied, "permission withdrawn")
	}
}

// Stats is a snapshot for tests and metrics.
type Stats struct {
	Sessions    int
	ActiveCalls int
	// ModulesRejected counts moduleRejected notifications (sparrow.web.modules).
	ModulesRejected int
	// NotificationsDropped counts notifications to nodes that were not
	// connected (sparrow.hub.offline).
	NotificationsDropped int
	Contexts             int
	Nodes                map[string]NodeStat
}

// NodeStat describes one node.
type NodeStat struct {
	State     string
	Connected bool
	Listed    []uint64
}

// Stats returns a snapshot.
func (h *Hub) Stats() Stats {
	h.mu.Lock()
	defer h.mu.Unlock()
	st := Stats{Sessions: len(h.viewers), ActiveCalls: len(h.calls), Contexts: len(h.contexts), ModulesRejected: h.rejections, NotificationsDropped: h.dropped, Nodes: map[string]NodeStat{}}
	for id, n := range h.nodes {
		st.Nodes[id] = NodeStat{State: n.state.String(), Connected: n.link != nil, Listed: append([]uint64{}, n.listed...)}
	}
	return st
}

// Sessions returns the hub-side session of every connected peer, sorted by
// principal, for tests.
func (h *Hub) Sessions() map[string][]*session.Session {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := map[string][]*session.Session{}
	for v := range h.viewers {
		if s := v.session(); s != nil {
			p := v.visibility().Principal
			out[p] = append(out[p], s)
		}
	}
	for _, ss := range out {
		sort.Slice(ss, func(i, j int) bool { return string(ss[i].SessionID()) < string(ss[j].SessionID()) })
	}
	return out
}
