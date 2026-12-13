package rpc_test

import (
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// journalWith is a facet of readings with named views where VIEWS stands.
func journalWith(views string) string {
	return strings.Replace(`import("std/apis@3", "std/sparrow@3", "std/views@1")

journal: service {
  @effect(read)
  list_readings(): call(List(Reading))
  @effect(read)
  get_reading(id: ReadingId): call(Reading)
  add_reading(name: String, count: Int, notes?: String): call(Reading)
  delete_reading(id: ReadingId): call
}

ReadingId = String

Reading: type {
  id: ReadingId
  name: String
  count: Int
  notes?: String
}

example_journal: sparrow.facet("example.journal") {
  service(journal) {
    list_readings = method<idempotent>()
    get_reading = method<idempotent>()
    add_reading = method()
    delete_reading = method()
  }
VIEWS
}
`, "VIEWS", views, 1)
}

func read(name string, p ...uint64) viewsiface.Source {
	ref := viewsiface.StateRef{Name: name}
	if len(p) > 0 {
		ref.Path = p
	}
	return viewsiface.Source{Tag: viewsiface.SourceRead, Read: ref}
}

func compute(op string, args ...viewsiface.Source) viewsiface.Source {
	return viewsiface.Source{Tag: viewsiface.SourceCompute, Compute: &viewsiface.Expression{Op: op, Args: args}}
}

func whole(n int64) viewsiface.Source {
	return viewsiface.Source{Tag: viewsiface.SourceValue, Value: viewsiface.Literal{Tag: viewsiface.LiteralInt, Int: n}}
}

// A named view declares its state, reads and derived values beside its
// content, written in markup, and compiles to the model of sparrow.views:
// inserts as parts, a repeated body as a template, a command's effects as
// its writes and refreshes, and a test as conditions every renderer reads
// (sparrow.views.reactive).
func TestNamedViews(t *testing.T) {
	m := buildOK(t, journalWith(`
  @display("Tonight")
  tonight: view(name = "") {
    count: state(Int, initial = 0)
    selected: state(ReadingId?)
    readings: read(journal.list_readings())
    total: derived(readings.size)

    | Readings so far: $total
    |
    | <stack axis="horizontal"><input bind={count} label="Count" /><button set={count} value={count + 1}>Increment</button></stack>
    | <for each={readings} as="entry" key="id"><open view="detail" input={entry.id}>**$entry.name** · $entry.count</open></for>
    | <form method="journal.add_reading" submit="Save"><input field="name" label="Name" /><bind field="count" value={count} /><success as="created"><set target={selected} value={created.id} /><refresh source={readings} /></success></form>
    | <if test={selected != null}><value of={selected} /><else>Nothing picked.</else></if>
  }

  detail: view(input = ReadingId) {
    reading: read(journal.get_reading(id = input))

    | # $reading.name
    |
    | <button call={journal.delete_reading(id = reading.id)} confirm="Delete?">Delete</button>
  }`))
	f := m.Facets[0]
	readingID := sparrowType(t, f, "ReadingId").ID
	list, get := sparrowMethod(t, m, "list_readings").ID, sparrowMethod(t, m, "get_reading").ID
	add, del := sparrowMethod(t, m, "add_reading").ID, sparrowMethod(t, m, "delete_reading").ID
	holds := viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: state("selected")}

	got := authored(t, m, "")
	same(t, "title", got.Title, "Tonight")
	same(t, "state", got.State, []viewsiface.State{
		{Name: "count", Type: schema.TypeInt, Initial: ptr(whole(0))},
		{Name: "selected", Type: readingID},
	})
	same(t, "reads", got.Reads, []viewsiface.Read{{Name: "readings", Call: viewsiface.Call{Method: list}}})
	same(t, "body", got.Body, []viewsiface.Element{
		viewsiface.El(viewsiface.Text{Text: "Readings so far: …", Parts: []viewsiface.Source{text("Readings so far: "), compute("size", read("readings"))}}),
		viewsiface.El(viewsiface.Stack{Axis: viewsiface.AxisHorizontal, Body: []viewsiface.Element{
			viewsiface.El(viewsiface.Input{State: "count", Label: "Count"}),
			viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Label: "Increment",
				Write: []viewsiface.Write{{State: "count", From: ptr(compute("+", state("count"), whole(1)))}}}}),
		}}),
		viewsiface.El(viewsiface.Show{From: ptr(read("readings")), Display: &viewsiface.Display{Template: true, Key: []uint64{0}, Each: []viewsiface.Element{
			viewsiface.El(viewsiface.ViewLink{View: "detail", Label: "**…** · …",
				Parts: []viewsiface.Source{text("**"), item(1), text("** · "), item(2)},
				Input: &viewsiface.ViewInput{Type: readingID, Set: []viewsiface.Assign{{To: []uint64{}, From: item(0)}}}}),
		}}}),
		viewsiface.El(viewsiface.Form{Command: viewsiface.Command{
			Call:  &viewsiface.Call{Method: add, Set: []viewsiface.Assign{{To: []uint64{1}, From: state("count")}}},
			Write: []viewsiface.Write{{State: "selected", From: ptr(item(0))}},
		}, Refresh: []string{"readings"}, Fields: []viewsiface.FormField{{Path: []uint64{0}, Label: "Name"}}, Submit: "Save"}),
		viewsiface.El(viewsiface.Show{Common: viewsiface.Common{When: &holds}, From: ptr(state("selected"))}),
		viewsiface.El(viewsiface.Text{Common: viewsiface.Common{When: &viewsiface.Condition{Tag: viewsiface.ConditionNot, Not: &holds}}, Text: "Nothing picked."}),
	})

	detail := authored(t, m, "detail")
	same(t, "detail input", detail.Input, readingID)
	same(t, "detail reads", detail.Reads, []viewsiface.Read{
		{Name: "reading", Call: viewsiface.Call{Method: get, Set: []viewsiface.Assign{{To: []uint64{0}, From: input()}}}},
	})
	same(t, "detail body", detail.Body, []viewsiface.Element{
		viewsiface.El(viewsiface.Text{Text: "# …", Parts: []viewsiface.Source{text("# "), read("reading", 1)}}),
		viewsiface.El(viewsiface.Action{Command: viewsiface.Command{
			Call:  &viewsiface.Call{Method: del, Set: []viewsiface.Assign{{To: []uint64{0}, From: read("reading", 0)}}},
			Label: "Delete", Confirm: "Delete?",
		}}),
	})
}

