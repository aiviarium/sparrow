/// <reference lib="dom" />
// Editable settings: the hub's configuration through sparrow.hub.admin (nodes, access policy, secrets) and this
// app's own connection settings through Connections.
import { cbor } from '@aiviarium/sparrow';
import { createComponent } from 'solid-js';
import { render } from '@solidjs/web';
import { ensureStyles, errText, esc, icon, note, q, qa } from './common.js';
import { AccessScreen, AdminNodes, AppSettingsScreen } from './settings-screens.js';
import { mountScreen } from './hub-screens.js';
import { perfOn, setPerfOn } from './perf.js';
export { editNode } from './settings-screens.js';
const ADMIN = 'sparrow.hub.admin';
const POLICY = 'ref.policy';
/** How long the hub waits for a commit to be confirmed before it undoes it by itself. */
const CONFIRM_MS = 30_000;
const LEVELS = ['view', 'use', 'manage'];
/** A change the hub refused: what was wrong, as the hub said it. */
export class ConfigProblems extends Error {
    problems;
    constructor(problems) {
        super(problems.map((p) => `${p.path.join(' › ')}: ${p.message}`).join('\n'));
        this.problems = problems;
    }
}
async function adminReadable(sess) {
    if (!sess || !sess.peerFacet(ADMIN))
        return null;
    try {
        return (await sess.call(ADMIN, 'get', null));
    }
    catch {
        return null;
    }
}
/** The grants of the reference hub's ref.policy extension. */
export function readGrants(cfg) {
    const raw = cfg.extensions?.[POLICY];
    if (!raw)
        return [];
    const v = cbor.decode(raw);
    return Array.isArray(v) ? v.filter((g) => Array.isArray(g) && g.length === 3).map((g) => [String(g[0]), String(g[1]), g[2]]) : [];
}
/** cfg with its ref.policy replaced by grants. */
export function withGrants(cfg, grants) {
    const next = structuredClone(cfg);
    next.extensions = { ...(next.extensions ?? {}), [POLICY]: cbor.encode(grants) };
    return next;
}
/**
 * Validates and commits next against snap. The commit must be confirmed within 30 seconds; it is, as soon as the
 * hub answers again over this session, so a change that cuts this session off is undone by the hub.
 * Throws ConfigProblems when the hub refuses the document.
 */
