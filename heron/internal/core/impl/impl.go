// Package impl reads the std/impl projects of a tree and the nodes they
// implement, and how much of a contract their entries carry out.
package impl

import (
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/lang/types"

	"github.com/aiviarium/sparrow/go/lang/project"
	// Heron's standard packages, which register with the resolver.
	_ "github.com/aiviarium/sparrow/heron/std"
)

// IsProject reports whether a node is a std/impl project.
func IsProject(c *types.Checker, n *resolve.Node) bool {
	return n != nil && project.KindPath(c, n) == "impl.project"
}

// Projects are the tree's own std/impl projects in tree order, the project
// at "." among them.
func Projects(t *resolve.Tree, c *types.Checker) []*resolve.Node {
	var out []*resolve.Node
	if t == nil {
		return out
	}
	project.Own(t, func(n *resolve.Node) bool {
		if IsProject(c, n) {
			out = append(out, n)
		}
		return true
	})
	return out
}

// ProjectPath is the folder a project stands for as written, such as
// "./payments", or "" when it names none.
func ProjectPath(c *types.Checker, proj *resolve.Node) string {
	if e := project.KindArg(c, proj, "path"); e != nil {
		if s, ok := resolve.StringValue(e.Syntax()); ok {
			return s
		}
	}
	return ""
}

// Implements are the nodes a project's `implements` field names, each once,
// in the order written.
func Implements(c *types.Checker, proj *resolve.Node) []*resolve.Node {
	return fieldRefs(c, proj, "implements")
}

// PathRule narrows an implemented subtree to a file pattern.
type PathRule struct {
	Target  *resolve.Node
	Pattern string
}

// PathRules are the entries of a project's `paths` field in the order
// written. A rule whose key names no node has a nil Target. A dotted key,
// such as `checkout.receipts`, names the node its whole path names.
func PathRules(c *types.Checker, proj *resolve.Node) []PathRule {
	ch := proj.Child("paths")
	if ch == nil {
		return nil
	}
	var out []PathRule
	for _, e := range ch.Children {
		target := project.RefTarget(c, e.Decl.N, e.Decl)
		if target == nil && e.ValueSite.N != nil {
			target = project.RefTarget(c, e.ValueSite.N, e.ValueSite)
		}
		out = append(out, PathRule{Target: target, Pattern: entryPattern(e)})
	}
	return out
}

// entryPattern is the string an entry maps its key to, the entry of the last
// segment of a dotted key holding it.
func entryPattern(e *resolve.Node) string {
	for e != nil {
		if e.Value != nil {
			v, _ := resolve.StringValue(e.Value.Syntax())
			return v
		}
		if len(e.Children) == 0 {
			return ""
		}
		e = e.Children[0]
	}
	return ""
}

// fieldRefs are the nodes a field's value names, each once.
func fieldRefs(c *types.Checker, n *resolve.Node, name string) []*resolve.Node {
	ch := n.Child(name)
	if ch == nil {
		return nil
	}
	var out []*resolve.Node
	seen := map[*resolve.Node]bool{}
	add := func(root *syntax.Node) {
		if root == nil {
			return
		}
		root.Walk(func(x *syntax.Node) bool {
			if x.Kind == syntax.Path {
				if t := c.Refs[x]; t != nil && !seen[t] {
					seen[t] = true
					out = append(out, t)
				}
				return false
			}
			return true
		})
	}
	add(ch.ValueSite.N)
	if ch.Value != nil {
		add(ch.Value.Syntax())
	}
	for _, s := range ch.Sites {
		add(s.N)
	}
	return out
}