// Structure and markup that say the same compile to the same view
// (sparrow.views.reactive.semantic_tree).
func TestNamedViewStructure(t *testing.T) {
	structure := buildOK(t, journalWith(`
  a: view {
    count: state(Int, initial = 0)
    stack(axis = horizontal) {
      input(bind = count, label = "Count")
      button(set = count, value = count + 1) {
        | Increment
      }
    }
  }`))
	markup := buildOK(t, journalWith(`
  a: view {{
    <state id="count" type={Int} initial={0} />
    <stack axis="horizontal"><input bind={count} label="Count" /><button set={count} value={count + 1}>Increment</button></stack>
  }}`))
	same(t, "view", authored(t, structure, "a"), authored(t, markup, "a"))
}

// The views of std/sparrow's map values still compile beside std/views.
func TestNamedViewsKeepMapValues(t *testing.T) {
	m := buildOK(t, journalWith(`
  view("old", {body = [{text = "Kept."}]})
  b: view {
    | <open view="old">Old</open>
  }`))
	same(t, "old", authored(t, m, "old"), &viewsiface.View{Body: []viewsiface.Element{viewsiface.El(viewsiface.Text{Text: "Kept."})}})
	same(t, "b", authored(t, m, "b").Body, []viewsiface.Element{viewsiface.El(viewsiface.ViewLink{View: "old", Label: "Old"})})
}

// A named view that names what it lacks, or uses a value where its type or
// its place doesn't allow it, is reported at the place
// (sparrow.views.reactive.typed_bindings).
func TestNamedViewDiagnostics(t *testing.T) {
	cases := []struct{ views, want string }{
		{"a: view {\n | $nope\n }", "the view has no nope"},
		{"a: view {\n x: derived(y)\n y: derived(x)\n | $x\n }", "depends on itself"},
		{"a: view {\n n: state(Int)\n | x\n }", "starts with a value"},
		{"a: view {\n n: state(Int, initial = 0)\n n: state(Int, initial = 1)\n | x\n }", "the view declares n twice"},
		{"a: view {\n n: state(Gadget, initial = 0)\n | x\n }", "has no type Gadget"},
		{"a: view {\n r: read(journal.list_readings())\n | <button set={r}>x</button>\n }", "isn't a value of the view's state"},
		{"a: view {\n n: state(Int, initial = 0)\n | <if test={n}>x</if>\n }", "a test is a Bool"},
		{"a: view {\n | <open view=\"nowhere\">x</open>\n }", `has no view "nowhere"`},
		{"d: view(input = ReadingId) {\n | d\n }\n a: view {\n | <open view=\"d\">x</open>\n }", "takes a ReadingId"},
		{"view(\"a\", {body = []})\n a: view {\n | x\n }", `has a view named "a" already`},
		{"a: view {\n | <stack><success /></stack>\n }", "<success> stands inside"},
		{"a: view {\n | <stack shape=\"round\">x</stack>\n }", "<stack> has no attribute shape"},
		{"a: view {\n | <stack axis=\"diagonal\">x</stack>\n }", "axis is one of vertical, horizontal"},
		{"a: view {\n n: state(Int, initial = 0)\n | <stack><state id=\"m\" type={Int} /></stack>\n }", "stands at the top of the view"},
		{"a: view {\n s: state(ReadingId?)\n r: read(journal.list_readings())\n" +
			" | <for each={r} as=\"entry\"><button call={journal.delete_reading(id = entry.id)}><success><set target={s} value={entry.id} /></success>Delete</button></for>\n }",
			"entry isn't at hand here"},
		{"a: view {\n s: state(ReadingId?)\n | <button set={s} value={s}><success as=\"x\" /></button>\n }", "names the result of a call"},
		{"a: view {\n r: read(journal.list_readings())\n | <for each={r} as=\"r\">x</for>\n }", "r names a value of the view already"},
		{"a: view {\n | <form method=\"journal.add_reading\"><input field=\"weight\" /></form>\n }", "has no member weight"},
	}
	for _, c := range cases {
		_, res := build(t, map[string]string{"index.spar": journalWith(c.views)})
		if got := diags(res); !strings.Contains(got, c.want) {
			t.Errorf("%s:\ngot  %q\nwant %q", c.views, got, c.want)
		}
	}
}
