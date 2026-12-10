# Writing {#writing}

Prose is written in five places, and the same text works in all five: [`|` lines](#language.core_format.prose_layer.prose_lines),
a [`{{ }}` body](#language.core_format.prose_layer.prose_body), a prose value after `=|` or `= {{`, [`///` doc lines](#language.core_format.prose_layer.doc_lines),
and a whole [prose file](#language.core_format.prose_layer.prose_file). A string literal is a sixth where a field is typed
`Prose`, with less read in it.

| Written as         | Belongs to                                | Prefix  |
| ------------------ | ----------------------------------------- | ------- |
| `\|` lines         | the node they stand in, as its own text   | `\|`    |
| `{{ }}` body       | the node it's the body of                 | none    |
| `=\|` or `= {{ }}` | the field it's the value of               | `\|` or none |
| `///` lines        | the member after them, as its `@doc`      | `///`   |
| `.spar.md` file   | the section its headings open             | none    |

<term id="prose_text">
The text of a node or a value written in markup, whichever of the places above holds
it. Its prefixes and the common indentation of a `{{ }}` body aren't part of it.
</term>

<rule id="same_text" refs="system.parser">
<must>read the same inline forms, text, escapes, code spans, links, inserts, tags and fenced blocks, in every place prose is written</must>
<then>moving text from `|` lines into a `{{ }}` body, or from a value into a doc comment, never changes what it says</then>
</rule>

<rule id="one_prose_syntax" refs="system.parser">
<must>read [prose text](#language.markup.writing.prose_text) as one syntax, Sparrow-flavored Markdown, with Markdown's forms and [kind elements](#language.markup.tags.component_tag) freely mixed, the same in `|` lines, a `{{ }}` body and a [prose file](#language.core_format.prose_layer.prose_file), and Markdown inside an element read as Markdown</must>
<then>a [prose file](#language.core_format.prose_layer.prose_file) of elements alone is a [prose_file] like any other, and `<em>text</em>` and `*text*` build the one `std/doc` node</then>
</rule>

<rule id="doc_lines_end" refs="system.parser">
<must>end a run of `///` lines at the first line that doesn't start with `///` after its indentation, an empty line included</must>
<then>a `///` comment separated from a member by a blank line doesn't document anything</then>
</rule>
