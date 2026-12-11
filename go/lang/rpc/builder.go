package rpc

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// builder builds a facet or an interface from definitions in the order
// they're written, assigning ids as Sparrow's node.FacetBuilder does: types
// and sigils from 64, services and methods from 0, each space counting on
// its own, struct field and union variant tags from 0 within their type. An
// enum's value sigils are assigned as the enum is defined, before the next
// sigil. A fixed id (an interface's, or one taken with Implement) is used
// as written, and the space's counter goes on after it when it's ahead; a
// removed definition keeps its slot, so nothing after it moves, and its id
// goes into retired.
//
// node.FacetBuilder binds handlers and takes no fixed ids, so this one is
// the language's: it collects errors, such as an id taken twice, which
// Build and BuildInterface report.
type builder struct {
	name        string
	version     string
	annotations schema.Annotations
	types       []*schema.TypeDef
	services    []*serviceBuilder
	sigils      []*schema.Sigil
	retired     []schema.Retired
	implements  *schema.Interface
	// implementsHash is the hash of implements.
	implementsHash []byte

	next map[schema.Space]uint64
	used map[schema.Space]map[uint64]bool
	errs []error
}

// newBuilder starts a facet or interface with a name and version.
func newBuilder(name, version string) *builder {
	return &builder{
		name: name, version: version, annotations: schema.Annotations{},
		next: map[schema.Space]uint64{schema.SpaceType: schema.FirstFreeTypeID, schema.SpaceSigil: schema.FirstFreeSigil},
		used: map[schema.Space]map[uint64]bool{schema.SpaceType: {}, schema.SpaceSigil: {}, schema.SpaceService: {}, schema.SpaceMethod: {}},
	}
}

// Annotate sets a key of the facet's annotations.
func (b *builder) Annotate(key string, v cbor.Raw) { b.annotations[key] = v }

func (b *builder) errorf(f string, args ...any) { b.errs = append(b.errs, fmt.Errorf(f, args...)) }

// assign returns the next id of a space.
func (b *builder) assign(space schema.Space) uint64 {
	id := b.next[space]
	for b.used[space][id] {
		id++
	}
	b.used[space][id] = true
	b.next[space] = id + 1
	return id
}

// take uses a fixed id of a space.
func (b *builder) take(space schema.Space, id uint64) uint64 {
	switch {
	case b.used[space][id]:
		b.errorf("%v id %d is taken twice", space, id)
	case space == schema.SpaceType && id < schema.FirstFreeTypeID:
		b.errorf("type id %d is reserved", id)
	case space == schema.SpaceSigil && id < schema.FirstFreeSigil:
		b.errorf("sigil id %d is reserved", id)
	}
	b.used[space][id] = true
	if id >= b.next[space] {
		b.next[space] = id + 1
	}
	return id
}

// Remove keeps the slot of a removed definition: it takes the next id of
// the space, or fixed ids when given, and lists them in retired.
func (b *builder) Remove(space schema.Space, fixed ...uint64) []uint64 {
	ids := fixed
	if len(ids) == 0 {
		ids = []uint64{b.assign(space)}
	} else {
		for _, id := range ids {
			b.take(space, id)
		}
	}
	for _, id := range ids {
		b.retired = append(b.retired, schema.Retired{Space: space, ID: id})
	}
	return ids
}

// --- types ------------------------------------------------------------------

func (b *builder) addType(t *schema.TypeDef) *schema.TypeDef {
	if t.Annotations == nil {
		t.Annotations = schema.Annotations{}
	}
	b.types = append(b.types, t)
	return t
}

// Type defines a struct, union or alias with the next type id. Add fields
// or variants with addField; set an alias's Target.
func (b *builder) Type(kind schema.TypeKind, name string) *schema.TypeDef {
	return b.addType(&schema.TypeDef{Kind: kind, ID: b.assign(schema.SpaceType), Name: name, Fields: []schema.Field{}})
}

// TypeAt defines a type with a fixed id.
func (b *builder) TypeAt(id uint64, kind schema.TypeKind, name string) *schema.TypeDef {
	return b.addType(&schema.TypeDef{Kind: kind, ID: b.take(schema.SpaceType, id), Name: name, Fields: []schema.Field{}})
}

// Enum defines an enum: first a kind-0 sigil for each value, named
// "<enum>.<value>", then the enum's type id.
func (b *builder) Enum(name string, values ...string) *schema.TypeDef {
	sigils := make([]uint64, len(values))
	for i, v := range values {
		sigils[i] = b.addSigil(b.assign(schema.SpaceSigil), name+"."+v, schema.SigilEnumValue).ID
	}
	t := b.addType(&schema.TypeDef{Kind: schema.KindEnum, ID: b.assign(schema.SpaceType), Name: name})
	t.Values = sigils
	return t
}

