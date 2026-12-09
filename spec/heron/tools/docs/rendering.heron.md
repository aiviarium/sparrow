# Rendering baseline {#rendering}

Every lens renders by the same baseline, `explore` included: a page reads as text in the
order its author wrote it, its hierarchy comes from headings, [subject groups](#tools.docs.rendering.subject_group) and the
navigation, and structure shows only where the data has it. These rules say how rules,
terms, examples and the nodes around them are placed and drawn on a page.

<term id="small_table">
Data a page would show as a [table](#sparrow.language.markup.components.table) that has one cell per row, or fewer than three rows below
its header.
</term>

<term id="subject_group" aliases={["subject group", "subject groups"]}>
A run of consecutive rules of one section, as a page shows them, that have the same
[subject](#language.specifications.requirements.rule_subject), or that all have none.
Prose, a heading or any node that isn't a rule ends the run.
</term>

<rule id="author_order" refs="system.docs_generator">
<must>render a page's nodes in the order the tree writes them within each section, in every lens, and never move a node by its kind</must>
<then>an example is shown beside what it illustrates, a term beside the rules that use it, and a page reads as its author wrote it</then>
</rule>

<rule id="subject_groups" refs="system.docs_generator">
<must>render each [subject group](#tools.docs.rendering.subject_group) as one bordered block at an anchor of its own, its rules in the order the tree writes them</must>
<then>the rules about one subject read together, and grouping never moves a rule</then>
</rule>

<rule id="group_header" refs="system.docs_generator">
<while>the rules of a [subject group](#tools.docs.rendering.subject_group) have a subject</while>
<must>head the group's block with the subject's [display name](#sparrow.language.core_format.naming.display_name), linked to its page, or to its anchor where it has no page, even for a group of one rule</must>
<example>three rules of the checker in a row show under one header, Checker, that links the checker's entry</example>
</rule>

<rule id="hidden_subject" refs="system.docs_generator">
<while>the lens leaves a [subject group](#tools.docs.rendering.subject_group)'s subject out</while>
<must>render the group without a header, as a group without a subject</must>
<then>a lens never names or links a node it hides</then>
</rule>

<rule id="headless_group" refs="system.docs_generator">
<while>the rules of a [subject group](#tools.docs.rendering.subject_group) have no subject</while>
<must>render the group's block without a header</must>
</rule>

<rule id="rule_text_in_group" refs="system.docs_generator">
<must>render each rule of a [subject group](#tools.docs.rendering.subject_group) as its badges followed by the text of its [strength node](#language.specifications.requirements.rule_strength) as written, or its prose when it has none, without the subject's name or the strength's words</must>
<then>a group names its subject once, and no rule repeats "The checker must"</then>
</rule>

<rule id="rules_in_group" refs="system.docs_generator">
<must>separate consecutive rules of a [subject group](#tools.docs.rendering.subject_group) with a hairline in `border-faint`</must>
<then>the group is the only box around its rules</then>
</rule>

<rule id="strength_badge" refs="system.docs_generator">
<must>show a rule's strength as a badge before its text: `MUST`, `MUST NOT`, `SHOULD`, `SHOULD NOT` or `MAY`</must>
</rule>

<rule id="priority_badge" refs="system.docs_generator">
<while>a rule has a [priority](#language.specifications.priorities.priority) flag</while>
<must>show the flag as a badge after the strength badge: `CRITICAL`, `HIGH`, or a muted `LOW` in `text-faint`</must>
<then>a rule without a flag, of normal [priority](#language.specifications.priorities.priority), doesn't show a second badge</then>
</rule>

<rule id="badges_as_labels" refs="system.docs_generator">
<must>draw a badge as a compact upper-case label from the [string catalogue](#tools.docs.writing.string_catalogue), in the mono at the size of group labels with a 1 px outline</must>
<then>a badge is never an icon or a filled pill</then>
</rule>

<rule id="condition_lines" refs="system.docs_generator">
<must>render each condition of a rule, a `while`, a `when`, an `if` or one another package adds, as a line of its own above the rule's text, in the order the tree writes them</must>
<then>a reader sees when a rule applies before what it asks</then>
</rule>

<rule id="consequence_lines" refs="system.docs_generator">
<must>render a rule's `then`, its `instead` and each of its examples as a line of its own below the rule's text, in the order the tree writes them</must>
</rule>

<rule id="clause_labels" refs="system.docs_generator">
<must>start each condition and consequence line with a label at the size of group labels: its keyword, capitalised, the [display name](#sparrow.language.core_format.naming.display_name) of a condition another package adds, or the [string catalogue](#tools.docs.writing.string_catalogue)'s word for an example</must>
<then>no clause is fused into the rule's text as one paragraph</then>
<example>a rule shows the line "When a refund is requested", then "MUST reject the request", then "Then the customer is told at once"</example>
</rule>

<rule id="formal_parts_on_hover" refs="system.docs_generator">
<must>show a rule's path, its subject, its strength's keyword and the goals, qualities and assumptions it references in a hover card on its anchor, outside the `explore` lens, which shows them on the page</must>
</rule>

<rule id="leading_terms" refs="system.docs_generator">
<while>terms stand one after another before every other node of a section</while>
<must>render them as one compact definition list, each term's word in strong type as a `<dfn>` beside or above its definition, at the term's anchor</must>
<then>a section's vocabulary reads as one list, never as headings or sections of their own</then>
</rule>

<rule id="term_definition" refs="system.docs_generator">
<while>a term stands anywhere else in a section</while>
<must>render it as a compact definition block at the term's anchor: the defined word in strong type as a `<dfn>`, followed by its definition</must>
<then>a reader sees that a paragraph defines a word, never a word in a code pill above a paragraph</then>
</rule>

<rule id="no_term_headings" refs="system.docs_generator">
<must_not>give a term a heading, or gather a section's terms under a heading the tree doesn't write</must_not>
<then>a page shows a Glossary heading where its author writes a section for it, and the site's gathered glossary page is the one generated page of terms</then>
</rule>

<rule id="examples_in_place" refs="system.docs_generator">
<must>render an example that stands outside a rule where the tree writes it, at its anchor, under a short lead, and never move it to the end of its page or section</must>
</rule>

<rule id="example_lead" refs="system.docs_generator">
<must>lead an example with the name `@display` gives it, or else with the [string catalogue](#tools.docs.writing.string_catalogue)'s word for an example and the [display name](#sparrow.language.core_format.naming.display_name) of its first reference, or else with its own name</must>
</rule>

<rule id="example_links" refs="system.docs_generator">
<while>an example references a node and stands neither inside that node nor right after it</while>
<must>show beside that node a link at the size of group labels to the example's anchor, labelled with the [string catalogue](#tools.docs.writing.string_catalogue)'s word for an example</must>
<then>a reader finds a node's example wherever its author wrote it</then>
</rule>

<rule id="gutter_marks" refs="system.docs_generator">
<while>the lens's `kinds` is `ICON`, as it is unless set</while>
<must>show beside each node a page renders inline as a block of its own the icon it shows in the left gutter, level with its first line</must>
<then>a reader tells the nodes a page defines from its descriptive prose at a glance, and the mark doesn't move the text</then>
</rule>

<rule id="gutter_marks_inline" refs="system.docs_generator">
<while>the lens's `kinds` is `ICON`, as it is unless set</while>
<must>show the icon beside a rule, a goal, a term, a scenario, a use case, a transition or a diagnostic, each a node a page renders inline as a block of its own</must>
<example>a rule, a goal, a term, a scenario, a use case, a transition or a diagnostic is such a node</example>
</rule>

<rule id="gutter_marks_style" refs="system.docs_generator">
<must>show it muted, in the [project colour](#tools.docs.design_system.project_colour) on hover, with the node's kind and name as its tooltip and label, and as the link to the node's anchor</must>
</rule>

<rule id="gutter_marks_narrow" refs="system.docs_generator">
<must>show it on a narrow screen before its text</must>
</rule>

<rule id="gutter_marks_heading" refs="system.docs_generator">
<must>show its kind's icon before the name of a defined node that has a heading of its own, such as a [lifecycle](#language.specifications.lifecycles.lifecycle)</must>
</rule>

<rule id="intent_blocks" refs="system.docs_generator">
<must>render a goal and each other intent-layer node as a block marked with its kind's icon, holding its text and its measure</must>
<then>a goal doesn't read as another child page</then>
</rule>

<rule id="goals_not_pages" refs="system.docs_generator">
<must_not>give a goal a page, an entry in the navigation or a place in the previous and next sequence</must_not>
<instead>show it on the page of the area or package it belongs to, the package's goals on its home page</instead>
</rule>

<rule id="tables_for_tabular_data" refs="system.docs_generator">
<must>render as a [table](#sparrow.language.markup.components.table) only data of at least two cells per row and at least three rows below its header, such as the fields of a type, the options of a command or a status matrix</must>
</rule>

<rule id="small_tables_as_lines" refs="system.docs_generator">
<while>data the generator would render as a [table](#sparrow.language.markup.components.table) is a [small table](#tools.docs.rendering.small_table)</while>
<must>render each of its rows as one line, its first cell first and every other cell after its header's label in the [string catalogue](#tools.docs.writing.string_catalogue)</must>
<example>a command with one option shows `--addr` String, default `127.0.0.1:7340` on one line, not a [table](#sparrow.language.markup.components.table) of one row</example>
</rule>

<rule id="authored_tables_kept" refs="system.docs_generator">
<must>render a [table](#sparrow.language.markup.components.table) written in prose as the [table](#sparrow.language.markup.components.table) it is, whatever its size</must>
<then>a [small table](#tools.docs.rendering.small_table) in prose is the author's to fix, as [the guide](#guide.kinds) asks</then>
</rule>

<rule id="lists_stay_lists" refs="system.docs_generator">
<must>render a list written in prose as a list, and a list of nodes, such as a section's terms or a diagnostics index, as a list of entries, never as a [table](#sparrow.language.markup.components.table) or a grid of cards</must>
</rule>

<rule id="diagnostics_compact" refs="system.docs_generator">
<must>list the diagnostics of the diagnostics page as compact entries grouped by code</must>
</rule>

<rule id="diagnostics_compact_one" refs="system.docs_generator">
<must>list a code with one diagnostic as its code and its message on one line with its fix, the first sentence of its prose, under it</must>
</rule>

<rule id="diagnostics_compact_many" refs="system.docs_generator">
<must>list a code with two or more as the code once, with each message and its fix under it</must>
</rule>

<rule id="one_indent" refs="system.docs_generator">
<must>indent a page's content at most one level from the left edge of its text, and show a node's depth by its heading's level and its place in the navigation</must>
</rule>

<rule id="content_width" refs="system.docs_generator">
<must>set every block of a page, prose, rules, callouts, lists, fields, code blocks, [tables](#sparrow.language.markup.components.table), examples and diagrams, to the page's one width, the measure of the type scale of the [design tokens](#tools.docs.design_system.tokens), whatever the page contains</must>
<then>every block of a page shares one left and one right edge, and that width is the same on every page</then>
</rule>

<rule id="content_width_wide" refs="system.docs_generator">
<must>scroll a code block or a [table](#sparrow.language.markup.components.table) wider than that inside its own frame</must>
</rule>

<rule id="content_width_examples" refs="system.docs_generator">
<must>put a call's examples in the right pane, at its width</must>
</rule>

<rule id="no_nested_boxes" refs="system.docs_generator">
<must_not>draw a bordered box inside another, or indent a node's children under the node</must_not>
<then>a [subject group](#tools.docs.rendering.subject_group) is the one box around its rules, and no rule inside it has a box of its own</then>
</rule>
