package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/types"
)

// journalSrc is a facet with a service of readings, to write views in.
const journalSrc = `import("std/apis@3", "std/sparrow@3", "std/views@1")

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
  notes: String
}

example_journal: sparrow.facet("example.journal") {
  service(journal) {
    list_readings = method<idempotent>()
    get_reading = method<idempotent>()
    add_reading = method()
    delete_reading = method()
  }
`

// viewErrors resolves and type-checks the journal with views in its facet,
// the language's checks alone, and returns their errors.
func viewErrors(t *testing.T, views string) []string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "index.spar")
	if err := os.WriteFile(p, []byte(journalSrc+views+"}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	id, _ := resolve.Canonical(p)
	tr := resolve.New(resolve.NewLoader()).Resolve(id)
	_, ds := types.Check(tr)
	var out []string
	for _, d := range append(append(append(diag.List{}, tr.Diags...), tr.PackageDiags()...), ds...) {
		if d.Severity == diag.Error {
			out = append(out, d.Code+": "+d.Message)
		}
	}
	return out
}

// A view declared in structure and markup checks: its state, reads and
// derived values are nodes the expressions, inserts and attributes below
// them name, a path past one is its value's, an optional or list type is
// a state's argument, and std/views' names include std/reactive's.
func TestDeclaredViews(t *testing.T) {
	got := viewErrors(t, `
  progress(label: String, current: Int, total: Int): element {
    capability = "progress"
    fallback {{ **$label**: $current of $total }}
  }

  @display("Tonight")
  tonight: view(name = "") {
    count: state(Int, initial = 0)
    selected: state(ReadingId?)
    picked: state(List(ReadingId))
    readings: read(journal.list_readings())
    reading: read(journal.get_reading(id = selected))
    total: derived(readings.size)
    some: derived(total > 0 and selected != null)

    | $total readings tonight, $count counted; **$reading.name** picked.
    |
    | <stack axis="horizontal"><input bind={count} label="Count" /><button set={count} value={count + 1}>Increment</button></stack>
    |
    | <for each={readings} as="entry" key="id"><open view="detail" input={entry.id}>**$entry.name** · $entry.count</open></for>
    |
    | <if test={selected != null}><value of={reading} /><metric label="Count" value={reading.count} /><else>Nothing picked.</else></if>
    |
    | <collection of={readings} key="id" select={selected} searchable><item as="entry">**$entry.name**</item></collection>
    |
    | <form method="journal.add_reading" submit="Save"><input field="name" label="Name" /><bind field="count" value={count} /><input field="notes" control="multiline" /><success as="created"><set target={selected} value={created.id} /><refresh source={readings} /></success></form>
    |
    | <button call={journal.delete_reading(id = reading.id)} confirm="Delete?" enabled={count > 0}>Delete</button>
    |
    | <tabs><tab title="Notes"><content of={reading.notes} /></tab><tab title="Record"><record of={reading} /></tab></tabs>
    |
    | <progress label="Counted" current={count} total={10} />
  }

  detail: view(input = ReadingId) {
    reading: read(journal.get_reading(id = input))
    | <record of={reading} /> $input
  }

  atlas: view(name = "atlas") {{
    <state id="sky" type={String} initial={"clear"} />
    <state id="spotted" type={ReadingId?} />

    <section id="sky_section" @display="Sky">
    <input bind={sky} label="Sky" />
    $sky
    </section>
  }}
`)
	if len(got) != 0 {
		t.Fatalf("diagnostics:\n%s", strings.Join(got, "\n"))
	}
}

// A name a `<binds>` attribute binds is visible inside its element alone,
// and what a button sets is a state.
func TestBoundNamesAreScoped(t *testing.T) {
	got := viewErrors(t, `
  plain: view {
    readings: read(journal.list_readings())
    total: derived(readings.size)
    | <for each={readings} as="sighting">$sighting.name</for> $sighting.name <button set={total} value={1}>Reset</button>
  }
`)
	for _, want := range []string{"unknown name sighting", "expected state, got total"} {
		found := false
		for _, g := range got {
			found = found || strings.Contains(g, want)
		}
		if !found {
			t.Errorf("no %q in\n%s", want, strings.Join(got, "\n"))
		}
	}
	if len(got) != 2 {
		t.Errorf("got %d diagnostics, want 2:\n%s", len(got), strings.Join(got, "\n"))
	}
}
