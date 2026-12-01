import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<ul class=sp-problems>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<li><span class=sp-mono></span> `);
var _tmpl$3 = /* @__PURE__ */ _$template(`<form class=sp-form><!><!><!><!><div class=sp-checks><!><!></div><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-form__pair><!><!>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span class=sp-mono>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span class="sp-mono sp-muted">`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<span class=sp-actions><!><!><!>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<div class=sp-pad>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div class=sp-view-stack data-screen=access>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<div class=sp-view-stack data-screen=access><!><!>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<p class="sp-pad sp-muted sp-small">view lists a facet, use calls it, manage also changes settings`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<p class="sp-pad sp-muted sp-small">No rules: only the hub’s administrators can use it.`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<p class="sp-pad sp-muted sp-small">a stored value cannot be changed; store a new one and point the node at it`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<form class=sp-inline-form><!><!><!>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<div class=sp-appearance-pad>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<div class=sp-view-stack data-screen=settings><!><!><!><!><!>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<div class="sp-pad sp-form"><!><!>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<p class="sp-pad sp-muted sp-small">web modules signed by these keys may run here; changes apply after a restart`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<div class=sp-list>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class="sp-pad sp-muted sp-small">No keys: no hub can replace this view with its own app.`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<div class=sp-list__row><!><!>`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<div class=sp-savebar><span class=sp-muted>Unsaved changes</span><!><!><!>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<p class="sp-muted sp-small">Settings file: <span class=sp-mono>`);
/// <reference lib="dom" />
// The settings editors as Solid components: the hub's nodes and the node editor, access rules and secrets, and this
// app's settings. The data and the rules (commitConfig, grants, appSettings) stay in settings.ts, framework-free.
import { cbor } from "@aiviarium/sparrow";
import { For, Show, createSignal } from "solid-js";
import { render } from "@solidjs/web";
import { errText } from "./common.js";
import { Actions, Button, Callout, Checkbox, Dialog, Empty, Field, IconButton, PasswordInput, Segmented, Select, SettingRow, State, Switch, Table, TextField, Badge, root, AppearanceSettings } from "./kit/index.js";
import { perfOn, setPerfOn } from "./perf.js";
import { Section, useLoad } from "./hub-screens.js";
import { ConfigProblems, adminReadable, commitConfig, readGrants, withGrants } from "./settings.js";
import { forgetHub, hubProfiles, kindLabel, signOutHub } from "./hub-ui.js";
import { openSignIn } from "./sign-in.js";
const ADMIN = "sparrow.hub.admin";
const LEVELS = [
	"view",
	"use",
	"manage"
];
const NODE_ID = /^[a-z0-9]([a-z0-9-]*[a-z0-9])?(\.[a-z0-9]([a-z0-9-]*[a-z0-9])?)*$/;
const PRINCIPAL = /^(\*|(peer:[a-z0-9.-]+\/)?(user|group|node):[A-Za-z0-9._@-]+)$/;
const FACET_PATTERN = /^(\*|[A-Za-z0-9._/-]+(\.\*)?)$/;
/** What went wrong, with the hub's own list when it refused a change. */
export function Problems(p) {
	return _$createComponent(Show, {
		get when() {
			return _$memo(() => {
				return p.error instanceof ConfigProblems;
			})() ? p.error : undefined;
		},
		get fallback() {
			return _$createComponent(Callout, {
				tone: "danger",
				get children() {
					return errText(p.error);
				}
			});
		},
		children: (e) => _$createComponent(Callout, {
			tone: "danger",
			title: "The hub refused this change",
			get children() {
				var _el$ = _tmpl$();
				_$insert(_el$, _$createComponent(For, {
					get each() {
						return e().problems;
					},
					children: (x) => (() => {
						var _el$2 = _tmpl$2();
						var _el$3 = _el$2.firstChild;
						_$insert(_el$3, () => {
							return x.path.join(" › ");
						});
						_$insert(_el$2, () => {
							return x.message;
						}, null);
						return _el$2;
					})()
				}));
				return _el$;
			}
		})
	});
}
/** Opens a view in a layer of its own until it calls done; resolves with what it gave. */
export function showDialog(view) {
	return new Promise((resolve) => {
		const host = document.createElement("div");
		host.className = "sp-ui";
		document.body.appendChild(host);
		let dispose = () => {};
		const done = (v) => {
			// After the dialog's own close has run, so focus goes back first.
			setTimeout(() => {
				dispose();
				host.remove();
			}, 0);
			resolve(v);
		};
		dispose = render(() => view(done), host);
	});
}
/** The secrets of cfg that a node's link names, by secret, with the node naming it. */
export function secretUsers(cfg) {
	const m = new Map();
	for (const [id, n] of Object.entries(cfg.nodes ?? {})) m.set(n.link.variant === "dial" ? n.link.value.credential : n.link.value, id);
	return m;
}
// ---------- the node editor ----------
/** Opens the node editor. Without id it adds a node. Resolves true when the hub took the change. */
export async function editNode(sess, snap, id) {
	const secrets = await sess.call(ADMIN, "listSecrets", null) ?? [];
	return showDialog((done) => _$createComponent(NodeEditor, {
		sess,
		snap,
		id,
		secrets,
		done
	}));
}
function NodeEditor(p) {
	const cur = p.id ? p.snap.config.nodes[p.id] : undefined;
	const dial0 = cur?.link.variant === "dial" ? cur.link.value : undefined;
	const cred0 = cur ? cur.link.variant === "dial" ? cur.link.value.credential : cur.link.value : "";
	const users = secretUsers(p.snap.config);
	const [open, setOpen] = createSignal(true);
	const [nid, setNid] = createSignal(p.id ?? "");
	const [mode, setMode] = createSignal(dial0 ? "dial" : "credential");
	const [url, setUrl] = createSignal(dial0?.url ?? "");
	const [pin, setPin] = createSignal(dial0 ? cbor.toHex(dial0.pin) : "");
	const [secret, setSecret] = createSignal(cred0);
	const [secretName, setSecretName] = createSignal(p.id && !cred0 ? `${p.id.replace(/\./g, "-")}-link` : "");
	const [named, setNamed] = createSignal(false);
	const [secretValue, setSecretValue] = createSignal("");
	const [peer, setPeer] = createSignal(!!cur?.peer);
	const [enabled, setEnabled] = createSignal(cur?.enabled !== false);
	const [error, setError] = createSignal();
	const [busy, setBusy] = createSignal(false);
	const close = (ok) => {
		setOpen(false);
		p.done(ok);
	};
	const onId = (v) => {
		setNid(v);
		if (!named()) setSecretName(v ? `${v.replace(/\./g, "-")}-link` : "");
	};
	const save = async () => {
		setError(undefined);
		setBusy(true);
		let created = "";
		try {
			const id = nid().trim();
			if (!id) throw new Error("Give the node an ID.");
			if (!NODE_ID.test(id)) throw new Error("Use lowercase letters, digits, dashes and dots, like acme.charts.");
			if (!p.id && p.snap.config.nodes[id]) throw new Error(`There is already a node ${id}.`);
			let name = secret();
			if (!name) {
				name = secretName().trim();
				if (!name || !secretValue()) throw new Error("Name the new secret and give it a value.");
				await p.sess.call(ADMIN, "setSecret", {
					name,
					value: new TextEncoder().encode(secretValue())
				});
				created = name;
			}
			let link;
			if (mode() === "dial") {
				const hex = pin().toLowerCase().replace(/[\s:]/g, "");
				if (!/^[0-9a-f]{64}$/.test(hex)) throw new Error("The certificate pin must be 64 hex characters.");
				link = {
					variant: "dial",
					value: {
						url: url().trim(),
						pin: cbor.fromHex(hex),
						credential: name
					}
				};
			} else {
				link = {
					variant: "credential",
					value: name
				};
			}
			const node = {
				...cur ?? {},
				link
			};
			if (peer()) node.peer = true;
			else delete node.peer;
			if (enabled()) delete node.enabled;
			else node.enabled = false;
			const next = structuredClone(p.snap.config);
			next.nodes = {
				...next.nodes,
				[id]: node
			};
			await commitConfig(p.sess, p.snap, next);
			close(true);
		} catch (e) {
			if (created) await p.sess.call(ADMIN, "deleteSecret", created).catch(() => undefined);
			setError(e);
		} finally {
			setBusy(false);
		}
	};
	const options = () => [...p.secrets.map((s) => {
		const user = users.get(s);
		const taken = !!user && user !== p.id;
		return {
			value: s,
			label: taken ? `${s} (used by ${user})` : s,
			disabled: taken
		};
	})];
	return _$createComponent(Dialog, {
		get open() {
			return open();
		},
		onClose: () => close(false),
		get title() {
			return _$memo(() => {
				return !!p.id;
			})() ? `Edit ${p.id}` : "Add a node";
		},
		description: "The hub reconnects the node with the new settings.",
		size: "md",
		get footer() {
			return [_$createComponent(Button, {
				onClick: () => close(false),
				children: "Cancel"
			}), _$createComponent(Button, {
				variant: "primary",
				get busy() {
					return busy();
				},
				onClick: () => void save(),
				get children() {
					return p.id ? "Save" : "Add node";
				}
			})];
		},
		get children() {
			var _el$5 = _tmpl$3();
			var _el$6 = _el$5.firstChild;
			var _el$7 = _el$6.nextSibling;
			var _el$8 = _el$7.nextSibling;
			var _el$9 = _el$8.nextSibling;
			var _el$10 = _el$9.nextSibling;
			var _el$11 = _el$10.firstChild;
			var _el$12 = _el$11.nextSibling;
			var _el$13 = _el$10.nextSibling;
			_el$5.addEventListener("submit", (e) => {
				e.preventDefault();
				void save();
			});
			_$insert(_el$5, _$createComponent(Field, {
				label: "Node ID",
				for: "sp-node-id",
				get help() {
					return p.id ? "A node keeps its ID. Remove it and add it again to rename it." : "Lowercase letters, digits, dashes and dots. Its facets are listed as <id>/<facet> when it is a hub.";
				},
				get children() {
					return _$createComponent(TextField, {
						id: "sp-node-id",
						get value() {
							return nid();
						},
						onChange: onId,
						get readOnly() {
							return !!p.id;
						},
						placeholder: "acme.charts",
						mono: true,
						autoComplete: "off"
					});
				}
			}), _el$6);
			_$insert(_el$5, _$createComponent(Field, {
				label: "Connection",
				get children() {
					return _$createComponent(Segmented, {
						get value() {
							return mode();
						},
						onChange: (v) => setMode(v),
						label: "Connection",
						options: [{
							value: "credential",
							label: "The node connects to this hub"
						}, {
							value: "dial",
							label: "This hub connects to the node"
						}]
					});
				}
			}), _el$7);
			_$insert(_el$5, (() => {
				var _c$ = _$memo(() => {
					return mode() === "dial";
				});
				return () => {
					return _c$() ? [_$createComponent(Field, {
						label: "Address",
						for: "sp-node-url",
						help: "https:// for WebTransport, wss:// for WebSocket.",
						get children() {
							return _$createComponent(TextField, {
								id: "sp-node-url",
								get value() {
									return url();
								},
								onChange: setUrl,
								placeholder: "https://node.example.com:4450/sparrow/wt",
								mono: true,
								autoComplete: "off"
							});
						}
					}), _$createComponent(Field, {
						label: "Certificate pin",
						for: "sp-node-pin",
						help: "SHA-256 of the node’s public key (SubjectPublicKeyInfo), as the node prints it.",
						get children() {
							return _$createComponent(TextField, {
								id: "sp-node-pin",
								get value() {
									return pin();
								},
								onChange: setPin,
								placeholder: "64 hex characters",
								mono: true,
								autoComplete: "off"
							});
						}
					})] : void 0;
				};
			})(), _el$8);
			_$insert(_el$5, _$createComponent(Field, {
				label: "Credential",
				for: "sp-node-secret",
				get help() {
					return mode() === "dial" ? "What this hub presents to the node when it connects." : "What the node presents when it connects. Give the node the same value.";
				},
				get children() {
					return _$createComponent(Select, {
						id: "sp-node-secret",
						get value() {
							return secret();
						},
						onChange: setSecret,
						get options() {
							return options();
						},
						noneLabel: "New secret…",
						label: "Credential"
					});
				}
			}), _el$9);
			_$insert(_el$5, (() => {
				var _c$2 = _$memo(() => {
					return !secret();
				});
				return () => {
					return _c$2() ? (() => {
						var _el$14 = _tmpl$4();
						var _el$15 = _el$14.firstChild;
						var _el$16 = _el$15.nextSibling;
						_$insert(_el$14, _$createComponent(Field, {
							label: "Secret name",
							for: "sp-node-sname",
							get children() {
								return _$createComponent(TextField, {
									id: "sp-node-sname",
									get value() {
										return secretName();
									},
									onChange: (v) => {
										setNamed(true);
										setSecretName(v);
									},
									placeholder: "acme-charts-link",
									mono: true,
									autoComplete: "off"
								});
							}
						}), _el$15);
						_$insert(_el$14, _$createComponent(Field, {
							label: "Secret value",
							for: "sp-node-svalue",
							get children() {
								return _$createComponent(PasswordInput, {
									id: "sp-node-svalue",
									get value() {
										return secretValue();
									},
									onChange: setSecretValue,
									placeholder: "A long random value"
								});
							}
						}), _el$16);
						return _el$14;
					})() : void 0;
				};
			})(), _el$10);
			_$insert(_el$10, _$createComponent(Checkbox, {
				get checked() {
					return peer();
				},
				onChange: setPeer,
				label: "It is another hub (its facets are brought in)"
			}), _el$11);
			_$insert(_el$10, _$createComponent(Checkbox, {
				get checked() {
					return enabled();
				},
				onChange: setEnabled,
				label: "Enabled"
			}), _el$12);
			_$insert(_el$5, (() => {
				var _c$3 = _$memo(() => {
					return !!error();
				});
				return () => {
					return _c$3() ? _$createComponent(Problems, { get error() {
						return error();
					} }) : void 0;
				};
			})(), _el$13);
			return _el$5;
		}
	});
}
// ---------- the nodes table ----------
/** The hub's nodes, but those in `hidden` (managed elsewhere, such as linked hubs), with their actions. */
export function AdminNodes(p) {
	const [error, setError] = createSignal();
	const rows = () => Object.entries(p.snap.config.nodes ?? {}).filter(([id]) => !p.hidden?.has(id)).sort(([a], [b]) => a.localeCompare(b));
	const run = async (f) => {
		setError(undefined);
		try {
			if (await f() !== false) p.reload();
		} catch (e) {
			setError(e);
		}
	};
	const toggle = (id) => void run(async () => {
		const next = structuredClone(p.snap.config);
		const n = next.nodes[id];
		if (n.enabled === false) delete n.enabled;
		else n.enabled = false;
		await commitConfig(p.sess, p.snap, next);
	});
	const remove = (id) => void run(async () => {
		const ok = await root.overlays.ask("confirm", {
			title: `Remove ${id}?`,
			body: "The hub disconnects it and forgets its settings. Its credential stays stored under Access & secrets.",
			confirm: "Remove node",
			danger: true
		});
		if (!ok) return false;
		const next = structuredClone(p.snap.config);
		delete next.nodes[id];
		await commitConfig(p.sess, p.snap, next);
	});
	const dialOf = (n) => n.link.variant === "dial" ? n.link.value : null;
	const cols = [
		{
			key: "id",
			title: "ID",
			render: ([id]) => (() => {
				var _el$17 = _tmpl$5();
				_$insert(_el$17, id);
				return _el$17;
			})()
		},
		{
			key: "kind",
			title: "Kind",
			render: ([, n]) => _$createComponent(Badge, { get children() {
				return n.peer ? "hub" : "node";
			} })
		},
		{
			key: "conn",
			title: "Connection",
			render: ([, n]) => (() => {
				var _el$18 = _tmpl$6();
				_$insert(_el$18, () => {
					return dialOf(n)?.url ?? "connects in";
				});
				return _el$18;
			})()
		},
		{
			key: "cred",
			title: "Credential",
			render: ([, n]) => (() => {
				var _el$19 = _tmpl$6();
				_$insert(_el$19, () => {
					return dialOf(n)?.credential ?? n.link.value;
				});
				return _el$19;
			})()
		},
		{
			key: "state",
			title: "State",
			render: ([, n]) => _$createComponent(State, {
				get tone() {
					return n.enabled === false ? "neutral" : "ok";
				},
				get children() {
					return n.enabled === false ? "disabled" : "enabled";
				}
			})
		},
		{
			key: "act",
			title: "",
			align: "end",
			render: ([id, n]) => (() => {
				var _el$20 = _tmpl$7();
				var _el$21 = _el$20.firstChild;
				var _el$22 = _el$21.nextSibling;
				var _el$23 = _el$22.nextSibling;
				_$insert(_el$20, _$createComponent(Button, {
					variant: "ghost",
					size: "sm",
					get disabled() {
						return p.snap.state === "pending";
					},
					onClick: () => toggle(id),
					get children() {
						return n.enabled === false ? "Enable" : "Disable";
					}
				}), _el$21);
				_$insert(_el$20, _$createComponent(Button, {
					variant: "ghost",
					size: "sm",
					get disabled() {
						return p.snap.state === "pending";
					},
					onClick: () => void run(() => editNode(p.sess, p.snap, id)),
					children: "Edit"
				}), _el$22);
				_$insert(_el$20, _$createComponent(IconButton, {
					icon: "trash",
					size: "sm",
					label: `Remove ${id}`,
					get disabled() {
						return p.snap.state === "pending";
					},
					onClick: () => remove(id)
				}), _el$23);
				return _el$20;
			})()
		}
	];
	return [
		_$memo(() => {
			return _$memo(() => {
				return p.snap.state === "pending";
			})() ? (() => {
				var _el$24 = _tmpl$8();
				_$insert(_el$24, _$createComponent(Callout, { children: "A change to this hub is waiting to be confirmed. Editing is possible again once it is confirmed or undone." }));
				return _el$24;
			})() : void 0;
		}),
		_$memo(() => {
			return _$memo(() => {
				return !!error();
			})() ? (() => {
				var _el$25 = _tmpl$8();
				_$insert(_el$25, _$createComponent(Problems, { get error() {
					return error();
				} }));
				return _el$25;
			})() : void 0;
		}),
		_$createComponent(Table, {
			label: "Nodes",
			get rows() {
				return rows();
			},
			key: ([id]) => id,
			columns: cols,
			get empty() {
				return _$createComponent(Empty, {
					title: "No nodes",
					children: "Add a node to bring its facets into this hub."
				});
			}
		})
	];
}
/** The access policy (ref.policy) as rules edited in place and saved as a whole, and the hub's secrets. */
export function AccessScreen(props) {
	const [bump, setBump] = createSignal(0);
	const reload = () => setBump((n) => n + 1);
	const view = useLoad({
		get ctx() {
			return props.ctx;
		},
		get version() {
			return (props.version ?? 0) + bump();
		},
		get onLoad() {
			return props.onLoad;
		}
	}, async () => {
		const sess = props.ctx.session;
		const snap = await adminReadable(sess);
		if (!sess || !snap) return null;
		let secrets = [];
		let secretsErr = "";
		try {
			secrets = await sess.call(ADMIN, "listSecrets", null) ?? [];
		} catch (e) {
			secretsErr = errText(e);
		}
		let grants = [];
		let policyErr = "";
		try {
			grants = readGrants(snap.config);
		} catch (e) {
			policyErr = `The stored policy could not be read: ${errText(e)}`;
		}
		return {
			sess,
			snap,
			secrets,
			secretsErr,
			grants,
			policyErr,
			users: secretUsers(snap.config)
		};
	});
	return _$memo(() => {
		return _$memo(() => {
			return !!(view.data() !== undefined || view.error());
		})() ? _$createComponent(Show, {
			get when() {
				return view.data();
			},
			get fallback() {
				var _el$26 = _tmpl$9();
				_$insert(_el$26, _$createComponent(Section, {
					title: "Access",
					get children() {
						return _$createComponent(Show, {
							get when() {
								return view.error();
							},
							get fallback() {
								return _$createComponent(Empty, {
									title: "No access",
									children: "Your account cannot manage this hub."
								});
							},
							children: (e) => _$createComponent(Callout, {
								tone: "danger",
								get children() {
									return e();
								}
							})
						});
					}
				}));
				return _el$26;
			},
			children: (d) => (() => {
				var _el$27 = _tmpl$10();
				var _el$28 = _el$27.firstChild;
				var _el$29 = _el$28.nextSibling;
				_$insert(_el$27, _$createComponent(Rules, {
					get sess() {
						return d().sess;
					},
					get snap() {
						return d().snap;
					},
					get grants() {
						return d().grants;
					},
					get policyErr() {
						return d().policyErr;
					},
					reload
				}), _el$28);
				_$insert(_el$27, _$createComponent(Secrets, {
					get sess() {
						return d().sess;
					},
					get secrets() {
						return d().secrets;
					},
					get error() {
						return d().secretsErr;
					},
					get users() {
						return d().users;
					},
					reload
				}), _el$29);
				return _el$27;
			})()
		}) : null;
	});
}
function Rules(p) {
	let next = 0;
	const row = ([principal, facet, level]) => ({
		key: next++,
		principal: createSignal(principal),
		facet: createSignal(facet),
		level: createSignal(level)
	});
	const toRows = (gs) => gs.map(row);
	const [rows, setRows] = createSignal(toRows(p.grants));
	const [error, setError] = createSignal();
	const [bad, setBad] = createSignal(new Set());
	const [busy, setBusy] = createSignal(false);
	const current = () => rows().map((r) => [
		r.principal[0]().trim(),
		r.facet[0]().trim(),
		r.level[0]()
	]);
	const dirty = () => JSON.stringify(current()) !== JSON.stringify(p.grants);
	const save = async () => {
		const wrong = new Set();
		for (const r of rows()) {
			if (!PRINCIPAL.test(r.principal[0]().trim())) wrong.add(`${r.key}:p`);
			if (!FACET_PATTERN.test(r.facet[0]().trim())) wrong.add(`${r.key}:f`);
		}
		setBad(wrong);
		if (wrong.size) {
			setError(new Error("Who is user:<id>, group:<name>, node:<id> or * for everyone. Facets is a facet name, a prefix like acme.* or * for all."));
			return;
		}
		setError(undefined);
		setBusy(true);
		try {
			await commitConfig(p.sess, p.snap, withGrants(p.snap.config, current()));
			p.reload();
		} catch (e) {
			setError(e);
		} finally {
			setBusy(false);
		}
	};
	const cols = [
		{
			key: "p",
			title: "Who",
			render: (r) => _$createComponent(TextField, {
				get value() {
					return r.principal[0]();
				},
				get onChange() {
					return r.principal[1];
				},
				label: "Who",
				placeholder: "user:alice, group:ops or *",
				get invalid() {
					return bad().has(`${r.key}:p`);
				},
				mono: true,
				autoComplete: "off"
			})
		},
		{
			key: "f",
			title: "Facets",
			render: (r) => _$createComponent(TextField, {
				get value() {
					return r.facet[0]();
				},
				get onChange() {
					return r.facet[1];
				},
				label: "Facets",
				placeholder: "*, acme.charts or acme.*",
				get invalid() {
					return bad().has(`${r.key}:f`);
				},
				mono: true,
				autoComplete: "off"
			})
		},
		{
			key: "l",
			title: "Level",
			render: (r) => _$createComponent(Select, {
				get value() {
					return r.level[0]();
				},
				onChange: (v) => r.level[1](v),
				label: "Level",
				get options() {
					return LEVELS.map((l) => ({ value: l }));
				}
			})
		},
		{
			key: "x",
			title: "",
			align: "end",
			render: (r) => _$createComponent(IconButton, {
				icon: "trash",
				size: "sm",
				label: "Remove rule",
				onClick: () => setRows(rows().filter((x) => x.key !== r.key))
			})
		}
	];
	return _$createComponent(Section, {
		title: "Access",
		get end() {
			return [_$createComponent(Button, {
				variant: "ghost",
				size: "sm",
				icon: "plus",
				onClick: () => setRows([...rows(), row([
					"",
					"*",
					"use"
				])]),
				children: "Add rule"
			}), _$memo(() => {
				return _$memo(() => {
					return !!dirty();
				})() ? [_$createComponent(Button, {
					variant: "ghost",
					size: "sm",
					onClick: () => setRows(toRows(p.grants)),
					children: "Discard"
				}), _$createComponent(Button, {
					variant: "primary",
					size: "sm",
					get busy() {
						return busy();
					},
					onClick: () => void save(),
					children: "Save changes"
				})] : void 0;
			})];
		},
		get children() {
			return [
				_tmpl$11(),
				_$createComponent(Show, {
					get when() {
						return p.policyErr;
					},
					get children() {
						var _el$31 = _tmpl$8();
						_$insert(_el$31, _$createComponent(Callout, {
							tone: "danger",
							get children() {
								return p.policyErr;
							}
						}));
						return _el$31;
					}
				}),
				_$createComponent(Show, {
					get when() {
						return error();
					},
					children: (e) => (() => {
						var _el$32 = _tmpl$8();
						_$insert(_el$32, _$createComponent(Problems, { get error() {
							return e();
						} }));
						return _el$32;
					})()
				}),
				_$createComponent(Table, {
					label: "Access rules",
					get rows() {
						return rows();
					},
					key: (r) => String(r.key),
					columns: cols,
					phone: "table",
					get empty() {
						return _tmpl$12();
					}
				})
			];
		}
	});
}
function Secrets(p) {
	const [name, setName] = createSignal("");
	const [value, setValue] = createSignal("");
	const [error, setError] = createSignal(p.error);
	const store = async (ev) => {
		ev.preventDefault();
		const n = name().trim();
		if (!n || !value()) return;
		try {
			await p.sess.call(ADMIN, "setSecret", {
				name: n,
				value: new TextEncoder().encode(value())
			});
			p.reload();
		} catch (e) {
			setError(e.code === "already_exists" ? `A secret named ${n} is already stored. Stored values cannot be changed: store a new name and point the node at it.` : errText(e));
		}
	};
	const del = async (n) => {
		try {
			await p.sess.call(ADMIN, "deleteSecret", n);
			p.reload();
		} catch (e) {
			setError(errText(e));
		}
	};
	return _$createComponent(Section, {
		title: "Secrets",
		get count() {
			return p.secrets.length;
		},
		get children() {
			return [
				_tmpl$13(),
				_$createComponent(Show, {
					get when() {
						return error();
					},
					children: (e) => (() => {
						var _el$39 = _tmpl$8();
						_$insert(_el$39, _$createComponent(Callout, {
							tone: "danger",
							get children() {
								return e();
							}
						}));
						return _el$39;
					})()
				}),
				(() => {
					var _el$35 = _tmpl$14();
					var _el$36 = _el$35.firstChild;
					var _el$37 = _el$36.nextSibling;
					var _el$38 = _el$37.nextSibling;
					_el$35.addEventListener("submit", (e) => void store(e));
					_$insert(_el$35, _$createComponent(TextField, {
						label: "Name",
						get value() {
							return name();
						},
						onChange: setName,
						placeholder: "Name, e.g. peer-eu",
						mono: true,
						autoComplete: "off"
					}), _el$36);
					_$insert(_el$35, _$createComponent(PasswordInput, {
						label: "Value",
						get value() {
							return value();
						},
						onChange: setValue,
						placeholder: "Value"
					}), _el$37);
					_$insert(_el$35, _$createComponent(Button, {
						variant: "primary",
						type: "submit",
						children: "Store secret"
					}), _el$38);
					return _el$35;
				})(),
				_$createComponent(Table, {
					label: "Secrets",
					get rows() {
						return p.secrets;
					},
					key: (s) => s,
					columns: [
						{
							key: "name",
							title: "Name",
							render: (s) => (() => {
								var _el$40 = _tmpl$5();
								_$insert(_el$40, s);
								return _el$40;
							})()
						},
						{
							key: "used",
							title: "Used by",
							render: (s) => (() => {
								var _el$41 = _tmpl$6();
								_$insert(_el$41, () => {
									return p.users.get(s) ?? "–";
								});
								return _el$41;
							})()
						},
						{
							key: "x",
							title: "",
							align: "end",
							render: (s) => _$createComponent(IconButton, {
								icon: "trash",
								size: "sm",
								get label() {
									return p.users.has(s) ? `${s} is in use` : `Delete ${s}`;
								},
								get disabled() {
									return p.users.has(s);
								},
								onClick: () => void del(s)
							})
						}
					],
					get empty() {
						return _$createComponent(Empty, {
							title: "No secrets",
							children: "Credentials for nodes and linked hubs live here. Values can be stored but never read back."
						});
					}
				})
			];
		}
	});
}
// ---------- this app's settings ----------
let loads = 0;
/** Settings of this app: the hubs, display, sign-in and publisher keys. Sign-in and keys save together. */
export function AppSettingsScreen(props) {
	const [bump, setBump] = createSignal(0);
	const view = useLoad({
		get ctx() {
			return props.ctx;
		},
		get version() {
			return (props.version ?? 0) + bump();
		},
		get onLoad() {
			return props.onLoad;
		}
	}, async () => {
		const conn = props.ctx.connections;
		return {
			conn,
			n: ++loads
		};
	});
	const [perf, setPerf] = createSignal(perfOn());
	var _el$42 = _tmpl$16();
	var _el$43 = _el$42.firstChild;
	var _el$44 = _el$43.nextSibling;
	var _el$45 = _el$44.nextSibling;
	var _el$47 = _el$45.nextSibling;
	var _el$48 = _el$47.nextSibling;
	_$insert(_el$42, _$createComponent(Show, {
		get when() {
			return _$memo(() => {
				return !!props.ctx.connections;
			})() ? view.data() : undefined;
		},
		keyed: true,
		children: (_d) => _$createComponent(HubsSection, {
			get ctx() {
				return props.ctx;
			},
			reload: () => setBump((n) => n + 1)
		})
	}), _el$43);
	_$insert(_el$42, (() => {
		var _c$4 = _$memo(() => {
			return !!props.ctx.appSettingsView;
		});
		return () => {
			return _c$4() ? _$createComponent(Callout, {
				get actions() {
					return _$createComponent(Button, {
						size: "sm",
						onClick: () => props.ctx.appSettingsView?.(),
						children: "Open there"
					});
				},
				get children() {
					return [
						"These settings are also in ",
						_$memo(() => {
							return props.ctx.hub?.name ?? "the hub";
						}),
						"'s Settings, under This app, next to the hub's own."
					];
				}
			}) : void 0;
		};
	})(), _el$44);
	_$insert(_el$42, (() => {
		var _c$5 = _$memo(() => {
			return !!props.ctx.connections?.updateSettings;
		});
		return () => {
			return _c$5() ? _$createComponent(Section, {
				title: "Display",
				get children() {
					return _$createComponent(SettingRow, {
						label: "Show performance",
						for: "sp-perf-toggle",
						description: "Frames per second, the longest frame, the round trip to the hub and the transport, under the Sparrow title.",
						get children() {
							return _$createComponent(Switch, {
								id: "sp-perf-toggle",
								get checked() {
									return perf();
								},
								onChange: (v) => {
									setPerf(v);
									setPerfOn(v);
								}
							});
						}
					});
				}
			}) : void 0;
		};
	})(), _el$45);
	_$insert(_el$42, _$createComponent(Section, {
		title: "Appearance",
		get children() {
			var _el$46 = _tmpl$15();
			_$insert(_el$46, _$createComponent(AppearanceSettings, {}));
			return _el$46;
		}
	}), _el$47);
	_$insert(_el$42, _$createComponent(Show, {
		get when() {
			return _$memo(() => {
				return !!view.data()?.conn?.updateSettings;
			})() ? view.data() : undefined;
		},
		keyed: true,
		children: (_d) => _$createComponent(ConnectionSettings, {
			get ctx() {
				return props.ctx;
			},
			reload: () => setBump((n) => n + 1)
		})
	}), _el$48);
	return _el$42;
}
/**
* The one place hubs are switched, added and removed (spec/ui.md 5.12): this computer's hub and the saved ones. The
* shells point here when a hub can't be reached or none is linked.
*/
function HubsSection(p) {
	const conn = p.ctx.connections;
	const [error, setError] = createSignal("");
	const remote = () => !!p.ctx.hub?.remote;
	const rows = () => [...p.ctx.local ? [{
		id: "\0local",
		name: "This computer",
		addr: p.ctx.local.baseUrl ?? "",
		how: "embedded",
		current: !remote()
	}] : [], ...hubProfiles(conn.profiles).map((h) => ({
		id: h.id,
		name: h.name,
		addr: h.baseUrl ?? h.peer?.url ?? "",
		how: h.signedIn === false ? "signed out" : kindLabel(h.kind),
		current: h.id === conn.activeProfileId && (remote() || h.kind !== "direct"),
		hub: h
	}))];
	const attempt = async (f) => {
		setError("");
		try {
			await f();
			p.reload();
		} catch (e) {
			setError(errText(e));
		}
	};
	const use = (r) => {
		const h = r.hub;
		if (!h) return void attempt(() => conn.useLocal());
		// A hub saved without a sign-in goes through the sign-in flow instead of failing.
		if (h.signedIn === false && h.baseUrl) openSignIn(p.ctx, { hub: {
			url: h.baseUrl,
			name: h.name
		} });
		else void attempt(() => conn.selectProfile(h.id));
	};
	const rename = (h) => void root.overlays.ask("prompt", {
		title: "Rename hub",
		body: "Only you see this name.",
		field: {
			key: "name",
			kind: "text",
			title: "Name",
			required: true,
			default: h.name
		},
		confirm: "Rename"
	}).then((name) => {
		const n = typeof name === "string" ? name.trim() : "";
		if (n) void attempt(() => conn.renameProfile(h.id, n));
	});
	const actions = (r) => [
		...r.current ? [] : [{
			label: r.hub?.signedIn === false ? "Sign in" : "Switch",
			icon: "arrow-right",
			run: () => use(r)
		}],
		...r.hub && conn.renameProfile ? [{
			label: "Rename",
			icon: "pencil",
			run: () => rename(r.hub)
		}] : [],
		...r.hub && r.current && r.hub.signedIn !== false && conn.signOut ? [{
			label: "Sign out",
			icon: "logout",
			run: () => void attempt(() => signOutHub(p.ctx, r.hub.id))
		}] : [],
		...r.hub ? [{
			label: "Forget",
			icon: "trash",
			danger: true,
			run: () => void forgetHub(p.ctx, r.hub).then((ok) => ok && p.reload())
		}] : []
	];
	const cols = [
		{
			key: "name",
			title: "Hub",
			render: (r) => r.current ? _$createComponent(State, {
				get tone() {
					return p.ctx.status === "connected" ? "ok" : "danger";
				},
				get children() {
					return r.name;
				}
			}) : r.name
		},
		{
			key: "addr",
			title: "Address",
			render: (r) => (() => {
				var _el$49 = _tmpl$6();
				_$insert(_el$49, () => {
					return r.addr;
				});
				return _el$49;
			})()
		},
		{
			key: "how",
			title: "Route",
			render: (r) => _$createComponent(Badge, { get children() {
				return r.how;
			} })
		},
		{
			key: "x",
			title: "",
			align: "end",
			render: (r) => _$createComponent(Actions, {
				get items() {
					return actions(r);
				},
				max: 1,
				get label() {
					return `${r.name} actions`;
				}
			})
		}
	];
	return _$createComponent(Section, {
		title: "Hubs",
		get end() {
			return _$createComponent(Button, {
				variant: "primary",
				size: "sm",
				icon: "plus",
				onClick: () => openSignIn(p.ctx),
				children: "Add a hub"
			});
		},
		get children() {
			return [_$createComponent(Show, {
				get when() {
					return error();
				},
				children: (e) => _$createComponent(Callout, {
					tone: "danger",
					get children() {
						return e();
					}
				})
			}), _$createComponent(Table, {
				label: "Hubs",
				get rows() {
					return rows();
				},
				key: (r) => r.id,
				columns: cols,
				onOpen: (r) => !r.current && use(r),
				get empty() {
					return _$createComponent(Empty, {
						title: "No hubs yet",
						get actions() {
							return _$createComponent(Button, {
								variant: "primary",
								icon: "plus",
								onClick: () => openSignIn(p.ctx),
								children: "Add a hub"
							});
						},
						children: "Hubs you sign in to are kept here."
					});
				}
			})];
		}
	});
}
function ConnectionSettings(p) {
	const conn = p.ctx.connections;
	const browser0 = conn.oidcBrowser ?? "system";
	const port0 = conn.oidcCallbackPort ? String(conn.oidcCallbackPort) : "";
	const keys0 = [...conn.rootKeys ?? []];
	let next = 0;
	const [mode, setMode] = createSignal(browser0);
	const [port, setPort] = createSignal(port0);
	// Each key's text is a signal of its own, so typing does not draw its row again.
	const keyRow = (k) => ({
		key: next++,
		value: createSignal(k)
	});
	const [keys, setKeys] = createSignal(keys0.map(keyRow));
	const [error, setError] = createSignal("");
	const [badPort, setBadPort] = createSignal(false);
	const [badKeys, setBadKeys] = createSignal(new Set());
	const state = () => JSON.stringify([
		mode(),
		port().trim(),
		keys().map((k) => k.value[0]().trim().toLowerCase())
	]);
	const original = JSON.stringify([
		browser0,
		port0,
		keys0.map((k) => k.trim().toLowerCase())
	]);
	const save = async () => {
		setError("");
		const text = port().trim();
		const num = text ? Number(text) : 0;
		const portBad = !Number.isInteger(num) || num < 0 || num > 65535 || num > 0 && num < 1024;
		const wrong = new Set(keys().filter((k) => k.value[0]().trim() && !/^[0-9a-fA-F]{64}$/.test(k.value[0]().trim())).map((k) => k.key));
		setBadPort(portBad);
		setBadKeys(wrong);
		if (portBad) return setError("The callback port must be empty or between 1024 and 65535.");
		if (wrong.size) return setError("A publisher key is 64 hex characters.");
		try {
			await conn.updateSettings({
				oidcBrowser: mode(),
				oidcCallbackPort: num,
				rootKeys: keys().map((k) => k.value[0]().trim().toLowerCase()).filter(Boolean)
			});
			p.reload();
		} catch (e) {
			setError(errText(e));
		}
	};
	return [
		_$createComponent(Section, {
			title: "Sign-in",
			get children() {
				var _el$50 = _tmpl$17();
				var _el$51 = _el$50.firstChild;
				var _el$52 = _el$51.nextSibling;
				_$insert(_el$50, _$createComponent(Field, {
					label: "Open sign-in pages",
					help: "Your browser may already be signed in. In this window, press Ctrl+Alt+Shift+R to give up on a sign-in.",
					get children() {
						return _$createComponent(Segmented, {
							get value() {
								return mode();
							},
							onChange: (v) => setMode(v),
							label: "Open sign-in pages",
							options: [{
								value: "system",
								label: "In my browser"
							}, {
								value: "local",
								label: "In this window"
							}]
						});
					}
				}), _el$51);
				_$insert(_el$50, _$createComponent(Field, {
					label: "Callback port",
					for: "sp-callback-port",
					help: "Where the identity provider sends you back to. Leave empty to use any free port; set one only if the provider needs a fixed address.",
					get children() {
						return _$createComponent(TextField, {
							id: "sp-callback-port",
							get value() {
								return port();
							},
							onChange: setPort,
							placeholder: "any",
							mono: true,
							get invalid() {
								return badPort();
							}
						});
					}
				}), _el$52);
				return _el$50;
			}
		}),
		_$createComponent(Section, {
			title: "Trusted publishers",
			get count() {
				return keys().length;
			},
			get end() {
				return _$createComponent(Button, {
					variant: "ghost",
					size: "sm",
					icon: "plus",
					onClick: () => setKeys([...keys(), keyRow("")]),
					children: "Add key"
				});
			},
			get children() {
				return [_tmpl$18(), (() => {
					var _el$54 = _tmpl$19();
					_$insert(_el$54, _$createComponent(For, {
						get each() {
							return keys();
						},
						get fallback() {
							return _tmpl$20();
						},
						children: (k) => (() => {
							var _el$56 = _tmpl$21();
							var _el$57 = _el$56.firstChild;
							var _el$58 = _el$57.nextSibling;
							_$insert(_el$56, _$createComponent(TextField, {
								get value() {
									return k.value[0]();
								},
								get onChange() {
									return k.value[1];
								},
								label: "Publisher key",
								placeholder: "64 hex characters",
								mono: true,
								get invalid() {
									return badKeys().has(k.key);
								},
								autoComplete: "off"
							}), _el$57);
							_$insert(_el$56, _$createComponent(IconButton, {
								icon: "trash",
								size: "sm",
								label: "Remove key",
								onClick: () => setKeys(keys().filter((x) => x.key !== k.key))
							}), _el$58);
							return _el$56;
						})()
					}));
					return _el$54;
				})()];
			}
		}),
		_$memo(() => {
			return _$memo(() => {
				return !!(state() !== original || error());
			})() ? (() => {
				var _el$59 = _tmpl$22();
				var _el$60 = _el$59.firstChild;
				var _el$61 = _el$60.nextSibling;
				var _el$62 = _el$61.nextSibling;
				var _el$63 = _el$62.nextSibling;
				_$insert(_el$59, (() => {
					var _c$6 = _$memo(() => {
						return !!error();
					});
					return () => {
						return _c$6() ? _$createComponent(Callout, {
							tone: "danger",
							get children() {
								return error();
							}
						}) : void 0;
					};
				})(), _el$61);
				_$insert(_el$59, _$createComponent(Button, {
					size: "sm",
					onClick: () => p.reload(),
					children: "Discard"
				}), _el$62);
				_$insert(_el$59, _$createComponent(Button, {
					variant: "primary",
					size: "sm",
					onClick: () => void save(),
					children: "Save"
				}), _el$63);
				return _el$59;
			})() : void 0;
		}),
		_$memo(() => {
			return _$memo(() => {
				return !!conn.configPath;
			})() ? (() => {
				var _el$64 = _tmpl$23();
				var _el$65 = _el$64.firstChild;
				var _el$66 = _el$65.nextSibling;
				_$insert(_el$66, () => {
					return conn.configPath;
				});
				return _el$64;
			})() : void 0;
		})
	];
}