// EnumAt defines an enum with a fixed type id and fixed value sigils, one
// for each value.
func (b *builder) EnumAt(id uint64, name string, values []string, sigils []uint64) *schema.TypeDef {
	if len(values) != len(sigils) {
		b.errorf("enum %s: %d values but %d sigils", name, len(values), len(sigils))
	}
	ids := make([]uint64, 0, len(sigils))
	for i, s := range sigils {
		v := fmt.Sprint(i)
		if i < len(values) {
			v = values[i]
		}
		ids = append(ids, b.addSigil(b.take(schema.SpaceSigil, s), name+"."+v, schema.SigilEnumValue).ID)
	}
	t := b.addType(&schema.TypeDef{Kind: schema.KindEnum, ID: b.take(schema.SpaceType, id), Name: name})
	t.Values = ids
	return t
}

// addField adds a struct field or union variant with a tag. The field it
// returns is valid until the next field is added.
func addField(t *schema.TypeDef, tag uint64, name string, ref schema.TypeRef, flags uint64) *schema.Field {
	t.Fields = append(t.Fields, schema.Field{Tag: tag, Name: name, Type: ref, Flags: flags, Annotations: schema.Annotations{}})
	return &t.Fields[len(t.Fields)-1]
}

// --- sigils -----------------------------------------------------------------

func (b *builder) addSigil(id uint64, name string, kind uint64) *schema.Sigil {
	s := &schema.Sigil{ID: id, Name: name, Kind: kind, Annotations: schema.Annotations{}}
	b.sigils = append(b.sigils, s)
	return s
}

// ErrorCode defines an error code of the facet's own, a kind-1 sigil.
func (b *builder) ErrorCode(name string) *schema.Sigil {
	return b.addSigil(b.assign(schema.SpaceSigil), name, schema.SigilError)
}

// Symbol defines an interned symbol, a kind-2 sigil.
func (b *builder) Symbol(name string) *schema.Sigil {
	return b.addSigil(b.assign(schema.SpaceSigil), name, schema.SigilSymbol)
}

