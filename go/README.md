# Sparrow: Go reference implementation

Module `github.com/aiviarium/sparrow/go`, Go 1.27, implementing the Sparrow spec
([`spec/sparrow`](../spec/sparrow), with `sparrow.hub.admin` v1 as `sparrow.hub_admin`): the encoding, wire format,
schema model (below); the sessions, transports and the node library
(`session/README.md`); the hub, `sparrow.hub.admin` and the `sparrow hub` program (section "Hub"
below); and the Web Profile server (section "Web Profile" below).

| Package | Purpose |
| --- | --- |
| `cbor` | Minimal CBOR layer: preferred-serialization encoders, a zero-copy pull decoder, `Validate` for the Sparrow subset (sparrow.encoding.allowed_cbor: definite lengths, UTF-8, unique keys, tags 1/37 only, no `undefined`, depth 64), `Canonical` (Core Deterministic Encoding), a generic value tree. |
| `wire` | QUIC varints, length-prefixed framing with `maxMessageSize`, stream header byte (sparrow.streams.stream_kinds), kind ranges (sparrow.encoding.envelope), typed messages for every kind of sparrow.session.messages, sparrow.session.control and sparrow.rpc.call_messages with payloads kept as raw CBOR, metadata (sigil keys 32-37), params with defaults, credit accounting (sparrow.rpc.flow_control), hub relay helpers (call-ID rewrite, request forwarding). |
| `status` | Status codes (8), WebTransport / WebSocket close-code mapping, reason truncation at a UTF-8 boundary. |
| `schema` | The facet model (6): types, CBOR codec, canonical form and hashes, validation (a reserved facet this spec does not define is ignored, sparrow.schema.ids.unknown_reserved_facets), compatibility (sparrow.schema.evolution), interface conformance on wire shapes (sparrow.schema.interfaces), deltas and per-session schema state (sparrow.schema.canonical_form). |
| `value` | Schema-driven payload encoder/decoder: positional structs with trailing-null omission, sparse structs, enums, unions, `dynamic`, `symbol`, byte-stream tokens. |
| `hybridsig` | The composite signature `mldsa65-ed25519`, MLDSA65-Ed25519-SHA512 of RFC 10073 (sparrow.security.composite): ML-DSA-65 and Ed25519 over one message representative, valid only when both verify. Standard library only (`crypto/mldsa`). Tested against the RFC's published vectors (`testdata/`). |
| `releasesig` | Release signatures (sparrow.compat.signatures): `SHA256SUMS.sig` is one line, `mldsa65-ed25519` and a `hybridsig` signature of `SHA256SUMS` with the context `aiviarium release SHA256SUMS`. `Check` passes a signature by a built-in key (`keys.txt`: the current key and, during a rotation, the next), fails a bad one with `ErrBadSignature`, and warns on a missing one. |
| `names` | Name grammars: facet names, node IDs, imported names, principals (sparrow.schema.ids and sparrow.hub). |
| `compat` | Release compatibility (`spec/sparrow/compat.spar`): the `release.json` manifest (`ParseManifest`, `Manifest.Validate`), `Check` of `requires` against `provides`, `Message` (and `ProtocolMessage`) as the one function that words a problem, `ProvidesFromSchema` from a hub's `sparrow.interfaces` annotation, and `FacetsImplementing` by interface name and caret range. Shared vectors: `compat.json`; the TypeScript twin is `compat.ts`. |
| `interfacesiface` | The `sparrow.interfaces` v1 interface, which serves interface documents by their hash: `Interface()`, `Facet(id)`, `InterfaceHash()`. |
| `nodesiface` | The `sparrow.nodes` v1 interface, which tells a session which of its facets are offline: `Interface()`, `Facet(id)`, `InterfaceHash()`, `EncodeNodeStatus`, `DecodeNodeStatus`. |
| `lang` | The Sparrow language core: the parser, checker, formatter, evaluator, resolver and the core standard packages (`lang/std`), the facet and protocol projections (`lang/rpc`) and their generators (`lang/gen`), git packages (`lang/packages`), and the `check`, `fmt`, `generate` and `install` commands (`lang/cli`, `lang/gen`). Other tools register what they add: check stages, standard-package sources, commands and setup steps. Nothing here imports `heron/`; a test fails if it does, and the core's tests read the spec and Heron's `std/spec` from the checkout. |
| `viewsiface` | The `sparrow.views` 2 interface (sparrow.views): `Interface()`, `Facet(id)`, `InterfaceHash()`; the view model and its `Encode` and `Decode`; `Derive` and `DeriveThing`, the main view of a facet and the view of one of its things, and `ThingViews`; the descriptions (`Title`, `NameInWords`, `ConstraintsOf`, `Examples`, `Unit`, `MediaType`, `ToneName`), the `Roles` of a struct's fields, the `EffectOf` a method, and `Authored`. |
| `adminiface` | The `sparrow.hub.admin` v1 interface (sparrow.hub_admin): `Interface()`, `Facet(id)`, `InterfaceHash()`, type, method and sigil IDs. |
| `session`, `transport/...`, `node`, `sparrow echo` | See `session/README.md`. The bindings are `transport/webtransport`, `transport/websocket`, `transport/pipe` (sparrow.streams.pipe: a process the program starts, or its own standard input and output; the hub does not use it) and `transport/mem` (tests). `sparrow echo` dials in to a hub (`-hub`) or waits to be dialed (`-listen`). |
| `admin` | `sparrow.hub.admin` v1: the document (CBOR and JSON forms), validation, revisions, confirmation and rollback, stored secrets, watch, persistence in a data directory, the facet handler and a client. One `Manager` serves the hub's document and each slice's, which share a lock (`Options.Lock`), and take what depends on the other documents from `Options.Env`. Revision and node states are the sigils `RevisionState.*` and `NodeState.*`; their `String` methods, and the JSON output of `sparrow admin`, give the value name alone (`pending`, `connected`, ...). |
| `hub` | The Hub Profile (sparrow.hub): node links (nodes dial in, or the hub dials them; it never starts nodes), composition, authorization, forwarding, call contexts, offline nodes, federation, and the controller slices of its document (a manager and the facet `sparrow.hub.slice.<id>` each, state in `slices/<id>/` of the data directory). |
| `assets` | Content-addressed assets (sparrow.assets): hashes, the manifest a facet's `sparrow.assets` annotation names (`Decode`, `Encode`, `ManifestHash`), `Dir`, a store of files found by the hash of their contents, and `Reader`, which checks every asset against its hash, keeps decoded manifests and says what facets reach (`Reach`); `Facet(id)` and the input of `get_asset` for `sparrow.web.assets` (generated by `assets/heron/generate.sh`). |
| `web` | The Web Profile (sparrow.web): `/sparrow/connect`, tickets, the schema resource, the asset endpoint, and a client that checks what it fetches against its hash. |
| `cmd/sparrow` | The `sparrow` program: `sparrow hub` (the reference server), `sparrow admin` (a controller for `sparrow.hub.admin`), `sparrow echo` (an example node), the language's commands `check`, `fmt`, `generate` and `install` (from `lang`, the same code `heron` runs) and the client commands. |
| `cmd/relsign` | Release signing in CI. `relsign keygen FILE` makes the release key: it writes the private key to FILE (mode 0600) and prints the line for `releasesig/keys.txt`. `relsign sign SHA256SUMS` signs with the key in `$AIVIARIUM_RELEASE_SIGNING_KEY` (never an argument), and refuses a key that `keys.txt` doesn't list. `relsign verify SHA256SUMS` checks a release. |
| `cmd/sparrow-interop` | Tests only: the Go side of the TypeScript interop tests (`../packages/sparrow/test/interop.test.ts`) over the pipe binding, as the started client (`client`) or the starting server (`server CMD...`). |
| `conformance` | Tests only: checks the library against every vector in `../test-vectors`, and the messages of every behaviour scenario in `../test-vectors/scenarios`. |
| `netsimtest`, `internal/netsim` | Tests only: the hub, clients and nodes through simulated bad networks (section "Network faults"). |
| `internal/fuzzseed` | Fuzz corpus seeds from the test vectors. |

