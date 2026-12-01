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
var _tmpl$ = /* @__PURE__ */ _$template(`<aside class=sp-sidebar><div class=sp-sidebar__brand><img alt=Sparrow></div><div class=sp-perf hidden></div><div class=sp-sidebar__body><!><!><!>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<section class=sp-main><header class=sp-main__head><!><div class=sp-main__end><!><!><!><!><!></div></header><div class=sp-main__row><div class=sp-main__body><div class=sp-main__inner>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=sp-workspace__row><!><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-sidebar__foot>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<h1 class=sp-sr-only>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<h1 class=sp-main__title>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<button type=button class=sp-hub><span class=sp-hub__mark><img alt><span></span></span><span class=sp-hub__text><span class=sp-hub__name></span><span class=sp-hub__sub> · <!>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<span class=sp-hub__chev>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<nav class=sp-nav aria-label=Hubs><div class=sp-nav__label>Hubs</div><!><!>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<button type=button class=sp-nav__item><span></span><span class=sp-nav__text>This computer</span><span class=sp-nav__meta>embedded`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-nav__row><button type=button class=sp-nav__item><span></span><span class=sp-nav__text></span><span class=sp-nav__meta></span></button><span class=sp-nav__action>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<button type=button class="sp-ui sp-fab"title="Sparrow (Ctrl+.)"><img alt><span></span><span>Sparrow`);
/// <reference lib="dom" />
// The console: the dense renderer, as a Solid component. A sidebar with the hub, Sparrow's own screens, the places
// modules register (nav.sidebar(), spec/ui.md 5.12) and the saved hubs; a head with the history arrows and the title;
// and the open screen or place. The logic that decides what it shows stays in hub-ui.ts and kit/nav.ts.
import { For, Show, createComponent, createEffect, createMemo, createSignal, onCleanup, onSettled, untrack } from "solid-js";
import { BRAND } from "./common.js";
import { PlaceArea } from "./kit/area.js";
import { Button, Icon, IconButton } from "./kit/kit.js";
import { Kbd } from "./kit/primitives.js";
import { HistoryArrows, LensSwitch, NavSidebar, Trail } from "./kit/navigation.js";
import { CommandPalette, PanelRail, Split } from "./kit/shell.js";
import { escLayer } from "./kit/layers.js";
import { bindContextMenus, itemMenu } from "./kit/menus.js";
import { paletteActions, paletteLenses, paletteSearch } from "./palette-sources.js";
import { bindNavKeys, keyTarget, typingIn } from "./kit/nav.js";
import { root } from "./kit/root.js";
import { mountPerf } from "./perf.js";
import { openSignIn } from "./sign-in.js";
import { forgetHub, hubProfiles, kindLabel } from "./hub-ui.js";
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
	* The modules' places, marked only while the console shows a place. Untitled first section: Apps. A scope's
	* lenses are in the head with the trail, not in the sidebar.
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
				current: inPlace() && nav.current()?.place === p.id,
				open: () => {
					nav.go(p.id);
					show("place");
				}
			}))
		}))
	}]);
	/**
	* Where the person is (spec/ui.md 5.11), drawn in the head for every place: the screen a place extends (5.6), then
	* the place and each thing drilled into.
	*/
	const crumbs = createMemo(() => {
		if (!inPlace()) return [];
		const trail = nav.trail();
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
	const lenses = createMemo(() => inPlace() ? nav.lenses() : []);
	const title = () => {
		if (inPlace()) {
			const here = nav.trail().at(-1);
			return here ? here.view ? `${here.label}: ${here.view}` : here.label : "Apps";
		}
		return props.screens().find((s) => s.id === shown())?.title ?? "";
	};
	const screen = () => props.screens().find((s) => s.id === shown());
	const conn = () => live().connections;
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
	// History, the stepper and lenses (spec/ui.md 5.10), the palette on Ctrl+K and Ctrl+Shift+P, and Ctrl+Shift+K to
	// switch hubs. In a text field or editable, Ctrl+K and Ctrl+Shift+K are the field's; Ctrl+Shift+P works everywhere
	// (5.14). What the console opens beside the view goes on the Esc stack, so Escape closes the newest first and
	// leaves a dialog's own Escape alone.
	const [palette, setPalette] = createSignal(false);
	onCleanup(bindNavKeys(nav));
	// Right-click and long press open the kit's menus, never the browser's (spec/ui.md 3.4).
	onCleanup(bindContextMenus());
	const onKey = (e) => {
		const mod = (e.ctrlKey || e.metaKey) && !e.altKey;
		if (!mod || e.defaultPrevented || e.isComposing) return;
		const k = e.key.toLowerCase();
		if (e.shiftKey && k === "p") {
			e.preventDefault();
			setPalette(true);
		} else if (k === "k" && !typingIn(keyTarget(e))) {
			e.preventDefault();
			if (!e.shiftKey) setPalette(true);
			else if (conn()) openSignIn(ctx);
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
		onRefresh: () => props.onRefresh()
	};
	const search = paletteSearch(hooks);
	const actions = () => paletteActions(hooks);
	const panels = createMemo(() => inPlace() ? nav.panelsFor().map((x) => ({
		id: x.id,
		label: x.label,
		icon: x.icon,
		at: x.side
	})) : []);
	var _el$ = _tmpl$();
	var _el$2 = _el$.firstChild;
	var _el$3 = _el$2.firstChild;
	var _el$4 = _el$2.nextSibling;
	var _el$5 = _el$4.nextSibling;
	var _el$6 = _el$5.firstChild;
	var _el$7 = _el$6.nextSibling;
	var _el$8 = _el$7.nextSibling;
	_$ref(() => {
		return (el) => perfEl = el;
	}, _el$4);
	_$insert(_el$5, _$createComponent(HubButton, {
		ctx,
		live
	}), _el$6);
	_$insert(_el$5, _$createComponent(NavSidebar, {
		get sidebar() {
			return sidebar();
		},
		get top() {
			return top();
		},
		label: "Views"
	}), _el$7);
	_$insert(_el$5, (() => {
		var _c$ = _$memo(() => {
			return !!conn();
		});
		return () => {
			return _c$() ? _$createComponent(Hubs, {
				ctx,
				live
			}) : void 0;
		};
	})(), _el$8);
	_$insert(_el$, (() => {
		var _c$2 = _$memo(() => {
			return !!conn();
		});
		return () => {
			return _c$2() ? (() => {
				var _el$24 = _tmpl$4();
				_$insert(_el$24, _$createComponent(Button, {
					variant: "primary",
					icon: "plus",
					onClick: () => openSignIn(ctx),
					children: "Connect a hub"
				}));
				return _el$24;
			})() : void 0;
		};
	})(), null);
	_$effect(() => BRAND.lockup, (_v$) => {
		_$setAttribute(_el$3, "src", _v$);
	});
	const sidebarEl = _el$;
	var _el$9 = _tmpl$2();
	var _el$10 = _el$9.firstChild;
	var _el$11 = _el$10.firstChild;
	var _el$12 = _el$11.nextSibling;
	var _el$13 = _el$12.firstChild;
	var _el$14 = _el$13.nextSibling;
	var _el$15 = _el$14.nextSibling;
	var _el$16 = _el$15.nextSibling;
	var _el$17 = _el$16.nextSibling;
	var _el$18 = _el$10.nextSibling;
	var _el$19 = _el$18.firstChild;
	var _el$20 = _el$19.firstChild;
	_$insert(_el$10, _$createComponent(HistoryArrows, {
		get behind() {
			return nav.stops().behind;
		},
		get ahead() {
			return nav.stops().ahead;
		},
		onBack: () => nav.back(),
		onForward: () => nav.forward()
	}), _el$11);
	_$insert(_el$10, (() => {
		var _c$3 = _$memo(() => {
			return !!inPlace();
		});
		return () => {
			return _c$3() ? [
				(() => {
					var _el$25 = _tmpl$5();
					_$insert(_el$25, title);
					return _el$25;
				})(),
				_$createComponent(Trail, {
					get crumbs() {
						return crumbs();
					},
					get stepper() {
						return nav.stepper();
					},
					label: "Location"
				}),
				_$createComponent(LensSwitch, {
					get lenses() {
						return lenses();
					},
					label: "Lens"
				})
			] : (() => {
				var _el$26 = _tmpl$6();
				_$insert(_el$26, title);
				return _el$26;
			})();
		};
	})(), _el$12);
	_$insert(_el$12, _$createComponent(IconButton, {
		icon: "search",
		size: "sm",
		label: "Search",
		shortcut: "mod+k",
		onClick: () => setPalette(true)
	}), _el$13);
	_$insert(_el$12, (() => {
		var _c$4 = _$memo(() => {
			return !!props.onImmersive;
		});
		return () => {
			return _c$4() ? _$createComponent(IconButton, {
				icon: "expand",
				size: "sm",
				label: "Immersive",
				shortcut: "mod+b",
				onClick: () => props.onImmersive()
			}) : void 0;
		};
	})(), _el$14);
	_$insert(_el$12, _$createComponent(IconButton, {
		icon: "refresh",
		size: "sm",
		label: "Refresh",
		onClick: () => props.onRefresh()
	}), _el$15);
	_$insert(_el$12, (() => {
		var _c$5 = _$memo(() => {
			return !!conn();
		});
		return () => {
			return _c$5() ? _$createComponent(Button, {
				size: "sm",
				onClick: () => openSignIn(ctx),
				get children() {
					return ["Switch hub ", _$createComponent(Kbd, { keys: "mod+shift+k" })];
				}
			}) : void 0;
		};
	})(), _el$16);
	_$insert(_el$12, _$createComponent(Show, {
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
	}), _el$17);
	_$ref(() => {
		return (el) => scroller = el;
	}, _el$19);
	_$insert(_el$20, (() => {
		var _c$6 = _$memo(() => {
			return !!inPlace();
		});
		return () => {
			return _c$6() ? _$createComponent(PlaceArea, {}) : _$createComponent(Show, {
				get when() {
					return screen();
				},
				keyed: true,
				children: (s) => createComponent(s.view, {
					ctx,
					get version() {
						return props.version();
					}
				})
			});
		};
	})());
	_$insert(_el$18, _$createComponent(PanelRail, {
		get panels() {
			return panels();
		},
		get open() {
			return nav.panel();
		},
		onToggle: (id) => nav.panel() === id ? nav.closePanel() : nav.openPanel(id)
	}), null);
	const mainEl = _el$9;
	var _el$21 = _tmpl$3();
	var _el$22 = _el$21.firstChild;
	var _el$23 = _el$22.nextSibling;
	_$insert(_el$21, _$createComponent(Split, {
		id: "console",
		size: "240px",
		min: "200px",
		max: "420px",
		label: "Resize the sidebar",
		first: sidebarEl,
		second: mainEl
	}), _el$22);
	_$insert(_el$21, _$createComponent(CommandPalette, {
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
	}), _el$23);
	return _el$21;
}
/** The hub in use, with its status: opens the sign-in flow to switch. */
function HubButton(p) {
	const hub = () => p.live().hub;
	var _el$27 = _tmpl$7();
	var _el$28 = _el$27.firstChild;
	var _el$29 = _el$28.firstChild;
	var _el$30 = _el$29.nextSibling;
	var _el$31 = _el$28.nextSibling;
	var _el$32 = _el$31.firstChild;
	var _el$33 = _el$32.nextSibling;
	var _el$34 = _el$33.firstChild;
	var _el$35 = _el$34.nextSibling;
	_el$27._$$click = () => openSignIn(p.ctx);
	_$insert(_el$32, () => {
		return hub()?.name;
	});
	_$insert(_el$33, () => {
		return p.live().transport;
	}, _el$34);
	_$insert(_el$33, () => {
		return hub()?.user?.name ?? hub()?.principal;
	}, _el$35);
	_$insert(_el$27, (() => {
		var _c$7 = _$memo(() => {
			return !!p.live().connections;
		});
		return () => {
			return _c$7() ? (() => {
				var _el$36 = _tmpl$8();
				_$insert(_el$36, _$createComponent(Icon, {
					name: "chevrons",
					size: "sm"
				}));
				return _el$36;
			})() : void 0;
		};
	})(), null);
	_$effect(() => {
		return {
			e: !p.live().connections,
			t: hub()?.url,
			a: BRAND.icon,
			o: _$readShallow(["sp-dot", dotFor(p.live().status)])
		};
	}, ({ e, t, a, o }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$27, "disabled", e);
		t !== _p$?.t && _$setAttribute(_el$27, "title", t);
		a !== _p$?.a && _$setAttribute(_el$29, "src", a);
		_$className(_el$30, o, _p$?.o);
	});
	return _el$27;
}
/** This computer's hub and the saved ones: pick one to switch, or forget it. */
function Hubs(p) {
	const conn = () => p.live().connections;
	const remote = () => !!p.live().hub?.remote;
	const dot = () => ["sp-dot", dotFor(p.live().status)];
	const pick = (h, current) => {
		if (current) return;
		// A hub saved without a sign-in goes through the sign-in flow instead of failing.
		if (h.signedIn === false && h.baseUrl) openSignIn(p.ctx, { hub: {
			url: h.baseUrl,
			name: h.name
		} });
		else void conn().selectProfile(h.id);
	};
	var _el$37 = _tmpl$9();
	var _el$38 = _el$37.firstChild;
	var _el$39 = _el$38.nextSibling;
	var _el$40 = _el$39.nextSibling;
	_$insert(_el$37, (() => {
		var _c$8 = _$memo(() => {
			return !!p.live().local;
		});
		return () => {
			return _c$8() ? (() => {
				var _el$41 = _tmpl$10();
				var _el$42 = _el$41.firstChild;
				_el$41._$$click = () => remote() && void conn().useLocal();
				_$effect(() => {
					return {
						e: remote() ? undefined : "page",
						t: _$readShallow(remote() ? "sp-dot sp-dot--idle" : dot())
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$41, "aria-current", e);
					_$className(_el$42, t, _p$?.t);
				});
				return _el$41;
			})() : void 0;
		};
	})(), _el$39);
	_$insert(_el$37, _$createComponent(For, {
		get each() {
			return hubProfiles(conn().profiles);
		},
		children: (h) => {
			const current = () => h.id === conn().activeProfileId && (remote() || h.kind !== "direct");
			var _el$43 = _tmpl$11();
			var _el$44 = _el$43.firstChild;
			var _el$45 = _el$44.firstChild;
			var _el$46 = _el$45.nextSibling;
			var _el$47 = _el$46.nextSibling;
			var _el$48 = _el$44.nextSibling;
			var _ref$ = itemMenu(() => [...current() ? [] : [{
				label: h.signedIn === false ? "Sign in" : "Switch to it",
				run: () => pick(h, false)
			}], {
				label: "Forget",
				danger: true,
				run: () => void forgetHub(p.ctx, h)
			}], { label: `${h.name} actions` });
			(typeof _ref$ === "function" || Array.isArray(_ref$)) && _$ref(() => {
				return _ref$;
			}, _el$43);
			_el$44._$$click = () => pick(h, current());
			_$insert(_el$46, () => {
				return h.name;
			});
			_$insert(_el$47, (() => {
				var _c$9 = _$memo(() => {
					return h.signedIn === false;
				});
				return () => {
					return _c$9() ? "signed out" : kindLabel(h.kind);
				};
			})());
			_$insert(_el$48, _$createComponent(IconButton, {
				icon: "x",
				size: "sm",
				get label() {
					return `Forget ${h.name}`;
				},
				onClick: () => void forgetHub(p.ctx, h)
			}));
			_$effect(() => {
				return {
					e: h.baseUrl ?? h.peer?.url ?? "",
					t: current() ? "page" : undefined,
					a: _$readShallow(current() ? dot() : "sp-dot sp-dot--idle")
				};
			}, ({ e, t, a }, _p$) => {
				e !== _p$?.e && _$setAttribute(_el$44, "title", e);
				t !== _p$?.t && _$setAttribute(_el$44, "aria-current", t);
				_$className(_el$45, a, _p$?.a);
			});
			return _el$43;
		}
	}), _el$40);
	return _el$37;
}
/** The corner pill of an app that owns the window: Sparrow, its status, and Ctrl+. to tab out. */
export function SwitcherPill(p) {
	var _el$49 = _tmpl$12();
	var _el$50 = _el$49.firstChild;
	var _el$51 = _el$50.nextSibling;
	_el$49._$$click = () => p.onOpen();
	_$insert(_el$49, _$createComponent(Kbd, { keys: "mod+." }), null);
	_$effect(() => {
		return {
			e: p.hidden?.(),
			t: BRAND.pixel,
			a: _$readShallow(["sp-dot", dotFor(p.status())])
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$49, "hidden", e);
		t !== _p$?.t && _$setAttribute(_el$50, "src", t);
		_$className(_el$51, a, _p$?.a);
	});
	return _el$49;
}
_$delegateEvents(["click"]);
