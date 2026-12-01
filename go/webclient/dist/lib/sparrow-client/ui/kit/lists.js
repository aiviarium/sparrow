/// <reference lib="dom" />
// Lists and tables as one system (spec/ui.md 3.5): sorting, selection, keyboard movement and column widths as pure
// functions, and `rowKeys`, the controller every list layout and table shares, so they move, select and open alike.
import { createMemo, flush } from 'solid-js';
import { cell } from './cell.js';
// ---------- sorting ----------
/**
 * Two cell values in order: numbers and dates by value, booleans false first, text by locale with numbers in it read
 * as numbers ("web-9" before "web-10"). Empty values (undefined, null, "") go after the rest.
 */
export function compareValues(a, b) {
    const empty = (v) => v === undefined || v === null || v === '';
    if (a === b)
        return 0;
    if (empty(a))
        return empty(b) ? 0 : 1;
    if (empty(b))
        return -1;
    if (a instanceof Date && b instanceof Date)
        return a.getTime() - b.getTime();
    if (typeof a === 'number' && typeof b === 'number')
        return a - b;
    if (typeof a === 'bigint' && typeof b === 'bigint')
        return a < b ? -1 : a > b ? 1 : 0;
    if (typeof a === 'boolean' && typeof b === 'boolean')
        return Number(a) - Number(b);
    return String(a).localeCompare(String(b), undefined, { numeric: true, sensitivity: 'base' });
}
/** A column's value in a row: `value(row)`, else `row[key]`. */
export const cellValue = (col, row) => (col.value ? col.value(row) : row?.[col.key]);
/** What a column sorts by: its `sortValue`, else its value. */
export const sortValueOf = (col, row) => (col.sortValue ? col.sortValue(row) : cellValue(col, row));
/**
 * Whether a column can be sorted. `sortable` decides when it is set; otherwise a column sorts when it says what by
 * (`compare`, `sortValue`, `value` or `spec`) or draws its plain value (no `render`).
 */
export const canSort = (col) => col.sortable ?? !!(col.compare || col.sortValue || col.value || col.spec || !col.render);
/**
 * The rows sorted by a column, stably (rows that compare equal keep their order). The column's `compare` decides when
 * it has one; otherwise `compareValues` on its sort value, with empty values last in both directions. A sort on an
 * unknown column returns the rows as they are.
 */
export function sortRows(rows, columns, sort) {
    if (!sort)
        return rows;
    const col = columns.find((c) => c.key === sort.key);
    if (!col)
        return rows;
    const sign = sort.dir === 'desc' ? -1 : 1;
    const keyed = rows.map((row, i) => ({ row, i, v: col.compare ? undefined : sortValueOf(col, row) }));
    const isEmpty = (v) => v === undefined || v === null || v === '';
    keyed.sort((x, y) => {
        if (col.compare)
            return col.compare(x.row, y.row) * sign || x.i - y.i;
        if (isEmpty(x.v) || isEmpty(y.v))
            return compareValues(x.v, y.v) || x.i - y.i;
        return compareValues(x.v, y.v) * sign || x.i - y.i;
    });
    return keyed.map((k) => k.row);
}
/** The sort after a press on column `key`: ascending, then descending, then none (the rows' own order). */
export function nextSort(cur, key) {
    if (cur?.key !== key)
        return { key, dir: 'asc' };
    return cur.dir === 'asc' ? { key, dir: 'desc' } : undefined;
}
/** The gesture a click with these keys held makes: Shift a range, Cmd or Ctrl a toggle, none the row alone. */
export function gestureOf(e) {
    if (e.shiftKey)
        return 'range';
    if (e.metaKey || e.ctrlKey)
        return 'toggle';
    return 'only';
}
/**
 * The selection after `gesture` at row `at`. `keys` are every row's key in the list's order; keys no longer in it
 * drop out. A range takes the rows from the anchor to `at` (from `at` alone when there is no anchor). The result
 * is in the list's order.
 */
