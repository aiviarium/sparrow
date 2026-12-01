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
var _tmpl$2 = /* @__PURE__ */ _$template(`<section class=sp-main><header class=sp-main__head><h1 class=sp-main__title></h1><div class=sp-main__end><!><!><!><!></div></header><div class=sp-main__row><div class=sp-main__body><div class=sp-main__inner>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=sp-workspace__row><!><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-sidebar__foot>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<button type=button class=sp-hub><span class=sp-hub__mark><img alt><span></span></span><span class=sp-hub__text><span class=sp-hub__name></span><span class=sp-hub__sub> · <!>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span class=sp-hub__chev>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<nav class=sp-nav aria-label=Hubs><div class=sp-nav__label>Hubs</div><!><!>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<button type=button class=sp-nav__item><span></span><span class=sp-nav__text>This computer</span><span class=sp-nav__meta>embedded`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div class=sp-nav__row><button type=button class=sp-nav__item><span></span><span class=sp-nav__text></span><span class=sp-nav__meta></span></button><span class=sp-nav__action>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<button type=button class="sp-ui sp-fab"title="Sparrow (Ctrl+.)"><img alt><span></span><span>Sparrow`);
/// <reference lib="dom" />
// The console: the dense renderer, as a Solid component. A sidebar with the hub, Sparrow's own screens, the places
// modules register (nav.sidebar(), spec/ui.md 5.12) and the saved hubs; a head with the history arrows and the title;
// and the open screen or place. The logic that decides what it shows stays in hub-ui.ts and kit/nav.ts.
import { For, Show, createComponent, createEffect, createMemo, createSignal, onCleanup, onSettled, untrack } from "solid-js";
import { BRAND } from "./common.js";
import { PlaceArea } from "./kit/area.js";
import { Button, Icon, IconButton } from "./kit/kit.js";
import { Kbd } from "./kit/primitives.js";
import { HistoryArrows, NavSidebar } from "./kit/navigation.js";
import { CommandPalette, PanelRail, Split } from "./kit/shell.js";
import { escLayer } from "./kit/layers.js";
import { appearance } from "./kit/appearance.js";
import { bindNavKeys } from "./kit/nav.js";
import { root } from "./kit/root.js";
import { mountPerf } from "./perf.js";
import { openSignIn } from "./sign-in.js";
import { forgetHub, hubProfiles, kindLabel } from "./hub-ui.js";
import { errText } from "./common.js";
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
	/** The modules' places, marked only while the console shows a place. Untitled first section: Apps. */
	const sidebar = createMemo(() => {
		const s = nav.sidebar();
		return {
			...s,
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
	const title = () => {
		if (inPlace()) {
			const id = nav.current()?.place;
			return id && c.places.get(id)?.label || "Apps";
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
	// History, the stepper and lenses (spec/ui.md 5.10), Ctrl+K for the palette. What the console opens beside the view
	// goes on the Esc stack, so Escape closes the newest first and leaves a dialog's own Escape alone.
	const [palette, setPalette] = createSignal(false);
	onCleanup(bindNavKeys(nav));
	const onKey = (e) => {
		const mod = (e.ctrlKey || e.metaKey) && !e.altKey;
		if (!mod || e.defaultPrevented || e.key.toLowerCase() !== "k") return;
		e.preventDefault();
		if (e.shiftKey) {
			if (conn()) openSignIn(ctx);
		} else setPalette(true);
	};
	window.addEventListener("keydown", onKey);
	onCleanup(() => window.removeEventListener("keydown", onKey));
	createEffect(() => inPlace() ? nav.panel() : undefined, (id) => id ? escLayer(() => nav.closePanel()) : undefined);
	createEffect(() => inPlace() && nav.side() ? 1 : 0, (on) => on ? escLayer(() => nav.closeSide()) : undefined);
	// ---------- the palette ----------
	const pickHub = (h) => {
		if (h.signedIn === false && h.baseUrl) openSignIn(ctx, { hub: {
			url: h.baseUrl,
			name: h.name
		} });
		else void ctx.connections?.selectProfile(h.id).catch((e) => root.overlays.toast({
			title: `Could not switch to ${h.name}`,
			description: errText(e),
			tone: "danger"
		}));
	};
	const search = (q) => {
		const out = [{
			title: "Places",
			commands: c.places.list().map((p) => ({
				id: `p:${p.id}`,
				label: p.label,
				icon: p.icon,
				hint: p.group,
				run: () => (nav.go(p.id), show("place"))
			}))
		}, {
			title: "Hub",
			commands: props.screens().map((s) => ({
				id: `h:${s.id}`,
				label: s.title,
				icon: s.icon,
				hint: s.sub,
				run: () => show(s.id)
			}))
		}];
		if (q) {
			for (const p of c.places.list()) {
				const recs = p.records?.() ?? [];
				if (recs.length) {
					out.push({
						title: p.label,
						commands: recs.map((r) => ({
							id: `r:${p.id}:${r.ref.kind}:${r.ref.id}`,
							label: r.label,
							hint: r.meta,
							icon: r.icon ?? p.icon,
							run: () => (nav.open(r.ref, { place: p.id }), show("place"))
						}))
					});
				}
			}
			const hubs = hubProfiles(ctx.connections?.profiles);
			if (hubs.length) out.push({
				title: "Hubs",
				commands: hubs.map((h) => ({
					id: `hub:${h.id}`,
					label: h.name,
					hint: h.baseUrl,
					icon: "globe",
					run: () => pickHub(h)
				}))
			});
		}
		return out;
	};
	const actions = () => [{
		title: "Commands",
		commands: c.commands.list().filter((x) => x.when?.() !== false).map((x) => ({
			id: `c:${x.id}`,
			label: x.label,
			icon: x.icon ?? "command",
			shortcut: x.shortcut,
			hint: x.group,
			run: () => x.run()
		}))
	}, {
		title: "Sparrow",
		commands: [
			...props.onImmersive ? [{
				id: "s:immersive",
				label: "Immersive view",
				icon: "expand",
				shortcut: "mod+b",
				run: () => props.onImmersive()
			}] : [],
			...conn() ? [{
				id: "s:hub",
				label: "Switch hub",
				icon: "globe",
				shortcut: "mod+shift+k",
				run: () => openSignIn(ctx)
			}] : [],
			{
				id: "s:theme",
				label: "Switch theme",
				icon: "sun",
				keywords: ["dark", "light"],
				run: () => appearance().toggleTheme()
			},
			{
				id: "s:refresh",
				label: "Refresh",
				icon: "refresh",
				run: () => props.onRefresh()
			}
		]
	}];
	const lenses = () => nav.lenses().filter((l) => !l.hidden || l.current).map((l) => ({
		id: `l:${l.id}`,
		label: l.label,
		icon: l.icon,
		hint: l.current ? "On" : undefined,
		shortcut: l.key ? `mod+${l.key}` : undefined,
		run: () => l.put()
	}));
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
				var _el$23 = _tmpl$4();
				_$insert(_el$23, _$createComponent(Button, {
					variant: "primary",
					icon: "plus",
					onClick: () => openSignIn(ctx),
					children: "Connect a hub"
				}));
				return _el$23;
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
	var _el$17 = _el$10.nextSibling;
	var _el$18 = _el$17.firstChild;
	var _el$19 = _el$18.firstChild;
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
	_$insert(_el$11, title);
	_$insert(_el$12, (() => {
		var _c$3 = _$memo(() => {
			return !!props.onImmersive;
		});
		return () => {
			return _c$3() ? _$createComponent(Button, {
				variant: "ghost",
				size: "sm",
				icon: "expand",
				title: "Ctrl B",
				onClick: () => props.onImmersive(),
				children: "Immersive"
			}) : void 0;
		};
	})(), _el$13);
	_$insert(_el$12, _$createComponent(Button, {
		variant: "ghost",
		size: "sm",
		icon: "refresh",
		onClick: () => props.onRefresh(),
		children: "Refresh"
	}), _el$14);
	_$insert(_el$12, (() => {
		var _c$4 = _$memo(() => {
			return !!conn();
		});
		return () => {
			return _c$4() ? _$createComponent(Button, {
				size: "sm",
				onClick: () => openSignIn(ctx),
				get children() {
					return ["Switch hub ", _$createComponent(Kbd, { keys: "mod+shift+k" })];
				}
			}) : void 0;
		};
	})(), _el$15);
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
	}), _el$16);
	_$ref(() => {
		return (el) => scroller = el;
	}, _el$18);
	_$insert(_el$19, (() => {
		var _c$5 = _$memo(() => {
			return !!inPlace();
		});
		return () => {
			return _c$5() ? _$createComponent(PlaceArea, {}) : _$createComponent(Show, {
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
	_$insert(_el$17, _$createComponent(PanelRail, {
		get panels() {
			return panels();
		},
		get open() {
			return nav.panel();
		},
		onToggle: (id) => nav.panel() === id ? nav.closePanel() : nav.openPanel(id)
	}), null);
	const mainEl = _el$9;
	var _el$20 = _tmpl$3();
	var _el$21 = _el$20.firstChild;
	var _el$22 = _el$21.nextSibling;
	_$insert(_el$20, _$createComponent(Split, {
		id: "console",
		size: "240px",
		min: "200px",
		max: "420px",
		label: "Resize the sidebar",
		first: sidebarEl,
		second: mainEl
	}), _el$21);
	_$insert(_el$20, _$createComponent(CommandPalette, {
		get open() {
			return palette();
		},
		onClose: () => setPalette(false),
		search,
		get actions() {
			return actions();
		},
		get lenses() {
			return lenses();
		},
		placeholder: "Go to, search, or > for commands"
	}), _el$22);
	return _el$20;
}
/** The hub in use, with its status: opens the sign-in flow to switch. */
function HubButton(p) {
	const hub = () => p.live().hub;
	var _el$24 = _tmpl$5();
	var _el$25 = _el$24.firstChild;
	var _el$26 = _el$25.firstChild;
	var _el$27 = _el$26.nextSibling;
	var _el$28 = _el$25.nextSibling;
	var _el$29 = _el$28.firstChild;
	var _el$30 = _el$29.nextSibling;
	var _el$31 = _el$30.firstChild;
	var _el$32 = _el$31.nextSibling;
	_el$24._$$click = () => openSignIn(p.ctx);
	_$insert(_el$29, () => {
		return hub()?.name;
	});
	_$insert(_el$30, () => {
		return p.live().transport;
	}, _el$31);
	_$insert(_el$30, () => {
		return hub()?.user?.name ?? hub()?.principal;
	}, _el$32);
	_$insert(_el$24, (() => {
		var _c$6 = _$memo(() => {
			return !!p.live().connections;
		});
		return () => {
			return _c$6() ? (() => {
				var _el$33 = _tmpl$6();
				_$insert(_el$33, _$createComponent(Icon, {
					name: "chevrons",
					size: "sm"
				}));
				return _el$33;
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
		e !== _p$?.e && _$setAttribute(_el$24, "disabled", e);
		t !== _p$?.t && _$setAttribute(_el$24, "title", t);
		a !== _p$?.a && _$setAttribute(_el$26, "src", a);
		_$className(_el$27, o, _p$?.o);
	});
	return _el$24;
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
	var _el$34 = _tmpl$7();
	var _el$35 = _el$34.firstChild;
	var _el$36 = _el$35.nextSibling;
	var _el$37 = _el$36.nextSibling;
	_$insert(_el$34, (() => {
		var _c$7 = _$memo(() => {
			return !!p.live().local;
		});
		return () => {
			return _c$7() ? (() => {
				var _el$38 = _tmpl$8();
				var _el$39 = _el$38.firstChild;
				_el$38._$$click = () => remote() && void conn().useLocal();
				_$effect(() => {
					return {
						e: remote() ? undefined : "page",
						t: _$readShallow(remote() ? "sp-dot sp-dot--idle" : dot())
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$38, "aria-current", e);
					_$className(_el$39, t, _p$?.t);
				});
				return _el$38;
			})() : void 0;
		};
	})(), _el$36);
	_$insert(_el$34, _$createComponent(For, {
		get each() {
			return hubProfiles(conn().profiles);
		},
		children: (h) => {
			const current = () => h.id === conn().activeProfileId && (remote() || h.kind !== "direct");
			var _el$40 = _tmpl$9();
			var _el$41 = _el$40.firstChild;
			var _el$42 = _el$41.firstChild;
			var _el$43 = _el$42.nextSibling;
			var _el$44 = _el$43.nextSibling;
			var _el$45 = _el$41.nextSibling;
			_el$41._$$click = () => pick(h, current());
			_$insert(_el$43, () => {
				return h.name;
			});
			_$insert(_el$44, (() => {
				var _c$8 = _$memo(() => {
					return h.signedIn === false;
				});
				return () => {
					return _c$8() ? "signed out" : kindLabel(h.kind);
				};
			})());
			_$insert(_el$45, _$createComponent(IconButton, {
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
				e !== _p$?.e && _$setAttribute(_el$41, "title", e);
				t !== _p$?.t && _$setAttribute(_el$41, "aria-current", t);
				_$className(_el$42, a, _p$?.a);
			});
			return _el$40;
		}
	}), _el$37);
	return _el$34;
}
/** The corner pill of an app that owns the window: Sparrow, its status, and Ctrl+. to tab out. */
export function SwitcherPill(p) {
	var _el$46 = _tmpl$10();
	var _el$47 = _el$46.firstChild;
	var _el$48 = _el$47.nextSibling;
	_el$46._$$click = () => p.onOpen();
	_$insert(_el$46, _$createComponent(Kbd, { keys: "mod+." }), null);
	_$effect(() => {
		return {
			e: p.hidden?.(),
			t: BRAND.pixel,
			a: _$readShallow(["sp-dot", dotFor(p.status())])
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$46, "hidden", e);
		t !== _p$?.t && _$setAttribute(_el$47, "src", t);
		_$className(_el$48, a, _p$?.a);
	});
	return _el$46;
}
_$delegateEvents(["click"]);
