package lint

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/lang/types"
	"github.com/aiviarium/sparrow/heron/internal/core/impl"
)

// Register installs the core lints. Unknown fields are reported by
// `heron check` itself, since setting one is an error the Core format tab
// states; the lints here are what checking leaves to `heron lint`.
func Register(r *registry.Registry) {
	for _, l := range []registry.Lint{
		{Name: "unused-let", Summary: "a let that nothing below it uses", Run: wrap(unusedLet)},
		{Name: "annotation-placement", Summary: "an annotation where it doesn't attach, or repeated without <repeatable>", Run: wrap(annotationPlacement)},
		{Name: "tag-kind", Summary: "a tag whose name isn't a kind that may stand in prose", Run: wrap(tagKind)},
		{Name: "example-params", Summary: "an op example that leaves out a required parameter", Run: wrap(exampleParams)},
		{Name: "repeated-import", Summary: "an import that an enclosing scope already makes", Run: wrap(repeatedImport)},
		{Name: "rpc-code", Summary: "a JSON-RPC code in the reserved range", Run: wrap(rpcCodes)},
		{Name: "redundant-code", Summary: "an override of an error's code that sets the code its status derives", Run: wrap(redundantCodes)},
		{Name: "package-migration", Summary: "a name of std/spec or std/site written without importing it, a qualified name that moved between the standard packages, or a binding or gateway statement of std 2.x, with a fix that imports, renames or rewrites it", Run: wrap(packageMigration)},
		{Name: "macro-as-fragment", Summary: "a macro whose template inserts only whole arguments, which a fragment says as tree", Run: wrap(macroAsFragment)},
		{Name: "sparrow-release", Summary: "a Sparrow facet that moves ids its released version in sparrow.lock gives: a field dropped without a tombstone, methods reordered", Run: wrap(sparrowRelease)},
		{Name: "check-target", Summary: "a check task that names no node", Run: wrap(checkTarget)},
		{Name: "check-scope", Summary: "a check task naming a node outside the subtrees its project implements", Run: wrap(checkScope)},
	} {
		r.MustAddLint(l)
	}
}

func wrap(f func(*Input)) func(any) { return func(in any) { f(in.(*Input)) } }

// rpcCodes reports JSON-RPC codes in the reserved range.
func rpcCodes(in *Input) {
	for _, f := range rpc.Build(in.Tree, in.Checker).Lints {
		if f.Lint == "" {
			in.Report(f.Node, f.Site, diag.Warning, f.Message)
		}
	}
}

