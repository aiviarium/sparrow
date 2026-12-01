import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { applyRef as _$applyRef } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<span class=sp-tabset__label>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-tabset__strip><!><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-tabset__item><button type=button class=sp-tabset__close tabindex=-1>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-tabset__more>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span class=sp-tabset__end>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=sp-tabset data-part=tabs>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<div class=sp-tabset__panel>`);
/// <reference lib="dom" />
// Tabs (spec/ui.md 3): a strip of tabs on ui-sdk's Tabs, with the chosen tab's panel under it, or the strip alone
// for a caller that draws what the tab shows itself. When the tabs don't fit, the strip scrolls sideways with the
// chosen tab kept in view, and a menu at its end lists the tabs that are out of sight.
import { For, Show, createEffect, createMemo, createSignal, onCleanup, untrack } from "solid-js";
import { TabsList, TabsPanel, Tabs as TabsRoot, TabsTab } from "@ui-sdk/solid/tabs";
import { def } from "./def.js";
import { Icon, Menu } from "./kit.js";
import { itemMenu } from "./menus.js";
import { Count } from "./primitives.js";
/** The tab that shows: `value` when it is there and enabled, else the first enabled tab. */
export function shownTab(tabs, value) {
	return (tabs.find((t) => t.id === value && !t.disabled) ?? tabs.find((t) => !t.disabled))?.id;
}
/** The ids of the tabs that are out of the strip's view, wholly or in part. */
export function tabsOutOfView(view, tabs) {
	return tabs.filter((t) => t.left < view.left - 1 || t.right > view.right + 1).map((t) => t.id);
}
/** How far to scroll the strip to bring a tab into view with a margin: negative to the left, 0 when it is in view. */
export function scrollToReveal(view, tab, margin = 8) {
	if (tab.left < view.left + margin) return tab.left - view.left - margin;
	if (tab.right > view.right - margin) return tab.right - view.right + margin;
	return 0;
}
export const Tabs = def("sparrow.tabs@1", (p) => {
	const [inner, setInner] = createSignal(untrack(() => p.defaultValue));
	const current = () => shownTab(p.tabs, p.value !== undefined ? p.value : inner());
	const choose = (id) => {
		if (id === current() || p.tabs.find((t) => t.id === id)?.disabled) return;
		setInner(id);
		p.onChange?.(id);
	};
	const panels = () => p.tabs.some((t) => t.render);
	const label = (t) => p.closeLabel?.(t) ?? `Close ${t.label}`;
	// A tab's context menu: the caller's actions for it, then Close and Close others when tabs close.
	const tabMenu = (t) => {
		const own = p.menu?.(t) ?? [];
		if (!p.onClose) return own;
		const others = p.tabs.filter((o) => o.id !== t.id);
		return [
			...own,
			{
				label: "Close",
				group: "\0close",
				run: () => p.onClose?.(t.id)
			},
			...others.length ? [{
				label: "Close others",
				group: "\0close",
				run: () => others.forEach((o) => p.onClose?.(o.id))
			}] : []
		];
	};
	// Overflow: which tabs are out of view, measured from their boxes whenever the strip scrolls or changes size.
	const [out, setOut] = createSignal([], { equals: (a, b) => a.join("\0") === b.join("\0") });
	const [overflow, setOverflow] = createSignal(false);
	let list;
	let ro;
	onCleanup(() => ro?.disconnect());
	const tabEls = () => list ? Array.from(list.querySelectorAll("[data-tab]")) : [];
	const measure = () => {
		if (!list) return;
		const over = list.scrollWidth > list.clientWidth + 1;
		setOverflow(over);
		const view = list.getBoundingClientRect();
		setOut(over ? tabsOutOfView(view, tabEls().map((el) => ({
			id: el.dataset.tab,
			left: el.getBoundingClientRect().left,
			right: el.getBoundingClientRect().right
		}))) : []);
	};
	const reveal = () => {
		const el = tabEls().find((e) => e.dataset.tab === current());
		if (!list || !el) return;
		const d = scrollToReveal(list.getBoundingClientRect(), el.getBoundingClientRect());
		if (d) list.scrollLeft += d;
	};
	const attach = (el) => {
		list = el;
		ro?.disconnect();
		if (typeof ResizeObserver === "undefined") return;
		ro = new ResizeObserver(() => {
			reveal();
			measure();
		});
		ro.observe(el);
	};
	createEffect(() => [current(), p.tabs.map((t) => `${t.id}\u0000${t.label}\u0000${t.count ?? ""}`).join("")], () => {
		requestAnimationFrame(() => {
			reveal();
			measure();
		});
	});
	// A wheel turned up or down scrolls an overflowing strip sideways, toward its end in either direction of text.
	const onWheel = (ev) => {
		if (!list || list.scrollWidth <= list.clientWidth || Math.abs(ev.deltaY) <= Math.abs(ev.deltaX)) return;
		ev.preventDefault();
		list.scrollLeft += getComputedStyle(list).direction === "rtl" ? -ev.deltaY : ev.deltaY;
	};
	// The menu's items keep their identity while their tab is unchanged, so an open menu isn't redrawn under the pointer.
	const itemCache = new Map();
	const hiddenItems = createMemo(() => p.tabs.filter((t) => out().includes(t.id)).map((t) => {
		const key = `${t.label}\u0000${t.icon ?? ""}\u0000${t.disabled ? 1 : 0}`;
		const known = itemCache.get(t.id);
		if (known?.key === key) return known.item;
		const item = {
			label: t.label,
			...t.icon ? { icon: t.icon } : {},
			...t.disabled ? { disabled: true } : {},
			run: () => choose(t.id)
		};
		itemCache.set(t.id, {
			key,
			item
		});
		return item;
	}));
	const content = (t) => [
		_$createComponent(Show, {
			get when() {
				return t.icon;
			},
			children: (n) => _$createComponent(Icon, {
				get name() {
					return n();
				},
				size: "sm"
			})
		}),
		(() => {
			var _el$ = _tmpl$();
			_$insert(_el$, () => {
				return t.label;
			});
			return _el$;
		})(),
		_$memo(() => {
			return _$memo(() => {
				return (t.count ?? 0) > 0;
			})() ? _$createComponent(Count, { get value() {
				return t.count;
			} }) : void 0;
		})
	];
	const strip = () => (() => {
		var _el$2 = _tmpl$2();
		var _el$3 = _el$2.firstChild;
		var _el$4 = _el$3.nextSibling;
		var _el$5 = _el$4.nextSibling;
		_$insert(_el$2, _$createComponent(TabsList, {
			ref: attach,
			class: "sp-tabset__list",
			get "aria-label"() {
				return p.label;
			},
			onScroll: measure,
			onWheel,
			get children() {
				return _$createComponent(For, {
					get each() {
						return p.tabs;
					},
					children: (t) => _$memo(() => {
						return _$memo(() => {
							return !!p.onClose;
						})() ? (() => {
							var _el$6 = _tmpl$3();
							var _el$7 = _el$6.firstChild;
							_el$6.addEventListener("auxclick", (ev) => {
								if (ev.button !== 1) return;
								ev.preventDefault();
								p.onClose?.(t.id);
							});
							_el$6._$$mousedown = (ev) => ev.button === 1 && ev.preventDefault();
							_el$6._$$keydown = (ev) => {
								if (ev.key !== "Delete" || ev.altKey || ev.ctrlKey || ev.metaKey) return;
								ev.preventDefault();
								p.onClose?.(t.id);
							};
							var _ref$ = itemMenu(() => tabMenu(t), { label: `${t.label} actions` });
							(typeof _ref$ === "function" || Array.isArray(_ref$)) && _$ref(() => {
								return _ref$;
							}, _el$6);
							_$insert(_el$6, _$createComponent(TabsTab, {
								get value() {
									return t.id;
								},
								get disabled() {
									return t.disabled;
								},
								class: "sp-tabset__tab",
								get children() {
									return content(t);
								}
							}), _el$7);
							_el$7._$$click = () => p.onClose?.(t.id);
							_$insert(_el$7, _$createComponent(Icon, {
								name: "close",
								size: "sm"
							}));
							_$effect(() => {
								return {
									e: t.id,
									t: current() === t.id ? "" : undefined,
									a: label(t),
									o: label(t)
								};
							}, ({ e, t, a, o }, _p$) => {
								e !== _p$?.e && _$setAttribute(_el$6, "data-tab", e);
								t !== _p$?.t && _$setAttribute(_el$6, "data-selected", t);
								a !== _p$?.a && _$setAttribute(_el$7, "aria-label", a);
								o !== _p$?.o && _$setAttribute(_el$7, "title", o);
							});
							return _el$6;
						})() : (() => {
							var _ref$2 = itemMenu(() => tabMenu(t), { label: `${t.label} actions` });
							return _$createComponent(TabsTab, {
								get value() {
									return t.id;
								},
								get disabled() {
									return t.disabled;
								},
								class: "sp-tabset__tab",
								get "data-tab"() {
									return t.id;
								},
								ref(r$) {
									(typeof _ref$2 === "function" || Array.isArray(_ref$2)) && _$applyRef(_ref$2, r$);
								},
								get children() {
									return content(t);
								}
							});
						})();
					})
				});
			}
		}), _el$3);
		_$insert(_el$2, (() => {
			var _c$ = _$memo(() => {
				return !!(overflow() && out().length > 0);
			});
			return () => {
				return _c$() ? (() => {
					var _el$8 = _tmpl$4();
					_$insert(_el$8, _$createComponent(Menu, {
						get items() {
							return hiddenItems();
						},
						icon: "chevron-down",
						label: "More tabs"
					}));
					return _el$8;
				})() : void 0;
			};
		})(), _el$4);
		_$insert(_el$2, (() => {
			var _c$2 = _$memo(() => {
				return !!p.end;
			});
			return () => {
				return _c$2() ? (() => {
					var _el$9 = _tmpl$5();
					_$insert(_el$9, () => {
						return p.end;
					});
					return _el$9;
				})() : void 0;
			};
		})(), _el$5);
		_$effect(() => overflow() ? "" : undefined, (_v$) => {
			_$setAttribute(_el$2, "data-overflow", _v$);
		});
		return _el$2;
	})();
	var _el$10 = _tmpl$6();
	_$insert(_el$10, (() => {
		var _c$3 = _$memo(() => {
			return !!(p.tabs.length > 1 || p.onClose || p.end);
		});
		return () => {
			return _c$3() ? _$createComponent(TabsRoot, {
				get value() {
					return current() ?? null;
				},
				get activation() {
					return p.activation ?? "automatic";
				},
				onValueChange: (v) => v !== null && choose(v),
				get children() {
					return [_$memo(() => {
						return strip();
					}), _$createComponent(Show, {
						get when() {
							return panels();
						},
						get children() {
							return _$createComponent(For, {
								get each() {
									return p.tabs;
								},
								children: (t) => _$createComponent(Show, {
									get when() {
										return t.render;
									},
									children: (r) => _$createComponent(TabsPanel, {
										get value() {
											return t.id;
										},
										get keepMounted() {
											return p.keepMounted;
										},
										class: "sp-tabset__panel",
										get children() {
											return r()();
										}
									})
								})
							});
						}
					})];
				}
			}) : _$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return !!panels();
					})() ? p.tabs[0]?.render : panels();
				},
				children: (r) => (() => {
					var _el$11 = _tmpl$7();
					_$insert(_el$11, () => {
						return r()();
					});
					return _el$11;
				})()
			});
		};
	})());
	_$effect(() => {
		return {
			e: p.variant ?? "tabs",
			t: p.fill ? "" : undefined,
			a: p.onClose ? "" : undefined
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$10, "data-variant", e);
		t !== _p$?.t && _$setAttribute(_el$10, "data-fill", t);
		a !== _p$?.a && _$setAttribute(_el$10, "data-closable", a);
	});
	return _el$10;
});
_$delegateEvents([
	"keydown",
	"mousedown",
	"click"
]);
