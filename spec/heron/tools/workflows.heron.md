# Workflows {#workflows}

[`heron agents`](#tools.agents) writes a plan for each `workflow` node of a tree that imports
`std/agents`: one JSON file that a runner such as Parrot reads to run the workflow, with its
roles, its steps in the order they run and the gates where a person decides. The plans are
[generated files](#tools.agents.manifest.generated_file), ignored by git like the rest of the projection.

<term id="workflow_plan">
One JSON file `heron agents` writes for a `workflow` node, `<out>/<name>.json`, with the format
`heron.workflow/1`, the workflow's name, description, roles and steps. Its name is the node's
name with `_` turned into `-`.
</term>

## The plan {#plan}

<rule id="plan_path" refs="sparrow.language.system.generator">
<must>write one plan per workflow to `<out>/<name>.json`, where `<out>` is the tree's `skills.workflows`, else `.agents/workflows`, and `<name>` is the workflow's name</must>
</rule>

<rule id="plan_format" refs="sparrow.language.system.generator">
<must>write the plan as JSON with 2-space indentation and a trailing newline, its keys exactly `format`, `name`, `package`, `description`, `roles` and `steps`</must>
<then>`format` is `heron.workflow/1` and `name` is the workflow's name</then>
</rule>

<rule id="plan_package" refs="sparrow.language.system.generator">
<must>write `package` as the tree's package, `<name>@<version>`</must>
<then>a tree without a package leaves it out</then>
</rule>

<rule id="plan_description" refs="sparrow.language.system.generator">
<must>write `description` as the first paragraph of the workflow's purpose, then ` Use when `, the triggers' texts joined by `; `, and a full stop</must>
</rule>

<rule id="plan_roles" refs="sparrow.language.system.generator">
<must>write each role as an object with `id`, `skill` and `text`: its node's name, its skill's name with `_` turned into `-`, and its prose</must>
<then>`skill` is left out for a role without one</then>
</rule>

<rule id="plan_steps" refs="sparrow.language.system.generator">
<must>write the steps and gates in dependency order, tree order breaking ties</must>
<then>a step has `id`, `kind` `step`, `role`, `after`, `in`, `out`, `worktree`, `text` and `verify`, and a gate has `id`, `kind` `gate`, `after` and `text`</then>
</rule>

<rule id="step_fields" refs="sparrow.language.system.generator">
<must>write a step's `role` as the role's name, `after` as the names it waits on, `in` and `out` as its string lists, and `worktree` as its boolean</must>
</rule>

<rule id="step_verify" refs="sparrow.language.system.generator">
<must>write a step's `verify` as one object per verify child, with `tasks`, the task paths `heron run` takes, and `text`</must>
<then>a step without a verify child leaves `verify` out</then>
</rule>

<rule id="plan_order" refs="sparrow.language.system.generator">
<must>order a step or gate after every one it waits on, with the waits the workflow order gives</must>
<then>a runner starts each step once its waits are met, and runs independent steps in parallel</then>
</rule>

<rule id="workflows_foreign_file" refs="sparrow.language.system.generator">
<when>a file at `<out>/<name>.json` exists and the [agents manifest](#tools.agents.manifest.agents_manifest) doesn't name it</when>
<must>leave it alone and skip that plan, warning with `<file> wasn't generated; rename the workflow or move the file`</must>
</rule>

<rule id="workflows_from" refs="sparrow.language.system.generator">
<must>also write the plans of each imported package named in `skills.from`, as skills generation does, with the plan's `package` naming that package and version</must>
</rule>

<rule id="workflows_export_op" refs="system.server">
<must>answer `workflows_export` with the plans `heron agents` writes, their paths relative to `<out>`, with `workflow` choosing one</must>
</rule>

<example id="workflows_example" @display="A workflow and its plan">
```heron
import("std/agents@2")

checks: task<check>(review_code) do {
  process.run("make", ["check"])
}

review_code: skill {
  | Review a change and report what's wrong with it.

  when_reviewing: trigger {{ reviewing a change }}
}

review_then_fix: workflow {
  | Review a change and fix what the review finds.

  when_ready: trigger {{ a change is ready to review }}

  reviewer: role(review_code) {
    | Read the change and report its findings.
  }

  review: step(role = reviewer, out = ["findings"]) {
    | Review the change.

    checks_pass: verify(checks) {{ the checks pass }}
  }

  approve: gate(after = [review]) {
    | A person accepts the findings.
  }
}
```

It writes `.agents/workflows/review-then-fix.json`, whose `steps` hold `review` and then the
`approve` gate, and the [run skill](#tools.agents.skills.run_skill)
`.agents/skills/run-review-then-fix/SKILL.md` beside it.
</example>
