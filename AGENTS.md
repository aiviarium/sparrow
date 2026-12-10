# Working in this repository

Sparrow is a binary, streaming RPC protocol. Heron is the language its spec is written in, and the
tool that checks it. Both live here. The repository is public and trunk-based.

## Layout

| Path | What it is |
| --- | --- |
| `spec/` | The specs, written in Heron: `sparrow/`, `heron/`, and `authoring/`, the guide they follow |
| `docs/` | The learn sites, `sparrow/` and `heron/`, built by `scripts/pages` |
| `go/` | Sparrow's Go module: libraries, the hub, the `sparrow` CLI, and the Heron language core in `go/lang/` |
| `signin/`, `upgrade/` | Go modules that servers embedding the hub share: sign-in, and self-upgrade |
| `packages/` | `sparrow` and `client`, the TypeScript packages |
| `heron/` | Heron's Go module, on top of `go/lang`: the `heron` binary, the specification, docs and agent tooling, `std/` packages, the web assets and editor tooling |
| `test-vectors/`, `tools/` | Wire vectors, their Go generator and their independent JS verifier |
| `index.heron` | Sparrow's implementation tree: it imports `spec/sparrow` |

`go.work` joins the Go modules, and one Bun workspace at the root holds every JS package.
`mise.toml` pins the tools; `mise install` gets them.

## Commands

```bash
scripts/check            # every lane a push runs, as CI does
scripts/check go ts      # only those lanes; scripts/check --list names them
scripts/heron ARGS       # the heron of this checkout, built into .cache/bin
scripts/pages OUT        # both docs sites
```

Heron's own lanes are `scripts/check heron-LANE`, which runs `heron/scripts/ci.sh LANE`. Before a
push, run the lanes your change touches. CI runs the same lanes, and the slow ones nightly.

## Rules

- **Spec first.** What Sparrow or Heron does is written in `spec/`, in Heron. A change to behaviour
  changes the spec first, then the code. Name the rules a change implements as `sparrow.<section>.<rule>`.
  Where code and spec disagree, the spec wins, or is changed on purpose.
- **Public.** Nothing in this repository names a private project, an internal host or a private
  repository: not in code, tests, fixtures, comments or docs. `scripts/public-check` fails on it.
  Tests use made-up names, keys and addresses. Secrets never go into argv, logs or the repository.
- **Dependency direction.** `go/` never imports `heron/`, and `go/lang`'s tests fail if it does. Heron may use
  Sparrow, never the reverse.
- **Small code.** Delete before adding. Fix the root cause. Write tests for behaviour that earns one,
  and don't test implementation details.
- **Generated files** (the vectors, `go/adminiface/*.sparrow`, the Heron parser and API code) are
  regenerated, never edited by hand. The lanes fail when they drift.
- **Trunk-based on `main`.** No pull requests. One squashed commit per change, with a short specific
  subject that names the component (`go: ...`, `heron: ...`, `spec: ...`, `ci: ...`). No attribution
  trailers, no links to sessions.
- **No plan files.** What a plan says becomes spec, code that reads clearly, or an issue.

Details for contributors: `.github/CONTRIBUTING.md`. Heron's own notes: `heron/AGENTS.md`.
