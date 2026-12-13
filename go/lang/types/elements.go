package types

import (
	"regexp"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
)

// A kind element that declares a node is checked as a declaration: its
// name resolves to a kind as a name in code does, then by suffix; its
// attributes are the kind's arguments, a quoted one a literal of its
// parameter's type and a braced one an expression; its `@name` attributes
// are annotations; and its content is the kind's body.

var pathText = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*(\.[A-Za-z_][A-Za-z0-9_]*)*$`)

// elementKind resolves an element's name to a kind: the one the enclosing
// kind accepts first, then any kind in scope, then by suffix.
func (c *Checker) elementKind(n *resolve.Node) *resolve.Node {
	p := ast.Tag{N: n.Decl.N}.Path().N
	segs := resolve.PathSegs(p)
	if len(segs) == 0 {
		return nil
	}
	sc, file := n.Decl.Scope, n.Decl.File
	if n.Parent != nil && c.KindOf(n.Parent) != nil {
		pred := func(x *resolve.Node) bool { return c.IsKind(x) && c.Accepts(n.Parent, x) }
		if k := c.lookupPath(sc, file, -1, segs, pred); k != nil && pred(k) {
			return k
		}
	}
	if k := c.lookupPath(sc, file, -1, segs, c.IsKind); k != nil {
		return k
	}
	var kinds []*resolve.Node
	for _, m := range c.suffixMatches(segs) {
		if c.IsKind(m) {
			kinds = append(kinds, m)
		}
	}
	if len(kinds) == 1 {
		return kinds[0]
	}
	return nil
}

// element checks an element that declares a node.
func (c *Checker) element(n *resolve.Node) {
	tag := ast.Tag{N: n.Decl.N}
	file, sc := n.Decl.File, n.Decl.Scope
	p := tag.Path().N
	segs := resolve.PathSegs(p)
	k := c.metaOf(n).decl
	if k == nil {
		c.errorf(file, p, "unresolved", "unknown tag <%s>: a tag names a kind in scope%s", strings.Join(segs, "."), c.closestWhere(sc, segs[len(segs)-1], c.IsKind))
		return
	}
	c.Refs[p] = k
	if n.Name == "" && (c.kindArgBool(k, "heading") || IsStd(k, "spec", "spec.term")) {
		c.errorf(file, p, "unnamed", "<%s> declares a node and needs an id", strings.Join(segs, "."))
	}
	if c.acceptsMode(k, "code") && !c.acceptsMode(k, "prose") {
		c.errorf(file, p, "element-code", "<%s>'s body is code; write it in a .spar file", strings.Join(segs, "."))
	}
	n.Annotations = c.elementAnnotations(n)
	params := c.KindParams(k, n)
	n.ElementArgs = c.elementArgs(tag, params, sc, file)
	c.args(n.ElementArgs, params, "<"+k.Name+">", sc, file, true)
	// A quoted attribute that names a node links from its text too, for
	// go-to-definition and hover.
	for _, a := range tag.TagAttrs() {
		if a.At() != nil || a.Ident() == nil || a.StringLit().N == nil {
			continue
		}
		if p := findParam(params, a.Ident().Text); p != nil {
			raw, _ := resolve.StringValue(a.StringLit().N)
			if v, ok := c.literal(raw, p.Type); ok && pathText.MatchString(v) && !c.IsEnum(p.Type.decl) {
				if t, _ := c.linkTarget(sc, file, strings.Split(v, ".")); t != nil {
					c.Refs[a.StringLit().N] = t
				}
			}
		}
	}
}

// elementAnnotations reads an element's `@name="…"` attributes as its
// annotations: as written where the annotation takes no string, as
// `@touch="desk"` names desk, and as one string where it takes one.
func (c *Checker) elementAnnotations(n *resolve.Node) []resolve.Site {
	file, sc := n.Decl.File, n.Decl.Scope
	params := func(name string) []Param {
		if d := c.lookupPath(sc, file, -1, []string{name}, c.IsAnnotation); d != nil {
			return c.Params(d)
		}
		return nil
	}
	raw := func(name string) bool {
		d := c.lookupPath(sc, file, -1, []string{name}, c.IsAnnotation)
		if d == nil {
			return false
		}
		ps := c.Params(d)
		if len(ps) == 0 {
			return true
		}
		t := ps[0].Type.decl
		return !(resolve.IsBuiltin(t) && (t.Name == "String" || t.Name == "Prose"))
	}
	// A reference reaches what a link of the same text would, as a
	// quoted attribute of a kind does.
	rewrite := func(name, args string) string {
		ps := params(name)
		if len(ps) == 0 {
			return args
		}
		parts := strings.Split(args, ",")
		for i, part := range parts {
			p := ps[min(i, len(ps)-1)]
			v := strings.TrimSpace(part)
			if !c.refParam(p.Type) || !pathText.MatchString(v) {
				continue
			}
			if r := c.reachable(v, sc, file); r != v {
				parts[i] = strings.Replace(part, v, r, 1)
			}
		}
		return strings.Join(parts, ",")
	}
	return resolve.ElementAnnotationsWith(file, n.Decl.N, sc, raw, rewrite)
}

// ElementArgs reads the attributes of a tree's kind elements as their
// kinds' arguments, where no check has read them yet, as for nodes whose
// diagnostics came from a memo. It changes the tree's own nodes only,
// never a package's: those are read once, by PackageBuilt, when the
// package is built.
func (c *Checker) ElementArgs(t *resolve.Tree) {
	own := map[*resolve.File]bool{}
	for _, f := range t.Files {
		own[f] = true
	}
	t.Walk(func(n *resolve.Node) {
		if n.Shape != resolve.ShapeElement || n.ElementArgs.N != nil || n.Decl.N == nil || !own[n.Decl.File] {
			return
		}
		if k := c.metaOf(n).decl; k != nil {
			n.ElementArgs = c.elementArgs(ast.Tag{N: n.Decl.N}, c.KindParams(k, n), n.Decl.Scope, n.Decl.File)
			n.Annotations = c.elementAnnotations(n)
		}
	})
}

// PackageBuilt completes a package as it's built, before any tree imports
// it: its kind elements' attributes are read as their kinds' arguments,
// and its `@name` attributes as its annotations, so a requirement written
// as an element has its references and annotations wherever it's read, and
// the package's nodes stay unchanged after.
func PackageBuilt(p *resolve.Package) {
	if p.Tree == nil {
		return
	}
	New(p.Tree).ElementArgs(p.Tree)
}

// elementArgs writes an element's attributes as the arguments of its kind:
// `id` and `@name` attributes aside, a quoted value as a literal of its
// parameter's type and a braced one as the expression it holds, parsed
// apart and placed at the attributes' text.
func (c *Checker) elementArgs(tag ast.Tag, params []Param, sc *resolve.Scope, file *resolve.File) ast.Args {
	type piece struct {
		text       string
		from, at   int // the value's offset in the text written, and in the file
		attrOffset int
	}
	var src strings.Builder
	src.WriteString("x(")
	var pieces []piece
	// A variadic parameter's attribute is written first, as positional
	// arguments: `targets="a"` is `x(a)`, and `targets={[a, b]}` is `x(a, b)`.
	variadic := func(a ast.TagAttr) bool {
		p := findParam(params, a.Ident().Text)
		return p != nil && p.Variadic
	}
	var attrs []ast.TagAttr
	for _, pass := range []bool{true, false} {
		for _, a := range tag.TagAttrs() {
			if a.At() == nil && a.Ident() != nil && variadic(a) == pass {
				attrs = append(attrs, a)
			}
		}
	}
	for _, a := range attrs {
		if a.At() != nil || a.Ident() == nil || a.Ident().Text == "id" {
			continue
		}
		name := a.Ident().Text
		as, _ := a.N.Span()
		val, at := "true", as
		switch {
		case a.LBrace() != nil && a.Expr() != nil:
			val = a.Expr().Syntax().Text()
			at, _ = a.Expr().Syntax().Span()
		case a.StringLit().N != nil:
			lit := a.StringLit().N
			at, _ = lit.Span()
			raw := strings.Trim(lit.Text(), `"`)
			val = lit.Text()
			if p := findParam(params, name); p != nil {
				if v, ok := c.literal(raw, p.Type); ok {
					val, at = v, at+1
					if c.refParam(p.Type) {
						val = c.reachable(v, sc, file)
					}
				}
			}
		}
		if len(pieces) > 0 {
			src.WriteString(", ")
		}
		if variadic(a) {
			if a.LBrace() != nil && strings.HasPrefix(val, "[") && strings.HasSuffix(val, "]") {
				val, at = val[1:len(val)-1], at+1
			}
		} else {
			src.WriteString(name + " = ")
		}
		pieces = append(pieces, piece{text: val, from: src.Len(), at: at, attrOffset: as})
		src.WriteString(val)
	}
	src.WriteString(")\n")
	t := syntax.Parse("element.spar", src.String())
	var args *syntax.Node
	t.Root.Walk(func(x *syntax.Node) bool {
		if args == nil && x.Kind == syntax.Args {
			args = x
		}
		return args == nil
	})
	if args == nil {
		return ast.Args{}
	}
	if len(pieces) > 0 {
		syntax.Shift(args, func(o int) int {
			for _, p := range pieces {
				if o >= p.from && o < p.from+len(p.text) {
					return min(p.at+(o-p.from), p.at+len(p.text))
				}
			}
			// A name, `=`, a comma or a parenthesis: at the attribute it
			// leads to.
			for _, p := range pieces {
				if p.from > o {
					return p.attrOffset
				}
			}
			return pieces[len(pieces)-1].attrOffset
		})
	}
	return ast.Args{N: args}
}

