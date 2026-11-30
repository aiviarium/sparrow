/// <reference lib="dom" />
// The sign-in flow: a full-window, step-by-step way into a hub for people who are not technical. It asks for one
// thing at a time (an invite link or address, then the sign-in), says what is happening while it waits, and turns
// errors into what to do next. The technical connect dialog stays one click away under "Advanced setup".
import { BRAND, ensureStyles, errText, esc, icon, q, qa } from './common.js';
import { forgetHub, openConnectDialog } from './hub-ui.js';
const hostOf = (url) => {
    try {
        return new URL(url).host;
    }
    catch {
        return url;
    }
};
const statusOf = (e) => {
    const s = e?.status;
    return typeof s === 'number' ? s : undefined;
};
/** Says what went wrong in words a person can act on. The raw message goes into the details. */
export function friendlyError(e) {
    const detail = errText(e);
    const m = detail.toLowerCase();
    const status = statusOf(e);
    if (m.includes('sign-in timed out')) {
        return { title: 'Sign-in took too long', text: 'Nothing came back from the sign-in page. Start again when you’re ready.', detail };
    }
    if (status === 401 || status === 403 || /unauthenticated|unauthori[sz]ed|permission_denied|forbidden|access denied/.test(m)) {
        return { title: 'This account can’t use this hub', text: 'Ask whoever runs the hub to give you access, or sign in with a different account.', detail };
    }
    if (/not a sparrow|invalid (connect|sparrow|uri|url)|unsupported scheme|that doesn’t look/.test(m)) {
        return { title: 'That doesn’t look like a hub address', text: 'Paste the invite link or address exactly as you got it.', detail };
    }
    if (/fetch|network|refused|enotfound|no such host|timeout|timed out|dial|unreachable|econn|offline|failed to connect|does not advertise/.test(m)) {
        return { title: 'Can’t reach this hub', text: 'Check the address and your internet connection, then try again.', detail };
    }
    return { title: 'Something went wrong', text: 'Try again. If it keeps happening, send the details below to whoever runs the hub.', detail };
}
let open = null;
/**
 * Opens the sign-in flow over the whole window. Needs ctx.connections. Returns a function that closes it.
 *
 * Steps: invite link or address (with recent hubs), checking the hub, sign-in (OIDC in the browser or here, or an
 * access key), waiting for the browser, connecting, done. Errors offer the next step and keep the raw message in
 * a disclosure.
 */
