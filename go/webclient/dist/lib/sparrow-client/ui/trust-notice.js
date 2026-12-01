import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<form class=sp-form>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-trust-notices data-trust-notice>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class="sp-toast sp-trust-notice"role=status><div class=sp-toast__text><div class=sp-toast__title></div><!><!></div><!><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-toast__desc>The hub names its publisher <!>.`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=sp-toast__desc role=alert>`);
/// <reference lib="dom" />
// The notice about web modules the window refused because nobody trusts their publisher (unknown_key): "N modules
// from <hub> are blocked: unknown publisher <fingerprint>", with a Trust action. Trusting goes through
// Connections.trustHubKeys, scoped to that hub. When the hub advertises the key (its publisher changed and waits
// for the person), Trust takes it in one click; otherwise the person pastes the publisher's key, which has to be
// the key the modules name.
import { For, Show, createSignal } from "solid-js";
import { render } from "@solidjs/web";
import { ensureStyles, errText } from "./common.js";
import { Button, Dialog, Field, IconButton, TextField } from "./kit/index.js";
import { showDialog } from "./settings-screens.js";
import { blockedModules, formatFingerprint, keyIdOf } from "./trust.js";
/** What to ask about: the refused modules grouped by hub and key, matched to the saved hubs. */
export async function trustQuestions(ctx, rejected) {
	const conn = ctx.connections;
	if (!conn?.trustHubKeys) return [];
	const profiles = conn.profiles;
	const linkIds = profiles.flatMap((p) => p.linkId ? [p.linkId] : []);
	const out = [];
	for (const g of blockedModules(rejected, linkIds)) {
		const prof = g.prefix ? profiles.find((p) => p.linkId && p.linkId + "/" === g.prefix) : ctx.hub?.remote ? profiles.find((p) => p.id === conn.activeProfileId) : undefined;
		const keys = [];
		for (const k of prof?.pendingKeys ?? []) if (await keyIdOf(k) === g.keyId) keys.push(k);
		out.push({
			profileId: prof?.id ?? "",
			hub: prof?.name || (g.prefix ? g.prefix.slice(0, -1) : ctx.hub?.name || "this hub"),
			count: g.count,
			keyId: g.keyId,
			fingerprint: formatFingerprint(g.keyId),
			publisher: prof?.publisher,
			keys
		});
	}
	return out;
}
export function noticeText(q) {
	const n = q.count === 1 ? "1 module" : `${q.count} modules`;
	return `${n} from ${q.hub} ${q.count === 1 ? "is" : "are"} blocked: unknown publisher ${q.fingerprint}`;
}
/** Trusts the key of q: the advertised one in one go, else the one the person pastes. Resolves true once trusted. */
export async function trustFor(ctx, q) {
	const conn = ctx.connections;
	if (q.keys.length) {
		await conn.trustHubKeys(q.profileId, q.keys.join(","), q.keyId);
		return true;
	}
	return showDialog((done) => _$createComponent(PasteKey, {
		ctx,
		q,
		done
	}));
}
function PasteKey(p) {
	const [open, setOpen] = createSignal(true);
	const [key, setKey] = createSignal("");
	const [error, setError] = createSignal("");
	const [busy, setBusy] = createSignal(false);
	const close = (ok) => {
		setOpen(false);
		p.done(ok);
	};
	const save = async () => {
		setError("");
		setBusy(true);
		try {
			await p.ctx.connections.trustHubKeys(p.q.profileId, key().trim(), p.q.keyId);
			close(true);
		} catch (e) {
			setError(errText(e));
		} finally {
			setBusy(false);
		}
	};
	return _$createComponent(Dialog, {
		get open() {
			return open();
		},
		onClose: () => close(false),
		get title() {
			return `Trust apps from ${p.q.hub}?`;
		},
		get description() {
			return `${p.q.hub} doesn’t say who publishes its apps. Paste the publisher key you got from whoever runs it. Sparrow checks that it is the key with fingerprint ${p.q.fingerprint} and trusts it for this hub only.`;
		},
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
				children: "Trust"
			})];
		},
		get children() {
			var _el$ = _tmpl$();
			_el$.addEventListener("submit", (e) => {
				e.preventDefault();
				void save();
			});
			_$insert(_el$, _$createComponent(Field, {
				label: "Publisher key",
				for: "sp-trust-key",
				get error() {
					return error() || undefined;
				},
				help: "64 hexadecimal characters.",
				get children() {
					return _$createComponent(TextField, {
						id: "sp-trust-key",
						get value() {
							return key();
						},
						onChange: setKey,
						mono: true,
						autoComplete: "off",
						get invalid() {
							return !!error();
						},
						placeholder: "Publisher key"
					});
				}
			}));
			return _el$;
		}
	});
}
function Notice(p) {
	const [error, setError] = createSignal("");
	var _el$2 = _tmpl$2();
	_$insert(_el$2, _$createComponent(For, {
		get each() {
			return p.questions;
		},
		children: (q) => (() => {
			var _el$3 = _tmpl$3();
			var _el$4 = _el$3.firstChild;
			var _el$5 = _el$4.firstChild;
			var _el$6 = _el$5.nextSibling;
			var _el$7 = _el$6.nextSibling;
			var _el$8 = _el$4.nextSibling;
			var _el$9 = _el$8.nextSibling;
			_$insert(_el$5, () => {
				return noticeText(q);
			});
			_$insert(_el$4, (() => {
				var _c$ = _$memo(() => {
					return !!q.publisher;
				});
				return () => {
					return _c$() ? (() => {
						var _el$10 = _tmpl$4();
						var _el$11 = _el$10.firstChild;
						var _el$12 = _el$11.nextSibling;
						_$insert(_el$10, () => {
							return q.publisher;
						}, _el$12);
						return _el$10;
					})() : void 0;
				};
			})(), _el$6);
			_$insert(_el$4, (() => {
				var _c$2 = _$memo(() => {
					return !!error();
				});
				return () => {
					return _c$2() ? (() => {
						var _el$14 = _tmpl$5();
						_$insert(_el$14, error);
						return _el$14;
					})() : void 0;
				};
			})(), _el$7);
			_$insert(_el$3, _$createComponent(Button, {
				size: "sm",
				variant: "primary",
				icon: "shield",
				onClick: () => void trustFor(p.ctx, q).then((ok) => ok && p.onTrusted(), (e) => setError(errText(e))),
				children: "Trust"
			}), _el$8);
			_$insert(_el$3, _$createComponent(IconButton, {
				icon: "x",
				size: "sm",
				label: "Dismiss",
				onClick: () => p.onDismiss(q)
			}), _el$9);
			return _el$3;
		})()
	}));
	return _el$2;
}
/**
* Shows the notice for the modules rejected() gives, over the window. Call refresh() when they or the saved hubs
* change. A dismissed notice stays away until other modules are blocked.
*/
export function mountTrustNotice(ctx, rejected) {
	ensureStyles();
	const host = document.createElement("div");
	host.className = "sp-ui sp-trust-host";
	document.body.appendChild(host);
	const [questions, setQuestions] = createSignal([]);
	const dismissed = new Set();
	const keyOf = (q) => `${q.profileId}\u0000${q.keyId}\u0000${q.count}`;
	let gen = 0;
	const refresh = () => {
		const mine = ++gen;
		void trustQuestions(ctx, rejected()).then((qs) => {
			if (mine === gen) setQuestions(qs.filter((q) => !dismissed.has(keyOf(q))));
		});
	};
	const dispose = render(() => _$memo(() => {
		return _$memo(() => {
			return !!questions().length;
		})() ? _$createComponent(Notice, {
			ctx,
			get questions() {
				return questions();
			},
			onDismiss: (q) => {
				dismissed.add(keyOf(q));
				setQuestions(questions().filter((x) => x !== q));
			},
			onTrusted: refresh
		}) : void 0;
	}), host);
	refresh();
	return {
		refresh,
		dispose: () => {
			gen++;
			dispose();
			host.remove();
		}
	};
}
