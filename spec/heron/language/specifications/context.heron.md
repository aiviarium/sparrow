# Features and context {#context}

A feature is one capability of the product as its users see it, `feature(refs…)`: the
goals and qualities it serves, the actors it's for and the assumptions it relies on as its
references, its intent in its text, then what it leaves out and its requirements as children. Features nest, and a
section is markup only, a titled part of a page that groups nothing a reader or a tool
counts. Around the requirements stands what helps build them without being required
behaviour: the domain's words, hints for implementers and the flags that let a reader find
what cuts across features.

<term id="feature_kind">
`name: feature(refs…) { … }`, a capability of the product: its references name the goals
and qualities it serves, its [motivation](#language.specifications.intent.motivation), the
actors it's for and the assumptions it relies on, its `|` text says the intent, a `nongoal`
says what's left out, and its rules, use cases, scenarios, [lifecycles](#language.specifications.lifecycles.lifecycle), terms and
guidance follow. Features nest and are referenced by path, as
`refunds.late_rejected`.
</term>

<term id="cross_cutting_feature">
A feature flagged `<security>`, `<privacy>` or `<operations>`. It holds requirements like
any other, and the rules of other features join it by referencing it.
</term>

<term id="term_kind">
`name: term {{ … }}`, a word of the domain defined once, where its domain is, from
`std/spec`. Its name read as words is the phrase it defines, so `capture_date` defines
"capture date", and `aliases = […]` lists the synonyms it rules out.
</term>

<term id="guidance_kind">
`guidance {{ … }}`, hints for whoever builds what its prose links, such as an internal API to
use or a convention to follow.
</term>

<term id="passage">
A named span of wording, `<span name="window_wording">…</span>`, that [coverage](#language.specifications.traceability.coverage) can
point at when the wording itself must be covered.
</term>

| A rule elsewhere joins a feature by referencing it. The flag lets reviews and deciders
| find a cross-cutting feature and load it on its own. Prose links to a term as
| `[capture date](#capture_date)`, a checked reference.

<rule id="feature_members" refs="sparrow.language.system.checker">
<must>count among a feature's requirements the rules, use cases, scenarios and [lifecycles](#language.specifications.lifecycles.lifecycle) it holds, at any depth outside a nested feature, and the rules anywhere that reference it</must>
<then>a rule of the checker in the docs feature that references the security feature counts in both</then>
</rule>

<rule id="out_of_scope_shown" refs="system.docs_generator">
<must>show a `nongoal` as a goal is shown, in its card, with the goal's icon struck through and the title "Non-goal" where a goal shows its name, then its text</must>
</rule>

<rule id="guidance_shown" refs="system.docs_generator">
<must>show a `guidance` as a callout labelled "Guidance", with its text</must>
</rule>

<rule id="features_index" refs="system.docs_generator">
<must>render a Features page that lists every feature, nested as they nest</must>
</rule>

<rule id="features_index_line" refs="system.docs_generator">
<must>show its goals, its flags and the number of its requirements on its line in every lens, not only on hover, each linked to its page</must>
</rule>

<rule id="features_index_line_coverage" refs="system.docs_generator">
<must>show its [contract coverage](#language.specifications.traceability.contract_coverage) at the end of its line, as [the coverage figure](#language.specifications.traceability.coverage_figure) says</must>
</rule>

<rule id="feature_page" refs="system.docs_generator">
<must>give each feature a page of its own with its text, the goals, qualities, actors and assumptions it references as facts</must>
</rule>

<rule id="feature_page_requirements" refs="system.docs_generator">
<must>show its requirements, those it holds and those that reference it, grouped by kind</must>
</rule>

<rule id="feature_page_coverage" refs="system.docs_generator">
<must>show their [coverage](#heron.language.specifications.traceability.coverage): the count of them a scenario or an example covers out of all of them, and the list of those none covers</must>
<then>show its [contract coverage](#language.specifications.traceability.contract_coverage), as [the coverage figure](#language.specifications.traceability.coverage_figure) says</then>
</rule>

<example id="feature_example" @display="A feature and a cross-cutting one">
```heron
import("std/spec@3")

self_service: goal {{ Customers fix a wrong charge themselves. }}

customer: actor {{ Someone who paid with the shop. }}

payments_security: feature<security> {{ What keeps a payment and its refunds safe. }}

refunds: feature(self_service, customer) {
  | Customers refund a captured payment themselves, within the window.

  no_cash: nongoal {{ Refunds in cash at a store. }}

  late_rejected: rule(self_service) {
    if {{ a refund arrives more than 30 days after capture }}
    must {{ reject the request }}
  }

  card_only: rule(payments_security) {
    must {{ refund to the card the payment was captured from }}
  }
}
```
</example>

<rule id="flags_on_features" refs="sparrow.language.system.checker">
<must>report unknown flag at `<security>`, `<privacy>` or `<operations>` on anything but a feature</must>
</rule>

<rule id="terms_linked" refs="system.prose_linter">
<should>report unlinked term where prose in the subtree of the term's parent, outside the term, uses its phrase without linking it</should>
<then>a fix offered with it links the phrase, or replaces the [alias](#sparrow.language.data.values.alias) with the linked term</then>
<example>a term `column` declared in a grammar section isn't suggested for a page layout's "right column"</example>
</rule>

<rule id="terms_linked_synonym" refs="system.prose_linter">
<should>report ruled-out synonym where such prose uses one of its [aliases](#sparrow.language.data.values.alias)</should>
</rule>

<rule id="one_sense" refs="system.prose_linter">
<should>report two senses at each of two terms that define one phrase, by name or by [alias](#sparrow.language.data.values.alias)</should>
</rule>

<rule id="term_shown" refs="system.docs_generator">
<must>show a term as an entry of a definition list, its name and its text</must>
</rule>

<rule id="guidance_not_required" refs="sparrow.language.system.linter">
<must_not>count guidance as a requirement or as covered</must_not>
</rule>

<rule id="stale_guidance" refs="sparrow.language.system.linter">
<if>guidance names a symbol of the code that no longer exists</if>
<should>report the name as a dead link</should>
</rule>

<rule id="out_of_scope_hint" refs="sparrow.language.system.linter">
<if>a feature holds requirements and no `nongoal`</if>
<may>give a hint that the feature says nothing of what it leaves out</may>
</rule>
