# Heron

The `heron` binary and its standard packages: the Go module `github.com/aiviarium/sparrow/heron`,
which implements the `heron` section of the spec, `../spec/sparrow/heron`. Its docs are `../docs/heron`. The tests read both from
the checkout. The language core (the parser, checker, formatter, evaluator, resolver, the core
standard packages and the `fmt` and `check` commands) is Sparrow's, in `../go/lang`; this module
adds the specification model, lints, docs, tasks, setup and agent tooling, registered into it.

A change to what Heron does starts in `../spec/sparrow/heron`; this module implements it. The rules of the
repository's `AGENTS.md` apply; `go/` never imports this module. A package that needs a standard
package of this module (`std/spec`) imports `std` for its side effect, as the commands do.

## Checks

- `scripts/check heron` at the repository's root runs every lane, as CI does. `scripts/ci.sh --list`
  names them; `scripts/check heron-LANE` or `scripts/ci.sh LANE` runs one.
- `heron check`, `heron lint` and `heron fmt --check` on the tree you touched.
- Generated code, goldens and examples are regenerated, never hand-edited: the parser's kinds and
  nodes (`../go/lang/ast/internal/astgen`), the API layer, the docs theme built into
  `internal/tools/docs/assets`, the tree-sitter parser. The `go`, lint, web and treesitter lanes fail
  on drift.
