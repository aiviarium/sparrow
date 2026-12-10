package hub

import (
	"bytes"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/interfacesiface"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/nodesiface"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

type viewKind int

const (
	viewClient viewKind = iota
	viewNode
	viewPeer
)

// viewer is one session the hub publishes a schema to: a client, a node or
// a peer hub (sparrow.hub.composition).
type viewer struct {
	h     *Hub
	kind  viewKind
	actor Actor // a client's principal
	node  *node // a node or peer session
	link  *link

	mu     sync.Mutex // serializes schema updates of this session
	smu    sync.Mutex
	sess   *session.Session
	expiry []session.Timer // the AuthStatus warning and the end (sparrow.session.control)
	// hsDone, for a session ServeConn accepts, is closed once its
	// handshake has finished (sess is set if it succeeded).
	hsDone chan struct{}
	// synced is closed once sess is set and the post-handshake refresh
	// has published any schema changes since Welcome / config schema.
	synced chan struct{}

	// initQuarantined holds the quarantined facets computed at Hello for a
	// dial-in node before attach runs; cleared once attached.
	initQuarantined []admin.QuarantinedFacet
	attached        bool
}

func (v *viewer) setInitQuarantined(q []admin.QuarantinedFacet) {
	v.smu.Lock()
	v.initQuarantined = append([]admin.QuarantinedFacet(nil), q...)
	v.smu.Unlock()
}

func (v *viewer) setAttached() {
	v.smu.Lock()
	v.attached = true
	v.initQuarantined = nil
	v.smu.Unlock()
}

// quarantinedLocked returns the quarantined facets for v's node, either the
// node's current quarantine state once attached or the Hello check result
// before attach runs. Caller holds h.mu.
func (v *viewer) quarantinedLocked() []admin.QuarantinedFacet {
	if v.node == nil {
		return nil
	}
	v.smu.Lock()
	attached := v.attached
	initQ := v.initQuarantined
	v.smu.Unlock()
	if attached {
		return v.node.quarantined
	}
	return initQ
}

func (v *viewer) stopExpiry() {
	v.smu.Lock()
	defer v.smu.Unlock()
	for _, t := range v.expiry {
		t.Stop()
	}
	v.expiry = nil
}

func kindFor(n *node) viewKind {
	if n.cfg.IsPeer() {
		return viewPeer
	}
	return viewNode
}

func (v *viewer) session() *session.Session {
	v.smu.Lock()
	defer v.smu.Unlock()
	return v.sess
}

func (v *viewer) setSession(s *session.Session) {
	v.smu.Lock()
	v.sess = s
	v.smu.Unlock()
}

// visibility is the actor whose visible() decides the session's schema: a
// client's principal, or node:<id> for nodes and peers (sparrow.hub.composition and sparrow.hub.federation).
func (v *viewer) visibility() Actor {
	if v.node != nil {
		return Actor{Principal: names.NodePrincipal(v.node.id)}
	}
	return v.clientActor()
}

// clientActor returns a client session's actor (AuthRefresh may update
// its groups and expiry).
func (v *viewer) clientActor() Actor {
	v.smu.Lock()
	defer v.smu.Unlock()
	return v.actor
}

func (h *Hub) addViewer(v *viewer) {
	h.mu.Lock()
	h.viewers[v] = struct{}{}
	h.mu.Unlock()
}

// addOpenViewer adds v unless the hub is shutting down: Close then sees
// every session whose handshake got this far.
func (h *Hub) addOpenViewer(v *viewer) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return false
	}
	h.viewers[v] = struct{}{}
	return true
}

func (h *Hub) removeViewer(v *viewer) {
	h.mu.Lock()
	delete(h.viewers, v)
	h.mu.Unlock()
}

func (h *Hub) viewerListLocked() []*viewer {
	vs := make([]*viewer, 0, len(h.viewers))
	for v := range h.viewers {
		vs = append(vs, v)
	}
	return vs
}

// listedFacet is a facet as the hub lists it: hub facet ID and listed name.
type listedFacet struct {
	ref FacetRef
	def *schema.Facet // with the hub ID and listed name
	// verified is set when the facet's implements claim was checked.
	verified bool
}

