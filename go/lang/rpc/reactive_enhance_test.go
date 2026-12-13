package rpc_test

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/viewsiface"
)

// enhanceFacet is a facet whose members the tests below give.
const enhanceFacet = `
import("std/apis@3", "std/sparrow@3", "std/views@1")
journal: service {
  @effect(read)
  list_readings(): call(List(Reading))
  @effect(read)
  get_reading(id: ReadingId): call(Reading)
}
ReadingId = String
Reading: type {
  id: ReadingId
  name: String
  count: Int
  notes: String
}
example_journal: sparrow.facet("example.journal") {
  service(journal) {
    list_readings = method<idempotent>()
    get_reading = method<idempotent>()
  }
%s
}
`

// mainView builds the facet with members, and returns its main view, or
// the diagnostics where it doesn't build.
func mainView(t *testing.T, members string) (*viewsiface.View, string) {
	t.Helper()
	m, res := build(t, map[string]string{"index.spar": fmt.Sprintf(enhanceFacet, members)})
	if res.Diags.HasErrors() {
		return nil, diags(res)
	}
	v, err := viewsiface.Decode(viewsiface.Authored(m.Facets[0].Def.Annotations)[""])
	if err != nil {
		t.Fatal(err)
	}
	return v, ""
}

// walkElements calls fn with each element a view holds, however deep, an
// enhancement's included where enhancements is set, and the stacks it
// passes through.
func walkElements(v reflect.Value, enhancements bool, fn func(*viewsiface.Element)) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			walkElements(v.Elem(), enhancements, fn)
		}
	case reflect.Slice:
		for i := range v.Len() {
			walkElements(v.Index(i), enhancements, fn)
		}
	case reflect.Struct:
		if e, ok := v.Addr().Interface().(*viewsiface.Element); ok {
			fn(e)
			if x := e.Variant(); x != nil {
				walkElements(reflect.ValueOf(x), enhancements, fn)
			}
			return
		}
		for i := range v.NumField() {
			if !enhancements && v.Type().Field(i).Name == "Enhancements" {
				continue
			}
			walkElements(v.Field(i), enhancements, fn)
		}
	}
}

// viewIDs are the ids of the elements, sections and panes a view holds,
// enhancements included.
func viewIDs(v *viewsiface.View) []string {
	var out []string
	var walk func(x reflect.Value)
	walk = func(x reflect.Value) {
		switch x.Kind() {
		case reflect.Pointer:
			if !x.IsNil() {
				walk(x.Elem())
			}
		case reflect.Slice:
			for i := range x.Len() {
				walk(x.Index(i))
			}
		case reflect.Struct:
			if c, ok := x.Interface().(viewsiface.Common); ok {
				if c.ID != "" {
					out = append(out, c.ID)
				}
				return
			}
			for i := range x.NumField() {
				walk(x.Field(i))
			}
		}
	}
	walk(reflect.ValueOf(v))
	return out
}

// enhancedBy finds the first stack whose enhancement is an element of the
// variant tag that ok accepts, if given.
func enhancedBy(t *testing.T, v *viewsiface.View, tag uint64, ok ...func(*viewsiface.Element) bool) *viewsiface.Stack {
	t.Helper()
	var out *viewsiface.Stack
	walkElements(reflect.ValueOf(v), true, func(e *viewsiface.Element) {
		s := &e.Stack
		if e.Tag != viewsiface.ElementStack || out != nil || len(s.Enhancements) == 0 {
			return
		}
		if el := &s.Enhancements[0].Body[0]; el.Tag == tag && (len(ok) == 0 || ok[0](el)) {
			out = s
		}
	})
	if out == nil {
		t.Fatalf("no stack enhanced by a variant %d", tag)
	}
	return out
}

const historyView = `
  tonight: view(name = "") {
    selected: state(ReadingId?)
    readings: read(journal.list_readings())
    reading: read(journal.get_reading(id = selected))

    | <section id="history" @display="History">
    |   <tabs>
    |     <tab id="list" @display="List">
    |       <collection id="readings" of={readings} key="id" select={selected}>
    |         <item as="entry">**$entry.name** · $entry.count</item>
    |       </collection>
    |     </tab>
    |     <tab id="facts" @display="Facts">
    |       <metric id="count" label="Count" value={reading.count} />
    |       <details><title>Notes</title><content of={reading.notes} /></details>
    |       <warning>Counts may run low.</warning>
    |     </tab>
    |   </tabs>
    | </section>
  }
`

