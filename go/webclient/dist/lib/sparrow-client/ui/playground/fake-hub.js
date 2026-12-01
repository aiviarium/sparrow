import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
/// <reference lib="dom" />
// An in-memory hub for the playground: a context the shells accept, and sample places with records and views, so
// both shells run with no hub. Nothing leaves the page; calls to the hub's own facets fail the way an empty hub's do.
import { createSignal } from "solid-js";
import { Button, Callout, Empty, Props, Rows, State, Table, root, shellUi } from "../kit/index.js";
import { cbor } from "@aiviarium/sparrow";
import { MACHINES } from "./pages.js";
const FACETS = [
	{
		name: "sparrow.web",
		version: "1.0.0"
	},
	{
		name: "sparrow.hub.admin",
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
// An admin facet kept in memory, so the playground shows the node, access and secret editors working.
let revision = 1;
let config = {
	nodes: {
		"acme.charts": {
			link: {
				variant: "credential",
				value: "charts-link"
			},
			peer: true
		},
		"lab.gpu": {
			link: {
				variant: "dial",
				value: {
					url: "https://gpu.lab.example:4450/sparrow/wt",
					pin: new Uint8Array(32).fill(7),
					credential: "gpu-link"
				}
			},
			enabled: false
		}
	},
	extensions: { "ref.policy": cbor.encode([[
		"user:ada",
		"*",
		"manage"
	], [
		"group:ops",
		"playground.*",
		"use"
	]]) }
};
const secrets = new Set([
	"charts-link",
	"gpu-link",
	"spare-key"
]);
async function adminCall(method, input) {
	switch (method) {
		case "get": return {
			revision,
			config,
			state: "active"
		};
		case "listSecrets": return [...secrets].sort();
		case "setSecret": {
			const name = input.name;
			if (secrets.has(name)) throw Object.assign(new Error(`${name} exists`), { code: "already_exists" });
			secrets.add(name);
			return null;
		}
		case "deleteSecret":
			secrets.delete(input);
			return null;
		case "validate": return [];
		case "commit":
			config = input.config;
			return ++revision;
		case "confirm": return null;
	}
	throw new Error(`sparrow.hub.admin.${method}: the playground hub has no such call`);
}
const session = {
	peerSchema: { facets: FACETS },
	peerFacet: (f) => FACETS.find((x) => x.name === f),
	call: async (facet, method, input) => {
		if (facet === "sparrow.hub.admin") return adminCall(String(method), input);
		throw new Error(`${String(facet)}.${String(method)}: the playground hub has no such call`);
	},
	roundTrip: async () => 1
};
const wait = (ms) => new Promise((r) => setTimeout(r, ms));
const nothing = async () => {
	throw new Error("The playground hub cannot do that.");
};
/** Saved hubs and this app's settings, kept in memory. */
const connections = {
	profiles: [{
		id: "cloud",
		name: "cloud",
		kind: "direct",
		baseUrl: "https://hub.cloud.example"
	}, {
		id: "lab",
		name: "lab",
		kind: "user-link",
		baseUrl: "https://lab.example",
		signedIn: true,
		linkId: "lab",
		link: {
			state: "connected",
			transport: "WebTransport"
		}
	}],
	peers: [],
	oidcBrowser: "system",
	oidcCallbackPort: 0,
	rootKeys: ["3f9a0c1d2e4b5a6978c0d1e2f3a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6"],
	// Sign-in can be walked end to end: a host with "sso" in its name signs in with OIDC (it waits a moment, as the
	// browser would), any other asks for an access key, and every key but "wrong" works.
	parse: async (raw) => {
		const u = new URL(raw.replace(/^sparrow:/, "https:"));
		const url = u.searchParams.get("url");
		if (!url) throw new Error("This invite link has no hub address.");
		return {
			kind: "connect",
			url,
			name: u.searchParams.get("name") ?? undefined,
			auth: u.searchParams.get("auth") ?? undefined
		};
	},
	discoverAuth: async (url) => {
		await wait(300);
		return /sso/.test(url) ? {
			modes: ["oidc", "bearer"],
			oidc: { issuer: "https://id.playground.test" }
		} : { modes: ["bearer"] };
	},
	signIn: async () => {
		await wait(1200);
		return "playground-token";
	},
	connectRemote: async (hub) => {
		await wait(300);
		if (hub.token === "wrong") throw Object.assign(new Error("unauthenticated"), { status: 401 });
		if (!connections.profiles.some((p) => p.baseUrl === hub.url)) {
			connections.profiles.push({
				id: `p${connections.profiles.length + 1}`,
				name: hub.name,
				kind: "direct",
				baseUrl: hub.url
			});
		}
		root.overlays.toast({
			title: `Connected to ${hub.name}`,
			tone: "ok"
		});
	},
	removePeer: nothing,
	selectProfile: nothing,
	deleteProfile: nothing,
	useLocal: nothing,
	connectionString: async () => "sparrow://playground",
	renameProfile: async (id, name) => {
		const p = connections.profiles.find((x) => x.id === id);
		if (p) p.name = name;
	},
	updateSettings: async (v) => {
		Object.assign(connections, v);
	}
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
	},
	connections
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
const PEOPLE = [
	{
		id: "ada",
		name: "Ada Lovelace",
		handle: "@ada",
		role: "admin"
	},
	{
		id: "grace",
		name: "Grace Hopper",
		handle: "@grace",
		role: "member"
	},
	{
		id: "alan",
		name: "Alan Turing",
		handle: "@alan",
		role: "member"
	}
];
const GROUPS = [
	{
		id: "ops",
		name: "Operations",
		about: "Runs the machines",
		members: ["ada", "grace"]
	},
	{
		id: "dev",
		name: "Developers",
		about: "Builds the projects",
		members: ["grace", "alan"]
	},
	{
		id: "guests",
		name: "Guests",
		about: "Can look, not touch",
		members: []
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
			onOpen: (m) => ui.nav.open({
				kind: "machine",
				id: m.id,
				label: m.name
			}),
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
	// A place whose root has several views: the shell draws them as its lenses (spec/ui.md 5.9). Groups lists records
	// that drill in, so the trail, the stepper and the history have something to walk.
	const openGroup = (g) => ui.nav.open({
		kind: "group",
		id: g.id,
		label: g.name
	});
	ui.place({
		id: "people",
		label: "People",
		icon: "users",
		order: 3,
		noun: "group",
		views: [
			{
				id: "people.people",
				label: "People",
				icon: "users",
				render: () => _$createComponent(Rows, { get items() {
					return PEOPLE.map((p) => ({
						id: p.id,
						label: p.name,
						sub: p.handle,
						icon: "user",
						end: p.role
					}));
				} })
			},
			{
				id: "people.groups",
				label: "Groups",
				icon: "shield",
				records: () => GROUPS.map((g) => ({
					id: g.id,
					label: g.name,
					icon: "shield",
					meta: `${g.members.length} members`,
					ref: {
						kind: "group",
						id: g.id,
						label: g.name
					}
				})),
				render: () => _$createComponent(Rows, { get items() {
					return GROUPS.map((g) => ({
						id: g.id,
						label: g.name,
						sub: g.about,
						icon: "shield",
						end: `${g.members.length} members`,
						onOpen: () => openGroup(g)
					}));
				} })
			},
			{
				id: "people.grants",
				label: "Grants",
				icon: "key",
				render: () => _$createComponent(Empty, {
					icon: "key",
					title: "No grants",
					get actions() {
						return _$createComponent(Button, {
							variant: "primary",
							icon: "plus",
							get onClick() {
								return say("The playground grants nothing");
							},
							children: "Grant access"
						});
					}
				})
			}
		]
	});
	ui.view({
		id: "group-members",
		for: "group",
		label: "Members",
		icon: "users",
		order: 1,
		render: (p) => {
			const g = () => GROUPS.find((x) => x.id === p.target.id);
			return _$createComponent(Rows, {
				get items() {
					return (g()?.members ?? []).map((m) => ({
						id: m,
						label: PEOPLE.find((x) => x.id === m)?.name ?? m,
						icon: "user"
					}));
				},
				get empty() {
					return _$createComponent(Empty, { title: "No members" });
				}
			});
		}
	});
	ui.view({
		id: "group-settings",
		for: "group",
		label: "Settings",
		icon: "sliders",
		order: 2,
		render: (p) => _$createComponent(Props, { get items() {
			return [{
				label: "Name",
				value: p.target.label ?? p.target.id
			}, {
				label: "About",
				value: GROUPS.find((x) => x.id === p.target.id)?.about ?? ""
			}];
		} })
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
	ui.panel({
		id: "playground.notes",
		label: "Notes",
		icon: "file",
		render: (p) => _$createComponent(Callout, {
			tone: "info",
			title: "A panel",
			get children() {
				return _$memo(() => {
					return !!p.target;
				})() ? `About ${p.target.label ?? p.target.id}.` : "It opens beside the view: at the side in the console, and as a sheet on a phone.";
			}
		})
	});
	ui.command({
		id: "playground.hello",
		label: "Say hello",
		icon: "zap",
		run: say("Hello from the playground")
	});
}
