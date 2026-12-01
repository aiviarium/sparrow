# Sparrow

Sparrow is a binary, bidirectional, streaming RPC protocol. At session start the server sends a
schema describing its services and types; after that, messages refer to methods, types and enum
values by compact numeric IDs, so a client can call services it was never compiled against.
Messages are CBOR, the primary transport is WebTransport (WebSocket as fallback, and a pipe binding
for peers on one machine, such as a process and the extensions it starts), and the reference server is
Go. Browsers can be full clients, but servers and services call each other just as well, with no
browser involved.

**Status: draft.** The spec is a working draft and will change; so will the vectors.

Dual-licensed under MIT (`LICENSE-MIT`) or Apache-2.0 (`LICENSE-APACHE`), at your option.

## Repository layout

```
spec/                      The protocol: core.md (with the Web and Hub profiles), hub-admin.md, ui.md (web modules'
                           UI contract) and reference-server.md (design note for the Go server, not part of the spec)
test-vectors/              Test vectors, one JSON file per area, and their format (README.md); scenarios/ holds
                           behaviour scenarios, scripted message sequences with expected outcomes
go/                        Go reference implementation and hub, module github.com/aiviarium/sparrow/go (go/README.md);
                           go/webclient embeds the web client, built from packages/ (go/webclient/README.md)
packages/                  The JavaScript packages, one npm workspace (npm ci at the repository root):
  sparrow/                   @aiviarium/sparrow: CBOR, wire format, schemas, sessions, pipe/WebSocket/memory bindings
  client/                    @aiviarium/sparrow-client: Web Profile client, module verifier, snapshots, the hull
  ui/                        @aiviarium/sparrow-ui: hub UI and UI kit (served to modules as @aiviarium/sparrow-client/ui)
desktop-electron/          The desktop app (primary): Electron, with the Go side as a sidecar
desktop/                   The slim desktop app on Wails and the system webview; desktop/core is shared with Electron
e2e/browser/               Browser end-to-end test: a minimal page in headless Chromium (Playwright)
e2e/ui/                    Browser tests of the UI kit and shells against the playground (Playwright)
tools/vectorgen-go/        Go program that generates the vectors (canonical reference)
tools/verify-js/           Independent Node.js verifier (cbor2 + node:crypto)
plans/                     Design plans that are not part of the spec
.github/workflows/         ci.yml (every push), web.yml (rebuilds go/webclient/dist on main), release.yml
```

The core specification defines the protocol. Its bindings are WebTransport (4.5), WebSocket (4.6) and
the optional pipe binding (4.7): one ordered byte stream between peers on one machine, such as a
child process's standard input and output, where the started process is the client. Both
implementations have it (`go/transport/pipe`, `packages/sparrow/src/transport/pipe.ts`); the hub does not use it,
since a hub never starts processes. The TypeScript package exists for tools that run extensions as
child processes and speak Sparrow to them, with JavaScript extensions on a TypeScript runtime; it
has the pipe, WebSocket and in-memory bindings, and is tested against the vectors and against Go. [`spec/hub-admin.md`](spec/hub-admin.md) is the companion
document that section 10.9 of the core refers to: the standard interface through which a controller
configures any hub. [`spec/reference-server.md`](spec/reference-server.md) describes how the Go
reference server is built and configured; another hub may make every choice there differently and
still interoperate.

## Test vectors

Section 6.6 of the spec requires reference implementations to publish test vectors for facets,
interfaces, schemas, deltas and their hashes, so Go and JavaScript can confirm they agree. The vectors
cover encoding (including the nesting limit), framing, the handshake and
`params`, call and control messages, credit accounting, facets, interfaces, schemas, their hashes and
deltas, module signing, status codes, Hub Profile forwarding and the `sparrow.hub.admin` interface.
Behaviour scenarios in `test-vectors/scenarios/` script whole message sequences for session tests. See [`test-vectors/README.md`](test-vectors/README.md) for the file format and the
assumptions behind them.

All keys in the vectors are **test-only** keys derived from trivial seeds. Never trust them in a
real client.

### Regenerate (Go 1.24+)

```sh
cd tools/vectorgen-go
go run . -out ../../test-vectors
git diff --exit-code ../../test-vectors   # no output means the committed vectors are current
```

The generator is deterministic. It fails if its own checks fail, for example if the section 7.7
example no longer encodes to the bytes printed in the spec.

### Verify independently (Node 20+)

```sh
cd tools/verify-js
npm ci
node verify.mjs ../../test-vectors
```

The verifier also checks every scenario message. It re-encodes and decodes every CBOR item with cbor2 (a different CBOR implementation
from the generator's fxamacker/cbor). It recomputes schema canonical forms, deltas and hashes from
the inputs, re-derives keys, key_ids and Ed25519 signatures with `node:crypto`, and re-runs the
module acceptance, interface conformance, compatibility and hub forwarding rules. It exits non-zero
on any disagreement.

## Continuous integration

`.github/workflows/ci.yml` runs on every push and pull request, on Linux only; the macOS and Windows jobs (the
Electron builds and the Windows desktop build) run nightly, on a manual run, and on a pull request labelled
`platforms`. Its jobs: **go** (`go vet`,
`gofmt -l`, `go test -race ./...` in `go/`), **vectors** (regenerate with `tools/vectorgen-go`,
`git diff --exit-code test-vectors`, then `tools/verify-js`), **fuzz** (every Go fuzz target for
15 s, one job per package; failing inputs are kept as an artifact), **browser** (`TestBrowser`
in headless Chromium, installed with Playwright in that job; `SPARROW_CHROMIUM` picks another
binary), **ts** (Node 20 and 22: `npm ci`, type check, `npm test` in `packages/sparrow` with the Go interop and
differential tests; on Node 22 also a longer fuzz and differential run), **client** and **ui** (the other two
packages, the UI with its browser tests), **desktop** and **electron**. See `go/README.md` for running the fuzzers
and the network-fault tests locally, and `packages/sparrow/README.md` for the TypeScript tests.