// Every enhancement written in markup expands to core elements, which a
// renderer of the core alone draws in full, and no id stands twice
// (sparrow.views.reactive.expansion, sparrow.views.model.ids.unique_ids).
func TestMarkupExpandsToCore(t *testing.T) {
	v, errs := mainView(t, historyView)
	if v == nil {
		t.Fatal(errs)
	}
	walkElements(reflect.ValueOf(v), false, func(e *viewsiface.Element) {
		if !viewsiface.Core(e.Tag) {
			t.Errorf("a renderer of the core meets an element of variant %d", e.Tag)
		}
		if e.Tag == viewsiface.ElementStack && len(e.Stack.Enhancements) > 0 && !viewsiface.Portable(&e.Stack) {
			t.Errorf("stack %q has enhancements and no portable body", e.Stack.ID)
		}
	})
	all := viewIDs(v)
	for _, id := range all {
		if n := strings.Count(" "+strings.Join(all, " ")+" ", " "+id+" "); n > 1 {
			t.Errorf("the id %q stands %d times", id, n)
		}
	}
	for _, id := range []string{"history", "readings", "count", "list", "facts"} {
		if !slices.Contains(all, id) {
			t.Errorf("the id %q is lost", id)
		}
	}
	if s := enhancedBy(t, v, viewsiface.ElementSection); s.ID != "history" || s.Enhancements[0].Body[0].Section.Title != "History" {
		t.Errorf("the section's id is its stack's, and its title its own: %+v", s)
	}
}

// Tabs expand to a choice of the tab shown and each tab's body only while it
// is chosen, so the others make no calls; the choice is the state the tabs
// show.
func TestTabsExpandToChoice(t *testing.T) {
	v, errs := mainView(t, historyView)
	if v == nil {
		t.Fatal(errs)
	}
	s := enhancedBy(t, v, viewsiface.ElementTabs)
	tabs := s.Enhancements[0].Body[0].Tabs
	if len(s.Body) != 3 || s.Body[0].Tag != viewsiface.ElementInput {
		t.Fatalf("the expansion is a choice and two bodies: %+v", s.Body)
	}
	choice := s.Body[0].Input
	if choice.Control != viewsiface.ControlChoice || len(choice.Choices) != 2 || choice.Choices[1].Value.Text != "facts" || choice.Choices[1].Label != "Facts" {
		t.Errorf("the choice offers each tab by its id: %+v", choice)
	}
	if tabs.State != choice.State || !slices.ContainsFunc(v.State, func(st viewsiface.State) bool { return st.Name == choice.State }) {
		t.Errorf("the tabs and the choice share a declared state: %q, %q", tabs.State, choice.State)
	}
	for _, b := range s.Body[1:] {
		if b.Tag != viewsiface.ElementStack || b.Stack.When == nil {
			t.Errorf("a tab's body is drawn only while chosen: %+v", b)
		}
	}
}

// A collection that selects into state keeps its item template with the
// entry at hand, and expands to a template over the same read with a button
// that chooses each entry by its key.
func TestCollectionSelects(t *testing.T) {
	v, errs := mainView(t, historyView)
	if v == nil {
		t.Fatal(errs)
	}
	s := enhancedBy(t, v, viewsiface.ElementCollection)
	c := s.Enhancements[0].Body[0].Collection
	if c.From == nil || c.From.Read.Name != "readings" || c.Select == nil || c.Select.State != "selected" || len(c.Key) != 1 || len(c.Each) == 0 {
		t.Fatalf("the collection draws the read, chooses into selected by its key and draws each item: %+v", c)
	}
	if len(c.Each[0].Text.Parts) == 0 || c.Each[0].Text.Parts[1].Tag != viewsiface.SourceItem {
		t.Errorf("the item's inserts are parts of the entry at hand: %+v", c.Each[0].Text)
	}
	show := s.Body[0].Show
	if show.From == nil || show.From.Read.Name != "readings" || show.Display == nil || !show.Display.Template || !slices.Equal(show.Display.Key, c.Key) {
		t.Fatalf("the expansion is a template over the read, kept by the key: %+v", show)
	}
	var chooses bool
	walkElements(reflect.ValueOf(show.Display.Each), false, func(e *viewsiface.Element) {
		if a := e.Action; e.Tag == viewsiface.ElementAction && len(a.Write) == 1 && a.Write[0].State == "selected" &&
			a.Write[0].From.Tag == viewsiface.SourceItem && slices.Equal(a.Write[0].From.Item, c.Key) {
			chooses = true
		}
	})
	if !chooses {
		t.Error("each entry of the expansion has a button that chooses it")
	}
}

