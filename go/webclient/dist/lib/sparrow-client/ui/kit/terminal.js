import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=sp-terminal data-part=terminal><div class=sp-terminal__screen data-slot=screen role=region></div><!><!>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-terminal__search data-slot=search><input class=sp-input type=search aria-label="Find in terminal"placeholder=Find><!><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=sp-terminal__closed data-slot=closed role=status>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-terminal__keys data-slot=keys role=toolbar aria-label="Terminal keys">`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<button type=button class=sp-terminal__key>`);
/// <reference lib="dom" />
// sparrow.terminal@1 (spec/ui.md section 3): a terminal any module can show, over herdr core's attach semantics
// (terminal-stream.ts). It draws with an emulator loaded on first use (terminal-xterm.ts), takes every key while
// focused, fits its pane, and keeps the stream's flow control: credit only for bytes it has drawn.
import { For, Show, createSignal, onSettled, untrack } from "solid-js";
import { def } from "./def.js";
import { IconButton } from "./kit.js";
import { itemMenu } from "./menus.js";
import { phone } from "./phone.js";
export { FRAME, encodeFrame, frameReader, hcFrames } from "./terminal-stream.js";
const ANSI = [
	"black",
	"red",
	"green",
	"yellow",
	"blue",
	"magenta",
	"cyan",
	"white",
	"brightBlack",
	"brightRed",
	"brightGreen",
	"brightYellow",
	"brightBlue",
	"brightMagenta",
	"brightCyan",
	"brightWhite"
];
/** The --sp-term-* palette and the monospace font, as the element sees them (so both themes and overrides apply). */
export function terminalLook(el) {
	const cs = getComputedStyle(el);
	const v = (n) => cs.getPropertyValue(n).trim();
	const theme = {
		background: v("--sp-term-bg"),
		foreground: v("--sp-term-fg"),
		cursor: v("--sp-term-cursor"),
		cursorAccent: v("--sp-term-bg"),
		selectionBackground: v("--sp-term-selection")
	};
	ANSI.forEach((name, i) => {
		const c = v(`--sp-term-${i}`);
		if (c) theme[name] = c;
	});
	for (const k of Object.keys(theme)) if (!theme[k]) delete theme[k];
	const size = parseFloat(v("--sp-term-font-size")) || 13;
	return {
		theme,
		fontFamily: v("--sp-mono") || "monospace",
		fontSize: size
	};
}
/** Emulator loader; tests swap it. */
export let loadEmulator = async (el, o) => (await import("./terminal-xterm.js")).createEmulator(el, o);
export function setEmulatorLoader(f) {
	loadEmulator = f;
}
/** The phone key row: what each key sends, with Ctrl and Alt as sticky modifiers. */
export const KEY_ROW = [
	{
		label: "Esc",
		send: "\x1B",
		name: "Escape"
	},
	{
		label: "Tab",
		send: "	",
		name: "Tab"
	},
	{
		label: "Ctrl",
		mod: "ctrl",
		name: "Control"
	},
	{
		label: "Alt",
		mod: "alt",
		name: "Alt"
	},
	{
		label: "←",
		send: "\x1B[D",
		name: "Left"
	},
	{
		label: "↑",
		send: "\x1B[A",
		name: "Up"
	},
	{
		label: "↓",
		send: "\x1B[B",
		name: "Down"
	},
	{
		label: "→",
		send: "\x1B[C",
		name: "Right"
	},
	{
		label: "|",
		send: "|",
		name: "Bar"
	},
	{
		label: "~",
		send: "~",
		name: "Tilde"
	},
	{
		label: "/",
		send: "/",
		name: "Slash"
	}
];
/** Applies sticky modifiers to one key's bytes: Ctrl turns a letter into its control code, Alt prefixes Esc. */
export function withModifiers(s, ctrl, alt) {
	let out = s;
	if (ctrl && out.length === 1) {
		const c = out.toUpperCase().charCodeAt(0);
		if (c >= 64 && c <= 95) out = String.fromCharCode(c - 64);
		else if (out === " ") out = "\0";
	}
	return alt ? "\x1B" + out : out;
}
/** OSC 52: "c;<base64>" sets the clipboard; "?" asks for it, which is never answered. */
export function osc52Text(data) {
	const i = data.indexOf(";");
	const b64 = i < 0 ? "" : data.slice(i + 1);
	if (!b64 || b64 === "?") return undefined;
	try {
		return new TextDecoder().decode(Uint8Array.from(atob(b64), (c) => c.charCodeAt(0)));
	} catch {
		return undefined;
	}
}
/** OSC 7: file://host/path, to the path. */
export function osc7Path(data) {
	try {
		const u = new URL(data);
		return u.protocol === "file:" ? decodeURIComponent(u.pathname) : undefined;
	} catch {
		return undefined;
	}
}
const enc = new TextEncoder();
/** The emulator's own stylesheet (copied next to this module by the build), once per document. */
function emulatorStyles(doc) {
	if (doc.querySelector("link[data-sparrow-terminal]")) return;
	const link = doc.createElement("link");
	link.rel = "stylesheet";
	link.href = new URL("./xterm.css", import.meta.url).href;
	link.dataset.sparrowTerminal = "";
	doc.head.appendChild(link);
}
export const Terminal = def("sparrow.terminal@1", (p) => {
	let host;
	let screen;
	let em;
	// Read once: a stream is a live connection, and a prop written as a call would make a new one on every read.
	const stream = untrack(() => p.stream);
	const [ready, setReady] = createSignal(false);
	const [closed, setClosed] = createSignal();
	const [searching, setSearching] = createSignal(false);
	const [query, setQuery] = createSignal("");
	const [ctrl, setCtrl] = createSignal(false);
	const [alt, setAlt] = createSignal(false);
	const showKeys = () => (p.keyRow ?? phone()) && !stream.observe;
	const send = (data, automatic) => {
		if (stream.observe) return;
		stream.input(typeof data === "string" ? enc.encode(data) : data, automatic);
	};
	const openLink = (url) => {
		if (!/^(https?|mailto):/i.test(url)) return;
		if (p.onLink) p.onLink(url);
		else window.open(url, "_blank", "noopener");
	};
	onSettled(() => {
		let disposed = false;
		const offs = [];
		emulatorStyles(host.ownerDocument);
		const look = terminalLook(host);
		void loadEmulator(screen, {
			...look,
			fontSize: untrack(() => p.fontSize) ?? look.fontSize,
			scrollback: untrack(() => p.scrollback) ?? 1e4,
			observe: Boolean(stream.observe),
			onLink: openLink
		}).then((e) => {
			if (disposed) {
				e.dispose();
				return;
			}
			em = e;
			e.onInput((d, automatic) => {
				if (!automatic && (ctrl() || alt()) && typeof d === "string") {
					d = withModifiers(d, ctrl(), alt());
					setCtrl(false);
					setAlt(false);
				}
				send(d, automatic);
			});
			e.onTitle((t) => p.onTitle?.(t));
			e.onOsc(7, (d) => {
				const c = osc7Path(d);
				if (c) p.onCwd?.(c);
				return true;
			});
			e.onOsc(52, (d) => {
				const text = osc52Text(d);
				if (text !== undefined && p.confirmClipboard) {
					void p.confirmClipboard(text).then((ok) => {
						if (ok) void navigator.clipboard?.writeText(text).catch(() => {});
					});
				}
				return true;
			});
			offs.push(stream.onData((bytes) => e.write(bytes, () => stream.credit(bytes.length))));
			if (stream.onClose) offs.push(stream.onClose((r) => setClosed(r ?? "ended")));
			if (stream.onResize) offs.push(stream.onResize((c, r) => {
				if (stream.observe) e.resize(c, r);
			}));
			const fit = () => {
				if (stream.observe) return;
				const s = e.fit();
				if (s) stream.resize(s.cols, s.rows);
			};
			const first = e.fit();
			if (!stream.observe) stream.resize(first?.cols ?? e.cols, first?.rows ?? e.rows);
			const ro = new ResizeObserver(() => fit());
			ro.observe(screen);
			offs.push(() => ro.disconnect());
			// A theme switch restyles the page: follow it.
			const mo = new MutationObserver(() => {
				const l = terminalLook(host);
				e.setTheme(l.theme, l.fontFamily, untrack(() => p.fontSize) ?? l.fontSize);
			});
			mo.observe(document.documentElement, {
				attributes: true,
				attributeFilter: ["data-theme"]
			});
			offs.push(() => mo.disconnect());
			setReady(true);
			if (untrack(() => p.autoFocus)) e.focus();
		}, (err) => {
			if (!disposed) setClosed(err instanceof Error ? err.message : String(err));
		});
		return () => {
			disposed = true;
			for (const f of offs) f();
			em?.dispose();
			em = undefined;
		};
	});
	// Every key typed into the terminal is the program's, Esc included: none reaches the shell's bindings or the
	// Esc stack (spec/ui.md 5.14).
	const keys = (e) => e.stopPropagation();
	const menu = () => [
		{
			label: "Copy",
			icon: "copy",
			disabled: !em?.hasSelection(),
			run: () => {
				const s = em?.selection();
				if (s) void navigator.clipboard?.writeText(s);
			}
		},
		...stream.observe ? [] : [{
			label: "Paste",
			icon: "clipboard",
			run: () => void navigator.clipboard?.readText().then((t) => t && em?.paste(t))
		}],
		{
			label: "Select all",
			run: () => em?.selectAll()
		},
		{
			label: "Find",
			icon: "search",
			run: () => setSearching(true)
		},
		{
			label: "Clear",
			run: () => em?.clear()
		}
	];
	const find = (back = false) => {
		const q = query();
		if (q) back ? em?.findPrevious(q) : em?.findNext(q);
	};
	var _el$ = _tmpl$();
	var _el$2 = _el$.firstChild;
	var _el$3 = _el$2.nextSibling;
	var _el$4 = _el$3.nextSibling;
	_el$._$$focusout = (e) => {
		if (!host.contains(e.relatedTarget)) stream.focus(false);
	};
	_el$._$$focusin = () => stream.focus(true);
	_el$._$$keydown = keys;
	var _ref$ = host;
	typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
		return _ref$;
	}, _el$) : host = _el$;
	_$insert(_el$, (() => {
		var _c$ = _$memo(() => {
			return !!searching();
		});
		return () => {
			return _c$() ? (() => {
				var _el$5 = _tmpl$2();
				var _el$6 = _el$5.firstChild;
				var _el$7 = _el$6.nextSibling;
				var _el$8 = _el$7.nextSibling;
				var _el$9 = _el$8.nextSibling;
				_el$6._$$keydown = (e) => {
					if (e.key === "Enter") {
						e.preventDefault();
						find(e.shiftKey);
					}
					if (e.key === "Escape") {
						e.preventDefault();
						setSearching(false);
						em?.clearSearch();
						em?.focus();
					}
				};
				_el$6._$$input = (e) => {
					setQuery(e.currentTarget.value);
					find();
				};
				// After the menu that opened it has put focus back where it was.
				_$ref(() => {
					return (el) => setTimeout(() => requestAnimationFrame(() => el.focus()), 0);
				}, _el$6);
				_$insert(_el$5, _$createComponent(IconButton, {
					icon: "chevron-up",
					size: "sm",
					label: "Previous match",
					onClick: () => find(true)
				}), _el$7);
				_$insert(_el$5, _$createComponent(IconButton, {
					icon: "chevron-down",
					size: "sm",
					label: "Next match",
					onClick: () => find()
				}), _el$8);
				_$insert(_el$5, _$createComponent(IconButton, {
					icon: "x",
					size: "sm",
					label: "Close find",
					onClick: () => {
						setSearching(false);
						em?.clearSearch();
						em?.focus();
					}
				}), _el$9);
				_$effect(() => query(), (_v$) => {
					_el$6.value = _v$ ?? "";
				});
				return _el$5;
			})() : void 0;
		};
	})(), _el$2);
	_$ref(() => {
		return (el) => {
			screen = el;
			itemMenu(menu, { label: p.label })(el);
		};
	}, _el$2);
	_$insert(_el$, (() => {
		var _c$2 = _$memo(() => {
			return !!closed();
		});
		return () => {
			return _c$2() ? (() => {
				var _el$10 = _tmpl$3();
				_$insert(_el$10, (() => {
					var _c$4 = _$memo(() => {
						return closed() === "ended";
					});
					return () => {
						return _c$4() ? "The terminal ended." : closed();
					};
				})());
				return _el$10;
			})() : void 0;
		};
	})(), _el$3);
	_$insert(_el$, (() => {
		var _c$3 = _$memo(() => {
			return !!showKeys();
		});
		return () => {
			return _c$3() ? (() => {
				var _el$11 = _tmpl$4();
				_$insert(_el$11, _$createComponent(For, {
					each: KEY_ROW,
					children: (k) => (() => {
						var _el$12 = _tmpl$5();
						_el$12._$$click = () => {
							if (k.mod === "ctrl") return setCtrl(!ctrl());
							if (k.mod === "alt") return setAlt(!alt());
							send(withModifiers(k.send, ctrl(), alt()), false);
							setCtrl(false);
							setAlt(false);
							em?.focus();
						};
						_el$12._$$pointerdown = (e) => e.preventDefault();
						_$insert(_el$12, () => {
							return k.label;
						});
						_$effect(() => {
							return {
								e: k.name,
								t: k.mod ? String(k.mod === "ctrl" ? ctrl() : alt()) : undefined
							};
						}, ({ e, t }, _p$) => {
							e !== _p$?.e && _$setAttribute(_el$12, "aria-label", e);
							t !== _p$?.t && _$setAttribute(_el$12, "aria-pressed", t);
						});
						return _el$12;
					})()
				}));
				return _el$11;
			})() : void 0;
		};
	})(), _el$4);
	_$effect(() => {
		return {
			e: ready() ? "" : undefined,
			t: stream.observe ? "" : undefined,
			a: closed() !== undefined ? "" : undefined,
			o: p.label
		};
	}, ({ e, t, a, o }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$, "data-ready", e);
		t !== _p$?.t && _$setAttribute(_el$, "data-observe", t);
		a !== _p$?.a && _$setAttribute(_el$, "data-closed", a);
		o !== _p$?.o && _$setAttribute(_el$2, "aria-label", o);
	});
	return _el$;
});
_$delegateEvents([
	"keydown",
	"focusin",
	"focusout",
	"input",
	"pointerdown",
	"click"
]);