// --- names a `<binds>` parameter makes visible ---

// boundAt returns the names that n and the nodes around it bind with
// their kinds' `<binds>` parameters, or nil where none does.
func (c *Checker) boundAt(n *resolve.Node) map[string]bool {
	var out map[string]bool
	for x := n; x != nil; x = x.Parent {
		k := c.KindOf(x)
		if k == nil {
			continue
		}
		ps := c.kindBinds(k, x)
		if len(ps) == 0 {
			continue
		}
		if out == nil {
			out = map[string]bool{}
		}
		if x.Shape == resolve.ShapeElement && x.Decl.N != nil && x.Decl.N.Kind == syntax.Tag {
			tagBinds(ast.Tag{N: x.Decl.N}, ps, out)
			continue
		}
		for _, p := range ps {
			if e := c.KindArgExpr(x, k, p.Name); e != nil {
				if name := boundName(p, e.Syntax()); name != "" {
					out[name] = true
				}
			}
		}
	}
	return out
}

// kindBinds returns the `<binds>` parameters of a kind, read once per kind.
func (c *Checker) kindBinds(k, instance *resolve.Node) []Param {
	if ps, ok := c.bindingParams[k]; ok {
		return ps
	}
	var out []Param
	for _, p := range c.KindParams(k, instance) {
		if p.Binds {
			out = append(out, p)
		}
	}
	c.bindingParams[k] = out
	return out
}

