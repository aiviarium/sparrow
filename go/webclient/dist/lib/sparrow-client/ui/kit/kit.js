import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { spread as _$spread } from "@solidjs/web";
import { mergeProps as _$mergeProps } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { style as _$style } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { setProperty as _$setProperty } from "@solidjs/web";
import { heldRead as _$heldRead } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<svg class=sp-icon data-part=icon viewBox="0 0 24 24"aria-hidden=true>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<button data-part=button><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class="sp-spinner sp-spinner--sm">`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<button type=button class=sp-icon-btn data-part=icon-button>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<button>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<span data-part=badge>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<span class=sp-state data-part=state><span>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div data-part=callout><div class=sp-note__body><!><!></div><!>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<strong class=sp-note__title>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-note__actions>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<div class=sp-empty data-part=empty><div class=sp-empty__title></div><!><!>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<div class=sp-empty__text>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<div class=sp-empty__actions>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<div data-part=stat><div class=sp-stat__label></div><div class=sp-stat__value>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<div class=sp-stat__hint>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<dl class=sp-props data-part=props>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<dt>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<dd>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class=sp-list data-part=rows role=list>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<div class=sp-list__row role=listitem><!><div class=sp-list__text><!><!></div><!>`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<button type=button class="sp-list__name sp-list__open">`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<div class=sp-list__name>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<div class=sp-list__sub>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<div class=sp-list__actions><!><!>`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<table class=sp-table data-part=table><thead><tr><!><!><!><!></tr></thead><tbody>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<th class=sp-table__drag aria-label=Order>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<th class=sp-table__check><label class=sp-check><input type=checkbox aria-label="Select all">`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<th>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<button type=button class=sp-table__sort><!><!>`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<th class=sp-actions aria-label=Actions>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<tr><!><!><!><!>`);
var _tmpl$33 = /* @__PURE__ */ _$template(`<td class=sp-table__drag><button type=button class=sp-table__grip draggable=true aria-label="Move row (arrow keys)"title="Drag to reorder">`);
var _tmpl$34 = /* @__PURE__ */ _$template(`<td class=sp-table__check><label class=sp-check><input type=checkbox aria-label="Select row">`);
var _tmpl$35 = /* @__PURE__ */ _$template(`<td>`);
var _tmpl$36 = /* @__PURE__ */ _$template(`<td class=sp-actions>`);
var _tmpl$37 = /* @__PURE__ */ _$template(`<span class=sp-faint>—`);
var _tmpl$38 = /* @__PURE__ */ _$template(`<span class=sp-chips>`);
var _tmpl$39 = /* @__PURE__ */ _$template(`<span class=sp-tag>`);
var _tmpl$40 = /* @__PURE__ */ _$template(`<code class=sp-mono>`);
var _tmpl$41 = /* @__PURE__ */ _$template(`<label class=sp-field__label><!><!>`);
var _tmpl$42 = /* @__PURE__ */ _$template(`<span class=sp-field__required aria-hidden=true> *`);
var _tmpl$43 = /* @__PURE__ */ _$template(`<div class=sp-field__error role=alert>`);
var _tmpl$44 = /* @__PURE__ */ _$template(`<div class=sp-field__help>`);
var _tmpl$45 = /* @__PURE__ */ _$template(`<div class="sp-field sp-field--inline"data-part=field data-inline><div class=sp-field__control></div><div class=sp-field__text><!><!>`);
var _tmpl$46 = /* @__PURE__ */ _$template(`<div class=sp-field data-part=field><!><!><!>`);
var _tmpl$47 = /* @__PURE__ */ _$template(`<input>`);
var _tmpl$48 = /* @__PURE__ */ _$template(`<textarea rows=4>`);
var _tmpl$49 = /* @__PURE__ */ _$template(`<div class=sp-input-row><input>`);
var _tmpl$50 = /* @__PURE__ */ _$template(`<span><!><!>`);
var _tmpl$51 = /* @__PURE__ */ _$template(`<div class=sp-input-row><input type=number min=0 step=any><div class=sp-seg role=radiogroup aria-label=Unit>`);
var _tmpl$52 = /* @__PURE__ */ _$template(`<button type=button class=sp-seg__item role=radio>`);
var _tmpl$53 = /* @__PURE__ */ _$template(`<label class=sp-check><input type=checkbox role=switch><span>`);
var _tmpl$54 = /* @__PURE__ */ _$template(`<div class=sp-seg role=radiogroup>`);
var _tmpl$55 = /* @__PURE__ */ _$template(`<input type=date>`);
var _tmpl$56 = /* @__PURE__ */ _$template(`<input type=datetime-local>`);
var _tmpl$57 = /* @__PURE__ */ _$template(`<input type=text>`);
var _tmpl$58 = /* @__PURE__ */ _$template(`<textarea rows=5>`);
var _tmpl$59 = /* @__PURE__ */ _$template(`<form class=sp-form data-part=form novalidate><!><div class=sp-form__actions>`);
var _tmpl$60 = /* @__PURE__ */ _$template(`<div class=sp-switches>`);
var _tmpl$61 = /* @__PURE__ */ _$template(`<div class=sp-dialog__head><div class=sp-dialog__titles><!><!>`);
var _tmpl$62 = /* @__PURE__ */ _$template(`<div class=sp-dialog__body>`);
var _tmpl$63 = /* @__PURE__ */ _$template(`<div class=sp-dialog__foot>`);
var _tmpl$64 = /* @__PURE__ */ _$template(`<div class="sp-ui sp-immersive sp-flow"data-part=flow role=dialog aria-modal=true tabindex=-1><div class=sp-flow__bar><div class=sp-flow__start></div><div class=sp-flow__name></div><div class=sp-flow__end></div></div><div><div><!><!><!><!>`);
var _tmpl$65 = /* @__PURE__ */ _$template(`<ol class=sp-flow__steps aria-label=Steps>`);
var _tmpl$66 = /* @__PURE__ */ _$template(`<li><span class=sp-flow__num></span><span class=sp-flow__label>`);
var _tmpl$67 = /* @__PURE__ */ _$template(`<h1 class=sp-flow__heading>`);
var _tmpl$68 = /* @__PURE__ */ _$template(`<p class=sp-flow__text>`);
var _tmpl$69 = /* @__PURE__ */ _$template(`<div class=sp-flow__foot><div class=sp-flow__foot-inner><!><!>`);
var _tmpl$70 = /* @__PURE__ */ _$template(`<span class=sp-flow__back>`);
var _tmpl$71 = /* @__PURE__ */ _$template(`<p class=sp-muted>`);
var _tmpl$72 = /* @__PURE__ */ _$template(`<div class="sp-ui sp-toasts"data-part=toasts role=region aria-label=Notifications>`);
var _tmpl$73 = /* @__PURE__ */ _$template(`<div data-part=toast><span></span><div class=sp-toast__text><div class=sp-toast__title></div></div><!><!>`);
var _tmpl$74 = /* @__PURE__ */ _$template(`<div class=sp-toast__desc>`);
/// <reference lib="dom" />
// The fallback: a default for every sparrow.*@1 part (spec/ui.md section 3), on the sp-* stylesheet.
import { For, Show, createComponent, createMemo, createSignal, createUniqueId, untrack } from "solid-js";
import { Dynamic, Portal } from "@solidjs/web";
import { Dialog as DialogRoot, DialogBackdrop, DialogContent, DialogDescription, DialogTitle } from "@ui-sdk/solid/dialog";
import { SelectContent, SelectItem, SelectItemIndicator, Select as SelectRoot, SelectTrigger, SelectValue } from "@ui-sdk/solid/select";
import { MenuContent, MenuItem as MenuEntry, Menu as MenuRoot, MenuTrigger } from "@ui-sdk/solid/menu";
import { ICONS } from "../common.js";
import { FIELD_KINDS, JsonText, titleOf, validate } from "./fields.js";
import { cell } from "./cell.js";
import { PART_NAME } from "./parts.js";
import { sheetOr } from "./phone.js";
import { root } from "./root.js";
function def(name, impl) {
	root.parts.add(name, "default", "sparrow", (p) => createComponent(impl, p));
	return root.parts.component(name);
}
// ---------------------------------------------------------------------------------------------------------------
// Icons and buttons
// ---------------------------------------------------------------------------------------------------------------
const MORE_ICONS = {
	more: "<circle cx=\"5\" cy=\"12\" r=\"1\"/><circle cx=\"12\" cy=\"12\" r=\"1\"/><circle cx=\"19\" cy=\"12\" r=\"1\"/>",
	"chevron-right": "<path d=\"m9 18 6-6-6-6\"/>",
	"chevron-down": "<path d=\"m6 9 6 6 6-6\"/>",
	grip: "<circle cx=\"9\" cy=\"6\" r=\"1\"/><circle cx=\"15\" cy=\"6\" r=\"1\"/><circle cx=\"9\" cy=\"12\" r=\"1\"/><circle cx=\"15\" cy=\"12\" r=\"1\"/><circle cx=\"9\" cy=\"18\" r=\"1\"/><circle cx=\"15\" cy=\"18\" r=\"1\"/>",
	"arrow-up": "<path d=\"M12 19V5M5 12l7-7 7 7\"/>",
	"arrow-down": "<path d=\"M12 5v14M19 12l-7 7-7-7\"/>",
	search: "<circle cx=\"11\" cy=\"11\" r=\"7\"/><path d=\"m21 21-4.3-4.3\"/>",
	file: "<path d=\"M14 3H7a2 2 0 0 0-2 2v14a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8z\"/><path d=\"M14 3v5h5\"/>",
	circle: "<circle cx=\"12\" cy=\"12\" r=\"9\"/>"
};
// Lucide names for the marks the hub UI already draws.
const ALIASES = {
	"log-out": "logout",
	"layout-dashboard": "overview",
	network: "nodes",
	house: "home",
	"chevrons-up-down": "chevrons",
	"circle-alert": "alert",
	"shield-check": "shield",
	"trash-2": "trash",
	"external-link": "external",
	"arrow-left": "back",
	"sliders-horizontal": "sliders",
	"refresh-cw": "refresh",
	ellipsis: "more"
};
const iconPaths = (name) => {
	const n = ALIASES[name] ?? name;
	return ICONS[n] ?? MORE_ICONS[n] ?? "";
};
export const Icon = def("sparrow.icon@1", (p) => (() => {
	var _el$ = _tmpl$();
	_$effect(() => {
		return {
			e: !!(p.size === "sm"),
			t: p.name,
			a: iconPaths(p.name)
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _el$.classList.toggle("sp-icon--sm", e);
		t !== _p$?.t && _$setAttribute(_el$, "data-icon", t);
		a !== _p$?.a && (_el$.innerHTML = a);
	});
	return _el$;
})());
const variantClass = (v) => ({
	"sp-btn--primary": v === "primary",
	"sp-btn--danger": v === "danger",
	"sp-btn--ghost": v === "ghost"
});
export const Button = def("sparrow.button@1", (p) => (() => {
	var _el$2 = _tmpl$2();
	var _el$3 = _el$2.firstChild;
	var _el$4 = _el$3.nextSibling;
	_el$2._$$click = (ev) => p.onClick?.(ev);
	_$insert(_el$2, (() => {
		var _c$ = _$memo(() => {
			return !!p.busy;
		});
		return () => {
			return _c$() ? _tmpl$3() : _$createComponent(Show, {
				get when() {
					return p.icon;
				},
				children: (n) => _$createComponent(Icon, {
					get name() {
						return n();
					},
					size: "sm"
				})
			});
		};
	})(), _el$3);
	_$insert(_el$2, () => {
		return p.children;
	}, _el$4);
	_$effect(() => {
		return {
			e: p.type ?? "button",
			t: _$readShallow([
				"sp-btn",
				variantClass(p.variant),
				{ "sp-btn--sm": p.size === "sm" }
			]),
			a: p.variant ?? "default",
			o: p.size ?? "md",
			i: p.busy ? "" : undefined,
			n: p.disabled || p.busy,
			s: p.busy ? "true" : undefined,
			h: p.title
		};
	}, ({ e, t, a, o, i, n, s, h }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$2, "type", e);
		_$className(_el$2, t, _p$?.t);
		a !== _p$?.a && _$setAttribute(_el$2, "data-variant", a);
		o !== _p$?.o && _$setAttribute(_el$2, "data-size", o);
		i !== _p$?.i && _$setAttribute(_el$2, "data-busy", i);
		n !== _p$?.n && _$setAttribute(_el$2, "disabled", n);
		s !== _p$?.s && _$setAttribute(_el$2, "aria-busy", s);
		h !== _p$?.h && _$setAttribute(_el$2, "title", h);
	});
	return _el$2;
})());
export const IconButton = def("sparrow.icon-button@1", (p) => (() => {
	var _el$6 = _tmpl$4();
	_el$6._$$click = (ev) => p.onClick?.(ev);
	_$insert(_el$6, (() => {
		var _c$2 = _$memo(() => {
			return !!p.busy;
		});
		return () => {
			return _c$2() ? _tmpl$3() : _$createComponent(Icon, {
				get name() {
					return p.icon;
				},
				get size() {
					return p.size;
				}
			});
		};
	})());
	_$effect(() => {
		return {
			e: !!(p.variant === "danger"),
			t: !!(p.size === "sm"),
			a: p.variant ?? "default",
			o: p.size ?? "md",
			i: p.busy ? "" : undefined,
			n: p.label,
			s: p.label,
			h: p.disabled || p.busy
		};
	}, ({ e, t, a, o, i, n, s, h }, _p$) => {
		e !== _p$?.e && _el$6.classList.toggle("sp-icon-btn--danger", e);
		t !== _p$?.t && _el$6.classList.toggle("sp-icon-btn--sm", t);
		a !== _p$?.a && _$setAttribute(_el$6, "data-variant", a);
		o !== _p$?.o && _$setAttribute(_el$6, "data-size", o);
		i !== _p$?.i && _$setAttribute(_el$6, "data-busy", i);
		n !== _p$?.n && _$setAttribute(_el$6, "aria-label", n);
		s !== _p$?.s && _$setAttribute(_el$6, "title", s);
		h !== _p$?.h && _$setAttribute(_el$6, "disabled", h);
	});
	return _el$6;
})());
export const Menu = def("sparrow.menu@1", (p) => _$createComponent(
	MenuRoot,
	// The item runs once the menu has closed, so a dialog it opens does not appear under the closing menu.
	{
		get presentation() {
			return sheetOr("popover");
		},
		onAction: (value) => setTimeout(() => p.items[Number(value)]?.run(), 0),
		get children() {
			return [_$createComponent(MenuTrigger, { render: (t) => (() => {
				var _el$8 = _tmpl$5();
				_$spread(_el$8, [t, {
					type: "button",
					class: "sp-icon-btn",
					"data-part": "menu",
					get "aria-label"() {
						return p.label ?? "More actions";
					},
					get title() {
						return p.label ?? "More actions";
					}
				}], true);
				_$insert(_el$8, _$createComponent(Icon, { get name() {
					return p.icon ?? "more";
				} }));
				return _el$8;
			})() }), _$createComponent(MenuContent, {
				class: "sp-ui sp-menu",
				sideOffset: 4,
				get "aria-label"() {
					return p.label ?? "Actions";
				},
				get children() {
					return _$createComponent(For, {
						get each() {
							return p.items;
						},
						children: (item, i) => _$createComponent(MenuEntry, {
							get value() {
								return String(i());
							},
							get label() {
								return item.label;
							},
							get disabled() {
								return item.disabled;
							},
							get destructive() {
								return item.danger;
							},
							get "class"() {
								return ["sp-menu__item", { "sp-menu__item--danger": item.danger }];
							},
							get children() {
								return [_$createComponent(Show, {
									get when() {
										return item.icon;
									},
									children: (n) => _$createComponent(Icon, {
										get name() {
											return n();
										},
										size: "sm"
									})
								}), (() => {
									var _el$9 = _tmpl$6();
									_$insert(_el$9, () => {
										return item.label;
									});
									return _el$9;
								})()];
							}
						})
					});
				}
			})];
		}
	}
));
// ---------------------------------------------------------------------------------------------------------------
// Status and data
// ---------------------------------------------------------------------------------------------------------------
const BADGE = {
	neutral: "",
	info: "sp-badge--accent",
	ok: "sp-badge--ok",
	warn: "sp-badge--warn",
	danger: "sp-badge--danger"
};
const DOT = {
	neutral: "sp-dot--idle",
	info: "sp-dot--live",
	ok: "sp-dot--ok",
	warn: "sp-dot--warn",
	danger: "sp-dot--error"
};
const NOTE = {
	neutral: "",
	info: "",
	ok: "sp-note--ok",
	warn: "sp-note--warn",
	danger: "sp-note--danger"
};
const NOTE_ICON = {
	neutral: "info",
	info: "info",
	ok: "check",
	warn: "alert",
	danger: "alert"
};
export const Badge = def("sparrow.badge@1", (p) => (() => {
	var _el$10 = _tmpl$7();
	_$insert(_el$10, () => {
		return p.children;
	});
	_$effect(() => {
		return {
			e: _$readShallow(["sp-badge", BADGE[p.tone ?? "neutral"]]),
			t: p.tone ?? "neutral"
		};
	}, ({ e, t }, _p$) => {
		_$className(_el$10, e, _p$?.e);
		t !== _p$?.t && _$setAttribute(_el$10, "data-tone", t);
	});
	return _el$10;
})());
export const State = def("sparrow.state@1", (p) => (() => {
	var _el$11 = _tmpl$8();
	var _el$12 = _el$11.firstChild;
	_$insert(_el$11, () => {
		return p.children;
	}, null);
	_$effect(() => {
		return {
			e: p.tone,
			t: _$readShallow(["sp-dot", DOT[p.tone]])
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$11, "data-tone", e);
		_$className(_el$12, t, _p$?.t);
	});
	return _el$11;
})());
export const Callout = def("sparrow.callout@1", (p) => (() => {
	var _el$13 = _tmpl$9();
	var _el$14 = _el$13.firstChild;
	var _el$15 = _el$14.firstChild;
	var _el$16 = _el$15.nextSibling;
	var _el$17 = _el$14.nextSibling;
	_$insert(_el$13, _$createComponent(Icon, { get name() {
		return NOTE_ICON[p.tone ?? "info"];
	} }), _el$14);
	_$insert(_el$14, (() => {
		var _c$3 = _$memo(() => {
			return !!p.title;
		});
		return () => {
			return _c$3() ? (() => {
				var _el$18 = _tmpl$10();
				_$insert(_el$18, () => {
					return p.title;
				});
				return _el$18;
			})() : void 0;
		};
	})(), _el$15);
	_$insert(_el$14, () => {
		return p.children;
	}, _el$16);
	_$insert(_el$13, (() => {
		var _c$4 = _$memo(() => {
			return !!p.actions;
		});
		return () => {
			return _c$4() ? (() => {
				var _el$19 = _tmpl$11();
				_$insert(_el$19, () => {
					return p.actions;
				});
				return _el$19;
			})() : void 0;
		};
	})(), _el$17);
	_$effect(() => {
		return {
			e: _$readShallow(["sp-note", NOTE[p.tone ?? "info"]]),
			t: p.tone ?? "info",
			a: p.tone === "danger" ? "alert" : undefined
		};
	}, ({ e, t, a }, _p$) => {
		_$className(_el$13, e, _p$?.e);
		t !== _p$?.t && _$setAttribute(_el$13, "data-tone", t);
		a !== _p$?.a && _$setAttribute(_el$13, "role", a);
	});
	return _el$13;
})());
export const Empty = def("sparrow.empty@1", (p) => (() => {
	var _el$20 = _tmpl$12();
	var _el$21 = _el$20.firstChild;
	var _el$22 = _el$21.nextSibling;
	var _el$23 = _el$22.nextSibling;
	_$insert(_el$20, _$createComponent(Show, {
		get when() {
			return p.icon;
		},
		children: (n) => _$createComponent(Icon, { get name() {
			return n();
		} })
	}), _el$21);
	_$insert(_el$21, () => {
		return p.title;
	});
	_$insert(_el$20, (() => {
		var _c$5 = _$memo(() => {
			return !!p.children;
		});
		return () => {
			return _c$5() ? (() => {
				var _el$24 = _tmpl$13();
				_$insert(_el$24, () => {
					return p.children;
				});
				return _el$24;
			})() : void 0;
		};
	})(), _el$22);
	_$insert(_el$20, (() => {
		var _c$6 = _$memo(() => {
			return !!p.actions;
		});
		return () => {
			return _c$6() ? (() => {
				var _el$25 = _tmpl$14();
				_$insert(_el$25, () => {
					return p.actions;
				});
				return _el$25;
			})() : void 0;
		};
	})(), _el$23);
	return _el$20;
})());
export const Stat = def("sparrow.stat@1", (p) => (() => {
	var _el$26 = _tmpl$15();
	var _el$27 = _el$26.firstChild;
	var _el$28 = _el$27.nextSibling;
	_$insert(_el$27, () => {
		return p.label;
	});
	_$insert(_el$28, () => {
		return p.value;
	});
	_$insert(_el$26, (() => {
		var _c$7 = _$memo(() => {
			return !!p.hint;
		});
		return () => {
			return _c$7() ? (() => {
				var _el$29 = _tmpl$16();
				_$insert(_el$29, () => {
					return p.hint;
				});
				return _el$29;
			})() : void 0;
		};
	})(), null);
	_$effect(() => {
		return {
			e: _$readShallow(["sp-stat", p.tone ? `sp-stat--${p.tone}` : ""]),
			t: p.tone
		};
	}, ({ e, t }, _p$) => {
		_$className(_el$26, e, _p$?.e);
		t !== _p$?.t && _$setAttribute(_el$26, "data-tone", t);
	});
	return _el$26;
})());
export const Props = def("sparrow.props@1", (p) => (() => {
	var _el$30 = _tmpl$17();
	_$insert(_el$30, _$createComponent(For, {
		get each() {
			return p.items;
		},
		children: (item) => [(() => {
			var _el$31 = _tmpl$18();
			_$insert(_el$31, () => {
				return item.label;
			});
			return _el$31;
		})(), (() => {
			var _el$32 = _tmpl$19();
			_$insert(_el$32, () => {
				return item.value;
			});
			_$effect(() => !item.mono, (_v$) => {
				_el$32.classList.toggle("sp-props__plain", _v$);
			});
			return _el$32;
		})()]
	}));
	return _el$30;
})());
export const Rows = def("sparrow.rows@1", (p) => _$memo(() => {
	return _$memo(() => {
		return p.items.length > 0;
	})() ? (() => {
		var _el$33 = _tmpl$20();
		_$insert(_el$33, _$createComponent(For, {
			get each() {
				return p.items;
			},
			children: (item) => (() => {
				var _el$34 = _tmpl$21();
				var _el$35 = _el$34.firstChild;
				var _el$36 = _el$35.nextSibling;
				var _el$37 = _el$36.firstChild;
				var _el$38 = _el$37.nextSibling;
				var _el$39 = _el$36.nextSibling;
				_el$34._$$click = () => item.onOpen?.();
				_$insert(_el$34, _$createComponent(Show, {
					get when() {
						return item.icon;
					},
					children: (n) => _$createComponent(Icon, { get name() {
						return n();
					} })
				}), _el$35);
				_$insert(_el$34, _$createComponent(Show, {
					get when() {
						return item.tone;
					},
					children: (t) => (() => {
						var _el$40 = _tmpl$6();
						_$effect(() => _$readShallow(["sp-dot", DOT[t()]]), (_v$, _$p) => {
							_$className(_el$40, _v$, _$p);
						});
						return _el$40;
					})()
				}), _el$36);
				_$insert(_el$36, (() => {
					var _c$8 = _$memo(() => {
						return !!item.onOpen;
					});
					return () => {
						return _c$8() ? (() => {
							var _el$41 = _tmpl$22();
							_el$41._$$click = (ev) => {
								ev.stopPropagation();
								item.onOpen?.();
							};
							_$insert(_el$41, () => {
								return item.label;
							});
							return _el$41;
						})() : (() => {
							var _el$42 = _tmpl$23();
							_$insert(_el$42, () => {
								return item.label;
							});
							return _el$42;
						})();
					};
				})(), _el$37);
				_$insert(_el$36, (() => {
					var _c$9 = _$memo(() => {
						return !!item.sub;
					});
					return () => {
						return _c$9() ? (() => {
							var _el$43 = _tmpl$24();
							_$insert(_el$43, () => {
								return item.sub;
							});
							return _el$43;
						})() : void 0;
					};
				})(), _el$38);
				_$insert(_el$34, (() => {
					var _c$10 = _$memo(() => {
						return !!(item.end || item.menu?.length);
					});
					return () => {
						return _c$10() ? (() => {
							var _el$44 = _tmpl$25();
							var _el$45 = _el$44.firstChild;
							var _el$46 = _el$45.nextSibling;
							_el$44._$$click = (ev) => ev.stopPropagation();
							_$insert(_el$44, () => {
								return item.end;
							}, _el$45);
							_$insert(_el$44, (() => {
								var _c$11 = _$memo(() => {
									return !!item.menu?.length;
								});
								return () => {
									return _c$11() ? _$createComponent(Menu, {
										get items() {
											return item.menu;
										},
										get label() {
											return `Actions for ${typeof item.label === "string" ? item.label : item.id}`;
										}
									}) : void 0;
								};
							})(), _el$46);
							return _el$44;
						})() : void 0;
					};
				})(), _el$39);
				_$effect(() => !!item.onOpen, (_v$) => {
					_el$34.classList.toggle("sp-list__row--open", _v$);
				});
				return _el$34;
			})()
		}));
		return _el$33;
	})() : p.empty;
}));
const compare = (a, b) => {
	if (a === b) return 0;
	if (a === undefined || a === null) return 1;
	if (b === undefined || b === null) return -1;
	if (a instanceof Date && b instanceof Date) return a.getTime() - b.getTime();
	if (typeof a === "number" && typeof b === "number") return a - b;
	if (typeof a === "boolean" && typeof b === "boolean") return Number(a) - Number(b);
	return String(a).localeCompare(String(b), undefined, { numeric: true });
};
/** `keys` with `key` moved next to `target`: before it, or after it with `after`. */
export function moveKey(keys, key, target, after) {
	if (key === target) return [...keys];
	const out = keys.filter((k) => k !== key);
	const i = out.indexOf(target);
	if (i < 0) return [...keys];
	out.splice(after ? i + 1 : i, 0, key);
	return out;
}
export const Table = def("sparrow.table@1", (p) => {
	const ownSort = cell(undefined);
	const sort = () => p.sort ?? ownSort.get();
	const cellOf = (col, row) => col.value ? col.value(row) : row?.[col.key];
	const rows = createMemo(() => {
		const s = sort();
		if (!s || p.onSort) return p.rows;
		const col = p.columns.find((c) => c.key === s.key);
		if (!col) return p.rows;
		const out = [...p.rows].sort((a, b) => compare(cellOf(col, a), cellOf(col, b)));
		return s.dir === "desc" ? out.reverse() : out;
	});
	const selected = createMemo(() => new Set(p.selected ?? []));
	const toggle = (k) => {
		const next = new Set(selected());
		if (next.has(k)) next.delete(k);
		else next.add(k);
		p.onSelect?.([...next]);
	};
	const allOn = () => p.rows.length > 0 && p.rows.every((r) => selected().has(p.key(r)));
	const sortBy = (key) => {
		const s = sort();
		// Ascending, descending, then back to the rows' own order.
		const next = s?.key !== key ? {
			key,
			dir: "asc"
		} : s.dir === "asc" ? {
			key,
			dir: "desc"
		} : undefined;
		if (p.onSort) p.onSort(next);
		else ownSort.set(next);
	};
	// Reordering: a handle per row while no sort is active. The drop target is read in the drop handler, so it lives
	// in a cell (reads are immediate) rather than a signal.
	const reorderable = () => !!p.onReorder && !sort();
	const dragging = cell(undefined);
	const dropAt = cell(undefined);
	let body;
	const keys = () => p.rows.map((r) => p.key(r));
	const moveTo = (key, target, after) => {
		const next = moveKey(keys(), key, target, after);
		if (next.some((k, i) => k !== keys()[i])) p.onReorder?.(next);
	};
	const endDrag = () => {
		dragging.set(undefined);
		dropAt.set(undefined);
	};
	const onHandleKey = (ev, key) => {
		if (ev.key !== "ArrowUp" && ev.key !== "ArrowDown") return;
		ev.preventDefault();
		const ks = keys();
		const i = ks.indexOf(key);
		const j = ev.key === "ArrowUp" ? i - 1 : i + 1;
		if (j < 0 || j >= ks.length) return;
		moveTo(key, ks[j], ev.key === "ArrowDown");
		// The row's node moves, which can drop focus; put it back on the handle once it has.
		setTimeout(() => body?.querySelector(`tr[data-key="${CSS.escape(key)}"] .sp-table__grip`)?.focus(), 0);
	};
	return _$memo(() => {
		return _$memo(() => {
			return p.rows.length > 0;
		})() ? (() => {
			var _el$47 = _tmpl$26();
			var _el$48 = _el$47.firstChild;
			var _el$49 = _el$48.firstChild;
			var _el$50 = _el$49.firstChild;
			var _el$51 = _el$50.nextSibling;
			var _el$52 = _el$51.nextSibling;
			var _el$53 = _el$52.nextSibling;
			var _el$54 = _el$48.nextSibling;
			_$insert(_el$49, (() => {
				var _c$12 = _$memo(() => {
					return !!reorderable();
				});
				return () => {
					return _c$12() ? _tmpl$27() : void 0;
				};
			})(), _el$50);
			_$insert(_el$49, (() => {
				var _c$13 = _$memo(() => {
					return !!p.onSelect;
				});
				return () => {
					return _c$13() ? (() => {
						var _el$56 = _tmpl$28();
						var _el$57 = _el$56.firstChild;
						var _el$58 = _el$57.firstChild;
						_el$58.addEventListener("change", () => p.onSelect?.(allOn() ? [] : p.rows.map((r) => p.key(r))));
						_$effect(() => allOn(), (_v$) => {
							_el$58.checked = _v$;
						});
						return _el$56;
					})() : void 0;
				};
			})(), _el$51);
			_$insert(_el$49, _$createComponent(For, {
				get each() {
					return p.columns;
				},
				children: (col) => (() => {
					var _el$59 = _tmpl$29();
					_$insert(_el$59, (() => {
						var _c$15 = _$memo(() => {
							return !!col.sortable;
						});
						return () => {
							return _c$15() ? (() => {
								var _el$60 = _tmpl$30();
								var _el$61 = _el$60.firstChild;
								var _el$62 = _el$61.nextSibling;
								_el$60._$$click = () => sortBy(col.key);
								_$insert(_el$60, () => {
									return col.title;
								}, _el$61);
								_$insert(_el$60, (() => {
									var _c$16 = _$memo(() => {
										return sort()?.key === col.key;
									});
									return () => {
										return _c$16() ? _$createComponent(Icon, {
											get name() {
												return sort().dir === "asc" ? "arrow-up" : "arrow-down";
											},
											size: "sm"
										}) : void 0;
									};
								})(), _el$62);
								return _el$60;
							})() : col.title;
						};
					})());
					_$effect(() => {
						return {
							e: _$readShallow(col.width ? { width: col.width } : undefined),
							t: !!(col.align === "end"),
							a: sort()?.key === col.key ? sort().dir === "asc" ? "ascending" : "descending" : undefined
						};
					}, ({ e, t, a }, _p$) => {
						_$style(_el$59, e, _p$?.e);
						t !== _p$?.t && _el$59.classList.toggle("sp-table__end", t);
						a !== _p$?.a && _$setAttribute(_el$59, "aria-sort", a);
					});
					return _el$59;
				})()
			}), _el$52);
			_$insert(_el$49, (() => {
				var _c$14 = _$memo(() => {
					return !!p.menu;
				});
				return () => {
					return _c$14() ? _tmpl$31() : void 0;
				};
			})(), _el$53);
			var _ref$ = body;
			typeof _ref$ === "function" || Array.isArray(_ref$) ? _$ref(() => {
				return _ref$;
			}, _el$54) : body = _el$54;
			_$insert(_el$54, _$createComponent(For, {
				get each() {
					return rows();
				},
				keyed: (r) => p.key(r),
				children: (row) => (() => {
					var _el$64 = _tmpl$32();
					var _el$65 = _el$64.firstChild;
					var _el$66 = _el$65.nextSibling;
					var _el$67 = _el$66.nextSibling;
					var _el$68 = _el$67.nextSibling;
					_el$64.addEventListener("drop", (ev) => {
						ev.preventDefault();
						const from = dragging.peek();
						const at = dropAt.peek();
						endDrag();
						if (from && at) moveTo(from, at.key, at.after);
					});
					_el$64.addEventListener("dragover", (ev) => {
						const from = dragging.peek();
						if (!from) return;
						ev.preventDefault();
						const box = ev.currentTarget.getBoundingClientRect();
						const at = {
							key: p.key(row()),
							after: ev.clientY > box.top + box.height / 2
						};
						const cur = dropAt.peek();
						if (cur?.key !== at.key || cur.after !== at.after) dropAt.set(at);
					});
					_el$64._$$click = () => p.onOpen?.(row());
					_$insert(_el$64, (() => {
						var _c$17 = _$memo(() => {
							return !!reorderable();
						});
						return () => {
							return _c$17() ? (() => {
								var _el$69 = _tmpl$33();
								var _el$70 = _el$69.firstChild;
								_el$69._$$click = (ev) => ev.stopPropagation();
								_el$70.addEventListener("dragend", endDrag);
								_el$70.addEventListener("dragstart", (ev) => {
									dragging.set(p.key(row()));
									if (ev.dataTransfer) {
										ev.dataTransfer.effectAllowed = "move";
										ev.dataTransfer.setData("text/plain", p.key(row()));
										const tr = ev.currentTarget.closest("tr");
										if (tr) ev.dataTransfer.setDragImage(tr, 16, 16);
									}
								});
								_el$70._$$keydown = (ev) => onHandleKey(ev, p.key(row()));
								_$insert(_el$70, _$createComponent(Icon, {
									name: "grip",
									size: "sm"
								}));
								return _el$69;
							})() : void 0;
						};
					})(), _el$65);
					_$insert(_el$64, (() => {
						var _c$18 = _$memo(() => {
							return !!p.onSelect;
						});
						return () => {
							return _c$18() ? (() => {
								var _el$71 = _tmpl$34();
								var _el$72 = _el$71.firstChild;
								var _el$73 = _el$72.firstChild;
								_el$71._$$click = (ev) => ev.stopPropagation();
								_el$73.addEventListener("change", () => toggle(p.key(row())));
								_$effect(() => selected().has(p.key(row())), (_v$) => {
									_el$73.checked = _v$;
								});
								return _el$71;
							})() : void 0;
						};
					})(), _el$66);
					_$insert(_el$64, _$createComponent(For, {
						get each() {
							return p.columns;
						},
						children: (col) => (() => {
							var _el$74 = _tmpl$35();
							_$insert(_el$74, _$createComponent(Show, {
								get when() {
									return col.render;
								},
								get fallback() {
									return _$createComponent(Show, {
										get when() {
											return col.spec;
										},
										get fallback() {
											return textOf(cellOf(col, row()));
										},
										children: (spec) => _$createComponent(Value, {
											get spec() {
												return spec();
											},
											get value() {
												return cellOf(col, row());
											}
										})
									});
								},
								children: (render) => _$memo(() => {
									return render()(row());
								})
							}));
							_$effect(() => !!(col.align === "end"), (_v$) => {
								_el$74.classList.toggle("sp-table__end", _v$);
							});
							return _el$74;
						})()
					}), _el$67);
					_$insert(_el$64, _$createComponent(Show, {
						get when() {
							return p.menu;
						},
						children: (menu) => (() => {
							var _el$75 = _tmpl$36();
							_el$75._$$click = (ev) => ev.stopPropagation();
							_$insert(_el$75, _$createComponent(Menu, {
								get items() {
									return menu()(row());
								},
								label: "Row actions"
							}));
							return _el$75;
						})()
					}), _el$68);
					_$effect(() => {
						return {
							e: p.key(row()),
							t: selected().has(p.key(row())) ? "" : undefined,
							a: dragging.get() === p.key(row()) ? "" : undefined,
							o: !!p.onOpen,
							i: !!selected().has(p.key(row())),
							n: !!(dragging.get() === p.key(row())),
							s: !!(dropAt.get()?.key === p.key(row()) && !dropAt.get().after),
							h: !!(dropAt.get()?.key === p.key(row()) && dropAt.get().after)
						};
					}, ({ e, t, a, o, i, n, s, h }, _p$) => {
						e !== _p$?.e && _$setAttribute(_el$64, "data-key", e);
						t !== _p$?.t && _$setAttribute(_el$64, "data-selected", t);
						a !== _p$?.a && _$setAttribute(_el$64, "data-dragging", a);
						o !== _p$?.o && _el$64.classList.toggle("sp-table__row--open", o);
						i !== _p$?.i && _el$64.classList.toggle("sp-table__row--selected", i);
						n !== _p$?.n && _el$64.classList.toggle("sp-table__row--dragging", n);
						s !== _p$?.s && _el$64.classList.toggle("sp-table__row--drop-before", s);
						h !== _p$?.h && _el$64.classList.toggle("sp-table__row--drop-after", h);
					});
					return _el$64;
				})()
			}));
			return _el$47;
		})() : p.empty;
	});
});
function textOf(v) {
	if (v === undefined || v === null) return "";
	if (v instanceof Date) return v.toLocaleString();
	if (typeof v === "object") return json(v);
	return String(v);
}
function json(v, space) {
	try {
		return JSON.stringify(v, (_k, x) => typeof x === "bigint" ? x.toString() : x instanceof Uint8Array ? `0x${[...x].map((b) => b.toString(16).padStart(2, "0")).join("")}` : x, space) ?? "";
	} catch {
		return String(v);
	}
}
export const Value = def("sparrow.value@1", (p) => {
	const shown = () => {
		const v = p.value;
		const s = p.spec;
		if (v === undefined || v === null || v === "") return _tmpl$37();
		switch (s.kind) {
			case "boolean": return v ? "Yes" : "No";
			case "secret": return "••••••";
			case "enum": {
				const o = s.options?.find((x) => x.value === v);
				return o?.tone ? _$createComponent(Badge, {
					get tone() {
						return o.tone;
					},
					get children() {
						return o.label ?? o.value;
					}
				}) : o?.label ?? String(v);
			}
			case "number": return typeof v === "number" ? `${v.toLocaleString()}${s.unit ? ` ${s.unit}` : ""}` : String(v);
			case "bytes": return typeof v === "number" ? bytesText(v) : String(v);
			case "datetime": return v instanceof Date ? v.toLocaleString() : String(v);
			case "tags": return Array.isArray(v) ? (() => {
				var _el$77 = _tmpl$38();
				_$insert(_el$77, _$createComponent(For, {
					each: v,
					children: (t) => (() => {
						var _el$78 = _tmpl$39();
						_$insert(_el$78, () => {
							return String(t);
						});
						return _el$78;
					})()
				}));
				return _el$77;
			})() : String(v);
			case "json":
				var _el$79 = _tmpl$40();
				_$insert(_el$79, () => {
					return json(v);
				});
				return _el$79;
			default: return typeof v === "string" ? v : textOf(v);
		}
	};
	var _el$80 = _tmpl$6();
	_$insert(_el$80, shown);
	_$effect(() => !!p.spec.mono, (_v$) => {
		_el$80.classList.toggle("sp-mono", _v$);
	});
	return _el$80;
});
// ---------------------------------------------------------------------------------------------------------------
// Fields and forms
// ---------------------------------------------------------------------------------------------------------------
export const Field = def("sparrow.field@1", (p) => {
	const label = () => (() => {
		var _el$81 = _tmpl$41();
		var _el$82 = _el$81.firstChild;
		var _el$83 = _el$82.nextSibling;
		_$insert(_el$81, () => {
			return p.label;
		}, _el$82);
		_$insert(_el$81, (() => {
			var _c$19 = _$memo(() => {
				return !!p.required;
			});
			return () => {
				return _c$19() ? _tmpl$42() : void 0;
			};
		})(), _el$83);
		_$effect(() => p.for, (_v$) => {
			_$setAttribute(_el$81, "for", _v$);
		});
		return _el$81;
	})();
	const notes = () => [_$memo(() => {
		return _$memo(() => {
			return !!p.error;
		})() ? (() => {
			var _el$85 = _tmpl$43();
			_$insert(_el$85, () => {
				return p.error;
			});
			return _el$85;
		})() : void 0;
	}), _$memo(() => {
		return _$memo(() => {
			return !!(p.help && !p.error);
		})() ? (() => {
			var _el$86 = _tmpl$44();
			_$insert(_el$86, () => {
				return p.help;
			});
			return _el$86;
		})() : void 0;
	})];
	return _$memo(() => {
		return _$memo(() => {
			return !!p.inline;
		})() ? (() => {
			var _el$87 = _tmpl$45();
			var _el$88 = _el$87.firstChild;
			var _el$89 = _el$88.nextSibling;
			var _el$90 = _el$89.firstChild;
			var _el$91 = _el$90.nextSibling;
			_$insert(_el$88, () => {
				return p.children;
			});
			_$insert(_el$89, label, _el$90);
			_$insert(_el$89, notes, _el$91);
			_$effect(() => {
				return {
					e: !!p.error,
					t: p.error ? "" : undefined
				};
			}, ({ e, t }, _p$) => {
				e !== _p$?.e && _el$87.classList.toggle("sp-field--error", e);
				t !== _p$?.t && _$setAttribute(_el$87, "data-invalid", t);
			});
			return _el$87;
		})() : (() => {
			var _el$92 = _tmpl$46();
			var _el$93 = _el$92.firstChild;
			var _el$94 = _el$93.nextSibling;
			var _el$95 = _el$94.nextSibling;
			_$insert(_el$92, label, _el$93);
			_$insert(_el$92, () => {
				return p.children;
			}, _el$94);
			_$insert(_el$92, notes, _el$95);
			_$effect(() => {
				return {
					e: !!p.error,
					t: p.error ? "" : undefined
				};
			}, ({ e, t }, _p$) => {
				e !== _p$?.e && _el$92.classList.toggle("sp-field--error", e);
				t !== _p$?.t && _$setAttribute(_el$92, "data-invalid", t);
			});
			return _el$92;
		})();
	});
});
/** Fields in runs: consecutive switches together, so a form can lay them out as a grid. */
export function fieldRuns(fields) {
	const runs = [];
	for (const f of fields) {
		const sw = f.kind === "boolean";
		const last = runs.at(-1);
		if (last && last.switches === sw) last.fields.push(f);
		else runs.push({
			switches: sw,
			fields: [f]
		});
	}
	return runs;
}
const inputClass = (p, extra) => ["sp-input", {
	"sp-input--error": !!p.invalid,
	"sp-mono": !!p.spec.mono,
	...extra
}];
const textControl = (type) => (p) => (() => {
	var _el$96 = _tmpl$47();
	_el$96._$$input = (ev) => p.onChange(ev.currentTarget.value);
	_$setAttribute(_el$96, "type", type);
	_$setAttribute(_el$96, "autocomplete", type === "password" ? "new-password" : "off");
	_$effect(() => {
		return {
			e: p.id,
			t: _$readShallow(inputClass(p)),
			a: p.value ?? "",
			o: p.spec.placeholder ?? (p.spec.stored ? "Stored; type to replace" : ""),
			i: p.spec.readOnly,
			n: p.spec.maxLength,
			s: p.invalid ? "true" : undefined,
			h: _$heldRead()
		};
	}, ({ e, t, a, o, i, n, s, h }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$96, "id", e);
		_$className(_el$96, t, _p$?.t);
		(a !== _p$?.a || !h) && _$setProperty(_el$96, "value", a);
		o !== _p$?.o && _$setAttribute(_el$96, "placeholder", o);
		i !== _p$?.i && _$setAttribute(_el$96, "readonly", i);
		n !== _p$?.n && _$setAttribute(_el$96, "maxlength", n);
		s !== _p$?.s && _$setAttribute(_el$96, "aria-invalid", s);
	});
	return _el$96;
})();
const pad = (n) => String(n).padStart(2, "0");
const localDateTime = (d) => d && !Number.isNaN(d.getTime()) ? `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}` : "";
/** How far along its track a slider's value sits, as a percentage for the filled part. */
const fillOf = (v, min = 0, max = 100) => `${max > min ? Math.min(100, Math.max(0, ((v ?? min) - min) / (max - min) * 100)) : 0}%`;
/** An enum's choices for the select; one that is not required can be set back to nothing. */
const enumItems = (spec) => [...spec.required ? [] : [{
	value: "",
	label: spec.placeholder ?? "None"
}], ...(spec.options ?? []).map((o) => ({
	value: o.value,
	label: o.label ?? o.value
}))];
/** The units a bytes field is typed in. */
const BYTE_UNITS = [
	["MiB", 2 ** 20],
	["GiB", 2 ** 30],
	["TiB", 2 ** 40]
];
/** The unit a size reads best in: the largest it is a whole number of, GiB for nothing yet. */
const unitOf = (v) => {
	if (!v) return 1;
	for (let i = BYTE_UNITS.length - 1; i >= 0; i--) if (v % BYTE_UNITS[i][1] === 0) return i;
	return 0;
};
/** 4294967296 → "4 GiB". */
export function bytesText(v) {
	if (v < 2 ** 20) return `${v.toLocaleString()} B`;
	const i = Math.max(0, BYTE_UNITS.findLastIndex(([, m]) => v >= m));
	return `${+(v / BYTE_UNITS[i][1]).toFixed(2)} ${BYTE_UNITS[i][0]}`;
}
const CONTROLS = {
	text: textControl("text"),
	secret: textControl("password"),
	longtext: (p) => (() => {
		var _el$97 = _tmpl$48();
		_el$97._$$input = (ev) => p.onChange(ev.currentTarget.value);
		_$effect(() => {
			return {
				e: p.id,
				t: _$readShallow(inputClass(p, { "sp-input--area": true })),
				a: p.value ?? "",
				o: p.spec.placeholder,
				i: p.spec.readOnly,
				n: p.spec.maxLength,
				s: p.invalid ? "true" : undefined,
				h: _$heldRead()
			};
		}, ({ e, t, a, o, i, n, s, h }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$97, "id", e);
			_$className(_el$97, t, _p$?.t);
			(a !== _p$?.a || !h) && (_el$97.value = a ?? "");
			o !== _p$?.o && _$setAttribute(_el$97, "placeholder", o);
			i !== _p$?.i && _$setAttribute(_el$97, "readonly", i);
			n !== _p$?.n && _$setAttribute(_el$97, "maxlength", n);
			s !== _p$?.s && _$setAttribute(_el$97, "aria-invalid", s);
		});
		return _el$97;
	})(),
	number: (p) => (() => {
		var _el$98 = _tmpl$49();
		var _el$99 = _el$98.firstChild;
		_el$99._$$input = (ev) => {
			const raw = ev.currentTarget.value;
			p.onChange(raw === "" ? undefined : Number(raw));
		};
		_$insert(_el$98, (() => {
			var _c$20 = _$memo(() => {
				return !!(p.spec.slider || p.spec.unit);
			});
			return () => {
				return _c$20() ? (() => {
					var _el$100 = _tmpl$50();
					var _el$101 = _el$100.firstChild;
					var _el$102 = _el$101.nextSibling;
					_$insert(_el$100, (() => {
						var _c$21 = _$memo(() => {
							return !!p.spec.slider;
						});
						return () => {
							return _c$21() ? p.value ?? "" : "";
						};
					})(), _el$101);
					_$insert(_el$100, (() => {
						var _c$22 = _$memo(() => {
							return !!p.spec.unit;
						});
						return () => {
							return _c$22() ? ` ${p.spec.unit}` : "";
						};
					})(), _el$102);
					_$effect(() => _$readShallow(p.spec.slider ? "sp-range__value" : "sp-muted"), (_v$, _$p) => {
						_$className(_el$100, _v$, _$p);
					});
					return _el$100;
				})() : void 0;
			};
		})(), null);
		_$effect(() => {
			return {
				e: p.id,
				t: p.spec.slider ? "range" : "number",
				a: _$readShallow(p.spec.slider ? "sp-range" : inputClass(p)),
				o: p.value ?? "",
				i: p.spec.min,
				n: p.spec.max,
				s: p.spec.step ?? "any",
				h: p.spec.placeholder,
				r: p.spec.readOnly,
				d: p.spec.slider && p.spec.readOnly,
				l: _$readShallow(p.spec.slider ? { "--sp-fill": fillOf(p.value, p.spec.min, p.spec.max) } : undefined),
				u: p.invalid ? "true" : undefined,
				c: _$heldRead()
			};
		}, ({ e, t, a, o, i, n, s, h, r, d, l, u, c }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$99, "id", e);
			t !== _p$?.t && _$setAttribute(_el$99, "type", t);
			_$className(_el$99, a, _p$?.a);
			(o !== _p$?.o || !c) && _$setProperty(_el$99, "value", o);
			i !== _p$?.i && _$setAttribute(_el$99, "min", i);
			n !== _p$?.n && _$setAttribute(_el$99, "max", n);
			s !== _p$?.s && _$setAttribute(_el$99, "step", s);
			h !== _p$?.h && _$setAttribute(_el$99, "placeholder", h);
			r !== _p$?.r && _$setAttribute(_el$99, "readonly", r);
			d !== _p$?.d && _$setAttribute(_el$99, "disabled", d);
			_$style(_el$99, l, _p$?.l);
			u !== _p$?.u && _$setAttribute(_el$99, "aria-invalid", u);
		});
		return _el$98;
	})(),
	bytes: (p) => {
		// The number is typed in the unit shown; switching the unit keeps the number and changes the size.
		const [unit, setUnit] = createSignal(untrack(() => unitOf(p.value)));
		const shown = () => p.value === undefined ? "" : String(+(p.value / BYTE_UNITS[unit()][1]).toFixed(3));
		const set = (raw, i = unit()) => p.onChange(raw === "" ? undefined : Math.round(Number(raw) * BYTE_UNITS[i][1]));
		var _el$103 = _tmpl$51();
		var _el$104 = _el$103.firstChild;
		var _el$105 = _el$104.nextSibling;
		_el$104._$$input = (ev) => set(ev.currentTarget.value);
		_$insert(_el$105, _$createComponent(For, {
			each: BYTE_UNITS,
			children: ([u], i) => (() => {
				var _el$106 = _tmpl$52();
				_el$106._$$click = () => {
					const n = shown();
					setUnit(i());
					if (n !== "") set(n, i());
				};
				_$insert(_el$106, u);
				_$effect(() => {
					return {
						e: i() === unit() ? "true" : "false",
						t: p.spec.readOnly
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$106, "aria-checked", e);
					t !== _p$?.t && _$setAttribute(_el$106, "disabled", t);
				});
				return _el$106;
			})()
		}));
		_$effect(() => {
			return {
				e: p.id,
				t: _$readShallow(inputClass(p)),
				a: shown(),
				o: p.spec.placeholder,
				i: p.spec.readOnly,
				n: p.invalid ? "true" : undefined,
				s: _$heldRead()
			};
		}, ({ e, t, a, o, i, n, s }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$104, "id", e);
			_$className(_el$104, t, _p$?.t);
			(a !== _p$?.a || !s) && (_el$104.value = a ?? "");
			o !== _p$?.o && _$setAttribute(_el$104, "placeholder", o);
			i !== _p$?.i && _$setAttribute(_el$104, "readonly", i);
			n !== _p$?.n && _$setAttribute(_el$104, "aria-invalid", n);
		});
		return _el$103;
	},
	boolean: (p) => (() => {
		var _el$107 = _tmpl$53();
		var _el$108 = _el$107.firstChild;
		var _el$109 = _el$108.nextSibling;
		_el$108.addEventListener("change", (ev) => p.onChange(ev.currentTarget.checked));
		_$insert(_el$109, () => {
			return p.value ? "On" : "Off";
		});
		_$effect(() => {
			return {
				e: p.id,
				t: !!p.value,
				a: p.spec.readOnly,
				o: _$heldRead()
			};
		}, ({ e, t, a, o }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$108, "id", e);
			(t !== _p$?.t || !o) && (_el$108.checked = t);
			a !== _p$?.a && _$setAttribute(_el$108, "disabled", a);
		});
		return _el$107;
	})(),
	enum: (p) => _$memo(() => {
		return _$memo(() => {
			return !!p.spec.segmented;
		})() ? (() => {
			var _el$110 = _tmpl$54();
			_$insert(_el$110, _$createComponent(For, {
				get each() {
					return p.spec.options ?? [];
				},
				children: (o) => (() => {
					var _el$111 = _tmpl$52();
					_el$111._$$click = () => p.onChange(o.value);
					_$insert(_el$111, () => {
						return o.label ?? o.value;
					});
					_$effect(() => {
						return {
							e: o.value === p.value ? "true" : "false",
							t: o.value === p.value ? "true" : "false",
							a: p.spec.readOnly
						};
					}, ({ e, t, a }, _p$) => {
						e !== _p$?.e && _$setAttribute(_el$111, "aria-checked", e);
						t !== _p$?.t && _$setAttribute(_el$111, "aria-selected", t);
						a !== _p$?.a && _$setAttribute(_el$111, "disabled", a);
					});
					return _el$111;
				})()
			}));
			_$effect(() => p.id, (_v$) => {
				_$setAttribute(_el$110, "id", _v$);
			});
			return _el$110;
		})() : _$createComponent(SelectRoot, {
			get items() {
				return enumItems(p.spec);
			},
			get presentation() {
				return sheetOr("popover");
			},
			get value() {
				return p.value || "";
			},
			get placeholder() {
				return p.spec.placeholder ?? "Choose…";
			},
			get disabled() {
				return p.spec.readOnly;
			},
			onValueChange: (v) => p.onChange(v ?? ""),
			get children() {
				return [_$createComponent(SelectTrigger, {
					get id() {
						return p.id;
					},
					get "class"() {
						return [inputClass(p), "sp-select"];
					},
					get "aria-invalid"() {
						return p.invalid ? "true" : undefined;
					},
					get children() {
						return [_$createComponent(SelectValue, { class: "sp-select__value" }), _$createComponent(Icon, {
							name: "chevron-down",
							size: "sm"
						})];
					}
				}), _$createComponent(SelectContent, {
					class: "sp-ui sp-menu sp-select__list",
					sideOffset: 4,
					get children() {
						return _$createComponent(For, {
							get each() {
								return enumItems(p.spec);
							},
							children: (o) => _$createComponent(SelectItem, {
								get value() {
									return o.value;
								},
								get label() {
									return o.label;
								},
								class: "sp-menu__item sp-select__item",
								get children() {
									return [(() => {
										var _el$112 = _tmpl$6();
										_$insert(_el$112, () => {
											return o.label;
										});
										_$effect(() => !!(o.value === ""), (_v$) => {
											_el$112.classList.toggle("sp-muted", _v$);
										});
										return _el$112;
									})(), _$createComponent(SelectItemIndicator, {
										class: "sp-select__check",
										get children() {
											return _$createComponent(Icon, {
												name: "check",
												size: "sm"
											});
										}
									})];
								}
							})
						});
					}
				})];
			}
		});
	}),
	date: (p) => (() => {
		var _el$113 = _tmpl$55();
		_el$113._$$input = (ev) => p.onChange(ev.currentTarget.value);
		_$effect(() => {
			return {
				e: p.id,
				t: _$readShallow(inputClass(p)),
				a: p.value ?? "",
				o: p.spec.format,
				i: p.spec.readOnly,
				n: _$heldRead()
			};
		}, ({ e, t, a, o, i, n }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$113, "id", e);
			_$className(_el$113, t, _p$?.t);
			(a !== _p$?.a || !n) && (_el$113.value = a ?? "");
			o !== _p$?.o && _$setAttribute(_el$113, "min", o);
			i !== _p$?.i && _$setAttribute(_el$113, "readonly", i);
		});
		return _el$113;
	})(),
	datetime: (p) => (() => {
		var _el$114 = _tmpl$56();
		_el$114._$$input = (ev) => {
			const raw = ev.currentTarget.value;
			p.onChange(raw ? new Date(raw) : undefined);
		};
		_$effect(() => {
			return {
				e: p.id,
				t: _$readShallow(inputClass(p)),
				a: localDateTime(p.value),
				o: p.spec.readOnly,
				i: p.invalid ? "true" : undefined,
				n: _$heldRead()
			};
		}, ({ e, t, a, o, i, n }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$114, "id", e);
			_$className(_el$114, t, _p$?.t);
			(a !== _p$?.a || !n) && (_el$114.value = a ?? "");
			o !== _p$?.o && _$setAttribute(_el$114, "readonly", o);
			i !== _p$?.i && _$setAttribute(_el$114, "aria-invalid", i);
		});
		return _el$114;
	})(),
	tags: (p) => {
		const [draft, setDraft] = createSignal(undefined);
		var _el$115 = _tmpl$57();
		_el$115.addEventListener("blur", () => setDraft(undefined));
		_el$115._$$input = (ev) => {
			const raw = ev.currentTarget.value;
			setDraft(raw);
			p.onChange(raw.split(",").map((t) => t.trim()).filter(Boolean));
		};
		_$effect(() => {
			return {
				e: p.id,
				t: _$readShallow(inputClass(p)),
				a: draft() ?? (p.value ?? []).join(", "),
				o: p.spec.placeholder ?? "Comma-separated",
				i: p.spec.readOnly,
				n: _$heldRead()
			};
		}, ({ e, t, a, o, i, n }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$115, "id", e);
			_$className(_el$115, t, _p$?.t);
			(a !== _p$?.a || !n) && (_el$115.value = a ?? "");
			o !== _p$?.o && _$setAttribute(_el$115, "placeholder", o);
			i !== _p$?.i && _$setAttribute(_el$115, "readonly", i);
		});
		return _el$115;
	},
	json: (p) => {
		const [draft, setDraft] = createSignal(undefined);
		const shown = () => draft() ?? (p.value instanceof JsonText ? p.value.text : p.value === undefined ? "" : json(p.value, 2));
		var _el$116 = _tmpl$58();
		_el$116._$$input = (ev) => {
			const raw = ev.currentTarget.value;
			setDraft(raw);
			if (raw.trim() === "") return p.onChange(undefined);
			try {
				p.onChange(JSON.parse(raw));
			} catch (e) {
				p.onChange(new JsonText(raw, `Not valid JSON: ${e instanceof Error ? e.message : String(e)}`));
			}
		};
		_$effect(() => {
			return {
				e: p.id,
				t: _$readShallow(inputClass(p, {
					"sp-input--area": true,
					"sp-mono": true
				})),
				a: shown(),
				o: p.spec.readOnly,
				i: p.invalid ? "true" : undefined,
				n: _$heldRead()
			};
		}, ({ e, t, a, o, i, n }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$116, "id", e);
			_$className(_el$116, t, _p$?.t);
			(a !== _p$?.a || !n) && (_el$116.value = a ?? "");
			o !== _p$?.o && _$setAttribute(_el$116, "readonly", o);
			i !== _p$?.i && _$setAttribute(_el$116, "aria-invalid", i);
		});
		return _el$116;
	}
};
/** The controls as parts, by kind. */
export const Controls = Object.fromEntries(FIELD_KINDS.map((k) => [k, def(`sparrow.field.${k}@1`, CONTROLS[k])]));
/** The control for a spec's kind; a kind no part is registered for draws as json, or text for a string. */
export function Control(p) {
	const part = createMemo(() => {
		const name = `sparrow.field.${p.spec.kind}@1`;
		if (PART_NAME.test(name) && root.parts.has(name)) return root.parts.component(name);
		return typeof p.value === "string" ? Controls.text : Controls.json;
	});
	return _$createComponent(Dynamic, _$mergeProps({ get component() {
		return part();
	} }, p));
}
export const Form = def("sparrow.form@1", (p) => {
	// Cells, not signals: two changes in one tick (a control setting two fields) must both land.
	const values = cell(untrack(() => ({ ...p.value ?? {} })));
	const value = () => values.get();
	const shownCell = cell({});
	const shown = () => shownCell.get();
	const [error, setError] = createSignal("");
	const [busy, setBusy] = createSignal(false);
	const base = createUniqueId();
	const problems = () => ({
		...p.problems ?? {},
		...shown()
	});
	const change = (key, v) => {
		const next = {
			...values.peek(),
			[key]: v
		};
		values.set(next);
		const { [key]: gone, ...rest } = shownCell.peek();
		if (gone) shownCell.set(rest);
		p.onChange?.(next);
	};
	const submit = async (ev) => {
		ev.preventDefault();
		if (busy()) return;
		const v = values.peek();
		const found = validate(p.fields, v);
		shownCell.set(found);
		if (Object.keys(found).length > 0) return;
		setError("");
		setBusy(true);
		try {
			await p.onSubmit(v);
		} catch (e) {
			setError(e instanceof Error ? e.message : String(e));
		} finally {
			setBusy(false);
		}
	};
	var _el$117 = _tmpl$59();
	var _el$118 = _el$117.firstChild;
	var _el$119 = _el$118.nextSibling;
	_el$117.addEventListener("submit", (ev) => void submit(ev));
	_$insert(_el$117, _$createComponent(For, {
		get each() {
			return fieldRuns(p.fields);
		},
		children: (run) => {
			const fields = () => _$createComponent(For, {
				get each() {
					return run.fields;
				},
				children: (f) => _$createComponent(Field, {
					get inline() {
						return run.switches;
					},
					get label() {
						return titleOf(f);
					},
					get help() {
						return f.help;
					},
					get error() {
						return problems()[f.key];
					},
					get required() {
						return f.required;
					},
					get "for"() {
						return `${base}-${f.key}`;
					},
					get children() {
						return _$createComponent(Control, {
							get id() {
								return `${base}-${f.key}`;
							},
							spec: f,
							get value() {
								return value()[f.key];
							},
							get invalid() {
								return !!problems()[f.key];
							},
							onChange: (v) => change(f.key, v)
						});
					}
				})
			});
			return run.switches ? (() => {
				var _el$120 = _tmpl$60();
				_$insert(_el$120, fields);
				return _el$120;
			})() : fields();
		}
	}), _el$118);
	_$insert(_el$117, (() => {
		var _c$23 = _$memo(() => {
			return !!error();
		});
		return () => {
			return _c$23() ? _$createComponent(Callout, {
				tone: "danger",
				get children() {
					return error();
				}
			}) : void 0;
		};
	})(), _el$119);
	_$insert(_el$119, _$createComponent(Button, {
		type: "submit",
		variant: "primary",
		get busy() {
			return busy();
		},
		get children() {
			return p.submit ?? "Save";
		}
	}));
	_$effect(() => busy() ? "" : undefined, (_v$) => {
		_$setAttribute(_el$117, "data-busy", _v$);
	});
	return _el$117;
});
// ---------------------------------------------------------------------------------------------------------------
// Dialogs and toasts
// ---------------------------------------------------------------------------------------------------------------
export const Dialog = def("sparrow.dialog@1", (p) => _$createComponent(DialogRoot, {
	get open() {
		return p.open;
	},
	get presentation() {
		return sheetOr("dialog");
	},
	onOpenChange: (next) => {
		if (!next) p.onClose();
	},
	get children() {
		return [_$createComponent(DialogBackdrop, { class: "sp-ui sp-scrim sp-scrim--center" }), _$createComponent(DialogContent, {
			get "class"() {
				return ["sp-ui sp-dialog", `sp-dialog--${p.size ?? "md"}`];
			},
			"data-part": "dialog",
			get "data-size"() {
				return p.size ?? "md";
			},
			get children() {
				return [
					(() => {
						var _el$121 = _tmpl$61();
						var _el$122 = _el$121.firstChild;
						var _el$123 = _el$122.firstChild;
						var _el$124 = _el$123.nextSibling;
						_$insert(_el$122, _$createComponent(DialogTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}), _el$123);
						_$insert(_el$122, (() => {
							var _c$24 = _$memo(() => {
								return !!p.description;
							});
							return () => {
								return _c$24() ? _$createComponent(DialogDescription, {
									class: "sp-dialog__sub",
									get children() {
										return p.description;
									}
								}) : void 0;
							};
						})(), _el$124);
						_$insert(_el$121, _$createComponent(IconButton, {
							icon: "x",
							label: "Close",
							onClick: () => p.onClose()
						}), null);
						return _el$121;
					})(),
					_$createComponent(Show, {
						get when() {
							return p.children;
						},
						get children() {
							var _el$125 = _tmpl$62();
							_$insert(_el$125, () => {
								return p.children;
							});
							return _el$125;
						}
					}),
					_$createComponent(Show, {
						get when() {
							return p.footer;
						},
						get children() {
							var _el$126 = _tmpl$63();
							_$insert(_el$126, () => {
								return p.footer;
							});
							return _el$126;
						}
					})
				];
			}
		})];
	}
}));
// A flow owns the window while it is open, as the sign-in does. Esc leaves it, unless something inside it (a select's
// list, say) took the key first.
function FlowFrame(p) {
	const at = createMemo(() => (p.steps ?? []).findIndex((s) => s.id === p.step));
	const titleId = createUniqueId();
	var _el$127 = _tmpl$64();
	var _el$128 = _el$127.firstChild;
	var _el$129 = _el$128.firstChild;
	var _el$130 = _el$129.nextSibling;
	var _el$131 = _el$130.nextSibling;
	var _el$132 = _el$128.nextSibling;
	var _el$133 = _el$132.firstChild;
	var _el$134 = _el$133.firstChild;
	var _el$135 = _el$134.nextSibling;
	var _el$136 = _el$135.nextSibling;
	var _el$137 = _el$136.nextSibling;
	_el$127._$$keydown = (ev) => {
		if (ev.key !== "Escape" || ev.defaultPrevented) return;
		ev.preventDefault();
		p.onClose();
	};
	_$setAttribute(_el$127, "aria-labelledby", titleId);
	_$ref(() => {
		return (el) => queueMicrotask(() => {
			if (!el.contains(document.activeElement)) el.focus();
		});
	}, _el$127);
	_$setAttribute(_el$130, "id", titleId);
	_$insert(_el$130, () => {
		return p.title;
	});
	_$insert(_el$131, _$createComponent(Button, {
		variant: "ghost",
		onClick: () => p.onClose(),
		get children() {
			return p.closeLabel ?? "Cancel";
		}
	}));
	_$insert(_el$127, (() => {
		var _c$25 = _$memo(() => {
			return !!p.steps?.length;
		});
		return () => {
			return _c$25() ? (() => {
				var _el$138 = _tmpl$65();
				_$insert(_el$138, _$createComponent(For, {
					get each() {
						return p.steps;
					},
					children: (s, i) => (() => {
						var _el$139 = _tmpl$66();
						var _el$140 = _el$139.firstChild;
						var _el$141 = _el$140.nextSibling;
						_$insert(_el$140, (() => {
							var _c$29 = _$memo(() => {
								return i() < at();
							});
							return () => {
								return _c$29() ? _$createComponent(Icon, {
									name: "check",
									size: "sm"
								}) : i() + 1;
							};
						})());
						_$insert(_el$141, () => {
							return s.label;
						});
						_$effect(() => {
							return {
								e: _$readShallow([
									"sp-flow__step",
									i() < at() && "sp-flow__step--done",
									i() === at() && "sp-flow__step--here"
								]),
								t: i() === at() ? "step" : undefined
							};
						}, ({ e, t }, _p$) => {
							_$className(_el$139, e, _p$?.e);
							t !== _p$?.t && _$setAttribute(_el$139, "aria-current", t);
						});
						return _el$139;
					})()
				}));
				return _el$138;
			})() : void 0;
		};
	})(), _el$132);
	_$insert(_el$133, (() => {
		var _c$26 = _$memo(() => {
			return !!p.heading;
		});
		return () => {
			return _c$26() ? (() => {
				var _el$142 = _tmpl$67();
				_$insert(_el$142, () => {
					return p.heading;
				});
				return _el$142;
			})() : void 0;
		};
	})(), _el$134);
	_$insert(_el$133, (() => {
		var _c$27 = _$memo(() => {
			return !!p.description;
		});
		return () => {
			return _c$27() ? (() => {
				var _el$143 = _tmpl$68();
				_$insert(_el$143, () => {
					return p.description;
				});
				return _el$143;
			})() : void 0;
		};
	})(), _el$135);
	_$insert(_el$133, () => {
		return p.children;
	}, _el$136);
	_$insert(_el$133, (() => {
		var _c$28 = _$memo(() => {
			return !!(p.footer || p.onBack);
		});
		return () => {
			return _c$28() ? (() => {
				var _el$144 = _tmpl$69();
				var _el$145 = _el$144.firstChild;
				var _el$146 = _el$145.firstChild;
				var _el$147 = _el$146.nextSibling;
				_$insert(_el$145, (() => {
					var _c$30 = _$memo(() => {
						return !!p.onBack;
					});
					return () => {
						return _c$30() ? (() => {
							var _el$148 = _tmpl$70();
							_$insert(_el$148, _$createComponent(Button, {
								icon: "back",
								onClick: () => p.onBack?.(),
								children: "Back"
							}));
							return _el$148;
						})() : void 0;
					};
				})(), _el$146);
				_$insert(_el$145, () => {
					return p.footer;
				}, _el$147);
				return _el$144;
			})() : void 0;
		};
	})(), _el$137);
	_$effect(() => {
		return {
			e: p.size ?? "md",
			t: _$readShallow(["sp-flow__stage", p.size === "full" && "sp-flow__stage--full"]),
			a: ["sp-flow__card", `sp-flow__card--${p.size ?? "md"}`]
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$127, "data-size", e);
		_$className(_el$132, t, _p$?.t);
		_$className(_el$133, a, _p$?.a);
	});
	return _el$127;
}
export const Flow = def("sparrow.flow@1", (p) => _$memo(() => {
	return _$memo(() => {
		return !!p.open;
	})() ? _$createComponent(Portal, { get children() {
		return _$createComponent(FlowFrame, p);
	} }) : void 0;
}));
export const Confirm = def("sparrow.confirm@1", (p) => _$createComponent(Dialog, {
	open: true,
	size: "sm",
	get title() {
		return p.title;
	},
	onClose: () => p.onResult(false),
	get footer() {
		return [_$createComponent(Button, {
			onClick: () => p.onResult(false),
			children: "Cancel"
		}), _$createComponent(Button, {
			get variant() {
				return p.danger ? "danger" : "primary";
			},
			onClick: () => p.onResult(true),
			get children() {
				return p.confirm ?? "OK";
			}
		})];
	},
	get children() {
		return _$memo(() => {
			return !!p.body;
		})() ? (() => {
			var _el$149 = _tmpl$71();
			_$insert(_el$149, () => {
				return p.body;
			});
			return _el$149;
		})() : undefined;
	}
}));
export const Prompt = def("sparrow.prompt@1", (p) => _$createComponent(Dialog, {
	open: true,
	size: "sm",
	get title() {
		return p.title;
	},
	get description() {
		return p.body;
	},
	onClose: () => p.onResult(undefined),
	get children() {
		return _$createComponent(Form, {
			get fields() {
				return [{
					...p.field,
					required: p.field.required ?? true
				}];
			},
			get value() {
				return { [p.field.key]: untrack(() => p.value) };
			},
			get submit() {
				return p.confirm ?? "OK";
			},
			onSubmit: (v) => p.onResult(v[p.field.key])
		});
	}
}));
export const Toasts = def("sparrow.toasts@1", (p) => (() => {
	var _el$150 = _tmpl$72();
	_$insert(_el$150, _$createComponent(For, {
		get each() {
			return p.items;
		},
		children: (t) => (() => {
			var _el$151 = _tmpl$73();
			var _el$152 = _el$151.firstChild;
			var _el$153 = _el$152.nextSibling;
			var _el$154 = _el$153.firstChild;
			var _el$155 = _el$153.nextSibling;
			var _el$156 = _el$155.nextSibling;
			_$insert(_el$154, () => {
				return t.title;
			});
			_$insert(_el$153, (() => {
				var _c$31 = _$memo(() => {
					return !!t.description;
				});
				return () => {
					return _c$31() ? (() => {
						var _el$157 = _tmpl$74();
						_$insert(_el$157, () => {
							return t.description;
						});
						return _el$157;
					})() : void 0;
				};
			})(), null);
			_$insert(_el$151, _$createComponent(Show, {
				get when() {
					return t.action;
				},
				children: (a) => _$createComponent(Button, {
					size: "sm",
					variant: "ghost",
					onClick: () => {
						a().run();
						p.dismiss(t.id);
					},
					get children() {
						return a().label;
					}
				})
			}), _el$155);
			_$insert(_el$151, _$createComponent(IconButton, {
				icon: "x",
				label: "Dismiss",
				size: "sm",
				onClick: () => p.dismiss(t.id)
			}), _el$156);
			_$effect(() => {
				return {
					e: ["sp-toast", `sp-toast--${t.tone ?? "neutral"}`],
					t: t.tone ?? "neutral",
					a: t.tone === "danger" ? "alert" : "status",
					o: _$readShallow(["sp-dot", DOT[t.tone ?? "neutral"]])
				};
			}, ({ e, t, a, o }, _p$) => {
				_$className(_el$151, e, _p$?.e);
				t !== _p$?.t && _$setAttribute(_el$151, "data-tone", t);
				a !== _p$?.a && _$setAttribute(_el$151, "role", a);
				_$className(_el$152, o, _p$?.o);
			});
			return _el$151;
		})()
	}));
	return _el$150;
})());
/** Draws the queued toasts and the open confirm and prompt dialogs. Mount it once, where the shell draws. */
export function Outlet() {
	const o = root.overlays;
	return [_$createComponent(Toasts, {
		get items() {
			return o.toasts.get();
		},
		dismiss: (id) => o.dismiss(id)
	}), _$createComponent(For, {
		get each() {
			return o.modals.get();
		},
		children: (m) => m.kind === "confirm" ? _$createComponent(Confirm, _$mergeProps(() => {
			return m.options;
		}, { onResult: (ok) => m.resolve(ok) })) : _$createComponent(Prompt, _$mergeProps(() => {
			return m.options;
		}, { onResult: (v) => m.resolve(v) }))
	})];
}
_$delegateEvents([
	"click",
	"keydown",
	"input"
]);
