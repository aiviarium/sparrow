package rpc

// A service is a Sparrow facet with nothing written for it
// (sparrow.language.apis.sparrow.projection): its default facet, named
// after the packages around it, at its package's version. A service another
// service implements is a service interface instead, whose ids sparrow.lock
// holds still, and a service that a sparrow.facet's block names is in that
// facet alone.

import (
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/resolve"
)

// ServiceFacetName is the name of a service's default facet: the names of
// the packages around it, outermost first, then its own, each in lower case
// with `_` written `-`, its own left out where it's the innermost package's.
// Its version is the innermost package's, padded to three numbers, or 1.0.0.
func (m *Model) serviceFacetName(svc *resolve.Node) (name, version string) {
	var parts []string
	version = DefaultSparrowVersion
	inner := true
	for p := svc.Parent; p != nil; p = p.Parent {
		if p.Name == "" || !strings.HasSuffix(project.KindPath(m.r.c, p), "package") {
			continue
		}
		parts = append([]string{p.Name}, parts...)
		if v := bind.Text(project.KindArg(m.r.c, p, "version")); inner && v != "" {
			version = padVersion(v)
		}
		inner = false
	}
	if len(parts) == 0 || parts[len(parts)-1] != svc.Name {
		parts = append(parts, svc.Name)
	}
	for i, p := range parts {
		parts[i] = strings.ReplaceAll(strings.ToLower(p), "_", "-")
	}
	return strings.Join(parts, "."), version
}

// padVersion adds `.0` to a version up to three numbers.
func padVersion(v string) string {
	core, rest := v, ""
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		core, rest = v[:i], v[i:]
	}
	for strings.Count(core, ".") < 2 {
		core += ".0"
	}
	return core + rest
}

// defaultFacet is a synthetic facet node for a service: one service block of
// every call, each an entry as written.
func (m *Model) defaultFacet(svc *resolve.Node, calls []*resolve.Node) *bind.Facet {
	fn := &bind.Facet{Node: svc, Kind: "sparrow.facet", Transport: "sparrow"}
	if len(calls) == 0 {
		return fn
	}
	b := &bind.Binding{Node: svc, Service: svc, Kind: "sparrow.service", Transport: "sparrow", Facet: fn}
	for _, call := range calls {
		b.Entries = append(b.Entries, &bind.Entry{Name: call.Name, Call: call, Site: call.Decl, Binding: b, Place: map[string]*bind.Placement{}})
	}
	fn.Services = []*bind.Binding{b}
	return fn
}

// implemented are the services some service of the tree names in
// `implements`, each with the first that does.
func (m *Model) implemented(svcs []*resolve.Node) map[*resolve.Node]bool {
	out := map[*resolve.Node]bool{}
	for _, s := range svcs {
		for _, i := range bind.Implements(m.r.c, s) {
			if i != s {
				out[i] = true
			}
		}
	}
	return out
}

// ownCalls are the calls a service declares itself, which its facet's
// service has: with an interface, those the interface doesn't have.
func (m *Model) ownCalls(svc *resolve.Node, iface *SparrowFacet) []*resolve.Node {
	var out []*resolve.Node
	for _, ch := range svc.Children {
		if ch.Name == "" || !bind.IsExchange(m.r.c, ch) {
			continue
		}
		if iface != nil && iface.hasCall(ch.Name) {
			continue
		}
		out = append(out, ch)
	}
	return out
}

// hasCall reports whether a service interface has a call by its name.
func (f *SparrowFacet) hasCall(name string) bool {
	for _, s := range f.Services {
		for _, me := range s.Methods {
			if me.Op != nil && me.Op.Name == name {
				return true
			}
		}
	}
	return false
}

// buildServiceInterface builds a service another service implements as an
// interface without annotations, whose ids the lock holds still.
func (m *Model) buildServiceInterface(svc *resolve.Node) {
	name, version := m.serviceFacetName(svc)
	o := facetOpts{name: name, version: version, iface: true, camel: true, at: svc.Decl, service: svc, svcIface: true}
	if x := m.buildSparrow(m.defaultFacet(svc, bind.Members(m.r.c, svc)), o); x != nil {
		m.Interfaces = append(m.Interfaces, x)
		m.ifaceOf[svc] = x
	}
}

// readDefaultFacet reads a service's default facet.
func (m *Model) readDefaultFacet(svc *resolve.Node) *SparrowFacet {
	name, version := m.serviceFacetName(svc)
	o := facetOpts{name: name, version: version, camel: true, docKey: "sparrow.doc", at: svc.Decl, service: svc}
	for _, i := range bind.Implements(m.r.c, svc) {
		x := m.ifaceOf[i]
		switch {
		case x == nil || i == svc:
			m.errorf(svc.Decl, "sparrow", "facet %s implements %s, which isn't a valid sparrow.interface", name, i.Name)
		case o.implements != nil:
			m.errorf(svc.Decl, "sparrow", "facet %s implements %s already: a facet implements one interface", name, o.implements.Name)
		default:
			o.implements = x
		}
	}
	f := m.readSparrow(m.defaultFacet(svc, m.ownCalls(svc, o.implements)), o)
	if f != nil {
		m.facetOf[svc] = f
	}
	return f
}

// buildSparrowFacets builds the tree's interfaces, then reads its facets,
// the ones a sparrow.facet node writes and each service's default one, in
// the order they're declared.
func (m *Model) buildSparrowFacets(t *resolve.Tree) {
	c := m.r.c
	var svcs []*resolve.Node
	t.Walk(func(n *resolve.Node) {
		if Own(n) && n.Name != "" && bind.IsService(c, n) {
			svcs = append(svcs, n)
		}
	})
	// A service a sparrow.facet or sparrow.interface names is in it alone.
	named := map[*resolve.Node]bool{}
	for _, f := range m.Bindings.Facets {
		if Own(f.Node) {
			for _, b := range f.Services {
				named[b.Service] = true
			}
		}
	}
	for _, f := range m.Bindings.Facets {
		if f.Kind == "sparrow.interface" && Own(f.Node) {
			m.r.use(f.Node)
			if o, ok := m.readFacet(f, true); ok {
				if x := m.buildSparrow(f, o); x != nil {
					m.Interfaces = append(m.Interfaces, x)
					m.ifaceOf[f.Node] = x
				}
			}
		}
	}
	implemented := m.implemented(svcs)
	for _, svc := range svcs {
		if implemented[svc] && len(bind.Members(c, svc)) > 0 {
			m.buildServiceInterface(svc)
		}
	}
	type pending struct {
		node *resolve.Node
		read func() *SparrowFacet
	}
	var todo []pending
	for _, f := range m.Bindings.Facets {
		if f.Kind == "sparrow.facet" && Own(f.Node) {
			f := f
			todo = append(todo, pending{f.Node, func() *SparrowFacet {
				m.r.use(f.Node)
				if o, ok := m.readFacet(f, false); ok {
					return m.readSparrow(f, o)
				}
				return nil
			}})
		}
	}
	for _, svc := range svcs {
		svc := svc
		if !named[svc] && !implemented[svc] && (len(bind.Members(c, svc)) > 0) {
			todo = append(todo, pending{svc, func() *SparrowFacet { return m.readDefaultFacet(svc) }})
		}
	}
	sort.SliceStable(todo, func(i, j int) bool {
		a, b, _ := m.declOrder(todo[i].node)
		x, y, _ := m.declOrder(todo[j].node)
		return a < x || a == x && b < y
	})
	for _, p := range todo {
		if x := p.read(); x != nil {
			m.Facets = append(m.Facets, x)
		}
	}
}