// tagBinds adds the names a tag's attributes bind for the `<binds>`
// parameters of its kind.
func tagBinds(t ast.Tag, params []Param, names map[string]bool) {
	for _, a := range t.TagAttrs() {
		if a.At() != nil || a.Ident() == nil {
			continue
		}
		p := findParam(params, a.Ident().Text)
		if p == nil || !p.Binds {
			continue
		}
		v := a.StringLit().N
		if v == nil && a.Expr() != nil {
			v = a.Expr().Syntax()
		}
		if name := boundName(*p, v); name != "" {
			names[name] = true
		}
	}
}

// boundName is the name an argument of a `<binds>` parameter binds: the
// text of a `String` parameter's argument, and any other's own name.
func boundName(p Param, v *syntax.Node) string {
	if d := p.Type.decl; d != nil && resolve.IsBuiltin(d) && d.Name == "String" {
		s, _ := resolve.StringValue(v)
		return s
	}
	return p.Name
}

// withTagBinds returns the names bound around a tag's content: those bound
// already and those its own attributes bind, or the names bound already
// where it binds none.
func (c *Checker) withTagBinds(t ast.Tag) map[string]bool {
	d := c.Refs[t.Path().N]
	if d == nil || !c.IsKind(d) {
		return c.bound
	}
	ps := c.kindBinds(d, nil)
	if len(ps) == 0 {
		return c.bound
	}
	out := map[string]bool{}
	for k := range c.bound {
		out[k] = true
	}
	tagBinds(t, ps, out)
	return out
}

