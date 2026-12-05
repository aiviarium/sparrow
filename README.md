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
  client/                    @aiviarium/sparrow-client: Web Profile client, module verifier, snapshots, the hull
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
deltas, module signing, status codes, Hub Profile forwarding and the `sparrow.hub.admin` interface.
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

A pull request's CI finishes within 5 minutes of the push, and a new job keeps to that: whatever takes
longer runs nightly and on main. `.github/workflows/ci.yml` runs on pull requests, on main, nightly and by
hand. Each job runs only when the change touches the paths it covers (on main, nightly and by hand all of
them), and the jobs run side by side; **ci** is the one status to require. Its jobs: **changes** (the paths,
and fails on a plan file such as `plans/`, `PLAN.md` or `STATUS.md`: what a change decides goes into the spec in aiviarium/specs, and open work into an issue), **go** (`go vet`,
`gofmt -l`, `go test -race ./...` in `go/`), **vectors** (regenerate with `tools/vectorgen-go`,
`git diff --exit-code test-vectors`, then `tools/verify-js`), **fuzz** (every Go fuzz target: for
5 s in two jobs on a pull request, for 15 s in a job per package otherwise; failing inputs are kept as an artifact), **browser** (`TestBrowser`
in headless Chromium, installed with Playwright in that job; `SPARROW_CHROMIUM` picks another
binary), **ts** (Node 20 and 22: `npm ci`, type check, `npm test` in `packages/sparrow` with the Go interop and
differential tests; on Node 22 also a longer fuzz and differential run), and **client** (`packages/client`). See `go/README.md` for running the fuzzers
and the network-fault tests locally, and `packages/sparrow/README.md` for the TypeScript tests.

## Releases

A tag `vX.Y.Z` (or `vX.Y.Z-rc.N`, a pre-release) publishes `sparrow-<os>-<arch>[.exe]` for linux amd64 and arm64, darwin amd64 and arm64, and windows amd64, with the JS packages `@aiviarium/sparrow` and `@aiviarium/sparrow-client` as `sparrow-X.Y.Z.tgz` and `sparrow-client-X.Y.Z.tgz` (there is no npm registry), `SHA256SUMS` and `release.json`, and pushes `go/vX.Y.Z` so `github.com/aiviarium/sparrow/go` resolves by version. `sparrow version` prints the stamped version (`0.0.0-dev+<commit>` for a build that isn't a release), and `sparrow version --json` prints the `release.json`. To rehearse without publishing, run `gh workflow run release.yml --ref BRANCH` and take the `dist` artifact, or run `scripts/dist.sh [VERSION]` locally.

To use a package, add its tarball by URL, for example `bun add https://github.com/aiviarium/sparrow/releases/download/vX.Y.Z/sparrow-X.Y.Z.tgz` (`npm install` takes the same URL). `sparrow-client` depends on the `sparrow` tarball of the same release by URL, so adding it alone pulls both. To check a download against `SHA256SUMS`, fetch both into one folder and run `sha256sum -c --ignore-missing SHA256SUMS`. `scripts/dist.sh` needs `npm ci` first, and `SPARROW_RELEASES_URL` points the tarballs' cross-references at a local server to try them before a release exists.
