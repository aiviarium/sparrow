import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=pg-row>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=pg-stack><code class=pg-out>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><!><!><!>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=pg-grid><!><!><!>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=pg-stack><code class=pg-out>selected: `);
var _tmpl$7 = /* @__PURE__ */ _$template(`<input id=pg-f1 class=sp-input value=build-01>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<input id=pg-f2 class=sp-input value=hub..example aria-invalid=true>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<input id=pg-f3 type=checkbox class=sp-check checked>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<code class=pg-out>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<input class=sp-input value=build-01>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<div class=pg-toasts>`);
/// <reference lib="dom" />
// A page for every sparrow.*@1 part: its states and sizes, controlled and uncontrolled use, and what its keys do.
// The props table under each page comes from kit/types.ts (props-data.ts). test/playground.test.ts fails while a
// registered part has no page here.
import { Show, createSignal } from "solid-js";
import { Badge, Button, Callout, Confirm, Controls, Dialog, Empty, Field, Flow, Form, Icon, IconButton, Menu, Prompt, Props, Rows, Stat, State, Table, Toasts, Value, shellUi } from "../kit/index.js";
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
	json: { team: "infra" }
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
					return JSON.stringify(v());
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
				"refresh"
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
	"sparrow.menu@1": {
		group: "Overlays",
		about: "A button that opens a list of actions. On a phone the list is a bottom sheet.",
		demos: [{
			title: "Icon trigger",
			note: "Arrow keys move, Enter runs, Esc closes. Disabled items are skipped.",
			render: () => row(_$createComponent(Menu, { items: MENU }))
		}, {
			title: "Labelled trigger",
			render: () => row(_$createComponent(Menu, {
				items: MENU,
				label: "Actions",
				icon: "chevron-down"
			}))
		}]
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
				var _el$7 = _tmpl$4();
				var _el$8 = _el$7.firstChild;
				var _el$9 = _el$8.nextSibling;
				var _el$10 = _el$9.nextSibling;
				var _el$11 = _el$10.nextSibling;
				_$insert(_el$7, _$createComponent(Callout, {
					title: "Info",
					children: "The hub restarts its modules after an update."
				}), _el$8);
				_$insert(_el$7, _$createComponent(Callout, {
					tone: "ok",
					title: "Saved",
					children: "The profile is in use on 3 machines."
				}), _el$9);
				_$insert(_el$7, _$createComponent(Callout, {
					tone: "warn",
					title: "Certificate expires in 6 days",
					get actions() {
						return _$createComponent(Button, {
							size: "sm",
							children: "Renew"
						});
					},
					children: "Renew it before it lapses, or peers stop trusting this hub."
				}), _el$10);
				_$insert(_el$7, _$createComponent(Callout, {
					tone: "danger",
					title: "The nest is unreachable"
				}), _el$11);
				return _el$7;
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
				var _el$12 = _tmpl$5();
				var _el$13 = _el$12.firstChild;
				var _el$14 = _el$13.nextSibling;
				var _el$15 = _el$14.nextSibling;
				_$insert(_el$12, _$createComponent(Stat, {
					label: "Machines",
					value: "24",
					hint: "3 stopped"
				}), _el$13);
				_$insert(_el$12, _$createComponent(Stat, {
					label: "Status",
					value: "connected",
					tone: "ok"
				}), _el$14);
				_$insert(_el$12, _$createComponent(Stat, {
					label: "Failed jobs",
					value: "2",
					tone: "danger",
					hint: "last hour"
				}), _el$15);
				return _el$12;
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
		}]
	},
	"sparrow.rows@1": {
		group: "Data",
		about: "A list of things to open, each with an icon, a sub line, something at the end and a menu.",
		demos: [{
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
		}, {
			title: "Empty",
			render: () => _$createComponent(Rows, {
				items: [],
				get empty() {
					return _$createComponent(Empty, { title: "Nothing here" });
				}
			})
		}]
	},
	"sparrow.table@1": {
		group: "Data",
		about: "Rows and columns, sortable and selectable, with values drawn by their field kind.",
		demos: [{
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
				var _el$16 = _tmpl$6();
				var _el$17 = _el$16.firstChild;
				_$insert(_el$16, _$createComponent(Table, {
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
				}), _el$17);
				_$insert(_el$17, () => {
					return JSON.stringify(selected());
				}, null);
				return _el$16;
			}
		}, {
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
				var _el$19 = _tmpl$3();
				var _el$21 = _el$19.firstChild;
				var _el$23 = _el$21.nextSibling;
				_$insert(_el$19, _$createComponent(Field, {
					label: "Name",
					for: "pg-f1",
					help: "Shown in lists.",
					required: true,
					get children() {
						return _tmpl$7();
					}
				}), _el$21);
				_$insert(_el$19, _$createComponent(Field, {
					label: "Address",
					for: "pg-f2",
					error: "That is not an address.",
					get children() {
						return _tmpl$8();
					}
				}), _el$23);
				return _el$19;
			})()
		}, {
			title: "Inline, for a switch",
			render: () => _$createComponent(Field, {
				label: "Start with the host",
				for: "pg-f3",
				inline: true,
				get children() {
					return _tmpl$9();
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
				var _el$25 = _tmpl$3();
				var _el$26 = _el$25.firstChild;
				var _el$27 = _el$26.nextSibling;
				_$insert(_el$25, _$createComponent(Form, {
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
				}), _el$26);
				_$insert(_el$25, (() => {
					var _c$ = _$memo(() => {
						return !!out();
					});
					return () => {
						return _c$() ? (() => {
							var _el$28 = _tmpl$10();
							_$insert(_el$28, () => {
								return JSON.stringify(out());
							});
							return _el$28;
						})() : void 0;
					};
				})(), _el$27);
				return _el$25;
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
								var _el$29 = _tmpl$11();
								_$setAttribute(_el$29, "id", `pg-dlg-${size}`);
								return _el$29;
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
			title: "Drawn in place",
			render: () => {
				const items = [{
					id: 1,
					title: "Saved",
					tone: "ok"
				}, {
					id: 2,
					title: "Could not reach the nest",
					tone: "danger",
					description: "Retrying in 10s."
				}];
				var _el$30 = _tmpl$12();
				_$insert(_el$30, _$createComponent(Toasts, {
					items,
					dismiss: () => {}
				}));
				return _el$30;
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
	"sparrow.field.json@1": controlPage("json")
};
