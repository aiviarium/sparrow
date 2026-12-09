# Renderers {#renderers}

Renderers per kind are built into `heron`, and the docs and the live preview share them. A kind with a renderer shows properly, and any other kind as a plain node.

<rule id="renderer_per_kind" refs="system.docs_generator">
<must>render a node through the renderer registered for its kind's declaration path, such as `spec.rule`, with the latest registration taking precedence</must>
<while>a renderer is registered for the kind</while>
</rule>

<rule id="renderer_per_kind_otherwise" refs="system.docs_generator">
<while>no renderer is registered for a kind</while>
<must>show its nodes as their title, prose, fields and children</must>
</rule>

<rule id="kind_references_shown" refs="system.docs_generator">
<while>a kind declared in the tree has a [reference kind list](#language.specifications.layers.references.reference_kind_list)</while>
<must>show the list in its facts, each kind and category by its name, linked where the site documents it</must>
</rule>

<rule id="kind_references_shown_category" refs="system.docs_generator">
<must>mark a category as one and never expand it into the kinds in it, as a `Ref(K)` type names a category as written</must>
</rule>

<rule id="tag_renderers" refs="system.docs_generator">
<must>render a markup tag through the renderer registered for its kind, with its attributes typed by the kind's parameters, or else through the built-in components of `std/doc`</must>
</rule>

<rule id="heron_template_renderers" refs="system.docs_generator">
<may>take renderers and islands written as Heron templates</may>
</rule>
