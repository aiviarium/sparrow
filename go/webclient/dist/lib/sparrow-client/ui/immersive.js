import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { heldRead as _$heldRead } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<svg class=sp-icon viewBox="0 0 24 24"aria-hidden=true>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<span class=sp-imm-mark>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-imm-mark__letter>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-kbd>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=sp-imm><div class=sp-imm__glow aria-hidden=true></div><header class=sp-imm__top><div class=sp-imm__corner><button type=button class=sp-imm__logo title=Home data-nav><img alt="Sparrow home"></button><nav class=sp-imm__crumbs aria-label=Location></nav></div><div class="sp-imm__corner sp-imm__corner--end"><button type=button class="sp-btn sp-btn--ghost sp-btn--sm"title="Console (Ctrl B)">Console</button><!></div></header><main class=sp-imm__stage></main><footer class=sp-imm__hints aria-hidden=true>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=sp-imm-home><div class=sp-imm-hero><img class=sp-imm-hero__mark alt><h1></h1><p><span></span><span class=sp-faint>·</span><!><!></p></div><div class=sp-imm-omni role=combobox><label class=sp-imm-omni__box><input aria-label=Search autocomplete=off><!>`);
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
var _tmpl$23 = /* @__PURE__ */ _$template(`<div class="sp-imm-col sp-imm-col--wide"><div class=sp-imm-sheet><div class=sp-imm-sheet__head><h2></h2></div><div class=sp-imm-surface>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<div class=sp-imm-col><div class=sp-imm-place><h2></h2><!></div><!><!>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<span class=sp-faint>`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<div class=sp-imm-rows>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-more data-nav>Everything in <!><!>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<div class=sp-imm-sheet><div class=sp-imm-surface>`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-row data-nav><span class=sp-imm-row__text><b></b></span><!><!>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<div class=sp-imm-col><div class=sp-imm-card><div class=sp-imm-card__kind><!><!></div><div class=sp-imm-card__name></div><div class=sp-imm-card__state><!><!></div><div class=sp-imm-card__verbs></div><!><!>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<button type=button class="sp-imm-card__sib sp-imm-card__sib--l"aria-label=Previous>`);
var _tmpl$33 = /* @__PURE__ */ _$template(`<button type=button class="sp-imm-card__sib sp-imm-card__sib--r"aria-label=Next>`);
var _tmpl$34 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-verb data-nav><span></span><!>`);
var _tmpl$35 = /* @__PURE__ */ _$template(`<div class=sp-imm-card__actions>`);
var _tmpl$36 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--sm"data-nav><!><!>`);
var _tmpl$37 = /* @__PURE__ */ _$template(`<div class=sp-imm-card__pos> of <!>`);
var _tmpl$38 = /* @__PURE__ */ _$template(`<div class="sp-imm-col sp-imm-col--wide"><div class=sp-imm-lens><b></b><span class=sp-faint></span><span class=sp-imm-lens__tabs></span></div><div class=sp-imm-sheet><div class=sp-imm-surface>`);
var _tmpl$39 = /* @__PURE__ */ _$template(`<button type=button>`);
var _tmpl$40 = /* @__PURE__ */ _$template(`<p class=sp-muted>Nothing can show this.`);
var _tmpl$41 = /* @__PURE__ */ _$template(`<span aria-current=page>`);
var _tmpl$42 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--ghost sp-btn--sm">Back`);
var _tmpl$43 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--primary sp-btn--sm">Back to <span class="sp-kbd sp-imm-kbd--on">Esc`);
var _tmpl$44 = /* @__PURE__ */ _$template(`<div class=sp-imm__in><!><!><!>`);
var _tmpl$45 = /* @__PURE__ */ _$template(`<span><!><!>`);
/// <reference lib="dom" />
// The immersive renderer: Sparrow's default look, a quiet full-screen home layer in the manner of a TV's. One stage
// shows one thing at a time and depth replaces navigation: home, a place, a thing's card, then a lens or the dense
// sheet. It draws the same places, views and commands as the console (spec/ui.md section 5), which stays the
// fallback for screens that are not used this way; Ctrl+B swaps between the two.
import { For, Show, createEffect, createMemo, createSignal, onCleanup, onSettled, untrack } from "solid-js";
import { BRAND, ICONS, errText } from "./common.js";
import { Guarded, SegmentView } from "./kit/area.js";
import { root } from "./kit/root.js";
import { openSignIn } from "./sign-in.js";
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
	const siblings = createMemo(() => {
		const r = seg()?.ref;
		return r ? records().filter((x) => x.ref.kind === r.kind) : [];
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
			const s = nav.current();
			if (lens() && s?.ref) {
				setLens(undefined);
				return true;
			}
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
	const sibling = (d) => {
		const list = siblings();
		const r = seg()?.ref;
		if (!r || list.length < 2) return;
		const i = list.findIndex((x) => x.ref.id === r.id);
		const next = list[(i + d + list.length) % list.length];
		nav.open(next.ref, {
			place: seg().place,
			as: "replace"
		});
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
		for (const p of ctx.connections?.profiles ?? []) {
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
	// ---------- keys ----------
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
		// Inside a module's or the hub's own content, keys are theirs.
		if (active instanceof HTMLElement && active.closest(".sp-imm-surface")) {
			if (e.key === "Escape" && up()) e.preventDefault();
			return;
		}
		if (e.key === "Escape" || e.key === "Backspace") {
			if (up()) e.preventDefault();
			return;
		}
		const s = seg();
		const onCard = !!s?.ref && !lens();
		if (onCard && (e.key === "ArrowLeft" || e.key === "ArrowRight") && siblings().length > 1 && !(active instanceof HTMLElement && active.closest(".sp-imm-card__verbs"))) {
			e.preventDefault();
			sibling(e.key === "ArrowLeft" ? -1 : 1);
			return;
		}
		if (e.key.startsWith("Arrow")) {
			if (spatial(rootEl, e.key)) e.preventDefault();
			return;
		}
		if (onCard && /^[1-9]$/.test(e.key)) {
			const v = views()[Number(e.key) - 1];
			if (v) {
				e.preventDefault();
				setLens(v.id);
			}
			return;
		}
		if (s && (e.key === "d" || e.key === "D")) {
			e.preventDefault();
			if (s.ref) setLens(lens() ? undefined : views()[0]?.id);
			else setDetails((x) => !x);
			return;
		}
		if (screen().kind === "home" && e.key.length === 1 && /\S/.test(e.key)) {
			// Typing on home starts a search.
			omni?.focus();
		}
	};
	window.addEventListener("keydown", onKey);
	onCleanup(() => window.removeEventListener("keydown", onKey));
	onSettled(() => {
		if (screen().kind === "home" && !props.app) return;
		if (props.app) omni?.focus();
	});
	// ---------- chrome ----------
	const crumbs = createMemo(() => {
		const out = [];
		const sc = screen();
		if (sc.kind === "hub") out.push({ label: props.screens().find((x) => x.id === sc.id)?.title ?? sc.id });
		if (sc.kind === "nav") {
			const stack = nav.location().stack;
			stack.forEach((s, i) => {
				const label = s.ref ? s.ref.label ?? s.ref.id : c.places.get(s.place)?.label ?? s.place;
				const last = i === stack.length - 1;
				out.push({
					label,
					run: last && !lens() ? undefined : () => last ? setLens(undefined) : nav.upTo(i)
				});
			});
			const l = lens();
			if (l && seg()?.ref) out.push({ label: views().find((v) => v.id === l)?.label ?? l });
		}
		return out;
	});
	const hints = createMemo(() => {
		const sc = screen();
		const s = seg();
		if (sc.kind === "home") return [
			["Ctrl K", "Search"],
			["Arrows", "Move"],
			["Enter", "Open"],
			["Ctrl B", "Console"],
			...props.app ? [["Esc", "Back to app"]] : []
		];
		if (s?.ref && !lens()) return [
			["1–9", "Views"],
			...siblings().length > 1 ? [["← →", "Next"]] : [],
			["D", "Details"],
			["Esc", "Up"],
			["Ctrl B", "Console"]
		];
		if (s && !s.ref) return [
			["Arrows", "Move"],
			["Enter", "Open"],
			["D", "Details"],
			["Esc", "Home"],
			["Ctrl B", "Console"]
		];
		return [
			["Esc", "Up"],
			["Ctrl K", "Search"],
			["Ctrl B", "Console"]
		];
	});
	const stageKey = createMemo(() => {
		const sc = screen();
		const s = seg();
		return sc.kind === "nav" ? `n:${s?.place}:${s?.ref?.kind ?? ""}:${s?.ref?.id ?? ""}:${lens() ?? ""}:${details()}` : sc.kind === "hub" ? `h:${sc.id}` : "home";
	});
	const hub = () => live().hub;
	const status = () => live().status;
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
	var _el$17 = _el$16.nextSibling;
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
				var _el$133 = _tmpl$39();
				_el$133._$$click = () => cr.run();
				_$insert(_el$133, () => {
					return cr.label;
				});
				return _el$133;
			})() : (() => {
				var _el$134 = _tmpl$41();
				_$insert(_el$134, () => {
					return cr.label;
				});
				return _el$134;
			})();
		})]
	}));
	_$insert(_el$12, (() => {
		var _c$2 = _$memo(() => {
			return screen().kind !== "home";
		});
		return () => {
			return _c$2() ? (() => {
				var _el$135 = _tmpl$42();
				var _el$136 = _el$135.firstChild;
				_el$135._$$click = () => up();
				_$insert(_el$135, _$createComponent(Ic, { name: "back" }), _el$136);
				return _el$135;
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
			var _el$137 = _tmpl$43();
			var _el$138 = _el$137.firstChild;
			var _el$139 = _el$138.nextSibling;
			_el$137._$$click = () => app().back();
			_$insert(_el$137, () => {
				return app().name;
			}, _el$139);
			return _el$137;
		})()
	}), _el$15);
	_$insert(_el$16, _$createComponent(Show, {
		get when() {
			return stageKey();
		},
		keyed: true,
		children: (_key) => (() => {
			// Each screen starts at the top, as a new page does.
			var _el$140 = _tmpl$44();
			var _el$141 = _el$140.firstChild;
			var _el$142 = _el$141.nextSibling;
			var _el$143 = _el$142.nextSibling;
			_$ref(() => {
				return (el) => queueMicrotask(() => el.parentElement?.scrollTo(0, 0));
			}, _el$140);
			_$insert(_el$140, (() => {
				var _c$22 = _$memo(() => {
					return screen().kind === "home";
				});
				return () => {
					return _c$22() ? _$createComponent(Home, {}) : void 0;
				};
			})(), _el$141);
			_$insert(_el$140, _$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return screen().kind === "hub";
					})() ? screen().id : undefined;
				},
				keyed: true,
				children: (id) => _$createComponent(HubSheet, { id })
			}), _el$142);
			_$insert(_el$140, _$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return screen().kind === "nav";
					})() && seg();
				},
				children: (s) => _$memo(() => {
					return _$memo(() => {
						return !!s().ref;
					})() ? _$memo(() => {
						return _$memo(() => {
							return !!lens();
						})() ? _$createComponent(LensStage, {}) : _$createComponent(Card, {});
					}) : _$createComponent(PlaceStage, {});
				})
			}), _el$143);
			return _el$140;
		})()
	}));
	_$insert(_el$17, _$createComponent(For, {
		get each() {
			return hints();
		},
		children: (h) => (() => {
			var _el$144 = _tmpl$45();
			var _el$145 = _el$144.firstChild;
			var _el$146 = _el$145.nextSibling;
			_$insert(_el$144, _$createComponent(Kbd, { get children() {
				return h[0];
			} }), _el$145);
			_$insert(_el$144, () => {
				return h[1];
			}, _el$146);
			return _el$144;
		})()
	}));
	_$effect(() => {
		return {
			e: !!props.app,
			t: BRAND.icon
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _el$5.classList.toggle("sp-imm--over", e);
		t !== _p$?.t && _$setAttribute(_el$10, "src", t);
	});
	return _el$5;
	// ---------- screens ----------
	function Home() {
		const apps = () => c.places.list();
		const conn = () => live().connections;
		const remote = () => !!hub()?.remote;
		var _el$18 = _tmpl$6();
		var _el$19 = _el$18.firstChild;
		var _el$20 = _el$19.firstChild;
		var _el$21 = _el$20.nextSibling;
		var _el$22 = _el$21.nextSibling;
		var _el$23 = _el$22.firstChild;
		var _el$24 = _el$23.nextSibling;
		var _el$25 = _el$24.nextSibling;
		var _el$26 = _el$25.nextSibling;
		var _el$27 = _el$19.nextSibling;
		var _el$28 = _el$27.firstChild;
		var _el$29 = _el$28.firstChild;
		var _el$30 = _el$29.nextSibling;
		_$insert(_el$21, () => {
			return hub()?.name ?? "Sparrow";
		});
		_$insert(_el$22, status, _el$24);
		_$insert(_el$22, () => {
			return live().transport;
		}, _el$25);
		_$insert(_el$22, (() => {
			var _c$3 = _$memo(() => {
				return !!hub()?.principal;
			});
			return () => {
				return _c$3() ? [_tmpl$7(), _$memo(() => {
					return hub().principal;
				})] : void 0;
			};
		})(), _el$26);
		_$insert(_el$28, _$createComponent(Ic, { name: "search" }), _el$29);
		_el$29._$$keydown = onOmniKey;
		_el$29._$$input = (e) => {
			setQuery(e.currentTarget.value);
			setSel(0);
		};
		_$ref(() => {
			return (el) => omni = el;
		}, _el$29);
		_$insert(_el$28, _$createComponent(Kbd, { children: "Ctrl K" }), _el$30);
		_$insert(_el$27, (() => {
			var _c$4 = _$memo(() => {
				return !!query().trim();
			});
			return () => {
				return _c$4() ? (() => {
					var _el$32 = _tmpl$8();
					_$insert(_el$32, (() => {
						var _c$6 = _$memo(() => {
							return !!results().length;
						});
						return () => {
							return _c$6() ? _$createComponent(For, {
								get each() {
									return results();
								},
								children: (r, i) => [_$memo(() => {
									return _$memo(() => {
										return !!(i() === 0 || results()[i() - 1].group !== r.group);
									})() ? (() => {
										var _el$40 = _tmpl$11();
										_$insert(_el$40, () => {
											return r.group;
										});
										return _el$40;
									})() : void 0;
								}), (() => {
									var _el$37 = _tmpl$10();
									var _el$38 = _el$37.firstChild;
									var _el$39 = _el$38.nextSibling;
									_el$37._$$click = () => runResult(r);
									_el$37._$$mousemove = () => setSel(i());
									_$insert(_el$37, _$createComponent(Ic, { get name() {
										return r.icon;
									} }), _el$38);
									_$insert(_el$38, () => {
										return r.label;
									});
									_$insert(_el$37, (() => {
										var _c$7 = _$memo(() => {
											return !!r.sub;
										});
										return () => {
											return _c$7() ? (() => {
												var _el$41 = _tmpl$12();
												_$insert(_el$41, () => {
													return r.sub;
												});
												return _el$41;
											})() : void 0;
										};
									})(), _el$39);
									_$effect(() => i() === sel() ? "true" : "false", (_v$) => {
										_$setAttribute(_el$37, "aria-selected", _v$);
									});
									return _el$37;
								})()]
							}) : (() => {
								var _el$33 = _tmpl$9();
								var _el$34 = _el$33.firstChild;
								var _el$35 = _el$34.nextSibling;
								_$insert(_el$33, () => {
									return query().trim();
								}, _el$35);
								return _el$33;
							})();
						};
					})());
					return _el$32;
				})() : void 0;
			};
		})(), null);
		_$insert(_el$18, (() => {
			var _c$5 = _$memo(() => {
				return !query().trim();
			});
			return () => {
				return _c$5() ? [
					_$createComponent(Show, {
						get when() {
							return apps().length;
						},
						get children() {
							var _el$42 = _tmpl$13();
							var _el$43 = _el$42.firstChild;
							var _el$44 = _el$43.nextSibling;
							_$insert(_el$44, _$createComponent(For, {
								get each() {
									return apps();
								},
								children: (p) => (() => {
									var _el$51 = _tmpl$16();
									var _el$52 = _el$51.firstChild;
									var _el$53 = _el$52.nextSibling;
									_el$51._$$click = () => goPlace(p.id);
									_$insert(_el$51, _$createComponent(Mark, {
										get icon() {
											return p.icon;
										},
										get label() {
											return p.label;
										}
									}), _el$52);
									_$insert(_el$52, () => {
										return p.label;
									});
									_$insert(_el$53, (() => {
										var _c$8 = _$memo(() => {
											return p.count?.() !== undefined;
										});
										return () => {
											return _c$8() ? [
												_$memo(() => {
													return p.count();
												}),
												" ",
												_$memo(() => {
													return p.count() === 1 ? "item" : "items";
												})
											] : p.group ?? "Open";
										};
									})());
									return _el$51;
								})()
							}));
							return _el$42;
						}
					}),
					(() => {
						var _el$45 = _tmpl$14();
						var _el$46 = _el$45.firstChild;
						var _el$47 = _el$46.nextSibling;
						_$insert(_el$47, _$createComponent(For, {
							get each() {
								return props.screens();
							},
							children: (h) => (() => {
								var _el$54 = _tmpl$17();
								var _el$55 = _el$54.firstChild;
								var _el$56 = _el$55.nextSibling;
								_el$54._$$click = () => openHub(h.id);
								_$insert(_el$54, _$createComponent(Mark, {
									get icon() {
										return h.icon;
									},
									get label() {
										return h.title;
									}
								}), _el$55);
								_$insert(_el$55, () => {
									return h.title;
								});
								_$insert(_el$56, () => {
									return h.sub;
								});
								return _el$54;
							})()
						}));
						return _el$45;
					})(),
					_$createComponent(Show, {
						get when() {
							return conn();
						},
						children: (cn) => (() => {
							var _el$57 = _tmpl$18();
							var _el$58 = _el$57.firstChild;
							var _el$59 = _el$58.nextSibling;
							var _el$60 = _el$59.firstChild;
							var _el$61 = _el$60.nextSibling;
							var _el$62 = _el$61.firstChild;
							_$insert(_el$59, (() => {
								var _c$9 = _$memo(() => {
									return !!live().local;
								});
								return () => {
									return _c$9() ? (() => {
										var _el$63 = _tmpl$19();
										var _el$64 = _el$63.firstChild;
										_el$63._$$click = () => remote() && void cn().useLocal();
										_$effect(() => {
											return {
												e: remote() ? undefined : "true",
												t: _$readShallow(dotClass(remote() ? undefined : statusTone(status())))
											};
										}, ({ e, t }, _p$) => {
											e !== _p$?.e && _$setAttribute(_el$63, "aria-current", e);
											_$className(_el$64, t, _p$?.t);
										});
										return _el$63;
									})() : void 0;
								};
							})(), _el$60);
							_$insert(_el$59, _$createComponent(For, {
								get each() {
									return cn().profiles ?? [];
								},
								children: (p) => {
									const current = () => remote() && p.id === cn().activeProfileId;
									var _el$65 = _tmpl$20();
									var _el$66 = _el$65.firstChild;
									var _el$67 = _el$66.nextSibling;
									var _el$68 = _el$67.nextSibling;
									_el$65._$$click = () => !current() && pickHub(p);
									_$insert(_el$65, () => {
										return p.name;
									}, _el$67);
									_$insert(_el$65, (() => {
										var _c$10 = _$memo(() => {
											return p.signedIn === false;
										});
										return () => {
											return _c$10() ? _tmpl$21() : void 0;
										};
									})(), _el$68);
									_$effect(() => {
										return {
											e: current() ? "true" : undefined,
											t: p.baseUrl,
											a: _$readShallow(dotClass(current() ? statusTone(status()) : undefined))
										};
									}, ({ e, t, a }, _p$) => {
										e !== _p$?.e && _$setAttribute(_el$65, "aria-current", e);
										t !== _p$?.t && _$setAttribute(_el$65, "title", t);
										_$className(_el$66, a, _p$?.a);
									});
									return _el$65;
								}
							}), _el$61);
							_el$61._$$click = () => openSignIn(ctx);
							_$insert(_el$61, _$createComponent(Ic, { name: "plus" }), _el$62);
							return _el$57;
						})()
					}),
					_$createComponent(Show, {
						get when() {
							return recent().length;
						},
						get children() {
							var _el$48 = _tmpl$15();
							var _el$49 = _el$48.firstChild;
							var _el$50 = _el$49.nextSibling;
							_$insert(_el$50, _$createComponent(For, {
								get each() {
									return recent();
								},
								children: (r) => (() => {
									var _el$70 = _tmpl$22();
									var _el$71 = _el$70.firstChild;
									var _el$72 = _el$71.nextSibling;
									_el$70._$$click = () => {
										if (r.place.startsWith("hub:")) openHub(r.place.slice(4));
										else if (!c.places.get(r.place)) root.overlays.toast({ title: `${r.label} is not available on this hub` });
										else if (r.ref) openRef(r.ref, r.place);
										else goPlace(r.place);
									};
									_$insert(_el$70, _$createComponent(Ic, { get name() {
										return _$memo(() => {
											return !!(r.icon && ICONS[r.icon]);
										})() ? r.icon : r.ref ? "file" : "apps";
									} }), _el$71);
									_$insert(_el$70, () => {
										return r.label;
									}, _el$72);
									return _el$70;
								})()
							}));
							return _el$48;
						}
					})
				] : void 0;
			};
		})(), null);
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
			e !== _p$?.e && _$setAttribute(_el$20, "src", e);
			_$className(_el$23, t, _p$?.t);
			a !== _p$?.a && _$setAttribute(_el$27, "aria-expanded", a);
			(o !== _p$?.o || !n) && (_el$29.value = o ?? "");
			i !== _p$?.i && _$setAttribute(_el$29, "placeholder", i);
		});
		return _el$18;
	}
	/** A hub screen, drawn by the console's renderer into a wide sheet. */
	function HubSheet(p) {
		const s = () => props.screens().find((x) => x.id === p.id);
		let el;
		createEffect(() => dataTick(), () => {
			const sc = untrack(s);
			if (sc && el) void sc.render(el, ctx).catch((e) => el.textContent = errText(e));
		});
		var _el$73 = _tmpl$23();
		var _el$74 = _el$73.firstChild;
		var _el$75 = _el$74.firstChild;
		var _el$76 = _el$75.firstChild;
		var _el$77 = _el$75.nextSibling;
		_$insert(_el$75, _$createComponent(Mark, {
			get icon() {
				return s()?.icon;
			},
			get label() {
				return s()?.title ?? "";
			}
		}), _el$76);
		_$insert(_el$76, () => {
			return s()?.title;
		});
		var _ref$2 = el;
		typeof _ref$2 === "function" || Array.isArray(_ref$2) ? _$ref(() => {
			return _ref$2;
		}, _el$77) : el = _el$77;
		return _el$73;
	}
	/** A place: its records as rows, or its own view when it lists none. D shows the view under the rows. */
	function PlaceStage() {
		const p = () => place();
		var _el$78 = _tmpl$24();
		var _el$79 = _el$78.firstChild;
		var _el$80 = _el$79.firstChild;
		var _el$81 = _el$80.nextSibling;
		var _el$82 = _el$79.nextSibling;
		var _el$83 = _el$82.nextSibling;
		_$insert(_el$79, _$createComponent(Mark, {
			get icon() {
				return p()?.icon;
			},
			get label() {
				return p()?.label ?? "";
			}
		}), _el$80);
		_$insert(_el$80, () => {
			return p()?.label;
		});
		_$insert(_el$79, (() => {
			var _c$11 = _$memo(() => {
				return p()?.count?.() !== undefined;
			});
			return () => {
				return _c$11() ? (() => {
					var _el$84 = _tmpl$25();
					_$insert(_el$84, () => {
						return p().count();
					});
					return _el$84;
				})() : void 0;
			};
		})(), _el$81);
		_$insert(_el$78, (() => {
			var _c$12 = _$memo(() => {
				return !!(records().length && !details());
			});
			return () => {
				return _c$12() ? [(() => {
					var _el$85 = _tmpl$26();
					_$insert(_el$85, _$createComponent(For, {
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
					return _el$85;
				})(), (() => {
					var _el$86 = _tmpl$27();
					var _el$87 = _el$86.firstChild;
					var _el$88 = _el$87.nextSibling;
					var _el$89 = _el$88.nextSibling;
					_el$86._$$click = () => setDetails(true);
					_$insert(_el$86, _$createComponent(Ic, { name: "expand" }), _el$87);
					_$insert(_el$86, () => {
						return p()?.label;
					}, _el$88);
					_$insert(_el$86, _$createComponent(Kbd, { children: "D" }), _el$89);
					return _el$86;
				})()] : void 0;
			};
		})(), _el$82);
		_$insert(_el$78, (() => {
			var _c$13 = _$memo(() => {
				return !!(!records().length || details());
			});
			return () => {
				return _c$13() ? (() => {
					var _el$90 = _tmpl$28();
					var _el$91 = _el$90.firstChild;
					_$insert(_el$91, _$createComponent(SegmentView, { get seg() {
						return seg();
					} }));
					return _el$90;
				})() : void 0;
			};
		})(), _el$83);
		_$effect(() => !!(!records().length || details()), (_v$) => {
			_el$78.classList.toggle("sp-imm-col--wide", _v$);
		});
		return _el$78;
	}
	function RecordRow(p) {
		var _el$92 = _tmpl$29();
		var _el$93 = _el$92.firstChild;
		var _el$94 = _el$93.firstChild;
		var _el$95 = _el$93.nextSibling;
		var _el$96 = _el$95.nextSibling;
		_el$92._$$click = () => openRef(p.r.ref, p.place);
		_$insert(_el$92, _$createComponent(Mark, {
			get icon() {
				return p.r.icon;
			},
			get label() {
				return p.r.label;
			},
			get tone() {
				return p.r.tone;
			}
		}), _el$93);
		_$insert(_el$94, () => {
			return p.r.label;
		});
		_$insert(_el$93, (() => {
			var _c$14 = _$memo(() => {
				return !!p.r.meta;
			});
			return () => {
				return _c$14() ? (() => {
					var _el$97 = _tmpl$30();
					_$insert(_el$97, () => {
						return p.r.meta;
					});
					return _el$97;
				})() : void 0;
			};
		})(), null);
		_$insert(_el$92, (() => {
			var _c$15 = _$memo(() => {
				return !!p.r.tone;
			});
			return () => {
				return _c$15() ? (() => {
					var _el$98 = _tmpl$30();
					_$effect(() => _$readShallow(dotClass(p.r.tone)), (_v$, _$p) => {
						_$className(_el$98, _v$, _$p);
					});
					return _el$98;
				})() : void 0;
			};
		})(), _el$95);
		_$insert(_el$92, _$createComponent(Ic, { name: "chevron-right" }), _el$96);
		return _el$92;
	}
	/** A thing: its name, its state, its views as numbered verbs and its siblings either side. */
	function Card() {
		const ref = () => seg().ref;
		const pos = () => siblings().findIndex((x) => x.ref.id === ref().id);
		let first;
		onSettled(() => {
			if (!rootEl.contains(document.activeElement) || document.activeElement === document.body) first?.focus();
		});
		var _el$99 = _tmpl$31();
		var _el$100 = _el$99.firstChild;
		var _el$101 = _el$100.firstChild;
		var _el$102 = _el$101.firstChild;
		var _el$103 = _el$102.nextSibling;
		var _el$104 = _el$101.nextSibling;
		var _el$105 = _el$104.nextSibling;
		var _el$106 = _el$105.firstChild;
		var _el$107 = _el$106.nextSibling;
		var _el$108 = _el$105.nextSibling;
		var _el$109 = _el$108.nextSibling;
		var _el$110 = _el$109.nextSibling;
		_$insert(_el$100, (() => {
			var _c$16 = _$memo(() => {
				return siblings().length > 1;
			});
			return () => {
				return _c$16() ? [(() => {
					var _el$111 = _tmpl$32();
					_el$111._$$click = () => sibling(-1);
					_$insert(_el$111, _$createComponent(Ic, {
						name: "chevron-left",
						lg: true
					}));
					return _el$111;
				})(), (() => {
					var _el$112 = _tmpl$33();
					_el$112._$$click = () => sibling(1);
					_$insert(_el$112, _$createComponent(Ic, {
						name: "chevron-right",
						lg: true
					}));
					return _el$112;
				})()] : void 0;
			};
		})(), _el$101);
		_$insert(_el$101, _$createComponent(Mark, {
			get icon() {
				return record()?.icon ?? place()?.icon;
			},
			get label() {
				return place()?.label ?? "";
			}
		}), _el$102);
		_$insert(_el$101, () => {
			return place()?.label;
		}, _el$103);
		_$insert(_el$104, () => {
			return record()?.label ?? ref().label ?? ref().id;
		});
		_$insert(_el$105, (() => {
			var _c$17 = _$memo(() => {
				return !!record()?.tone;
			});
			return () => {
				return _c$17() ? (() => {
					var _el$113 = _tmpl$30();
					_$effect(() => _$readShallow(dotClass(record().tone)), (_v$, _$p) => {
						_$className(_el$113, _v$, _$p);
					});
					return _el$113;
				})() : void 0;
			};
		})(), _el$106);
		_$insert(_el$105, () => {
			return record()?.meta ?? ref().kind;
		}, _el$107);
		_$insert(_el$108, _$createComponent(For, {
			get each() {
				return views();
			},
			children: (v, i) => (() => {
				var _el$114 = _tmpl$34();
				var _el$115 = _el$114.firstChild;
				var _el$116 = _el$115.nextSibling;
				_el$114._$$click = () => setLens(v.id);
				_$ref(() => {
					return (el) => {
						if (i() === 0) first = el;
					};
				}, _el$114);
				_$insert(_el$114, _$createComponent(Ic, {
					get name() {
						return _$memo(() => {
							return !!(v.icon && ICONS[v.icon]);
						})() ? v.icon : "file";
					},
					lg: true
				}), _el$115);
				_$insert(_el$115, () => {
					return v.label;
				});
				_$insert(_el$114, (() => {
					var _c$20 = _$memo(() => {
						return i() < 9;
					});
					return () => {
						return _c$20() ? _$createComponent(Kbd, { get children() {
							return i() + 1;
						} }) : void 0;
					};
				})(), _el$116);
				return _el$114;
			})()
		}));
		_$insert(_el$100, (() => {
			var _c$18 = _$memo(() => {
				return !!(record()?.menu ?? []).length;
			});
			return () => {
				return _c$18() ? (() => {
					var _el$117 = _tmpl$35();
					_$insert(_el$117, _$createComponent(For, {
						get each() {
							return record().menu;
						},
						children: (m) => (() => {
							var _el$118 = _tmpl$36();
							var _el$119 = _el$118.firstChild;
							var _el$120 = _el$119.nextSibling;
							_el$118._$$click = () => m.run();
							_$insert(_el$118, (() => {
								var _c$21 = _$memo(() => {
									return !!(m.icon && ICONS[m.icon]);
								});
								return () => {
									return _c$21() ? _$createComponent(Ic, { get name() {
										return m.icon;
									} }) : void 0;
								};
							})(), _el$119);
							_$insert(_el$118, () => {
								return m.label;
							}, _el$120);
							_$effect(() => {
								return {
									e: !!m.danger,
									t: m.disabled
								};
							}, ({ e, t }, _p$) => {
								e !== _p$?.e && _el$118.classList.toggle("sp-btn--danger", e);
								t !== _p$?.t && _$setAttribute(_el$118, "disabled", t);
							});
							return _el$118;
						})()
					}));
					return _el$117;
				})() : void 0;
			};
		})(), _el$109);
		_$insert(_el$100, (() => {
			var _c$19 = _$memo(() => {
				return siblings().length > 1;
			});
			return () => {
				return _c$19() ? (() => {
					var _el$121 = _tmpl$37();
					var _el$122 = _el$121.firstChild;
					var _el$123 = _el$122.nextSibling;
					_$insert(_el$121, () => {
						return pos() + 1;
					}, _el$122);
					_$insert(_el$121, () => {
						return siblings().length;
					}, _el$123);
					return _el$121;
				})() : void 0;
			};
		})(), _el$110);
		return _el$99;
	}
	/** One view of a thing, full width, as a lens over the card. */
	function LensStage() {
		const s = () => seg();
		const v = () => views().find((x) => x.id === lens()) ?? views()[0];
		const shown = () => ({
			...s(),
			view: v()?.id
		});
		var _el$124 = _tmpl$38();
		var _el$125 = _el$124.firstChild;
		var _el$126 = _el$125.firstChild;
		var _el$127 = _el$126.nextSibling;
		var _el$128 = _el$127.nextSibling;
		var _el$129 = _el$125.nextSibling;
		var _el$130 = _el$129.firstChild;
		_$insert(_el$125, _$createComponent(Ic, {
			get name() {
				return _$memo(() => {
					return !!(v()?.icon && ICONS[v().icon]);
				})() ? v().icon : "file";
			},
			lg: true
		}), _el$126);
		_$insert(_el$126, () => {
			return v()?.label;
		});
		_$insert(_el$127, () => {
			return record()?.label ?? s().ref.label ?? s().ref.id;
		});
		_$insert(_el$128, _$createComponent(For, {
			get each() {
				return views();
			},
			children: (x) => (() => {
				var _el$131 = _tmpl$39();
				_el$131._$$click = () => setLens(x.id);
				_$insert(_el$131, () => {
					return x.label;
				});
				_$effect(() => x.id === v()?.id ? "true" : "false", (_v$) => {
					_$setAttribute(_el$131, "aria-pressed", _v$);
				});
				return _el$131;
			})()
		}));
		_$insert(_el$130, _$createComponent(Show, {
			get when() {
				return v();
			},
			keyed: true,
			get fallback() {
				return _tmpl$40();
			},
			children: (view) => _$createComponent(Guarded, {
				get component() {
					return view.render;
				},
				get props() {
					return { target: shown().ref };
				},
				get what() {
					return view.label;
				}
			})
		}));
		return _el$124;
	}
}
_$delegateEvents([
	"click",
	"input",
	"keydown",
	"mousemove"
]);