The vectors and this library use the same error vocabulary (`reserved_facet_id`, `invalid_notification`, ...).

## Using it from another module

```sh
go get github.com/aiviarium/sparrow/go@latest     # or @<commit>
```

```go
import "github.com/aiviarium/sparrow/go/session"
```

The module lives in the `go/` directory of `github.com/aiviarium/sparrow`, so its release tags are named `go/vX.Y.Z`.

## Testing

```sh
go vet ./...
go test -race ./...                 # unit tests and all test vectors
go test ./conformance -v            # prints "vector coverage: N/N vectors checked and passing"
make bench-hub                      # from the repository root: the hub at fleet scale (below)
```

`make bench-hub` runs `go/hub/scale_test.go` (build tag `hubbench`, so the normal suite skips it): a
hub with 100 nodes of 100 feature facets each, the same 100 definitions on every node, and 20 client
sessions that see all 10,001 facets, then the 300-node shape of three distinct facets per node. It
checks the budgets of the first shape (schema under 2 MB, under 30 MiB per see-everything session,
every commit reaching every session within 2 s) and that a node's facet change composes and updates
only the views that see the node. `HUBBENCH_NODES`, `HUBBENCH_FACETS`, `HUBBENCH_HOSTS` and
`HUBBENCH_SHAPES` change the sizes.

