package rpc

// How a view's values are read against the model of sparrow.views
// (sparrow.language.apis.sparrow.descriptions.authored_views): a map written
// in a view is a struct of viewsiface, read member by member. The members'
// names, which are required and what the values of each enum are come from the
// model and the contract itself; a member whose value depends on a type, such
// as a path or a call, is read by the compiler of views.go, and every other
// member is read here, by its Go type.

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// A member is a field of a struct of the model: the name the contract gives
// it, its tag, and whether the contract requires it.
type viewMember struct {
	name  string
	tag   uint64
	index []int
	req   bool
}

// membersOf are the members of a struct of the model, in the order of its
// fields, those of an embedded struct where it stands.
func membersOf(t reflect.Type) []viewMember {
	var out []viewMember
	var walk func(t reflect.Type, at []int)
	walk = func(t reflect.Type, at []int) {
		for i := range t.NumField() {
			f := t.Field(i)
			index := append(slices.Clone(at), i)
			if f.Anonymous {
				walk(f.Type, index)
			} else if tag, ok := f.Tag.Lookup("sp"); ok {
				n, opts, _ := strings.Cut(tag, ",")
				id, _ := strconv.ParseUint(n, 10, 64)
				out = append(out, viewMember{Snake(f.Name), id, index, opts == "req"})
			}
		}
	}
	walk(t, nil)
	return out
}

// words says a type of the model in words, as "a form field".
func words(t reflect.Type) string {
	w := strings.ToLower(viewsiface.NameInWords(t.Name()))
	if strings.ContainsRune("aeiou", rune(w[0])) {
		return "an " + w
	}
	return "a " + w
}

// memberNames lists the names of members, in order.
func memberNames(ms []viewMember) string {
	names := make([]string, len(ms))
	for i, m := range ms {
		names[i] = m.name
	}
	return strings.Join(names, ", ")
}

// A scope is what the members of a struct are read against: the item at hand,
// where its sources, conditions and elements start, and the value where its
// paths start.
type scope struct{ item, from atHand }

// members reads the map e as a struct of the model of the type dst points to:
// its keys are members of it, each once, and every member the contract
// requires is written, or dst has it already. Nil where e is no map.
func (v *viewCompiler) members(e ast.Expr, dst any) map[string]ast.Expr {
	rv := reflect.ValueOf(dst).Elem()
	ms := membersOf(rv.Type())
	what := words(rv.Type())
	mp, ok := e.(ast.MapExpr)
	if !ok {
		v.errorf(e, "%s is written as a map, with %s", what, memberNames(ms))
		return nil
	}
	out := map[string]ast.Expr{}
	for _, en := range mp.MapEntries() {
		key := resolve.PathText(en.Path().N)
		switch {
		case !slices.ContainsFunc(ms, func(m viewMember) bool { return m.name == key }):
			v.errorf(en.Expr(), "%s has no member %s: it has %s", what, key, memberNames(ms))
		case out[key] != nil:
			v.errorf(en.Expr(), "%s has %s twice", what, key)
		default:
			out[key] = en.Expr()
		}
	}
	for _, m := range ms {
		if m.req && out[m.name] == nil && rv.FieldByIndex(m.index).IsZero() {
			v.errorf(e, "%s has no %s", what, m.name)
		}
	}
	return out
}

// apply reads the members of dst that mm holds, other than those the caller
// reads itself.
func (v *viewCompiler) apply(dst any, mm map[string]ast.Expr, s scope, own ...string) {
	rv := reflect.ValueOf(dst).Elem()
	for _, m := range membersOf(rv.Type()) {
		if x := mm[m.name]; x != nil && !slices.Contains(own, m.name) {
			v.member(rv.FieldByIndex(m.index), m.name, x, s)
		}
	}
}

// fill reads the struct dst points to from the map e, but the members own.
func (v *viewCompiler) fill(e ast.Expr, dst any, s scope, own ...string) map[string]ast.Expr {
	mm := v.members(e, dst)
	v.apply(dst, mm, s, own...)
	return mm
}

// fillOf reads a struct of the model of type T from the map e.
func fillOf[T any](v *viewCompiler, e ast.Expr, s scope) T {
	var out T
	v.fill(e, &out, s)
	return out
}

// listOf reads a list of structs of type T.
func listOf[T any](v *viewCompiler, e ast.Expr, s scope) []T {
	out := []T{}
	for _, x := range v.list(e, "a list of "+words(reflect.TypeFor[T]())+"s") {
		out = append(out, fillOf[T](v, x, s))
	}
	return out
}

// pointerTo reads a struct of type T, as the value of an optional member.
func pointerTo[T any](v *viewCompiler, e ast.Expr, s scope) *T {
	x := fillOf[T](v, e, s)
	return &x
}

