package query

import (
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/impl"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/specmodel"
)

// impact is the impact of one node: what references it, covers it,
// implements it and touches it.
func (e *Engine) impact(n *resolve.Node) ImpactOut {
	out := ImpactOut{
		ReferencedBy:  e.refs(e.impactReferenced(n)),
		CoveredBy:     e.refs(e.coveredBy(n)),
		ImplementedBy: e.refs(e.implementedBy(n)),
		Surfaces:      e.refs(e.surfaces(n)),
	}
	return out
}

// impactReferenced is the reverse references, directly and through the
// features a direct referencer stands in, up to two levels.
func (e *Engine) impactReferenced(n *resolve.Node) []*resolve.Node {
	var out []*resolve.Node
	seen := map[*resolve.Node]bool{}
	add := func(x *resolve.Node) {
		if x != nil && x != n && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	direct := e.reverseRefs()[n]
	for _, d := range direct {
		add(d)
	}
	var features []*resolve.Node
	for _, d := range direct {
		if f := e.featureOf(d); f != nil && !seen[f] {
			add(f)
			features = append(features, f)
		}
	}
	for _, f := range features {
		for _, r := range e.reverseRefs()[f] {
			// The feature's own children reference it; they aren't
			// what a change to the node touches through the feature.
			if isAncestor(f, r) {
				continue
			}
			add(r)
		}
	}
	e.sortNodes(out)
	return out
}

// coveredBy are the scenarios, examples and tests that name a node, and
// a rule's own examples.
func (e *Engine) coveredBy(n *resolve.Node) []*resolve.Node {
	var out []*resolve.Node
	seen := map[*resolve.Node]bool{}
	add := func(x *resolve.Node) {
		if x != nil && x != n && !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	e.walk(func(x *resolve.Node) bool {
		k := project.KindPath(e.res.Checker, x)
		if k == "spec.example" && x.Parent == n {
			add(x)
		}
		switch {
		case k == "spec.scenario", k == "spec.example", strings.Contains(strings.ToLower(e.kindName(x)), "test"):
			for _, t := range project.HardTargets(e.res.Checker, x) {
				if t == n {
					add(x)
					break
				}
			}
		}
		return true
	})
	e.sortNodes(out)
	return out
}

// implementedBy are the std/impl projects whose implements list names a
// node or one of its ancestors.
func (e *Engine) implementedBy(n *resolve.Node) []*resolve.Node {
	var out []*resolve.Node
	e.walk(func(x *resolve.Node) bool {
		if project.KindPath(e.res.Checker, x) != "impl.project" {
			return true
		}
		for _, t := range impl.Implements(e.res.Checker, x) {
			if isAncestor(t, n) {
				out = append(out, x)
				break
			}
		}
		return true
	})
	return out
}

// surfaces are the contract nodes whose @touch names a node.
func (e *Engine) surfaces(n *resolve.Node) []*resolve.Node {
	var out []*resolve.Node
	e.walk(func(x *resolve.Node) bool {
		if specmodel.LayerOf(e.res.Checker, x) != specmodel.Contract {
			return true
		}
		for _, t := range project.AnnotationRefs(e.res.Checker, x, "touch") {
			if t == n {
				out = append(out, x)
				break
			}
		}
		return true
	})
	return out
}
