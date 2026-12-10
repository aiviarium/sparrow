package viewsiface

import (
	"slices"

	"github.com/aiviarium/sparrow/go/schema"
)

// Derive is the main view the hub derives for a facet that authors none
// (sparrow.views.derived): links to the views the facet authors, named by
// authored, then the elements of the methods that are drawn. allowed says
// which methods the caller may call (hub.authorization.allowed).
func Derive(f *schema.Facet, authored []string, allowed func(*schema.Method) bool) *View {
	v := &View{Body: []Element{}}
	// sparrow.views.derived.derived_layout
	for _, name := range slices.Sorted(slices.Values(authored)) {
		if name != "" {
			v.Body = append(v.Body, Element{Tag: ElementLink, Link: ViewLink{View: name}})
		}
	}
	types := f.TypeIndex()
	var groups []Group
	for _, s := range slices.SortedFunc(slices.Values(f.Services), func(a, b schema.Service) int { return cmpID(a.ID, b.ID) }) {
		g := Group{Title: Title(s.Annotations, s.Name), Body: []Element{}}
		for _, m := range slices.SortedFunc(slices.Values(s.Methods), func(a, b schema.Method) int { return cmpID(a.ID, b.ID) }) {
			if drawn(types, &m, allowed) {
				g.Body = append(g.Body, element(types, &m))
			}
		}
		if len(g.Body) > 0 {
			groups = append(groups, g)
		}
	}
	if len(groups) == 1 { // sparrow.views.derived.one_service
		return &View{Body: append(v.Body, groups[0].Body...)}
	}
	for _, g := range groups {
		v.Body = append(v.Body, Element{Tag: ElementGroup, Group: g})
	}
	return v
}

func cmpID(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// drawn is sparrow.views.derived.drawn_method: a method the caller may call,
// whose input is no stream and reaches neither [4] nor dynamic, and whose
// output reaches no [4].
func drawn(types map[uint64]*schema.TypeDef, m *schema.Method, allowed func(*schema.Method) bool) bool {
	return allowed(m) && !m.Input.IsStream() &&
		!reaches(types, m.Input, true, map[uint64]bool{}) && !reaches(types, m.Output, false, map[uint64]bool{})
}

// reaches reports whether a [4], or with dynamic a `dynamic`, is reachable from r.
func reaches(types map[uint64]*schema.TypeDef, r schema.TypeRef, dynamic bool, seen map[uint64]bool) bool {
	switch r.Kind {
	case schema.RefByteStream:
		return true
	case schema.RefMap:
		return reaches(types, *r.Key, dynamic, seen) || reaches(types, *r.Elem, dynamic, seen)
	case schema.RefList, schema.RefOptional, schema.RefStream:
		return reaches(types, *r.Elem, dynamic, seen)
	}
	if dynamic && r.ID == schema.TypeDynamic {
		return true
	}
	t := types[r.ID]
	if t == nil || seen[r.ID] {
		return false
	}
	seen[r.ID] = true
	switch t.Kind {
	case schema.KindStruct, schema.KindUnion:
		for i := range t.Fields {
			if !t.Fields[i].Removed() && reaches(types, t.Fields[i].Type, dynamic, seen) {
				return true
			}
		}
	case schema.KindAlias:
		return reaches(types, t.Target, dynamic, seen)
	}
	return false
}

// resolve follows aliases.
func resolve(types map[uint64]*schema.TypeDef, r schema.TypeRef) schema.TypeRef {
	for i := 0; i < 64 && r.Kind == schema.RefNamed; i++ {
		t := types[r.ID]
		if t == nil || t.Kind != schema.KindAlias {
			break
		}
		r = t.Target
	}
	return r
}

func isUnit(types map[uint64]*schema.TypeDef, r schema.TypeRef) bool {
	r = resolve(types, r)
	return r.Kind == schema.RefNamed && r.ID == schema.TypeUnit
}

// nothingToFill is sparrow.views.derived.nothing_to_fill: `unit`, or a struct
// whose fields are all optional or tombstones, after aliases.
func nothingToFill(types map[uint64]*schema.TypeDef, r schema.TypeRef) bool {
	if isUnit(types, r) {
		return true
	}
	r = resolve(types, r)
	t := types[r.ID]
	if r.Kind != schema.RefNamed || t == nil || t.Kind != schema.KindStruct {
		return false
	}
	for _, f := range t.Fields {
		if !f.Removed() && !f.Optional() && f.Type.Kind != schema.RefOptional {
			return false
		}
	}
	return true
}

// element is the element of a drawn method: a show of an idempotent one with
// nothing to fill (shown_on_open), an action of another with a unit input
// (derived_actions), and a form of every other (derived_forms).
func element(types map[uint64]*schema.TypeDef, m *schema.Method) Element {
	call := Call{Method: m.ID}
	switch {
	case m.Flags&schema.MethodIdempotent != 0 && nothingToFill(types, m.Input):
		return Element{Tag: ElementShow, Show: Show{Call: &call}}
	case isUnit(types, m.Input):
		return Element{Tag: ElementAction, Form: Form{Call: call}}
	}
	return Element{Tag: ElementForm, Form: Form{Call: call}}
}
