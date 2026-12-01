import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=pg-terminal>`);
// Playground page for sparrow.terminal@1: a terminal on a local stand-in for a program, so the page needs no host.
import { Terminal } from "../kit/terminal.js";
const enc = new TextEncoder();
const dec = new TextDecoder();
/** A tiny line editor that answers like a shell: echo, colours, a box, Unicode and a link. */
function demoStream(observe = false) {
	const out = new Set();
	let held = [];
	let line = "";
	const write = (s) => {
		if (held) held.push(s);
		else queueMicrotask(() => {
			for (const f of out) f(enc.encode(s));
		});
	};
	const prompt = () => write("\x1B[38;5;149mdemo\x1B[0m:\x1B[34m~\x1B[0m$ ");
	const run = (cmd) => {
		if (cmd === "colors") {
			let s = "";
			for (let i = 0; i < 16; i++) s += `\x1b[48;5;${i}m  `;
			s += "\x1B[0m\r\n";
			for (let r = 0; r < 24; r++) s += `\x1b[48;2;${r * 10};${120 + r * 5};${200 - r * 8}m `;
			write(s + "\x1B[0m\r\n");
		} else if (cmd === "box") {
			write("┌──────────┐\r\n│ Sparrow  │\r\n└──────────┘\r\n");
		} else if (cmd === "unicode") {
			write("wide: 你好 ｶﾀｶﾅ  emoji: 🐦 👩‍💻  combining: é\r\n");
		} else if (cmd === "link") {
			write("\x1B]8;;https://github.com/aiviarium/sparrow\x07Sparrow on GitHub\x1B]8;;\x07\r\n");
		} else if (cmd) {
			write(`${cmd}: try colors, box, unicode or link\r\n`);
		}
		prompt();
	};
	write("\x1B]0;demo terminal\x07Commands: colors, box, unicode, link.\r\n");
	prompt();
	return {
		observe,
		onData: (fn) => {
			out.add(fn);
			for (const s of held ?? []) fn(enc.encode(s));
			held = undefined;
			return () => void out.delete(fn);
		},
		input: (bytes, automatic) => {
			if (automatic) return;
			for (const ch of dec.decode(bytes)) {
				if (ch === "\r") {
					write("\r\n");
					run(line.trim());
					line = "";
				} else if (ch === "") {
					if (line) {
						line = line.slice(0, -1);
						write("\b \b");
					}
				} else if (ch >= " ") {
					line += ch;
					write(ch);
				}
			}
		},
		credit: () => {},
		resize: () => {},
		focus: () => {}
	};
}
const Frame = (p) => (() => {
	var _el$ = _tmpl$();
	_$insert(_el$, () => {
		return p.children;
	});
	return _el$;
})();
export const TERMINAL_PAGES = { "sparrow.terminal@1": {
	group: "Text",
	about: "A terminal over herdr core’s attach stream: full-screen programs, mouse, colours, links, search and a key row on phones.",
	demos: [
		{
			title: "Shell",
			note: "Type colors, box, unicode or link. Right-click for copy, paste and find.",
			render: () => _$createComponent(Frame, { get children() {
				return _$createComponent(Terminal, {
					label: "Demo terminal",
					get stream() {
						return demoStream();
					}
				});
			} })
		},
		{
			title: "Observer",
			note: "Watching only: no input goes back.",
			render: () => _$createComponent(Frame, { get children() {
				return _$createComponent(Terminal, {
					label: "Watched terminal",
					get stream() {
						return demoStream(true);
					}
				});
			} })
		},
		{
			title: "Key row",
			note: "Shown on phones by default; forced on here.",
			render: () => _$createComponent(Frame, { get children() {
				return _$createComponent(Terminal, {
					label: "Terminal with keys",
					get stream() {
						return demoStream();
					},
					keyRow: true
				});
			} })
		}
	]
} };
