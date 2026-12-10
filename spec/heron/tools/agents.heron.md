<feature id="agents" @display="Agent projection" refs="tools.tools_agree">
`heron agents` projects a tree onto the files coding agents read: the rules for the whole
repository, a rules file in each project's folder, skills, and the spec as plain Markdown
context. The [projection](#tools.agents.projection) is deterministic. The same tree,
[guidance level](#tools.agents.guidance_level) and projects give the same bytes on every run,
computed offline from the tree alone. Its files are ignored by git, and `heron agents` writes
them again after a clone or a pull. The only committed agent text is a short static
[bootstrap](#tools.agents.bootstrap). It changes with Heron's major version and stays the same
when the spec changes.
[Workflow plans](#tools.workflows.workflow_plan) are written in the same run.

<term id="projection">
The files `heron agents` writes from one tree: the [root rules](#tools.agents.root.root_rules), the
[folder rules](#tools.agents.folders.folder_rules), the [generated skills](#tools.agents.skills.generated_skill),
the [agent export](#tools.agents.context.agent_export) and the [workflow plans](#tools.workflows.workflow_plan).
</term>

<term id="guidance_level">
One of `minimal`, `standard`, `strict` and `max`, in that order, named on the command line as
`--level minimal` and in the tree as `Guidance.strict`: how much of the spec an output contains.
</term>

<term id="bootstrap">
The committed agent text `heron agents` writes: the [managed blocks](#tools.agents.manifest.managed_block)
of the root `AGENTS.md` and `CLAUDE.md`, and the entries of the agents' configuration files.
Its content never depends on the tree's nodes.
</term>

<section id="model" @display="Model">
The [projection](#tools.agents.projection) reads the tree and nothing else. Heron groups and
orders what the tree says. It never writes prose the tree doesn't hold. A spec never names a folder, as
[usage modes](#modes) require. Folders come from the `std/impl` projects, which map the
implementation's folders up to the spec.

<rule id="sources" refs="sparrow.language.system.generator">
<must>compute the [projection](#tools.agents.projection) from the checked tree, the [guidance level](#tools.agents.guidance_level), the tree's `std/impl` projects and its [check tasks](#sparrow.language.scripting.tasks.checks.check_task) alone</must>
<then>a project contributes its `path`, `implements` and `paths`, and a node contributes its kind, its place in the tree and its [priority](#language.specifications.priorities.priority)</then>
</rule>

<rule id="deterministic" refs="sparrow.language.system.generator">
<must>write the same bytes for the same inputs on every run and every machine, with `\n` line ends</must>
<then>an unchanged output isn't rewritten</then>
</rule>

<rule id="no_model" refs="sparrow.language.system.generator">
<must_not>call a language model or open a network connection while it computes the [projection](#tools.agents.projection)</must_not>
<instead>group and order the tree's own text, by project, by feature or by subject</instead>
</rule>

<rule id="tree_text_only" refs="sparrow.language.system.generator">
<must_not>write a sentence the tree doesn't hold</must_not>
<instead>write the tree's text and the fixed lines this page gives</instead>
</rule>

<rule id="order" refs="sparrow.language.system.generator">
<must>order the nodes of every output by [priority](#language.specifications.priorities.priority), from critical to low, then by tree order</must>
</rule>

<rule id="folders_from_projects" refs="sparrow.language.system.generator">
<must>place an output in a project's folder only for the nodes that project's `implements` names</must>
<then>a node outside every project's `implements` appears in the [root rules](#tools.agents.root.root_rules) alone</then>
</rule>

<rule id="one_run" refs="sparrow.language.system.generator">
<must>compute every output in memory and write all of them in one run</must>
<then>a second run with nothing changed doesn't write</then>
</rule>
</section>

<section id="running" @display="Running it">
A run writes the [generated files](#tools.agents.manifest.generated_file) without asking, since they
aren't source. A diff and a question come only before a change to a committed file.

<rule id="generated_written" refs="sparrow.language.system.generator">
<must>write each changed [generated file](#tools.agents.manifest.generated_file) without asking, and print `wrote <n> generated files` once</must>
</rule>

<rule id="diff_then_apply" refs="sparrow.language.system.generator">
<when>a [managed entry](#tools.agents.manifest.managed_entry) would change</when>
<must>print a unified diff of each such file, headed `--- a/<path>` and `+++ b/<path>`, before it writes</must>
</rule>

<rule id="ask_in_terminal" refs="sparrow.language.system.generator">
<while>standard input is a terminal and `--yes` isn't given</while>
<must>ask `Apply these changes? [y/N]` before it changes a [managed entry](#tools.agents.manifest.managed_entry), and change them only on yes</must>
</rule>

<rule id="no_terminal_no_write" refs="sparrow.language.system.generator">
<while>standard input isn't a terminal and `--yes` isn't given</while>
<must>leave every [managed entry](#tools.agents.manifest.managed_entry) unchanged and exit 1 when one would change</must>
<then>the [generated files](#tools.agents.manifest.generated_file) are still written</then>
</rule>

<rule id="check_mode" refs="sparrow.language.system.generator">
<while>`--check` is given</while>
<must>leave every file unchanged, and exit 1 when an output or the [ignore section](#tools.agents.manifest.ignore_section) would change</must>
<then>it prints the diff of each [managed entry](#tools.agents.manifest.managed_entry) and the path of each [generated file](#tools.agents.manifest.generated_file) that would change</then>
</rule>

<rule id="up_to_date" refs="sparrow.language.system.generator">
<while>no output would change</while>
<must>print `up to date` and exit 0</must>
</rule>

<rule id="agent_choice" refs="sparrow.language.system.generator">
<must>choose the agents from `--agent`, else the [manifest](#tools.agents.manifest.agents_manifest), else a terminal prompt, else the detected ones, else `claude,codex`</must>
<then>`--agent` takes a comma-separated list of `claude`, `codex`, `cursor` and `opencode`, and the choice is saved in the manifest</then>
</rule>

<rule id="agent_prompt" refs="sparrow.language.system.generator">
<when>it prompts for the agents</when>
<must>list the four [agent targets](#tools.agents.targets.agent_target) with the detected ones chosen</must>
<then>it detects an agent by `.claude/`, `.codex/`, `.cursor/`, `opencode.json` or `.opencode/`</then>
</rule>

<rule id="level_choice" refs="sparrow.language.system.generator">
<must>save the `--level` it was given in the [manifest](#tools.agents.manifest.agents_manifest), and use the saved one when `--level` isn't given</must>
</rule>

<rule id="pack_choice" refs="sparrow.language.system.generator">
<must>save the ids `--pack` names, comma-separated, in the [manifest](#tools.agents.manifest.agents_manifest), and write the saved packs when `--pack` isn't given</must>
<then>an empty `--pack ""` clears the saved packs</then>
</rule>

<rule id="unknown_pack" refs="sparrow.language.system.generator">
<if>an id `--pack` names is no node of the tree</if>
<must>exit 2 with `no node <id> in the tree`, without writing</must>
</rule>

<rule id="tracked_warning" refs="sparrow.language.system.generator">
<if>git tracks a [generated file](#tools.agents.manifest.generated_file)</if>
<should>warn under `agents-tracked` with `<path> is generated; untrack it with git rm --cached <path>`</should>
<then>without git on the path it doesn't warn</then>
</rule>
</section>

<section id="levels" @display="Guidance levels">
The [table](#sparrow.language.markup.components.table) says what each
[guidance level](#tools.agents.guidance_level) holds. Its rows apply to the
[folder rules](#tools.agents.folders.folder_rules) and the [generated skills](#tools.agents.skills.generated_skill).
Purpose, procedure, verify, references and the escalation line apply to skills alone. The
[root rules](#tools.agents.root.root_rules) hold rules at a fixed priority, and the level sets their
length.

| Section             | minimal        | standard         | strict                    | max                                                                                 |
| ------------------- | -------------- | ---------------- | ------------------------- | ----------------------------------------------------------------------------------- |
| Purpose             | yes            | yes              | yes                       | yes                                                                                 |
| Goals and qualities | critical, high | at least normal  | at least normal           | all                                                                                 |
| Rules not enforced  | critical, high | at least normal  | at least normal           | all                                                                                 |
| [Enforced rules](#language.specifications.priorities.enforced_rule) | no             | no               | no                        | listed with their [check tasks](#sparrow.language.scripting.tasks.checks.check_task)        |
| Rationale lines     | no             | no               | yes                       | yes                                                                                 |
| Rule examples       | no             | no               | no                        | yes                                                                                 |
| Guidance nodes      | no             | at least normal  | at least normal           | all                                                                                 |
| Procedure           | no             | no               | yes                       | yes                                                                                 |
| Verify              | no             | "Done when" list | gates after the procedure | gates                                                                               |
| References          | yes            | yes              | yes                       | yes                                                                                 |
| Escalation line     | to standard    | to strict        | to max                    | no                                                                                  |
| [Root rules](#tools.agents.root.root_rules) length   | 40 lines       | 80 lines         | 160 lines                 | no limit                                                                            |

<rule id="level_minimal" refs="sparrow.language.system.generator">
<while>the level is `minimal`</while>
<must>write the purpose, the references and a line to the next level, with the goals, qualities and rules of critical and high [priority](#language.specifications.priorities.priority)</must>
</rule>

<rule id="level_standard" refs="sparrow.language.system.generator">
<while>the level is `standard`</while>
<must>add the goals, qualities, rules and guidance of at least normal [priority](#language.specifications.priorities.priority), and a `## Done when` list of the verify gates</must>
</rule>

<rule id="level_strict" refs="sparrow.language.system.generator">
<while>the level is `strict`</while>
<must>add each rule's rationale, the procedure, and the verify gates after the procedure, headed `## Gates`</must>
</rule>

<rule id="level_max" refs="sparrow.language.system.generator">
<while>the level is `max`</while>
<must>add every goal, quality, rule and guidance of low [priority](#language.specifications.priorities.priority), and each rule's examples</must>
</rule>

<rule id="enforced_below_max" refs="sparrow.language.system.generator">
<while>the level is below `max`</while>
<must_not>write an [enforced rule](#language.specifications.priorities.enforced_rule) in any output</must_not>
<instead>the agent runs the [check task](#sparrow.language.scripting.tasks.checks.check_task) that enforces it</instead>
</rule>

<rule id="enforced_at_max" refs="sparrow.language.system.generator">
<while>the level is `max`</while>
<must>write each [enforced rule](#language.specifications.priorities.enforced_rule) with `heron run <path>` for each [check task](#sparrow.language.scripting.tasks.checks.check_task) that names it</must>
</rule>

<rule id="level_order" refs="sparrow.language.system.generator">
<must>take the level from `--level`, else the [manifest](#tools.agents.manifest.agents_manifest), else the `level` of the `skill` node being written, else the tree's `skills.level`, else `standard`</must>
</rule>
</section>

<section id="root" @display="Root rules">
<term id="root_rules" @display="root rules">
The file `.agents/AGENTS.md`, which an agent reads first: what the product is, the project
map, the commands and the rules that apply to the whole repository.
</term>

<rule id="root_file" refs="sparrow.language.system.generator">
<must>write the [root rules](#tools.agents.root.root_rules) to `.agents/AGENTS.md`, starting with the [generated header](#tools.agents.skills.generated_header)</must>
</rule>

<rule id="root_layout" refs="sparrow.language.system.generator">
<must>write, in this order, the product line, the spec line, `## Projects`, `## Commands` and `## Rules`, leaving out an empty part</must>
</rule>

<rule id="product_line" refs="sparrow.language.system.generator">
<must>write the first sentence of the root's prose as the product line</must>
</rule>

<rule id="spec_line" refs="sparrow.language.system.generator">
<while>the tree has a spec node</while>
<must>write the line `The spec is the source of truth: <entry>. Find and read it with the heron MCP tools (search, read, impact) or heron query; check it with heron check.`</must>
</rule>

<rule id="project_map" refs="sparrow.language.system.generator">
<must>write one list item per `std/impl` project in tree order, with its path, its display name, the [stable ids](#tools.agents.context.stable_id) of what it implements, and `heron run <path>` for each of its check tasks</must>
<example>`` - `services/payments`: Payments service. Implements `payments`. Checks: `heron run payments_svc.callers_pass`. ``</example>
</rule>

<rule id="moved_folder_link" refs="sparrow.language.system.generator">
<when>a project's [folder rules](#tools.agents.folders.folder_rules) are written under `.agents/projects/`</when>
<must>end that project's item with `Rules: .agents/projects/<project>.md`</must>
</rule>

<rule id="commands" refs="sparrow.language.system.generator">
<must>list under `## Commands` each task flagged `<command>` as `heron run <path>`, followed by the first line of its `///` text</must>
</rule>

<rule id="repo_wide_rules" refs="sparrow.language.system.generator">
<must>write under `## Rules` the critical and high rules of the nodes outside every project's `implements`, of the nodes more than one project implements, and of the nodes the [root project](#language.std.impl.root_project) implements</must>
<then>a rule one project alone implements is in that project's [folder rules](#tools.agents.folders.folder_rules) instead</then>
</rule>

<rule id="rule_line" refs="sparrow.language.system.generator">
<must>write a rule as one line, as the [agent export](#tools.agents.context.agent_export) writes its sentence, ending with its [stable id](#tools.agents.context.stable_id) in backticks</must>
<then>an agent finds the rule in the spec from that id</then>
</rule>

<rule id="root_budget" refs="sparrow.language.system.generator">
<must>keep the [root rules](#tools.agents.root.root_rules) within the length the [levels](#tools.agents.levels) give for the level</must>
</rule>

<rule id="root_overflow" refs="sparrow.language.system.generator">
<when>the rules don't fit the length</when>
<must>drop rules from the end of the priority order, and end the file with `<n> more rules apply; find them with heron query or the heron MCP tools.`</must>
</rule>
</section>

<section id="folders" @display="Folder rules">
<term id="folder_rules" @display="folder rules">
The `AGENTS.md` that `heron agents` writes in the folder of a `std/impl` project: the rules of
the spec nodes the project implements, and the check tasks that prove them.
</term>

<rule id="folder_file" refs="sparrow.language.system.generator">
<must>write [folder rules](#tools.agents.folders.folder_rules) to `<path>/AGENTS.md` for each `std/impl` project with a non-empty `implements`, where `<path>` is the project's `path`</must>
<then>the [root project](#language.std.impl.root_project) and an [external project](#language.std.impl.external_project) get none</then>
</rule>

<rule id="folder_layout" refs="sparrow.language.system.generator">
<must>write the [generated header](#tools.agents.skills.generated_header), the project's display name as a heading, then `## Goals`, `## Rules`, `## Guidance` and `## Gates`, leaving out an empty part</must>
</rule>

<rule id="folder_lead" refs="sparrow.language.system.generator">
<must>write under the heading the line `Rules for <path>. Read .agents/AGENTS.md for the whole repository.`</must>
</rule>

<rule id="folder_scope" refs="sparrow.language.system.generator">
<must>hold the goals, qualities, rules and guidance of the subtrees the project's `implements` names, as the [levels](#tools.agents.levels) give them for the level</must>
</rule>

<rule id="folder_paths" refs="sparrow.language.system.generator">
<while>the project's `paths` narrows a subtree to a file pattern</while>
<must>write the nodes of that subtree under a heading of its display name and the pattern, after the other parts</must>
<example>`## Refunds (src/refunds/**)`</example>
</rule>

<rule id="folder_gates" refs="sparrow.language.system.generator">
<must>list under `## Gates` each of the project's check tasks as `heron run <path>`, followed by the first line of its `///` text</must>
</rule>

<rule id="folder_budget" refs="sparrow.language.system.generator">
<must>keep [folder rules](#tools.agents.folders.folder_rules) within the length the [levels](#tools.agents.levels) give the [root rules](#tools.agents.root.root_rules), cutting them the same way</must>
</rule>

<rule id="folder_taken" refs="sparrow.language.system.generator">
<when>`<path>/AGENTS.md` exists and the [manifest](#tools.agents.manifest.agents_manifest) doesn't name it</when>
<must>leave it unchanged and write the [folder rules](#tools.agents.folders.folder_rules) to `.agents/projects/<project>.md`, where `<project>` is the project's [node path](#sparrow.language.core_format.naming.node_path)</must>
</rule>

<rule id="folder_taken_warning" refs="sparrow.language.system.generator">
<when>it leaves a hand-written `AGENTS.md` in a project's folder</when>
<must>warn under `agents-folder-taken` with `<path>/AGENTS.md wasn't written by heron agents; the folder rules are in .agents/projects/<project>.md`</must>
</rule>
</section>

<section id="skills" @display="Skills">
Every feature a project implements gets an [implicit skill](#tools.agents.skills.implicit_skill), with
no `skill` node needed, and so does every critical or high feature. A `skill` or `workflow`
node of [std/agents](#language.std.agents) adds a skill for a task the features don't describe.
The [generated header](#tools.agents.skills.generated_header) reads:

```text
<!-- Generated by heron from <package>@<version> at level <level>; regenerate with heron agents, don't edit. -->
```

<term id="generated_skill" @display="generated skill">
The folder `<out>/<name>/` holding a `SKILL.md` and its reference files, written for an
[implicit skill](#tools.agents.skills.implicit_skill) or a `skill` node. It's a
[generated file](#tools.agents.manifest.generated_file) of the [projection](#tools.agents.projection).
</term>

<term id="implicit_skill" @display="implicit skill">
A [generated skill](#tools.agents.skills.generated_skill) of a feature, written without a `skill`
node because a project implements the feature or because the feature has a high
[priority](#language.specifications.priorities.priority).
</term>

<term id="generated_header" @display="generated header">
The first line of each generated Markdown file but those of the
[agent export](#tools.agents.context.agent_export), which names what wrote it and says not to edit it.
</term>

<term id="escalation_file">
A `references/<level>.md` file of a [generated skill](#tools.agents.skills.generated_skill) with only
what one [guidance level](#tools.agents.guidance_level) adds over the one below it. An agent
that is stuck reads the next level without the whole skill being written again.
</term>

<term id="run_skill">
The folder `<out>/run-<name>/` written for one `workflow` node, holding a `SKILL.md` an agent
follows to run the workflow. It has no [guidance level](#tools.agents.guidance_level) and no
reference files.
</term>

<rule id="header_line" refs="sparrow.language.system.generator">
<must>write the [generated header](#tools.agents.skills.generated_header) as the line above</must>
<then>`from <package>@<version>` is left out for a tree without a package, and ` at level <level>` for a [run skill](#tools.agents.skills.run_skill)</then>
</rule>

<rule id="skills_folder" refs="sparrow.language.system.generator">
<must>write each [generated skill](#tools.agents.skills.generated_skill) to `<out>/<name>/SKILL.md`, where `<out>` is the tree's `skills.out`, else `.agents/skills`</must>
</rule>

<rule id="implicit_for_projects" refs="sparrow.language.system.generator">
<must>write an [implicit skill](#tools.agents.skills.implicit_skill) for each feature that a project's `implements` names directly</must>
</rule>

<rule id="implicit_for_priority" refs="sparrow.language.system.generator">
<must>write an [implicit skill](#tools.agents.skills.implicit_skill) for each feature of critical or high [priority](#language.specifications.priorities.priority)</must>
</rule>

<rule id="implicit_name" refs="sparrow.language.system.generator">
<must>name an [implicit skill](#tools.agents.skills.implicit_skill) by its feature's [stable id](#tools.agents.context.stable_id), with `.` and `_` turned into `-`</must>
<example>`payments.refunds` becomes `payments-refunds`</example>
</rule>

<rule id="implicit_name_length" refs="sparrow.language.system.generator">
<when>an implicit skill's name is longer than 64 characters</when>
<must>drop its leading segments until it fits</must>
<then>of two [implicit skills](#tools.agents.skills.implicit_skill) with one name, the first in tree order is written, with a warning under `skill-name-taken`</then>
</rule>

<rule id="implicit_description" refs="sparrow.language.system.generator">
<must>describe an [implicit skill](#tools.agents.skills.implicit_skill) as its feature's first prose sentence, then ` Use when changing <display name>.`</must>
</rule>

<rule id="implicit_scope" refs="sparrow.language.system.generator">
<must>collect an implicit skill's scope as a `skill` node that references its feature alone collects it</must>
<then>its gates are the [check tasks](#sparrow.language.scripting.tasks.checks.check_task) that name the feature or a rule of it</then>
</rule>

<rule id="explicit_skills" refs="sparrow.language.system.generator">
<must>write a [generated skill](#tools.agents.skills.generated_skill) for each `skill` node, with the scope [std/agents](#language.std.agents) gives it</must>
<then>it replaces an [implicit skill](#tools.agents.skills.implicit_skill) of the same name</then>
</rule>

<rule id="skill_md_layout" refs="sparrow.language.system.generator">
<must>write `SKILL.md` as frontmatter `name` and `description`, the [generated header](#tools.agents.skills.generated_header), and a purpose paragraph without a heading</must>
<then>the sections `## Goals`, `## Rules`, `## Guidance`, `## Terms`, `## Procedure`, `## Done when` or `## Gates`, and `## References` follow, in that order, leaving out an empty one</then>
</rule>

<rule id="skill_terms" refs="sparrow.language.system.generator">
<must>list under `## Terms` each term the skill's scope links, once, with the first sentence of its definition</must>
</rule>

<rule id="rules_heading" refs="sparrow.language.system.generator">
<while>the level is `strict` or `max`</while>
<must>head the rules `## Rules, in order (a higher one wins)`</must>
</rule>

<rule id="description" refs="sparrow.language.system.generator">
<must>write an explicit skill's description as its purpose's first paragraph, then `Use when ` and the triggers joined by `; `, ending with a full stop</must>
</rule>

<rule id="description_length" refs="sparrow.language.system.generator">
<if>a skill's description is longer than 1024 characters, the Agent Skills limit</if>
<must>exit 1 naming the skill</must>
<then>a description longer than 500 characters gets a warning</then>
</rule>

<rule id="reference_packs" refs="sparrow.language.system.generator">
<must>write the [context pack](#tools.agents.context.context_pack) of each feature, part or section in the scope's references to `references/<stable id>.md`, and list it under `## References`</must>
<then>a reference of another kind doesn't get a file</then>
</rule>

<rule id="escalation_files" refs="sparrow.language.system.generator">
<must>write an [escalation file](#tools.agents.skills.escalation_file) `references/<level>.md` for each level above the skill's own, with only what that level adds</must>
</rule>

<rule id="escalation_line" refs="sparrow.language.system.generator">
<while>the level is below `max`</while>
<must>end `SKILL.md` with `Stuck, or this task failed before: read references/<next>.md.`, naming the next level</must>
</rule>

<rule id="hand_written_skill" refs="sparrow.language.system.generator">
<when>a folder `<out>/<name>` exists and the [manifest](#tools.agents.manifest.agents_manifest) doesn't name a file in it</when>
<must>leave the folder alone and skip that skill, warning under `agents-skill-taken` with `<dir> wasn't generated; rename the skill or move the folder`</must>
</rule>

<rule id="size_warning" refs="sparrow.language.system.generator">
<while>a `SKILL.md` is longer than 5000 [approximate tokens](#tools.agents.context.approximate_tokens)</while>
<must>print a warning to standard error and write it anyway</must>
</rule>

<rule id="conflict_resolution" refs="sparrow.language.system.generator">
<must>keep the higher [priority](#language.specifications.priorities.priority) rule of two conflicting rules in one skill's scope, and drop the other</must>
<then>at equal priority it keeps both and warns, naming both ids</then>
</rule>

<rule id="gate_commands" refs="sparrow.language.system.generator">
<must>write each verify gate as `heron run <path>` for each task it names, followed by its prose</must>
<then>an agent proves a gate with the task runner, never with a shell line copied into the skill</then>
</rule>

<rule id="skill_restates_check" refs="sparrow.language.system.generator">
<if>a rule in a `skill` node's own body is named by a [check task](#sparrow.language.scripting.tasks.checks.check_task)</if>
<should>warn under `skill-restates-check` with `rule <id> is checked by <task>; the check already holds it, drop the rule from the skill`</should>
<then>a rule a skill only references isn't flagged</then>
</rule>

<rule id="skill_conflict" refs="sparrow.language.system.generator">
<if>generation drops one of two rules in one skill's scope</if>
<should>warn under `skill-conflict` with `rules <a> and <b> conflict in skill <name>; <dropped> is left out of the generated skill`</should>
<then>the warning uses the conflict detection generation uses, never a copy</then>
</rule>

<rule id="from_packages" refs="sparrow.language.system.generator">
<must>also write the skills and workflows of each imported package that `skills.from` names, with the [generated header](#tools.agents.skills.generated_header) naming that package and version</must>
<then>a name clash with the tree's own skill or workflow is an error naming both</then>
</rule>

<rule id="skills_export_op" refs="system.server">
<must>answer `skills_export` with the [generated skills](#tools.agents.skills.generated_skill) `heron agents` writes, their paths relative to `<out>`</must>
<then>`level` and `skill` choose as `--level` and a skill's name do</then>
</rule>

<rule id="run_skill_written" refs="sparrow.language.system.generator">
<must>write a [run skill](#tools.agents.skills.run_skill) `run-<name>/SKILL.md` for each `workflow` node, where `<name>` is the workflow's name</must>
<then>a folder `run-<name>` that a skill named `run_<name>` also writes is an error naming both</then>
</rule>

<rule id="run_skill_layout" refs="sparrow.language.system.generator">
<must>write a [run skill](#tools.agents.skills.run_skill) as frontmatter `name: run-<name>` and the plan's description, the [generated header](#tools.agents.skills.generated_header), the workflow's purpose without a heading, then `## Roles` and `## Steps`</must>
<then>an empty section is left out</then>
</rule>

<rule id="run_skill_roles" refs="sparrow.language.system.generator">
<must>write one line per role in plan order, with its id and its text, and `use the <skill> skill` when it has one</must>
</rule>

<rule id="run_skill_steps" refs="sparrow.language.system.generator">
<must>write one numbered item per step in plan order, with its waits, inputs and outputs, and each verify gate as `Done when: <commands>: <text>`</must>
<then>each command is `heron run <path>` of a task the gate names</then>
</rule>

<rule id="run_skill_gates" refs="sparrow.language.system.generator">
<must>write a gate as `**Stop.** Ask the person to approve: <text>. Continue only after they approve.`</must>
</rule>

<rule id="run_skill_end" refs="sparrow.language.system.generator">
<must>end a [run skill](#tools.agents.skills.run_skill) with `Report each step as "step <id>: done" or "step <id>: failed: <why>" when it ends.`</must>
</rule>

<example id="skills_example" @display="Projects, a skill and what they write">
The spec, in `spec/refunds.heron`:

```heron
import("std/spec@3")

refunds: feature {
  | Customers refund a captured payment themselves.

  late_rejected: rule<high> {
    if {{ a refund arrives more than 30 days after capture }}
    must {{ reject the request }}
  }
}
```

The implementation tree, in `index.heron`, maps a folder up to the spec and declares the skill:

```heron
import("std/agents@2", "std/impl@1", "./spec/")

payments_svc: project("./payments") {
  implements = [refunds]

  callers_pass: task<check>(refunds) do {
    process.run("go", ["test", "./payments/..."])
  }
}

change_interface: skill(refunds, level = Guidance.strict) {
  | Change the refunds interface without breaking a caller.

  interface_is_the_one: trigger {{ changing the refunds interface }}

  steps: procedure {{
    1. Read the interface and its callers.
    2. Change the interface, then its callers.
  }}

  tests_pass: verify(payments_svc.callers_pass) {{ the callers' tests pass }}
}
```

`heron agents` writes `.agents/AGENTS.md` with `payments` in its project map,
`payments/AGENTS.md` with `late_rejected` and the gate `heron run payments_svc.callers_pass`,
the [implicit skill](#tools.agents.skills.implicit_skill) `.agents/skills/refunds/`, and
`.agents/skills/change-interface/` with the [escalation file](#tools.agents.skills.escalation_file)
`references/max.md`. Git ignores these files.
</example>
</section>

<section id="context" @display="Context">
The [agent export](#tools.agents.context.agent_export) is the tree written for agents to read: a small
index an agent loads first and one file per area it opens when the task leads there. It's
the standard [`agent` lens](#tools.docs.standard_lenses.agent_lens) in Markdown, so it shows
what the site's pages show, with the same lists and marks. A package changes it by declaring a
lens of that name. The export leaves out page chrome, diagrams and scripts. It gives every
requirement its full id where a search finds it, and says the same thing in the same place in
every file.

<term id="agent_export" aliases={["agent export"]}>
The Markdown files the [`agent` lens](#tools.docs.standard_lenses.agent_lens) writes of a tree:
its [agent index](#tools.agents.context.agent_index), one [area file](#tools.agents.context.area_file) per area
and the [context packs](#tools.agents.context.context_pack) asked for.
</term>

<term id="area_file" aliases={["area file"]}>
One Markdown file of the [agent export](#tools.agents.context.agent_export): the nodes of one feature,
section, [folder scope](#sparrow.language.core_format.mounts.folder_scope), command or service, or one
part of them, ordered by [layer](#language.specifications.layers.layer).
</term>

<term id="agent_index" aliases={["agent index"]}>
`INDEX.md`, the file of the [agent export](#tools.agents.context.agent_export) an agent reads first:
what the product is, how to read the files and a map of them.
</term>

<term id="stable_id" aliases={["stable id"]}>
A node's [path](#sparrow.language.core_format.naming.node_path) inside its package, as
`sparrow.language.apis.grpc.numbering.unique_numbers`, or its path in the tree for a node of no
package. The export uses it in the node's heading, as its file's name and in every link to it.
</term>

<term id="approximate_tokens" aliases={["approximate tokens"]}>
The size of a file in tokens as the export counts it: its length in bytes divided by four,
rounded up.
</term>

<term id="size_budget" aliases={["size budget"]}>
The [approximate tokens](#tools.agents.context.approximate_tokens) an
[area file](#tools.agents.context.area_file) may hold: the lens's `budget`, `6000` unless it sets one,
small enough for an agent to read the file whole in one step.
</term>

<term id="context_pack" aliases={["context pack"]}>
One Markdown file of one subtree, written on request beside the
[agent export](#tools.agents.context.agent_export): the subtree in full and the surface of what it
links, for a task that needs that part alone.
</term>

<rule id="context_folder" refs="sparrow.language.system.generator">
<must>write the [agent export](#tools.agents.context.agent_export) to `.agents/context/`</must>
<then>the docs site contains the same export, as the [agent lens](#tools.docs.standard_lenses.agent_lens) says</then>
</rule>

<rule id="export_lens" refs="system.docs_generator">
<must>write the [agent export](#tools.agents.context.agent_export) through the lens named `agent` in scope, keeping, summing up and leaving out each node as [what a lens shows](#tools.docs.lenses.what_a_lens_shows) says</must>
<then>a tree that declares its own `agent` lens changes what agents read</then>
</rule>

<rule id="export_files" refs="system.docs_generator">
<must>write the [agent index](#tools.agents.context.agent_index) and an [area file](#tools.agents.context.area_file) for each area the lens keeps something of, all in one folder</must>
<then>the areas are each feature, command and service, and each section and [folder scope](#sparrow.language.core_format.mounts.folder_scope) less than the lens's `depth` levels down</then>
</rule>

<rule id="export_depth" refs="system.docs_generator">
<while>the lens sets no `depth`</while>
<must>use the site block's `depth`</must>
</rule>

<rule id="file_names" refs="system.docs_generator">
<must>name an [area file](#tools.agents.context.area_file) by its node's [stable id](#tools.agents.context.stable_id) and `.md`, as `sparrow.language.apis.grpc.md`</must>
<then>an agent and a link can rely on a file's path from one version to the next</then>
</rule>

<rule id="root_file_name" refs="system.docs_generator">
<must>write the nodes at the top of the tree, outside every area, in `_root.md`</must>
</rule>

<rule id="schema_files" refs="system.docs_generator">
<must>write an [area file](#tools.agents.context.area_file) for each [schema package](#tools.docs.reference.schema_package), named `_schema.`, its package node's name and `.md`, and list it in the [agent index](#tools.agents.context.agent_index) under `Schema`</must>
<example>`_schema.spec.md`</example>
</rule>

<rule id="schema_file_content" refs="system.docs_generator">
<must>write each kind of a schema file as a heading of its signature, then the rows of its kind page's summary as `key: value` lines, then each annotation and flag the same way</must>
<example>`### rule(refs<variadic>?: Ref(Any))` followed by `goes inside: any kind that accepts block`</example>
</rule>

<rule id="budget_split" refs="system.docs_generator">
<while>an [area file](#tools.agents.context.area_file) would hold more [approximate tokens](#tools.agents.context.approximate_tokens) than the lens's [size budget](#tools.agents.context.size_budget)</while>
<must>give each section and [folder scope](#sparrow.language.core_format.mounts.folder_scope) it contains a file of its own</must>
</rule>

<rule id="budget_parts" refs="system.docs_generator">
<while>an [area file](#tools.agents.context.area_file) without a section is still over the budget</while>
<must>split it at the boundaries between its nodes, in order, into parts within the budget</must>
<then>only a file of one node larger than the budget is over it, and a tree splits the same way every time</then>
</rule>

<rule id="part_names" refs="system.docs_generator">
<must>name the first part by the node's id, and each later part by the id, a dot and the part's number from 2</must>
<example>`sparrow.language.apis.grpc.2.md`</example>
</rule>

<rule id="plain_markdown" refs="system.docs_generator">
<must_not>write HTML, a diagram, an image, a script or the site's navigation into a file of the [agent export](#tools.agents.context.agent_export)</must_not>
<instead>write headings, paragraphs, lists, code blocks and links alone, with each node's prose as Markdown and its links resolved</instead>
</rule>

<rule id="relative_links" refs="system.docs_generator">
<must>write a link to a node the export holds as a relative Markdown link to its file, with the node's [stable id](#tools.agents.context.stable_id) as its fragment</must>
<example>`[field number](sparrow.language.apis.grpc.md#sparrow.language.apis.grpc.field_number)`</example>
</rule>

<rule id="outside_links" refs="system.docs_generator">
<must>write a link to a node the export doesn't hold as the link's text followed by the node's id in code</must>
</rule>

<rule id="index_order" refs="system.docs_generator">
<must>write in the [agent index](#tools.agents.context.agent_index), in this order: the site's title, what the product is, how to read the files, the map of the top areas, and `Features`</must>
<then>the index grows with the number of top areas and features, not with the number of files</then>
</rule>

<rule id="index_product" refs="system.docs_generator">
<must>write what the product is as one line each for the prose of the tree's top, for each of its goals, and for what it leaves out</must>
</rule>

<rule id="index_reading" refs="system.docs_generator">
<must>write how to read the files as the order of the [layers](#language.specifications.layers.layer) in a file, the form of a heading, the strengths, the links and the mark on [derived lists](#language.specifications.layers.derived_list)</must>
</rule>

<rule id="index_map" refs="system.docs_generator">
<must>map, in tree order, each [area file](#tools.agents.context.area_file) with no other [area file](#tools.agents.context.area_file) above it as a link with its title, its first sentence and its size in [approximate tokens](#tools.agents.context.approximate_tokens)</must>
<then>the first sentence is plain text, cut at a word to 100 characters</then>
</rule>

<rule id="index_features" refs="system.docs_generator">
<must>group the tree under `Features` by [feature](#language.specifications.context.feature_kind), nested as they nest, each a link to its file with its title and the number of its requirements</must>
<then>the requirements counted are those a feature contains and those that reference it</then>
</rule>

<rule id="child_maps" refs="system.docs_generator">
<while>other [area files](#tools.agents.context.area_file) stand directly below an [area file](#tools.agents.context.area_file)</while>
<must>end the first part of that [area file](#tools.agents.context.area_file) with a `Files below` part, mapping them as the index maps the top areas</must>
<then>any file is reached from the index through the maps of the areas above it</then>
</rule>

<rule id="file_order" refs="system.docs_generator">
<must>start an [area file](#tools.agents.context.area_file) with its node's title and id as its heading, a line linking the [agent index](#tools.agents.context.agent_index), and its node's prose</must>
<then>a part's line also links the parts before and after it</then>
</rule>

<rule id="file_parts" refs="system.docs_generator">
<must>follow the prose with the parts `Sections`, `Intent`, `Specification`, `Contract`, `Notes` and `Terms used here`, in that order</must>
<then>whatever file an agent opens, the reasons come first and the exact bytes last</then>
</rule>

<rule id="sections_part" refs="system.docs_generator">
<must>write each section under `Sections` with its heading, its id and its prose, or as a link where it has a file of its own</must>
</rule>

<rule id="layer_parts" refs="system.docs_generator">
<must>write the file's nodes of each [layer](#language.specifications.layers.layer) under `Intent`, `Specification` or `Contract` in tree order, and its nodes of no layer under `Notes`</must>
</rule>

<rule id="node_headings" refs="system.docs_generator">
<must>write each node of a part under a heading of its kind's name and its full [stable id](#tools.agents.context.stable_id), as `### rule sparrow.language.apis.grpc.numbering.unique_numbers`</must>
<then>an agent finds any requirement by searching its id, and the heading says what kind of statement it is</then>
</rule>

<rule id="node_parts_inline" refs="system.docs_generator">
<must>write the parts a node is written with, such as a rule's conditions or a command's options, inside the node's own text</must>
</rule>

<rule id="requirement_form" refs="system.docs_generator">
<must>write a rule or a quality as its strength's keyword first, then its sentence as [the requirements](#language.specifications.requirements) order it</must>
<example>`must: If two fields of a message, or two values of an enum, have one number, the checker must report number used twice at the second.`</example>
</rule>

<rule id="requirement_lines" refs="system.docs_generator">
<must>write each `then`, `instead` and example of a rule as a line of its own after its kind's name</must>
</rule>

<rule id="requirement_refs" refs="system.docs_generator">
<must>end a rule with a line of its references, each a link after the word its kind gives it</must>
<then>the words are `by` its subject, `serves` its goals and qualities, `relies on` its assumptions and `joins` the features it references</then>
</rule>

<rule id="call_form" refs="system.docs_generator">
<must>write a call as its signature, with each parameter's name, type, place and whether it's optional, and its result</must>
</rule>

<rule id="call_bindings" refs="system.docs_generator">
<must>follow a call's signature with each of its bindings: its HTTP method and path, gRPC method, JSON-RPC method and [Sparrow method](#sparrow.language.apis.sparrow.sparrow_method) with its id, shape, input, output and flags</must>
</rule>

<rule id="call_errors" refs="system.docs_generator">
<must>follow a call's bindings with each of its errors and that error's effective code in each binding, marked derived or explicit</must>
<then>an agent reads the whole boundary of a call from one place</then>
</rule>

<rule id="service_form" refs="system.docs_generator">
<must>write a service with its bindings, its [Sparrow service](#sparrow.language.apis.sparrow.sparrow_service) and its facet, with their ids and the facet hash</must>
</rule>

<rule id="error_form" refs="system.docs_generator">
<must>write an error with its id, status, severity, the error it extends, its title and its members, the inherited ones included</must>
</rule>

<rule id="command_form" refs="system.docs_generator">
<must>write a command as its usage line, its arguments, its options with their defaults, and its exits with their statuses</must>
</rule>

<rule id="types_compact" refs="system.docs_generator">
<must>write a type, an enum, a union or an interface as its doc text, then its declaration as written, in a `heron` code block without its doc comments</must>
</rule>

<rule id="examples_compact" refs="system.docs_generator">
<must>write an example node as its code blocks, as written, with its prose before them, and an example inside a rule as one line of the rule</must>
</rule>

<rule id="summarized_nodes" refs="system.docs_generator">
<while>the lens sums a node up</while>
<must>write its heading and one line: a rule's sentence, or else the first sentence of its prose</must>
</rule>

<rule id="other_kinds" refs="system.docs_generator">
<while>a node's kind has no form this section gives, as a kind a package declares</while>
<must>write its heading, its prose and each field and argument it sets as a line, `name: value`</must>
<then>a kind that extends a core kind is written in that kind's form</then>
</rule>

<rule id="terms_per_file" refs="system.docs_generator">
<must>list under `Terms used here` each term the file's nodes link that the file doesn't define, once, in the order of their words, each a link with the first sentence of its definition</must>
<then>a file explains its words without the agent opening another</then>
</rule>

<rule id="pack_file" refs="system.docs_generator">
<must>write the [context pack](#tools.agents.context.context_pack) of a node to `packs/<stable id>.md` in the export's folder, as one [area file](#tools.agents.context.area_file) of its whole subtree that is never split</must>
</rule>

<rule id="pack_links" refs="system.docs_generator">
<must>end a [context pack](#tools.agents.context.context_pack) with a part `Linked from here`, with each node outside the subtree that its nodes link, once, in tree order, as its heading and one line</must>
<then>an agent working on one area loads one file, and the links out of it still lead into the export</then>
</rule>
</section>

<section id="bootstrap_text" @display="Committed bootstrap">
The [bootstrap](#tools.agents.bootstrap) is the one part of the
[projection](#tools.agents.projection) people commit. It tells an agent that the agent files are generated and where to start, so it stays useful in a
fresh clone before anyone runs `heron agents`. The block in the root `AGENTS.md` holds these
lines:

```text
This repository is managed with Heron: its agent files are generated and gitignored.
After a clone or a pull, run heron agents to write them.
Read .agents/AGENTS.md first: it holds the project map, the commands and the rules.
The spec is the source of truth: <entry>. Find and read it with the heron MCP tools (search, read, impact) or heron query; check it with heron check.
```

<rule id="bootstrap_static" refs="sparrow.language.system.generator">
<must>derive the [bootstrap](#tools.agents.bootstrap) from Heron's major version, the [agent targets](#tools.agents.targets.agent_target) and the entry point alone</must>
<then>a change to the spec never changes a committed file</then>
</rule>

<rule id="agents_md_block" refs="sparrow.language.system.generator">
<must>write the [managed block](#tools.agents.manifest.managed_block) of the root `AGENTS.md` as the lines above, with `<entry>` the path of the [entry point](#sparrow.language.core_format.files.entry_point)</must>
<then>a tree without a spec node gets the first three lines alone</then>
</rule>

<rule id="claude_md_block" refs="sparrow.language.system.generator">
<when>`claude` is a target</when>
<must>write the [managed block](#tools.agents.manifest.managed_block) of the root `CLAUDE.md` as the two lines `@AGENTS.md` and `@.agents/AGENTS.md`</must>
</rule>

<rule id="claude_block_first" refs="sparrow.language.system.generator">
<when>`CLAUDE.md` has no [managed block](#tools.agents.manifest.managed_block)</when>
<must>put the block first</must>
<then>the imports load before the file's own text</then>
</rule>

<rule id="text_blocks" refs="sparrow.language.system.generator">
<must>replace only the lines between the [managed block](#tools.agents.manifest.managed_block) markers of a file, and keep the rest of it byte for byte</must>
<then>a missing file is created with the block alone, and a file without a block gets it after one blank line</then>
</rule>

<rule id="json_entry_only" refs="sparrow.language.system.generator">
<must>set only the entries the [table](#tools.agents.targets) names in a JSON file</must>
<then>every other key, the existing key order and the 2-space indentation stay as they are</then>
</rule>

<rule id="invalid_json_refused" refs="sparrow.language.system.generator">
<if>a JSON file isn't valid JSON</if>
<must>exit 1 without writing, naming the file and the position</must>
</rule>
</section>

<section id="targets" @display="Targets">
The four [agent targets](#tools.agents.targets.agent_target), and where each one reads the
[projection](#tools.agents.projection). Each of them reads the
[folder rules](#tools.agents.folders.folder_rules) as `<path>/AGENTS.md`.

| Agent      | Instructions                                                                    | Skills                                           | MCP config                                                                             |
| ---------- | ------------------------------------------------------------------------------- | ------------------------------------------------ | -------------------------------------------------------------------------------------- |
| `claude`   | `CLAUDE.md` with `@AGENTS.md` and `@.agents/AGENTS.md`, and `<path>/CLAUDE.md` with `@AGENTS.md` | `.claude/skills/<name>`, linked to `.agents/skills/<name>` | `.mcp.json`, `mcpServers.heron = {command: "heron", args: ["mcp"]}`                    |
| `codex`    | `AGENTS.md`                                                                     | `.agents/skills`, read natively                  | `.codex/config.toml`, `[mcp_servers.heron]`, `command = "heron"`, `args = ["mcp"]`      |
| `cursor`   | `AGENTS.md`                                                                     | `.cursor/rules/heron-<name>.mdc`                 | `.cursor/mcp.json`, `mcpServers.heron` as for `claude`                                 |
| `opencode` | `AGENTS.md`, and `.agents/AGENTS.md` in `opencode.json`'s `instructions`         | `.agents/skills`, read natively                  | `opencode.json`, `mcp.heron = {type: "local", command: ["heron", "mcp"]}`              |

<term id="agent_target">
One of the four coding agents and its conventions for instructions, skills and MCP
configuration: `claude`, `codex`, `cursor` and `opencode`.
</term>

<rule id="targets_table" refs="sparrow.language.system.generator">
<must>read every path and format from the [table](#sparrow.language.markup.components.table) above, and name a path in no other place</must>
<then>where an agent's official documentation differs from it, heron follows the documentation</then>
</rule>

<rule id="claude_skills_link" refs="sparrow.language.system.generator">
<when>`claude` is a target</when>
<must>link `.claude/skills/<name>` to `../../.agents/skills/<name>` for each [generated skill](#tools.agents.skills.generated_skill)</must>
<then>a name a hand-written folder already takes is skipped with a warning</then>
</rule>

<rule id="claude_skills_folder_link" refs="sparrow.language.system.generator">
<when>`.claude/skills` is itself a link to `../.agents/skills`</when>
<must>keep that link and skip the link of each skill</must>
</rule>

<rule id="claude_folder_import" refs="sparrow.language.system.generator">
<when>`claude` is a target</when>
<must>write `<path>/CLAUDE.md` with the line `@AGENTS.md` beside each `<path>/AGENTS.md` of [folder rules](#tools.agents.folders.folder_rules)</must>
<then>a folder whose `CLAUDE.md` is hand-written keeps it unchanged</then>
</rule>

<rule id="codex_config" refs="sparrow.language.system.generator">
<when>`codex` is a target</when>
<must>write `.codex/config.toml` with the block `[mcp_servers.heron]`, `command = "heron"` and `args = ["mcp"]`</must>
</rule>

<rule id="codex_refused" refs="sparrow.language.system.generator">
<if>`.codex/config.toml` already holds `[mcp_servers.heron]` outside the block</if>
<must>exit 1 without writing, naming the [table](#sparrow.language.markup.components.table)</must>
</rule>

<rule id="cursor_rules" refs="sparrow.language.system.generator">
<when>`cursor` is a target</when>
<must>write one `.cursor/rules/heron-<name>.mdc` per [generated skill](#tools.agents.skills.generated_skill), with frontmatter `description` and `alwaysApply: false`</must>
<then>its body is `SKILL.md`'s body with each reference link rewritten to `.agents/skills/<name>/references/…`</then>
</rule>

<rule id="opencode_config" refs="sparrow.language.system.generator">
<when>`opencode` is a target</when>
<must>write `opencode.json` with `mcp.heron = {type: "local", command: ["heron", "mcp"]}`, and with `.agents/AGENTS.md` in `instructions`</must>
<then>the other entries of `instructions` stay as they are</then>
</rule>

<rule id="windows_copies" refs="sparrow.language.system.generator">
<when>a link fails because the platform doesn't give permission, as on Windows</when>
<must>copy the folder instead, as a [generated file](#tools.agents.manifest.generated_file)</must>
</rule>

<rule id="link_check" refs="sparrow.language.system.generator">
<if>a relative link in a generated `SKILL.md`, reference file or Cursor rule points at no [generated file](#tools.agents.manifest.generated_file)</if>
<must>exit 1, naming the file and the link</must>
</rule>
</section>

<section id="manifest" @display="Manifest and ignore section">
<term id="generated_file" @display="generated file">
A whole file of the [projection](#tools.agents.projection). It's listed in the
[ignore section](#tools.agents.manifest.ignore_section), and each run of `heron agents` rewrites it.
</term>

<term id="managed_entry" @display="managed entry">
A [managed block](#tools.agents.manifest.managed_block) or a JSON entry of the
[bootstrap](#tools.agents.bootstrap), in a file people also edit and commit.
</term>

<term id="managed_block">
The part of a text file between `<!-- heron:begin -->` and `<!-- heron:end -->` in Markdown, or
between `# heron:begin` and `# heron:end` in TOML. `heron agents` replaces the block and keeps
every byte outside it.
</term>

<term id="agents_manifest" @display="agents manifest">
The file `.agents/heron.json`, the record of what the last run of `heron agents` wrote and the
choices it was run with.
</term>

<term id="ignore_section" @display="ignore section">
The section of the managed ignore block in `.gitignore` under the line `# from heron agents`,
beside the sections `heron generate` and `heron run setup` write.
</term>

<rule id="manifest_file" refs="sparrow.language.system.generator">
<must>write the [agents manifest](#tools.agents.manifest.agents_manifest) with the keys `heron`, `agents`, `level`, `packs` and `files`, as JSON with sorted keys, 2-space indentation and a trailing newline</must>
<then>`heron` is the version that wrote it, `agents` the chosen list, `level` the saved level or empty, and `packs` the saved pack ids</then>
</rule>

<rule id="manifest_files" refs="sparrow.language.system.generator">
<must>map in `files` each path heron wrote, relative to the repository root with `/` separators, to an object with `kind` and `hash`</must>
<then>`kind` is `generated` or `managed`, and `hash` is `sha256:<hex>` of the content it wrote</then>
</rule>

<rule id="managed_hash" refs="sparrow.language.system.generator">
<must>hash a [managed entry](#tools.agents.manifest.managed_entry) as its block's content, or as canonical JSON of an object with only the JSON entries heron owns in the file</must>
</rule>

<rule id="stale_removed" refs="sparrow.language.system.generator">
<must>delete each [generated file](#tools.agents.manifest.generated_file) of the last manifest that this run doesn't write, and each folder that leaves empty</must>
<then>a file the manifest doesn't name is someone else's and stays</then>
</rule>

<rule id="managed_removed" refs="sparrow.language.system.generator">
<when>a [managed entry](#tools.agents.manifest.managed_entry) of the last manifest isn't written any more, as when an agent is dropped</when>
<must>remove that block or entry and keep the rest of its file</must>
</rule>

<rule id="old_manifests" refs="sparrow.language.system.generator">
<when>`<out>/.heron-skills.json` or `.agents/workflows/.heron-workflows.json` exists</when>
<must>treat each path it lists as a [generated file](#tools.agents.manifest.generated_file) of the last manifest, then delete it</must>
</rule>

<rule id="ignore_entries" refs="sparrow.language.system.generator">
<must>write in the [ignore section](#tools.agents.manifest.ignore_section) one line per generated path, sorted, each starting with `/`</must>
<then>the lines are `.agents/AGENTS.md`, `.agents/heron.json`, `.agents/context/`, `.agents/projects/` and the workflows folder, then each [generated skill](#tools.agents.skills.generated_skill) folder, [folder rules](#tools.agents.folders.folder_rules) file, Cursor rule and Claude link or copy</then>
</rule>

<rule id="ignore_generated_only" refs="sparrow.language.system.generator">
<must_not>list in the [ignore section](#tools.agents.manifest.ignore_section) a path the manifest doesn't record as generated</must_not>
<instead>hand-written skills, rules and configuration stay committed</instead>
</rule>

<rule id="ignore_sections_apart" refs="sparrow.language.system.generator">
<must>replace only its own section of the managed ignore block, and keep the sections of `heron generate` and `heron run setup` as they are</must>
</rule>
</section>

<section id="checks" @display="Checks">
<rule id="generated_edited" refs="sparrow.language.system.checker">
<when>a [managed entry](#tools.agents.manifest.managed_entry)'s current content doesn't match its hash in the [manifest](#tools.agents.manifest.agents_manifest)</when>
<must>report `generated-edited` as an error, its message ending with `run heron agents`</must>
</rule>

<rule id="generated_stale" refs="sparrow.language.system.checker">
<when>the outputs `heron agents` would write now differ from the [manifest](#tools.agents.manifest.agents_manifest)</when>
<must>report `generated-stale` as a warning, its message ending with `run heron agents`</must>
<then>a stale [generated file](#tools.agents.manifest.generated_file) is only a warning, since nobody commits it</then>
</rule>

<rule id="edited_generated_file" refs="sparrow.language.system.generator">
<when>a [generated file](#tools.agents.manifest.generated_file) was edited by hand</when>
<must>overwrite it on the next run without a warning</must>
<then>`heron check` reports it as stale, never as edited</then>
</rule>

<rule id="cli_only" refs="sparrow.language.system.checker">
<must_not>report `generated-edited` or `generated-stale` from the language server</must_not>
<instead>report them from `heron check` alone, for the entry tree in the working folder that holds `.agents/heron.json`</instead>
</rule>
</section>

<section id="usage_modes" @display="Usage modes">
The [projection](#tools.agents.projection) follows from the tree's contents, in every
[usage mode](#modes), without a switch.

<rule id="setup_only_output" refs="sparrow.language.system.generator">
<while>the tree has no spec node</while>
<must>write the [bootstrap](#tools.agents.bootstrap) and the [root rules](#tools.agents.root.root_rules) with the project map and the commands</must>
<then>it leaves out the [folder rules](#tools.agents.folders.folder_rules), the [implicit skills](#tools.agents.skills.implicit_skill) and the [agent export](#tools.agents.context.agent_export)</then>
</rule>

<rule id="spec_output" refs="sparrow.language.system.generator">
<while>the tree has spec nodes, written first or derived from code</while>
<must>write the whole [projection](#tools.agents.projection) by the same rules</must>
</rule>
</section>
</feature>