// hubFacetsLocked returns the hub's own facets.
func (h *Hub) hubFacetsLocked() []listedFacet {
	if h.ownFacets == nil {
		af := adminiface.Facet(h.adminID)
		_ = af.Seal()
		h.ownFacets = append(h.ownFacets, listedFacet{ref: FacetRef{ID: h.adminID, Name: af.Name, Def: af}, def: af, verified: true})
		for _, id := range sortedSliceIDs(h.slices) {
			sf := adminiface.SliceFacet(h.slices[id].facetID, id)
			_ = sf.Seal()
			h.ownFacets = append(h.ownFacets, listedFacet{ref: FacetRef{ID: sf.ID, Name: sf.Name, Def: sf}, def: sf, verified: true})
		}
		xf := interfacesiface.Facet(h.ifacesID)
		_ = xf.Seal()
		h.ownFacets = append(h.ownFacets, listedFacet{ref: FacetRef{ID: h.ifacesID, Name: xf.Name, Def: xf}, def: xf, verified: true})
		nf := nodesiface.Facet(h.nodesID)
		_ = nf.Seal()
		h.ownFacets = append(h.ownFacets, listedFacet{ref: FacetRef{ID: h.nodesID, Name: nf.Name, Def: nf}, def: nf, verified: true})
		vf := viewsiface.Facet(h.viewsID)
		_ = vf.Seal()
		h.ownFacets = append(h.ownFacets, listedFacet{ref: FacetRef{ID: h.viewsID, Name: vf.Name, Def: vf}, def: vf, verified: true})
		wf := assets.Facet(h.assetsID)
		_ = wf.Seal()
		h.ownFacets = append(h.ownFacets, listedFacet{ref: FacetRef{ID: h.assetsID, Name: wf.Name, Def: wf}, def: wf, verified: true})
		if h.enr != nil {
			ef := h.enr.def.Clone()
			ef.ID = h.enrollID
			_ = ef.Seal()
			h.ownFacets = append(h.ownFacets, listedFacet{ref: FacetRef{ID: h.enrollID, Name: ef.Name, Def: ef}, def: ef, verified: true})
		}
	}
	return h.ownFacets
}

// sealed returns f's definition sealed (schema.Facet.Seal): f itself if
// it is, else a sealed copy.
func sealed(f *schema.Facet) *schema.Facet {
	c := f.Canonical() // a sealed facet's is a copy that shares its definition
	if err := c.Seal(); err != nil {
		return f.Clone()
	}
	return c
}

// nodeFacetsLocked returns the facets a node lists: its last known facets
// (sparrow.hub.offline) as hub facets. A definition is the one in the table's history,
// which is sealed and never modified once recorded (commitNodeFacetsLocked
// records a new one), so it is shared, not copied: callers must not modify
// it. A peer's facets, which are listed under another name, are copies
// that share their definitions.
func (h *Hub) nodeFacetsLocked(n *node) []listedFacet {
	out := make([]listedFacet, 0, len(n.listed))
	for _, id := range n.listed {
		f := h.tab.history[id]
		if f == nil {
			continue
		}
		name := f.Name
		def := f
		if n.imported() {
			name = names.Imported(n.id, f.Name)
			c := *f
			if !c.Sealed() {
				c = *f.Clone()
			}
			c.Name = name
			def = &c
		}
		out = append(out, listedFacet{ref: FacetRef{ID: id, Name: name, Node: n.id, Imported: n.imported(), Def: def}, def: def,
			verified: def.Implements != nil && h.docs.lookup(def.Implements) != nil})
	}
	return out
}

// facetLocked finds a listed facet by hub facet ID (any node, enabled or
// not) and its node.
func (h *Hub) facetLocked(id uint64) (*listedFacet, *node) {
	for _, f := range h.hubFacetsLocked() {
		if f.ref.ID == id {
			f := f
			return &f, nil
		}
	}
	for _, n := range h.nodes {
		for _, x := range n.listed {
			if x == id {
				for _, f := range h.nodeFacetsLocked(n) {
					if f.ref.ID == id {
						f := f
						return &f, n
					}
				}
			}
		}
	}
	return nil, nil
}

// view is a composed schema, shared by every session with the same view
// key (viewer.key): the same kind, the same acting principal and groups,
// and the same own node.
type view struct {
	v    *viewer // whom it is for: a snapshot of the first session's kind, actor and node
	once sync.Once
	sc   *schema.Schema
	hash []byte
	err  error
}

