import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
/// <reference lib="dom" />
// An in-memory hub for the playground: a context the shells accept, and sample places with records and views, so
// both shells run with no hub. Nothing leaves the page; calls to the hub's own facets fail the way an empty hub's do.
import { createSignal } from "solid-js";
import { Button, Callout, Empty, Props, Rows, State, Table, shellUi } from "../kit/index.js";
import { MACHINES } from "./pages.js";
const FACETS = [
	{
		name: "sparrow.web",
		version: "1.0.0"
	},
	{
		name: "playground.machines",
		version: "0.1.0",
		annotations: { "web.module": "playground" }
	},
	{
		name: "playground.projects",
		version: "0.1.0"
	}
];
const session = {
	peerSchema: { facets: FACETS },
	peerFacet: (f) => FACETS.find((x) => x.name === f),
	call: async (facet, method) => {
		throw new Error(`${String(facet)}.${String(method)}: the playground hub has no such call`);
	},
	roundTrip: async () => 1
};
/** The context the shells draw: connected, signed in, with one module loaded. */
export const FAKE_CONTEXT = {
	session,
	status: "connected",
	transport: "OFFLINE",
	endpoint: "memory://playground",
	hub: {
		name: "Playground",
		url: "memory://playground",
		principal: "user:ada",
		remote: false,
		user: {
			principal: "user:ada",
			name: "Ada Lovelace",
			handle: "ada"
		}
	},
	modules: {
		loaded: [],
		errors: []
	}
};
const TONE = {
	running: "ok",
	stopped: "neutral",
	error: "danger"
};
const PROJECTS = [
	{
		id: "p1",
		name: "Website",
		owner: "ada",
		machines: 3,
		updated: "2 hours ago"
	},
	{
		id: "p2",
		name: "Data pipeline",
		owner: "grace",
		machines: 5,
		updated: "yesterday"
	},
	{
		id: "p3",
		name: "Mobile app",
		owner: "alan",
		machines: 1,
		updated: "last week"
	}
];
let registered = false;
/** Registers the sample places once per page. */
export function registerFakeHub() {
	if (registered) return;
	registered = true;
	const ui = shellUi("playground-hub");
	const [machines, setMachines] = createSignal(MACHINES);
	const say = (title) => () => ui.toast({ title });
	const machineMenu = (name) => [{
		label: "Restart",
		icon: "refresh",
		run: say(`Restarting ${name}`)
	}, {
		label: "Delete",
		icon: "trash",
		danger: true,
		run: () => void ui.confirm({
			title: `Delete ${name}?`,
			danger: true,
			confirm: "Delete"
		}).then((ok) => ok && setMachines(machines().filter((m) => m.name !== name)))
	}];
	ui.place({
		id: "machines",
		label: "Machines",
		icon: "server",
		order: 1,
		count: () => machines().length,
		records: () => machines().map((m) => ({
			id: m.id,
			label: m.name,
			icon: "server",
			tone: TONE[m.state],
			meta: m.state,
			ref: {
				kind: "machine",
				id: m.id,
				label: m.name
			},
			menu: machineMenu(m.name)
		})),
		actions: () => [{
			label: "Make a machine",
			icon: "plus",
			run: say("The playground makes no machines")
		}],
		view: () => _$createComponent(Table, {
			get rows() {
				return machines();
			},
			key: (m) => m.id,
			columns: [
				{
					key: "name",
					title: "Name"
				},
				{
					key: "state",
					title: "State",
					render: (m) => _$createComponent(State, {
						get tone() {
							return TONE[m.state] ?? "neutral";
						},
						get children() {
							return m.state;
						}
					})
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
			menu: (m) => machineMenu(m.name),
			get empty() {
				return _$createComponent(Empty, {
					icon: "server",
					title: "No machines"
				});
			}
		})
	});
	ui.view({
		id: "machine-details",
		for: "machine",
		label: "Details",
		icon: "info",
		render: (p) => {
			const m = () => machines().find((x) => x.id === p.target.id);
			return m() ? _$createComponent(Props, { get items() {
				return [
					{
						label: "Name",
						value: m().name
					},
					{
						label: "State",
						value: _$createComponent(State, {
							get tone() {
								return TONE[m().state] ?? "neutral";
							},
							get children() {
								return m().state;
							}
						})
					},
					{
						label: "CPU",
						value: `${m().cpu} cores`
					},
					{
						label: "Created",
						value: m().created
					}
				];
			} }) : _$createComponent(Empty, { title: "Gone" });
		}
	});
	ui.view({
		id: "machine-console",
		for: "machine",
		label: "Console",
		icon: "terminal",
		render: (p) => _$createComponent(Callout, {
			get title() {
				return `Console of ${p.target.label ?? p.target.id}`;
			},
			children: "The playground has no machines to attach to."
		})
	});
	ui.place({
		id: "projects",
		label: "Projects",
		icon: "folder",
		order: 2,
		count: () => PROJECTS.length,
		records: () => PROJECTS.map((p) => ({
			id: p.id,
			label: p.name,
			icon: "folder",
			meta: `${p.machines} machines`,
			ref: {
				kind: "project",
				id: p.id,
				label: p.name
			}
		})),
		view: () => _$createComponent(Rows, { get items() {
			return PROJECTS.map((p) => ({
				id: p.id,
				label: p.name,
				sub: `${p.owner}, updated ${p.updated}`,
				icon: "folder",
				end: `${p.machines} machines`,
				onOpen: say(`Open ${p.name}`)
			}));
		} })
	});
	ui.view({
		id: "project-overview",
		for: "project",
		label: "Overview",
		icon: "overview",
		render: (p) => {
			const pr = PROJECTS.find((x) => x.id === p.target.id);
			return _$createComponent(Props, { get items() {
				return [
					{
						label: "Name",
						value: pr?.name ?? p.target.id
					},
					{
						label: "Owner",
						value: pr?.owner ?? ""
					},
					{
						label: "Updated",
						value: pr?.updated ?? ""
					}
				];
			} });
		}
	});
	ui.place({
		id: "people",
		label: "People",
		icon: "users",
		order: 3,
		view: () => _$createComponent(Empty, {
			icon: "users",
			title: "Nobody else yet",
			get actions() {
				return _$createComponent(Button, {
					variant: "primary",
					icon: "plus",
					get onClick() {
						return say("The playground invites nobody");
					},
					children: "Invite someone"
				});
			}
		})
	});
	ui.place({
		id: "storage",
		label: "Storage",
		icon: "database",
		extends: "settings",
		order: 5,
		view: () => _$createComponent(Callout, {
			tone: "info",
			title: "A place that extends a hub screen",
			children: "It shows as a tab of Settings."
		})
	});
	ui.command({
		id: "playground.hello",
		label: "Say hello",
		icon: "zap",
		run: say("Hello from the playground")
	});
}
