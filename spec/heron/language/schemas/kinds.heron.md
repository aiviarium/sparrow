# Kinds {#kinds}

A [schema](#language.schemas.kinds.schema) says which kinds, categories, flags,
annotations and embedded languages a package adds, and where each is valid. [Schemas](#language.schemas.kinds.schema) are
[Heron files](#language.core_format.files.heron_file) that import `std/schema`. The
format describes its own packages, and they're how the system is extended: everything a
package adds is declared in one, so nothing needs a new build of the `heron` binary.

| Kind         | Declares                                                       | Example                                               |
| ------------ | -------------------------------------------------------------- | ----------------------------------------------------- |
| `package`    | The root of a [schema](#language.schemas.kinds.schema) file, with its version and requirements   | `scenarios: package(version = "1.0")`                 |
| `category`   | An open set of kinds that bodies accept                        | `block: category`                                     |
| `kind`       | A node kind, valid in structure and as a tag in prose          | `scenario(on?: Ref(Any)): kind`                       |
| `accept`     | Inside a kind: what its body takes                             | `accept(kind = cases, max = 1)`                       |
| `flag`       | A flag and the kinds it attaches to                            | `slow: flag(on = [case])`                             |
| `annotation` | An annotation, its parameters and what it attaches to          | `weight(n: Int): annotation(on = [types.variant])`    |
| `language`   | An embedded language and the grammar to inject                 | `sh: language(grammar = "source.shell")`              |

<term id="schema">
A [Heron file](#language.core_format.files.heron_file) that imports `std/schema` and
declares what a package adds. Schemas drive checking, completion, the docs and
[semantic highlighting](#language.schemas.highlighting.semantic_highlighting).
</term>

<rule id="parsing_needs_no_schema" refs="system.parser">
<must_not>read a [schema](#language.schemas.kinds.schema), or any package, to parse a file</must_not>
<instead>parse every file by the grammar alone, and leave what's valid where to the checker</instead>
</rule>

<section id="packages">
A package is a node of kind `package` at the root of its `package.heron`, named after
the package's last path segment, as `doc: package(version = "1.0")` in `std/doc`.

<rule id="package_version" refs="system.checker">
<must>read a package's major version from its `version` argument, a dotted version such as `"1.0"`, and resolve an import `std/doc@1` only to a package whose major version is 1</must>
</rule>

<rule id="package_body" refs="system.checker">
<must>accept any member in a package's body, as a file's root does</must>
</rule>
</section>

<section id="declaring">
A kind is declared like any node: its name, its parameters in `( )`, then `: kind`
with the kind's own arguments, then a body of `accept` entries and typed members. A
variadic parameter flagged `<named>`, as `values<variadic, named>: Any` in the argument form
of `enum`, takes `name = value` pairs as well as positional values.

<rule id="kind_params" refs="system.checker">
<must>read a kind's parameters as the arguments its instances take, checked as the [parameters and arguments](#language.core_format.nodes.params_and_args) of any call</must>
<example>`scenario(on?: Ref(Any)): kind` takes `scenario(on = payments)`</example>
</rule>

<rule id="required_params_first" refs="system.checker">
<if>a kind's or an annotation's declaration lists a required parameter after an optional or a variadic one</if>
<must>report "required parameter ‹name› follows ‹earlier›; declare required parameters first" at the parameter, coded `param-order`, so every node can give its required arguments positionally</must>
<example>`persona(plays: Ref(actor), since?: String): kind` takes `persona(customer, since = "2024")`, and `persona(since?: String, plays: Ref(actor)): kind` is reported</example>
</rule>

<rule id="kind_fields" refs="system.checker">
<must>read a typed member in a kind's body, as `metric?: Ref(metric)`, as a field its instances set in their bodies, checked like any typed value</must>
</rule>

<rule id="unknown_fields" refs="system.checker">
<if>an instance's body sets a name that's neither a field of its kind nor a child its kind accepts</if>
<must>report "‹node› has no field ‹name›" with the closest field, coded `unknown-field`</must>
</rule>

| Argument      | Type                 | Default | Means                                                                                     |
| ------------- | -------------------- | ------- | ----------------------------------------------------------------------------------------- |
| `in`          | `List(Ref(category))` | none    | The categories the kind joins                                                            |
| `heading`     | `Bool`               | `false` | A heading in a [prose file](#language.core_format.prose_layer.prose_file) becomes this kind |
| `typed`       | `Bool`               | `false` | The kind's instances are typed members: the expression after `:` is a type                |
| `args_from`   | `Ref(kind)`          | none    | Instances take the parameters of the nearest enclosing node of that kind as arguments     |
| `fields_from` | `Ref(kind)`          | none    | Instances take the parameters of the nearest enclosing node of that kind as fields        |
| `entries_from` | the name of a `Ref` parameter | none | The body's entries are named after members of the node that argument references, as a binding's are |
| `modes`       | `List(Mode)`         | all     | The [modes](#language.schemas.modes.parse_mode) the kind stands in                        |
| `references`  | `List(Ref(Any))`     | none    | The kinds, and categories of kinds, the instances' [hard references](#language.specifications.layers.references.hard_reference) may name, as the [reference kind list](#language.specifications.layers.references.reference_kind_list) says |

<rule id="references_kinds" refs="system.checker">
<while>a kind is declared with `references = [k, …]`</while>
<must>read the arguments its variadic reference parameter takes as the instance's constructor references</must>
<example>`std/spec` declares `rule(refs<variadic>?: Ref(Any)): kind(references = [motivation, actor, part, assumption, feature])`, where `goal` and `quality` join the category `motivation`, so `rule(desk, self_service)` references a part and a goal, and `command(name: String, refs<variadic>?: Ref(Any)): kind(references = [spec.touchable])` takes the kinds that join `spec.touchable`</example>
</rule>

<rule id="references_kinds_checked" refs="system.checker">
<while>a kind is declared with `references = [k, …]`</while>
<must>check them and its `@touch` references against the listed kinds, the kinds in a listed category, and the kinds that extend either</must>
</rule>

<rule id="references_kinds_inherited" refs="system.checker">
<while>a kind is declared with `references = [k, …]`</while>
<must>give a kind that extends it the same list unless it declares its own</must>
</rule>

<rule id="heading_kind" refs="system.checker">
<when>a [prose file](#language.core_format.prose_layer.prose_file) has a heading</when>
<must>make the heading a node of the innermost kind in scope declared with `heading = true`</must>
<example>`std/doc` declares `section: kind(in = [block], heading = true)`, so `## Payments` is a section</example>
</rule>

<rule id="typed_kind" refs="system.checker">
<must>read the expression after `:` as a type in a body whose kind accepts a kind declared with `typed = true`, and make each typed value there an instance of the first such kind it accepts</must>
<example>a member `amount: Money?` in a `type` body is a `types.member`</example>
</rule>

<rule id="infer_has_no_effect" refs="system.checker">
<must>accept `infer = true` on an `accept` entry and give it no effect: `typed = true` on the accepted kind alone makes a typed value its instance</must>
</rule>

<rule id="args_from" refs="system.checker">
<while>a kind is declared with `args_from = k`</while>
<must>check an instance's arguments against the parameters of its nearest enclosing node of kind `k`</must>
<example>in `std/scenarios`, `case(days_ago = 31)` under `late_request(days_ago: Int): scenario` is checked against `days_ago: Int`</example>
</rule>

<rule id="fields_from" refs="system.checker">
<while>a kind is declared with `fields_from = k`</while>
<must>accept as fields of an instance the parameters of its nearest enclosing node of kind `k`, each with its parameter's type</must>
<example>`std/spec` declares `example(…): kind(fields_from = types.call)`, so an example under `get_pet(pet_id: Int): call(Pet)` sets `pet_id`</example>
</rule>

<rule id="entries_from" refs="system.checker">
<while>a kind is declared with `entries_from = p`, naming one of its own `Ref` parameters</while>
<must>read each entry of an instance's body, `name = value`, as named after a member of the node its argument `p` references, of a kind one of its `accept(binding = …)` lines lists, checked and highlighted as a reference to that member</must>
<then>an entry and its member rename together</then>
<example>`std/http` declares `binding(service: Ref(types.service), …): kind(entries_from = service)` with `accept(binding = types.call, kind = route)`, so `get_note = get("/notes/:id")` in `notes_http: http.binding(notes)` names the call `notes.get_note`</example>
</rule>

<rule id="entries_from_values" refs="system.checker">
<while>a kind is declared with `entries_from = p`, naming one of its own `Ref` parameters</while>
<must>read its value as the kind that line's `kind` gives</must>
</rule>

<rule id="entries_from_reported" refs="system.checker">
<while>a kind is declared with `entries_from = p`, naming one of its own `Ref` parameters</while>
<must>report unknown entry at a name that's no such member</must>
</rule>
</section>

<section id="refs">

<term id="ref_type" @display="Ref">
`Ref(K)` from `std/schema`: a reference to a node, written as its path, where `K`
names the kind the reference is meant to reach. A `Ref` argument such as
`on = payments` is checked as a path and highlighted as a link.
</term>

<rule id="refs_resolve" refs="system.checker">
<must>resolve a value of type `Ref(K)` as a path to a node, report a path that names nothing as unresolved, and report a literal as "expected Ref, got ‹what the literal is›", coded `type`</must>
</rule>

<rule id="ref_kind_documents" refs="system.checker">
<must_not>report a reference whose target's kind differs from `K`</must_not>
<instead>read `K` as documentation and as the completion filter of the language server</instead>
</rule>
</section>

`std/scenarios` below declares the kinds of the Testing tab with every part of a kind:
parameters, categories, `args_from`, `accept` entries with bounds, flags and an
annotation. `args_from = scenario` makes `case(days_ago = 31)` check against
`late_request(days_ago: Int)`.

<example id="std_scenarios_schema" @display="Example: std/scenarios">
```heron
import("std/schema@1")

scenarios: package(version = "1.0", requires = ["std/doc@1", "std/types@2"]) {
  slow: flag(on = [case])
  skip: flag(on = [case])
  generate: flag(on = [verification])

  scenario(on?: Ref(Any)): kind {
    accept(prose)
    accept(kind = cases, max = 1)
    accept(kind = before, max = 1)
    accept(kind = verification, max = 1)
  }

  /// Verification directed by an agent; its prose says what to probe.
  review(on?: Ref(Any)): kind {
    accept(prose)
  }

  cases: kind {
    accept(kind = case)
    accept(kind = each)
    accept(kind = csv)
  }

  case: kind(args_from = scenario)
  each: kind(args_from = scenario)
  csv(file: String): kind

  before: kind {
    accept(code)
  }

  verification: kind {
    accept(code)
  }

  expect(value: Bool): func
  judge(value: Any, rubric: Prose): func

  /// The spec nodes a scenario, review or example covers.
  covers(targets<variadic>: Ref(Any)): annotation<repeatable>(on = [scenario, review, spec.example])

  generated(by: String, reviewed_by?: String): annotation(on = [scenario, verification])

  @insert(Insert.QUOTE)
  sh: language(grammar = "source.shell", env = Env.PARAMS)

  @insert(Insert.LITERAL)
  js: language(grammar = "source.js", env = Env.VARIABLES)
}
```
</example>
