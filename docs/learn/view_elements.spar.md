<tutorial id="view_elements" @display="View elements">
[Open the live field journal](https://aiviarium.github.io/sparrow/examples/elements/).
On **Tonight**, try **Core only**, **Core + sections** and **All elements**.
Find the reading names and counts in each, then open **Atlas**. The same
[facet definition](https://github.com/aiviarium/sparrow/blob/main/heron/examples/elements/index.spar)
gives the renderer every presentation.

A [view](#sparrow.views.model.view) is a semantic document. You write it in Sparrow
markup, as you write docs, and the renderer reads a typed view from the facet.
Build a smaller journal here. A person counts meteors, saves a reading and opens the log.

| Markup | Core element | What it does in the journal |
| --- | --- | --- |
| [prose](#learn.view_elements.text) | text | Names the task and explains what to count |
| [`<input>`](#learn.view_elements.input) | input | Keeps a count while you work |
| [`$count`, `<value>`, `<for>`](#learn.view_elements.show) | show | Displays the count and lists the readings |
| [`<button>`](#learn.view_elements.action) | action | Adds one or resets the count |
| [`<form>`](#learn.view_elements.form) | form | Asks for a name and notes, then saves the reading |
| [`<open>`](#learn.view_elements.link) | link | Opens the log |
| [`<stack>`](#learn.view_elements.stack) | stack | Keeps the counter and its buttons in one row |

Every other element expands into these seven core elements.
Choose one of the [built-in enhancements](#learn.built_in_elements) by task.

- Browse readings with [collection](#learn.built_in_elements.collection), [record](#learn.built_in_elements.record), [metric](#learn.built_in_elements.metric) and [content](#learn.built_in_elements.content).
- Arrange a view with [section](#learn.built_in_elements.section), [card](#learn.built_in_elements.card), [grid](#learn.built_in_elements.grid), [split](#learn.built_in_elements.split), [tabs](#learn.built_in_elements.tabs), [details](#learn.built_in_elements.details) and a [divider](#learn.built_in_elements.divider).
- Explain a state or offer commands with [warning](#learn.built_in_elements.warning), [icon](#learn.built_in_elements.icon) and [menu](#learn.built_in_elements.menu).
- Include a picture or an interactive tool with [media](#learn.built_in_elements.media) and [embed](#learn.built_in_elements.embed).
- Define your own with [an element and its fallback](#learn.built_in_elements.fallback).

Save the journal below as `index.spar`. Run `heron check` and `heron generate sparrow`
in its folder. The generated facet describes the calls and views. A service supplies
the readings when you run the facet.

<example id="journal" @display="A journal using only core elements">
```sparrow
import("std/apis@3", "std/sparrow@3", "std/views@1")

Reading: type {
  id: String
  name: String
  count: Int
  notes: String
}

journal: service {
  @effect(read)
  list_readings(): call(List(Reading))
  add_reading(name: String, count: Int, notes?: String): call(Reading)
}

example_journal: sparrow.facet("example.journal", case = camel) {
  service(journal) {
    list_readings = method<idempotent>()
    add_reading = method()
  }

  @display("Field journal")
  tonight: view(name = "") {
    count: state(Int, initial = 0)
    readings: read(journal.list_readings())
    total: derived(readings.size)

    | Count meteors for ten minutes, then save what you saw.
    |
    | <stack axis="horizontal">
    |   <input bind={count} label="Meteors" control="number" />
    |   <button set={count} value={count + 1}>Add one</button>
    |   <button set={count} value={0} enabled={count > 0} confirm="Reset the count?">Reset</button>
    | </stack>
    |
    | Count to save $count
    |
    | <form method="journal.add_reading" submit="Save reading">
    |   <input field="name" label="Object observed" />
    |   <bind field="count" value={count} />
    |   <input field="notes" label="Notes" control="multiline" />
    |   <success as="created">
    |     <set target={count} value={0} />
    |     <refresh source={readings} />
    |   </success>
    | </form>
    |
    | Readings saved $total
    |
    | <open view="log">Browse readings</open>
  }

  @display("Readings")
  log: view() {
    readings: read(journal.list_readings())

    | <if test={readings.size == 0}>
    |   No readings yet.
    | <else>
    |   <for each={readings} as="entry" key="id">
    |     **$entry.name** · $entry.count
    |   </for>
    | </else>
    | </if>
    |
    | <open view="">Count meteors</open>
  }
}
```
</example>

<step id="declare" @display="Declare what the view holds">
A view names its values before its content. `state` keeps a working value in the
view, `read` names an idempotent call and `derived` computes a value from others.
Each declaration takes its name from the line it stands on, and the view takes its
name from its own. `name = ""` makes **Tonight** the main view. A view with
`input = ReadingId` receives a key when it opens, as **Reading** does in the live journal.

A read runs only while something on the page uses it. Every element that names
`readings` shares one call. Its dependents update when it changes. The
[reactive rules](#sparrow.views.reactive) say what a renderer evaluates and when.

The same view can be written in long form, with the declarations as tags.

```spar
tonight: view(name = "") {{
  <state id="count" type={Int} initial={0} />
  Count meteors for ten minutes, then save what you saw.
}}
```
</step>

<step id="text" @display="Prose · Explain the task">
Lines of prose become text. The renderer can format **bold** and lists or show
the Markdown as plain text. Use `@display` for the view's title and
[sections](#learn.built_in_elements.section) with an `id` for headings.
</step>

<step id="input" @display="input · Keep a working value">
Enter **12** in **Meteors**. `bind={count}` writes the integer 12 to the view's
[state](#sparrow.views.state). Only a call that uses the count sends it to the service.
Use a visible label so the entry keeps its name when someone types.

An input and a form field share the same [controls](#sparrow.views.rendering.calls.form_controls).
Use the default for the type or choose a control for the task.

| Value | Control names |
| --- | --- |
| Text, notes or source | `text`, `multiline`, `markdown`, `code` |
| Hidden characters | `secret` |
| One of several choices or an on/off switch | `choice`, `toggle` |
| Quantity | `number`, `slider` |
| Calendar or clock value | `date`, `time`, `date_time` |
| Bytes | `file`, `hex` |

For a bounded count, replace the input with this one. A slider needs both limits.
Keep the number entry if the count can exceed 100.

```spar
<input bind={count} label="Meteors" control="slider" min={0} max={100} step={1} />
```
</step>

<step id="show" @display="Show a value">
**Count to save** now reads **12**. An insert such as `$count` or `$entry.name` puts
a value into the sentence as data, never as markup. `<value of={reading} />` shows a
whole value with its fields. An expression in `${ }` computes in place, as in
`${if total == 1 { "reading" } else { "readings" }}`.

On **Readings**, `<for>` repeats its body once for each reading. Its `key` keeps each
entry in place as readings arrive. `<if>` shows its body while its test holds and
`<else>` otherwise. Expressions use field selection, literals, `size`, comparison,
arithmetic, `and`, `or`, `not`, `if` and `null`.
</step>

<step id="action" @display="button · Change the count">
Choose **Add one**, then **Reset**. A button with `set` and `value` only writes
state. `enabled={count > 0}` disables **Reset** at zero, and `confirm` asks a specific
question first. A button with `call` makes a call the view already has the arguments for.
</step>

<step id="form" @display="form · Save a reading">
Enter **12** again, enter **Perseids** for **Object observed**, and choose **Save reading**.
The form sends `add_reading` the name and count, plus any notes you entered.
`<bind>` supplies the count from state. You enter it only once.

`<success as="created">` names the saved reading for its body. Its `<set>` resets
the count and its `<refresh>` reloads `readings`. The new entry appears in the log.
A form without a refresh reloads by the ordinary rule. `<failure>` runs its writes only
when the call fails, and the form keeps what you entered.

Omit the inputs to include every field from the method's schema. A renderer can
[present the form](#sparrow.views.rendering.presenting) inline, in a dialog, in a sheet or on a page.
</step>

<step id="link" @display="open · Open the log">
**Readings saved** now reads **1**. Choose **Browse readings**. `<open>` opens `log` on the same facet, where its read
retrieves the saved entry. Its text names the destination. To open one record, pass
its key as the target [view's input](#sparrow.views.model.view_inputs) with
`input={entry.id}`.
</step>

<step id="stack" @display="stack · Keep related controls together">
The counter comes before its buttons. A horizontal stack lets them move to the next
line in a narrow pane. Without an axis, the stack runs from top to bottom.

A richer element in markup becomes a stack whose core body is its portable expansion.
Try [giving the log a richer presentation](#learn.built_in_elements.collection) while
keeping the core view available.
</step>
</tutorial>
