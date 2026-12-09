<!-- heron:begin -->
This repository is managed with Heron: its agent files are generated and gitignored.
After a clone or a pull, run heron agents to write them.
Read .agents/AGENTS.md first: it holds the project map, the commands and the rules.
The spec is the source of truth: index.heron. Find and read it with the heron MCP tools (search, read, impact) or heron query; check it with heron check.
<!-- heron:end -->

# Heron

The Heron language and the `heron` tool: a Go binary that implements the sealed spec package `heron/spec` from aiviarium/specs.

A change to what Heron does starts in aiviarium/specs `heron/spec`; this repository implements it. The repository's `specs.lock` pins the specs commit CI checks against (`.cache/specs`); against another specs checkout, set `HERON_SPECS_DIR` to its `heron/spec` so setup links it in place of the pinned package.

## Checks

- `scripts/ci.sh` before a pull request: it runs every lane, as CI does. `scripts/ci.sh --list` names them; `scripts/ci.sh LANE...` runs a few.
- `heron check`, `heron lint` and `heron fmt --check` on the tree you touched.
- Generated code, goldens and examples are regenerated, never hand-edited.

Detail: .github/CONTRIBUTING.md.
