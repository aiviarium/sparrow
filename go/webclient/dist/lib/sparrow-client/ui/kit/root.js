// The page's one UI root, and the handles modules and the shell use it through (spec/ui.md sections 2.3 and 6).
import { createComponent } from 'solid-js';
import { cell, once } from './cell.js';
import { Contributions, Nav } from './nav.js';
import { PartRegistry } from './parts.js';
/** Queued toasts and the confirm and prompt dialogs waiting to be answered. The outlet draws them. */
export class Overlays {
    toasts = cell([]);
    modals = cell([]);
    next = 1;
    toast(opts) {
        const id = this.next++;
        // The toasts part times it, and dismisses it here when it goes.
        this.toasts.set([...this.toasts.peek(), { ...opts, id }]);
        return id;
    }
    dismiss(id) {
        this.toasts.set(this.toasts.peek().filter((t) => t.id !== id));
    }
    ask(kind, options) {
        return new Promise((resolve) => {
            const id = this.next++;
            const done = (v) => {
                this.modals.set(this.modals.peek().filter((m) => m.id !== id));
                resolve(v);
            };
            this.modals.set([...this.modals.peek(), { id, kind, options, resolve: done }]);
        });
    }
}
/** localStorage, when the page may use it. */
function localStore() {
    try {
        const ls = typeof localStorage === 'undefined' ? undefined : localStorage;
        // A runtime may name a storage it does not provide (Node without a storage file).
        if (!ls || typeof ls.getItem !== 'function')
            return undefined;
        return { get: (k) => ls.getItem(k), set: (k, v) => ls.setItem(k, v) };
    }
    catch {
        return undefined;
    }
}
export class UiRoot {
    parts = new PartRegistry();
    contributions = new Contributions();
    nav = new Nav(this.contributions, localStore());
    overlays = new Overlays();
    /** Extra namespaces by module id, granted by the shell. */
    grants = new Map();
    /** Which renderer draws the places now: views may lay themselves out for it (spec/ui.md section 5). */
    renderer = cell('console');
    /** Where a view's own rail buttons go (ViewRail), while the immersive renderer shows a thing. */
    railEnd = cell(undefined);
}
/** The page's root. The client package is loaded once per page (through the import map), so this is shared. */
export const root = new UiRoot();
/** What a module or the shell draws and registers through (spec/ui.md). Created by uiFor() or shellUi(). */
export class UiHandle {
    r;
    owner;
    rank;
    nav;
    namespace;
    disposers = new Set();
    disposed = false;
    constructor(r, opts) {
        this.r = r;
        this.owner = opts.owner;
        this.rank = opts.shell ? 'shell' : 'module';
        this.namespace = opts.namespace ?? '';
        this.nav = r.nav;
    }
    /** Whether this handle may define or override a name or id. */
    owns(name) {
        if (this.rank === 'shell')
            return true;
        if (this.namespace && (name === this.namespace || name.startsWith(`${this.namespace}.`)))
            return true;
        for (const p of this.r.grants.get(this.owner) ?? [])
            if (p === '*' || name.startsWith(p))
                return true;
        return false;
    }
    part(name, Default) {
        if (Default) {
            if (name.startsWith('sparrow.'))
                throw new Error(`${this.owner}: sparrow.* parts are the kit's; override them instead`);
            this.check(name, 'define');
            this.keep(this.r.parts.add(name, 'default', this.owner, (props) => createComponent(Default, props)));
        }
        return this.r.parts.component(name);
    }
    override(name, impl) {
        this.check(name, 'override');
        return this.keep(this.r.parts.add(name, this.rank, this.owner, impl));
    }
    has(name) {
        return this.r.parts.has(name);
    }
    overrides() {
        return this.r.parts.list();
    }
    /** Shell only: lets a module define and override names under more prefixes, or "*" for every name. */
    grant(moduleId, prefixes) {
        if (this.rank !== 'shell')
            throw new Error(`${this.owner}: only the shell grants namespaces`);
        let set = this.r.grants.get(moduleId);
        if (!set)
            this.r.grants.set(moduleId, (set = new Set()));
        const added = prefixes.filter((p) => !set.has(p));
        for (const p of added)
            set.add(p);
        return this.keep(() => {
            for (const p of added)
                set.delete(p);
        });
    }
    place(p) {
        this.check(p.id, 'register a place as');
        if (!p.view && !p.views?.length)
            throw new Error(`${this.owner}: place "${p.id}" needs a view or views`);
        for (const v of p.views ?? [])
            this.check(v.id, 'register a place view as');
        return this.keep(this.r.contributions.places.add(p));
    }
    view(v) {
        this.check(v.id, 'register a view as');
        return this.keep(this.r.contributions.views.add(v));
    }
    /** A lens over a kind's views (spec/ui.md 5.9). The kind may be another module's. */
    lens(l) {
        this.check(l.id, 'register a lens as');
        return this.keep(this.r.contributions.lenses.add(l));
    }
    panel(p) {
        this.check(p.id, 'register a panel as');
        return this.keep(this.r.contributions.panels.add(p));
    }
    command(c) {
        this.check(c.id, 'register a command as');
        return this.keep(this.r.contributions.commands.add(c));
    }
    status(s) {
        this.check(s.id, 'register a status item as');
        return this.keep(this.r.contributions.status.add(s));
    }
    widget(w) {
        this.check(w.id, 'register a widget as');
        return this.keep(this.r.contributions.widgets.add(w));
    }
    /** What every module registered, for a shell to draw. */
    get registry() {
        return this.r.contributions;
    }
    toast(opts) {
        return this.r.overlays.toast(opts);
    }
    dismiss(id) {
        this.r.overlays.dismiss(id);
    }
    /** The renderer drawing the places now, tracked: a view shows the immersive one less chrome and less detail. */
    renderer() {
        return this.r.renderer.get();
    }
    confirm(opts) {
        return this.r.overlays.ask('confirm', opts);
    }
    prompt(opts) {
        return this.r.overlays.ask('prompt', opts);
    }
    /** Removes everything this handle added. Runs on its module's disposal. */
    dispose() {
        if (this.disposed)
            return;
        this.disposed = true;
        for (const d of [...this.disposers].reverse())
            d();
        this.disposers.clear();
    }
    check(name, what) {
        if (this.disposed)
            throw new Error(`${this.owner}: this UI handle is disposed`);
        if (!this.owns(name)) {
            throw new Error(`${this.owner} may not ${what} "${name}": outside its namespace "${this.namespace}"`);
        }
    }
    keep(undo) {
        const d = once(() => {
            this.disposers.delete(d);
            undo();
        });
        this.disposers.add(d);
        return d;
    }
}
//# sourceMappingURL=root.js.map