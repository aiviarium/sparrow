package agents

import (
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
)

// packageNode is a node named name in the package pkg.
func packageNode(pkg, name string) *resolve.Node {
	root := &resolve.Node{Package: &resolve.Package{Name: pkg}}
	n := &resolve.Node{Name: name, Parent: root}
	root.Children = []*resolve.Node{n}
	return n
}

// Two nodes of different packages can share a stable id. The order of the
// nodes a map holds must not depend on the map's iteration order.
func TestUniverseOrderAcrossPackages(t *testing.T) {
	a, b := packageNode("example/a", "area"), packageNode("example/b", "area")
	m := &model{t: &resolve.Tree{Root: &resolve.Node{}}, order: map[*resolve.Node]int{}}
	for i := 0; i < 100; i++ {
		// A fresh map, as readProjects fills it, iterates in a random order.
		m.implementers = map[*resolve.Node][]*proj{a: nil, b: nil}
		got := m.universe()
		if len(got) != 2 || got[0] != a || got[1] != b {
			t.Fatalf("run %d: universe %v, want [a b]", i, got)
		}
	}
}