// redundantCodes reports an override of an error's code that sets the
// code its status derives, with a fix that removes it: a binding's code(…)
// statement, or @exit.
func redundantCodes(in *Input) {
	c := in.Checker
	set := bind.All(in.Tree, c)
	type code struct {
		transport string
		*bind.Stmt
	}
	var stmts []code
	for _, b := range set.Bindings {
		for _, s := range b.StmtsOf("code") {
			stmts = append(stmts, code{b.Transport, s})
		}
	}
	for _, f := range set.Facets {
		for _, s := range f.StmtsOf("code") {
			stmts = append(stmts, code{f.Transport, s})
		}
	}
	for _, st := range stmts {
		if st.Target == nil || !c.IsError(st.Target) || st.Node.Decl.File == nil {
			continue
		}
		status := c.ErrorStatus(st.Target)
		if status == "" {
			continue
		}
		v := bind.Variant(st.Rest.Get(0, "code"))
		var derived string
		switch st.transport {
		case "proto":
			derived = rpc.GRPCCode(status)
		case "sparrow":
			derived = rpc.SparrowCodeName(status)
		case "jsonrpc":
			if d, ok := rpc.JSONRPCCode(status); ok {
				derived = fmt.Sprint(d)
			}
		}
		// A Sparrow code(…) with details says more than the code.
		if derived == "" || derived != v || st.transport == "sparrow" && st.Rest.Get(1, "details") != nil {
			continue
		}
		site := st.Site()
		s, e := site.Span()
		fix := diag.Fix{Title: "Remove the statement", Edits: []diag.Edit{{File: string(site.File.ID), Start: s, End: lineEnd(site.File.Src, e)}}}
		in.ReportFix(st.Node, site.File, s, e, diag.Warning, fmt.Sprintf("this sets %s, the code %s's status derives; leave it out", v, st.Target.Name), []diag.Fix{fix})
	}
	eachNode(in, func(n *resolve.Node) {
		if !c.IsError(n) {
			return
		}
		status := c.ErrorStatus(n)
		type override struct {
			site      resolve.Site
			name, set string
		}
		var os []override
		for _, s := range n.Annotations {
			if s.N == nil || s.N.Kind != syntax.Annotation {
				continue
			}
			a := ast.Annotation{N: s.N}
			d := c.Refs[a.Path().N]
			if d == nil || d.Parent == nil || a.Args().N == nil {
				continue
			}
			es := a.Args().Args()
			if len(es) == 0 {
				continue
			}
			var e ast.Expr
			switch x := es[0].(type) {
			case ast.PositionalArg:
				e = x.Expr()
			case ast.NamedArg:
				e = x.Expr()
			}
			if e == nil {
				continue
			}
			v := strings.TrimSpace(e.Syntax().Text())
			if i := strings.LastIndexByte(v, '.'); i >= 0 {
				v = v[i+1:] // a variant written Code.NOT_FOUND
			}
			switch pkg := d.Parent.Name; {
			case d.Name == "exit" && pkg == "spec":
				os = append(os, override{site: s, name: "@" + pkg + "." + d.Name, set: v})
			}
		}
		if status == "" {
			return
		}
		for _, o := range os {
			var derived string
			switch o.name {
			case "@spec.exit":
				o.name = "@exit"
				if d, ok := rpc.ExitCode(status); ok {
					derived = fmt.Sprint(d)
				}
			}
			if derived == "" || derived != o.set {
				continue
			}
			s, e := o.site.Span()
			fix := diag.Fix{Title: "Remove " + o.name, Edits: []diag.Edit{{File: string(o.site.File.ID), Start: s, End: lineEnd(o.site.File.Src, e)}}}
			in.ReportFix(n, o.site.File, s, e, diag.Warning, fmt.Sprintf("%s sets %s, the code %s's status derives; leave it out", o.name, o.set, n.Name), []diag.Fix{fix})
		}
	})
}

// lineEnd extends a removal past the rest of its line, and the next
// line's indentation, so the next line takes its place.
func lineEnd(src string, end int) int {
	for end < len(src) && (src[end] == ' ' || src[end] == '\t') {
		end++
	}
	if end < len(src) && src[end] == '\n' {
		end++
		for end < len(src) && (src[end] == ' ' || src[end] == '\t') {
			end++
		}
	}
	return end
}

// sparrowRelease reports a Sparrow facet that moves an id its released
// version, recorded in sparrow.lock, gives, as the facet's ids follow the
// order written.
func sparrowRelease(in *Input) {
	for _, f := range rpc.Build(in.Tree, in.Checker).Lints {
		if f.Lint == "sparrow-release" {
			in.Report(f.Node, f.Site, diag.Warning, f.Message)
		}
	}
}

// eachNode calls f for every node of the tree's own files.
func eachNode(in *Input, f func(*resolve.Node)) {
	// A fragment's body is linted where it's declared, and what an
	// invocation added isn't linted again.
	in.Tree.WalkDecls(func(n *resolve.Node) {
		if n.Shape == resolve.ShapeMounted && n.Origin != nil && n.Decl.N == n.Origin.Decl.N || n.Invoked() {
			return
		}
		f(n)
	})
}

func unusedLet(in *Input) {
	seen := map[*resolve.Scope]bool{}
	visit := func(sc *resolve.Scope, n *resolve.Node) {
		if sc == nil || seen[sc] {
			return
		}
		seen[sc] = true
		for _, l := range sc.Locals {
			if !l.Param && in.Checker.LocalUses[l] == 0 {
				in.Report(n, l.Site, diag.Warning, fmt.Sprintf("let %s is never used", l.Name))
			}
		}
	}
	for _, f := range in.Tree.Files {
		visit(in.Tree.FileScope(f.ID), in.Tree.Root)
	}
	eachNode(in, func(n *resolve.Node) { visit(n.Body, n) })
}

