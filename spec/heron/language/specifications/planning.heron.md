# Open questions {#planning}

While a spec takes shape it has questions still to answer. An answered question becomes
the requirement it asked about, so the question itself would only put an old doubt in
front of an implementer; open questions are kept apart, in a
[planning tree](#language.specifications.planning.planning_tree) that imports the spec.

<term id="planning_tree">
A tree of its own, with an [entry point](#sparrow.language.core_format.files.entry_point) such
as `planning/index.heron`, that imports the spec tree so its questions can link real
nodes.
</term>

<term id="question_kind">
`question(owner = "…") {{ … }}`, a question still to answer, asked in its text, which links
what it's about, with `owner` naming who answers it. `std/spec` 2.0 renamed it from `open`,
whose name met `std/types`'s `<open>` flag in the prelude.
</term>

<rule id="open_view" refs="system.docs_generator">
<must>show an open question as a callout labelled "Open question", with its owner</must>
</rule>

<rule id="planning_checks" refs="sparrow.language.system.linter">
<should>report open questions whose prose links a node about to be released</should>
</rule>

<example id="specifications_planning" @display="A planning file">
```heron
// planning/refunds.heron
import("../refunds/")

question(owner = "cf") {{
  Do partial refunds reset the [refund window](#refunds.refund_window)?
}}
```
</example>
