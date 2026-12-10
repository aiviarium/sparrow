package lint

import (
	"fmt"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
)

// The package migration moves a tree across the split of the standard
// packages. std/spec is no longer read without an import, `example` moved
// from std/spec to std/types, and the markup only a site renders moved from
// std/doc to std/site@2. Each finding carries one fix:
//
//   - a name of std/spec@3 or std/site@2 that the tree writes with no import
//     of its package gets the import, in the tree's entry file, which every
//     file of the tree sees;
//   - a qualified name that moved is written as it stands now: spec.example
//     as example, and doc.title, doc.toc and the rest of the site's markup
//     as site.title, site.toc and so on.
//
// The imports' majors are the resolver's to move: its finding on a wrong
// major carries a fix of its own. Moving a tree to the 3.0 packages of
// std/http, std/jsonrpc and std/proto also changes what a binding binds, which
// the migration keeps as it was:
//
//   - a binding that lists calls binds only those at 2.x, so it gains the
//     flag `only`, which is the 3.0 way to say so; one that listed none
//     stays as it is;
//   - the flag `all_calls` of 2.x is every binding's default now, so it goes;
//   - the statement `gateway("/sparrow/call")` of a Sparrow facet goes, since
//     every method has the default route.

// heronImports are the packages of Heron's that the prelude once, or std/doc,
// supplied, as imported now.
var heronImports = []string{"std/spec@3", "std/site@2"}

// siteMarkup are the kinds and the annotation that moved from std/doc to
// std/site.
var siteMarkup = map[string]bool{"title": true, "tabs": true, "tab": true, "definitions": true, "diagram": true, "toc": true, "excerpt": true, "if": true, "else": true, "for": true, "lens": true}

// movedName is where a qualified name that moved stands now.
func movedName(path string) (string, bool) {
	if path == "spec.example" {
		return "example", true
	}
	if name, ok := strings.CutPrefix(path, "doc."); ok && siteMarkup[name] {
		return "site." + name, true
	}
	return "", false
}

// pathAt reads the dotted path that starts at an offset, after the `<`, `</`
// or `@` that opens a tag or an annotation, and says where it starts.
func pathAt(src string, at int) (int, string) {
	for at < len(src) && strings.ContainsRune("</@", rune(src[at])) {
		at++
	}
	end := at
	for end < len(src) && (src[end] == '.' || src[end] == '_' || src[end] >= '0' && src[end] <= '9' || src[end]|0x20 >= 'a' && src[end]|0x20 <= 'z') {
		end++
	}
	return at, src[at:end]
}

func packageMigration(in *Input) {
	own := map[string]*resolve.File{}
	for _, f := range in.Tree.Files {
		if !f.ID.IsStd() && f.Expansion == nil {
			own[string(f.ID)] = f
		}
	}
	bindingMigration(in, own)
	// seen is what an edit imports already, whichever name asks for it.
	seen := map[string]bool{}
	loader := resolve.New(resolve.NewLoader())
	for _, d := range in.Diags {
		f := own[d.File]
		if d.Code != "unresolved" || f == nil {
			continue
		}
		start, path := pathAt(f.Src, d.Start)
		if to, ok := movedName(path); ok {
			in.ReportFix(nil, f, start, start+len(path), diag.Warning, fmt.Sprintf("%s is written %s now", path, to),
				[]diag.Fix{{Title: "write " + to, Edits: []diag.Edit{{File: string(f.ID), Start: start, End: start + len(path), New: to}}}})
			continue
		}
		if path == "gateway" {
			if a, b, ok := statementLine(f.Src, start, "gateway("); ok {
				in.ReportFix(nil, f, start, start+len(path), diag.Warning, "gateway(…) is gone: every method has the default route",
					[]diag.Fix{{Title: "remove the statement", Edits: []diag.Edit{{File: string(f.ID), Start: a, End: b}}}})
			}
			continue
		}
		first, _, _ := strings.Cut(path, ".")
		for _, imp := range heronImports {
			name, _, _ := strings.Cut(imp, "@")
			if seen[name] || sees(in.Tree, f, name) {
				continue
			}
			if p, _ := loader.Package(imp); p == nil || p.Lookup(first) == nil {
				continue
			}
			if e := importEdit(in.Tree.Entry, imp); e != nil {
				seen[name] = true
				in.ReportFix(nil, f, start, start+len(path), diag.Warning, fmt.Sprintf("%s is a name of %s, which the tree doesn't import", first, name),
					[]diag.Fix{{Title: "import " + imp, Edits: []diag.Edit{*e}}})
			}
			break
		}
	}
}

