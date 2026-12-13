package viewsiface

import (
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// The navigation of a hub's facets (sparrow.views.navigation): the nodes a
// facet authors or the hub derives for it, and their merge into one
// navigation for a caller.

// nodeID is the grammar of a node's id (sparrow.views.navigation.authored.node_ids).
var nodeID = regexp.MustCompile(`^[a-z0-9-]+(\.[a-z0-9-]+)*$`)

// AuthoredNodes reads the nodes of a facet's sparrow.navigation annotation,
// without those the hub leaves out
// (sparrow.views.navigation.authored.malformed_nodes); nil where the
// annotation is absent or malformed (malformed_navigation).
func AuthoredNodes(ann schema.Annotations) []NavNode {
	raw, ok := ann[NavigationAnnotation]
	if !ok || len(raw) > maxAuthored {
		return nil
	}
	n, err := DecodeNavigation(raw)
	if err != nil {
		return nil
	}
	out := []NavNode{}
	seen := map[string]bool{}
	for _, x := range n.Nodes {
		holds := x.Kind == NodeCollection || x.Kind == NodeSet
		if !nodeID.MatchString(x.ID) || seen[x.ID] || x.In != nil && x.For != nil || x.Facet != "" || holds != (x.Collection != nil) {
			continue
		}
		seen[x.ID] = true
		out = append(out, x)
	}
	return out
}

// NavigationAnnotationOf encodes nodes as the value of a facet's
// sparrow.navigation annotation.
func NavigationAnnotationOf(nodes []NavNode) (cbor.Raw, error) {
	return EncodeNavigation(Navigation{Nodes: nodes})
}

// A NavFacet is a facet of a caller's schema as the merge reads it.
type NavFacet struct {
	Facet *schema.Facet // as the caller's schema lists it
	// Views are the input types of the views the facet authors, by name,
	// from its annotation and its view assets.
	Views map[string]uint64
	// Interface is the name of the interface the facet implements, as the
	// schema's sparrow.interfaces names it, or "".
	Interface string
	Allowed   func(*schema.Method) bool
}

// OwnViews reports whether a facet serves its own views: it implements
// sparrow.views, or names the facet that builds them.
func OwnViews(f *schema.Facet) bool {
	return Implements(f) || textOf(f.Annotations, Annotation) != ""
}

// ClientFacet reports whether f is a facet a client works through
// (sparrow.views.rendering.finding.client_facet): one of the hub's facets
// every session calls, or one with no view of its own, authored or served,
// whose derived main view for a caller that may call everything is empty.
// views are the names of the views it authors.
func ClientFacet(f *schema.Facet, views []string) bool {
	switch f.Name {
	case FacetName, "sparrow.interfaces", "sparrow.nodes":
		return true
	}
	if OwnViews(f) || len(views) > 0 {
		return false
	}
	v := Derive(f, nil, func(*schema.Method) bool { return true })
	return len(v.Body) == 0 && len(v.Actions) == 0
}

// DeriveNodes is the nodes the hub derives for a facet that authors none
// (sparrow.views.navigation.derived.derived_nodes and own_derived_nodes).
func DeriveNodes(nf NavFacet) []NavNode {
	f := nf.Facet
	// sparrow.views.navigation.derived.client_services
	if (nf.Interface == "sparrow.files" || nf.Interface == "sparrow.directory") && len(nf.Views) == 0 && !OwnViews(f) {
		return nil
	}
	name := f.Name[strings.LastIndex(f.Name, "/")+1:]
	main := NavNode{ID: "main", Kind: NodePage, Title: facetTitle(f), Icon: IconName(f.Annotations),
		Group: Category(f.Annotations), Open: &ViewLink{}}
	if strings.HasPrefix(name, "sparrow.") {
		main.Purpose = PurposeConfigure
	}
	if OwnViews(f) {
		return []NavNode{main}
	}
	nodes := []NavNode{main}
	in := &NodeRef{Node: "main"}
	d := newDeriver(f, nf.Allowed)
	for _, e := range Derive(f, nil, nf.Allowed).Body {
		if e.Tag != ElementCollection || e.Collection.Call == nil {
			continue
		}
		c := e.Collection
		nodes[0].Kind = NodeArea
		id := c.ID
		if id == main.ID {
			id = "collection." + id
		}
		nodes = append(nodes, NavNode{ID: id, Kind: NodeCollection, Purpose: PurposeBrowse, Title: d.plainTitle(c.Call.Method), In: in, Collection: &c})
	}
	for _, v := range slices.Sorted(maps.Keys(nf.Views)) {
		if v != "" && nf.Views[v] == 0 {
			nodes = append(nodes, NavNode{ID: "view." + v, Kind: NodePage, In: in, Open: &ViewLink{View: v}})
		}
	}
	return nodes
}

// plainTitle is sparrow.views.navigation.derived.plain_title of a method.
func (d *deriver) plainTitle(id uint64) string {
	for _, m := range d.methods {
		if m.ID != id {
			continue
		}
		if t := textOf(m.Annotations, AnnotationTitle); t != "" {
			return t
		}
		words := NameInWords(m.Name)
		first, rest, ok := strings.Cut(words, " ")
		if !ok || effectWords[strings.ToLower(first)] != EffectRead {
			return words
		}
		r := []rune(rest)
		r[0] = unicode.ToUpper(r[0])
		return string(r)
	}
	return ""
}

// facetTitle is a facet's title: its sparrow.title, or its listed name.
func facetTitle(f *schema.Facet) string {
	if t := textOf(f.Annotations, AnnotationTitle); t != "" {
		return t
	}
	return f.Name
}

// NamedFacet is the facet a name in a view of the facet listed as own
// names (sparrow.views.descriptions.references.named_facet): the name with
// the link steps that stand before own.
func NamedFacet(own, name string) string {
	return own[:strings.LastIndex(own, "/")+1] + name
}

// Merge is the merged navigation of a caller's schema
// (sparrow.views.navigation.merging.merged), of the facets fs, which leave
// out the facets a client works through.
func Merge(fs []NavFacet) Navigation {
	fs = slices.Clone(fs)
	slices.SortFunc(fs, func(a, b NavFacet) int { return strings.Compare(a.Facet.Name, b.Facet.Name) })
	type key struct{ facet, id string }
	var nodes []NavNode
	gone := map[key]bool{}
	for _, nf := range fs {
		own := AuthoredNodes(nf.Facet.Annotations)
		if own == nil {
			own = DeriveNodes(nf)
		}
		s := newServer(nf.Facet, nf.Allowed)
		for _, n := range own {
			n.Facet = nf.Facet.Name
			if n.In != nil && n.In.Facet != "" {
				n.In.Facet = NamedFacet(n.Facet, n.In.Facet)
			}
			if n.For != nil && n.For.Facet != "" {
				n.For.Facet = NamedFacet(n.Facet, n.For.Facet)
			}
			for i := range n.Files {
				if src := n.Files[i].Facet; src != nil && src.Tag == SourceValue && src.Value.Tag == LiteralText {
					src.Value.Text = NamedFacet(n.Facet, src.Value.Text)
				}
			}
			// sparrow.views.navigation.merging.allowed_nodes
			if n.Collection != nil && !s.may(n.Collection.Call) {
				gone[key{n.Facet, n.ID}] = true
				continue
			}
			if n.Collection != nil {
				s.prune(reflect.ValueOf(n.Collection).Elem())
			}
			if n.Badge != nil && !s.may(&n.Badge.Call) {
				n.Badge = nil
			}
			nodes = append(nodes, n)
		}
	}
	parent := func(n *NavNode) key {
		f := n.Facet
		if n.In.Facet != "" {
			f = n.In.Facet
		}
		return key{f, n.In.Node}
	}
	// sparrow.views.navigation.merging.orphans: a node in one left out goes
	// with it, as one for a kind of a facet with no nodes does.
	for changed := true; changed; {
		changed = false
		held := map[string]bool{}
		for _, n := range nodes {
			held[n.Facet] = true
		}
		nodes = slices.DeleteFunc(nodes, func(n NavNode) bool {
			out := n.In != nil && gone[parent(&n)] || n.For != nil && !held[cmpOr(n.For.Facet, n.Facet)]
			if out {
				gone[key{n.Facet, n.ID}], changed = true, true
			}
			return out
		})
	}
	ids := map[key]bool{}
	for _, n := range nodes {
		ids[key{n.Facet, n.ID}] = true
	}
	for i := range nodes {
		if n := &nodes[i]; n.In != nil && !ids[parent(n)] {
			n.In = nil
		}
	}
	return Navigation{Nodes: append(interfaceNodes(fs, nodes), nodes...)}
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// interfaceNodes adds a node for each shared interface and puts the root
// nodes of its facets in it
// (sparrow.views.navigation.merging.interface_nodes).
func interfaceNodes(fs []NavFacet, nodes []NavNode) []NavNode {
	held := map[string]bool{}
	for _, n := range nodes {
		held[n.Facet] = true
	}
	by := map[string][]*schema.Facet{}
	for _, nf := range fs {
		if nf.Interface != "" && !strings.HasPrefix(nf.Interface, "sparrow.") && held[nf.Facet.Name] {
			by[nf.Interface] = append(by[nf.Interface], nf.Facet)
		}
	}
	var out []NavNode
	for _, name := range slices.Sorted(maps.Keys(by)) {
		facets := by[name]
		if len(facets) < 2 {
			continue
		}
		node := NavNode{ID: "interface." + name, Facet: FacetName, Kind: NodeArea, Title: name}
		titles, groups := map[string]bool{}, map[string]bool{}
		for _, f := range facets {
			if t := textOf(f.Annotations, AnnotationTitle); t != "" {
				titles[t] = true
			}
		}
		if len(titles) == 1 {
			for t := range titles {
				node.Title = t
			}
		}
		var roots []*NavNode
		for i := range nodes {
			if n := &nodes[i]; n.In == nil && n.For == nil && slices.ContainsFunc(facets, func(f *schema.Facet) bool { return f.Name == n.Facet }) {
				roots = append(roots, n)
				groups[n.Group] = true
			}
		}
		if len(groups) == 1 {
			node.Group = roots[0].Group
		}
		for _, n := range roots {
			n.In = &NodeRef{Node: node.ID, Facet: FacetName}
		}
		out = append(out, node)
	}
	return out
}

// InterfaceNames reads a schema's sparrow.interfaces, a map from an
// interface hash to its [name, version], as the name of each by its hash;
// none where it is malformed.
func InterfaceNames(raw cbor.Raw) map[string]string {
	out := map[string]string{}
	if raw == nil {
		return out
	}
	d := cbor.NewDecoder(raw)
	n, err := d.MapHead()
	for i := 0; err == nil && i < n; i++ {
		var h []byte
		var name string
		if h, err = d.Bytes(); err != nil {
			break
		}
		if _, err = d.ArrayHead(); err != nil {
			break
		}
		if name, err = d.Text(); err == nil {
			err = d.Skip()
		}
		out[string(h)] = name
	}
	if err != nil {
		return map[string]string{}
	}
	return out
}
