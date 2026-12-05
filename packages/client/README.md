# Sparrow Web Client & Empty Hull (`@aiviarium/sparrow-client`)

Minimal, design-agnostic Web Profile client (sparrow.web) built on top of `@aiviarium/sparrow`:

- **Signing & Acceptance (`signing.ts`)**: Ed25519 verification (`crypto.subtle` or injectable), publisher certificates (`web.keys`), revocation lists (`web.revoked`), semver 2.0 & `hostApi` range checks, rollback protection, and `web.*` facet key filtering.
- **Web Profile HTTP Client (`web.ts`)**: `/sparrow/connect`, ticket refresh, hash-verified schema & module/asset fetching, and `ModuleLoader`.
- **Offline Snapshots (`snapshot.ts`)**: Canonical CBOR snapshot encoding/verification, rollback state machine (`Snapshots`), `MemorySnapshotStore`, and `IndexedDBSnapshotStore`.
- **Transport Selection (`transport.ts`)**: WebTransport by default with WebSocket fallback and per-origin preference caching (sparrow.streams.selection).
- **Empty Hull & Glue (`hull.ts`)**: `createHull` / `Hull` and `ModuleHost` — connects to a Sparrow hub, verifies and topologically loads signed ESM modules (including a primary shell module and dynamically dialed-in feature modules), handles `SchemaUpdate` reconciliation (`web.apply`), `AuthStatus` / `AuthRefresh`, and exposes a framework-agnostic `shared` runtime bag and `CapabilityRegistry` without baking in UI components or CSS.

**Connection states.** `hull.state.status` is `connecting` while a handshake or the schema reconcile runs, `connected` only once the session is ready (the hub's schema fetched, verified and applied, so `host.schema` is current; the modules load right after: `hull.session` and `host.session` are never a half-ready session), `offline` after a boot from a snapshot or a failed attempt with one cached, `disconnected` after a drop, and `stopped`. Modules that need the hub call `await host.waitReady({ timeoutMs, signal })` instead of reading `host.session` and throwing while it comes up; it rejects with `unavailable` (`notDispatched`) naming what it waited for. It never retries a call: whether to repeat a write is the caller's decision. Reconnects wait from `minDelayMs` doubling to `maxDelayMs`, each with jitter, and start over after a successful connect; a GoAway's `retryAfterMs` replaces the step.

**Offline facets.** When the hub lists `sparrow.nodes`, the hull watches it whenever the state is `connected`. `host.isOffline(facet)` (an ID or a name) says whether the hub reports that facet's node as down, and `host.onNodeStatusChange(cb)` gets the set of offline IDs each time it changes. IDs that the schema doesn't list yet are kept. A dropped connection clears the set, so a facet is never shown offline over a link that is itself down: read `hull.state` for that. `watchNodeStatus` and `decodeNodeStatus` are exported for code that holds a session without a hull.

This package has no UI and no CSS: a client such as Crow brings its own, and mounts its own modules beside the hub's with `hull.mountLocal`.

**Modules.** The hull keeps one registry of modules, the hub's (`web.modules`) and the page's (`mountLocal`), by identity: a module's facet and id. `hull.loadedModules()` lists every module mounted now with its `source` (`hub` or `local`), in mount order, and `hull.onModulesChange(cb)` (or `onModulesChanged` in the options) gets the list each time a module mounts or goes. A hub module with the identity of a page module replaces it while the hub offers it, and the page's runs again once the hub's goes. A module unmounted while one of its lazy parts loads leaves nothing mounted, and `loadLazy` rejects. A schema update that waits for the user (`web.apply` `prompt` or `reload`) becomes the snapshot an offline start boots only once it is applied.

```sh
npm ci            # at the repository root, once
npm run typecheck
npm test

# Include the real Chromium browser E2E test (WebTransport, WebSocket fallback,
# WebCrypto Ed25519, blob ESM, CSS assets, IndexedDB snapshots, live SchemaUpdate):
SPARROW_BROWSER=1 npm test

# Opt-in stress suites (skipped in default CI):
SPARROW_STRESS=1 npx vitest run test/stress.test.ts
(cd ../go && SPARROW_STRESS=1 go test -v -run TestStress ./hub)
```
