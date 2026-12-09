# Heron

The `heron` binary and its standard packages: the Go module `github.com/aiviarium/sparrow/heron`,
which implements the spec in `../spec/heron`. Its docs are `../docs/heron`. The tests read both from
the checkout.

A change to what Heron does starts in `../spec/heron`; this module implements it. The rules of the
repository's `AGENTS.md` apply; `go/` never imports this module.

## Checks

- `scripts/check heron` at the repository's root runs every lane, as CI does. `scripts/ci.sh --list`
  names them; `scripts/check heron-LANE` or `scripts/ci.sh LANE` runs one.
- `heron check`, `heron lint` and `heron fmt --check` on the tree you touched.
- Generated code, goldens and examples are regenerated, never hand-edited: the parser's kinds and
  nodes, the API layer, the docs theme built into `internal/tools/docs/assets`, the tree-sitter
  parser. The lint and web lanes fail on drift.
