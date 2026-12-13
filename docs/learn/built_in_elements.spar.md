<guide id="built_in_elements" @display="Built-in view enhancements">
[Open the live journal](https://aiviarium.github.io/sparrow/examples/elements/)
and choose **All elements**. Follow a reading from **Tonight** through **Atlas** to
**Reading**. Each example below pairs a built-in element with a way to keep the task
available using the [seven core elements](#learn.view_elements).

| Task | Elements |
| --- | --- |
| [Choose a presentation](#learn.built_in_elements.fallback) | [stack](#learn.view_elements.stack) with `enhancements` |
| Browse data | [collection](#learn.built_in_elements.collection), [record](#learn.built_in_elements.record), [metric](#learn.built_in_elements.metric), [content](#learn.built_in_elements.content) |
| Group related items | [section](#learn.built_in_elements.section), [card](#learn.built_in_elements.card), [grid](#learn.built_in_elements.grid) |
| Divide a view | [split](#learn.built_in_elements.split), [tabs](#learn.built_in_elements.tabs), [divider](#learn.built_in_elements.divider) |
| Guide the reader | [notice](#learn.built_in_elements.notice), [icon](#learn.built_in_elements.icon), [menu](#learn.built_in_elements.menu) |
| Include media or code | [media](#learn.built_in_elements.media), [embed](#learn.built_in_elements.embed) |

**How selection works.** Use exact [element names](#sparrow.views.model.enhancements)
in `requires`. The renderer takes the first nonempty version whose requirements
and elements it supports, including nested elements. If none qualifies, it draws
the ordinary body. Earlier readers can draw that body too.

- Keep the fallback nonempty and core throughout, including elements in `display.each`. Give nested stacks their own core bodies. The renderer picks a version for each.
- Keep the same data and calls available. Use distinct element IDs across all versions. Only the selected version can make calls, write state or run an embedded asset.
- Alternatives are optional on a plain stack. A renderer can skip an unknown standalone element, so give essential work an explicit fallback.

The first example upgrades the core log. The other snippets fit in element lists in the
[journal source](https://github.com/aiviarium/sparrow/blob/main/heron/examples/elements/index.spar).
For an example that uses a reading directly, put the snippet inside the
`display.each` of a `show` on `list_readings`. There, `[count]` reaches the current
reading’s count.

<example id="fallback" @display="Give the log three presentations">
Replace the first `show` in the [core journal’s log](#learn.view_elements.journal)
with this stack. Put a complete core version in `body`. List the other
versions in order of preference in `enhancements`.

```spar
{stack = {
  body = [
    {text = {role = heading, text = "Observations"}},
    {show = {call = {method = list_readings}}},
  ],
  enhancements = [
    {requires = ["section", "collection"], body = [
      {section = {title = "Observations", body = [
        {collection = {
          call = {method = list_readings},
          item = {title = [name]}, search = true,
          layout = table, columns = [[name], [count], [notes], [id]],
        }},
      ]}},
    ]},
    {requires = ["section"], body = [
      {section = {title = "Observations", body = [
        {show = {call = {method = list_readings}}},
      ]}},
    ]},
  ],
}}
```

| Supported beyond core | What appears |
| --- | --- |
| Both `section` and `collection` | A searchable collection under Observations |
| `section` alone | A section containing the list |
| `collection` alone or neither | A heading followed by the list |

Each version calls `list_readings` once when opened. Only the chosen version runs.
</example>

<example id="collection" @display="collection · Find a reading">
On **Atlas**, type part of a name. With `search`, the renderer filters titles
locally. A `query` path sends the search to the service. In core, use a `show`
with `display.fields` and add a `link` in `display.each` to open each reading.

```spar
{collection = {
  call = {method = list_readings},
  item = {title = [name], summary = [notes]},
  search = true, empty = "No readings yet.",
}}
```

Supported [layouts](#sparrow.views.rendering.collections) are `list`, `table`,
`grid`, `tree`, `timeline`, `board` and `log`. A renderer can use a list when
it lacks the requested layout.
</example>

<example id="record" @display="record · Read one observation">
Use the object’s name as the heading and group its fields by purpose. In core,
`show` can display the same reading’s fields in order.

```spar
{record = {
  item = {title = [name]},
  groups = [{title = "Observation", fields = [[count], [notes]]}],
}}
```
</example>

<example id="metric" @display="metric · Highlight one count">
Give the number a label. In core, put `{text = {text = "Count"}}` before
`{show = {from = {item = [count]}}}`.

```spar
{metric = {path = [count], label = "Count"}}
```
</example>

<example id="content" @display="content · Read the notes">
The full journal declares Markdown notes. Draw the field according to its media
type. In core, use `show` with the same path to read the words.

```spar
{content = {path = [notes], media_type = "text/markdown"}}
```
</example>

<example id="section" @display="section · Group a heading and its entries">
Keep a list and its commands under one heading. In core, start a stack with
`text` of role `heading`.

```spar
{section = {title = "Tonight", body = [
  {show = {call = {method = list_readings}}},
]}}
```
</example>

<example id="card" @display="card · Keep one reading together">
Place the name and count on a shared surface. A card can also carry commands or
open a view. In core, use a stack and an explicit link for the destination.

```spar
{card = {title = "Observation", body = [
  {show = {from = {item = [name]}}},
  {show = {from = {item = [count]}}},
]}}
```
</example>

<example id="grid" @display="grid · Compare values side by side">
Lay out one tile per child. Here the label and number share a row where they fit.
A horizontal stack with wrapping keeps the same reading order in core.

```spar
{grid = {columns = 2, tile = narrow, body = [
  {show = {from = {item = [name]}}},
  {show = {from = {item = [count]}}},
]}}
```
</example>

<example id="split" @display="split · Keep two tasks in view">
A split contains panes. Each pane has a body, and its title can identify the task
when the panes move onto separate lines. In core, stack them in the same order.

```spar
{split = {panes = [
  {title = "Log", body = [{show = {call = {method = list_readings}}}]},
  {title = "New", body = [{form = {
    call = {method = add_reading}, present = inline,
  }}]},
]}}
```
</example>

<example id="tabs" @display="tabs · Switch between details">
Each tab is a section. Give it a stable ID to keep the selection in a string state
when you set `tabs.state`. In core, stack both bodies under text headings.

```spar
{tabs = {tabs = [
  {id = "count", title = "Count", body = [
    {show = {from = {item = [count]}}},
  ]},
  {id = "notes", title = "Notes", body = [
    {show = {from = {item = [notes]}}},
  ]},
]}}
```
</example>

<example id="divider" @display="divider · Mark a change of topic">
A label names what follows the line. In core, use the same words as a subheading.

```spar
{divider = {label = "Details"}}
```
</example>

<example id="notice" @display="notice · Explain a condition">
In **Atlas**, change **Sky** to **Cloudy**. The words explain why the count may
be low even when a renderer ignores tone. In core, use `text` with the same `when`
condition on the view’s `sky` state.

```spar
{notice = {
  tone = caution, title = "Cloud cover",
  text = "Counts taken tonight may run low.",
  when = {compare = {source = {state = {name = "sky"}}, value = "cloudy"}},
}}
```
</example>

<example id="icon" @display="icon · Name a status">
Give the symbol a label someone can hear. Keep important status visible in words
as well. The core equivalent is `{text = {text = "Observed"}}`.

```spar
{icon = {name = "star", label = "Observed", tone = info}}
```
</example>

<example id="menu" @display="menu · Offer related commands">
In **Reading**, open **More**. The reading’s input is its ID, so **Check count**
can call `get_reading` directly. In core, place the action and link in a stack.

```spar
{menu = {label = "More", items = [
  {action = {
    label = "Check count",
    call = {method = get_reading, set = [{to = [id], from = {input = []}}]},
    result = {fields = [[count]]},
  }},
  {link = {view = "", label = "Tonight"}},
]}}
```
</example>

<example id="media" @display="media · Describe a picture">
Use an HTTPS or data URL for an image, sound or video. Replace this example address
with your image. In core, include the description as text and link to the image.

```spar
{media = {
  url = "https://example.com/sky.png", size = medium,
  alt = "A single bright star above the northern ridge",
}}
```
</example>

<example id="embed" @display="embed · Offer an interactive sky chart">
Name a [web asset](#sparrow.views.code.web_asset) in the facet’s manifest.
Supporting `embed` and [approving the code](#sparrow.views.code.approval) are
separate decisions. A renderer without `embed` can use the enclosing stack’s core
body. One that selects `embed` but can’t run the asset, or whose user declines
it, displays the embed’s own `fallback`. Give both paths useful data.

```spar
{embed = {web = "sky-chart", height = 240, fallback = [
  {show = {from = {item = [name]}}},
  {show = {from = {item = [count]}}},
]}}
```
</example>
</guide>
