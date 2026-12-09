<!-- heron:begin -->
This repository is managed with Heron: its agent files are generated and gitignored.
After a clone or a pull, run heron agents to write them.
Read .agents/AGENTS.md first: it holds the project map, the commands and the rules.
The spec is the source of truth: index.heron. Find and read it with the heron MCP tools (search, read, impact) or heron query; check it with heron check.
<!-- heron:end -->

# Sparrow

The protocol, the Go hub, and the Go and TypeScript clients.

Go is in `go/`, the JS and TS packages in `packages/`, and the wire vectors in `test-vectors/`, regenerated with `tools/vectorgen-go`. The shared sign-in provider module is `signin/` and the shared server upgrade module is `upgrade/`: each has its own go.mod, and the `signin` and `upgrade` CI jobs test them.

What Sparrow does is specified in aiviarium/specs `sparrow/spec/`. Name the spec rules a pull request implements as `sparrow.<section>.<rule>`; after a spec change merges, move the pin with `heron run setup --update`.

## Checks

```bash
cd go && go vet ./... && go test -race ./...
npm ci && npm test
```

Detail: .github/CONTRIBUTING.md.
