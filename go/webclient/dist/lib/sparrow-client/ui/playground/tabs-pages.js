import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { setStyleProperty as _$setStyleProperty } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<p class=pg-note>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=pg-stack><div data-demo=overflow style=max-width:100%>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=pg-stack><code class=pg-out data-demo=route></code><div class=pg-row><!><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><!>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div dir=rtl data-demo=rtl style=width:320px;max-width:100%>`);
// The playground page for sparrow.tabs@1: panels, the strip alone, overflow in a box whose width changes, the
// segmented look, closable tabs and right to left.
import { createSignal } from "solid-js";
import { Button, IconButton, Slider, Tabs } from "../kit/index.js";
const Panel = (p) => (() => {
	var _el$ = _tmpl$();
	_$insert(_el$, () => {
		return p.text;
	});
	return _el$;
})();
const MACHINE = [
	{
		id: "overview",
		label: "Overview",
		icon: "overview",
		render: () => _$createComponent(Panel, { text: "4 cores, 8 GiB, running for 3 days." })
	},
	{
		id: "disks",
		label: "Disks",
		icon: "hard-drive",
		count: 3,
		render: () => _$createComponent(Panel, { text: "root, data and scratch." })
	},
	{
		id: "network",
		label: "Network",
		icon: "globe",
		render: () => _$createComponent(Panel, { text: "Two interfaces, one public address." })
	},
	{
		id: "logs",
		label: "Logs",
		icon: "file-text",
		count: 0,
		render: () => _$createComponent(Panel, { text: "Nothing logged in the last hour." })
	},
	{
		id: "snapshots",
		label: "Snapshots",
		icon: "history",
		disabled: true,
		render: () => _$createComponent(Panel, { text: "Snapshots" })
	}
];
const REGIONS = [
	"Amsterdam",
	"Frankfurt",
	"London",
	"Paris",
	"Madrid",
	"Milan",
	"Stockholm",
	"Warsaw",
	"New York",
	"Toronto",
	"São Paulo",
	"Singapore",
	"Sydney",
	"Tokyo",
	"Mumbai",
	"Johannesburg"
];
const regionTabs = () => REGIONS.map((r) => ({
	id: r.toLowerCase().replace(/[^a-z]+/g, "-"),
	label: r,
	render: () => _$createComponent(Panel, { text: `Machines in ${r}.` })
}));
export const TABS_PAGES = { "sparrow.tabs@1": {
	group: "Navigation",
	about: "Sections of one thing, one shown at a time: a strip of tabs with the chosen tab’s panel under it, or the strip alone for a caller that draws the content itself.",
	demos: [
		{
			title: "With panels",
			note: "Tab enters the strip at the chosen tab; the arrow keys move and choose, Home and End go to the ends. Snapshots is disabled: the arrows reach it, but it can’t be chosen. A count shows while it is above zero.",
			render: () => _$createComponent(Tabs, {
				label: "Machine",
				tabs: MACHINE
			})
		},
		{
			title: "More tabs than fit",
			note: "Narrow the box: the strip scrolls sideways (a mouse wheel too), keeps the chosen tab in view, and the chevron lists the tabs out of sight.",
			render: () => {
				const [width, setWidth] = createSignal(420);
				var _el$2 = _tmpl$2();
				var _el$3 = _el$2.firstChild;
				_$insert(_el$2, _$createComponent(Slider, {
					label: "Width",
					get value() {
						return width();
					},
					onChange: setWidth,
					min: 160,
					max: 960,
					step: 10,
					unit: "px"
				}), _el$3);
				_$insert(_el$3, _$createComponent(Tabs, {
					label: "Regions",
					get tabs() {
						return regionTabs();
					},
					defaultValue: "tokyo"
				}));
				_$effect(() => `${width()}px`, (_v$) => {
					_$setStyleProperty(_el$3, "width", _v$);
				});
				return _el$2;
			}
		},
		{
			title: "The strip alone, controlled",
			note: "No tab has a panel: the caller shows what the chosen tab means, here as text. A value that is not a tab shows the first one.",
			render: () => {
				const [at, setAt] = createSignal("jobs");
				var _el$4 = _tmpl$3();
				var _el$5 = _el$4.firstChild;
				var _el$6 = _el$5.nextSibling;
				var _el$7 = _el$6.firstChild;
				var _el$8 = _el$7.nextSibling;
				_$insert(_el$4, _$createComponent(Tabs, {
					label: "Activity",
					get value() {
						return at();
					},
					onChange: setAt,
					tabs: [
						{
							id: "jobs",
							label: "Jobs"
						},
						{
							id: "audit",
							label: "Audit"
						},
						{
							id: "alerts",
							label: "Alerts",
							count: 2
						}
					]
				}), _el$5);
				_$insert(_el$5, at);
				_$insert(_el$6, _$createComponent(Button, {
					size: "sm",
					onClick: () => setAt("audit"),
					children: "Go to Audit"
				}), _el$7);
				_$insert(_el$6, _$createComponent(Button, {
					size: "sm",
					onClick: () => setAt("gone"),
					children: "Go to a tab that is not there"
				}), _el$8);
				return _el$4;
			}
		},
		{
			title: "Segmented",
			note: "For two to five short tabs. With fill they share the row, as on a phone.",
			render: () => (() => {
				var _el$9 = _tmpl$4();
				var _el$10 = _el$9.firstChild;
				var _el$11 = _el$10.nextSibling;
				_$insert(_el$9, _$createComponent(Tabs, {
					label: "Range",
					variant: "segmented",
					tabs: [
						{
							id: "day",
							label: "Day"
						},
						{
							id: "week",
							label: "Week"
						},
						{
							id: "month",
							label: "Month"
						}
					]
				}), _el$10);
				_$insert(_el$9, _$createComponent(Tabs, {
					label: "Source",
					variant: "segmented",
					fill: true,
					tabs: [{
						id: "preview",
						label: "Preview",
						render: () => _$createComponent(Panel, { text: "The page as it shows." })
					}, {
						id: "code",
						label: "Code",
						render: () => _$createComponent(Panel, { text: "<main>…</main>" })
					}]
				}), _el$11);
				return _el$9;
			})()
		},
		{
			title: "Closable, with a button after the strip",
			note: "Delete on a focused tab or a middle click closes it. The plus stays in view while the tabs scroll.",
			render: () => {
				let n = 3;
				const [files, setFiles] = createSignal([
					"main.ts",
					"kit.tsx",
					"README.md"
				]);
				const [at, setAt] = createSignal("main.ts");
				const close = (id) => {
					const list = files();
					const i = list.indexOf(id);
					const next = list.filter((f) => f !== id);
					setFiles(next);
					if (id === at()) setAt(next[Math.min(i, next.length - 1)] ?? "");
				};
				return _$createComponent(Tabs, {
					label: "Open files",
					get value() {
						return at();
					},
					onChange: setAt,
					onClose: close,
					get tabs() {
						return files().map((f) => ({
							id: f,
							label: f,
							icon: "file-text",
							render: () => _$createComponent(Panel, { text: `Editing ${f}.` })
						}));
					},
					get end() {
						return _$createComponent(IconButton, {
							icon: "plus",
							label: "New file",
							size: "sm",
							onClick: () => {
								const f = `untitled-${++n}.ts`;
								setFiles([...files(), f]);
								setAt(f);
							}
						});
					}
				});
			}
		},
		{
			title: "Right to left",
			note: "The strip reads from the right: the arrow keys follow the reading direction, and the menu of hidden tabs sits at the left end.",
			render: () => (() => {
				var _el$12 = _tmpl$5();
				_$insert(_el$12, _$createComponent(Tabs, {
					label: "Regions",
					get tabs() {
						return REGIONS.slice(0, 8).map((r) => ({
							id: r,
							label: r
						}));
					}
				}));
				return _el$12;
			})()
		}
	]
} };
