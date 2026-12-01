import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<button type=button class=pg-card data-demo=tile><strong>build-01</strong><span class=sp-muted>Running, 8 cores`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=pg-card><strong>build-01</strong><div class=sp-muted>Running, 8 cores`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=pg-stack style=max-width:420px><!><!><div class=pg-editable contenteditable=true data-demo=editable>An editable: select a word and right-click it.</div><p class=pg-note data-demo=prose>Plain text: select some of it and right-click the selection to copy it. Right-click anywhere else on the page and nothing opens, not the browser’s menu either.`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=pg-stack style=max-width:420px><div class=pg-editable contenteditable=true data-demo=editor aria-label=Editor>Right-click here, or press Shift+F10.`);
/// <reference lib="dom" />
// The playground page for context menus (spec/ui.md 3.4): sparrow.context-menu@1 on an area, and the kit-wide
// menus every item, text field and selection gets, with the browser's own menu suppressed everywhere else.
import { createSignal } from "solid-js";
import { ContextMenu, PointMenu, Rows, Table, Tabs, TextArea, TextField, WithMenu, longPress, shellUi } from "../kit/index.js";
const ui = shellUi("playground-menus");
const say = (title) => () => ui.toast({ title });
const MACHINES = [
	{
		id: "build-01",
		name: "build-01",
		state: "running",
		cores: 8
	},
	{
		id: "build-02",
		name: "build-02",
		state: "stopped",
		cores: 8
	},
	{
		id: "db-01",
		name: "db-01",
		state: "running",
		cores: 16
	}
];
const machineMenu = (m) => [
	{
		label: "Open",
		icon: "external",
		run: say(`Opened ${m.name}`)
	},
	{
		label: "Restart",
		icon: "refresh",
		run: say(`Restarting ${m.name}`)
	},
	{
		label: "Copy name",
		icon: "copy",
		group: "copy",
		run: say(`Copied ${m.name}`)
	},
	{
		label: "Delete",
		icon: "trash",
		danger: true,
		run: say(`Deleted ${m.name}`)
	}
];
export const MENU_PAGES = { "sparrow.context-menu@1": {
	group: "Overlays",
	about: "Every item with actions opens them on a right-click, a long press, Shift+F10 or the menu key: table rows, list rows, tabs, nav entries, and anything wrapped in WithMenu or given itemMenu. Text fields and selected text get Cut, Copy, Paste and Select all; elsewhere the browser’s own menu never shows. sparrow.context-menu@1 is the same for a whole area that takes focus itself.",
	demos: [
		{
			title: "Table rows",
			note: "Right-click a row, or tab to its open button and press Shift+F10 or the menu key. The same actions are behind the row’s menu button. On a phone, press and hold a row.",
			render: () => _$createComponent(Table, {
				label: "Machines",
				rows: MACHINES,
				key: (m) => m.id,
				columns: [
					{
						key: "name",
						title: "Name"
					},
					{
						key: "state",
						title: "State"
					},
					{
						key: "cores",
						title: "Cores",
						align: "end"
					}
				],
				onOpen: (m) => ui.toast({ title: `Opened ${m.name}` }),
				menu: machineMenu
			})
		},
		{
			title: "List rows",
			note: "A row of sparrow.rows@1 with `menu` opens it on a right-click or a long press too.",
			render: () => _$createComponent(Rows, {
				label: "Machines",
				get items() {
					return MACHINES.map((m) => ({
						id: m.id,
						label: m.name,
						sub: `${m.cores} cores`,
						icon: "server",
						onOpen: say(`Opened ${m.name}`),
						menu: machineMenu(m)
					}));
				}
			})
		},
		{
			title: "Tabs",
			note: "Right-click a tab: its own actions, then Close and Close others, since these tabs close.",
			render: () => {
				const [tabs, setTabs] = createSignal([
					"main.ts",
					"kit.tsx",
					"menus.tsx"
				].map((f) => ({
					id: f,
					label: f,
					icon: "file"
				})));
				return _$createComponent(Tabs, {
					label: "Files",
					get tabs() {
						return tabs();
					},
					onClose: (id) => setTabs((ts) => ts.filter((t) => t.id !== id)),
					menu: (t) => [{
						label: "Copy path",
						icon: "copy",
						run: say(`Copied src/${t.label}`)
					}]
				});
			}
		},
		{
			title: "Any element",
			note: "WithMenu (or itemMenu as a ref) gives any element an item’s actions without drawing anything of its own.",
			render: () => _$createComponent(WithMenu, {
				get items() {
					return machineMenu({ name: "build-01" });
				},
				label: "build-01 actions",
				get children() {
					return _tmpl$();
				}
			})
		},
		{
			title: "An area that takes focus",
			note: "sparrow.context-menu@1: the card is a tab stop of its own, for an area with nothing focusable in it.",
			render: () => _$createComponent(ContextMenu, {
				get items() {
					return machineMenu({ name: "build-01" });
				},
				label: "Machine actions",
				get children() {
					return _tmpl$2();
				}
			})
		},
		{
			title: "Text",
			note: "Right-click in a field or on selected text: Cut, Copy, Paste and Select all, greyed out when there is nothing to act on. Paste asks the browser for the clipboard; where it says no, a toast says which keys paste. On a phone a long press keeps the system’s own selection and menu.",
			render: () => {
				const [name, setName] = createSignal("build-01");
				const [notes, setNotes] = createSignal("Rebuilt on Tuesday.\nKeep the data disk.");
				var _el$3 = _tmpl$3();
				var _el$4 = _el$3.firstChild;
				var _el$5 = _el$4.nextSibling;
				var _el$6 = _el$5.nextSibling;
				_$insert(_el$3, _$createComponent(TextField, {
					label: "Name",
					get value() {
						return name();
					},
					onChange: setName
				}), _el$4);
				_$insert(_el$3, _$createComponent(TextField, {
					label: "Read only",
					value: "sk-live-0000",
					onChange: () => {},
					readOnly: true
				}), _el$5);
				_$insert(_el$3, _$createComponent(TextArea, {
					label: "Notes",
					get value() {
						return notes();
					},
					onChange: setNotes,
					rows: 3
				}), _el$6);
				return _el$3;
			}
		},
		{
			title: "An editor’s own menu",
			note: "An editor that claims the right-click (or Shift+F10) and opens PointMenu at the point with its own entries. The menu takes focus from the text, so the arrows and Escape reach it, and gives it back when it closes. “Turn into…” opens a second menu in its place as the first one closes.",
			render: () => {
				const [at, setAt] = createSignal();
				const entries = (x, y, back) => [{
					label: "Bold",
					run: say("Bold")
				}, {
					label: "Turn into…",
					run: () => setAt({
						x,
						y,
						back,
						items: [{
							label: "Heading",
							run: say("Turned into a heading")
						}, {
							label: "Quote",
							run: say("Turned into a quote")
						}]
					})
				}];
				const open = (el, x, y) => setAt({
					x,
					y,
					back: el,
					items: entries(x, y, el)
				});
				var _el$7 = _tmpl$4();
				var _el$8 = _el$7.firstChild;
				_$ref(() => {
					return (el) => {
						el.addEventListener("contextmenu", (e) => {
							e.preventDefault();
							// A long press sends this as well on Android: one menu for it.
							if (!at()) open(el, e.clientX, e.clientY);
						});
						el.addEventListener("keydown", (e) => {
							if (e.key !== "F10" || !e.shiftKey) return;
							e.preventDefault();
							const r = el.getBoundingClientRect();
							open(el, r.left + 16, r.bottom);
						});
						longPress(el, (p) => !at() && open(el, p.x, p.y));
					};
				}, _el$8);
				_$insert(_el$7, _$createComponent(PointMenu, {
					get at() {
						return at();
					},
					onClose: () => setAt(undefined),
					label: "Editor actions"
				}), null);
				return _el$7;
			}
		}
	]
} };
