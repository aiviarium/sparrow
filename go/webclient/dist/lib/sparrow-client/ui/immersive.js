import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { setStyleProperty as _$setStyleProperty } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { heldRead as _$heldRead } from "@solidjs/web";
import { addEvent as _$addEvent } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<svg class=sp-icon viewBox="0 0 24 24"aria-hidden=true>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<span class=sp-imm-mark>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-imm-mark__letter>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-kbd>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=sp-imm><div class=sp-imm__glow aria-hidden=true></div><header class=sp-imm__top><div class=sp-imm__corner><button type=button class=sp-imm__logo title=Home data-nav><img alt="Sparrow home"></button><nav class=sp-imm__crumbs aria-label=Location></nav></div><div class="sp-imm__corner sp-imm__corner--end"><button type=button class="sp-btn sp-btn--ghost sp-btn--sm"title="Console (Ctrl B)">Console</button><!></div></header><main class=sp-imm__stage><!><!>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=sp-imm-home><div class=sp-imm-hero><img class=sp-imm-hero__mark alt><h1></h1><p><span></span><span class=sp-faint>·</span><!><!></p></div><div class=sp-imm-omni role=combobox><label class=sp-imm-omni__box><input aria-label=Search autocomplete=off><!></label></div><p class=sp-imm-foot>Press <!> for keys`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<span class=sp-faint>·`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<div class=sp-imm-omni__results role=listbox>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div class=sp-imm-omni__none>Nothing matches “<!>”.`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<button type=button role=option class=sp-imm-omni__item><span class=sp-imm-omni__label></span><!>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-imm-omni__group>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<span class=sp-imm-omni__sub>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<section class=sp-imm-shelf><h2>Apps</h2><div class=sp-imm-tiles>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<section class=sp-imm-shelf><h2>Manage</h2><div class="sp-imm-tiles sp-imm-tiles--small">`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<section class=sp-imm-shelf><h2>Recent</h2><div class=sp-imm-chips>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-tile data-nav><span class=sp-imm-tile__label></span><span class=sp-imm-tile__sub>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<button type=button class="sp-imm-tile sp-imm-tile--small"data-nav><span class=sp-imm-tile__label></span><span class=sp-imm-tile__sub>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<section class=sp-imm-shelf><h2>Hubs</h2><div class=sp-imm-chips><!><button type=button class="sp-imm-chip sp-imm-chip--add"data-nav>Connect a hub`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-chip data-nav><span></span>This computer`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-chip data-nav><span></span><!><!>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<span class=sp-faint>signed out`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-chip data-nav><!><!>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<div class=sp-tabs role=tablist style=margin-bottom:12px;overflow-x:auto>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<button type=button class=sp-tab role=tab data-nav>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<div class="sp-imm-col sp-imm-col--wide"><div class=sp-imm-sheet><div class=sp-imm-sheet__head><h2></h2></div><div class=sp-imm-surface>`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<button type=button data-nav><span>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<div class=sp-imm-col><div class=sp-imm-place><h2></h2><!><!></div><!><!><!>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<span class=sp-faint>`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<div class=sp-imm-place__actions>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<div class=sp-imm-rows>`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-more data-nav>Everything in <!><!>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<div class=sp-imm-sheet><div class=sp-imm-surface>`);
var _tmpl$33 = /* @__PURE__ */ _$template(`<div class=sp-imm-row><button type=button class=sp-imm-row__main data-nav><span class=sp-imm-row__text><b></b></span><!>`);
var _tmpl$34 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$35 = /* @__PURE__ */ _$template(`<div class=sp-imm-ctx><div class=sp-imm-pop role=menu aria-label=Actions>`);
var _tmpl$36 = /* @__PURE__ */ _$template(`<button type=button role=menuitem class=sp-imm-pop__item><span>`);
var _tmpl$37 = /* @__PURE__ */ _$template(`<div class=sp-imm-pop__sep role=separator>`);
var _tmpl$38 = /* @__PURE__ */ _$template(`<div class=sp-imm-thing><div class=sp-imm-rail></div><section class=sp-imm-view></section><div class="sp-imm-rail sp-imm-rail--end">`);
var _tmpl$39 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-tab data-nav>`);
var _tmpl$40 = /* @__PURE__ */ _$template(`<div class=sp-imm-view__empty>Nothing more to show for this.`);
var _tmpl$41 = /* @__PURE__ */ _$template(`<div class=sp-imm-view__col><div class="sp-imm-view__body sp-imm-surface">`);
var _tmpl$42 = /* @__PURE__ */ _$template(`<button type=button>`);
var _tmpl$43 = /* @__PURE__ */ _$template(`<span aria-current=page>`);
var _tmpl$44 = /* @__PURE__ */ _$template(`<div class=sp-imm__title><b>`);
var _tmpl$45 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--ghost sp-btn--sm">Back`);
var _tmpl$46 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--primary sp-btn--sm">Back to <span class="sp-kbd sp-imm-kbd--on">Esc`);
var _tmpl$47 = /* @__PURE__ */ _$template(`<div class=sp-imm__in><!><!><!>`);
var _tmpl$48 = /* @__PURE__ */ _$template(`<div class=sp-imm-keys><div class=sp-imm-keys__box role=dialog aria-label=Keys><h3>Keys`);
/// <reference lib="dom" />
// The immersive renderer: Sparrow's default look, a quiet full-screen home layer in the manner of a TV's. One stage
// shows one thing at a time and depth replaces navigation: home, a place, a thing's card, then a lens or the dense
// sheet. It draws the same places, views and commands as the console (spec/ui.md section 5), which stays the
// fallback for screens that are not used this way; Ctrl+B swaps between the two.
import { For, Show, createEffect, createMemo, createSignal, onCleanup, onSettled, untrack } from "solid-js";
import { BRAND, ICONS, errText } from "./common.js";
import { Guarded, PlaceLayer, SegmentView } from "./kit/area.js";
import { root } from "./kit/root.js";
import { openSignIn } from "./sign-in.js";
import { hubProfiles } from "./hub-ui.js";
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
function Kbd(props) {
	var _el$4 = _tmpl$4();
	_$insert(_el$4, () => {
		return props.children;
	});
	return _el$4;
}
/** Moves focus to the nearest [data-nav] element in a direction, by the centres of their boxes. */
function spatial(scope, dir) {
	const items = Array.from(scope.querySelectorAll("[data-nav]")).filter((e) => e.offsetParent !== null && !e.hasAttribute("disabled"));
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
const looksLikeHub = (s) => /^(sparrow:\/\/|https?:\/\/)/i.test(s) || /^[\w.-]+\.[a-z]{2,}(:\d+)?(\/.*)?$/i.test(s) || /^[\w.-]+:\d+$/.test(s);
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
	const [sel, setSel] = createSignal(0);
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
		if (looksLikeHub(raw) && ctx.connections) {
			out.push({
				group: "Connect",
				label: `Connect to ${raw}`,
				sub: raw.startsWith("sparrow://") ? "Invite link" : "Hub address",
				icon: "link",
				run: () => openSignIn(ctx, raw.startsWith("sparrow://") ? { link: raw } : { hub: { url: /^https?:/.test(raw) ? raw : `https://${raw}` } })
			});
		}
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
		for (const p of hubProfiles(ctx.connections?.profiles)) {
			if (has(p.name) || has(p.baseUrl)) out.push({
				group: "Hubs",
				label: p.name,
				sub: p.baseUrl,
				icon: "globe",
				run: () => pickHub(p)
			});
		}
		return out.slice(0, 40);
	});
	const pickHub = (p) => {
		const conn = ctx.connections;
		if (!conn) return;
		if (p.signedIn === false && p.baseUrl) openSignIn(ctx, { hub: {
			url: p.baseUrl,
			name: p.name
		} });
		else void conn.selectProfile(p.id).catch((e) => root.overlays.toast({
			title: `Could not switch to ${p.name}`,
			description: errText(e),
			tone: "danger"
		}));
	};
	const runResult = (r) => {
		if (!r) return;
		setQuery("");
		r.run();
	};
	const onOmniKey = (e) => {
		const n = results().length;
		if (e.key === "ArrowDown") {
			e.preventDefault();
			setSel((i) => Math.min(n - 1, i + 1));
		} else if (e.key === "ArrowUp") {
			e.preventDefault();
			setSel((i) => Math.max(0, i - 1));
		} else if (e.key === "Enter") {
			e.preventDefault();
			runResult(results()[sel()]);
		} else if (e.key === "Escape") {
			e.preventDefault();
			if (query()) setQuery("");
			else omni?.blur();
		}
	};
	const focusOmni = () => {
		if (screen().kind !== "home") goHome();
		queueMicrotask(() => omni?.focus());
	};
	const [menuAt, setMenuAt] = createSignal();
	const menus = new WeakMap();
	const menuHost = (items) => (el) => menus.set(el, items);
	const menuFor = (from) => {
		if (!from || from.closest(".sp-imm-surface")) return [];
		for (let el = from; el && el !== rootEl; el = el.parentElement) {
			const f = menus.get(el);
			if (f) return f();
		}
		return [];
	};
	const openMenu = (items, x, y, back = document.activeElement) => {
		setMenuAt({
			x,
			y,
			items: [...items.filter((m) => !m.danger), ...items.filter((m) => m.danger)],
			back
		});
	};
	const closeMenu = (refocus) => {
		const back = menuAt()?.back;
		setMenuAt(undefined);
		if (refocus) back?.focus();
	};
	const onContextMenu = (e) => {
		const items = menuFor(e.target);
		if (!items.length) return;
		e.preventDefault();
		openMenu(items, e.clientX, e.clientY, e.target.closest("[data-nav]"));
	};
	// ---------- keys ----------
	const [keysShown, setKeysShown] = createSignal(false);
	const onThing = () => !!seg()?.ref;
	const onKey = (e) => {
		const active = document.activeElement;
		// Only while the stage has focus: a dialog or flow that took it handles its own keys.
		if (active && active !== document.body && !rootEl.contains(active)) return;
		const mod = e.ctrlKey || e.metaKey;
		if (mod && !e.shiftKey && e.key.toLowerCase() === "b") {
			e.preventDefault();
			props.onConsole();
			return;
		}
		if (mod && !e.shiftKey && e.key.toLowerCase() === "k") {
			e.preventDefault();
			focusOmni();
			return;
		}
		if (props.app && mod && e.key === ".") {
			e.preventDefault();
			props.app.back();
			return;
		}
		if (typing(e.target) || mod || e.altKey) return;
		if (keysShown()) {
			if (e.key === "Escape" || e.key === "?") {
				e.preventDefault();
				setKeysShown(false);
			}
			return;
		}
		if (e.key === "ContextMenu" || e.shiftKey && e.key === "F10") {
			const items = menuFor(active);
			if (items.length && active instanceof HTMLElement) {
				e.preventDefault();
				const r = active.getBoundingClientRect();
				openMenu(items, r.left + 12, r.bottom - 4);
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
				setLens(v.id);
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
			stack.forEach((s, i) => {
				const label = s.ref ? s.ref.label ?? s.ref.id : c.places.get(s.place)?.label ?? s.place;
				out.push({
					label,
					run: i === stack.length - 1 ? undefined : () => nav.upTo(i)
				});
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
	// On a thing, the top bar names the view it shows, with the thing beneath, so the view gets the whole stage.
	const titled = createMemo(() => {
		if (screen().kind !== "nav" || !onThing()) return undefined;
		const v = views().find((x) => x.id === lens()) ?? views()[0];
		return v ? {
			title: v.label,
			sub: record()?.label ?? seg()?.ref?.id
		} : undefined;
	});
	var _el$5 = _tmpl$5();
	var _el$6 = _el$5.firstChild;
	var _el$7 = _el$6.nextSibling;
	var _el$8 = _el$7.firstChild;
	var _el$9 = _el$8.firstChild;
	var _el$10 = _el$9.firstChild;
	var _el$11 = _el$9.nextSibling;
	var _el$12 = _el$8.nextSibling;
	var _el$13 = _el$12.firstChild;
	var _el$14 = _el$13.firstChild;
	var _el$15 = _el$13.nextSibling;
	var _el$16 = _el$7.nextSibling;
	var _el$17 = _el$16.firstChild;
	var _el$18 = _el$17.nextSibling;
	_el$5._$$contextmenu = onContextMenu;
	var _ref$ = rootEl;
	typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
		return _ref$;
	}, _el$5) : rootEl = _el$5;
	_el$9._$$click = goHome;
	_$insert(_el$11, _$createComponent(For, {
		get each() {
			return crumbs();
		},
		children: (cr) => [_$createComponent(Ic, { name: "chevron-right" }), _$memo(() => {
			return _$memo(() => {
				return !!cr.run;
			})() ? (() => {
				var _el$124 = _tmpl$42();
				_el$124._$$click = () => cr.run();
				_$insert(_el$124, () => {
					return cr.label;
				});
				return _el$124;
			})() : (() => {
				var _el$125 = _tmpl$43();
				_$insert(_el$125, () => {
					return cr.label;
				});
				return _el$125;
			})();
		})]
	}));
	_$insert(_el$7, (() => {
		var _c$2 = _$memo(() => {
			return !!titled();
		});
		return () => {
			return _c$2() ? (() => {
				var _el$126 = _tmpl$44();
				var _el$127 = _el$126.firstChild;
				_$insert(_el$127, () => {
					return titled().title;
				});
				_$insert(_el$126, (() => {
					var _c$21 = _$memo(() => {
						return !!titled().sub;
					});
					return () => {
						return _c$21() ? (() => {
							var _el$128 = _tmpl$34();
							_$insert(_el$128, () => {
								return titled().sub;
							});
							return _el$128;
						})() : void 0;
					};
				})(), null);
				return _el$126;
			})() : void 0;
		};
	})(), _el$12);
	_$insert(_el$12, (() => {
		var _c$3 = _$memo(() => {
			return screen().kind !== "home";
		});
		return () => {
			return _c$3() ? (() => {
				var _el$129 = _tmpl$45();
				var _el$130 = _el$129.firstChild;
				_el$129._$$click = () => up();
				_$insert(_el$129, _$createComponent(Ic, { name: "back" }), _el$130);
				return _el$129;
			})() : void 0;
		};
	})(), _el$13);
	_el$13._$$click = () => props.onConsole();
	_$insert(_el$13, _$createComponent(Ic, { name: "sidebar" }), _el$14);
	_$insert(_el$12, _$createComponent(Show, {
		get when() {
			return props.app;
		},
		children: (app) => (() => {
			var _el$131 = _tmpl$46();
			var _el$132 = _el$131.firstChild;
			var _el$133 = _el$132.nextSibling;
			_el$131._$$click = () => app().back();
			_$insert(_el$131, () => {
				return app().name;
			}, _el$133);
			return _el$131;
		})()
	}), _el$15);
	_$insert(_el$16, _$createComponent(Show, {
		get when() {
			return stageKey();
		},
		keyed: true,
		children: (_key) => (() => {
			// Each screen starts at the top, as a new page does.
			var _el$134 = _tmpl$47();
			var _el$135 = _el$134.firstChild;
			var _el$136 = _el$135.nextSibling;
			var _el$137 = _el$136.nextSibling;
			_$ref(() => {
				return (el) => queueMicrotask(() => el.parentElement?.scrollTo(0, 0));
			}, _el$134);
			_$insert(_el$134, (() => {
				var _c$22 = _$memo(() => {
					return screen().kind === "home";
				});
				return () => {
					return _c$22() ? _$createComponent(Home, {}) : void 0;
				};
			})(), _el$135);
			_$insert(_el$134, _$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return screen().kind === "hub";
					})() ? screen().id : undefined;
				},
				keyed: true,
				children: (id) => _$createComponent(HubSheet, { id })
			}), _el$136);
			_$insert(_el$134, _$createComponent(Show, {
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
			}), _el$137);
			return _el$134;
		})()
	}), _el$17);
	_$insert(_el$16, (() => {
		var _c$4 = _$memo(() => {
			return !!keysShown();
		});
		return () => {
			return _c$4() ? (() => {
				var _el$138 = _tmpl$48();
				var _el$139 = _el$138.firstChild;
				_el$138._$$click = () => setKeysShown(false);
				_$insert(_el$139, _$createComponent(For, {
					get each() {
						return keyList();
					},
					children: (k) => [_$createComponent(Kbd, { get children() {
						return k[0];
					} }), (() => {
						var _el$141 = _tmpl$34();
						_$insert(_el$141, () => {
							return k[1];
						});
						return _el$141;
					})()]
				}), null);
				return _el$138;
			})() : void 0;
		};
	})(), _el$18);
	_$insert(_el$5, _$createComponent(Show, {
		get when() {
			return menuAt();
		},
		keyed: true,
		children: (m) => _$createComponent(ActionsMenu, { at: m })
	}), null);
	_$effect(() => {
		return {
			e: !!props.app,
			t: BRAND.icon,
			a: !!(screen().kind === "nav" && onThing())
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _el$5.classList.toggle("sp-imm--over", e);
		t !== _p$?.t && _$setAttribute(_el$10, "src", t);
		a !== _p$?.a && _el$16.classList.toggle("sp-imm__stage--fill", a);
	});
	return _el$5;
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
		const conn = () => live().connections;
		const remote = () => !!hub()?.remote;
		var _el$19 = _tmpl$6();
		var _el$20 = _el$19.firstChild;
		var _el$21 = _el$20.firstChild;
		var _el$22 = _el$21.nextSibling;
		var _el$23 = _el$22.nextSibling;
		var _el$24 = _el$23.firstChild;
		var _el$25 = _el$24.nextSibling;
		var _el$26 = _el$25.nextSibling;
		var _el$27 = _el$26.nextSibling;
		var _el$28 = _el$20.nextSibling;
		var _el$29 = _el$28.firstChild;
		var _el$30 = _el$29.firstChild;
		var _el$31 = _el$30.nextSibling;
		var _el$32 = _el$28.nextSibling;
		var _el$33 = _el$32.firstChild;
		var _el$34 = _el$33.nextSibling;
		_$insert(_el$22, () => {
			return hub()?.name ?? "Sparrow";
		});
		_$insert(_el$23, status, _el$25);
		_$insert(_el$23, () => {
			return live().transport;
		}, _el$26);
		_$insert(_el$23, (() => {
			var _c$5 = _$memo(() => {
				return !!hub()?.principal;
			});
			return () => {
				return _c$5() ? [_tmpl$7(), _$memo(() => {
					return hub().principal;
				})] : void 0;
			};
		})(), _el$27);
		_$insert(_el$29, _$createComponent(Ic, { name: "search" }), _el$30);
		_el$30._$$keydown = onOmniKey;
		_el$30._$$input = (e) => {
			setQuery(e.currentTarget.value);
			setSel(0);
		};
		_$ref(() => {
			return (el) => omni = el;
		}, _el$30);
		_$insert(_el$29, _$createComponent(Kbd, { children: "Ctrl K" }), _el$31);
		_$insert(_el$28, (() => {
			var _c$6 = _$memo(() => {
				return !!query().trim();
			});
			return () => {
				return _c$6() ? (() => {
					var _el$37 = _tmpl$8();
					_$insert(_el$37, (() => {
						var _c$8 = _$memo(() => {
							return !!results().length;
						});
						return () => {
							return _c$8() ? _$createComponent(For, {
								get each() {
									return results();
								},
								children: (r, i) => [_$memo(() => {
									return _$memo(() => {
										return !!(i() === 0 || results()[i() - 1].group !== r.group);
									})() ? (() => {
										var _el$45 = _tmpl$11();
										_$insert(_el$45, () => {
											return r.group;
										});
										return _el$45;
									})() : void 0;
								}), (() => {
									var _el$42 = _tmpl$10();
									var _el$43 = _el$42.firstChild;
									var _el$44 = _el$43.nextSibling;
									_el$42._$$click = () => runResult(r);
									_el$42._$$mousemove = () => setSel(i());
									_$insert(_el$42, _$createComponent(Ic, { get name() {
										return r.icon;
									} }), _el$43);
									_$insert(_el$43, () => {
										return r.label;
									});
									_$insert(_el$42, (() => {
										var _c$9 = _$memo(() => {
											return !!r.sub;
										});
										return () => {
											return _c$9() ? (() => {
												var _el$46 = _tmpl$12();
												_$insert(_el$46, () => {
													return r.sub;
												});
												return _el$46;
											})() : void 0;
										};
									})(), _el$44);
									_$effect(() => i() === sel() ? "true" : "false", (_v$) => {
										_$setAttribute(_el$42, "aria-selected", _v$);
									});
									return _el$42;
								})()]
							}) : (() => {
								var _el$38 = _tmpl$9();
								var _el$39 = _el$38.firstChild;
								var _el$40 = _el$39.nextSibling;
								_$insert(_el$38, () => {
									return query().trim();
								}, _el$40);
								return _el$38;
							})();
						};
					})());
					return _el$37;
				})() : void 0;
			};
		})(), null);
		_$insert(_el$19, (() => {
			var _c$7 = _$memo(() => {
				return !query().trim();
			});
			return () => {
				return _c$7() ? [
					_$createComponent(Show, {
						get when() {
							return apps().length;
						},
						get children() {
							var _el$47 = _tmpl$13();
							var _el$48 = _el$47.firstChild;
							var _el$49 = _el$48.nextSibling;
							_$insert(_el$49, _$createComponent(For, {
								get each() {
									return apps();
								},
								children: (p) => (() => {
									var _el$56 = _tmpl$16();
									var _el$57 = _el$56.firstChild;
									var _el$58 = _el$57.nextSibling;
									_el$56._$$click = () => goPlace(p.id);
									_$insert(_el$56, _$createComponent(Mark, {
										get icon() {
											return p.icon;
										},
										get label() {
											return p.label;
										}
									}), _el$57);
									_$insert(_el$57, () => {
										return p.label;
									});
									_$insert(_el$58, (() => {
										var _c$10 = _$memo(() => {
											return p.count?.() !== undefined;
										});
										return () => {
											return _c$10() ? [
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
									return _el$56;
								})()
							}));
							return _el$47;
						}
					}),
					(() => {
						var _el$50 = _tmpl$14();
						var _el$51 = _el$50.firstChild;
						var _el$52 = _el$51.nextSibling;
						_$insert(_el$52, _$createComponent(For, {
							get each() {
								return manage();
							},
							children: (h) => (() => {
								var _el$59 = _tmpl$17();
								var _el$60 = _el$59.firstChild;
								var _el$61 = _el$60.nextSibling;
								_$addEvent(_el$59, "click", h.run, true);
								_$insert(_el$59, _$createComponent(Mark, {
									get icon() {
										return h.icon;
									},
									get label() {
										return h.title;
									}
								}), _el$60);
								_$insert(_el$60, () => {
									return h.title;
								});
								_$insert(_el$61, () => {
									return h.sub;
								});
								return _el$59;
							})()
						}));
						return _el$50;
					})(),
					_$createComponent(Show, {
						get when() {
							return conn();
						},
						children: (cn) => (() => {
							var _el$62 = _tmpl$18();
							var _el$63 = _el$62.firstChild;
							var _el$64 = _el$63.nextSibling;
							var _el$65 = _el$64.firstChild;
							var _el$66 = _el$65.nextSibling;
							var _el$67 = _el$66.firstChild;
							_$insert(_el$64, (() => {
								var _c$11 = _$memo(() => {
									return !!live().local;
								});
								return () => {
									return _c$11() ? (() => {
										var _el$68 = _tmpl$19();
										var _el$69 = _el$68.firstChild;
										_el$68._$$click = () => remote() && void cn().useLocal();
										_$effect(() => {
											return {
												e: remote() ? undefined : "true",
												t: _$readShallow(dotClass(remote() ? undefined : statusTone(status())))
											};
										}, ({ e, t }, _p$) => {
											e !== _p$?.e && _$setAttribute(_el$68, "aria-current", e);
											_$className(_el$69, t, _p$?.t);
										});
										return _el$68;
									})() : void 0;
								};
							})(), _el$65);
							_$insert(_el$64, _$createComponent(For, {
								get each() {
									return hubProfiles(cn().profiles);
								},
								children: (p) => {
									const current = () => remote() && p.id === cn().activeProfileId;
									var _el$70 = _tmpl$20();
									var _el$71 = _el$70.firstChild;
									var _el$72 = _el$71.nextSibling;
									var _el$73 = _el$72.nextSibling;
									_el$70._$$click = () => !current() && pickHub(p);
									_$insert(_el$70, () => {
										return p.name;
									}, _el$72);
									_$insert(_el$70, (() => {
										var _c$12 = _$memo(() => {
											return p.signedIn === false;
										});
										return () => {
											return _c$12() ? _tmpl$21() : void 0;
										};
									})(), _el$73);
									_$effect(() => {
										return {
											e: current() ? "true" : undefined,
											t: p.baseUrl,
											a: _$readShallow(dotClass(current() ? statusTone(status()) : undefined))
										};
									}, ({ e, t, a }, _p$) => {
										e !== _p$?.e && _$setAttribute(_el$70, "aria-current", e);
										t !== _p$?.t && _$setAttribute(_el$70, "title", t);
										_$className(_el$71, a, _p$?.a);
									});
									return _el$70;
								}
							}), _el$66);
							_el$66._$$click = () => openSignIn(ctx);
							_$insert(_el$66, _$createComponent(Ic, { name: "plus" }), _el$67);
							return _el$62;
						})()
					}),
					_$createComponent(Show, {
						get when() {
							return recent().length;
						},
						get children() {
							var _el$53 = _tmpl$15();
							var _el$54 = _el$53.firstChild;
							var _el$55 = _el$54.nextSibling;
							_$insert(_el$55, _$createComponent(For, {
								get each() {
									return recent();
								},
								children: (r) => (() => {
									var _el$75 = _tmpl$22();
									var _el$76 = _el$75.firstChild;
									var _el$77 = _el$76.nextSibling;
									_el$75._$$click = () => {
										if (r.place.startsWith("hub:")) openHub(r.place.slice(4));
										else if (!c.places.get(r.place)) root.overlays.toast({ title: `${r.label} is not available on this hub` });
										else if (r.ref) {
											// A thing made again has a new id: find it by its name when the old id is gone.
											const recs = c.places.get(r.place).records?.() ?? [];
											const now = recs.find((x) => x.ref.kind === r.ref.kind && x.ref.id === r.ref.id) ?? recs.find((x) => x.ref.kind === r.ref.kind && x.label === r.label);
											openRef(now?.ref ?? r.ref, r.place);
										} else goPlace(r.place);
									};
									_$insert(_el$75, _$createComponent(Ic, { get name() {
										return _$memo(() => {
											return !!(r.icon && ICONS[r.icon]);
										})() ? r.icon : r.ref ? "file" : "apps";
									} }), _el$76);
									_$insert(_el$75, () => {
										return r.label;
									}, _el$77);
									return _el$75;
								})()
							}));
							return _el$53;
						}
					})
				] : void 0;
			};
		})(), _el$32);
		_$insert(_el$32, _$createComponent(Kbd, { children: "?" }), _el$34);
		_$effect(() => {
			return {
				e: BRAND.icon,
				t: _$readShallow(dotClass(statusTone(status()))),
				a: results().length > 0 ? "true" : "false",
				o: query(),
				i: conn() ? "Go to, search, or paste a hub address" : "Go to or search",
				n: _$heldRead()
			};
		}, ({ e, t, a, o, i, n }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$21, "src", e);
			_$className(_el$24, t, _p$?.t);
			a !== _p$?.a && _$setAttribute(_el$28, "aria-expanded", a);
			(o !== _p$?.o || !n) && (_el$30.value = o ?? "");
			i !== _p$?.i && _$setAttribute(_el$30, "placeholder", i);
		});
		return _el$19;
	}
	/** The tabs of a screen of Sparrow's and the places that extend it, when there is more than one. */
	function FamilyTabs(p) {
		const members = () => p.of ? family(p.of) : [];
		return _$memo(() => {
			return _$memo(() => {
				return members().length > 1;
			})() ? (() => {
				var _el$78 = _tmpl$23();
				_$insert(_el$78, _$createComponent(For, {
					get each() {
						return members();
					},
					children: (m) => (() => {
						var _el$79 = _tmpl$24();
						_el$79._$$click = () => m.id !== p.current && openMember(m);
						_$insert(_el$79, () => {
							return m.label;
						});
						_$effect(() => m.id === p.current ? "true" : "false", (_v$) => {
							_$setAttribute(_el$79, "aria-selected", _v$);
						});
						return _el$79;
					})()
				}));
				return _el$78;
			})() : void 0;
		});
	}
	/** A hub screen, drawn by the console's renderer into a wide sheet. */
	function HubSheet(p) {
		const s = () => props.screens().find((x) => x.id === p.id);
		let el;
		createEffect(() => dataTick(), () => {
			const sc = untrack(s);
			if (sc && el) void sc.render(el, ctx).catch((e) => el.textContent = errText(e));
		});
		var _el$80 = _tmpl$25();
		var _el$81 = _el$80.firstChild;
		var _el$82 = _el$81.firstChild;
		var _el$83 = _el$82.firstChild;
		var _el$84 = _el$82.nextSibling;
		_$insert(_el$82, _$createComponent(Mark, {
			get icon() {
				return s()?.icon;
			},
			get label() {
				return s()?.title ?? "";
			}
		}), _el$83);
		_$insert(_el$83, () => {
			return s()?.title;
		});
		_$insert(_el$81, _$createComponent(FamilyTabs, {
			get of() {
				return screenKey(p.id);
			},
			get current() {
				return p.id;
			}
		}), _el$84);
		var _ref$2 = el;
		typeof _ref$2 === "function" || Array.isArray(_ref$2) ? _$ref(() => {
			return _ref$2;
		}, _el$84) : el = _el$84;
		return _el$80;
	}
	/** Menu items as quiet buttons: a record's or a place's actions. */
	function Acts(p) {
		return _$createComponent(For, {
			get each() {
				return p.items;
			},
			children: (m) => (() => {
				var _el$85 = _tmpl$26();
				var _el$86 = _el$85.firstChild;
				_el$85._$$click = (e) => {
					e.stopPropagation();
					m.run();
				};
				_$insert(_el$85, (() => {
					var _c$13 = _$memo(() => {
						return !!(m.icon && ICONS[m.icon]);
					});
					return () => {
						return _c$13() ? _$createComponent(Ic, { get name() {
							return m.icon;
						} }) : void 0;
					};
				})(), _el$86);
				_$insert(_el$86, () => {
					return m.label;
				});
				_$effect(() => {
					return {
						e: _$readShallow([p.cls ?? "sp-imm-act", { [`${p.cls ?? "sp-imm-act"}--danger`]: !!m.danger }]),
						t: m.disabled
					};
				}, ({ e, t }, _p$) => {
					_$className(_el$85, e, _p$?.e);
					t !== _p$?.t && _$setAttribute(_el$85, "disabled", t);
				});
				return _el$85;
			})()
		});
	}
	/** A place: its actions, its records as rows, or its own view when it lists none. D shows the view instead. */
	function PlaceStage() {
		const p = () => place();
		const actions = () => p()?.actions?.() ?? [];
		var _el$87 = _tmpl$27();
		var _el$88 = _el$87.firstChild;
		var _el$89 = _el$88.firstChild;
		var _el$90 = _el$89.nextSibling;
		var _el$91 = _el$90.nextSibling;
		var _el$92 = _el$88.nextSibling;
		var _el$93 = _el$92.nextSibling;
		var _el$94 = _el$93.nextSibling;
		_$insert(_el$88, _$createComponent(Mark, {
			get icon() {
				return p()?.icon;
			},
			get label() {
				return p()?.label ?? "";
			}
		}), _el$89);
		_$insert(_el$89, (() => {
			var _c$14 = _$memo(() => {
				return !!p()?.extends;
			});
			return () => {
				return _c$14() ? props.screens().find((x) => screenKey(x.id) === p()?.extends)?.title ?? p()?.label : p()?.label;
			};
		})());
		_$insert(_el$88, (() => {
			var _c$15 = _$memo(() => {
				return p()?.count?.() !== undefined;
			});
			return () => {
				return _c$15() ? (() => {
					var _el$95 = _tmpl$28();
					_$insert(_el$95, () => {
						return p().count();
					});
					return _el$95;
				})() : void 0;
			};
		})(), _el$90);
		_$insert(_el$88, (() => {
			var _c$16 = _$memo(() => {
				return !!(records().length && !details() && actions().length);
			});
			return () => {
				return _c$16() ? (() => {
					var _el$96 = _tmpl$29();
					_$insert(_el$96, _$createComponent(Acts, {
						get items() {
							return actions();
						},
						cls: "sp-imm-act"
					}));
					return _el$96;
				})() : void 0;
			};
		})(), _el$91);
		_$insert(_el$87, _$createComponent(FamilyTabs, {
			get of() {
				return p()?.extends;
			},
			get current() {
				return p()?.id ?? "";
			}
		}), _el$92);
		_$insert(_el$87, (() => {
			var _c$17 = _$memo(() => {
				return !!(records().length && !details());
			});
			return () => {
				return _c$17() ? [
					(() => {
						var _el$97 = _tmpl$30();
						_$insert(_el$97, _$createComponent(For, {
							get each() {
								return records();
							},
							children: (r) => _$createComponent(RecordRow, {
								r,
								get place() {
									return seg().place;
								}
							})
						}));
						return _el$97;
					})(),
					(() => {
						var _el$98 = _tmpl$31();
						var _el$99 = _el$98.firstChild;
						var _el$100 = _el$99.nextSibling;
						var _el$101 = _el$100.nextSibling;
						_el$98._$$click = () => setDetails(true);
						_$insert(_el$98, _$createComponent(Ic, { name: "expand" }), _el$99);
						_$insert(_el$98, () => {
							return p()?.label;
						}, _el$100);
						_$insert(_el$98, _$createComponent(Kbd, { children: "D" }), _el$101);
						return _el$98;
					})(),
					_$createComponent(PlaceLayer, { get seg() {
						return seg();
					} })
				] : void 0;
			};
		})(), _el$93);
		_$insert(_el$87, (() => {
			var _c$18 = _$memo(() => {
				return !!(!records().length || details());
			});
			return () => {
				return _c$18() ? (() => {
					var _el$102 = _tmpl$32();
					var _el$103 = _el$102.firstChild;
					_$insert(_el$103, _$createComponent(SegmentView, { get seg() {
						return seg();
					} }));
					return _el$102;
				})() : void 0;
			};
		})(), _el$94);
		_$effect(() => !!(!records().length || details() || !!p()?.extends), (_v$) => {
			_el$87.classList.toggle("sp-imm-col--wide", _v$);
		});
		return _el$87;
	}
	function RecordRow(p) {
		var _el$104 = _tmpl$33();
		var _el$105 = _el$104.firstChild;
		var _el$106 = _el$105.firstChild;
		var _el$107 = _el$106.firstChild;
		var _el$108 = _el$106.nextSibling;
		var _ref$3 = menuHost(() => p.r.menu ?? []);
		(typeof _ref$3 === "function" || Array.isArray(_ref$3)) && _$ref(() => {
			return _ref$3;
		}, _el$104);
		_el$105._$$click = () => openRef(p.r.ref, p.place);
		_$insert(_el$105, _$createComponent(Mark, {
			get icon() {
				return p.r.icon;
			},
			get label() {
				return p.r.label;
			},
			get tone() {
				return p.r.tone;
			}
		}), _el$106);
		_$insert(_el$107, () => {
			return p.r.label;
		});
		_$insert(_el$106, (() => {
			var _c$19 = _$memo(() => {
				return !!p.r.meta;
			});
			return () => {
				return _c$19() ? (() => {
					var _el$109 = _tmpl$34();
					_$insert(_el$109, () => {
						return p.r.meta;
					});
					return _el$109;
				})() : void 0;
			};
		})(), null);
		_$insert(_el$105, (() => {
			var _c$20 = _$memo(() => {
				return !!p.r.tone;
			});
			return () => {
				return _c$20() ? (() => {
					var _el$110 = _tmpl$34();
					_$effect(() => _$readShallow(dotClass(p.r.tone)), (_v$, _$p) => {
						_$className(_el$110, _v$, _$p);
					});
					return _el$110;
				})() : void 0;
			};
		})(), _el$108);
		return _el$104;
	}
	/** The actions menu at a point: kept on screen, keyboard driven, destructive actions last behind a line. */
	function ActionsMenu(p) {
		const [pos, setPos] = createSignal({
			x: p.at.x,
			y: p.at.y
		});
		let pop;
		const entries = () => Array.from(pop.querySelectorAll(".sp-imm-pop__item:not([disabled])"));
		const place = (el) => {
			pop = el;
			setTimeout(() => {
				const r = el.getBoundingClientRect();
				const x = Math.max(8, Math.min(p.at.x, window.innerWidth - r.width - 8));
				const y = p.at.y + r.height > window.innerHeight - 8 ? Math.max(8, p.at.y - r.height) : p.at.y;
				setPos({
					x,
					y
				});
				entries()[0]?.focus();
			}, 0);
		};
		const onKey = (e) => {
			const list = entries();
			const at = list.indexOf(document.activeElement);
			if (e.key === "Escape" || e.key === "Tab" || e.key === "ContextMenu") closeMenu(true);
			else if (e.key === "ArrowDown") list[(at + 1) % list.length]?.focus();
			else if (e.key === "ArrowUp") list[(at - 1 + list.length) % list.length]?.focus();
			else if (e.key === "Home") list[0]?.focus();
			else if (e.key === "End") list[list.length - 1]?.focus();
			else return;
			e.preventDefault();
			e.stopPropagation();
		};
		var _el$111 = _tmpl$35();
		var _el$112 = _el$111.firstChild;
		_el$111._$$contextmenu = (e) => {
			e.preventDefault();
			e.stopPropagation();
			closeMenu(false);
		};
		_el$111._$$pointerdown = (e) => e.target === e.currentTarget && closeMenu(false);
		_el$112._$$keydown = onKey;
		_$ref(() => {
			return place;
		}, _el$112);
		_$insert(_el$112, _$createComponent(For, {
			get each() {
				return p.at.items;
			},
			children: (m, i) => [_$memo(() => {
				return _$memo(() => {
					return !!(m.danger && i() > 0 && !p.at.items[i() - 1].danger);
				})() ? _tmpl$37() : void 0;
			}), (() => {
				var _el$113 = _tmpl$36();
				var _el$114 = _el$113.firstChild;
				_el$113._$$click = () => {
					closeMenu(true);
					// Run once the menu is gone, so a dialog the action opens takes focus from where it was opened.
					setTimeout(() => m.run(), 0);
				};
				_$insert(_el$113, _$createComponent(Ic, { get name() {
					return _$memo(() => {
						return !!(m.icon && ICONS[m.icon]);
					})() ? m.icon : "command";
				} }), _el$114);
				_$insert(_el$114, () => {
					return m.label;
				});
				_$effect(() => {
					return {
						e: !!m.danger,
						t: m.disabled
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _el$113.classList.toggle("sp-imm-pop__item--danger", e);
					t !== _p$?.t && _$setAttribute(_el$113, "disabled", t);
				});
				return _el$113;
			})()]
		}));
		_$effect(() => {
			return {
				e: `${pos().x}px`,
				t: `${pos().y}px`
			};
		}, ({ e, t }, _p$) => {
			e !== _p$?.e && _$setStyleProperty(_el$112, "left", e);
			t !== _p$?.t && _$setStyleProperty(_el$112, "top", t);
		});
		return _el$111;
	}
	/** A thing: its views as a rail of icon tiles, and the chosen view filling the rest with its actions at the head. */
	function Thing() {
		const ref = () => seg().ref;
		const view = () => views().find((x) => x.id === lens()) ?? views()[0];
		const target = () => ({
			...seg(),
			view: view()?.id
		}).ref;
		const menu = () => record()?.menu ?? [];
		let rail;
		let endRail;
		onCleanup(() => {
			if (endRail && root.railEnd.peek() === endRail) root.railEnd.set(undefined);
		});
		onSettled(() => {
			if (!rootEl.contains(document.activeElement) || document.activeElement === document.body) rail.querySelector("[aria-current=\"true\"]")?.focus();
		});
		var _el$116 = _tmpl$38();
		var _el$117 = _el$116.firstChild;
		var _el$118 = _el$117.nextSibling;
		var _el$119 = _el$118.nextSibling;
		var _ref$4 = menuHost(menu);
		(typeof _ref$4 === "function" || Array.isArray(_ref$4)) && _$ref(() => {
			return _ref$4;
		}, _el$116);
		var _ref$5 = rail;
		typeof _ref$5 === "function" || Array.isArray(_ref$5) ? _$ref(() => {
			return _ref$5;
		}, _el$117) : rail = _el$117;
		_$insert(_el$117, _$createComponent(For, {
			get each() {
				return views();
			},
			children: (v, i) => (() => {
				var _el$120 = _tmpl$39();
				_el$120.addEventListener("focus", (e) => e.currentTarget.matches(":focus-visible") && setLens(v.id));
				_el$120._$$click = () => setLens(v.id);
				_$insert(_el$120, _$createComponent(Ic, { get name() {
					return _$memo(() => {
						return !!(v.icon && ICONS[v.icon]);
					})() ? v.icon : "file";
				} }));
				_$effect(() => {
					return {
						e: v.label,
						t: i() < 9 ? `${v.label}  ${i() + 1}` : v.label,
						a: v.id === view()?.id ? "true" : undefined
					};
				}, ({ e, t, a }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$120, "aria-label", e);
					t !== _p$?.t && _$setAttribute(_el$120, "data-tip", t);
					a !== _p$?.a && _$setAttribute(_el$120, "aria-current", a);
				});
				return _el$120;
			})()
		}));
		_$insert(_el$118, _$createComponent(Show, {
			get when() {
				return view();
			},
			keyed: true,
			get fallback() {
				return _tmpl$40();
			},
			children: (v) => (() => {
				var _el$122 = _tmpl$41();
				var _el$123 = _el$122.firstChild;
				_$insert(_el$123, _$createComponent(Guarded, {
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
					_el$122.classList.toggle("sp-imm-view__col--fill", _v$);
				});
				return _el$122;
			})()
		}));
		_$ref(() => {
			return (el) => {
				endRail = el;
				root.railEnd.set(el);
			};
		}, _el$119);
		return _el$116;
	}
}
_$delegateEvents([
	"contextmenu",
	"click",
	"input",
	"keydown",
	"mousemove",
	"pointerdown"
]);
