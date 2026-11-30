/// <reference lib="dom" />
// @aiviarium/sparrow-client/ui: Sparrow's built-in hub UI. It has the hub views, the connect dialog and a
// workspace that holds them.
//
// The main entry of this package has no UI; this subpath is opt-in. A hull shows the workspace before a shell
// module mounts, and a shell can mount any single view into its own DOM instead of writing it again. Every
// function reads a HubContext; build it from getters so a view always sees the current connection.
//
// Styling is in sparrow-ui.css next to this file (ensureStyles() loads it once). It is scoped to .sp-ui and themed
// by --sp-* custom properties, so a shell restyles a view by overriding those, or the sp-* classes.

import { cbor } from '@aiviarium/sparrow';
import { createComponent, createEffect, createRoot } from 'solid-js';
import { BRAND, STYLESHEET, ensureStyles, errText, esc, icon, note, q, qa } from './common.js';
import type { LoadedModuleInfo } from '../hull.js';
import { renderAccess, renderAdminNodes, renderAppSettings, editNode, type AdminSnapshot } from './settings.js';
import { cell } from './kit/cell.js';
import { PlaceArea, PlaceList, ensureOutlet, mount, root as uiRoot } from './kit/index.js';
import { Immersive, type HubScreen, type ImmersiveHandle } from './immersive.js';
import { phone } from './kit/phone.js';

export { BRAND, STYLESHEET, ensureStyles, esc, icon } from './common.js';
// The UI contract for web modules (spec/ui.md): parts, the kit, fields, places and navigation.
export * from './kit/index.js';
export { openSignIn, friendlyError, type SignInOptions } from './sign-in.js';
export {
  renderAccess,
  renderAppSettings,
  appSettings,
  editNode,
  commitConfig,
  formDialog,
  readGrants,
  withGrants,
  ConfigProblems,
  type AdminConfig,
  type AdminNode,
  type AdminLink,
  type AdminSnapshot,
  type Grant,
  type Problem,
  type AppSetting,
  type AppSettings,
} from './settings.js';
import { mountPerf } from './perf.js';
import { openSignIn } from './sign-in.js';

/** The part of a Sparrow session the views use. */
export interface HubSession {
  readonly peerSchema?: { facets: ReadonlyArray<HubFacet>; annotations?: Record<string, unknown> } | undefined;
  peerFacet(facet: string | number): unknown;
  call(facet: string | number, method: string | number, input?: unknown): Promise<unknown>;
  /** The round trip to the hub in milliseconds, measured with a Ping (a Session has it). */
  roundTrip?(timeoutMs?: number): Promise<number>;
}

export interface HubFacet {
  name: string;
  version?: string;
  implements?: Uint8Array | null;
  annotations?: Record<string, unknown>;
}

export interface ModuleRejection {
  id: string;
  version: string;
  reason?: string;
  error?: unknown;
}

/** The person signed in to the hub (spec/ui.md 5.7). */
export interface HubUser {
  readonly principal: string;
  readonly name?: string;
  readonly handle?: string;
  readonly avatar?: string;
}

export interface HubContext {
  /** The live session, or null while offline. */
  readonly session: HubSession | null;
  readonly status: 'connected' | 'connecting' | 'disconnected' | string;
  /** 'WT', 'WS', 'WT-Bridge' or 'OFFLINE'. */
  readonly transport: string;
  readonly endpoint?: string;
  /** The last connection error, if any. */
  readonly error?: string;
  readonly hub?: { name: string; url?: string; principal?: string; remote: boolean; user?: HubUser };
  /** An embedded local hub, when there is one (the desktop app). */
  readonly local?: { baseUrl?: string; webtransport?: string; websocket?: string };
  readonly configPath?: string;
  readonly modules?: { loaded: ReadonlyArray<LoadedModuleInfo>; errors: ReadonlyArray<ModuleRejection> };
  /** Saved hubs and how to switch them. Without it the connect dialog and the hub list are not offered. */
  readonly connections?: Connections;
  /** Opens the hub's own settings view, where a hub's web module shows this app's settings too. */
  readonly appSettingsView?: () => void;
}

export interface SavedHub {
  id: string;
  name: string;
  kind: string;
  baseUrl?: string;
  peer?: { url?: string };
  /** false when the hub is saved without a sign-in (after signing out); picking it then asks to sign in. */
  signedIn?: boolean;
  /** A user link's node ID on this computer's hub. */
  linkId?: string;
  /** A running user link's state: connecting, connected, offline or signed-out, with how it reaches the hub. */
  link?: { state: string; transport?: string; error?: string };
}

export interface PeerHub {
  id: string;
  url: string;
  credential?: string;
  pin?: string;
  webBaseUrl?: string;
  /** Authorization header the local hub sends when it fetches the peer's web modules. */
  webAuthHeader?: string;
}

export interface ParsedConnectString {
  kind: 'connect' | 'peer';
  url: string;
  name?: string;
  auth?: string;
  token?: string;
  rootKeys?: string[];
  id?: string;
  credential?: string;
  pin?: string;
  webBaseUrl?: string;
  /** On a connect link: the hub's link endpoint, so this computer's hub can link to it as well. */
  peerUrl?: string;
}

export interface AuthDiscovery {
  modes?: string[];
  oidc?: { issuer?: string };
}

export interface Connections {
  readonly profiles: ReadonlyArray<SavedHub>;
  readonly activeProfileId?: string;
  /** Peer hubs federated into the local hub. */
  readonly peers: ReadonlyArray<PeerHub>;
  readonly remote?: { name?: string; baseUrl?: string; token?: string };
  readonly rootKey?: string;
  readonly oidcBrowser?: 'system' | 'local';
  /** Loopback port for sign-in redirects; 0 means any free port. */
  readonly oidcCallbackPort?: number;
  /** Trusted web module publisher keys, hex. */
  readonly rootKeys?: ReadonlyArray<string>;
  /** Where the app keeps its settings, to show. */
  readonly configPath?: string;
  /**
   * How a remote hub may be reached: 'direct' (this window talks to it) and 'local' (this computer's hub links to
   * it). The sign-in flow asks only when both are listed and the invite allows both. Defaults to both.
   */
  readonly routes?: ReadonlyArray<'direct' | 'local'>;
  parse(raw: string): Promise<ParsedConnectString>;
  discoverAuth(url: string): Promise<AuthDiscovery>;
  /** Resolves to an access token, or to undefined when sign-in continues in this window. */
  signIn(url: string, mode: 'system' | 'local', meta: { name: string; rootKey: string }): Promise<string | undefined>;
  /** Stops a sign-in that waits for the browser; signIn then rejects with "sign-in cancelled". */
  cancelSignIn?(): Promise<void>;
  /** Opens the waiting sign-in's page in the browser again. */
  reopenSignIn?(): Promise<void>;
  connectRemote(hub: { name: string; url: string; token: string; rootKey: string }): Promise<void>;
  /**
   * Brings a hub in through this computer's hub as the signed-in user (no link credential on the hub's side),
   * and switches the window to this computer's hub. Optional; without it "Through this computer" needs an invite
   * with a link credential.
   */
  addUserLink?(hub: { name: string; url: string; token: string; rootKey: string }): Promise<void>;
  addPeer?(peer: PeerHub, rootKey: string): Promise<void>;
  removePeer(id: string): Promise<void>;
  selectProfile(id: string): Promise<void>;
  /** Forgets a saved hub: its sign-in, its entry and, for a peer, the link. Leaves it first if it is in use. */
  deleteProfile(id: string): Promise<void>;
  /** Drops the sign-in of a saved hub but keeps it in the list. No id means the hub in use. */
  signOut?(id?: string): Promise<void>;
  useLocal(): Promise<void>;
  connectionString(): Promise<string>;
  /** Renames a saved hub. */
  renameProfile?(id: string, name: string): Promise<void>;
  /** Saves this app's settings as a whole. With it the workspace shows a Settings view. */
  updateSettings?(settings: { oidcBrowser: 'system' | 'local'; oidcCallbackPort: number; rootKeys: string[] }): Promise<void>;
}

function empty(title: string, text: string): string {
  return `<div class="sp-empty"><img src="${BRAND.icon}" alt="" /><div class="sp-empty__title">${title}</div><div class="sp-empty__text">${text}</div></div>`;
}

function section(title: string, count: number | null, end: string, body: string): string {
  return `<section class="sp-section">
    <div class="sp-section__head">
      <h2 class="sp-section__title">${title}</h2>
      ${count == null ? '' : `<span class="sp-count">${count}</span>`}
      <div class="sp-section__end">${end}</div>
    </div>
    <div class="sp-card">${body}</div>
  </section>`;
}

