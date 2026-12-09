# Rendering {#rendering}

How the docs render the links, inserts, tags and components of the language's [markup](#sparrow.language.markup), and the forms Markdown builds from it.

## Links {#links}

<rule id="short_link_text" refs="system.docs_generator">
<must>render `[name]` as a link whose text is the node as it reads inside a sentence, a term by its word and any other node by its [display name](#sparrow.language.core_format.naming.display_name) with its first letter in lower case</must>
<example>`[refund_window]` reads "refund window" and ``[`refund_window`]`` reads `refund_window`, each linking to the term</example>
</rule>

<rule id="short_link_text_kept" refs="system.docs_generator">
<must>keep a type's name and a name written in capitals as written</must>
</rule>

<rule id="short_link_text_code" refs="system.docs_generator">
<must>render ``[`name`]`` as a link whose text is the path as inline code</must>
</rule>

<rule id="node_links_render" refs="system.docs_generator">
<must>render a [node link](#sparrow.language.markup.links.node_link) as a link to the page or anchor of the node it resolves to</must>
</rule>

<rule id="imported_links_render" refs="system.docs_generator">
<must>render a link to a declaration outside the tree as a reference with no page</must>
</rule>

<rule id="link_shows_kind" refs="system.docs_generator">
<must>render a link to a term as a defined term, and a link to a rule with the rule's strength</must>
</rule>

<rule id="empty_link_text" refs="system.docs_generator">
<while>a node link's text is empty, `[](#path)`</while>
<must>render the node's [display name](#sparrow.language.core_format.naming.display_name) as its text</must>
</rule>

## Inserts {#inserts}

<rule id="insert_prose" refs="system.docs_generator">
<while>an insertion's path names a node whose value is prose</while>
<must>render that prose in place, with its emphasis, links, tags and [insertions](#sparrow.language.markup.inserts.insertion)</must>
</rule>

<rule id="insert_value" refs="system.docs_generator">
<while>an insertion's path names a node whose value is anything but prose</while>
<must>render the value's expression as inline code, highlighted as code</must>
<example>`$limit` with `limit = 30` renders `30`</example>
</rule>

<rule id="insert_node" refs="system.docs_generator">
<while>an insertion's path names a node with no value, such as a section</while>
<must>render it as a link to the node, with its path as inline code</must>
</rule>

<rule id="inserted_once" refs="system.docs_generator">
<must_not>read the text an inserted value renders to as markup again</must_not>
<then>a value holding `$` or `<` shows those characters</then>
</rule>

<rule id="insert_calls_not_run" refs="system.docs_generator">
<while>an [insertion](#sparrow.language.markup.inserts.insertion) is a call or an expression, as `$data(diff)` or `${n + 1}`</while>
<must>render its result where the arguments are known at generation time, and its source as inline code where they aren't</must>
</rule>

## Tags {#tags}

<rule id="prose_kinds_render_alike" refs="system.docs_generator">
<must>render an element of a kind a Markdown form builds as that form renders: `<p>`, `<em>`, `<strong>`, `<strike>`, `<code>`, `<quote>`, `<list>` with `<item>`s, `<table>` with `<row>`s and `<cell>`s, `<link>`, `<ref>` and `<divider>`</must>
<example>`<em>now</em>` and `*now*` render the same, and so do ``<code>x</code>`` and `` `x` ``</example>
</rule>

<rule id="tags_render" refs="system.docs_generator">
<must>render a tag through the renderer registered for its kind, with its content rendered as prose and its attributes as text, and as a span classed by the kind's name where none is registered</must>
</rule>

## Components {#components}

<rule id="built_in_renderers" refs="system.docs_generator">
<must>render `note`, `tip`, `warning` and `danger` as callouts of their kind, `kbd` as a key, `em`, `strong` and `span` as inline text, and `details` as a collapsible block</must>
</rule>

<rule id="other_components" refs="system.docs_generator">
<must>render every other component in the [table](#sparrow.language.markup.components.table) by its use there, as `toc` with the enclosing section's headings to its `depth` and `footnote` collected at the section's end</must>
</rule>

<rule id="logic_rendering" refs="system.docs_generator">
<must>evaluate an `if` test or a `for` list where its names are known at generation time, and show the text it selects</must>
</rule>

## Markdown forms {#from_markdown}

<rule id="blocks_render" refs="system.docs_generator">
<must>render lines starting `- ` or `* ` as a list, lines starting with a number and `.` or `)` as a numbered list, and lines starting `>` as one quote</must>
</rule>

<rule id="blocks_render_table" refs="system.docs_generator">
<must>render a line of `|` cells followed by a line of dashes as a [table](#sparrow.language.markup.components.table) whose first row is the header</must>
</rule>

<rule id="more_forms" refs="system.docs_generator">
<must>render task items, images and `---` dividers as the table's nodes</must>
</rule>
