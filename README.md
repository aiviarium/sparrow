# Sparrow

Sparrow is a binary, bidirectional, streaming RPC protocol. At session start the server sends a
schema describing its services and types; after that, messages refer to methods, types and enum
values by compact numeric IDs, so a client can call services it was never compiled against.
Messages are CBOR, the primary transport is WebTransport (WebSocket as fallback, and a pipe binding
for peers on one machine, such as a process and the extensions it starts), and the reference server is
Go. Browsers can be full clients, but servers and services call each other just as well, with no
browser involved.

The protocol is specified in [aiviarium/specs](https://github.com/aiviarium/specs/tree/main/sparrow/spec)
(`sparrow/spec`), published at [aiviarium.helight.dev/sparrow](https://aiviarium.helight.dev/sparrow/).
This repository implements it. Comments and docs here cite the spec by node, such as
`sparrow.rpc.call_lifetime`.

**Status: draft.** The spec is a working draft and will change; so will the vectors.

Dual-licensed under MIT (`LICENSE-MIT`) or Apache-2.0 (`LICENSE-APACHE`), at your option. Third-party material and its notices are listed in [`THIRD_PARTY_NOTICES.md`](THIRD_PARTY_NOTICES.md).

## Repository layout

```
test-vectors/              Test vectors, one JSON file per area, and their format (README.md); scenarios/ holds
                           behaviour scenarios, scripted message sequences with expected outcomes
go/                        Go reference implementation and hub, module github.com/aiviarium/sparrow/go (go/README.md)
packages/                  The JavaScript packages, one npm workspace (npm ci at the repository root):
  sparrow/                   @aiviarium/sparrow: CBOR, wire format, schemas, sessions, pipe/WebSocket/memory bindings
  client/                    @aiviarium/sparrow-client: Web Profile client and the hull
e2e/browser/               Browser end-to-end test: a minimal page in headless Chromium (Playwright)
tools/vectorgen-go/        Go program that generates the vectors (canonical reference)
tools/verify-js/           Independent Node.js verifier (cbor2 + node:crypto)
.github/workflows/         ci.yml (pull requests, main and nightly), release.yml (the CLI on a tag)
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

## Test vectors

The spec (sparrow.schema.canonical_form) requires reference implementations to publish test vectors for facets,
interfaces, schemas, deltas and their hashes, so Go and JavaScript can confirm they agree. The vectors
cover encoding (including the nesting limit), framing, the handshake and
`params`, call and control messages, credit accounting, facets, interfaces, schemas, their hashes and
deltas, web-module entries, status codes, Hub Profile forwarding and the `sparrow.hub.admin` interface.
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
cd tools/verify-js
npm ci
node verify.mjs ../../test-vectors
```

The verifier also checks every scenario message. It re-encodes and decodes every CBOR item with cbor2 (a different CBOR implementation
from the generator's fxamacker/cbor). It recomputes schema canonical forms, deltas and hashes from
the inputs, re-derives keys, key_ids and Ed25519 signatures with `node:crypto`, and verifies the ML-DSA-65 half of composite signatures with it (which is why it needs Node 24.7), and re-runs the
module acceptance, interface conformance, compatibility and hub forwarding rules. It exits non-zero
on any disagreement.

## Continuous integration

Sparrow's checks are suites of the monorepo's CI (`scripts/ci/suites/sparrow-*`), which a pull request runs
when its paths touch Sparrow, and runs the same way locally with `scripts/ci/run SUITE`: **sparrow-go**
(`go vet`, `gofmt -l`, `go test -race ./...` in `go/`), **sparrow-signin** and **sparrow-upgrade**,
**sparrow-vectors** (regenerate with `tools/vectorgen-go`, `git diff --exit-code test-vectors`, then
`tools/verify-js`), **sparrow-browser** (`TestBrowser` in headless Chromium; `SPARROW_CHROMIUM` picks another
binary), **sparrow-js** (type check and the tests of `packages/sparrow`, Go interop and differential included,
and of `packages/client`) and **sparrow-spec**. Nightly, **sparrow-fuzz** runs every Go fuzz target for 15 s
and the TypeScript fuzzing at 50000 inputs a target, and **sparrow-js-node20** the TypeScript tests on Node 20.
See `go/README.md` for running the fuzzers and the network-fault tests locally, and `packages/sparrow/README.md`
for the TypeScript tests.

## Releases

A tag `vX.Y.Z` (or `vX.Y.Z-rc.N`, a pre-release) of the repository publishes Sparrow to Aiviarium's Forgejo, which anyone may download from: `sparrow-<os>-<arch>[.exe]` for linux amd64 and arm64, darwin amd64 and arm64, and windows amd64, the JS packages as `sparrow-X.Y.Z.tgz` and `sparrow-client-X.Y.Z.tgz`, `SHA256SUMS` and `release.json` in the generic package `sparrow` (`https://forge.helight.dev/api/packages/aiviarium/generic/sparrow/vX.Y.Z/`, with the newest tag in `latest/latest`); `@aiviarium/sparrow` and `@aiviarium/sparrow-client` in its npm registry (a pre-release under the dist-tag `next`); and the Go modules `go`, `signin` and `upgrade` in its Go registry. `sparrow version` prints the stamped version (`0.0.0-dev+<commit>` for a build that isn't a release), and `sparrow version --json` prints the `release.json`. To rehearse without publishing, run `gh workflow run release.yml --ref BRANCH` and take the artifacts, or run `scripts/dist.sh [VERSION]` locally.

To use a Go module, take it through the registry, since the repository is private: `GOPROXY=https://forge.helight.dev/api/packages/aiviarium/go,https://proxy.golang.org,direct GONOSUMDB=github.com/aiviarium/aiviarium go get github.com/aiviarium/sparrow/go@vX.Y.Z` (or `go env -w` the two settings). `GONOSUMDB` leaves the modules out of the public checksum database, which can't read them; don't set `GOPRIVATE` for them, as it also skips the proxy.

To use a package, point the `@aiviarium` scope at Aiviarium's Forgejo registry (`echo '@aiviarium:registry=https://forge.helight.dev/api/packages/aiviarium/npm/' >> .npmrc`, or the same `[install.scopes]` entry in `bunfig.toml`) and add it by name, for example `bun add @aiviarium/sparrow-client@X.Y.Z`. `sparrow-client` depends on `sparrow` at the same version, so adding it alone pulls both. Each release also keeps the tarballs under `https://forge.helight.dev/api/packages/aiviarium/generic/sparrow/vX.Y.Z/`; to check a download against `SHA256SUMS`, fetch both into one folder and run `sha256sum -c --ignore-missing SHA256SUMS`. `scripts/dist.sh` needs `npm ci` first.