const dotFor = (status: string): string =>
  status === 'connected' ? 'sp-dot--live' : status === 'connecting' ? 'sp-dot--warn' : 'sp-dot--error';

/** An annotation value as text: CBOR bytes decoded, other values as JSON. */
export function annotationText(v: unknown): string {
  if (typeof v === 'string') return v;
  if (v instanceof Uint8Array) {
    try {
      return annotationText(cbor.decode(v));
    } catch {
      return cbor.toHex(v);
    }
  }
  try {
    return JSON.stringify(v, (_k, x: unknown) => (x instanceof Uint8Array ? cbor.toHex(x) : typeof x === 'bigint' ? x.toString() : x));
  } catch {
    return String(v);
  }
}

// Puts a view's root inside .sp-ui, so it is styled wherever a shell mounts it.
function scope(el: HTMLElement): void {
  if (!el.closest('.sp-ui')) el.classList.add('sp-ui');
}


/** True when the session can read the hub's admin config. */
export async function hasAdminAccess(session: HubSession | null | undefined): Promise<boolean> {
  if (!session || !session.peerFacet('sparrow.hub.admin')) return false;
  try {
    await session.call('sparrow.hub.admin', 'get', null);
    return true;
  } catch {
    return false;
  }
}

// -------------------------------------------------------------------------------------------------------------
// Views. Each one fills `el` and re-renders itself after its own actions.
// -------------------------------------------------------------------------------------------------------------

