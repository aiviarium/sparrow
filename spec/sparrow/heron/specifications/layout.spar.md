# Layout of a spec tree {#layout}

A spec is a tree of [Sparrow files](#sparrow.language.core_format.files.heron_file) like any
other, so its layout is the core format's: an entry file includes the rest, and a
folder included as `./name/` becomes a scope of that name. A spec adds a place for
each kind, so that an implementer loads one subtree and the surface of what it
targets, and loads more only when a link leads there. Heron's own spec follows this
layout.

<term id="feature_subtree">
A [feature](#heron.specifications.context.feature_kind) in its folder's entry file, with
its terms, guidance and scenarios in sibling files the entry includes, as a feature's entry
file does, so a tool can load or leave out each part.
</term>

<example id="specifications_feature_layout" @display="A feature's entry file">
```sparrow
// refunds/index.spar
include(
  "./window.spar",      // refund_window and its requirements
  "./scenarios.spar",
  "./terms.spar",
  "./guidance.spar",
)
```
</example>