// statementLine is the whole line of a statement that starts with a call, as
// a range with its newline, when nothing else shares the line.
func statementLine(src string, at int, call string) (int, int, bool) {
	a := strings.LastIndexByte(src[:at], '\n') + 1
	b := strings.IndexByte(src[at:], '\n')
	if b < 0 {
		b = len(src)
	} else {
		b += at + 1
	}
	line := strings.TrimSpace(src[a:b])
	return a, b, strings.HasPrefix(line, call) && strings.HasSuffix(line, ")") && strings.TrimSpace(src[a:at]) == ""
}

// bindingMigration keeps what a binding binds across the 3.0 packages of
// std/http, std/jsonrpc and std/proto: see the package migration.
func bindingMigration(in *Input, own map[string]*resolve.File) {
	// moved are the files whose imports of these packages the resolver moves
	// in this pass: a binding in one of them, or in a file of the tree whose
	// entry they are in, is one of 2.x.
	moved := map[string]bool{}
	for _, d := range in.Diags {
		if d.Code == "import" {
			for _, p := range []string{"std/http@", "std/jsonrpc@", "std/proto@"} {
				moved[d.File] = moved[d.File] || strings.HasPrefix(d.Message, p)
			}
		}
	}
	for _, b := range bind.All(in.Tree, in.Checker).Bindings {
		f := own[string(b.Node.Decl.File.ID)]
		if f == nil || b.Node.Decl.N == nil || !bind.DefaultMapped(b.Transport) {
			continue
		}
		nt, ok := (ast.Declare{N: b.Node.Decl.N}).Type().(ast.NamedType)
		if !ok {
			continue
		}
		var keep []string
		dropped, listed := false, false
		for _, t := range nt.Flags().Idents() {
			if t.Text == "all_calls" {
				dropped = true
			} else {
				keep = append(keep, t.Text)
			}
		}
		for _, e := range b.Entries {
			listed = listed || !e.Implicit
		}
		msg, title := "the flag all_calls is every binding's default now", "drop all_calls"
		if !dropped && (moved[string(f.ID)] || moved[string(in.Tree.Entry.ID)]) && listed && !b.Only {
			keep = append(keep, "only")
			msg, title = "a binding binds every call by default now: only keeps it to the calls it lists", "add only"
		} else if !dropped {
			continue
		}
		start, end := 0, 0
		if nt.Flags().N != nil {
			start, end = nt.Flags().N.Span()
		} else if ids := nt.Path().Idents(); len(ids) > 0 {
			start = ids[len(ids)-1].End()
			end = start
		}
		text := ""
		if len(keep) > 0 {
			text = "<" + strings.Join(keep, ", ") + ">"
		}
		in.ReportFix(b.Node, f, start, end, diag.Warning, msg, []diag.Fix{{Title: title, Edits: []diag.Edit{{File: string(f.ID), Start: start, End: end, New: text}}}})
	}
}

// sees reports whether a file imports a package, itself or where it is
// included. A package that another package of the tree imports is no import
// of the file's: names don't carry through.
func sees(t *resolve.Tree, f *resolve.File, pkg string) bool {
	for sc := t.FileScope(f.ID); sc != nil && sc != t.Context; sc = sc.Parent {
		for _, p := range sc.Imports {
			if p.Name == pkg {
				return true
			}
		}
	}
	return false
}

// importEdit adds an import to a file's first import call, among its
// standard packages in order, or on a line of its own at the top of the
// file; nil for a prose file, which holds no import of its own.
func importEdit(f *resolve.File, imp string) *diag.Edit {
	if f == nil || strings.HasSuffix(string(f.ID), ".md") {
		return nil
	}
	lit := `"` + imp + `"`
	edit := func(at int, s string) *diag.Edit { return &diag.Edit{File: string(f.ID), Start: at, End: at, New: s} }
	if call := importSite(f).N; call != nil && call.Kind == syntax.Invoke {
		var lits []*syntax.Node
		call.Walk(func(n *syntax.Node) bool {
			if n.Kind == syntax.StringLit {
				lits = append(lits, n)
			}
			return true
		})
		last := -1
		for i, n := range lits {
			if v, _ := resolve.StringValue(n); strings.HasPrefix(v, "std/") {
				if v > imp {
					start, _ := n.Span()
					return edit(start, lit+", ")
				}
				last = i
			}
		}
		switch {
		case last >= 0:
			_, end := lits[last].Span()
			return edit(end, ", "+lit)
		case len(lits) > 0:
			start, _ := lits[0].Span()
			return edit(start, lit+", ")
		}
	}
	return edit(0, "import("+lit+")\n\n")
}
