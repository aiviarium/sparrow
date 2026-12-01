import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=sp-immersive__hub><span class=sp-immersive__avatar aria-hidden=true></span><span class=sp-immersive__hub-text><span class=sp-immersive__hub-name>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<span class=sp-immersive__hub-host>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<details class=sp-immersive__details><summary>Show details</summary><pre>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-immersive__card>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<img class=sp-immersive__mark alt>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<form class=sp-immersive__form novalidate><!><!><!>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<div class=sp-immersive__recent><div class=sp-immersive__label>Recent`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<div class=sp-immersive__error role=alert><strong></strong> `);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div class=sp-immersive__recent-row><button type=button class=sp-immersive__recent-item><span class="sp-immersive__avatar sp-immersive__avatar--sm"aria-hidden=true></span><span class=sp-immersive__hub-text><span class=sp-immersive__hub-name></span><span class=sp-immersive__hub-host><!><!></span></span></button><span class=sp-immersive__forget>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<button type=button class=sp-link>Continue without a key`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-immersive__error role=alert>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<button type=button class=sp-link>Skip for now`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<button type=button class=sp-link>Advanced setup`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<div class=sp-immersive__card><div class=sp-immersive__check>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<div class=sp-signin aria-live=polite>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<img class=sp-immersive__brand alt=Sparrow>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<div class=sp-immersive__actions><button type=button class=sp-link>Sign in inside Sparrow instead</button><!>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<p class=sp-immersive__fine>Signing in with `);
var _tmpl$19 = /* @__PURE__ */ _$template(`<button type=button class=sp-link>I have an access key`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class=sp-immersive__trust><div class=sp-immersive__label>Publisher</div><div class=sp-immersive__hub-name></div><div class=sp-immersive__label>Key fingerprint</div><code class=sp-immersive__fingerprint data-fingerprint>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<div class=sp-immersive__actions><button type=button class=sp-link>Continue without its apps`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<div class=sp-immersive__pulse><img alt>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<div class=sp-immersive__actions><button type=button class=sp-link>Cancel`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<div class=sp-immersive__choices><button type=button class=sp-immersive__choice><span class=sp-immersive__choice-title>Through this computer </span><span class=sp-immersive__choice-text>Your computer’s own hub links to <!>, so its apps sit next to your local ones, local programs can use them, and they keep their last copy when you’re offline.</span></button><button type=button class=sp-immersive__choice><span class=sp-immersive__choice-title>Directly</span><span class=sp-immersive__choice-text>This window works with <!> on its own.`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<div class=sp-immersive__actions>`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<div class=sp-immersive__alert>`);
/// <reference lib="dom" />
// The sign-in flow's drawing: each step of sign-in.ts as a page of a full-window flow (sparrow.flow@1). The steps
// and what the buttons do live in createSignInFlow; this only draws the step it is given.
import { For, Match, Show, Switch, createSignal, onSettled } from "solid-js";
import { BRAND } from "./common.js";
import { Badge, Button, Flow, Icon, IconButton, PasswordInput, Spinner, TextField } from "./kit/index.js";
import { showDialog } from "./settings-screens.js";
import { forgetHub, hubProfiles, openConnectDialog } from "./hub-ui.js";
import { createSignInFlow, hostOf } from "./sign-in.js";
let closeOpen;
/** Opens the flow over the whole window. Returns a function that closes it. */
export function openSignInView(ctx, opts) {
	closeOpen?.();
	let flow;
	void showDialog((done) => {
		const [open, setOpen] = createSignal(true);
		const [step, setStep] = createSignal({ kind: "address" });
		const leave = () => {
			if (!open()) return;
			setOpen(false);
			if (closeOpen === flow.close) closeOpen = undefined;
			done();
		};
		flow = createSignInFlow(ctx.connections, opts, {
			onStep: setStep,
			onClose: leave
		});
		closeOpen = flow.close;
		queueMicrotask(() => flow.start());
		return _$createComponent(SignIn, {
			ctx,
			opts,
			flow,
			get step() {
				return step();
			},
			get open() {
				return open();
			}
		});
	});
	return () => flow.close();
}
function HubTile(p) {
	var _el$ = _tmpl$();
	var _el$2 = _el$.firstChild;
	var _el$3 = _el$2.nextSibling;
	var _el$4 = _el$3.firstChild;
	_$insert(_el$2, () => {
		return p.target.name.trim().charAt(0).toUpperCase() || "?";
	});
	_$insert(_el$4, () => {
		return p.target.name;
	});
	_$insert(_el$3, (() => {
		var _c$ = _$memo(() => {
			return !!(p.target.host && p.target.host !== p.target.name);
		});
		return () => {
			return _c$() ? (() => {
				var _el$5 = _tmpl$2();
				_$insert(_el$5, () => {
					return p.target.host;
				});
				return _el$5;
			})() : void 0;
		};
	})(), null);
	return _el$;
}
function Details(p) {
	return _$memo(() => {
		return _$memo(() => {
			return !!(p.error.detail && p.error.detail !== p.error.title);
		})() ? (() => {
			var _el$6 = _tmpl$3();
			var _el$7 = _el$6.firstChild;
			var _el$8 = _el$7.nextSibling;
			_$insert(_el$8, () => {
				return p.error.detail;
			});
			return _el$6;
		})() : void 0;
	});
}
/** Focuses the step's field, else its main button, when the step shows. */
function Focus(p) {
	let el;
	onSettled(() => queueMicrotask(() => (el.querySelector("input") ?? el.querySelector(".sp-btn--primary") ?? el.querySelector("button"))?.focus()));
	var _el$9 = _tmpl$4();
	var _ref$ = el;
	typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
		return _ref$;
	}, _el$9) : el = _el$9;
	_$insert(_el$9, () => {
		return p.children;
	});
	return _el$9;
}
function Address(p) {
	const [value, setValue] = createSignal(p.step.value ?? "");
	const [ver, bump] = createSignal(0);
	const recent = () => (ver(), hubProfiles(p.ctx.connections.profiles));
	const submit = (e) => {
		e.preventDefault();
		if (value().trim()) p.flow.begin(value());
	};
	return _$createComponent(Focus, { get children() {
		return [
			(() => {
				var _el$10 = _tmpl$5();
				_$effect(() => BRAND.icon, (_v$) => {
					_$setAttribute(_el$10, "src", _v$);
				});
				return _el$10;
			})(),
			(() => {
				var _el$11 = _tmpl$6();
				var _el$12 = _el$11.firstChild;
				var _el$13 = _el$12.nextSibling;
				var _el$14 = _el$13.nextSibling;
				_el$11.addEventListener("submit", submit);
				_$insert(_el$11, _$createComponent(TextField, {
					get value() {
						return value();
					},
					onChange: setValue,
					label: "Invite link or address",
					placeholder: "Invite link or address, e.g. hub.example.com",
					get invalid() {
						return !!p.step.error;
					},
					autoComplete: "off"
				}), _el$12);
				_$insert(_el$11, _$createComponent(Show, {
					get when() {
						return p.step.error;
					},
					children: (err) => (() => {
						var _el$17 = _tmpl$8();
						var _el$18 = _el$17.firstChild;
						_$insert(_el$18, () => {
							return err().title;
						});
						_$insert(_el$17, () => {
							return err().text;
						}, null);
						return _el$17;
					})()
				}), _el$13);
				_$insert(_el$11, _$createComponent(Button, {
					variant: "primary",
					type: "submit",
					children: "Continue"
				}), _el$14);
				return _el$11;
			})(),
			_$createComponent(Show, {
				get when() {
					return recent().length;
				},
				get children() {
					var _el$15 = _tmpl$7();
					_$insert(_el$15, _$createComponent(For, {
						get each() {
							return recent();
						},
						children: (h) => (() => {
							var _el$20 = _tmpl$9();
							var _el$21 = _el$20.firstChild;
							var _el$22 = _el$21.firstChild;
							var _el$23 = _el$22.nextSibling;
							var _el$24 = _el$23.firstChild;
							var _el$25 = _el$24.nextSibling;
							var _el$26 = _el$25.firstChild;
							var _el$27 = _el$26.nextSibling;
							var _el$28 = _el$21.nextSibling;
							_el$21._$$click = () => p.flow.openSaved(h);
							_$insert(_el$22, () => {
								return (h.name || "?").charAt(0).toUpperCase();
							});
							_$insert(_el$24, () => {
								return h.name;
							});
							_$insert(_el$25, () => {
								return hostOf(h.baseUrl ?? h.peer?.url ?? "");
							}, _el$26);
							_$insert(_el$25, () => {
								return h.signedIn === false ? " · signed out" : "";
							}, _el$27);
							_$insert(_el$28, _$createComponent(IconButton, {
								icon: "x",
								size: "sm",
								get label() {
									return `Forget ${h.name}`;
								},
								onClick: () => void forgetHub(p.ctx, h).then((ok) => ok && bump((n) => n + 1))
							}));
							return _el$20;
						})()
					}), null);
					return _el$15;
				}
			})
		];
	} });
}
function Key(p) {
	const [key, setKey] = createSignal("");
	return _$createComponent(Focus, { get children() {
		return [
			_$createComponent(HubTile, { get target() {
				return p.step.target;
			} }),
			(() => {
				var _el$29 = _tmpl$6();
				var _el$30 = _el$29.firstChild;
				var _el$31 = _el$30.nextSibling;
				var _el$32 = _el$31.nextSibling;
				_el$29.addEventListener("submit", (e) => {
					e.preventDefault();
					p.flow.useKey(p.step.target, key().trim());
				});
				_$insert(_el$29, _$createComponent(PasswordInput, {
					get value() {
						return key();
					},
					onChange: setKey,
					label: "Access key",
					placeholder: "Access key",
					get invalid() {
						return !!p.step.error;
					}
				}), _el$30);
				_$insert(_el$29, _$createComponent(Show, {
					get when() {
						return p.step.error;
					},
					children: (e) => (() => {
						var _el$34 = _tmpl$11();
						_$insert(_el$34, e);
						return _el$34;
					})()
				}), _el$31);
				_$insert(_el$29, _$createComponent(Button, {
					variant: "primary",
					type: "submit",
					children: "Continue"
				}), _el$32);
				return _el$29;
			})(),
			(() => {
				var _el$33 = _tmpl$10();
				_el$33._$$click = () => p.flow.withoutKey(p.step.target);
				return _el$33;
			})()
		];
	} });
}
/** What each step says at its top. */
function words(step, opts) {
	const expired = (t) => opts.reason === "expired" && t.url === opts.hub?.url;
	switch (step.kind) {
		case "address": return {
			heading: "Connect to your workspace",
			text: "Paste the invite link or the address you got from your team."
		};
		case "busy": return {
			heading: step.title,
			text: step.text
		};
		case "signin": return expired(step.target) ? {
			heading: "Your session has ended",
			text: "Sign in again to pick up where you left off."
		} : {
			heading: `Sign in to ${step.target.name}`,
			text: "You’ll sign in with your organisation’s account. Your browser opens for it."
		};
		case "trust": return {
			heading: `Trust apps from ${step.publisher}?`,
			text: `${step.target.name} runs apps signed by this publisher. Sparrow trusts them for this hub only.`
		};
		case "key": return {
			heading: "Enter your access key",
			text: `Whoever runs ${step.target.name} can give you one.`
		};
		case "waiting": return {
			heading: "Finish signing in in your browser",
			text: `We opened a browser window for ${step.target.name}. When you’re done there, come back here. Sparrow carries on by itself.`
		};
		case "route": return {
			heading: "How should Sparrow connect?",
			text: "You can change this later by connecting again."
		};
		case "link": return {
			heading: "Link this hub to your computer?",
			text: "Its apps and services become available here next to your own. You can remove it again at any time."
		};
		case "done": return {
			heading: "You’re connected",
			text: `${step.name} is ready.`
		};
		case "error": return {
			heading: step.error.title,
			text: step.error.text
		};
	}
}
const BACK = new Set([
	"signin",
	"key",
	"trust",
	"route",
	"link"
]);
function SignIn(p) {
	const conn = p.ctx.connections;
	const w = () => words(p.step, p.opts);
	const canBack = () => BACK.has(p.step.kind) || p.step.kind === "error" && !!p.step.back;
	const footer = () => _$memo(() => {
		return _$memo(() => {
			return p.step.kind === "address";
		})() ? [_$createComponent(Show, {
			get when() {
				return !p.opts.required;
			},
			get children() {
				var _el$35 = _tmpl$12();
				_el$35._$$click = () => p.flow.close();
				return _el$35;
			}
		}), (() => {
			var _el$36 = _tmpl$13();
			var _el$37 = _el$36.firstChild;
			_el$36._$$click = () => {
				p.flow.close();
				openConnectDialog(p.ctx);
			};
			_$insert(_el$36, _$createComponent(Icon, {
				name: "sliders",
				size: "sm"
			}), _el$37);
			return _el$36;
		})()] : void 0;
	});
	return _$createComponent(Flow, {
		get open() {
			return p.open;
		},
		onClose: () => p.flow.close(),
		get required() {
			return p.opts.required;
		},
		closeLabel: "Close",
		get title() {
			var _el$42 = _tmpl$16();
			_$effect(() => BRAND.lockup, (_v$) => {
				_$setAttribute(_el$42, "src", _v$);
			});
			return _el$42;
		},
		get heading() {
			return w().heading;
		},
		get description() {
			return w().text;
		},
		size: "sm",
		get onBack() {
			return canBack() ? () => p.flow.back() : undefined;
		},
		get footer() {
			return footer();
		},
		get children() {
			var _el$38 = _tmpl$15();
			_$insert(_el$38, _$createComponent(Switch, { get children() {
				return [
					_$createComponent(Match, {
						get when() {
							return _$memo(() => {
								return p.step.kind === "address";
							})() && p.step;
						},
						keyed: true,
						children: (s) => _$createComponent(Address, {
							get ctx() {
								return p.ctx;
							},
							get flow() {
								return p.flow;
							},
							step: s
						})
					}),
					_$createComponent(Match, {
						get when() {
							return p.step.kind === "busy";
						},
						get children() {
							var _el$39 = _tmpl$4();
							_$insert(_el$39, _$createComponent(Spinner, { get label() {
								return w().heading;
							} }));
							return _el$39;
						}
					}),
					_$createComponent(Match, {
						get when() {
							return _$memo(() => {
								return p.step.kind === "signin";
							})() && p.step;
						},
						keyed: true,
						children: (s) => _$createComponent(Focus, { get children() {
							return [
								_$createComponent(HubTile, { get target() {
									return s.target;
								} }),
								(() => {
									var _el$43 = _tmpl$17();
									var _el$44 = _el$43.firstChild;
									var _el$45 = _el$44.nextSibling;
									_$insert(_el$43, _$createComponent(Button, {
										variant: "primary",
										icon: "external",
										onClick: () => p.flow.signIn(s.target, "system"),
										children: "Continue in browser"
									}), _el$44);
									_el$44._$$click = () => p.flow.signIn(s.target, "local");
									_$insert(_el$43, (() => {
										var _c$2 = _$memo(() => {
											return !!s.keyAllowed;
										});
										return () => {
											return _c$2() ? (() => {
												var _el$48 = _tmpl$19();
												_el$48._$$click = () => p.flow.askKey(s.target);
												return _el$48;
											})() : void 0;
										};
									})(), _el$45);
									return _el$43;
								})(),
								(() => {
									var _el$46 = _tmpl$18();
									_$insert(_el$46, () => {
										return hostOf(s.issuer);
									}, null);
									return _el$46;
								})()
							];
						} })
					}),
					_$createComponent(Match, {
						get when() {
							return _$memo(() => {
								return p.step.kind === "trust";
							})() && p.step;
						},
						keyed: true,
						children: (s) => _$createComponent(Focus, { get children() {
							return [
								_$createComponent(HubTile, { get target() {
									return s.target;
								} }),
								(() => {
									var _el$49 = _tmpl$20();
									var _el$50 = _el$49.firstChild;
									var _el$51 = _el$50.nextSibling;
									var _el$52 = _el$51.nextSibling;
									var _el$53 = _el$52.nextSibling;
									_$insert(_el$51, () => {
										return s.publisher;
									});
									_$insert(_el$53, () => {
										return s.fingerprint;
									});
									return _el$49;
								})(),
								(() => {
									var _el$54 = _tmpl$21();
									var _el$55 = _el$54.firstChild;
									_$insert(_el$54, _$createComponent(Button, {
										variant: "primary",
										icon: "shield",
										onClick: () => p.flow.trust(s, true),
										children: "Trust and continue"
									}), _el$55);
									_el$55._$$click = () => p.flow.trust(s, false);
									return _el$54;
								})()
							];
						} })
					}),
					_$createComponent(Match, {
						get when() {
							return _$memo(() => {
								return p.step.kind === "key";
							})() && p.step;
						},
						keyed: true,
						children: (s) => _$createComponent(Key, {
							get flow() {
								return p.flow;
							},
							step: s
						})
					}),
					_$createComponent(Match, {
						get when() {
							return _$memo(() => {
								return p.step.kind === "waiting";
							})() && p.step;
						},
						keyed: true,
						children: (s) => _$createComponent(Focus, { get children() {
							return [(() => {
								var _el$56 = _tmpl$22();
								var _el$57 = _el$56.firstChild;
								_$effect(() => BRAND.icon, (_v$) => {
									_$setAttribute(_el$57, "src", _v$);
								});
								return _el$56;
							})(), (() => {
								var _el$58 = _tmpl$23();
								var _el$59 = _el$58.firstChild;
								_$insert(_el$58, (() => {
									var _c$3 = _$memo(() => {
										return !!conn.reopenSignIn;
									});
									return () => {
										return _c$3() ? _$createComponent(Button, {
											icon: "external",
											onClick: () => void conn.reopenSignIn?.(),
											children: "Open the sign-in page again"
										}) : void 0;
									};
								})(), _el$59);
								_el$59._$$click = () => p.flow.cancelWaiting(s.target);
								return _el$58;
							})()];
						} })
					}),
					_$createComponent(Match, {
						get when() {
							return _$memo(() => {
								return p.step.kind === "route";
							})() && p.step;
						},
						keyed: true,
						children: (s) => _$createComponent(Focus, { get children() {
							return [_$createComponent(HubTile, { get target() {
								return s.target;
							} }), (() => {
								var _el$60 = _tmpl$24();
								var _el$61 = _el$60.firstChild;
								var _el$62 = _el$61.firstChild;
								var _el$64 = _el$62.nextSibling;
								var _el$65 = _el$64.firstChild;
								var _el$66 = _el$65.nextSibling;
								var _el$68 = _el$61.nextSibling;
								var _el$69 = _el$68.firstChild;
								var _el$70 = _el$69.nextSibling;
								var _el$71 = _el$70.firstChild;
								var _el$72 = _el$71.nextSibling;
								_el$61._$$click = () => p.flow.link(s.target);
								_$insert(_el$62, _$createComponent(Badge, {
									tone: "info",
									children: "Recommended"
								}), null);
								_$insert(_el$64, () => {
									return s.target.name;
								}, _el$66);
								_el$68._$$click = () => p.flow.connect(s.target, s.viaKey);
								_$insert(_el$70, () => {
									return s.target.name;
								}, _el$72);
								return _el$60;
							})()];
						} })
					}),
					_$createComponent(Match, {
						get when() {
							return _$memo(() => {
								return p.step.kind === "link";
							})() && p.step;
						},
						keyed: true,
						children: (s) => _$createComponent(Focus, { get children() {
							return [_$createComponent(HubTile, { get target() {
								return s.target;
							} }), (() => {
								var _el$74 = _tmpl$25();
								_$insert(_el$74, _$createComponent(Button, {
									variant: "primary",
									onClick: () => p.flow.link(s.target),
									children: "Link hub"
								}));
								return _el$74;
							})()];
						} })
					}),
					_$createComponent(Match, {
						get when() {
							return p.step.kind === "done";
						},
						get children() {
							var _el$40 = _tmpl$14();
							var _el$41 = _el$40.firstChild;
							_$insert(_el$41, _$createComponent(Icon, { name: "check" }));
							return _el$40;
						}
					}),
					_$createComponent(Match, {
						get when() {
							return _$memo(() => {
								return p.step.kind === "error";
							})() && p.step;
						},
						keyed: true,
						children: (s) => _$createComponent(Focus, { get children() {
							return [
								(() => {
									var _el$75 = _tmpl$26();
									_$insert(_el$75, _$createComponent(Icon, { name: "alert" }));
									return _el$75;
								})(),
								(() => {
									var _el$76 = _tmpl$25();
									_$insert(_el$76, _$createComponent(Button, {
										variant: "primary",
										onClick: () => s.retry(),
										children: "Try again"
									}));
									return _el$76;
								})(),
								_$createComponent(Details, { get error() {
									return s.error;
								} })
							];
						} })
					})
				];
			} }));
			_$effect(() => p.step.kind, (_v$) => {
				_$setAttribute(_el$38, "data-step", _v$);
			});
			return _el$38;
		}
	});
}
_$delegateEvents(["click"]);
