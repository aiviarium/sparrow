import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { spread as _$spread } from "@solidjs/web";
import { mergeProps as _$mergeProps } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { style as _$style } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { addEvent as _$addEvent } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<svg class=sp-icon viewBox="0 0 24 24"aria-hidden=true>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<span class=sp-imm-mark>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-imm-mark__letter>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-imm-keys>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=sp-imm-drawer>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=sp-imm><div class=sp-imm__glow aria-hidden=true></div><header class=sp-imm__top><div class=sp-imm__corner><!><!><!></div><div class="sp-imm__corner sp-imm__corner--end"><!><!></div></header><main class=sp-imm__stage><!><!></main><!><!><!><!>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<label class=sp-imm-omni__box><!><!><!>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<div class=sp-imm-home><div class=sp-imm-hero><img class=sp-imm-hero__mark alt><h1></h1><p><span></span><span class=sp-faint>·</span><!><!></p></div><!><!><!>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<span class=sp-faint>·`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<span class=sp-imm-who><!><!>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<span class=sp-imm-omni__label>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<span class=sp-imm-omni__sub>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<section class=sp-imm-shelf><h2>Apps</h2><div class=sp-imm-tiles>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<section class=sp-imm-shelf><h2>Manage</h2><div class="sp-imm-tiles sp-imm-tiles--small">`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<section class=sp-imm-shelf><h2>Recent</h2><div class=sp-imm-chips>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-tile data-nav><span class=sp-imm-tile__label></span><span class=sp-imm-tile__sub>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<button type=button class="sp-imm-tile sp-imm-tile--small"data-nav><span class=sp-imm-tile__label></span><span class=sp-imm-tile__sub>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-chip data-nav><!><!>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<p class=sp-imm-foot>Press <!> for keys`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class="sp-tabs sp-imm-tabs"role=tablist>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<button type=button class=sp-tab role=tab data-nav>`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<div class="sp-imm-col sp-imm-col--wide"><div class=sp-imm-sheet><div class=sp-imm-sheet__head><h2></h2></div><div class=sp-imm-surface>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<button type=button data-nav><span>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<div class=sp-imm-col><div class=sp-imm-place><h2></h2><!><!></div><!><!><!>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<span class=sp-faint>`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<div class=sp-imm-place__actions>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<div class=sp-imm-rows>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-more data-nav>Everything in <!><!>`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<div class=sp-imm-sheet><div class=sp-imm-surface>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<div class=sp-imm-thing><section class=sp-imm-view></section><div class="sp-imm-rail sp-imm-rail--end"aria-label="View tools"role=toolbar aria-orientation=vertical>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<nav class="sp-imm-rail sp-imm-rail--start"aria-label=Views><!><!>`);
var _tmpl$33 = /* @__PURE__ */ _$template(`<button>`);
var _tmpl$34 = /* @__PURE__ */ _$template(`<div class=sp-imm-view__empty>Nothing more to show for this.`);
var _tmpl$35 = /* @__PURE__ */ _$template(`<div class=sp-imm-view__col><div class="sp-imm-view__body sp-imm-surface">`);
var _tmpl$36 = /* @__PURE__ */ _$template(`<span class=sp-imm__name><b>`);
var _tmpl$37 = /* @__PURE__ */ _$template(`<button><span class=sp-imm__name><b>`);
var _tmpl$38 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm__back aria-label=Back title="Back (Esc)"data-nav>`);
var _tmpl$39 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm__icon aria-label=Menu data-nav>`);
var _tmpl$40 = /* @__PURE__ */ _$template(`<span class=sp-imm__logo><img alt=Sparrow>`);
var _tmpl$41 = /* @__PURE__ */ _$template(`<nav class=sp-imm__crumbs aria-label=Location>`);
var _tmpl$42 = /* @__PURE__ */ _$template(`<button type=button>`);
var _tmpl$43 = /* @__PURE__ */ _$template(`<span aria-current=page>`);
var _tmpl$44 = /* @__PURE__ */ _$template(`<div class=sp-imm__title>`);
var _tmpl$45 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--ghost sp-btn--sm"title="Console (Ctrl B)">Console`);
var _tmpl$46 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--primary sp-btn--sm">Back to <span class="sp-kbd sp-imm-kbd--on">Esc`);
var _tmpl$47 = /* @__PURE__ */ _$template(`<div class=sp-imm__in><!><!><!>`);
var _tmpl$48 = /* @__PURE__ */ _$template(`<nav class=sp-imm-tabbar aria-label=Main><button type=button class=sp-imm-tabbar__item><span>Home</span></button><button type=button class=sp-imm-tabbar__item><span>Search`);
var _tmpl$49 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-tabbar__item><span>`);
/// <reference lib="dom" />
// The immersive renderer: Sparrow's default look, a quiet full-screen home layer in the manner of a TV's. One stage
// shows one thing at a time and depth replaces navigation: home, a place, a thing's card, then a lens or the dense
// sheet. It draws the same places, views and commands as the console (spec/ui.md section 5), which stays the
// fallback for screens that are not used this way; Ctrl+B swaps between the two.
import { For, Show, createComponent, createEffect, createMemo, createSignal, onCleanup, onSettled, untrack } from "solid-js";
import { BRAND, ICONS } from "./common.js";
import { Guarded, PlaceLayer, SegmentView } from "./kit/area.js";
import { bindNavKeys, keyTaken, keyTarget } from "./kit/nav.js";
import { root } from "./kit/root.js";
import { phone } from "./kit/phone.js";
import { Avatar, Kbd, Tooltip } from "./kit/primitives.js";
import { Dialog } from "./kit/kit.js";
import { Sheet } from "./kit/overlays.js";
import { bindContextMenus, itemMenu } from "./kit/menus.js";
import { NavSidebar } from "./kit/navigation.js";
import { Rows } from "./kit/data.js";
import { CommandPalette } from "./kit/shell.js";
import { paletteActions, paletteLenses, paletteSearch } from "./palette-sources.js";
import { Command, CommandEmpty, CommandGroup, CommandGroupLabel, CommandInput, CommandItem, CommandList } from "@ui-sdk/solid/command";
import { MenuContent, MenuGroup, MenuGroupLabel, MenuItem as MenuEntry, Menu as MenuRoot, MenuSeparator, MenuTrigger } from "@ui-sdk/solid/menu";
import { sheetOr } from "./kit/phone.js";
import { edgeSwipe } from "./kit/gestures.js";
const nav = root.nav;
const c = root.contributions;
const RECENT_KEY = "sparrow.ui.recent";
const loadRecent = () => {
	try {
		const v = JSON.parse(localStorage.getItem(RECENT_KEY) || "[]");
		return Array.isArray(v) ? v.slice(0, 8) : [];
	} catch {
		return [];
	}
};
function Ic(props) {
	var _el$ = _tmpl$();
	_$effect(() => {
		return {
			e: !!props.lg,
			t: ICONS[props.name ?? ""] ?? ICONS.circle ?? "<circle cx=\"12\" cy=\"12\" r=\"9\"/>"
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _el$.classList.toggle("sp-imm-icon--lg", e);
		t !== _p$?.t && (_el$.innerHTML = t);
	});
	return _el$;
}
/** An icon if the name is one we draw, else the label's first letter. */
function Mark(props) {
	var _el$2 = _tmpl$2();
	_$insert(_el$2, (() => {
		var _c$ = _$memo(() => {
			return !!(props.icon && ICONS[props.icon]);
		});
		return () => {
			return _c$() ? _$createComponent(Ic, { get name() {
				return props.icon;
			} }) : (() => {
				var _el$3 = _tmpl$3();
				_$insert(_el$3, () => {
					return (props.label || "?").slice(0, 1).toUpperCase();
				});
				return _el$3;
			})();
		};
	})());
	_$effect(() => props.tone, (_v$) => {
		_$setAttribute(_el$2, "data-tone", _v$);
	});
	return _el$2;
}
const dotClass = (tone) => `sp-imm-dot${tone && tone !== "neutral" ? ` sp-imm-dot--${tone}` : ""}`;
const statusTone = (s) => s === "connected" ? "ok" : s === "connecting" || s === "reconnecting" ? "warn" : "danger";
/** Moves focus to the nearest [data-nav] element in a direction, by the centres of their boxes. */
function spatial(scope, dir) {
	const items = Array.from(scope.querySelectorAll("[data-nav], [data-row-key][tabindex=\"0\"]")).filter((e) => e.offsetParent !== null && !e.hasAttribute("disabled"));
	if (!items.length) return false;
	const cur = document.activeElement;
	if (!cur || !items.includes(cur)) {
		items[0].focus();
		return true;
	}
	const r = cur.getBoundingClientRect();
	const cx = r.left + r.width / 2;
	const cy = r.top + r.height / 2;
	let best;
	let bestScore = Infinity;
	for (const e of items) {
		if (e === cur) continue;
		const b = e.getBoundingClientRect();
		const dx = b.left + b.width / 2 - cx;
		const dy = b.top + b.height / 2 - cy;
		const ok = dir === "ArrowUp" ? dy < -4 : dir === "ArrowDown" ? dy > 4 : dir === "ArrowLeft" ? dx < -4 : dx > 4;
		if (!ok) continue;
		const along = dir === "ArrowUp" || dir === "ArrowDown" ? Math.abs(dy) : Math.abs(dx);
		const across = dir === "ArrowUp" || dir === "ArrowDown" ? Math.abs(dx) : Math.abs(dy);
		const score = along + across * 2;
		if (score < bestScore) {
			bestScore = score;
			best = e;
		}
	}
	best?.focus();
	return !!best;
}
const typing = (t) => t instanceof HTMLElement && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName));
export function Immersive(props) {
	const ctx = props.ctx;
	const [tick, setTick] = createSignal(0);
	const [dataTick, setDataTick] = createSignal(0);
	const live = () => (tick(), ctx);
	props.handle({ refresh(data) {
		setTick((n) => n + 1);
		if (data) setDataTick((n) => n + 1);
	} });
	const placeExists = () => {
		const id = nav.current()?.place;
		return !!id && !!c.places.get(id);
	};
	const [screen, setScreen] = createSignal(untrack(placeExists) ? { kind: "nav" } : { kind: "home" });
	const [query, setQuery] = createSignal("");
	const [lens, setLens] = createSignal(untrack(() => nav.current()?.view));
	const [details, setDetails] = createSignal(false);
	const [recent, setRecent] = createSignal(loadRecent());
	let rootEl;
	let omni;
	const remember = (r) => {
		const next = [r, ...recent().filter((x) => x.key !== r.key)].slice(0, 8);
		setRecent(next);
		try {
			localStorage.setItem(RECENT_KEY, JSON.stringify(next));
		} catch {}
	};
	// Navigation that modules start (nav.go, nav.open) brings the stage to it.
	createEffect(() => {
		const seg = nav.current();
		return seg && c.places.get(seg.place) ? `${seg.place}\u0000${seg.ref?.kind ?? ""}\u0000${seg.ref?.id ?? ""}` : "";
	}, (key) => {
		if (!key) {
			if (screen().kind === "nav") setScreen({ kind: "home" });
			return;
		}
		setScreen({ kind: "nav" });
		setLens(nav.current()?.view);
		setDetails(false);
		const seg = nav.current();
		const place = c.places.get(seg.place);
		remember(seg.ref ? {
			key: `r:${seg.place}:${seg.ref.kind}:${seg.ref.id}`,
			label: seg.ref.label ?? seg.ref.id,
			icon: place.icon,
			place: seg.place,
			ref: seg.ref
		} : {
			key: `p:${seg.place}`,
			label: place.label,
			icon: place.icon,
			place: seg.place
		});
	});
	// A view chosen through nav (a lens key, the palette, a module's setView) is the one the stage shows.
	createEffect(() => nav.current()?.view, (v) => {
		if (v !== undefined) setLens(v);
	});
	/** Shows one of a thing's views, through nav, so the history and the trail know it. */
	const pickView = (id) => {
		setLens(id);
		nav.setView(id);
	};
	const goHome = () => {
		setScreen({ kind: "home" });
		setQuery("");
	};
	const goPlace = (id) => {
		nav.go(id);
		setScreen({ kind: "nav" });
		setLens(undefined);
		setDetails(false);
	};
	const openRef = (ref, place) => {
		nav.open(ref, { place });
		setScreen({ kind: "nav" });
	};
	const openHub = (id) => {
		setScreen({
			kind: "hub",
			id
		});
		setQuery("");
		const s = props.screens().find((x) => x.id === id);
		if (s) remember({
			key: `h:${id}`,
			label: s.title,
			icon: s.icon,
			place: `hub:${id}`
		});
	};
	// Places that extend one of Sparrow's own screens (spec/ui.md 5.6) are tabs of it, not apps of their own.
	const screenKey = (id) => id === "secrets" ? "access" : id;
	/** A screen of Sparrow's and the places that extend it, in the order their tabs show. */
	const family = (key) => {
		const h = props.screens().find((x) => screenKey(x.id) === key);
		const ext = c.places.list().filter((p) => p.extends === key).sort((a, b) => (a.order ?? 0) - (b.order ?? 0));
		const before = ext.filter((p) => (p.order ?? 0) < 0).map((p) => ({
			kind: "place",
			id: p.id,
			label: p.label
		}));
		const after = ext.filter((p) => (p.order ?? 0) >= 0).map((p) => ({
			kind: "place",
			id: p.id,
			label: p.label
		}));
		return [
			...before,
			...h ? [{
				kind: "hub",
				id: h.id,
				label: h.tab ?? h.title
			}] : [],
			...after
		];
	};
	const openMember = (m) => m.kind === "hub" ? openHub(m.id) : goPlace(m.id);
	/** Opens a screen of Sparrow's at its first tab. */
	const openScreen = (key) => {
		const first = family(key)[0];
		if (first) openMember(first);
	};
	const seg = () => screen().kind === "nav" ? nav.current() : undefined;
	const place = () => {
		const s = seg();
		return s ? c.places.get(s.place) : undefined;
	};
	const views = createMemo(() => nav.viewsFor(seg()));
	const records = createMemo(() => place()?.records?.() ?? []);
	const record = createMemo(() => {
		const r = seg()?.ref;
		return r ? records().find((x) => x.ref.kind === r.kind && x.ref.id === r.id) : undefined;
	});
	/** One step up the depth: lens to card, card to place, place to home. */
	const up = () => {
		if (query()) {
			setQuery("");
			return true;
		}
		const sc = screen();
		if (sc.kind === "hub") {
			goHome();
			return true;
		}
		if (sc.kind === "nav") {
			if (details()) {
				setDetails(false);
				return true;
			}
			if (nav.location().stack.length > 1) {
				nav.up();
				return true;
			}
			goHome();
			return true;
		}
		if (props.app) {
			props.app.back();
			return true;
		}
		return false;
	};
	// ---------- omnibar ----------
	const results = createMemo(() => {
		const raw = query().trim();
		const s = raw.toLowerCase();
		if (!s) return [];
		const has = (x) => !!x && x.toLowerCase().includes(s);
		const out = [];
		for (const p of c.places.list()) if (has(p.label)) out.push({
			group: "Places",
			label: p.label,
			sub: p.group,
			icon: p.icon,
			run: () => goPlace(p.id)
		});
		for (const p of c.places.list()) {
			for (const r of p.records?.() ?? []) {
				if (has(r.label) || has(r.meta)) out.push({
					group: p.label,
					label: r.label,
					sub: r.meta,
					icon: r.icon ?? p.icon,
					run: () => openRef(r.ref, p.id)
				});
			}
		}
		for (const h of props.screens()) if (has(h.title)) out.push({
			group: "Hub",
			label: h.title,
			sub: h.sub,
			icon: h.icon,
			run: () => openHub(h.id)
		});
		for (const cmd of c.commands.list()) {
			if (cmd.when?.() !== false && has(cmd.label)) out.push({
				group: "Commands",
				label: cmd.label,
				sub: cmd.shortcut,
				icon: cmd.icon ?? "command",
				run: () => cmd.run()
			});
		}
		return out.slice(0, 40);
	});
	const runResult = (r) => {
		if (!r) return;
		setQuery("");
		r.run();
	};
	// Results grouped in the order they were found; each one's value is its index in results().
	const resultGroups = createMemo(() => {
		const out = [];
		results().forEach((r, i) => {
			const last = out[out.length - 1];
			if (last?.name === r.group) last.items.push({
				r,
				i
			});
			else out.push({
				name: r.group,
				items: [{
					r,
					i
				}]
			});
		});
		return out;
	});
	const onOmniKey = (e) => {
		if (e.key !== "Escape") return;
		e.preventDefault();
		if (query()) setQuery("");
		else omni?.blur();
	};
	const focusOmni = () => {
		// A phone searches in a screen of its own; the omnibar is for a keyboard.
		if (phone()) {
			setPalette(true);
			return;
		}
		if (screen().kind !== "home") goHome();
		queueMicrotask(() => omni?.focus());
	};
	// ---------- actions menu ----------
	// A record's actions open where it was right-clicked or long-pressed, or with the menu key or Shift F10 on it
	// (kit/menus.tsx). Nothing shows them otherwise, so rows and rails stay quiet. A module's own content keeps its
	// own menus: the thing's actions are on its rails, not over its view.
	onCleanup(bindContextMenus());
	/** A place's actions, run from its tile: its dialogs live in its layer, drawn once the place is shown. */
	const placeActions = (p) => (p.actions?.() ?? []).map((a) => ({
		...a,
		run: () => {
			goPlace(p.id);
			setTimeout(() => a.run(), 0);
		}
	}));
	// ---------- keys ----------
	const [keysShown, setKeysShown] = createSignal(false);
	const [palette, setPalette] = createSignal(false);
	const [drawer, setDrawer] = createSignal(false);
	const onThing = () => !!seg()?.ref;
	const onKey = (e) => {
		const active = document.activeElement;
		// Only while the stage has focus: a dialog or flow that took it handles its own keys.
		if (active && active !== document.body && !rootEl.contains(active)) return;
		// A key a module's editor, a field, a menu or a dialog took is theirs, and so are Ctrl+B and Ctrl+K in a text
		// field (5.14). Escape that closed a menu has already put focus back here, so the check is on the event.
		if (keyTaken(e)) return;
		const mod = e.ctrlKey || e.metaKey;
		const inText = typing(keyTarget(e));
		if (mod && e.shiftKey && !e.altKey && e.key.toLowerCase() === "p") {
			e.preventDefault();
			setPalette(true);
			return;
		}
		if (mod && !e.shiftKey && !inText && e.key.toLowerCase() === "b") {
			e.preventDefault();
			props.onConsole();
			return;
		}
		if (mod && !e.shiftKey && !inText && e.key.toLowerCase() === "k") {
			e.preventDefault();
			focusOmni();
			return;
		}
		if (props.app && mod && e.key === ".") {
			e.preventDefault();
			props.app.back();
			return;
		}
		if (inText || mod || e.altKey) return;
		if (keysShown()) {
			if (e.key === "Escape" || e.key === "?") {
				e.preventDefault();
				setKeysShown(false);
			}
			return;
		}
		// Inside a module's or the hub's own content, keys are theirs.
		if (active instanceof HTMLElement && active.closest(".sp-imm-surface")) {
			if (e.key === "Escape" && up()) e.preventDefault();
			return;
		}
		if (e.key === "?") {
			e.preventDefault();
			setKeysShown(true);
			return;
		}
		if (e.key === "Escape" || e.key === "Backspace") {
			if (up()) e.preventDefault();
			return;
		}
		const s = seg();
		if (e.key.startsWith("Arrow")) {
			if (spatial(rootEl, e.key)) e.preventDefault();
			return;
		}
		if (onThing() && /^[1-9]$/.test(e.key)) {
			const v = views()[Number(e.key) - 1];
			if (v) {
				e.preventDefault();
				pickView(v.id);
			}
			return;
		}
		if (s && !s.ref && (e.key === "d" || e.key === "D")) {
			e.preventDefault();
			setDetails((x) => !x);
			return;
		}
		if (screen().kind === "home" && e.key.length === 1 && /\S/.test(e.key)) {
			// Typing on home starts a search.
			omni?.focus();
		}
	};
	window.addEventListener("keydown", onKey);
	// History and lenses (spec/ui.md 5.10), as in the console.
	onCleanup(bindNavKeys(nav));
	// Marks the area that scrolls for a moment, so its scrollbar shows only then.
	const scrolling = new Map();
	const onScroll = (e) => {
		const el = e.target;
		if (!(el instanceof HTMLElement) || !el.matches(".sp-imm__stage, .sp-imm-view")) return;
		el.classList.add("sp-imm--scrolling");
		clearTimeout(scrolling.get(el));
		scrolling.set(el, setTimeout(() => {
			el.classList.remove("sp-imm--scrolling");
			scrolling.delete(el);
		}, 900));
	};
	document.addEventListener("scroll", onScroll, true);
	onCleanup(() => {
		document.removeEventListener("scroll", onScroll, true);
		for (const t of scrolling.values()) clearTimeout(t);
	});
	onCleanup(() => window.removeEventListener("keydown", onKey));
	onSettled(() => {
		if (props.app) omni?.focus();
	});
	// ---------- chrome ----------
	const crumbs = createMemo(() => {
		const out = [];
		const sc = screen();
		if (sc.kind === "hub") out.push({ label: props.screens().find((x) => x.id === sc.id)?.title ?? sc.id });
		if (sc.kind === "nav") {
			const stack = nav.location().stack;
			const ext = stack[0] ? c.places.get(stack[0].place)?.extends : undefined;
			const h = ext ? props.screens().find((x) => screenKey(x.id) === ext) : undefined;
			const own = stack[0] ? c.places.get(stack[0].place)?.label : undefined;
			if (ext && (h?.title ?? ext) !== own) out.push({
				label: h?.title ?? ext,
				run: () => openScreen(ext)
			});
			for (const cr of nav.trail()) out.push({
				label: cr.view ? `${cr.label}: ${cr.view}` : cr.label,
				run: cr.go
			});
		}
		return out;
	});
	const keyList = createMemo(() => {
		const s = seg();
		const out = [
			["Ctrl K", "Search"],
			["Arrows", "Move"],
			["Enter", "Open"],
			["Esc", "Up"]
		];
		out.push(["Menu", "Actions (or right-click)"]);
		if (s?.ref) out.push(["1–9", "A view"]);
		else if (s) out.push(["D", "Everything in the place"]);
		out.push(["Ctrl B", "Console"]);
		if (props.app) out.push(["Ctrl .", `Back to ${props.app.name}`]);
		out.push(["?", "These keys"]);
		return out;
	});
	// The view a thing shows is not part of the key: switching views changes the content, not the screen.
	const stageKey = createMemo(() => {
		const sc = screen();
		const s = seg();
		return sc.kind === "nav" ? `n:${s?.place}:${s?.ref?.kind ?? ""}:${s?.ref?.id ?? ""}:${details()}` : sc.kind === "hub" ? `h:${sc.id}` : "home";
	});
	const hub = () => live().hub;
	const status = () => live().status;
	const onPhone = () => phone();
	/**
	* A thing's views for the rail's "more" menu: under their lenses' names, so a lens is put on by picking one of its
	* views, then the views in no lens. Hidden lenses are left out unless one is on.
	*/
	const viewGroups = createMemo(() => {
		if (screen().kind !== "nav") return [];
		const s = seg();
		if (!s?.ref) return [];
		const kind = s.ref.kind;
		const lenses = nav.lensesOf(kind);
		if (!lenses.length) return [];
		const shown = views().find((x) => x.id === lens()) ?? views()[0];
		const all = c.views.list().filter((x) => x.for === kind);
		const item = (x) => ({
			label: x.label,
			icon: x.icon,
			current: x.id === shown?.id,
			run: () => pickView(x.id)
		});
		const hidden = nav.lensPrefs(kind).hidden;
		const on = nav.lensOf(s)?.id;
		const groups = [];
		for (const l of lenses) {
			if (hidden.includes(l.id) && l.id !== on) continue;
			const items = l.views.map((id) => all.find((x) => x.id === id)).filter((x) => !!x).map(item);
			if (items.length) groups.push({
				title: l.label,
				items
			});
		}
		const lensed = new Set(lenses.flatMap((l) => l.views));
		const loose = all.filter((x) => !lensed.has(x.id));
		if (loose.length) groups.push({ items: loose.map(item) });
		return groups;
	});
	/** Whether some of a thing's views are off its rail (those of the lenses that are off), so the rail ends in "more". */
	const moreViews = createMemo(() => viewGroups().reduce((n, g) => n + g.items.length, 0) > views().length);
	/**
	* The head's title: on a thing, the view shown over the thing's name (its views are on the rail); on a place root
	* with several views, a button that opens them. Never the thing's actions: those are in its context menu.
	*/
	const picker = createMemo(() => {
		if (screen().kind !== "nav") return undefined;
		const s = seg();
		if (!s) return undefined;
		if (s.ref) {
			const shown = views().find((x) => x.id === lens()) ?? views()[0];
			return {
				title: shown?.label ?? "",
				sub: record()?.label ?? s.ref.label ?? s.ref.id,
				groups: []
			};
		}
		const choices = nav.lenses().filter((l) => !l.hidden || l.current);
		if (choices.length < 2) return undefined;
		return {
			title: choices.find((l) => l.current)?.label ?? "",
			sub: place()?.label,
			groups: [{ items: choices.map((l) => ({
				label: l.label,
				icon: l.icon,
				current: l.current,
				run: () => l.put()
			})) }]
		};
	});
	/** Where the phone's bottom bar marks you: home, a hub screen's family, or nothing (a place of its own). */
	const tabAt = createMemo(() => {
		const sc = screen();
		if (sc.kind === "home") return "home";
		if (sc.kind === "hub") return screenKey(sc.id);
		const ext = c.places.get(nav.location().stack[0]?.place ?? "")?.extends;
		return ext ?? "";
	});
	// ---------- phone: search, the drawer, panels, pushed screens ----------
	const hooks = {
		ctx,
		screens: () => props.screens(),
		openScreen: (id) => openScreen(screenKey(id)),
		openPlace: (id) => goPlace(id),
		openRecord: (ref, place) => openRef(ref, place),
		get swap() {
			return phone() ? undefined : {
				label: "Console",
				icon: "sidebar",
				run: () => props.onConsole()
			};
		},
		panels: () => screen().kind === "nav"
	};
	const paletteSearchFn = paletteSearch(hooks);
	/** The console's sidebar as the phone's drawer: Sparrow's screens, then the places (spec/ui.md 5.12). */
	const toNav = (r) => ({
		...r,
		open: () => {
			r.open();
			setScreen({ kind: "nav" });
		}
	});
	const drawerSidebar = createMemo(() => {
		const sb = nav.sidebar();
		return {
			...sb,
			sections: sb.sections.map((sec, i) => ({
				...sec,
				title: sec.title ?? (i === 0 && !sb.up ? "Apps" : undefined),
				rows: sec.rows.map(toNav)
			}))
		};
	});
	const drawerTop = createMemo(() => [{
		id: "sparrow",
		rows: [{
			id: "home",
			label: "Home",
			icon: "home",
			current: screen().kind === "home",
			open: goHome
		}, ...props.screens().filter((h) => screenKey(h.id) === h.id || !props.screens().some((x) => x !== h && screenKey(x.id) === screenKey(h.id))).map((h) => ({
			id: h.id,
			label: h.title,
			icon: h.icon,
			current: tabAt() === screenKey(h.id),
			open: () => openScreen(screenKey(h.id))
		}))]
	}]);
	const closeDrawerOnPick = (e) => {
		if (e.target.closest(".sp-side__open, .sp-side__heading-open, .sp-side__up")) setDrawer(false);
	};
	// A panel opens as a sheet: from the bottom on a phone, at the end elsewhere (spec/ui.md 5.13).
	const openPanel = createMemo(() => {
		const id = nav.panel();
		return id ? c.panels.get(id) : undefined;
	});
	// Going deeper pushes the new screen in from the side, and going up pops it back.
	const depth = createMemo(() => {
		const sc = screen();
		if (sc.kind === "home") return 0;
		if (sc.kind === "hub") return 1;
		return nav.location().stack.length + (details() ? 1 : 0);
	});
	let lastDepth = 0;
	const direction = createMemo(() => {
		const d = depth();
		const out = d > lastDepth ? "push" : d < lastDepth ? "pop" : "none";
		lastDepth = d;
		return out;
	});
	let stageEl;
	const [swipe, setSwipe] = createSignal(0);
	onSettled(() => edgeSwipe(stageEl, {
		enabled: () => onPhone() && screen().kind !== "home",
		onProgress: setSwipe,
		onBack: () => up()
	}));
	var _el$4 = _tmpl$6();
	var _el$5 = _el$4.firstChild;
	var _el$6 = _el$5.nextSibling;
	var _el$7 = _el$6.firstChild;
	var _el$8 = _el$7.firstChild;
	var _el$9 = _el$8.nextSibling;
	var _el$10 = _el$9.nextSibling;
	var _el$11 = _el$7.nextSibling;
	var _el$12 = _el$11.firstChild;
	var _el$13 = _el$12.nextSibling;
	var _el$14 = _el$6.nextSibling;
	var _el$15 = _el$14.firstChild;
	var _el$17 = _el$15.nextSibling;
	var _el$18 = _el$14.nextSibling;
	var _el$19 = _el$18.nextSibling;
	var _el$21 = _el$19.nextSibling;
	var _el$22 = _el$21.nextSibling;
	var _ref$ = rootEl;
	typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
		return _ref$;
	}, _el$4) : rootEl = _el$4;
	_$insert(_el$7, (() => {
		var _c$2 = _$memo(() => {
			return screen().kind !== "home";
		});
		return () => {
			return _c$2() ? (() => {
				var _el$113 = _tmpl$38();
				_el$113._$$click = () => up();
				_$insert(_el$113, _$createComponent(Ic, {
					name: "chevron-left",
					lg: true
				}));
				return _el$113;
			})() : _$createComponent(Show, {
				get when() {
					return onPhone();
				},
				get children() {
					var _el$114 = _tmpl$39();
					_el$114._$$click = () => setDrawer(true);
					_$insert(_el$114, _$createComponent(Ic, {
						name: "menu",
						lg: true
					}));
					_$effect(() => drawer() ? "true" : "false", (_v$) => {
						_$setAttribute(_el$114, "aria-expanded", _v$);
					});
					return _el$114;
				}
			});
		};
	})(), _el$8);
	_$insert(_el$7, (() => {
		var _c$3 = _$memo(() => {
			return screen().kind === "home";
		});
		return () => {
			return _c$3() ? (() => {
				var _el$115 = _tmpl$40();
				var _el$116 = _el$115.firstChild;
				_$effect(() => BRAND.icon, (_v$) => {
					_$setAttribute(_el$116, "src", _v$);
				});
				return _el$115;
			})() : void 0;
		};
	})(), _el$9);
	_$insert(_el$7, (() => {
		var _c$4 = _$memo(() => {
			return !picker();
		});
		return () => {
			return _c$4() ? (() => {
				var _el$117 = _tmpl$41();
				_$insert(_el$117, _$createComponent(For, {
					get each() {
						return crumbs();
					},
					children: (cr, i) => [_$memo(() => {
						return _$memo(() => {
							return i() > 0;
						})() ? _$createComponent(Ic, { name: "chevron-right" }) : void 0;
					}), _$memo(() => {
						return _$memo(() => {
							return !!cr.run;
						})() ? (() => {
							var _el$118 = _tmpl$42();
							_el$118._$$click = () => cr.run();
							_$insert(_el$118, () => {
								return cr.label;
							});
							return _el$118;
						})() : (() => {
							var _el$119 = _tmpl$43();
							_$insert(_el$119, () => {
								return cr.label;
							});
							return _el$119;
						})();
					})]
				}));
				return _el$117;
			})() : void 0;
		};
	})(), _el$10);
	_$insert(_el$6, (() => {
		var _c$5 = _$memo(() => {
			return !!picker();
		});
		return () => {
			return _c$5() ? (() => {
				var _el$120 = _tmpl$44();
				_$insert(_el$120, (() => {
					var _c$24 = _$memo(() => {
						return !!picker().groups.length;
					});
					return () => {
						return _c$24() ? _$createComponent(Picker, {
							get title() {
								return picker().title;
							},
							get sub() {
								return picker().sub;
							},
							get groups() {
								return picker().groups;
							}
						}) : _$createComponent(TitleText, {
							get title() {
								return picker().title;
							},
							get sub() {
								return picker().sub;
							}
						});
					};
				})());
				return _el$120;
			})() : void 0;
		};
	})(), _el$11);
	_$insert(_el$11, (() => {
		var _c$6 = _$memo(() => {
			return !!(screen().kind === "home" && !onPhone());
		});
		return () => {
			return _c$6() ? (() => {
				var _el$121 = _tmpl$45();
				var _el$122 = _el$121.firstChild;
				_el$121._$$click = () => props.onConsole();
				_$insert(_el$121, _$createComponent(Ic, { name: "sidebar" }), _el$122);
				return _el$121;
			})() : void 0;
		};
	})(), _el$12);
	_$insert(_el$11, _$createComponent(Show, {
		get when() {
			return props.app;
		},
		children: (app) => (() => {
			var _el$123 = _tmpl$46();
			var _el$124 = _el$123.firstChild;
			var _el$125 = _el$124.nextSibling;
			_el$123._$$click = () => app().back();
			_$insert(_el$123, () => {
				return app().name;
			}, _el$125);
			return _el$123;
		})()
	}), _el$13);
	var _ref$2 = stageEl;
	typeof _ref$2 === "function" || Array.isArray(_ref$2) ? _$ref(() => {
		return _ref$2;
	}, _el$14) : stageEl = _el$14;
	_$insert(_el$14, _$createComponent(Show, {
		get when() {
			return stageKey();
		},
		keyed: true,
		children: (_key) => (() => {
			// Each screen starts at the top, as a new page does.
			var _el$126 = _tmpl$47();
			var _el$127 = _el$126.firstChild;
			var _el$128 = _el$127.nextSibling;
			var _el$129 = _el$128.nextSibling;
			_$ref(() => {
				return (el) => queueMicrotask(() => el.parentElement?.scrollTo(0, 0));
			}, _el$126);
			_$insert(_el$126, (() => {
				var _c$25 = _$memo(() => {
					return screen().kind === "home";
				});
				return () => {
					return _c$25() ? _$createComponent(Home, {}) : void 0;
				};
			})(), _el$127);
			_$insert(_el$126, _$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return screen().kind === "hub";
					})() ? screen().id : undefined;
				},
				keyed: true,
				children: (id) => _$createComponent(HubSheet, { id })
			}), _el$128);
			_$insert(_el$126, _$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return screen().kind === "nav";
					})() && seg();
				},
				children: (s) => _$memo(() => {
					return _$memo(() => {
						return !!s().ref;
					})() ? _$createComponent(Thing, {}) : _$createComponent(PlaceStage, {});
				})
			}), _el$129);
			_$effect(() => untrack(direction), (_v$) => {
				_$setAttribute(_el$126, "data-dir", _v$);
			});
			return _el$126;
		})()
	}), _el$15);
	_$insert(_el$14, _$createComponent(Dialog, {
		get open() {
			return keysShown();
		},
		onClose: () => setKeysShown(false),
		title: "Keys",
		size: "sm",
		get children() {
			var _el$16 = _tmpl$4();
			_$insert(_el$16, _$createComponent(For, {
				get each() {
					return keyList();
				},
				children: (k) => [_$createComponent(Kbd, { get children() {
					return k[0];
				} }), (() => {
					var _el$130 = _tmpl$30();
					_$insert(_el$130, () => {
						return k[1];
					});
					return _el$130;
				})()]
			}));
			return _el$16;
		}
	}), _el$17);
	_$insert(_el$4, (() => {
		var _c$7 = _$memo(() => {
			return !!onPhone();
		});
		return () => {
			return _c$7() ? (() => {
				var _el$131 = _tmpl$48();
				var _el$132 = _el$131.firstChild;
				var _el$133 = _el$132.firstChild;
				var _el$134 = _el$132.nextSibling;
				var _el$135 = _el$134.firstChild;
				_el$132._$$click = goHome;
				_$insert(_el$132, _$createComponent(Ic, {
					name: "home",
					lg: true
				}), _el$133);
				_el$134._$$click = focusOmni;
				_$insert(_el$134, _$createComponent(Ic, {
					name: "search",
					lg: true
				}), _el$135);
				_$insert(_el$131, _$createComponent(For, {
					get each() {
						return props.screens().filter((h) => screenKey(h.id) === h.id).slice(0, 3);
					},
					children: (h) => (() => {
						var _el$136 = _tmpl$49();
						var _el$137 = _el$136.firstChild;
						_el$136._$$click = () => openScreen(screenKey(h.id));
						_$insert(_el$136, _$createComponent(Ic, {
							get name() {
								return h.icon;
							},
							lg: true
						}), _el$137);
						_$insert(_el$137, () => {
							return h.title;
						});
						_$effect(() => tabAt() === h.id ? "page" : undefined, (_v$) => {
							_$setAttribute(_el$136, "aria-current", _v$);
						});
						return _el$136;
					})()
				}), null);
				_$effect(() => tabAt() === "home" && !query() ? "page" : undefined, (_v$) => {
					_$setAttribute(_el$132, "aria-current", _v$);
				});
				return _el$131;
			})() : void 0;
		};
	})(), _el$18);
	_$insert(_el$4, _$createComponent(CommandPalette, {
		get open() {
			return palette();
		},
		onClose: () => setPalette(false),
		search: paletteSearchFn,
		get actions() {
			return paletteActions(hooks);
		},
		get lenses() {
			return paletteLenses();
		},
		placeholder: "Go to or search",
		label: "Search"
	}), _el$19);
	_$insert(_el$4, _$createComponent(Sheet, {
		get open() {
			return drawer();
		},
		onClose: () => setDrawer(false),
		side: "start",
		get title() {
			return hub()?.name ?? "Sparrow";
		},
		get children() {
			var _el$20 = _tmpl$5();
			_el$20._$$click = closeDrawerOnPick;
			_$insert(_el$20, _$createComponent(NavSidebar, {
				get sidebar() {
					return drawerSidebar();
				},
				get top() {
					return drawerTop();
				},
				label: "Navigation"
			}));
			return _el$20;
		}
	}), _el$21);
	_$insert(_el$4, _$createComponent(Sheet, {
		get open() {
			return !!openPanel();
		},
		onClose: () => nav.closePanel(),
		get side() {
			return onPhone() ? "bottom" : "end";
		},
		get snapPoints() {
			return onPhone() ? [.6, 1] : undefined;
		},
		get title() {
			return openPanel()?.label ?? "";
		},
		get children() {
			return _$createComponent(Show, {
				get when() {
					return openPanel();
				},
				keyed: true,
				children: (pn) => _$createComponent(Guarded, {
					get component() {
						return pn.render;
					},
					get props() {
						return { target: nav.panelTarget() };
					},
					get what() {
						return pn.label;
					}
				})
			});
		}
	}), _el$22);
	_$effect(() => {
		return {
			e: !!props.app,
			t: !!onPhone(),
			a: !!(screen().kind === "nav" && onThing()),
			o: !!(swipe() > 0),
			i: _$readShallow(swipe() > 0 ? { "--imm-swipe": `${swipe()}px` } : undefined)
		};
	}, ({ e, t, a, o, i }, _p$) => {
		e !== _p$?.e && _el$4.classList.toggle("sp-imm--over", e);
		t !== _p$?.t && _el$4.classList.toggle("sp-imm--phone", t);
		a !== _p$?.a && _el$14.classList.toggle("sp-imm__stage--fill", a);
		o !== _p$?.o && _el$14.classList.toggle("sp-imm__stage--swiping", o);
		_$style(_el$14, i, _p$?.i);
	});
	return _el$4;
	// ---------- screens ----------
	function Home() {
		const apps = () => c.places.list().filter((p) => !p.extends && p.section !== "manage");
		// The hub's own screens, then the places listed with them, and a place extending a screen this shell does not
		// offer (settings in a browser) in its stead.
		const manage = () => {
			const keys = new Set(props.screens().map((h) => screenKey(h.id)));
			const places = c.places.list();
			const orphans = new Map();
			for (const p of places) if (p.extends && !keys.has(p.extends) && !orphans.has(p.extends)) orphans.set(p.extends, p);
			return [...props.screens().map((h) => ({
				id: h.id,
				title: h.title,
				sub: h.sub,
				icon: h.icon,
				run: () => openScreen(screenKey(h.id))
			})), ...[...orphans.values(), ...places.filter((p) => p.section === "manage" && !p.extends)].map((p) => ({
				id: p.id,
				title: p.label,
				sub: p.count?.() !== undefined ? `${p.count()} ${p.count() === 1 ? "item" : "items"}` : "",
				icon: p.icon ?? "grid",
				run: () => goPlace(p.id)
			}))];
		};
		var _el$23 = _tmpl$8();
		var _el$24 = _el$23.firstChild;
		var _el$25 = _el$24.firstChild;
		var _el$26 = _el$25.nextSibling;
		var _el$27 = _el$26.nextSibling;
		var _el$28 = _el$27.firstChild;
		var _el$29 = _el$28.nextSibling;
		var _el$30 = _el$29.nextSibling;
		var _el$31 = _el$30.nextSibling;
		var _el$36 = _el$24.nextSibling;
		var _el$37 = _el$36.nextSibling;
		var _el$38 = _el$37.nextSibling;
		_$insert(_el$26, () => {
			return hub()?.name ?? "Sparrow";
		});
		_$insert(_el$27, status, _el$29);
		_$insert(_el$27, () => {
			return live().transport;
		}, _el$30);
		_$insert(_el$27, (() => {
			var _c$8 = _$memo(() => {
				return !!hub()?.principal;
			});
			return () => {
				return _c$8() ? [_tmpl$9(), (() => {
					var _el$40 = _tmpl$10();
					var _el$41 = _el$40.firstChild;
					var _el$42 = _el$41.nextSibling;
					_$insert(_el$40, (() => {
						var _c$12 = _$memo(() => {
							return !!(hub()?.user?.name || hub()?.user?.avatar);
						});
						return () => {
							return _c$12() ? _$createComponent(Avatar, {
								get name() {
									return hub()?.user?.name ?? hub()?.principal ?? "";
								},
								get src() {
									return hub()?.user?.avatar;
								},
								size: "sm",
								decorative: true
							}) : void 0;
						};
					})(), _el$41);
					_$insert(_el$40, () => {
						return hub()?.user?.name ?? hub().principal;
					}, _el$42);
					_$effect(() => hub().principal, (_v$) => {
						_$setAttribute(_el$40, "title", _v$);
					});
					return _el$40;
				})()] : void 0;
			};
		})(), _el$31);
		_$insert(_el$23, _$createComponent(Command, {
			class: "sp-imm-omni",
			get query() {
				return query();
			},
			onQueryChange: (q) => setQuery(q),
			filter: false,
			autoHighlight: true,
			onAction: (v) => runResult(results()[Number(v)]),
			get children() {
				return [(() => {
					var _el$32 = _tmpl$7();
					var _el$33 = _el$32.firstChild;
					var _el$34 = _el$33.nextSibling;
					var _el$35 = _el$34.nextSibling;
					_$insert(_el$32, _$createComponent(Ic, { name: "search" }), _el$33);
					_$insert(_el$32, _$createComponent(CommandInput, {
						ref: (el) => omni = el,
						placeholder: "Go to or search",
						"aria-label": "Search",
						spellcheck: false,
						onKeyDown: onOmniKey
					}), _el$34);
					_$insert(_el$32, (() => {
						var _c$9 = _$memo(() => {
							return !onPhone();
						});
						return () => {
							return _c$9() ? _$createComponent(Kbd, { keys: "mod+k" }) : void 0;
						};
					})(), _el$35);
					return _el$32;
				})(), _$createComponent(CommandList, {
					class: "sp-imm-omni__results",
					get hidden() {
						return !query().trim();
					},
					get children() {
						return [_$createComponent(For, {
							get each() {
								return resultGroups();
							},
							children: (g) => _$createComponent(CommandGroup, {
								class: "sp-imm-omni__section",
								get children() {
									return [_$createComponent(CommandGroupLabel, {
										class: "sp-imm-omni__group",
										get children() {
											return g.name;
										}
									}), _$createComponent(For, {
										get each() {
											return g.items;
										},
										children: (x) => _$createComponent(CommandItem, {
											class: "sp-imm-omni__item",
											get value() {
												return String(x.i);
											},
											get label() {
												return x.r.label;
											},
											get children() {
												return [
													_$createComponent(Ic, { get name() {
														return x.r.icon;
													} }),
													(() => {
														var _el$43 = _tmpl$11();
														_$insert(_el$43, () => {
															return x.r.label;
														});
														return _el$43;
													})(),
													_$createComponent(Show, {
														get when() {
															return x.r.sub;
														},
														get children() {
															var _el$44 = _tmpl$12();
															_$insert(_el$44, () => {
																return x.r.sub;
															});
															return _el$44;
														}
													})
												];
											}
										})
									})];
								}
							})
						}), _$createComponent(CommandEmpty, {
							class: "sp-imm-omni__none",
							get children() {
								return [
									"Nothing matches “",
									_$memo(() => {
										return query().trim();
									}),
									"”."
								];
							}
						})];
					}
				})];
			}
		}), _el$36);
		_$insert(_el$23, (() => {
			var _c$10 = _$memo(() => {
				return !query().trim();
			});
			return () => {
				return _c$10() ? [
					_$createComponent(Show, {
						get when() {
							return apps().length;
						},
						get children() {
							var _el$45 = _tmpl$13();
							var _el$46 = _el$45.firstChild;
							var _el$47 = _el$46.nextSibling;
							_$insert(_el$47, _$createComponent(For, {
								get each() {
									return apps();
								},
								children: (p) => (() => {
									var _el$54 = _tmpl$16();
									var _el$55 = _el$54.firstChild;
									var _el$56 = _el$55.nextSibling;
									_el$54._$$click = () => goPlace(p.id);
									var _ref$3 = itemMenu(() => placeActions(p), { label: `${p.label} actions` });
									(typeof _ref$3 === "function" || Array.isArray(_ref$3)) && _$ref(() => {
										return _ref$3;
									}, _el$54);
									_$insert(_el$54, _$createComponent(Mark, {
										get icon() {
											return p.icon;
										},
										get label() {
											return p.label;
										}
									}), _el$55);
									_$insert(_el$55, () => {
										return p.label;
									});
									_$insert(_el$56, (() => {
										var _c$13 = _$memo(() => {
											return p.count?.() !== undefined;
										});
										return () => {
											return _c$13() ? [
												_$memo(() => {
													return p.count();
												}),
												" ",
												_$memo(() => {
													return p.count() === 1 ? "item" : "items";
												})
											] : void 0;
										};
									})());
									return _el$54;
								})()
							}));
							return _el$45;
						}
					}),
					(() => {
						var _el$48 = _tmpl$14();
						var _el$49 = _el$48.firstChild;
						var _el$50 = _el$49.nextSibling;
						_$insert(_el$50, _$createComponent(For, {
							get each() {
								return manage();
							},
							children: (h) => (() => {
								var _el$57 = _tmpl$17();
								var _el$58 = _el$57.firstChild;
								var _el$59 = _el$58.nextSibling;
								_$addEvent(_el$57, "click", h.run, true);
								_$insert(_el$57, _$createComponent(Mark, {
									get icon() {
										return h.icon;
									},
									get label() {
										return h.title;
									}
								}), _el$58);
								_$insert(_el$58, () => {
									return h.title;
								});
								_$insert(_el$59, () => {
									return h.sub;
								});
								return _el$57;
							})()
						}));
						return _el$48;
					})(),
					_$createComponent(Show, {
						get when() {
							return recent().length;
						},
						get children() {
							var _el$51 = _tmpl$15();
							var _el$52 = _el$51.firstChild;
							var _el$53 = _el$52.nextSibling;
							_$insert(_el$53, _$createComponent(For, {
								get each() {
									return recent();
								},
								children: (r) => (() => {
									var _el$60 = _tmpl$18();
									var _el$61 = _el$60.firstChild;
									var _el$62 = _el$61.nextSibling;
									_el$60._$$click = () => {
										if (r.place.startsWith("hub:")) openHub(r.place.slice(4));
										else if (!c.places.get(r.place)) root.overlays.toast({ title: `${r.label} is not available on this hub` });
										else if (r.ref) {
											// A thing made again has a new id: find it by its name when the old id is gone.
											const recs = c.places.get(r.place).records?.() ?? [];
											const now = recs.find((x) => x.ref.kind === r.ref.kind && x.ref.id === r.ref.id) ?? recs.find((x) => x.ref.kind === r.ref.kind && x.label === r.label);
											openRef(now?.ref ?? r.ref, r.place);
										} else goPlace(r.place);
									};
									_$insert(_el$60, _$createComponent(Ic, { get name() {
										return _$memo(() => {
											return !!(r.icon && ICONS[r.icon]);
										})() ? r.icon : r.ref ? "file" : "apps";
									} }), _el$61);
									_$insert(_el$60, () => {
										return r.label;
									}, _el$62);
									return _el$60;
								})()
							}));
							return _el$51;
						}
					})
				] : void 0;
			};
		})(), _el$37);
		_$insert(_el$23, (() => {
			var _c$11 = _$memo(() => {
				return !onPhone();
			});
			return () => {
				return _c$11() ? (() => {
					var _el$63 = _tmpl$19();
					var _el$64 = _el$63.firstChild;
					var _el$65 = _el$64.nextSibling;
					_$insert(_el$63, _$createComponent(Kbd, { children: "?" }), _el$65);
					return _el$63;
				})() : void 0;
			};
		})(), _el$38);
		_$effect(() => {
			return {
				e: BRAND.icon,
				t: _$readShallow(dotClass(statusTone(status())))
			};
		}, ({ e, t }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$25, "src", e);
			_$className(_el$28, t, _p$?.t);
		});
		return _el$23;
	}
	/** The tabs of a screen of Sparrow's and the places that extend it, when there is more than one. */
	function FamilyTabs(p) {
		const members = () => p.of ? family(p.of) : [];
		return _$memo(() => {
			return _$memo(() => {
				return members().length > 1;
			})() ? (() => {
				var _el$67 = _tmpl$20();
				_$insert(_el$67, _$createComponent(For, {
					get each() {
						return members();
					},
					children: (m) => (() => {
						var _el$68 = _tmpl$21();
						_el$68._$$click = () => m.id !== p.current && openMember(m);
						_$insert(_el$68, () => {
							return m.label;
						});
						_$effect(() => m.id === p.current ? "true" : "false", (_v$) => {
							_$setAttribute(_el$68, "aria-selected", _v$);
						});
						return _el$68;
					})()
				}));
				return _el$67;
			})() : void 0;
		});
	}
	/** A hub screen in a wide sheet. */
	function HubSheet(p) {
		const s = () => props.screens().find((x) => x.id === p.id);
		var _el$69 = _tmpl$22();
		var _el$70 = _el$69.firstChild;
		var _el$71 = _el$70.firstChild;
		var _el$72 = _el$71.firstChild;
		var _el$73 = _el$71.nextSibling;
		_$insert(_el$71, _$createComponent(Mark, {
			get icon() {
				return s()?.icon;
			},
			get label() {
				return s()?.title ?? "";
			}
		}), _el$72);
		_$insert(_el$72, () => {
			return s()?.title;
		});
		_$insert(_el$70, _$createComponent(FamilyTabs, {
			get of() {
				return screenKey(p.id);
			},
			get current() {
				return p.id;
			}
		}), _el$73);
		_$insert(_el$73, _$createComponent(Show, {
			get when() {
				return s();
			},
			keyed: true,
			children: (sc) => createComponent(sc.view, {
				ctx,
				get version() {
					return dataTick();
				}
			})
		}));
		return _el$69;
	}
	/** Menu items as quiet buttons: a record's or a place's actions. */
	function Acts(p) {
		return _$createComponent(For, {
			get each() {
				return p.items;
			},
			children: (m) => (() => {
				var _el$74 = _tmpl$23();
				var _el$75 = _el$74.firstChild;
				_el$74._$$click = (e) => {
					e.stopPropagation();
					m.run();
				};
				_$insert(_el$74, (() => {
					var _c$14 = _$memo(() => {
						return !!(m.icon && ICONS[m.icon]);
					});
					return () => {
						return _c$14() ? _$createComponent(Ic, { get name() {
							return m.icon;
						} }) : void 0;
					};
				})(), _el$75);
				_$insert(_el$75, () => {
					return m.label;
				});
				_$effect(() => {
					return {
						e: _$readShallow([p.cls ?? "sp-imm-act", { [`${p.cls ?? "sp-imm-act"}--danger`]: !!m.danger }]),
						t: m.disabled
					};
				}, ({ e, t }, _p$) => {
					_$className(_el$74, e, _p$?.e);
					t !== _p$?.t && _$setAttribute(_el$74, "disabled", t);
				});
				return _el$74;
			})()
		});
	}
	/** A place: its actions, its records as rows, or its own view when it lists none. D shows the view instead. */
	function PlaceStage() {
		const p = () => place();
		const actions = () => p()?.actions?.() ?? [];
		// A place whose root has several views shows them, with its lenses over them (spec/ui.md 5.9).
		const lensed = () => !!p() && nav.placeViews(p().id).length > 0;
		const rows = () => lensed() ? [] : records();
		var _el$76 = _tmpl$24();
		var _el$77 = _el$76.firstChild;
		var _el$78 = _el$77.firstChild;
		var _el$79 = _el$78.nextSibling;
		var _el$80 = _el$79.nextSibling;
		var _el$81 = _el$77.nextSibling;
		var _el$82 = _el$81.nextSibling;
		var _el$83 = _el$82.nextSibling;
		_$insert(_el$77, _$createComponent(Mark, {
			get icon() {
				return p()?.icon;
			},
			get label() {
				return p()?.label ?? "";
			}
		}), _el$78);
		_$insert(_el$78, (() => {
			var _c$15 = _$memo(() => {
				return !!p()?.extends;
			});
			return () => {
				return _c$15() ? props.screens().find((x) => screenKey(x.id) === p()?.extends)?.title ?? p()?.label : p()?.label;
			};
		})());
		_$insert(_el$77, (() => {
			var _c$16 = _$memo(() => {
				return p()?.count?.() !== undefined;
			});
			return () => {
				return _c$16() ? (() => {
					var _el$84 = _tmpl$25();
					_$insert(_el$84, () => {
						return p().count();
					});
					return _el$84;
				})() : void 0;
			};
		})(), _el$79);
		_$insert(_el$77, (() => {
			var _c$17 = _$memo(() => {
				return !!(rows().length && !details() && actions().length);
			});
			return () => {
				return _c$17() ? (() => {
					var _el$85 = _tmpl$26();
					_$insert(_el$85, _$createComponent(Acts, {
						get items() {
							return actions();
						},
						cls: "sp-imm-act"
					}));
					return _el$85;
				})() : void 0;
			};
		})(), _el$80);
		_$insert(_el$76, _$createComponent(FamilyTabs, {
			get of() {
				return p()?.extends;
			},
			get current() {
				return p()?.id ?? "";
			}
		}), _el$81);
		_$insert(_el$76, (() => {
			var _c$18 = _$memo(() => {
				return !!(rows().length && !details());
			});
			return () => {
				return _c$18() ? [
					(() => {
						var _el$86 = _tmpl$27();
						_$insert(_el$86, _$createComponent(RecordRows, {
							get records() {
								return records();
							},
							get place() {
								return seg().place;
							}
						}));
						return _el$86;
					})(),
					(() => {
						var _el$87 = _tmpl$28();
						var _el$88 = _el$87.firstChild;
						var _el$89 = _el$88.nextSibling;
						var _el$90 = _el$89.nextSibling;
						_el$87._$$click = () => setDetails(true);
						_$insert(_el$87, _$createComponent(Ic, { name: "expand" }), _el$88);
						_$insert(_el$87, () => {
							return p()?.label;
						}, _el$89);
						_$insert(_el$87, _$createComponent(Kbd, { children: "D" }), _el$90);
						return _el$87;
					})(),
					_$createComponent(PlaceLayer, { get seg() {
						return seg();
					} })
				] : void 0;
			};
		})(), _el$82);
		_$insert(_el$76, (() => {
			var _c$19 = _$memo(() => {
				return !!(!rows().length || details());
			});
			return () => {
				return _c$19() ? (() => {
					var _el$91 = _tmpl$29();
					var _el$92 = _el$91.firstChild;
					_$insert(_el$92, _$createComponent(SegmentView, { get seg() {
						return seg();
					} }));
					return _el$91;
				})() : void 0;
			};
		})(), _el$83);
		_$effect(() => !!(!rows().length || details() || !!p()?.extends), (_v$) => {
			_el$76.classList.toggle("sp-imm-col--wide", _v$);
		});
		return _el$76;
	}
	/** A place's records in the kit's list layout (spec/ui.md 3.5): its keys, its virtual window, its menus. */
	function RecordRows(p) {
		return _$createComponent(Rows, {
			plain: true,
			get label() {
				return place()?.label;
			},
			get items() {
				return p.records.map((r) => ({
					id: `${r.ref.kind}:${r.ref.id}`,
					label: r.label,
					text: r.label,
					sub: r.meta,
					lead: _$createComponent(Mark, {
						get icon() {
							return r.icon;
						},
						get label() {
							return r.label;
						},
						get tone() {
							return r.tone;
						}
					}),
					end: r.tone ? (() => {
						var _el$93 = _tmpl$30();
						_$effect(() => _$readShallow(dotClass(r.tone)), (_v$, _$p) => {
							_$className(_el$93, _v$, _$p);
						});
						return _el$93;
					})() : undefined,
					menu: r.menu,
					onOpen: () => openRef(r.ref, p.place)
				}));
			}
		});
	}
	/**
	* A thing: its views as a rail of icon tiles at the start edge, the chosen view filling the rest, and the view's own
	* tools (a desktop's keys and clipboard) on a rail at the end edge, which shows only when a view puts some there.
	* The start rail holds the views of the lens that is on and ends in "more" when other lenses have views.
	*/
	function Thing() {
		const view = () => views().find((x) => x.id === lens()) ?? views()[0];
		const target = () => ({
			...seg(),
			view: view()?.id
		}).ref;
		const menu = () => record()?.menu ?? [];
		const railed = () => views().length > 1 || moreViews();
		const tipSide = () => onPhone() ? "bottom" : "right";
		let rail;
		let endRail;
		onCleanup(() => {
			if (endRail && root.railEnd.peek() === endRail) root.railEnd.set(undefined);
		});
		// Keys start on the view shown, so the arrows move along the rail.
		onSettled(() => {
			if (!rootEl.contains(document.activeElement) || document.activeElement === document.body) rail?.querySelector("[aria-current=\"true\"]")?.focus({ preventScroll: true });
		});
		var _el$94 = _tmpl$31();
		var _el$95 = _el$94.firstChild;
		var _el$96 = _el$95.nextSibling;
		_$ref(() => {
			return (el) => itemMenu(menu)(el);
		}, _el$94);
		_$insert(_el$94, (() => {
			var _c$20 = _$memo(() => {
				return !!railed();
			});
			return () => {
				return _c$20() ? (() => {
					var _el$97 = _tmpl$32();
					var _el$98 = _el$97.firstChild;
					var _el$99 = _el$98.nextSibling;
					_$ref(() => {
						return (el) => rail = el;
					}, _el$97);
					_$insert(_el$97, _$createComponent(For, {
						get each() {
							return views();
						},
						keyed: (v) => v.id,
						children: (v, i) => _$createComponent(Tooltip, {
							get content() {
								return v().label;
							},
							type: "label",
							get side() {
								return tipSide();
							},
							get shortcut() {
								return _$memo(() => {
									return i() < 9;
								})() ? String(i() + 1) : undefined;
							},
							children: (t) => (() => {
								var _el$100 = _tmpl$33();
								_$spread(_el$100, [t, {
									type: "button",
									class: "sp-imm-tab",
									"data-nav": true,
									get "aria-label"() {
										return v().label;
									},
									get "aria-current"() {
										return v().id === view()?.id ? "true" : undefined;
									},
									onClick: () => pickView(v().id),
									onFocus: (e) => e.currentTarget.matches(":focus-visible") && v().id !== view()?.id && pickView(v().id)
								}], true);
								_$insert(_el$100, _$createComponent(Ic, { get name() {
									return _$memo(() => {
										return !!(v().icon && ICONS[v().icon]);
									})() ? v().icon : "file";
								} }));
								return _el$100;
							})()
						})
					}), _el$98);
					_$insert(_el$97, (() => {
						var _c$21 = _$memo(() => {
							return !!moreViews();
						});
						return () => {
							return _c$21() ? _$createComponent(Tooltip, {
								content: "More views",
								type: "label",
								get side() {
									return tipSide();
								},
								children: (t) => _$createComponent(PickMenu, {
									get groups() {
										return viewGroups();
									},
									label: "More views",
									with: t,
									children: (m) => (() => {
										var _el$101 = _tmpl$33();
										_$spread(_el$101, [m, {
											type: "button",
											class: "sp-imm-tab sp-imm-tab--more",
											"data-nav": true,
											"aria-label": "More views"
										}], true);
										_$insert(_el$101, _$createComponent(Ic, { name: "more" }));
										return _el$101;
									})()
								})
							}) : void 0;
						};
					})(), _el$99);
					return _el$97;
				})() : void 0;
			};
		})(), _el$95);
		_$insert(_el$95, _$createComponent(Show, {
			get when() {
				return view();
			},
			keyed: true,
			get fallback() {
				return _tmpl$34();
			},
			children: (v) => (() => {
				var _el$103 = _tmpl$35();
				var _el$104 = _el$103.firstChild;
				_$insert(_el$104, _$createComponent(Guarded, {
					get component() {
						return v.render;
					},
					get props() {
						return { target: target() };
					},
					get what() {
						return v.label;
					}
				}));
				_$effect(() => !!v.fill, (_v$) => {
					_el$103.classList.toggle("sp-imm-view__col--fill", _v$);
				});
				return _el$103;
			})()
		}));
		_$ref(() => {
			return (el) => {
				endRail = el;
				root.railEnd.set(el);
			};
		}, _el$96);
		return _el$94;
	}
	/** The head's title as text, when there is nothing to pick. */
	function TitleText(p) {
		var _el$105 = _tmpl$36();
		var _el$106 = _el$105.firstChild;
		_$insert(_el$106, () => {
			return p.title;
		});
		_$insert(_el$105, (() => {
			var _c$22 = _$memo(() => {
				return !!p.sub;
			});
			return () => {
				return _c$22() ? (() => {
					var _el$107 = _tmpl$30();
					_$insert(_el$107, () => {
						return p.sub;
					});
					return _el$107;
				})() : void 0;
			};
		})(), null);
		return _el$105;
	}
	/** The head's title as a button: it opens the place's views to pick from. */
	function Picker(p) {
		return _$createComponent(PickMenu, {
			get groups() {
				return p.groups;
			},
			label: "Views",
			children: (t) => (() => {
				var _el$108 = _tmpl$37();
				var _el$109 = _el$108.firstChild;
				var _el$110 = _el$109.firstChild;
				_$spread(_el$108, [t, {
					type: "button",
					class: "sp-imm__pick",
					"data-nav": true,
					get "aria-label"() {
						return p.sub ? `${p.title}, ${p.sub}` : p.title;
					}
				}], true);
				_$insert(_el$110, () => {
					return p.title;
				});
				_$insert(_el$109, (() => {
					var _c$23 = _$memo(() => {
						return !!p.sub;
					});
					return () => {
						return _c$23() ? (() => {
							var _el$111 = _tmpl$30();
							_$insert(_el$111, () => {
								return p.sub;
							});
							return _el$111;
						})() : void 0;
					};
				})(), null);
				_$insert(_el$108, _$createComponent(Ic, { name: "chevron-down" }), null);
				return _el$108;
			})()
		});
	}
	/** A menu of views in groups, the one shown checked; `children` draws its trigger, `with` adds props to it. */
	function PickMenu(p) {
		const indexed = () => {
			let n = 0;
			return p.groups.map((g) => ({
				...g,
				items: g.items.map((it) => ({
					...it,
					i: n++
				}))
			}));
		};
		const flat = () => p.groups.flatMap((g) => g.items);
		return _$createComponent(MenuRoot, {
			get presentation() {
				return sheetOr("popover");
			},
			onAction: (v) => setTimeout(() => flat()[Number(v)]?.run(), 0),
			get children() {
				return [_$createComponent(MenuTrigger, _$mergeProps(() => {
					return p.with ?? {};
				}, { render: (t) => p.children(t) })), _$createComponent(MenuContent, {
					class: "sp-ui sp-menu sp-pick",
					sideOffset: 6,
					get "aria-label"() {
						return p.label;
					},
					get children() {
						return _$createComponent(For, {
							get each() {
								return indexed();
							},
							children: (g, gi) => [_$memo(() => {
								return _$memo(() => {
									return gi() > 0;
								})() ? _$createComponent(MenuSeparator, { class: "sp-menu__sep" }) : void 0;
							}), _$createComponent(MenuGroup, {
								class: "sp-menu__group",
								get children() {
									return [_$createComponent(Show, {
										get when() {
											return g.title;
										},
										get children() {
											return _$createComponent(MenuGroupLabel, {
												class: "sp-menu__label",
												get children() {
													return g.title;
												}
											});
										}
									}), _$createComponent(For, {
										get each() {
											return g.items;
										},
										children: (it) => _$createComponent(MenuEntry, {
											get value() {
												return String(it.i);
											},
											get label() {
												return it.label;
											},
											class: "sp-menu__item",
											get "data-current"() {
												return it.current ? "" : undefined;
											},
											get children() {
												return [
													_$createComponent(Ic, { get name() {
														return _$memo(() => {
															return !!(it.icon && ICONS[it.icon]);
														})() ? it.icon : "file";
													} }),
													(() => {
														var _el$112 = _tmpl$30();
														_$insert(_el$112, () => {
															return it.label;
														});
														return _el$112;
													})(),
													_$createComponent(Show, {
														get when() {
															return it.current;
														},
														get children() {
															return _$createComponent(Ic, { name: "check" });
														}
													})
												];
											}
										})
									})];
								}
							})]
						});
					}
				})];
			}
		});
	}
}
_$delegateEvents(["click"]);
