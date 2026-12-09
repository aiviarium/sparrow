# Contributing

This repository holds Sparrow, the Heron language and tool, and the specs of both. It is
trunk-based: changes go to `main` as one squashed commit each, and there are no pull requests.
`AGENTS.md` at the root has the layout and the rules in short; this file has the reasons and the steps.

## Set up

You need Go (the version of `go.work`), [Bun](https://bun.sh) and Node 22; Node 24.7 or later runs the
vector verifier. `mise install` installs the tools of `mise.toml`, which also lists Vale, shellcheck and
actionlint for the lint lanes. Then:

```bash
bun install              # every JS package; its postinstall builds the TypeScript packages
scripts/check            # every lane a push runs
```

`scripts/check --list` names the lanes. One lane, as in `scripts/check go ts`, runs only those. A lane
whose tool is missing here says so: the signin lane skips its Postgres tests without Docker, and the
lint lane skips shellcheck and actionlint when they are not installed. CI runs each lane as a job of
its own, on GitHub-hosted runners, with the same command.

## Spec first

What Sparrow and Heron do is specified in Heron, in `spec/`, and the code implements it.

- A new feature, or a change in behaviour, starts as a change to the spec, and the code follows.
- Before writing code, find the spec sections the change touches. When they don't say what the change
  does, change the spec first.
- Name the rules a commit implements in its body, as `sparrow.<section>.<rule>`.
- `scripts/check specs` checks, lints and format-checks the spec, the docs and the two implementation
  trees (`index.heron` at the root, and `heron/index.heron`) with the heron of this checkout. The
  Go tests of `heron/` read the spec from `spec/heron`, so a spec change is tested against the code at once.

Test vectors, the admin interface document in `go/adminiface` and Heron's generated code are
regenerated, never edited. The `vectors`, `go` and `heron-lint` lanes fail when they are stale.

## The repository is public

Nothing in it names a private project, an internal host or a private repository, and tests use
made-up names, keys and addresses. `scripts/public-check`, part of the `lint` lane, fails on it.

## Commits

One squashed commit per change, pushed to `main`. The subject is short, specific and names the
component: `go: ...`, `packages: ...`, `heron: ...`, `spec: ...`, `ci: ...`. The commit carries no
attribution trailers and no links to sessions.

## CI

`.github/workflows/ci.yml` runs on every push to `main`, on dispatch and nightly. A push is checked
in about 5 minutes: the lanes run side by side, and a new one fits that budget. Fuzzing, the Node 20
run and the headless-browser test run nightly only. `pages.yml` builds the two docs sites on a
push, and `release.yml` builds the binaries of a `v*` tag and attaches them, with `SHA256SUMS`, to a
GitHub Release.
