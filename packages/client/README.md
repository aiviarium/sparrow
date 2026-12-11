# Sparrow Web Client (`@aiviarium/sparrow-client`)

A small connection manager for the Sparrow Web Profile (sparrow.web), built on `@aiviarium/sparrow`. It has no UI and no CSS, and it loads no code from the hub.

- **Web Profile HTTP client (`web.ts`)**: `WebClient` posts `/sparrow/connect`, refreshes tickets and fetches the schema resource and assets, which it checks against their hash.
- **Assets (`assets.ts`)**: the manifest a facet's `sparrow.assets` annotation names (`facetManifestHash`, `decodeManifest`, `WebClient.fetchManifest`), `assetHash` and `assetUrl`, and `viewAssets`, the `sparrow.view` entries of a manifest by view name. A client ignores kinds it does not know.
- **Transport selection (`transport.ts`)**: WebTransport by default with WebSocket fallback and per-origin preference caching (sparrow.streams.selection).
- **Connection (`connection.ts`)**: `createHubConnection` / `HubConnection` connects to a hub, keeps the session and its schema current as `SchemaUpdate`s arrive, reconnects with backoff, and handles `AuthStatus` / `AuthRefresh`.
- **Sign-in (`oidc.ts`, `connect-uri.ts`)**: the OpenID Connect sign-in against the hub's `/sparrow/auth`, and connect URIs.
- **Code bridge (`code.ts`, the `@aiviarium/sparrow-client/code` entry)**: for a web asset a facet brings, bundled into its HTML document: `connect()` is the bridge to the client the asset runs in (JSON-RPC over `postMessage`: calls, `stream` for calls of any shape with bytes in and out, views to open, notices, kept state, theme), and `socketOf(call, input, output)` is a `WebSocket` stand-in over a call's bytes, for libraries that take one. It needs no hub connection and no Node.
- **Channels (`channels.ts`)**: `openChannel(session, facet, method, input, sink, signal)` makes a call of any shape in JSON, as the code bridge's `stream` does for the client that runs the code: the input is the method's JSON form with its byte streams written at their JSON pointers, the output goes to `sink` (items, bytes, the end), and every write is answered once the call's credit let its bytes go. The built-in shell and the VS Code extension open it on the person's own session.
- **Offline facets (`nodes.ts`)**: `watchNodeStatus` and `decodeNodeStatus` for `sparrow.nodes`.

**Connection states.** `conn.state.status` is `connecting` while a handshake runs, `connected` only once the session is ready (the hub's schema fetched, verified and applied, so `conn.schema` is current: `conn.session` is never a half-ready session), `disconnected` after a drop or a failed attempt, and `stopped`. Code that needs the hub calls `await conn.waitReady({ timeoutMs, signal })` instead of reading `conn.session` and failing while it comes up; it rejects with `unavailable` (`notDispatched`) naming what it waited for. It never retries a call: whether to repeat a write is the caller's decision. Reconnects wait from `minDelayMs` doubling to `maxDelayMs`, each with jitter, and start over after a successful connect; a GoAway's `retryAfterMs` replaces the step. `conn.onSchemaChange(cb)` and `conn.onConnectionChange(cb)` (or the same names in the options) report each new schema and each state change.

**Offline facets.** When the hub lists `sparrow.nodes`, the connection watches it whenever the state is `connected`. `conn.isOffline(facet)` (an ID or a name) says whether the hub reports that facet's node as down, and `conn.onNodeStatusChange(cb)` gets the set of offline IDs each time it changes. IDs that the schema doesn't list yet are kept. A dropped connection clears the set, so a facet is never shown offline over a link that is itself down: read `conn.state` for that. `watchNodeStatus` and `decodeNodeStatus` are exported for code that holds a session without a connection.

The connection keeps nothing between page loads: each start fetches the hub's schema, which the browser caches by hash.

```sh
bun install       # at the repository root, once
npm run typecheck
npm test

# Include the real Chromium browser E2E test (WebTransport, WebSocket fallback,
# live SchemaUpdate):
SPARROW_BROWSER=1 npm test

# Opt-in stress suites (skipped in default CI):
SPARROW_STRESS=1 npx vitest run test/stress.test.ts
(cd ../go && SPARROW_STRESS=1 go test -v -run TestStress ./hub)
```
