# Reference {#reference}

The Reference [site area](#tools.docs.site.site_area) holds what a reader looks up rather than reads through: the API
reference, the [schema reference](#tools.docs.reference.schema_reference) and the command-line reference, each written from the
declarations alone, so it can't drift from them.

<term id="schema_package" aliases={["schema package", "schema packages"]}>
A package that declares a kind, an annotation or a flag and that the [schema reference](#tools.docs.reference.schema_reference) lists:
the tree's own, the imported package the site presents as its `subject` or an area is on, and the
packages the [site block](#tools.docs.extending.site_block)'s `schema` names.
</term>

<term id="schema_reference" aliases={["schema reference"]}>
The part of the Reference [site area](#tools.docs.site.site_area) written from the [schema packages](#tools.docs.reference.schema_package): a landing page,
a page for each kind and a page for each annotation.
</term>

<term id="containment_tree" aliases={["containment tree"]}>
What goes inside what, worked out from the kinds' `accept`: at its top what stands at a file's
top, the categories that the nodes at the top of the tree's files join and some kind accepts, or
where there's no such node each category one of its own kinds accepts, then the kinds that aren't accepted by any kind; and below each kind the kinds it accepts, those of a category under the
category's name.
</term>

## Parts {#parts}

<rule id="reference_parts" refs="system.docs_generator">
<must>gather the Reference [site area](#tools.docs.site.site_area)'s navigation in three parts, each under a heading of its own and only where it has a page: `API`, the pages of the service, call, notification and type nodes</must>
<then>the pages of the API reference keep their look and their place in its part, and the link to the [site area](#tools.docs.site.site_area) is titled Reference</then>
</rule>

<rule id="reference_parts_schema" refs="system.docs_generator">
<must>gather `Schema`, the pages of the [schema reference](#tools.docs.reference.schema_reference)</must>
</rule>

<rule id="reference_parts_cli" refs="system.docs_generator">
<must>gather `CLI`, the pages of the tree's commands</must>
</rule>

<rule id="subject_contracts" refs="system.docs_generator">
<while>a [site block](#tools.docs.extending.site_block)'s `subject` names an imported package, or a section of one</while>
<must>read the services, bindings and formats of the API reference from that package's tree, as from the tree's own</must>
<then>a project's docs that import its spec, as Sparrow's do, show every call with its bindings, every facet and every format's CDDL</then>
</rule>

<rule id="commands_in_reference" refs="system.docs_generator">
<must>list a command's page, its subcommands below it, in the `CLI` part, in the order the tree writes them</must>
</rule>

<rule id="commands_in_reference_kept" refs="system.docs_generator">
<must>keep the page of the section, feature or [folder scope](#sparrow.language.core_format.mounts.folder_scope) that holds the commands in the Docs [site area](#tools.docs.site.site_area), linking each of them</must>
</rule>

<rule id="schema_packages_listed" refs="system.docs_generator">
<while>a tree imports `std/schema`, or its [site block](#tools.docs.extending.site_block) sets `schema`, and the block doesn't set `reference` to `false`</while>
<must>write the [schema reference](#tools.docs.reference.schema_reference) for every [schema package](#tools.docs.reference.schema_package), in the `Schema` part: its landing page first, then each package as a group titled with its import name, as `std/spec`, closed unless the page shown is one of its pages</must>
<then>a tree that declares kinds of its own, as a package of interface elements does, gets the same reference as the standard packages</then>
</rule>

<rule id="schema_packages_listed_entries" refs="system.docs_generator">
<must>list its kinds and then its annotations</must>
</rule>

<rule id="schema_packages_listed_order" refs="system.docs_generator">
<must>list the tree's own packages first, then the imported ones `schema` names, the core first, then the standard packages it names that the tree doesn't import</must>
</rule>

<rule id="imported_schema_named" refs="system.docs_generator">
<must>leave out of the [schema reference](#tools.docs.reference.schema_reference) every package the tree imports, the core included, but the one its `subject` names or an area is on, unless the [site block](#tools.docs.extending.site_block)'s `schema` names it</must>
<then>a project that writes its spec with Heron's packages documents its own kinds alone, and a site whose subject is the language itself lists every standard package</then>
<example>a project site that writes its spec with `std/schema`, `std/doc` and `std/site` and sets no `schema` has no `Schema` part in its Reference; Sparrow's site sets `schema = ["std/*"]`</example>
</rule>

<rule id="imported_schema_named_path" refs="system.docs_generator">
<must>name a package by its import path without the major, as `"std/doc"`, or by a prefix ending in `*`, as `"std/*"`</must>
</rule>

<rule id="named_std_loaded" refs="system.docs_generator">
<must>list a standard package that `schema` names at the major the tree imports, and one the tree doesn't import at its newest major, as `std/types@2`, loaded as an import would load it, never at two majors</must>
<then>a [node link](#sparrow.language.markup.links.node_link) to a kind of a named package, as `[service](#types.service)`, leads to its page whether or not the tree imports the package</then>
</rule>

<rule id="schema_files" refs="system.docs_generator">
<must>write the landing page of the [schema reference](#tools.docs.reference.schema_reference) as `_schema.html` and each kind's and annotation's page as `_schema.` and its declaration's path, as `_schema.spec.rule.html` and `_schema.spec.touch.html`, in every lens</must>
<then>a [node link](#sparrow.language.markup.links.node_link) to a kind, an annotation, a flag or a category of a [schema package](#tools.docs.reference.schema_package), as `[rule](#spec.rule)`, leads to its page or its anchor</then>
</rule>

<rule id="schema_files_anchors" refs="system.docs_generator">
<must>give each flag and category its anchor, its declaration's path, on that landing page</must>
</rule>

<rule id="overloads_one_page" refs="system.docs_generator">
<while>a kind of a [schema package](#tools.docs.reference.schema_package) has [overloads](#sparrow.language.schemas.overloads.overload)</while>
<must>give the kind one page, with each of its signatures in the order declared: how a node is written in each, and under Signatures each signature with its docs, its parameters and its fields</must>
<example>`error`'s page shows `error(status: Int, id?: String, status_text?: String)` and `error(extends: Ref(error), status?: Int, id?: String, status_text?: String)`, and lists `@exit` under Annotations and `<warning>`, `<info>` and `<hint>` under Flags in their group `"severity"`, where the tree imports the packages that declare them</example>
</rule>

<rule id="overloads_one_entry" refs="system.docs_generator">
<must>give it one entry in the navigation, the search index and the [containment tree](#tools.docs.reference.containment_tree)</must>
</rule>

<rule id="qualified_annotations" refs="system.docs_generator">
<must>write an annotation of the [schema reference](#tools.docs.reference.schema_reference) by its package's name and its own, as `@scoring.weight` and `@billing.weight` for two packages that both declare `weight`, where another [schema package](#tools.docs.reference.schema_package) declares an annotation of its name too</must>
</rule>

<rule id="qualified_annotations_alone" refs="system.docs_generator">
<must>write it by its name alone otherwise, as `@exit`</must>
</rule>

<rule id="schema_searched" refs="system.docs_generator">
<must>list in the search index every kind, annotation, flag and category of the [schema reference](#tools.docs.reference.schema_reference), each by its name and the first sentence of its docs, as their kind is written: `rule`, `@touch`, `<external>`</must>
</rule>

<rule id="generated_examples" refs="system.docs_generator">
<must>write a kind's example from its declaration alone: a node of the kind with a value for each required parameter and field and a child of each kind it accepts</must>
<then>an example on a kind page always checks clean, and changes when the declaration does</then>
</rule>

<rule id="generated_examples_categories" refs="system.docs_generator">
<must>let the first kind of each category it accepts stand for the category, held in the first kind that accepts it where it stands at no file's top</must>
</rule>

<rule id="generated_examples_text" refs="system.docs_generator">
<must>write each text as the first sentence of the docs of the kind it's in</must>
</rule>

<rule id="generated_examples_references" refs="system.docs_generator">
<must>reference where it checks clean only with a [hard reference](#heron.specifications.layers.references.hard_reference), as a use case with its actor, a node of the first kind its references can name that makes it clean before it</must>
</rule>

<rule id="generated_examples_left_out" refs="system.docs_generator">
<must>leave out each child the checker reports, and the example where it doesn't check clean then</must>
</rule>