The suite runs in a few seconds (`go test ./...` about 5 s, `-race` about 15 s on 4 cores): tests run
in parallel, the protocol timers are set to milliseconds where a test only waits for something to
happen, and a test that checks a timeout runs it on a fake clock (`internal/testutil.FakeClock`) and
advances it, so no test sleeps for a protocol timer. `testutil.Eventually`, `Never` and `WaitFor`
poll with a short tick; the sparrow echo binary is built once per package (`TestMain`). Loaded:

```sh
go test -race -count=5 -p 4 ./hub ./cmd/... ./session ./web ./netsimtest ./transport/...   # about 35 s
```

The conformance suite fails if any vector is left unchecked. Set `SPARROW_VECTORS` to test against
another vector directory. `github.com/fxamacker/cbor/v2` is used only by tests, as a differential
reference for float widths and Core Deterministic Encoding.

### Fuzzing

Every parser of untrusted input has a Go native fuzz target, seeded from every hex and short text
string of `../test-vectors` (`internal/fuzzseed`) and from hand-written inputs:

| Package | Targets |
| --- | --- |
| `cbor` | `FuzzValidate` (validation, canonical form, tree round trip), `FuzzDifferential` (against fxamacker/cbor), `FuzzDecoder` (the pull decoder) |
| `wire` | `FuzzDecode` (every message kind, params, metadata, call-ID rewrite, forwarding), `FuzzFrameReader`, `FuzzVarint` |
| `transport/pipe` | `FuzzConn` (the pipe binding's reads: limit, empty and truncated frames) |
| `session` | `FuzzClientHandshake`, `FuzzServerHandshake` (arbitrary first messages each way), `FuzzServerMessages` (an established session) |
| `schema` | `FuzzSchema` (schema, facet, interface, delta, type ref; canonical form and hashes), `FuzzDelta` (deltas applied to valid schemas), `FuzzFacetPair` (compatibility, conformance) |
| `value` | `FuzzDecode` (a fixed facet), `FuzzDecodeWithFacet` (arbitrary facet, type and value) |
| `web` | `FuzzTicket` (JWT tickets) |
| `assets` | `FuzzManifest` (manifests: what is accepted encodes back to a valid one) |
| `hybridsig` | `FuzzVerify` (public keys and signatures) |
| `names` | `FuzzNames` (every grammar against a regular expression) |
| `admin` | `FuzzDecode` (document, CommitRequest, validation, JSON form), `FuzzConfigJSON` |
| `hub` | `FuzzDecider` (arbitrary grants) |

The properties: no panic, no hang (the session targets fail an iteration that runs 10 s), allocation
bounded by the input (the frame reader grows its buffer with the bytes that arrive), and round trips
(decode, encode, decode gives the same bytes; canonical forms stable) where they apply. `go test`
runs only the seed corpus and the inputs in `testdata/fuzz` (crashers found earlier, kept as
regression tests). To fuzz, one target per run:

```sh
go test ./wire -run '^$' -fuzz '^FuzzFrameReader$' -fuzztime 2m
go test -list '^Fuzz' ./web                        # a package's targets
```

A failing input is written to `<package>/testdata/fuzz/<target>/`: commit it with the fix. The
generated corpus stays in `$(go env GOCACHE)/fuzz`. CI fuzzes every target for 15 s.

### Network faults

`internal/netsim` is a UDP proxy (loss, latency and jitter, reordering, duplication, a black hole in
one or both directions, NAT rebinding) and a TCP proxy (writes cut into tiny pieces, delays, stalls,
resets after n bytes). `netsimtest` puts them between an in-process hub, a client and a node on real
WebTransport and WebSocket listeners: every kind of call over lossy QUIC links, dead links of a
dial-in node and of a dialed node (offline rules of sparrow.hub.offline, reconnection), NAT rebinding, choppy TCP,
resets mid-message and mid-handshake, stalls. The pipe binding gets the same faults: the hub serves
pipe links on a TCP listener (as it would a unix socket), and node "work" also runs as a child
process on its standard input and output that is killed in the middle of a call and of a download
(`netsimtest/pipe_test.go`). After each fault no session counts a call and no goroutine is left.
quic-go's timers come from `webtransport.ServerOptions.QUICConfig`,
`node.DialOptions.QUICConfig` and `hub.Options.DialQUICConfig`, so a dead link is noticed within a
second. Faults are seeded from the test name; the seed is logged, and `NETSIM_SEED` repeats a run
(`NETSIM_LOG=1` prints the hub's log):

```sh
go test ./netsimtest -v                    # about 4 s
NETSIM_SEED=123 go test ./netsimtest -run TestLossyWebTransport -v
```

## Choices worth knowing

- Receivers accept integers and lengths that are not in shortest form (sparrow.encoding.allowed_cbor binds senders);
  `cbor.Options.RequirePreferred` turns on strict checking. Senders always write preferred form,
  and map keys in deterministic order.
- Every integer a message defines itself lies within ±(2^53 - 1) (sparrow.encoding.allowed_cbor, `cbor.MaxSafeInt`):
  `wire.Decode` refuses a larger kind, call ID, facet, method or sigil ID, token, credit amount,
  count, epoch, nonce, `retry_after_ms`, version, params value, metadata sigil key, deadline or
  credit value, or `AuthStatus` timestamp as malformed (`protocol_error`); the schema codec refuses
  larger IDs, and the value codec larger tokens, sigils, type IDs, tags and integer timestamps (an
  integral float timestamp beyond the bound is sent as a float). `int` and `uint` values keep their
  64-bit range. Web Profile tickets with a time claim beyond the bound are refused.
- The 64-level nesting limit applies to the whole message: arrays, maps and tags count, the outermost
  array is level 1, and scalars add no level (so 64 nested arrays holding a uint are accepted).
- Received `params` are checked with `wire.Params.Validate` (minimums of sparrow.session.messages); unknown keys are kept
  in `Params.Extra` and otherwise ignored.
- A facet with a reserved ID (below 16) is skipped, not refused: its checks do not run, and the schema hash still covers it.
- A notification must have output unit and no `[4]` in its input; TypeIds 12-31 are reserved
  (`reserved_type_id`); an interface's reachability ignores references inside tombstones.
- `Compatible` rejects making a required field optional and changing the type of a field or variant
  as (or after) it becomes a tombstone.
- `[4]` inside a `dynamic` value cannot be ruled out by schema validation (any named type may be
  sent as `dynamic`); `value` rejects it when encoding or decoding.
- A message that counts zero bytes of credit (an empty `Bytes` chunk, `End`) is never held back
  (`CreditWindow.CanSendCounted`) and never a credit violation.
- `node.FacetBuilder.Enum` names value sigils `<Enum>.<value>`; validation refuses two sigils of one
  name in a facet or interface (`duplicate_sigil_name`, sparrow.schema.interfaces) and a kind-0 sigil listed by two
  enums (`sigil_in_two_enums`).
- Timestamps (`cbor.Time`) are written as integer seconds whenever there is no fraction, also for
  a float `Time` such as 2.0; `cbor.FromTime` converts a `time.Time`, `Time.Time` and
  `Time.UnixMilli` convert back (`UnixMilli` rounds to the nearest millisecond, halves toward the
  later time, as sparrow.schema.types asks of an implementation that keeps exactly milliseconds and as the
  TypeScript implementation does). The value codec refuses NaN and infinite timestamps.
- `transport/pipe`: `Spawn` reaps the child it starts (killed `Options.KillAfter` after the
  connection ended if it has not exited; `Conn.Wait` returns its exit status); `Close` finishes this
  side's direction after the message being written and waits up to `Options.Linger` for the peer.
- `transport/pipe` on a unix socket: `Listen` (socket file mode 0600 by default, a stale socket file
  replaced, a live one refused) and `DialUnix`. `Conn.Peer` gives the other process's uid, gid and
  pid as the kernel recorded them at connect time (`SO_PEERCRED`, Linux only; `ok` is false
  elsewhere and for other byte streams), so a server can authorize by them in
  `session.Config.Authenticate`.

## Hub

With no configuration, `sparrow hub` runs the local hub (state in `~/.local/state/sparrow/hub`, loopback only, port 7443), and `sparrow facets`, `call` and the other client commands find it when no `-hub` is given. The rest of this section configures a hub by hand.

```sh
go build -o bin/ ./cmd/sparrow
cat > hub.json <<'JSON'
{ "webtransport": "127.0.0.1:4433", "websocket": "127.0.0.1:4434", "selfSigned": true,
  "dataDir": "./data", "bootstrap": [{"principal": "user:admin", "credential": "change-me"}],
  "tokens": [{"token": "alice", "principal": "user:alice"}] }
JSON
bin/sparrow hub -config hub.json -addr-file addrs.json     # logs the certificate hash and SPKI pin
A="bin/sparrow admin -url https://127.0.0.1:4433/sparrow/wt -token change-me -cert-hash <hash>"
$A set-secret echo-link echo-credential                     # what the dial-in node presents
$A set-secret notes-link hub-credential                     # what the hub presents to a dialed node
bin/sparrow echo -id notes -listen 127.0.0.1:5533 -credential hub-credential -key-file notes.key &
#   prints {"webtransport":"https://127.0.0.1:5533/sparrow/node","pin":"<hex>"}
cat > doc.json <<'JSON'
{ "nodes": {"echo":  {"link": {"credential": "echo-link"}},
            "notes": {"link": {"dial": {"url": "https://127.0.0.1:5533/sparrow/node", "pin": "<hex>", "credential": "notes-link"}}}},
  "grants": [{"principal": "user:alice", "target": "echo", "level": "use"},
             {"principal": "user:alice", "target": "notes", "level": "use"}] }
JSON
$A commit -confirm-within 10000 -confirm doc.json
bin/sparrow echo -id echo -hub https://127.0.0.1:4433/sparrow/wt -hub-pin <pin> -credential echo-credential &
```

The hub never starts, installs or supervises nodes: whatever runs them (here a shell, elsewhere an
orchestrator or a service manager) starts them and hands a dial-in node the hub's URL and its
credential, or registers a listening node's URL and SPKI pin in the document.

The static file (`cmd/sparrow.Config`) holds listen addresses, TLS (or `selfSigned`), the data
directory, bootstrap administrators and optional static bearer tokens; everything else is committed
through `sparrow.hub.admin`. The spec's sparrow.reference_server describes the design and the hub-specific
choices (grants, extensions, crash policy, persistence files).

`listen` replaces `webtransport` and `websocket` with addresses that each serve WebSocket, the Web
Profile and the hosted protocols on TCP and WebTransport on UDP at one port, over TLS:
`[{"addr": "127.0.0.1:7443", "host": "hub.example.test", "signIn": true, "proxyProtocol": true}]`.
`signIn` makes every session and hosted call there bring a credential although `anonymous` is on.
`proxyProtocol` takes a PROXY protocol version 2 header at the start of each TCP connection as
its source, for the local end of a relay; it is off by default and allowed only on a loopback address,
since only a program on the hub's machine may name a connection's source. UDP (WebTransport) takes no
header.

API: `hub.New(hub.Options{Store, Bootstrap, ...})` opens the state and applies the persisted document;
`Hub.ServeConn(ctx, conn)` runs any accepted connection (a client, a dial-in node or peer hub);
`WebTransportHandler` / `WebSocketHandler` mount it on listeners; `Close(grace)` sends `GoAway(going_away)`
to every session (also those still in the handshake), stops the nodes and returns once the connections
have finished closing. The hub decides every call by the `grants` of the document, plus the fixed
grants (sparrow.hub.authorization).

Choices worth knowing (details in sparrow.reference_server):

- Each session gets its own schema (`session.Config.SchemaFor`): the hub's facets and the node facets
  visible to its principal (`node:<id>` for nodes and peers), never the session's own facets, never
  imported facets towards a peer, plus `sparrow.defaults`. Facet IDs come from a persisted table keyed
  by (node ID, facet name, major); a counter that only grows means retired IDs are never handed out
  again. The last definition of every ID is persisted too: a node reconnecting (or updating) with a
  facet that is not a compatible successor has that facet quarantined while keeping the rest of the node
  online and keeping the last admitted definition in the table, also across restarts. Quarantined
  facets are reported to the node in `sparrow.quarantined` and in `sparrow.hub.admin` node events.
- A node's update, or the change any new session of a node brings (dialed or dial-in), is dispatched to
  every session whose view changes without waiting for downstream acks or closing slow sessions
  (`NoAckTimeout`); while an update is unacknowledged, unchanged facets keep working and calls to
  changed facets wait for `SchemaAck` under the call's deadline. The node library gives its hub at
  least 10 s.
- Dial-in: only an enabled node configured to dial in has a dial-in credential; anything else is
  `GoAway(unauthenticated)`. A node that is removed or disabled, or whose link or `peer` setting
  changes, has its session ended at once: its running calls end with `unavailable`, so do the calls
  it made through the hub (cancelled downstream), then `GoAway(unauthenticated)` to a node that
  dialed in or `GoAway(going_away)` to a node the hub dialed; it is dialed anew or waited for while
  still configured and enabled. `AuthRefresh` on a dial-in node or peer link is
  `GoAway(unauthenticated)` (on a dialed link the node is the server, and the session refuses it as
  `protocol_error`).
  A node that is not yet seen lists no facets. At a node's `maxConcurrentCalls` further calls get
  `resource_exhausted` at once. Calls from a peer hub never carry a `context` (one that does, or that names
  a `peer:` principal, gets `permission_denied`), the hub sends none to a peer, and a call acting for
  a `peer:` principal is never forwarded to another peer.
- Client sessions whose credential has a login session and an end (Web Profile tickets) get
  `AuthStatus` 60 s before the end and `GoAway(unauthenticated)` at the end; `AuthRefresh` for the same
  principal and login session extends them (`Actor.LoginSession`, `Actor.Expires`).
- Interfaces: the hub verifies `implements` against the interface documents it holds: the built-in ones
  (`sparrow.hub.admin`, `sparrow.interfaces`), `Options.Interfaces`, and
  the ones it gained. A node, or a peer for the facets it exports, lists the canonical encodings of the
  documents its facets claim in the top-level schema annotation `sparrow.interfaceDocuments`
  (`schema.EncodeInterfaceDocuments`; `node` fills it from `FacetBuilder.Implements` and
  `node.Options.Interfaces`), in the same message as the facets. The hub keeps one only while a listed
  facet claims it, in `interfaces.cbor` of the data directory, with the last known facets. A claim that
  fails or names a hash for which no document is held quarantines only that facet, and heals without
  reconnect when the hub gains the document. Every hub publishes `sparrow.interfaces` v1
  (`interfacesiface`): `get(hash)` answers the canonical encoding of a held document, to every principal.
- Node status: every hub publishes `sparrow.nodes` v1 (`nodesiface`) to every principal. `watch` streams
  the complete set of offline facet IDs of the caller's schema, in ascending order, at once and then
  whenever it differs, after a delay of 250 ms on `Options.Clock` that merges quick changes. A facet is
  offline when its node has no routed session; a facet imported from a peer also when the link is down
  or when the peer reports it offline through its own `sparrow.nodes`, which the hub watches over every
  peer link and mount (restarting with a backoff of 1 s to 30 s). A status change never changes a schema.
- Views: every hub publishes `sparrow.views` 2 (`viewsiface`) to every principal. `open` names a facet of the
  caller's schema and streams the facet's authored view of that name (its `sparrow.views` annotation) or, for
  the main view of a facet that authors none and the view of each of its things (a collection of the things
  it lists, a record of one), the view the hub derives for the caller (`viewsiface.Derive` and `DeriveThing`),
  and sends it again, whole, when the facet's definition is replaced (once the caller has acknowledged it) or
  the caller's level on it changes, and ends with `not_found` when the facet leaves the schema.
- Mounts: a node whose link is `mount` is dialed as a client of another hub, its upstream, which the hub
  keeps connected like a dialed node (the backoff of a mount runs on `Options.Clock`). A key mount signs
  in with the Ed25519 seed its secret holds, at an `https` or `wss` session endpoint. A login mount posts
  to `/sparrow/connect` at its origin, with no `client`, and a token of the credential source its static
  configuration names (`Options.CredentialSources`; `client.TokenSource`), and keeps the ticket fresh;
  an upstream that refuses the token gets one more try at once with a forced token, then the usual
  backoff. A `pin` replaces the check of the certificate chain at the session endpoint and at
  `/sparrow/connect`. The hub sends no client schema, so the upstream cannot call through a mount. The
  upstream's facets are listed as `<id>/<name>`, except those whose names hold `/` and its own `sparrow`
  and `sparrow.*` facets; the interface documents they claim are fetched from the upstream's
  `sparrow.interfaces` first. Calls go on without `context`, `principal` and `groups`, after the hub's
  own grants (on the `<id>/...` names) allowed them; the upstream decides by the mount's principal. A call
  that came from a peer, or that a node makes with the context of one, is never forwarded over a mount,
  and mounted facets are never listed to a peer. `Hub.Redial(id)` makes a mount try again at once, and
  `Hub.LinkEndpoint(id)` names the endpoint its session uses.
- Contexts are 16 random bytes, bound to the node link they were issued on, valid while the call is
  open and 2 s after (never after its deadline); when the grace period ends the hub ends nested calls
  still carrying it with `permission_denied` (Error to the node, Cancel to the callee).
- Calls to a node that is not connected wait up to the connect timeout (`Options.ConnectTimeout`,
  static key `connectTimeoutMs`, default 10 s) for it to connect, then fail with `unavailable`
  (`unimplemented` at once if the node is removed or disabled meanwhile); notifications to it are
  dropped.
- Dialed nodes: the TLS chain is not verified, only the SHA-256 of the leaf's SubjectPublicKeyInfo
  (the pin); `https` dials WebTransport, `wss` WebSocket. The hub redials with backoff (about
  500 ms doubling to 30 s); a call that starts waiting for the node makes it dial at once unless an
  attempt is under way, and then every 250 ms or sooner while calls wait.
- With `selfSigned`, the certificate's key is kept in the data directory, so the SPKI pin that
  dial-in nodes may check (`sparrow echo -hub-pin`) survives restarts.
- Calls (sparrow.rpc.call_lifetime and sparrow.rpc.concurrency): as callee a session stops counting and forgets a call at its own final message,
  also while the caller's half is still open; the caller counts it until it has seen that message.

Timers: every one is an option, with the spec's or this hub's default. `hub.Options`:
`ConnectTimeout` (10 s), `ContextGrace` (2 s),
`ExpiryWarning` (60 s), `DialTimeout` (10 s per attempt), `RedialBackoff` / `RedialBackoffMax`
(500 ms / 30 s), `WaitingRedial` (250 ms), `ShutdownSessionWait` (6 s), `TransportLinger` (3 s),
`DialLinger` (WebTransport's 2 s); the connect timeout, context grace, authentication expiry and
confirmation deadlines run on `Options.Clock`. Sessions take theirs from `session.Config` (through
`Options.Session`), including their own `Clock`; the node library from `node.DialOptions`
(`Backoff`, `BackoffMax`, `AttemptTimeout`); `sparrow echo` from `-backoff`, `-backoff-max`,
`-attempt-timeout`, `-shutdown-wait` and `-linger`; `sparrow hub` from the static keys
`connectTimeoutMs`, `redialBackoffMs`, `redialBackoffMaxMs`, `dialTimeoutMs` and `shutdownGraceMs`.

Limitations: the hub presents only `["link", credential]` when dialing (no mutual TLS); the hub never
calls a client's own facets (they are scoped to the client's session).

## Hub tests

```sh
go test -race ./admin ./hub ./cmd/...                  # unit and integration tests
go test -race -count=3 ./hub ./cmd/...                 # flakiness check
HUB_TEST_LOG=1 go test ./hub -run TestFederation -v     # with the hub's debug log
```

`hub` runs an in-process hub behind real WebTransport and WebSocket listeners, with the sparrow echo
binary run as separate processes (`internal/testutil.Proc`) that dial in over WebSocket or
WebTransport or wait to be dialed (SPKI pins), killed, stopped and restarted while calls wait for
them; in-process nodes that dial in or are dialed; three federated hubs; a fake clock for context
expiry and admin deadlines; restarts on the same data directory, which the node processes find again
by themselves; and every behaviour scenario of `../test-vectors/scenarios` through the hub to a node
(`TestScenariosThroughHub`). `cmd/sparrow` builds the binaries and drives them as an operator
would: the hub, `sparrow admin` and two sparrow echo processes (one dials in, one is dialed), SIGTERM,
restart on the same ports, cached schemas.

## Web Profile

```sh
cat > hub.json <<'JSON'
{ "webtransport": "127.0.0.1:4433", "websocket": "127.0.0.1:4434", "selfSigned": true, "dataDir": "./data",
  "bootstrap": [{"principal": "user:admin", "credential": "change-me"}],
  "tokens": [{"token": "alice", "principal": "user:alice"}],
  "web": true }
JSON
bin/sparrow hub -config hub.json -addr-file addrs.json     # addrs.json gets "web": "https://127.0.0.1:4434"
curl -k -H 'Authorization: Bearer alice' -H 'Content-Type: application/json' \
     -d '{"client": {"name": "x"}}' https://127.0.0.1:4434/sparrow/connect
```

A login mount's tokens come from a credential source of the static file,
`"credentialSources": {"office": {"tokenFile": "/etc/sparrow/office.token"}}`: the file holds the bearer token
and is read, trimmed, on every request, so replacing it rotates the token (nothing is cached). A node whose
link is `{"mount": {"login": {"origin": "https://hub.example.com", "source": "office", "pin": "<hex>"}}}`
then signs in with it; a commit that names an unknown source is invalid. Unknown keys are refused.

`"web": true` turns the profile on with the defaults. Package `web` serves `POST /sparrow/connect`
(static bearer tokens, or any `web.Authenticator`) and
`GET /sparrow/schema/{hash}` and `GET /sparrow/assets/{hash}` on both listeners; tickets go in `Hello` and
`AuthRefresh` as `["bearer", ticket]`. Details: sparrow.reference_server.web_profile.

Assets are files a facet's manifest lists, such as the views of a facet written with
`sparrow.facet(..., view_assets = true)`: `sparrow generate sparrow` writes them to `.spar/sparrow/assets/`,
named by their hash. `"assetsDir": "./assets"` is a directory of such files (any names; found by the hash
of their contents), which the hub serves to callers whose facets reach them and reads the view assets from;
the assets of a mounted facet come from its upstream, and those of a peer's from the peer, over the link
(`sparrow.web.assets`, which a hub lists on its peer links alone). Details: sparrow.assets.

People sign in through trusted issuers, a list in the static file (changing it needs a restart):
`"issuers": [{"issuer": "https://login.example.com", "clientId": "…", "audience": "…"}]`. Each has an
issuer ID, by default the host name of its URL (`"id"` sets it, and must when two issuers share a host); a
person it authenticates is `user:<subject>@<id>`, each group `group:<name>@<id>`, both
encoded as the Hub Profile says. `"caFile"` names a PEM file of the certificate authorities its TLS
certificate is checked against, for an issuer with a certificate of its own. `GET /sparrow/auth` lists the issuers, `sparrow login -issuer ID URL`
signs in to one, and a peer hub's call that names a person of a trusted issuer (or a key) acts as that
person, bounded by the peer's own grants. The hub refuses to start when a bootstrap administrator or a
static token names a principal with a trusted issuer's ID as its `@` suffix.

```sh
go test -race ./web ./cmd/sparrow        # unit tests, and the binary end to end (TestWebEndToEnd)
e2e/browser/run.sh                           # headless Chromium: WebTransport and WebSocket (TestBrowser)
```
