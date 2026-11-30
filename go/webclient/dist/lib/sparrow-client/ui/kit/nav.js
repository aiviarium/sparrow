// Places, views, panels, commands, status items, widgets and navigation (spec/ui.md section 5).
import { cell, once } from './cell.js';
/** A reactive set of contributions with unique ids, listed by order and then label. */
export class Collection {
    what;
    items = cell([]);
    constructor(what) {
        this.what = what;
    }
    add(item) {
        if (this.items.peek().some((x) => x.id === item.id))
            throw new Error(`${this.what} "${item.id}" is already registered`);
        const sorted = [...this.items.peek(), item].sort((a, b) => (a.order ?? 0) - (b.order ?? 0) || (a.label ?? a.id).localeCompare(b.label ?? b.id));
        this.items.set(sorted);
        return once(() => this.items.set(this.items.peek().filter((x) => x !== item)));
    }
    list() {
        return this.items.get();
    }
    get(id) {
        return this.items.get().find((x) => x.id === id);
    }
}
export class Contributions {
    places = new Collection('place');
    views = new Collection('view');
    panels = new Collection('panel');
    commands = new Collection('command');
    status = new Collection('status item');
    widgets = new Collection('widget');
}
const sameRef = (a, b) => a === b ||
    (!!a && !!b && a.kind === b.kind && a.id === b.id && JSON.stringify(a.params ?? {}) === JSON.stringify(b.params ?? {}));
