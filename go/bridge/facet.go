package bridge

import (
	"sort"
	"strings"
	"sync"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// Shape is how a method is called.
type Shape uint8

// The shapes of sparrow.bridges.annotations.carried_method.
const (
	Unary Shape = iota
	Notification
	ServerStream
	ClientStream
	BidiStream
)

// Method is a method of a facet as the bridges see it.
type Method struct {
	Service *schema.Service
	Def     *schema.Method
	Shape   Shape
	// Input and Output are the types of one message: a stream's items.
	Input, Output schema.TypeRef
	// Plain is false when a byte stream is reachable from the input or the
	// output; no protocol carries such a method but HTTP a byte method.
	Plain bool
	// Download and Upload make it a byte method
	// (sparrow.bridges.http.host.byte_method): its output is a byte stream,
	// and Upload is the path of the byte stream in its input, the empty path
	// for an input that is one, and nil for none.
	Download bool
	Upload   []uint64
	// Default is the default HTTP route, `POST /sparrow/call/<facet>/<method>`
	// (sparrow.bridges.http.host.default_route), nil where HTTP doesn't
	// carry the method. Route is the route its `sparrow.http` annotation
	// gives, nil where there is none or HTTP doesn't carry the method there.
	Default, Route *Route
}

// Facet is the mapping of one facet definition.
type Facet struct {
	// Def is the definition. It may be a shared copy that has neither the
	// facet's ID nor its name, which a bridge takes from the facet it serves.
	Def *schema.Facet
	// BasePath is the `basePath` of the facet's `sparrow.http`: empty, or
	// starting with a slash.
	BasePath string
	// Methods lists every method in the order of its service, with the
	// methods that have a route also in Routed by MethodId.
	Methods []*Method
	Routed  []*Method

	idx   map[uint64]*schema.TypeDef
	names map[string]*Method
	ext   sync.Map
}

type facetKey struct{}

// For returns the mapping of a facet's definition. It is computed once per
// sealed definition, so every caller shares it, and it must not be changed.
func For(f *schema.Facet) *Facet {
	v, _ := f.Derived(facetKey{}, func(d *schema.Facet) (any, error) { return build(d), nil })
	return v.(*Facet)
}

// Ext returns what mk derived for key from this mapping, running it once:
// where another protocol keeps its own mapping of the definition.
func (f *Facet) Ext(key any, mk func(*Facet) any) any {
	if v, ok := f.ext.Load(key); ok {
		return v
	}
	v, _ := f.ext.LoadOrStore(key, mk(f))
	return v
}

// Lookup finds a method by the name the default route takes: the method's
// name, which is none where two services have a method of it, or its
// service's name, a dot and its name (sparrow.bridges.http.host.default_route).
func (f *Facet) Lookup(name string) *Method { return f.names[name] }

// CallName is what the default route calls a method: its name, or its
// service's name, a dot and its name where another service has a method of
// that name.
func (f *Facet) CallName(m *Method) string {
	if f.names[m.Def.Name] == m {
		return m.Def.Name
	}
	return m.Service.Name + "." + m.Def.Name
}

// Struct returns the struct a type is, through aliases, or nil.
func (f *Facet) Struct(t schema.TypeRef) *schema.TypeDef { return structOf(f.idx, t) }

func build(def *schema.Facet) *Facet {
	idx := def.TypeIndex()
	f := &Facet{Def: def, idx: idx, names: map[string]*Method{}}
	if r, ok := Annotation(def.Annotations, "sparrow.http"); ok {
		if p, _ := r.Text("basePath"); r.Valid() && (p == "" || p[0] == '/') {
			f.BasePath = strings.TrimRight(p, "/")
		}
	}
	bare := map[string]int{}
	for i := range def.Services {
		s := &def.Services[i]
		for j := range s.Methods {
			m := newMethod(idx, s, &s.Methods[j])
			f.Methods = append(f.Methods, m)
			f.names[s.Name+"."+m.Def.Name] = m
			bare[m.Def.Name]++
		}
	}
	for _, m := range f.Methods {
		if bare[m.Def.Name] == 1 {
			f.names[m.Def.Name] = m
		}
		m.Default = defaultRoute(m)
		if m.Default != nil && m.Plain {
			m.Route = parseRoute(f, idx, m)
		}
		if m.Route != nil {
			f.Routed = append(f.Routed, m)
		}
	}
	sort.Slice(f.Routed, func(i, j int) bool { return f.Routed[i].Def.ID < f.Routed[j].Def.ID })
	return f
}

func newMethod(idx map[uint64]*schema.TypeDef, s *schema.Service, d *schema.Method) *Method {
	m := &Method{Service: s, Def: d, Input: d.Input, Output: d.Output,
		Plain: !schema.ReachesByteStream(d.Input, idx) && !schema.ReachesByteStream(d.Output, idx)}
	in, out := d.Input.Kind == schema.RefStream, d.Output.Kind == schema.RefStream
	switch {
	case d.IsNotification():
		m.Shape = Notification
	case in && out:
		m.Shape = BidiStream
	case in:
		m.Shape = ClientStream
	case out:
		m.Shape = ServerStream
	}
	if in {
		m.Input = *d.Input.Elem
	}
	if out {
		m.Output = *d.Output.Elem
	}
	if !m.Plain && m.Shape == Unary {
		up, ok := viewsiface.Upload(idx, d.Input)
		down := viewsiface.IsDownload(idx, d)
		if ok && (down || !schema.ReachesByteStream(d.Output, idx)) && (down || up != nil) {
			m.Download, m.Upload = down, up
		}
	}
	return m
}

// Bytes reports whether the method is a byte method, which HTTP carries on
// its default route alone.
func (m *Method) Bytes() bool { return m.Download || m.Upload != nil }

// Carried reports whether HTTP carries the method: any shape but a bidi
// stream, with no byte stream in its types unless it is a byte method.
func (m *Method) Carried() bool { return (m.Plain || m.Bytes()) && m.Shape != BidiStream }