// keyLocked identifies the sessions that get the same view. Caller holds h.mu.
func (v *viewer) keyLocked() string {
	who := v.visibility()
	own := ""
	if v.node != nil {
		own = v.node.id
	}
	groups := append([]string(nil), who.Groups...)
	sort.Strings(groups)
	var qb strings.Builder
	for _, q := range v.quarantinedLocked() {
		qb.WriteByte('\x00')
		qb.WriteString(q.Facet)
		qb.WriteByte('=')
		qb.WriteString(q.Reason)
	}
	return fmt.Sprintf("%d\x00%s\x00%s\x00%s%s", v.kind, own, who.Principal, strings.Join(groups, "\x00"), qb.String())
}

// viewFor returns the schema of one session (sparrow.hub.composition), composed once for
// every session with the same view key until something it depends on
// changes (invalidateViewsLocked, and nodeChangedLocked for a node's
// facets). The result is shared: callers must not modify it.
func (h *Hub) viewFor(v *viewer) *schema.Schema {
	vw := h.viewOf(v)
	return vw.sc
}

func (h *Hub) viewOf(v *viewer) *view {
	snap := &viewer{h: h, kind: v.kind, actor: v.clientActor(), node: v.node}
	h.mu.Lock()
	if v.node != nil {
		snap.initQuarantined = append([]admin.QuarantinedFacet(nil), v.quarantinedLocked()...)
	}
	k := snap.keyLocked()
	vw := h.views[k]
	if vw == nil {
		vw = &view{v: snap}
		h.views[k] = vw
	}
	h.mu.Unlock()
	vw.once.Do(func() {
		h.mu.Lock()
		vw.sc = h.viewForLocked(vw.v)
		h.mu.Unlock()
		vw.hash, vw.err = vw.sc.Hash()
	})
	return vw
}

func (h *Hub) dropNodeViewsLocked(n *node) {
	h.statusChangedLocked()
	for k, vw := range h.views {
		if vw.v.node == n {
			delete(h.views, k)
		}
	}
}

// invalidateViewsLocked forgets every composed view, after a change that
// may affect any of them: a new document, a policy change.
func (h *Hub) invalidateViewsLocked() {
	h.statusChangedLocked()
	h.views = map[string]*view{}
}

// decideFor returns the decider narrowed to one actor.
func (h *Hub) decideFor(who Actor) *decider {
	return h.decide.For(who)
}

// viewForLocked composes the schema of one session (sparrow.hub.composition): the hub's own
// facets and every node facet visible to the session's principal, without
// the session's own facets (a node's) and without imported facets for a
// peer (sparrow.hub.federation: no re-export), plus the sparrow.defaults annotation. Every
// facet is sealed and shares its definition with the table's.
func (h *Hub) viewForLocked(v *viewer) *schema.Schema {
	h.nComposed.Add(1)
	who := v.visibility()
	pol := h.decideFor(who)
	var fs []listedFacet
	for _, f := range h.hubFacetsLocked() {
		if v.kind == viewPeer && strings.HasPrefix(f.ref.Name, hubFacetPrefix) {
			continue // never exported to a peer (sparrow.hub.federation)
		}
		if f.ref.Name == assets.FacetName && v.kind != viewPeer {
			continue // listed on a peer link alone (sparrow.assets.links.link_facet)
		}
		if pol.Visible(who, f.ref) && !h.o.hideOwn[f.ref.Name] {
			fs = append(fs, f)
		}
	}
	for _, id := range sortedNodeIDs(h.nodes) {
		n := h.nodes[id]
		if !h.mayListLocked(v, n) {
			continue
		}
		for _, f := range h.nodeFacetsLocked(n) {
			if pol.Visible(who, f.ref) {
				fs = append(fs, f)
			}
		}
	}
	sort.Slice(fs, func(i, j int) bool { return fs[i].ref.ID < fs[j].ref.ID })
	sc := &schema.Schema{Format: schema.Format, Name: h.o.SchemaName, Version: h.o.SchemaVersion,
		Facets: make([]schema.Facet, 0, len(fs)), Annotations: schema.Annotations{}}
	for _, f := range fs {
		sc.Facets = append(sc.Facets, *f.def) // shares the sealed definition
	}
	if d := h.defaultsLocked(fs); d != nil {
		sc.Annotations[DefaultsAnnotation] = d
	}
	if n := h.interfaceNamesLocked(fs); n != nil {
		sc.Annotations[InterfacesAnnotation] = n
	}
	if v.kind == viewPeer {
		if d := h.interfaceDocumentsLocked(fs); d != nil {
			sc.Annotations[schema.InterfaceDocumentsAnnotation] = d
		}
	}
	if q := v.quarantinedLocked(); len(q) > 0 {
		sc.Annotations[session.QuarantinedAnnotation] = quarantinedAnnotation(q)
	}
	return sc
}

