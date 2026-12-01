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
import { BRAND, ensureStyles, esc, icon, q, qa } from './common.js';
import { cell } from './kit/cell.js';
import { PlaceArea, PlaceList, ensureOutlet, mount, root as uiRoot } from './kit/index.js';
import { Immersive } from './immersive.js';
import { NodesScreen, OverviewScreen, SecretsScreen, mountScreen, unmountScreen } from './hub-screens.js';
import { AccessScreen, AppSettingsScreen } from './settings-screens.js';
import { openConnect } from './connect-dialog.js';
import { phone } from './kit/phone.js';
export { BRAND, STYLESHEET, ensureStyles, esc, icon } from './common.js';
// The UI contract for web modules (spec/ui.md): parts, the kit, fields, places and navigation.
export * from './kit/index.js';
export { openSignIn, friendlyError } from './sign-in.js';
export { renderAccess, renderAppSettings, appSettings, editNode, commitConfig, formDialog, readGrants, withGrants, ConfigProblems, } from './settings.js';
import { mountPerf } from './perf.js';
import { openSignIn } from './sign-in.js';
function empty(title, text) {
    return `<div class="sp-empty"><img src="${BRAND.icon}" alt="" /><div class="sp-empty__title">${title}</div><div class="sp-empty__text">${text}</div></div>`;
}
function section(title, count, end, body) {
    return `<section class="sp-section">
    <div class="sp-section__head">
      <h2 class="sp-section__title">${title}</h2>
      ${count == null ? '' : `<span class="sp-count">${count}</span>`}
      <div class="sp-section__end">${end}</div>
    </div>
    <div class="sp-card">${body}</div>
  </section>`;
}
const dotFor = (status) => status === 'connected' ? 'sp-dot--live' : status === 'connecting' ? 'sp-dot--warn' : 'sp-dot--error';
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
// Puts a view's root inside .sp-ui, so it is styled wherever a shell mounts it.
function scope(el) {
    if (!el.closest('.sp-ui'))
        el.classList.add('sp-ui');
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
/** The hub views the person may open: access only for an admin, settings only where the host can change them. */
function viewsFor(ctx, admin) {
    return Object.keys(VIEWS).filter((id) => (!VIEWS[id].admin || admin) && (!VIEWS[id].app || !!ctx.connections?.updateSettings));
}
/**
 * The whole workspace: brand, hub switcher and views in a sidebar, and the current view. Places that modules
 * register (spec/ui.md 5) are listed under Apps, and the open one is drawn by PlaceArea.
 */
export function mountWorkspace(el, ctx, opts = {}) {
    ensureStyles();
    ensureOutlet();
    let view = 'overview';
    const inPlace = cell(false);
    let unmountPlace;
    let admin = false;
    let drawnSession;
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
    const side = q(el, '[data-side]');
    const hubsNav = q(el, '[data-hubs]');
    const apps = q(el, '[data-apps]');
    const foot = q(el, '[data-foot]');
    const head = q(el, '[data-head]');
    const scroller = q(el, '[data-scroll]');
    const viewRoot = q(el, '[data-view-root]');
    const stopPerf = mountPerf(q(el, '[data-perf]'), {
        roundTrip: () => ctx.session?.roundTrip?.(),
        transport: () => ctx.transport,
    });
    // Writes innerHTML only when it changed, so an unchanged part keeps its focus and hover state.
    const drawn = new WeakMap();
    const put = (node, html) => {
        if (drawn.get(node) === html)
            return false;
        drawn.set(node, html);
        node.innerHTML = html;
        return true;
    };
    // Structure (which views and hubs exist) is rebuilt only when it changes. Status (dots, transport, endpoint)
    // is set in place on [data-live] elements, because it flips several times a second while reconnecting.
    function drawChrome() {
        const conn = ctx.connections;
        const remote = Boolean(ctx.hub?.remote);
        const v = view === 'place' ? { title: placeLabel() } : VIEWS[view];
        const navItem = (id) => {
            const it = VIEWS[id];
            if (it.admin && !admin)
                return '';
            if (it.app && !ctx.connections?.updateSettings)
                return '';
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
      <nav class="sp-nav" aria-label="Views">${Object.keys(VIEWS).map(navItem).join('')}</nav>`)) {
            qa(side, '[data-view]').forEach((b) => b.addEventListener('click', () => {
                if (b.dataset.view === view)
                    return;
                show(b.dataset.view);
            }));
            q(side, '[data-switch]')?.addEventListener('click', () => { openSignIn(ctx); });
        }
        if (put(hubsNav, hubs)) {
            q(hubsNav, '[data-local]')?.addEventListener('click', () => { if (ctx.hub?.remote)
                void conn.useLocal(); });
            qa(hubsNav, '[data-profile]').forEach((b) => b.addEventListener('click', () => {
                if (b.getAttribute('aria-current') === 'page')
                    return;
                const p = (conn.profiles ?? []).find((x) => x.id === b.dataset.profile);
                // A hub saved without a sign-in goes through the sign-in flow instead of failing.
                if (p?.signedIn === false && p.baseUrl)
                    openSignIn(ctx, { hub: { url: p.baseUrl, name: p.name } });
                else
                    void conn.selectProfile(b.dataset.profile);
            }));
            qa(hubsNav, '[data-forget]').forEach((b) => b.addEventListener('click', () => {
                const p = (conn.profiles ?? []).find((x) => x.id === b.dataset.forget);
                if (p)
                    void forgetHub(ctx, p);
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
            q(head, '[data-refresh]').addEventListener('click', () => void refresh({ data: true }));
            q(head, '[data-immersive]')?.addEventListener('click', () => opts.onImmersive?.());
            q(head, '[data-connect]')?.addEventListener('click', () => { openSignIn(ctx); });
        }
        const dot = `sp-dot ${dotFor(ctx.status)}`;
        const text = { transport: ctx.transport };
        qa(el, '[data-live]').forEach((n) => {
            const kind = n.dataset.live;
            if (kind === 'dot') {
                if (n.className !== dot)
                    n.className = dot;
            }
            else if (n.textContent !== text[kind])
                n.textContent = text[kind] ?? '';
        });
    }
    function placeLabel() {
        const id = uiRoot.nav.current()?.place;
        return (id && uiRoot.contributions.places.get(id)?.label) || 'Apps';
    }
    function show(next) {
        if (next === view)
            return;
        view = next;
        inPlace.set(next === 'place');
        scroller.scrollTop = 0;
        void refresh({ data: true });
    }
    async function drawView() {
        const mine = ++viewToken;
        if (view === 'place') {
            // The place area is live: it follows navigation by itself, so it is mounted once and left alone.
            if (!unmountPlace) {
                unmountScreen(viewRoot);
                viewRoot.innerHTML = '';
                unmountPlace = mount(viewRoot, () => createComponent(PlaceArea, {}));
            }
            return;
        }
        unmountPlace?.();
        unmountPlace = undefined;
        const top = scroller.scrollTop;
        // Views load their data before they touch the DOM, so the old view stays on screen until the new one is ready.
        await mountScreen(viewRoot, VIEWS[view].view, ctx);
        if (mine === viewToken)
            scroller.scrollTop = top;
    }
    async function refresh(opts = {}) {
        const session = ctx.session;
        const sessionChanged = session !== drawnSession;
        if (sessionChanged || opts.data) {
            admin = await hasAdminAccess(session);
            if (view !== 'place' && VIEWS[view].admin && !admin)
                view = 'overview';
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
        mount(q(el, '[data-apps-list]'), () => createComponent(PlaceList, { active: () => inPlace.get(), onPick: () => show('place') }));
        createEffect(() => uiRoot.contributions.places.list().length, (n) => {
            apps.hidden = n === 0;
        });
        createEffect(
        // A new location starts at the top, as a page does, so one scrolled down does not leave the next half shown.
        () => uiRoot.nav.location(), () => {
            if (view === 'place')
                scroller.scrollTop = 0;
        });
        createEffect(
        // Reruns whenever navigation or the places change, so the title follows the place in view too.
        () => {
            const id = uiRoot.nav.current()?.place;
            return !!id && !!uiRoot.contributions.places.get(id);
        }, (exists) => {
            if (exists && view !== 'place')
                show('place');
            else if (view === 'place' && !exists)
                show('overview');
            else if (view === 'place')
                drawChrome();
        });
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
    const btn = document.createElement('button');
    btn.type = 'button';
    btn.className = 'sp-ui sp-fab';
    btn.title = 'Sparrow (Ctrl+.)';
    const drawPill = () => {
        btn.innerHTML = `<img src="${BRAND.pixel}" alt="" /><span class="sp-dot ${dotFor(ctx.status)}"></span><span>Sparrow</span><span class="sp-kbd">Ctrl .</span>`;
    };
    drawPill();
    document.body.appendChild(btn);
    let over;
    const appEl = () => opts.app ?? document.getElementById('sparrow-root');
    const close = () => {
        if (!over)
            return;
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
        if (over)
            return;
        appEl()?.classList.add('sp-tabbed');
        btn.hidden = true;
        show('immersive');
    };
    btn.addEventListener('click', open);
    const onKey = (e) => {
        const mod = e.ctrlKey || e.metaKey;
        if (mod && e.key === '.') {
            e.preventDefault();
            if (over)
                close();
            else
                open();
        }
        else if (over?.mode === 'console' && e.key === 'Escape' && !document.querySelector('[role="dialog"]')) {
            close();
        }
        else if (over?.mode === 'console' && mod && !e.shiftKey && e.key.toLowerCase() === 'b') {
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
//# sourceMappingURL=hub-ui.js.map