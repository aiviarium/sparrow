package rpc

// The navigation a facet authors (sparrow.language.apis.sparrow.descriptions.authored_navigation):
// the `nav(id, value)` statements of std/sparrow, written in its
// `sparrow.navigation` annotation, in the order written, each node checked as
// a view is.

import (
	"strconv"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// A navNode is one nav(…) statement while its facet's nodes are compiled.
type navNode struct {
	v  *viewCompiler
	n  viewsiface.NavNode
	mm map[string]ast.Expr
}

// navigationAnnotation is the value of the facet's `sparrow.navigation`
// annotation, or nil where it authors no navigation or a node is wrong.
func (m *Model) navigationAnnotation(f *SparrowFacet) cbor.Raw {
	if len(f.navs) == 0 {
		return nil
	}
	var nodes []*navNode
	byID := map[string]*navNode{}
	for _, s := range f.navs {
		c := &navNode{v: m.newCompiler(f, s.Args)}
		c.n.ID = s.Args.String(0, "id")
		c.mm = c.v.members(s.Args.Get(1, "value"), &c.n)
		c.head(s, byID)
		nodes = append(nodes, c)
	}
	out := make([]viewsiface.NavNode, len(nodes))
	for i, c := range nodes {
		c.check(f, byID)
		if c.mm != nil {
			item := c.item(byID, len(nodes))
			c.v.apply(&c.n, c.mm, scope{item: item}, "id", "facet", "kind", "in", "for", "badge", "collection", "files")
			if x := c.mm["collection"]; x != nil {
				collection, entry := c.v.collection(x, item)
				c.n.Collection = &collection
				if c.n.Kind == viewsiface.NodeCollection {
					item = entry
				}
			}
			if x := c.mm["files"]; x != nil {
				c.n.Files = listOf[viewsiface.FileRoot](c.v, x, scope{item: item})
			}
			c.badge(byID)
		}
		if c.v.failed {
			return nil
		}
		out[i] = c.n
	}
	raw, err := viewsiface.NavigationAnnotationOf(out)
	switch {
	case err != nil:
		m.errorf(f.navs[0].Site(), "sparrow", "the navigation of %s can't be encoded: %v", f.Name, err)
	case len(raw) > maxViews:
		m.errorf(f.navs[0].Site(), "sparrow", "the navigation of %s takes %d bytes, over the 64 KiB an annotation may hold", f.Name, len(raw))
	default:
		return raw
	}
	return nil
}

// head reads what the rest of the facet's nodes depend on: a node's id, which
// the node leaves to the statement, and where it stands.
func (c *navNode) head(s *bind.Stmt, byID map[string]*navNode) {
	v := c.v
	switch id := c.n.ID; {
	case id != "" && !viewsiface.ValidName(id):
		v.m.errorf(s.Site(), "sparrow", "%s isn't a node id: it has the grammar a-z0-9- and . between names, as notes.history", strconv.Quote(id))
		v.failed = true
	case byID[id] != nil:
		v.m.errorf(s.Site(), "sparrow", "two nodes of %s have the id %s", v.f.Name, strconv.Quote(id))
		v.failed = true
	default:
		byID[id] = c
	}
	for _, name := range []string{"id", "facet"} {
		if x := c.mm[name]; x != nil {
			v.errorf(x, "a node has no %s of its own to write: its id is the first argument of nav(…), and the hub names its facet", name)
		}
	}
	if x := c.mm["kind"]; x != nil {
		c.n.Kind = viewsiface.NodeKind(v.enum(x, "kind", enumValues()["NodeKind"]))
	}
	if x := c.mm["in"]; x != nil {
		c.n.In = pointerTo[viewsiface.NodeRef](v, x, scope{})
	}
	if x := c.mm["for"]; x != nil {
		c.n.For = pointerTo[viewsiface.ThingKind](v, x, scope{})
	}
}

// check reports a node that stands in and for something, in a node the facet
// lacks or for a kind it lacks, and one whose kind and collection don't match
// (sparrow.views.navigation.authored).
func (c *navNode) check(f *SparrowFacet, byID map[string]*navNode) {
	v, n := c.v, &c.n
	switch {
	case n.In != nil && n.For != nil:
		v.errorf(c.mm["for"], "a node stands in a node or for a kind of thing, not both")
	case n.In != nil && n.In.Facet == "" && byID[n.In.Node] == nil:
		v.errorf(c.mm["in"], "%s has no node %s for the node %s to stand in", f.Name, strconv.Quote(n.In.Node), strconv.Quote(n.ID))
	case n.For != nil && n.For.Facet == "" && c.thing() == nil:
		v.errorf(c.mm["for"], "%s has no thing of the kind %s: the kind is the name of a struct with a key, in words, in lower case, joined by -", f.Name, strconv.Quote(n.For.Kind))
	}
	holds := n.Kind == viewsiface.NodeCollection || n.Kind == viewsiface.NodeSet
	switch {
	case c.mm == nil || c.mm["kind"] == nil:
	case holds && c.mm["collection"] == nil:
		v.errorf(c.mm["kind"], "a node of this kind holds a collection: write collection = {…}")
	case !holds && c.mm["collection"] != nil:
		v.errorf(c.mm["collection"], "only a node of kind collection or set holds a collection")
	}
}

// thing is the struct of the facet a node stands for: the kind it is for is
// its thing view name (sparrow.views.derived.thing_view_name).
func (c *navNode) thing() *SparrowType {
	defs := c.v.f.typeDefs()
	for _, t := range c.v.f.Types {
		if t.Kind != schema.KindStruct || t.Method != nil || t.def == nil ||
			viewsiface.ThingViewName(t.Name) != c.n.For.Kind {
			continue
		}
		keys := 0
		for _, r := range viewsiface.Roles(defs, t.def) {
			if r == viewsiface.RoleID {
				keys++
			}
		}
		if keys == 1 {
			return t
		}
	}
	return nil
}

// item is the thing at hand of a node (sparrow.views.navigation.node_thing):
// the key of the thing a node stands for, and of the nodes in it. Where it is
// the key of another facet's thing, its type is unknown here. depth bounds the
// walk up the nodes it stands in.
func (c *navNode) item(byID map[string]*navNode, depth int) atHand {
	switch n := c.n; {
	case n.For != nil && n.For.Facet != "":
		return otherType
	case n.For != nil:
		if t := c.thing(); t != nil {
			return c.v.keyOf(at(SparrowRef{Kind: schema.RefNamed, Type: t}))
		}
	case n.In != nil && n.In.Facet != "":
		return otherType
	case n.In != nil && depth > 0:
		if p := byID[n.In.Node]; p != nil {
			return p.item(byID, depth-1)
		}
	}
	return atHand{}
}

// badge compiles a node's badge: a call, with the thing at hand, and the
// path of its result that is drawn.
func (c *navNode) badge(byID map[string]*navNode) {
	x := c.mm["badge"]
	if x == nil {
		return
	}
	v := c.v
	var b viewsiface.Badge
	mm := v.members(x, &b)
	if mm == nil {
		return
	}
	var res atHand
	if y := mm["call"]; y != nil {
		var me *SparrowMethod
		b.Call, me = v.call(y, c.item(byID, len(byID)))
		res = result(me)
	}
	if y := mm["path"]; y != nil {
		b.Path, _ = v.path(y, res, "the call's result")
	}
	c.n.Badge = &b
}
