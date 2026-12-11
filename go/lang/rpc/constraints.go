package rpc

// The constraint annotations of std/types (@min, @max, @length, @items,
// @pattern, @format) on a member, a parameter or an alias, written as the
// annotation `sparrow.constraints` the views' descriptions read
// (sparrow.language.data.types.constraints, sparrow.views.descriptions.constraints).

import (
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

var constraintNames = map[string]bool{"min": true, "max": true, "length": true, "items": true, "pattern": true, "format": true}

// nodeSites are the annotations written on a node, in reading order.
func nodeSites(n *resolve.Node) []resolve.Site {
	if n == nil {
		return nil
	}
	return append(append([]resolve.Site(nil), n.Annotations...), n.GroupAnnotations...)
}

// paramSites are the annotations written on a call's parameter.
func paramSites(p param) []resolve.Site {
	var out []resolve.Site
	for _, a := range p.syn.Annotations() {
		out = append(out, resolve.Site{File: p.site.File, N: a.N, Scope: p.site.Scope})
	}
	return out
}

// constrain writes the constraint annotations among sites as
// sparrow.constraints of a definition of type t named subject, and reports
// one that bounds another type, has no bound or has a minimum above its
// maximum (sparrow.language.data.types.constraints.constraint_types).
func (m *Model) constrain(a *schema.Annotations, sites []resolve.Site, subject string, t SparrowRef) {
	c := rec{}
	var lo, hi *big.Float
	for _, s := range sites {
		if s.N == nil || s.N.Kind != syntax.Annotation {
			continue
		}
		an := ast.Annotation{N: s.N}
		segs := resolve.PathSegs(an.Path().N)
		name := last(segs)
		if !constraintNames[name] || !project.AnnotationNamed(segs, name) {
			continue
		}
		bad := func(format string, args ...any) {
			m.errorf(s, "constraint", "@"+name+" "+format, args...)
		}
		arg := func(i int, n string) ast.Expr {
			if e := project.NamedArg(an.Args(), n); e != nil {
				return e
			}
			if p := project.ArgExprs(an.Args()); i < len(p) {
				return p[i]
			}
			return nil
		}
		kind := bounded(t)
		switch name {
		case "min", "max":
			if kind != "number" {
				bad("bounds a number, and %s is %s", subject, article(t))
				continue
			}
			text := strings.TrimSpace(arg(0, "n").Syntax().Text())
			f, _, err := big.ParseFloat(text, 10, 64, big.ToNearestEven)
			if err != nil {
				bad("takes an integer or a decimal")
				continue
			}
			if i, err := strconv.ParseInt(text, 10, 64); err == nil {
				c[name] = i
			} else {
				c[name] = text
			}
			if name == "min" {
				lo = f
			} else {
				hi = f
			}
		case "length", "items":
			if want := map[string]string{"length": "string", "items": "list"}[name]; kind != want {
				bad("bounds a %s, and %s is %s", map[string]string{"string": "String", "list": "list or set"}[want], subject, article(t))
				continue
			}
			key := map[string]string{"length": "Length", "items": "Items"}[name]
			var l, h *uint64
			for i, n := range []string{"min", "max"} {
				e := arg(i, n)
				if e == nil {
					continue
				}
				v, err := strconv.ParseUint(strings.TrimSpace(e.Syntax().Text()), 10, 64)
				if err != nil {
					bad("takes whole numbers")
					continue
				}
				c[n+key] = v
				if i == 0 {
					l = &v
				} else {
					h = &v
				}
			}
			switch {
			case l == nil && h == nil:
				bad("has no bound: give min, max or both")
			case l != nil && h != nil && *l > *h:
				bad("has a minimum above its maximum")
			}
		case "pattern":
			if kind != "string" {
				bad("bounds a String, and %s is %s", subject, article(t))
				continue
			}
			p, _ := resolve.StringValue(arg(0, "re").Syntax())
			if _, err := regexp.Compile(p); err != nil || p == "" {
				bad("holds no I-Regexp: %q", p)
				continue
			}
			c["pattern"] = p
		case "format":
			f := ""
			switch e := arg(0, "f").(type) {
			case ast.PathExpr:
				f = resolve.PathText(e.Path().N)
			default:
				f, _ = resolve.StringValue(e.Syntax())
			}
			switch {
			case kind == "bytes" && !viewsiface.BytesFormats[f]:
				bad("on Bytes is password, multiline or hex, not %s", f)
				continue
			case kind != "string" && kind != "bytes":
				bad("bounds a String or Bytes, and %s is %s", subject, article(t))
				continue
			case !viewsiface.Formats[f]:
				bad("is email, uri, date, time, password, multiline, host or hex, not %s", f)
				continue
			}
			c["format"] = f
		}
	}
	if lo != nil && hi != nil && lo.Cmp(hi) > 0 && len(sites) > 0 {
		m.errorf(sites[0], "constraint", "@min is above @max on %s", subject)
	}
	if len(c) > 0 {
		put(a, "sparrow.constraints", c)
	}
}

// bounded says what a type holds for the constraints: "number", "string",
// "bytes" or "list", through optionals and aliases, or "".
func bounded(t SparrowRef) string {
	for i := 0; i < 8; i++ {
		switch {
		case t.Kind == schema.RefOptional:
			t = *t.Elem
		case t.Kind == schema.RefList:
			return "list"
		case t.Kind != schema.RefNamed:
			return ""
		case t.Type != nil && t.Type.Kind == schema.KindAlias:
			t = t.Type.Target
		case t.Type != nil:
			return ""
		default:
			switch t.Builtin {
			case schema.TypeInt, schema.TypeUint, schema.TypeFloat32, schema.TypeFloat64:
				return "number"
			case schema.TypeString:
				return "string"
			case schema.TypeBytes:
				return "bytes"
			}
			return ""
		}
	}
	return ""
}

// article says what a type is, for a diagnostic: "a String", "Note".
func article(t SparrowRef) string {
	if s := t.String(); s != "" {
		return "a " + s
	}
	return "this type"
}
