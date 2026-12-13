package viewsiface

import (
	"reflect"
	"slices"

	"github.com/aiviarium/sparrow/go/schema"
)

// Served is an authored view of a facet as the hub's views facet serves it to
// a caller (sparrow.views.serving.authored_served): without the elements whose
// calls the caller may not make, with the paging of its collections' calls,
// and with its rest, where it asks for it: the main view derived from the
// methods it names nowhere, which a view authored for some of a facet's
// methods leaves to be reached. allowed says which methods the caller may
// call. v is changed in place, and returned.
func Served(f *schema.Facet, v *View, allowed func(*schema.Method) bool) *View {
	named := map[uint64]bool{}
	walk(v, func(x any) bool {
		if c, ok := x.(*Call); ok {
			named[c.Method] = true
		}
		return true
	})
	s := newServer(f, allowed)
	v.Reads = s.reads(v.Reads)
	v.Actions = s.elements(v.Actions)
	v.Body = s.elements(v.Body)
	if v.Body == nil {
		v.Body = []Element{}
	}
	if v.Rest != "" { // sparrow.views.serving.authored_served.rest_appended
		rest := Derive(f, nil, func(m *schema.Method) bool { return allowed(m) && !named[m.ID] })
		if len(rest.Body) > 0 || len(rest.Actions) > 0 {
			v.Body = append(v.Body, El(Section{Title: v.Rest, Collapsed: true, Actions: rest.Actions, Body: rest.Body}))
		}
	}
	return v
}

type server struct {
	d       *deriver
	methods map[uint64]*schema.Method
	denied  map[string]bool
}

func newServer(f *schema.Facet, allowed func(*schema.Method) bool) *server {
	s := &server{d: newDeriver(f, allowed), methods: map[uint64]*schema.Method{}}
	for i := range f.Services {
		for j := range f.Services[i].Methods {
			m := &f.Services[i].Methods[j]
			s.methods[m.ID] = m
		}
	}
	return s
}

// may reports whether the caller may make a call: a method the facet doesn't
// have is left to the renderer, which notes it.
func (s *server) may(c *Call) bool {
	if c == nil {
		return true
	}
	m := s.methods[c.Method]
	return m == nil || s.d.allowed(m)
}

// A change of schema or caller can make a dependency unavailable after
// compilation (sparrow.views.reactive.allowed_reads). Follow the reverse
// edges once, regardless of the order of the declarations.
func (s *server) reads(rs []Read) []Read {
	if len(rs) == 0 {
		return rs
	}
	users := map[string][]string{}
	var queue []string
	for i := range rs {
		r := &rs[i]
		m := s.methods[r.Call.Method]
		if m == nil || !isRead(m) || !s.may(&r.Call) {
			queue = append(queue, r.Name)
		}
		walk(&r.Call, func(x any) bool {
			if src, ok := x.(*Source); ok && src.Tag == SourceRead {
				users[src.Read.Name] = append(users[src.Read.Name], r.Name)
			}
			return true
		})
	}
	if len(queue) == 0 {
		return rs
	}
	s.denied = map[string]bool{}
	for len(queue) > 0 {
		name := queue[0]
		queue = queue[1:]
		if !s.denied[name] {
			s.denied[name] = true
			queue = append(queue, users[name]...)
		}
	}
	return slices.DeleteFunc(rs, func(r Read) bool { return s.denied[r.Name] })
}

func (s *server) unavailable(x any) bool {
	if len(s.denied) == 0 {
		return false
	}
	denied := false
	walk(x, func(p any) bool {
		switch v := p.(type) {
		case *Element:
			return false // Children are filtered individually.
		case *Source:
			denied = denied || v.Tag == SourceRead && s.denied[v.Read.Name]
		}
		return !denied
	})
	return denied
}

// elements is es without the elements the caller may not use
// (sparrow.views.serving.authored_served.allowed_elements); nil stays nil.
func (s *server) elements(es []Element) []Element {
	if es == nil {
		return nil
	}
	out := []Element{}
	for _, e := range es {
		if s.keep(&e) {
			out = append(out, e)
		}
	}
	return out
}