// A details expands to a toggle and its body, drawn only while it is on.
func TestDetailsExpandToToggle(t *testing.T) {
	v, errs := mainView(t, historyView)
	if v == nil {
		t.Fatal(errs)
	}
	s := enhancedBy(t, v, viewsiface.ElementSection, func(e *viewsiface.Element) bool { return e.Section.Title == "Notes" })
	if !s.Enhancements[0].Body[0].Section.Collapsed {
		t.Error("a details is a collapsed section")
	}
	if len(s.Body) != 2 || s.Body[0].Input.Control != viewsiface.ControlToggle || s.Body[1].Stack.When == nil {
		t.Errorf("a details expands to a toggle and a body shown while it is on: %+v", s.Body)
	}
}

const progressElement = `
  progress(label: String, current: Int, total: Int): element {
    capability = "progress"
    fallback {{
      <metric label={label} value={current} />
      Out of $total.
    }}
  }
`

// An element the facet defines is a stack with its capability and its
// arguments as typed sources, around its fallback, whose own enhancements
// expand in turn (sparrow.views.reactive.custom_elements).
func TestDefinedElement(t *testing.T) {
	v, errs := mainView(t, progressElement+`
  tonight: view(name = "") {
    count: state(Int, initial = 0)
    | <progress id="meteors" label="Meteors" current={count} total={100} />
  }
`)
	if v == nil {
		t.Fatal(errs)
	}
	s := v.Body[0].Stack
	if v.Body[0].Tag != viewsiface.ElementStack || s.ID != "meteors" || s.Capability != "progress" {
		t.Fatalf("the element is a stack with its capability: %+v", v.Body[0])
	}
	var names []string
	for _, a := range s.Arguments {
		names = append(names, a.Name)
	}
	if !slices.Equal(names, []string{"label", "current", "total"}) || s.Arguments[1].Source.State.Name != "count" || s.Arguments[2].Source.Value.Int != 100 {
		t.Errorf("the arguments are the sources given: %+v", s.Arguments)
	}
	if len(s.Body) != 2 || len(s.Body[0].Stack.Enhancements) != 1 {
		t.Fatalf("the fallback is a metric, expanded, and text: %+v", s.Body)
	}
	m := s.Body[0].Stack.Enhancements[0].Body[0].Metric
	if m.Label != "Meteors" || m.From == nil || m.From.State.Name != "count" {
		t.Errorf("the metric draws the arguments: %+v", m)
	}
	if !viewsiface.Portable(&viewsiface.Stack{Body: s.Body}) {
		t.Error("the fallback is portable however deep")
	}
}

// An element's fallback sees its parameters alone, and one that expands
// into itself is reported.
func TestDefinedElementErrors(t *testing.T) {
	for _, c := range []struct{ members, want string }{
		{`
  shout(word: String): element {
    capability = "shout"
    fallback {{ $word and $count }}
  }
  tonight: view(name = "") {
    count: state(Int, initial = 0)
    | <shout word="hey" />
  }
`, "only its parameters are at hand"},
		{`
  echo(word: String): element {
    capability = "echo"
    fallback {{ <echo word={word} /> }}
  }
  tonight: view(name = "") {
    | <echo word="hey" />
  }
`, "expands into itself"},
		{`
  tonight: view(name = "") {
    | <embed web="chart" />
  }
`, "its asset doesn't run"},
		{progressElement + `
  tonight: view(name = "") {
    | <progress label="Meteors" current={1} />
  }
`, "has total"},
	} {
		if v, errs := mainView(t, c.members); v != nil || !strings.Contains(errs, c.want) {
			t.Errorf("want an error with %q, got:\n%s", c.want, errs)
		}
	}
}