export function selectRows(keys, state, gesture, at) {
    const present = new Set(keys);
    const kept = state.selected.filter((k) => present.has(k));
    switch (gesture) {
        case 'none':
            return { selected: [], anchor: null };
        case 'all':
            return { selected: [...keys], anchor: state.anchor };
        case 'only':
            return at === undefined || !present.has(at) ? { selected: kept, anchor: state.anchor } : { selected: [at], anchor: at };
        case 'toggle': {
            if (at === undefined || !present.has(at))
                return { selected: kept, anchor: state.anchor };
            const on = new Set(kept);
            if (on.has(at))
                on.delete(at);
            else
                on.add(at);
            return { selected: keys.filter((k) => on.has(k)), anchor: at };
        }
        case 'range': {
            if (at === undefined || !present.has(at))
                return { selected: kept, anchor: state.anchor };
            const anchor = state.anchor !== null && present.has(state.anchor) ? state.anchor : at;
            const a = keys.indexOf(anchor);
            const b = keys.indexOf(at);
            return { selected: keys.slice(Math.min(a, b), Math.max(a, b) + 1), anchor };
        }
    }
}
/** The header checkbox's state: all, some ("mixed") or none of the rows selected. */
export function allState(keys, selected) {
    if (!keys.length || !selected.length)
        return false;
    const on = new Set(selected);
    const n = keys.reduce((c, k) => c + (on.has(k) ? 1 : 0), 0);
    return n === 0 ? false : n === keys.length ? true : 'mixed';
}
// ---------- keys ----------
/**
 * Where focus goes from row `at` of `count` on a key: the arrows one row, Page Up and Down `page` rows, Home and End
 * the ends. Undefined for any other key, and for an arrow at the end it points past (the key is left to the page,
 * which may move out of the list).
 */
export function moveIndex(key, at, count, page) {
    if (count <= 0)
        return undefined;
    switch (key) {
        case 'ArrowDown':
            return at + 1 < count ? at + 1 : undefined;
        case 'ArrowUp':
            return at > 0 ? at - 1 : undefined;
        case 'Home':
            return 0;
        case 'End':
            return count - 1;
        case 'PageDown':
            return Math.min(count - 1, at + Math.max(1, page));
        case 'PageUp':
            return Math.max(0, at - Math.max(1, page));
        default:
            return undefined;
    }
}
/**
 * Typeahead: the first row after `from` (wrapping round) whose text starts with `query`, ignoring case. When the
 * query is one letter typed again ("aaa"), it steps through the rows starting with it. -1 when none does.
 */
export function typeahead(count, textOf, from, query) {
    const q = query.toLocaleLowerCase();
    if (!q || count <= 0)
        return -1;
    const same = q.length > 1 && [...q].every((c) => c === q[0]);
    const needle = same ? q[0] : q;
    // A longer query keeps to the current row while it still matches; a new letter moves on.
    const base = from < 0 ? 0 : from + (needle.length > 1 ? 0 : 1);
    for (let k = 0; k < count; k++) {
        const i = (base + k) % count;
        if (textOf(i).toLocaleLowerCase().startsWith(needle))
            return i;
    }
    return -1;
}
// ---------- column widths ----------
/** The narrowest a column can be dragged to, in pixels. */
export const MIN_COLUMN = 48;
/** A column's width after dragging its edge by `dx` from `start` (right to left the edge moves the other way). */
export function resizeWidth(start, dx, opts = {}) {
    const w = Math.round(start + (opts.rtl ? -dx : dx));
    return Math.max(opts.min ?? MIN_COLUMN, Math.min(opts.max ?? 2000, w));
}
/**
 * The slot of each column in the list layout. A column's `list` decides; otherwise the first column is the title,
 * an end-aligned last column sits at the end, and the rest are meta.
 */
export function listSlots(columns) {
    const n = columns.length;
    const out = columns.map((c, i) => c.list ?? (i === 0 ? 'title' : i === n - 1 && n > 1 && c.align === 'end' ? 'end' : 'meta'));
    if (!out.includes('title')) {
        const i = out.findIndex((s) => s === 'meta');
        if (i >= 0)
            out[i] = 'title';
    }
    return out;
}
const rowOf = (t) => (t instanceof Element ? t.closest('[data-row-key]') : null);
/**
 * Focus, keys and selection of a list or table (spec/ui.md 3.5). Rows are one tab stop; the arrows, Home, End, Page
 * Up and Down move; typing jumps to a row by its text; Enter opens. With selection: Space toggles, Shift and an arrow
 * extends, Cmd or Ctrl+A takes all, Escape clears; Cmd or Ctrl and a click toggles, Shift and a click selects the
 * range. Rows carry `data-row-key`.
 */
