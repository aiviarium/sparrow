# Standard lenses {#standard_lenses}

`std/site` provides four lenses, declared in Heron like any other: `user`, for the developers
who use what a tree describes; `contributor`, for the people who work on the product itself;
`explore`, the whole tree; and `agent`, the whole spec in Markdown for agents. [The standard lenses](#tools.docs.standard_lenses.standard_lens_declarations)
are written out below as a file that declares them; a site chooses among them, and a package overrides one by
declaring a lens of the same name.

<example id="standard_lens_declarations" @display="The standard lenses">
```heron
import("std/grammar@1", "std/site@2", "std/spec@3")

user: lens {
  title = "User"
  default = true
  summarize = [spec.rule]
  hide = [spec.actor, spec.part]
  prefix = ""
}

contributor: lens {
  title = "Contributor"
  prefix = "contributor"
}

explore: lens {
  title = "Explore"
  prefix = "explore"
}

agent: lens {
  title = "Agents"
  format = LensFormat.MARKDOWN
  marks = false
  hide = [site.authored]
  budget = 6000
  prefix = "agents"
}
```
</example>

<rule id="declared_in_heron" refs="system.docs_generator">
<must>read `user`, `contributor`, `explore` and `agent` from their declarations in `std/site`, with the fields the standard lenses give them, and render them by the same rules as any lens</must>
<then>no lens is built into the generator, and an override of `user`, `contributor` or `agent` changes what it shows</then>
</rule>

## User lens {#user_lens}

For a developer who uses the product: the full reference, with the pages written for them
first. Its user is technical: they write against the product, run its commands and use its
tools, so it shows every section, production, example, term, command, error and guidance
in full, and each rule as one line they open when they need it. It leaves out only what's
about building the product: its actors, its parts, the [gaps page](#language.specifications.traceability.gaps_page) and the
[contract coverage](#language.specifications.traceability.contract_coverage).

<rule id="user_shows" refs="system.docs_generator">
<must>render in full, in the `user` lens, every node of the tree but its rules, actors and parts, with the sections their pages as the [site block](#tools.docs.extending.site_block)'s `depth` says, and each diagnostic with its full text</must>
<then>a developer who uses the product finds the form they need by the section that specifies it, with its productions, examples and errors</then>
</rule>

<rule id="user_summarizes" refs="system.docs_generator">
<must>render, in the `user` lens, each rule as a [summary line](#tools.docs.lenses.what_a_lens_shows.summary_line), in the place [rendering](#tools.docs.rendering) gives rules</must>
</rule>

<rule id="user_leaves_out_building" refs="system.docs_generator">
<must_not>render, in the `user` lens, an actor, a part, a [gaps page](#language.specifications.traceability.gaps_page) or a [contract coverage](#language.specifications.traceability.contract_coverage) figure</must_not>
<then>the user's pages hold what a developer who uses the product needs, and what's about building it is in `contributor`</then>
</rule>

<rule id="user_first" refs="system.docs_generator">
<while>a site's `lenses` lists `user`</while>
<must>serve `user` at the site's root, as its `default` says</must>
</rule>

## Contributor lens {#contributor_lens}

For a person who works on the product itself: every requirement in full, with the actors and
parts the rules name, the [gaps page](#language.specifications.traceability.gaps_page) and each feature's [contract coverage](#language.specifications.traceability.contract_coverage). It reads [lens marks](#tools.docs.lenses.lens_mark),
as `explore` doesn't.

<rule id="contributor_shows_all" refs="system.docs_generator">
<must>render every node in full in the `contributor` lens, whatever its kind, with the actors, the parts, the [gaps page](#language.specifications.traceability.gaps_page) and the [contract coverage](#language.specifications.traceability.contract_coverage)</must>
<then>no rule is summed up in one line, and a node the lens leaves out is left out by a [lens mark](#tools.docs.lenses.lens_mark) alone</then>
</rule>

<rule id="contributor_sections" refs="system.docs_generator">
<must>give, in the `contributor` lens, the tree's sections their pages and their places in the navigation as the [site block](#tools.docs.extending.site_block)'s `depth` says, with the prose they contain</must>
</rule>

## Explore lens {#explore_lens}

The whole tree, every node in its place, whatever the [lens marks](#tools.docs.lenses.lens_mark) say: the complete detail,
for agents and for anyone who wants it, and where a link to something every other lens leaves
out opens. [The explore view](#tools.docs.explore)
says how it's rendered.

<rule id="explore_shows_all" refs="system.docs_generator">
<must>render every node of the tree in full in the `explore` lens, whatever its kind and whatever [lens marks](#tools.docs.lenses.lens_mark) it has</must>
</rule>

<rule id="explore_by_name" refs="system.docs_generator">
<must>render every node in full in a lens named `explore` that a tree declares, whatever its lists, and take only its `title`, `entry` and `prefix` from the override</must>
<then>no lens list and no [lens mark](#tools.docs.lenses.lens_mark) can keep a node out of the full view</then>
</rule>

## Agent lens {#agent_lens}

For an agent that builds, changes or reviews what the tree specifies: every requirement of
every [layer](#language.specifications.layers.layer), in full, as the plain Markdown files of the [agent export](#tools.agents.context.agent_export). It reads no
[lens marks](#tools.docs.lenses.lens_mark), since the marks choose pages for the site's
audiences, and it leaves out the [authored pages](#language.markup.authored_pages.authored_page), which retell the spec for people.

<rule id="agent_shows" refs="system.docs_generator">
<must>write, in the `agent` lens, every node of the tree in full but the [authored pages](#language.markup.authored_pages.authored_page), whatever [lens marks](#tools.docs.lenses.lens_mark) it has, as Markdown</must>
<then>a node another lens leaves out by a mark is still in the export, and the tutorials and how-tos aren't</then>
</rule>

<rule id="agent_not_switched" refs="system.docs_generator">
<must_not>list the `agent` lens in the lens switcher, or link a page of the site to it</must_not>
<instead>reach it from `llms.txt` at the site's root, where agents look</instead>
</rule>

<rule id="site_carries_export" refs="system.docs_generator">
<must>write the [agent export](#tools.agents.context.agent_export) into the documentation site, in the folder the `agent` lens's `prefix` names</must>
<then>a published site serves its export beside its lenses, as `agents/INDEX.md`</then>
</rule>

<rule id="llms_txt" refs="system.docs_generator">
<must>write `llms.txt` at the site's root, as the llms.txt convention lays it out, with links that lead into the export's folder</must>
</rule>

<rule id="llms_txt_content" refs="system.docs_generator">
<must>give `llms.txt` the site's title as its heading and the first sentence of the tree's top prose as a quote</must>
<then>a list follows, linking the [agent index](#tools.agents.context.agent_index) first and every [area file](#tools.agents.context.area_file) after it, each with its title</then>
</rule>
