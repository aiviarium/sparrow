package rpc

// The meaning annotations of std/types (@role, @tone, @unit, @media_type,
// @effect, @ref) on a member, an alias, an enum value, a union's variant or a
// call, written as the annotations `sparrow.role`, `sparrow.tone`,
// `sparrow.unit`, `sparrow.media_type`, `sparrow.effect` and `sparrow.ref`
// that the views' descriptions read (sparrow.language.data.types.meanings,
// sparrow.views.descriptions).

import (
	"regexp"
	"slices"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// meanings are the meaning annotations by name: the name of their parameter
// and the annotation they are written as.
var meanings = map[string]struct{ param, key string }{
	"role":       {"r", viewsiface.AnnotationRole},
	"tone":       {"t", viewsiface.AnnotationTone},
	"unit":       {"u", viewsiface.AnnotationUnit},
	"media_type": {"t", viewsiface.AnnotationMediaType},
	"effect":     {"e", viewsiface.AnnotationEffect},
	"ref":        {"facet", viewsiface.AnnotationRef},
}

var mediaType = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9!#$&^_.+-]*/[A-Za-z0-9][A-Za-z0-9!#$&^_.+-]*$`)

// mean writes the meaning annotations among sites as annotations of a
// definition named subject, of type t where it has one, and reports a unit on
// what is no number, a media type that is none, or a role that its type can't
// play (sparrow.language.data.types.meanings.meaning_checked). A value its
// enum doesn't have is reported as the argument of the annotation.
func (m *Model) mean(a *schema.Annotations, sites []resolve.Site, subject string, t SparrowRef) {
	var refs []map[string]any
	defer func() { m.putRefs(a, refs) }()
	for _, s := range sites {
		if s.N == nil || s.N.Kind != syntax.Annotation {
			continue
		}
		an := ast.Annotation{N: s.N}
		segs := resolve.PathSegs(an.Path().N)
		name := last(segs)
		x, ok := meanings[name]
		if !ok || !project.AnnotationNamed(segs, name) {
			continue
		}
		bad := func(format string, args ...any) {
			m.errorf(s, "meaning", strings.TrimSpace(s.N.Text())+" "+format, args...)
		}
		if name == "ref" {
			if r := m.ref(an, subject, t, bad); r != nil {
				if n := len(refs); n > 0 && refs[n-1]["prefix"] == nil {
					bad("follows a @ref with no prefix: each but the last of several has the prefix its values start with")
					continue
				}
				refs = append(refs, r)
			}
			continue
		}
		e := project.NamedArg(an.Args(), x.param)
		if args := project.ArgExprs(an.Args()); e == nil && len(args) > 0 {
			e = args[0]
		}
		if e == nil {
			bad("has no value")
			continue
		}
		v := ""
		if pe, ok := e.(ast.PathExpr); ok {
			v = last(resolve.PathSegs(pe.Path().N))
		} else {
			v, _ = resolve.StringValue(e.Syntax())
		}
		switch name {
		case "role":
			r := viewsiface.Role(v)
			switch kind := roleKind(t); {
			case !slices.Contains(viewsiface.AllRoles, r): // the parameter's enum reports it
				continue
			case !viewsiface.PlayedBy(r, kind):
				bad("is the role of %s, and %s is %s", roleOf(r), subject, article(t))
				continue
			}
		case "tone":
			if !slices.Contains(viewsiface.ToneNames, v) {
				continue
			}
		case "effect":
			if !slices.Contains(viewsiface.Effects, viewsiface.Effect(v)) {
				continue
			}
		case "unit":
			if bounded(t) != "number" {
				bad("is the unit of a number, and %s is %s", subject, article(t))
				continue
			}
		case "media_type":
			if !mediaType.MatchString(v) {
				bad("holds no media type of the form type/subtype")
				continue
			}
		}
		put(a, x.key, v)
	}
}

// ref reads @ref(facet, view, prefix), and reports it on a member that is no
// key or list of keys, a prefix on what is no String, or a facet or a view
// named outside their grammars.
func (m *Model) ref(an ast.Annotation, subject string, t SparrowRef, bad func(string, ...any)) map[string]any {
	text := func(i int, n string) (string, bool) {
		e := project.NamedArg(an.Args(), n)
		if args := project.ArgExprs(an.Args()); e == nil && i < len(args) {
			e = args[i]
		}
		if e == nil {
			return "", false
		}
		s, _ := resolve.StringValue(e.Syntax())
		return s, true
	}
	facet, _ := text(0, "facet")
	view, _ := text(1, "view")
	prefix, hasPrefix := text(2, "prefix")
	kind := strings.TrimPrefix(roleKind(t), "list:")
	switch {
	case kind != "string" && kind != "integer" && kind != "uuid":
		bad("is on a key, a String, an integer or a Uuid, or a list of one, and %s is %s", subject, article(t))
	case hasPrefix && kind != "string":
		bad("has a prefix, which is for a String, and %s is %s", subject, article(t))
	case hasPrefix && prefix == "":
		bad("has an empty prefix: leave it out for a ref that takes every value")
	case !names.IsNodeID(facet):
		bad("names no facet: %q isn't a facet's name as its node publishes it", facet)
	case !viewsiface.ValidName(view):
		bad("names no view: %q isn't a view's name", view)
	default:
		r := map[string]any{"facet": facet, "view": view}
		if hasPrefix {
			r["prefix"] = prefix
		}
		return r
	}
	return nil
}

func anys[T any](xs []T) []any {
	out := make([]any, len(xs))
	for i, x := range xs {
		out[i] = x
	}
	return out
}

// putRefs writes the refs of a definition as sparrow.ref: one as a Ref, and
// several as a list of them, in the order they are written.
func (m *Model) putRefs(a *schema.Annotations, refs []map[string]any) {
	switch len(refs) {
	case 0:
	case 1:
		put(a, viewsiface.AnnotationRef, refs[0])
	default:
		put(a, viewsiface.AnnotationRef, anys(refs))
	}
}

// roleOf says in words what plays a role, for a diagnostic: "a timestamp".
func roleOf(r viewsiface.Role) string {
	var out []string
	for _, k := range []struct{ kind, words string }{{"string", "a string"}, {"integer", "an integer"}, {"float", "a float"}, {"uuid", "a uuid"},
		{"timestamp", "a timestamp"}, {"enum", "an enum"}, {"list:string", "a list of strings"}, {"list:enum", "a list of enums"}} {
		if viewsiface.PlayedBy(r, k.kind) {
			out = append(out, k.words)
		}
	}
	if n := len(out); n > 1 {
		return strings.Join(out[:n-1], ", ") + " or " + out[n-1]
	}
	return strings.Join(out, "")
}

// roleKind says what a type holds for the roles, through optionals and
// aliases: string, integer, float, uuid, timestamp, enum, or list:K of one of
// those; or "".
func roleKind(t SparrowRef) string {
	for i := 0; i < 8; i++ {
		switch {
		case t.Kind == schema.RefOptional:
			t = *t.Elem
		case t.Kind == schema.RefList:
			if k := roleKind(*t.Elem); k != "" && !strings.HasPrefix(k, "list:") {
				return "list:" + k
			}
			return ""
		case t.Kind != schema.RefNamed:
			return ""
		case t.Type != nil && t.Type.Kind == schema.KindAlias:
			t = t.Type.Target
		case t.Type != nil && t.Type.Kind == schema.KindEnum:
			return "enum"
		case t.Type != nil:
			return ""
		default:
			return map[uint64]string{
				schema.TypeString: "string", schema.TypeInt: "integer", schema.TypeUint: "integer", schema.TypeFloat32: "float",
				schema.TypeFloat64: "float", schema.TypeUUID: "uuid", schema.TypeTimestamp: "timestamp",
			}[t.Builtin]
		}
	}
	return ""
}