export function rowKeys(o) {
    const focused = cell(undefined);
    const anchor = cell(null);
    let had = false;
    let buffer = '';
    let bufferAt = 0;
    const selectedList = () => o.selected?.() ?? [];
    const selectedSet = createMemo(() => new Set(selectedList()));
    const selecting = () => (o.selectable ? o.selectable() : !!o.onSelect);
    const keyIndex = createMemo(() => {
        const m = new Map();
        o.keys().forEach((k, i) => m.set(k, i));
        return m;
    });
    const stop = () => {
        const f = focused.get();
        if (f !== undefined && keyIndex().has(f))
            return f;
        const sel = selectedList().find((k) => keyIndex().has(k));
        return sel ?? o.keys()[0];
    };
    const apply = (gesture, at, from) => {
        if (!o.onSelect || !selecting())
            return;
        const next = selectRows(o.keys(), { selected: [...selectedList()], anchor: from === undefined ? anchor.peek() : from }, gesture, at);
        anchor.set(next.anchor);
        const before = selectedList();
        if (next.selected.length === before.length && next.selected.every((k, i) => k === before[i]))
            return;
        o.onSelect(next.selected);
    };
    const focus = (key) => {
        focused.set(key);
        o.reveal?.(key);
        flush();
        const el = o.rowEl(key);
        if (!el)
            return;
        el.focus({ preventScroll: true });
        el.scrollIntoView?.({ block: 'nearest' });
    };
    const at = () => {
        const k = focused.peek() ?? stop();
        return k === undefined ? -1 : (keyIndex().get(k) ?? -1);
    };
    return {
        stop,
        tabIndex: (key) => (stop() === key ? 0 : -1),
        isSelected: (key) => selectedSet().has(key),
        selected: selectedList,
        all: () => allState(o.keys(), selectedList()),
        toggleAll: () => apply(allState(o.keys(), selectedList()) === true ? 'none' : 'all'),
        toggle: (key) => apply('toggle', key),
        press(key, e) {
            focused.set(key);
            if (!selecting())
                return false;
            const g = gestureOf(e);
            if (g === 'only' && o.opens?.(key)) {
                anchor.set(key);
                return false;
            }
            apply(g, key);
            return true;
        },
        focus,
        onFocusIn(e) {
            had = true;
            const row = rowOf(e.target);
            const key = row?.dataset.rowKey;
            if (key !== undefined && row === e.target)
                focused.set(key);
        },
        keepFocus() {
            const box = o.container();
            if (!had || !box)
                return;
            const active = document.activeElement;
            if (active && active !== document.body && box.contains(active))
                return;
            if (active && active !== document.body) {
                had = false;
                return;
            }
            box.focus({ preventScroll: true });
        },
        onKeyDown(e) {
            if (e.defaultPrevented || e.isComposing || e.altKey)
                return;
            const box = o.container();
            // Keys on a row or on the list itself; a control inside a row (a checkbox, the menu button) keeps its own.
            const row = rowOf(e.target);
            if (!(row === e.target || e.target === box))
                return;
            const keys = o.keys();
            if (!keys.length)
                return;
            const mod = e.metaKey || e.ctrlKey;
            const i = at();
            const cur = i >= 0 ? keys[i] : undefined;
            const page = o.page?.() ?? 10;
            const to = mod ? undefined : moveIndex(e.key, Math.max(0, i), keys.length, page);
            if (to !== undefined) {
                e.preventDefault();
                // From the list itself (the focused row scrolled away), an arrow first brings that row back.
                const target = e.target === box && cur !== undefined && (e.key === 'ArrowDown' || e.key === 'ArrowUp') ? i : to;
                const key = keys[target];
                if (e.shiftKey && selecting() && cur !== undefined) {
                    const from = anchor.peek() !== null && keyIndex().has(anchor.peek()) ? anchor.peek() : cur;
                    apply('range', key, from);
                }
                focus(key);
                return;
            }
            if (e.key === 'Enter' && !mod && !e.shiftKey && cur !== undefined) {
                if (o.open?.(cur))
                    e.preventDefault();
                return;
            }
            if (selecting() && e.key === ' ' && !mod && cur !== undefined && !buffer) {
                e.preventDefault();
                apply(e.shiftKey ? 'range' : 'toggle', cur);
                return;
            }
            if (selecting() && mod && !e.shiftKey && (e.key === 'a' || e.key === 'A')) {
                e.preventDefault();
                apply('all');
                return;
            }
            if (selecting() && e.key === 'Escape' && selectedList().length) {
                e.preventDefault();
                apply('none');
                return;
            }
            if (o.text && !mod && e.key.length === 1 && (e.key !== ' ' || buffer)) {
                const now = Date.now();
                buffer = now - bufferAt > 700 ? e.key : buffer + e.key;
                bufferAt = now;
                const found = typeahead(keys.length, (j) => o.text(keys[j]), i, buffer);
                if (found >= 0) {
                    e.preventDefault();
                    focus(keys[found]);
                }
                setTimeout(() => {
                    if (Date.now() - bufferAt >= 700)
                        buffer = '';
                }, 750);
            }
        },
    };
}
//# sourceMappingURL=lists.js.map