export async function commitConfig(sess, snap, next) {
    const stale = (e) => {
        const d = e.details;
        if (Array.isArray(d?.value))
            throw new ConfigProblems(d.value);
        if (e.code === 'aborted')
            throw new Error('The hub’s settings changed meanwhile, or another change is waiting to be confirmed. Reload and try again.');
        throw e;
    };
    const problems = (await sess.call(ADMIN, 'validate', { base: snap.revision, config: next }).catch(stale));
    if (problems?.length)
        throw new ConfigProblems(problems);
    const rev = await sess.call(ADMIN, 'commit', { base: snap.revision, config: next, confirmWithinMs: CONFIRM_MS }).catch(stale);
    try {
        await sess.call(ADMIN, 'get', null);
        await sess.call(ADMIN, 'confirm', rev);
    }
    catch (e) {
        throw new Error(`The hub took the change but stopped answering, so it will undo it within ${CONFIRM_MS / 1000} seconds. (${errText(e)})`);
    }
}
// -------------------------------------------------------------------------------------------------------------
// The editors are Solid components in settings-screens.tsx; these draw them into an element.
// -------------------------------------------------------------------------------------------------------------
function problemsNote(e) {
    if (e instanceof ConfigProblems) {
        return `<div class="sp-note sp-note--danger">${icon('alert')}<div class="sp-note__body">The hub refused this change:<ul class="sp-problems">${e.problems
            .map((p) => `<li><span class="sp-mono">${esc(p.path.join(' › '))}</span> ${esc(p.message)}</li>`).join('')}</ul></div></div>`;
    }
    return note('danger', errText(e));
}
/** A dialog with a form. Resolves true when it saved, false when it was closed. */
export function formDialog(opts) {
    ensureStyles();
    return new Promise((resolve) => {
        const scrim = document.createElement('div');
        scrim.className = 'sp-ui sp-scrim sp-scrim--center';
        scrim.innerHTML = `
      <form class="sp-dialog ${opts.wide ? '' : 'sp-dialog--md'}" role="dialog" aria-modal="true" aria-labelledby="sp-form-title" novalidate>
        <div class="sp-dialog__head">
          <div class="sp-dialog__titles">
            <h2 class="sp-dialog__title" id="sp-form-title">${esc(opts.title)}</h2>
            ${opts.sub ? `<span class="sp-dialog__sub">${opts.sub}</span>` : ''}
          </div>
          <button type="button" class="sp-icon-btn" data-close aria-label="Close">${icon('x')}</button>
        </div>
        <div class="sp-dialog__body sp-form">${opts.body}<div data-msg></div></div>
        <div class="sp-dialog__foot">
          <button type="button" class="sp-btn" data-close>Cancel</button>
          <button type="submit" class="sp-btn sp-btn--primary" data-save>${esc(opts.submit)}</button>
        </div>
      </form>`;
        const form = q(scrim, 'form');
        const msg = q(scrim, '[data-msg]');
        const saveBtn = q(scrim, '[data-save]');
        const done = (v) => {
            document.removeEventListener('keydown', onKey, true);
            scrim.remove();
            resolve(v);
        };
        const onKey = (ev) => { if (ev.key === 'Escape') {
            ev.stopPropagation();
            done(false);
        } };
        document.addEventListener('keydown', onKey, true);
        scrim.addEventListener('mousedown', (ev) => { if (ev.target === scrim)
            done(false); });
        qa(scrim, '[data-close]').forEach((b) => b.addEventListener('click', () => done(false)));
        form.addEventListener('submit', async (ev) => {
            ev.preventDefault();
            saveBtn.disabled = true;
            msg.innerHTML = '';
            try {
                await opts.save(form);
                done(true);
            }
            catch (e) {
                msg.innerHTML = problemsNote(e);
                saveBtn.disabled = false;
            }
        });
        document.body.appendChild(scrim);
        opts.mount?.(form);
        setTimeout(() => q(form, 'input:not([readonly]):not([type=hidden]), select')?.focus(), 0);
    });
}
/** Nodes table rows and their actions (AdminNodes), for code that draws into an element of its own. */
export function renderAdminNodes(el, sess, snap, redraw, hidden) {
    drawn.get(el)?.();
    el.textContent = '';
    drawn.set(el, render(() => createComponent(AdminNodes, { sess, snap, hidden, reload: () => void redraw() }), el));
    return Promise.resolve();
}
const drawn = new WeakMap();
/** The access policy and the hub's secrets (AccessScreen). */
export function renderAccess(el, ctx) {
    return mountScreen(el, AccessScreen, ctx);
}
/** Settings of this app: display, sign-in, publisher keys and saved hubs (AppSettingsScreen). */
export function renderAppSettings(el, ctx) {
    return mountScreen(el, AppSettingsScreen, ctx);
}
export { adminReadable };
const HEX_KEY = /^[0-9a-f]{64}$/;
export function appSettings(ctx) {
    const subs = new Set();
    const changed = () => subs.forEach((f) => f());
    const conn = () => ctx.connections;
    const stored = () => ({
        oidcBrowser: (conn()?.oidcBrowser ?? 'system'),
        oidcCallbackPort: conn()?.oidcCallbackPort ?? 0,
        rootKeys: [...(conn()?.rootKeys ?? [])],
    });
    const update = async (patch) => {
        const c = conn();
        if (!c?.updateSettings)
            throw new Error('This app keeps no settings file.');
        await c.updateSettings({ ...stored(), ...patch });
    };
    return {
        get file() {
            return conn()?.configPath;
        },
        list() {
            const out = [
                {
                    key: 'display.performance',
                    title: 'Show performance',
                    description: 'Frames per second, the longest frame, the round trip to the hub and the transport, under the Sparrow title.',
                    category: 'Display',
                    kind: 'boolean',
                    value: perfOn(),
                },
            ];
            if (!conn()?.updateSettings)
                return out;
            const s = stored();
            out.push({
                key: 'signIn.browser',
                title: 'Open sign-in pages',
                description: 'Your browser may already be signed in. In this window, press Ctrl+Alt+Shift+R to give up on a sign-in.',
                category: 'Sign-in',
                kind: 'enum',
                options: [
                    { value: 'system', label: 'In my browser' },
                    { value: 'local', label: 'In this window' },
                ],
                value: s.oidcBrowser,
            }, {
                key: 'signIn.callbackPort',
                title: 'Callback port',
                description: 'Where the identity provider sends you back to. Empty uses any free port; set one only if the provider needs a fixed address.',
                category: 'Sign-in',
                kind: 'integer',
                value: s.oidcCallbackPort || undefined,
                placeholder: 'any',
            }, {
                key: 'publishers.keys',
                title: 'Trusted publishers',
                description: 'Web modules signed by these keys may run here, one 64-hex-character key per line. Without one, no hub can replace this view with its own app.',
                category: 'Security',
                kind: 'text',
                value: s.rootKeys.join('\n'),
                restart: true,
            });
            return out;
        },
        async set(key, value) {
            switch (key) {
                case 'display.performance':
                    setPerfOn(Boolean(value));
                    break;
                case 'signIn.browser':
                    if (value !== 'system' && value !== 'local')
                        throw new Error('Pick the browser or this window.');
                    await update({ oidcBrowser: value });
                    break;
                case 'signIn.callbackPort': {
                    const n = value === '' || value === null || value === undefined ? 0 : Number(value);
                    if (!Number.isInteger(n) || n < 0 || n > 65535 || (n > 0 && n < 1024))
                        throw new Error('The callback port must be empty or between 1024 and 65535.');
                    await update({ oidcCallbackPort: n });
                    break;
                }
                case 'publishers.keys': {
                    const keys = String(value ?? '').split(/[\s,]+/).map((k) => k.trim().toLowerCase()).filter(Boolean);
                    const bad = keys.find((k) => !HEX_KEY.test(k));
                    if (bad)
                        throw new Error(`${bad.slice(0, 16)}… is not a key: a publisher key is 64 hex characters.`);
                    await update({ rootKeys: keys });
                    break;
                }
                default:
                    throw new Error(`No app setting ${key}.`);
            }
            changed();
        },
        onChange(cb) {
            subs.add(cb);
            return () => subs.delete(cb);
        },
    };
}
//# sourceMappingURL=settings.js.map