// typeByID is the type with the id, or nil.
func (b *builder) typeByID(id uint64) *schema.TypeDef {
	for _, t := range b.types {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// SigilAnnotations are the annotations of the sigil with the id, or a
// throwaway map when there's none.
func (b *builder) SigilAnnotations(id uint64) schema.Annotations {
	for _, s := range b.sigils {
		if s.ID == id {
			return s.Annotations
		}
	}
	return schema.Annotations{}
}

// SigilAt defines a sigil with a fixed id.
func (b *builder) SigilAt(id uint64, name string, kind uint64) *schema.Sigil {
	return b.addSigil(b.take(schema.SpaceSigil, id), name, kind)
}

// --- services and methods -----------------------------------------------------

// serviceBuilder adds methods to a service. Method ids are unique within
// the facet, so they count across its services.
type serviceBuilder struct {
	b       *builder
	svc     schema.Service
	methods []*schema.Method
}

func (b *builder) addService(id uint64, name string) *serviceBuilder {
	s := &serviceBuilder{b: b, svc: schema.Service{ID: id, Name: name, Annotations: schema.Annotations{}}}
	b.services = append(b.services, s)
	return s
}

// Service starts a service with the next service id.
func (b *builder) Service(name string) *serviceBuilder {
	return b.addService(b.assign(schema.SpaceService), name)
}

// ServiceAt starts a service with a fixed id.
func (b *builder) ServiceAt(id uint64, name string) *serviceBuilder {
	return b.addService(b.take(schema.SpaceService, id), name)
}

// ID returns the service id.
func (s *serviceBuilder) ID() uint64 { return s.svc.ID }

// Annotate sets a key of the service's annotations.
func (s *serviceBuilder) Annotate(key string, v cbor.Raw) { s.svc.Annotations[key] = v }

// Annotations are the service's annotations.
func (s *serviceBuilder) Annotations() schema.Annotations { return s.svc.Annotations }

func (s *serviceBuilder) add(id uint64, name string, in, out schema.TypeRef, flags uint64) *schema.Method {
	m := &schema.Method{ID: id, Name: name, Input: in, Output: out, Errors: []uint64{}, Flags: flags, Annotations: schema.Annotations{}}
	s.methods = append(s.methods, m)
	return m
}

// Method adds a method with the next method id. Flags are the ones the
// author decides (0x1, 0x2, 0x4); Build adds 0x8 and 0x10 where a half is
// a stream or reaches [4].
func (s *serviceBuilder) Method(name string, in, out schema.TypeRef, flags uint64) *schema.Method {
	return s.add(s.b.assign(schema.SpaceMethod), name, in, out, flags)
}

// MethodAt adds a method with a fixed id.
func (s *serviceBuilder) MethodAt(id uint64, name string, in, out schema.TypeRef, flags uint64) *schema.Method {
	return s.add(s.b.take(schema.SpaceMethod, id), name, in, out, flags)
}

// RemoveMethod keeps the slot of a removed method and retires its id.
func (s *serviceBuilder) RemoveMethod(fixed ...uint64) []uint64 {
	return s.b.Remove(schema.SpaceMethod, fixed...)
}

// --- implementing an interface ------------------------------------------------

// Implement takes every definition of an interface with its fixed ids and
// names the interface's hash in `implements`. Definitions of the facet's
// own written after it get ids after the interface's. Build checks that
// the facet still conforms.
func (b *builder) Implement(iface *schema.Interface) error {
	h, err := iface.Hash()
	if err != nil {
		return err
	}
	c := iface.Canonical()
	b.implements = iface
	for i := range c.Types {
		t := c.Types[i]
		b.take(schema.SpaceType, t.ID)
		b.addType(&t)
	}
	for i := range c.Sigils {
		s := c.Sigils[i]
		b.take(schema.SpaceSigil, s.ID)
		if s.Annotations == nil {
			s.Annotations = schema.Annotations{}
		}
		b.sigils = append(b.sigils, &s)
	}
	for i := range c.Services {
		svc := c.Services[i]
		sb := b.addService(b.take(schema.SpaceService, svc.ID), svc.Name)
		if svc.Annotations != nil {
			sb.svc.Annotations = svc.Annotations
		}
		for j := range svc.Methods {
			m := svc.Methods[j]
			b.take(schema.SpaceMethod, m.ID)
			if m.Annotations == nil {
				m.Annotations = schema.Annotations{}
			}
			sb.methods = append(sb.methods, &m)
		}
	}
	b.implementsHash = h
	return nil
}

// LookupService returns the service with a name, as Implement added it.
func (b *builder) LookupService(name string) *serviceBuilder {
	for _, s := range b.services {
		if s.svc.Name == name {
			return s
		}
	}
	return nil
}

// Methods returns the service's methods, for setting annotations on the
// ones Implement added.
func (s *serviceBuilder) Methods() []*schema.Method { return s.methods }

// --- building -----------------------------------------------------------------

// defs are copies of the definitions, with the end flags of the methods
// whose input or output is a stream or reaches [4].
func (b *builder) defs() ([]schema.TypeDef, []schema.Service, []schema.Sigil) {
	var f schema.Facet
	for _, t := range b.types {
		f.Types = append(f.Types, *t)
	}
	for _, sb := range b.services {
		s := sb.svc
		s.Methods = nil
		for _, m := range sb.methods {
			s.Methods = append(s.Methods, *m)
		}
		f.Services = append(f.Services, s)
	}
	for _, s := range b.sigils {
		f.Sigils = append(f.Sigils, *s)
	}
	c := f.Clone()
	types := c.TypeIndex()
	for i := range c.Services {
		for j := range c.Services[i].Methods {
			m := &c.Services[i].Methods[j]
			if schema.NeedsEnd(m.Input, types) {
				m.Flags |= schema.MethodInputEnd
			}
			if schema.NeedsEnd(m.Output, types) {
				m.Flags |= schema.MethodOutputEnd
			}
		}
	}
	return c.Types, c.Services, c.Sigils
}

// Build returns the facet in canonical form, valid, and conforming to the
// interface it implements. Its id is 0: the caller gives it one.
func (b *builder) Build() (*schema.Facet, error) {
	if len(b.errs) > 0 {
		return nil, errors.Join(b.errs...)
	}
	f := &schema.Facet{Name: b.name, Version: b.version, Retired: append([]schema.Retired{}, b.retired...), Annotations: b.annotations}
	f.Types, f.Services, f.Sigils = b.defs()
	if b.implements != nil {
		f.Implements = bytes.Clone(b.implementsHash)
	}
	f = f.Canonical()
	if err := f.Validate(); err != nil {
		return nil, err
	}
	if b.implements != nil {
		if m := schema.Conforms(f, b.implements); m != nil {
			return nil, m
		}
	}
	return f, nil
}

// BuildInterface returns the definitions as an interface in canonical
// form, valid and closed. An interface has no retired ids, annotations or
// `implements`.
func (b *builder) BuildInterface() (*schema.Interface, error) {
	if len(b.errs) > 0 {
		return nil, errors.Join(b.errs...)
	}
	switch {
	case len(b.retired) > 0:
		return nil, fmt.Errorf("interface %s: an interface has no retired ids", b.name)
	case len(b.annotations) > 0:
		return nil, fmt.Errorf("interface %s: an interface has no annotations", b.name)
	case b.implements != nil:
		return nil, fmt.Errorf("interface %s: an interface implements nothing", b.name)
	}
	i := &schema.Interface{Name: b.name, Version: b.version}
	i.Types, i.Services, i.Sigils = b.defs()
	i = i.Canonical()
	if err := i.Validate(); err != nil {
		return nil, err
	}
	return i, nil
}