export function openSignIn(ctx, opts = {}) {
    const conn = ctx.connections;
    if (!conn)
        throw new Error('openSignIn needs ctx.connections');
    open?.close();
    ensureStyles();
    let step = { kind: 'address' };
    let run = 0; // bumps when the person goes back or closes, so late results of an abandoned step are dropped
    let waitingFor = null;
    const root = document.createElement('div');
    root.className = 'sp-ui sp-immersive';
    root.setAttribute('role', 'dialog');
    root.setAttribute('aria-modal', 'true');
    root.setAttribute('aria-labelledby', 'sp-immersive-title');
    root.innerHTML = `
    <div class="sp-immersive__bar">
      <img class="sp-immersive__brand" src="${BRAND.lockup}" alt="Sparrow" />
      ${opts.required ? '' : `<button type="button" class="sp-icon-btn" data-close aria-label="Close">${icon('x')}</button>`}
    </div>
    <div class="sp-immersive__stage"><div class="sp-immersive__card" data-card aria-live="polite"></div></div>
    <div class="sp-immersive__foot" data-foot></div>`;
    const card = q(root, '[data-card]');
    const foot = q(root, '[data-foot]');
    const close = () => {
        run++;
        if (waitingFor)
            void conn.cancelSignIn?.();
        waitingFor = null;
        root.remove();
        document.removeEventListener('keydown', onKey, true);
        if (open?.close === close)
            open = null;
    };
    const onKey = (ev) => {
        if (ev.key === 'Escape' && !opts.required) {
            ev.stopPropagation();
            close();
        }
    };
    open = { close };
    document.addEventListener('keydown', onKey, true);
    q(root, '[data-close]')?.addEventListener('click', close);
    document.body.appendChild(root);
    const go = (next) => {
        step = next;
        render();
    };
    // ----- actions -----
    const routes = conn.routes ?? ['direct', 'local'];
    // One invite covers both ways in: a connect link (optionally with peer fields), a peer link (optionally with
    // the hub's web address), or a plain address.
    async function toTarget(raw) {
        const s = raw.trim();
        if (/^sparrow:\/\//i.test(s)) {
            const p = await conn.parse(s);
            const peerUrl = p.kind === 'peer' ? p.url : p.peerUrl;
            const url = (p.kind === 'peer' ? p.webBaseUrl : p.url) ?? '';
            const peer = peerUrl && p.id && p.credential ? { id: p.id, url: peerUrl, credential: p.credential, pin: p.pin ?? '' } : undefined;
            const name = p.name || (url ? hostOf(url) : p.id || hostOf(peerUrl ?? ''));
            return { url, peer, name, host: hostOf(url || peerUrl || ''), token: p.token, rootKey: p.rootKeys?.[0], typed: raw };
        }
        const url = /^https?:\/\//i.test(s) ? s : `https://${s}`;
        let u;
        try {
            u = new URL(url);
        }
        catch {
            throw new Error('That doesn’t look like a hub address');
        }
        if (!u.hostname.includes('.') && u.hostname !== 'localhost')
            throw new Error('That doesn’t look like a hub address');
        const base = u.href.replace(/\/+$/, '');
        return { url: base, name: hostOf(base), host: hostOf(base), typed: raw };
    }
    /** After the sign-in: ask how to connect when both ways are possible, else take the one there is. */
    async function proceed(t, mine, viaKey = false) {
        const direct = routes.includes('direct') && Boolean(t.url);
        // Through this computer: with the invite's link credential, or as the signed-in user.
        const local = routes.includes('local') && (Boolean(t.peer) || (Boolean(conn.addUserLink) && Boolean(t.url)));
        if (direct && local && opts.route === 'local')
            await link(t);
        else if (direct && local && opts.route === 'direct')
            await connect(t, mine, viaKey);
        else if (direct && local)
            go({ kind: 'route', target: t, viaKey });
        else if (local)
            go({ kind: 'link', target: t });
        else if (direct)
            await connect(t, mine, viaKey);
        else
            go({ kind: 'error', error: { title: 'This invite doesn’t work here', text: 'This version of Sparrow can’t connect to the hub this way. Ask for a different invite link.' }, retry: () => go({ kind: 'address', value: t.typed }), back: () => go({ kind: 'address', value: t.typed }) });
    }
    async function begin(raw) {
        const mine = ++run;
        go({ kind: 'busy', title: 'Checking the link…' });
        try {
            const t = await toTarget(raw);
            if (mine !== run)
                return;
            if (!t.url) {
                await proceed(t, mine);
                return;
            } // link-only invite: nothing to sign in to
            await discover(t, mine);
        }
        catch (e) {
            if (mine === run)
                go({ kind: 'address', value: raw, error: friendlyError(e) });
        }
    }
    async function discover(t, mine = ++run) {
        go({ kind: 'busy', title: `Finding ${t.host}…` });
        if (t.token) {
            await proceed(t, mine);
            return;
        }
        let disc;
        try {
            disc = await conn.discoverAuth(t.url);
        }
        catch (e) {
            if (mine === run)
                go({ kind: 'error', error: friendlyError(e), retry: () => void discover(t), back: () => go({ kind: 'address', value: t.typed ?? t.url }) });
            return;
        }
        if (mine !== run)
            return;
        const modes = disc?.modes ?? [];
        if (disc?.oidc?.issuer)
            go({ kind: 'signin', target: t, issuer: disc.oidc.issuer, keyAllowed: modes.includes('bearer') });
        else if (modes.includes('bearer'))
            go({ kind: 'key', target: t });
        else
            await proceed(t, mine);
    }
    async function signIn(t, mode) {
        const mine = ++run;
        if (mode === 'local')
            go({ kind: 'busy', title: 'Opening the sign-in page…' });
        else {
            waitingFor = t;
            go({ kind: 'waiting', target: t });
        }
        try {
            const token = await conn.signIn(t.url, mode, { name: t.name, rootKey: t.rootKey ?? '' });
            waitingFor = null;
            if (mine !== run || !token)
                return; // closed, went back, or the page navigates to the in-window sign-in
            await proceed({ ...t, token }, mine);
        }
        catch (e) {
            waitingFor = null;
            if (mine !== run)
                return;
            if (errText(e).toLowerCase().includes('cancel')) {
                void discover(t);
                return;
            }
            go({ kind: 'error', error: friendlyError(e), retry: () => void signIn(t, mode), back: () => void discover(t) });
        }
    }
    async function connect(t, mine, viaKey = false) {
        go({ kind: 'busy', title: `Connecting to ${t.name}…`, text: 'This takes a moment the first time.' });
        try {
            await conn.connectRemote({ name: t.name, url: t.url, token: t.token ?? '', rootKey: t.rootKey ?? '' });
            if (mine === run)
                finish(t.name);
        }
        catch (e) {
            if (mine !== run)
                return;
            const f = friendlyError(e);
            const auth = statusOf(e) === 401 || statusOf(e) === 403;
            if (auth && viaKey) {
                go({ kind: 'key', target: { ...t, token: undefined }, error: 'That key didn’t work. Check it and try again.' });
                return;
            }
            go({ kind: 'error', error: f, retry: () => void (auth ? discover({ ...t, token: undefined }) : connect(t, ++run)), back: () => go({ kind: 'address', value: t.typed ?? t.url }) });
        }
    }
    async function openSaved(p) {
        const mine = ++run;
        const name = p.name || hostOf(p.baseUrl ?? '');
        if (p.signedIn === false && p.baseUrl) {
            await discover({ url: p.baseUrl, name, host: hostOf(p.baseUrl) }, mine);
            return;
        }
        go({ kind: 'busy', title: `Connecting to ${name}…` });
        try {
            await conn.selectProfile(p.id);
            if (mine === run)
                finish(name);
        }
        catch (e) {
            if (mine !== run)
                return;
            const url = p.baseUrl;
            const auth = statusOf(e) === 401 || statusOf(e) === 403;
            go({
                kind: 'error',
                error: auth ? { title: `Sign in to ${name} again`, text: 'Your session for this hub has ended.', detail: errText(e) } : friendlyError(e),
                retry: () => void (auth && url ? discover({ url, name, host: hostOf(url) }) : openSaved(p)),
                back: () => go({ kind: 'address' }),
            });
        }
    }
    async function link(t) {
        const mine = ++run;
        go({ kind: 'busy', title: `Linking ${t.name} to this computer…`, text: 'This takes a moment the first time.' });
        try {
            if (t.peer) {
                // The hub link authenticates with the invite's credential; a sign-in, if there was one, fetches the hub's
                // apps for this computer's hub.
                await conn.addPeer({ ...t.peer, webBaseUrl: t.url, webAuthHeader: t.token ? `Bearer ${t.token}` : '' }, t.rootKey ?? '');
                if (ctx.hub?.remote)
                    await conn.useLocal();
            }
            else {
                // No link credential: this computer's hub connects as the signed-in user.
                await conn.addUserLink({ name: t.name, url: t.url, token: t.token ?? '', rootKey: t.rootKey ?? '' });
            }
            if (mine === run)
                finish(t.name);
        }
        catch (e) {
            if (mine === run)
                go({ kind: 'error', error: friendlyError(e), retry: () => void link(t), back: () => go({ kind: 'address', value: t.typed }) });
        }
    }
    function finish(name) {
        const mine = run;
        go({ kind: 'done', name });
        setTimeout(() => { if (mine === run)
            close(); }, 900);
    }
    // ----- rendering -----
    const hubTile = (t) => `
    <div class="sp-immersive__hub">
      <span class="sp-immersive__avatar" aria-hidden="true">${esc(t.name.trim().charAt(0).toUpperCase() || '?')}</span>
      <span class="sp-immersive__hub-text"><span class="sp-immersive__hub-name">${esc(t.name)}</span>${t.host && t.host !== t.name ? `<span class="sp-immersive__hub-host">${esc(t.host)}</span>` : ''}</span>
    </div>`;
    const details = (f) => f.detail && f.detail !== f.title ? `<details class="sp-immersive__details"><summary>Show details</summary><pre>${esc(f.detail)}</pre></details>` : '';
    function render() {
        const s = step;
        let html = '';
        let footHtml = '';
        switch (s.kind) {
            case 'address': {
                const recent = conn.profiles ?? [];
                html = `
          <img class="sp-immersive__mark" src="${BRAND.icon}" alt="" />
          <h1 class="sp-immersive__title" id="sp-immersive-title">Connect to your workspace</h1>
          <p class="sp-immersive__text">Paste the invite link or the address you got from your team.</p>
          <form class="sp-immersive__form" data-form novalidate>
            <input class="sp-input sp-input--lg${s.error ? ' sp-input--error' : ''}" name="link" placeholder="Invite link or address, e.g. hub.example.com" value="${esc(s.value ?? '')}" autocomplete="off" spellcheck="false" aria-label="Invite link or address" ${s.error ? 'aria-invalid="true" aria-describedby="sp-immersive-err"' : ''} />
            ${s.error ? `<div class="sp-immersive__error" id="sp-immersive-err"><strong>${esc(s.error.title)}</strong> ${esc(s.error.text)}</div>` : ''}
            <button type="submit" class="sp-btn sp-btn--primary sp-btn--lg">Continue</button>
          </form>
          ${recent.length ? `
            <div class="sp-immersive__recent">
              <div class="sp-immersive__label">Recent</div>
              ${recent.map((p) => `<div class="sp-immersive__recent-row">
                <button type="button" class="sp-immersive__recent-item" data-saved="${esc(p.id)}">
                  <span class="sp-immersive__avatar sp-immersive__avatar--sm" aria-hidden="true">${esc((p.name || '?').charAt(0).toUpperCase())}</span>
                  <span class="sp-immersive__hub-text"><span class="sp-immersive__hub-name">${esc(p.name)}</span><span class="sp-immersive__hub-host">${esc(hostOf(p.baseUrl ?? p.peer?.url ?? ''))}${p.signedIn === false ? ' · signed out' : ''}</span></span>
                </button>
                <button type="button" class="sp-icon-btn sp-immersive__forget" data-forget="${esc(p.id)}" aria-label="Forget ${esc(p.name)}" title="Forget">${icon('x', 'sp-icon--sm')}</button>
              </div>`).join('')}
            </div>` : ''}`;
                footHtml = `${opts.required ? '' : '<button type="button" class="sp-link" data-skip>Skip for now</button>'}
          <button type="button" class="sp-link" data-advanced>${icon('sliders', 'sp-icon--sm')}Advanced setup</button>`;
                break;
            }
            case 'busy':
                html = `
          <div class="sp-spinner" role="progressbar" aria-label="${esc(s.title)}"></div>
          <h1 class="sp-immersive__title" id="sp-immersive-title">${esc(s.title)}</h1>
          ${s.text ? `<p class="sp-immersive__text">${esc(s.text)}</p>` : ''}`;
                break;
            case 'signin':
                html = `
          ${hubTile(s.target)}
          <h1 class="sp-immersive__title" id="sp-immersive-title">${opts.reason === 'expired' && s.target.url === opts.hub?.url ? 'Your session has ended' : `Sign in to ${esc(s.target.name)}`}</h1>
          <p class="sp-immersive__text">${opts.reason === 'expired' && s.target.url === opts.hub?.url ? 'Sign in again to pick up where you left off.' : 'You’ll sign in with your organisation’s account. Your browser opens for it.'}</p>
          <div class="sp-immersive__actions">
            <button type="button" class="sp-btn sp-btn--primary sp-btn--lg" data-system>${icon('external')}Continue in browser</button>
            <button type="button" class="sp-link" data-local>Sign in inside Sparrow instead</button>
            ${s.keyAllowed ? '<button type="button" class="sp-link" data-key>I have an access key</button>' : ''}
          </div>
          <p class="sp-immersive__fine">Signing in with ${esc(hostOf(s.issuer))}</p>`;
                footHtml = backButton();
                break;
            case 'key':
                html = `
          ${hubTile(s.target)}
          <h1 class="sp-immersive__title" id="sp-immersive-title">Enter your access key</h1>
          <p class="sp-immersive__text">Whoever runs ${esc(s.target.name)} can give you one.</p>
          <form class="sp-immersive__form" data-form novalidate>
            <input class="sp-input sp-input--lg${s.error ? ' sp-input--error' : ''}" name="key" type="password" placeholder="Access key" autocomplete="off" aria-label="Access key" />
            ${s.error ? `<div class="sp-immersive__error">${esc(s.error)}</div>` : ''}
            <button type="submit" class="sp-btn sp-btn--primary sp-btn--lg">Continue</button>
          </form>
          <button type="button" class="sp-link" data-nokey>Continue without a key</button>`;
                footHtml = backButton();
                break;
            case 'waiting':
                html = `
          <div class="sp-immersive__pulse"><img src="${BRAND.icon}" alt="" /></div>
          <h1 class="sp-immersive__title" id="sp-immersive-title">Finish signing in in your browser</h1>
          <p class="sp-immersive__text">We opened a browser window for ${esc(s.target.name)}. When you’re done there, come back here. Sparrow carries on by itself.</p>
          <div class="sp-immersive__actions">
            ${conn.reopenSignIn ? `<button type="button" class="sp-btn sp-btn--lg" data-reopen>${icon('external')}Open the sign-in page again</button>` : ''}
            <button type="button" class="sp-link" data-cancel>Cancel</button>
          </div>`;
                break;
            case 'route':
                html = `
          ${hubTile(s.target)}
          <h1 class="sp-immersive__title" id="sp-immersive-title">How should Sparrow connect?</h1>
          <p class="sp-immersive__text">You can change this later by connecting again.</p>
          <div class="sp-immersive__choices" role="group" aria-label="How to connect">
            <button type="button" class="sp-immersive__choice" data-route="direct">
              <span class="sp-immersive__choice-title">Directly <span class="sp-badge sp-badge--accent">Recommended</span></span>
              <span class="sp-immersive__choice-text">This window works with ${esc(s.target.name)} on its own.</span>
            </button>
            <button type="button" class="sp-immersive__choice" data-route="local">
              <span class="sp-immersive__choice-title">Through this computer</span>
              <span class="sp-immersive__choice-text">Your computer’s own hub links to ${esc(s.target.name)}, so its apps sit next to your local ones and keep their last copy when you’re offline.</span>
            </button>
          </div>`;
                footHtml = backButton();
                break;
            case 'link':
                html = `
          ${hubTile(s.target)}
          <h1 class="sp-immersive__title" id="sp-immersive-title">Link this hub to your computer?</h1>
          <p class="sp-immersive__text">Its apps and services become available here next to your own. You can remove it again at any time.</p>
          <div class="sp-immersive__actions"><button type="button" class="sp-btn sp-btn--primary sp-btn--lg" data-link>Link hub</button></div>`;
                footHtml = backButton();
                break;
            case 'done':
                html = `
          <div class="sp-immersive__check">${icon('check')}</div>
          <h1 class="sp-immersive__title" id="sp-immersive-title">You’re connected</h1>
          <p class="sp-immersive__text">${esc(s.name)} is ready.</p>`;
                break;
            case 'error':
                html = `
          <div class="sp-immersive__alert">${icon('alert')}</div>
          <h1 class="sp-immersive__title" id="sp-immersive-title">${esc(s.error.title)}</h1>
          <p class="sp-immersive__text">${esc(s.error.text)}</p>
          <div class="sp-immersive__actions"><button type="button" class="sp-btn sp-btn--primary sp-btn--lg" data-retry>Try again</button></div>
          ${details(s.error)}`;
                footHtml = s.back ? backButton() : '';
                break;
        }
        card.innerHTML = html;
        card.dataset.step = s.kind;
        foot.innerHTML = footHtml;
        wire();
        // Focus what the person does next: the field, else the main button.
        const first = q(card, 'input') ?? q(card, '.sp-btn--primary') ?? q(card, 'button');
        first?.focus();
    }
    function backButton() {
        return `<button type="button" class="sp-link" data-back>${icon('back', 'sp-icon--sm')}Back</button>`;
    }
    function wire() {
        const s = step;
        q(foot, '[data-advanced]')?.addEventListener('click', () => { close(); openConnectDialog(ctx); });
        q(foot, '[data-skip]')?.addEventListener('click', close);
        q(foot, '[data-back]')?.addEventListener('click', () => {
            run++;
            if (waitingFor) {
                void conn.cancelSignIn?.();
                waitingFor = null;
            }
            if (s.kind === 'error' && s.back)
                s.back();
            else if ((s.kind === 'key' || s.kind === 'signin') && opts.hub && !opts.link)
                go({ kind: 'address' });
            else
                go({ kind: 'address', value: s.kind === 'signin' || s.kind === 'key' ? s.target.typed ?? s.target.url : undefined });
        });
        if (s.kind === 'address') {
            const form = q(card, '[data-form]');
            form.addEventListener('submit', (ev) => {
                ev.preventDefault();
                const v = form.elements.namedItem('link').value;
                if (v.trim())
                    void begin(v);
                else
                    form.elements.namedItem('link').focus();
            });
            qa(card, '[data-saved]').forEach((b) => b.addEventListener('click', () => {
                const p = (conn.profiles ?? []).find((x) => x.id === b.dataset.saved);
                if (p)
                    void openSaved(p);
            }));
            qa(card, '[data-forget]').forEach((b) => b.addEventListener('click', async () => {
                const p = (conn.profiles ?? []).find((x) => x.id === b.dataset.forget);
                if (p && await forgetHub(ctx, p) && step.kind === 'address')
                    render();
            }));
        }
        else if (s.kind === 'signin') {
            q(card, '[data-system]').addEventListener('click', () => void signIn(s.target, 'system'));
            q(card, '[data-local]').addEventListener('click', () => void signIn(s.target, 'local'));
            q(card, '[data-key]')?.addEventListener('click', () => go({ kind: 'key', target: s.target }));
        }
        else if (s.kind === 'key') {
            const form = q(card, '[data-form]');
            form.addEventListener('submit', (ev) => {
                ev.preventDefault();
                const key = form.elements.namedItem('key').value.trim();
                if (!key) {
                    go({ kind: 'key', target: s.target, error: 'Enter the key you were given.' });
                    return;
                }
                void proceed({ ...s.target, token: key }, ++run, true);
            });
            q(card, '[data-nokey]').addEventListener('click', () => void proceed(s.target, ++run));
        }
        else if (s.kind === 'waiting') {
            q(card, '[data-reopen]')?.addEventListener('click', () => void conn.reopenSignIn?.());
            q(card, '[data-cancel]').addEventListener('click', () => {
                run++;
                void conn.cancelSignIn?.();
                waitingFor = null;
                void discover(s.target);
            });
        }
        else if (s.kind === 'route') {
            q(card, '[data-route="direct"]').addEventListener('click', () => void connect(s.target, ++run, s.viaKey));
            q(card, '[data-route="local"]').addEventListener('click', () => void link(s.target));
        }
        else if (s.kind === 'link') {
            q(card, '[data-link]').addEventListener('click', () => void link(s.target));
        }
        else if (s.kind === 'error') {
            q(card, '[data-retry]').addEventListener('click', () => s.retry());
        }
    }
    // ----- start -----
    if (opts.hub)
        void discover({ url: opts.hub.url, name: opts.hub.name || hostOf(opts.hub.url), host: hostOf(opts.hub.url), rootKey: opts.hub.rootKey });
    else if (opts.link)
        void begin(opts.link);
    else
        render();
    return close;
}
//# sourceMappingURL=sign-in.js.map