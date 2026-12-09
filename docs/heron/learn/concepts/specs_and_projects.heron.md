<concept id="specs_and_projects" @display="Specs and projects">
A spec says what a system does, as seen from outside: its actors, rules, terms, APIs,
commands and screens. It never says how the code is built, so it can be read, reviewed
and versioned on its own.

A project is code with a path, declared with `std/impl`'s `project`: a unit of the
implementation and the spec nodes it implements. The project at `"."` is the repository
itself, whose `setup` task `heron run setup` runs. The spec never names a project.

They can share a repository or live apart. Apart, the spec is a package, often a
[sealed_package], that the implementation's tree imports at a version, as
[packages](#sparrow.language.core_format.imports.packages) say.
</concept>
