# Priorities and enforcement {#priorities}

A feature, a section, a rule, a goal, a quality, a guidance, a use case and a scenario can have a [priority](#language.specifications.priorities.priority), and a [check task](#sparrow.language.scripting.tasks.checks.check_task) in an implementation can enforce a rule. The [priority](#language.specifications.priorities.priority) flags are part of `std/core`, so every tree has them without an import. A [priority](#language.specifications.priorities.priority) shapes the guidance `heron agents` writes: which rules and goals a [guidance level](#tools.agents.guidance_level) includes, and which of two conflicting rules generated guidance keeps.

<term id="priority">
`critical`, `high`, `low`, or no flag, on a node of a [prioritized](#language.specifications.priorities.prioritized) kind, written on the
[kind slot](#sparrow.language.core_format.nodes.kind_slot) as `rule<high>(…)` or `goal<critical>(…)`: the order critical above high, high above
normal, normal above low. No flag means normal, and there is no `normal` flag.
</term>

<term id="prioritized">
The category `std/core` declares for the kinds a [priority](#language.specifications.priorities.priority) flag stands on. `std/spec`'s `feature`, `rule`, `goal`, `quality`, `guidance`, `usecase` and `scenario` stand in it, and so does `std/doc`'s `section`. A package's kind joins it by listing it in `in`, so `std/core` never names another package's kinds.
</term>

<term id="enforced_rule">
A rule a [check task](#sparrow.language.scripting.tasks.checks.check_task) of the implementation tree names directly. Generated guidance
leaves it out below the `max` [guidance level](#tools.agents.guidance_level), and at `max` lists it with the
`heron run` command of each [check task](#sparrow.language.scripting.tasks.checks.check_task) that names it.
</term>

<rule id="priority_flags" refs="sparrow.language.system.checker">
<must>accept `critical`, `high` and `low`, in the group `priority`, on a node of a [prioritized](#language.specifications.priorities.prioritized) kind, and read a node without one as normal</must>
<then>two flags of one group on a node are reported as the [flag rules](#sparrow.language.schemas.flags) say</then>
</rule>

<rule id="priority_in_core" refs="sparrow.language.system.checker">
<must>declare the [priority](#language.specifications.priorities.priority) flags and the `prioritized` category in `std/core`, so they resolve in every tree without an import</must>
<then>`spec.critical` and the other qualified forms of `std/spec` 1.x no longer exist, and a tree writes `<critical>` or `<core.critical>`</then>
</rule>

<rule id="semantic_flags_only" refs="actors.author">
<must_not>encode a directory, a file layout or an implementation in a spec node's flags, names or text</must_not>
<instead>an implementation tree maps its folders up to the spec with [std/impl](#language.std.impl)</instead>
</rule>

<rule id="priority_order" refs="sparrow.language.system.generator">
<must>order [prioritized](#language.specifications.priorities.prioritized) nodes by [priority](#language.specifications.priorities.priority), then tree order, wherever generated guidance orders them, so the order the text is written in never decides</must>
</rule>

<rule id="enforcement_from_checks" refs="sparrow.language.system.generator">
<must>decide which rules are [enforced](#language.specifications.priorities.enforced_rule) from the [check tasks](#sparrow.language.scripting.tasks.checks.check_task) of the tree being generated, never from the spec</must>
<then>a spec doesn't declare enforcement, and `std/spec` 2.0 has no `@enforced` annotation</then>
</rule>

<rule id="priority_decides" refs="sparrow.language.system.generator">
<must>decide by [priority](#language.specifications.priorities.priority) which [prioritized](#language.specifications.priorities.prioritized) nodes a [guidance level](#tools.agents.guidance_level) includes, and which of two conflicting rules generated guidance keeps, never by the order the text is written in</must>
</rule>

<example id="priority_example" @display="Priorities and an enforced rule">
```heron
import("std/spec@3")

refunds: feature<high> {
  | Customers refund a captured payment themselves.

  self_service: goal<critical> {{ Customers fix a wrong charge themselves. }}

  late_rejected: rule<high>(desk) {
    if {{ a refund arrives more than 30 days after capture }}
    must {{ reject the request }}
  }

  no_currency_change: rule<low> {
    must {{ refund into the currency of the capture }}
  }

  card_checked: rule {
    must {{ refund to the card the payment was captured from }}
  }

  desk: part {{ The support console. }}
}
```

The implementation tree imports the spec and points up at it. Its [check task](#sparrow.language.scripting.tasks.checks.check_task) enforces `card_checked`:

```heron
import("std/impl@1", "../spec/")

payments_svc: project("./payments") {
  implements = [refunds]

  card_matches: task<check>(refunds.card_checked) do {
    process.run("go", ["test", "./payments/card/..."])
  }
}
```
</example>