// mayListLocked reports whether node n's facets may appear in v's view at
// all: n is enabled, is not v's own node, and does not import its facets
// (from a peer or over a mount) when v is a peer (sparrow.hub.federation: no re-export).
func (h *Hub) mayListLocked(v *viewer, n *node) bool {
	if !n.cfg.IsEnabled() || (v.node != nil && v.node.id == n.id) {
		return false
	}
	return v.kind != viewPeer || !n.imported()
}

// nodeChangedLocked handles a change of node n's listed facets from old
// to its current ones: it forgets the views that saw either and returns
// the sessions that have them, the only ones whose schema can change.
func (h *Hub) nodeChangedLocked(n *node, old []listedFacet) []*viewer {
	cur := h.nodeFacetsLocked(n)
	h.statusChangedLocked()
	seen := map[string]bool{}
	sees := func(v *viewer) bool {
		if !h.mayListLocked(v, n) {
			return false
		}
		who := v.visibility()
		pol := h.decideFor(who)
		for _, fs := range [][]listedFacet{old, cur} {
			for _, f := range fs {
				if pol.Visible(who, f.ref) {
					return true
				}
			}
		}
		return false
	}
	for k, vw := range h.views {
		s := sees(vw.v)
		seen[k] = s
		if s {
			delete(h.views, k)
		}
	}
	var out []*viewer
	for v := range h.viewers {
		k := v.keyLocked()
		s, ok := seen[k]
		if !ok {
			s = sees(v)
			seen[k] = s
		}
		if s {
			out = append(out, v)
		}
	}
	return out
}

// DefaultsAnnotation is the top-level schema annotation naming the default
// implementation of each interface (sparrow.hub.composition).
const DefaultsAnnotation = "sparrow.defaults"

// defaultsLocked builds sparrow.defaults: for every interface with at
// least one visible, verified implementation, the preferred facet of the
// document's defaults when it is among them, else the lowest facet ID.
func (h *Hub) defaultsLocked(fs []listedFacet) cbor.Raw {
	impls := map[string][]listedFacet{}
	for _, f := range fs {
		if f.def.Implements != nil && f.verified {
			impls[string(f.def.Implements)] = append(impls[string(f.def.Implements)], f)
		}
	}
	if len(impls) == 0 {
		return nil
	}
	keys := make([][]byte, 0, len(impls))
	for k := range impls {
		keys = append(keys, []byte(k))
	}
	// Canonical order: byte strings of one length sort bytewise.
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) < len(keys[j])
		}
		return bytes.Compare(keys[i], keys[j]) < 0
	})
	b := cbor.AppendMapHead(nil, len(keys))
	for _, k := range keys {
		cands := impls[string(k)]
		choice := cands[0].ref.ID
		if string(k) == string(adminiface.InterfaceHash()) {
			// sparrow.hub.admin is always the default of its interface; the
			// slice facets are implementations beside it.
			for _, c := range cands {
				if c.ref.Name == adminiface.Name {
					choice = c.ref.ID
				}
			}
		} else if h.cfg != nil && h.cfg.Defaults != nil {
			if pref, ok := h.cfg.Defaults[string(k)]; ok {
				for _, c := range cands {
					if c.ref.Name == pref {
						choice = c.ref.ID
					}
				}
			}
		}
		b = cbor.AppendBytes(b, k)
		b = cbor.AppendUint(b, choice)
	}
	return b
}

// InterfacesAnnotation is the top-level schema annotation naming the
// interfaces the session's facets implement (sparrow.hub.composition), so a client can show
// "name@version" for a facet's implements hash.
const InterfacesAnnotation = "sparrow.interfaces"

