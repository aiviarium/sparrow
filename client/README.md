# Sparrow Web Client & Empty Hull (`@aiviarium/sparrow-client`)

Minimal, design-agnostic Web Profile client (spec section 9) built on top of `@aiviarium/sparrow`:

- **Signing & Acceptance (`signing.ts`)**: Ed25519 verification (`crypto.subtle` or injectable), publisher certificates (`web.keys`), revocation lists (`web.revoked`), semver 2.0 & `hostApi` range checks, rollback protection, and `web.*` facet key filtering.
- **Web Profile HTTP Client (`web.ts`)**: `/sparrow/connect`, ticket refresh, hash-verified schema & module/asset fetching, and `ModuleLoader`.
- **Offline Snapshots (`snapshot.ts`)**: Canonical CBOR snapshot encoding/verification, rollback state machine (`Snapshots`), `MemorySnapshotStore`, and `IndexedDBSnapshotStore`.
- **Transport Selection (`transport.ts`)**: WebTransport by default with WebSocket fallback and per-origin preference caching (spec 4.8).
- **Empty Hull & Glue (`hull.ts`)**: `createHull` / `Hull` and `ModuleHost` — connects to a Sparrow hub, verifies and topologically loads signed ESM modules (including a primary shell module and dynamically dialed-in feature modules), handles `SchemaUpdate` reconciliation (`web.apply`), `AuthStatus` / `AuthRefresh`, and exposes a framework-agnostic `shared` runtime bag and `CapabilityRegistry` without baking in UI components or CSS.
- **Hub UI (`@aiviarium/sparrow-client/ui`, opt-in)**: Sparrow's built-in hub views (overview, nodes, secrets), sign-in flow, connect dialog and fallback workspace, with a scoped stylesheet a shell can restyle, plus the UI kit for web modules (parts, fields, places and navigation, `spec/ui.md`). The main entry stays free of UI and CSS; see [Hub UI](#hub-ui) and [UI kit](#ui-kit-for-web-modules).

```sh
npm install
npm run typecheck
npm test

# Include the real Chromium browser E2E test (WebTransport, WebSocket fallback,
# WebCrypto Ed25519, blob ESM, CSS assets, IndexedDB snapshots, live SchemaUpdate):
SPARROW_BROWSER=1 npm test

# Opt-in stress suites (skipped in default CI):
SPARROW_STRESS=1 npx vitest run test/stress.test.ts
(cd ../go && SPARROW_STRESS=1 go test -v -run TestStress ./hub)
```

## UI kit for web modules

The `ui` entry also carries the contract in `spec/ui.md`: `uiFor(host)` gives a module a handle for overridable parts
(`sparrow.*@1` defaults such as `Table`, `Form`, `Dialog`), fields derived from facet types (`fieldsFor`), places,
views and navigation (`ui.nav`), commands, panels, status items, toasts and confirm/prompt dialogs. Everything a
module registers goes away when it is disposed. Components are Solid 2; `.tsx` sources are compiled by
`scripts/build-ui.mjs` after `tsc`.

Solid and ui-sdk are not bundled into the UI entry. The build writes them, split into shared chunks, to
`dist/runtime/` along with `dist/runtime/importmap.json`; a page serving the client merges that map into its own
(the desktop build does this). Modules import `solid-js` and `@solidjs/web` by those names or take them from
`host.shared.solid` / `host.shared.solidWeb` (hostApi 3.3.0).

```js
import { uiFor } from '@aiviarium/sparrow-client/ui';

// A module serving facet acme.notes names everything under acme.notes.
export default function register(host) {
  const ui = uiFor(host);
  ui.place({ id: 'acme.notes', label: 'Notes', icon: 'file', view: NotesTable });
  ui.view({ id: 'acme.notes.edit', label: 'Edit', for: 'acme.note', render: (p) => <NoteForm id={p.target.id} /> });
  ui.part('acme.notes.card@1', NoteCard); // a part other modules or the shell can override
}
```

## Hub UI

`@aiviarium/sparrow-client/ui` is the UI Sparrow shows for a hub when no shell module is mounted: the hub's status,
facets and web modules, its nodes and secrets (through `sparrow.hub.admin`), a sign-in flow, a connect dialog and a
workspace that holds them. A shell can mount any part into its own DOM instead of writing it again:

```js
import { ensureStyles, renderNodes, renderSecrets } from '@aiviarium/sparrow-client/ui';

ensureStyles(); // or bring your own CSS for the sp-* classes
const ctx = { session: hull.session, status: 'connected', transport: 'WT', hub: { name: 'Prod', remote: true } };
await renderNodes(document.querySelector('#nodes'), ctx);
await renderSecrets(document.querySelector('#secrets'), ctx);
```

