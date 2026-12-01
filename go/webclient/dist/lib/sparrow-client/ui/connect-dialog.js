import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<span class=sp-auth__issuer>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-auth><div class=sp-form__row><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-dialog__hint> to close`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-form><!><!><!><!><!>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=sp-card><dl class=sp-props>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<dt>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<dd>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<form class=sp-form>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div class=sp-form__row><!><!>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<div class=sp-list><!><!>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<span class=sp-field__help>Hubs you connect to are saved here.`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<div class=sp-list__row><div class=sp-list__text><span class=sp-list__name>This computer </span><span class=sp-list__sub></span></div><div class=sp-list__actions>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<div class=sp-list__row><div class=sp-list__text><span class=sp-list__name> <!></span><span class=sp-list__sub></span></div><div class=sp-list__actions><!><!>`);
/// <reference lib="dom" />
// The connect dialog as a Solid component: paste a sparrow:// string, enter a hub by hand, or pick a saved hub.
import { For, Show, createSignal, onCleanup } from "solid-js";
import { errText } from "./common.js";
import { Badge, Button, Callout, Dialog, Field, IconButton, Kbd, PasswordInput, Segmented, StatusDot, TextArea, TextField } from "./kit/index.js";
import { showDialog } from "./settings-screens.js";
import { forgetHub, hubProfiles, kindLabel } from "./hub-ui.js";
let closeOpen;
/** Opens the connect dialog. Needs ctx.connections. Returns a function that closes it. */
export function openConnect(ctx, opts = {}) {
	if (!ctx.connections) throw new Error("openConnectDialog needs ctx.connections");
	closeOpen?.();
	let close = () => {};
	void showDialog((done) => {
		const [open, setOpen] = createSignal(true);
		close = () => {
			if (!open()) return;
			setOpen(false);
			if (closeOpen === close) closeOpen = undefined;
			done();
		};
		closeOpen = close;
		return _$createComponent(ConnectDialog, {
			ctx,
			get conn() {
				return ctx.connections;
			},
			opts,
			get open() {
				return open();
			},
			onClose: close
		});
	});
	return () => close();
}
function Note(p) {
	return _$createComponent(Show, {
		get when() {
			return p.status;
		},
		children: (s) => _$createComponent(Callout, {
			get tone() {
				return s().tone;
			},
			get children() {
				return s().text;
			}
		})
	});
}
/** The OIDC sign-in block: where the page opens, and a button that signs in and hands back the token. */
function Oidc(p) {
	const signIn = async () => {
		p.onStatus({
			tone: "info",
			text: p.mode === "local" ? "Opening sign-in in this window…" : "Finish signing in in your browser…"
		});
		try {
			const token = await p.conn.signIn(p.url, p.mode, p.meta());
			if (token) {
				p.onStatus({
					tone: "ok",
					text: "Signed in."
				});
				p.onToken(token);
			}
		} catch (e) {
			p.onStatus({
				tone: "danger",
				text: errText(e)
			});
		}
	};
	var _el$ = _tmpl$2();
	var _el$3 = _el$.firstChild;
	var _el$4 = _el$3.firstChild;
	var _el$5 = _el$4.nextSibling;
	_$insert(_el$, _$createComponent(Callout, {
		title: "This hub signs in with OIDC",
		get children() {
			var _el$2 = _tmpl$();
			_$insert(_el$2, () => {
				return p.issuer;
			});
			return _el$2;
		}
	}), _el$3);
	_$insert(_el$3, _$createComponent(Segmented, {
		get value() {
			return p.mode;
		},
		onChange: (v) => p.onMode(v),
		label: "Where to sign in",
		size: "sm",
		options: [{
			value: "system",
			label: "System browser"
		}, {
			value: "local",
			label: "In this window"
		}]
	}), _el$4);
	_$insert(_el$3, _$createComponent(Button, {
		variant: "primary",
		onClick: () => void signIn(),
		children: "Sign in"
	}), _el$5);
	return _el$;
}
function ConnectDialog(p) {
	const [tab, setTab] = createSignal(p.opts.tab ?? "quick");
	const [mode, setMode] = createSignal(p.conn.oidcBrowser ?? "system");
	const [status, setStatus] = createSignal();
	const [, setRefresh] = createSignal(0);
	const profiles = () => hubProfiles(p.conn.profiles);
	/** Runs a connect action and closes once it succeeds; a failure stays in the dialog. */
	const go = async (fn) => {
		setStatus({
			tone: "info",
			text: "Connecting…"
		});
		try {
			await fn();
			p.onClose();
		} catch (e) {
			setStatus({
				tone: "danger",
				text: errText(e)
			});
		}
	};
	const pick = (t) => {
		setStatus(undefined);
		setTab(t);
	};
	// ---------- connection string ----------
	const [raw, setRaw] = createSignal("");
	const [parsed, setParsed] = createSignal();
	const [parseErr, setParseErr] = createSignal("");
	const [issuer, setIssuer] = createSignal("");
	let token = "";
	let seq = 0;
	let timer;
	onCleanup(() => clearTimeout(timer));
	const onRaw = async (v) => {
		setRaw(v);
		const text = v.trim();
		const mine = ++seq;
		setParsed(undefined);
		setParseErr("");
		setIssuer("");
		setStatus(undefined);
		token = "";
		if (!text) return;
		try {
			const got = await p.conn.parse(text);
			if (mine !== seq) return;
			setParsed(got);
			if (got.kind === "connect") {
				clearTimeout(timer);
				timer = setTimeout(async () => {
					try {
						const disc = await p.conn.discoverAuth(got.url);
						if (mine === seq && disc?.oidc?.issuer) setIssuer(disc.oidc.issuer);
					} catch {}
				}, 200);
			}
		} catch (e) {
			if (mine === seq) setParseErr(errText(e));
		}
	};
	const preview = (x) => (x.kind === "connect" ? [
		["Kind", "Direct hub"],
		["URL", x.url],
		["Name", x.name],
		["Auth", x.auth],
		["Root keys", x.rootKeys?.length ? String(x.rootKeys.length) : undefined]
	] : [
		["Kind", "Federated peer"],
		["Peer ID", x.id],
		["URL", x.url],
		["SPKI pin", x.pin ? `${x.pin.slice(0, 16)}…` : undefined]
	]).filter((r) => !!r[1]);
	const connectQuick = () => {
		const x = parsed();
		if (!x) return;
		void go(() => x.kind === "connect" ? p.conn.connectRemote({
			name: x.name ?? "",
			url: x.url,
			token: token || x.token || "",
			rootKey: x.rootKeys?.[0] ?? ""
		}) : p.conn.addPeer({
			id: x.id ?? "",
			url: x.url,
			credential: x.credential ?? "",
			pin: x.pin ?? "",
			webBaseUrl: x.webBaseUrl ?? ""
		}, x.rootKeys?.[0] ?? ""));
	};
	// ---------- manual ----------
	const r = p.conn.remote ?? {};
	const [kind, setKind] = createSignal(p.opts.kind ?? "direct");
	const [m, setM] = createSignal({
		url: r.baseUrl ?? "",
		name: r.name ?? "",
		token: r.token ?? "",
		rootKey: p.conn.rootKey ?? "",
		id: "remote",
		credential: "",
		pin: "",
		webBaseUrl: ""
	});
	const [manualIssuer, setManualIssuer] = createSignal("");
	const set = (k) => (v) => setM({
		...m(),
		[k]: v
	});
	const check = async () => {
		const url = m().url.trim();
		if (!url) return;
		setStatus({
			tone: "info",
			text: "Asking the hub how to sign in…"
		});
		try {
			const disc = await p.conn.discoverAuth(url);
			setStatus({
				tone: "info",
				text: `Sign-in methods: ${(disc.modes ?? []).join(", ") || "none"}`
			});
			setManualIssuer(disc?.oidc?.issuer ?? "");
		} catch (e) {
			setStatus({
				tone: "danger",
				text: errText(e)
			});
		}
	};
	const connectManual = () => {
		const v = m();
		void go(() => kind() === "direct" ? p.conn.connectRemote({
			name: v.name,
			url: v.url,
			token: v.token,
			rootKey: v.rootKey
		}) : p.conn.addPeer({
			id: v.id,
			url: v.url,
			credential: v.credential,
			pin: v.pin,
			webBaseUrl: v.webBaseUrl
		}, v.rootKey));
	};
	// ---------- saved ----------
	const onRemote = () => Boolean(p.ctx.hub?.remote);
	const forget = async (h) => {
		try {
			if (await forgetHub(p.ctx, h)) setRefresh((n) => n + 1);
		} catch (e) {
			setStatus({
				tone: "danger",
				text: errText(e)
			});
		}
	};
	const footer = () => _$memo(() => {
		return _$memo(() => {
			return tab() === "quick";
		})() ? [(() => {
			var _el$6 = _tmpl$3();
			var _el$7 = _el$6.firstChild;
			_$insert(_el$6, _$createComponent(Kbd, { children: "Esc" }), _el$7);
			return _el$6;
		})(), _$createComponent(Button, {
			variant: "primary",
			get disabled() {
				return !parsed();
			},
			onClick: connectQuick,
			children: "Connect"
		})] : _$createComponent(Show, {
			get when() {
				return tab() === "manual";
			},
			get fallback() {
				return _$createComponent(Button, {
					icon: "plus",
					onClick: () => pick("quick"),
					children: "New connection"
				});
			},
			get children() {
				return [_$createComponent(Button, {
					variant: "ghost",
					get onClick() {
						return p.onClose;
					},
					children: "Cancel"
				}), _$createComponent(Button, {
					variant: "primary",
					onClick: connectManual,
					get children() {
						return kind() === "direct" ? "Connect and save" : "Add peer hub";
					}
				})];
			}
		});
	});
	return _$createComponent(Dialog, {
		get open() {
			return p.open;
		},
		get onClose() {
			return p.onClose;
		},
		title: "Connect a hub",
		description: "Paste a connection string, enter a hub’s address, or pick a saved one.",
		size: "lg",
		get footer() {
			return footer();
		},
		get children() {
			var _el$8 = _tmpl$4();
			var _el$9 = _el$8.firstChild;
			var _el$10 = _el$9.nextSibling;
			var _el$11 = _el$10.nextSibling;
			var _el$12 = _el$11.nextSibling;
			var _el$13 = _el$12.nextSibling;
			_$insert(_el$8, _$createComponent(Segmented, {
				get value() {
					return tab();
				},
				onChange: pick,
				label: "How to connect",
				get options() {
					return [
						{
							value: "quick",
							label: "Connection string"
						},
						{
							value: "manual",
							label: "Manual"
						},
						{
							value: "saved",
							label: `Saved (${profiles().length})`
						}
					];
				}
			}), _el$9);
			_$insert(_el$8, (() => {
				var _c$ = _$memo(() => {
					return tab() === "quick";
				});
				return () => {
					return _c$() ? [
						_$createComponent(Field, {
							label: "Connection string",
							for: "sp-connect-uri",
							help: "A sparrow://connect string connects to a hub; a sparrow://peer string federates it into the local hub.",
							get children() {
								return _$createComponent(TextArea, {
									id: "sp-connect-uri",
									get value() {
										return raw();
									},
									onChange: (v) => void onRaw(v),
									rows: 3,
									mono: true,
									get invalid() {
										return !!parseErr();
									},
									placeholder: "sparrow://connect?url=https://hub.example.com&name=Prod&auth=oidc"
								});
							}
						}),
						_$createComponent(Show, {
							get when() {
								return parseErr();
							},
							children: (e) => _$createComponent(Callout, {
								tone: "danger",
								get children() {
									return e();
								}
							})
						}),
						_$createComponent(Show, {
							get when() {
								return parsed();
							},
							children: (x) => (() => {
								var _el$14 = _tmpl$5();
								var _el$15 = _el$14.firstChild;
								_$insert(_el$15, _$createComponent(For, {
									get each() {
										return preview(x());
									},
									children: ([k, v]) => [(() => {
										var _el$16 = _tmpl$6();
										_$insert(_el$16, k);
										return _el$16;
									})(), (() => {
										var _el$17 = _tmpl$7();
										_$insert(_el$17, v);
										return _el$17;
									})()]
								}));
								return _el$14;
							})()
						}),
						_$createComponent(Show, {
							get when() {
								return _$memo(() => {
									return !!issuer();
								})() ? parsed() : undefined;
							},
							children: (x) => _$createComponent(Oidc, {
								get conn() {
									return p.conn;
								},
								get url() {
									return x().url;
								},
								get issuer() {
									return issuer();
								},
								get mode() {
									return mode();
								},
								onMode: setMode,
								meta: () => ({
									name: x().name ?? "",
									rootKey: x().rootKeys?.[0] ?? ""
								}),
								onToken: (t) => token = t,
								onStatus: setStatus
							})
						})
					] : void 0;
				};
			})(), _el$10);
			_$insert(_el$8, (() => {
				var _c$2 = _$memo(() => {
					return tab() === "manual";
				});
				return () => {
					return _c$2() ? [_$createComponent(Show, {
						get when() {
							return p.conn.addPeer;
						},
						get children() {
							return _$createComponent(Segmented, {
								get value() {
									return kind();
								},
								onChange: (v) => setKind(v),
								label: "Kind of hub",
								size: "sm",
								options: [{
									value: "direct",
									label: "Direct hub"
								}, {
									value: "peer",
									label: "Federated peer"
								}]
							});
						}
					}), (() => {
						var _el$18 = _tmpl$8();
						_el$18.addEventListener("submit", (e) => {
							e.preventDefault();
							connectManual();
						});
						_$insert(_el$18, (() => {
							var _c$4 = _$memo(() => {
								return kind() === "direct";
							});
							return () => {
								return _c$4() ? [
									_$createComponent(Field, {
										label: "Hub URL",
										for: "sp-hub-url",
										get children() {
											var _el$19 = _tmpl$9();
											var _el$20 = _el$19.firstChild;
											var _el$21 = _el$20.nextSibling;
											_$insert(_el$19, _$createComponent(TextField, {
												id: "sp-hub-url",
												get value() {
													return m().url;
												},
												get onChange() {
													return set("url");
												},
												placeholder: "https://hub.example.com",
												mono: true
											}), _el$20);
											_$insert(_el$19, _$createComponent(Button, {
												onClick: () => void check(),
												children: "Check sign-in"
											}), _el$21);
											return _el$19;
										}
									}),
									_$createComponent(Field, {
										label: "Name",
										for: "sp-hub-name",
										help: "Optional. Shown in the hub list.",
										get children() {
											return _$createComponent(TextField, {
												id: "sp-hub-name",
												get value() {
													return m().name;
												},
												get onChange() {
													return set("name");
												},
												placeholder: "Production"
											});
										}
									}),
									_$createComponent(Show, {
										get when() {
											return manualIssuer();
										},
										get children() {
											return _$createComponent(Oidc, {
												get conn() {
													return p.conn;
												},
												get url() {
													return m().url.trim();
												},
												get issuer() {
													return manualIssuer();
												},
												get mode() {
													return mode();
												},
												onMode: setMode,
												meta: () => ({
													name: m().name,
													rootKey: m().rootKey
												}),
												get onToken() {
													return set("token");
												},
												onStatus: setStatus
											});
										}
									}),
									_$createComponent(Field, {
										label: "Bearer token",
										for: "sp-hub-token",
										help: "Leave empty when you sign in with OIDC.",
										get children() {
											return _$createComponent(PasswordInput, {
												id: "sp-hub-token",
												get value() {
													return m().token;
												},
												get onChange() {
													return set("token");
												},
												placeholder: "Optional"
											});
										}
									}),
									_$createComponent(Field, {
										label: "Root key",
										for: "sp-hub-key",
										help: "The Ed25519 public key that signs this hub’s web modules.",
										get children() {
											return _$createComponent(TextField, {
												id: "sp-hub-key",
												get value() {
													return m().rootKey;
												},
												get onChange() {
													return set("rootKey");
												},
												placeholder: "64 hex characters",
												mono: true
											});
										}
									})
								] : [
									_$createComponent(Field, {
										label: "Peer ID",
										for: "sp-peer-id",
										get children() {
											return _$createComponent(TextField, {
												id: "sp-peer-id",
												get value() {
													return m().id;
												},
												get onChange() {
													return set("id");
												},
												mono: true
											});
										}
									}),
									_$createComponent(Field, {
										label: "Endpoint",
										for: "sp-peer-url",
										help: "The peer’s WebTransport (https://…/sparrow/wt) or WebSocket URL.",
										get children() {
											return _$createComponent(TextField, {
												id: "sp-peer-url",
												get value() {
													return m().url;
												},
												get onChange() {
													return set("url");
												},
												placeholder: "https://hub.example.com:4433/sparrow/wt",
												mono: true
											});
										}
									}),
									_$createComponent(Field, {
										label: "Link credential",
										for: "sp-peer-cred",
										get children() {
											return _$createComponent(PasswordInput, {
												id: "sp-peer-cred",
												get value() {
													return m().credential;
												},
												get onChange() {
													return set("credential");
												}
											});
										}
									}),
									_$createComponent(Field, {
										label: "SPKI pin",
										for: "sp-peer-pin",
										help: "SHA-256 of the peer certificate’s public key, for self-signed hubs.",
										get children() {
											return _$createComponent(TextField, {
												id: "sp-peer-pin",
												get value() {
													return m().pin;
												},
												get onChange() {
													return set("pin");
												},
												placeholder: "Optional, 64 hex characters",
												mono: true
											});
										}
									}),
									_$createComponent(Field, {
										label: "Web base URL",
										for: "sp-peer-web",
										help: "Lets the local hub proxy the peer’s web modules.",
										get children() {
											return _$createComponent(TextField, {
												id: "sp-peer-web",
												get value() {
													return m().webBaseUrl;
												},
												get onChange() {
													return set("webBaseUrl");
												},
												placeholder: "Optional, https://hub.example.com",
												mono: true
											});
										}
									}),
									_$createComponent(Field, {
										label: "Root key",
										for: "sp-peer-key",
										get children() {
											return _$createComponent(TextField, {
												id: "sp-peer-key",
												get value() {
													return m().rootKey;
												},
												get onChange() {
													return set("rootKey");
												},
												placeholder: "Optional, 64 hex characters",
												mono: true
											});
										}
									})
								];
							};
						})());
						return _el$18;
					})()] : void 0;
				};
			})(), _el$11);
			_$insert(_el$8, (() => {
				var _c$3 = _$memo(() => {
					return tab() === "saved";
				});
				return () => {
					return _c$3() ? [(() => {
						var _el$22 = _tmpl$10();
						var _el$23 = _el$22.firstChild;
						var _el$24 = _el$23.nextSibling;
						_$insert(_el$22, _$createComponent(Show, {
							get when() {
								return p.ctx.local;
							},
							children: (local) => (() => {
								var _el$26 = _tmpl$12();
								var _el$27 = _el$26.firstChild;
								var _el$28 = _el$27.firstChild;
								var _el$30 = _el$28.nextSibling;
								var _el$31 = _el$27.nextSibling;
								_$insert(_el$26, _$createComponent(StatusDot, {
									get tone() {
										return onRemote() ? "neutral" : "ok";
									},
									get label() {
										return onRemote() ? "Not in use" : "In use";
									}
								}), _el$27);
								_$insert(_el$28, _$createComponent(Badge, { children: "embedded" }), null);
								_$insert(_el$30, () => {
									return local().baseUrl ?? "";
								});
								_$insert(_el$31, (() => {
									var _c$5 = _$memo(() => {
										return !!onRemote();
									});
									return () => {
										return _c$5() ? _$createComponent(Button, {
											size: "sm",
											onClick: () => void go(() => p.conn.useLocal()),
											children: "Connect"
										}) : _$createComponent(Badge, {
											tone: "info",
											children: "connected"
										});
									};
								})());
								return _el$26;
							})()
						}), _el$23);
						_$insert(_el$22, _$createComponent(For, {
							get each() {
								return profiles();
							},
							children: (h) => {
								const current = () => onRemote() && h.id === p.conn.activeProfileId;
								var _el$32 = _tmpl$13();
								var _el$33 = _el$32.firstChild;
								var _el$34 = _el$33.firstChild;
								var _el$35 = _el$34.firstChild;
								var _el$36 = _el$35.nextSibling;
								var _el$37 = _el$34.nextSibling;
								var _el$38 = _el$33.nextSibling;
								var _el$39 = _el$38.firstChild;
								var _el$40 = _el$39.nextSibling;
								_$insert(_el$32, _$createComponent(StatusDot, {
									get tone() {
										return current() ? "ok" : "neutral";
									},
									get label() {
										return current() ? "In use" : "Not in use";
									}
								}), _el$33);
								_$insert(_el$34, () => {
									return h.name;
								}, _el$35);
								_$insert(_el$34, _$createComponent(Badge, { get children() {
									return kindLabel(h.kind);
								} }), _el$36);
								_$insert(_el$37, () => {
									return h.baseUrl ?? h.peer?.url ?? "";
								});
								_$insert(_el$38, (() => {
									var _c$6 = _$memo(() => {
										return !!current();
									});
									return () => {
										return _c$6() ? _$createComponent(Badge, {
											tone: "info",
											children: "connected"
										}) : _$createComponent(Button, {
											size: "sm",
											onClick: () => void go(() => p.conn.selectProfile(h.id)),
											children: "Connect"
										});
									};
								})(), _el$39);
								_$insert(_el$38, _$createComponent(IconButton, {
									icon: "trash",
									size: "sm",
									get label() {
										return `Forget ${h.name}`;
									},
									onClick: () => void forget(h)
								}), _el$40);
								return _el$32;
							}
						}), _el$24);
						return _el$22;
					})(), _$createComponent(Show, {
						get when() {
							return profiles().length === 0;
						},
						get children() {
							return _tmpl$11();
						}
					})] : void 0;
				};
			})(), _el$12);
			_$insert(_el$8, _$createComponent(Note, { get status() {
				return status();
			} }), _el$13);
			_$effect(() => tab(), (_v$) => {
				_$setAttribute(_el$8, "data-connect-tab", _v$);
			});
			return _el$8;
		}
	});
}
