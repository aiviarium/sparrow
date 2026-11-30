/// <reference lib="dom" />
// Editable settings: the hub's configuration through sparrow.hub.admin (nodes, access policy, secrets) and this
// app's own connection settings through Connections.
import { cbor } from '@aiviarium/sparrow';
import { BRAND, ensureStyles, errText, esc, icon, note, q, qa } from './common.js';
import { perfOn, setPerfOn } from './perf.js';
// hub-ui imports this module too; these are only used inside functions, so the cycle is harmless.
import { confirmDialog, forgetHub, kindLabel } from './hub-ui.js';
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
// Small building blocks
// -------------------------------------------------------------------------------------------------------------
function section(title, count, end, body, sub = '') {
    return `<section class="sp-section">
    <div class="sp-section__head">
      <h2 class="sp-section__title">${title}</h2>
      ${count == null ? '' : `<span class="sp-count">${count}</span>`}
      ${sub ? `<span class="sp-section__sub">${sub}</span>` : ''}
      <div class="sp-section__end">${end}</div>
    </div>
    <div class="sp-card">${body}</div>
  </section>`;
}
function empty(title, text) {
    return `<div class="sp-empty"><img src="${BRAND.icon}" alt="" /><div class="sp-empty__title">${title}</div><div class="sp-empty__text">${text}</div></div>`;
}
const field = (label, input, help = '') => `<label class="sp-field"><span class="sp-field__label">${label}</span>${input}${help ? `<span class="sp-field__help">${help}</span>` : ''}</label>`;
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
const val = (form, name) => (form.elements.namedItem(name)?.value ?? '').trim();
const checked = (form, name) => Boolean(form.elements.namedItem(name)?.checked);
const NODE_ID = /^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$/;
function nodeIdError(id) {
    if (!id)
        return 'Give the node an ID.';
    if (!NODE_ID.test(id))
        return 'Use lowercase letters, digits, dashes and dots, like acme.charts.';
    return '';
}
// -------------------------------------------------------------------------------------------------------------
// Nodes
// -------------------------------------------------------------------------------------------------------------
/** The secrets of cfg that a node's link names, by secret, with the node naming it. */
function secretUsers(cfg) {
    const m = new Map();
    for (const [id, n] of Object.entries(cfg.nodes ?? {})) {
        m.set(n.link.variant === 'dial' ? n.link.value.credential : n.link.value, id);
    }
    return m;
}
/** Opens the node editor. Without id it adds a node. Resolves true when the hub took the change. */
export async function editNode(sess, snap, id) {
    const secrets = (await sess.call(ADMIN, 'listSecrets', null)) ?? [];
    const cur = id ? snap.config.nodes[id] : undefined;
    const dial = cur?.link.variant === 'dial' ? cur.link.value : undefined;
    const credential = cur ? (cur.link.variant === 'dial' ? cur.link.value.credential : cur.link.value) : '';
    const users = secretUsers(snap.config);
    const mode = dial ? 'dial' : 'credential';
    const options = secrets.map((s) => {
        const user = users.get(s);
        const taken = user && user !== id;
        return `<option value="${esc(s)}" ${s === credential ? 'selected' : ''} ${taken ? 'disabled' : ''}>${esc(s)}${taken ? ` (used by ${esc(user)})` : ''}</option>`;
    }).join('');
    const body = `
    ${field('Node ID', `<input class="sp-input sp-mono" name="id" value="${esc(id ?? '')}" ${id ? 'readonly' : ''} placeholder="acme.charts" autocomplete="off" spellcheck="false" />`, id ? 'A node keeps its ID. Remove it and add it again to rename it.' : 'Lowercase letters, digits, dashes and dots. Its facets are listed as <span class="sp-mono">&lt;id&gt;/&lt;facet&gt;</span> when it is a hub.')}
    <div class="sp-field"><span class="sp-field__label">Connection</span>
      <div class="sp-seg" role="tablist" data-mode>
        <button type="button" class="sp-seg__item" role="tab" data-v="credential" aria-selected="${mode === 'credential'}">The node connects to this hub</button>
        <button type="button" class="sp-seg__item" role="tab" data-v="dial" aria-selected="${mode === 'dial'}">This hub connects to the node</button>
      </div>
      <input type="hidden" name="mode" value="${mode}" />
    </div>
    <div data-dial ${mode === 'dial' ? '' : 'hidden'}>
      ${field('Address', `<input class="sp-input sp-mono" name="url" value="${esc(dial?.url ?? '')}" placeholder="https://node.example.com:4450/sparrow/wt" autocomplete="off" spellcheck="false" />`, '<span class="sp-mono">https://</span> for WebTransport, <span class="sp-mono">wss://</span> for WebSocket.')}
      ${field('Certificate pin', `<input class="sp-input sp-mono" name="pin" value="${esc(dial ? cbor.toHex(dial.pin) : '')}" placeholder="64 hex characters" autocomplete="off" spellcheck="false" />`, 'SHA-256 of the node’s public key (SubjectPublicKeyInfo), as the node prints it.')}
    </div>
    ${field('Credential', `<select class="sp-input sp-mono" name="secret">
        ${options}
        <option value="" ${credential ? '' : 'selected'}>New secret…</option>
      </select>`, '<span data-cred-help></span>')}
    <div class="sp-form__pair" data-new-secret ${credential ? 'hidden' : ''}>
      ${field('Secret name', `<input class="sp-input sp-mono" name="secretName" placeholder="acme-charts-link" autocomplete="off" spellcheck="false" />`)}
      ${field('Secret value', `<input class="sp-input sp-mono" name="secretValue" type="password" placeholder="A long random value" autocomplete="new-password" />`)}
    </div>
    <div class="sp-checks">
      <label class="sp-check"><input type="checkbox" name="peer" ${cur?.peer ? 'checked' : ''} /> <span>It is another hub <span class="sp-muted">(its facets are brought in)</span></span></label>
      <label class="sp-check"><input type="checkbox" name="enabled" ${cur?.enabled === false ? '' : 'checked'} /> <span>Enabled</span></label>
    </div>`;
    return formDialog({
        title: id ? `Edit ${id}` : 'Add a node',
        sub: 'The hub reconnects the node with the new settings.',
        body,
        submit: id ? 'Save' : 'Add node',
        mount(form) {
            const modeIn = form.elements.namedItem('mode');
            const dialBox = q(form, '[data-dial]');
            const credHelp = q(form, '[data-cred-help]');
            const sync = () => {
                credHelp.textContent = modeIn.value === 'dial'
                    ? 'What this hub presents to the node when it connects.'
                    : 'What the node presents when it connects. Give the node the same value.';
                dialBox.hidden = modeIn.value !== 'dial';
            };
            qa(form, '[data-mode] [data-v]').forEach((b) => b.addEventListener('click', () => {
                modeIn.value = b.dataset.v;
                qa(form, '[data-mode] [data-v]').forEach((x) => x.setAttribute('aria-selected', String(x === b)));
                sync();
            }));
            const sel = form.elements.namedItem('secret');
            const newBox = q(form, '[data-new-secret]');
            sel.addEventListener('change', () => { newBox.hidden = sel.value !== ''; });
            const idIn = form.elements.namedItem('id');
            const nameIn = form.elements.namedItem('secretName');
            let touched = false;
            nameIn.addEventListener('input', () => { touched = true; });
            idIn.addEventListener('input', () => { if (!touched)
                nameIn.value = idIn.value ? `${idIn.value.replace(/\./g, '-')}-link` : ''; });
            if (id && !credential)
                nameIn.value = `${id.replace(/\./g, '-')}-link`;
            sync();
        },
        async save(form) {
            const nid = val(form, 'id');
            const bad = nodeIdError(nid);
            if (bad)
                throw new Error(bad);
            if (!id && snap.config.nodes[nid])
                throw new Error(`There is already a node ${nid}.`);
            let secret = val(form, 'secret');
            let created = '';
            if (!secret) {
                secret = val(form, 'secretName');
                const value = form.elements.namedItem('secretValue').value;
                if (!secret || !value)
                    throw new Error('Name the new secret and give it a value.');
                await sess.call(ADMIN, 'setSecret', { name: secret, value: new TextEncoder().encode(value) });
                created = secret;
            }
            let link;
            if (val(form, 'mode') === 'dial') {
                const pinHex = val(form, 'pin').toLowerCase().replace(/[\s:]/g, '');
                if (!/^[0-9a-f]{64}$/.test(pinHex))
                    throw new Error('The certificate pin must be 64 hex characters.');
                link = { variant: 'dial', value: { url: val(form, 'url'), pin: cbor.fromHex(pinHex), credential: secret } };
            }
            else {
                link = { variant: 'credential', value: secret };
            }
            const node = { ...(cur ?? {}), link };
            if (checked(form, 'peer'))
                node.peer = true;
            else
                delete node.peer;
            if (checked(form, 'enabled'))
                delete node.enabled;
            else
                node.enabled = false;
            const next = structuredClone(snap.config);
            next.nodes = { ...next.nodes, [nid]: node };
            try {
                await commitConfig(sess, snap, next);
            }
            catch (e) {
                if (created)
                    await sess.call(ADMIN, 'deleteSecret', created).catch(() => undefined);
                throw e;
            }
        },
    });
}
// Thrown when a dialog was closed: nothing to show, nothing to redraw.
const CLOSED = Symbol('closed');
/** Nodes table rows and their actions; used by the Nodes view. */
export async function renderAdminNodes(el, sess, snap, redraw, hidden) {
    // hidden are nodes managed elsewhere, such as the hubs linked into this computer's hub.
    const entries = Object.entries(snap.config.nodes ?? {}).filter(([id]) => !hidden?.has(id)).sort(([a], [b]) => a.localeCompare(b));
    const pending = snap.state === 'pending';
    el.innerHTML = `
    ${pending ? `<div class="sp-pad">${note('info', 'A change to this hub is waiting to be confirmed. Editing is possible again once it is confirmed or undone.')}</div>` : ''}
    <div data-msg></div>
    ${entries.length
        ? `<table class="sp-table"><thead><tr><th>ID</th><th>Kind</th><th>Connection</th><th>Credential</th><th>State</th><th></th></tr></thead><tbody>${entries.map(([id, n]) => {
            const enabled = n.enabled !== false;
            const dial = n.link.variant === 'dial' ? n.link.value : null;
            return `<tr>
            <td class="sp-mono">${esc(id)}</td>
            <td><span class="sp-badge">${n.peer ? 'hub' : 'node'}</span></td>
            <td class="sp-mono sp-muted">${dial ? esc(dial.url) : 'connects in'}</td>
            <td class="sp-mono sp-muted">${esc(dial ? dial.credential : n.link.value)}</td>
            <td><span class="sp-state"><span class="sp-dot ${enabled ? 'sp-dot--ok' : 'sp-dot--idle'}"></span>${enabled ? 'enabled' : 'disabled'}</span></td>
            <td class="sp-actions">
              <button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-toggle="${esc(id)}">${enabled ? 'Disable' : 'Enable'}</button>
              <button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-edit="${esc(id)}">Edit</button>
              <button type="button" class="sp-icon-btn" data-remove="${esc(id)}" aria-label="Remove ${esc(id)}" title="Remove">${icon('trash', 'sp-icon--sm')}</button>
            </td>
          </tr>`;
        }).join('')}</tbody></table>`
        : empty('No nodes', 'Add a node to bring its facets into this hub.')}`;
    const msg = q(el, '[data-msg]');
    const run = async (fn) => {
        msg.innerHTML = '';
        try {
            await fn();
            await redraw();
        }
        catch (e) {
            if (e !== CLOSED)
                msg.innerHTML = `<div class="sp-pad">${problemsNote(e)}</div>`;
        }
    };
    qa(el, '[data-edit]').forEach((b) => b.addEventListener('click', () => void run(async () => { if (!(await editNode(sess, snap, b.dataset.edit)))
        throw CLOSED; })));
    qa(el, '[data-toggle]').forEach((b) => b.addEventListener('click', () => void run(async () => {
        const next = structuredClone(snap.config);
        const n = next.nodes[b.dataset.toggle];
        if (n.enabled === false)
            delete n.enabled;
        else
            n.enabled = false;
        await commitConfig(sess, snap, next);
    })));
    qa(el, '[data-remove]').forEach((b) => b.addEventListener('click', () => void run(async () => {
        const id = b.dataset.remove;
        if (!(await confirmDialog({ title: `Remove ${id}?`, text: 'The hub disconnects it and forgets its settings. Its credential stays stored under Access & secrets.', confirm: 'Remove node', danger: true })))
            throw CLOSED;
        const next = structuredClone(snap.config);
        delete next.nodes[id];
        await commitConfig(sess, snap, next);
    })));
}
// -------------------------------------------------------------------------------------------------------------
// Access & secrets
// -------------------------------------------------------------------------------------------------------------
const PRINCIPAL = /^(\*|(peer:[a-z0-9.-]+\/)?(user|group|node):[A-Za-z0-9._@-]+)$/;
const FACET_PATTERN = /^(\*|[A-Za-z0-9._/-]+(\.\*)?)$/;
/** The access policy (ref.policy) as an editable table, and the hub's secrets. */
export async function renderAccess(el, ctx) {
    if (!el.closest('.sp-ui'))
        el.classList.add('sp-ui');
    const sess = ctx.session;
    const snap = await adminReadable(sess);
    if (!sess || !snap) {
        el.innerHTML = `<div class="sp-view-stack">${section('Access', null, '', empty('No access', 'Your account cannot manage this hub.'))}</div>`;
        return;
    }
    let secrets = [];
    let secretsErr = '';
    try {
        secrets = (await sess.call(ADMIN, 'listSecrets', null)) ?? [];
    }
    catch (e) {
        secretsErr = errText(e);
    }
    let grants = [];
    let policyErr = '';
    try {
        grants = readGrants(snap.config);
    }
    catch (e) {
        policyErr = `The stored policy could not be read: ${errText(e)}`;
    }
    const users = secretUsers(snap.config);
    const redraw = () => renderAccess(el, ctx);
    const grantRow = (g) => `<tr data-grant>
      <td><input class="sp-input sp-input--cell sp-mono" data-k="principal" value="${esc(g[0])}" placeholder="user:alice, group:ops or *" spellcheck="false" autocomplete="off" /></td>
      <td><input class="sp-input sp-input--cell sp-mono" data-k="facet" value="${esc(g[1])}" placeholder="*, acme.charts or acme.*" spellcheck="false" autocomplete="off" /></td>
      <td><select class="sp-input sp-input--cell" data-k="level">${LEVELS.map((l) => `<option ${l === g[2] ? 'selected' : ''}>${l}</option>`).join('')}</select></td>
      <td class="sp-actions"><button type="button" class="sp-icon-btn" data-del-grant aria-label="Remove rule" title="Remove">${icon('trash', 'sp-icon--sm')}</button></td>
    </tr>`;
    el.innerHTML = `<div class="sp-view-stack">
    ${section('Access', null, `
        <button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-add-grant>${icon('plus', 'sp-icon--sm')}Add rule</button>
        <button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-discard hidden>Discard</button>
        <button type="button" class="sp-btn sp-btn--primary sp-btn--sm" data-save-policy hidden>Save changes</button>`, `
      ${policyErr ? `<div class="sp-pad">${note('danger', policyErr)}</div>` : ''}
      <div data-policy-msg></div>
      <table class="sp-table sp-table--edit"><thead><tr><th>Who</th><th>Facets</th><th>Level</th><th></th></tr></thead>
        <tbody data-grants>${grants.map(grantRow).join('')}</tbody></table>
      <div class="sp-pad sp-muted sp-small" data-grants-empty ${grants.length ? 'hidden' : ''}>No rules: only the hub’s administrators can use it.</div>`, '<span class="sp-muted">view lists a facet, use calls it, manage also changes settings</span>')}
    ${section('Secrets', secrets.length, '', `
      ${secretsErr ? `<div class="sp-pad">${note('danger', secretsErr)}</div>` : ''}
      <form class="sp-inline-form" data-secret-form>
        <input class="sp-input sp-mono" name="name" placeholder="Name, e.g. peer-eu" required autocomplete="off" spellcheck="false" />
        <input class="sp-input sp-mono" name="value" type="password" placeholder="Value" required autocomplete="new-password" />
        <button class="sp-btn sp-btn--primary" type="submit">Store secret</button>
      </form>
      <div data-secret-msg></div>
      ${secrets.length
        ? `<table class="sp-table"><thead><tr><th>Name</th><th>Used by</th><th></th></tr></thead><tbody>${secrets.map((name) => `<tr>
            <td class="sp-mono">${esc(name)}</td>
            <td class="sp-mono sp-muted">${esc(users.get(name) ?? '–')}</td>
            <td class="sp-actions"><button type="button" class="sp-icon-btn" data-del="${esc(name)}" aria-label="Delete ${esc(name)}" title="${users.has(name) ? 'In use' : 'Delete'}" ${users.has(name) ? 'disabled' : ''}>${icon('trash', 'sp-icon--sm')}</button></td>
          </tr>`).join('')}</tbody></table>`
        : empty('No secrets', 'Credentials for nodes and linked hubs live here. Values can be stored but never read back.')}`, '<span class="sp-muted">a stored value cannot be changed; store a new one and point the node at it</span>')}
  </div>`;
    // Policy editing: rows are edited in place and saved as a whole.
    const body = q(el, '[data-grants]');
    const saveBtn = q(el, '[data-save-policy]');
    const discardBtn = q(el, '[data-discard]');
    const emptyNote = q(el, '[data-grants-empty]');
    const policyMsg = q(el, '[data-policy-msg]');
    const current = () => qa(body, '[data-grant]').map((tr) => [
        q(tr, '[data-k="principal"]').value.trim(),
        q(tr, '[data-k="facet"]').value.trim(),
        q(tr, '[data-k="level"]').value,
    ]);
    const original = JSON.stringify(grants);
    const dirty = () => {
        const changed = JSON.stringify(current()) !== original;
        saveBtn.hidden = !changed;
        discardBtn.hidden = !changed;
        emptyNote.hidden = body.children.length > 0;
    };
    const wireRow = (tr) => {
        qa(tr, 'input, select').forEach((i) => i.addEventListener('input', () => { i.classList.remove('sp-input--error'); dirty(); }));
        q(tr, '[data-del-grant]').addEventListener('click', () => { tr.remove(); dirty(); });
    };
    qa(body, '[data-grant]').forEach(wireRow);
    q(el, '[data-add-grant]').addEventListener('click', () => {
        body.insertAdjacentHTML('beforeend', grantRow(['', '*', 'use']));
        const tr = body.lastElementChild;
        wireRow(tr);
        q(tr, 'input').focus();
        dirty();
    });
    discardBtn.addEventListener('click', () => void redraw());
    saveBtn.addEventListener('click', async () => {
        policyMsg.innerHTML = '';
        let bad = false;
        qa(body, '[data-grant]').forEach((tr) => {
            const p = q(tr, '[data-k="principal"]');
            const f = q(tr, '[data-k="facet"]');
            if (!PRINCIPAL.test(p.value.trim())) {
                p.classList.add('sp-input--error');
                bad = true;
            }
            if (!FACET_PATTERN.test(f.value.trim())) {
                f.classList.add('sp-input--error');
                bad = true;
            }
        });
        if (bad) {
            policyMsg.innerHTML = `<div class="sp-pad">${note('danger', 'Who is user:<id>, group:<name>, node:<id> or * for everyone. Facets is a facet name, a prefix like acme.* or * for all.')}</div>`;
            return;
        }
        saveBtn.disabled = true;
        try {
            await commitConfig(sess, snap, withGrants(snap.config, current()));
            await redraw();
        }
        catch (e) {
            policyMsg.innerHTML = `<div class="sp-pad">${problemsNote(e)}</div>`;
            saveBtn.disabled = false;
        }
    });
    // Secrets
    const secretMsg = q(el, '[data-secret-msg]');
    q(el, '[data-secret-form]').addEventListener('submit', async (ev) => {
        ev.preventDefault();
        const f = ev.currentTarget;
        const name = val(f, 'name');
        const value = f.elements.namedItem('value').value;
        try {
            await sess.call(ADMIN, 'setSecret', { name, value: new TextEncoder().encode(value) });
            await redraw();
        }
        catch (e) {
            const code = e.code;
            secretMsg.innerHTML = `<div class="sp-pad">${note('danger', code === 'already_exists' ? `A secret named ${name} is already stored. Stored values cannot be changed: store a new name and point the node at it.` : errText(e))}</div>`;
        }
    });
    qa(el, '[data-del]').forEach((btn) => btn.addEventListener('click', async () => {
        try {
            await sess.call(ADMIN, 'deleteSecret', btn.dataset.del);
            await redraw();
        }
        catch (e) {
            secretMsg.innerHTML = `<div class="sp-pad">${note('danger', errText(e))}</div>`;
        }
    }));
}
// -------------------------------------------------------------------------------------------------------------
// This app's settings
// -------------------------------------------------------------------------------------------------------------
/** Settings of this app (sign-in, publisher keys, saved hubs). Needs ctx.connections.updateSettings. */
export async function renderAppSettings(el, ctx) {
    if (!el.closest('.sp-ui'))
        el.classList.add('sp-ui');
    const conn = ctx.connections;
    // A hub that shows this app's settings in its own settings view says so first.
    const elsewhere = ctx.appSettingsView
        ? `<div class="sp-note">${icon('info')}<div class="sp-note__body" style="flex:1">These settings are also in ${esc(ctx.hub?.name ?? 'the hub')}'s Settings, under This app, next to the hub's own.</div>
        <button type="button" class="sp-btn sp-btn--sm" data-elsewhere>Open there</button></div>`
        : '';
    const bindElsewhere = () => q(el, '[data-elsewhere]')?.addEventListener('click', () => ctx.appSettingsView?.());
    // Display preferences are this window's, kept in localStorage and applied at once, apart from the save bar.
    const display = section('Display', null, '', `<div class="sp-pad sp-form">
      <div class="sp-field sp-field--inline">
        <div class="sp-field__control"><label class="sp-check"><input type="checkbox" role="switch" id="sp-perf-toggle" data-perf-toggle ${perfOn() ? 'checked' : ''} /><span>On</span></label></div>
        <div class="sp-field__text"><label class="sp-field__label" for="sp-perf-toggle">Show performance</label>
          <div class="sp-field__help">Frames per second, the longest frame, the round trip to the hub and the transport, under the Sparrow title.</div></div>
      </div>
    </div>`);
    const bindDisplay = () => {
        q(el, '[data-perf-toggle]')?.addEventListener('change', (ev) => setPerfOn(ev.currentTarget.checked));
    };
    if (!conn?.updateSettings) {
        el.innerHTML = `<div class="sp-view-stack">${elsewhere}${display}</div>`;
        bindDisplay();
        bindElsewhere();
        return;
    }
    const keys = [...(conn.rootKeys ?? [])];
    const profiles = conn.profiles ?? [];
    const browser = conn.oidcBrowser ?? 'system';
    const port = conn.oidcCallbackPort ?? 0;
    const keyRow = (k) => `<div class="sp-list__row" data-key-row>
      <input class="sp-input sp-mono" data-key value="${esc(k)}" placeholder="64 hex characters" spellcheck="false" autocomplete="off" />
      <button type="button" class="sp-icon-btn" data-del-key aria-label="Remove key" title="Remove">${icon('trash', 'sp-icon--sm')}</button>
    </div>`;
    el.innerHTML = `<div class="sp-view-stack">
    ${elsewhere}
    ${display}
    ${section('Sign-in', null, '', `<form class="sp-pad sp-form" data-signin>
      <div class="sp-field"><span class="sp-field__label">Open sign-in pages</span>
        <div class="sp-seg" role="tablist" data-browser>
          <button type="button" class="sp-seg__item" role="tab" data-v="system" aria-selected="${browser === 'system'}">In my browser</button>
          <button type="button" class="sp-seg__item" role="tab" data-v="local" aria-selected="${browser === 'local'}">In this window</button>
        </div>
        <span class="sp-field__help">Your browser may already be signed in. In this window, press Ctrl+Alt+Shift+R to give up on a sign-in.</span>
      </div>
      ${field('Callback port', `<input class="sp-input sp-mono sp-input--short" name="port" inputmode="numeric" value="${port || ''}" placeholder="any" />`, 'Where the identity provider sends you back to. Leave empty to use any free port; set one only if the provider needs a fixed address.')}
    </form>`)}
    ${section('Trusted publishers', keys.length, `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-add-key>${icon('plus', 'sp-icon--sm')}Add key</button>`, `
      <div class="sp-list" data-keys>${keys.map(keyRow).join('')}</div>
      <div class="sp-pad sp-muted sp-small" data-keys-empty ${keys.length ? 'hidden' : ''}>No keys: no hub can replace this view with its own app.</div>`, '<span class="sp-muted">web modules signed by these keys may run here; changes apply after a restart</span>')}
    <div class="sp-savebar" data-savebar hidden>
      <span class="sp-muted">Unsaved changes</span><div data-app-msg></div>
      <button type="button" class="sp-btn sp-btn--sm" data-discard>Discard</button>
      <button type="button" class="sp-btn sp-btn--primary sp-btn--sm" data-save>Save</button>
    </div>
    ${section('Saved hubs', profiles.length, '', profiles.length
        ? `<table class="sp-table"><thead><tr><th>Name</th><th>Address</th><th>Route</th><th></th></tr></thead><tbody>${profiles.map((p) => `<tr>
          <td>${esc(p.name)}</td>
          <td class="sp-mono sp-muted">${esc(p.baseUrl ?? p.peer?.url ?? '')}</td>
          <td><span class="sp-badge">${esc(kindLabel(p.kind))}</span>${p.signedIn === false ? ' <span class="sp-badge">signed out</span>' : ''}</td>
          <td class="sp-actions">
            ${conn.renameProfile ? `<button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" data-rename="${esc(p.id)}">Rename</button>` : ''}
            <button type="button" class="sp-icon-btn" data-forget="${esc(p.id)}" aria-label="Forget ${esc(p.name)}" title="Forget">${icon('trash', 'sp-icon--sm')}</button>
          </td>
        </tr>`).join('')}</tbody></table>`
        : empty('No saved hubs', 'Hubs you sign in to are kept here.'))}
    ${conn.configPath ? `<p class="sp-muted sp-small">Settings file: <span class="sp-mono">${esc(conn.configPath)}</span></p>` : ''}
  </div>`;
    bindDisplay();
    bindElsewhere();
    // Sign-in and publisher keys are saved together from the save bar.
    let mode = browser;
    const bar = q(el, '[data-savebar]');
    const appMsg = q(el, '[data-app-msg]');
    const keysBox = q(el, '[data-keys]');
    const keysEmpty = q(el, '[data-keys-empty]');
    const portIn = q(el, '[name="port"]');
    const state = () => JSON.stringify([mode, portIn.value.trim(), qa(keysBox, '[data-key]').map((i) => i.value.trim().toLowerCase())]);
    const original = state();
    const dirty = () => {
        bar.hidden = state() === original;
        keysEmpty.hidden = keysBox.children.length > 0;
    };
    qa(el, '[data-browser] [data-v]').forEach((b) => b.addEventListener('click', () => {
        mode = b.dataset.v;
        qa(el, '[data-browser] [data-v]').forEach((x) => x.setAttribute('aria-selected', String(x === b)));
        dirty();
    }));
    portIn.addEventListener('input', () => { portIn.classList.remove('sp-input--error'); dirty(); });
    const wireKey = (row) => {
        q(row, '[data-key]').addEventListener('input', (ev) => { ev.target.classList.remove('sp-input--error'); dirty(); });
        q(row, '[data-del-key]').addEventListener('click', () => { row.remove(); dirty(); });
    };
    qa(keysBox, '[data-key-row]').forEach(wireKey);
    q(el, '[data-add-key]').addEventListener('click', () => {
        keysBox.insertAdjacentHTML('beforeend', keyRow(''));
        wireKey(keysBox.lastElementChild);
        q(keysBox.lastElementChild, 'input').focus();
        dirty();
    });
    q(el, '[data-signin]').addEventListener('submit', (ev) => ev.preventDefault());
    q(bar, '[data-discard]').addEventListener('click', () => void renderAppSettings(el, ctx));
    q(bar, '[data-save]').addEventListener('click', async () => {
        appMsg.innerHTML = '';
        const portText = portIn.value.trim();
        const portNum = portText ? Number(portText) : 0;
        let bad = '';
        if (!Number.isInteger(portNum) || portNum < 0 || portNum > 65535 || (portNum > 0 && portNum < 1024)) {
            portIn.classList.add('sp-input--error');
            bad = 'The callback port must be empty or between 1024 and 65535.';
        }
        const keyIns = qa(keysBox, '[data-key]');
        for (const i of keyIns) {
            if (i.value.trim() && !/^[0-9a-fA-F]{64}$/.test(i.value.trim())) {
                i.classList.add('sp-input--error');
                bad ||= 'A publisher key is 64 hex characters.';
            }
        }
        if (bad) {
            appMsg.innerHTML = note('danger', bad);
            return;
        }
        try {
            await conn.updateSettings({ oidcBrowser: mode, oidcCallbackPort: portNum, rootKeys: keyIns.map((i) => i.value.trim().toLowerCase()).filter(Boolean) });
            await renderAppSettings(el, ctx);
        }
        catch (e) {
            appMsg.innerHTML = note('danger', errText(e));
        }
    });
    // Saved hubs
    qa(el, '[data-rename]').forEach((b) => b.addEventListener('click', async () => {
        const p = profiles.find((x) => x.id === b.dataset.rename);
        const ok = await formDialog({
            title: 'Rename hub',
            body: field('Name', `<input class="sp-input" name="name" value="${esc(p.name)}" autocomplete="off" />`, 'Only you see this name.'),
            submit: 'Rename',
            async save(f) {
                const name = val(f, 'name');
                if (!name)
                    throw new Error('Give the hub a name.');
                await conn.renameProfile(p.id, name);
            },
        });
        if (ok)
            await renderAppSettings(el, ctx);
    }));
    qa(el, '[data-forget]').forEach((b) => b.addEventListener('click', async () => {
        const p = profiles.find((x) => x.id === b.dataset.forget);
        if (await forgetHub(ctx, p))
            await renderAppSettings(el, ctx);
    }));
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