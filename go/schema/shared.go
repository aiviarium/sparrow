package schema

import (
	"bytes"
	"reflect"
	"runtime"
	"sync"
	"unsafe"
	"weak"
)

// body is the definition of sealed facets: everything a facet hash covers
// (sparrow.schema.canonical_form), held once for every sealed facet with that hash. Sealed facets
// share its slices and maps and differ only in ID and name.
type body struct {
	hash []byte
	def  Facet // canonical, ID 0 and name ""

	once  sync.Once
	ix    *index
	err   error // the facet's validity, apart from its name
	float bool  // a float anywhere in it

	derived sync.Map // key -> value, see Derived
}

// interned holds the live bodies by facet hash, so that equal definitions
// decoded or sealed anywhere in the process are held once.
var interned = struct {
	sync.Mutex
	m map[string]weak.Pointer[body]
}{m: map[string]weak.Pointer[body]{}}

func intern(hash []byte, def *Facet) *body {
	interned.Lock()
	defer interned.Unlock()
	if wp, ok := interned.m[string(hash)]; ok {
		if b := wp.Value(); b != nil {
			return b
		}
	}
	b := &body{hash: hash, def: *def}
	wp := weak.Make(b)
	interned.m[string(hash)] = wp
	runtime.AddCleanup(b, func(key string) {
		interned.Lock()
		if cur, ok := interned.m[key]; ok && cur == wp {
			delete(interned.m, key)
		}
		interned.Unlock()
	}, string(hash))
	return b
}

// Seal makes f canonical and its definition immutable, and shares the
// definition with every other sealed facet that has the same facet hash
// (sparrow.schema.canonical_form): a hub that lists one feature on a hundred nodes, or a client
// whose schema lists it a hundred times, holds it once. The facet hash,
// validity and values cached with Derived are computed once per
// definition.
//
// A sealed facet may be copied by value and its copies given another ID
// or name (neither is part of the definition). Its definition (version,
// types, services, sigils, implements, retired, annotations) must never
// be modified in place; Clone returns a modifiable copy. A copy whose
// definition fields were reassigned is treated as not sealed.
//
// Seal fails only for a facet that cannot be encoded.
func (f *Facet) Seal() error {
	if f.sealed() != nil {
		return nil
	}
	c := f.Canonical()
	id, name := c.ID, c.Name
	c.ID, c.Name = 0, ""
	w := &writer{canonical: true}
	w.facet(c)
	if w.err != nil {
		return w.err
	}
	b := intern(Hash(w.b), c)
	f.share(b)
	f.ID, f.Name = id, name
	return nil
}

// seal seals a facet the caller owns outright, such as one just
// decoded, without copying it. A facet not in canonical order is left as
// it is (Seal copies it).
func (f *Facet) seal() error {
	if f.sealed() != nil || !f.inCanonicalOrder() {
		return nil
	}
	def := *f
	def.ID, def.Name, def.b = 0, "", nil
	w := &writer{canonical: true}
	w.facet(&def)
	if w.err != nil {
		return w.err
	}
	f.share(intern(Hash(w.b), &def))
	return nil
}

// share points f's definition fields at the body's.
func (f *Facet) share(b *body) {
	d := &b.def
	f.Version, f.Types, f.Services, f.Sigils = d.Version, d.Types, d.Services, d.Sigils
	f.Implements, f.Retired, f.Annotations = d.Implements, d.Retired, d.Annotations
	f.b = b
}

// sealed returns the facet's body if it is sealed and its definition
// fields still are the body's.
func (f *Facet) sealed() *body {
	b := f.b
	if b == nil {
		return nil
	}
	d := &b.def
	if f.Version != d.Version || !sameSlice(f.Types, d.Types) || !sameSlice(f.Services, d.Services) ||
		!sameSlice(f.Sigils, d.Sigils) || !sameSlice(f.Retired, d.Retired) || !sameSlice(f.Implements, d.Implements) ||
		!sameMap(f.Annotations, d.Annotations) {
		return nil
	}
	return b
}

func sameSlice[T any](a, b []T) bool {
	return len(a) == len(b) && (a == nil) == (b == nil) && unsafe.SliceData(a) == unsafe.SliceData(b)
}

