import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<aside class=sp-sidebar><div class=sp-perf hidden></div><div class=sp-sidebar__body>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<section class=sp-main><header class=sp-main__head><!><div class=sp-main__end><!><!><!></div></header><div class=sp-main__row><div class=sp-main__body><div class=sp-main__inner>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=sp-workspace__row><!><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<h1 class=sp-sr-only>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<h1 class=sp-main__title>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=sp-sidebar__hub><span class=sp-hub__mark><img alt><span></span></span><span class=sp-sidebar__hub-name>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<button type=button class="sp-ui sp-fab"title="Sparrow (Ctrl+.)"><img alt><span></span><span>Sparrow`);
/// <reference lib="dom" />
// The console: the dense renderer, as a Solid component. A sidebar with the hub, Sparrow's own screens and the places
// modules register (nav.sidebar(), spec/ui.md 5.12); a head with the history arrows, the trail and search; and the
// open screen or place. Hubs are switched and added in Settings, nowhere else. The logic that decides what it shows stays in hub-ui.ts and kit/nav.ts.
import { Show, createComponent, createEffect, createMemo, createSignal, onCleanup, onSettled, untrack } from "solid-js";
import { BRAND } from "./common.js";
import { PlaceArea } from "./kit/area.js";
import { Button, IconButton } from "./kit/kit.js";
import { Kbd } from "./kit/primitives.js";
import { HistoryArrows, NavSidebar, Trail } from "./kit/navigation.js";
import { CommandPalette, Split } from "./kit/shell.js";
import { escLayer } from "./kit/layers.js";
import { bindContextMenus } from "./kit/menus.js";
import { paletteActions, paletteLenses, paletteSearch } from "./palette-sources.js";
import { bindNavKeys, keyTaken, keyTarget, typingIn } from "./kit/nav.js";
import { root } from "./kit/root.js";
import { mountPerf } from "./perf.js";
const nav = root.nav;
const c = root.contributions;
export const dotFor = (status) => status === "connected" ? "sp-dot--live" : status === "connecting" ? "sp-dot--warn" : "sp-dot--error";
/** The place ids of Sparrow's screens, as places name them in `extends`. */
const screenKey = (id) => id === "secrets" ? "access" : id;
export function Console(props) {
	const ctx = props.ctx;
	const live = () => (props.tick(), ctx);
	const placeOpen = () => {
		const id = nav.current()?.place;
		return !!id && !!c.places.get(id);
	};
	const [view, setView] = createSignal(untrack(placeOpen) ? "place" : "overview");
	// A screen that is no longer offered (access after losing admin) falls back to the overview.
	const shown = createMemo(() => {
		const v = view();
		return v === "place" || props.screens().some((s) => s.id === v) ? v : "overview";
	});
	let scroller;
	const show = (next) => {
		if (next === untrack(view)) return;
		setView(next);
		if (scroller) scroller.scrollTop = 0;
	};
	// A place opened from anywhere (a module's nav.go, a link) brings the console to it, and leaving it for good
	// (its module went away) goes back to the overview.
	createEffect(placeOpen, (exists) => {
		const v = untrack(view);
		if (exists && v !== "place") show("place");
		else if (!exists && v === "place") show("overview");
	});
	// A new location starts at the top, as a page does.
	createEffect(() => nav.location(), () => {
		if (untrack(view) === "place" && scroller) scroller.scrollTop = 0;
	});
	const inPlace = () => shown() === "place";
	const wrapRow = (r) => ({
		...r,
		current: r.current && inPlace(),
		within: r.within && inPlace(),
		open: () => {
			r.open();
			show("place");
		}
	});
	/**
	* The modules' places, marked only while the console shows a place. Untitled first section: Apps. A scope's views
	* are listed under its lenses' names, and a place root's views under its row, so the head needs no lens switch.
	*/
	const sidebar = createMemo(() => {
		const s = nav.sidebar();
		return {
			...s,
			lenses: [],
			sections: s.sections.map((sec, i) => ({
				...sec,
				title: sec.title ?? (i === 0 && !s.up ? "Apps" : undefined),
				current: sec.current && inPlace(),
				open: sec.open ? () => {
					sec.open();
					show("place");
				} : undefined,
				rows: sec.rows.map(wrapRow)
			}))
		};
	});
	const wrapEntries = (e) => e.entries ? { entries: e.entries.map(wrapRow) } : {};
	/** Sparrow's screens, each with the places that extend it under it (spec/ui.md 5.6). */
	const top = createMemo(() => [{
		id: "sparrow",
		rows: props.screens().map((s) => ({
			id: s.id,
			label: s.title,
			icon: s.icon,
			current: shown() === s.id,
			open: () => show(s.id),
			entries: c.places.list().filter((p) => p.extends === screenKey(s.id)).map((p) => ({
				id: p.id,
				label: p.label,
				icon: p.icon,
				current: inPlace() && nav.location().stack.length === 1 && nav.current()?.place === p.id && nav.placeViews(p.id).length < 2,
				within: inPlace() && nav.location().stack[0]?.place === p.id && (nav.location().stack.length > 1 || nav.placeViews(p.id).length > 1),
				open: () => {
					nav.go(p.id);
					show("place");
				},
				...inPlace() ? wrapEntries(nav.rootViewEntries(p.id)) : {}
			}))
		}))
	}]);
	/**
	* Where the person is (spec/ui.md 5.11), drawn in the head for every place: the screen a place extends (5.6), then
	* the place and each thing drilled into.
	*/
	const crumbs = createMemo(() => {
		if (!inPlace()) return [];
		// Only the path: a scope's siblings are in the sidebar's switcher, and every record is in the palette.
		const trail = nav.trail().map(({ siblings: _s, ...c }) => c);
		const ext = c.places.get(nav.location().stack[0]?.place ?? "")?.extends;
		const s = ext ? props.screens().find((x) => screenKey(x.id) === ext) : undefined;
		if (!s || s.title === trail[0]?.label) return trail;
		return [{
			depth: -1,
			label: s.title,
			icon: s.icon,
			current: false,
			go: () => show(s.id)
		}, ...trail];
	});
	const title = () => {
		if (inPlace()) {
			const here = nav.trail().at(-1);
			return here ? here.view ? `${here.label}: ${here.view}` : here.label : "Apps";
		}
		return props.screens().find((s) => s.id === shown())?.title ?? "";
	};
	const screen = () => props.screens().find((s) => s.id === shown());
	let perfEl;
	let stopPerf;
	onSettled(() => {
		if (perfEl) stopPerf = mountPerf(perfEl, {
			roundTrip: () => ctx.session?.roundTrip?.(),
			transport: () => ctx.transport
		});
	});
	onCleanup(() => stopPerf?.());
	// ---------- keys ----------
	// History and lenses (spec/ui.md 5.10), and the palette on Ctrl+K and Ctrl+Shift+P. In a text field or editable,
	// Ctrl+K is the field's; Ctrl+Shift+P works everywhere (5.14). What the console opens beside the view goes on the Esc stack, so Escape closes the newest first and
	// leaves a dialog's own Escape alone.
	const [palette, setPalette] = createSignal(false);
	onCleanup(bindNavKeys(nav));
	// Right-click and long press open the kit's menus, never the browser's (spec/ui.md 3.4).
	onCleanup(bindContextMenus());
	const onKey = (e) => {
		const mod = (e.ctrlKey || e.metaKey) && !e.altKey;
		if (!mod || keyTaken(e)) return;
		const k = e.key.toLowerCase();
		if (e.shiftKey && k === "p") {
			e.preventDefault();
			setPalette(true);
		} else if (k === "k" && !e.shiftKey && !typingIn(keyTarget(e))) {
			e.preventDefault();
			setPalette(true);
		}
	};
	window.addEventListener("keydown", onKey);
	onCleanup(() => window.removeEventListener("keydown", onKey));
	createEffect(() => inPlace() ? nav.panel() : undefined, (id) => id ? escLayer(() => nav.closePanel()) : undefined);
	createEffect(() => inPlace() && nav.side() ? 1 : 0, (on) => on ? escLayer(() => nav.closeSide()) : undefined);
	// ---------- the palette ----------
	const hooks = {
		ctx,
		screens: () => props.screens(),
		openScreen: (id) => show(id),
		openPlace: (id) => (nav.go(id), show("place")),
		openRecord: (ref, place) => (nav.open(ref, { place }), show("place")),
		swap: props.onImmersive ? {
			label: "Immersive view",
			icon: "expand",
			run: () => props.onImmersive()
		} : undefined,
		onRefresh: () => props.onRefresh(),
		panels: () => inPlace()
	};
	const search = paletteSearch(hooks);
	const actions = () => paletteActions(hooks);
	var _el$ = _tmpl$();
	var _el$2 = _el$.firstChild;
	var _el$3 = _el$2.nextSibling;
	_$insert(_el$, _$createComponent(HubMark, { live }), _el$2);
	_$ref(() => {
		return (el) => perfEl = el;
	}, _el$2);
	_$insert(_el$3, _$createComponent(NavSidebar, {
		get sidebar() {
			return sidebar();
		},
		get top() {
			return _$memo(() => {
				return !!sidebar().up;
			})() ? undefined : top();
		},
		label: "Views"
	}));
	const sidebarEl = _el$;
	var _el$4 = _tmpl$2();
	var _el$5 = _el$4.firstChild;
	var _el$6 = _el$5.firstChild;
	var _el$7 = _el$6.nextSibling;
	var _el$8 = _el$7.firstChild;
	var _el$9 = _el$8.nextSibling;
	var _el$10 = _el$9.nextSibling;
	var _el$11 = _el$5.nextSibling;
	var _el$12 = _el$11.firstChild;
	var _el$13 = _el$12.firstChild;
	_$insert(_el$5, _$createComponent(HistoryArrows, {
		get behind() {
			return nav.stops().behind;
		},
		get ahead() {
			return nav.stops().ahead;
		},
		onBack: () => nav.back(),
		onForward: () => nav.forward()
	}), _el$6);
	_$insert(_el$5, (() => {
		var _c$ = _$memo(() => {
			return !!inPlace();
		});
		return () => {
			return _c$() ? [(() => {
				var _el$17 = _tmpl$4();
				_$insert(_el$17, title);
				return _el$17;
			})(), _$createComponent(Trail, {
				get crumbs() {
					return crumbs();
				},
				label: "Location"
			})] : (() => {
				var _el$18 = _tmpl$5();
				_$insert(_el$18, title);
				return _el$18;
			})();
		};
	})(), _el$7);
	_$insert(_el$7, _$createComponent(IconButton, {
		icon: "search",
		size: "sm",
		label: "Search",
		shortcut: "mod+k",
		onClick: () => setPalette(true)
	}), _el$8);
	_$insert(_el$7, (() => {
		var _c$2 = _$memo(() => {
			return !!props.onImmersive;
		});
		return () => {
			return _c$2() ? _$createComponent(IconButton, {
				icon: "expand",
				size: "sm",
				label: "Immersive",
				shortcut: "mod+b",
				onClick: () => props.onImmersive()
			}) : void 0;
		};
	})(), _el$9);
	_$insert(_el$7, _$createComponent(Show, {
		get when() {
			return props.app;
		},
		children: (app) => _$createComponent(Button, {
			variant: "primary",
			size: "sm",
			onClick: () => app().back(),
			get children() {
				return [
					"Back to ",
					_$memo(() => {
						return app().name;
					}),
					" ",
					_$createComponent(Kbd, { children: "Esc" })
				];
			}
		})
	}), _el$10);
	_$ref(() => {
		return (el) => scroller = el;
	}, _el$12);
	_$insert(_el$13, (() => {
		var _c$3 = _$memo(() => {
			return !!inPlace();
		});
		return () => {
			return _c$3() ? _$createComponent(PlaceArea, {}) : _$createComponent(Show, {
				get when() {
					return screen();
				},
				keyed: true,
				children: (s) => createComponent(s.view, {
					ctx,
					open: (id) => show(id),
					get version() {
						return props.version();
					}
				})
			});
		};
	})());
	const mainEl = _el$4;
	var _el$14 = _tmpl$3();
	var _el$15 = _el$14.firstChild;
	var _el$16 = _el$15.nextSibling;
	_$insert(_el$14, _$createComponent(Split, {
		id: "console",
		size: "240px",
		min: "200px",
		max: "420px",
		label: "Resize the sidebar",
		first: sidebarEl,
		second: mainEl
	}), _el$15);
	_$insert(_el$14, _$createComponent(CommandPalette, {
		get open() {
			return palette();
		},
		onClose: () => setPalette(false),
		search,
		get actions() {
			return actions();
		},
		get lenses() {
			return paletteLenses();
		},
		placeholder: "Go to, search, or > for commands"
	}), _el$16);
	return _el$14;
}
/** The hub in use and its status: the sidebar's one line about it. Hubs are switched in Settings. */
function HubMark(p) {
	const hub = () => p.live().hub;
	var _el$19 = _tmpl$6();
	var _el$20 = _el$19.firstChild;
	var _el$21 = _el$20.firstChild;
	var _el$22 = _el$21.nextSibling;
	var _el$23 = _el$20.nextSibling;
	_$insert(_el$23, () => {
		return hub()?.name ?? "Sparrow";
	});
	_$effect(() => {
		return {
			e: `${hub()?.name ?? "Sparrow"}: ${p.live().status}`,
			t: BRAND.icon,
			a: _$readShallow(["sp-dot", dotFor(p.live().status)])
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$19, "title", e);
		t !== _p$?.t && _$setAttribute(_el$21, "src", t);
		_$className(_el$22, a, _p$?.a);
	});
	return _el$19;
}
/** The corner pill of an app that owns the window: Sparrow, its status, and Ctrl+. to tab out. */
export function SwitcherPill(p) {
	var _el$24 = _tmpl$7();
	var _el$25 = _el$24.firstChild;
	var _el$26 = _el$25.nextSibling;
	_el$24._$$click = () => p.onOpen();
	_$insert(_el$24, _$createComponent(Kbd, { keys: "mod+." }), null);
	_$effect(() => {
		return {
			e: p.hidden?.(),
			t: BRAND.pixel,
			a: _$readShallow(["sp-dot", dotFor(p.status())])
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$24, "hidden", e);
		t !== _p$?.t && _$setAttribute(_el$25, "src", t);
		_$className(_el$26, a, _p$?.a);
	});
	return _el$24;
}
_$delegateEvents(["click"]);
