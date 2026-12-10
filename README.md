# Sparrow

Sparrow is a binary, bidirectional, streaming RPC protocol. At session start the server sends a
schema describing its services and types; after that, messages refer to methods, types and enum
values by compact numeric IDs, so a client can call services it was never compiled against.
Messages are CBOR, the primary transport is WebTransport (WebSocket as fallback, and a pipe binding
for peers on one machine, such as a process and the extensions it starts), and the reference server is
Go. Browsers can be full clients, but servers and services call each other just as well, with no
browser involved.

This repository holds the protocol's specification, its Go hub and libraries, the `sparrow`
command, and the TypeScript packages, and the **Sparrow language** that services and specs are
written in, in `.spar` files. It also holds **Heron**, the layer built on the language: the `heron`
tool adds specification kinds, builds docs from a spec and runs its tasks. Heron sits on top of
Sparrow's core: `heron/` may use `go/`, and `go/` never uses `heron/`. Heron has its own
[README](heron/README.md).

The docs are at [aiviarium.github.io/sparrow](https://aiviarium.github.io/sparrow/), and Heron's at
[aiviarium.github.io/sparrow/heron](https://aiviarium.github.io/sparrow/heron/). Comments here cite the
spec by node, such as `sparrow.rpc.call_lifetime`.

**Status: draft.** The spec is a working draft and will change; so will the vectors.

Dual-licensed under MIT (`LICENSE-MIT`) or Apache-2.0 (`LICENSE-APACHE`), at your option. Third-party
material and its notices are listed in [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).

## Layout

```
spec/                      The spec, a Sparrow package: sparrow/, with the language and Heron as its sections
docs/                      The learn sites built from them: sparrow/ and heron/
go/                        Sparrow's Go module: libraries, the hub, the sparrow command and the Sparrow language core, go/lang (go/README.md)
signin/, upgrade/          Go modules a server that embeds the hub shares: sign-in providers, self-upgrade
packages/                  The TypeScript packages, in one Bun workspace with Heron's JS packages:
  sparrow/                   @aiviarium/sparrow: CBOR, wire format, schemas, sessions, pipe/WebSocket/memory bindings
  client/                    @aiviarium/sparrow-client: Web Profile connection manager
heron/                     Heron's Go module, on top of go/lang: the heron command, specification, docs and agent tooling, its standard packages, docs theme, editor tooling
test-vectors/              Test vectors, one JSON file per area, and their format (README.md); scenarios/ holds
                           behaviour scenarios, scripted message sequences with expected outcomes
tools/vectorgen-go/        Go program that generates the vectors (canonical reference)
tools/verify-js/           Independent Node.js verifier (cbor2 + node:crypto)
e2e/browser/               Browser end-to-end test: a minimal page in headless Chromium (Playwright)
index.spar                Sparrow's implementation tree: it imports spec/sparrow
scripts/                   check (every check), heron, pages, dist, public-check
```

The spec's bindings are WebTransport (sparrow.streams.webtransport), WebSocket (sparrow.streams.websocket) and
the optional pipe binding (sparrow.streams.pipe): one ordered byte stream between peers on one machine, such as a
child process's standard input and output, where the started process is the client. Both
implementations have it (`go/transport/pipe`, `packages/sparrow/src/transport/pipe.ts`); the hub does not use it,
since a hub never starts processes. The TypeScript package exists for tools that run extensions as
child processes and speak Sparrow to them, with JavaScript extensions on a TypeScript runtime; it
has the pipe, WebSocket and in-memory bindings, and is tested against the vectors and against Go. `sparrow.hub_admin` is the
interface that sparrow.hub.administration refers to: the standard interface through which a controller
configures any hub. `sparrow.reference_server` describes how the Go
reference server is built and configured; another hub may make every choice there differently and
still interoperate.

## Build and check

You need Go (the version in `go.work`), [Bun](https://bun.sh) and Node 22. `mise install` gets the tools
pinned in `mise.toml`.

```sh
bun install              # the JS packages; builds the TypeScript packages
scripts/check            # every check a push runs, as CI does
scripts/check go ts      # only these lanes; scripts/check --list names them
cd go && go build -o sparrow ./cmd/sparrow    # the sparrow command
scripts/heron version    # the heron command of this checkout, built into .cache/bin
```

The `sparrow` command also runs the language: `sparrow check`, `sparrow fmt`, `sparrow generate` and
`sparrow install` work on any Sparrow tree, and `heron` runs the same four, with its own stages and
targets added.

The lanes are `go`, `signin`, `upgrade`, `vectors`, `ts`, `specs`, `lint` and one for each of Heron's
(`heron-gotest`, `heron-docs`, ...). Fuzzing, the Node 20 run and the browser test run nightly. See
[`.github/CONTRIBUTING.md`](.github/CONTRIBUTING.md), `go/README.md` for the fuzzers and the
network-fault tests, and `packages/sparrow/README.md` for the TypeScript tests.

## Test vectors

The spec (sparrow.schema.canonical_form) requires reference implementations to publish test vectors for facets,
interfaces, schemas, deltas and their hashes, so Go and JavaScript can confirm they agree. The vectors
cover encoding (including the nesting limit), framing, the handshake and
`params`, call and control messages, credit accounting, facets, interfaces, schemas, their hashes and
deltas, status codes, Hub Profile forwarding and the `sparrow.hub.admin` interface.
Behaviour scenarios in `test-vectors/scenarios/` script whole message sequences for session tests. See [`test-vectors/README.md`](test-vectors/README.md) for the file format and the
assumptions behind them.

All keys in the vectors are **test-only** keys derived from trivial seeds. Never trust them in a
real client.

### Regenerate (Go 1.27+)

```sh
cd tools/vectorgen-go
go run . -out ../../test-vectors
git diff --exit-code ../../test-vectors   # no output means the committed vectors are current
```

The generator is deterministic. It fails if its own checks fail, for example if the call example
(sparrow.rpc.call_example) no longer encodes to the bytes printed in the spec.

### Verify independently (Node 24.7+)

```sh
bun install                              # at the repository root, once
cd tools/verify-js
node verify.mjs ../../test-vectors
```

The verifier also checks every scenario message. It re-encodes and decodes every CBOR item with cbor2 (a different CBOR implementation
from the generator's fxamacker/cbor). It recomputes schema canonical forms, deltas and hashes from
the inputs, re-derives keys, key_ids and Ed25519 signatures with `node:crypto`, and verifies the ML-DSA-65 half of composite signatures with it (which is why it needs Node 24.7), and re-runs the
interface conformance, compatibility and hub forwarding rules. It exits non-zero
on any disagreement.

## Releases

A tag `vX.Y.Z` (or `vX.Y.Z-rc.N`, a pre-release) builds the `sparrow` and `heron` binaries for
Linux, macOS and Windows and attaches them, with `SHA256SUMS`, to a
[GitHub Release](https://github.com/aiviarium/sparrow/releases): `sparrow-<os>-<arch>` and
`heron-<os>-<arch>`, with `.exe` on Windows. Check a download with `sha256sum -c --ignore-missing SHA256SUMS`.
`sparrow version` prints the stamped version (`0.0.0-dev+<commit>` for a build that isn't a release).
`scripts/dist DIR [VERSION]` builds the same files locally. Heron installs with
`heron/scripts/install.sh`, described in its README.

The Go library is the module `github.com/aiviarium/sparrow/go`:
`go get github.com/aiviarium/sparrow/go@latest`.
