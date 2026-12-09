# Highlighting layers {#highlighting}

Highlighting comes in two [layers](#heron.language.specifications.layers.layer). The first needs only the grammar, so every file is
coloured before any package loads; the second comes from the [schemas](#sparrow.language.schemas.kinds.schema) in `import` and
says what each name is.

<term id="static_highlighting">
Highlighting from the core grammar alone: names, `<flags>`, `@annotations`, strings
and raw strings, comments, brace counts, `$` invocations and `#` links. One TextMate
or tree-sitter grammar covers files without loading a package.
</term>

<term id="semantic_highlighting">
Highlighting from the [schemas](#sparrow.language.schemas.kinds.schema) in `import`: whether
a name is a known kind, flag or annotation and valid where it stands, whether
`name: X` names a kind or a type, whether a tag names a kind in scope, and which
grammar to inject into an embed. It maps onto LSP semantic tokens and language
injection.
</term>

<rule id="static_layer" refs="system.language_server">
<must>colour every file by one grammar of the language that doesn't read a package, [the editor grammar](#system.editor_grammar)</must>
</rule>

| A name that resolves to | Token type   | Modifier                                |
| ----------------------- | ------------- | --------------------------------------- |
| a kind                  | `class`       | `defaultLibrary` when `std/` declares it |
| an enum                 | `enum`        | as above                                |
| an interface            | `interface`   | as above                                |
| a type or a primitive   | `type`        | as above                                |
| an annotation           | `decorator`   | as above                                |
| a flag                  | `modifier`    | as above                                |
| a func, task, call, notification or [hook](#sparrow.language.scripting.code.hook) | `function` | as above                         |
| a fragment or macro     | `macro`       | as above                                |
| a section, package or service | `namespace` | as above                                |
| a variant of an enum    | `enumMember`  | as above                                |
| a name being declared   | its class     | `declaration`                           |
| words in `///` lines    | `comment`     | `documentation`                         |

<rule id="semantic_layer" refs="system.language_server">
<must>classify each name of a file by what it resolves to in the checked tree, as the [table](#sparrow.language.markup.components.table) gives, and leave a name that resolves to nothing to the static [layer](#heron.language.specifications.layers.layer)</must>
</rule>

<rule id="prose_tokens" refs="system.language_server">
<must>give prose words no token, and a heading's `#` and a `|` bar the token type `operator`, never `keyword`</must>
</rule>

<rule id="token_override" refs="system.language_server">
<while>a kind, flag, annotation or language is declared with `@highlight(token = t)`</while>
<should>give the names that resolve to it the token type `t` instead of the table's</should>
</rule>

<rule id="kind_token" refs="system.language_server">
<while>a kind is declared with `@highlight(token = t)`</while>
<should>give the names that resolve to a node of that kind the token type `t` too, so an invocation of a fragment or a macro, `kit.probes()`, reads as `macro`</should>
</rule>

<rule id="injection" refs="system.language_server">
<while>an [embedded string](#sparrow.language.grammar.strings.embedded.embedded_string) or a raw body is [cast](#sparrow.language.grammar.code.expressions.cast) to a `language` declared with `grammar = g`</while>
<should>inject the grammar `g` into its text, as `sh: language(grammar = "source.shell")` colours `(sh)"ls -la"` as shell</should>
</rule>
