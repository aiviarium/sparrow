package schema

import (
	"bytes"
	"fmt"
	"sort"
	"sync"
)

// State is a peer's schema as tracked within one session: the current
// canonical schema, its epoch, and the last version of every facet removed
// during the session, so that a removed facet ID only comes back as a
// compatible successor with the same name and major version (sparrow.schema.ids).
//
// A State is immutable; Apply returns a new one. Its facets are sealed
// (Facet.Seal), so states that list the same definitions share them.
type State struct {
	schema  *Schema
	epoch   uint64
	removed map[uint64]*Facet

	hashOnce sync.Once
	hash     []byte
	hashErr  error
}

// NewState starts tracking a schema at epoch 0. The schema is validated
// as a received document.
func NewState(s *Schema) (*State, error) {
	if err := s.checkOrder(); err != nil {
		return nil, err
	}
	c := s.Canonical()
	if err := c.Seal(); err != nil {
		return nil, err
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &State{schema: c, removed: map[uint64]*Facet{}}, nil
}

// Schema returns a copy of the current canonical schema. Its facets are
// sealed: they may be renamed or given other IDs, but their definitions
// must not be modified (Facet.Clone returns a modifiable copy).
func (st *State) Schema() *Schema { return st.schema.shallow() }

// Epoch returns the current epoch.
func (st *State) Epoch() uint64 { return st.epoch }

// Hash returns the current schema hash.
func (st *State) Hash() ([]byte, error) {
	st.hashOnce.Do(func() { st.hash, st.hashErr = st.schema.Hash() })
	return st.hash, st.hashErr
}

// EncodeDelta encodes a delta to be applied to this state, with facet
// references to the facets it lists (Delta.EncodeFor).
func (st *State) EncodeDelta(d Delta) ([]byte, error) { return d.EncodeFor(st.schema) }

// DecodeDelta decodes a delta to be applied to this state, resolving its
// facet references (DecodeDeltaFor).
func (st *State) DecodeDelta(b []byte) (Delta, error) { return DecodeDeltaFor(st.schema, b) }

// RemovedFacetIDs returns, sorted, the IDs of facets removed during the
// session and not added back.
func (st *State) RemovedFacetIDs() []uint64 { return sortedKeys(st.removed) }

// Apply applies a delta and returns the new state at the next epoch. It
// checks every replacement for compatibility (rule 2 of sparrow.schema.canonical_form), the re-add rule
// for removed facet IDs (sparrow.schema.ids), and then validates the whole resulting
// schema (rule 3 of sparrow.schema.canonical_form). A receiver that gets an error closes the session
// with schema_mismatch.
func (st *State) Apply(d Delta) (*State, error) {
	n := &State{schema: st.schema.shallow(), epoch: st.epoch + 1, removed: map[uint64]*Facet{}}
	for k, v := range st.removed {
		n.removed[k] = v
	}
	s := n.schema
	at := make(map[uint64]int, len(s.Facets))
	dead := map[int]bool{}
	for i := range s.Facets {
		at[s.Facets[i].ID] = i
	}
	for _, op := range d {
		switch op.Op {
		case OpPut:
			if op.Facet == nil {
				return nil, errorf(CodeMalformed, "put without a facet")
			}
			f := op.Facet.Canonical()
			if err := f.Seal(); err != nil {
				return nil, err
			}
			if i, ok := at[f.ID]; ok {
				cur := &s.Facets[i]
				if err := Compatible(cur, f); err != nil {
					return nil, err
				}
				*cur = *f
				continue
			}
			if last, ok := n.removed[f.ID]; ok {
				if last.Name != f.Name || Major(last.Version) != Major(f.Version) {
					return nil, errorf(CodeRemovedFacetMismatch,
						"facet %d was %q %s; it may only come back with the same name and major version (got %q %s)",
						f.ID, last.Name, last.Version, f.Name, f.Version)
				}
				if err := Compatible(last, f); err != nil {
					return nil, err
				}
				delete(n.removed, f.ID)
			}
			at[f.ID] = len(s.Facets)
			s.Facets = append(s.Facets, *f)
		case OpRemove:
			i, ok := at[op.FacetID]
			if !ok {
				return nil, errorf(CodeUnknownFacet, "facet %d", op.FacetID)
			}
			removed := s.Facets[i]
			n.removed[op.FacetID] = &removed
			dead[i] = true // dropped from the list below
			delete(at, op.FacetID)
		case OpAnnotations:
			s.Annotations = op.Annotations.clone()
		case OpVersion:
			s.Version = op.Version
		default:
			return nil, errorf(CodeUnknownDeltaOp, "delta op %d", op.Op)
		}
	}
	if len(dead) > 0 {
		keep := s.Facets[:0]
		for i := range s.Facets {
			if !dead[i] {
				keep = append(keep, s.Facets[i])
			}
		}
		s.Facets = keep
	}
	// Every facet is sealed, so canonical already: only the list is sorted.
	sort.SliceStable(s.Facets, func(i, j int) bool { return s.Facets[i].ID < s.Facets[j].ID })
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return n, nil
}

// ApplyUpdate applies a SchemaUpdate: the epoch must be the next one and
// the resulting schema hash must equal hash.
func (st *State) ApplyUpdate(epoch uint64, hash []byte, d Delta) (*State, error) {
	if epoch != st.epoch+1 {
		return nil, errorf(CodeEpochMismatch, "epoch %d after %d", epoch, st.epoch)
	}
	n, err := st.Apply(d)
	if err != nil {
		return nil, err
	}
	h, err := n.Hash()
	if err != nil {
		return nil, err
	}
	if !bytes.Equal(h, hash) {
		return nil, errorf(CodeHashMismatch, "schema hash %x, update names %x", h, hash)
	}
	return n, nil
}

// Diff returns a delta that turns old into nw: removals first, then added
// or changed facets by ID, then top-level annotations and version if they
// changed. Facets are compared by canonical encoding.
func Diff(old, nw *Schema) (Delta, error) {
	oc, nc := old.Canonical(), nw.Canonical()
	byID := func(s *Schema) map[uint64]*Facet {
		m := make(map[uint64]*Facet, len(s.Facets))
		for i := range s.Facets {
			m[s.Facets[i].ID] = &s.Facets[i]
		}
		return m
	}
	om, nm := byID(oc), byID(nc)
	var d Delta
	for i := range oc.Facets {
		if nm[oc.Facets[i].ID] == nil {
			d = append(d, DeltaOp{Op: OpRemove, FacetID: oc.Facets[i].ID})
		}
	}
	for i := range nc.Facets {
		f := &nc.Facets[i]
		of := om[f.ID]
		if of != nil {
			if b := f.sealed(); b != nil && b == of.sealed() {
				if f.Name == of.Name {
					continue
				}
				d = append(d, DeltaOp{Op: OpPut, Facet: f.shareOrClone()})
				continue
			}
			a, err := of.CanonicalBytes()
			if err != nil {
				return nil, err
			}
			b, err := f.CanonicalBytes()
			if err != nil {
				return nil, err
			}
			if bytes.Equal(a, b) {
				continue
			}
		}
		d = append(d, DeltaOp{Op: OpPut, Facet: f.shareOrClone()})
	}
	if !annotationsEqual(oc.Annotations, nc.Annotations) {
		d = append(d, DeltaOp{Op: OpAnnotations, Annotations: nc.Annotations.clone()})
	}
	if oc.Version != nc.Version {
		d = append(d, DeltaOp{Op: OpVersion, Version: nc.Version})
	}
	return d, nil
}

func annotationsEqual(a, b Annotations) bool {
	wa, wb := &writer{canonical: true}, &writer{canonical: true}
	wa.annotations(a)
	wb.annotations(b)
	return wa.err == nil && wb.err == nil && bytes.Equal(wa.b, wb.b)
}

// View returns a copy of the schema without the given facets, as a hub
// leaves a node's own facets out of the schema it sends to that node
// (sparrow.hub.composition).
func (s *Schema) View(omit ...uint64) *Schema {
	c := s.Clone()
	keep := c.Facets[:0]
	for _, f := range c.Facets {
		skip := false
		for _, id := range omit {
			if f.ID == id {
				skip = true
			}
		}
		if !skip {
			keep = append(keep, f)
		}
	}
	c.Facets = keep
	return c
}

// String renders an error-free summary, for logs.
func (op DeltaOp) String() string {
	switch op.Op {
	case OpPut:
		return fmt.Sprintf("put facet %d", op.Facet.ID)
	case OpRemove:
		return fmt.Sprintf("remove facet %d", op.FacetID)
	case OpAnnotations:
		return "replace annotations"
	case OpVersion:
		return fmt.Sprintf("version %q", op.Version)
	}
	return fmt.Sprintf("op %d", op.Op)
}
