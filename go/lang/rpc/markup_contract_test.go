package rpc_test

import (
	"reflect"
	"testing"

	"github.com/aiviarium/sparrow/go/viewsiface"
)

// The same coverage check as for value-authored views, with the operations
// and templates of sparrow.views.reactive written in their native forms.
func observeMarkup(t *testing.T, got map[string]bool) {
	t.Helper()
	m, res := build(t, map[string]string{"index.spar": `
import("std/apis@3", "std/sparrow@3", "std/views@1")
journal: service {
  @effect(read)
  list_readings(): call(List(Reading))
  @effect(read)
  get_reading(id: ReadingId): call(Reading)
  add_reading(name: String, count: Int): call(Reading)
  delete_reading(id: ReadingId): call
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
    add_reading = method()
    delete_reading = method()
  }

  progress(label: String, current: Int, total: Int): element {
    capability = "progress"
    fallback {{ **$label** $current of $total }}
  }

  @display("Field journal")
  tonight: view(name = "") {
    count: state(Int, initial = 0)
    selected: state(ReadingId?)
    failed: state(Bool, initial = false)
    readings: read(journal.list_readings())
    reading: read(journal.get_reading(id = selected))
    total: derived(readings.size)

    | **Readings:** $total
    | <progress label="Meteors" current={count} total={100} />
    |
    | <stack axis="horizontal">
    |   <input bind={count} label="Meteors" />
    |   <button set={count} value={count + 1}>Increment</button>
    | </stack>
    |
    | <form method="journal.add_reading" submit="Save">
    |   <input field="name" />
    |   <bind field="count" value={count} />
    |   <success as="created">
    |     <set target={selected} value={created.id} />
    |     <refresh source={readings} />
    |   </success>
    |   <failure><set target={failed} value={true} /></failure>
    | </form>
    |
    | <collection of={readings} key="id" select={selected} searchable />
    |
    | <for each={readings} as="entry" key="id">
    |   <open view="detail" input={entry.id}>$entry.name</open>
    | </for>
    |
    | <if test={selected != null}>
    |   <record of={reading} />
    |   <metric label="Count" value={reading.count} />
    |   <content of={reading.notes} />
    |   <button call={journal.delete_reading(id = selected)}>
    |     Delete
    |     <success><refresh source={readings} /></success>
    |     <failure><set target={failed} value={true} /></failure>
    |   </button>
    |   <else>Select a reading.</else>
    | </if>
  }

  detail: view(input = ReadingId) {{
    <value of={input} />
  }}
}
`})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	authored := viewsiface.Authored(m.Facets[0].Def.Annotations)
	if len(authored) != 2 || authored["detail"] == nil {
		t.Fatalf("missing view, %d views", len(authored))
	}
	v, err := viewsiface.Decode(authored[""])
	if err != nil {
		t.Fatal(err)
	}
	if v.Title != "Field journal" || len(v.Reads) != 2 || v.Reads[1].Call.Set[0].From.State.Name != "selected" {
		t.Fatal("the named input dependency did not survive projection")
	}
	seen(reflect.ValueOf(v), got)
}
