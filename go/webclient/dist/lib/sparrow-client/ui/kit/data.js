import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { spread as _$spread } from "@solidjs/web";
import { mergeProps as _$mergeProps } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { style as _$style } from "@solidjs/web";
import { setStyleProperty as _$setStyleProperty } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=sp-list-state data-state=error>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class="sp-list sp-list-state"data-state=loading aria-busy=true aria-label=Loading>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class="sp-list__row sp-list__row--skeleton"aria-hidden=true><span class=sp-list__lead></span><div class=sp-list__text>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-list data-layout=list role=list tabindex=-1><!><!><!>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=sp-table-scroll data-layout=list>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=sp-list__spacer aria-hidden=true>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<div class=sp-list__group data-group role=presentation>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<colgroup><!><!><!><!>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<col class=sp-table__col-drag>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<col class=sp-table__col-check>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<col>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<col class=sp-table__col-menu>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<thead><tr aria-rowindex=1><!><!><!><!>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<th class=sp-table__drag aria-label=Order>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<th class=sp-table__check>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<th><!><!>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<button type=button class=sp-table__sort><span class=sp-table__title>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<span class=sp-table__title>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<span class=sp-table__resize role=separator aria-orientation=vertical tabindex=0 title="Drag to resize; double-click to put the widths back">`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<th class=sp-actions aria-label=Actions>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<tr><!><!><!><!>`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<td class=sp-table__drag><button type=button class=sp-table__grip draggable=true aria-label="Move row (arrow keys)"title="Drag to reorder">`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<td class=sp-table__check>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<td>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<td class=sp-actions>`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<tr class=sp-table__skeleton aria-hidden=true><td>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<table class=sp-table data-part=table tabindex=-1><!><tbody>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<tr class=sp-table__spacer aria-hidden=true><td>`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<tr class=sp-table__group data-group><th scope=colgroup>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<span class=sp-table-list__sub>`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<span class=sp-table-list__cell>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<div class=sp-table-scroll>`);
var _tmpl$33 = /* @__PURE__ */ _$template(`<div class=sp-list-sort data-slot=sort><span class=sp-list-sort__label>`);
var _tmpl$34 = /* @__PURE__ */ _$template(`<div class=sp-table-box__empty>`);
var _tmpl$35 = /* @__PURE__ */ _$template(`<section class=sp-table-box data-part=data-table><div class=sp-table-box__head><!><!></div><!><!>`);
var _tmpl$36 = /* @__PURE__ */ _$template(`<div class=sp-table-box__tools>`);
var _tmpl$37 = /* @__PURE__ */ _$template(`<div class=sp-table-box__note>`);
var _tmpl$38 = /* @__PURE__ */ _$template(`<div class=sp-list__row data-part=list-row role=listitem><!><!><div class=sp-list__text><div class=sp-list__name></div></div><!>`);
var _tmpl$39 = /* @__PURE__ */ _$template(`<span class=sp-list__check>`);
var _tmpl$40 = /* @__PURE__ */ _$template(`<span class=sp-list__lead>`);
var _tmpl$41 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$42 = /* @__PURE__ */ _$template(`<div class=sp-list__sub>`);
var _tmpl$43 = /* @__PURE__ */ _$template(`<div class=sp-list__actions><!><!>`);
var _tmpl$44 = /* @__PURE__ */ _$template(`<dl class=sp-props data-part=props>`);
var _tmpl$45 = /* @__PURE__ */ _$template(`<div class=sp-props__item><dt></dt><dd><span class=sp-props__value></span><!><!>`);
var _tmpl$46 = /* @__PURE__ */ _$template(`<span class=sp-props__help>`);
var _tmpl$47 = /* @__PURE__ */ _$template(`<div class=sp-filter-bar data-part=filter-bar><div class=sp-filter-bar__row><!><!><!>`);
var _tmpl$48 = /* @__PURE__ */ _$template(`<div class=sp-filter-bar__options role=group>`);
var _tmpl$49 = /* @__PURE__ */ _$template(`<button><!><!><!>`);
var _tmpl$50 = /* @__PURE__ */ _$template(`<div class=sp-filter-bar__end>`);
var _tmpl$51 = /* @__PURE__ */ _$template(`<div class=sp-filter-bar__chips aria-label="Filters on"><!><!>`);
var _tmpl$52 = /* @__PURE__ */ _$template(`<span class="sp-chip sp-filter-bar__chip"><span class=sp-filter-bar__key>:</span> <button type=button class=sp-chip__remove>`);
var _tmpl$53 = /* @__PURE__ */ _$template(`<span class=sp-selection-bar__count aria-live=polite> <!>`);
var _tmpl$54 = /* @__PURE__ */ _$template(`<div class=sp-selection-bar data-part=selection-bar>`);
var _tmpl$55 = /* @__PURE__ */ _$template(`<span class=sp-tree__label>`);
var _tmpl$56 = /* @__PURE__ */ _$template(`<span class=sp-tree__meta>`);
var _tmpl$57 = /* @__PURE__ */ _$template(`<span class=sp-tree__spacer>`);
var _tmpl$58 = /* @__PURE__ */ _$template(`<div class="sp-table-scroll sp-tree-scroll">`);
/// <reference lib="dom" />
// Data (spec/ui.md section 3): the table, lists of rows, property lists, the filter and selection bars and the tree.
// Lists and tables are one system (spec/ui.md 3.5): the same rows model, list layout, keys, selection, virtual
// window and states, from kit/lists.ts and kit/virtual.ts. The table sorts on any column (saved per view), resizes
// its columns, holds its head at the top, and lays itself out as the list on a phone.
import { For, Show, createEffect, createMemo, createSignal, untrack } from "solid-js";
import { Toolbar, ToolbarButton } from "@ui-sdk/solid/toolbar";
import { Tree as TreeRoot, TreeGroup, TreeItem, TreeItemIndicator, TreeItemLabel, visibleTreeRows } from "@ui-sdk/solid/tree";
import { cell } from "./cell.js";
import { Checkbox, SearchField } from "./controls.js";
import { def } from "./def.js";
import { Button, Callout, DOT, Icon, IconButton, Menu, Value, ordered, textOf } from "./kit.js";
import { MIN_COLUMN, canSort, cellValue, listSlots, nextSort, resizeWidth, rowKeys, sortRows } from "./lists.js";
import { itemMenu } from "./menus.js";
import { Popover } from "./overlays.js";
import { phone } from "./phone.js";
import { Avatar, Count, Skeleton } from "./primitives.js";
import { root } from "./root.js";
import { windowed } from "./virtual.js";
// ---------- helpers ----------
/** `keys` with `key` moved next to `target`: before it, or after it with `after`. */
export function moveKey(keys, key, target, after) {
	if (key === target) return [...keys];
	const out = keys.filter((k) => k !== key);
	const i = out.indexOf(target);
	if (i < 0) return [...keys];
	out.splice(after ? i + 1 : i, 0, key);
	return out;
}
/** The runs of rows with the same group, in their order. */
export function groupRuns(rows, group) {
	const out = [];
	for (const r of rows) {
		const g = group?.(r) ?? "";
		const last = out[out.length - 1];
		if (last && last.group === g) last.rows.push(r);
		else out.push({
			group: g,
			rows: [r]
		});
	}
	return out;
}
/** Puts text on the clipboard and says so in a toast; when the browser won't, the toast shows the text. */
export async function copyText(text, what = "Copied") {
	try {
		await navigator.clipboard.writeText(text);
		root.overlays.toast({
			title: what,
			tone: "ok",
			duration: 2e3
		});
	} catch {
		root.overlays.toast({
			title: "Copy it by hand",
			description: text,
			tone: "warn"
		});
	}
}
/** A list, table or tree past this many rows draws only those in view, unless told otherwise. */
export const VIRTUAL_FROM = 100;
function itemsOf(rows, group) {
	if (!group) return rows.map((row) => ({ row }));
	const out = [];
	for (const run of groupRuns(rows, group)) {
		if (run.group) out.push({ group: run.group });
		for (const row of run.rows) out.push({ row });
	}
	return out;
}
function listEngine(o) {
	const rows = createMemo(() => {
		const out = [];
		for (const it of o.items()) if (it.row !== undefined) out.push(it.row);
		return out;
	});
	const keys = createMemo(() => rows().map(o.key));
	const entries = createMemo(() => {
		const m = new Map();
		let pos = 0;
		o.items().forEach((it, at) => {
			if (it.row !== undefined) m.set(o.key(it.row), {
				row: it.row,
				pos: ++pos,
				at
			});
		});
		return m;
	});
	const win = windowed(() => o.items().length, {
		on: o.virtual,
		isGroup: (i) => o.items()[i]?.row === undefined
	});
	const [anchor, setAnchor] = createSignal(undefined);
	const [box, setBox] = createSignal(undefined);
	let container;
	const entry = (k) => entries().get(k);
	const ctl = rowKeys({
		keys,
		text: o.text ? (k) => entry(k) ? o.text(entry(k).row) : "" : undefined,
		selectable: o.selectable,
		selected: o.selected,
		onSelect: (ks) => o.onSelect(ks),
		open: (k) => entry(k) ? o.open(entry(k).row) : false,
		opens: (k) => entry(k) ? o.opens(entry(k).row) : false,
		reveal: (k) => {
			const e = entry(k);
			if (e && o.virtual()) win.reveal(e.at, o.pad?.() ?? 0);
		},
		rowEl: (k) => container?.querySelector(`[data-row-key="${CSS.escape(k)}"]`),
		container: () => container,
		page: () => win.page()
	});
	const shown = createMemo(() => {
		const r = win.range();
		const its = o.items();
		const out = [];
		for (let i = r.start; i < r.end && i < its.length; i++) out.push({
			it: its[i],
			i
		});
		return out;
	});
	createEffect(() => [
		anchor(),
		o.virtual(),
		box()
	], ([a, on, b]) => {
		if (!a || !on) return;
		const off = win.attach(b, a);
		queueMicrotask(() => {
			win.measure(a.querySelector("[data-row-key]"));
			win.measure(a.querySelector("[data-group]"), true);
		});
		return off;
	});
	createEffect(() => win.range(), () => ctl.keepFocus());
	return {
		rows,
		virtual: o.virtual,
		entry,
		count: () => keys().length,
		win,
		shown,
		keys: ctl,
		itemKey: (x) => x.it.row !== undefined ? `r:${o.key(x.it.row)}` : `g:${x.i}:${x.it.group}`,
		setAnchor: (el) => setAnchor(el),
		setContainer: (el) => container = el,
		setBox: (el) => setBox(el)
	};
}
// ---------- states: loading, failed, empty ----------
const SKELETON_ROWS = [
	0,
	1,
	2,
	3,
	4
];
function ListFailed(q) {
	var _el$ = _tmpl$();
	_$insert(_el$, _$createComponent(Callout, {
		tone: "danger",
		get title() {
			return q.error.title;
		},
		get actions() {
			return _$memo(() => {
				return !!q.error.retry;
			})() ? _$createComponent(Button, {
				size: "sm",
				icon: "refresh",
				onClick: () => q.error.retry?.(),
				children: "Retry"
			}) : undefined;
		},
		get children() {
			return q.error.detail;
		}
	}));
	return _el$;
}
function ListLoading(q) {
	var _el$2 = _tmpl$2();
	_$insert(_el$2, _$createComponent(For, {
		each: SKELETON_ROWS,
		children: () => (() => {
			var _el$3 = _tmpl$3();
			var _el$4 = _el$3.firstChild;
			var _el$5 = _el$4.nextSibling;
			_$insert(_el$4, _$createComponent(Skeleton, {
				shape: "circle",
				width: "20px",
				height: "20px"
			}));
			_$insert(_el$5, _$createComponent(Skeleton, { lines: 2 }));
			return _el$3;
		})()
	}));
	_$effect(() => !!q.plain, (_v$) => {
		_el$2.classList.toggle("sp-list--plain", _v$);
	});
	return _el$2;
}
/** The kit's one list layout: Rows draws it, and so does a table on a phone (spec/ui.md 3.5). */
function ListLayout(q) {
	const range = () => q.eng.win.range();
	var _el$6 = _tmpl$4();
	var _el$7 = _el$6.firstChild;
	var _el$8 = _el$7.nextSibling;
	var _el$9 = _el$8.nextSibling;
	_el$6._$$focusin = (e) => q.eng.keys.onFocusIn(e);
	_el$6._$$keydown = (e) => q.eng.keys.onKeyDown(e);
	_$ref(() => {
		return (el) => {
			q.eng.setContainer(el);
			q.eng.setAnchor(el);
		};
	}, _el$6);
	_$insert(_el$6, (() => {
		var _c$ = _$memo(() => {
			return range().before > 0;
		});
		return () => {
			return _c$() ? (() => {
				var _el$11 = _tmpl$6();
				_$effect(() => `${range().before}px`, (_v$) => {
					_$setStyleProperty(_el$11, "height", _v$);
				});
				return _el$11;
			})() : void 0;
		};
	})(), _el$7);
	_$insert(_el$6, _$createComponent(For, {
		get each() {
			return q.eng.shown();
		},
		get keyed() {
			return q.eng.itemKey;
		},
		children: (x) => _$createComponent(Show, {
			get when() {
				return x().it.row !== undefined;
			},
			get fallback() {
				var _el$12 = _tmpl$7();
				_$insert(_el$12, () => {
					return x().it.group;
				});
				return _el$12;
			},
			get children() {
				return q.draw(() => x().it.row, untrack(() => q.eng.itemKey(x()).slice(2)));
			}
		})
	}), _el$8);
	_$insert(_el$6, (() => {
		var _c$2 = _$memo(() => {
			return range().after > 0;
		});
		return () => {
			return _c$2() ? (() => {
				var _el$13 = _tmpl$6();
				_$effect(() => `${range().after}px`, (_v$) => {
					_$setStyleProperty(_el$13, "height", _v$);
				});
				return _el$13;
			})() : void 0;
		};
	})(), _el$9);
	_$effect(() => {
		return {
			e: !!q.plain,
			t: q.part,
			a: q.eng.virtual() ? "" : undefined,
			o: q.label
		};
	}, ({ e, t, a, o }, _p$) => {
		e !== _p$?.e && _el$6.classList.toggle("sp-list--plain", e);
		t !== _p$?.t && _$setAttribute(_el$6, "data-part", t);
		a !== _p$?.a && _$setAttribute(_el$6, "data-virtual", a);
		o !== _p$?.o && _$setAttribute(_el$6, "aria-label", o);
	});
	const list = _el$6;
	return _$memo(() => {
		return _$memo(() => {
			return !!q.height;
		})() ? (() => {
			var _el$10 = _tmpl$5();
			_$ref(() => {
				return (el) => q.eng.setBox(el);
			}, _el$10);
			_$insert(_el$10, list);
			_$effect(() => q.height, (_v$) => {
				_$setStyleProperty(_el$10, "height", _v$);
			});
			return _el$10;
		})() : list;
	});
}
// ---------- table ----------
export const Table = def("sparrow.table@1", (p) => {
	const saved = untrack(() => p.persist ? root.nav.listPrefs(p.persist) : {});
	const ownSort = cell(saved.sort ?? undefined);
	const widths = cell(saved.widths ?? {});
	const sort = () => p.sort ?? ownSort.get();
	const sortable = (col) => p.head !== false && (col.sortable ?? (p.sortable !== false && canSort(col)));
	const rows = createMemo(() => p.onSort ? p.rows : sortRows(p.rows, p.columns, sort()));
	const items = createMemo(() => itemsOf(rows(), p.group));
	const slots = createMemo(() => listSlots(p.columns));
	const titleCol = () => p.columns[slots().indexOf("title")] ?? p.columns[0];
	const asList = () => phone() && p.phone !== "table";
	const virtual = () => p.virtual ?? items().length > VIRTUAL_FROM;
	let head;
	const eng = listEngine({
		items,
		key: (r) => p.key(r),
		text: (r) => titleCol() ? textOf(cellValue(titleCol(), r)) : "",
		virtual,
		selectable: () => !!p.onSelect,
		selected: () => p.selected,
		onSelect: (ks) => p.onSelect?.(ks),
		open: (r) => {
			if (!p.onOpen) return false;
			p.onOpen(r);
			return true;
		},
		opens: () => !!p.onOpen,
		pad: () => asList() || p.head === false ? 0 : head?.getBoundingClientRect().height ?? 0
	});
	const save = (prefs) => {
		if (p.persist) root.nav.setListPrefs(p.persist, prefs);
	};
	const sortBy = (key) => {
		const next = nextSort(sort(), key);
		save({ sort: next ?? null });
		if (p.onSort) p.onSort(next);
		else ownSort.set(next);
	};
	// Reordering: a handle per row while no sort or group is active. The drop target is read in the drop handler, so
	// it lives in a cell (reads are immediate) rather than a signal.
	const reorderable = () => !!p.onReorder && !sort() && !p.group;
	const dragging = cell(undefined);
	const dropAt = cell(undefined);
	let body;
	const keys = () => p.rows.map((r) => p.key(r));
	const moveTo = (key, target, after) => {
		const next = moveKey(keys(), key, target, after);
		if (next.some((k, i) => k !== keys()[i])) p.onReorder?.(next);
	};
	const endDrag = () => {
		dragging.set(undefined);
		dropAt.set(undefined);
	};
	const onHandleKey = (ev, key) => {
		if (ev.key !== "ArrowUp" && ev.key !== "ArrowDown") return;
		ev.preventDefault();
		const ks = keys();
		const i = ks.indexOf(key);
		const j = ev.key === "ArrowUp" ? i - 1 : i + 1;
		if (j < 0 || j >= ks.length) return;
		moveTo(key, ks[j], ev.key === "ArrowDown");
		// The row's node moves, which can drop focus; put it back on the handle once it has.
		setTimeout(() => body?.querySelector(`tr[data-key="${CSS.escape(key)}"] .sp-table__grip`)?.focus(), 0);
	};
	// Column widths: dragged (or moved with the arrow keys) on the edge of a column's title. The first resize fixes
	// every column at its drawn width, so the others stay put; the last column takes up the rest.
	const lastKey = () => p.columns[p.columns.length - 1]?.key;
	const resizable = (col) => p.resizable !== false && p.head !== false && col.resizable !== false && col.key !== lastKey() && !phone();
	const fixed = () => Object.keys(widths.get()).length > 0;
	const widthOf = (col) => {
		const w = widths.get()[col.key];
		if (fixed() && col.key === lastKey()) return undefined;
		return w ? `${w}px` : col.width;
	};
	const frozen = (table) => {
		const ws = { ...widths.peek() };
		if (Object.keys(ws).length) return ws;
		table.querySelectorAll("thead th[data-col]").forEach((th) => {
			const k = th.dataset.col;
			const w = Math.round(th.getBoundingClientRect().width);
			if (k !== lastKey() && w > 0) ws[k] = w;
		});
		return ws;
	};
	const spare = (table) => {
		const last = table.querySelector(`thead th[data-col="${CSS.escape(lastKey() ?? "")}"]`);
		return last ? Math.max(0, last.getBoundingClientRect().width - MIN_COLUMN) : 0;
	};
	// In a box of its own the table may grow wider and scroll; on the page a column grows only into the last one's room.
	const maxWidth = (table, start) => table.closest(".sp-table-scroll") ? undefined : Math.max(start, start + spare(table));
	const startResize = (ev, col) => {
		if (ev.button !== 0) return;
		ev.preventDefault();
		ev.stopPropagation();
		const handle = ev.currentTarget;
		const th = handle.closest("th");
		const table = th.closest("table");
		const base = frozen(table);
		const start = th.getBoundingClientRect().width;
		const max = maxWidth(table, start);
		const x0 = ev.clientX;
		const rtl = getComputedStyle(table).direction === "rtl";
		handle.setPointerCapture?.(ev.pointerId);
		handle.dataset.dragging = "";
		const move = (e) => widths.set({
			...base,
			[col.key]: resizeWidth(start, e.clientX - x0, {
				min: col.minWidth,
				max,
				rtl
			})
		});
		const up = () => {
			handle.removeEventListener("pointermove", move);
			handle.removeEventListener("pointerup", up);
			handle.removeEventListener("pointercancel", up);
			delete handle.dataset.dragging;
			save({ widths: { ...widths.peek() } });
		};
		handle.addEventListener("pointermove", move);
		handle.addEventListener("pointerup", up);
		handle.addEventListener("pointercancel", up);
	};
	const resizeKey = (ev, col) => {
		const th = ev.currentTarget.closest("th");
		const table = th.closest("table");
		let step = 0;
		if (ev.key === "ArrowLeft") step = -1;
		else if (ev.key === "ArrowRight") step = 1;
		if (getComputedStyle(table).direction === "rtl") step = -step;
		if (step) {
			ev.preventDefault();
			const base = frozen(table);
			const start = th.getBoundingClientRect().width;
			const next = resizeWidth(start, step * (ev.shiftKey ? 64 : 16), {
				min: col.minWidth,
				max: maxWidth(table, start)
			});
			widths.set({
				...base,
				[col.key]: next
			});
			save({ widths: { ...widths.peek() } });
		} else if (ev.key === "Enter" || ev.key === "Delete" || ev.key === "Backspace") {
			ev.preventDefault();
			resetWidths();
		}
	};
	// The columns' own widths again, all of them: one width alone is only half of a snapshot.
	const resetWidths = () => {
		widths.set({});
		save({ widths: {} });
	};
	const chrome = () => !!(p.search || p.tools || p.note);
	const extra = () => (reorderable() ? 1 : 0) + (p.onSelect ? 1 : 0);
	const span = () => p.columns.length + extra() + (p.menu ? 1 : 0);
	const rowIndexBase = () => p.head === false ? 1 : 2;
	const cellContent = (col, row) => _$createComponent(Show, {
		get when() {
			return col.render;
		},
		get fallback() {
			return _$createComponent(Show, {
				get when() {
					return col.spec;
				},
				get fallback() {
					return textOf(cellValue(col, row));
				},
				children: (spec) => _$createComponent(Value, {
					get spec() {
						return spec();
					},
					get value() {
						return cellValue(col, row);
					}
				})
			});
		},
		children: (render) => _$memo(() => {
			return render()(row);
		})
	});
	const colgroup = () => (() => {
		var _el$14 = _tmpl$8();
		var _el$15 = _el$14.firstChild;
		var _el$16 = _el$15.nextSibling;
		var _el$17 = _el$16.nextSibling;
		var _el$18 = _el$17.nextSibling;
		_$insert(_el$14, (() => {
			var _c$3 = _$memo(() => {
				return !!reorderable();
			});
			return () => {
				return _c$3() ? _tmpl$9() : void 0;
			};
		})(), _el$15);
		_$insert(_el$14, (() => {
			var _c$4 = _$memo(() => {
				return !!p.onSelect;
			});
			return () => {
				return _c$4() ? _tmpl$10() : void 0;
			};
		})(), _el$16);
		_$insert(_el$14, _$createComponent(For, {
			get each() {
				return p.columns;
			},
			children: (col) => (() => {
				var _el$21 = _tmpl$11();
				_$effect(() => {
					return {
						e: col.key,
						t: _$readShallow(widthOf(col) ? { width: widthOf(col) } : undefined)
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$21, "data-col", e);
					_$style(_el$21, t, _p$?.t);
				});
				return _el$21;
			})()
		}), _el$17);
		_$insert(_el$14, (() => {
			var _c$5 = _$memo(() => {
				return !!p.menu;
			});
			return () => {
				return _c$5() ? _tmpl$12() : void 0;
			};
		})(), _el$18);
		return _el$14;
	})();
	const thead = () => (() => {
		var _el$23 = _tmpl$13();
		var _el$24 = _el$23.firstChild;
		var _el$25 = _el$24.firstChild;
		var _el$26 = _el$25.nextSibling;
		var _el$27 = _el$26.nextSibling;
		var _el$28 = _el$27.nextSibling;
		var _ref$ = head;
		typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
			return _ref$;
		}, _el$23) : head = _el$23;
		_$insert(_el$24, (() => {
			var _c$6 = _$memo(() => {
				return !!reorderable();
			});
			return () => {
				return _c$6() ? _tmpl$14() : void 0;
			};
		})(), _el$25);
		_$insert(_el$24, (() => {
			var _c$7 = _$memo(() => {
				return !!p.onSelect;
			});
			return () => {
				return _c$7() ? (() => {
					var _el$30 = _tmpl$15();
					_$insert(_el$30, _$createComponent(Checkbox, {
						ariaLabel: "Select all",
						get checked() {
							return eng.keys.all();
						},
						onChange: () => eng.keys.toggleAll()
					}));
					return _el$30;
				})() : void 0;
			};
		})(), _el$26);
		_$insert(_el$24, _$createComponent(For, {
			get each() {
				return p.columns;
			},
			children: (col) => (() => {
				var _el$31 = _tmpl$16();
				var _el$32 = _el$31.firstChild;
				var _el$33 = _el$32.nextSibling;
				_$insert(_el$31, (() => {
					var _c$9 = _$memo(() => {
						return !!sortable(col);
					});
					return () => {
						return _c$9() ? (() => {
							var _el$34 = _tmpl$17();
							var _el$35 = _el$34.firstChild;
							_el$34._$$click = () => sortBy(col.key);
							_$insert(_el$35, () => {
								return col.title;
							});
							_$insert(_el$34, (() => {
								var _c$11 = _$memo(() => {
									return sort()?.key === col.key;
								});
								return () => {
									return _c$11() ? _$createComponent(Icon, {
										get name() {
											return sort().dir === "asc" ? "arrow-up" : "arrow-down";
										},
										size: "sm"
									}) : void 0;
								};
							})(), null);
							return _el$34;
						})() : (() => {
							var _el$36 = _tmpl$18();
							_$insert(_el$36, () => {
								return col.title;
							});
							return _el$36;
						})();
					};
				})(), _el$32);
				_$insert(_el$31, (() => {
					var _c$10 = _$memo(() => {
						return !!resizable(col);
					});
					return () => {
						return _c$10() ? (() => {
							var _el$37 = _tmpl$19();
							_el$37._$$click = (ev) => ev.stopPropagation();
							_el$37._$$dblclick = (ev) => {
								ev.stopPropagation();
								resetWidths();
							};
							_el$37._$$keydown = (ev) => resizeKey(ev, col);
							_el$37._$$pointerdown = (ev) => startResize(ev, col);
							_$effect(() => {
								return {
									e: `Resize ${col.title}`,
									t: widths.get()[col.key],
									a: col.minWidth ?? MIN_COLUMN
								};
							}, ({ e, t, a }, _p$) => {
								e !== _p$?.e && _$setAttribute(_el$37, "aria-label", e);
								t !== _p$?.t && _$setAttribute(_el$37, "aria-valuenow", t);
								a !== _p$?.a && _$setAttribute(_el$37, "aria-valuemin", a);
							});
							return _el$37;
						})() : void 0;
					};
				})(), _el$33);
				_$effect(() => {
					return {
						e: col.key,
						t: !!(col.align === "end"),
						a: sort()?.key === col.key ? sort().dir === "asc" ? "ascending" : "descending" : undefined
					};
				}, ({ e, t, a }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$31, "data-col", e);
					t !== _p$?.t && _el$31.classList.toggle("sp-table__end", t);
					a !== _p$?.a && _$setAttribute(_el$31, "aria-sort", a);
				});
				return _el$31;
			})()
		}), _el$27);
		_$insert(_el$24, (() => {
			var _c$8 = _$memo(() => {
				return !!p.menu;
			});
			return () => {
				return _c$8() ? _tmpl$20() : void 0;
			};
		})(), _el$28);
		_$effect(() => p.head === false, (_v$) => {
			_$setAttribute(_el$23, "hidden", _v$);
		});
		return _el$23;
	})();
	const rowEl = (row, at) => {
		const key = () => p.key(row());
		const selected = () => eng.keys.isSelected(key());
		var _el$39 = _tmpl$21();
		var _el$40 = _el$39.firstChild;
		var _el$41 = _el$40.nextSibling;
		var _el$42 = _el$41.nextSibling;
		var _el$43 = _el$42.nextSibling;
		_el$39.addEventListener("drop", (ev) => {
			ev.preventDefault();
			const from = dragging.peek();
			const to = dropAt.peek();
			endDrag();
			if (from && to) moveTo(from, to.key, to.after);
		});
		_el$39.addEventListener("dragover", (ev) => {
			const from = dragging.peek();
			if (!from) return;
			ev.preventDefault();
			const box = ev.currentTarget.getBoundingClientRect();
			const at_ = {
				key: key(),
				after: ev.clientY > box.top + box.height / 2
			};
			const cur = dropAt.peek();
			if (cur?.key !== at_.key || cur.after !== at_.after) dropAt.set(at_);
		});
		_el$39._$$click = (ev) => {
			if (eng.keys.press(key(), ev)) return;
			p.onOpen?.(row());
		};
		var _ref$2 = itemMenu(() => p.menu?.(row()) ?? [], { label: "Row actions" });
		(typeof _ref$2 === "function" || Array.isArray(_ref$2)) && _$ref(() => {
			return _ref$2;
		}, _el$39);
		_$insert(_el$39, (() => {
			var _c$12 = _$memo(() => {
				return !!reorderable();
			});
			return () => {
				return _c$12() ? (() => {
					var _el$44 = _tmpl$22();
					var _el$45 = _el$44.firstChild;
					_el$44._$$click = (ev) => ev.stopPropagation();
					_el$45.addEventListener("dragend", endDrag);
					_el$45.addEventListener("dragstart", (ev) => {
						dragging.set(key());
						if (ev.dataTransfer) {
							ev.dataTransfer.effectAllowed = "move";
							ev.dataTransfer.setData("text/plain", key());
							const tr = ev.currentTarget.closest("tr");
							if (tr) ev.dataTransfer.setDragImage(tr, 16, 16);
						}
					});
					_el$45._$$keydown = (ev) => onHandleKey(ev, key());
					_$insert(_el$45, _$createComponent(Icon, {
						name: "grip",
						size: "sm"
					}));
					return _el$44;
				})() : void 0;
			};
		})(), _el$40);
		_$insert(_el$39, (() => {
			var _c$13 = _$memo(() => {
				return !!p.onSelect;
			});
			return () => {
				return _c$13() ? (() => {
					var _el$46 = _tmpl$23();
					_el$46._$$click = (ev) => ev.stopPropagation();
					_$insert(_el$46, _$createComponent(Checkbox, {
						ariaLabel: "Select row",
						get checked() {
							return selected();
						},
						onChange: () => eng.keys.toggle(key())
					}));
					return _el$46;
				})() : void 0;
			};
		})(), _el$41);
		_$insert(_el$39, _$createComponent(For, {
			get each() {
				return p.columns;
			},
			children: (col) => (() => {
				var _el$47 = _tmpl$24();
				_$insert(_el$47, () => {
					return cellContent(col, row());
				});
				_$effect(() => !!(col.align === "end"), (_v$) => {
					_el$47.classList.toggle("sp-table__end", _v$);
				});
				return _el$47;
			})()
		}), _el$42);
		_$insert(_el$39, _$createComponent(Show, {
			get when() {
				return p.menu;
			},
			children: (menu) => (() => {
				var _el$48 = _tmpl$25();
				_el$48._$$click = (ev) => ev.stopPropagation();
				_$insert(_el$48, _$createComponent(Menu, {
					get items() {
						return menu()(row());
					},
					label: "Row actions"
				}));
				return _el$48;
			})()
		}), _el$43);
		_$effect(() => {
			return {
				e: key(),
				t: key(),
				a: at() + rowIndexBase(),
				o: p.onSelect ? selected() ? "true" : "false" : undefined,
				i: eng.keys.tabIndex(key()),
				n: selected() ? "" : undefined,
				s: p.dim?.(row()) ? "" : undefined,
				h: dragging.get() === key() ? "" : undefined,
				r: !!p.onOpen,
				d: !!selected(),
				l: !!(dragging.get() === key()),
				u: !!(dropAt.get()?.key === key() && !dropAt.get().after),
				c: !!(dropAt.get()?.key === key() && dropAt.get().after)
			};
		}, ({ e, t, a, o, i, n, s, h, r, d, l, u, c }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$39, "data-key", e);
			t !== _p$?.t && _$setAttribute(_el$39, "data-row-key", t);
			a !== _p$?.a && _$setAttribute(_el$39, "aria-rowindex", a);
			o !== _p$?.o && _$setAttribute(_el$39, "aria-selected", o);
			i !== _p$?.i && _$setAttribute(_el$39, "tabindex", i);
			n !== _p$?.n && _$setAttribute(_el$39, "data-selected", n);
			s !== _p$?.s && _$setAttribute(_el$39, "data-dim", s);
			h !== _p$?.h && _$setAttribute(_el$39, "data-dragging", h);
			r !== _p$?.r && _el$39.classList.toggle("sp-table__row--open", r);
			d !== _p$?.d && _el$39.classList.toggle("sp-table__row--selected", d);
			l !== _p$?.l && _el$39.classList.toggle("sp-table__row--dragging", l);
			u !== _p$?.u && _el$39.classList.toggle("sp-table__row--drop-before", u);
			c !== _p$?.c && _el$39.classList.toggle("sp-table__row--drop-after", c);
		});
		return _el$39;
	};
	const skeletonRows = () => _$createComponent(For, {
		each: SKELETON_ROWS,
		children: () => (() => {
			var _el$49 = _tmpl$26();
			var _el$50 = _el$49.firstChild;
			_$insert(_el$50, _$createComponent(Skeleton, {}));
			_$effect(() => span(), (_v$) => {
				_$setAttribute(_el$50, "colspan", _v$);
			});
			return _el$49;
		})()
	});
	const table = () => (() => {
		var _el$51 = _tmpl$27();
		var _el$52 = _el$51.firstChild;
		var _el$53 = _el$52.nextSibling;
		_el$51._$$focusin = (e) => eng.keys.onFocusIn(e);
		_el$51._$$keydown = (e) => eng.keys.onKeyDown(e);
		_$ref(() => {
			return (el) => eng.setContainer(el);
		}, _el$51);
		_$insert(_el$51, colgroup, _el$52);
		_$insert(_el$51, thead, _el$53);
		_$ref(() => {
			return (el) => {
				body = el;
				eng.setAnchor(el);
			};
		}, _el$53);
		_$insert(_el$53, (() => {
			var _c$14 = _$memo(() => {
				return !p.loading;
			});
			return () => {
				return _c$14() ? [
					_$createComponent(Show, {
						get when() {
							return eng.win.range().before > 0;
						},
						get children() {
							var _el$54 = _tmpl$28();
							var _el$55 = _el$54.firstChild;
							_$effect(() => {
								return {
									e: span(),
									t: `${eng.win.range().before}px`
								};
							}, ({ e, t }, _p$) => {
								e !== _p$?.e && _$setAttribute(_el$55, "colspan", e);
								t !== _p$?.t && _$setStyleProperty(_el$55, "height", t);
							});
							return _el$54;
						}
					}),
					_$createComponent(For, {
						get each() {
							return eng.shown();
						},
						get keyed() {
							return eng.itemKey;
						},
						children: (x) => _$createComponent(Show, {
							get when() {
								return x().it.row !== undefined;
							},
							get fallback() {
								var _el$58 = _tmpl$29();
								var _el$59 = _el$58.firstChild;
								_$insert(_el$59, () => {
									return x().it.group;
								});
								_$effect(() => {
									return {
										e: x().i + rowIndexBase(),
										t: span()
									};
								}, ({ e, t }, _p$) => {
									e !== _p$?.e && _$setAttribute(_el$58, "aria-rowindex", e);
									t !== _p$?.t && _$setAttribute(_el$59, "colspan", t);
								});
								return _el$58;
							},
							get children() {
								return rowEl(() => x().it.row, () => x().i);
							}
						})
					}),
					_$createComponent(Show, {
						get when() {
							return eng.win.range().after > 0;
						},
						get children() {
							var _el$56 = _tmpl$28();
							var _el$57 = _el$56.firstChild;
							_$effect(() => {
								return {
									e: span(),
									t: `${eng.win.range().after}px`
								};
							}, ({ e, t }, _p$) => {
								e !== _p$?.e && _$setAttribute(_el$57, "colspan", e);
								t !== _p$?.t && _$setStyleProperty(_el$57, "height", t);
							});
							return _el$56;
						}
					})
				] : skeletonRows();
			};
		})());
		_$effect(() => {
			return {
				e: virtual() ? "" : undefined,
				t: fixed() ? "" : undefined,
				a: chrome() ? undefined : p.label,
				o: p.loading ? undefined : items().length + rowIndexBase() - 1,
				i: p.loading ? "true" : undefined
			};
		}, ({ e, t, a, o, i }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$51, "data-virtual", e);
			t !== _p$?.t && _$setAttribute(_el$51, "data-fixed", t);
			a !== _p$?.a && _$setAttribute(_el$51, "aria-label", a);
			o !== _p$?.o && _$setAttribute(_el$51, "aria-rowcount", o);
			i !== _p$?.i && _$setAttribute(_el$51, "aria-busy", i);
		});
		return _el$51;
	})();
	// The list layout has no column titles: its sort is a menu over it, the same choices as pressing a title.
	const sortItems = () => p.columns.filter((c) => sortable(c) && c.title).map((c) => ({
		label: c.title,
		icon: sort()?.key === c.key ? sort().dir === "asc" ? "arrow-up" : "arrow-down" : undefined,
		run: () => sortBy(c.key)
	}));
	const sortLabel = () => {
		const s = sort();
		const col = s && p.columns.find((c) => c.key === s.key);
		return col ? `${col.title}, ${s.dir === "asc" ? "ascending" : "descending"}` : "Own order";
	};
	// On a phone: the kit's list layout, with each column in its slot (Column.list): the title, meta under it, the
	// end, or the leading mark.
	const colsIn = (slot) => p.columns.filter((_, i) => slots()[i] === slot);
	const listRow = (row, key) => {
		const title = () => colsIn("title")[0];
		const lead = () => colsIn("lead")[0];
		const end = () => colsIn("end")[0];
		const metas = () => colsIn("meta");
		return _$createComponent(ListRow, {
			id: key,
			get label() {
				return _$memo(() => {
					return !!title();
				})() ? cellContent(title(), row()) : "";
			},
			get sub() {
				return _$memo(() => {
					return !!metas().length;
				})() ? (() => {
					var _el$60 = _tmpl$30();
					_$insert(_el$60, _$createComponent(For, {
						get each() {
							return metas();
						},
						children: (c) => (() => {
							var _el$61 = _tmpl$31();
							_$insert(_el$61, () => {
								return cellContent(c, row());
							});
							_$effect(() => c.key, (_v$) => {
								_$setAttribute(_el$61, "data-key", _v$);
							});
							return _el$61;
						})()
					}));
					return _el$60;
				})() : undefined;
			},
			get lead() {
				return _$memo(() => {
					return !!lead();
				})() ? cellContent(lead(), row()) : undefined;
			},
			get end() {
				return _$memo(() => {
					return !!end();
				})() ? cellContent(end(), row()) : undefined;
			},
			get menu() {
				return p.menu?.(row());
			},
			get dim() {
				return !!p.dim?.(row());
			},
			get selectable() {
				return !!p.onSelect;
			},
			get selected() {
				return eng.keys.isSelected(key);
			},
			onSelectChange: () => eng.keys.toggle(key),
			get onOpen() {
				return p.onOpen ? () => p.onOpen(row()) : undefined;
			},
			get pos() {
				return eng.entry(key)?.pos;
			},
			get setsize() {
				return eng.count();
			},
			get tabIndex() {
				return eng.keys.tabIndex(key);
			},
			onPress: (e) => eng.keys.press(key, e)
		});
	};
	const rowsView = () => _$memo(() => {
		return _$memo(() => {
			return !!asList();
		})() ? _$memo(() => {
			return _$memo(() => {
				return !p.loading;
			})() ? [_$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return !!sortItems().length;
					})() ? p.rows.length > 1 : sortItems().length;
				},
				get children() {
					var _el$63 = _tmpl$33();
					var _el$64 = _el$63.firstChild;
					_$insert(_el$63, _$createComponent(Menu, {
						icon: "arrow-down-up",
						label: "Sort",
						get items() {
							return sortItems();
						}
					}), _el$64);
					_$insert(_el$64, sortLabel);
					return _el$63;
				}
			}), _$createComponent(ListLayout, {
				eng,
				part: "table",
				get label() {
					return _$memo(() => {
						return !!chrome();
					})() ? undefined : p.label;
				},
				get height() {
					return p.height;
				},
				draw: listRow
			})] : _$createComponent(ListLoading, {});
		}) : _$createComponent(Show, {
			get when() {
				return p.height;
			},
			get fallback() {
				return table();
			},
			get children() {
				var _el$62 = _tmpl$32();
				_$ref(() => {
					return (el) => eng.setBox(el);
				}, _el$62);
				_$insert(_el$62, table);
				_$effect(() => p.height, (_v$) => {
					_$setStyleProperty(_el$62, "height", _v$);
				});
				return _el$62;
			}
		});
	});
	const body_ = () => _$memo(() => {
		return _$memo(() => {
			return !p.error;
		})() ? _$createComponent(Show, {
			get when() {
				return p.loading || p.rows.length > 0;
			},
			get fallback() {
				return _$createComponent(Show, {
					get when() {
						return chrome();
					},
					get fallback() {
						return p.empty;
					},
					get children() {
						var _el$65 = _tmpl$34();
						_$insert(_el$65, () => {
							return p.empty;
						});
						return _el$65;
					}
				});
			},
			get children() {
				return rowsView();
			}
		}) : _$createComponent(ListFailed, { get error() {
			return p.error;
		} });
	});
	return _$memo(() => {
		return _$memo(() => {
			return !!chrome();
		})() ? (() => {
			var _el$66 = _tmpl$35();
			var _el$67 = _el$66.firstChild;
			var _el$68 = _el$67.firstChild;
			var _el$69 = _el$68.nextSibling;
			var _el$70 = _el$67.nextSibling;
			var _el$71 = _el$70.nextSibling;
			_$insert(_el$67, _$createComponent(Show, {
				get when() {
					return p.search;
				},
				children: (s) => _$createComponent(SearchField, {
					get value() {
						return s().value;
					},
					get onChange() {
						return s().onChange;
					},
					get label() {
						return s().placeholder ?? "Search";
					},
					get placeholder() {
						return s().placeholder;
					}
				})
			}), _el$68);
			_$insert(_el$67, (() => {
				var _c$15 = _$memo(() => {
					return !!p.tools;
				});
				return () => {
					return _c$15() ? (() => {
						var _el$72 = _tmpl$36();
						_$insert(_el$72, () => {
							return p.tools;
						});
						return _el$72;
					})() : void 0;
				};
			})(), _el$69);
			_$insert(_el$66, (() => {
				var _c$16 = _$memo(() => {
					return !!p.note;
				});
				return () => {
					return _c$16() ? (() => {
						var _el$73 = _tmpl$37();
						_$insert(_el$73, () => {
							return p.note;
						});
						return _el$73;
					})() : void 0;
				};
			})(), _el$70);
			_$insert(_el$66, body_, _el$71);
			_$effect(() => p.label, (_v$) => {
				_$setAttribute(_el$66, "aria-label", _v$);
			});
			return _el$66;
		})() : body_();
	});
});
/** The kit's table under the name other kits give it. */
export const DataTable = Table;
// ---------- lists of rows ----------
export const ListRow = def("sparrow.list-row@1", (p) => {
	const name = () => typeof p.label === "string" ? p.label : p.text ?? p.id;
	const opens = () => !!p.onOpen && !p.disabled;
	const hasLead = () => !!(p.lead || p.avatar || p.icon);
	var _el$74 = _tmpl$38();
	var _el$75 = _el$74.firstChild;
	var _el$76 = _el$75.nextSibling;
	var _el$77 = _el$76.nextSibling;
	var _el$78 = _el$77.firstChild;
	var _el$79 = _el$77.nextSibling;
	_el$74._$$keydown = (ev) => {
		// A row in a list leaves its keys to the list; a row alone opens on Enter.
		if (p.pos !== undefined || ev.target !== ev.currentTarget || ev.key !== "Enter" || !opens()) return;
		ev.preventDefault();
		p.onOpen();
	};
	_el$74._$$click = (ev) => {
		if (p.onPress?.(ev)) return;
		if (opens()) p.onOpen();
	};
	var _ref$3 = itemMenu(() => p.disabled ? [] : p.menu ?? [], { label: `Actions for ${name()}` });
	(typeof _ref$3 === "function" || Array.isArray(_ref$3)) && _$ref(() => {
		return _ref$3;
	}, _el$74);
	_$insert(_el$74, (() => {
		var _c$17 = _$memo(() => {
			return !!p.selectable;
		});
		return () => {
			return _c$17() ? (() => {
				var _el$80 = _tmpl$39();
				_el$80._$$click = (ev) => ev.stopPropagation();
				_$insert(_el$80, _$createComponent(Checkbox, {
					get ariaLabel() {
						return `Select ${name()}`;
					},
					get checked() {
						return !!p.selected;
					},
					get disabled() {
						return p.disabled;
					},
					onChange: (on) => p.onSelectChange?.(!!on)
				}));
				return _el$80;
			})() : void 0;
		};
	})(), _el$75);
	_$insert(_el$74, (() => {
		var _c$18 = _$memo(() => {
			return !!hasLead();
		});
		return () => {
			return _c$18() ? (() => {
				var _el$81 = _tmpl$40();
				_$insert(_el$81, _$createComponent(Show, {
					get when() {
						return p.lead;
					},
					get fallback() {
						return _$createComponent(Show, {
							get when() {
								return p.avatar;
							},
							get fallback() {
								return _$createComponent(Icon, { get name() {
									return p.icon;
								} });
							},
							children: (a) => _$createComponent(Avatar, {
								get name() {
									return a().name;
								},
								get src() {
									return a().src;
								},
								size: "sm",
								decorative: true
							})
						});
					},
					get children() {
						return p.lead;
					}
				}));
				return _el$81;
			})() : void 0;
		};
	})(), _el$76);
	_$insert(_el$74, _$createComponent(Show, {
		get when() {
			return p.tone;
		},
		children: (t) => (() => {
			var _el$82 = _tmpl$41();
			_$effect(() => _$readShallow(["sp-dot", DOT[t()]]), (_v$, _$p) => {
				_$className(_el$82, _v$, _$p);
			});
			return _el$82;
		})()
	}), _el$77);
	_$insert(_el$78, () => {
		return p.label;
	});
	_$insert(_el$77, (() => {
		var _c$19 = _$memo(() => {
			return !!p.sub;
		});
		return () => {
			return _c$19() ? (() => {
				var _el$83 = _tmpl$42();
				_$insert(_el$83, () => {
					return p.sub;
				});
				return _el$83;
			})() : void 0;
		};
	})(), null);
	_$insert(_el$74, (() => {
		var _c$20 = _$memo(() => {
			return !!(p.end || p.menu?.length);
		});
		return () => {
			return _c$20() ? (() => {
				var _el$84 = _tmpl$43();
				var _el$85 = _el$84.firstChild;
				var _el$86 = _el$85.nextSibling;
				_el$84._$$click = (ev) => ev.stopPropagation();
				_$insert(_el$84, () => {
					return p.end;
				}, _el$85);
				_$insert(_el$84, (() => {
					var _c$21 = _$memo(() => {
						return !!p.menu?.length;
					});
					return () => {
						return _c$21() ? _$createComponent(Menu, {
							get items() {
								return p.menu;
							},
							get label() {
								return `Actions for ${name()}`;
							}
						}) : void 0;
					};
				})(), _el$86);
				return _el$84;
			})() : void 0;
		};
	})(), _el$79);
	_$effect(() => {
		return {
			e: !!opens(),
			t: p.id,
			a: p.id,
			o: p.pos,
			i: p.setsize,
			n: p.disabled ? "true" : undefined,
			s: p.tabIndex ?? (opens() ? 0 : undefined),
			h: p.selected ? "" : undefined,
			r: p.disabled ? "" : undefined,
			d: p.dim ? "" : undefined
		};
	}, ({ e, t, a, o, i, n, s, h, r, d }, _p$) => {
		e !== _p$?.e && _el$74.classList.toggle("sp-list__row--open", e);
		t !== _p$?.t && _$setAttribute(_el$74, "data-key", t);
		a !== _p$?.a && _$setAttribute(_el$74, "data-row-key", a);
		o !== _p$?.o && _$setAttribute(_el$74, "aria-posinset", o);
		i !== _p$?.i && _$setAttribute(_el$74, "aria-setsize", i);
		n !== _p$?.n && _$setAttribute(_el$74, "aria-disabled", n);
		s !== _p$?.s && _$setAttribute(_el$74, "tabindex", s);
		h !== _p$?.h && _$setAttribute(_el$74, "data-selected", h);
		r !== _p$?.r && _$setAttribute(_el$74, "data-disabled", r);
		d !== _p$?.d && _$setAttribute(_el$74, "data-dim", d);
	});
	return _el$74;
});
export const Rows = def("sparrow.rows@1", (p) => {
	const items = createMemo(() => itemsOf(p.items, (r) => r.group ?? ""));
	const eng = listEngine({
		items,
		key: (r) => r.id,
		text: (r) => typeof r.label === "string" ? r.label : r.text ?? "",
		virtual: () => p.virtual ?? p.items.length > VIRTUAL_FROM,
		selectable: () => !!p.onSelect,
		selected: () => p.selected,
		onSelect: (ks) => p.onSelect?.(ks),
		open: (r) => {
			if (!r.onOpen || r.disabled) return false;
			r.onOpen();
			return true;
		},
		opens: (r) => !!r.onOpen && !r.disabled
	});
	const draw = (row, key) => _$createComponent(ListRow, _$mergeProps(() => {
		return row();
	}, {
		get selectable() {
			return !!p.onSelect;
		},
		get selected() {
			return eng.keys.isSelected(key);
		},
		onSelectChange: () => eng.keys.toggle(key),
		get pos() {
			return eng.entry(key)?.pos;
		},
		get setsize() {
			return eng.count();
		},
		get tabIndex() {
			return eng.keys.tabIndex(key);
		},
		onPress: (e) => eng.keys.press(key, e)
	}));
	return _$memo(() => {
		return _$memo(() => {
			return !p.error;
		})() ? _$memo(() => {
			return _$memo(() => {
				return !p.loading;
			})() ? _$memo(() => {
				return _$memo(() => {
					return p.items.length > 0;
				})() ? _$createComponent(ListLayout, {
					eng,
					part: "rows",
					get label() {
						return p.label;
					},
					get plain() {
						return p.plain;
					},
					get height() {
						return p.height;
					},
					draw
				}) : p.empty;
			}) : _$createComponent(ListLoading, { get plain() {
				return p.plain;
			} });
		}) : _$createComponent(ListFailed, { get error() {
			return p.error;
		} });
	});
});
/** The kit's rows under the name other kits give them. */
export const RowList = Rows;
// ---------- property list ----------
export const Props = def("sparrow.props@1", (p) => (() => {
	var _el$87 = _tmpl$44();
	_$insert(_el$87, _$createComponent(For, {
		get each() {
			return p.items;
		},
		children: (item) => (() => {
			var _el$88 = _tmpl$45();
			var _el$89 = _el$88.firstChild;
			var _el$90 = _el$89.nextSibling;
			var _el$91 = _el$90.firstChild;
			var _el$92 = _el$91.nextSibling;
			var _el$93 = _el$92.nextSibling;
			_$insert(_el$89, () => {
				return item.label;
			});
			_$insert(_el$91, () => {
				return item.value;
			});
			_$insert(_el$90, (() => {
				var _c$22 = _$memo(() => {
					return item.copy !== undefined;
				});
				return () => {
					return _c$22() ? _$createComponent(IconButton, {
						icon: "copy",
						size: "sm",
						get label() {
							return `Copy ${typeof item.label === "string" ? item.label : ""}`.trim();
						},
						onClick: () => void copyText(item.copy)
					}) : void 0;
				};
			})(), _el$92);
			_$insert(_el$90, (() => {
				var _c$23 = _$memo(() => {
					return !!item.help;
				});
				return () => {
					return _c$23() ? (() => {
						var _el$94 = _tmpl$46();
						_$insert(_el$94, () => {
							return item.help;
						});
						return _el$94;
					})() : void 0;
				};
			})(), _el$93);
			_$effect(() => !item.mono, (_v$) => {
				_el$90.classList.toggle("sp-props__plain", _v$);
			});
			return _el$88;
		})()
	}));
	_$effect(() => {
		return {
			e: !!p.stacked,
			t: p.label
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _el$87.classList.toggle("sp-props--stacked", e);
		t !== _p$?.t && _$setAttribute(_el$87, "aria-label", t);
	});
	return _el$87;
})());
/** The kit's property list under the name other kits give it. */
export const PropertyList = Props;
// ---------- filter bar ----------
export const FilterBar = def("sparrow.filter-bar@1", (p) => {
	const chosen = (key) => p.value[key] ?? [];
	const set = (key, values) => p.onChange({
		...p.value,
		[key]: values
	});
	const flip = (f, v) => {
		const cur = chosen(f.key);
		if (f.single) set(f.key, cur[0] === v ? [] : [v]);
		else set(f.key, cur.includes(v) ? cur.filter((x) => x !== v) : [...cur, v]);
	};
	const labelOf = (f, v) => f.options.find((o) => o.value === v)?.label ?? v;
	const active = () => p.filters.filter((f) => chosen(f.key).length > 0);
	var _el$95 = _tmpl$47();
	var _el$96 = _el$95.firstChild;
	var _el$97 = _el$96.firstChild;
	var _el$98 = _el$97.nextSibling;
	var _el$99 = _el$98.nextSibling;
	_$insert(_el$96, _$createComponent(Show, {
		get when() {
			return p.search;
		},
		children: (s) => _$createComponent(SearchField, {
			get value() {
				return s().value;
			},
			get onChange() {
				return s().onChange;
			},
			get label() {
				return s().placeholder ?? "Search";
			},
			get placeholder() {
				return s().placeholder;
			}
		})
	}), _el$97);
	_$insert(_el$96, _$createComponent(For, {
		get each() {
			return p.filters;
		},
		children: (f) => _$createComponent(Popover, {
			get title() {
				return f.label;
			},
			trigger: (t) => (() => {
				var _el$101 = _tmpl$49();
				var _el$102 = _el$101.firstChild;
				var _el$103 = _el$102.nextSibling;
				var _el$104 = _el$103.nextSibling;
				_$spread(_el$101, [t, {
					type: "button",
					class: "sp-btn sp-btn--sm sp-filter-bar__pick",
					get "data-on"() {
						return chosen(f.key).length ? "" : undefined;
					}
				}], true);
				_$insert(_el$101, _$createComponent(Icon, {
					name: "filter",
					size: "sm"
				}), _el$102);
				_$insert(_el$101, () => {
					return f.label;
				}, _el$103);
				_$insert(_el$101, (() => {
					var _c$26 = _$memo(() => {
						return !!chosen(f.key).length;
					});
					return () => {
						return _c$26() ? _$createComponent(Count, { get value() {
							return chosen(f.key).length;
						} }) : void 0;
					};
				})(), _el$104);
				return _el$101;
			})(),
			get children() {
				var _el$100 = _tmpl$48();
				_$insert(_el$100, _$createComponent(For, {
					get each() {
						return f.options;
					},
					children: (o) => _$createComponent(Checkbox, {
						get label() {
							return o.label ?? o.value;
						},
						get checked() {
							return chosen(f.key).includes(o.value);
						},
						get disabled() {
							return o.disabled;
						},
						onChange: () => flip(f, o.value)
					})
				}));
				_$effect(() => f.label, (_v$) => {
					_$setAttribute(_el$100, "aria-label", _v$);
				});
				return _el$100;
			}
		})
	}), _el$98);
	_$insert(_el$96, (() => {
		var _c$24 = _$memo(() => {
			return !!p.end;
		});
		return () => {
			return _c$24() ? (() => {
				var _el$105 = _tmpl$50();
				_$insert(_el$105, () => {
					return p.end;
				});
				return _el$105;
			})() : void 0;
		};
	})(), _el$99);
	_$insert(_el$95, (() => {
		var _c$25 = _$memo(() => {
			return !!active().length;
		});
		return () => {
			return _c$25() ? (() => {
				var _el$106 = _tmpl$51();
				var _el$107 = _el$106.firstChild;
				var _el$108 = _el$107.nextSibling;
				_$insert(_el$106, _$createComponent(For, {
					get each() {
						return active();
					},
					children: (f) => _$createComponent(For, {
						get each() {
							return chosen(f.key);
						},
						children: (v) => (() => {
							var _el$109 = _tmpl$52();
							var _el$110 = _el$109.firstChild;
							var _el$111 = _el$110.firstChild;
							var _el$112 = _el$110.nextSibling;
							var _el$113 = _el$112.nextSibling;
							_$insert(_el$110, () => {
								return f.label;
							}, _el$111);
							_$insert(_el$109, () => {
								return labelOf(f, v);
							}, _el$113);
							_el$113._$$click = () => flip(f, v);
							_$insert(_el$113, _$createComponent(Icon, {
								name: "x",
								size: "sm"
							}));
							_$effect(() => `Remove ${f.label}: ${labelOf(f, v)}`, (_v$) => {
								_$setAttribute(_el$113, "aria-label", _v$);
							});
							return _el$109;
						})()
					})
				}), _el$107);
				_$insert(_el$106, _$createComponent(Button, {
					size: "sm",
					variant: "ghost",
					onClick: () => p.onChange({}),
					children: "Clear all"
				}), _el$108);
				return _el$106;
			})() : void 0;
		};
	})(), null);
	return _el$95;
});
// ---------- selection bar ----------
export const SelectionBar = def("sparrow.selection-bar@1", (p) => _$memo(() => {
	return _$memo(() => {
		return p.count > 0;
	})() ? (() => {
		var _el$114 = _tmpl$54();
		_$insert(_el$114, _$createComponent(Toolbar, {
			class: "sp-selection-bar__inner",
			"aria-label": "Selection",
			get children() {
				return [
					(() => {
						var _el$115 = _tmpl$53();
						var _el$116 = _el$115.firstChild;
						var _el$117 = _el$116.nextSibling;
						_$insert(_el$115, () => {
							return p.count;
						}, _el$116);
						_$insert(_el$115, (() => {
							var _c$27 = _$memo(() => {
								return !!p.noun;
							});
							return () => {
								return _c$27() ? `${p.noun(p.count)} selected` : "selected";
							};
						})(), _el$117);
						return _el$115;
					})(),
					_$createComponent(For, {
						get each() {
							return ordered(p.actions);
						},
						children: (a) => _$createComponent(ToolbarButton, {
							get "class"() {
								return ["sp-btn sp-btn--sm", { "sp-btn--danger": !!a.danger }];
							},
							get disabled() {
								return a.disabled;
							},
							onClick: () => a.run(),
							get children() {
								return [_$createComponent(Show, {
									get when() {
										return a.icon;
									},
									children: (n) => _$createComponent(Icon, {
										get name() {
											return n();
										},
										size: "sm"
									})
								}), _$memo(() => {
									return a.label;
								})];
							}
						})
					}),
					_$createComponent(ToolbarButton, {
						class: "sp-icon-btn sp-icon-btn--sm sp-selection-bar__clear",
						"aria-label": "Clear the selection",
						onClick: () => p.onClear(),
						get children() {
							return _$createComponent(Icon, {
								name: "x",
								size: "sm"
							});
						}
					})
				];
			}
		}));
		return _el$114;
	})() : void 0;
}));
export const Tree = def("sparrow.tree@1", (p) => {
	const byId = createMemo(() => {
		const m = new Map();
		const walk = (ns) => ns.forEach((n) => (m.set(n.id, n), n.children && walk(n.children)));
		walk(p.items);
		return m;
	});
	// A node's actions are the tree's context menu where the node is (spec/ui.md 3.4).
	const nodeMenu = (target) => {
		const id = target.closest("[data-slot=\"tree-item\"]")?.dataset.value;
		const node = id ? byId().get(id) : undefined;
		return node && p.menu ? p.menu(node) : [];
	};
	const rowContent = (n) => _$createComponent(TreeItemLabel, {
		class: "sp-tree__row",
		get children() {
			return [
				_$createComponent(Show, {
					get when() {
						return n.children !== undefined;
					},
					get fallback() {
						return _tmpl$57();
					},
					get children() {
						return _$createComponent(TreeItemIndicator, {
							class: "sp-tree__indicator",
							get children() {
								return _$createComponent(Icon, {
									name: "chevron-right",
									size: "sm"
								});
							}
						});
					}
				}),
				_$createComponent(Show, {
					get when() {
						return n.icon;
					},
					children: (i) => _$createComponent(Icon, {
						get name() {
							return i();
						},
						size: "sm"
					})
				}),
				_$createComponent(Show, {
					get when() {
						return n.tone;
					},
					children: (t) => (() => {
						var _el$121 = _tmpl$41();
						_$effect(() => _$readShallow(["sp-dot", DOT[t()]]), (_v$, _$p) => {
							_$className(_el$121, _v$, _$p);
						});
						return _el$121;
					})()
				}),
				(() => {
					var _el$118 = _tmpl$55();
					_$insert(_el$118, () => {
						return n.label;
					});
					return _el$118;
				})(),
				_$createComponent(Show, {
					get when() {
						return n.meta;
					},
					get children() {
						var _el$119 = _tmpl$56();
						_$insert(_el$119, () => {
							return n.meta;
						});
						return _el$119;
					}
				})
			];
		}
	});
	function Nodes(q) {
		return _$createComponent(For, {
			get each() {
				return q.nodes;
			},
			children: (n) => _$createComponent(TreeItem, {
				class: "sp-tree__item",
				get value() {
					return n.id;
				},
				get label() {
					return n.label;
				},
				get disabled() {
					return n.disabled;
				},
				get branch() {
					return n.children !== undefined;
				},
				get "data-value"() {
					return n.id;
				},
				get children() {
					return [_$memo(() => {
						return rowContent(n);
					}), _$createComponent(Show, {
						get when() {
							return n.children?.length;
						},
						get children() {
							return _$createComponent(TreeGroup, {
								class: "sp-tree__group",
								get children() {
									return _$createComponent(Nodes, { get nodes() {
										return n.children;
									} });
								}
							});
						}
					})];
				}
			})
		});
	}
	const data = createMemo(() => {
		const conv = (ns) => ns.map((n) => ({
			value: n.id,
			label: n.label,
			disabled: n.disabled,
			children: n.children && conv(n.children)
		}));
		return conv(p.items);
	});
	// A long tree draws only the open nodes in view, flat, each placed at its row (spec/ui.md 3.5). The tree needs
	// to know which branches are open to list them, so it keeps them itself while the caller does not.
	const ownOpen = cell(untrack(() => p.expanded ?? []));
	const expanded = () => p.expanded ?? ownOpen.get();
	const flat = createMemo(() => visibleTreeRows(data(), expanded()));
	const virtual = () => p.virtual ?? flat().length > VIRTUAL_FROM;
	const win = windowed(() => flat().length, {
		size: 32,
		on: virtual
	});
	const [anchor, setAnchor] = createSignal(undefined);
	const [box, setBox] = createSignal(undefined);
	createEffect(() => [
		anchor(),
		virtual(),
		box()
	], ([a, on, b]) => {
		if (!a || !on) return;
		const off = win.attach(b, a);
		queueMicrotask(() => win.measure(a.querySelector(".sp-tree__row")));
		return off;
	});
	const shown = createMemo(() => {
		const r = win.range();
		return flat().slice(r.start, r.end);
	});
	const tree = () => _$createComponent(TreeRoot, {
		class: "sp-tree",
		"data-part": "tree",
		get "data-virtual"() {
			return virtual() ? "" : undefined;
		},
		get "aria-label"() {
			return p.label;
		},
		get items() {
			return data();
		},
		get value() {
			return _$memo(() => {
				return p.selected === undefined;
			})() ? undefined : p.selected;
		},
		onValueChange: (v) => p.onSelect?.(v),
		get expanded() {
			return _$memo(() => {
				return !!virtual();
			})() ? expanded() : p.expanded;
		},
		onExpandedChange: (ids) => {
			ownOpen.set(ids);
			p.onExpandedChange?.(ids);
		},
		get current() {
			return p.current;
		},
		get onAction() {
			return p.onOpen ? (id) => p.onOpen(id) : undefined;
		},
		get loadChildren() {
			return p.onLoad ? (id) => p.onLoad(id) : undefined;
		},
		onHighlight: (_v, d) => {
			if (virtual()) win.reveal(d.index);
		},
		get style() {
			return _$memo(() => {
				return !!virtual();
			})() ? { height: `${win.offsets()[flat().length] ?? 0}px` } : undefined;
		},
		ref: (el) => {
			itemMenu(nodeMenu)(el);
			setAnchor(el);
		},
		get children() {
			return _$memo(() => {
				return _$memo(() => {
					return !!virtual();
				})() ? _$createComponent(For, {
					get each() {
						return shown();
					},
					keyed: (r) => r.item.value,
					children: (r) => {
						const node = () => byId().get(r().item.value);
						return _$createComponent(Show, {
							get when() {
								return node();
							},
							children: (n) => _$createComponent(TreeItem, {
								class: "sp-tree__item",
								get value() {
									return n().id;
								},
								get label() {
									return n().label;
								},
								get disabled() {
									return n().disabled;
								},
								get branch() {
									return n().children !== undefined;
								},
								get "data-value"() {
									return n().id;
								},
								get style() {
									return { top: `${win.offsets()[r().index] ?? 0}px` };
								},
								get children() {
									return rowContent(n());
								}
							})
						});
					}
				}) : _$createComponent(Nodes, { get nodes() {
					return p.items;
				} });
			});
		}
	});
	return _$memo(() => {
		return _$memo(() => {
			return !!(p.height && virtual());
		})() ? (() => {
			var _el$122 = _tmpl$58();
			_$ref(() => {
				return (el) => setBox(el);
			}, _el$122);
			_$insert(_el$122, tree);
			_$effect(() => p.height, (_v$) => {
				_$setStyleProperty(_el$122, "height", _v$);
			});
			return _el$122;
		})() : tree();
	});
});
_$delegateEvents([
	"keydown",
	"focusin",
	"click",
	"pointerdown",
	"dblclick"
]);
