import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<section class=sp-section><div class=sp-section__head><h2 class=sp-section__title></h2><div class=sp-section__end>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<span class=sp-count>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=sp-card>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-mono>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span class="sp-mono sp-muted">`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span class=sp-tag>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<span class=sp-faint>–`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<div class=sp-chips>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<span class=sp-muted>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<dl class=sp-props>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-view-stack data-screen=overview><div class=sp-stats><!><!><!><!></div><!><!><!>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<dt>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<dd>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<b>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<span class=sp-actions><!><!><!>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<div>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<div class=sp-view-stack data-screen=nodes><!><!><!><!>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<form class=sp-inline-form><!><!><!>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class=sp-view-stack data-screen=secrets>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<div class=sp-pad>`);
/// <reference lib="dom" />
// The hub's own screens as Solid components: overview, nodes and linked hubs, and secrets. Each loads what it
// shows from the HubContext when it mounts and again when `version` changes, keeping what it showed meanwhile, so
// a refresh does not empty the screen or lose its scroll position.
import { cbor } from "@aiviarium/sparrow";
import { For, Show, createComponent, createEffect, createSignal, onCleanup } from "solid-js";
import { render } from "@solidjs/web";
import { errText } from "./common.js";
import { Badge, Button, Callout, Empty, Stat, State, Table, TextField, PasswordInput, root, copyText } from "./kit/index.js";
import { editNode, renderAdminNodes } from "./settings.js";
import { openSignIn } from "./sign-in.js";
import { annotationText, forgetHub, hasAdminAccess, openConnectDialog, signOutHub } from "./hub-ui.js";
/** Loads with `load` now and whenever `version` changes; the last result stays while the next one loads. */
export function useLoad(props, load) {
	const [data, setData] = createSignal(undefined);
	const [error, setError] = createSignal("");
	let seq = 0;
	let live = true;
	onCleanup(() => live = false);
	const run = () => {
		const n = ++seq;
		load().then((v) => {
			if (!live || n !== seq) return;
			setData({ v });
			setError("");
			props.onLoad?.();
		}, (e) => {
			if (!live || n !== seq) return;
			setError(errText(e));
			props.onLoad?.();
		});
	};
	createEffect(() => props.version, () => run());
	return {
		data: () => data()?.v,
		error,
		reload: run
	};
}
/** A titled block with a count and actions at its end, around a card. */
export function Section(p) {
	var _el$ = _tmpl$();
	var _el$2 = _el$.firstChild;
	var _el$3 = _el$2.firstChild;
	var _el$4 = _el$3.nextSibling;
	_$insert(_el$3, () => {
		return p.title;
	});
	_$insert(_el$2, (() => {
		var _c$ = _$memo(() => {
			return p.count != null;
		});
		return () => {
			return _c$() ? (() => {
				var _el$5 = _tmpl$2();
				_$insert(_el$5, () => {
					return p.count;
				});
				return _el$5;
			})() : void 0;
		};
	})(), _el$4);
	_$insert(_el$4, () => {
		return p.end;
	});
	_$insert(_el$, (() => {
		var _c$2 = _$memo(() => {
			return p.card !== false;
		});
		return () => {
			return _c$2() ? (() => {
				var _el$6 = _tmpl$3();
				_$insert(_el$6, () => {
					return p.children;
				});
				return _el$6;
			})() : p.children;
		};
	})(), null);
	return _el$;
}
const statusTone = (s) => s === "connected" ? "ok" : s === "connecting" ? "warn" : "danger";
/** Runs an action that may fail, and shows why in a toast. */
async function attempt(f) {
	try {
		await f();
		return true;
	} catch (e) {
		root.overlays.toast({
			title: errText(e),
			tone: "danger"
		});
		return false;
	}
}
/** Status, connection details, the hub's facets and the web modules the hull loaded. */
export function OverviewScreen(props) {
	const view = useLoad(props, async () => {
		const ctx = props.ctx;
		const sess = ctx.session;
		let desktopInfo = "";
		if (sess?.peerFacet("desktop")) {
			try {
				desktopInfo = annotationText(await sess.call("desktop", "info", null));
			} catch (e) {
				desktopInfo = errText(e);
			}
		}
		// sparrow.interfaces: interface hash -> [name, version], so an implements claim reads as what it is.
		const ifaceNames = new Map();
		const named = sess?.peerSchema?.annotations?.["sparrow.interfaces"];
		if (named instanceof Map) {
			for (const [k, v] of named) {
				if (k instanceof Uint8Array && Array.isArray(v) && typeof v[0] === "string") ifaceNames.set(cbor.toHex(k), typeof v[1] === "string" && v[1] ? `${v[0]}@${v[1]}` : v[0]);
			}
		}
		const facets = (sess?.peerSchema?.facets ?? []).map((f) => {
			const impl = f.implements ? cbor.toHex(f.implements) : "";
			return {
				name: f.name,
				version: f.version ?? "",
				impl,
				implName: ifaceNames.get(impl),
				anns: Object.entries(f.annotations ?? {}).map(([k, v]) => `${k}=${annotationText(v)}`)
			};
		});
		const mods = [...(ctx.modules?.loaded ?? []).map((m) => ({
			id: m.id,
			version: m.version,
			ok: true,
			details: m.facet
		})), ...(ctx.modules?.errors ?? []).map((e) => ({
			id: e.id,
			version: e.version,
			ok: false,
			details: e.reason ?? errText(e.error)
		}))];
		const remote = Boolean(ctx.hub?.remote);
		const conn = ctx.connections;
		return {
			error: ctx.error,
			status: ctx.status,
			transport: ctx.transport,
			facets,
			mods,
			loaded: ctx.modules?.loaded.length ?? 0,
			rejected: ctx.modules?.errors.length ?? 0,
			remote,
			conn,
			active: conn?.profiles?.find((p) => p.id === conn.activeProfileId),
			props: [
				["Hub", remote ? ctx.hub?.url : ctx.local ? "Local embedded hub" : ctx.hub?.url],
				["Endpoint", ctx.endpoint || ctx.hub?.url],
				["Principal", ctx.hub?.principal],
				["Name", ctx.hub?.user?.name],
				["Local WebTransport", ctx.local?.webtransport],
				["Local WebSocket", ctx.local?.websocket],
				["desktop.info()", desktopInfo],
				["Config file", ctx.configPath]
			].filter((x) => !!x[1])
		};
	});
	const facetCols = [
		{
			key: "name",
			title: "Facet",
			render: (f) => (() => {
				var _el$7 = _tmpl$4();
				_$insert(_el$7, () => {
					return f.name;
				});
				return _el$7;
			})()
		},
		{
			key: "version",
			title: "Version",
			render: (f) => (() => {
				var _el$8 = _tmpl$5();
				_$insert(_el$8, () => {
					return f.version;
				});
				return _el$8;
			})()
		},
		{
			key: "impl",
			title: "Implements",
			render: (f) => f.impl ? (() => {
				var _el$9 = _tmpl$6();
				_$insert(_el$9, () => {
					return f.implName ?? f.impl.slice(0, 16);
				});
				_$effect(() => {
					return {
						e: !f.implName,
						t: f.impl
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _el$9.classList.toggle("sp-mono", e);
					t !== _p$?.t && _$setAttribute(_el$9, "title", t);
				});
				return _el$9;
			})() : _tmpl$7()
		},
		{
			key: "anns",
			title: "Annotations",
			render: (f) => (() => {
				var _el$11 = _tmpl$8();
				_$insert(_el$11, _$createComponent(For, {
					get each() {
						return f.anns;
					},
					get fallback() {
						return _tmpl$7();
					},
					children: (t) => (() => {
						var _el$13 = _tmpl$6();
						_$setAttribute(_el$13, "title", t);
						_$insert(_el$13, t);
						return _el$13;
					})()
				}));
				return _el$11;
			})()
		}
	];
	const modCols = [
		{
			key: "id",
			title: "Module",
			render: (m) => (() => {
				var _el$14 = _tmpl$4();
				_$insert(_el$14, () => {
					return m.id;
				});
				return _el$14;
			})()
		},
		{
			key: "version",
			title: "Version",
			render: (m) => (() => {
				var _el$15 = _tmpl$5();
				_$insert(_el$15, () => {
					return m.version;
				});
				return _el$15;
			})()
		},
		{
			key: "state",
			title: "State",
			render: (m) => _$createComponent(Badge, {
				get tone() {
					return m.ok ? "ok" : "danger";
				},
				get children() {
					return m.ok ? "loaded" : "rejected";
				}
			})
		},
		{
			key: "details",
			title: "Details",
			render: (m) => (() => {
				var _el$16 = _tmpl$9();
				_$insert(_el$16, () => {
					return m.details;
				});
				_$effect(() => !m.ok, (_v$) => {
					_el$16.classList.toggle("sp-mono", _v$);
				});
				return _el$16;
			})()
		}
	];
	return _$createComponent(Show, {
		get when() {
			return view.data();
		},
		get fallback() {
			return _$createComponent(Show, {
				get when() {
					return view.error();
				},
				children: (e) => _$createComponent(Callout, {
					tone: "danger",
					get children() {
						return e();
					}
				})
			});
		},
		children: (d) => (() => {
			var _el$17 = _tmpl$11();
			var _el$18 = _el$17.firstChild;
			var _el$19 = _el$18.firstChild;
			var _el$20 = _el$19.nextSibling;
			var _el$21 = _el$20.nextSibling;
			var _el$22 = _el$21.nextSibling;
			var _el$24 = _el$18.nextSibling;
			var _el$25 = _el$24.nextSibling;
			var _el$26 = _el$25.nextSibling;
			_$insert(_el$17, _$createComponent(Show, {
				get when() {
					return d().error;
				},
				children: (e) => _$createComponent(Callout, {
					tone: "danger",
					get children() {
						return ["Could not connect: ", _$memo(() => {
							return e();
						})];
					}
				})
			}), _el$18);
			_$insert(_el$18, _$createComponent(Stat, {
				label: "Status",
				get value() {
					return _$createComponent(State, {
						get tone() {
							return statusTone(d().status);
						},
						get children() {
							return d().status;
						}
					});
				}
			}), _el$19);
			_$insert(_el$18, _$createComponent(Stat, {
				label: "Transport",
				get value() {
					return d().transport;
				}
			}), _el$20);
			_$insert(_el$18, _$createComponent(Stat, {
				label: "Facets",
				get value() {
					return d().facets.length;
				}
			}), _el$21);
			_$insert(_el$18, _$createComponent(Stat, {
				label: "Web modules",
				get value() {
					return [_$memo(() => {
						return d().loaded;
					}), _$memo(() => {
						return _$memo(() => {
							return !!d().rejected;
						})() ? [" ", _$createComponent(Badge, {
							tone: "danger",
							get children() {
								return [_$memo(() => {
									return d().rejected;
								}), " rejected"];
							}
						})] : void 0;
					})];
				}
			}), _el$22);
			_$insert(_el$17, _$createComponent(Section, {
				title: "Connection",
				get end() {
					return _$createComponent(Show, {
						get when() {
							return d().conn;
						},
						children: (conn) => [
							_$createComponent(Button, {
								variant: "ghost",
								size: "sm",
								icon: "copy",
								onClick: () => void attempt(async () => copyText(await conn().connectionString(), "Connection string copied")),
								children: "Copy connection string"
							}),
							_$memo(() => {
								return _$memo(() => {
									return !!(d().remote && d().active && conn().signOut);
								})() ? _$createComponent(Button, {
									variant: "ghost",
									size: "sm",
									icon: "logout",
									onClick: () => void attempt(() => signOutHub(props.ctx)),
									children: "Sign out"
								}) : void 0;
							}),
							_$memo(() => {
								return _$memo(() => {
									return !!(d().remote && d().active);
								})() ? _$createComponent(Button, {
									variant: "ghost",
									size: "sm",
									icon: "trash",
									onClick: () => void attempt(() => forgetHub(props.ctx, d().active)),
									children: "Forget hub"
								}) : void 0;
							}),
							_$memo(() => {
								return _$memo(() => {
									return !!d().remote;
								})() ? _$createComponent(Button, {
									size: "sm",
									icon: "home",
									onClick: () => void attempt(() => conn().useLocal()),
									children: "Back to local hub"
								}) : void 0;
							})
						]
					});
				},
				get children() {
					var _el$23 = _tmpl$10();
					_$insert(_el$23, _$createComponent(For, {
						get each() {
							return d().props;
						},
						children: ([k, v]) => [(() => {
							var _el$27 = _tmpl$12();
							_$insert(_el$27, k);
							return _el$27;
						})(), (() => {
							var _el$28 = _tmpl$13();
							_$insert(_el$28, v);
							return _el$28;
						})()]
					}));
					return _el$23;
				}
			}), _el$24);
			_$insert(_el$17, _$createComponent(Section, {
				title: "Facets",
				get count() {
					return d().facets.length;
				},
				get children() {
					return _$createComponent(Table, {
						label: "Facets",
						get rows() {
							return d().facets;
						},
						key: (f) => f.name,
						columns: facetCols,
						get empty() {
							return _$createComponent(Empty, {
								title: "No facets yet",
								children: "Facets show up here once the hub publishes its schema."
							});
						}
					});
				}
			}), _el$25);
			_$insert(_el$17, _$createComponent(Section, {
				title: "Web modules",
				get count() {
					return d().mods.length;
				},
				get children() {
					return _$createComponent(Table, {
						label: "Web modules",
						get rows() {
							return d().mods;
						},
						key: (m) => `${m.ok ? "ok" : "no"}:${m.id}`,
						columns: modCols,
						get empty() {
							return _$createComponent(Empty, {
								title: "No app shell",
								children: "This hub publishes no signed web modules for the trusted root keys. When one does, its shell takes over this window."
							});
						}
					});
				}
			}), _el$26);
			return _el$17;
		})()
	});
}
// ---------- nodes and linked hubs ----------
let draws = 0;
/** A user link's state, in words: how it reaches the hub when connected, the reason when it is not. */
export function LinkState(p) {
	const s = () => {
		const h = p.hub;
		if (h.signedIn === false || h.link?.state === "signed-out") return {
			tone: "warn",
			text: "signed out",
			title: h.link?.error
		};
		switch (h.link?.state) {
			case "connected": return {
				tone: "ok",
				text: h.link.transport ? `linked over ${h.link.transport}` : "linked"
			};
			case "connecting": return {
				tone: "neutral",
				text: "connecting"
			};
			case "offline": return {
				tone: "danger",
				text: "cannot reach it",
				title: h.link.error
			};
		}
		return {
			tone: "neutral",
			text: "not running"
		};
	};
	var _el$29 = _tmpl$14();
	_$insert(_el$29, _$createComponent(State, {
		get tone() {
			return s().tone;
		},
		get children() {
			return s().text;
		}
	}));
	_$effect(() => s().title ?? "", (_v$) => {
		_$setAttribute(_el$29, "title", _v$);
	});
	return _el$29;
}
/**
* The hubs linked into this computer's hub, to manage: those linked as the signed-in person (user links) and those
* linked with a peer invite. Linking one opens the sign-in flow on the "through this computer" route.
*/
export function LinkedHubs(p) {
	const conn = () => p.ctx.connections;
	const rows = () => [...conn().profiles.filter((h) => h.kind === "user-link").map((h) => ({
		id: `u:${h.id}`,
		name: h.name || h.baseUrl || h.id,
		url: h.baseUrl ?? "",
		how: "As you",
		hub: h
	})), ...(conn().peers ?? []).map((h) => ({
		id: `p:${h.id}`,
		name: h.id,
		url: h.url,
		how: "Peer invite"
	}))];
	const act = async (f) => {
		if (await attempt(f)) p.reload();
	};
	const remove = (r) => void act(async () => {
		const ok = r.hub ? await root.overlays.ask("confirm", {
			title: `Remove ${r.name}?`,
			body: "Its apps leave this computer and you are signed out of it. Link it again to bring them back.",
			confirm: "Remove",
			danger: true
		}) : await root.overlays.ask("confirm", {
			title: `Remove ${r.name}?`,
			body: "The link ends and its apps leave this computer. You need its invite to add it again.",
			confirm: "Remove",
			danger: true
		});
		if (!ok) return;
		if (r.hub) await conn().deleteProfile(r.hub.id);
		else await conn().removePeer(r.name);
	});
	const cols = [
		{
			key: "name",
			title: "Hub",
			render: (r) => (() => {
				var _el$30 = _tmpl$15();
				_$insert(_el$30, () => {
					return r.name;
				});
				return _el$30;
			})()
		},
		{
			key: "url",
			title: "Address",
			render: (r) => (() => {
				var _el$31 = _tmpl$5();
				_$insert(_el$31, () => {
					return r.url;
				});
				return _el$31;
			})()
		},
		{
			key: "how",
			title: "Linked",
			render: (r) => (() => {
				var _el$32 = _tmpl$9();
				_$insert(_el$32, () => {
					return r.how;
				});
				return _el$32;
			})()
		},
		{
			key: "state",
			title: "State",
			render: (r) => r.hub ? _$createComponent(LinkState, { get hub() {
				return r.hub;
			} }) : _$createComponent(State, {
				tone: "ok",
				children: "linked"
			})
		},
		{
			key: "act",
			title: "",
			align: "end",
			render: (r) => (() => {
				var _el$33 = _tmpl$16();
				var _el$34 = _el$33.firstChild;
				var _el$35 = _el$34.nextSibling;
				var _el$36 = _el$35.nextSibling;
				_$insert(_el$33, (() => {
					var _c$3 = _$memo(() => {
						return r.hub?.signedIn === false;
					});
					return () => {
						return _c$3() ? _$createComponent(Button, {
							variant: "ghost",
							size: "sm",
							icon: "link",
							onClick: () => r.hub?.baseUrl && openSignIn(p.ctx, {
								hub: {
									url: r.hub.baseUrl,
									name: r.hub.name
								},
								route: "local"
							}),
							children: "Sign in"
						}) : void 0;
					};
				})(), _el$34);
				_$insert(_el$33, (() => {
					var _c$4 = _$memo(() => {
						return !!(r.hub && r.hub.signedIn !== false && conn().signOut);
					});
					return () => {
						return _c$4() ? _$createComponent(Button, {
							variant: "ghost",
							size: "sm",
							icon: "logout",
							onClick: () => void act(() => conn().signOut(r.hub.id)),
							children: "Sign out"
						}) : void 0;
					};
				})(), _el$35);
				_$insert(_el$33, _$createComponent(Button, {
					variant: "ghost",
					size: "sm",
					icon: "trash",
					onClick: () => remove(r),
					children: "Remove"
				}), _el$36);
				return _el$33;
			})()
		}
	];
	return _$createComponent(Section, {
		title: "Linked hubs",
		get count() {
			return rows().length;
		},
		get end() {
			return [_$memo(() => {
				return _$memo(() => {
					return !!conn().addPeer;
				})() ? _$createComponent(Button, {
					variant: "ghost",
					size: "sm",
					onClick: () => openConnectDialog(p.ctx, {
						tab: "manual",
						kind: "peer"
					}),
					children: "With a peer invite"
				}) : void 0;
			}), _$createComponent(Button, {
				variant: "primary",
				size: "sm",
				icon: "plus",
				onClick: () => openSignIn(p.ctx, { route: "local" }),
				children: "Link a hub"
			})];
		},
		get children() {
			return _$createComponent(Table, {
				label: "Linked hubs",
				get rows() {
					return rows();
				},
				key: (r) => r.id,
				columns: cols,
				get empty() {
					return _$createComponent(Empty, {
						title: "No linked hubs",
						children: "Link a hub to use its apps from this computer, next to the ones here. You sign in to it as yourself."
					});
				}
			});
		}
	});
}
/** A string-template view drawn into a div of its own, again whenever `version` changes. */
function Drawn(p) {
	let el;
	createEffect(() => p.version, () => {
		if (el) void p.draw(el).catch((e) => el.textContent = errText(e));
	});
	var _el$37 = _tmpl$17();
	var _ref$ = el;
	typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
		return _ref$;
	}, _el$37) : el = _el$37;
	return _el$37;
}
/**
* The hub's nodes from sparrow.hub.admin, editable: add, edit, enable, disable and remove. On this computer's hub
* the hubs linked into it come first. Without admin access it lists only those, when the context has connections.
*/
export function NodesScreen(props) {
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
		const ctx = props.ctx;
		const sess = ctx.session;
		const conn = ctx.connections;
		let snap = null;
		let loadErr = "";
		if (await hasAdminAccess(sess)) {
			try {
				snap = await sess.call("sparrow.hub.admin", "get", null);
			} catch (e) {
				loadErr = errText(e);
			}
		}
		const peersHere = !!conn && !ctx.hub?.remote;
		// A linked hub is a node of this hub too, but one the app runs: it is managed under Linked hubs, not here.
		const linked = new Set(peersHere ? [...conn.profiles.filter((p) => p.kind === "user-link" && p.linkId).map((p) => p.linkId), ...(conn.peers ?? []).map((p) => p.id)] : []);
		const shown = snap ? Object.keys(snap.config.nodes ?? {}).filter((id) => !linked.has(id)).length : 0;
		return {
			snap,
			loadErr,
			peersHere,
			linked,
			shown,
			n: ++draws
		};
	});
	const reload = () => setBump((n) => n + 1);
	return _$createComponent(Show, {
		get when() {
			return view.data();
		},
		get fallback() {
			return _$createComponent(Show, {
				get when() {
					return view.error();
				},
				children: (e) => _$createComponent(Callout, {
					tone: "danger",
					get children() {
						return e();
					}
				})
			});
		},
		children: (d) => (() => {
			var _el$38 = _tmpl$18();
			var _el$39 = _el$38.firstChild;
			var _el$40 = _el$39.nextSibling;
			var _el$41 = _el$40.nextSibling;
			var _el$42 = _el$41.nextSibling;
			_$insert(_el$38, _$createComponent(Show, {
				get when() {
					return d().loadErr;
				},
				children: (e) => _$createComponent(Callout, {
					tone: "danger",
					get children() {
						return e();
					}
				})
			}), _el$39);
			_$insert(_el$38, (() => {
				var _c$5 = _$memo(() => {
					return !!d().peersHere;
				});
				return () => {
					return _c$5() ? _$createComponent(LinkedHubs, {
						get ctx() {
							return props.ctx;
						},
						reload
					}) : void 0;
				};
			})(), _el$40);
			_$insert(_el$38, (() => {
				var _c$6 = _$memo(() => {
					return !!(d().snap && props.ctx.session);
				});
				return () => {
					return _c$6() ? _$createComponent(Section, {
						title: "Nodes",
						get count() {
							return d().shown;
						},
						get end() {
							return _$createComponent(Button, {
								size: "sm",
								icon: "plus",
								get disabled() {
									return d().snap.state === "pending";
								},
								onClick: () => void editNode(props.ctx.session, d().snap).then((ok) => ok && reload()),
								children: "Add node"
							});
						},
						get children() {
							return _$createComponent(Drawn, {
								get version() {
									return d().n;
								},
								draw: (el) => renderAdminNodes(el, props.ctx.session, d().snap, async () => void reload(), d().linked)
							});
						}
					}) : void 0;
				};
			})(), _el$41);
			_$insert(_el$38, (() => {
				var _c$7 = _$memo(() => {
					return !!(!d().snap && !d().peersHere && !d().loadErr);
				});
				return () => {
					return _c$7() ? _$createComponent(Section, {
						title: "Nodes",
						get children() {
							return _$createComponent(Empty, {
								title: "No access",
								children: "Your account cannot manage this hub."
							});
						}
					}) : void 0;
				};
			})(), _el$42);
			return _el$38;
		})()
	});
}
// ---------- secrets ----------
/** The secrets stored on the hub, from sparrow.hub.admin. Values are write-only. */
export function SecretsScreen(props) {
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
		const sess = props.ctx.session;
		if (!sess) throw new Error("not connected");
		return await sess.call("sparrow.hub.admin", "listSecrets", null) ?? [];
	});
	const [name, setName] = createSignal("");
	const [value, setValue] = createSignal("");
	const reload = () => setBump((n) => n + 1);
	const save = async (ev) => {
		ev.preventDefault();
		const n = name().trim();
		if (!n || !value()) return;
		if (await attempt(() => props.ctx.session.call("sparrow.hub.admin", "setSecret", {
			name: n,
			value: new TextEncoder().encode(value())
		}))) {
			setName("");
			setValue("");
			reload();
		}
	};
	const del = (n) => void attempt(() => props.ctx.session.call("sparrow.hub.admin", "deleteSecret", n)).then((ok) => ok && reload());
	var _el$43 = _tmpl$20();
	_$insert(_el$43, _$createComponent(Section, {
		title: "Secrets",
		get count() {
			return view.data()?.length ?? null;
		},
		get children() {
			return [
				_$createComponent(Show, {
					get when() {
						return view.error();
					},
					children: (e) => (() => {
						var _el$48 = _tmpl$21();
						_$insert(_el$48, _$createComponent(Callout, {
							tone: "danger",
							get children() {
								return e();
							}
						}));
						return _el$48;
					})()
				}),
				(() => {
					var _el$44 = _tmpl$19();
					var _el$45 = _el$44.firstChild;
					var _el$46 = _el$45.nextSibling;
					var _el$47 = _el$46.nextSibling;
					_el$44.addEventListener("submit", (e) => void save(e));
					_$insert(_el$44, _$createComponent(TextField, {
						label: "Name",
						get value() {
							return name();
						},
						onChange: setName,
						placeholder: "Name, e.g. peer-eu",
						mono: true,
						autoComplete: "off"
					}), _el$45);
					_$insert(_el$44, _$createComponent(PasswordInput, {
						label: "Value",
						get value() {
							return value();
						},
						onChange: setValue,
						placeholder: "Value"
					}), _el$46);
					_$insert(_el$44, _$createComponent(Button, {
						variant: "primary",
						type: "submit",
						children: "Set secret"
					}), _el$47);
					return _el$44;
				})(),
				_$createComponent(Table, {
					label: "Secrets",
					get rows() {
						return view.data() ?? [];
					},
					key: (s) => s,
					columns: [{
						key: "name",
						title: "Name",
						render: (s) => (() => {
							var _el$49 = _tmpl$4();
							_$insert(_el$49, s);
							return _el$49;
						})()
					}, {
						key: "act",
						title: "",
						align: "end",
						render: (s) => _$createComponent(Button, {
							variant: "ghost",
							size: "sm",
							icon: "trash",
							onClick: () => del(s),
							children: "Delete"
						})
					}],
					get empty() {
						return _$createComponent(Empty, {
							title: "No secrets",
							children: "Link credentials for peers and nodes live here."
						});
					}
				})
			];
		}
	}));
	return _el$43;
}
/** A screen still drawn with string templates (the settings editors, until they are ported), as a component. */
export function drawnScreen(draw) {
	return (props) => {
		let el;
		createEffect(() => props.version, () => {
			if (el) void draw(el, props.ctx).then(() => props.onLoad?.(), (e) => {
				el.textContent = errText(e);
				props.onLoad?.();
			});
		});
		var _el$50 = _tmpl$17();
		var _ref$2 = el;
		typeof _ref$2 === "function" || Array.isArray(_ref$2) ? _$ref(() => {
			return _ref$2;
		}, _el$50) : el = _el$50;
		return _el$50;
	};
}
// ---------- mounting into an element ----------
const mounted = new WeakMap();
/** Takes down a screen mountScreen drew into the element. */
export function unmountScreen(el) {
	mounted.get(el)?.dispose();
	mounted.delete(el);
}
/**
* Draws a screen into `el`, for code that mounts views into its own DOM. Drawing the same screen into the same
* element again loads it again in place. Resolves once it has loaded.
*/
export function mountScreen(el, view, ctx) {
	if (!el.closest(".sp-ui")) el.classList.add("sp-ui");
	return new Promise((resolve) => {
		const cur = mounted.get(el);
		if (cur && cur.view === view) {
			cur.wait.push(resolve);
			cur.bump();
			return;
		}
		cur?.dispose();
		el.textContent = "";
		const wait = [resolve];
		let setVersion;
		const dispose = render(() => {
			const [version, set] = createSignal(0);
			setVersion = set;
			return createComponent(view, {
				ctx,
				get version() {
					return version();
				},
				onLoad: () => wait.splice(0).forEach((f) => f())
			});
		}, el);
		mounted.set(el, {
			view,
			bump: () => setVersion((n) => n + 1),
			dispose,
			wait
		});
	});
}