| Export | Does |
| --- | --- |
| `renderOverview(el, ctx)`, `renderNodes(el, ctx)`, `renderSecrets(el, ctx)` | Fill `el` with one view |
| `renderAccess(el, ctx)`, `renderAppSettings(el, ctx)` | Edit the hub's access policy and secrets, or this app's own settings |
| `editNode(session, snapshot, id?)` | The add/edit node dialog |
| `commitConfig(session, snapshot, next)` | Validate, commit and confirm an admin document; throws `ConfigProblems` with the hub's problems |
| `openSignIn(ctx, { link, hub, reason, required })` | The full-window sign-in flow for people who are not technical (see below) |
| `openConnectDialog(ctx, { tab, kind })` | The technical connect dialog: connection string, manual, saved hubs |
| `signOutHub(ctx, id?)`, `forgetHub(ctx, hub)` | Sign out of a saved hub but keep it, or forget it after asking |
| `confirmDialog({ title, text, confirm, danger })` | A small yes/no dialog in the same style |
| `mountShell(el, ctx)` | The built-in UI: immersive by default, the console on narrow screens or after Ctrl+B (remembered); returns `refresh()`, `mode()`, `setMode()` |
| `mountImmersive(el, ctx, { onConsole })` | The immersive renderer alone: a full-screen home with search, apps, hub screens and hubs; places as rows, things as cards with their views as numbered lenses |
| `mountWorkspace(el, ctx)` | The console: sidebar and current view; returns `refresh()` |
| `mountSwitcher(ctx, { app, name })` | For when a shell owns the window: a corner pill and Ctrl+. to tab out into the immersive layer over the app |
| `hasAdminAccess(session)` | Whether the session can read the hub's admin config |
| `STYLESHEET`, `BRAND` | URLs of the stylesheet and of Sparrow's marks |

Editing the hub goes through `sparrow.hub.admin`. A change is validated first, then committed with a 30-second
confirmation window and confirmed as soon as the hub answers again over the same session, so a change that cuts the
session off (a policy that removes your own access, say) is undone by the hub. The access editor works on the reference
hub's `ref.policy` extension. `renderAppSettings` needs `connections.updateSettings`; `connections.renameProfile` adds
renaming saved hubs.

Every function reads a `HubContext` (see `src/ui/hub-ui.ts`). Build it from getters so views see the current
connection. `connections` in it carries the saved hubs and the actions that switch them; without it the sign-in flow,
the connect dialog and the hub list are left out and the views use RPC alone.

`openSignIn` covers the whole window and asks for one thing at a time: an invite link or address (or one of the recent
hubs), then the hub's sign-in (OIDC in the browser or in the window, or an access key), then how to connect, then it
connects and closes. One invite serves both ways in: a `sparrow://connect` link may also carry `peer`, `id`, `cred` and
`pin`, and a `sparrow://peer` link may carry the hub's web address as `web`. When the invite allows both and
`connections.routes` lists both `'direct'` and `'local'`, the person picks "Directly" or "Through this computer";
otherwise the flow takes the only way there is. Through this computer, the local hub links with the invite's credential
when it carries one (`connections.addPeer`); otherwise it connects as the signed-in user (`connections.addUserLink`,
optional). Pass `route` to skip the question, for example when asking to sign in again to a hub in use. Errors say what to do next and keep the raw message under "Show details"; "Advanced setup" opens
`openConnectDialog`. Pass `link` to start from a `sparrow://` link, `hub` with `reason: 'expired'` to ask for a new
sign-in after a 401, and `required` to hide the close button. For the waiting screen, `connections.cancelSignIn` and
`connections.reopenSignIn` are optional; `connectRemote` and `selectProfile` should reject when the hub refuses or
cannot be reached (an error with `status` 401 or 403 counts as a refused sign-in).

Saved hubs can be signed out of (`connections.signOut`, optional) or forgotten (`connections.deleteProfile`), from the
overview, the hub list in the sidebar and the recent hubs in the sign-in flow. A hub with `signedIn: false` is shown
as signed out, and picking it opens the sign-in flow.

Every rule in `ui/sparrow-ui.css` is scoped to `.sp-ui` and wrapped in `:where()`, so nothing reaches a shell's own DOM
and any rule of the shell's wins. Restyle by overriding the `--sp-*` custom properties (colours, radii, fonts) on the
element you mount into, or the `sp-*` classes. The defaults are a neutral flat dark with Sparrow's brand colour as the
accent. The module loads the stylesheet and the marks in `ui/brand/` by URL relative to itself, so serve them next to
it; bundlers that understand `new URL(…, import.meta.url)` do this on their own. The marks come from
`aiviarium/.github` and are not edited here.