const sameSeg = (a, b) => a.place === b.place && sameRef(a.ref, b.ref);
/** How many leading segments two stacks share, by place and ref (not view). */
function commonPrefix(a, b) {
    let n = 0;
    while (n < a.length && n < b.length && sameSeg(a[n], b[n]))
        n++;
    return n;
}
const samePath = (a, b) => a.length === b.length && commonPrefix(a, b) === a.length;
/** Navigation state, shared by every module and the shell (spec/ui.md 5.3). */
export class Nav {
    c;
    history = cell({ entries: [], index: -1 });
    sideSeg = cell(undefined);
    panelId = cell(undefined);
    constructor(c) {
        this.c = c;
    }
    location() {
        const h = this.history.get();
        return h.entries[h.index] ?? { stack: [] };
    }
    current() {
        const s = this.location().stack;
        return s[s.length - 1];
    }
    /** The segments before the current one. */
    scope() {
        return this.location().stack.slice(0, -1);
    }
    side() {
        return this.sideSeg.get();
    }
    panel() {
        return this.panelId.get();
    }
    canBack() {
        return this.history.get().index > 0;
    }
    canForward() {
        const h = this.history.get();
        return h.index < h.entries.length - 1;
    }
    go(place) {
        this.move({ stack: [{ place }] });
    }
    /**
     * Opens a ref in a place. By default it goes under the current segment, except that a ref of a kind already on
     * the stack takes that segment's spot (a sibling: another host from a host, or from one of its jobs). `replace`
     * swaps the current segment, `push` always goes under it.
     */
    open(ref, opts = {}) {
        const place = opts.place ?? this.peekCurrent()?.place;
        if (!place)
            throw new Error('nav.open: no current place; pass opts.place');
        const seg = { place, ref, ...(opts.view ? { view: opts.view } : {}) };
        if (opts.as === 'side') {
            this.sideSeg.set(seg);
            return;
        }
        const stack = this.peekLocation().stack;
        const samePlace = stack.length > 0 && stack[0].place === place;
        const base = samePlace ? stack : [{ place }];
        const top = base[base.length - 1];
        if (sameRef(top.ref, ref)) {
            this.move({ stack: [...base.slice(0, -1), opts.view ? seg : { ...seg, ...(top.view ? { view: top.view } : {}) }] });
            return;
        }
        if (opts.as === 'replace' && base.length > 1) {
            this.move({ stack: [...base.slice(0, -1), seg] });
            return;
        }
        if (opts.as !== 'push') {
            for (let i = base.length - 1; i > 0; i--) {
                if (base[i].ref?.kind === ref.kind) {
                    this.move({ stack: [...base.slice(0, i), seg] });
                    return;
                }
            }
        }
        this.move({ stack: [...base, seg] });
    }
    /** Shows another view of the current segment. */
    setView(view) {
        const stack = this.peekLocation().stack;
        const top = stack[stack.length - 1];
        if (!top || top.view === view)
            return;
        this.replaceTop({ stack: [...stack.slice(0, -1), { ...top, view }] });
    }
    up() {
        const stack = this.peekLocation().stack;
        if (stack.length > 1)
            this.move({ stack: stack.slice(0, -1) });
    }
    /** Goes to a segment of the current stack, dropping the ones after it. */
    upTo(depth) {
        const stack = this.peekLocation().stack;
        if (depth >= 0 && depth < stack.length - 1)
            this.move({ stack: stack.slice(0, depth + 1) });
    }
    back() {
        const h = this.history.peek();
        if (h.index > 0)
            this.history.set({ ...h, index: h.index - 1 });
    }
    forward() {
        const h = this.history.peek();
        if (h.index < h.entries.length - 1)
            this.history.set({ ...h, index: h.index + 1 });
    }
    closeSide() {
        this.sideSeg.set(undefined);
    }
    openPanel(id) {
        this.panelId.set(id);
    }
    closePanel() {
        this.panelId.set(undefined);
    }
    /** Restores a location, as from a URL, by the same rule as any other move. */
    restore(loc) {
        if (loc.stack.length > 0)
            this.move(loc);
    }
    /** The views that can draw a segment, in order: the place's root, or the views for the ref's kind. */
    viewsFor(seg) {
        if (!seg)
            return [];
        if (!seg.ref) {
            const p = this.c.places.get(seg.place);
            if (!p)
                return [];
            return [{ id: p.id, label: p.label, icon: p.icon, render: p.view }];
        }
        return this.c.views
            .list()
            .filter((v) => v.for === seg.ref.kind)
            .map((v) => ({ id: v.id, label: v.label, icon: v.icon, fill: v.fill, render: v.render }));
    }
    /** The view a segment shows: the one it names, else the first. */
    viewFor(seg) {
        const all = this.viewsFor(seg);
        return all.find((v) => v.id === seg?.view) ?? all[0];
    }
    peekLocation() {
        const h = this.history.peek();
        return h.entries[h.index] ?? { stack: [] };
    }
    peekCurrent() {
        const s = this.peekLocation().stack;
        return s[s.length - 1];
    }
    /**
     * The history rule. The same path adds nothing (another view of it replaces the entry). A path under the current
     * one, or in another place, is a new entry. A sibling, a parent or any other path in the same place replaces the
     * current entry, after first dropping the entries before it that are not on the new path's own trail, so back
     * leads to where the new path sits in the hierarchy rather than to every sibling seen on the way.
     */
    move(loc) {
        const h = this.history.peek();
        const cur = h.entries[h.index]?.stack;
        const next = loc.stack;
        if (!cur || cur.length === 0 || next.length === 0)
            return this.push(loc);
        const common = commonPrefix(cur, next);
        if (common === cur.length && common === next.length) {
            if (cur[cur.length - 1].view !== next[next.length - 1].view)
                this.replaceTop(loc);
            return;
        }
        if (common === 0 || common === cur.length)
            return this.push(loc);
        let i = h.index;
        while (i > 0) {
            const prev = h.entries[i - 1].stack;
            if (prev.length === 0 || prev[0].place !== next[0].place)
                break;
            if (commonPrefix(prev, next) === prev.length)
                break;
            i--;
        }
        const before = h.entries.slice(0, i);
        const last = before[before.length - 1];
        if (last && samePath(last.stack, next)) {
            before[before.length - 1] = loc;
            this.history.set({ entries: before, index: before.length - 1 });
            return;
        }
        const entries = [...before, loc];
        this.history.set({ entries, index: entries.length - 1 });
    }
    push(loc) {
        const h = this.history.peek();
        // Bounded, so a long session does not keep every location it passed through.
        const entries = [...h.entries.slice(0, h.index + 1), loc].slice(-100);
        this.history.set({ entries, index: entries.length - 1 });
    }
    replaceTop(loc) {
        const h = this.history.peek();
        if (h.index < 0)
            return this.push(loc);
        const entries = [...h.entries];
        entries[h.index] = loc;
        this.history.set({ entries, index: h.index });
    }
}
/** A location as a URL-safe string. */
export function encodeLocation(loc) {
    return encodeURIComponent(JSON.stringify(loc.stack));
}
/** The inverse of encodeLocation; undefined for anything that is not one. */
export function decodeLocation(s) {
    try {
        const v = JSON.parse(decodeURIComponent(s));
        if (!Array.isArray(v))
            return undefined;
        const str = (x) => typeof x === 'string';
        const stack = [];
        for (const seg of v) {
            if (!seg || typeof seg !== 'object' || !str(seg.place))
                return undefined;
            const out = { place: seg.place };
            if (seg.view !== undefined) {
                if (!str(seg.view))
                    return undefined;
                out.view = seg.view;
            }
            if (seg.ref !== undefined) {
                const r = seg.ref;
                if (!r || !str(r.kind) || !str(r.id))
                    return undefined;
                out.ref = { kind: r.kind, id: r.id };
                if (str(r.label))
                    out.ref.label = r.label;
                if (r.params && typeof r.params === 'object') {
                    const params = {};
                    for (const [k, x] of Object.entries(r.params))
                        if (str(x))
                            params[k] = x;
                    out.ref.params = params;
                }
            }
            stack.push(out);
        }
        return { stack };
    }
    catch {
        return undefined;
    }
}
//# sourceMappingURL=nav.js.map