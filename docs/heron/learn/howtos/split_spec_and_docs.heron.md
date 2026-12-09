<howto id="split_spec_and_docs" @display="Keep a spec and its docs apart">
A spec says what a system does. Its docs site also needs things that aren't part of the
system: a landing page, guides for readers, a list of releases. One repository can contain the
specs of more than one project, with a docs tree beside each spec. Heron reads any
layout, so this one is a suggestion, and the repository's
[examples/split](https://github.com/aiviarium/sparrow/tree/main/heron/examples/split) folder holds
a small version of it. The repository of Sparrow and Heron is laid out this way too: each project's spec is a folder of `spec/` and its docs a folder of `docs/`.

<step id="lay_out_the_repository">
Keep each project's spec as a [sealed package](#sparrow.language.core_format.imports.packages.sealed_package) and its docs as a tree of its own:

```text
shop/spec/index.heron    shop: package(…, sealed = true) { … }
shop/docs/index.heron    the shop's guides, landing page and site block
```

The spec's checks, its [coverage](#heron.language.specifications.traceability.coverage) and its [agent export](#heron.tools.agents.context.agent_export) see only the spec. The pages written
for readers stay out of it.
</step>

<step id="import_the_spec">
In `shop/docs/index.heron`, import the spec's folder and give it an
[area](#heron.tools.docs.site.declared_area) of the site: `import("std/site@1",
"../spec/")` and `site { area(shop) }`. The spec's sections get pages in
that area, and the docs tree's links into the spec, as `[checkout](#shop.checkout)`, open
them, as [imported areas](#heron.tools.docs.site.imported_area) say. An area can also name a part
of the package, as `area(shop.checkout)`, and leave the rest of it out of the site.
</step>

<step id="feed_the_site">
Data that changes between builds, such as the versions and the releases, comes from a
[docs loader](#heron.tools.docs.versions.docs_loader): a func of the docs tree that the [site block](#heron.tools.docs.extending.site_block)
names as `versions = …` or `releases = …`. It reads a JSON file with `read` and
`json.decode`, a branch with `run("git", …)` or a service with `request(…)`. The project
chooses where that data comes from. `heron generate docs` runs it and keeps the result for
`heron serve`.

<tip>A loader runs with [the permissions](#sparrow.language.scripting.permissions) of any task, so
running a program or connecting to a host needs a [grant](#sparrow.language.scripting.permissions.grant): `HERON_ALLOW=run:git,net:api.github.com`
in CI.</tip>
</step>

<step id="list_what_changed">
To list what a release changed, compare two versions of the spec with
[`site.changes`](#heron.tools.docs.versions.changes_func). Check the earlier version out with
`run("git", …)` into a folder from `temp(…)`, then give the release
`changes = site.changes(old, to = "../spec/")`. The Releases page lists
the rules, terms and sections that were added, changed and removed, from the spec itself.
</step>

<step id="build_on_every_change">
Let CI build the site on every push and every bump of a pin in `heron.lock`. The output
is still static files, and the loaders bring in data that changes between builds.
</step>
</howto>