func names(ns []*resolve.Node) string {
	var out []string
	for _, n := range ns {
		out = append(out, n.Name)
	}
	return strings.Join(out, ", ")
}

// aliasFits reports whether an alias, as `Markdown = String`, which has no
// kind of its own, may take an annotation that attaches to types.type.
func aliasFits(n *resolve.Node, on []*resolve.Node) bool {
	if n.Shape != resolve.ShapeSet || n.Value == nil {
		return false
	}
	for _, t := range on {
		if t.Path() == "types.type" && t.Decl.File != nil && t.Decl.File.ID.IsStd() {
			return true
		}
	}
	return false
}

func annotationPlacement(in *Input) {
	c := in.Checker
	eachNode(in, func(n *resolve.Node) {
		k := c.EffectiveKind(n)
		count := map[*resolve.Node]int{}
		for _, a := range n.Annotations {
			ann := ast.Annotation{N: a.N}
			d := c.Refs[ann.Path().N]
			if d == nil {
				continue
			}
			count[d]++
			if count[d] == 2 && !types.HasKindFlag(d, "repeatable") {
				in.Report(n, a, diag.Warning, fmt.Sprintf("@%s stands twice on one node, and it isn't <repeatable>", d.Name))
			}
			on := c.On(d)
			if len(on) == 0 {
				continue
			}
			if k == nil && aliasFits(n, on) {
				continue
			}
			if k == nil || !c.Fits(k, on) {
				what := "this node"
				if k != nil {
					what = k.Name
				}
				in.Report(n, a, diag.Warning, fmt.Sprintf("@%s doesn't attach to %s; it attaches to %s", d.Name, what, names(on)))
			}
		}
		// Annotations on parameters attach to types.param.
		if n.Decl.N == nil {
			return
		}
		ps := childOf(n.Decl.N, syntax.Params)
		if ps == nil {
			return
		}
		for _, p := range (ast.Params{N: ps}).Params() {
			for _, an := range childrenOf(p.N, syntax.Annotation) {
				ann := ast.Annotation{N: an}
				d := c.Refs[ann.Path().N]
				if d == nil {
					continue
				}
				on := c.On(d)
				ok := len(on) == 0
				for _, x := range on {
					if types.IsStd(x, "types", "types.param") {
						ok = true
					}
				}
				if !ok {
					in.Report(n, resolve.Site{File: n.Decl.File, N: an}, diag.Warning,
						fmt.Sprintf("@%s doesn't attach to a parameter; it attaches to %s", d.Name, names(on)))
				}
			}
		}
	})
}

func childOf(n *syntax.Node, k syntax.Kind) *syntax.Node {
	for _, c := range n.Children {
		if c, ok := c.(*syntax.Node); ok && c.Kind == k {
			return c
		}
	}
	return nil
}

func childrenOf(n *syntax.Node, k syntax.Kind) []*syntax.Node {
	var out []*syntax.Node
	for _, c := range n.Children {
		if c, ok := c.(*syntax.Node); ok && c.Kind == k {
			out = append(out, c)
		}
	}
	return out
}

func tagKind(in *Input) {
	c := in.Checker
	eachNode(in, func(n *resolve.Node) {
		for _, p := range append(append([]resolve.Site(nil), n.Prose...), n.Docs...) {
			p.N.Walk(func(m *syntax.Node) bool {
				if m.Kind != syntax.Tag {
					return true
				}
				path := childOf(m, syntax.Path)
				d := c.Refs[path]
				switch {
				case d == nil:
				case !c.IsKind(d):
					in.Report(n, resolve.Site{File: p.File, N: path}, diag.Warning,
						fmt.Sprintf("<%s> names %s, which isn't a kind; a tag must name a kind in scope", resolve.PathText(path), d.Name))
				case c.StructureOnly(d):
					in.Report(n, resolve.Site{File: p.File, N: path}, diag.Warning,
						fmt.Sprintf("<%s> is a kind that stands only in structure, not as a tag", d.Name))
				}
				return true
			})
		}
	})
}