func sameMap(a, b Annotations) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return reflect.ValueOf(a).UnsafePointer() == reflect.ValueOf(b).UnsafePointer()
}

// Sealed reports whether the facet is sealed (see Seal).
func (f *Facet) Sealed() bool { return f.sealed() != nil }

// SameDefinition reports whether two facets have the same definition:
// the same facet hash, whatever their IDs and names.
func (f *Facet) SameDefinition(o *Facet) bool {
	a, b := f.sealed(), o.sealed()
	if a != nil && a == b {
		return true
	}
	x, err1 := f.Hash()
	y, err2 := o.Hash()
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

// Derived returns a value computed from the facet's definition alone,
// such as a payload codec: for a sealed facet, mk runs once per
// definition and key, and every sealed facet with that definition gets
// the same value; otherwise mk runs on every call. mk must not depend on
// the facet's ID or name.
func (f *Facet) Derived(key any, mk func(*Facet) (any, error)) (any, error) {
	b := f.sealed()
	if b == nil {
		return mk(f)
	}
	if v, ok := b.derived.Load(key); ok {
		return v, nil
	}
	v, err := mk(&b.def)
	if err != nil {
		return nil, err
	}
	v, _ = b.derived.LoadOrStore(key, v)
	return v, nil
}

// validity returns the cached index and validity of a sealed definition.
func (b *body) validity() (*index, error) {
	b.once.Do(func() {
		d := &b.def
		if annotationsHaveFloat(d.Annotations) || defsHaveFloat(d.Types, d.Services, d.Sigils) {
			b.float = true
			b.err = errorf(CodeFloat, "facet contains a float")
			return
		}
		b.ix, b.err = validateDefs("facet", d.Types, d.Services, d.Sigils, d.Retired)
	})
	return b.ix, b.err
}

// shareOrClone returns a copy of f that shares its definition if f is
// sealed, and a deep copy otherwise.
func (f *Facet) shareOrClone() *Facet {
	if f.sealed() != nil {
		c := *f
		return &c
	}
	return f.Clone()
}

// Seal seals every facet of the schema (see Facet.Seal) in place.
func (s *Schema) Seal() error {
	for i := range s.Facets {
		if err := s.Facets[i].Seal(); err != nil {
			return err
		}
	}
	return nil
}

// shallow returns a copy of the schema with its own facet list and
// annotations map, sharing each sealed facet's definition.
func (s *Schema) shallow() *Schema {
	c := *s
	c.Facets = make([]Facet, len(s.Facets))
	for i := range s.Facets {
		c.Facets[i] = *s.Facets[i].shareOrClone()
	}
	c.Annotations = s.Annotations.clone()
	return &c
}

// inCanonicalOrder reports whether the facet's lists are sorted as the
// canonical form sorts them (sparrow.schema.canonical_form).
func (f *Facet) inCanonicalOrder() bool {
	asc := func(n int, key func(int) uint64) bool {
		for i := 1; i < n; i++ {
			if key(i-1) > key(i) {
				return false
			}
		}
		return true
	}
	if !asc(len(f.Types), func(i int) uint64 { return f.Types[i].ID }) ||
		!asc(len(f.Services), func(i int) uint64 { return f.Services[i].ID }) ||
		!asc(len(f.Sigils), func(i int) uint64 { return f.Sigils[i].ID }) {
		return false
	}
	for i := range f.Types {
		t := &f.Types[i]
		if !asc(len(t.Fields), func(j int) uint64 { return t.Fields[j].Tag }) ||
			!asc(len(t.Values), func(j int) uint64 { return t.Values[j] }) {
			return false
		}
	}
	for i := range f.Services {
		ms := f.Services[i].Methods
		if !asc(len(ms), func(j int) uint64 { return ms[j].ID }) {
			return false
		}
		for j := range ms {
			e := ms[j].Errors
			if !asc(len(e), func(k int) uint64 { return e[k] }) {
				return false
			}
		}
	}
	for i := 1; i < len(f.Retired); i++ {
		a, b := f.Retired[i-1], f.Retired[i]
		if a.Space > b.Space || (a.Space == b.Space && a.ID > b.ID) {
			return false
		}
	}
	return true
}
