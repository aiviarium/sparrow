package viewsiface

import "github.com/aiviarium/sparrow/go/schema"

// Served is an authored view of a facet as the hub's views facet serves it to
// a caller (sparrow.views.serving.authored_served): without the elements whose
// calls the caller may not make, with the paging of its collections' calls,
// and with its rest, where it asks for it: the main view derived from the
// methods it names nowhere, which a view authored for some of a facet's
// methods leaves to be reached. allowed says which methods the caller may
// call. v is changed in place, and returned.
func Served(f *schema.Facet, v *View, allowed func(*schema.Method) bool) *View {
	named := map[uint64]bool{}
	walkCalls(v, func(c *Call) { named[c.Method] = true })
	s := &server{d: newDeriver(f, allowed), methods: map[uint64]*schema.Method{}}
	for i := range f.Services {
		for j := range f.Services[i].Methods {
			m := &f.Services[i].Methods[j]
			s.methods[m.ID] = m
		}
	}
	v.Actions = s.elements(v.Actions)
	v.Body = s.elements(v.Body)
	if v.Body == nil {
		v.Body = []Element{}
	}
	if v.Rest != "" { // sparrow.views.serving.authored_served.rest_appended
		rest := Derive(f, nil, func(m *schema.Method) bool { return allowed(m) && !named[m.ID] }).Body
		if len(rest) > 0 {
			v.Body = append(v.Body, Element{Tag: ElementSection, Section: Section{Title: v.Rest, Collapsed: true, Body: rest}})
		}
	}
	return v
}

type server struct {
	d       *deriver
	methods map[uint64]*schema.Method
}

// may reports whether the caller may make a call: a method the facet doesn't
// have is left to the renderer, which notes it.
func (s *server) may(c *Call) bool {
	m := s.methods[c.Method]
	return m == nil || s.d.allowed(m)
}

// elements is es without the elements the caller may not use
// (sparrow.views.serving.authored_served.allowed_elements); nil stays nil.
func (s *server) elements(es []Element) []Element {
	if es == nil {
		return nil
	}
	out := []Element{}
	for _, e := range es {
		if s.element(&e) {
			out = append(out, e)
		}
	}
	return out
}

// element filters what e holds and reports whether it is kept.
func (s *server) element(e *Element) bool {
	if e.Tag > ElementEmbed {
		return false // a variant this version doesn't know: its calls can't be told
	}
	for _, c := range ownCalls(e) {
		if !s.may(c) {
			return false
		}
	}
	keep := func(b []Element) ([]Element, bool) {
		had := len(b) > 0
		b = s.elements(b)
		return b, !had || len(b) > 0
	}
	ok := true
	switch e.Tag {
	case ElementShow:
		s.display(e.Show.Display)
	case ElementForm:
		s.action(&e.Form.Action)
		for i := range e.Form.Fields {
			e.Form.Fields[i].Options = s.collection(e.Form.Fields[i].Options)
		}
	case ElementAction:
		s.action(&e.Action)
	case ElementSection:
		e.Section.Body, ok = keep(e.Section.Body)
	case ElementCollection:
		ok = s.collection(&e.Collection) != nil
	case ElementRecord:
		e.Record.Actions = s.elements(e.Record.Actions)
	case ElementContent:
		e.Content.Actions = s.elements(e.Content.Actions)
	case ElementTabs:
		had := len(e.Tabs) > 0
		var tabs []Section
		for _, t := range e.Tabs {
			if b, kept := keep(t.Body); kept {
				t.Body = b
				tabs = append(tabs, t)
			}
		}
		e.Tabs, ok = tabs, !had || len(tabs) > 0
	case ElementEmbed:
		e.Embed.Fallback = s.elements(e.Embed.Fallback)
	}
	return ok
}

func (s *server) action(a *Action) { s.display(a.Result) }

func (s *server) display(d *Display) {
	if d != nil {
		d.Each = s.elements(d.Each)
	}
}

// collection is c as the caller gets it, nil where it is left out: its
// actions, its add and its filters' options filtered, and the page of its
// call's paging fields where it has none
// (sparrow.views.serving.authored_served.authored_pages).
func (s *server) collection(c *Collection) *Collection {
	if c == nil || c.Call != nil && !s.may(c.Call) {
		return nil
	}
	c.Actions = s.elements(c.Actions)
	if c.Add != nil {
		e := Element{Tag: ElementForm, Form: *c.Add}
		if c.Add = nil; s.element(&e) {
			c.Add = &e.Form
		}
	}
	for i := range c.Filters {
		c.Filters[i].Options = s.collection(c.Filters[i].Options)
	}
	if c.Page == nil && c.Call != nil && len(c.Path) > 0 {
		if m := s.methods[c.Call.Method]; m != nil {
			c.Page = s.d.pagingIn(m, c.Path[:len(c.Path)-1])
		}
	}
	return c
}

// ownCalls is the calls an element makes itself: its call and, for a form,
// its load.
func ownCalls(e *Element) []*Call {
	var out []*Call
	add := func(c *Call) {
		if c != nil {
			out = append(out, c)
		}
	}
	switch e.Tag {
	case ElementShow:
		add(e.Show.Call)
	case ElementForm:
		add(&e.Form.Call)
		add(e.Form.Load)
	case ElementAction:
		add(&e.Action.Call)
	case ElementCollection:
		add(e.Collection.Call)
	case ElementRecord:
		add(e.Record.Call)
	case ElementContent:
		add(e.Content.Call)
	case ElementMetric:
		add(e.Metric.Call)
	}
	return out
}

// walkCalls calls f with every call of a view
// (sparrow.views.serving.authored_served.named_method).
func walkCalls(v *View, f func(*Call)) {
	var els func([]Element)
	var coll func(*Collection)
	display := func(d *Display) {
		if d != nil {
			els(d.Each)
		}
	}
	fields := func(fs []FormField) {
		for i := range fs {
			coll(fs[i].Options)
		}
	}
	form := func(x *Form) {
		display(x.Result)
		fields(x.Fields)
	}
	coll = func(c *Collection) {
		if c == nil {
			return
		}
		if c.Call != nil {
			f(c.Call)
		}
		els(c.Actions)
		if c.Add != nil {
			f(&c.Add.Call)
			if c.Add.Load != nil {
				f(c.Add.Load)
			}
			form(c.Add)
		}
		fields(c.Filters)
	}
	els = func(es []Element) {
		for i := range es {
			e := &es[i]
			if e.Tag != ElementCollection {
				for _, c := range ownCalls(e) {
					f(c)
				}
			}
			switch e.Tag {
			case ElementShow:
				display(e.Show.Display)
			case ElementForm:
				form(&e.Form)
			case ElementAction:
				display(e.Action.Result)
			case ElementSection:
				els(e.Section.Body)
			case ElementCollection:
				coll(&e.Collection)
			case ElementRecord:
				els(e.Record.Actions)
			case ElementContent:
				els(e.Content.Actions)
			case ElementTabs:
				for _, t := range e.Tabs {
					els(t.Body)
				}
			case ElementEmbed:
				els(e.Embed.Fallback)
			}
		}
	}
	els(v.Actions)
	els(v.Body)
}
