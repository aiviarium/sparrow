<howto id="adopt_a_guide" @display="Adopt or write a guide">
A guide is a set of rules for whoever writes a spec and whoever builds from it, delivered as a
package that declares a fragment. Importing the package adds nothing to your tree; invoking the
fragment where the rules go adopts them, bound to your own actors.

<step id="import_the_guide">
Import the guide's package, as `git+https://github.com/acme/specs//authoring@v0`
for an authoring guide kept there. The import makes the fragment visible and changes nothing else: it doesn't add
a page, a count or a lint.
</step>

<step id="invoke_the_fragment">
Invoke the fragment in the section the rules go in, with your actors as its arguments, as
`authoring.rules(author = actors.author, implementer = actors.implementer)`. The rules it
adds are your tree's own: they take the section's paths, show on its page and count in
your checks and lints. The guide was checked where it's declared, so what your tree reports
at the invocation is only about the invocation, such as an argument that isn't an actor.
</step>

<step id="write_a_guide">
To write a guide of your own, declare a fragment in a package body whose parameters are the
actors its rules bind, each a `Ref(actor)`, and whose body writes the rules with each parameter
where its actor goes. Its `on` names the kinds of body it may be invoked in, `[section]` for a
guide. Put it in a [sealed package](#sparrow.language.core_format.imports.packages.sealed_package), so a tree that adopts it can't change it, and adopters
invoke it as they invoke Heron's.

<example id="guide_fragment" @display="A guide and a spec that adopts it">
```sparrow
import("std/schema@1", "std/spec@3")

writer: actor {{ Writes the spec. }}

house: package(version = "1.0") {
  /// The rules of the house guide, for whoever writes a spec.
  guide(author: Ref(actor)): fragment(on = [section]) {
    one_behaviour: rule(author) {
      should {{ state one behaviour in a rule, and two obligations as two rules }}
    }
  }
}

guide: section {
  house.guide(author = writer)
}
```
</example>
</step>
</howto>
