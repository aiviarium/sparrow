<guide id="built_in_elements" @display="Built-in view enhancements">
[Open the live journal](https://aiviarium.github.io/sparrow/examples/elements/)
and choose **All elements**. Follow a reading from **Tonight** through **Atlas** to
**Reading**. Then choose **Core only** and do the same. Each example below is markup,
often trimmed, from the [journal source](https://github.com/aiviarium/sparrow/blob/main/heron/examples/elements/index.spar)
that a renderer draws richly where it can and through the
[seven core elements](#learn.view_elements) everywhere else.

| Task | Elements |
| --- | --- |
| [Define your own](#learn.built_in_elements.fallback) | an `element` with a `fallback` |
| Browse data | [collection](#learn.built_in_elements.collection), [record](#learn.built_in_elements.record), [metric](#learn.built_in_elements.metric), [content](#learn.built_in_elements.content) |
| Group related items | [section](#learn.built_in_elements.section), [card](#learn.built_in_elements.card), [grid](#learn.built_in_elements.grid), [details](#learn.built_in_elements.details) |
| Divide a view | [split](#learn.built_in_elements.split), [tabs](#learn.built_in_elements.tabs), [divider](#learn.built_in_elements.divider) |
| Guide the reader | [warning](#learn.built_in_elements.warning), [icon](#learn.built_in_elements.icon), [menu](#learn.built_in_elements.menu) |
| Include media or code | [media](#learn.built_in_elements.media), [embed](#learn.built_in_elements.embed) |

**How selection works.** Each richer element in markup comes with a finite
[portable expansion](#sparrow.views.reactive.expansion) into core elements. The facet
publishes both in a [stack with enhancements](#sparrow.views.model.enhancements).
A renderer picks the presentation it supports before it starts any reads, and an
earlier renderer draws the expansion.

- Write the element once. Its expansion keeps the same data and commands available.
- Give each element a distinct `id` where you give one. A renderer keeps an element by its id and a repeated item by its `key`.
- Only the chosen presentation makes calls, writes state or runs an embedded asset.

In the snippets, `readings` is a read of `journal.list_readings()` and `reading` a read
of `journal.get_reading(id = input)` in the view that opens one reading.

<example id="fallback" @display="element · Define your own">
Declare an element with its parameters, the capability a renderer may support, and
a fallback in markup. The fallback may use other elements. The checker follows each expansion
and rejects cycles. **Tonight** shows the count as progress.

```spar
progress(label: String, current: Int, total: Int): element {
  capability = "progress"
  fallback {{
    <metric label={label} value={current} />
    Out of $total.
  }}
}
```

Use it as any other tag.

```spar
<progress label="Meteors" current={count} total={100} />
```

| Supported beyond core | What appears |
| --- | --- |
| `progress` | A native progress bar |
| `metric` | A labelled count followed by its goal |
| neither | The label and count as text, then the goal |
</example>

<example id="collection" @display="collection · Find a reading">
On **Atlas**, type part of a name. `searchable` lets the renderer filter the
entries locally. `select={picked}` writes the chosen reading's key to state, and the
picked side follows. `<item>` describes one entry, with the entry in scope by the
name in `as`.

```spar
<collection of={readings} key="id" select={picked} searchable>
  <item as="entry">**$entry.name** · $entry.count</item>
</collection>
```

Add `layout="table"` to read the readings as rows. Supported
[layouts](#sparrow.views.rendering.collections) are `list`, `table`, `grid`, `tree`,
`timeline`, `board` and `log`. A renderer can use a list when it lacks the requested layout.
</example>

<example id="record" @display="record · Read one observation">
On **Reading**, the record shows the reading's fields under its name.

```spar
<record of={reading} />
```
</example>

<example id="metric" @display="metric · Highlight one count">
Give the number a label someone can read aloud.

```spar
<metric label="Count" value={reading.count} />
```
</example>

<example id="content" @display="content · Read the notes">
The journal declares its notes as Markdown. `content` draws a field by its media type.

```spar
<content of={reading.notes} />
```
</example>

<example id="section" @display="section · Group a heading and its entries">
Keep a list and its commands under one heading. The `id` keeps the section in place
as the view updates, and `@display` gives its title.

```spar
<section id="history" @display="Readings">
  <for each={readings} as="entry" key="id">
    <open view="detail" input={entry.id}>**$entry.name** · $entry.count</open>
  </for>
</section>
```
</example>

<example id="card" @display="card · Keep one reading together">
Place related values on a shared surface.

```spar
<card @display="Details">
  $reading.name
  <metric label="Count" value={reading.count} />
</card>
```
</example>

<example id="grid" @display="grid · Compare values side by side">
Lay out one tile per child. Here the name and count share a row where they fit.

```spar
<grid>
  <stack axis="horizontal"><icon name="star" label="Observed" /> $reading.name</stack>
  <metric label="Count" value={reading.count} />
</grid>
```
</example>

<example id="details" @display="details · Hide help until it's wanted">
`@display` names what opens. **Tonight** keeps its counting advice here.

```spar
<details @display="How to count">
  Face the darkest part of the sky. Add one for each streak, however faint.
</details>
```
</example>

<example id="split" @display="split · Keep two tasks in view">
A split holds panes. A pane's title identifies its task when the panes move onto
separate lines.

```spar
<split>
  <pane @display="Readings" width="narrow">
    <collection of={readings} key="id" select={picked} searchable>
      <item as="entry">**$entry.name**</item>
    </collection>
  </pane>
  <pane @display="Picked reading">
    <metric label="Count" value={reading.count} />
  </pane>
</split>
```
</example>

<example id="tabs" @display="tabs · Switch between details">
Each tab is a section. Give it a stable `id` to keep the selection during updates.

```spar
<tabs>
  <tab id="notes" title="Notes"><content of={reading.notes} /></tab>
  <tab id="count" title="Count"><metric label="Count" value={reading.count} /></tab>
</tabs>
```
</example>

<example id="divider" @display="divider · Mark a change of topic">
A break separates the commands below it from the content above. **Atlas** labels
it, so a renderer without `divider` still shows a caption where the line would be.

```spar
<divider label="Elsewhere in the journal" />
```
</example>

<example id="warning" @display="warning · Explain a condition">
In **Atlas**, change **Sky** to **Cloudy**. The words explain why the count may run
low even where a renderer ignores tone. `cloudy` is derived from the view's `sky` state.

```spar
<if test={cloudy}>
  <warning>Cloud cover: counts taken tonight may run low.</warning>
</if>
```
</example>

<example id="icon" @display="icon · Name a status">
Give the symbol a label someone can hear. Keep important status visible in words as well.

```spar
<icon name="star" label="Observed" />
```
</example>

<example id="menu" @display="menu · Offer related commands">
On **Reading**, open **More**. **Check count** calls `get_reading` and refreshes
`reading`. The record shows the current count.

```spar
<menu label="More">
  <button call={journal.get_reading(id = input)}>Check count<success><refresh source={reading} /></success></button>
  <open view="atlas">Atlas</open>
  <open view="">Tonight</open>
</menu>
```
</example>

<example id="media" @display="media · Describe a picture">
Use an HTTPS or data URL for an image, sound or video. Replace this example address
with your image. Renderers can use the description in place of the picture.

```spar
<media url="https://example.com/sky.png" alt="A single bright star above the northern ridge" size="medium" />
```
</example>

<example id="embed" @display="embed · Offer an interactive sky chart">
Name a [web asset](#sparrow.views.code.web_asset) in the facet's manifest and give
the embed an explicit fallback as its body. Supporting `embed` and
[approving the code](#sparrow.views.code.approval) are separate decisions. A
renderer without `embed`, or one whose user declines the asset, draws the fallback.
Give it useful data.

```spar
<embed web="sky-chart" height={240}>
  The sky chart draws where the facet's web assets run.
  <value of={reading} />
</embed>
```
</example>
</guide>
