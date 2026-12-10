# Code {#code_layer}

Code runs only inside `do { … }`, and nothing outside `do` ever runs. Code is deliberately small. It decides, combines and
calls. Real work runs in the programs
`std/process` launches; the [Scripting](#language.scripting) section covers both.

<rule id="nothing_runs_outside_do" refs="system.interpreter">
<must_not>run anything outside a `do` block, except the calls in a body that yield its members at check time</must_not>
</rule>

<rule id="fixed_statements" refs="system.parser">
<must>accept only `let`, `if … else`, `for … in`, `return`, setting a field, and calls with an optional trailing block</must>
<then>there's no `while`, no closures and no nested declarations, and nothing is added to the set later</then>
</rule>

<rule id="code_reads_in_order" refs="system.interpreter">
<must>run statements top to bottom, with a name usable only below the line that declares it</must>
</rule>

<rule id="do_needs_a_kind" refs="system.checker">
<if>a node whose kind doesn't accept code has a `do` block</if>
<must>report takes no do block</must>
</rule>
