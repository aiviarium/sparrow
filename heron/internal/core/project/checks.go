package project

import (
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
)

// IsCheckTask reports whether a node is a task marked with the check flag,
// the tasks an implementation tree uses to check its spec.
func IsCheckTask(c *types.Checker, n *resolve.Node) bool {
	return n != nil && KindPath(c, n) == "core.task" && types.HasKindFlag(n, "check")
}

// ArgRefs are the nodes a node's arguments name: positional ones, with each
// element of a list given for a variadic parameter, and named ones such as
// `tasks = t`, leaving out a type a named argument such as `returns = Int`
// gives. Only paths that resolve are kept.
func ArgRefs(c *types.Checker, n *resolve.Node) []*resolve.Node {
	var out []*resolve.Node
	for _, a := range KindArgs(n).Args() {
		var expr ast.Expr
		named := false
		switch a := a.(type) {
		case ast.PositionalArg:
			expr = a.Expr()
		case ast.NamedArg:
			expr, named = a.Expr(), true
		default:
			continue
		}
		if expr == nil {
			continue
		}
		exprs := []ast.Expr{expr}
		if arr, ok := expr.(ast.ArrayExpr); ok {
			exprs = arr.Exprs()
		}
		for _, e := range exprs {
			site := resolve.Site{File: n.Decl.File, N: e.Syntax(), Scope: n.Decl.Scope}
			t := RefTarget(c, e.Syntax(), site)
			if t == nil || named && (c.IsType(t) || resolve.IsBuiltin(t)) {
				continue
			}
			out = append(out, t)
		}
	}
	return out
}

// Origin is a node's declaration, past the mounted copies of it.
func Origin(n *resolve.Node) *resolve.Node {
	for n != nil && n.Origin != nil {
		n = n.Origin
	}
	return n
}

// Checks maps each rule a check task of the tree names directly to the
// check tasks naming it, in tree order. Check tasks are found in the tree
// being read and the files it includes, never in a package it imports. A
// check task naming a feature, a part or a section checks it as a whole,
// so it marks none of its rules.
func Checks(t *resolve.Tree, c *types.Checker) map[*resolve.Node][]*resolve.Node {
	out := map[*resolve.Node][]*resolve.Node{}
	if t == nil {
		return out
	}
	Own(t, func(n *resolve.Node) bool {
		if !IsCheckTask(c, n) {
			return true
		}
		seen := map[*resolve.Node]bool{}
		for _, target := range ArgRefs(c, n) {
			target = Origin(target)
			if seen[target] || KindPath(c, target) != "spec.rule" {
				continue
			}
			seen[target] = true
			out[target] = append(out[target], n)
		}
		return true
	})
	return out
}

// RunPath is the path `heron run` takes for a task: its path from the root
// project when it stands in the root project, else its path from the tree's
// root.
func RunPath(t *resolve.Tree, c *types.Checker, task *resolve.Node) string {
	if t == nil || task == nil {
		return ""
	}
	p := task.Path()
	if rp := rootProject(t, c); rp != nil {
		for n := task.Parent; n != nil; n = n.Parent {
			if n == rp {
				if rel := strings.TrimPrefix(p, rp.Path()+"."); rel != "" && rel != p {
					return rel
				}
				break
			}
		}
	}
	return p
}

// RunCommand is the command that runs a task, as a gate writes it.
func RunCommand(t *resolve.Tree, c *types.Checker, task *resolve.Node) string {
	return "heron run " + RunPath(t, c, task)
}

// rootProject is the std/impl project at ".", the one `heron run` looks in
// for a task its path doesn't find from the root.
func rootProject(t *resolve.Tree, c *types.Checker) *resolve.Node {
	for _, n := range t.Root.Children {
		k := c.KindOf(n)
		if k == nil || !types.IsStd(k, "impl", "impl.project") {
			continue
		}
		if e := KindArg(c, n, "path"); e != nil {
			if s, ok := resolve.StringValue(e.Syntax()); ok && s == "." {
				return n
			}
		}
	}
	return nil
}
