package hub

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
)

// slice is a slice of the hub that a controller manages (hub-admin slices):
// a manager over the slice document and the facet that serves it.
type slice struct {
	id      string
	mgr     *admin.Manager
	handler session.Handler
	// facetID is the hub facet ID of sparrow.hub.slice.<id>; 0 while the
	// slice is only kept for a rollback of the hub's document.
	facetID uint64
	// cfg and rev are the document and revision the hub applies, guarded by
	// h.mu.
	cfg     *admin.Config
	rev     uint64
	started bool // the hub has handed it its applier
}

// slicesDir is the directory of the slices' stores in the data directory.
const slicesDir = "slices"

func sliceFacetKey(id string) facetKey {
	return facetKey{node: "", name: adminiface.SliceFacetPrefix + id, major: schema.Major(adminiface.Version)}
}

func sortedSliceIDs(m map[string]*slice) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// sliceStore opens the store of a slice.
func (h *Hub) sliceStore(id string) (*admin.Store, error) {
	return admin.OpenStore(filepath.Join(h.o.Store.Dir(), slicesDir, id))
}

// openSlice opens the manager of a slice from its store: a slice with no
// state starts empty and confirmed at the highest revision it ever had.
func (h *Hub) openSlice(id string) (*slice, error) {
	st, err := h.sliceStore(id)
	if err != nil {
		return nil, err
	}
	mgr, err := admin.NewManager(admin.Options{Store: st, Clock: h.o.Clock, Logger: h.log.With("slice", id),
		Lock: &h.commitMu, Env: func() admin.ValidateEnv { return h.sliceEnv(id) }})
	if err != nil {
		return nil, fmt.Errorf("hub: slice %q: %w", id, err)
	}
	rev, doc, _ := mgr.Applied()
	return &slice{id: id, mgr: mgr, handler: mgr.Handler(), cfg: doc, rev: rev}, nil
}

// discardSlice removes everything of a slice's store but its highest
// revision.
func (h *Hub) discardSlice(id string) {
	st, err := h.sliceStore(id)
	if err == nil {
		err = st.DiscardState()
	}
	if err != nil {
		h.log.Error("cannot discard a removed slice", "slice", id, "err", err)
	}
}

// discardStaleSlices discards the stores of the slices that neither the
// applied hub document nor its rollback target names, except the slices the
// hub keeps for a rollback. h.commitMu is held, or the hub is starting.
func (h *Hub) discardStaleSlices() {
	_, doc, _ := h.adm.Applied()
	keep := map[string]bool{}
	for id := range doc.Slices {
		keep[id] = true
	}
	if t, ok := h.adm.RollbackTarget(); ok {
		for id := range t.Slices {
			keep[id] = true
		}
	}
	dirs, err := h.o.Store.Dirs(slicesDir)
	if err != nil {
		h.log.Error("cannot list the slice stores", "err", err)
		return
	}
	h.mu.Lock()
	for id := range h.retained {
		keep[id] = true
	}
	h.mu.Unlock()
	for _, id := range dirs {
		if !keep[id] {
			h.discardSlice(id)
		}
	}
	h.mu.Lock()
	for id := range h.retained {
		if !keep[id] {
			delete(h.retained, id)
		}
	}
	h.mu.Unlock()
}

// onHubConfirm runs after a revision of the hub's document is confirmed: a
// removed slice that no rollback can bring back is discarded.
func (h *Hub) onHubConfirm(uint64) {
	h.commitMu.Lock()
	defer h.commitMu.Unlock()
	_, doc, _ := h.adm.Applied()
	keep := map[string]bool{}
	for id := range doc.Slices {
		keep[id] = true
	}
	if t, ok := h.adm.RollbackTarget(); ok {
		for id := range t.Slices {
			keep[id] = true
		}
	}
	h.mu.Lock()
	var drop []string
	for id := range h.retained {
		if !keep[id] {
			delete(h.retained, id)
			drop = append(drop, id)
		}
	}
	h.mu.Unlock()
	for _, id := range drop {
		h.discardSlice(id)
	}
	h.discardStaleSlices()
}