// member reads the value of one member by its Go type.
func (v *viewCompiler) member(f reflect.Value, name string, x ast.Expr, s scope) {
	if f.Kind() == reflect.Uint64 {
		if vals := enumValues()[f.Type().Name()]; vals != nil {
			f.SetUint(v.enum(x, name, vals))
			return
		}
	}
	switch p := f.Addr().Interface().(type) {
	case *string:
		*p = v.text(x, name)
		switch name {
		case "id":
			v.elementID(x.Syntax(), *p)
		case "state":
			v.declared(x, *p)
		}
	case *bool:
		*p = v.boolean(x, name)
	case *uint64:
		*p = v.number(x, name)
	case *int64:
		*p = v.integer(x, name)
	case *[]string:
		*p = []string{}
		for _, y := range v.list(x, name) {
			*p = append(*p, v.text(y, name))
		}
	case *[]uint64:
		*p, _ = v.path(x, s.from, "the value")
	case *[][]uint64:
		*p = v.paths(x, s.from, name)
	case *[]viewsiface.Element:
		*p = v.elements(x, s.item)
	case **viewsiface.Condition:
		*p = v.condition(x, s.item)
	case **viewsiface.ViewLink:
		l := v.link(x, s.item)
		*p = &l
	case *viewsiface.Literal:
		*p = v.literal(x)
	case **viewsiface.Literal:
		l := v.literal(x)
		*p = &l
	case *viewsiface.Source:
		*p, _ = v.source(x, s.item)
	case **viewsiface.Source:
		src, _ := v.source(x, s.item)
		*p = &src
	case **viewsiface.Collection:
		c, _ := v.collection(x, s.item)
		*p = &c
	case *[]viewsiface.Assign:
		*p, _ = v.set(x, s.from, s.item)
	case *[]viewsiface.FormField:
		*p = []viewsiface.FormField{}
		for _, y := range v.list(x, name) {
			*p = append(*p, v.field(y, s))
		}
	case *[]viewsiface.Section:
		*p = listOf[viewsiface.Section](v, x, s)
	case *[]viewsiface.Pane:
		*p = listOf[viewsiface.Pane](v, x, s)
	case *[]viewsiface.Choice:
		*p = listOf[viewsiface.Choice](v, x, s)
	case *[]viewsiface.Step:
		*p = listOf[viewsiface.Step](v, x, s)
	case *[]viewsiface.Sort:
		*p = listOf[viewsiface.Sort](v, x, s)
	case *[]viewsiface.FieldGroup:
		*p = listOf[viewsiface.FieldGroup](v, x, s)
	case *[]viewsiface.FileRoot:
		*p = listOf[viewsiface.FileRoot](v, x, s)
	case *[]viewsiface.Argument, *[]viewsiface.Read, *[]viewsiface.Source, *[]viewsiface.Write:
		v.errorf(x, "%s requires a markup declaration in a named view", name)
	case *[]viewsiface.Enhancement:
		*p = listOf[viewsiface.Enhancement](v, x, s)
	case **viewsiface.Item:
		*p = pointerTo[viewsiface.Item](v, x, s)
	case **viewsiface.NodeRef:
		*p = pointerTo[viewsiface.NodeRef](v, x, s)
	case **viewsiface.ThingKind:
		*p = pointerTo[viewsiface.ThingKind](v, x, s)
	default:
		panic("views: no way to read a member of type " + f.Type().String())
	}
}

// An enumValue is a value of an enum of the contract, by the name an author
// writes and its sigil.
type enumValue struct {
	name  string
	sigil uint64
}

// enumValues are the values of the enums of sparrow.views, by the name of the
// enum, which is the name of its type in the model.
var enumValues = sync.OnceValue(func() map[string][]enumValue {
	i := viewsiface.Interface()
	sigils := map[uint64]string{}
	for _, s := range i.Sigils {
		sigils[s.ID] = s.Name
	}
	out := map[string][]enumValue{}
	for _, t := range i.Types {
		if t.Kind == schema.KindEnum {
			for _, id := range t.Values {
				out[t.Name] = append(out[t.Name], enumValue{Snake(strings.TrimPrefix(sigils[id], t.Name+".")), id})
			}
		}
	}
	return out
})

// enum reads an enum's value, written as its name, and returns its sigil.
func (v *viewCompiler) enum(e ast.Expr, what string, vals []enumValue) uint64 {
	if pe, ok := e.(ast.PathExpr); ok {
		name := resolve.PathText(pe.Path().N)
		for _, x := range vals {
			if x.name == name {
				return x.sigil
			}
		}
	}
	names := make([]string, len(vals))
	for i, x := range vals {
		names[i] = x.name
	}
	v.errorf(e, "%s is one of %s", what, strings.Join(names, ", "))
	return 0
}

// literal reads a Literal, written as itself: true or false, a whole number,
// or text.
func (v *viewCompiler) literal(e ast.Expr) viewsiface.Literal {
	if s, ok := resolve.StringValue(e.Syntax()); ok {
		return viewsiface.Literal{Tag: viewsiface.LiteralText, Text: s}
	}
	switch t := strings.ReplaceAll(strings.TrimSpace(e.Syntax().Text()), " ", ""); t {
	case "true", "false":
		return viewsiface.Literal{Tag: viewsiface.LiteralBool, Bool: t == "true"}
	default:
		if n, err := strconv.ParseInt(t, 10, 64); err == nil {
			return viewsiface.Literal{Tag: viewsiface.LiteralInt, Int: n}
		}
	}
	v.errorf(e, "a literal is true or false, a whole number or text")
	return viewsiface.Literal{}
}

func (v *viewCompiler) boolean(e ast.Expr, what string) bool {
	switch t := strings.TrimSpace(e.Syntax().Text()); t {
	case "true", "false":
		return t == "true"
	}
	v.errorf(e, "%s is true or false", what)
	return false
}

func (v *viewCompiler) number(e ast.Expr, what string) uint64 {
	n, err := strconv.ParseUint(strings.TrimSpace(e.Syntax().Text()), 10, 64)
	if err != nil {
		v.errorf(e, "%s is written as a whole number", what)
	}
	return n
}

func (v *viewCompiler) integer(e ast.Expr, what string) int64 {
	n, err := strconv.ParseInt(strings.ReplaceAll(strings.TrimSpace(e.Syntax().Text()), " ", ""), 10, 64)
	if err != nil {
		v.errorf(e, "%s is written as a whole number", what)
	}
	return n
}