func exampleParams(in *Input) {
	c := in.Checker
	eachNode(in, func(n *resolve.Node) {
		k := c.KindOf(n)
		if k == nil || !types.IsStd(k, "types", "types.example") {
			return
		}
		if len(n.Children) == 0 {
			return // an example that is only text
		}
		var op *resolve.Node
		for a := n.Parent; a != nil; a = a.Parent {
			if ak := c.KindOf(a); ak != nil && (types.IsStd(ak, "types", "types.call") || types.IsStd(ak, "types", "types.notification")) {
				op = a
				break
			}
		}
		if op == nil {
			return
		}
		for _, p := range c.Params(op) {
			if !p.Optional && n.Child(p.Name) == nil {
				in.Report(n, n.Decl, diag.Warning, fmt.Sprintf("the example leaves out %s, which %s requires", p.Name, op.Name))
			}
		}
	})
}

func repeatedImport(in *Input) {
	// The packages the prelude is written with keep their imports: they
	// see std/core alone, or nothing, so an import there isn't redundant.
	if p := in.Tree.Root.Package; p != nil {
		switch p.Name {
		case resolve.PreludeName, "std/schema", "std/types", "std/doc":
			return
		}
	}
	for _, f := range in.Tree.Files {
		sc := in.Tree.FileScope(f.ID)
		if sc == nil {
			continue
		}
		outer := map[*resolve.Package]bool{}
		// A tree's context, such as a fixture's tab, stands outside it and
		// includes nothing, so its imports don't count.
		for p := sc.Parent; p != nil && p != in.Tree.Context; p = p.Parent {
			for _, q := range p.Imports {
				outer[q] = true
			}
		}
		for _, q := range sc.Imports {
			// A prelude package is reported by its entry below, with a fix.
			if outer[q] && !preludeAtMajor(q.Name+"@"+strconv.Itoa(q.Major)) {
				in.Report(in.Tree.Root, importSite(f), diag.Warning,
					fmt.Sprintf("%s is already imported where this file is included, so it needs no import here", q.Name))
			}
		}
		preludeImports(in, f)
	}
}

// preludeImports reports the import entries naming a prelude package at the
// major the prelude reads it at, in a tree that sees the prelude: the entries
// need no import, and their fix deletes them, and the whole import(…) call
// when they were all of it. Consecutive entries share one finding and one
// edit, so the edits of one call never overlap.
func preludeImports(in *Input, f *resolve.File) {
	if f.Tree == nil || f.Tree.Root.Kind != syntax.File {
		return
	}
	for _, m := range (ast.File{N: f.Tree.Root}).Members() {
		inv, ok := m.(ast.Invoke)
		if !ok || resolve.DirectiveName(inv) != "import" {
			continue
		}
		args := inv.Args().Args()
		// An aliased call is reported without a fix: removing it would
		// leave the alias's references unresolved.
		aliased := false
		for _, a := range args {
			if na, ok := a.(ast.NamedArg); ok && na.Ident() != nil && na.Ident().Text == "as" {
				aliased = true
			}
		}
		// The call's entries: each positional argument's span, in order, and
		// the prelude package it names, if any.
		var spans [][2]int
		var specs []string
		for _, a := range args {
			pa, ok := a.(ast.PositionalArg)
			if !ok || pa.Expr() == nil {
				continue
			}
			s, e := pa.Expr().Syntax().Span()
			spans = append(spans, [2]int{s, e})
			spec := ""
			if v, ok := resolve.StringValue(pa.Expr().Syntax()); ok && preludeAtMajor(v) {
				spec = v
			}
			specs = append(specs, spec)
		}
		// A run of consecutive prelude entries is one finding: its fix removes
		// the run and one comma, or the whole call when it is all of it.
		for a := 0; a < len(spans); {
			if specs[a] == "" {
				a++
				continue
			}
			b := a
			for b+1 < len(spans) && specs[b+1] != "" {
				b++
			}
			var edit diag.Edit
			switch {
			case a == 0 && b == len(spans)-1:
				// Every entry: the whole call goes, with its line.
				cs, ce := inv.N.Span()
				edit = diag.Edit{File: string(f.ID), Start: cs, End: lineEnd(f.Src, ce)}
			case b+1 < len(spans):
				// The run takes the comma after it.
				edit = diag.Edit{File: string(f.ID), Start: spans[a][0], End: spans[b+1][0]}
			default:
				// The last run leaves the comma before it.
				edit = diag.Edit{File: string(f.ID), Start: spans[a-1][1], End: spans[b][1]}
			}
			names := strings.Join(specs[a:b+1], ", ")
			msg := fmt.Sprintf("%s is in the prelude; remove the import", names)
			if b > a {
				msg = fmt.Sprintf("%s are in the prelude; remove the imports", names)
			}
			if aliased {
				in.ReportAt(in.Tree.Root, f, spans[a][0], spans[a][1], diag.Warning, msg)
			} else {
				in.ReportFix(in.Tree.Root, f, spans[a][0], spans[a][1], diag.Warning, msg,
					[]diag.Fix{{Title: "Remove the import", Edits: []diag.Edit{edit}}})
			}
			a = b + 1
		}
	}
}