// keep filters what e holds and reports whether e is kept: not where its own
// calls aren't allowed, where it's of a variant this version doesn't know,
// or where it's a container that held elements and holds none after.
func (s *server) keep(e *Element) bool {
	x := e.Variant()
	if x == nil || s.unavailable(x) {
		return false
	}
	for _, c := range ownCalls(e) {
		if !s.may(c) {
			return false
		}
	}
	held := func() int {
		switch e.Tag {
		case ElementSection:
			return len(e.Section.Body)
		case ElementCard:
			return len(e.Card.Body)
		case ElementStack:
			return len(e.Stack.Body)
		case ElementGrid:
			return len(e.Grid.Body)
		case ElementMenu:
			return len(e.Menu.Items)
		case ElementSplit:
			return len(e.Split.Panes)
		case ElementTabs:
			return len(e.Tabs.Tabs)
		}
		return -1
	}
	before := held()
	s.prune(reflect.ValueOf(x).Elem())
	return before <= 0 || held() > 0
}

var (
	elementsType = reflect.TypeFor[[]Element]()
	panesType    = reflect.TypeFor[[]Pane]()
	tabsType     = reflect.TypeFor[[]Section]()
	enhancedType = reflect.TypeFor[[]Enhancement]()
)

// prune filters what v holds: its elements, a pane or tab that held
// elements and holds none after, a collection whose call isn't allowed, an
// add that isn't kept and an undo that isn't allowed.
func (s *server) prune(v reflect.Value) {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return
		}
		switch p := v.Interface().(type) {
		case *Collection:
			if !s.may(p.Call) {
				v.SetZero()
				return
			}
		case *Form:
			e := El(*p)
			if !s.keep(&e) {
				v.SetZero()
				return
			}
			*p = e.Form
			return
		}
		s.prune(v.Elem())
	case reflect.Slice:
		switch v.Type() {
		case elementsType:
			v.Set(reflect.ValueOf(s.elements(v.Interface().([]Element))))
		case panesType, tabsType:
			if v.IsNil() {
				return
			}
			out := reflect.MakeSlice(v.Type(), 0, v.Len())
			for i := range v.Len() {
				body := v.Index(i).FieldByName("Body")
				had := body.Len()
				s.prune(v.Index(i))
				if had == 0 || body.Len() > 0 {
					out = reflect.Append(out, v.Index(i))
				}
			}
			v.Set(out)
		case enhancedType:
			if !v.IsNil() {
				v.Set(reflect.ValueOf(s.enhancements(v.Interface().([]Enhancement))))
			}
		default:
			for i := range v.Len() {
				s.prune(v.Index(i))
			}
		}
	case reflect.Struct:
		if v.Type() == dynamicType {
			return
		}
		for i := range v.NumField() {
			s.prune(v.Field(i))
		}
		switch x := v.Addr().Interface().(type) {
		case *Action:
			if !s.may(x.Undo) {
				x.Undo = nil
			}
		case *Collection:
			s.paging(x)
		case *Stack:
			if len(x.Enhancements) > 0 && !Portable(x) {
				x.Enhancements = nil
			}
		}
	}
}

// enhancements is es filtered as elements are, without an enhancement that
// holds a variant this version doesn't know or holds nothing after
// (sparrow.views.serving.authored_served.served_enhancements).
func (s *server) enhancements(es []Enhancement) []Enhancement {
	var out []Enhancement
	for _, e := range es {
		if !known(e.Body) {
			continue
		}
		if e.Body = s.elements(e.Body); len(e.Body) > 0 {
			out = append(out, e)
		}
	}
	return out
}

// paging gives a collection with a call and a path and no page the page of
// its call's paging fields
// (sparrow.views.serving.authored_served.authored_pages).
func (s *server) paging(c *Collection) {
	if c.Page == nil && c.Call != nil && len(c.Path) > 0 {
		if m := s.methods[c.Call.Method]; m != nil {
			c.Page = s.d.pagingIn(m, c.Path[:len(c.Path)-1])
		}
	}
}

// ownCalls is the calls an element makes itself: its call and, for a form,
// its load.
func ownCalls(e *Element) []*Call {
	switch e.Tag {
	case ElementShow:
		return []*Call{e.Show.Call}
	case ElementForm:
		return []*Call{e.Form.Call, e.Form.Load}
	case ElementAction:
		return []*Call{e.Action.Call}
	case ElementCollection:
		return []*Call{e.Collection.Call}
	case ElementRecord:
		return []*Call{e.Record.Call}
	case ElementContent:
		return []*Call{e.Content.Call}
	case ElementMetric:
		return []*Call{e.Metric.Call}
	}
	return nil
}
