# Sparrow UI (`@aiviarium/sparrow-ui`)

Sparrow's hub UI and the UI kit for web modules (`spec/ui.md`), in Solid 2 on ui-sdk. A page serves it under the
specifier `@aiviarium/sparrow-client/ui` (the module contract, spec/ui.md section 1), so modules import it by that
name; this package's own name only matters to npm.

- `src/hub-ui.ts`: the entry a page maps `@aiviarium/sparrow-client/ui` to. It re-exports the kit.
- `src/kit/`: the parts, fields, places, navigation and layers modules use (`uiFor(host)`).
- `src/playground/`: the playground (`npm run playground`), also served by the hub at `/playground/`.
- `dist/runtime/`: Solid and ui-sdk split into shared chunks, with the import map a page merges into its own.

Solid, `@solidjs/web`, ui-sdk and xterm.js are peer dependencies: a page serves one copy of each to the client and
every module, so a module bundles none of them.

```sh
npm ci                 # at the repository root, once
npm test               # happy-dom tests, on the sources; no build needed
npm run build          # dist/, for the web client and for the packed package
npm run playground     # http://127.0.0.1:7944/playground/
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