// checkTarget reports a check task that names no node.
func checkTarget(in *Input) {
	project.Own(in.Tree, func(n *resolve.Node) bool {
		if !project.IsCheckTask(in.Checker, n) {
			return true
		}
		if len(project.ArgRefs(in.Checker, n)) == 0 {
			in.Report(n, n.Decl, diag.Warning, fmt.Sprintf(
				"check without target: %s names no node; add the spec node it checks", n.Path()))
		}
		return true
	})
}

// checkScope reports a check task naming a node outside the subtrees its
// project implements.
func checkScope(in *Input) {
	c := in.Checker
	project.Own(in.Tree, func(n *resolve.Node) bool {
		if !project.IsCheckTask(c, n) {
			return true
		}
		proj := enclosingProject(c, n)
		if proj == nil {
			return true
		}
		roots := impl.Implements(c, proj)
		for _, target := range project.ArgRefs(c, n) {
			if !inSubtree(target, roots) {
				in.Report(n, n.Decl, diag.Warning, fmt.Sprintf(
					"check outside project: %s names %s, outside the subtrees %s implements", n.Path(), target.Path(), proj.Path()))
			}
		}
		return true
	})
}

// enclosingProject is the std/impl project a node stands in, or nil.
func enclosingProject(c *types.Checker, n *resolve.Node) *resolve.Node {
	for x := n.Parent; x != nil; x = x.Parent {
		if k := c.KindOf(x); k != nil && types.IsStd(k, "impl", "impl.project") {
			return x
		}
	}
	return nil
}

// inSubtree reports whether a node is one of the roots or stands inside one,
// through the origins of mounted nodes.
func inSubtree(n *resolve.Node, roots []*resolve.Node) bool {
	if n == nil {
		return true
	}
	for _, r := range roots {
		if r == nil {
			continue
		}
		want := origin(r)
		for x := origin(n); x != nil; x = x.Parent {
			if x == want {
				return true
			}
		}
	}
	return false
}

// origin is a node's declaration, past the mounted copies of it.
func origin(n *resolve.Node) *resolve.Node {
	for n != nil && n.Origin != nil {
		n = n.Origin
	}
	return n
}

// preludeAtMajor reports whether an import string names a prelude package
// at the major the prelude reads it at.
func preludeAtMajor(spec string) bool {
	for _, p := range resolve.PreludePackages {
		if p == spec {
			return true
		}
	}
	return false
}

// importSite finds a file's first `import(…)` call, or its deprecated
// `import = […]`.
func importSite(f *resolve.File) resolve.Site {
	if f.Tree.Root.Kind != syntax.File {
		return resolve.Site{File: f}
	}
	for _, m := range (ast.File{N: f.Tree.Root}).Members() {
		switch m := m.(type) {
		case ast.Invoke:
			if resolve.DirectiveName(m) == "import" {
				return resolve.Site{File: f, N: m.N}
			}
		case ast.Set:
			if resolve.PathText(m.Path().N) == "import" {
				return resolve.Site{File: f, N: m.N}
			}
		default:
		}
	}
	return resolve.Site{File: f}
}