/** Status, connection details, the hub's facets and the web modules the hull loaded. */
export async function renderOverview(el: HTMLElement, ctx: HubContext): Promise<void> {
  scope(el);
  const sess = ctx.session;
  let desktopInfo = '';
  if (sess?.peerFacet('desktop')) {
    try {
      desktopInfo = annotationText(await sess.call('desktop', 'info', null));
    } catch (e) {
      desktopInfo = errText(e);
    }
  }
  const facets = sess?.peerSchema?.facets ?? [];
  // sparrow.interfaces: interface hash -> [name, version], so an implements claim reads as what it is.
  const ifaceNames = new Map<string, string>();
  const named = sess?.peerSchema?.annotations?.['sparrow.interfaces'];
  if (named instanceof Map) {
    for (const [k, v] of named) {
      if (k instanceof Uint8Array && Array.isArray(v) && typeof v[0] === 'string') {
        ifaceNames.set(cbor.toHex(k), typeof v[1] === 'string' && v[1] ? `${v[0]}@${v[1]}` : v[0]);
      }
    }
  }
  const loaded = ctx.modules?.loaded ?? [];
  const rejected = ctx.modules?.errors ?? [];
  const conn = ctx.connections;
  const remote = Boolean(ctx.hub?.remote);

  const stat = (label: string, value: string | number) =>
    `<div class="sp-stat"><div class="sp-stat__label">${label}</div><div class="sp-stat__value">${value}</div></div>`;
  const prop = (k: string, v: string | undefined) => (v ? `<dt>${k}</dt><dd>${esc(v)}</dd>` : '');

  const facetRows = facets.map((f) => {
    const anns = Object.entries(f.annotations ?? {})
      .map(([k, v]) => {
        const t = `${k}=${annotationText(v)}`;
        return `<span class="sp-tag" title="${esc(t)}">${esc(t)}</span>`;
      })
      .join('');
    const impl = f.implements ? cbor.toHex(f.implements) : '';
    return `<tr>
      <td class="sp-mono">${esc(f.name)}</td>
      <td class="sp-mono sp-muted">${esc(f.version ?? '')}</td>
      <td>${impl ? `<span class="sp-tag${ifaceNames.has(impl) ? '' : ' sp-mono'}" title="${esc(impl)}">${esc(ifaceNames.get(impl) ?? impl.slice(0, 16))}</span>` : '<span class="sp-faint">–</span>'}</td>
      <td><div class="sp-chips">${anns || '<span class="sp-faint">–</span>'}</div></td>
    </tr>`;
  }).join('');

  const modRows = [
    ...loaded.map((m) => `<tr><td class="sp-mono">${esc(m.id)}</td><td class="sp-mono sp-muted">${esc(m.version)}</td><td><span class="sp-badge sp-badge--ok">loaded</span></td><td class="sp-muted">${esc(m.facet)}</td></tr>`),
    ...rejected.map((e) => `<tr><td class="sp-mono">${esc(e.id)}</td><td class="sp-mono sp-muted">${esc(e.version)}</td><td><span class="sp-badge sp-badge--danger">rejected</span></td><td class="sp-mono sp-muted">${esc(e.reason ?? errText(e.error))}</td></tr>`),
  ].join('');

  const activeProfile = conn?.profiles?.find((p) => p.id === conn.activeProfileId);
  const connEnd = conn
    ? `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-act="copy">${icon('copy', 'sp-icon--sm')}<span>Copy connection string</span></button>
       ${remote && activeProfile && conn.signOut ? `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-act="signout">${icon('logout', 'sp-icon--sm')}Sign out</button>` : ''}
       ${remote && activeProfile ? `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm sp-btn--danger-text" data-act="forget">${icon('trash', 'sp-icon--sm')}Forget hub</button>` : ''}
       ${remote ? `<button type="button" class="sp-btn sp-btn--sm" data-act="local">${icon('home', 'sp-icon--sm')}Back to local hub</button>` : ''}`
    : '';

  el.innerHTML = `<div class="sp-view-stack">
    ${ctx.error ? note('danger', 'Could not connect: ' + ctx.error) : ''}
    <div class="sp-stats">
      ${stat('Status', `<span class="sp-dot ${dotFor(ctx.status)}"></span>${esc(ctx.status)}`)}
      ${stat('Transport', esc(ctx.transport))}
      ${stat('Facets', facets.length)}
      ${stat('Web modules', `${loaded.length}${rejected.length ? ` <span class="sp-badge sp-badge--danger">${rejected.length} rejected</span>` : ''}`)}
    </div>
    ${section('Connection', null, connEnd, `<dl class="sp-props">
      ${prop('Hub', remote ? ctx.hub?.url : ctx.local ? 'Local embedded hub' : ctx.hub?.url)}
      ${prop('Endpoint', ctx.endpoint || ctx.hub?.url)}
      ${prop('Principal', ctx.hub?.principal)}
      ${prop('Name', ctx.hub?.user?.name)}
      ${prop('Local WebTransport', ctx.local?.webtransport)}
      ${prop('Local WebSocket', ctx.local?.websocket)}
      ${prop('desktop.info()', desktopInfo)}
      ${prop('Config file', ctx.configPath)}
    </dl>`)}
    ${section('Facets', facets.length, '', facets.length
      ? `<table class="sp-table"><thead><tr><th>Facet</th><th>Version</th><th>Implements</th><th>Annotations</th></tr></thead><tbody>${facetRows}</tbody></table>`
      : empty('No facets yet', 'Facets show up here once the hub publishes its schema.'))}
    ${section('Web modules', loaded.length + rejected.length, '', modRows
      ? `<table class="sp-table"><thead><tr><th>Module</th><th>Version</th><th>State</th><th>Details</th></tr></thead><tbody>${modRows}</tbody></table>`
      : empty('No app shell', 'This hub publishes no signed web modules for the trusted root keys. When one does, its shell takes over this window.'))}
  </div>`;

  q(el, '[data-act="copy"]')?.addEventListener('click', async (ev) => {
    const label = (ev.currentTarget as HTMLElement).querySelector('span')!;
    try {
      await navigator.clipboard.writeText(await conn!.connectionString());
      label.textContent = 'Copied';
    } catch (e) {
      label.textContent = 'Copy failed';
      console.error(e);
    }
    setTimeout(() => { label.textContent = 'Copy connection string'; }, 1600);
  });
  q(el, '[data-act="local"]')?.addEventListener('click', () => void conn!.useLocal());
  q(el, '[data-act="signout"]')?.addEventListener('click', () => void signOutHub(ctx));
  q(el, '[data-act="forget"]')?.addEventListener('click', () => { if (activeProfile) void forgetHub(ctx, activeProfile); });
}

/**
 * The hub's nodes from sparrow.hub.admin, editable: add, edit, enable, disable and remove. Without admin access it
 * lists the peers federated into the local hub, when the context has connections.
 */
export async function renderNodes(el: HTMLElement, ctx: HubContext): Promise<void> {
  scope(el);
  const sess = ctx.session;
  const conn = ctx.connections;
  let snapshot: AdminSnapshot | null = null;
  let loadErr = '';
  if (await hasAdminAccess(sess)) {
    try {
      snapshot = (await sess!.call('sparrow.hub.admin', 'get', null)) as AdminSnapshot;
    } catch (e) {
      loadErr = errText(e);
    }
  }

  // On this computer's hub, the hubs linked into it come first: linking one is what people come here for.
  const peersHere = !!conn && !ctx.hub?.remote;
  if (snapshot && sess) {
    const snap = snapshot;
    // A linked hub is a node of this hub too, but one the app runs: it is managed under Linked hubs, not edited here.
    const linked = new Set<string>(peersHere ? [
      ...conn!.profiles.filter((p) => p.kind === 'user-link' && p.linkId).map((p) => p.linkId!),
      ...(conn!.peers ?? []).map((p) => p.id),
    ] : []);
    const shown = Object.keys(snap.config.nodes ?? {}).filter((id) => !linked.has(id)).length;
    el.innerHTML = `<div class="sp-view-stack">
      ${peersHere ? '<div data-peers></div>' : ''}
      ${section('Nodes', shown, `<button type="button" class="sp-btn sp-btn--sm" data-act="add-node" ${snap.state === 'pending' ? 'disabled' : ''}>${icon('plus', 'sp-icon--sm')}Add node</button>`, '<div data-nodes></div>')}
    </div>`;
    const redraw = () => renderNodes(el, ctx);
    q(el, '[data-act="add-node"]')!.addEventListener('click', async () => { if (await editNode(sess, snap)) await redraw(); });
    await renderAdminNodes(q(el, '[data-nodes]')!, sess, snap, redraw, linked);
    if (peersHere) renderLinkedHubs(q(el, '[data-peers]')!, ctx, redraw);
    return;
  }

  if (peersHere) {
    el.innerHTML = `<div class="sp-view-stack">${loadErr ? note('danger', loadErr) : ''}<div data-peers></div></div>`;
    renderLinkedHubs(q(el, '[data-peers]')!, ctx, () => renderNodes(el, ctx));
    return;
  }
  const body = loadErr ? `<div class="sp-pad">${note('danger', loadErr)}</div>` : empty('No access', 'Your account cannot manage this hub.');
  el.innerHTML = `<div class="sp-view-stack">${section('Nodes', null, '', body)}</div>`;
}

/**
 * The hubs linked into this computer's hub, to manage: those linked as the signed-in person (user links) and those
 * linked with a peer invite. Linking one opens the sign-in flow on the "through this computer" route.
 */
/** A user link's state, in words: how it reaches the hub when connected, the reason when it is not. */
export function linkState(p: SavedHub): string {
  const dot = (tone: string, text: string, title = '') =>
    `<span class="sp-state" ${title ? `title="${esc(title)}"` : ''}><span class="sp-dot sp-dot--${tone}"></span>${esc(text)}</span>`;
  if (p.signedIn === false || p.link?.state === 'signed-out') return dot('warn', 'signed out', p.link?.error);
  switch (p.link?.state) {
    case 'connected':
      return dot('ok', p.link.transport ? `linked over ${p.link.transport}` : 'linked');
    case 'connecting':
      return dot('idle', 'connecting');
    case 'offline':
      return dot('danger', 'cannot reach it', p.link.error);
  }
  return dot('idle', 'not running');
}

function renderLinkedHubs(el: HTMLElement, ctx: HubContext, redraw: () => unknown): void {
  const conn = ctx.connections!;
  const links = conn.profiles.filter((p) => p.kind === 'user-link');
  const peers = conn.peers ?? [];
  const row = (cells: string) => `<tr>${cells}</tr>`;
  const rows = [
    ...links.map((p) =>
      row(`<td><b>${esc(p.name || p.baseUrl || p.id)}</b></td>
        <td class="sp-mono sp-muted">${esc(p.baseUrl ?? '')}</td>
        <td class="sp-muted">As you</td>
        <td>${linkState(p)}</td>
        <td class="sp-actions">
          ${p.signedIn === false
            ? `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-signin="${esc(p.id)}">${icon('link', 'sp-icon--sm')}Sign in</button>`
            : conn.signOut ? `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-signout="${esc(p.id)}">${icon('logout', 'sp-icon--sm')}Sign out</button>` : ''}
          <button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-forget="${esc(p.id)}">${icon('trash', 'sp-icon--sm')}Remove</button>
        </td>`),
    ),
    ...peers.map((p) =>
      row(`<td><b>${esc(p.id)}</b></td>
        <td class="sp-mono sp-muted">${esc(p.url)}</td>
        <td class="sp-muted">Peer invite</td>
        <td><span class="sp-state"><span class="sp-dot sp-dot--ok"></span>linked</span></td>
        <td class="sp-actions"><button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-unpeer="${esc(p.id)}">${icon('trash', 'sp-icon--sm')}Remove</button></td>`),
    ),
  ];
  const body = rows.length
    ? `<table class="sp-table"><thead><tr><th>Hub</th><th>Address</th><th>Linked</th><th>State</th><th></th></tr></thead><tbody>${rows.join('')}</tbody></table>`
    : empty('No linked hubs', 'Link a hub to use its apps from this computer, next to the ones here. You sign in to it as yourself.');
  const end = `${conn.addPeer ? `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-act="add-peer">With a peer invite</button>` : ''}
    <button type="button" class="sp-btn sp-btn--primary sp-btn--sm" data-act="link">${icon('plus', 'sp-icon--sm')}Link a hub</button>`;
  el.innerHTML = section('Linked hubs', rows.length, end, body);

  const act = async (f: () => Promise<unknown>) => {
    try {
      await f();
    } catch (e) {
      el.insertAdjacentHTML('afterbegin', note('danger', esc(errText(e))));
      return;
    }
    await redraw();
  };
  q(el, '[data-act="link"]')!.addEventListener('click', () => openSignIn(ctx, { route: 'local' }));
  q(el, '[data-act="add-peer"]')?.addEventListener('click', () => openConnectDialog(ctx, { tab: 'manual', kind: 'peer' }));
  qa(el, '[data-signin]').forEach((b) => {
    const p = links.find((x) => x.id === b.dataset.signin);
    b.addEventListener('click', () => p?.baseUrl && openSignIn(ctx, { hub: { url: p.baseUrl, name: p.name }, route: 'local' }));
  });
  qa(el, '[data-signout]').forEach((b) => b.addEventListener('click', () => void act(() => conn.signOut!(b.dataset.signout))));
  qa(el, '[data-forget]').forEach((b) => {
    const p = links.find((x) => x.id === b.dataset.forget);
    b.addEventListener('click', () => p && void act(async () => {
      const ok = await confirmDialog({
        title: `Remove ${p.name || p.baseUrl}?`,
        text: 'Its apps leave this computer and you are signed out of it. Link it again to bring them back.',
        confirm: 'Remove',
        danger: true,
      });
      if (ok) await conn.deleteProfile(p.id);
    }));
  });
  qa(el, '[data-unpeer]').forEach((b) =>
    b.addEventListener('click', () => void act(async () => {
      const id = b.dataset.unpeer!;
      const ok = await confirmDialog({ title: `Remove ${id}?`, text: 'The link ends and its apps leave this computer. You need its invite to add it again.', confirm: 'Remove', danger: true });
      if (ok) await conn.removePeer(id);
    })),
  );
}

/** The secrets stored on the hub, from sparrow.hub.admin. Values are write-only. */
export async function renderSecrets(el: HTMLElement, ctx: HubContext): Promise<void> {
  scope(el);
  const sess = ctx.session;
  let secrets: string[] = [];
  let loadErr = '';
  try {
    if (!sess) throw new Error('not connected');
    secrets = ((await sess.call('sparrow.hub.admin', 'listSecrets', null)) as string[] | null) ?? [];
  } catch (e) {
    loadErr = errText(e);
  }

  const rows = secrets.length
    ? `<table class="sp-table"><thead><tr><th>Name</th><th></th></tr></thead><tbody>${secrets.map((name) => `<tr>
        <td class="sp-mono">${esc(name)}</td>
        <td class="sp-actions"><button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-del="${esc(name)}">${icon('trash', 'sp-icon--sm')}Delete</button></td>
      </tr>`).join('')}</tbody></table>`
    : empty('No secrets', 'Link credentials for peers and nodes live here.');

  el.innerHTML = `<div class="sp-view-stack">${section('Secrets', secrets.length, '', `
    ${loadErr ? `<div class="sp-pad">${note('danger', loadErr)}</div>` : ''}
    <form class="sp-inline-form" data-form>
      <input class="sp-input sp-mono" name="name" placeholder="Name, e.g. peer-eu" required autocomplete="off" />
      <input class="sp-input sp-mono" name="value" type="password" placeholder="Value" required autocomplete="off" />
      <button class="sp-btn sp-btn--primary" type="submit">Set secret</button>
    </form>
    <div data-msg></div>
    ${rows}`)}</div>`;

  const msg = q(el, '[data-msg]')!;
  q<HTMLFormElement>(el, '[data-form]')!.addEventListener('submit', async (ev) => {
    ev.preventDefault();
    const f = ev.currentTarget as HTMLFormElement;
    const name = (f.elements.namedItem('name') as HTMLInputElement).value.trim();
    const value = (f.elements.namedItem('value') as HTMLInputElement).value;
    try {
      await sess!.call('sparrow.hub.admin', 'setSecret', { name, value: new TextEncoder().encode(value) });
      await renderSecrets(el, ctx);
    } catch (e) {
      msg.innerHTML = `<div class="sp-pad">${note('danger', errText(e))}</div>`;
    }
  });
  qa(el, '[data-del]').forEach((btn) => {
    btn.addEventListener('click', async () => {
      try {
        await sess!.call('sparrow.hub.admin', 'deleteSecret', btn.dataset.del);
        await renderSecrets(el, ctx);
      } catch (e) {
        msg.innerHTML = `<div class="sp-pad">${note('danger', errText(e))}</div>`;
      }
    });
  });
}

// -------------------------------------------------------------------------------------------------------------
// Connect dialog
// -------------------------------------------------------------------------------------------------------------

export interface ConnectDialogOptions {
  tab?: 'quick' | 'manual' | 'saved';
  kind?: 'direct' | 'peer';
}

let openDialog: { scrim: HTMLElement; close: () => void } | null = null;

/**
 * Opens the connect dialog: paste a sparrow:// string, enter a hub by hand, or pick a saved hub.
 * Needs ctx.connections. Returns a function that closes it.
 */
/**
 * The saved hubs to offer as hubs of their own. A hub linked through this computer is not one: its facets are part
 * of this computer's hub, and Nodes & peers lists it.
 */
export function hubProfiles(profiles: ReadonlyArray<SavedHub> | undefined): SavedHub[] {
  return (profiles ?? []).filter((p) => p.kind !== 'user-link');
}

/** How a saved hub is reached, in words. */
export function kindLabel(kind: string): string {
  if (kind === 'direct') return 'direct';
  if (kind === 'peer' || kind === 'user-link') return 'via this computer';
  return kind;
}

export interface ConfirmOptions {
  title: string;
  text: string;
  confirm: string;
  danger?: boolean;
}

/** A small yes/no dialog in the hub UI's style. Resolves true when the person confirms. */
export function confirmDialog(opts: ConfirmOptions): Promise<boolean> {
  ensureStyles();
  return new Promise((resolve) => {
    const scrim = document.createElement('div');
    scrim.className = 'sp-ui sp-scrim sp-scrim--center';
    scrim.innerHTML = `
      <div class="sp-dialog sp-dialog--sm" role="alertdialog" aria-modal="true" aria-labelledby="sp-confirm-title" aria-describedby="sp-confirm-text">
        <div class="sp-dialog__body">
          <div class="sp-dialog__title" id="sp-confirm-title">${esc(opts.title)}</div>
          <p class="sp-muted" id="sp-confirm-text">${esc(opts.text)}</p>
        </div>
        <div class="sp-dialog__foot">
          <button type="button" class="sp-btn" data-no>Cancel</button>
          <button type="button" class="sp-btn ${opts.danger ? 'sp-btn--danger' : 'sp-btn--primary'}" data-yes>${esc(opts.confirm)}</button>
        </div>
      </div>`;
    const done = (v: boolean) => {
      document.removeEventListener('keydown', onKey, true);
      scrim.remove();
      resolve(v);
    };
    const onKey = (ev: KeyboardEvent) => {
      if (ev.key === 'Escape') { ev.stopPropagation(); done(false); }
    };
    document.addEventListener('keydown', onKey, true);
    scrim.addEventListener('mousedown', (ev) => { if (ev.target === scrim) done(false); });
    q(scrim, '[data-no]')!.addEventListener('click', () => done(false));
    q(scrim, '[data-yes]')!.addEventListener('click', () => done(true));
    document.body.appendChild(scrim);
    q<HTMLElement>(scrim, '[data-no]')!.focus();
  });
}

/** Asks, then forgets the saved hub. Resolves true when it was forgotten. */
export async function forgetHub(ctx: HubContext, p: SavedHub): Promise<boolean> {
  const ok = await confirmDialog({
    title: `Forget ${p.name}?`,
    text: p.kind === 'peer'
      ? 'It is unlinked from this computer and removed from your hubs. You need its link to add it again.'
      : 'You are signed out and it is removed from your hubs. You need its address to connect again.',
    confirm: 'Forget hub',
    danger: true,
  });
  if (ok) await ctx.connections!.deleteProfile(p.id);
  return ok;
}

/** Signs out of the hub in use (or the given saved hub) and keeps it in the list. */
export async function signOutHub(ctx: HubContext, id?: string): Promise<void> {
  await ctx.connections!.signOut!(id);
}

export function openConnectDialog(ctx: HubContext, opts: ConnectDialogOptions = {}): () => void {
  const conn = ctx.connections;
  if (!conn) throw new Error('openConnectDialog needs ctx.connections');
  openDialog?.close();
  ensureStyles();

  let tab = opts.tab ?? 'quick';
  let kind = opts.kind ?? 'direct';
  let oidcMode: 'system' | 'local' = conn.oidcBrowser ?? 'system';

  const scrim = document.createElement('div');
  scrim.className = 'sp-ui sp-scrim';
  const onKey = (ev: KeyboardEvent) => { if (ev.key === 'Escape') close(); };
  const close = () => {
    scrim.remove();
    document.removeEventListener('keydown', onKey, true);
    if (openDialog?.scrim === scrim) openDialog = null;
  };
  openDialog = { scrim, close };
  document.addEventListener('keydown', onKey, true);
  scrim.addEventListener('mousedown', (ev) => { if (ev.target === scrim) close(); });
  document.body.appendChild(scrim);

  // Runs a connect action and closes the dialog once it succeeds; a failure stays in the dialog.
  const go = async (statusEl: HTMLElement, fn: () => Promise<void>) => {
    statusEl.innerHTML = note('info', 'Connecting…');
    try {
      await fn();
      close();
    } catch (e) {
      statusEl.innerHTML = note('danger', errText(e));
    }
  };

  const oidcBlock = (issuer: string) => `
    <div class="sp-auth">
      <div class="sp-auth__head">${icon('shield')}<div class="sp-auth__text"><span class="sp-auth__title">This hub signs in with OIDC</span><span class="sp-auth__issuer">${esc(issuer)}</span></div></div>
      <div class="sp-form__row">
        <div class="sp-seg" role="tablist" data-oidc-mode>
          <button type="button" class="sp-seg__item" role="tab" data-mode="system" aria-selected="${oidcMode === 'system'}">System browser</button>
          <button type="button" class="sp-seg__item" role="tab" data-mode="local" aria-selected="${oidcMode === 'local'}">In this window</button>
        </div>
        <button type="button" class="sp-btn sp-btn--primary" data-oidc-go style="margin-left:auto">Sign in</button>
      </div>
    </div>`;

  const wireOidc = (box: HTMLElement, url: string, statusEl: HTMLElement, meta: () => { name: string; rootKey: string }, onToken: (t: string) => void) => {
    const items = qa(box, '[data-oidc-mode] [data-mode]');
    items.forEach((b) => b.addEventListener('click', () => {
      oidcMode = b.dataset.mode as 'system' | 'local';
      items.forEach((x) => x.setAttribute('aria-selected', String(x.dataset.mode === oidcMode)));
    }));
    q(box, '[data-oidc-go]')!.addEventListener('click', async () => {
      statusEl.innerHTML = note('info', oidcMode === 'local' ? 'Opening sign-in in this window…' : 'Finish signing in in your browser…');
      try {
        const token = await conn.signIn(url, oidcMode, meta());
        if (token) {
          statusEl.innerHTML = note('ok', 'Signed in.');
          onToken(token);
        }
      } catch (e) {
        statusEl.innerHTML = note('danger', errText(e));
      }
    });
  };

  const field = (label: string, input: string, help = '') =>
    `<label class="sp-field"><span class="sp-field__label">${label}</span>${input}${help ? `<span class="sp-field__help">${help}</span>` : ''}</label>`;
  const val = (form: HTMLFormElement, name: string) => (form.elements.namedItem(name) as HTMLInputElement).value;

  function render(): void {
    const profiles = hubProfiles(conn!.profiles);
    const tabBtn = (id: string, label: string, count?: number) =>
      `<button type="button" class="sp-tab" role="tab" data-tab="${id}" aria-selected="${tab === id}">${label}${count != null ? ` <span class="sp-count">${count}</span>` : ''}</button>`;
    scrim.innerHTML = `
      <div class="sp-dialog" role="dialog" aria-modal="true" aria-labelledby="sp-dialog-title">
        <div class="sp-dialog__head">
          <img src="${BRAND.icon}" alt="" />
          <div class="sp-dialog__titles">
            <h2 class="sp-dialog__title" id="sp-dialog-title">Connect a hub</h2>
            <span class="sp-dialog__sub">Paste a connection string, enter a hub’s address, or pick a saved one.</span>
          </div>
          <button type="button" class="sp-icon-btn" data-close aria-label="Close">${icon('x')}</button>
        </div>
        <div class="sp-dialog__tabs sp-tabs" role="tablist">
          ${tabBtn('quick', 'Connection string')}${tabBtn('manual', 'Manual')}${tabBtn('saved', 'Saved', profiles.length)}
        </div>
        <div class="sp-dialog__body" data-body></div>
        <div class="sp-dialog__foot" data-foot></div>
      </div>`;
    q(scrim, '[data-close]')!.addEventListener('click', close);
    qa(scrim, '[data-tab]').forEach((b) => b.addEventListener('click', () => { tab = b.dataset.tab as typeof tab; render(); }));
    const body = q(scrim, '[data-body]')!;
    const foot = q(scrim, '[data-foot]')!;
    if (tab === 'quick') renderQuick(body, foot);
    else if (tab === 'manual') renderManual(body, foot);
    else renderSaved(body, foot);
  }

  function renderQuick(body: HTMLElement, foot: HTMLElement): void {
    body.innerHTML = `
      ${field('Connection string', '<textarea class="sp-input sp-mono" data-uri rows="3" spellcheck="false" placeholder="sparrow://connect?url=https://hub.example.com&amp;name=Prod&amp;auth=oidc"></textarea>',
        'A <span class="sp-mono">sparrow://connect</span> string connects to a hub; a <span class="sp-mono">sparrow://peer</span> string federates it into the local hub.')}
      <div data-preview></div><div data-oidc hidden></div><div data-status></div>`;
    foot.innerHTML = `<span class="sp-dialog__hint"><span class="sp-kbd">Esc</span> to close</span><button type="button" class="sp-btn sp-btn--primary" data-connect disabled>Connect</button>`;

    const input = q<HTMLTextAreaElement>(body, '[data-uri]')!;
    const preview = q(body, '[data-preview]')!;
    const oidcBox = q(body, '[data-oidc]')!;
    const statusEl = q(body, '[data-status]')!;
    const connectBtn = q<HTMLButtonElement>(foot, '[data-connect]')!;
    setTimeout(() => input.focus(), 0);

    let parsed: ParsedConnectString | null = null;
    let token = '';
    let timer: ReturnType<typeof setTimeout> | undefined;
    let seq = 0;

    input.addEventListener('input', async () => {
      const raw = input.value.trim();
      const mine = ++seq;
      parsed = null;
      connectBtn.disabled = true;
      oidcBox.hidden = true;
      statusEl.innerHTML = '';
      input.classList.remove('sp-input--error');
      if (!raw) { preview.innerHTML = ''; return; }
      try {
        const p = await conn!.parse(raw);
        if (mine !== seq) return;
        parsed = p;
        connectBtn.disabled = false;
        const row = (k: string, v: string) => `<dt>${k}</dt><dd>${esc(v)}</dd>`;
        const rows = p.kind === 'connect'
          ? row('Kind', 'Direct hub') + row('URL', p.url) + (p.name ? row('Name', p.name) : '') + (p.auth ? row('Auth', p.auth) : '') + (p.rootKeys?.length ? row('Root keys', String(p.rootKeys.length)) : '')
          : row('Kind', 'Federated peer') + row('Peer ID', p.id ?? '') + row('URL', p.url) + (p.pin ? row('SPKI pin', p.pin.slice(0, 16) + '…') : '');
        preview.innerHTML = `<div class="sp-card"><dl class="sp-props">${rows}</dl></div>`;
        if (p.kind === 'connect') {
          clearTimeout(timer);
          timer = setTimeout(async () => {
            try {
              const disc = await conn!.discoverAuth(p.url);
              if (mine !== seq || !disc?.oidc?.issuer) return;
              oidcBox.hidden = false;
              oidcBox.innerHTML = oidcBlock(disc.oidc.issuer);
              wireOidc(oidcBox, p.url, statusEl, () => ({ name: p.name ?? '', rootKey: p.rootKeys?.[0] ?? '' }), (t) => { token = t; });
            } catch {
              // No auth discovery: the hub takes a bearer token or none.
            }
          }, 200);
        }
      } catch (e) {
        if (mine !== seq) return;
        input.classList.add('sp-input--error');
        preview.innerHTML = note('danger', errText(e));
      }
    });

    connectBtn.addEventListener('click', () => {
      const p = parsed;
      if (!p) return;
      void go(statusEl, () => p.kind === 'connect'
        ? conn!.connectRemote({ name: p.name ?? '', url: p.url, token: token || p.token || '', rootKey: p.rootKeys?.[0] ?? '' })
        : conn!.addPeer!({ id: p.id ?? '', url: p.url, credential: p.credential ?? '', pin: p.pin ?? '', webBaseUrl: p.webBaseUrl ?? '' }, p.rootKeys?.[0] ?? ''));
    });
  }

  function renderManual(body: HTMLElement, foot: HTMLElement): void {
    const r = conn!.remote ?? {};
    body.innerHTML = `
      <div class="sp-seg" role="tablist" data-kind style="align-self:flex-start">
        <button type="button" class="sp-seg__item" role="tab" data-k="direct" aria-selected="${kind === 'direct'}">Direct hub</button>
        ${conn!.addPeer ? `<button type="button" class="sp-seg__item" role="tab" data-k="peer" aria-selected="${kind === 'peer'}">Federated peer</button>` : ''}
      </div>
      <form class="sp-form" id="sp-manual-form">${kind === 'direct' ? `
        ${field('Hub URL', `<div class="sp-form__row"><input class="sp-input sp-mono" name="url" placeholder="https://hub.example.com" required value="${esc(r.baseUrl ?? '')}" spellcheck="false" /><button type="button" class="sp-btn" data-check>Check sign-in</button></div>`)}
        ${field('Name', `<input class="sp-input" name="name" placeholder="Production" value="${esc(r.name ?? '')}" />`, 'Optional. Shown in the hub list.')}
        <div data-oidc hidden></div>
        ${field('Bearer token', `<input class="sp-input sp-mono" name="token" type="password" placeholder="Optional" value="${esc(r.token ?? '')}" autocomplete="off" />`, 'Leave empty when you sign in with OIDC.')}
        ${field('Root key', `<input class="sp-input sp-mono" name="rootKey" placeholder="64 hex characters" value="${esc(conn!.rootKey ?? '')}" spellcheck="false" />`, 'The Ed25519 public key that signs this hub’s web modules.')}
      ` : `
        ${field('Peer ID', '<input class="sp-input sp-mono" name="id" value="remote" required spellcheck="false" />')}
        ${field('Endpoint', '<input class="sp-input sp-mono" name="url" placeholder="https://hub.example.com:4433/sparrow/wt" required spellcheck="false" />', 'The peer’s WebTransport (<span class="sp-mono">https://…/sparrow/wt</span>) or WebSocket URL.')}
        ${field('Link credential', '<input class="sp-input sp-mono" name="credential" type="password" required autocomplete="off" />')}
        ${field('SPKI pin', '<input class="sp-input sp-mono" name="pin" placeholder="Optional, 64 hex characters" spellcheck="false" />', 'SHA-256 of the peer certificate’s public key, for self-signed hubs.')}
        ${field('Web base URL', '<input class="sp-input sp-mono" name="webBaseUrl" placeholder="Optional, https://hub.example.com" spellcheck="false" />', 'Lets the local hub proxy the peer’s web modules.')}
        ${field('Root key', '<input class="sp-input sp-mono" name="rootKey" placeholder="Optional, 64 hex characters" spellcheck="false" />')}
      `}</form>
      <div data-status></div>`;
    foot.innerHTML = `<button type="button" class="sp-btn sp-btn--ghost" data-cancel>Cancel</button><button type="submit" form="sp-manual-form" class="sp-btn sp-btn--primary">${kind === 'direct' ? 'Connect and save' : 'Add peer hub'}</button>`;

    qa(body, '[data-k]').forEach((b) => b.addEventListener('click', () => { kind = b.dataset.k as typeof kind; renderManual(body, foot); }));
    q(foot, '[data-cancel]')!.addEventListener('click', close);
    const form = q<HTMLFormElement>(body, 'form')!;
    const statusEl = q(body, '[data-status]')!;

    q(body, '[data-check]')?.addEventListener('click', async () => {
      const url = val(form, 'url').trim();
      if (!url) return;
      const oidcBox = q(body, '[data-oidc]')!;
      statusEl.innerHTML = note('info', 'Asking the hub how to sign in…');
      try {
        const disc = await conn!.discoverAuth(url);
        statusEl.innerHTML = note('info', 'Sign-in methods: ' + ((disc.modes ?? []).join(', ') || 'none'));
        const issuer = disc?.oidc?.issuer;
        oidcBox.hidden = !issuer;
        if (issuer) {
          oidcBox.innerHTML = oidcBlock(issuer);
          wireOidc(oidcBox, url, statusEl, () => ({ name: val(form, 'name'), rootKey: val(form, 'rootKey') }), (t) => {
            (form.elements.namedItem('token') as HTMLInputElement).value = t;
          });
        }
      } catch (e) {
        statusEl.innerHTML = note('danger', errText(e));
      }
    });

    form.addEventListener('submit', (ev) => {
      ev.preventDefault();
      void go(statusEl, () => kind === 'direct'
        ? conn!.connectRemote({ name: val(form, 'name'), url: val(form, 'url'), token: val(form, 'token'), rootKey: val(form, 'rootKey') })
        : conn!.addPeer!({ id: val(form, 'id'), url: val(form, 'url'), credential: val(form, 'credential'), pin: val(form, 'pin'), webBaseUrl: val(form, 'webBaseUrl') }, val(form, 'rootKey')));
    });
  }

  function renderSaved(body: HTMLElement, foot: HTMLElement): void {
    const onRemote = Boolean(ctx.hub?.remote);
    const profiles = hubProfiles(conn!.profiles);
    const row = (p: SavedHub) => {
      const current = onRemote && p.id === conn!.activeProfileId;
      return `<div class="sp-list__row">
        <span class="sp-dot ${current ? 'sp-dot--live' : 'sp-dot--idle'}"></span>
        <div class="sp-list__text"><span class="sp-list__name">${esc(p.name)} <span class="sp-badge">${esc(kindLabel(p.kind))}</span></span><span class="sp-list__sub">${esc(p.baseUrl ?? p.peer?.url ?? '')}</span></div>
        <div class="sp-list__actions">
          ${current ? '<span class="sp-badge sp-badge--accent">connected</span>' : `<button type="button" class="sp-btn sp-btn--sm" data-select="${esc(p.id)}">Connect</button>`}
          <button type="button" class="sp-icon-btn" data-delete="${esc(p.id)}" aria-label="Forget ${esc(p.name)}" title="Forget">${icon('trash', 'sp-icon--sm')}</button>
        </div>
      </div>`;
    };
    const local = ctx.local
      ? `<div class="sp-list__row">
          <span class="sp-dot ${onRemote ? 'sp-dot--idle' : 'sp-dot--live'}"></span>
          <div class="sp-list__text"><span class="sp-list__name">This computer <span class="sp-badge">embedded</span></span><span class="sp-list__sub">${esc(ctx.local.baseUrl ?? '')}</span></div>
          <div class="sp-list__actions">${onRemote ? '<button type="button" class="sp-btn sp-btn--sm" data-local>Connect</button>' : '<span class="sp-badge sp-badge--accent">connected</span>'}</div>
        </div>`
      : '';
    body.innerHTML = `
      ${local || profiles.length ? `<div class="sp-list">${local}${profiles.map(row).join('')}</div>` : ''}
      ${profiles.length ? '' : '<div class="sp-field__help">Hubs you connect to are saved here.</div>'}
      <div data-status></div>`;
    foot.innerHTML = `<button type="button" class="sp-btn" data-new>${icon('plus', 'sp-icon--sm')}New connection</button>`;
    q(foot, '[data-new]')!.addEventListener('click', () => { tab = 'quick'; render(); });
    const statusEl = q(body, '[data-status]')!;
    q(body, '[data-local]')?.addEventListener('click', () => void go(statusEl, () => conn!.useLocal()));
    qa(body, '[data-select]').forEach((b) => b.addEventListener('click', () => void go(statusEl, () => conn!.selectProfile(b.dataset.select!))));
    qa(body, '[data-delete]').forEach((b) => b.addEventListener('click', async () => {
      try {
        const p = (conn!.profiles ?? []).find((x) => x.id === b.dataset.delete);
        if (p && await forgetHub(ctx, p)) render();
      } catch (e) {
        statusEl.innerHTML = note('danger', errText(e));
      }
    }));
  }

  render();
  return close;
}

// -------------------------------------------------------------------------------------------------------------
// Workspace and switcher
// -------------------------------------------------------------------------------------------------------------

type ViewId = 'overview' | 'nodes' | 'secrets' | 'settings';
const VIEWS: Record<ViewId, { title: string; icon: string; sub: string; tab: string; admin?: boolean; app?: boolean; render: (el: HTMLElement, ctx: HubContext) => Promise<void> }> = {
  overview: { title: 'Overview', icon: 'overview', sub: 'Status, facets and apps', tab: 'Hub', render: renderOverview },
  nodes: { title: 'Nodes & peers', icon: 'nodes', sub: 'What is attached', tab: 'Nodes & peers', render: renderNodes },
  secrets: { title: 'Access & secrets', icon: 'key', sub: 'Who may do what', tab: 'Hub access', render: renderAccess, admin: true },
  settings: { title: 'Settings', icon: 'sliders', sub: 'This app', tab: 'This app', render: renderAppSettings, app: true },
};

/** The hub views the person may open: access only for an admin, settings only where the host can change them. */
function viewsFor(ctx: HubContext, admin: boolean): ViewId[] {
  return (Object.keys(VIEWS) as ViewId[]).filter((id) => (!VIEWS[id].admin || admin) && (!VIEWS[id].app || !!ctx.connections?.updateSettings));
}

export interface RefreshOptions {
  /** Draw the current view again too. Without it only the status parts update, unless the session changed. */
  data?: boolean;
}

export interface Workspace {
  /**
   * Updates the workspace from the context. Status (dots, transport, hub list) updates in place; the
   * current view is drawn again only when its data can have changed: another session, `data: true` (after a
   * schema change, say) or the Refresh button. Its scroll position is kept either way.
   */
  refresh(opts?: RefreshOptions): Promise<void>;
  /** Stops following module places. The element is left as it is. */
  dispose(): void;
}

/**
 * The whole workspace: brand, hub switcher and views in a sidebar, and the current view. Places that modules
 * register (spec/ui.md 5) are listed under Apps, and the open one is drawn by PlaceArea.
 */
export function mountWorkspace(el: HTMLElement, ctx: HubContext, opts: { onImmersive?: () => void } = {}): Workspace {
  ensureStyles();
  ensureOutlet();
  let view: ViewId | 'place' = 'overview';
  const inPlace = cell(false);
  let unmountPlace: (() => void) | undefined;
  let admin = false;
  let drawnSession: HubSession | null | undefined;
  let viewToken = 0;

  el.className = 'sp-ui sp-workspace';
  el.innerHTML = `
    <div class="sp-workspace__row">
      <aside class="sp-sidebar">
        <div class="sp-sidebar__brand"><img src="${BRAND.lockup}" alt="Sparrow" /></div>
        <div class="sp-perf" data-perf hidden></div>
        <div class="sp-sidebar__body">
          <div class="sp-side-part" data-side></div>
          <nav class="sp-nav" aria-label="Apps" data-apps hidden><div class="sp-nav__label">Apps</div><div class="sp-side-part" data-apps-list></div></nav>
          <div class="sp-side-part" data-hubs></div>
        </div>
        <div class="sp-sidebar__foot" data-foot></div>
      </aside>
      <section class="sp-main">
        <header class="sp-main__head" data-head></header>
        <div class="sp-main__body" data-scroll><div class="sp-main__inner" data-view-root></div></div>
      </section>
    </div>`;
  const side = q(el, '[data-side]')!;
  const hubsNav = q(el, '[data-hubs]')!;
  const apps = q(el, '[data-apps]')!;
  const foot = q(el, '[data-foot]')!;
  const head = q(el, '[data-head]')!;
  const scroller = q(el, '[data-scroll]')!;
  const viewRoot = q(el, '[data-view-root]')!;
  const stopPerf = mountPerf(q(el, '[data-perf]')!, {
    roundTrip: () => ctx.session?.roundTrip?.(),
    transport: () => ctx.transport,
  });

  // Writes innerHTML only when it changed, so an unchanged part keeps its focus and hover state.
  const drawn = new WeakMap<HTMLElement, string>();
  const put = (node: HTMLElement, html: string): boolean => {
    if (drawn.get(node) === html) return false;
    drawn.set(node, html);
    node.innerHTML = html;
    return true;
  };

  // Structure (which views and hubs exist) is rebuilt only when it changes. Status (dots, transport, endpoint)
  // is set in place on [data-live] elements, because it flips several times a second while reconnecting.
  function drawChrome(): void {
    const conn = ctx.connections;
    const remote = Boolean(ctx.hub?.remote);
    const v = view === 'place' ? { title: placeLabel() } : VIEWS[view];

    const navItem = (id: ViewId) => {
      const it = VIEWS[id];
      if (it.admin && !admin) return '';
      if (it.app && !ctx.connections?.updateSettings) return '';
      return `<button type="button" class="sp-nav__item" data-view="${id}" ${id === view ? 'aria-current="page"' : ''}>${icon(it.icon)}<span class="sp-nav__text">${esc(it.title)}</span></button>`;
    };
    const hubs = conn ? `
      <nav class="sp-nav" aria-label="Hubs">
        <div class="sp-nav__label">Hubs</div>
        ${ctx.local ? `<button type="button" class="sp-nav__item" data-local ${remote ? '' : 'aria-current="page"'}>
          <span class="sp-dot sp-dot--idle" ${remote ? '' : 'data-live="dot"'}></span><span class="sp-nav__text">This computer</span><span class="sp-nav__meta">embedded</span>
        </button>` : ''}
        ${hubProfiles(conn.profiles).map((p) => {
          const current = p.id === conn.activeProfileId && (remote || p.kind !== 'direct');
          return `<div class="sp-nav__row">
            <button type="button" class="sp-nav__item" data-profile="${esc(p.id)}" title="${esc(p.baseUrl ?? p.peer?.url ?? '')}" ${current ? 'aria-current="page"' : ''}>
              <span class="sp-dot sp-dot--idle" ${current ? 'data-live="dot"' : ''}></span><span class="sp-nav__text">${esc(p.name)}</span><span class="sp-nav__meta">${p.signedIn === false ? 'signed out' : esc(kindLabel(p.kind))}</span>
            </button>
            <button type="button" class="sp-icon-btn sp-nav__action" data-forget="${esc(p.id)}" aria-label="Forget ${esc(p.name)}" title="Forget">${icon('x', 'sp-icon--sm')}</button>
          </div>`;
        }).join('')}
      </nav>` : '';

    if (put(side, `
      <button type="button" class="sp-hub" ${conn ? 'data-switch' : 'disabled'} title="${esc(ctx.hub?.url)}">
        <span class="sp-hub__mark"><img src="${BRAND.icon}" alt="" /><span class="sp-dot" data-live="dot"></span></span>
        <span class="sp-hub__text"><span class="sp-hub__name">${esc(ctx.hub?.name)}</span><span class="sp-hub__sub"><span data-live="transport"></span> · ${esc(ctx.hub?.user?.name ?? ctx.hub?.principal)}</span></span>
        ${conn ? icon('chevrons', 'sp-icon--sm sp-hub__chev') : ''}
      </button>
      <nav class="sp-nav" aria-label="Views">${(Object.keys(VIEWS) as ViewId[]).map(navItem).join('')}</nav>`)) {
      qa(side, '[data-view]').forEach((b) => b.addEventListener('click', () => {
        if (b.dataset.view === view) return;
        show(b.dataset.view as ViewId);
      }));
      q(side, '[data-switch]')?.addEventListener('click', () => { openSignIn(ctx); });
    }
    if (put(hubsNav, hubs)) {
      q(hubsNav, '[data-local]')?.addEventListener('click', () => { if (ctx.hub?.remote) void conn!.useLocal(); });
      qa(hubsNav, '[data-profile]').forEach((b) => b.addEventListener('click', () => {
        if (b.getAttribute('aria-current') === 'page') return;
        const p = (conn!.profiles ?? []).find((x) => x.id === b.dataset.profile);
        // A hub saved without a sign-in goes through the sign-in flow instead of failing.
        if (p?.signedIn === false && p.baseUrl) openSignIn(ctx, { hub: { url: p.baseUrl, name: p.name } });
        else void conn!.selectProfile(b.dataset.profile!);
      }));
      qa(hubsNav, '[data-forget]').forEach((b) => b.addEventListener('click', () => {
        const p = (conn!.profiles ?? []).find((x) => x.id === b.dataset.forget);
        if (p) void forgetHub(ctx, p);
      }));
    }

    if (put(foot, conn ? `<button type="button" class="sp-btn sp-btn--primary" data-connect>${icon('plus')}Connect a hub</button>` : '')) {
      q(foot, '[data-connect]')?.addEventListener('click', () => { openSignIn(ctx); });
    }
    foot.hidden = !conn;

    if (put(head, `
      <h1 class="sp-main__title">${esc(v.title)}</h1>
      <div class="sp-main__end">
        ${opts.onImmersive ? `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-immersive title="Ctrl B">${icon('expand', 'sp-icon--sm')}Immersive</button>` : ''}
        <button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-refresh>${icon('refresh', 'sp-icon--sm')}Refresh</button>
        ${conn ? '<button type="button" class="sp-btn sp-btn--sm" data-connect>Switch hub <span class="sp-kbd">Ctrl Shift K</span></button>' : ''}
      </div>`)) {
      q(head, '[data-refresh]')!.addEventListener('click', () => void refresh({ data: true }));
      q(head, '[data-immersive]')?.addEventListener('click', () => opts.onImmersive?.());
      q(head, '[data-connect]')?.addEventListener('click', () => { openSignIn(ctx); });
    }

    const dot = `sp-dot ${dotFor(ctx.status)}`;
    const text: Record<string, string> = { transport: ctx.transport };
    qa(el, '[data-live]').forEach((n) => {
      const kind = n.dataset.live!;
      if (kind === 'dot') { if (n.className !== dot) n.className = dot; }
      else if (n.textContent !== text[kind]) n.textContent = text[kind] ?? '';
    });
  }

  function placeLabel(): string {
    const id = uiRoot.nav.current()?.place;
    return (id && uiRoot.contributions.places.get(id)?.label) || 'Apps';
  }

  function show(next: ViewId | 'place'): void {
    if (next === view) return;
    view = next;
    inPlace.set(next === 'place');
    scroller.scrollTop = 0;
    void refresh({ data: true });
  }

  async function drawView(): Promise<void> {
    const mine = ++viewToken;
    if (view === 'place') {
      // The place area is live: it follows navigation by itself, so it is mounted once and left alone.
      if (!unmountPlace) {
        viewRoot.innerHTML = '';
        unmountPlace = mount(viewRoot, () => createComponent(PlaceArea, {}));
      }
      return;
    }
    unmountPlace?.();
    unmountPlace = undefined;
    const top = scroller.scrollTop;
    // Views load their data before they touch the DOM, so the old view stays on screen until the new one is ready.
    await VIEWS[view].render(viewRoot, ctx);
    if (mine === viewToken) scroller.scrollTop = top;
  }

  async function refresh(opts: RefreshOptions = {}): Promise<void> {
    const session = ctx.session;
    const sessionChanged = session !== drawnSession;
    if (sessionChanged || opts.data) {
      admin = await hasAdminAccess(session);
      if (view !== 'place' && VIEWS[view].admin && !admin) view = 'overview';
    }
    drawChrome();
    if (sessionChanged || opts.data) {
      drawnSession = session;
      await drawView();
    }
  }

  // Module places: list them under Apps, open the area when navigation moves to one, and leave it when the
  // place goes away with its module.
  const stopFollowing = createRoot((dispose) => {
    mount(q(el, '[data-apps-list]')!, () => createComponent(PlaceList, { active: () => inPlace.get(), onPick: () => show('place') }));
    createEffect(
      () => uiRoot.contributions.places.list().length,
      (n) => {
        apps.hidden = n === 0;
      },
    );
    createEffect(
      // A new location starts at the top, as a page does, so one scrolled down does not leave the next half shown.
      () => uiRoot.nav.location(),
      () => {
        if (view === 'place') scroller.scrollTop = 0;
      },
    );
    createEffect(
      // Reruns whenever navigation or the places change, so the title follows the place in view too.
      () => {
        const id = uiRoot.nav.current()?.place;
        return !!id && !!uiRoot.contributions.places.get(id);
      },
      (exists) => {
        if (exists && view !== 'place') show('place');
        else if (view === 'place' && !exists) show('overview');
        else if (view === 'place') drawChrome();
      },
    );
    return dispose;
  });

  void refresh({ data: true });
  return {
    refresh,
    dispose() {
      stopPerf();
      stopFollowing();
      unmountPlace?.();
      unmountPlace = undefined;
    },
  };
}

/**
 * The immersive layer (immersive.tsx) in an element: Sparrow's default look. `onConsole` swaps it for the console;
 * `app` puts it over an app that owns the window, with a way back.
 */
export function mountImmersive(el: HTMLElement, ctx: HubContext, opts: { onConsole: () => void; app?: { name: string; back: () => void } }): Workspace {
  ensureStyles();
  ensureOutlet();
  el.classList.add('sp-ui', 'sp-imm-root');
  const admin = cell(false);
  let handle: ImmersiveHandle | undefined;
  let drawnSession: HubSession | null | undefined;
  const screens = (): HubScreen[] => viewsFor(ctx, admin.get()).map((id) => ({ id, ...VIEWS[id] }));
  const unmount = mount(el, () => createComponent(Immersive, { ctx, screens, onConsole: opts.onConsole, app: opts.app, handle: (h: ImmersiveHandle) => (handle = h) }));
  async function refresh(o: RefreshOptions = {}): Promise<void> {
    const session = ctx.session;
    const changed = session !== drawnSession;
    if (changed || o.data) {
      drawnSession = session;
      admin.set(await hasAdminAccess(session));
    }
    handle?.refresh(changed || !!o.data);
  }
  void refresh({ data: true });
  return {
    refresh,
    dispose() {
      unmount();
      el.classList.remove('sp-imm-root');
    },
  };
}

export type ShellMode = 'immersive' | 'console';
const MODE_KEY = 'sparrow.ui.mode';

/** The saved choice of renderer, else immersive. */
function savedMode(): ShellMode {
  try {
    const saved = localStorage.getItem(MODE_KEY);
    if (saved === 'immersive' || saved === 'console') return saved;
  } catch {}
  return 'immersive';
}

export interface Shell extends Workspace {
  mode(): ShellMode;
  setMode(mode: ShellMode): void;
}

/**
 * The built-in UI in an element: the immersive renderer by default, or the console, the dense fallback for a screen
 * that is not used immersively. Ctrl+B swaps them and the choice is remembered. Both draw the same places, views and
 * hub screens. A phone always gets the immersive renderer, which is its shell: a console window that is made narrower
 * than the phone breakpoint switches to it, and back when it is widened again.
 */
export function mountShell(el: HTMLElement, ctx: HubContext, opts: { mode?: ShellMode } = {}): Shell {
  let chosen: ShellMode = opts.mode ?? savedMode();
  const wanted = (): ShellMode => (phone() ? 'immersive' : chosen);
  let mode: ShellMode = wanted();
  let ws: Workspace;
  const start = () => {
    el.innerHTML = '';
    el.className = '';
    uiRoot.renderer.set(mode);
    ws = mode === 'immersive' ? mountImmersive(el, ctx, { onConsole: () => setMode('console') }) : mountWorkspace(el, ctx, { onImmersive: () => setMode('immersive') });
  };
  const show = (m: ShellMode) => {
    if (m === mode) return;
    mode = m;
    ws.dispose();
    start();
  };
  const setMode = (m: ShellMode) => {
    chosen = m;
    try {
      localStorage.setItem(MODE_KEY, m);
    } catch {}
    show(m);
  };
  // The immersive renderer takes Ctrl+B itself; the console's comes from here.
  const onKey = (e: KeyboardEvent) => {
    if (mode !== 'console' || !(e.ctrlKey || e.metaKey) || e.shiftKey || e.key.toLowerCase() !== 'b') return;
    const a = document.activeElement;
    if (a && a !== document.body && !el.contains(a)) return;
    e.preventDefault();
    setMode('immersive');
  };
  window.addEventListener('keydown', onKey);
  start();
  const stopWatching = createRoot((dispose) => {
    // The renderer mounts roots of its own, so it is started outside the effect's phase.
    createEffect(wanted, (m: ShellMode) => queueMicrotask(() => show(m)));
    return dispose;
  });
  return {
    refresh: (o) => ws.refresh(o),
    dispose() {
      stopWatching();
      window.removeEventListener('keydown', onKey);
      ws.dispose();
    },
    mode: () => mode,
    setMode,
  };
}

export interface SwitcherOptions {
  /** The app's element, which steps back while Sparrow is in front. Default: #sparrow-root. */
  app?: HTMLElement;
  /** The app's name, for "Back to …". */
  name?: string;
}

/**
 * For when a shell module owns the window: a pill in the corner, and Ctrl+. to tab out of the app into Sparrow's
 * immersive layer over it (Esc, Ctrl+. or Back returns). Ctrl+B there shows the console. Needs ctx.connections for
 * switching hubs. Returns a function that removes it.
 */
export function mountSwitcher(ctx: HubContext, opts: SwitcherOptions = {}): () => void {
  ensureStyles();
  const name = opts.name || 'app';
  const btn = document.createElement('button');
  btn.type = 'button';
  btn.className = 'sp-ui sp-fab';
  btn.title = 'Sparrow (Ctrl+.)';
  const drawPill = () => {
    btn.innerHTML = `<img src="${BRAND.pixel}" alt="" /><span class="sp-dot ${dotFor(ctx.status)}"></span><span>Sparrow</span><span class="sp-kbd">Ctrl .</span>`;
  };
  drawPill();
  document.body.appendChild(btn);

  let over: { el: HTMLElement; ws: Workspace; timer: ReturnType<typeof setInterval>; mode: ShellMode } | undefined;
  const appEl = () => opts.app ?? document.getElementById('sparrow-root');
  const close = () => {
    if (!over) return;
    const o = over;
    over = undefined;
    clearInterval(o.timer);
    appEl()?.classList.remove('sp-tabbed');
    o.el.classList.add('sp-tabout--leaving');
    setTimeout(() => {
      o.ws.dispose();
      o.el.remove();
    }, 160);
    btn.hidden = false;
    drawPill();
  };
  const show = (mode: ShellMode) => {
    if (over) {
      over.ws.dispose();
      over.el.innerHTML = '';
    }
    const el = over?.el ?? document.createElement('div');
    if (!over) {
      el.className = 'sp-ui sp-tabout';
      document.body.appendChild(el);
    }
    const inner = document.createElement('div');
    inner.className = 'sp-tabout__inner';
    el.appendChild(inner);
    let ws: Workspace;
    if (mode === 'immersive') {
      ws = mountImmersive(inner, ctx, { onConsole: () => show('console'), app: { name, back: close } });
    } else {
      ws = mountWorkspace(inner, ctx, { onImmersive: () => show('immersive') });
      const back = document.createElement('button');
      back.type = 'button';
      back.className = 'sp-btn sp-btn--primary sp-tabout__back';
      back.innerHTML = `Back to ${esc(name)} <span class="sp-kbd">Esc</span>`;
      back.addEventListener('click', close);
      el.appendChild(back);
    }
    const timer = over?.timer ?? setInterval(() => void over?.ws.refresh(), 1000);
    over = { el, ws, timer, mode };
  };
  const open = () => {
    if (over) return;
    appEl()?.classList.add('sp-tabbed');
    btn.hidden = true;
    show('immersive');
  };
  btn.addEventListener('click', open);
  const onKey = (e: KeyboardEvent) => {
    const mod = e.ctrlKey || e.metaKey;
    if (mod && e.key === '.') {
      e.preventDefault();
      if (over) close();
      else open();
    } else if (over?.mode === 'console' && e.key === 'Escape' && !document.querySelector('[role="dialog"]')) {
      close();
    } else if (over?.mode === 'console' && mod && !e.shiftKey && e.key.toLowerCase() === 'b') {
      e.preventDefault();
      show('immersive');
    }
  };
  window.addEventListener('keydown', onKey);
  return () => {
    window.removeEventListener('keydown', onKey);
    close();
    btn.remove();
  };
}
