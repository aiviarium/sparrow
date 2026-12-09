# Text {#text}

Inside [prose text](#sparrow.language.markup.writing.prose_text), emphasis is Markdown's, code is
verbatim, and a backslash keeps a character from starting a form. The docs render each.
The prose view keeps the words and masks the code.

<rule id="emphasis" refs="system.docs_generator">
<must>render `**text**` as strong, and `*text*` or `_text_` as emphasis where the markers don't touch a letter or digit on their outer side</must>
<then>`snake_case_name` and `2*3*4` stay as written</then>
</rule>

<rule id="strike" refs="system.docs_generator">
<must>render `~~text~~` as struck-through text</must>
</rule>

<rule id="code_span_verbatim" refs="system.docs_generator">
<must>render a code span as inline code with exactly the characters between its backticks</must>
<then>`` `$limit` `` shows the dollar sign and the name, never the value</then>
</rule>

<rule id="entities" refs="system.docs_generator">
<must>read `&amp;`, `&lt;`, `&gt;` and `&quot;` in [prose_text] and in quoted attributes as `&`, `<`, `>` and `"`, and any other `&` as itself</must>
</rule>

<rule id="escapes_render" refs="system.docs_generator">
<must>render an escape as the character it keeps, without its backslash</must>
<example>`\$literal` renders as `$literal`</example>
</rule>

<rule id="fenced_code_verbatim" refs="system.docs_generator">
<must>render a fenced block as a code block titled by its info string, holding its lines with their common indentation, and the space after a `|` prefix, removed</must>
<then>`$`, `<`, `[` and `}}` inside a fence are text, which lets a fence show Heron, JSON or shell exactly as written</then>
</rule>

<rule id="fenced_code_highlighted" refs="system.docs_generator">
<must>colour a fenced block by its info string</must>
<then>a code block in any common language takes its colours from the theme's syntax tokens, in the dark theme and the light one, as Heron does</then>
</rule>

<rule id="fenced_code_heron" refs="system.docs_generator">
<must>colour `heron`, `macro.heron` and `fragment.heron` by Heron's own tokens, and an unmarked block that reads as Heron too</must>
</rule>

<rule id="fenced_code_cddl" refs="system.docs_generator">
<must>colour `cddl` by the comments, strings, numbers, types, control operators and tags of CDDL</must>
</rule>

<rule id="fenced_code_chroma" refs="system.docs_generator">
<must>colour any other language [Chroma](https://github.com/alecthomas/chroma) has a lexer for, found by the language's name, its other names or its file extension, by the tokens of that lexer</must>
<example>`go`, `ts`, `json`, `sh`, `yaml`, `toml`, `html`, `css`, `python`, `rust` and `protobuf` are coloured by their lexers</example>
</rule>

<rule id="fenced_code_tokens" refs="system.docs_generator">
<must>colour each token by the syntax colour of its role among keyword, string, number, type, annotation, comment, name and punctuation</must>
</rule>

<rule id="fenced_code_plain" refs="system.docs_generator">
<must>leave `text`, and an info string Chroma has no lexer for, plain</must>
</rule>
