import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { spread as _$spread } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=pg-row>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=pg-stack><code class=pg-out>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=pg-stack>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=pg-card><strong></strong><div class=sp-muted>Running, 8 cores`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><!><!><!>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<div class=pg-grid><!><!><!>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<div class=sp-list role=list><!><!><!><!>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div class=pg-stack><code class=pg-out>selected: `);
var _tmpl$10 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><!><!>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=pg-tiles><!><!><!><!>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<div class=pg-tiles><!><!>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<input id=pg-f1 class=sp-input value=build-01>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<input id=pg-f2 class=sp-input value=hub..example aria-invalid=true>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<code class=pg-out>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<button>Filter`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<p class=sp-muted>Build host, 8 cores, 32 GB.`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<button>Details`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<div class=pg-row><div><div><strong>Ada Lovelace</strong></div><div class=sp-muted>Owner of 4 machines`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<p>Last change by <!>, two hours ago.`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<a>Ada Lovelace`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<pre class=pg-out>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<button>Save`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<button>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<span>Retention`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<div class=pg-stack style=max-width:280px><!><!><!>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<div class=pg-row style=align-items:flex-start><div style=flex:1></div><!>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><!><code class=pg-out>`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<div class=pg-stack><div class=pg-stack style=padding-left:24px>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><code class=pg-out>`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<div class=pg-stack style=max-width:360px><!><!><code class=pg-out>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<div class=sp-card><!><!><!>`);
/// <reference lib="dom" />
// A page for every sparrow.*@1 part: its states and sizes, controlled and uncontrolled use, and what its keys do.
// The props table under each page comes from kit/types.ts (props-data.ts). test/playground.test.ts fails while a
// registered part has no page here.
import { NAV_PAGES } from "./nav-pages.js";
import { TABS_PAGES } from "./tabs-pages.js";
import { MENU_PAGES } from "./menu-pages.js";
import { SHELL_PAGES } from "./shell-pages.js";
import { TERMINAL_PAGES } from "./terminal-pages.js";
import { For, Show, createSignal, onCleanup } from "solid-js";
import { T } from "@aiviarium/sparrow";
import { Checkbox, Combobox, DatePicker, InlineField, NumberField, PasswordInput, RadioGroup, SearchField, Segmented, Select, Slider, Switch, TagInput, TextArea, TextField, TimeInput, Avatar, AvatarStack, Badge, Actions, Button, Chip, Count, Identicon, InfoTip, Kbd, Progress, Skeleton, Spinner, StatusDot, Tooltip, Truncate, Callout, Confirm, Controls, Dialog, Empty, Field, Flow, Form, Icon, IconButton, Menu, Prompt, Props, Rows, ListRow, FilterBar, SelectionBar, Tree, SchemaForm, RowEditor, SettingRow, CodeBlock, LogViewer, JsonView, CopyBlock, WidgetCard, Sparkline, Gauge, Ring, Uptime, Meters, Stat, State, Table, HoverCard, Popover, Sheet, Value, shellUi, toJson } from "../kit/index.js";
const ui = shellUi("playground");
const TONES = [
	"neutral",
	"info",
	"ok",
	"warn",
	"danger"
];
const say = (title) => () => ui.toast({ title });
const MENU = [
	{
		label: "Open",
		icon: "external",
		run: say("Open")
	},
	{
		label: "Rename",
		icon: "file",
		run: say("Rename")
	},
	{
		label: "Disabled",
		disabled: true,
		run: () => {}
	},
	{
		label: "Delete",
		icon: "trash",
		danger: true,
		run: say("Delete")
	}
];
const row = (...children) => (() => {
	var _el$ = _tmpl$();
	_$insert(_el$, children);
	return _el$;
})();
const hueOfTag = (t) => [
	"sky",
	"teal",
	"mint",
	"amber"
][t.length % 4];
export const MACHINES = [
	{
		id: "m1",
		name: "build-01",
		state: "running",
		cpu: 4,
		memory: 8 * 2 ** 30,
		created: "2026-10-02"
	},
	{
		id: "m2",
		name: "db-primary",
		state: "running",
		cpu: 8,
		memory: 32 * 2 ** 30,
		created: "2026-08-14"
	},
	{
		id: "m3",
		name: "staging-web",
		state: "stopped",
		cpu: 2,
		memory: 4 * 2 ** 30,
		created: "2026-11-20"
	},
	{
		id: "m4",
		name: "gpu-lab",
		state: "error",
		cpu: 16,
		memory: 64 * 2 ** 30,
		created: "2026-06-30"
	}
];
const STATE_TONE = {
	running: "ok",
	stopped: "neutral",
	error: "danger"
};
/** Many machines, for the long table. */
const manyMachines = (n) => Array.from({ length: n }, (_, i) => {
	const base = MACHINES[i % MACHINES.length];
	return {
		...base,
		id: `x${i}`,
		name: `${base.name}-${String(i).padStart(5, "0")}`,
		cpu: 1 + i * 7 % 16,
		memory: (1 + i * 13 % 64) * 2 ** 30
	};
});
/** Ten thousand machines, for the long table and list. */
const TEN_K = manyMachines(1e4);
/** A hundred folders of a hundred files, for the long tree. */
const BIG_TREE = Array.from({ length: 100 }, (_, f) => ({
	id: `folder-${f + 1}`,
	label: `Folder ${f + 1}`,
	icon: "folder",
	children: Array.from({ length: 100 }, (_, i) => ({
		id: `folder-${f + 1}/file-${i + 1}`,
		label: `File ${i + 1}.txt`,
		icon: "file"
	}))
}));
const SAMPLE_CODE = `// Start a machine and wait until it answers.
import { connect } from '@aiviarium/sparrow';

