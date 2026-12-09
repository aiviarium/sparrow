# Versions {#versions}

<rule id="working_build" refs="system.docs_generator">
<must>write `heron generate docs` into `.heron/docs/` under the working directory, with `versions.json` listing the released builds under `.heron/docs/v/<version>/`</must>
</rule>

<term id="docs_loader">
A func of the tree that the [site block](#tools.docs.extending.site_block) names as its
`versions` or `releases`, written in Heron and run when the site is generated, so the data a
static site shows comes from wherever the project keeps it: a file, a branch read with
`run("git", …)`, or a service asked with `request(…)`.
</term>

<rule id="versions_loader" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block) sets `versions` to a func</while>
<must>list in `versions.json` the names of the versions it returns, as `List(Version)` or `List(String)`, in place of the builds under `.heron/docs/v/`</must>
</rule>

<rule id="releases_page" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block) sets `releases` to a func and it returns a release</while>
<must>add a Releases page to the [site pages](#tools.docs.site.site_page): each release in the order returned, its version as a heading linked to its `url`, its `date`, and its `notes` as paragraphs at each blank line, as text</must>
</rule>

<term id="changes_func">
`changes(from, to?)` of `std/site`, which compares the trees at two [entry points](#sparrow.language.core_format.files.entry_point), a file or a
folder's `index.heron` each, a relative one from the project's root and `to` the project's
own tree unless given, and returns a `Change` for each node that differs. A release's
changelog then comes from the spec rather than being written beside it.
</term>

<rule id="changes_compared" refs="sparrow.language.system.interpreter">
<must>compare by [node path](#sparrow.language.core_format.naming.node_path) the named nodes of a kind of both trees, not the standard packages': `added` for one only `to` has, `removed` for one only `from` has</must>
</rule>

<rule id="changes_compared_changed" refs="sparrow.language.system.interpreter">
<must>mark `changed` for one whose kind or own text differs, its declaration less what its compared children declare, with its prose, whitespace aside</must>
<example>rewording `checkout.total` changes it and not `checkout`, adding `returns` adds it and its rules, and raising the package's `version` changes the package</example>
</rule>

<rule id="changes_compared_order" refs="sparrow.language.system.interpreter">
<must>list the changes in that order, then by path</must>
</rule>

<rule id="changes_read" refs="sparrow.language.system.interpreter">
<if>a tree can't be read, isn't allowed by the run's [permissions](#sparrow.language.scripting.permissions), or doesn't check</if>
<must>throw `ChangesError` with the [entry point](#sparrow.language.core_format.files.entry_point) and the reason</must>
</rule>

<rule id="release_changes" refs="system.docs_generator">
<while>a release on the Releases page has `changes`</while>
<must>list them after its notes under Added, Changed and Removed, each by its title linked to its page when the site still has the node, with its path</must>
</rule>

<rule id="loaders_run" refs="system.docs_generator">
<must>run a [docs loader](#tools.docs.versions.docs_loader) with the project's root as its folder and the [permissions](#sparrow.language.scripting.permissions) of its code, from `HERON_ALLOW` and the [permissions file](#sparrow.language.scripting.permissions.permissions_file), asking nothing</must>
<then>a loader of a pulled repository reaches only its own files until the person generating the site allows more</then>
</rule>

<rule id="loaders_own_tree" refs="system.docs_generator">
<if>`versions` or `releases` doesn't name a func of the tree, as a func of a package it imports</if>
<must>report that it doesn't name a func of the tree and generate nothing</must>
</rule>

<rule id="loaders_kept" refs="system.docs_generator">
<must>keep the loaders' result in `.heron/cache/docs-loaders.json` under the project's root once they all succeed</must>
<then>`heron serve` shows the kept result and doesn't run a loader as the tree is edited</then>
</rule>

<rule id="loader_fails" refs="system.docs_generator">
<if>a loader throws or returns something else than its list</if>
<must>use the kept result and warn that the loader failed, or, with none kept, report the failure and generate nothing</must>
</rule>

<rule id="version_switch" refs="system.docs_generator">
<while>`versions.json` lists a released build</while>
<must>offer it in the top bar's version switch, which opens the same page in that build</must>
</rule>

<rule id="released_builds" refs="system.docs_generator">
<when>a version is released</when>
<must>write that version's build under `.heron/docs/v/<version>/`</must>
</rule>
