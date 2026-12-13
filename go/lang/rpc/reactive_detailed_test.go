package rpc_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/viewsiface"
)

// detailedWith is the facet of things with std/views, with the statements
// where STMTS stands, a view thing that takes a Thing beside them.
func detailedWith(stmts string) string {
	return "import(\"std/views@1\")\n" + thingsWith(`view("thing", {input = Thing, body = [{text = "A thing"}]})
  `+stmts)
}

// legacyView is a view written as the map of a view(…) of std/sparrow, with
// the detailed options of its form, collection and show.
const legacyView = `view("legacy", {
    state = [{name = "picked", type = String}, {name = "chosen", type = String, many = true}],
    actions = [
      {form = {
        id = "rename", call = {method = rename, set = [{to = [id], from = {state = {name = "picked"}}}]},
        label = "Rename", emphasis = primary, present = dialog, submit = "Save",
        load = {method = get, set = [{to = [id], from = {state = {name = "picked"}}}]},
        initial = [{to = [name], from = {item = [name]}}],
        steps = [{title = "Name", fields = [{path = [name], placeholder = "A name", control = multiline}]}],
        write = [{state = "picked", from = {item = [id]}}],
        then = {view = "thing", input = {type = Thing, set = [{to = [id], from = {item = [id]}}]}},
      }},
    ],
    body = [
      {collection = {
        id = "things", call = {method = list}, key = [id], layout = table, columns = [[name], [size]],
        item = {title = [name], subtitle = [parent, name]},
        sort = [{path = [name], label = "Name"}, {path = [size], label = "Size", descending = true}],
        select = {state = "chosen", many = true},
        open = {view = "thing", input = {type = Thing, set = [{to = [id], from = {item = [id]}}]}},
        actions = [
          {action = {
            id = "rename-it", call = {method = rename, set = [{to = [id], from = {item = [id]}}, {to = [name], from = "renamed"}]},
            label = "Rename", menu = true, confirm = "Rename it?",
            enabled = {all = [{holds = {item = [size]}}, {not = {compare = {source = {item = [size]}, op = greater, value = 9}}}]},
            write = [{state = "picked", from = {item = [id]}}],
          }},
        ],
        empty = "Nothing yet",
      }},
      {show = {
        id = "head", call = {method = get, set = [{to = [id], from = {state = {name = "picked"}}}]},
        display = {fields = [[name], [size]]},
        when = {any = [{holds = {state = {name = "picked"}}}, {not = {compare = {source = {state = {name = "picked"}}, value = "x"}}}]},
      }},
    ],
  })`

// detailedView is legacyView in the markup of a named view.
const detailedView = `detailed: view(name = "detailed") {{
    <state id="picked" type="String?" />
    <state id="chosen" type="List(String)" />
    <actions>
      <form id="rename" method="rename" label="Rename" emphasis="primary" present="dialog" submit="Save" load={get(id = picked)}>
        <bind field="id" value={picked} />
        <initial field="name" value={loaded.name} />
        <step title="Name">
          <input field="name" placeholder="A name" control="multiline" />
        </step>
        <success>
          <set target={picked} value={result.id} />
          <open view="thing"><bind field="id" value={result.id} /></open>
        </success>
      </form>
    </actions>
    <collection id="things" call={list()} key="id" layout="table" columns={["name", "size"]} select={chosen} many empty="Nothing yet">
      <entry title="name" subtitle="parent.name" />
      <sort field="name" label="Name" />
      <sort field="size" label="Size" descending />
      <open view="thing"><bind field="id" value={item.id} /></open>
      <actions>
        <button id="rename-it" call={rename(id = item.id, name = "renamed")} label="Rename" menu confirm="Rename it?" enabled={holds(item.size) and not (item.size > 9)}>
          <success><set target={picked} value={result.id} /></success>
        </button>
      </actions>
    </collection>
    <value id="head" call={get(id = picked)} when={picked != null or "x" != picked}>
      <display fields={["name", "size"]} />
    </value>
  }}`

// A detailed element means what the map of a view(…) of std/sparrow that
// gives the same options means (sparrow.views.reactive.detailed_elements).
func TestDetailedElements(t *testing.T) {
	m := buildOK(t, detailedWith(legacyView+"\n  "+detailedView))
	legacy, detailed := authored(t, m, "legacy"), authored(t, m, "detailed")
	same(t, "state", detailed.State, legacy.State)
	same(t, "actions", detailed.Actions, legacy.Actions)
	same(t, "body", detailed.Body, legacy.Body)
}

// An <open> in a card is the view the card leads to, and an inline one is a
// view the card holds.
func TestDetailedCardLink(t *testing.T) {
	m := buildOK(t, detailedWith(`detailed: view(name = "detailed") {{
    <value id="head" call={get(id = "x")}>
      <display>
        <each>
          <card id="leads" title="Leads">
            <open view="thing" label="Open"><bind field="id" value={item.id} /></open>
          </card>
          <card id="holds" title="Holds">
            <open view="thing" id="o" present="inline"><bind field="id" value={item.id} /></open>
          </card>
        </each>
      </display>
    </value>
  }}`))
	v := authored(t, m, "detailed")
	if len(v.Body) != 1 || v.Body[0].Show.Display == nil || len(v.Body[0].Show.Display.Each) != 2 {
		t.Fatalf("body: %s", dump(reflect.ValueOf(v.Body)))
	}
	leads, holds := v.Body[0].Show.Display.Each[0].Card, v.Body[0].Show.Display.Each[1].Card
	if leads.Open == nil || leads.Open.Label != "Open" || len(leads.Body) != 0 {
		t.Errorf("leads: %s", dump(reflect.ValueOf(leads)))
	}
	if holds.Open != nil || len(holds.Body) != 1 || holds.Body[0].Tag != viewsiface.ElementLink || holds.Body[0].Link.ID != "o" {
		t.Errorf("holds: %s", dump(reflect.ValueOf(holds)))
	}
}

