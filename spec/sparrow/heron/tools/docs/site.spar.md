# Site {#site}

A site is a home page, one page per [page node](#tools.docs.site.page_node), and the pages that gather one kind
across the tree, once for each [lens](#tools.docs.lenses.lens_kind) it builds. Every other node shows on the page of its
nearest ancestor that has one, at its own anchor, and a page and an anchor have the same
name in every lens, so a link can switch lens and open the same node.

<term id="page_node">
A node that gets a page of its own: a section or a documented [folder scope](#sparrow.language.core_format.mounts.folder_scope) less than
`depth` levels down, `2` unless the [site block](#tools.docs.extending.site_block) sets it; at any depth, a service, a call, a type
declaration of the tree, a part, a command, a use case, a screen, an
[authored page](#heron.markup.authored_pages.authored_page), and a kind or an annotation of a [schema package](#tools.docs.reference.schema_package).
</term>

<term id="site_area">
A top-level part of the site with its own navigation tree: each [declared area](#tools.docs.site.declared_area), in the
order the [site block](#tools.docs.extending.site_block) writes them; Docs, the top-level pages none of them holds; and
Reference when the tree has a service, a type, a command or a [schema package](#tools.docs.reference.schema_package). Each is
offered as a tab in the top bar, but the areas of an [area group](#tools.docs.site.area_group), offered in its menu, the areas of the [area switcher](#tools.docs.site.area_switcher), and Reference, which is
offered as a link with the [site pages](#tools.docs.site.site_page) at the bottom of every sidebar.
</term>

<term id="declared_area">
`area(node, more…)` in the [site block](#tools.docs.extending.site_block) or in an [area group](#tools.docs.site.area_group), `std/site`'s kind for one or more top-level nodes of the tree that
get a [site area](#tools.docs.site.site_area) of their own, titled with its `title`, else with its first node's [display name](#sparrow.language.core_format.naming.display_name), and marked with the icon its `icon` names, else the one its first node's
`@icon` names, and described in the menus that offer it by its `description`, else by the first sentence of its first
node's prose. Its flag says where an area outside a group is offered: `<tab>`, the default, as a tab in the top
bar, or `<menu>`, in the [area switcher](#tools.docs.site.area_switcher).
</term>

<term id="area_group">
`group(title)` in the [site block](#tools.docs.extending.site_block), `std/site`'s kind for one entry of the top bar that holds the
[declared areas](#tools.docs.site.declared_area) written in it, as Specification holds a site's Language and Tools.
</term>

<term id="area_switcher">
The control at the top of the sidebar, after Fumadocs's product selection, that lists the
[declared areas](#tools.docs.site.declared_area) flagged `<menu>`, each with its icon, its title and its description, and
shows the one the page is in.
</term>

<term id="site_page">
A page of the whole site rather than of one part of the tree: the features page, the
diagnostics page, titled as the errors, the glossary and the [gaps page](#heron.specifications.traceability.gaps_page).
</term>

<rule id="page_files" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block)'s `urls` is `"files"` or unset</while>
<must>write each page of a lens as a file in the lens's folder named by its node's [path](#sparrow.language.core_format.naming.node_path), as `orders.ordering.html`</must>
<then>every link is relative and the site opens from disk</then>
</rule>

<rule id="page_files_gathered" refs="system.docs_generator">
<must>write the lens's home page as `index.html` and its gathered pages as `_features.html`, `_diagnostics.html`, `_glossary.html`, `_gaps.html` and the pages of the [schema reference](#tools.docs.reference.schema_reference)</must>
</rule>

<rule id="page_files_lenses" refs="system.docs_generator">
<must>put the default lens's folder at the site's root and every other lens's folder under its `prefix`, as `contributor/orders.ordering.html`</must>
</rule>

<rule id="page_files_assets" refs="system.docs_generator">
<must>write the assets once, under `_assets/` at the root</must>
</rule>

<rule id="clean_urls" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block)'s `urls` is `"clean"`</while>
<must>write each page but the home page as `index.html` in a folder of the lens's folder named by its node's [path](#sparrow.language.core_format.naming.node_path) without the package it's in, or without the [site block](#tools.docs.extending.site_block)'s `subject` where that is a section and holds it, each name a folder, each `_` as `-`, as `ordering/checkout/index.html`</must>
<then>a site served by a web server has paths without `.html`, links to the flat files keep working, and a site that must open from disk keeps the default `"files"`</then>
<example>`site { urls = "clean" }` links the page of `shop.ordering.checkout` as `ordering/checkout/`</example>
</rule>

<rule id="clean_urls_gathered" refs="system.docs_generator">
<must>write a gathered page by its name, as `features/index.html`, and by the whole path where two pages would share a folder</must>
</rule>

<rule id="clean_urls_gathered_clash" refs="system.docs_generator">
<must>let the pages of the tree's nodes claim their folders first, and keep the `_` of its file name on a gathered page whose first folder a node's page holds, and on every page gathered under the same first name, so the family stays together</must>
<example>a tree with a section `schema` and a Reference part for the schema writes the section at `schema/index.html` and the part at `_schema/index.html`, with its pages under `_schema/`, while `features/` and `glossary/` keep their plain names</example>
</rule>

<rule id="clean_urls_links" refs="system.docs_generator">
<must>link each page by its folder with a trailing slash and no file name, relative to the page linking it</must>
</rule>

<rule id="clean_urls_redirects" refs="system.docs_generator">
<must>write at each page's file name of the `"files"` layout a page that sends the reader to its folder, its anchor kept</must>
</rule>

<rule id="clean_urls_assets" refs="system.docs_generator">
<must>put the assets under `_assets/` at the site's root as in the `"files"` layout</must>
</rule>

<rule id="stale_pages" refs="system.docs_generator">
<must>list the files each run writes in a `.manifest` file of the site's folder, remove the files the previous run's manifest lists that this run doesn't write, and keep every file that manifest doesn't list</must>
<then>a page whose node is gone or moved doesn't leave a stale copy, and files someone else put in the folder stay</then>
</rule>

<rule id="lens_data" refs="system.docs_generator">
<must>write each lens's search index, hover cards and island strings into a `data.js` of the lens's own folder, with only the nodes that lens keeps</must>
<then>searching in a lens finds what that lens shows</then>
</rule>

<rule id="stable_anchors" refs="system.docs_generator">
<must>give a node the same page file name and the same anchor, its [path](#sparrow.language.core_format.naming.node_path), in any lens that keeps it</must>
<then>a link to a node in one lens becomes a link to it in another by changing only the folder</then>
</rule>

<rule id="lens_switch_target" refs="system.docs_generator">
<must>link each entry of the lens switcher to the same page in that lens where it keeps the page, else to the page of the page's nearest ancestor it keeps, else to its home page</must>
</rule>

<rule id="lens_switch_target_anchor" refs="system.docs_generator">
<must>keep the anchor when the target page has it</must>
</rule>

<rule id="page_nodes" refs="system.docs_generator">
<must>give every [page node](#tools.docs.site.page_node) a lens keeps in full a page in that lens, and show every other node the lens keeps on the page of its nearest ancestor that has one</must>
</rule>

<rule id="site_title" refs="system.docs_generator">
<must>title the site with the root project's [display name](#sparrow.language.core_format.naming.display_name), or the entry file's folder when the tree doesn't declare a project</must>
</rule>

<rule id="gathered_pages" refs="system.docs_generator">
<must>gather, in each lens, the terms it keeps on a glossary page, the diagnostics it keeps by code on a diagnostics page and the features it keeps on a features page, each only when the lens keeps one</must>
</rule>

<rule id="gathered_pages_gaps" refs="system.docs_generator">
<must>gather the gaps `heron lint` reports on a [gaps page](#heron.specifications.traceability.gaps_page), as [the gaps](#heron.specifications.traceability.gaps) say</must>
</rule>

<rule id="areas_declared" refs="system.docs_generator">
<must>give each [declared area](#tools.docs.site.declared_area) the pages of its node and of the nodes below it, its node's own page first and the pages below it as the area's top-level entries</must>
<then>a site splits its pages into areas by declaring them, and a tree that declares none gets the Docs and Reference areas alone</then>
</rule>

<rule id="areas_declared_docs" refs="system.docs_generator">
<must>give the Docs area every other top-level page</must>
</rule>

<rule id="areas_declared_lens" refs="system.docs_generator">
<must>leave out of a lens every area without a page in the lens</must>
</rule>

<example id="declared_areas" @display="Areas declared">
```sparrow
import("std/site@2")

@icon("graduation-cap")
learn: section {
  | Pages for people who start with the product.
}

@icon("braces")
language: section {
  | The language, part by part.
}

@icon("package")
store: section {
  | The store's parts and how they're built.
}

site {
  area(learn)
  area<tab>(language)
  area<menu>(store)
}
```
</example>

<rule id="area_of_several_nodes" refs="system.docs_generator">
<while>a [declared area](#tools.docs.site.declared_area) names more than one node</while>
<must>give the area the pages of all of them and of the nodes below them, each node's page a top-level entry of its navigation with the pages below it as its branch, in the tree's order</must>
<then>a site gathers top-level sections into one area, as a protocol's core chapters, without the spec moving them under one node</then>
<example>`area(overview, encoding, session) { title = "Core protocol" }` is one area with three branches</example>
</rule>

<rule id="group_entry" refs="system.docs_generator">
<while>the lens keeps pages in more than one area of an [area group](#tools.docs.site.area_group)</while>
<must>offer the group as one entry of the top bar, in the place of its first area, titled with its `title`, which opens to a menu of its areas in the order written</must>
<then>a site's top bar keeps one entry per group, as Learn, Docs and Specification, whatever the number of areas in each</then>
</rule>

<rule id="group_entry_menu" refs="system.docs_generator">
<must>make each entry a plain link to its area's first page with the area's icon, its title and its description, that works without a script</must>
</rule>

<rule id="group_entry_current" refs="system.docs_generator">
<must>mark the entry and the area the page is in as current</must>
</rule>

<rule id="group_entry_close" refs="system.docs_generator">
<must>close the menu on a click outside it or on Escape</must>
</rule>

<example id="area_groups" @display="Area groups">
```sparrow
import("std/site@2")

@icon("graduation-cap")
learn: section {
  | Pages for people who start with the protocol.
}

guide: section {
  | How to run a server.
}

overview: section {
  | What the protocol is for.
}

encoding: section {
  | How values are written on the wire.
}

@icon("globe")
web: section {
  | The protocol in browsers.
}

site {
  area(learn)
  group("Docs") {
    area(guide)
  }
  group("Specification") {
    area(overview, encoding) {
      title = "Core protocol"
      icon = "layers"
    }
    area(web)
  }
}
```
</example>

<rule id="area_description" refs="system.docs_generator">
<must>describe a [declared area](#tools.docs.site.declared_area) in an [area group](#tools.docs.site.area_group)'s menu and in the [area switcher](#tools.docs.site.area_switcher) by its `description` where it sets one, as written, else by the first sentence of its first node's prose</must>
<then>an area whose first node opens with a sentence about itself, rather than the area, reads right in the menu</then>
<example>`area(overview, encoding, session) { description = "The core protocol: sessions, calls and the wire." }` reads so in the Specification menu, not as the overview's first sentence</example>
</rule>

<rule id="group_of_one" refs="system.docs_generator">
<while>the lens keeps pages in one area of an [area group](#tools.docs.site.area_group) alone</while>
<must>offer that area as a tab titled with the group's `title`</must>
<then>a group named Docs reads as Docs in a lens that keeps one of its areas, and opens a menu in a lens that keeps more</then>
</rule>

<rule id="imported_area" refs="system.docs_generator">
<while>a [declared area](#tools.docs.site.declared_area) names a node of a package the tree imports, or the package itself</while>
<must>document that node and the nodes below it as the tree's own: their pages in the area, the docs tree's links to them resolving to those pages, and their terms on the glossary page</must>
<then>a docs tree kept beside the spec it imports, as `shop/docs/` beside `shop/spec/`, documents the spec without the spec holding a page of its docs, and the rest of an imported package stays out of the site</then>
<example>`import("../spec/")` with `site { area(shop) }` gives the site a Shop area with a page for each of the spec's sections</example>
</rule>

<rule id="site_subject" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block)'s `subject` names a package the tree imports, or a section of one</while>
<must>document that package or section and the nodes below it as the tree's own, the subject's own page being the home page, with their pages no [declared area](#tools.docs.site.declared_area) holds in the Docs area</must>
<then>a docs tree kept beside its spec presents the spec as the site's product, and its own pages, as `learn/`, as areas beside it</then>
<example>`site { subject = shop }` in `shop/docs/` titles the site Shop and lists Shop's features; `site { subject = sparrow.heron }` presents Heron's section of Sparrow's spec the same way</example>
</rule>

<rule id="site_subject_title" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block)'s `subject` names a package the tree imports, or a section of one</while>
<must>title the site with its [display name](#sparrow.language.core_format.naming.display_name)</must>
</rule>

<rule id="site_subject_home" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block)'s `subject` names a package the tree imports, or a section of one</while>
<must>show its prose and intent on the home page</must>
</rule>

<rule id="site_subject_features" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block)'s `subject` names a package the tree imports, or a section of one</while>
<must>gather its features on the features page</must>
</rule>

<rule id="site_subject_export" refs="system.docs_generator">
<while>the [site block](#tools.docs.extending.site_block)'s `subject` names a package the tree imports, or a section of one</while>
<must>start the [agent export](#tools.agents.context.agent_export) at it, with the tree's own nodes after its own</must>
</rule>

<rule id="no_empty_slots" refs="system.docs_generator">
<must_not>show, in a [table](#sparrow.language.markup.components.table), a heading whose cells are empty in every row, or a badge, label or icon slot with nothing in it</must_not>
<instead>leave out the heading with its cells, or the slot, so no page shows space where the tree states nothing</instead>
</rule>

<rule id="reference_link" refs="system.docs_generator">
<while>the site has a Reference [site area](#tools.docs.site.site_area)</while>
<must>offer it as the first entry of the [site pages](#tools.docs.site.site_page)' group at the bottom of every sidebar, linking the Reference's own landing page and marked current on its pages, and not as a tab in the top bar</must>
<then>the top bar's tabs are the areas a reader reads through, and what a reader looks up sits beside the features, errors and glossary</then>
</rule>

<rule id="reference_landing" refs="system.docs_generator">
<while>the site has a Reference [site area](#tools.docs.site.site_area)</while>
<must>give it a page of its own, titled Reference, that opens it in every lens: each of its parts, the API, the [schema](#sparrow.language.schemas.kinds.schema) reference and the commands, under a heading where it has more than one</must>
<then>the Reference link opens an overview of what can be looked up, not the first service's page</then>
</rule>

<rule id="reference_landing_cards" refs="system.docs_generator">
<while>the site has a Reference [site area](#tools.docs.site.site_area)</while>
<must>show each group of a part as a card linking to its first page, with the first sentence of a node's group's prose, or the names of the pages in a gathering group, as Errors or Bindings</must>
</rule>

<rule id="reference_landing_breadcrumb" refs="system.docs_generator">
<while>the site has a Reference [site area](#tools.docs.site.site_area)</while>
<must>link that page from the breadcrumb of every other page of the Reference</must>
</rule>

<rule id="area_order" refs="system.docs_generator">
<must>order the [site areas](#tools.docs.site.site_area) as the [declared areas](#tools.docs.site.declared_area) in the order the [site block](#tools.docs.extending.site_block) writes them, then Docs, then Reference, and make the home page and the [site pages](#tools.docs.site.site_page) part of the first</must>
</rule>

<rule id="pages_follow_tree" refs="system.docs_generator">
<must>render features with their rules, terms with hover cards wherever a term is used, qualities with their metrics, and APIs and types as the [reference screens](#tools.docs.screens) say, all cross-linked</must>
</rule>

<rule id="sentences_from_spec" refs="system.docs_generator">
<must_not>add a sentence of its own to a page</must_not>
<instead>add headings, labels, navigation and values from the [string catalogue](#tools.docs.writing.string_catalogue), and show a kind with no prose as its structure alone</instead>
</rule>