export async function start(name: string, cores = 4): Promise<Machine> {
  const hub = await connect('wss://hub.example.org');
  const m = await hub.machines.create({ name, cores, image: "debian/13" });
  await m.ready(30_000); /* thirty seconds */
  return m;
}
`;
const LOG_LINES = [
	{
		id: 1,
		at: "2026-12-01T09:14:02Z",
		text: "pulling debian/13"
	},
	{
		id: 2,
		at: "2026-12-01T09:14:05Z",
		text: "image verified: sha256:7f3a9c21e0b4"
	},
	{
		id: 3,
		at: "2026-12-01T09:14:06Z",
		level: "debug",
		text: "mounting /var/lib/sparrow (ext4, 40 GiB)"
	},
	{
		id: 4,
		at: "2026-12-01T09:14:09Z",
		level: "warn",
		text: "clock skew of 1.2s against the hub"
	},
	{
		id: 5,
		at: "2026-12-01T09:14:11Z",
		text: "network up on mesh0 (10.0.4.12)"
	},
	{
		id: 6,
		at: "2026-12-01T09:14:12Z",
		level: "error",
		text: "health check failed: connection refused on :8080"
	},
	{
		id: 7,
		at: "2026-12-01T09:14:15Z",
		text: "retrying health check in 5s"
	}
];
const SAMPLE_JSON = {
	name: "build-01",
	cores: 4,
	running: true,
	owner: null,
	tags: ["ci", "linux"],
	network: {
		address: "10.0.4.12",
		mesh: "mesh0",
		ports: [{
			port: 8080,
			proto: "tcp"
		}]
	}
};
const SPARK = [
	3,
	5,
	4,
	8,
	6,
	9,
	7,
	12,
	10,
	8,
	11,
	14,
	9,
	13,
	15,
	12,
	10,
	16,
	14,
	18
];
/** A facet with one struct, annotated the way a form reads it: groups, defaults, choices, and one kit prefix. */
const SAMPLE_FACET = {
	id: 16,
	name: "acme.machines",
	version: "1.0.0",
	implements: null,
	retired: [],
	services: [],
	annotations: {},
	sigils: [{
		id: 64,
		name: "Arch.amd64",
		kind: 0,
		annotations: { "ui.label": "x86-64" }
	}, {
		id: 65,
		name: "Arch.arm64",
		kind: 0,
		annotations: { "ui.label": "Arm" }
	}],
	types: [{
		kind: "enum",
		id: 64,
		name: "Arch",
		values: [64, 65],
		annotations: {}
	}, {
		kind: "struct",
		id: 66,
		name: "MachineSpec",
		flags: 0,
		annotations: {},
		fields: [
			{
				tag: 0,
				name: "name",
				type: T.string,
				flags: 0,
				annotations: {
					"ui.placeholder": "build-01",
					"ui.help": "Lowercase letters, digits and dashes."
				}
			},
			{
				tag: 1,
				name: "image",
				type: T.string,
				flags: 0,
				annotations: {
					"ui.choices": [
						"debian/13",
						"ubuntu/24.04",
						"alpine/3.21"
					],
					"ui.default": "debian/13"
				}
			},
			{
				tag: 2,
				name: "arch",
				type: [2, 64],
				flags: 1,
				annotations: {}
			},
			{
				tag: 3,
				name: "cores",
				type: T.uint,
				flags: 0,
				annotations: {
					"ui.group": "Size",
					"ui.default": 2,
					"ui.min": 1,
					"ui.max": 32
				}
			},
			{
				tag: 4,
				name: "memory",
				type: T.uint,
				flags: 0,
				annotations: {
					"ui.group": "Size",
					"ui.kind": "bytes",
					"ui.default": 4 * 2 ** 30
				}
			},
			{
				tag: 5,
				name: "autostart",
				type: T.bool,
				flags: 0,
				annotations: {
					"ui.group": "Size",
					"ui.label": "Start with the host"
				}
			},
			{
				tag: 6,
				name: "token",
				type: [2, T.string],
				flags: 1,
				annotations: {
					"rookery.ui.secret": true,
					"rookery.ui.group": "Access",
					"rookery.ui.help": "Read as ui.* through the prefix option."
				}
			}
		]
	}]
};
const TREE = [
	{
		id: "hosts",
		label: "Hosts",
		icon: "server",
		meta: "3",
		children: [
			{
				id: "h1",
				label: "build-01",
				tone: "ok",
				children: [{
					id: "h1-c1",
					label: "web",
					icon: "box"
				}, {
					id: "h1-c2",
					label: "worker",
					icon: "box"
				}]
			},
			{
				id: "h2",
				label: "db-primary",
				tone: "ok",
				children: []
			},
			{
				id: "h3",
				label: "gpu-lab",
				tone: "danger",
				disabled: true
			}
		]
	},
	{
		id: "nets",
		label: "Networks",
		icon: "globe",
		meta: "1",
		children: [{
			id: "n1",
			label: "mesh"
		}]
	},
	{
		id: "readme",
		label: "README",
		icon: "file"
	}
];
/** One field of every kind, for the form and the control pages. */
export const SAMPLE_FIELDS = [
	{
		key: "name",
		kind: "text",
		required: true,
		placeholder: "build-01",
		help: "Lowercase letters, digits and dashes."
	},
	{
		key: "notes",
		kind: "longtext"
	},
	{
		key: "cpu",
		kind: "number",
		min: 1,
		max: 32,
		unit: "cores"
	},
	{
		key: "autostart",
		kind: "boolean",
		title: "Start with the host"
	},
	{
		key: "size",
		kind: "enum",
		options: [
			{
				value: "s",
				label: "Small"
			},
			{
				value: "m",
				label: "Medium"
			},
			{
				value: "l",
				label: "Large"
			}
		],
		segmented: true
	},
	{
		key: "region",
		kind: "enum",
		options: [
			{
				value: "eu",
				label: "Europe"
			},
			{
				value: "us",
				label: "United States"
			},
			{
				value: "ap",
				label: "Asia Pacific"
			}
		]
	},
	{
		key: "token",
		kind: "secret"
	},
	{
		key: "expires",
		kind: "date"
	},
	{
		key: "backupAt",
		kind: "datetime"
	},
	{
		key: "disk",
		kind: "bytes"
	},
	{
		key: "tags",
		kind: "tags"
	},
	{
		key: "labels",
		kind: "json"
	},
	{
		key: "description",
		kind: "richtext"
	},
	{
		key: "price",
		kind: "currency",
		unit: "EUR",
		min: 0
	},
	{
		key: "project",
		kind: "ref",
		format: "project",
		options: [{
			value: "p1",
			label: "Infra"
		}, {
			value: "p2",
			label: "Web"
		}]
	},
	{
		key: "seed",
		kind: "blob",
		maxLength: 1024 * 1024
	},
	{
		key: "embedding",
		kind: "vector"
	}
];
const SAMPLE_VALUES = {
	text: "build-01",
	longtext: "A machine for CI builds.\nRebuilt weekly.",
	number: 4,
	boolean: true,
	enum: "m",
	secret: "",
	date: "2026-12-31",
	datetime: new Date("2026-12-01T03:00:00Z"),
	bytes: 20 * 2 ** 30,
	tags: ["ci", "linux"],
	json: { team: "infra" },
	richtext: "Builds the web app.\n\nRuns nightly at 03:00.",
	currency: 12.5,
	ref: "p1",
	blob: new TextEncoder().encode("hello, sparrow"),
	vector: [
		.12,
		-.5,
		.33,
		1
	]
};
function controlPage(kind) {
	const spec = SAMPLE_FIELDS.find((f) => f.kind === kind);
	return {
		group: "Fields",
		about: `The ${kind} control a form draws for a field of kind "${kind}". Every control takes the same props.`,
		demos: [{
			title: "Controlled",
			note: "The value below follows every change.",
			render: () => {
				const C = Controls[kind];
				const [v, setV] = createSignal(SAMPLE_VALUES[kind]);
				var _el$2 = _tmpl$2();
				var _el$3 = _el$2.firstChild;
				_$insert(_el$2, _$createComponent(Field, {
					get label() {
						return spec.title ?? spec.key;
					},
					for: `pg-${kind}`,
					get help() {
						return spec.help;
					},
					get children() {
						return _$createComponent(C, {
							id: `pg-${kind}`,
							spec,
							get value() {
								return v();
							},
							onChange: setV
						});
					}
				}), _el$3);
				_$insert(_el$3, () => {
					return toJson(v());
				});
				return _el$2;
			}
		}, {
			title: "Invalid and read-only",
			render: () => {
				const C = Controls[kind];
				var _el$4 = _tmpl$3();
				var _el$5 = _el$4.firstChild;
				var _el$6 = _el$5.nextSibling;
				_$insert(_el$4, _$createComponent(Field, {
					label: "Invalid",
					for: `pg-${kind}-bad`,
					error: "This needs a value.",
					get children() {
						return _$createComponent(C, {
							id: `pg-${kind}-bad`,
							spec,
							get value() {
								return SAMPLE_VALUES[kind];
							},
							onChange: () => {},
							invalid: true
						});
					}
				}), _el$5);
				_$insert(_el$4, _$createComponent(Field, {
					label: "Read-only",
					for: `pg-${kind}-ro`,
					get children() {
						return _$createComponent(C, {
							id: `pg-${kind}-ro`,
							get spec() {
								return {
									...spec,
									readOnly: true
								};
							},
							get value() {
								return SAMPLE_VALUES[kind];
							},
							onChange: () => {}
						});
					}
				}), _el$6);
				return _el$4;
			}
		}]
	};
}
export const PAGES = {
	"sparrow.icon@1": {
		group: "Basics",
		about: "A Lucide icon by name, drawn in the current text colour.",
		demos: [{
			title: "Sizes",
			render: () => row(_$createComponent(Icon, {
				name: "server",
				size: "sm"
			}), _$createComponent(Icon, { name: "server" }))
		}, {
			title: "Some names",
			render: () => row(...[
				"home",
				"search",
				"sliders",
				"folder",
				"users",
				"trash",
				"check",
				"x",
				"plus",
				"refresh",
				"square",
				"sparkles"
			].map((n) => _$createComponent(Icon, { name: n })))
		}]
	},
	"sparrow.button@1": {
		group: "Basics",
		about: "A button with a label, and an icon if it helps.",
		demos: [
			{
				title: "Variants",
				render: () => row(_$createComponent(Button, { children: "Default" }), _$createComponent(Button, {
					variant: "primary",
					children: "Primary"
				}), _$createComponent(Button, {
					variant: "ghost",
					children: "Ghost"
				}), _$createComponent(Button, {
					variant: "danger",
					children: "Delete"
				}))
			},
			{
				title: "Sizes and icons",
				render: () => row(_$createComponent(Button, {
					size: "sm",
					icon: "plus",
					children: "Small"
				}), _$createComponent(Button, {
					icon: "plus",
					children: "Medium"
				}), _$createComponent(Button, {
					icon: "refresh",
					variant: "ghost",
					size: "sm",
					children: "Refresh"
				}))
			},
			{
				title: "Busy and disabled",
				note: "Press the first one: it stays busy for a second and ignores presses meanwhile.",
				render: () => {
					const [busy, setBusy] = createSignal(false);
					const run = () => {
						setBusy(true);
						setTimeout(() => setBusy(false), 1e3);
					};
					return row(_$createComponent(Button, {
						variant: "primary",
						get busy() {
							return busy();
						},
						onClick: run,
						children: "Save"
					}), _$createComponent(Button, {
						disabled: true,
						children: "Disabled"
					}));
				}
			}
		]
	},
	"sparrow.icon-button@1": {
		group: "Basics",
		about: "A button that is only an icon. Its label is read out and shown as a tooltip.",
		demos: [{
			title: "Variants",
			render: () => row(_$createComponent(IconButton, {
				icon: "copy",
				label: "Edit"
			}), _$createComponent(IconButton, {
				icon: "plus",
				label: "Add",
				variant: "primary"
			}), _$createComponent(IconButton, {
				icon: "refresh",
				label: "Refresh",
				variant: "ghost"
			}), _$createComponent(IconButton, {
				icon: "trash",
				label: "Delete",
				variant: "danger"
			}))
		}, {
			title: "Small, busy and disabled",
			render: () => row(_$createComponent(IconButton, {
				icon: "copy",
				label: "Edit",
				size: "sm"
			}), _$createComponent(IconButton, {
				icon: "refresh",
				label: "Refresh",
				busy: true
			}), _$createComponent(IconButton, {
				icon: "trash",
				label: "Delete",
				disabled: true
			}))
		}]
	},
	"sparrow.actions@1": {
		group: "Basics",
		about: "A record’s or a page’s actions: one or two as buttons, the rest in a menu beside them. Destructive actions are always in the menu, last. Use it in a record’s head instead of a row of buttons.",
		demos: [
			{
				title: "A record’s head",
				note: "Four actions: the first shows, the rest and Remove are in the menu.",
				render: () => row(_$createComponent(Actions, {
					label: "atelier actions",
					get items() {
						return [
							{
								label: "Rename",
								icon: "edit",
								run: say("Rename")
							},
							{
								label: "Labels",
								icon: "tag",
								run: say("Labels")
							},
							{
								label: "Update rookeryd",
								icon: "download",
								run: say("Update rookeryd")
							},
							{
								label: "Remove",
								icon: "trash",
								danger: true,
								run: say("Remove")
							}
						];
					}
				}))
			},
			{
				title: "Primary actions",
				note: "primary marks the buttons, at most two; the first marked is the accent one.",
				render: () => row(_$createComponent(Actions, { get items() {
					return [
						{
							label: "Edit",
							icon: "edit",
							run: say("Edit")
						},
						{
							label: "Deploy",
							icon: "upload",
							primary: true,
							run: say("Deploy")
						},
						{
							label: "Restart",
							icon: "refresh",
							primary: true,
							run: say("Restart")
						},
						{
							label: "Delete",
							icon: "trash",
							danger: true,
							run: say("Delete")
						}
					];
				} }))
			},
			{
				title: "Two actions",
				note: "With nothing for the menu but one action, both show.",
				render: () => row(_$createComponent(Actions, { get items() {
					return [{
						label: "Copy",
						icon: "copy",
						run: say("Copy")
					}, {
						label: "Sign out",
						icon: "logout",
						run: say("Sign out")
					}];
				} }))
			},
			{
				title: "Busy",
				render: () => row(_$createComponent(Actions, { get items() {
					return [{
						label: "Apply",
						primary: true,
						busy: true,
						run: say("Apply")
					}, {
						label: "Remove",
						danger: true,
						run: say("Remove")
					}];
				} }))
			}
		]
	},
	"sparrow.menu@1": {
		group: "Overlays",
		about: "A list of actions, from a button or from the item itself. Destructive ones go last, behind a line, and a line separates groups. From a button it is a bottom sheet on a phone.",
		demos: [
			{
				title: "Icon trigger",
				note: "Arrow keys move, Enter runs, Esc closes. Disabled items are skipped.",
				render: () => row(_$createComponent(Menu, { items: MENU }))
			},
			{
				title: "Labelled trigger",
				render: () => row(_$createComponent(Menu, {
					items: MENU,
					label: "Actions",
					icon: "chevron-down"
				}))
			},
			{
				title: "Groups",
				render: () => row(_$createComponent(Menu, {
					label: "File actions",
					get items() {
						return [
							{
								label: "Open",
								icon: "external",
								group: "open",
								run: say("Open")
							},
							{
								label: "Open to the side",
								icon: "panel-right",
								group: "open",
								run: say("Open to the side")
							},
							{
								label: "Copy path",
								icon: "copy",
								group: "edit",
								run: say("Copy path")
							},
							{
								label: "Rename",
								icon: "edit",
								group: "edit",
								run: say("Rename")
							},
							{
								label: "Delete",
								icon: "trash",
								danger: true,
								run: say("Delete")
							}
						];
					}
				}))
			},
			{
				title: "From the item",
				note: "trigger=\"context\": no button. Right-click a row, press and hold it on a touch screen, or focus it and press Shift+F10.",
				render: () => (() => {
					var _el$7 = _tmpl$4();
					_$insert(_el$7, () => {
						return ["build-01", "build-02"].map((name) => _$createComponent(Menu, {
							items: MENU,
							label: `${name} actions`,
							trigger: "context",
							get children() {
								var _el$8 = _tmpl$5();
								var _el$9 = _el$8.firstChild;
								_$insert(_el$9, name);
								return _el$8;
							}
						}));
					});
					return _el$7;
				})()
			}
		]
	},
	"sparrow.badge@1": {
		group: "Basics",
		about: "A short label with a tone: a count, a kind, a flag.",
		demos: [{
			title: "Tones",
			render: () => row(...TONES.map((t) => _$createComponent(Badge, {
				tone: t,
				children: t
			})))
		}]
	},
	"sparrow.state@1": {
		group: "Basics",
		about: "A status with a dot: running, stopped, failing.",
		demos: [{
			title: "Tones",
			render: () => row(...TONES.map((t) => _$createComponent(State, {
				tone: t,
				children: t
			})))
		}]
	},
	"sparrow.callout@1": {
		group: "Basics",
		about: "A note in the flow of a page, with a tone, a title and actions.",
		demos: [{
			title: "Tones",
			render: () => (() => {
				var _el$10 = _tmpl$6();
				var _el$11 = _el$10.firstChild;
				var _el$12 = _el$11.nextSibling;
				var _el$13 = _el$12.nextSibling;
				var _el$14 = _el$13.nextSibling;
				_$insert(_el$10, _$createComponent(Callout, {
					title: "Info",
					children: "The hub restarts its modules after an update."
				}), _el$11);
				_$insert(_el$10, _$createComponent(Callout, {
					tone: "ok",
					title: "Saved",
					children: "The profile is in use on 3 machines."
				}), _el$12);
				_$insert(_el$10, _$createComponent(Callout, {
					tone: "warn",
					title: "Certificate expires in 6 days",
					get actions() {
						return _$createComponent(Button, {
							size: "sm",
							children: "Renew"
						});
					},
					children: "Renew it before it lapses, or peers stop trusting this hub."
				}), _el$13);
				_$insert(_el$10, _$createComponent(Callout, {
					tone: "danger",
					title: "The nest is unreachable"
				}), _el$14);
				return _el$10;
			})()
		}]
	},
	"sparrow.empty@1": {
		group: "Basics",
		about: "What a list or page shows while it has nothing, with the way to add the first thing.",
		demos: [{
			title: "With an action",
			render: () => _$createComponent(Empty, {
				icon: "server",
				title: "No machines yet",
				get actions() {
					return _$createComponent(Button, {
						variant: "primary",
						icon: "plus",
						children: "Make a machine"
					});
				},
				children: "Make one with a provisioner: a container or a VM on a nest."
			})
		}]
	},
	"sparrow.stat@1": {
		group: "Data",
		about: "One figure with a label, and a hint or a tone.",
		demos: [{
			title: "Tones and hints",
			render: () => (() => {
				var _el$15 = _tmpl$7();
				var _el$16 = _el$15.firstChild;
				var _el$17 = _el$16.nextSibling;
				var _el$18 = _el$17.nextSibling;
				_$insert(_el$15, _$createComponent(Stat, {
					label: "Machines",
					value: "24",
					hint: "3 stopped"
				}), _el$16);
				_$insert(_el$15, _$createComponent(Stat, {
					label: "Status",
					value: "connected",
					tone: "ok"
				}), _el$17);
				_$insert(_el$15, _$createComponent(Stat, {
					label: "Failed jobs",
					value: "2",
					tone: "danger",
					hint: "last hour"
				}), _el$18);
				return _el$15;
			})()
		}]
	},
	"sparrow.props@1": {
		group: "Data",
		about: "Labelled values, for the details of one thing.",
		demos: [{
			title: "Details",
			render: () => _$createComponent(Props, { items: [
				{
					label: "Hub",
					value: "https://hub.example.org",
					mono: true
				},
				{
					label: "Principal",
					value: "user:ada",
					mono: true
				},
				{
					label: "Transport",
					value: "WebTransport"
				},
				{
					label: "Since",
					value: "2 hours ago"
				}
			] })
		}, {
			title: "Copy, help and stacked",
			note: "A copy button puts the value on the clipboard; stacked puts each label over its value, as on a phone.",
			render: () => (() => {
				var _el$19 = _tmpl$3();
				var _el$20 = _el$19.firstChild;
				var _el$21 = _el$20.nextSibling;
				_$insert(_el$19, _$createComponent(Props, {
					label: "Machine",
					items: [{
						label: "ID",
						value: "7f3a9c21",
						mono: true,
						copy: "7f3a9c21"
					}, {
						label: "Address",
						value: "10.0.4.12",
						mono: true,
						copy: "10.0.4.12",
						help: "On the mesh only."
					}]
				}), _el$20);
				_$insert(_el$19, _$createComponent(Props, {
					stacked: true,
					items: [{
						label: "Image",
						value: "debian/13"
					}, {
						label: "Created",
						value: "2026-10-02"
					}]
				}), _el$21);
				return _el$19;
			})()
		}]
	},
	"sparrow.list-row@1": {
		group: "Data",
		about: "One row of a list: an icon or avatar, a title and a sub line, something at the end and a menu. Rows draws these.",
		demos: [{
			title: "Kinds of row",
			render: () => {
				const [on, setOn] = createSignal(false);
				var _el$22 = _tmpl$8();
				var _el$23 = _el$22.firstChild;
				var _el$24 = _el$23.nextSibling;
				var _el$25 = _el$24.nextSibling;
				var _el$26 = _el$25.nextSibling;
				_$insert(_el$22, _$createComponent(ListRow, {
					id: "a",
					label: "build-01",
					sub: "4 cores",
					icon: "server",
					tone: "ok",
					get onOpen() {
						return say("Open build-01");
					},
					menu: MENU
				}), _el$23);
				_$insert(_el$22, _$createComponent(ListRow, {
					id: "b",
					label: "Ada Lovelace",
					sub: "user:ada",
					avatar: { name: "Ada Lovelace" },
					get end() {
						return _$createComponent(State, {
							tone: "ok",
							children: "online"
						});
					}
				}), _el$24);
				_$insert(_el$22, _$createComponent(ListRow, {
					id: "c",
					label: "Selectable",
					sub: "has a checkbox",
					selectable: true,
					get selected() {
						return on();
					},
					onSelectChange: setOn
				}), _el$25);
				_$insert(_el$22, _$createComponent(ListRow, {
					id: "d",
					label: "Disabled",
					sub: "cannot be opened",
					icon: "lock",
					disabled: true,
					get onOpen() {
						return say("never");
					}
				}), _el$26);
				return _el$22;
			}
		}]
	},
	"sparrow.rows@1": {
		group: "Data",
		about: "A list of things to open, each with an icon, a sub line, something at the end and a menu.",
		demos: [
			{
				title: "Rows",
				note: "Rows open with Enter or a click; the menu opens with its button, a right click, or a long press on a phone.",
				render: () => _$createComponent(Rows, { get items() {
					return MACHINES.map((m) => ({
						id: m.id,
						label: m.name,
						sub: `${m.cpu} cores`,
						icon: "server",
						tone: STATE_TONE[m.state],
						end: _$createComponent(State, {
							get tone() {
								return STATE_TONE[m.state] ?? "neutral";
							},
							get children() {
								return m.state;
							}
						}),
						onOpen: say(`Open ${m.name}`),
						menu: MENU
					}));
				} })
			},
			{
				title: "Groups and selection",
				render: () => {
					const [selected, setSelected] = createSignal([]);
					var _el$27 = _tmpl$9();
					var _el$28 = _el$27.firstChild;
					_$insert(_el$27, _$createComponent(Rows, {
						label: "Machines",
						get selected() {
							return selected();
						},
						onSelect: setSelected,
						get items() {
							return MACHINES.map((m) => ({
								id: m.id,
								label: m.name,
								sub: `${m.cpu} cores`,
								icon: "server",
								group: m.state === "running" ? "Running" : "Other"
							}));
						}
					}), _el$28);
					_$insert(_el$28, () => {
						return JSON.stringify(selected());
					}, null);
					return _el$27;
				}
			},
			{
				title: "Ten thousand rows",
				note: "The list layout draws only the rows in view and scrolls with the page. Arrow keys, Page Up and Down, Home and End move; typing jumps to a row; Enter opens.",
				render: () => {
					const items = TEN_K.map((m) => ({
						id: m.id,
						label: m.name,
						sub: `${m.cpu} cores`,
						icon: "server",
						end: _$createComponent(State, {
							get tone() {
								return STATE_TONE[m.state] ?? "neutral";
							},
							get children() {
								return m.state;
							}
						}),
						onOpen: say(`Open ${m.name}`),
						menu: MENU
					}));
					const [selected, setSelected] = createSignal([]);
					var _el$30 = _tmpl$9();
					var _el$31 = _el$30.firstChild;
					_$insert(_el$31, () => {
						return selected().length;
					}, null);
					_$insert(_el$30, _$createComponent(Rows, {
						label: "Ten thousand machines",
						items,
						get selected() {
							return selected();
						},
						onSelect: setSelected
					}), null);
					return _el$30;
				}
			},
			{
				title: "Plain",
				note: "No box and no lines, for rows that sit on a page or in a shell column (the immersive shell draws its records so).",
				render: () => _$createComponent(Rows, {
					plain: true,
					label: "Machines",
					get items() {
						return MACHINES.map((m) => ({
							id: m.id,
							label: m.name,
							sub: `${m.cpu} cores`,
							icon: "server",
							onOpen: say(`Open ${m.name}`),
							menu: MENU
						}));
					}
				})
			},
			{
				title: "Loading",
				render: () => _$createComponent(Rows, {
					items: [],
					loading: true
				})
			},
			{
				title: "Failed",
				render: () => _$createComponent(Rows, {
					items: [],
					get error() {
						return {
							title: "Can’t load the machines",
							detail: "The hub is not answering.",
							retry: say("Retry")
						};
					}
				})
			},
			{
				title: "Empty",
				render: () => _$createComponent(Rows, {
					items: [],
					get empty() {
						return _$createComponent(Empty, { title: "Nothing here" });
					}
				})
			}
		]
	},
	"sparrow.table@1": {
		group: "Data",
		about: "Rows and columns, sortable and selectable, with values drawn by their field kind.",
		demos: [
			{
				title: "Sort, select and open",
				note: "Press a column title to sort; a third press clears it. The checkboxes select; the menu is per row.",
				render: () => {
					const [sort, setSort] = createSignal({
						key: "name",
						dir: "asc"
					});
					const [selected, setSelected] = createSignal([]);
					const rows = () => {
						const s = sort();
						if (!s) return MACHINES;
						const k = s.key;
						return [...MACHINES].sort((a, b) => (a[k] < b[k] ? -1 : a[k] > b[k] ? 1 : 0) * (s.dir === "asc" ? 1 : -1));
					};
					var _el$33 = _tmpl$9();
					var _el$34 = _el$33.firstChild;
					_$insert(_el$33, _$createComponent(Table, {
						get rows() {
							return rows();
						},
						key: (r) => r.id,
						columns: [
							{
								key: "name",
								title: "Name",
								sortable: true
							},
							{
								key: "state",
								title: "State",
								render: (r) => _$createComponent(State, {
									get tone() {
										return STATE_TONE[r.state] ?? "neutral";
									},
									get children() {
										return r.state;
									}
								})
							},
							{
								key: "cpu",
								title: "CPU",
								sortable: true,
								align: "end",
								spec: {
									key: "cpu",
									kind: "number",
									unit: "cores"
								}
							},
							{
								key: "memory",
								title: "Memory",
								sortable: true,
								align: "end",
								spec: {
									key: "memory",
									kind: "bytes"
								}
							},
							{
								key: "created",
								title: "Created",
								spec: {
									key: "created",
									kind: "date"
								}
							}
						],
						get sort() {
							return sort();
						},
						onSort: setSort,
						get selected() {
							return selected();
						},
						onSelect: setSelected,
						onOpen: (r) => ui.toast({ title: `Open ${r.name}` }),
						menu: () => MENU
					}), _el$34);
					_$insert(_el$34, () => {
						return JSON.stringify(selected());
					}, null);
					return _el$33;
				}
			},
			{
				title: "Reorder",
				note: "Drag a row by its handle, or focus the handle and use the arrow keys.",
				render: () => {
					const [order, setOrder] = createSignal(MACHINES.map((m) => m.id));
					const rows = () => order().map((id) => MACHINES.find((m) => m.id === id));
					return _$createComponent(Table, {
						get rows() {
							return rows();
						},
						key: (r) => r.id,
						columns: [{
							key: "name",
							title: "Name"
						}, {
							key: "state",
							title: "State"
						}],
						onReorder: setOrder
					});
				}
			},
			{
				title: "Search, filters and groups",
				note: "With a label, search, tools or a note the table gets a head. Groups come from group(row); stopped machines are dimmed. Right-click a row for its menu.",
				render: () => {
					const [q, setQ] = createSignal("");
					const [filter, setFilter] = createSignal({});
					const rows = () => MACHINES.filter((m) => m.name.includes(q()) && (!(filter().state ?? []).length || filter().state.includes(m.state))).sort((a, b) => a.state.localeCompare(b.state));
					return _$createComponent(Table, {
						label: "Machines",
						get rows() {
							return rows();
						},
						key: (r) => r.id,
						get search() {
							return {
								value: q(),
								onChange: setQ,
								placeholder: "Search machines"
							};
						},
						get tools() {
							return _$createComponent(FilterBar, {
								filters: [{
									key: "state",
									label: "State",
									options: [
										{ value: "running" },
										{ value: "stopped" },
										{ value: "error" }
									]
								}],
								get value() {
									return filter();
								},
								onChange: setFilter
							});
						},
						note: "Sizes are what the host reports.",
						group: (r) => r.state,
						dim: (r) => r.state === "stopped",
						columns: [
							{
								key: "name",
								title: "Name"
							},
							{
								key: "cpu",
								title: "CPU",
								align: "end",
								spec: {
									key: "cpu",
									kind: "number",
									unit: "cores"
								}
							},
							{
								key: "memory",
								title: "Memory",
								align: "end",
								spec: {
									key: "memory",
									kind: "bytes"
								}
							}
						],
						menu: () => MENU,
						get empty() {
							return _$createComponent(Empty, { title: "No machines match" });
						}
					});
				}
			},
			{
				title: "Ten thousand rows",
				note: "Only the rows in view are drawn; the table scrolls with the page and its head sticks. Every column sorts, and the sort and the widths you drag are kept across reloads (persist). Arrow keys, Page Up and Down, Home and End move; type to jump; Space, Shift and the arrows, and Ctrl+A select.",
				render: () => {
					const rows = TEN_K;
					const [selected, setSelected] = createSignal([]);
					var _el$36 = _tmpl$9();
					var _el$37 = _el$36.firstChild;
					_$insert(_el$37, () => {
						return selected().length;
					}, null);
					_$insert(_el$36, _$createComponent(Table, {
						label: "Ten thousand machines",
						rows,
						key: (r) => r.id,
						persist: "playground.ten-k",
						get selected() {
							return selected();
						},
						onSelect: setSelected,
						onOpen: (r) => ui.toast({ title: `Open ${r.name}` }),
						menu: () => MENU,
						columns: [
							{
								key: "name",
								title: "Name",
								width: "220px"
							},
							{
								key: "state",
								title: "State",
								render: (r) => _$createComponent(State, {
									get tone() {
										return STATE_TONE[r.state] ?? "neutral";
									},
									get children() {
										return r.state;
									}
								}),
								sortValue: (r) => r.state
							},
							{
								key: "cpu",
								title: "CPU",
								align: "end",
								spec: {
									key: "cpu",
									kind: "number",
									unit: "cores"
								}
							},
							{
								key: "memory",
								title: "Memory",
								align: "end",
								spec: {
									key: "memory",
									kind: "bytes"
								}
							},
							{
								key: "created",
								title: "Created",
								spec: {
									key: "created",
									kind: "date"
								}
							}
						]
					}), null);
					return _el$36;
				}
			},
			{
				title: "In a box of its own",
				note: "With height the table scrolls in its own box, the head held at its top. Drag a column edge, or focus it and use the arrow keys; a double click puts the widths back.",
				render: () => _$createComponent(Table, {
					label: "Machines in a box",
					rows: TEN_K,
					key: (r) => r.id,
					height: "320px",
					persist: "playground.box",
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
							key: "cpu",
							title: "CPU",
							align: "end"
						},
						{
							key: "created",
							title: "Created",
							compare: (a, b) => a.created.localeCompare(b.created)
						}
					]
				})
			},
			{
				title: "Loading, failed, empty",
				note: "The same states in the table, its phone layout and Rows.",
				render: () => {
					const [state, setState] = createSignal("loading");
					var _el$39 = _tmpl$3();
					var _el$40 = _el$39.firstChild;
					var _el$41 = _el$40.nextSibling;
					_$insert(_el$39, _$createComponent(Segmented, {
						label: "State",
						get value() {
							return state();
						},
						onChange: setState,
						options: [
							{
								value: "loading",
								label: "Loading"
							},
							{
								value: "error",
								label: "Failed"
							},
							{
								value: "empty",
								label: "Empty"
							},
							{
								value: "rows",
								label: "Rows"
							}
						]
					}), _el$40);
					_$insert(_el$39, _$createComponent(Table, {
						label: "Machines",
						get rows() {
							return state() === "rows" ? MACHINES : [];
						},
						key: (r) => r.id,
						get loading() {
							return state() === "loading";
						},
						get error() {
							return _$memo(() => {
								return state() === "error";
							})() ? {
								title: "Can’t reach build-01",
								detail: "The host did not answer in 10 seconds.",
								retry: say("Retry")
							} : undefined;
						},
						get empty() {
							return _$createComponent(Empty, {
								title: "No machines",
								get actions() {
									return _$createComponent(Button, {
										size: "sm",
										icon: "plus",
										children: "New machine"
									});
								}
							});
						},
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
								key: "cpu",
								title: "CPU",
								align: "end"
							}
						]
					}), _el$41);
					return _el$39;
				}
			},
			{
				title: "On a phone",
				note: "Open the phone frame: the table becomes the kit list layout. Column.list puts a column in a slot: the leading mark, the title, meta, or the end.",
				render: () => _$createComponent(Table, {
					label: "Machines",
					rows: MACHINES,
					key: (r) => r.id,
					onOpen: (r) => ui.toast({ title: `Open ${r.name}` }),
					menu: () => MENU,
					columns: [
						{
							key: "kind",
							title: "",
							list: "lead",
							sortable: false,
							render: () => _$createComponent(Icon, { name: "server" }),
							width: "40px"
						},
						{
							key: "name",
							title: "Name"
						},
						{
							key: "cpu",
							title: "CPU",
							spec: {
								key: "cpu",
								kind: "number",
								unit: "cores"
							}
						},
						{
							key: "memory",
							title: "Memory",
							spec: {
								key: "memory",
								kind: "bytes"
							}
						},
						{
							key: "state",
							title: "State",
							align: "end",
							list: "end",
							render: (r) => _$createComponent(State, {
								get tone() {
									return STATE_TONE[r.state] ?? "neutral";
								},
								get children() {
									return r.state;
								}
							}),
							sortValue: (r) => r.state
						}
					]
				})
			}
		]
	},
	"sparrow.filter-bar@1": {
		group: "Data",
		about: "Filters over a list: a search, a menu of choices per filter, and a chip for each choice that is on.",
		demos: [{
			title: "Filters",
			render: () => {
				const [q, setQ] = createSignal("");
				const [value, setValue] = createSignal({ state: ["running"] });
				var _el$42 = _tmpl$2();
				var _el$43 = _el$42.firstChild;
				_$insert(_el$42, _$createComponent(FilterBar, {
					get search() {
						return {
							value: q(),
							onChange: setQ
						};
					},
					filters: [{
						key: "state",
						label: "State",
						options: [
							{
								value: "running",
								label: "Running"
							},
							{
								value: "stopped",
								label: "Stopped"
							},
							{
								value: "error",
								label: "Error"
							}
						]
					}, {
						key: "size",
						label: "Size",
						single: true,
						options: [{
							value: "s",
							label: "Small"
						}, {
							value: "l",
							label: "Large"
						}]
					}],
					get value() {
						return value();
					},
					onChange: setValue,
					get end() {
						return _$createComponent(Button, {
							size: "sm",
							children: "New machine"
						});
					}
				}), _el$43);
				_$insert(_el$43, () => {
					return JSON.stringify({
						q: q(),
						...value()
					});
				});
				return _el$42;
			}
		}]
	},
	"sparrow.selection-bar@1": {
		group: "Data",
		about: "What can be done to the selected things, shown while any are selected. Arrow keys move between its buttons.",
		demos: [{
			title: "With a table",
			render: () => {
				const [selected, setSelected] = createSignal(["m1", "m3"]);
				var _el$44 = _tmpl$3();
				var _el$45 = _el$44.firstChild;
				var _el$46 = _el$45.nextSibling;
				_$insert(_el$44, _$createComponent(SelectionBar, {
					get count() {
						return selected().length;
					},
					noun: (n) => n === 1 ? "machine" : "machines",
					get actions() {
						return [
							{
								label: "Delete",
								icon: "trash",
								danger: true,
								run: say("Delete")
							},
							{
								label: "Start",
								icon: "play",
								run: say("Start")
							},
							{
								label: "Stop",
								icon: "pause",
								run: say("Stop")
							}
						];
					},
					onClear: () => setSelected([])
				}), _el$45);
				_$insert(_el$44, _$createComponent(Table, {
					rows: MACHINES,
					key: (r) => r.id,
					columns: [{
						key: "name",
						title: "Name"
					}, {
						key: "state",
						title: "State"
					}],
					get selected() {
						return selected();
					},
					onSelect: setSelected
				}), _el$46);
				return _el$44;
			}
		}]
	},
	"sparrow.tree@1": {
		group: "Data",
		about: "Nested things to open: arrow keys move and open branches, typing jumps to a label, and a branch can load its children.",
		demos: [{
			title: "Tree",
			note: "db-primary loads its children when opened. Right-click or Shift+F10 opens the menu.",
			render: () => {
				const [selected, setSelected] = createSignal("h1");
				var _el$47 = _tmpl$9();
				var _el$48 = _el$47.firstChild;
				_$insert(_el$47, _$createComponent(Tree, {
					label: "Inventory",
					items: TREE,
					get selected() {
						return selected();
					},
					onSelect: setSelected,
					onOpen: (id) => ui.toast({ title: `Open ${id}` }),
					onLoad: async (id) => {
						await new Promise((r) => setTimeout(r, 400));
						return [{
							id: `${id}-c1`,
							label: "postgres",
							icon: "box"
						}];
					},
					menu: () => MENU
				}), _el$48);
				_$insert(_el$48, () => {
					return JSON.stringify(selected());
				}, null);
				return _el$47;
			}
		}, {
			title: "Ten thousand nodes",
			note: "Past 100 open nodes only those in view are drawn. Press End to go to the last folder; arrow keys open and close folders.",
			render: () => _$createComponent(Tree, {
				label: "Archive",
				items: BIG_TREE,
				expanded: ["folder-1", "folder-2"],
				height: "320px"
			})
		}]
	},
	"sparrow.code-block@1": {
		group: "Text",
		about: "Code with line numbers and colours, a bar with its name and a copy button, and problems marked in it.",
		demos: [
			{
				title: "TypeScript",
				render: () => _$createComponent(CodeBlock, {
					code: SAMPLE_CODE,
					language: "ts",
					title: "start.ts",
					currentLine: 7
				})
			},
			{
				title: "Problems",
				note: "A problem is a wavy underline, with its message under the line.",
				render: () => _$createComponent(CodeBlock, {
					code: "{\n  \"name\": \"build-01\",\n  \"cores\": \"four\"\n}",
					language: "json",
					errors: [{
						line: 3,
						from: 11,
						to: 17,
						message: "cores must be a number"
					}]
				})
			},
			{
				title: "Bare and wrapped",
				render: () => _$createComponent(CodeBlock, {
					code: "sparrow machine create build-01 --cores 4 --image debian/13 --network mesh0 --autostart",
					language: "sh",
					bare: true,
					wrap: true,
					lineNumbers: false
				})
			}
		]
	},
	"sparrow.log-viewer@1": {
		group: "Text",
		about: "Lines of a stream as they come, kept at the newest while the reader is at the bottom, with levels and times.",
		demos: [{
			title: "Live",
			note: "A line arrives every half second. Scroll up and it stops following; Latest jumps back.",
			render: () => {
				const [lines, setLines] = createSignal(LOG_LINES);
				const timer = setInterval(() => {
					setLines((l) => l.length > 4e3 ? l : [...l, {
						id: l.length + 1,
						at: Date.now(),
						text: `tick ${l.length + 1}: ${Math.round(Math.random() * 900 + 100)} req/s`
					}]);
				}, 500);
				onCleanup(() => clearInterval(timer));
				return _$createComponent(LogViewer, {
					title: "build-01",
					get entries() {
						return lines();
					},
					timestamps: true,
					height: "260px"
				});
			}
		}, {
			title: "Empty",
			render: () => _$createComponent(LogViewer, {
				entries: [],
				height: "120px"
			})
		}]
	},
	"sparrow.json-view@1": {
		group: "Text",
		about: "A value as a tree to open, coloured by type: arrow keys move and open, and the whole value copies.",
		demos: [{
			title: "Object",
			render: () => _$createComponent(JsonView, {
				value: SAMPLE_JSON,
				open: 2
			})
		}]
	},
	"sparrow.copy-block@1": {
		group: "Text",
		about: "Text to copy as it is: a command, an address, a token, hidden until shown when it is a secret.",
		demos: [{
			title: "Kinds",
			render: () => (() => {
				var _el$50 = _tmpl$10();
				var _el$51 = _el$50.firstChild;
				var _el$52 = _el$51.nextSibling;
				var _el$53 = _el$52.nextSibling;
				_$insert(_el$50, _$createComponent(CopyBlock, {
					label: "Join command",
					text: "sparrow join wss://hub.example.org --token 7f3a9c21"
				}), _el$51);
				_$insert(_el$50, _$createComponent(CopyBlock, {
					label: "API token",
					text: "spk_live_7f3a9c21e0b44d1c9a",
					secret: true
				}), _el$52);
				_$insert(_el$50, _$createComponent(CopyBlock, {
					label: "Install script",
					text: "curl -fsSL https://get.example.org | sh\nsparrow login",
					multiline: true
				}), _el$53);
				return _el$50;
			})()
		}]
	},
	"sparrow.widget@1": {
		group: "Widgets",
		about: "A small card with one live reading: a title or figure, a value, and a live part under them.",
		demos: [{
			title: "Sizes",
			render: () => (() => {
				var _el$54 = _tmpl$11();
				var _el$55 = _el$54.firstChild;
				var _el$56 = _el$55.nextSibling;
				var _el$57 = _el$56.nextSibling;
				var _el$58 = _el$57.nextSibling;
				_$insert(_el$54, _$createComponent(WidgetCard, {
					title: "Requests",
					value: "1.2k/s",
					axis: ["-1h", "now"],
					get children() {
						return _$createComponent(Sparkline, {
							values: SPARK,
							label: "Requests, last hour"
						});
					}
				}), _el$55);
				_$insert(_el$54, _$createComponent(WidgetCard, {
					figure: "48",
					unit: "req/s",
					title: "Throughput",
					size: "lg",
					caption: "Peak 61 at 09:12",
					get children() {
						return _$createComponent(Sparkline, {
							values: SPARK,
							label: "Throughput",
							variant: "wave"
						});
					}
				}), _el$56);
				_$insert(_el$54, _$createComponent(WidgetCard, {
					title: "Disk",
					value: "72%",
					size: "sm",
					hue: "warn",
					get children() {
						return _$createComponent(Meters, {
							label: "Disk",
							items: [{
								label: "Used",
								value: 72,
								hue: "amber"
							}]
						});
					}
				}), _el$57);
				_$insert(_el$54, _$createComponent(WidgetCard, {
					title: "Context",
					value: "64%",
					size: "row",
					get onOpen() {
						return say("Open context");
					},
					get children() {
						return _$createComponent(Ring, {
							value: 64,
							label: "Context used"
						});
					}
				}), _el$58);
				return _el$54;
			})()
		}]
	},
	"sparrow.sparkline@1": {
		group: "Widgets",
		about: "Thin bars of recent values in the widget's colour, scaled to the largest.",
		demos: [{
			title: "Bars and wave",
			render: () => (() => {
				var _el$59 = _tmpl$12();
				var _el$60 = _el$59.firstChild;
				var _el$61 = _el$60.nextSibling;
				_$insert(_el$59, _$createComponent(WidgetCard, {
					title: "Bars",
					get children() {
						return _$createComponent(Sparkline, {
							values: SPARK,
							label: "Bars"
						});
					}
				}), _el$60);
				_$insert(_el$59, _$createComponent(WidgetCard, {
					title: "Wave",
					hue: "info",
					get children() {
						return _$createComponent(Sparkline, {
							values: SPARK,
							label: "Wave",
							variant: "wave"
						});
					}
				}), _el$61);
				return _el$59;
			})()
		}]
	},
	"sparrow.gauge@1": {
		group: "Widgets",
		about: "A shallow arc for a reading out of 100, with the value under it.",
		demos: [{
			title: "Gauges",
			render: () => (() => {
				var _el$62 = _tmpl$12();
				var _el$63 = _el$62.firstChild;
				var _el$64 = _el$63.nextSibling;
				_$insert(_el$62, _$createComponent(WidgetCard, {
					title: "CPU",
					get children() {
						return _$createComponent(Gauge, {
							value: 38,
							label: "CPU"
						});
					}
				}), _el$63);
				_$insert(_el$62, _$createComponent(WidgetCard, {
					title: "Memory",
					hue: "danger",
					get children() {
						return _$createComponent(Gauge, {
							value: 91,
							label: "Memory",
							display: "29 GiB"
						});
					}
				}), _el$64);
				return _el$62;
			})()
		}]
	},
	"sparrow.ring@1": {
		group: "Widgets",
		about: "A small ring of progress, for the start of a row widget: a quota, time left.",
		demos: [{
			title: "Sizes",
			render: () => row(_$createComponent(Ring, {
				value: 25,
				label: "Quota"
			}), _$createComponent(Ring, {
				value: 64,
				label: "Context",
				size: "md"
			}), _$createComponent(WidgetCard, {
				title: "Backups",
				value: "3 of 4",
				size: "row",
				hue: "ok",
				get children() {
					return _$createComponent(Ring, {
						value: 75,
						label: "Backups done"
					});
				}
			}))
		}]
	},
	"sparrow.uptime@1": {
		group: "Widgets",
		about: "A strip of periods, up in the widget's colour and down in danger.",
		demos: [{
			title: "Thirty days",
			render: () => _$createComponent(WidgetCard, {
				title: "Uptime",
				value: "99.2%",
				hue: "ok",
				axis: ["30d", "today"],
				get children() {
					return _$createComponent(Uptime, {
						label: "Uptime, last 30 days: 2 days down",
						get days() {
							return Array.from({ length: 30 }, (_, i) => i === 11 || i === 23 ? "down" : i < 2 ? "none" : "up");
						}
					});
				}
			})
		}]
	},
	"sparrow.meters@1": {
		group: "Widgets",
		about: "Rows of a label, a thin bar in its own colour and a reading: CPU, memory and disk.",
		demos: [{
			title: "Host",
			render: () => _$createComponent(WidgetCard, {
				title: "build-01",
				value: "4 cores",
				get children() {
					return _$createComponent(Meters, {
						label: "build-01",
						items: [
							{
								label: "CPU",
								value: 38
							},
							{
								label: "Memory",
								value: 64,
								display: "5.1 GiB"
							},
							{
								label: "Disk",
								value: 72,
								display: "29 GiB"
							}
						]
					});
				}
			})
		}]
	},
	"sparrow.value@1": {
		group: "Data",
		about: "A value drawn by its field kind, read-only: bytes, dates, booleans, secrets.",
		demos: [{
			title: "Kinds",
			render: () => _$createComponent(Props, { get items() {
				return SAMPLE_FIELDS.filter((f) => f.kind !== "longtext").map((f) => ({
					label: `${f.kind}`,
					value: _$createComponent(Value, {
						spec: f,
						get value() {
							return _$memo(() => {
								return f.kind === "enum";
							})() ? f.options?.[1]?.value ?? "" : SAMPLE_VALUES[f.kind];
						}
					})
				}));
			} })
		}]
	},
	"sparrow.field@1": {
		group: "Fields",
		about: "A label, the control, help and an error, laid out the same everywhere.",
		demos: [{
			title: "Help, error and required",
			render: () => (() => {
				var _el$65 = _tmpl$3();
				var _el$67 = _el$65.firstChild;
				var _el$69 = _el$67.nextSibling;
				_$insert(_el$65, _$createComponent(Field, {
					label: "Name",
					for: "pg-f1",
					help: "Shown in lists.",
					required: true,
					get children() {
						return _tmpl$13();
					}
				}), _el$67);
				_$insert(_el$65, _$createComponent(Field, {
					label: "Address",
					for: "pg-f2",
					error: "That is not an address.",
					get children() {
						return _tmpl$14();
					}
				}), _el$69);
				return _el$65;
			})()
		}, {
			title: "Inline, for a switch",
			render: () => _$createComponent(Field, {
				label: "Start with the host",
				for: "pg-f3",
				inline: true,
				get children() {
					return _$createComponent(Switch, {
						id: "pg-f3",
						checked: true,
						onChange: () => {}
					});
				}
			})
		}]
	},
	"sparrow.form@1": {
		group: "Fields",
		about: "A form from field specs: it validates, shows problems by the fields, and submits the values.",
		demos: [{
			title: "Every kind",
			note: "Submit with the name empty to see a problem; Enter in a one-line field submits.",
			render: () => {
				const [out, setOut] = createSignal();
				var _el$70 = _tmpl$3();
				var _el$71 = _el$70.firstChild;
				var _el$72 = _el$71.nextSibling;
				_$insert(_el$70, _$createComponent(Form, {
					fields: SAMPLE_FIELDS,
					value: {
						cpu: 2,
						size: "m",
						autostart: true
					},
					submit: "Make it",
					onSubmit: async (v) => {
						await new Promise((r) => setTimeout(r, 400));
						setOut(v);
					}
				}), _el$71);
				_$insert(_el$70, (() => {
					var _c$ = _$memo(() => {
						return !!out();
					});
					return () => {
						return _c$() ? (() => {
							var _el$73 = _tmpl$15();
							_$insert(_el$73, () => {
								return JSON.stringify(out());
							});
							return _el$73;
						})() : void 0;
					};
				})(), _el$72);
				return _el$70;
			}
		}, {
			title: "Problems from the server",
			render: () => _$createComponent(Form, {
				get fields() {
					return SAMPLE_FIELDS.slice(0, 2);
				},
				value: { name: "build-01" },
				problems: { name: "A machine with that name exists." },
				onSubmit: () => {}
			})
		}]
	},
	"sparrow.dialog@1": {
		group: "Overlays",
		about: "A modal with a title, content and buttons. On a phone it is a bottom sheet.",
		demos: [
			"sm",
			"md",
			"lg"
		].map((size) => ({
			title: `Size ${size}`,
			note: size === "md" ? "Esc or the backdrop closes it; focus stays inside while it is open." : undefined,
			render: () => {
				const [open, setOpen] = createSignal(false);
				const [name, setName] = createSignal("build-01");
				return [_$createComponent(Button, {
					onClick: () => setOpen(true),
					get children() {
						return ["Open ", size];
					}
				}), _$createComponent(Dialog, {
					get open() {
						return open();
					},
					onClose: () => setOpen(false),
					size,
					title: "Rename machine",
					description: "The new name shows everywhere the machine is listed.",
					get footer() {
						return [_$createComponent(Button, {
							variant: "ghost",
							onClick: () => setOpen(false),
							children: "Cancel"
						}), _$createComponent(Button, {
							variant: "primary",
							onClick: () => setOpen(false),
							children: "Rename"
						})];
					},
					get children() {
						return _$createComponent(Field, {
							label: "Name",
							for: `pg-dlg-${size}`,
							get children() {
								return _$createComponent(TextField, {
									id: `pg-dlg-${size}`,
									get value() {
										return name();
									},
									onChange: setName
								});
							}
						});
					}
				})];
			}
		}))
	},
	"sparrow.flow@1": {
		group: "Overlays",
		about: "A full-window flow of steps, for making something. Its own screen until it is done or left.",
		demos: [{
			title: "Steps",
			render: () => {
				const steps = [
					{
						id: "kind",
						label: "Kind"
					},
					{
						id: "size",
						label: "Size"
					},
					{
						id: "name",
						label: "Name"
					}
				];
				const [open, setOpen] = createSignal(false);
				const [at, setAt] = createSignal(0);
				const close = () => {
					setOpen(false);
					setAt(0);
				};
				return [_$createComponent(Button, {
					variant: "primary",
					icon: "plus",
					onClick: () => setOpen(true),
					children: "Make a machine"
				}), _$createComponent(Flow, {
					get open() {
						return open();
					},
					onClose: close,
					title: "Make a machine",
					steps,
					get step() {
						return steps[at()].id;
					},
					get heading() {
						return [
							"How should it run?",
							"How big?",
							"What is it called?"
						][at()];
					},
					get onBack() {
						return at() > 0 ? () => setAt(at() - 1) : undefined;
					},
					get footer() {
						return _$createComponent(Button, {
							variant: "primary",
							onClick: () => at() < 2 ? setAt(at() + 1) : close(),
							get children() {
								return at() < 2 ? "Next" : "Make it";
							}
						});
					},
					get children() {
						return _$createComponent(Callout, { get children() {
							return [
								"Step ",
								_$memo(() => {
									return at() + 1;
								}),
								" of 3."
							];
						} });
					}
				})];
			}
		}]
	},
	"sparrow.confirm@1": {
		group: "Overlays",
		about: "Asks before something that cannot be undone. Modules call ui.confirm(); the part is how it looks.",
		demos: [{
			title: "Danger",
			render: () => {
				const [open, setOpen] = createSignal(false);
				return [_$createComponent(Button, {
					variant: "danger",
					onClick: () => setOpen(true),
					children: "Delete machine"
				}), _$memo(() => {
					return _$memo(() => {
						return !!open();
					})() ? _$createComponent(Confirm, {
						title: "Delete build-01?",
						body: "Its disks go too. This cannot be undone.",
						confirm: "Delete",
						danger: true,
						onResult: (ok) => {
							setOpen(false);
							ui.toast({ title: ok ? "Deleted" : "Kept" });
						}
					}) : void 0;
				})];
			}
		}, {
			title: "Through ui.confirm()",
			render: () => _$createComponent(Button, {
				onClick: () => void ui.confirm({
					title: "Restart the hub?",
					body: "Sessions reconnect by themselves."
				}).then((ok) => ui.toast({ title: ok ? "Restarting" : "Not restarted" })),
				children: "Restart"
			})
		}]
	},
	"sparrow.prompt@1": {
		group: "Overlays",
		about: "Asks for one value with a field. Modules call ui.prompt(); the part is how it looks.",
		demos: [{
			title: "Text",
			render: () => {
				const [open, setOpen] = createSignal(false);
				return [_$createComponent(Button, {
					onClick: () => setOpen(true),
					children: "Rename"
				}), _$memo(() => {
					return _$memo(() => {
						return !!open();
					})() ? _$createComponent(Prompt, {
						title: "Rename machine",
						field: {
							key: "name",
							kind: "text",
							required: true
						},
						value: "build-01",
						confirm: "Rename",
						onResult: (v) => {
							setOpen(false);
							if (v !== undefined) ui.toast({ title: `Renamed to ${String(v)}` });
						}
					}) : void 0;
				})];
			}
		}]
	},
	"sparrow.toasts@1": {
		group: "Overlays",
		about: "Short notices in a corner that go by themselves. Modules call ui.toast(); the part is how they look.",
		demos: [{
			title: "Through ui.toast()",
			render: () => row(...TONES.map((t) => _$createComponent(Button, {
				size: "sm",
				onClick: () => ui.toast({
					title: `A ${t} notice`,
					tone: t,
					description: "It goes after five seconds."
				}),
				children: t
			})), _$createComponent(Button, {
				size: "sm",
				onClick: () => ui.toast({
					title: "Machine deleted",
					action: {
						label: "Undo",
						run: say("Undone")
					}
				}),
				children: "With an action"
			}))
		}, {
			title: "Kept until dismissed",
			note: "A toast stays while the pointer is on it or focus is in it. F6 moves focus to the newest one; Escape closes it. Swipe one away on a touch screen.",
			render: () => _$createComponent(Button, {
				size: "sm",
				onClick: () => ui.toast({
					title: "Upload finished",
					description: "It stays until you close it.",
					duration: 0
				}),
				children: "Keep it"
			})
		}]
	},
	"sparrow.popover@1": {
		group: "Overlays",
		about: "A small panel by its trigger, for a few controls or details that belong to it. A sheet on a phone.",
		demos: [{
			title: "Filter",
			note: "Click or press Enter on the trigger. Escape or a click outside closes it, and focus goes back to the trigger.",
			render: () => {
				const [mine, setMine] = createSignal(false);
				const [state, setState] = createSignal("all");
				return row(_$createComponent(Popover, {
					title: "Filter",
					trigger: (t) => (() => {
						var _el$78 = _tmpl$16();
						var _el$79 = _el$78.firstChild;
						_$spread(_el$78, [t, {
							type: "button",
							class: "sp-btn"
						}], true);
						_$insert(_el$78, _$createComponent(Icon, {
							name: "filter",
							size: "sm"
						}), _el$79);
						return _el$78;
					})(),
					get children() {
						var _el$74 = _tmpl$3();
						var _el$75 = _el$74.firstChild;
						var _el$76 = _el$75.nextSibling;
						_$insert(_el$74, _$createComponent(Segmented, {
							label: "State",
							get value() {
								return state();
							},
							onChange: setState,
							options: [
								{
									value: "all",
									label: "All"
								},
								{
									value: "running",
									label: "Running"
								},
								{
									value: "stopped",
									label: "Stopped"
								}
							]
						}), _el$75);
						_$insert(_el$74, _$createComponent(Switch, {
							label: "Only mine",
							get checked() {
								return mine();
							},
							onChange: setMine
						}), _el$76);
						return _el$74;
					}
				}), (() => {
					var _el$77 = _tmpl$15();
					_$insert(_el$77, () => {
						return JSON.stringify({
							state: state(),
							mine: mine()
						});
					});
					return _el$77;
				})());
			}
		}, {
			title: "Controlled",
			render: () => {
				const [open, setOpen] = createSignal(false);
				return row(_$createComponent(Popover, {
					get open() {
						return open();
					},
					onOpenChange: setOpen,
					side: "right",
					trigger: (t) => (() => {
						var _el$81 = _tmpl$18();
						_$spread(_el$81, [t, {
							type: "button",
							class: "sp-btn"
						}], true);
						return _el$81;
					})(),
					get children() {
						return _tmpl$17();
					}
				}), _$createComponent(Button, {
					size: "sm",
					variant: "ghost",
					onClick: () => setOpen((o) => !o),
					get children() {
						return open() ? "Close it" : "Open it from here";
					}
				}));
			}
		}]
	},
	"sparrow.hover-card@1": {
		group: "Overlays",
		about: "A preview of what a link points to, on hover or focus. Nothing in it can be reached only from here.",
		demos: [{
			title: "A person",
			note: "Rest the pointer on the name or tab to it. On a touch screen it does not open; the link still works.",
			render: () => (() => {
				var _el$82 = _tmpl$20();
				var _el$83 = _el$82.firstChild;
				var _el$86 = _el$83.nextSibling;
				_$insert(_el$82, _$createComponent(HoverCard, {
					trigger: (t) => (() => {
						var _el$88 = _tmpl$21();
						_$spread(_el$88, [t, { href: "#/part/sparrow.hover-card%401" }], true);
						return _el$88;
					})(),
					get children() {
						var _el$84 = _tmpl$19();
						var _el$85 = _el$84.firstChild;
						_$insert(_el$84, _$createComponent(Avatar, { name: "Ada Lovelace" }), _el$85);
						return _el$84;
					}
				}), _el$86);
				return _el$82;
			})()
		}]
	},
	...MENU_PAGES,
	"sparrow.sheet@1": {
		group: "Overlays",
		about: "A panel from an edge of the screen. From the bottom it can rest at more than one height; drag the handle or use its arrow keys.",
		demos: [{
			title: "From the bottom, two heights",
			note: "Drag the handle, or focus it and press the arrow keys. Escape, the close button or a tap on the dim area closes it.",
			render: () => {
				const [open, setOpen] = createSignal(false);
				return [_$createComponent(Button, {
					onClick: () => setOpen(true),
					children: "Show logs"
				}), _$createComponent(Sheet, {
					get open() {
						return open();
					},
					onClose: () => setOpen(false),
					title: "Logs",
					description: "build-01",
					snapPoints: [.5, 1],
					get children() {
						var _el$89 = _tmpl$22();
						_$insert(_el$89, () => {
							return Array.from({ length: 40 }, (_, i) => `12:${String(i).padStart(2, "0")} step ${i + 1} ok`).join("\n");
						});
						return _el$89;
					}
				})];
			}
		}, {
			title: "From the side, with a footer",
			render: () => {
				const [open, setOpen] = createSignal(false);
				const [name, setName] = createSignal("build-01");
				return [_$createComponent(Button, {
					onClick: () => setOpen(true),
					children: "Edit"
				}), _$createComponent(Sheet, {
					get open() {
						return open();
					},
					onClose: () => setOpen(false),
					side: "end",
					title: "Edit machine",
					get footer() {
						return [_$createComponent(Button, {
							onClick: () => setOpen(false),
							children: "Cancel"
						}), _$createComponent(Button, {
							variant: "primary",
							onClick: () => {
								setOpen(false);
								ui.toast({
									title: `Saved ${name()}`,
									tone: "ok"
								});
							},
							children: "Save"
						})];
					},
					get children() {
						return _$createComponent(Field, {
							label: "Name",
							for: "pg-sheet-name",
							get children() {
								return _$createComponent(TextField, {
									id: "pg-sheet-name",
									get value() {
										return name();
									},
									onChange: setName
								});
							}
						});
					}
				})];
			}
		}]
	},
	"sparrow.tooltip@1": {
		group: "Basics",
		about: "A short hint on hover or focus. Plain text only: it cannot be focused. Icon buttons get one from their label.",
		demos: [{
			title: "On any trigger",
			note: "Rest the pointer or tab to a button. On a touch screen tooltips stay away; the label is still the name.",
			render: () => row(_$createComponent(Tooltip, {
				content: "Saves without closing",
				children: (t) => (() => {
					var _el$90 = _tmpl$23();
					_$spread(_el$90, [t, {
						type: "button",
						class: "sp-btn"
					}], true);
					return _el$90;
				})()
			}), _$createComponent(Tooltip, {
				content: "Search",
				shortcut: "mod+k",
				type: "label",
				children: (t) => (() => {
					var _el$91 = _tmpl$24();
					_$spread(_el$91, [t, {
						type: "button",
						class: "sp-icon-btn",
						"aria-label": "Search"
					}], true);
					_$insert(_el$91, _$createComponent(Icon, { name: "search" }));
					return _el$91;
				})()
			}), _$createComponent(IconButton, {
				icon: "refresh",
				label: "Refresh",
				shortcut: "mod+r"
			}))
		}]
	},
	"sparrow.info-tip@1": {
		group: "Basics",
		about: "An info button whose tip opens on hover, focus or a press, so a touch screen can read it too.",
		demos: [{
			title: "Next to a label",
			render: () => row(_tmpl$25(), _$createComponent(InfoTip, { children: "Events older than this are deleted at midnight, hub time." }))
		}]
	},
	"sparrow.avatar@1": {
		group: "Basics",
		about: "A person or a thing: a picture, or initials in a colour picked from the name.",
		demos: [
			{
				title: "Sizes",
				render: () => row(...[
					"xs",
					"sm",
					"md",
					"lg"
				].map((s) => _$createComponent(Avatar, {
					name: "Ada Lovelace",
					size: s
				})))
			},
			{
				title: "Names pick the colour",
				render: () => row(...[
					"Ada Lovelace",
					"Grace Hopper",
					"Alan Turing",
					"Katherine Johnson",
					"Linus",
					"build-bot"
				].map((n) => _$createComponent(Avatar, { name: n })), _$createComponent(Avatar, {
					name: "Deploy agent",
					kind: "thing"
				}))
			},
			{
				title: "A picture that fails",
				note: "The initials stay when the image does not load.",
				render: () => row(_$createComponent(Avatar, {
					name: "Grace Hopper",
					src: "/nowhere.png",
					size: "lg"
				}))
			}
		]
	},
	"sparrow.avatar-stack@1": {
		group: "Basics",
		about: "A few people, overlapping, then +N.",
		demos: [{
			title: "Over the limit",
			render: () => row(_$createComponent(AvatarStack, { get people() {
				return [
					"Ada Lovelace",
					"Grace Hopper",
					"Alan Turing",
					"Katherine Johnson",
					"Linus Torvalds",
					"Barbara Liskov"
				].map((name) => ({ name }));
			} }), _$createComponent(AvatarStack, {
				size: "md",
				people: [{ name: "Ada Lovelace" }, { name: "Grace Hopper" }]
			}))
		}]
	},
	"sparrow.identicon@1": {
		group: "Basics",
		about: "A small image unique to an id, for things with no picture or icon of their own.",
		demos: [{
			title: "Seeds",
			render: () => row(...[
				"m1",
				"m2",
				"db-primary",
				"staging-web",
				"gpu-lab",
				"build-01"
			].map((s) => _$createComponent(Identicon, {
				seed: s,
				size: "md"
			})), _$createComponent(Identicon, { seed: "m1" }))
		}]
	},
	"sparrow.count@1": {
		group: "Basics",
		about: "A number in a pill: unread, failing, waiting.",
		demos: [{
			title: "Tones and the cap",
			render: () => row(_$createComponent(Count, { value: 3 }), _$createComponent(Count, {
				value: 12,
				tone: "info"
			}), _$createComponent(Count, {
				value: 2,
				tone: "danger"
			}), _$createComponent(Count, { value: 140 }), _$createComponent(Count, {
				value: 7,
				tone: "ok"
			}))
		}]
	},
	"sparrow.chip@1": {
		group: "Basics",
		about: "A tag or a choice, with a hue and a remove button if it can go.",
		demos: [{
			title: "Removable",
			note: "Each remove button is named after its chip (Remove linux).",
			render: () => {
				const [tags, setTags] = createSignal([
					"ci",
					"linux",
					"gpu",
					"nightly"
				]);
				return row(...[_$createComponent(For, {
					get each() {
						return tags();
					},
					children: (t) => _$createComponent(Chip, {
						get hue() {
							return hueOfTag(t);
						},
						onRemove: () => setTags(tags().filter((x) => x !== t)),
						children: t
					})
				})]);
			}
		}, {
			title: "Plain and with an icon",
			render: () => row(_$createComponent(Chip, { children: "draft" }), _$createComponent(Chip, {
				icon: "folder",
				children: "Website"
			}), _$createComponent(Chip, {
				hue: "orchid",
				disabled: true,
				children: "locked"
			}))
		}]
	},
	"sparrow.status-dot@1": {
		group: "Basics",
		about: "A dot for a status, with a name when no text says it. State is the dot with its text.",
		demos: [{
			title: "Tones",
			render: () => row(...TONES.map((t) => _$createComponent(StatusDot, {
				tone: t,
				label: t
			})), _$createComponent(StatusDot, {
				tone: "info",
				pulse: true,
				label: "live"
			}))
		}]
	},
	"sparrow.kbd@1": {
		group: "Basics",
		about: "A key or a shortcut, drawn for this platform: ⌘K on a Mac, Ctrl+K elsewhere.",
		demos: [{
			title: "Shortcuts",
			render: () => row(_$createComponent(Kbd, { keys: "mod+k" }), _$createComponent(Kbd, { keys: "shift+?" }), _$createComponent(Kbd, { keys: "mod+shift+p" }), _$createComponent(Kbd, { children: "Esc" }))
		}]
	},
	"sparrow.truncate@1": {
		group: "Basics",
		about: "Text cut to fit with an ellipsis, the whole of it in the title. Middle truncation keeps the end of ids.",
		demos: [{
			title: "End, middle and lines",
			render: () => (() => {
				var _el$93 = _tmpl$26();
				var _el$94 = _el$93.firstChild;
				var _el$95 = _el$94.nextSibling;
				var _el$96 = _el$95.nextSibling;
				_$insert(_el$93, _$createComponent(Truncate, { text: "A very long machine name that does not fit in a narrow column" }), _el$94);
				_$insert(_el$93, _$createComponent(Truncate, {
					text: "sha256:3f9a7c0e5b1d2a4c6e8f0a1b3c5d7e9f1a2b4c6d8e0f2a4b6c8d0e2f4a6c1d2",
					middle: true,
					mono: true
				}), _el$95);
				_$insert(_el$93, _$createComponent(Truncate, {
					lines: 2,
					text: "Wrapped text cut after two lines keeps a paragraph to a fixed height in a card or a row, and the rest is in the title."
				}), _el$96);
				return _el$93;
			})()
		}]
	},
	"sparrow.skeleton@1": {
		group: "Basics",
		about: "The shape of what is loading, so the page does not jump when it arrives.",
		demos: [{
			title: "Shapes",
			render: () => (() => {
				var _el$97 = _tmpl$27();
				var _el$98 = _el$97.firstChild;
				var _el$99 = _el$98.nextSibling;
				_$insert(_el$97, _$createComponent(Skeleton, {
					shape: "circle",
					width: "36px"
				}), _el$98);
				_$insert(_el$98, _$createComponent(Skeleton, { lines: 3 }));
				_$insert(_el$97, _$createComponent(Skeleton, {
					shape: "block",
					width: "120px",
					height: "64px"
				}), _el$99);
				return _el$97;
			})()
		}]
	},
	"sparrow.spinner@1": {
		group: "Basics",
		about: "Something is under way and how long is unknown. Read out by its label.",
		demos: [{
			title: "Sizes",
			render: () => row(_$createComponent(Spinner, { size: "sm" }), _$createComponent(Spinner, {}), _$createComponent(Spinner, {
				size: "lg",
				label: "Connecting"
			}))
		}]
	},
	"sparrow.progress@1": {
		group: "Basics",
		about: "How far something has got, or a moving bar while that is unknown.",
		demos: [{
			title: "Known and unknown",
			render: () => (() => {
				var _el$100 = _tmpl$6();
				var _el$101 = _el$100.firstChild;
				var _el$102 = _el$101.nextSibling;
				var _el$103 = _el$102.nextSibling;
				var _el$104 = _el$103.nextSibling;
				_$insert(_el$100, _$createComponent(Progress, {
					value: 42,
					label: "Uploading image",
					showValue: true
				}), _el$101);
				_$insert(_el$100, _$createComponent(Progress, {
					value: 100,
					label: "Done",
					tone: "ok",
					showValue: true
				}), _el$102);
				_$insert(_el$100, _$createComponent(Progress, {
					value: 88,
					label: "Disk",
					tone: "warn",
					showValue: true
				}), _el$103);
				_$insert(_el$100, _$createComponent(Progress, {
					value: null,
					label: "Waiting for the nest"
				}), _el$104);
				return _el$100;
			})()
		}]
	},
	"sparrow.text-field@1": {
		group: "Controls",
		about: "One line of text, with an icon, a unit or a clear button beside it if it needs one.",
		demos: [{
			title: "Plain, with a unit, clearable",
			note: "The clear button shows while there is text, and puts focus back in the field.",
			render: () => {
				const [name, setName] = createSignal("build-01");
				const [quota, setQuota] = createSignal("20");
				const [path, setPath] = createSignal("/var/lib/sparrow");
				var _el$105 = _tmpl$28();
				var _el$106 = _el$105.firstChild;
				var _el$107 = _el$106.nextSibling;
				var _el$108 = _el$107.nextSibling;
				_$insert(_el$105, _$createComponent(Field, {
					label: "Name",
					for: "pg-tf1",
					get children() {
						return _$createComponent(TextField, {
							id: "pg-tf1",
							get value() {
								return name();
							},
							onChange: setName,
							clearable: true
						});
					}
				}), _el$106);
				_$insert(_el$105, _$createComponent(Field, {
					label: "Quota",
					for: "pg-tf2",
					get children() {
						return _$createComponent(TextField, {
							id: "pg-tf2",
							get value() {
								return quota();
							},
							onChange: setQuota,
							suffix: "GiB"
						});
					}
				}), _el$107);
				_$insert(_el$105, _$createComponent(Field, {
					label: "Data path",
					for: "pg-tf3",
					get children() {
						return _$createComponent(TextField, {
							id: "pg-tf3",
							get value() {
								return path();
							},
							onChange: setPath,
							icon: "folder",
							mono: true
						});
					}
				}), _el$108);
				_$insert(_el$108, () => {
					return JSON.stringify({
						name: name(),
						quota: quota(),
						path: path()
					});
				});
				return _el$105;
			}
		}, {
			title: "Invalid, read-only, disabled",
			render: () => (() => {
				var _el$109 = _tmpl$10();
				var _el$110 = _el$109.firstChild;
				var _el$111 = _el$110.nextSibling;
				var _el$112 = _el$111.nextSibling;
				_$insert(_el$109, _$createComponent(Field, {
					label: "Address",
					for: "pg-tf4",
					error: "That is not an address.",
					get children() {
						return _$createComponent(TextField, {
							id: "pg-tf4",
							value: "hub..example",
							onChange: () => {},
							invalid: true
						});
					}
				}), _el$110);
				_$insert(_el$109, _$createComponent(Field, {
					label: "Id",
					for: "pg-tf5",
					get children() {
						return _$createComponent(TextField, {
							id: "pg-tf5",
							value: "m-3f9a7c0e",
							onChange: () => {},
							readOnly: true,
							mono: true
						});
					}
				}), _el$111);
				_$insert(_el$109, _$createComponent(Field, {
					label: "Region",
					for: "pg-tf6",
					get children() {
						return _$createComponent(TextField, {
							id: "pg-tf6",
							value: "eu-west",
							onChange: () => {},
							disabled: true
						});
					}
				}), _el$112);
				return _el$109;
			})()
		}]
	},
	"sparrow.search-field@1": {
		group: "Controls",
		about: "A search box: an icon, a shortcut hint while it is empty, and a clear button.",
		demos: [{
			title: "With a shortcut",
			note: "Type, then press Enter: onSubmit gets the text. Escape does not clear it; the clear button does.",
			render: () => {
				const [q, setQ] = createSignal("");
				const [sent, setSent] = createSignal("");
				var _el$113 = _tmpl$2();
				var _el$114 = _el$113.firstChild;
				_$insert(_el$113, _$createComponent(SearchField, {
					get value() {
						return q();
					},
					onChange: setQ,
					placeholder: "Search machines",
					shortcut: "mod+k",
					onSubmit: setSent
				}), _el$114);
				_$insert(_el$114, () => {
					return JSON.stringify({
						query: q(),
						submitted: sent()
					});
				});
				return _el$113;
			}
		}]
	},
	"sparrow.text-area@1": {
		group: "Controls",
		about: "Several lines of text. It can grow with what is typed, and mod+Enter can submit it.",
		demos: [{
			title: "Growing, with mod+Enter",
			note: "Press Ctrl+Enter (⌘Enter on a Mac) to submit; Enter is a new line.",
			render: () => {
				const [v, setV] = createSignal("Nightly builds for the web team.");
				const [sent, setSent] = createSignal("");
				var _el$115 = _tmpl$2();
				var _el$116 = _el$115.firstChild;
				_$insert(_el$115, _$createComponent(Field, {
					label: "Notes",
					for: "pg-ta1",
					get children() {
						return _$createComponent(TextArea, {
							id: "pg-ta1",
							get value() {
								return v();
							},
							onChange: setV,
							rows: 2,
							autoResize: true,
							onSubmit: setSent
						});
					}
				}), _el$116);
				_$insert(_el$116, () => {
					return JSON.stringify({ submitted: sent() });
				});
				return _el$115;
			}
		}, {
			title: "Mono and read-only",
			render: () => _$createComponent(TextArea, {
				label: "Config",
				value: "listen: 0.0.0.0:7910\nlog: info",
				onChange: () => {},
				mono: true,
				readOnly: true,
				rows: 2
			})
		}]
	},
	"sparrow.number-field@1": {
		group: "Controls",
		about: "A number, typed or stepped. Empty is undefined. Typing out of range is clamped when you leave the field.",
		demos: [{
			title: "Plain, with a unit, with steppers",
			note: "ArrowUp and ArrowDown step it; Shift steps by ten; hold a stepper to repeat.",
			render: () => {
				const [cpu, setCpu] = createSignal(2);
				const [mem, setMem] = createSignal(4096);
				const [n, setN] = createSignal(3);
				var _el$117 = _tmpl$28();
				var _el$118 = _el$117.firstChild;
				var _el$119 = _el$118.nextSibling;
				var _el$120 = _el$119.nextSibling;
				_$insert(_el$117, _$createComponent(Field, {
					label: "vCPUs",
					for: "pg-nf1",
					get children() {
						return _$createComponent(NumberField, {
							id: "pg-nf1",
							get value() {
								return cpu();
							},
							onChange: setCpu,
							min: 1,
							max: 64
						});
					}
				}), _el$118);
				_$insert(_el$117, _$createComponent(Field, {
					label: "Memory",
					for: "pg-nf2",
					get children() {
						return _$createComponent(NumberField, {
							id: "pg-nf2",
							get value() {
								return mem();
							},
							onChange: setMem,
							min: 256,
							step: 256,
							unit: "MiB"
						});
					}
				}), _el$119);
				_$insert(_el$117, _$createComponent(Field, {
					label: "Replicas",
					for: "pg-nf3",
					get children() {
						return _$createComponent(NumberField, {
							id: "pg-nf3",
							get value() {
								return n();
							},
							onChange: setN,
							min: 0,
							max: 9,
							stepper: true
						});
					}
				}), _el$120);
				_$insert(_el$120, () => {
					return JSON.stringify({
						cpu: cpu(),
						mem: mem(),
						replicas: n()
					});
				});
				return _el$117;
			}
		}]
	},
	"sparrow.password-input@1": {
		group: "Controls",
		about: "A password or a secret, with a button that shows and hides it. Password managers are told which kind.",
		demos: [{
			title: "New password",
			render: () => {
				const [v, setV] = createSignal("");
				return _$createComponent(Field, {
					label: "Token",
					for: "pg-pw1",
					help: "Stored on the hub, never shown again.",
					get children() {
						return _$createComponent(PasswordInput, {
							id: "pg-pw1",
							get value() {
								return v();
							},
							onChange: setV,
							newPassword: true,
							placeholder: "Paste the token"
						});
					}
				});
			}
		}]
	},
	"sparrow.switch@1": {
		group: "Controls",
		about: "A setting that takes effect at once. The label says what it is and stays the same either way.",
		demos: [{
			title: "With a label, in a field, disabled",
			note: "Space toggles it; Enter does not.",
			render: () => {
				const [on, setOn] = createSignal(true);
				const [auto, setAuto] = createSignal(false);
				var _el$121 = _tmpl$10();
				var _el$122 = _el$121.firstChild;
				var _el$123 = _el$122.nextSibling;
				var _el$124 = _el$123.nextSibling;
				_$insert(_el$121, _$createComponent(Switch, {
					get checked() {
						return on();
					},
					onChange: setOn,
					label: "Start with the host"
				}), _el$122);
				_$insert(_el$121, _$createComponent(Field, {
					label: "Update on its own",
					for: "pg-sw2",
					help: "Restarts when a new image is out.",
					inline: true,
					get children() {
						return _$createComponent(Switch, {
							id: "pg-sw2",
							get checked() {
								return auto();
							},
							onChange: setAuto
						});
					}
				}), _el$123);
				_$insert(_el$121, _$createComponent(Switch, {
					checked: false,
					onChange: () => {},
					label: "Locked by policy",
					disabled: true
				}), _el$124);
				return _el$121;
			}
		}]
	},
	"sparrow.checkbox@1": {
		group: "Controls",
		about: "A yes or no that is applied later, with a form or a button; or one of a set. It can be half checked.",
		demos: [{
			title: "A set with a parent",
			note: "The parent is half checked while some of the set are.",
			render: () => {
				const all = [
					"Hosts",
					"Machines",
					"Services"
				];
				const [on, setOn] = createSignal(["Hosts"]);
				const toggle = (x, yes) => setOn(yes ? [...on(), x] : on().filter((y) => y !== x));
				var _el$125 = _tmpl$29();
				var _el$126 = _el$125.firstChild;
				_$insert(_el$125, _$createComponent(Checkbox, {
					get checked() {
						return _$memo(() => {
							return on().length === all.length;
						})() ? true : on().length ? "mixed" : false;
					},
					onChange: (yes) => setOn(yes ? all : []),
					label: "Everything"
				}), _el$126);
				_$insert(_el$126, _$createComponent(For, {
					each: all,
					children: (x) => _$createComponent(Checkbox, {
						get checked() {
							return on().includes(x);
						},
						onChange: (yes) => toggle(x, yes),
						label: x
					})
				}));
				return _el$125;
			}
		}]
	},
	"sparrow.radio-group@1": {
		group: "Controls",
		about: "One of a few choices, all in view, each with a line of help if it needs one.",
		demos: [{
			title: "With help, and in a row",
			note: "Tab enters on the chosen one; arrow keys move and choose.",
			render: () => {
				const [mode, setMode] = createSignal("dial");
				const [size, setSize] = createSignal("m");
				var _el$127 = _tmpl$3();
				var _el$128 = _el$127.firstChild;
				var _el$129 = _el$128.nextSibling;
				_$insert(_el$127, _$createComponent(RadioGroup, {
					label: "How it connects",
					get value() {
						return mode();
					},
					onChange: setMode,
					options: [
						{
							value: "credential",
							label: "The node connects here",
							help: "Give it a credential; it dials the hub."
						},
						{
							value: "dial",
							label: "This hub connects to the node",
							help: "The node must be reachable from here."
						},
						{
							value: "off",
							label: "Not yet",
							disabled: true
						}
					]
				}), _el$128);
				_$insert(_el$127, _$createComponent(RadioGroup, {
					label: "Size",
					orientation: "horizontal",
					get value() {
						return size();
					},
					onChange: setSize,
					options: [
						{
							value: "s",
							label: "Small"
						},
						{
							value: "m",
							label: "Medium"
						},
						{
							value: "l",
							label: "Large"
						}
					]
				}), _el$129);
				return _el$127;
			}
		}]
	},
	"sparrow.segmented@1": {
		group: "Controls",
		about: "A choice between a few views or modes, as a row of buttons. One tab stop; arrows move and choose.",
		demos: [{
			title: "Sizes, icons, filling the row",
			render: () => {
				const [view, setView] = createSignal("list");
				const [theme, setTheme] = createSignal("dark");
				var _el$130 = _tmpl$10();
				var _el$131 = _el$130.firstChild;
				var _el$132 = _el$131.nextSibling;
				var _el$133 = _el$132.nextSibling;
				_$insert(_el$130, _$createComponent(Segmented, {
					label: "View",
					get value() {
						return view();
					},
					onChange: setView,
					options: [
						{
							value: "list",
							label: "List",
							icon: "list"
						},
						{
							value: "grid",
							label: "Grid",
							icon: "apps"
						},
						{
							value: "tree",
							label: "Tree",
							icon: "folder"
						}
					]
				}), _el$131);
				_$insert(_el$130, _$createComponent(Segmented, {
					label: "Theme",
					size: "sm",
					get value() {
						return theme();
					},
					onChange: setTheme,
					options: [
						{
							value: "dark",
							label: "Dark"
						},
						{
							value: "light",
							label: "Light"
						},
						{
							value: "system",
							label: "System",
							disabled: true
						}
					]
				}), _el$132);
				_$insert(_el$130, _$createComponent(Segmented, {
					label: "Browser",
					fill: true,
					value: "system",
					onChange: () => {},
					options: [{
						value: "system",
						label: "In my browser"
					}, {
						value: "local",
						label: "In this window"
					}]
				}), _el$133);
				return _el$130;
			}
		}]
	},
	"sparrow.slider@1": {
		group: "Controls",
		about: "A number along a scale, dragged or stepped with the arrow keys.",
		demos: [{
			title: "With a unit and a step",
			note: "Page Up and Page Down move ten steps; Home and End go to the ends.",
			render: () => {
				const [v, setV] = createSignal(4);
				var _el$134 = _tmpl$3();
				var _el$135 = _el$134.firstChild;
				var _el$136 = _el$135.nextSibling;
				_$insert(_el$134, _$createComponent(Field, {
					label: "vCPUs",
					for: "pg-sl1",
					get children() {
						return _$createComponent(Slider, {
							id: "pg-sl1",
							labelledBy: "pg-sl1-label",
							get value() {
								return v();
							},
							onChange: setV,
							min: 1,
							max: 16,
							unit: "cores"
						});
					}
				}), _el$135);
				_$insert(_el$134, _$createComponent(Slider, {
					label: "Volume",
					value: 30,
					onChange: () => {},
					disabled: true
				}), _el$136);
				return _el$134;
			}
		}]
	},
	"sparrow.select@1": {
		group: "Controls",
		about: "One of a list of choices in a popup; a sheet on a phone. A choice that is not required can go back to none.",
		demos: [{
			title: "Required and optional",
			render: () => {
				const [os, setOs] = createSignal("debian");
				const [team, setTeam] = createSignal("");
				const OSES = [
					{
						value: "debian",
						label: "Debian 13"
					},
					{
						value: "ubuntu",
						label: "Ubuntu 26.04"
					},
					{
						value: "fedora",
						label: "Fedora 44"
					}
				];
				var _el$137 = _tmpl$30();
				var _el$138 = _el$137.firstChild;
				var _el$139 = _el$138.nextSibling;
				_$insert(_el$137, _$createComponent(Field, {
					label: "Image",
					for: "pg-se1",
					get children() {
						return _$createComponent(Select, {
							id: "pg-se1",
							get value() {
								return os();
							},
							onChange: setOs,
							options: OSES
						});
					}
				}), _el$138);
				_$insert(_el$137, _$createComponent(Field, {
					label: "Team",
					for: "pg-se2",
					get children() {
						return _$createComponent(Select, {
							id: "pg-se2",
							get value() {
								return team();
							},
							onChange: setTeam,
							noneLabel: "No team",
							placeholder: "No team",
							options: [{
								value: "web",
								label: "Web"
							}, {
								value: "infra",
								label: "Infra"
							}]
						});
					}
				}), _el$139);
				_$insert(_el$139, () => {
					return JSON.stringify({
						os: os(),
						team: team()
					});
				});
				return _el$137;
			}
		}]
	},
	"sparrow.combobox@1": {
		group: "Controls",
		about: "A choice from a long list, found by typing. With allowCustom, text that matches nothing can be the value.",
		demos: [{
			title: "Strict and free",
			note: "Type to filter; Enter takes the highlighted choice; Escape closes the list.",
			render: () => {
				const ZONES = [
					"Europe/Amsterdam",
					"Europe/Berlin",
					"Europe/London",
					"America/New_York",
					"America/Los_Angeles",
					"Asia/Tokyo",
					"Australia/Sydney"
				].map((value) => ({ value }));
				const [zone, setZone] = createSignal("Europe/Amsterdam");
				const [host, setHost] = createSignal("");
				var _el$140 = _tmpl$30();
				var _el$141 = _el$140.firstChild;
				var _el$142 = _el$141.nextSibling;
				_$insert(_el$140, _$createComponent(Field, {
					label: "Time zone",
					for: "pg-cb1",
					get children() {
						return _$createComponent(Combobox, {
							id: "pg-cb1",
							get value() {
								return zone();
							},
							onChange: setZone,
							options: ZONES
						});
					}
				}), _el$141);
				_$insert(_el$140, _$createComponent(Field, {
					label: "Host",
					for: "pg-cb2",
					help: "A known host, or any name.",
					get children() {
						return _$createComponent(Combobox, {
							id: "pg-cb2",
							get value() {
								return host();
							},
							onChange: setHost,
							options: [{
								value: "h1",
								label: "build-01"
							}, {
								value: "h2",
								label: "gpu-lab"
							}],
							allowCustom: true,
							placeholder: "Any host"
						});
					}
				}), _el$142);
				_$insert(_el$142, () => {
					return JSON.stringify({
						zone: zone(),
						host: host()
					});
				});
				return _el$140;
			}
		}]
	},
	"sparrow.tag-input@1": {
		group: "Controls",
		about: "A list of short words as chips: picked from suggestions or made from what is typed.",
		demos: [{
			title: "Suggestions and new tags",
			note: "Type and press Enter to add; Backspace in the empty input removes the last chip; each chip has a named remove button.",
			render: () => {
				const [tags, setTags] = createSignal(["ci", "linux"]);
				var _el$143 = _tmpl$30();
				var _el$144 = _el$143.firstChild;
				var _el$145 = _el$144.nextSibling;
				_$insert(_el$143, _$createComponent(Field, {
					label: "Labels",
					for: "pg-tg1",
					get children() {
						return _$createComponent(TagInput, {
							id: "pg-tg1",
							get value() {
								return tags();
							},
							onChange: setTags,
							suggestions: [
								"ci",
								"linux",
								"gpu",
								"nightly",
								"arm64",
								"web"
							]
						});
					}
				}), _el$144);
				_$insert(_el$143, _$createComponent(Field, {
					label: "Read-only",
					for: "pg-tg2",
					get children() {
						return _$createComponent(TagInput, {
							id: "pg-tg2",
							value: ["prod", "eu"],
							onChange: () => {},
							readOnly: true
						});
					}
				}), _el$145);
				_$insert(_el$145, () => {
					return JSON.stringify(tags());
				});
				return _el$143;
			}
		}]
	},
	"sparrow.date-picker@1": {
		group: "Controls",
		about: "A day, typed in your language or picked from a calendar. The value is an ISO day such as \"2026-10-16\".",
		demos: [{
			title: "With bounds",
			note: "Type a date and press Enter, or open the calendar; arrow keys move by day, Page Up and Down by month.",
			render: () => {
				const [d, setD] = createSignal("2026-12-31");
				var _el$146 = _tmpl$2();
				var _el$147 = _el$146.firstChild;
				_$insert(_el$146, _$createComponent(Field, {
					label: "Expires",
					for: "pg-dp1",
					get children() {
						return _$createComponent(DatePicker, {
							id: "pg-dp1",
							get value() {
								return d();
							},
							onChange: setD,
							min: "2026-01-01",
							max: "2027-12-31"
						});
					}
				}), _el$147);
				_$insert(_el$147, () => {
					return JSON.stringify(d());
				});
				return _el$146;
			}
		}]
	},
	"sparrow.time-input@1": {
		group: "Controls",
		about: "A time of day, typed a part at a time, on the clock your language uses. The value is 24-hour, such as \"14:30\".",
		demos: [{
			title: "Minutes and seconds",
			note: "Click the hour and type; ArrowUp and ArrowDown step a part.",
			render: () => {
				const [t, setT] = createSignal("03:00");
				var _el$148 = _tmpl$30();
				var _el$149 = _el$148.firstChild;
				var _el$150 = _el$149.nextSibling;
				_$insert(_el$148, _$createComponent(Field, {
					label: "Backups at",
					for: "pg-ti1",
					get children() {
						return _$createComponent(TimeInput, {
							id: "pg-ti1",
							labelledBy: "pg-ti1-label",
							get value() {
								return t();
							},
							onChange: setT
						});
					}
				}), _el$149);
				_$insert(_el$148, _$createComponent(TimeInput, {
					label: "Precise",
					value: "14:30:15",
					onChange: () => {},
					seconds: true
				}), _el$150);
				_$insert(_el$150, () => {
					return JSON.stringify(t());
				});
				return _el$148;
			}
		}]
	},
	"sparrow.inline-field@1": {
		group: "Controls",
		about: "Text edited where it is shown: a title, a name in a row. Enter or leaving saves; Escape puts it back.",
		demos: [{
			title: "Title, text and mono",
			render: () => {
				const [title, setTitle] = createSignal("Website redesign");
				const [owner, setOwner] = createSignal("ada");
				var _el$151 = _tmpl$31();
				var _el$152 = _el$151.firstChild;
				var _el$153 = _el$152.nextSibling;
				var _el$154 = _el$153.nextSibling;
				_$insert(_el$151, _$createComponent(InlineField, {
					label: "Title",
					variant: "title",
					get value() {
						return title();
					},
					onCommit: setTitle
				}), _el$152);
				_$insert(_el$151, _$createComponent(InlineField, {
					label: "Owner",
					get value() {
						return owner();
					},
					onCommit: setOwner,
					placeholder: "Nobody"
				}), _el$153);
				_$insert(_el$151, _$createComponent(InlineField, {
					label: "Id",
					variant: "mono",
					value: "sp-3f9a7c0e",
					onCommit: () => {},
					readOnly: true
				}), _el$154);
				_$insert(_el$154, () => {
					return JSON.stringify({
						title: title(),
						owner: owner()
					});
				});
				return _el$151;
			}
		}]
	},
	"sparrow.schema-form@1": {
		group: "Fields",
		about: "A form from a struct type of a facet: fields from its ui.* annotations, under their group headings, starting at their defaults.",
		demos: [{
			title: "From a struct",
			note: "The token field is annotated rookery.ui.*, read here with prefix=\"rookery.ui.\". What the form gives back is the struct's value.",
			render: () => {
				const [out, setOut] = createSignal();
				var _el$155 = _tmpl$2();
				var _el$156 = _el$155.firstChild;
				_$insert(_el$155, _$createComponent(SchemaForm, {
					facet: SAMPLE_FACET,
					type: "MachineSpec",
					prefix: "rookery.ui.",
					submit: "Create",
					onChange: setOut,
					onSubmit: (v) => void ui.toast({ title: `Create ${String(v.name)}` })
				}), _el$156);
				_$insert(_el$156, () => {
					return toJson(out(), 2);
				});
				return _el$155;
			}
		}]
	},
	"sparrow.row-editor@1": {
		group: "Fields",
		about: "A list of rows to edit, one control per column: environment variables, ports. Each row is a card on a phone.",
		demos: [{
			title: "Environment",
			render: () => {
				const [rows, setRows] = createSignal([{
					name: "NODE_ENV",
					value: "production"
				}, {
					name: "PORT",
					value: "8080"
				}]);
				var _el$157 = _tmpl$2();
				var _el$158 = _el$157.firstChild;
				_$insert(_el$157, _$createComponent(RowEditor, {
					label: "Environment variables",
					add: "Add variable",
					columns: [{
						key: "name",
						kind: "text",
						mono: true,
						required: true,
						placeholder: "NAME"
					}, {
						key: "value",
						kind: "text",
						mono: true
					}],
					get value() {
						return rows();
					},
					onChange: setRows,
					get problems() {
						return _$memo(() => {
							return !!rows().some((r) => !r.name);
						})() ? Object.fromEntries(rows().flatMap((r, i) => r.name ? [] : [[`${i}.name`, "Required."]])) : undefined;
					}
				}), _el$158);
				_$insert(_el$158, () => {
					return toJson(rows());
				});
				return _el$157;
			}
		}, {
			title: "Ports",
			render: () => {
				const [rows, setRows] = createSignal([{
					port: 443,
					proto: "tcp",
					bind: "public"
				}]);
				return _$createComponent(RowEditor, {
					label: "Ports",
					add: "Add port",
					max: 4,
					columns: [
						{
							key: "port",
							kind: "number",
							min: 1,
							max: 65535,
							step: 1,
							required: true
						},
						{
							key: "proto",
							title: "Protocol",
							kind: "enum",
							required: true,
							default: "tcp",
							options: [{
								value: "tcp",
								label: "TCP"
							}, {
								value: "udp",
								label: "UDP"
							}]
						},
						{
							key: "bind",
							kind: "enum",
							required: true,
							default: "mesh",
							options: [
								{
									value: "mesh",
									label: "Mesh"
								},
								{
									value: "local",
									label: "Local"
								},
								{
									value: "public",
									label: "Public"
								}
							]
						}
					],
					title: (r) => r.port ? `Port ${String(r.port)}` : "New port",
					get value() {
						return rows();
					},
					onChange: setRows,
					get empty() {
						return _$createComponent(Empty, { title: "No ports" });
					}
				});
			}
		}]
	},
	"sparrow.setting-row@1": {
		group: "Fields",
		about: "One setting: its name and what it does on the left, its control on the right. It stacks on a phone.",
		demos: [{
			title: "Settings",
			render: () => {
				const [on, setOn] = createSignal(true);
				var _el$159 = _tmpl$32();
				var _el$160 = _el$159.firstChild;
				var _el$161 = _el$160.nextSibling;
				var _el$162 = _el$161.nextSibling;
				_$insert(_el$159, _$createComponent(SettingRow, {
					label: "Start with the host",
					description: "Starts the machine when its host boots.",
					for: "pg-set-1",
					get children() {
						return _$createComponent(Switch, {
							id: "pg-set-1",
							get checked() {
								return on();
							},
							onChange: setOn
						});
					}
				}), _el$160);
				_$insert(_el$159, _$createComponent(SettingRow, {
					label: "Region",
					description: "Where new machines go.",
					for: "pg-set-2",
					get children() {
						return _$createComponent(Select, {
							labelledBy: "pg-set-2-label",
							value: "eu",
							onChange: () => {},
							options: [{
								value: "eu",
								label: "Europe"
							}, {
								value: "us",
								label: "United States"
							}]
						});
					}
				}), _el$161);
				_$insert(_el$159, _$createComponent(SettingRow, {
					label: "Delete the project",
					description: "Removes every machine in it. This cannot be undone.",
					danger: true,
					get children() {
						return _$createComponent(Button, {
							variant: "danger",
							size: "sm",
							children: "Delete"
						});
					}
				}), _el$162);
				return _el$159;
			}
		}]
	},
	"sparrow.field.text@1": controlPage("text"),
	"sparrow.field.longtext@1": controlPage("longtext"),
	"sparrow.field.number@1": controlPage("number"),
	"sparrow.field.boolean@1": controlPage("boolean"),
	"sparrow.field.enum@1": controlPage("enum"),
	"sparrow.field.secret@1": controlPage("secret"),
	"sparrow.field.date@1": controlPage("date"),
	"sparrow.field.datetime@1": controlPage("datetime"),
	"sparrow.field.bytes@1": controlPage("bytes"),
	"sparrow.field.tags@1": controlPage("tags"),
	"sparrow.field.json@1": controlPage("json"),
	"sparrow.field.richtext@1": controlPage("richtext"),
	"sparrow.field.currency@1": controlPage("currency"),
	"sparrow.field.ref@1": controlPage("ref"),
	"sparrow.field.blob@1": controlPage("blob"),
	"sparrow.field.vector@1": controlPage("vector"),
	...NAV_PAGES,
	...TABS_PAGES,
	...SHELL_PAGES,
	...TERMINAL_PAGES
};