// isBound reports whether a name is bound by a `<binds>` parameter around
// what's being checked.
func (c *Checker) isBound(name string) bool { return c.bound[name] }

// literal reads a quoted attribute as a literal of a parameter's type: a
// number or a boolean as written, an enum member by its name, and a
// reference as the path it names; ok is false where it stays a string.
func (c *Checker) literal(raw string, t ty) (string, bool) {
	d := t.decl
	if d == nil {
		return "", false
	}
	if resolve.IsBuiltin(d) {
		switch d.Name {
		case "Int", "Float", "Decimal":
			return raw, raw != "" && strings.Trim(raw, "0123456789.-_") == ""
		case "Bool":
			return raw, raw == "true" || raw == "false"
		}
		return "", false
	}
	if !pathText.MatchString(raw) {
		return "", false
	}
	if c.IsEnum(d) && !strings.Contains(raw, ".") {
		return d.Name + "." + raw, true
	}
	if c.IsType(d) && !c.IsEnum(d) && d.Name != "Ref" {
		// A record or a typed string is written as a string.
		return "", false
	}
	return raw, true
}

// refParam reports whether a parameter takes a reference to a node.
func (c *Checker) refParam(t ty) bool {
	return t.decl != nil && !resolve.IsBuiltin(t.decl) && t.decl.Name == "Ref"
}

// attrRef resolves a quoted attribute that names a node, as `<ref
// to="refund_window"/>` does, as a link's path is resolved.
func (c *Checker) attrRef(lit *syntax.Node, sc *resolve.Scope, file *resolve.File) {
	raw, _ := resolve.StringValue(lit)
	if !pathText.MatchString(raw) {
		c.errorf(file, lit, "unresolved", "[%s] names no node", raw)
		return
	}
	segs := strings.Split(raw, ".")
	t, cands := c.linkTarget(sc, file, segs)
	switch {
	case t != nil:
		c.Refs[lit] = t
	case len(cands) > 1:
		c.ambiguousLink(lit, file, segs, cands)
	default:
		var names []string
		for k := range c.links().own {
			names = append(names, k)
		}
		c.errorf(file, lit, "unresolved", "[%s] names no node%s", raw, suggest(segs[len(segs)-1], names))
	}
}

// reachable writes a reference resolved as a link's path is as a path the
// element's scope reaches it by, so `by="desk"` names the actor `desk`
// wherever it's declared.
func (c *Checker) reachable(v string, sc *resolve.Scope, file *resolve.File) string {
	segs := strings.Split(v, ".")
	if c.lookupPath(sc, file, -1, segs, nil) != nil {
		return v
	}
	t, _ := c.linkTarget(sc, file, segs)
	if t == nil {
		return v
	}
	if p := t.Path(); c.lookupPath(sc, file, -1, strings.Split(p, "."), nil) == t {
		return p
	}
	return v
}
