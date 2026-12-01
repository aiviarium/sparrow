import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { spread as _$spread } from "@solidjs/web";
import { mergeProps as _$mergeProps } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<svg class=sp-icon data-part=icon viewBox="0 0 24 24"aria-hidden=true>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<button data-part=button><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class="sp-spinner sp-spinner--sm">`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<button>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span class=sp-acts data-part=actions><!><!>`);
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
var _tmpl$17 = /* @__PURE__ */ _$template(`<span class=sp-faint>—`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<span class=sp-ref><!><!>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<span class=sp-pre>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<span class=sp-mono>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<span class=sp-chips>`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<span class=sp-tag>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<code class=sp-mono>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<label class=sp-field__label><!><!>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<span class=sp-field__required aria-hidden=true> *`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<div class=sp-field__error role=alert>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<div class=sp-field__help>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<div class="sp-field sp-field--inline"data-part=field data-inline><div class=sp-field__control></div><div class=sp-field__text><!><!>`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<div class=sp-field data-part=field><!><!><!>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<div class=sp-input-row><!><!>`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<div class="sp-input-row sp-blob"><span class=sp-blob__text>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<span class=sp-faint>`);
var _tmpl$33 = /* @__PURE__ */ _$template(`<span class=sp-blob__name>`);
var _tmpl$34 = /* @__PURE__ */ _$template(`<form class=sp-form data-part=form novalidate><!><!><!><!>`);
var _tmpl$35 = /* @__PURE__ */ _$template(`<h4 class=sp-form__group>`);
var _tmpl$36 = /* @__PURE__ */ _$template(`<div class=sp-switches>`);
var _tmpl$37 = /* @__PURE__ */ _$template(`<div class=sp-muted>`);
var _tmpl$38 = /* @__PURE__ */ _$template(`<div class=sp-form__actions><!><!>`);
var _tmpl$39 = /* @__PURE__ */ _$template(`<div class=sp-dialog__head><div class=sp-dialog__titles><!><!>`);
var _tmpl$40 = /* @__PURE__ */ _$template(`<div class=sp-dialog__body>`);
var _tmpl$41 = /* @__PURE__ */ _$template(`<div class=sp-dialog__foot>`);
var _tmpl$42 = /* @__PURE__ */ _$template(`<div class="sp-ui sp-immersive sp-flow"data-part=flow role=dialog aria-modal=true tabindex=-1><div class=sp-flow__bar><div class=sp-flow__start></div><div class=sp-flow__name></div><div class=sp-flow__end></div></div><div><div><!><!><!><!>`);
var _tmpl$43 = /* @__PURE__ */ _$template(`<ol class=sp-flow__steps aria-label=Steps>`);
var _tmpl$44 = /* @__PURE__ */ _$template(`<li><span class=sp-flow__num></span><span class=sp-flow__label>`);
var _tmpl$45 = /* @__PURE__ */ _$template(`<h1 class=sp-flow__heading>`);
var _tmpl$46 = /* @__PURE__ */ _$template(`<p class=sp-flow__text>`);
var _tmpl$47 = /* @__PURE__ */ _$template(`<div class=sp-flow__foot><div class=sp-flow__foot-inner><!><!>`);
var _tmpl$48 = /* @__PURE__ */ _$template(`<span class=sp-flow__back>`);
var _tmpl$49 = /* @__PURE__ */ _$template(`<div class=sp-dialog__head><div class=sp-dialog__titles>`);
var _tmpl$50 = /* @__PURE__ */ _$template(`<div class=sp-dialog__foot><!><!>`);
var _tmpl$51 = /* @__PURE__ */ _$template(`<div class=sp-toast__text><!><!>`);
/// <reference lib="dom" />
// The fallback: a default for every sparrow.*@1 part (spec/ui.md section 3), on the sp-* stylesheet.
import { For, Show, createEffect, createMemo, onCleanup, createSignal, createUniqueId, untrack } from "solid-js";
import { Dynamic, Portal } from "@solidjs/web";
import { Dialog as DialogRoot, DialogBackdrop, DialogContent, DialogDescription, DialogTitle } from "@ui-sdk/solid/dialog";
import { MenuContent, MenuContextTrigger, MenuItem as MenuEntry, Menu as MenuRoot, MenuSeparator, MenuTrigger } from "@ui-sdk/solid/menu";
import { AlertDialog, AlertDialogBackdrop, AlertDialogClose, AlertDialogContent, AlertDialogDescription, AlertDialogTitle } from "@ui-sdk/solid/alert-dialog";
import { createToaster, Toast as ToastPart, ToastAction, ToastClose, ToastDescription, ToastRegion, ToastTitle } from "@ui-sdk/solid/toast";
import { ICONS } from "../common.js";
import { FIELD_KINDS, JsonText, grouped, startValues, titleOf, validate } from "./fields.js";
import { cell } from "./cell.js";
import { PART_NAME } from "./parts.js";
import { sheetOr } from "./phone.js";
import { root } from "./root.js";
import { def } from "./def.js";
import { Tooltip } from "./primitives.js";
import { Combobox, DatePicker, NumberField, PasswordInput, Segmented, Select, Slider, Switch, TagInput, TextArea, TextField, TimeInput } from "./controls.js";
import { FileInput, FileInputTrigger } from "@ui-sdk/solid/file-input";
// ---------------------------------------------------------------------------------------------------------------
// Icons and buttons
// ---------------------------------------------------------------------------------------------------------------
const iconPaths = (name) => ICONS[name] ?? "";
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
// The label is the button's name and its tooltip, so an icon is never left unexplained to a mouse.
export const IconButton = def("sparrow.icon-button@1", (p) => _$createComponent(Tooltip, {
	get content() {
		return p.label;
	},
	type: "label",
	get shortcut() {
		return p.shortcut;
	},
	children: (t) => (() => {
		var _el$6 = _tmpl$4();
		_$spread(_el$6, [t, {
			type: "button",
			get "class"() {
				return ["sp-icon-btn", {
					"sp-icon-btn--danger": p.variant === "danger",
					"sp-icon-btn--sm": p.size === "sm"
				}];
			},
			"data-part": "icon-button",
			get "data-variant"() {
				return p.variant ?? "default";
			},
			get "data-size"() {
				return p.size ?? "md";
			},
			get "data-busy"() {
				return p.busy ? "" : undefined;
			},
			get "aria-label"() {
				return p.label;
			},
			get disabled() {
				return p.disabled || p.busy;
			},
			onClick: (ev) => p.onClick?.(ev)
		}], true);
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
		return _el$6;
	})()
}));
/** Destructive actions last, behind a line. */
export const ordered = (items) => [...items.filter((m) => !m.danger), ...items.filter((m) => m.danger)];
/** Whether a line goes before `items[i]`: where the group changes, and before the first destructive item. */
const lineBefore = (items, i) => {
	const prev = items[i - 1];
	const m = items[i];
	return !!prev && (!!m.danger && !prev.danger || (m.group ?? "") !== (prev.group ?? ""));
};
/**
* A menu's entries, each one's value its index in `items`. When any item has an icon, the others keep an empty one,
* so the labels line up.
*/
export function MenuEntries(p) {
	const icons = () => p.items.some((m) => m.icon);
	return _$createComponent(For, {
		get each() {
			return p.items;
		},
		children: (m, i) => [_$memo(() => {
			return _$memo(() => {
				return !!lineBefore(p.items, i());
			})() ? _$createComponent(MenuSeparator, { class: "sp-menu__sep" }) : void 0;
		}), _$createComponent(MenuEntry, {
			get value() {
				return String(i());
			},
			get label() {
				return m.label;
			},
			get disabled() {
				return m.disabled;
			},
			get destructive() {
				return m.danger;
			},
			get "class"() {
				return ["sp-menu__item", { "sp-menu__item--danger": !!m.danger }];
			},
			get children() {
				return [_$createComponent(Show, {
					get when() {
						return icons();
					},
					get children() {
						return _$createComponent(Icon, {
							get name() {
								return m.icon ?? "";
							},
							size: "sm"
						});
					}
				}), (() => {
					var _el$8 = _tmpl$5();
					_$insert(_el$8, () => {
						return m.label;
					});
					return _el$8;
				})()];
			}
		})]
	});
}
/** Runs the chosen item once the menu has closed, so a dialog it opens takes focus from where the menu was opened. */
export const runLater = (items) => (value) => {
	const item = items()[Number(value)];
	setTimeout(() => {
		entryRanAt = performance.now();
		item?.run();
	}, 0);
};
let entryRanAt = -Infinity;
/** Whether a menu's entry ran just now, so a menu opening now is one that entry opened in place of its own. */
export const entryJustRan = () => performance.now() - entryRanAt < 250;
export const Menu = def("sparrow.menu@1", (p) => {
	const items = () => ordered(p.items);
	return _$createComponent(
		MenuRoot,
		// A button's menu is a sheet on a phone; a context menu stays by the finger (ui-sdk keeps those as popovers).
		{
			get presentation() {
				return sheetOr("popover");
			},
			get onAction() {
				return runLater(items);
			},
			get children() {
				return [_$createComponent(Show, {
					get when() {
						return p.trigger === "context";
					},
					get fallback() {
						return _$createComponent(MenuTrigger, { render: (t) => (() => {
							var _el$9 = _tmpl$4();
							_$spread(_el$9, [t, {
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
							_$insert(_el$9, _$createComponent(Icon, { get name() {
								return p.icon ?? "more";
							} }));
							return _el$9;
						})() });
					},
					get children() {
						return _$createComponent(MenuContextTrigger, {
							class: "sp-context",
							"data-part": "menu",
							"data-trigger": "context",
							tabindex: 0,
							get children() {
								return p.children;
							}
						});
					}
				}), _$createComponent(MenuContent, {
					class: "sp-ui sp-menu",
					sideOffset: 4,
					get "aria-label"() {
						return p.label ?? "Actions";
					},
					get children() {
						return _$createComponent(MenuEntries, { get items() {
							return items();
						} });
					}
				})];
			}
		}
	);
});
/**
* Which of a record's or page's actions show as buttons and which go in its overflow menu: the ones marked
* `primary` (else the first that is not `danger`), up to `max`; danger actions always go in the menu. A menu that
* would hold a single action that is not dangerous shows it as a button instead.
*/
export function splitActions(items, max = 2) {
	const marked = items.filter((a) => a.primary && !a.danger);
	let buttons = (marked.length ? marked : items.filter((a) => !a.danger).slice(0, 1)).slice(0, max);
	let menu = items.filter((a) => !buttons.includes(a));
	if (menu.length === 1 && !menu[0].danger && buttons.length < max) {
		buttons = items.filter((a) => !a.danger);
		menu = [];
	}
	return {
		buttons,
		menu
	};
}
export const Actions = def("sparrow.actions@1", (p) => {
	const split = () => splitActions(p.items, p.max ?? 2);
	return _$memo(() => {
		return _$memo(() => {
			return !!p.items.length;
		})() ? (() => {
			var _el$10 = _tmpl$6();
			var _el$11 = _el$10.firstChild;
			var _el$12 = _el$11.nextSibling;
			_$insert(_el$10, _$createComponent(For, {
				get each() {
					return split().buttons;
				},
				children: (a, i) => _$createComponent(Button, {
					get size() {
						return p.size ?? "sm";
					},
					get variant() {
						return i() === 0 && a.primary ? "primary" : undefined;
					},
					get icon() {
						return a.icon;
					},
					get busy() {
						return a.busy;
					},
					get disabled() {
						return a.disabled;
					},
					onClick: () => a.run(),
					get children() {
						return a.label;
					}
				})
			}), _el$11);
			_$insert(_el$10, (() => {
				var _c$3 = _$memo(() => {
					return !!split().menu.length;
				});
				return () => {
					return _c$3() ? _$createComponent(Menu, {
						get items() {
							return split().menu;
						},
						get label() {
							return p.label ?? "More actions";
						}
					}) : void 0;
				};
			})(), _el$12);
			return _el$10;
		})() : void 0;
	});
});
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
export const DOT = {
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
	var _el$13 = _tmpl$7();
	_$insert(_el$13, () => {
		return p.children;
	});
	_$effect(() => {
		return {
			e: _$readShallow(["sp-badge", BADGE[p.tone ?? "neutral"]]),
			t: p.tone ?? "neutral"
		};
	}, ({ e, t }, _p$) => {
		_$className(_el$13, e, _p$?.e);
		t !== _p$?.t && _$setAttribute(_el$13, "data-tone", t);
	});
	return _el$13;
})());
export const State = def("sparrow.state@1", (p) => (() => {
	var _el$14 = _tmpl$8();
	var _el$15 = _el$14.firstChild;
	_$insert(_el$14, () => {
		return p.children;
	}, null);
	_$effect(() => {
		return {
			e: p.tone,
			t: _$readShallow(["sp-dot", DOT[p.tone]])
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$14, "data-tone", e);
		_$className(_el$15, t, _p$?.t);
	});
	return _el$14;
})());
export const Callout = def("sparrow.callout@1", (p) => (() => {
	var _el$16 = _tmpl$9();
	var _el$17 = _el$16.firstChild;
	var _el$18 = _el$17.firstChild;
	var _el$19 = _el$18.nextSibling;
	var _el$20 = _el$17.nextSibling;
	_$insert(_el$16, _$createComponent(Icon, { get name() {
		return NOTE_ICON[p.tone ?? "info"];
	} }), _el$17);
	_$insert(_el$17, (() => {
		var _c$4 = _$memo(() => {
			return !!p.title;
		});
		return () => {
			return _c$4() ? (() => {
				var _el$21 = _tmpl$10();
				_$insert(_el$21, () => {
					return p.title;
				});
				return _el$21;
			})() : void 0;
		};
	})(), _el$18);
	_$insert(_el$17, () => {
		return p.children;
	}, _el$19);
	_$insert(_el$16, (() => {
		var _c$5 = _$memo(() => {
			return !!p.actions;
		});
		return () => {
			return _c$5() ? (() => {
				var _el$22 = _tmpl$11();
				_$insert(_el$22, () => {
					return p.actions;
				});
				return _el$22;
			})() : void 0;
		};
	})(), _el$20);
	_$effect(() => {
		return {
			e: _$readShallow(["sp-note", NOTE[p.tone ?? "info"]]),
			t: p.tone ?? "info",
			a: p.tone === "danger" ? "alert" : undefined
		};
	}, ({ e, t, a }, _p$) => {
		_$className(_el$16, e, _p$?.e);
		t !== _p$?.t && _$setAttribute(_el$16, "data-tone", t);
		a !== _p$?.a && _$setAttribute(_el$16, "role", a);
	});
	return _el$16;
})());
export const Empty = def("sparrow.empty@1", (p) => (() => {
	var _el$23 = _tmpl$12();
	var _el$24 = _el$23.firstChild;
	var _el$25 = _el$24.nextSibling;
	var _el$26 = _el$25.nextSibling;
	_$insert(_el$23, _$createComponent(Show, {
		get when() {
			return p.icon;
		},
		children: (n) => _$createComponent(Icon, { get name() {
			return n();
		} })
	}), _el$24);
	_$insert(_el$24, () => {
		return p.title;
	});
	_$insert(_el$23, (() => {
		var _c$6 = _$memo(() => {
			return !!p.children;
		});
		return () => {
			return _c$6() ? (() => {
				var _el$27 = _tmpl$13();
				_$insert(_el$27, () => {
					return p.children;
				});
				return _el$27;
			})() : void 0;
		};
	})(), _el$25);
	_$insert(_el$23, (() => {
		var _c$7 = _$memo(() => {
			return !!p.actions;
		});
		return () => {
			return _c$7() ? (() => {
				var _el$28 = _tmpl$14();
				_$insert(_el$28, () => {
					return p.actions;
				});
				return _el$28;
			})() : void 0;
		};
	})(), _el$26);
	return _el$23;
})());
export const Stat = def("sparrow.stat@1", (p) => (() => {
	var _el$29 = _tmpl$15();
	var _el$30 = _el$29.firstChild;
	var _el$31 = _el$30.nextSibling;
	_$insert(_el$30, () => {
		return p.label;
	});
	_$insert(_el$31, () => {
		return p.value;
	});
	_$insert(_el$29, (() => {
		var _c$8 = _$memo(() => {
			return !!p.hint;
		});
		return () => {
			return _c$8() ? (() => {
				var _el$32 = _tmpl$16();
				_$insert(_el$32, () => {
					return p.hint;
				});
				return _el$32;
			})() : void 0;
		};
	})(), null);
	_$effect(() => {
		return {
			e: _$readShallow(["sp-stat", p.tone ? `sp-stat--${p.tone}` : ""]),
			t: p.tone
		};
	}, ({ e, t }, _p$) => {
		_$className(_el$29, e, _p$?.e);
		t !== _p$?.t && _$setAttribute(_el$29, "data-tone", t);
	});
	return _el$29;
})());
/** A value as plain text, for a cell with no spec. */
export function textOf(v) {
	if (v === undefined || v === null) return "";
	if (v instanceof Date) return v.toLocaleString();
	if (typeof v === "object") return toJson(v);
	return String(v);
}
/** JSON text for any value: bigints as decimal text, bytes as 0x hex, and String(v) when it cannot be encoded. */
export function toJson(v, space) {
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
		if (v === undefined || v === null || v === "") return _tmpl$17();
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
			case "currency": return typeof v === "number" ? currencyText(v, s.unit) : String(v);
			case "ref": {
				const o = s.options?.find((x) => x.value === v);
				var _el$34 = _tmpl$18();
				var _el$35 = _el$34.firstChild;
				var _el$36 = _el$35.nextSibling;
				_$insert(_el$34, _$createComponent(Icon, {
					name: "link",
					size: "sm"
				}), _el$35);
				_$insert(_el$34, () => {
					return o?.label ?? String(v);
				}, _el$36);
				return _el$34;
			}
			case "richtext":
				var _el$37 = _tmpl$19();
				_$insert(_el$37, () => {
					return String(v);
				});
				return _el$37;
			case "blob": return v instanceof Uint8Array ? (() => {
				var _el$38 = _tmpl$20();
				_$insert(_el$38, () => {
					return blobText(v);
				});
				return _el$38;
			})() : String(v);
			case "vector": return Array.isArray(v) ? (() => {
				var _el$39 = _tmpl$20();
				_$insert(_el$39, () => {
					return vectorText(v);
				});
				return _el$39;
			})() : String(v);
			case "datetime": return v instanceof Date ? v.toLocaleString() : String(v);
			case "tags": return Array.isArray(v) ? (() => {
				var _el$40 = _tmpl$21();
				_$insert(_el$40, _$createComponent(For, {
					each: v,
					children: (t) => (() => {
						var _el$41 = _tmpl$22();
						_$insert(_el$41, () => {
							return String(t);
						});
						return _el$41;
					})()
				}));
				return _el$40;
			})() : String(v);
			case "json":
				var _el$42 = _tmpl$23();
				_$insert(_el$42, () => {
					return toJson(v);
				});
				return _el$42;
			default: return typeof v === "string" ? v : textOf(v);
		}
	};
	var _el$43 = _tmpl$5();
	_$insert(_el$43, shown);
	_$effect(() => !!p.spec.mono, (_v$) => {
		_el$43.classList.toggle("sp-mono", _v$);
	});
	return _el$43;
});
// ---------------------------------------------------------------------------------------------------------------
// Fields and forms
// ---------------------------------------------------------------------------------------------------------------
export const Field = def("sparrow.field@1", (p) => {
	const label = () => (() => {
		var _el$44 = _tmpl$24();
		var _el$45 = _el$44.firstChild;
		var _el$46 = _el$45.nextSibling;
		_$insert(_el$44, () => {
			return p.label;
		}, _el$45);
		_$insert(_el$44, (() => {
			var _c$9 = _$memo(() => {
				return !!p.required;
			});
			return () => {
				return _c$9() ? _tmpl$25() : void 0;
			};
		})(), _el$46);
		_$effect(() => {
			return {
				e: p.for,
				t: p.for ? labelIdOf(p.for) : undefined
			};
		}, ({ e, t }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$44, "for", e);
			t !== _p$?.t && _$setAttribute(_el$44, "id", t);
		});
		return _el$44;
	})();
	const notes = () => [_$memo(() => {
		return _$memo(() => {
			return !!p.error;
		})() ? (() => {
			var _el$48 = _tmpl$26();
			_$insert(_el$48, () => {
				return p.error;
			});
			return _el$48;
		})() : void 0;
	}), _$memo(() => {
		return _$memo(() => {
			return !!(p.help && !p.error);
		})() ? (() => {
			var _el$49 = _tmpl$27();
			_$insert(_el$49, () => {
				return p.help;
			});
			return _el$49;
		})() : void 0;
	})];
	return _$memo(() => {
		return _$memo(() => {
			return !!p.inline;
		})() ? (() => {
			var _el$50 = _tmpl$28();
			var _el$51 = _el$50.firstChild;
			var _el$52 = _el$51.nextSibling;
			var _el$53 = _el$52.firstChild;
			var _el$54 = _el$53.nextSibling;
			_$insert(_el$51, () => {
				return p.children;
			});
			_$insert(_el$52, label, _el$53);
			_$insert(_el$52, notes, _el$54);
			_$effect(() => {
				return {
					e: !!p.error,
					t: p.error ? "" : undefined
				};
			}, ({ e, t }, _p$) => {
				e !== _p$?.e && _el$50.classList.toggle("sp-field--error", e);
				t !== _p$?.t && _$setAttribute(_el$50, "data-invalid", t);
			});
			return _el$50;
		})() : (() => {
			var _el$55 = _tmpl$29();
			var _el$56 = _el$55.firstChild;
			var _el$57 = _el$56.nextSibling;
			var _el$58 = _el$57.nextSibling;
			_$insert(_el$55, label, _el$56);
			_$insert(_el$55, () => {
				return p.children;
			}, _el$57);
			_$insert(_el$55, notes, _el$58);
			_$effect(() => {
				return {
					e: !!p.error,
					t: p.error ? "" : undefined
				};
			}, ({ e, t }, _p$) => {
				e !== _p$?.e && _el$55.classList.toggle("sp-field--error", e);
				t !== _p$?.t && _$setAttribute(_el$55, "data-invalid", t);
			});
			return _el$55;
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
/** The id of a Field's label, for controls that are named by it rather than by a `for` (groups of parts). */
export const labelIdOf = (controlId) => `${controlId}-label`;
const pad = (n) => String(n).padStart(2, "0");
const dayOf = (d) => d && !Number.isNaN(d.getTime()) ? `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` : null;
const timeOf = (d) => d && !Number.isNaN(d.getTime()) ? `${pad(d.getHours())}:${pad(d.getMinutes())}` : null;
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
/** 12.5 and "EUR" → "€12.50", in the reader's language; without a currency, the number. */
export function currencyText(v, currency) {
	try {
		if (currency) return new Intl.NumberFormat(undefined, {
			style: "currency",
			currency
		}).format(v);
	} catch {}
	return `${v.toLocaleString(undefined, {
		minimumFractionDigits: 2,
		maximumFractionDigits: 2
	})}${currency ? ` ${currency}` : ""}`;
}
/** Bytes as their size and the first few in hex: "12 B · 0x48656c6c6f…". */
export function blobText(v) {
	const head = [...v.slice(0, 8)].map((b) => b.toString(16).padStart(2, "0")).join("");
	return `${bytesText(v.length)}${v.length ? ` · 0x${head}${v.length > 8 ? "…" : ""}` : ""}`;
}
/** A vector as its length and first few numbers: "[3] 0.1, 0.2, 0.3". */
export function vectorText(v) {
	const shown = v.slice(0, 6).map((x) => typeof x === "number" ? +x.toPrecision(4) : String(x));
	return `[${v.length}] ${shown.join(", ")}${v.length > 6 ? ", …" : ""}`;
}
/** "0.1, 0.2 -3" or "[1, 2]" as numbers; undefined when any part is not one. */
export function parseVector(raw) {
	const parts = raw.replace(/^\s*\[|\]\s*$/g, "").split(/[\s,]+/).filter(Boolean);
	const out = parts.map(Number);
	return out.some((n) => !Number.isFinite(n)) ? undefined : out;
}
const choicesOf = (spec) => (spec.options ?? []).map((o) => ({
	value: o.value,
	label: o.label
}));
/** The field kinds, each drawn with one of the controls (controls.tsx). */
const CONTROLS = {
	text: (p) => _$createComponent(TextField, {
		get id() {
			return p.id;
		},
		get value() {
			return p.value ?? "";
		},
		get onChange() {
			return p.onChange;
		},
		get placeholder() {
			return p.spec.placeholder;
		},
		get mono() {
			return p.spec.mono;
		},
		get maxLength() {
			return p.spec.maxLength;
		},
		get suffix() {
			return p.spec.unit;
		},
		get readOnly() {
			return p.spec.readOnly;
		},
		get invalid() {
			return p.invalid;
		}
	}),
	secret: (p) => _$createComponent(PasswordInput, {
		get id() {
			return p.id;
		},
		get value() {
			return p.value ?? "";
		},
		get onChange() {
			return p.onChange;
		},
		newPassword: true,
		get placeholder() {
			return p.spec.placeholder ?? (p.spec.stored ? "Stored; type to replace" : "");
		},
		get readOnly() {
			return p.spec.readOnly;
		},
		get invalid() {
			return p.invalid;
		}
	}),
	longtext: (p) => _$createComponent(TextArea, {
		get id() {
			return p.id;
		},
		get value() {
			return p.value ?? "";
		},
		get onChange() {
			return p.onChange;
		},
		get placeholder() {
			return p.spec.placeholder;
		},
		get maxLength() {
			return p.spec.maxLength;
		},
		get mono() {
			return p.spec.mono;
		},
		get readOnly() {
			return p.spec.readOnly;
		},
		get invalid() {
			return p.invalid;
		}
	}),
	number: (p) => _$memo(() => {
		return _$memo(() => {
			return !!p.spec.slider;
		})() ? _$createComponent(Slider, {
			get id() {
				return p.id;
			},
			get labelledBy() {
				return labelIdOf(p.id);
			},
			get value() {
				return p.value;
			},
			get onChange() {
				return p.onChange;
			},
			get min() {
				return p.spec.min;
			},
			get max() {
				return p.spec.max;
			},
			get step() {
				return p.spec.step;
			},
			get unit() {
				return p.spec.unit;
			},
			get readOnly() {
				return p.spec.readOnly;
			}
		}) : _$createComponent(NumberField, {
			get id() {
				return p.id;
			},
			get value() {
				return p.value;
			},
			get onChange() {
				return p.onChange;
			},
			get min() {
				return p.spec.min;
			},
			get max() {
				return p.spec.max;
			},
			get step() {
				return p.spec.step;
			},
			get unit() {
				return p.spec.unit;
			},
			get placeholder() {
				return p.spec.placeholder;
			},
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			}
		});
	}),
	bytes: (p) => {
		// The number is typed in the unit shown; switching the unit keeps the number and changes the size.
		const [unit, setUnit] = createSignal(untrack(() => unitOf(p.value)));
		const shown = () => p.value === undefined ? undefined : +(p.value / BYTE_UNITS[unit()][1]).toFixed(3);
		const set = (n, i = unit()) => p.onChange(n === undefined ? undefined : Math.round(n * BYTE_UNITS[i][1]));
		var _el$59 = _tmpl$30();
		var _el$60 = _el$59.firstChild;
		var _el$61 = _el$60.nextSibling;
		_$insert(_el$59, _$createComponent(NumberField, {
			get id() {
				return p.id;
			},
			get value() {
				return shown();
			},
			onChange: (n) => set(n),
			min: 0,
			get placeholder() {
				return p.spec.placeholder;
			},
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			}
		}), _el$60);
		_$insert(_el$59, _$createComponent(Segmented, {
			label: "Unit",
			size: "sm",
			get value() {
				return BYTE_UNITS[unit()][0];
			},
			get options() {
				return BYTE_UNITS.map(([u]) => ({ value: u }));
			},
			get readOnly() {
				return p.spec.readOnly;
			},
			onChange: (u) => {
				const i = BYTE_UNITS.findIndex(([name]) => name === u);
				const n = shown();
				setUnit(i);
				if (n !== undefined) set(n, i);
			}
		}), _el$61);
		return _el$59;
	},
	boolean: (p) => _$createComponent(Switch, {
		get id() {
			return p.id;
		},
		get checked() {
			return !!p.value;
		},
		get onChange() {
			return p.onChange;
		},
		get readOnly() {
			return p.spec.readOnly;
		}
	}),
	enum: (p) => _$memo(() => {
		return _$memo(() => {
			return !!p.spec.segmented;
		})() ? _$createComponent(Segmented, {
			get id() {
				return p.id;
			},
			get labelledBy() {
				return labelIdOf(p.id);
			},
			get value() {
				return p.value;
			},
			get onChange() {
				return p.onChange;
			},
			get options() {
				return choicesOf(p.spec);
			},
			get readOnly() {
				return p.spec.readOnly;
			}
		}) : _$createComponent(Select, {
			get labelledBy() {
				return labelIdOf(p.id);
			},
			get value() {
				return p.value ?? "";
			},
			get onChange() {
				return p.onChange;
			},
			get options() {
				return choicesOf(p.spec);
			},
			get noneLabel() {
				return _$memo(() => {
					return !!p.spec.required;
				})() ? undefined : p.spec.placeholder ?? "None";
			},
			get placeholder() {
				return p.spec.placeholder;
			},
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			}
		});
	}),
	date: (p) => _$createComponent(DatePicker, {
		get id() {
			return p.id;
		},
		get value() {
			return p.value || null;
		},
		onChange: (v) => p.onChange(v ?? ""),
		get placeholder() {
			return p.spec.placeholder;
		},
		get readOnly() {
			return p.spec.readOnly;
		},
		get invalid() {
			return p.invalid;
		}
	}),
	datetime: (p) => {
		// The time is kept while there is no day yet, so picking the day afterwards uses it.
		const [time, setTime] = createSignal(untrack(() => timeOf(p.value)));
		const join = (day, t) => p.onChange(day ? new Date(`${day}T${t ?? "00:00"}`) : undefined);
		var _el$62 = _tmpl$30();
		var _el$63 = _el$62.firstChild;
		var _el$64 = _el$63.nextSibling;
		_$insert(_el$62, _$createComponent(DatePicker, {
			get id() {
				return p.id;
			},
			get value() {
				return dayOf(p.value);
			},
			onChange: (day) => join(day, time() ?? timeOf(p.value)),
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			}
		}), _el$63);
		_$insert(_el$62, _$createComponent(TimeInput, {
			label: "Time",
			get value() {
				return timeOf(p.value) ?? time();
			},
			onChange: (t) => {
				setTime(t);
				if (dayOf(p.value)) join(dayOf(p.value), t);
			},
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			}
		}), _el$64);
		return _el$62;
	},
	tags: (p) => _$createComponent(TagInput, {
		get id() {
			return p.id;
		},
		get value() {
			return p.value ?? [];
		},
		get onChange() {
			return p.onChange;
		},
		get suggestions() {
			return p.spec.options?.map((o) => o.value);
		},
		get placeholder() {
			return p.spec.placeholder;
		},
		get readOnly() {
			return p.spec.readOnly;
		},
		get invalid() {
			return p.invalid;
		}
	}),
	richtext: (p) => _$createComponent(TextArea, {
		get id() {
			return p.id;
		},
		get value() {
			return p.value ?? "";
		},
		get onChange() {
			return p.onChange;
		},
		get placeholder() {
			return p.spec.placeholder;
		},
		get maxLength() {
			return p.spec.maxLength;
		},
		rows: 4,
		autoResize: true,
		get readOnly() {
			return p.spec.readOnly;
		},
		get invalid() {
			return p.invalid;
		}
	}),
	currency: (p) => _$createComponent(NumberField, {
		get id() {
			return p.id;
		},
		get value() {
			return p.value;
		},
		get onChange() {
			return p.onChange;
		},
		get min() {
			return p.spec.min;
		},
		get max() {
			return p.spec.max;
		},
		get step() {
			return p.spec.step ?? .01;
		},
		get unit() {
			return p.spec.unit;
		},
		get placeholder() {
			return p.spec.placeholder;
		},
		get readOnly() {
			return p.spec.readOnly;
		},
		get invalid() {
			return p.invalid;
		}
	}),
	ref: (p) => _$memo(() => {
		return _$memo(() => {
			return !!p.spec.options?.length;
		})() ? _$createComponent(Combobox, {
			get id() {
				return p.id;
			},
			get value() {
				return p.value ?? "";
			},
			get onChange() {
				return p.onChange;
			},
			get options() {
				return choicesOf(p.spec);
			},
			allowCustom: true,
			get placeholder() {
				return p.spec.placeholder;
			},
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			}
		}) : _$createComponent(TextField, {
			get id() {
				return p.id;
			},
			get value() {
				return p.value ?? "";
			},
			get onChange() {
				return p.onChange;
			},
			icon: "link",
			mono: true,
			get placeholder() {
				return p.spec.placeholder ?? (p.spec.format ? `${p.spec.format} id` : undefined);
			},
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			}
		});
	}),
	blob: (p) => {
		const [name, setName] = createSignal("");
		var _el$65 = _tmpl$31();
		var _el$66 = _el$65.firstChild;
		_$insert(_el$66, _$createComponent(Show, {
			get when() {
				return p.value;
			},
			get fallback() {
				var _el$67 = _tmpl$32();
				_$insert(_el$67, () => {
					return p.spec.placeholder ?? "No file";
				});
				return _el$67;
			},
			children: (v) => [_$memo(() => {
				return _$memo(() => {
					return !!name();
				})() ? (() => {
					var _el$69 = _tmpl$33();
					_$insert(_el$69, name);
					return _el$69;
				})() : void 0;
			}), (() => {
				var _el$68 = _tmpl$20();
				_$insert(_el$68, () => {
					return blobText(v());
				});
				return _el$68;
			})()]
		}));
		_$insert(_el$65, (() => {
			var _c$10 = _$memo(() => {
				return !p.spec.readOnly;
			});
			return () => {
				return _c$10() ? [_$createComponent(FileInput, {
					value: [],
					onValueChange: (files) => {
						const file = files[0];
						if (!file) return;
						setName(file.name);
						void file.arrayBuffer().then((b) => p.onChange(new Uint8Array(b)));
					},
					get children() {
						return _$createComponent(FileInputTrigger, {
							class: "sp-btn sp-btn--sm",
							get id() {
								return p.id;
							},
							get children() {
								return [_$createComponent(Icon, {
									name: "upload",
									size: "sm"
								}), _$memo(() => {
									return p.value ? "Replace" : "Choose file";
								})];
							}
						});
					}
				}), _$createComponent(Show, {
					get when() {
						return p.value;
					},
					get children() {
						return _$createComponent(IconButton, {
							icon: "x",
							size: "sm",
							label: "Clear",
							onClick: () => {
								setName("");
								p.onChange(undefined);
							}
						});
					}
				})] : void 0;
			};
		})(), null);
		_$effect(() => p.value?.length ? undefined : "", (_v$) => {
			_$setAttribute(_el$65, "data-empty", _v$);
		});
		return _el$65;
	},
	vector: (p) => {
		const [draft, setDraft] = createSignal(undefined);
		const shown = () => draft() ?? (p.value instanceof JsonText ? p.value.text : Array.isArray(p.value) ? p.value.join(", ") : "");
		return _$createComponent(TextField, {
			get id() {
				return p.id;
			},
			get value() {
				return shown();
			},
			mono: true,
			get placeholder() {
				return p.spec.placeholder ?? "0.12, -0.5, 1.0";
			},
			get suffix() {
				return _$memo(() => {
					return !!Array.isArray(p.value);
				})() ? `${p.value.length}` : undefined;
			},
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			},
			onChange: (raw) => {
				setDraft(raw);
				if (raw.trim() === "") return p.onChange(undefined);
				const v = parseVector(raw);
				p.onChange(v ?? new JsonText(raw, "Numbers, separated by commas or spaces."));
			}
		});
	},
	json: (p) => {
		const [draft, setDraft] = createSignal(undefined);
		const shown = () => draft() ?? (p.value instanceof JsonText ? p.value.text : p.value === undefined ? "" : toJson(p.value, 2));
		return _$createComponent(TextArea, {
			get id() {
				return p.id;
			},
			get value() {
				return shown();
			},
			rows: 5,
			mono: true,
			get readOnly() {
				return p.spec.readOnly;
			},
			get invalid() {
				return p.invalid;
			},
			onChange: (raw) => {
				setDraft(raw);
				if (raw.trim() === "") return p.onChange(undefined);
				try {
					p.onChange(JSON.parse(raw));
				} catch (e) {
					p.onChange(new JsonText(raw, `Not valid JSON: ${e instanceof Error ? e.message : String(e)}`));
				}
			}
		});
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
	const values = cell(untrack(() => startValues(p.fields, p.value)));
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
		if (busy() || !p.onSubmit) return;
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
	var _el$70 = _tmpl$34();
	var _el$71 = _el$70.firstChild;
	var _el$72 = _el$71.nextSibling;
	var _el$73 = _el$72.nextSibling;
	var _el$74 = _el$73.nextSibling;
	_el$70.addEventListener("submit", (ev) => void submit(ev));
	_$insert(_el$70, _$createComponent(For, {
		get each() {
			return grouped(p.fields);
		},
		children: (g) => [_$memo(() => {
			return _$memo(() => {
				return !!g.group;
			})() ? (() => {
				var _el$75 = _tmpl$35();
				_$insert(_el$75, () => {
					return g.group;
				});
				return _el$75;
			})() : void 0;
		}), _$createComponent(For, {
			get each() {
				return fieldRuns(g.fields);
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
					var _el$76 = _tmpl$36();
					_$insert(_el$76, fields);
					return _el$76;
				})() : fields();
			}
		})]
	}), _el$71);
	_$insert(_el$70, (() => {
		var _c$11 = _$memo(() => {
			return p.fields.length === 0;
		});
		return () => {
			return _c$11() ? (() => {
				var _el$77 = _tmpl$37();
				_$insert(_el$77, () => {
					return p.empty ?? "It takes nothing.";
				});
				return _el$77;
			})() : void 0;
		};
	})(), _el$72);
	_$insert(_el$70, (() => {
		var _c$12 = _$memo(() => {
			return !!error();
		});
		return () => {
			return _c$12() ? _$createComponent(Callout, {
				tone: "danger",
				get children() {
					return error();
				}
			}) : void 0;
		};
	})(), _el$73);
	_$insert(_el$70, (() => {
		var _c$13 = _$memo(() => {
			return !!(p.onSubmit || p.actions);
		});
		return () => {
			return _c$13() ? (() => {
				var _el$78 = _tmpl$38();
				var _el$79 = _el$78.firstChild;
				var _el$80 = _el$79.nextSibling;
				_$insert(_el$78, () => {
					return p.actions;
				}, _el$79);
				_$insert(_el$78, (() => {
					var _c$14 = _$memo(() => {
						return !!p.onSubmit;
					});
					return () => {
						return _c$14() ? _$createComponent(Button, {
							type: "submit",
							variant: "primary",
							get busy() {
								return busy();
							},
							get children() {
								return p.submit ?? "Save";
							}
						}) : void 0;
					};
				})(), _el$80);
				return _el$78;
			})() : void 0;
		};
	})(), _el$74);
	_$effect(() => busy() ? "" : undefined, (_v$) => {
		_$setAttribute(_el$70, "data-busy", _v$);
	});
	return _el$70;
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
						var _el$81 = _tmpl$39();
						var _el$82 = _el$81.firstChild;
						var _el$83 = _el$82.firstChild;
						var _el$84 = _el$83.nextSibling;
						_$insert(_el$82, _$createComponent(DialogTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}), _el$83);
						_$insert(_el$82, (() => {
							var _c$15 = _$memo(() => {
								return !!p.description;
							});
							return () => {
								return _c$15() ? _$createComponent(DialogDescription, {
									class: "sp-dialog__sub",
									get children() {
										return p.description;
									}
								}) : void 0;
							};
						})(), _el$84);
						_$insert(_el$81, _$createComponent(IconButton, {
							icon: "x",
							label: "Close",
							onClick: () => p.onClose()
						}), null);
						return _el$81;
					})(),
					_$createComponent(Show, {
						get when() {
							return p.children;
						},
						get children() {
							var _el$85 = _tmpl$40();
							_$insert(_el$85, () => {
								return p.children;
							});
							return _el$85;
						}
					}),
					_$createComponent(Show, {
						get when() {
							return p.footer;
						},
						get children() {
							var _el$86 = _tmpl$41();
							_$insert(_el$86, () => {
								return p.footer;
							});
							return _el$86;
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
	var _el$87 = _tmpl$42();
	var _el$88 = _el$87.firstChild;
	var _el$89 = _el$88.firstChild;
	var _el$90 = _el$89.nextSibling;
	var _el$91 = _el$90.nextSibling;
	var _el$92 = _el$88.nextSibling;
	var _el$93 = _el$92.firstChild;
	var _el$94 = _el$93.firstChild;
	var _el$95 = _el$94.nextSibling;
	var _el$96 = _el$95.nextSibling;
	var _el$97 = _el$96.nextSibling;
	_el$87._$$keydown = (ev) => {
		if (ev.key !== "Escape" || ev.defaultPrevented || p.required) return;
		ev.preventDefault();
		p.onClose();
	};
	_$setAttribute(_el$87, "aria-labelledby", titleId);
	_$ref(() => {
		return (el) => queueMicrotask(() => {
			if (!el.contains(document.activeElement)) el.focus();
		});
	}, _el$87);
	_$setAttribute(_el$90, "id", titleId);
	_$insert(_el$90, () => {
		return p.title;
	});
	_$insert(_el$91, (() => {
		var _c$16 = _$memo(() => {
			return !p.required;
		});
		return () => {
			return _c$16() ? _$createComponent(Button, {
				variant: "ghost",
				onClick: () => p.onClose(),
				get children() {
					return p.closeLabel ?? "Cancel";
				}
			}) : void 0;
		};
	})());
	_$insert(_el$87, (() => {
		var _c$17 = _$memo(() => {
			return !!p.steps?.length;
		});
		return () => {
			return _c$17() ? (() => {
				var _el$98 = _tmpl$43();
				_$insert(_el$98, _$createComponent(For, {
					get each() {
						return p.steps;
					},
					children: (s, i) => (() => {
						var _el$99 = _tmpl$44();
						var _el$100 = _el$99.firstChild;
						var _el$101 = _el$100.nextSibling;
						_$insert(_el$100, (() => {
							var _c$21 = _$memo(() => {
								return i() < at();
							});
							return () => {
								return _c$21() ? _$createComponent(Icon, {
									name: "check",
									size: "sm"
								}) : i() + 1;
							};
						})());
						_$insert(_el$101, () => {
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
							_$className(_el$99, e, _p$?.e);
							t !== _p$?.t && _$setAttribute(_el$99, "aria-current", t);
						});
						return _el$99;
					})()
				}));
				return _el$98;
			})() : void 0;
		};
	})(), _el$92);
	_$insert(_el$93, (() => {
		var _c$18 = _$memo(() => {
			return !!p.heading;
		});
		return () => {
			return _c$18() ? (() => {
				var _el$102 = _tmpl$45();
				_$insert(_el$102, () => {
					return p.heading;
				});
				return _el$102;
			})() : void 0;
		};
	})(), _el$94);
	_$insert(_el$93, (() => {
		var _c$19 = _$memo(() => {
			return !!p.description;
		});
		return () => {
			return _c$19() ? (() => {
				var _el$103 = _tmpl$46();
				_$insert(_el$103, () => {
					return p.description;
				});
				return _el$103;
			})() : void 0;
		};
	})(), _el$95);
	_$insert(_el$93, () => {
		return p.children;
	}, _el$96);
	_$insert(_el$93, (() => {
		var _c$20 = _$memo(() => {
			return !!(p.footer || p.onBack);
		});
		return () => {
			return _c$20() ? (() => {
				var _el$104 = _tmpl$47();
				var _el$105 = _el$104.firstChild;
				var _el$106 = _el$105.firstChild;
				var _el$107 = _el$106.nextSibling;
				_$insert(_el$105, (() => {
					var _c$22 = _$memo(() => {
						return !!p.onBack;
					});
					return () => {
						return _c$22() ? (() => {
							var _el$108 = _tmpl$48();
							_$insert(_el$108, _$createComponent(Button, {
								icon: "back",
								onClick: () => p.onBack?.(),
								children: "Back"
							}));
							return _el$108;
						})() : void 0;
					};
				})(), _el$106);
				_$insert(_el$105, () => {
					return p.footer;
				}, _el$107);
				return _el$104;
			})() : void 0;
		};
	})(), _el$97);
	_$effect(() => {
		return {
			e: p.size ?? "md",
			t: _$readShallow(["sp-flow__stage", p.size === "full" && "sp-flow__stage--full"]),
			a: ["sp-flow__card", `sp-flow__card--${p.size ?? "md"}`]
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$87, "data-size", e);
		_$className(_el$92, t, _p$?.t);
		_$className(_el$93, a, _p$?.a);
	});
	return _el$87;
}
export const Flow = def("sparrow.flow@1", (p) => _$memo(() => {
	return _$memo(() => {
		return !!p.open;
	})() ? _$createComponent(Portal, { get children() {
		return _$createComponent(FlowFrame, p);
	} }) : void 0;
}));
// An alert dialog waits for an answer: a click outside doesn't close it, and Escape or Cancel answers no.
export const Confirm = def("sparrow.confirm@1", (p) => _$createComponent(AlertDialog, {
	open: true,
	onOpenChange: (open, d) => {
		if (!open) p.onResult(d.returnValue === "confirm");
	},
	get children() {
		return [_$createComponent(AlertDialogBackdrop, { class: "sp-ui sp-scrim sp-scrim--center" }), _$createComponent(AlertDialogContent, {
			class: "sp-ui sp-dialog sp-dialog--sm",
			"data-part": "confirm",
			"data-size": "sm",
			get children() {
				return [
					(() => {
						var _el$109 = _tmpl$49();
						var _el$110 = _el$109.firstChild;
						_$insert(_el$110, _$createComponent(AlertDialogTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}));
						return _el$109;
					})(),
					_$createComponent(Show, {
						get when() {
							return p.body;
						},
						get children() {
							var _el$111 = _tmpl$40();
							_$insert(_el$111, _$createComponent(AlertDialogDescription, {
								class: "sp-muted",
								get children() {
									return p.body;
								}
							}));
							return _el$111;
						}
					}),
					(() => {
						var _el$112 = _tmpl$50();
						var _el$113 = _el$112.firstChild;
						var _el$114 = _el$113.nextSibling;
						_$insert(_el$112, _$createComponent(AlertDialogClose, {
							class: "sp-btn",
							value: "cancel",
							children: "Cancel"
						}), _el$113);
						_$insert(_el$112, _$createComponent(AlertDialogClose, {
							get "class"() {
								return ["sp-btn", p.danger ? "sp-btn--danger" : "sp-btn--primary"];
							},
							value: "confirm",
							get children() {
								return p.confirm ?? "OK";
							}
						}), _el$114);
						return _el$112;
					})()
				];
			}
		})];
	}
}));
export const Prompt = def("sparrow.prompt@1", (p) => {
	let answered = false;
	const answer = (v) => {
		if (answered) return;
		answered = true;
		p.onResult(v);
	};
	return _$createComponent(AlertDialog, {
		open: true,
		onOpenChange: (open) => {
			if (!open) answer(undefined);
		},
		get children() {
			return [_$createComponent(AlertDialogBackdrop, { class: "sp-ui sp-scrim sp-scrim--center" }), _$createComponent(AlertDialogContent, {
				class: "sp-ui sp-dialog sp-dialog--sm",
				"data-part": "prompt",
				"data-size": "sm",
				get children() {
					return [(() => {
						var _el$115 = _tmpl$39();
						var _el$116 = _el$115.firstChild;
						var _el$117 = _el$116.firstChild;
						var _el$118 = _el$117.nextSibling;
						_$insert(_el$116, _$createComponent(AlertDialogTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}), _el$117);
						_$insert(_el$116, (() => {
							var _c$23 = _$memo(() => {
								return !!p.body;
							});
							return () => {
								return _c$23() ? _$createComponent(AlertDialogDescription, {
									class: "sp-dialog__sub",
									get children() {
										return p.body;
									}
								}) : void 0;
							};
						})(), _el$118);
						_$insert(_el$115, _$createComponent(AlertDialogClose, {
							class: "sp-icon-btn",
							"aria-label": "Cancel",
							get children() {
								return _$createComponent(Icon, { name: "x" });
							}
						}), null);
						return _el$115;
					})(), (() => {
						var _el$119 = _tmpl$40();
						_$insert(_el$119, _$createComponent(Form, {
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
							onSubmit: (v) => answer(v[p.field.key])
						}));
						return _el$119;
					})()];
				}
			})];
		}
	});
});
const TOAST_TYPE = {
	neutral: "default",
	info: "info",
	ok: "success",
	warn: "warning",
	danger: "error"
};
/** How long a toast shows: 5 s, at least 8 s with an action, and 0 for until it's dismissed. */
export const toastDuration = (t) => t.duration === 0 ? Infinity : Math.max(t.duration ?? 5e3, t.action ? 8e3 : 0);
// ui-sdk's toaster times, stacks, pauses and announces the toasts; `items` is the queue, and a toast that leaves it
// (timed out, closed, swiped, or dismissed by code) leaves both.
export const Toasts = def("sparrow.toasts@1", (p) => {
	const toaster = createToaster();
	const shown = new Set();
	createEffect(() => [...p.items], (items) => {
		const live = new Set(items.map((t) => t.id));
		for (const id of [...shown]) {
			if (live.has(id)) continue;
			shown.delete(id);
			toaster.dismiss(String(id));
		}
		for (const t of items) {
			if (shown.has(t.id)) continue;
			shown.add(t.id);
			toaster({
				id: String(t.id),
				title: t.title,
				description: t.description,
				type: TOAST_TYPE[t.tone ?? "neutral"],
				duration: toastDuration(t),
				data: t.tone ?? "neutral",
				action: t.action && {
					label: t.action.label,
					onAction: () => t.action.run()
				},
				onDismiss: () => {
					if (!shown.delete(t.id)) return;
					p.dismiss(t.id);
				}
			});
		}
	});
	onCleanup(() => toaster.dismiss());
	return _$createComponent(ToastRegion, {
		toaster,
		class: "sp-ui sp-toasts",
		"data-part": "toasts",
		"aria-label": "Notifications",
		side: "bottom",
		align: "end",
		children: (t) => _$createComponent(ToastPart, {
			class: "sp-toast",
			"data-part": "toast",
			get "data-tone"() {
				return t.data;
			},
			get children() {
				return [
					(() => {
						var _el$120 = _tmpl$5();
						_$effect(() => _$readShallow(["sp-dot", DOT[t.data]]), (_v$, _$p) => {
							_$className(_el$120, _v$, _$p);
						});
						return _el$120;
					})(),
					(() => {
						var _el$121 = _tmpl$51();
						var _el$122 = _el$121.firstChild;
						var _el$123 = _el$122.nextSibling;
						_$insert(_el$121, _$createComponent(ToastTitle, { class: "sp-toast__title" }), _el$122);
						_$insert(_el$121, (() => {
							var _c$24 = _$memo(() => {
								return !!t.description;
							});
							return () => {
								return _c$24() ? _$createComponent(ToastDescription, { class: "sp-toast__desc" }) : void 0;
							};
						})(), _el$123);
						return _el$121;
					})(),
					_$createComponent(Show, {
						get when() {
							return t.action;
						},
						get children() {
							return _$createComponent(ToastAction, { class: "sp-btn sp-btn--sm" });
						}
					}),
					_$createComponent(ToastClose, {
						class: "sp-icon-btn sp-icon-btn--sm",
						"aria-label": "Dismiss",
						get children() {
							return _$createComponent(Icon, {
								name: "x",
								size: "sm"
							});
						}
					})
				];
			}
		})
	});
});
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
_$delegateEvents(["click", "keydown"]);
