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
var _tmpl$ = /* @__PURE__ */ _$template(`<thead><tr><!><!><!><!>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<th class=sp-table__drag aria-label=Order>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<th class=sp-table__check>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<th>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<button type=button class=sp-table__sort><!><!>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<th class=sp-actions aria-label=Actions>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<tr><!><!><!><!>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<td class=sp-table__drag><button type=button class=sp-table__grip draggable=true aria-label="Move row (arrow keys)"title="Drag to reorder">`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<td class=sp-table__check>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<td>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<td class=sp-actions>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<table class=sp-table data-part=table><tbody><!><!><!>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<tr class=sp-table__spacer aria-hidden=true><td>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<tr class=sp-table__group><th scope=colgroup>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<div class="sp-list sp-table-list"data-part=table data-layout=list role=list><!><!><!>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<div class=sp-list__spacer aria-hidden=true>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<div class=sp-list__row role=listitem><div class=sp-list__text><div class=sp-list__name></div></div><!>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<div class=sp-list__group role=presentation>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<span class=sp-list__check>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class="sp-list__sub sp-table-list__sub">`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<span class=sp-table-list__cell>`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<div class=sp-list__actions><!><!>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<div class=sp-table-box__empty>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<div class=sp-table-scroll>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<section class=sp-table-box data-part=data-table><div class=sp-table-box__head><!><!></div><!><!>`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<div class=sp-table-box__tools>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<div class=sp-table-box__note>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<div class=sp-list__row data-part=list-row role=listitem><!><!><div class=sp-list__text><!><!></div><!>`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<button type=button class="sp-list__name sp-list__open">`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<div class=sp-list__name>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<div class=sp-list__sub>`);
var _tmpl$33 = /* @__PURE__ */ _$template(`<div class=sp-list data-part=rows role=list>`);
var _tmpl$34 = /* @__PURE__ */ _$template(`<dl class=sp-props data-part=props>`);
var _tmpl$35 = /* @__PURE__ */ _$template(`<div class=sp-props__item><dt></dt><dd><span class=sp-props__value></span><!><!>`);
var _tmpl$36 = /* @__PURE__ */ _$template(`<span class=sp-props__help>`);
var _tmpl$37 = /* @__PURE__ */ _$template(`<div class=sp-filter-bar data-part=filter-bar><div class=sp-filter-bar__row><!><!><!>`);
var _tmpl$38 = /* @__PURE__ */ _$template(`<div class=sp-filter-bar__options role=group>`);
var _tmpl$39 = /* @__PURE__ */ _$template(`<button><!><!><!>`);
var _tmpl$40 = /* @__PURE__ */ _$template(`<div class=sp-filter-bar__end>`);
var _tmpl$41 = /* @__PURE__ */ _$template(`<div class=sp-filter-bar__chips aria-label="Filters on"><!><!>`);
var _tmpl$42 = /* @__PURE__ */ _$template(`<span class="sp-chip sp-filter-bar__chip"><span class=sp-filter-bar__key>:</span> <button type=button class=sp-chip__remove>`);
var _tmpl$43 = /* @__PURE__ */ _$template(`<span class=sp-selection-bar__count aria-live=polite> <!>`);
var _tmpl$44 = /* @__PURE__ */ _$template(`<div class=sp-selection-bar data-part=selection-bar>`);
var _tmpl$45 = /* @__PURE__ */ _$template(`<span class=sp-tree__label>`);
var _tmpl$46 = /* @__PURE__ */ _$template(`<span class=sp-tree__meta>`);
var _tmpl$47 = /* @__PURE__ */ _$template(`<span class=sp-tree__spacer>`);
/// <reference lib="dom" />
// Data (spec/ui.md section 3): the table, lists of rows, property lists, the filter and selection bars and the tree.
// The table is the one table of the kit: sorting, selection, reordering, a head with search and filters, group
// rows, a row menu, virtual rows for long tables, and a list layout on a phone.
import { For, Show, createMemo, createSignal } from "solid-js";
import { Toolbar, ToolbarButton } from "@ui-sdk/solid/toolbar";
import { Tree as TreeRoot, TreeGroup, TreeItem, TreeItemIndicator, TreeItemLabel } from "@ui-sdk/solid/tree";
import { cell } from "./cell.js";
import { Checkbox, SearchField } from "./controls.js";
import { def } from "./def.js";
import { Button, DOT, Icon, IconButton, Menu, Value, textOf } from "./kit.js";
import { ordered, PointMenu, Popover } from "./overlays.js";
import { phone } from "./phone.js";
import { Avatar, Count } from "./primitives.js";
import { root } from "./root.js";
import { windowed } from "./virtual.js";
// ---------- helpers ----------
const compare = (a, b) => {
	if (a === b) return 0;
	if (a === undefined || a === null) return 1;
	if (b === undefined || b === null) return -1;
	if (a instanceof Date && b instanceof Date) return a.getTime() - b.getTime();
	if (typeof a === "number" && typeof b === "number") return a - b;
	if (typeof a === "boolean" && typeof b === "boolean") return Number(a) - Number(b);
	return String(a).localeCompare(String(b), undefined, { numeric: true });
};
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
/** A table past this many rows draws only those in view, unless told otherwise. */
export const VIRTUAL_FROM = 200;
// ---------- table ----------
export const Table = def("sparrow.table@1", (p) => {
	const ownSort = cell(undefined);
	const sort = () => p.sort ?? ownSort.get();
	const cellOf = (col, row) => col.value ? col.value(row) : row?.[col.key];
	const rows = createMemo(() => {
		const s = sort();
		if (!s || p.onSort) return p.rows;
		const col = p.columns.find((c) => c.key === s.key);
		if (!col) return p.rows;
		const out = [...p.rows].sort((a, b) => compare(cellOf(col, a), cellOf(col, b)));
		return s.dir === "desc" ? out.reverse() : out;
	});
	const items = createMemo(() => {
		if (!p.group) return rows().map((row) => ({ row }));
		const out = [];
		for (const run of groupRuns(rows(), p.group)) {
			if (run.group) out.push({ group: run.group });
			for (const row of run.rows) out.push({ row });
		}
		return out;
	});
	const selected = createMemo(() => new Set(p.selected ?? []));
	const toggle = (k) => {
		const next = new Set(selected());
		if (next.has(k)) next.delete(k);
		else next.add(k);
		p.onSelect?.([...next]);
	};
	const allOn = () => p.rows.length > 0 && p.rows.every((r) => selected().has(p.key(r)));
	const sortBy = (key) => {
		const s = sort();
		// Ascending, descending, then back to the rows' own order.
		const next = s?.key !== key ? {
			key,
			dir: "asc"
		} : s.dir === "asc" ? {
			key,
			dir: "desc"
		} : undefined;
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
	// The row menu also opens on a right-click, a long press or Shift+F10 on the row.
	const [menuAt, setMenuAt] = createSignal();
	const openMenuAt = (row, x, y, back) => {
		const list = p.menu?.(row) ?? [];
		if (list.length) setMenuAt({
			x,
			y,
			items: list,
			back
		});
	};
	const virtual = () => p.virtual ?? p.rows.length > VIRTUAL_FROM;
	const win = windowed(() => items().length, { on: virtual });
	const shown = createMemo(() => {
		const r = win.range();
		return items().slice(r.start, r.end);
	});
	const span = () => p.columns.length + (reorderable() ? 1 : 0) + (p.onSelect ? 1 : 0) + (p.menu ? 1 : 0);
	const asList = () => phone() && p.phone !== "table";
	const chrome = () => !!(p.search || p.tools || p.note);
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
					return textOf(cellOf(col, row));
				},
				children: (spec) => _$createComponent(Value, {
					get spec() {
						return spec();
					},
					get value() {
						return cellOf(col, row);
					}
				})
			});
		},
		children: (render) => _$memo(() => {
			return render()(row);
		})
	});
	const head = () => (() => {
		var _el$ = _tmpl$();
		var _el$2 = _el$.firstChild;
		var _el$3 = _el$2.firstChild;
		var _el$4 = _el$3.nextSibling;
		var _el$5 = _el$4.nextSibling;
		var _el$6 = _el$5.nextSibling;
		_$insert(_el$2, (() => {
			var _c$ = _$memo(() => {
				return !!reorderable();
			});
			return () => {
				return _c$() ? _tmpl$2() : void 0;
			};
		})(), _el$3);
		_$insert(_el$2, (() => {
			var _c$2 = _$memo(() => {
				return !!p.onSelect;
			});
			return () => {
				return _c$2() ? (() => {
					var _el$8 = _tmpl$3();
					_$insert(_el$8, _$createComponent(Checkbox, {
						ariaLabel: "Select all",
						get checked() {
							return _$memo(() => {
								return !!allOn();
							})() ? true : selected().size ? "mixed" : false;
						},
						onChange: () => p.onSelect?.(allOn() ? [] : p.rows.map((r) => p.key(r)))
					}));
					return _el$8;
				})() : void 0;
			};
		})(), _el$4);
		_$insert(_el$2, _$createComponent(For, {
			get each() {
				return p.columns;
			},
			children: (col) => (() => {
				var _el$9 = _tmpl$4();
				_$insert(_el$9, (() => {
					var _c$4 = _$memo(() => {
						return !!col.sortable;
					});
					return () => {
						return _c$4() ? (() => {
							var _el$10 = _tmpl$5();
							var _el$11 = _el$10.firstChild;
							var _el$12 = _el$11.nextSibling;
							_el$10._$$click = () => sortBy(col.key);
							_$insert(_el$10, () => {
								return col.title;
							}, _el$11);
							_$insert(_el$10, (() => {
								var _c$5 = _$memo(() => {
									return sort()?.key === col.key;
								});
								return () => {
									return _c$5() ? _$createComponent(Icon, {
										get name() {
											return sort().dir === "asc" ? "arrow-up" : "arrow-down";
										},
										size: "sm"
									}) : void 0;
								};
							})(), _el$12);
							return _el$10;
						})() : col.title;
					};
				})());
				_$effect(() => {
					return {
						e: _$readShallow(col.width ? { width: col.width } : undefined),
						t: !!(col.align === "end"),
						a: sort()?.key === col.key ? sort().dir === "asc" ? "ascending" : "descending" : undefined
					};
				}, ({ e, t, a }, _p$) => {
					_$style(_el$9, e, _p$?.e);
					t !== _p$?.t && _el$9.classList.toggle("sp-table__end", t);
					a !== _p$?.a && _$setAttribute(_el$9, "aria-sort", a);
				});
				return _el$9;
			})()
		}), _el$5);
		_$insert(_el$2, (() => {
			var _c$3 = _$memo(() => {
				return !!p.menu;
			});
			return () => {
				return _c$3() ? _tmpl$6() : void 0;
			};
		})(), _el$6);
		_$effect(() => p.head === false, (_v$) => {
			_$setAttribute(_el$, "hidden", _v$);
		});
		return _el$;
	})();
	const rowEl = (row) => {
		const key = () => p.key(row());
		var _el$14 = _tmpl$7();
		var _el$15 = _el$14.firstChild;
		var _el$16 = _el$15.nextSibling;
		var _el$17 = _el$16.nextSibling;
		var _el$18 = _el$17.nextSibling;
		_el$14.addEventListener("drop", (ev) => {
			ev.preventDefault();
			const from = dragging.peek();
			const at = dropAt.peek();
			endDrag();
			if (from && at) moveTo(from, at.key, at.after);
		});
		_el$14.addEventListener("dragover", (ev) => {
			const from = dragging.peek();
			if (!from) return;
			ev.preventDefault();
			const box = ev.currentTarget.getBoundingClientRect();
			const at = {
				key: key(),
				after: ev.clientY > box.top + box.height / 2
			};
			const cur = dropAt.peek();
			if (cur?.key !== at.key || cur.after !== at.after) dropAt.set(at);
		});
		_el$14._$$keydown = (ev) => {
			if (!p.menu || !(ev.key === "ContextMenu" || ev.shiftKey && ev.key === "F10")) return;
			ev.preventDefault();
			const box = ev.target.getBoundingClientRect();
			openMenuAt(row(), box.left + 12, box.bottom - 4, ev.target);
		};
		_el$14._$$contextmenu = (ev) => {
			if (!p.menu || ev.target.closest("input, textarea, [contenteditable]")) return;
			ev.preventDefault();
			openMenuAt(row(), ev.clientX, ev.clientY, ev.currentTarget.querySelector(".sp-actions button"));
		};
		_el$14._$$click = () => p.onOpen?.(row());
		_$insert(_el$14, (() => {
			var _c$6 = _$memo(() => {
				return !!reorderable();
			});
			return () => {
				return _c$6() ? (() => {
					var _el$19 = _tmpl$8();
					var _el$20 = _el$19.firstChild;
					_el$19._$$click = (ev) => ev.stopPropagation();
					_el$20.addEventListener("dragend", endDrag);
					_el$20.addEventListener("dragstart", (ev) => {
						dragging.set(key());
						if (ev.dataTransfer) {
							ev.dataTransfer.effectAllowed = "move";
							ev.dataTransfer.setData("text/plain", key());
							const tr = ev.currentTarget.closest("tr");
							if (tr) ev.dataTransfer.setDragImage(tr, 16, 16);
						}
					});
					_el$20._$$keydown = (ev) => onHandleKey(ev, key());
					_$insert(_el$20, _$createComponent(Icon, {
						name: "grip",
						size: "sm"
					}));
					return _el$19;
				})() : void 0;
			};
		})(), _el$15);
		_$insert(_el$14, (() => {
			var _c$7 = _$memo(() => {
				return !!p.onSelect;
			});
			return () => {
				return _c$7() ? (() => {
					var _el$21 = _tmpl$9();
					_el$21._$$click = (ev) => ev.stopPropagation();
					_$insert(_el$21, _$createComponent(Checkbox, {
						ariaLabel: "Select row",
						get checked() {
							return selected().has(key());
						},
						onChange: () => toggle(key())
					}));
					return _el$21;
				})() : void 0;
			};
		})(), _el$16);
		_$insert(_el$14, _$createComponent(For, {
			get each() {
				return p.columns;
			},
			children: (col) => (() => {
				var _el$22 = _tmpl$10();
				_$insert(_el$22, () => {
					return cellContent(col, row());
				});
				_$effect(() => !!(col.align === "end"), (_v$) => {
					_el$22.classList.toggle("sp-table__end", _v$);
				});
				return _el$22;
			})()
		}), _el$17);
		_$insert(_el$14, _$createComponent(Show, {
			get when() {
				return p.menu;
			},
			children: (menu) => (() => {
				var _el$23 = _tmpl$11();
				_el$23._$$click = (ev) => ev.stopPropagation();
				_$insert(_el$23, _$createComponent(Menu, {
					get items() {
						return menu()(row());
					},
					label: "Row actions"
				}));
				return _el$23;
			})()
		}), _el$18);
		_$effect(() => {
			return {
				e: key(),
				t: selected().has(key()) ? "" : undefined,
				a: p.dim?.(row()) ? "" : undefined,
				o: dragging.get() === key() ? "" : undefined,
				i: !!p.onOpen,
				n: !!selected().has(key()),
				s: !!(dragging.get() === key()),
				h: !!(dropAt.get()?.key === key() && !dropAt.get().after),
				r: !!(dropAt.get()?.key === key() && dropAt.get().after)
			};
		}, ({ e, t, a, o, i, n, s, h, r }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$14, "data-key", e);
			t !== _p$?.t && _$setAttribute(_el$14, "data-selected", t);
			a !== _p$?.a && _$setAttribute(_el$14, "data-dim", a);
			o !== _p$?.o && _$setAttribute(_el$14, "data-dragging", o);
			i !== _p$?.i && _el$14.classList.toggle("sp-table__row--open", i);
			n !== _p$?.n && _el$14.classList.toggle("sp-table__row--selected", n);
			s !== _p$?.s && _el$14.classList.toggle("sp-table__row--dragging", s);
			h !== _p$?.h && _el$14.classList.toggle("sp-table__row--drop-before", h);
			r !== _p$?.r && _el$14.classList.toggle("sp-table__row--drop-after", r);
		});
		return _el$14;
	};
	const table = () => (() => {
		var _el$24 = _tmpl$12();
		var _el$25 = _el$24.firstChild;
		var _el$26 = _el$25.firstChild;
		var _el$27 = _el$26.nextSibling;
		var _el$28 = _el$27.nextSibling;
		_$insert(_el$24, head, _el$25);
		var _ref$ = body;
		typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
			return _ref$;
		}, _el$25) : body = _el$25;
		_$insert(_el$25, (() => {
			var _c$8 = _$memo(() => {
				return win.range().before > 0;
			});
			return () => {
				return _c$8() ? (() => {
					var _el$29 = _tmpl$13();
					var _el$30 = _el$29.firstChild;
					_$effect(() => {
						return {
							e: span(),
							t: `${win.range().before}px`
						};
					}, ({ e, t }, _p$) => {
						e !== _p$?.e && _$setAttribute(_el$30, "colspan", e);
						t !== _p$?.t && _$setStyleProperty(_el$30, "height", t);
					});
					return _el$29;
				})() : void 0;
			};
		})(), _el$26);
		_$insert(_el$25, _$createComponent(For, {
			get each() {
				return shown();
			},
			keyed: (it) => it.row !== undefined ? `r:${p.key(it.row)}` : `g:${it.group}`,
			children: (it) => _$createComponent(Show, {
				get when() {
					return it().row !== undefined;
				},
				get fallback() {
					var _el$31 = _tmpl$14();
					var _el$32 = _el$31.firstChild;
					_$insert(_el$32, () => {
						return it().group;
					});
					_$effect(() => span(), (_v$) => {
						_$setAttribute(_el$32, "colspan", _v$);
					});
					return _el$31;
				},
				get children() {
					return rowEl(() => it().row);
				}
			})
		}), _el$27);
		_$insert(_el$25, (() => {
			var _c$9 = _$memo(() => {
				return win.range().after > 0;
			});
			return () => {
				return _c$9() ? (() => {
					var _el$33 = _tmpl$13();
					var _el$34 = _el$33.firstChild;
					_$effect(() => {
						return {
							e: span(),
							t: `${win.range().after}px`
						};
					}, ({ e, t }, _p$) => {
						e !== _p$?.e && _$setAttribute(_el$34, "colspan", e);
						t !== _p$?.t && _$setStyleProperty(_el$34, "height", t);
					});
					return _el$33;
				})() : void 0;
			};
		})(), _el$28);
		_$effect(() => {
			return {
				e: virtual() ? "" : undefined,
				t: chrome() ? undefined : p.label
			};
		}, ({ e, t }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$24, "data-virtual", e);
			t !== _p$?.t && _$setAttribute(_el$24, "aria-label", t);
		});
		return _el$24;
	})();
	// On a phone: the first column is the row's title, the others are under it, and an end-aligned last column sits
	// at the row's end.
	const list = () => {
		const first = () => p.columns[0];
		const last = () => p.columns.length > 1 && p.columns[p.columns.length - 1].align === "end" ? p.columns[p.columns.length - 1] : undefined;
		const rest = () => p.columns.slice(1).filter((c) => c !== last());
		var _el$35 = _tmpl$15();
		var _el$36 = _el$35.firstChild;
		var _el$37 = _el$36.nextSibling;
		var _el$38 = _el$37.nextSibling;
		_$insert(_el$35, (() => {
			var _c$10 = _$memo(() => {
				return win.range().before > 0;
			});
			return () => {
				return _c$10() ? (() => {
					var _el$39 = _tmpl$16();
					_$effect(() => `${win.range().before}px`, (_v$) => {
						_$setStyleProperty(_el$39, "height", _v$);
					});
					return _el$39;
				})() : void 0;
			};
		})(), _el$36);
		_$insert(_el$35, _$createComponent(For, {
			get each() {
				return shown();
			},
			keyed: (it) => it.row !== undefined ? `r:${p.key(it.row)}` : `g:${it.group}`,
			children: (it) => _$memo(() => {
				return _$memo(() => {
					return it().row !== undefined;
				})() ? (() => {
					var _el$40 = _tmpl$17();
					var _el$41 = _el$40.firstChild;
					var _el$42 = _el$41.firstChild;
					var _el$43 = _el$41.nextSibling;
					_el$40._$$click = () => p.onOpen?.(it().row);
					_$insert(_el$40, (() => {
						var _c$12 = _$memo(() => {
							return !!p.onSelect;
						});
						return () => {
							return _c$12() ? (() => {
								var _el$45 = _tmpl$19();
								_el$45._$$click = (ev) => ev.stopPropagation();
								_$insert(_el$45, _$createComponent(Checkbox, {
									ariaLabel: "Select row",
									get checked() {
										return selected().has(p.key(it().row));
									},
									onChange: () => toggle(p.key(it().row))
								}));
								return _el$45;
							})() : void 0;
						};
					})(), _el$41);
					_$insert(_el$42, (() => {
						var _c$13 = _$memo(() => {
							return !!first();
						});
						return () => {
							return _c$13() ? cellContent(first(), it().row) : null;
						};
					})());
					_$insert(_el$41, (() => {
						var _c$14 = _$memo(() => {
							return !!rest().length;
						});
						return () => {
							return _c$14() ? (() => {
								var _el$46 = _tmpl$20();
								_$insert(_el$46, _$createComponent(For, {
									get each() {
										return rest();
									},
									children: (c) => (() => {
										var _el$47 = _tmpl$21();
										_$insert(_el$47, () => {
											return cellContent(c, it().row);
										});
										_$effect(() => c.key, (_v$) => {
											_$setAttribute(_el$47, "data-key", _v$);
										});
										return _el$47;
									})()
								}));
								return _el$46;
							})() : void 0;
						};
					})(), null);
					_$insert(_el$40, (() => {
						var _c$15 = _$memo(() => {
							return !!(last() || p.menu);
						});
						return () => {
							return _c$15() ? (() => {
								var _el$48 = _tmpl$22();
								var _el$49 = _el$48.firstChild;
								var _el$50 = _el$49.nextSibling;
								_el$48._$$click = (ev) => ev.stopPropagation();
								_$insert(_el$48, _$createComponent(Show, {
									get when() {
										return last();
									},
									children: (c) => cellContent(c(), it().row)
								}), _el$49);
								_$insert(_el$48, _$createComponent(Show, {
									get when() {
										return p.menu;
									},
									children: (menu) => _$createComponent(Menu, {
										get items() {
											return menu()(it().row);
										},
										label: "Row actions"
									})
								}), _el$50);
								return _el$48;
							})() : void 0;
						};
					})(), _el$43);
					_$effect(() => {
						return {
							e: !!p.onOpen,
							t: p.key(it().row),
							a: selected().has(p.key(it().row)) ? "" : undefined,
							o: p.dim?.(it().row) ? "" : undefined
						};
					}, ({ e, t, a, o }, _p$) => {
						e !== _p$?.e && _el$40.classList.toggle("sp-list__row--open", e);
						t !== _p$?.t && _$setAttribute(_el$40, "data-key", t);
						a !== _p$?.a && _$setAttribute(_el$40, "data-selected", a);
						o !== _p$?.o && _$setAttribute(_el$40, "data-dim", o);
					});
					return _el$40;
				})() : (() => {
					var _el$44 = _tmpl$18();
					_$insert(_el$44, () => {
						return it().group;
					});
					return _el$44;
				})();
			})
		}), _el$37);
		_$insert(_el$35, (() => {
			var _c$11 = _$memo(() => {
				return win.range().after > 0;
			});
			return () => {
				return _c$11() ? (() => {
					var _el$51 = _tmpl$16();
					_$effect(() => `${win.range().after}px`, (_v$) => {
						_$setStyleProperty(_el$51, "height", _v$);
					});
					return _el$51;
				})() : void 0;
			};
		})(), _el$38);
		_$effect(() => chrome() ? undefined : p.label, (_v$) => {
			_$setAttribute(_el$35, "aria-label", _v$);
		});
		return _el$35;
	};
	const body_ = () => _$memo(() => {
		return _$memo(() => {
			return p.rows.length > 0;
		})() ? _$memo(() => {
			return _$memo(() => {
				return !!virtual();
			})() ? (() => {
				var _el$53 = _tmpl$24();
				_el$53.addEventListener("scroll", () => win.onScroll());
				_$ref(() => {
					return (el) => {
						win.attach(el);
						queueMicrotask(() => win.measure(el.querySelector("tbody tr:not(.sp-table__spacer), .sp-list__row") ?? undefined));
					};
				}, _el$53);
				_$insert(_el$53, (() => {
					var _c$16 = _$memo(() => {
						return !!asList();
					});
					return () => {
						return _c$16() ? list() : table();
					};
				})());
				_$effect(() => {
					return {
						e: asList() ? "list" : undefined,
						t: p.height ?? "480px"
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$53, "data-layout", e);
					t !== _p$?.t && _$setStyleProperty(_el$53, "height", t);
				});
				return _el$53;
			})() : _$memo(() => {
				return !!asList();
			})() ? list() : table();
		}) : _$createComponent(Show, {
			get when() {
				return chrome();
			},
			get fallback() {
				return p.empty;
			},
			get children() {
				var _el$52 = _tmpl$23();
				_$insert(_el$52, () => {
					return p.empty;
				});
				return _el$52;
			}
		});
	});
	return [_$memo(() => {
		return _$memo(() => {
			return !!chrome();
		})() ? (() => {
			var _el$54 = _tmpl$25();
			var _el$55 = _el$54.firstChild;
			var _el$56 = _el$55.firstChild;
			var _el$57 = _el$56.nextSibling;
			var _el$58 = _el$55.nextSibling;
			var _el$59 = _el$58.nextSibling;
			_$insert(_el$55, _$createComponent(Show, {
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
			}), _el$56);
			_$insert(_el$55, (() => {
				var _c$17 = _$memo(() => {
					return !!p.tools;
				});
				return () => {
					return _c$17() ? (() => {
						var _el$60 = _tmpl$26();
						_$insert(_el$60, () => {
							return p.tools;
						});
						return _el$60;
					})() : void 0;
				};
			})(), _el$57);
			_$insert(_el$54, (() => {
				var _c$18 = _$memo(() => {
					return !!p.note;
				});
				return () => {
					return _c$18() ? (() => {
						var _el$61 = _tmpl$27();
						_$insert(_el$61, () => {
							return p.note;
						});
						return _el$61;
					})() : void 0;
				};
			})(), _el$58);
			_$insert(_el$54, body_, _el$59);
			_$effect(() => p.label, (_v$) => {
				_$setAttribute(_el$54, "aria-label", _v$);
			});
			return _el$54;
		})() : body_();
	}), _$createComponent(PointMenu, {
		get at() {
			return menuAt();
		},
		onClose: () => setMenuAt(undefined),
		label: "Row actions"
	})];
});
/** The kit's table under the name other kits give it. */
export const DataTable = Table;
// ---------- lists of rows ----------
export const ListRow = def("sparrow.list-row@1", (p) => {
	const name = () => typeof p.label === "string" ? p.label : p.id;
	var _el$62 = _tmpl$28();
	var _el$63 = _el$62.firstChild;
	var _el$64 = _el$63.nextSibling;
	var _el$65 = _el$64.nextSibling;
	var _el$66 = _el$65.firstChild;
	var _el$67 = _el$66.nextSibling;
	var _el$68 = _el$65.nextSibling;
	_el$62._$$click = () => !p.disabled && p.onOpen?.();
	_$insert(_el$62, (() => {
		var _c$19 = _$memo(() => {
			return !!p.selectable;
		});
		return () => {
			return _c$19() ? (() => {
				var _el$69 = _tmpl$19();
				_el$69._$$click = (ev) => ev.stopPropagation();
				_$insert(_el$69, _$createComponent(Checkbox, {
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
				return _el$69;
			})() : void 0;
		};
	})(), _el$63);
	_$insert(_el$62, _$createComponent(Show, {
		get when() {
			return p.avatar;
		},
		get fallback() {
			return _$createComponent(Show, {
				get when() {
					return p.icon;
				},
				children: (n) => _$createComponent(Icon, { get name() {
					return n();
				} })
			});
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
	}), _el$64);
	_$insert(_el$62, _$createComponent(Show, {
		get when() {
			return p.tone;
		},
		children: (t) => (() => {
			var _el$70 = _tmpl$29();
			_$effect(() => _$readShallow(["sp-dot", DOT[t()]]), (_v$, _$p) => {
				_$className(_el$70, _v$, _$p);
			});
			return _el$70;
		})()
	}), _el$65);
	_$insert(_el$65, (() => {
		var _c$20 = _$memo(() => {
			return !!(p.onOpen && !p.disabled);
		});
		return () => {
			return _c$20() ? (() => {
				var _el$71 = _tmpl$30();
				_el$71._$$click = (ev) => {
					ev.stopPropagation();
					p.onOpen?.();
				};
				_$insert(_el$71, () => {
					return p.label;
				});
				return _el$71;
			})() : (() => {
				var _el$72 = _tmpl$31();
				_$insert(_el$72, () => {
					return p.label;
				});
				return _el$72;
			})();
		};
	})(), _el$66);
	_$insert(_el$65, (() => {
		var _c$21 = _$memo(() => {
			return !!p.sub;
		});
		return () => {
			return _c$21() ? (() => {
				var _el$73 = _tmpl$32();
				_$insert(_el$73, () => {
					return p.sub;
				});
				return _el$73;
			})() : void 0;
		};
	})(), _el$67);
	_$insert(_el$62, (() => {
		var _c$22 = _$memo(() => {
			return !!(p.end || p.menu?.length);
		});
		return () => {
			return _c$22() ? (() => {
				var _el$74 = _tmpl$22();
				var _el$75 = _el$74.firstChild;
				var _el$76 = _el$75.nextSibling;
				_el$74._$$click = (ev) => ev.stopPropagation();
				_$insert(_el$74, () => {
					return p.end;
				}, _el$75);
				_$insert(_el$74, (() => {
					var _c$23 = _$memo(() => {
						return !!p.menu?.length;
					});
					return () => {
						return _c$23() ? _$createComponent(Menu, {
							get items() {
								return p.menu;
							},
							get label() {
								return `Actions for ${name()}`;
							}
						}) : void 0;
					};
				})(), _el$76);
				return _el$74;
			})() : void 0;
		};
	})(), _el$68);
	_$effect(() => {
		return {
			e: !!(!!p.onOpen && !p.disabled),
			t: p.selected ? "" : undefined,
			a: p.disabled ? "" : undefined
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _el$62.classList.toggle("sp-list__row--open", e);
		t !== _p$?.t && _$setAttribute(_el$62, "data-selected", t);
		a !== _p$?.a && _$setAttribute(_el$62, "data-disabled", a);
	});
	return _el$62;
});
export const Rows = def("sparrow.rows@1", (p) => {
	const selected = createMemo(() => new Set(p.selected ?? []));
	const set = (id, on) => {
		const next = new Set(selected());
		if (on) next.add(id);
		else next.delete(id);
		p.onSelect?.([...next]);
	};
	return _$memo(() => {
		return _$memo(() => {
			return p.items.length > 0;
		})() ? (() => {
			var _el$77 = _tmpl$33();
			_$insert(_el$77, _$createComponent(For, {
				get each() {
					return groupRuns(p.items, (r) => r.group ?? "");
				},
				children: (run) => [_$memo(() => {
					return _$memo(() => {
						return !!run.group;
					})() ? (() => {
						var _el$78 = _tmpl$18();
						_$insert(_el$78, () => {
							return run.group;
						});
						return _el$78;
					})() : void 0;
				}), _$createComponent(For, {
					get each() {
						return run.rows;
					},
					children: (item) => _$createComponent(ListRow, _$mergeProps(item, {
						get selectable() {
							return !!p.onSelect;
						},
						get selected() {
							return selected().has(item.id);
						},
						onSelectChange: (on) => set(item.id, on)
					}))
				})]
			}));
			_$effect(() => p.label, (_v$) => {
				_$setAttribute(_el$77, "aria-label", _v$);
			});
			return _el$77;
		})() : p.empty;
	});
});
/** The kit's rows under the name other kits give them. */
export const RowList = Rows;
// ---------- property list ----------
export const Props = def("sparrow.props@1", (p) => (() => {
	var _el$79 = _tmpl$34();
	_$insert(_el$79, _$createComponent(For, {
		get each() {
			return p.items;
		},
		children: (item) => (() => {
			var _el$80 = _tmpl$35();
			var _el$81 = _el$80.firstChild;
			var _el$82 = _el$81.nextSibling;
			var _el$83 = _el$82.firstChild;
			var _el$84 = _el$83.nextSibling;
			var _el$85 = _el$84.nextSibling;
			_$insert(_el$81, () => {
				return item.label;
			});
			_$insert(_el$83, () => {
				return item.value;
			});
			_$insert(_el$82, (() => {
				var _c$24 = _$memo(() => {
					return item.copy !== undefined;
				});
				return () => {
					return _c$24() ? _$createComponent(IconButton, {
						icon: "copy",
						size: "sm",
						get label() {
							return `Copy ${typeof item.label === "string" ? item.label : ""}`.trim();
						},
						onClick: () => void copyText(item.copy)
					}) : void 0;
				};
			})(), _el$84);
			_$insert(_el$82, (() => {
				var _c$25 = _$memo(() => {
					return !!item.help;
				});
				return () => {
					return _c$25() ? (() => {
						var _el$86 = _tmpl$36();
						_$insert(_el$86, () => {
							return item.help;
						});
						return _el$86;
					})() : void 0;
				};
			})(), _el$85);
			_$effect(() => !item.mono, (_v$) => {
				_el$82.classList.toggle("sp-props__plain", _v$);
			});
			return _el$80;
		})()
	}));
	_$effect(() => {
		return {
			e: !!p.stacked,
			t: p.label
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _el$79.classList.toggle("sp-props--stacked", e);
		t !== _p$?.t && _$setAttribute(_el$79, "aria-label", t);
	});
	return _el$79;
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
	var _el$87 = _tmpl$37();
	var _el$88 = _el$87.firstChild;
	var _el$89 = _el$88.firstChild;
	var _el$90 = _el$89.nextSibling;
	var _el$91 = _el$90.nextSibling;
	_$insert(_el$88, _$createComponent(Show, {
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
	}), _el$89);
	_$insert(_el$88, _$createComponent(For, {
		get each() {
			return p.filters;
		},
		children: (f) => _$createComponent(Popover, {
			get title() {
				return f.label;
			},
			trigger: (t) => (() => {
				var _el$93 = _tmpl$39();
				var _el$94 = _el$93.firstChild;
				var _el$95 = _el$94.nextSibling;
				var _el$96 = _el$95.nextSibling;
				_$spread(_el$93, [t, {
					type: "button",
					class: "sp-btn sp-btn--sm sp-filter-bar__pick",
					get "data-on"() {
						return chosen(f.key).length ? "" : undefined;
					}
				}], true);
				_$insert(_el$93, _$createComponent(Icon, {
					name: "filter",
					size: "sm"
				}), _el$94);
				_$insert(_el$93, () => {
					return f.label;
				}, _el$95);
				_$insert(_el$93, (() => {
					var _c$28 = _$memo(() => {
						return !!chosen(f.key).length;
					});
					return () => {
						return _c$28() ? _$createComponent(Count, { get value() {
							return chosen(f.key).length;
						} }) : void 0;
					};
				})(), _el$96);
				return _el$93;
			})(),
			get children() {
				var _el$92 = _tmpl$38();
				_$insert(_el$92, _$createComponent(For, {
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
					_$setAttribute(_el$92, "aria-label", _v$);
				});
				return _el$92;
			}
		})
	}), _el$90);
	_$insert(_el$88, (() => {
		var _c$26 = _$memo(() => {
			return !!p.end;
		});
		return () => {
			return _c$26() ? (() => {
				var _el$97 = _tmpl$40();
				_$insert(_el$97, () => {
					return p.end;
				});
				return _el$97;
			})() : void 0;
		};
	})(), _el$91);
	_$insert(_el$87, (() => {
		var _c$27 = _$memo(() => {
			return !!active().length;
		});
		return () => {
			return _c$27() ? (() => {
				var _el$98 = _tmpl$41();
				var _el$99 = _el$98.firstChild;
				var _el$100 = _el$99.nextSibling;
				_$insert(_el$98, _$createComponent(For, {
					get each() {
						return active();
					},
					children: (f) => _$createComponent(For, {
						get each() {
							return chosen(f.key);
						},
						children: (v) => (() => {
							var _el$101 = _tmpl$42();
							var _el$102 = _el$101.firstChild;
							var _el$103 = _el$102.firstChild;
							var _el$104 = _el$102.nextSibling;
							var _el$105 = _el$104.nextSibling;
							_$insert(_el$102, () => {
								return f.label;
							}, _el$103);
							_$insert(_el$101, () => {
								return labelOf(f, v);
							}, _el$105);
							_el$105._$$click = () => flip(f, v);
							_$insert(_el$105, _$createComponent(Icon, {
								name: "x",
								size: "sm"
							}));
							_$effect(() => `Remove ${f.label}: ${labelOf(f, v)}`, (_v$) => {
								_$setAttribute(_el$105, "aria-label", _v$);
							});
							return _el$101;
						})()
					})
				}), _el$99);
				_$insert(_el$98, _$createComponent(Button, {
					size: "sm",
					variant: "ghost",
					onClick: () => p.onChange({}),
					children: "Clear all"
				}), _el$100);
				return _el$98;
			})() : void 0;
		};
	})(), null);
	return _el$87;
});
// ---------- selection bar ----------
export const SelectionBar = def("sparrow.selection-bar@1", (p) => _$memo(() => {
	return _$memo(() => {
		return p.count > 0;
	})() ? (() => {
		var _el$106 = _tmpl$44();
		_$insert(_el$106, _$createComponent(Toolbar, {
			class: "sp-selection-bar__inner",
			"aria-label": "Selection",
			get children() {
				return [
					(() => {
						var _el$107 = _tmpl$43();
						var _el$108 = _el$107.firstChild;
						var _el$109 = _el$108.nextSibling;
						_$insert(_el$107, () => {
							return p.count;
						}, _el$108);
						_$insert(_el$107, (() => {
							var _c$29 = _$memo(() => {
								return !!p.noun;
							});
							return () => {
								return _c$29() ? `${p.noun(p.count)} selected` : "selected";
							};
						})(), _el$109);
						return _el$107;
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
		return _el$106;
	})() : void 0;
}));
// ---------- tree ----------
export const Tree = def("sparrow.tree@1", (p) => {
	const [menuAt, setMenuAt] = createSignal();
	const byId = createMemo(() => {
		const m = new Map();
		const walk = (ns) => ns.forEach((n) => (m.set(n.id, n), n.children && walk(n.children)));
		walk(p.items);
		return m;
	});
	const openMenu = (ev, el) => {
		const id = el.closest("[data-slot=\"tree-item\"]")?.dataset.value;
		const node = id ? byId().get(id) : undefined;
		const items = node && p.menu ? p.menu(node) : [];
		if (items.length) setMenuAt({
			x: ev.clientX,
			y: ev.clientY,
			items,
			back: el.closest("[data-slot=\"tree-item\"]")
		});
	};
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
					return [_$createComponent(TreeItemLabel, {
						class: "sp-tree__row",
						get children() {
							return [
								_$createComponent(Show, {
									get when() {
										return n.children !== undefined;
									},
									get fallback() {
										return _tmpl$47();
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
										var _el$113 = _tmpl$29();
										_$effect(() => _$readShallow(["sp-dot", DOT[t()]]), (_v$, _$p) => {
											_$className(_el$113, _v$, _$p);
										});
										return _el$113;
									})()
								}),
								(() => {
									var _el$110 = _tmpl$45();
									_$insert(_el$110, () => {
										return n.label;
									});
									return _el$110;
								})(),
								_$createComponent(Show, {
									get when() {
										return n.meta;
									},
									get children() {
										var _el$111 = _tmpl$46();
										_$insert(_el$111, () => {
											return n.meta;
										});
										return _el$111;
									}
								})
							];
						}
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
	return [_$createComponent(TreeRoot, {
		class: "sp-tree",
		"data-part": "tree",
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
			return p.expanded;
		},
		onExpandedChange: (ids) => p.onExpandedChange?.(ids),
		get current() {
			return p.current;
		},
		get onAction() {
			return p.onOpen ? (id) => p.onOpen(id) : undefined;
		},
		get loadChildren() {
			return p.onLoad ? (id) => p.onLoad(id) : undefined;
		},
		onContextMenu: (ev) => {
			if (!p.menu) return;
			ev.preventDefault();
			openMenu(ev, ev.target);
		},
		onKeyDown: (ev) => {
			if (!p.menu || !(ev.key === "ContextMenu" || ev.shiftKey && ev.key === "F10")) return;
			ev.preventDefault();
			const el = ev.target;
			const box = el.getBoundingClientRect();
			openMenu({
				clientX: box.left + 24,
				clientY: box.top + 24
			}, el);
		},
		get children() {
			return _$createComponent(Nodes, { get nodes() {
				return p.items;
			} });
		}
	}), _$createComponent(PointMenu, {
		get at() {
			return menuAt();
		},
		onClose: () => setMenuAt(undefined)
	})];
});
_$delegateEvents([
	"click",
	"contextmenu",
	"keydown"
]);
