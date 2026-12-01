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
import { ensureStyles, esc } from './common.js';
import { cell } from './kit/cell.js';
import { appearance, ensureOutlet, mount, root as uiRoot } from './kit/index.js';
import { keyTaken, keyTarget, typingIn } from './kit/nav.js';
import { openLayers } from './kit/layers.js';
import { Immersive } from './immersive.js';
import { NodesScreen, OverviewScreen, SecretsScreen, mountScreen } from './hub-screens.js';
import { AccessScreen, AppSettingsScreen } from './settings-screens.js';
import { openConnect } from './connect-dialog.js';
import { Console, SwitcherPill } from './console.js';
import { phone } from './kit/phone.js';
export { BRAND, STYLESHEET, ensureStyles, esc, icon } from './common.js';
// The UI contract for web modules (spec/ui.md): parts, the kit, fields, places and navigation.
export * from './kit/index.js';
export { openSignIn, friendlyError } from './sign-in.js';
export { mountTrustNotice, trustQuestions, trustFor, noticeText } from './trust-notice.js';
export { keyIdOf, formatFingerprint, splitKeys } from './trust.js';
export { renderAccess, renderAppSettings, appSettings, editNode, commitConfig, formDialog, readGrants, withGrants, ConfigProblems, } from './settings.js';
/** An annotation value as text: CBOR bytes decoded, other values as JSON. */
export function annotationText(v) {
    if (typeof v === 'string')
        return v;
    if (v instanceof Uint8Array) {
        try {
            return annotationText(cbor.decode(v));
        }
        catch {
            return cbor.toHex(v);
        }
    }
    try {
        return JSON.stringify(v, (_k, x) => (x instanceof Uint8Array ? cbor.toHex(x) : typeof x === 'bigint' ? x.toString() : x));
    }
    catch {
        return String(v);
    }
}
/** True when the session can read the hub's admin config. */
export async function hasAdminAccess(session) {
    if (!session || !session.peerFacet('sparrow.hub.admin'))
        return false;
    try {
        await session.call('sparrow.hub.admin', 'get', null);
        return true;
    }
    catch {
        return false;
    }
}
// -------------------------------------------------------------------------------------------------------------
// Views. Each one fills `el` and re-renders itself after its own actions.
// -------------------------------------------------------------------------------------------------------------
/** Status, connection details, the hub's facets and the web modules the hull loaded (OverviewScreen). */
export function renderOverview(el, ctx) {
    return mountScreen(el, OverviewScreen, ctx);
}
/** The hub's nodes, and the hubs linked into this computer's hub (NodesScreen). */
export function renderNodes(el, ctx) {
    return mountScreen(el, NodesScreen, ctx);
}
/** The secrets stored on the hub (SecretsScreen). */
export function renderSecrets(el, ctx) {
    return mountScreen(el, SecretsScreen, ctx);
}
/** A user link's state, in words: how it reaches the hub when connected, the reason when it is not. */
export function linkState(p) {
    const dot = (tone, text, title = '') => `<span class="sp-state" ${title ? `title="${esc(title)}"` : ''}><span class="sp-dot sp-dot--${tone}"></span>${esc(text)}</span>`;
    if (p.signedIn === false || p.link?.state === 'signed-out')
        return dot('warn', 'signed out', p.link?.error);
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
/**
 * Opens the connect dialog: paste a sparrow:// string, enter a hub by hand, or pick a saved hub.
 * Needs ctx.connections. Returns a function that closes it.
 */
/**
 * The saved hubs to offer as hubs of their own. A hub linked through this computer is not one: its facets are part
 * of this computer's hub, and Nodes & peers lists it.
 */
export function hubProfiles(profiles) {
    return (profiles ?? []).filter((p) => p.kind !== 'user-link');
}
/** How a saved hub is reached, in words. */
export function kindLabel(kind) {
    if (kind === 'direct')
        return 'direct';
    if (kind === 'peer' || kind === 'user-link')
        return 'via this computer';
    return kind;
}
/** A small yes/no dialog: the kit's confirm (sparrow.confirm@1). Resolves true when the person confirms. */
export function confirmDialog(opts) {
    ensureStyles();
    ensureOutlet();
    return uiRoot.overlays.ask('confirm', { title: opts.title, body: opts.text, confirm: opts.confirm, ...(opts.danger ? { danger: true } : {}) });
}
/** Asks, then forgets the saved hub. Resolves true when it was forgotten. */
export async function forgetHub(ctx, p) {
    const ok = await confirmDialog({
        title: `Forget ${p.name}?`,
        text: p.kind === 'peer'
            ? 'It is unlinked from this computer and removed from your hubs. You need its link to add it again.'
            : 'You are signed out and it is removed from your hubs. You need its address to connect again.',
        confirm: 'Forget hub',
        danger: true,
    });
    if (ok)
        await ctx.connections.deleteProfile(p.id);
    return ok;
}
/** Signs out of the hub in use (or the given saved hub) and keeps it in the list. */
export async function signOutHub(ctx, id) {
    await ctx.connections.signOut(id);
}
/** Opens the connect dialog (connect-dialog.tsx). Needs ctx.connections. Returns a function that closes it. */
export function openConnectDialog(ctx, opts = {}) {
    ensureStyles();
    return openConnect(ctx, opts);
}
const VIEWS = {
    overview: { title: 'Overview', icon: 'overview', sub: 'Status, facets and apps', tab: 'Hub', view: OverviewScreen },
    nodes: { title: 'Nodes & peers', icon: 'nodes', sub: 'What is attached', tab: 'Nodes & peers', view: NodesScreen },
    secrets: { title: 'Access & secrets', icon: 'key', sub: 'Who may do what', tab: 'Hub access', view: AccessScreen, admin: true },
    settings: { title: 'Settings', icon: 'sliders', sub: 'This app', tab: 'This app', view: AppSettingsScreen, app: true },
};
/** The hub views the person may open: access only for an admin, settings only where hubs can be switched. */
function viewsFor(ctx, admin) {
    return Object.keys(VIEWS).filter((id) => (!VIEWS[id].admin || admin) && (!VIEWS[id].app || !!ctx.connections));
}
/**
 * The whole workspace: brand, hub switcher and views in a sidebar, and the current view. Places that modules
 * register (spec/ui.md 5) are listed under Apps, and the open one is drawn by PlaceArea.
 */
export function mountWorkspace(el, ctx, opts = {}) {
    ensureStyles();
    ensureOutlet();
    el.className = 'sp-workspace';
    const tick = cell(0);
    const version = cell(0);
    const admin = cell(false);
    let drawnSession;
    let first = true;
    const screens = () => viewsFor(ctx, admin.get()).map((id) => ({ id, ...VIEWS[id] }));
    async function refresh(o = {}) {
        const session = ctx.session;
        if (session !== drawnSession || o.data) {
            drawnSession = session;
            admin.set(await hasAdminAccess(session));
            // The screen loads when it mounts, so the first refresh does not load it twice.
            if (!first)
                version.set(version.peek() + 1);
            first = false;
        }
        tick.set(tick.peek() + 1);
    }
    const unmount = mount(el, () => createComponent(Console, {
        ctx,
        screens,
        tick: () => tick.get(),
        version: () => version.get(),
        onRefresh: () => void refresh({ data: true }),
        onImmersive: opts.onImmersive,
        app: opts.app,
    }));
    void refresh({ data: true });
    return {
        refresh,
        dispose() {
            unmount();
        },
    };
}
/**
 * The immersive layer (immersive.tsx) in an element: Sparrow's default look. `onConsole` swaps it for the console;
 * `app` puts it over an app that owns the window, with a way back.
 */
export function mountImmersive(el, ctx, opts) {
    ensureStyles();
    ensureOutlet();
    el.classList.add('sp-ui', 'sp-imm-root');
    const admin = cell(false);
    let handle;
    let drawnSession;
    const screens = () => viewsFor(ctx, admin.get()).map((id) => ({ id, ...VIEWS[id] }));
    const unmount = mount(el, () => createComponent(Immersive, { ctx, screens, onConsole: opts.onConsole, app: opts.app, handle: (h) => (handle = h) }));
    async function refresh(o = {}) {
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
const MODE_KEY = 'sparrow.ui.mode';
/** The saved choice of renderer, else immersive. */
function savedMode() {
    try {
        const saved = localStorage.getItem(MODE_KEY);
        if (saved === 'immersive' || saved === 'console')
            return saved;
    }
    catch { }
    return 'immersive';
}
/**
 * The built-in UI in an element: the immersive renderer by default, or the console, the dense fallback for a screen
 * that is not used immersively. Ctrl+B swaps them and the choice is remembered. Both draw the same places, views and
 * hub screens. A phone always gets the immersive renderer, which is its shell: a console window that is made narrower
 * than the phone breakpoint switches to it, and back when it is widened again.
 */
export function mountShell(el, ctx, opts = {}) {
    // The person's theme, accent, corners and density, kept on the device (kit/appearance.ts).
    appearance();
    let chosen = opts.mode ?? savedMode();
    const wanted = () => (phone() ? 'immersive' : chosen);
    let mode = wanted();
    let ws;
    const start = () => {
        el.innerHTML = '';
        el.className = '';
        uiRoot.renderer.set(mode);
        ws = mode === 'immersive' ? mountImmersive(el, ctx, { onConsole: () => setMode('console') }) : mountWorkspace(el, ctx, { onImmersive: () => setMode('immersive') });
    };
    const show = (m) => {
        if (m === mode)
            return;
        mode = m;
        ws.dispose();
        start();
    };
    const setMode = (m) => {
        chosen = m;
        try {
            localStorage.setItem(MODE_KEY, m);
        }
        catch { }
        show(m);
    };
    // The immersive renderer takes Ctrl+B itself; the console's comes from here.
    const onKey = (e) => {
        if (mode !== 'console' || !(e.ctrlKey || e.metaKey) || e.shiftKey || e.key.toLowerCase() !== 'b')
            return;
        // Ctrl+B in a text field or editable is the field's (bold), as is a key an editor took (spec/ui.md 5.14).
        if (keyTaken(e) || typingIn(keyTarget(e)))
            return;
        const a = document.activeElement;
        if (a && a !== document.body && !el.contains(a))
            return;
        e.preventDefault();
        setMode('immersive');
    };
    window.addEventListener('keydown', onKey);
    start();
    const stopWatching = createRoot((dispose) => {
        // The renderer mounts roots of its own, so it is started outside the effect's phase.
        createEffect(wanted, (m) => queueMicrotask(() => show(m)));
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
/**
 * For when a shell module owns the window: a pill in the corner, and Ctrl+. to tab out of the app into Sparrow's
 * immersive layer over it (Esc, Ctrl+. or Back returns). Ctrl+B there shows the console. Needs ctx.connections for
 * switching hubs. Returns a function that removes it.
 */
export function mountSwitcher(ctx, opts = {}) {
    ensureStyles();
    const name = opts.name || 'app';
    const pill = document.createElement('div');
    pill.className = 'sp-ui sp-fab-host';
    document.body.appendChild(pill);
    const status = cell(ctx.status);
    const shown = cell(true);
    const unmountPill = mount(pill, () => createComponent(SwitcherPill, { status: () => status.get(), hidden: () => !shown.get(), onOpen: () => open() }));
    let over;
    const appEl = () => opts.app ?? document.getElementById('sparrow-root');
    // Windows fading out, disposed after the fade or at once when the switcher stops.
    const leaving = new Set();
    const close = () => {
        if (!over)
            return;
        const o = over;
        over = undefined;
        clearInterval(o.timer);
        appEl()?.classList.remove('sp-tabbed');
        o.el.classList.add('sp-tabout--leaving');
        const done = () => {
            clearTimeout(t);
            leaving.delete(done);
            o.ws.dispose();
            o.el.remove();
        };
        const t = setTimeout(done, 160);
        leaving.add(done);
        shown.set(true);
        status.set(ctx.status);
    };
    const show = (mode) => {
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
        let ws;
        if (mode === 'immersive') {
            ws = mountImmersive(inner, ctx, { onConsole: () => show('console'), app: { name, back: close } });
        }
        else {
            ws = mountWorkspace(inner, ctx, { onImmersive: () => show('immersive'), app: { name, back: close } });
        }
        const timer = over?.timer ?? setInterval(() => void over?.ws.refresh(), 1000);
        over = { el, ws, timer, mode };
    };
    const open = () => {
        if (over)
            return;
        appEl()?.classList.add('sp-tabbed');
        shown.set(false);
        show('immersive');
    };
    // Keys a field, an editor, a menu or a dialog took are theirs (spec/ui.md 5.14). Escape closes the app's window
    // only from the console itself: not from a text field, and not while the console has a panel or the side open,
    // which Escape closes first.
    const onKey = (e) => {
        if (keyTaken(e))
            return;
        const mod = e.ctrlKey || e.metaKey;
        const inText = typingIn(keyTarget(e));
        if (mod && e.key === '.') {
            e.preventDefault();
            if (over)
                close();
            else
                open();
        }
        else if (over?.mode === 'console' && e.key === 'Escape' && !mod && !inText && openLayers() === 0) {
            e.preventDefault();
            close();
        }
        else if (over?.mode === 'console' && mod && !e.shiftKey && e.key.toLowerCase() === 'b' && !inText) {
            e.preventDefault();
            show('immersive');
        }
    };
    window.addEventListener('keydown', onKey);
    return () => {
        window.removeEventListener('keydown', onKey);
        close();
        leaving.forEach((done) => done());
        unmountPill();
        pill.remove();
    };
}
//# sourceMappingURL=hub-ui.js.map