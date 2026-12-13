package rpc_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/viewsiface"
)

// reactiveView is the facet of things with a view written in Sparrow: its
// input, some state, a read, and the markup.
func reactiveView(decls, markup string) string {
	return strings.Replace(thingsWith(`
  a: view(input = Thing) {
    n: state(Int, initial = 0)
    picked: state(String?)
    `+decls+`
    | `+markup+`
  }`), shead, shead+"import(\"std/views@1\")\n", 1)
}

// setN is markup that writes the value of an expression into the state n.
func setN(expr string) string {
	return `<button set={n} value={` + expr + `}>Go</button>`
}

func lit(l viewsiface.Literal) viewsiface.Source {
	return viewsiface.Source{Tag: viewsiface.SourceValue, Value: l}
}

func num(n int64) viewsiface.Source {
	return lit(viewsiface.Literal{Tag: viewsiface.LiteralInt, Int: n})
}

func op(name string, args ...viewsiface.Source) viewsiface.Source {
	if args == nil {
		args = []viewsiface.Source{}
	}
	return viewsiface.Source{Tag: viewsiface.SourceCompute, Compute: &viewsiface.Expression{Op: name, Args: args}}
}

func readOf(name string, p ...uint64) viewsiface.Source {
	ref := viewsiface.StateRef{Name: name}
	if len(p) > 0 {
		ref.Path = p
	}
	return viewsiface.Source{Tag: viewsiface.SourceRead, Read: ref}
}

// computed are the sources of a view that compute, outermost first, in the
// order the view holds them.
func computed(v any) []viewsiface.Source {
	var out []viewsiface.Source
	var walk func(x reflect.Value)
	walk = func(x reflect.Value) {
		switch x.Kind() {
		case reflect.Pointer, reflect.Interface:
			if !x.IsNil() {
				walk(x.Elem())
			}
		case reflect.Slice:
			for i := range x.Len() {
				walk(x.Index(i))
			}
		case reflect.Struct:
			if s, ok := x.Interface().(viewsiface.Source); ok && s.Tag == viewsiface.SourceCompute {
				out = append(out, s)
				return
			}
			for i := range x.NumField() {
				if x.Type().Field(i).IsExported() {
					walk(x.Field(i))
				}
			}
		}
	}
	walk(reflect.ValueOf(v))
	return out
}

// A read calls a method with its arguments by name or by position, each set
// into the part of the input it is, from a value in scope
// (sparrow.views.reactive.typed_bindings).
func TestReactiveReads(t *testing.T) {
	cases := []struct {
		decl string
		from viewsiface.Source
	}{
		{`thing: read(things.get(id = picked))`, state("picked")},
		{`thing: read(get(picked))`, state("picked")},
		{`thing: read(things.get(id = input.id))`, input(0)},
		{`thing: read(get(id = "t_1"))`, text("t_1")},
	}
	for _, c := range cases {
		m := buildOK(t, reactiveView(c.decl, "Hello"))
		get := sparrowMethod(t, m, "get").ID
		same(t, c.decl, authored(t, m, "a").Reads, []viewsiface.Read{
			{Name: "thing", Call: viewsiface.Call{Method: get, Set: []viewsiface.Assign{{To: []uint64{0}, From: c.from}}}},
		})
	}
}

// An expression compiles to the operations it is written with, over the parts
// of values in scope its names and members reach; a member of a value is
// preferred to its size (sparrow.views.reactive.operations).
func TestReactiveExpressions(t *testing.T) {
	cases := []struct {
		expr string
		want viewsiface.Source
	}{
		{`n + 1`, op("+", state("n"), num(1))},
		{`-n * (n - 2) % 3`, op("%", op("*", op("-", num(0), state("n")), op("-", state("n"), num(2))), num(3))},
		{`input.name.size`, op("size", input(1))},
		{`size(input.name)`, op("size", input(1))},
		{`thing.size + -1`, op("+", readOf("thing", 2), num(-1))},
		{`if picked != null and not (n >= 3) { n } else { 0 }`, op("if",
			op("and", op("!=", state("picked"), op("null")), op("not", op(">=", state("n"), num(3)))),
			state("n"), num(0))},
		{`if input.parent.name == "x" { 1 } else if n < 2 or n > 4 { 2 } else { 3 }`, op("if",
			op("==", input(3, 1), text("x")), num(1),
			op("if", op("or", op("<", state("n"), num(2)), op(">", state("n"), num(4))), num(2), num(3)))},
	}
	for _, c := range cases {
		m := buildOK(t, reactiveView(`thing: read(things.get(id = input.id))`, setN(c.expr)))
		got := computed(authored(t, m, "a").Body)
		if len(got) != 1 {
			t.Errorf("%s: %d computed sources", c.expr, len(got))
			continue
		}
		same(t, c.expr, got[0], c.want)
	}
}

// A name that isn't in scope, a member a value lacks, an operation on values
// of the wrong types, a call where a value stands, and a read of a method
// that isn't an idempotent read or is given the wrong arguments are reported
// at their place (sparrow.views.reactive.typed_bindings).
func TestReactiveDiagnostics(t *testing.T) {
	read := `thing: read(things.get(id = input.id))`
	cases := [][3]string{
		{read, setN(`m + 1`), "nothing named m is in scope"},
		{read, setN(`input.nope`), "Thing has no member nope"},
		{read, setN(`n + "x"`), "+ joins two texts"},
		{read, setN(`not n`), "not is of a Bool"},
		{read, setN(`n > "x"`), "orders two numbers"},
		{read, setN(`n == input`), "compares values of one type"},
		{read, setN(`1.5`), "a whole number"},
		{read, setN(`size(null)`), "size is of a list"},
		{read, setN(`things.get(id = "x")`), "a call is an effect"},
		{read, setN(`things.get`), "things.get is a call"},
		{read, setN(`if n > 0 { 1 } else { "x" }`), "the branches of an if"},
		{read, setN(`if n { 1 } else { 2 }`), "an if tests a Bool"},
		{read, setN(`thing.size + 1`), ""},
		{`thing: read(things.rename(id = "x", name = "y"))`, "Hello", "rename isn't idempotent"},
		{`thing: read(things.count(parent = "x"))`, "Hello", "count has the effect run"},
		{`thing: read(things.get())`, "Hello", "get needs id"},
		{`thing: read(things.get(key = "x"))`, "Hello", "get has no parameter key"},
		{`thing: read(things.get("x", "y"))`, "Hello", "get takes id"},
		{`thing: read(things.get(id = "x", id = "y"))`, "Hello", "id is given twice"},
		{`thing: read(things.get(id = n))`, "Hello", "id takes a"},
		{`thing: read(things.get(id = null))`, "Hello", "id is required, and null leaves it out"},
		{`thing: read(things.fetch())`, "Hello", "acme.things has no call things.fetch"},
		{`thing: read(n())`, "Hello", "n is a value in scope"},
		{`everything: read(things.list())`, "Hello", "a named read returns one value"},
		{read, `<button call={things.rename(id = input.id, name = "x")}>Rename</button>`, ""},
		{read, `<button call={things.rename(id = input.id)}>Rename</button>`, "rename needs name"},
	}
	for _, c := range cases {
		_, res := build(t, map[string]string{"index.spar": reactiveView(c[0], c[1])})
		got := diags(res)
		switch want := c[2]; {
		case want == "" && res.Diags.HasErrors():
			t.Errorf("%s %s:\n%s", c[0], c[1], got)
		case want != "" && !strings.Contains(got, want):
			t.Errorf("%s %s:\ngot  %q\nwant %q", c[0], c[1], got, want)
		}
	}
}
