<tutorial id="view_elements" @display="View elements">
[Open the live field journal](https://aiviarium.github.io/sparrow/examples/elements/).
On **Tonight**, try **Core only**, **Core + sections** and **All elements**.
Find the reading names and counts in each, then open **Atlas**. The same
[facet definition](https://github.com/aiviarium/sparrow/blob/main/heron/examples/elements/index.spar)
gives the renderer both presentations.

A [view](#sparrow.views.model.view) tells a renderer what to show and which calls to make.
Build a smaller journal here with all seven core elements. A person counts meteors,
checks the number, saves a reading and opens the log.

| Core element | What it does in the journal |
| --- | --- |
| [text](#learn.view_elements.text) | Names the task and explains what to count |
| [input](#learn.view_elements.input) | Keeps a count while you work |
| [show](#learn.view_elements.show) | Displays the count or reads the log |
| [action](#learn.view_elements.action) | Resets the count in one step |
| [form](#learn.view_elements.form) | Asks for a name and notes, then saves the reading |
| [link](#learn.view_elements.link) | Opens the log |
| [stack](#learn.view_elements.stack) | Groups the controls and offers a richer view when available |

Choose one of the 15 [built-in enhancements](#learn.built_in_elements) by task.

- Browse readings with [collection](#learn.built_in_elements.collection), [record](#learn.built_in_elements.record), [metric](#learn.built_in_elements.metric) and [content](#learn.built_in_elements.content).
- Arrange a view with [section](#learn.built_in_elements.section), [card](#learn.built_in_elements.card), [grid](#learn.built_in_elements.grid), [split](#learn.built_in_elements.split), [tabs](#learn.built_in_elements.tabs) and [divider](#learn.built_in_elements.divider).
- Explain a state or offer commands with [notice](#learn.built_in_elements.notice), [icon](#learn.built_in_elements.icon) and [menu](#learn.built_in_elements.menu).
- Include a picture or an interactive tool with [media](#learn.built_in_elements.media) and [embed](#learn.built_in_elements.embed).

Save the core journal below as `index.spar`. Run `heron check` and `heron generate sparrow`
in its folder. The generated facet describes the calls and views. A service supplies
the readings when you run the facet.

<example id="journal" @display="A journal using only core elements">
```sparrow
import("std/apis@3", "std/sparrow@3")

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

  view("", {
    title = "Field journal",
    state = [{name = "count", type = Int, initial = 0}],
    body = [
      {text = {role = heading, text = "Count meteors for ten minutes"}},
      {stack = {axis = horizontal, wrap = true, body = [
        {input = {label = "Meteors", state = "count", control = number}},
        {action = {label = "Reset", write = [{state = "count", from = 0}]}},
      ]}},
      {text = {text = "Count to save", role = caption}},
      {show = {from = {state = {name = "count"}}}},
      {form = {
        label = "Save reading", present = inline,
        call = {method = add_reading, set = [
          {to = [count], from = {state = {name = "count"}}},
        ]},
        fields = [
          {path = [name], label = "Object observed"},
          {path = [notes], control = multiline, help = "Describe the sky."},
        ],
      }},
      {link = {view = "log", label = "Browse readings"}},
    ],
  })

  view("log", {
    title = "Readings",
    body = [
      {show = {call = {method = list_readings}}},
      {link = {view = "", label = "Count meteors"}},
    ],
  })
}
```
</example>

<step id="text" @display="text · Explain the task">
Start the main view with the time limit. A heading gives the instruction a place
above the controls. Put short hints beside the values they describe. The available
roles are `heading`, `subheading`, `body`, `caption` and `quote`. The words should
still make sense when a renderer reads the CommonMark as plain text.
</step>

<step id="input" @display="input · Keep a working value">
Enter **12** in **Meteors**. The input writes the integer 12 to the view’s
[state](#sparrow.views.state). Only a call that uses the count sends it to the service. Use a
visible label so the entry keeps its name when someone types.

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

```sparrow
{input = {
  label = "Meteors", state = "count", control = slider,
  min = 0, max = 100, step = 1,
}}
```
</step>

<step id="show" @display="show · Read a value">
**Count to save** now reads **12**. The first `show` gets its value from state.
The second calls `list_readings` when you open the log. To show just two fields of
each reading, choose the paths in the order you want them read.

```sparrow
{show = {
  call = {method = list_readings},
  display = {fields = [[name], [count]]},
}}
```

Inside `display.each`, each reading becomes the [item at hand](#sparrow.views.model.item_at_hand).
There, `{show = {from = {item = [notes]}}}` shows that reading’s notes.
</step>

<step id="action" @display="action · Reset the counter">
Choose **Reset**. Both the input and the preview return to zero. This action only
writes state. An action can also make a call when the view already has its arguments.
For a call with consequences, use `confirm` to ask a specific question. A `write` on
a calling action runs after the call succeeds.
</step>

<step id="form" @display="form · Save a reading">
Enter **12** again, enter **Perseids** for **Object observed**, and choose **Save reading**.
The form sends `add_reading` the name and count, plus any notes you entered.
The `set` assignment supplies the count. You enter it only once.
The result is a reading with its assigned ID.

Omit `fields` to ask for the remaining fields from the method’s schema. Use
`choices` for fixed values or `options` for keys from a collection. A longer form
can divide entries into `steps`. A renderer can [present the form](#sparrow.views.rendering.presenting)
inline, in a dialog, in a sheet or on a page.
</step>

<step id="link" @display="link · Open the log">
Choose **Browse readings**. The link opens `log` on the same facet, where the list
call retrieves the saved entry. Give a link a label that names its destination.
To open one record, pass its key as the target [view’s input](#sparrow.views.model.view_inputs).
A link can also name another facet or an external URL.
</step>

<step id="stack" @display="stack · Keep related controls together">
The counter comes before **Reset**. A horizontal stack with `wrap = true` lets the
button move to the next line in a narrow pane. A vertical stack presents its body
from top to bottom.

A stack can also offer more than one way to do the same task. Try
[upgrading the log](#learn.built_in_elements.fallback) to a searchable table while
keeping the core view available.
</step>
</tutorial>