// interfaceNamesLocked builds sparrow.interfaces: for every interface a
// visible facet claims and the hub holds a document for, its hash mapped to
// [name, version]. Only interfaces the session can already see are named.
func (h *Hub) interfaceNamesLocked(fs []listedFacet) cbor.Raw {
	seen := map[string]bool{}
	var keys [][]byte
	for _, f := range fs {
		k := f.def.Implements
		if k == nil || seen[string(k)] {
			continue
		}
		if h.docs.lookup(k) == nil {
			continue
		}
		seen[string(k)] = true
		keys = append(keys, k)
	}
	if len(keys) == 0 {
		return nil
	}
	sort.Slice(keys, func(i, j int) bool {
		if len(keys[i]) != len(keys[j]) {
			return len(keys[i]) < len(keys[j])
		}
		return bytes.Compare(keys[i], keys[j]) < 0
	})
	b := cbor.AppendMapHead(nil, len(keys))
	for _, k := range keys {
		i := h.docs.lookup(k)
		b = cbor.AppendBytes(b, k)
		b = cbor.AppendArrayHead(b, 2)
		b = cbor.AppendText(b, i.Name)
		b = cbor.AppendText(b, i.Version)
	}
	return b
}

// interfaceDocumentsLocked builds sparrow.interfaceDocuments for a peer: the
// documents of the interfaces its facets claim, so a peer that never saw an
// interface can still verify a claim to it. Nil when no listed facet claims
// a held document.
func (h *Hub) interfaceDocumentsLocked(fs []listedFacet) cbor.Raw {
	seen := map[string]bool{}
	var docs []*schema.Interface
	for _, f := range fs {
		k := f.def.Implements
		if k == nil || seen[string(k)] {
			continue
		}
		seen[string(k)] = true
		if i := h.docs.lookup(k); i != nil {
			docs = append(docs, i)
		}
	}
	if len(docs) == 0 {
		return nil
	}
	raw, err := schema.EncodeInterfaceDocuments(docs)
	if err != nil {
		h.log.Error("cannot encode interface documents", "err", err)
		return nil
	}
	return raw
}

func quarantinedAnnotation(qs []admin.QuarantinedFacet) cbor.Raw {
	if len(qs) == 0 {
		return nil
	}
	keys := make([]string, len(qs))
	byName := make(map[string]string, len(qs))
	for i, q := range qs {
		keys[i] = q.Facet
		byName[q.Facet] = q.Reason
	}
	cbor.SortTextKeys(keys)
	b := cbor.AppendMapHead(nil, len(keys))
	for _, k := range keys {
		b = cbor.AppendText(b, k)
		b = cbor.AppendText(b, byName[k])
	}
	return b
}

// refresh sends the session its current view if it changed.
func (v *viewer) refresh() {
	v.mu.Lock()
	defer v.mu.Unlock()
	s := v.session()
	if s == nil {
		return
	}
	select {
	case <-s.Done():
		return
	default:
	}
	cur := s.LocalSchema()
	if cur == nil {
		return
	}
	vw := v.h.viewOf(v)
	want, wh, err := vw.sc, vw.hash, vw.err
	if err != nil {
		v.h.log.Error("composed schema has no hash", "err", err)
		return
	}
	ch, _ := cur.Hash()
	if bytes.Equal(wh, ch) {
		return
	}
	if _, err := s.UpdateSchema(want, session.SchemaUpdateOptions{NoAckTimeout: true}); err != nil {
		v.h.log.Warn("schema update failed", "err", err)
		// A view the session cannot take (it would break a rule of sparrow.schema.canonical_form
		// for this session): close it, so the next one starts fresh.
		s.Close(statusSchemaMismatch, "cannot update the schema: "+err.Error())
		return
	}
	v.h.nUpdated.Add(1)
}

// refreshAll sends every session whose view changed a SchemaUpdate without
// waiting for downstream acknowledgements (sparrow.hub.composition). Views are composed once
// per view key.
func (h *Hub) refreshAll() {
	h.mu.Lock()
	vs := h.viewerListLocked()
	h.mu.Unlock()
	h.refreshViewers(vs)
}

// refreshViewers is refreshAll for some sessions.
func (h *Hub) refreshViewers(vs []*viewer) {
	var wg sync.WaitGroup
	for _, v := range vs {
		wg.Add(1)
		go func(v *viewer) {
			defer wg.Done()
			v.refresh()
		}(v)
	}
	wg.Wait()
}