// A command's failure and the reads it refreshes, which no map writes, are
// set on the command where it stands.
func TestDetailedFailureAndRefresh(t *testing.T) {
	m := buildOK(t, detailedWith(`detailed: view(name = "detailed") {{
    <state id="picked" type="String?" />
    <read id="all" call={get(id = picked)} />
    <collection id="things" call={list()} key="id">
      <actions>
        <button id="rename-it" call={rename(id = item.id, name = "renamed")} label="Rename">
          <success><refresh source={all} /></success>
          <failure><set target={picked} /></failure>
        </button>
      </actions>
    </collection>
  }}`))
	v := authored(t, m, "detailed")
	if len(v.Body) != 1 || v.Body[0].Tag != viewsiface.ElementCollection || len(v.Body[0].Collection.Actions) != 1 {
		t.Fatalf("body: %s", dump(reflect.ValueOf(v.Body)))
	}
	a := v.Body[0].Collection.Actions[0].Action
	same(t, "refresh", a.Refresh, []string{"all"})
	same(t, "failure", a.Failure, []viewsiface.Write{{State: "picked"}})
}

// A labelled button or open whose call or input computes a value, from an
// operation, a read or a derived value, is a core element; holds(x) is
// x != null wherever it is written, in a detailed element or a core one
// (sparrow.views.reactive.typed_bindings).
func TestDetailedDispatch(t *testing.T) {
	m := buildOK(t, detailedWith(`detailed: view(name = "detailed") {{
    <state id="picked" type="String?" />
    <read id="one" call={get(id = picked)} />
    <derived id="other" value={picked} />
    <stack>
      <button label="Rename" call={rename(id = one.id, name = one.name + "!")} />
      <button label="Again" call={rename(id = other, name = "x")} />
      <open view="thing" label="Open" input={one} />
      <text text="Picked." when={holds(picked)} />
      <if test={picked != null}>Picked.</if>
      <value id="head" call={get(id = picked)} when={holds(picked)}>
        <display fields={["name"]} />
      </value>
    </stack>
  }}`))
	v := authored(t, m, "detailed")
	if len(v.Body) != 1 || v.Body[0].Tag != viewsiface.ElementStack || len(v.Body[0].Stack.Body) != 6 {
		t.Fatalf("body: %s", dump(reflect.ValueOf(v.Body)))
	}
	b := v.Body[0].Stack.Body
	for i, want := range []viewsiface.Source{{Tag: viewsiface.SourceRead}, {Tag: viewsiface.SourceState}} {
		a := b[i].Action
		if b[i].Tag != viewsiface.ElementAction || a.Call == nil || len(a.Call.Set) != 2 || a.Call.Set[0].From.Tag != want.Tag {
			t.Errorf("button %d: %s", i, dump(reflect.ValueOf(b[i])))
		}
	}
	if b[0].Action.Label != "Rename" || b[0].Action.Call.Set[1].From.Tag != viewsiface.SourceCompute {
		t.Errorf("computed button: %s", dump(reflect.ValueOf(b[0])))
	}
	if b[2].Tag != viewsiface.ElementLink || b[2].Link.Label != "Open" || b[2].Link.Input == nil || b[2].Link.Input.Set[0].From.Tag != viewsiface.SourceRead {
		t.Errorf("open: %s", dump(reflect.ValueOf(b[2])))
	}
	held := &viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: state("picked")}
	same(t, "holds", b[3].Text.When, held)
	same(t, "!= null", b[4].Text.When, held)
	same(t, "detailed holds", b[5].Show.When, held)
}

// What a detailed element names that isn't at hand, or that the map of a
// view can't write, is reported where it is written.
func TestDetailedDiagnostics(t *testing.T) {
	view := func(body string) string {
		return `detailed: view(name = "detailed") {{
    <state id="picked" type="String?" />
    <read id="all" call={get(id = picked)} />
    ` + body + `
  }}`
	}
	for _, c := range [][2]string{
		{`<collection call={list()} key="id"><actions><button call={rename(id = result.id, name = "x")} label="X" /></actions></collection>`,
			"result isn't at hand here"},
		{`<collection call={list()} key="id"><actions><button call={rename(id = all, name = "x")} label="X" /></actions></collection>`,
			"all is a read or a derived value"},
		{`<collection call={list()} key="id"><each>A $item.name</each></collection>`,
			"Markdown without inserts"},
		{`<collection call={list()} key="id" when={item.size + 1}><entry title="name" /></collection>`,
			"a test of a detailed element is"},
		{`<collection call={list()} key="id" many><entry title="name" /></collection>`,
			"many goes with select"},
		{`<collection call={list()} key="id"><entry title="nope" /></collection>`,
			"Thing has no member nope"},
		{`<collection call={list()} key="id"><actions><action label="X" /></actions></collection>`,
			"<action> is written <button>"},
	} {
		_, res := build(t, map[string]string{"index.spar": detailedWith(view(c[0]))})
		if got := diags(res); !strings.Contains(got, c[1]) {
			t.Errorf("%s:\ngot  %q\nwant %q", c[0], got, c[1])
		}
	}
}
