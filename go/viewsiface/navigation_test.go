package viewsiface

import (
	"reflect"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
)

func all(*schema.Method) bool { return true }

// A facet that authors no navigation is a place with its collections under
// it, and a page for each view it authors that takes no input
// (sparrow.views.navigation.derived.derived_nodes).
func TestDeriveNodes(t *testing.T) {
	for _, name := range []string{"sparrow.files", "sparrow.directory"} {
		nf := NavFacet{Facet: machines(), Interface: name, Allowed: all}
		if got := DeriveNodes(nf); len(got) != 0 {
			t.Errorf("%s exposes client calls as places: %+v", name, got)
		}
		nf.Views = map[string]uint64{"": 0}
		if len(DeriveNodes(nf)) == 0 {
			t.Errorf("%s lost its authored view", name)
		}
	}
	got := DeriveNodes(NavFacet{Facet: machines(), Views: map[string]uint64{"": 0, "board": 0, "machine": 64}, Allowed: all})
	if len(got) != 3 {
		t.Fatalf("%d nodes", len(got))
	}
	main, list, board := got[0], got[1], got[2]
	if main.ID != "main" || main.Kind != NodeArea || main.Title != "acme.machines" || main.Open == nil || main.Purpose != 0 {
		t.Errorf("main %+v", main)
	}
	if list.ID != "list-machines" || list.Kind != NodeCollection || list.Title != "Machines" || list.Purpose != PurposeBrowse || list.In.Node != "main" || list.Collection.Call.Method != 0 {
		t.Errorf("collection %+v", list)
	}
	if board.ID != "view.board" || board.Kind != NodePage || board.Open.View != "board" {
		t.Errorf("view %+v", board)
	}
	f := machines()
	f.Name = "sparrow.settings"
	f.Implements = InterfaceHash()
	if got := DeriveNodes(NavFacet{Facet: f, Allowed: all}); len(got) != 1 || got[0].Kind != NodePage || got[0].Purpose != PurposeConfigure {
		t.Errorf("a facet with views of its own: %+v", got)
	}
}

func TestMainCollection(t *testing.T) {
	f := machines()
	m := &f.Services[0].Methods[0]
	m.Name = "main"
	m.Annotations = schema.Annotations{AnnotationEffect: []byte{0x64, 'r', 'e', 'a', 'd'}}
	nodes := DeriveNodes(NavFacet{Facet: f, Allowed: all})
	if len(nodes) != 2 || nodes[1].ID != "collection.main" || nodes[1].In.Node != nodes[0].ID || nodes[1].Collection.ID != "main" {
		t.Errorf("a collection named main needs its own node under the facet: %+v", nodes)
	}
}

// The hub leaves out the nodes an owner writes wrong
// (sparrow.views.navigation.authored.malformed_nodes).
func TestAuthoredNodes(t *testing.T) {
	col := &Collection{Call: &Call{Method: 0}}
	raw, err := NavigationAnnotationOf([]NavNode{
		{ID: "hosts", Kind: NodeCollection, Collection: col},
		{ID: "hosts", Kind: NodePage},
		{ID: "Bad", Kind: NodePage},
		{ID: "both", Kind: NodePage, In: &NodeRef{Node: "hosts"}, For: &ThingKind{Kind: "host"}},
		{ID: "facet", Facet: "acme.x", Kind: NodePage},
		{ID: "no-collection", Kind: NodeSet},
		{ID: "page-with-one", Kind: NodePage, Collection: col},
		{ID: "logs", Kind: NodePage, For: &ThingKind{Kind: "host"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	got := AuthoredNodes(schema.Annotations{NavigationAnnotation: raw})
	if len(got) != 2 || got[0].ID != "hosts" || got[1].ID != "logs" {
		t.Fatalf("%+v", got)
	}
	if AuthoredNodes(schema.Annotations{NavigationAnnotation: []byte{0xf6}}) != nil || AuthoredNodes(nil) != nil {
		t.Fatal("a malformed annotation counts as absent")
	}
}

// The merge marks each node with its facet, brings the facets of one
// interface under a node of it, attaches nodes to another facet's things,
// and leaves out what a caller can't use with what stands in it
// (sparrow.views.navigation.merging).
func TestMerge(t *testing.T) {
	authored := func(name string, nodes ...NavNode) *schema.Facet {
		f := machines()
		f.Name = name
		raw, err := NavigationAnnotationOf(nodes)
		if err != nil {
			t.Fatal(err)
		}
		f.Annotations = schema.Annotations{NavigationAnnotation: raw}
		return f
	}
	hosts := authored("link-1/acme.hosts",
		NavNode{ID: "hosts", Kind: NodeCollection, For: &ThingKind{Kind: "machine", Facet: "acme.machines"}, Collection: &Collection{Call: &Call{Method: 0, Set: []Assign{{To: []uint64{0}, From: Source{Tag: SourceItem, Item: []uint64{}}}}}}},
		NavNode{ID: "danger", Kind: NodeCollection, Collection: &Collection{Call: &Call{Method: 3}}},
		NavNode{ID: "under-danger", Kind: NodePage, In: &NodeRef{Node: "danger"}},
		NavNode{ID: "elsewhere", Kind: NodePage, In: &NodeRef{Node: "x", Facet: "acme.gone"}},
		NavNode{ID: "orphan-kind", Kind: NodePage, For: &ThingKind{Kind: "x", Facet: "acme.gone"}},
		NavNode{ID: "badged", Kind: NodePage, Badge: &Badge{Call: Call{Method: 3}}},
	)
	a, b := machines(), machines()
	a.Name, b.Name = "link-1/acme.machines", "link-2/acme.machines"
	b.Annotations = schema.Annotations{AnnotationCategory: []byte{0x63, 'O', 'p', 's'}}
	got := Merge([]NavFacet{
		{Facet: hosts, Allowed: useOnly},
		{Facet: b, Interface: "acme.machine", Allowed: useOnly},
		{Facet: a, Interface: "acme.machine", Allowed: useOnly},
	}).Nodes
	ids := []string{}
	for _, n := range got {
		ids = append(ids, n.Facet+":"+n.ID)
	}
	want := []string{"sparrow.views:interface.acme.machine", "link-1/acme.hosts:hosts", "link-1/acme.hosts:elsewhere", "link-1/acme.hosts:badged",
		"link-1/acme.machines:main", "link-1/acme.machines:list-machines", "link-2/acme.machines:main", "link-2/acme.machines:list-machines"}
	if !reflect.DeepEqual(ids, want) {
		t.Fatalf("nodes %v\nwant %v", ids, want)
	}
	if got[0].Title != "acme.machine" || got[0].Group != "" || got[4].In == nil || got[4].In.Node != "interface.acme.machine" || got[6].In.Facet != FacetName {
		t.Errorf("interface node %+v, roots %+v %+v", got[0], got[4].In, got[6].In)
	}
	if got[1].For.Facet != "link-1/acme.machines" || got[2].In != nil || got[3].Badge != nil {
		t.Errorf("hosts %+v, elsewhere %+v, badged %+v", got[1].For, got[2].In, got[3].Badge)
	}
	if got[5].Collection.Page == nil || got[5].Facet != "link-1/acme.machines" {
		t.Errorf("a derived collection is served as an authored one: %+v", got[5].Collection)
	}
}
