import { template as _$template } from "@solidjs/web";
import { getOwner as _$getOwner } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { claimElement as _$claimElement } from "@solidjs/web";
import { heldRead as _$heldRead } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<code class=pg-code><!><!>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<code class="pg-code pg-code--type">`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<p class=pg-muted>No props.`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<article class=pg-page data-page=not-found><header class=pg-page__head><h1>No such part</h1><code class=pg-code></code></header><p class=pg-lead>Nothing is registered under that name. Part pages are at <code class=pg-code>#/part/sparrow.&lt;name&gt;@1</code>, or just <code class=pg-code>#/part/&lt;name&gt;</code>.</p><p><a class=sp-btn href=#/>All parts`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<p class=pg-muted>Did you mean:`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<ul class=pg-near>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<li><a>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<article class=pg-page><header class=pg-page__head><h1></h1><code class=pg-code></code></header><!><!>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<section class=pg-demo><div class=pg-demo__body>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<p class=pg-lead>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<section class=pg-demo><h2></h2><div class=pg-demo__body>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<p class=pg-muted>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<section class=pg-props><h2>Props <code class="pg-code pg-code--type">`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<article class=pg-page><header class=pg-page__head><h1>Sparrow UI</h1></header><p class=pg-lead>Every part of the kit, alone and in context. Switch the theme, override tokens, or open the phone frame to see a page at 375 by 812.</p><section class=pg-demo><h2>In context</h2><p class=pg-muted>Both shells on an in-memory hub with sample places, records and views.</p><div class=pg-row><a class=sp-btn href=#/shell/immersive>Immersive shell</a><a class=sp-btn href=#/shell/console>Console</a></div></section><!><!>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<section class=pg-demo><h2></h2><div class=pg-tiles>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<a class=pg-tile><b></b><span>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<section class=pg-demo><h2>Modules</h2><div class=pg-tiles>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<a class=pg-tile><b>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<div class=pg-shell><div class=pg-shell__in>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class="pg pg--frame">`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<div class=pg><nav class=pg-nav aria-label=Parts><a class=pg-nav__brand href=#/>Playground</a><input class="sp-input pg-nav__filter"type=search placeholder="Filter parts"aria-label="Filter parts"><div class=pg-nav__group>In context</div><a class=pg-nav__item href=#/shell/immersive>Immersive shell</a><a class=pg-nav__item href=#/shell/console>Console</a><!><!></nav><div class=pg-main><header class=pg-bar><div class=sp-seg role=group aria-label=Theme><button type=button class=sp-seg__item>Dark</button><button type=button class=sp-seg__item>Light</button></div><label class=pg-knob>Accent<input type=color></label><label class=pg-knob>Radius<input type=range min=0 max=2 step=0.25></label><label class=pg-knob>Density<input type=range min=0.75 max=1.5 step=0.125></label><button type=button class="sp-btn sp-btn--ghost sp-btn--sm">Reset</button><span class=pg-bar__gap></span><button type=button class="sp-btn sp-btn--sm">Phone frame</button></header><div class=pg-body><main class=pg-stage>`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<div class=pg-nav__group>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<a class=pg-nav__item>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<div class=pg-nav__group>Modules`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<div class=pg-phone><iframe class=pg-phone__screen title="Phone, 375 by 812">`);
/// <reference lib="dom" />
// The UI playground (plans/design-system.md, "Playground"): a page per part with its states and props table, both
// themes, live token overrides, a phone-width frame, and both shells running on an in-memory hub. Served at
// /playground by the web client, and standalone by npm run playground.
//
// Routes are hashes: #/ (every part), #/part/<part name>, #/shell/immersive and #/shell/console. A hub module adds
// pages of its own by registering parts named <namespace>.playground.<page>@<major>; they are listed under Modules.
import { For, Show, createMemo, createSignal, onCleanup, onSettled } from "solid-js";
import { Dynamic } from "@solidjs/web";
import { ensureOutlet, forcePhone, mount, root, watchPhone, Icon, Table } from "../kit/index.js";
import { ensureStyles } from "../common.js";
import { mountShell } from "../hub-ui.js";
import { FAKE_CONTEXT, registerFakeHub } from "./fake-hub.js";
import { PAGES } from "./pages.js";
import { PART_PROPS } from "./props-data.js";
export { PAGES } from "./pages.js";
/** A module's playground page: a part named <namespace>.playground.<page>@<major>. */
export const MODULE_PAGE = /^[a-z0-9-]+(\.[a-z0-9-]+)*\.playground\.[a-z0-9-]+@[1-9][0-9]*$/;
export const DEFAULTS = {
	theme: "dark",
	accent: "",
	radius: 1,
	density: 1
};
const RADIUS = [
	"--sp-radius-2xs",
	"--sp-radius-xs",
	"--sp-radius-sm",
	"--sp-radius",
	"--sp-radius-md",
	"--sp-radius-lg",
	"--sp-radius-xl",
	"--sp-radius-2xl"
];
const DENSITY = [
	"--sp-control-sm",
	"--sp-control",
	"--sp-control-lg",
	"--sp-input",
	"--sp-input-lg",
	"--sp-row-sm",
	"--sp-row",
	"--sp-row-lg"
];
/** Applies settings to a document: its theme, and token overrides on its root, scaled from the stylesheet's values. */
export function applySettings(s, doc = document) {
	const el = doc.documentElement;
	el.dataset.theme = s.theme;
	for (const t of [
		"--sp-accent",
		...RADIUS,
		...DENSITY
	]) el.style.removeProperty(t);
	if (s.accent) el.style.setProperty("--sp-accent", s.accent);
	const css = doc.defaultView?.getComputedStyle(el);
	const scale = (tokens, k) => {
		if (k === 1 || !css) return;
		for (const t of tokens) {
			const px = parseFloat(css.getPropertyValue(t));
			if (Number.isFinite(px)) el.style.setProperty(t, `${Math.round(px * k * 2) / 2}px`);
		}
	};
	scale(RADIUS, s.radius);
	scale(DENSITY, s.density);
}
export function parseRoute(hash) {
	const h = hash.replace(/^#\/?/, "");
	if (h.startsWith("part/")) {
		let name = h.slice(5);
		try {
			name = decodeURIComponent(name);
		} catch {}
		return {
			kind: "part",
			name
		};
	}
	if (h === "shell/immersive" || h === "shell/console") return {
		kind: "shell",
		mode: h.slice(6)
	};
	return { kind: "index" };
}
/**
* The part a page address names: a full part name, or a short one (`switch`, `field.boolean`, `switch@1`) for a
* sparrow part. Undefined when nothing is registered under it.
*/
export function resolvePart(name) {
	const known = (n) => n in PAGES || root.parts.has(n);
	if (known(name)) return name;
	const short = name.replace(/^sparrow\./, "");
	const full = `sparrow.${/@[0-9]+$/.test(short) ? short : `${short}@1`}`;
	return known(full) ? full : undefined;
}
const GROUPS = [
	"Basics",
	"Data",
	"Fields",
	"Overlays"
];
const partHref = (name) => `#/part/${encodeURIComponent(name)}`;
const shortName = (name) => name.replace(/^sparrow\./, "").replace(/@\d+$/, "");
function PropsTable(p) {
	return _$createComponent(Table, {
		get rows() {
			return p.props;
		},
		key: (r) => r.name,
		columns: [
			{
				key: "name",
				title: "Prop",
				render: (r) => (() => {
					var _el$ = _tmpl$();
					var _el$2 = _el$.firstChild;
					var _el$3 = _el$2.nextSibling;
					_$insert(_el$, () => {
						return r.name;
					}, _el$2);
					_$insert(_el$, () => {
						return r.optional ? "?" : "";
					}, _el$3);
					return _el$;
				})()
			},
			{
				key: "type",
				title: "Type",
				render: (r) => (() => {
					var _el$4 = _tmpl$2();
					_$insert(_el$4, () => {
						return r.type;
					});
					return _el$4;
				})()
			},
			{
				key: "doc",
				title: "About",
				render: (r) => r.doc
			}
		],
		get empty() {
			return _tmpl$3();
		}
	});
}
function NotFound(p) {
	const near = () => {
		const q = p.name.toLowerCase().replace(/^sparrow\./, "").replace(/@.*$/, "");
		const names = Object.keys(PAGES);
		const hits = names.filter((n) => q && n.includes(q));
		const head = q.split(".")[0];
		return (hits.length ? hits : names.filter((n) => head && n.includes(head))).slice(0, 8);
	};
	var _el$6 = _tmpl$4();
	var _el$7 = _el$6.firstChild;
	var _el$8 = _el$7.firstChild;
	var _el$9 = _el$8.nextSibling;
	var _el$10 = _el$7.nextSibling;
	var _el$11 = _el$10.nextSibling;
	var _el$12 = _el$11.firstChild;
	_$insert(_el$9, () => {
		return p.name;
	});
	_$insert(_el$6, (() => {
		var _c$ = _$memo(() => {
			return !!near().length;
		});
		return () => {
			return _c$() ? [_tmpl$5(), (() => {
				var _el$14 = _tmpl$6();
				_$insert(_el$14, _$createComponent(For, {
					get each() {
						return near();
					},
					children: (n) => (() => {
						var _el$15 = _tmpl$7();
						var _el$16 = _el$15.firstChild;
						var _o$ = _$getOwner();
						_$insert(_el$16, n);
						_$effect(() => partHref(n), (_v$) => {
							_$setAttribute(_el$16, "href", _v$);
							_$claimElement(_el$16, _o$);
						});
						return _el$15;
					})()
				}));
				return _el$14;
			})()] : void 0;
		};
	})(), _el$11);
	_$claimElement(_el$12);
	return _el$6;
}
function PartPage(p) {
	const page = () => PAGES[p.name];
	const doc = () => PART_PROPS[p.name];
	var _el$17 = _tmpl$8();
	var _el$18 = _el$17.firstChild;
	var _el$19 = _el$18.firstChild;
	var _el$20 = _el$19.nextSibling;
	var _el$21 = _el$18.nextSibling;
	var _el$22 = _el$21.nextSibling;
	_$insert(_el$19, () => {
		return shortName(p.name);
	});
	_$insert(_el$20, () => {
		return p.name;
	});
	_$insert(_el$17, _$createComponent(Show, {
		get when() {
			return page();
		},
		get fallback() {
			var _el$23 = _tmpl$9();
			var _el$24 = _el$23.firstChild;
			_$insert(_el$24, _$createComponent(Dynamic, { get component() {
				return root.parts.component(p.name);
			} }));
			return _el$23;
		},
		children: (pg) => [(() => {
			var _el$25 = _tmpl$10();
			_$insert(_el$25, () => {
				return pg().about;
			});
			return _el$25;
		})(), _$createComponent(For, {
			get each() {
				return pg().demos;
			},
			children: (d) => (() => {
				var _el$26 = _tmpl$11();
				var _el$27 = _el$26.firstChild;
				var _el$28 = _el$27.nextSibling;
				_$insert(_el$27, () => {
					return d.title;
				});
				_$insert(_el$26, (() => {
					var _c$2 = _$memo(() => {
						return !!d.note;
					});
					return () => {
						return _c$2() ? (() => {
							var _el$29 = _tmpl$12();
							_$insert(_el$29, () => {
								return d.note;
							});
							return _el$29;
						})() : void 0;
					};
				})(), _el$28);
				_$insert(_el$28, () => {
					return d.render();
				});
				return _el$26;
			})()
		})]
	}), _el$21);
	_$insert(_el$17, _$createComponent(Show, {
		get when() {
			return doc();
		},
		children: (d) => (() => {
			var _el$30 = _tmpl$13();
			var _el$31 = _el$30.firstChild;
			var _el$32 = _el$31.firstChild;
			var _el$33 = _el$32.nextSibling;
			_$insert(_el$33, () => {
				return d().type;
			});
			_$insert(_el$30, _$createComponent(PropsTable, { get props() {
				return d().props;
			} }), null);
			return _el$30;
		})()
	}), _el$22);
	_$effect(() => p.name, (_v$) => {
		_$setAttribute(_el$17, "data-page", _v$);
	});
	return _el$17;
}
function Index(p) {
	var _el$34 = _tmpl$14();
	var _el$35 = _el$34.firstChild;
	var _el$36 = _el$35.nextSibling;
	var _el$37 = _el$36.nextSibling;
	var _el$38 = _el$37.firstChild;
	var _el$39 = _el$38.nextSibling;
	var _el$40 = _el$39.nextSibling;
	var _el$41 = _el$40.firstChild;
	var _el$42 = _el$41.nextSibling;
	var _el$43 = _el$37.nextSibling;
	var _el$44 = _el$43.nextSibling;
	_$claimElement(_el$41);
	_$claimElement(_el$42);
	_$insert(_el$34, _$createComponent(For, {
		each: GROUPS,
		children: (g) => (() => {
			var _el$45 = _tmpl$15();
			var _el$46 = _el$45.firstChild;
			var _el$47 = _el$46.nextSibling;
			_$insert(_el$46, g);
			_$insert(_el$47, _$createComponent(For, {
				get each() {
					return Object.entries(PAGES).filter(([, pg]) => pg.group === g);
				},
				children: ([name, pg]) => (() => {
					var _el$48 = _tmpl$16();
					var _el$49 = _el$48.firstChild;
					var _el$50 = _el$49.nextSibling;
					var _o$2 = _$getOwner();
					_$insert(_el$49, () => {
						return shortName(name);
					});
					_$insert(_el$50, () => {
						return pg.about;
					});
					_$effect(() => partHref(name), (_v$) => {
						_$setAttribute(_el$48, "href", _v$);
						_$claimElement(_el$48, _o$2);
					});
					return _el$48;
				})()
			}));
			return _el$45;
		})()
	}), _el$43);
	_$insert(_el$34, (() => {
		var _c$3 = _$memo(() => {
			return !!p.modulePages.length;
		});
		return () => {
			return _c$3() ? (() => {
				var _el$51 = _tmpl$17();
				var _el$52 = _el$51.firstChild;
				var _el$53 = _el$52.nextSibling;
				_$insert(_el$53, _$createComponent(For, {
					get each() {
						return p.modulePages;
					},
					children: (name) => (() => {
						var _el$54 = _tmpl$18();
						var _el$55 = _el$54.firstChild;
						var _o$3 = _$getOwner();
						_$insert(_el$55, name);
						_$effect(() => partHref(name), (_v$) => {
							_$setAttribute(_el$54, "href", _v$);
							_$claimElement(_el$54, _o$3);
						});
						return _el$54;
					})()
				}));
				return _el$51;
			})() : void 0;
		};
	})(), _el$44);
	return _el$34;
}
/** Both shells on the fake hub, filling the stage. */
function ShellStage(p) {
	let el;
	onSettled(() => {
		registerFakeHub();
		const shell = mountShell(el, FAKE_CONTEXT, { mode: p.mode });
		return () => shell.dispose();
	});
	var _el$56 = _tmpl$19();
	var _el$57 = _el$56.firstChild;
	var _ref$ = el;
	typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
		return _ref$;
	}, _el$57) : el = _el$57;
	return _el$56;
}
function Playground(p) {
	const [hash, setHash] = createSignal(location.hash);
	const [settings, setSettings] = createSignal({ ...DEFAULTS });
	const [phoneFrame, setPhoneFrame] = createSignal(false);
	const [filter, setFilter] = createSignal("");
	const route = createMemo(() => parseRoute(hash()));
	const modulePages = createMemo(() => [...new Set(root.parts.list().map((l) => l.name).filter((n) => MODULE_PAGE.test(n)))].sort());
	let frame;
	const send = () => frame?.contentWindow?.postMessage({ playground: settings() }, location.origin);
	const update = (patch) => {
		const next = {
			...settings(),
			...patch
		};
		setSettings(next);
		applySettings(next);
		send();
	};
	const onHash = () => {
		setHash(location.hash);
		if (frame?.contentWindow && frame.contentWindow.location.hash !== location.hash) frame.contentWindow.location.hash = location.hash;
	};
	const onMessage = (e) => {
		if (e.origin !== location.origin || !e.data?.playground) return;
		setSettings(e.data.playground);
		applySettings(e.data.playground);
	};
	window.addEventListener("hashchange", onHash);
	window.addEventListener("message", onMessage);
	onCleanup(() => {
		window.removeEventListener("hashchange", onHash);
		window.removeEventListener("message", onMessage);
	});
	applySettings(DEFAULTS);
	const accentValue = () => settings().accent || getComputedStyle(document.documentElement).getPropertyValue("--sp-accent").trim();
	const matches = (name) => !filter() || name.includes(filter().toLowerCase());
	const current = (href) => (hash() || "#/") === href;
	const content = () => {
		const r = route();
		if (r.kind === "shell") return _$createComponent(ShellStage, { get mode() {
			return r.mode;
		} });
		if (r.kind === "part") {
			const name = resolvePart(r.name);
			return name ? _$createComponent(PartPage, { name }) : _$createComponent(NotFound, { get name() {
				return r.name;
			} });
		}
		return _$createComponent(Index, { get modulePages() {
			return modulePages();
		} });
	};
	if (p.frame) return (() => {
		var _el$58 = _tmpl$20();
		_$insert(_el$58, content);
		return _el$58;
	})();
	var _el$59 = _tmpl$21();
	var _el$60 = _el$59.firstChild;
	var _el$61 = _el$60.firstChild;
	var _el$62 = _el$61.firstChild;
	var _el$63 = _el$61.nextSibling;
	var _el$64 = _el$63.nextSibling;
	var _el$65 = _el$64.nextSibling;
	var _el$66 = _el$65.nextSibling;
	var _el$67 = _el$66.nextSibling;
	var _el$68 = _el$67.nextSibling;
	var _el$69 = _el$60.nextSibling;
	var _el$70 = _el$69.firstChild;
	var _el$71 = _el$70.firstChild;
	var _el$72 = _el$71.firstChild;
	var _el$73 = _el$72.nextSibling;
	var _el$74 = _el$71.nextSibling;
	var _el$75 = _el$74.firstChild;
	var _el$76 = _el$75.nextSibling;
	var _el$77 = _el$74.nextSibling;
	var _el$78 = _el$77.firstChild;
	var _el$79 = _el$78.nextSibling;
	var _el$80 = _el$77.nextSibling;
	var _el$81 = _el$80.firstChild;
	var _el$82 = _el$81.nextSibling;
	var _el$83 = _el$80.nextSibling;
	var _el$84 = _el$83.nextSibling;
	var _el$85 = _el$84.nextSibling;
	var _el$86 = _el$85.firstChild;
	var _el$87 = _el$70.nextSibling;
	var _el$88 = _el$87.firstChild;
	var _o$4 = _$getOwner();
	_$claimElement(_el$61);
	_$insert(_el$61, _$createComponent(Icon, { name: "apps" }), _el$62);
	_el$63._$$input = (e) => setFilter(e.currentTarget.value);
	_$insert(_el$60, _$createComponent(For, {
		each: GROUPS,
		children: (g) => [(() => {
			var _el$89 = _tmpl$22();
			_$insert(_el$89, g);
			return _el$89;
		})(), _$createComponent(For, {
			get each() {
				return Object.entries(PAGES).filter(([name, pg]) => pg.group === g && matches(name));
			},
			children: ([name]) => (() => {
				var _el$90 = _tmpl$23();
				var _o$5 = _$getOwner();
				_$insert(_el$90, () => {
					return shortName(name);
				});
				_$effect(() => {
					return {
						e: partHref(name),
						t: current(partHref(name)) ? "page" : undefined
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$90, "href", e);
					t !== _p$?.t && _$setAttribute(_el$90, "aria-current", t);
					_$claimElement(_el$90, _o$5);
				});
				return _el$90;
			})()
		})]
	}), _el$67);
	_$insert(_el$60, (() => {
		var _c$4 = _$memo(() => {
			return !!modulePages().length;
		});
		return () => {
			return _c$4() ? [_tmpl$24(), _$createComponent(For, {
				get each() {
					return modulePages().filter(matches);
				},
				children: (name) => (() => {
					var _el$92 = _tmpl$23();
					var _o$6 = _$getOwner();
					_$insert(_el$92, () => {
						return name.replace(/@\d+$/, "");
					});
					_$effect(() => {
						return {
							e: partHref(name),
							t: current(partHref(name)) ? "page" : undefined
						};
					}, ({ e, t }, _p$) => {
						e !== _p$?.e && _$setAttribute(_el$92, "href", e);
						t !== _p$?.t && _$setAttribute(_el$92, "aria-current", t);
						_$claimElement(_el$92, _o$6);
					});
					return _el$92;
				})()
			})] : void 0;
		};
	})(), _el$68);
	_el$72._$$click = () => update({ theme: "dark" });
	_el$73._$$click = () => update({ theme: "light" });
	_el$76._$$input = (e) => update({ accent: e.currentTarget.value });
	_el$79._$$input = (e) => update({ radius: Number(e.currentTarget.value) });
	_el$82._$$input = (e) => update({ density: Number(e.currentTarget.value) });
	_el$83._$$click = () => update({
		...DEFAULTS,
		theme: settings().theme
	});
	_el$85._$$click = () => setPhoneFrame(!phoneFrame());
	_$insert(_el$85, _$createComponent(Icon, {
		name: "monitor",
		size: "sm"
	}), _el$86);
	_$insert(_el$88, content);
	_$insert(_el$87, (() => {
		var _c$5 = _$memo(() => {
			return !!phoneFrame();
		});
		return () => {
			return _c$5() ? (() => {
				var _el$93 = _tmpl$25();
				var _el$94 = _el$93.firstChild;
				_el$94.addEventListener("load", send);
				var _ref$2 = frame;
				typeof _ref$2 === "function" || Array.isArray(_ref$2) ? _$ref(() => {
					return _ref$2;
				}, _el$94) : frame = _el$94;
				_$effect(() => `${location.pathname}?frame${location.hash}`, (_v$) => {
					_$setAttribute(_el$94, "src", _v$);
				});
				return _el$93;
			})() : void 0;
		};
	})(), null);
	_$effect(() => {
		return {
			e: filter(),
			t: current("#/shell/immersive") ? "page" : undefined,
			a: current("#/shell/console") ? "page" : undefined,
			o: settings().theme === "dark" ? "true" : "false",
			i: settings().theme === "light" ? "true" : "false",
			n: accentValue(),
			s: settings().radius,
			h: settings().density,
			r: phoneFrame() ? "true" : "false",
			d: !!(route().kind === "shell"),
			l: _$heldRead()
		};
	}, ({ e, t, a, o, i, n, s, h, r, d, l }, _p$) => {
		(e !== _p$?.e || !l) && (_el$63.value = e ?? "");
		t !== _p$?.t && _$setAttribute(_el$65, "aria-current", t);
		a !== _p$?.a && _$setAttribute(_el$66, "aria-current", a);
		o !== _p$?.o && _$setAttribute(_el$72, "aria-pressed", o);
		i !== _p$?.i && _$setAttribute(_el$73, "aria-pressed", i);
		(n !== _p$?.n || !l) && (_el$76.value = n ?? "");
		(s !== _p$?.s || !l) && (_el$79.value = s ?? "");
		(h !== _p$?.h || !l) && (_el$82.value = h ?? "");
		r !== _p$?.r && _$setAttribute(_el$85, "aria-pressed", r);
		d !== _p$?.d && _el$88.classList.toggle("pg-stage--shell", d);
		_$claimElement(_el$65, _o$4);
		_$claimElement(_el$66, _o$4);
	});
	return _el$59;
}
/** Mounts the playground in an element; `?frame` in the URL draws only the page, as a phone, for the phone frame. */
export function mountPlayground(el) {
	ensureStyles();
	ensureOutlet();
	const frame = new URLSearchParams(location.search).has("frame");
	if (frame) forcePhone(true);
	watchPhone();
	return mount(el, () => _$createComponent(Playground, { frame }));
}
_$delegateEvents(["input", "click"]);