// prepareSlices opens the managers of the slices the confirmed hub document
// defines, so that a corrupt slice state stops the hub from starting.
func (h *Hub) prepareSlices() error {
	_, doc, _ := h.adm.Applied()
	for _, id := range sortedKeys(doc.Slices) {
		s, err := h.openSlice(id)
		if err != nil {
			return err
		}
		h.mu.Lock()
		h.addSliceLocked(s)
		h.mu.Unlock()
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// addSliceLocked makes a slice live: it gets its facet.
func (h *Hub) addSliceLocked(s *slice) {
	s.facetID = h.tab.allocate(sliceFacetKey(s.id))
	h.slices[s.id] = s
	h.ownFacets = nil
}

// syncSlices makes the hub's slices those of the applied document: new
// slices start empty, a slice that returns after a removal that was rolled
// back is restored from its store, and a slice that is gone is stopped, its
// facet retired. Slices removed while a revision is pending are kept for its
// rollback. It returns the facet IDs of the facets removed. The caller holds
// h.reconcile.
func (h *Hub) syncSlices(cfg *admin.Config) (gone []uint64) {
	retain := map[string]bool{}
	if t, ok := h.adm.RollbackTarget(); ok {
		for id := range t.Slices {
			retain[id] = true
		}
	}
	h.mu.Lock()
	for _, id := range sortedSliceIDs(h.slices) {
		if _, ok := cfg.Slices[id]; ok {
			continue
		}
		s := h.slices[id]
		delete(h.slices, id)
		h.ownFacets = nil
		s.mgr.Stop()
		h.tab.retireKey(sliceFacetKey(id))
		gone = append(gone, s.facetID)
		if retain[id] {
			s.facetID = 0
			h.retained[id] = s
		}
	}
	prev := h.retained
	h.mu.Unlock()
	for _, id := range sortedKeys(cfg.Slices) {
		h.mu.Lock()
		_, live := h.slices[id]
		old := prev[id]
		h.mu.Unlock()
		if live {
			continue
		}
		if old == nil {
			// A new slice starts empty, at the highest revision it ever had.
			h.discardSlice(id)
		}
		s, err := h.openSlice(id)
		if err != nil {
			h.log.Error("cannot open a slice", "slice", id, "err", err)
			continue
		}
		h.mu.Lock()
		delete(h.retained, id)
		h.addSliceLocked(s)
		h.mu.Unlock()
	}
	return gone
}

// unstartedSlices returns the slices that have not been handed their
// applier yet, and marks them started.
func (h *Hub) unstartedSlices() []*slice {
	h.mu.Lock()
	defer h.mu.Unlock()
	var out []*slice
	for _, id := range sortedSliceIDs(h.slices) {
		if s := h.slices[id]; !s.started {
			s.started = true
			out = append(out, s)
		}
	}
	return out
}

// endFacetCalls ends the running calls on removed facets with
// Error(unimplemented).
func (h *Hub) endFacetCalls(ids []uint64) {
	if len(ids) == 0 {
		return
	}
	h.mu.Lock()
	var calls []*activeCall
	for a := range h.calls {
		for _, id := range ids {
			if a.facet == id {
				calls = append(calls, a)
			}
		}
	}
	h.mu.Unlock()
	for _, a := range calls {
		a.end(status.Unimplemented, "the slice was removed")
	}
}

// sliceApplier applies a slice document to the hub.
type sliceApplier struct {
	h *Hub
	s *slice
}

func (a *sliceApplier) Apply(cfg *admin.Config, rev uint64) {
	h := a.h
	h.reconcile.Lock()
	defer h.reconcile.Unlock()
	h.mu.Lock()
	if h.slices[a.s.id] != a.s {
		h.mu.Unlock()
		return // the slice was removed
	}
	a.s.cfg, a.s.rev = cfg, rev
	h.mu.Unlock()
	h.merge(a.s.id)
}

// sliceHandler returns the handler of a slice's facet.
func (h *Hub) sliceHandler(facet string) session.Handler {
	h.mu.Lock()
	defer h.mu.Unlock()
	if s := h.slices[strings.TrimPrefix(facet, adminiface.SliceFacetPrefix)]; s != nil {
		return s.handler
	}
	return nil
}

// sliceByID finds a live slice or one kept for a rollback.
func (h *Hub) sliceByIDLocked(id string) *slice {
	if s := h.slices[id]; s != nil {
		return s
	}
	return h.retained[id]
}

// documentsOf returns a manager's applied document and, while a revision is
// pending, its rollback target.
func documentsOf(m *admin.Manager) []*admin.Config {
	_, doc, _ := m.Applied()
	docs := []*admin.Config{doc}
	if t, ok := m.RollbackTarget(); ok {
		docs = append(docs, t)
	}
	return docs
}

// credentialSource reports whether the hub's static configuration has a
// credential source of that name (Options.CredentialSources).
func (h *Hub) credentialSource(name string) bool {
	if h.o.CredentialSources == nil {
		return false
	}
	_, ok := h.o.CredentialSources(name)
	return ok
}

// bridgeCommand reports whether the hub's static configuration has a bridge
// command of that name (Options.Bridges).
func (h *Hub) bridgeCommand(name string) bool {
	return h.o.Bridges != nil && h.o.Bridges.Command(name)
}

// sliceEnv is the validation environment of a slice's document (h.commitMu
// is held).
func (h *Hub) sliceEnv(id string) admin.ValidateEnv {
	env := admin.ValidateEnv{ForeignSecretValues: func() [][]byte { return h.foreignSecrets(id, true) }, CredentialSource: h.credentialSource, BridgeCommand: h.bridgeCommand}
	se := &admin.SliceEnv{ID: id}
	for _, d := range documentsOf(h.adm) {
		if sl := d.Slices[id]; sl != nil {
			se.Scopes = append(se.Scopes, append([]string(nil), sl.Scope...))
		}
	}
	env.Slice = se
	return env
}

// hubEnv is the validation environment of the hub's document (h.commitMu is
// held).
func (h *Hub) hubEnv() admin.ValidateEnv {
	return admin.ValidateEnv{
		CredentialSource: h.credentialSource,
		BridgeCommand:    h.bridgeCommand,
		Web:              h.o.Web,
		SliceDocs: func(id string) []*admin.Config {
			h.mu.Lock()
			s := h.sliceByIDLocked(id)
			h.mu.Unlock()
			if s == nil {
				return nil
			}
			return documentsOf(s.mgr)
		},
		ForeignSecretValues: func() [][]byte { return h.foreignSecrets("", false) },
	}
}

// foreignSecrets returns the values of the secrets that the links of every
// document but one name, in the applied documents and the rollback targets
// alike. self is the slice whose document is excluded, or the hub's when
// isSlice is false.
func (h *Hub) foreignSecrets(self string, isSlice bool) [][]byte {
	type source struct {
		mgr *admin.Manager
	}
	var srcs []*admin.Manager
	h.mu.Lock()
	if isSlice {
		srcs = append(srcs, h.adm)
	}
	for _, m := range []map[string]*slice{h.slices, h.retained} {
		for _, id := range sortedSliceIDs(m) {
			if isSlice && id == self {
				continue
			}
			srcs = append(srcs, m[id].mgr)
		}
	}
	h.mu.Unlock()
	var out [][]byte
	for _, m := range srcs {
		for _, d := range documentsOf(m) {
			for name := range admin.References(d) {
				if v, ok := m.SecretValue(name); ok {
					out = append(out, v)
				}
			}
		}
	}
	return out
}

// nodeSecretLocked returns the value of a secret of the document that
// configures a node: the hub's own or its slice's.
func (h *Hub) nodeSecretLocked(n *node, name string) ([]byte, bool) {
	if n.slice == "" {
		return h.adm.SecretValue(name)
	}
	if s := h.slices[n.slice]; s != nil {
		return s.mgr.SecretValue(name)
	}
	return nil, false
}

func (h *Hub) nodeSecret(n *node, name string) ([]byte, bool) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.nodeSecretLocked(n, name)
}

// inSliceScope reports whether a node ID lies in the scope of a slice of the
// applied document.
func (h *Hub) inSliceScope(nodeID string) (string, bool) {
	_, doc, _ := h.adm.Applied()
	for _, id := range sortedKeys(doc.Slices) {
		if sl := doc.Slices[id]; sl != nil && names.InScope(sl.Scope, nodeID) {
			return id, true
		}
	}
	return "", false
}
