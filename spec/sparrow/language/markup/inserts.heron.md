# Inserts {#inserts}

`$name`, `$a.b`, `$f(args)` and `${expr}` insert a value into the text, in the same
[forms](#language.grammar.strings.inserts) a string uses. The checker resolves them. The
docs show what they insert.

<term id="insertion">
A `$` form in [prose text](#language.markup.writing.prose_text): a path, a call, or an expression in `${ }` where the end of a
path would be unclear, as in `${days}-day`.
</term>

<rule id="inserts_resolve" refs="system.checker">
<must>resolve an insertion's path, and the names of its arguments or expression, in the scope of the text it's written in, and report unknown name for one that resolves nowhere</must>
</rule>

<rule id="insert_ends" refs="system.parser">
<must>end a path [insertion](#language.markup.inserts.insertion) at the first character that can't continue the path, so a `.` that no name follows is text</must>
<example>`$order.status.` at the end of a sentence inserts `order.status` and keeps the full stop</example>
</rule>
