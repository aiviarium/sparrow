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
var _tmpl$6 = /* @__PURE__ */ _$template(`<span data-part=badge>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<span class=sp-state data-part=state><span>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<div data-part=callout><div class=sp-note__body><!><!></div><!>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<strong class=sp-note__title>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<div class=sp-note__actions>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-empty data-part=empty><div class=sp-empty__title></div><!><!>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<div class=sp-empty__text>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<div class=sp-empty__actions>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<div data-part=stat><div class=sp-stat__label></div><div class=sp-stat__value>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<div class=sp-stat__hint>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<span class=sp-faint>—`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<span class=sp-chips>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<span class=sp-tag>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<code class=sp-mono>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<label class=sp-field__label><!><!>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<span class=sp-field__required aria-hidden=true> *`);
var _tmpl$22 = /* @__PURE__ */ _$template(`<div class=sp-field__error role=alert>`);
var _tmpl$23 = /* @__PURE__ */ _$template(`<div class=sp-field__help>`);
var _tmpl$24 = /* @__PURE__ */ _$template(`<div class="sp-field sp-field--inline"data-part=field data-inline><div class=sp-field__control></div><div class=sp-field__text><!><!>`);
var _tmpl$25 = /* @__PURE__ */ _$template(`<div class=sp-field data-part=field><!><!><!>`);
var _tmpl$26 = /* @__PURE__ */ _$template(`<div class=sp-input-row><!><!>`);
var _tmpl$27 = /* @__PURE__ */ _$template(`<form class=sp-form data-part=form novalidate><!><div class=sp-form__actions>`);
var _tmpl$28 = /* @__PURE__ */ _$template(`<div class=sp-switches>`);
var _tmpl$29 = /* @__PURE__ */ _$template(`<div class=sp-dialog__head><div class=sp-dialog__titles><!><!>`);
var _tmpl$30 = /* @__PURE__ */ _$template(`<div class=sp-dialog__body>`);
var _tmpl$31 = /* @__PURE__ */ _$template(`<div class=sp-dialog__foot>`);
var _tmpl$32 = /* @__PURE__ */ _$template(`<div class="sp-ui sp-immersive sp-flow"data-part=flow role=dialog aria-modal=true tabindex=-1><div class=sp-flow__bar><div class=sp-flow__start></div><div class=sp-flow__name></div><div class=sp-flow__end></div></div><div><div><!><!><!><!>`);
var _tmpl$33 = /* @__PURE__ */ _$template(`<ol class=sp-flow__steps aria-label=Steps>`);
var _tmpl$34 = /* @__PURE__ */ _$template(`<li><span class=sp-flow__num></span><span class=sp-flow__label>`);
var _tmpl$35 = /* @__PURE__ */ _$template(`<h1 class=sp-flow__heading>`);
var _tmpl$36 = /* @__PURE__ */ _$template(`<p class=sp-flow__text>`);
var _tmpl$37 = /* @__PURE__ */ _$template(`<div class=sp-flow__foot><div class=sp-flow__foot-inner><!><!>`);
var _tmpl$38 = /* @__PURE__ */ _$template(`<span class=sp-flow__back>`);
var _tmpl$39 = /* @__PURE__ */ _$template(`<div class=sp-dialog__head><div class=sp-dialog__titles>`);
var _tmpl$40 = /* @__PURE__ */ _$template(`<div class=sp-dialog__foot><!><!>`);
var _tmpl$41 = /* @__PURE__ */ _$template(`<div class=sp-toast__text><!><!>`);
/// <reference lib="dom" />
// The fallback: a default for every sparrow.*@1 part (spec/ui.md section 3), on the sp-* stylesheet.
import { For, Show, createEffect, createMemo, onCleanup, createSignal, createUniqueId, untrack } from "solid-js";
import { Dynamic, Portal } from "@solidjs/web";
import { Dialog as DialogRoot, DialogBackdrop, DialogContent, DialogDescription, DialogTitle } from "@ui-sdk/solid/dialog";
import { MenuContent, MenuItem as MenuEntry, Menu as MenuRoot, MenuTrigger } from "@ui-sdk/solid/menu";
import { AlertDialog, AlertDialogBackdrop, AlertDialogClose, AlertDialogContent, AlertDialogDescription, AlertDialogTitle } from "@ui-sdk/solid/alert-dialog";
import { createToaster, Toast as ToastPart, ToastAction, ToastClose, ToastDescription, ToastRegion, ToastTitle } from "@ui-sdk/solid/toast";
import { ICONS } from "../common.js";
import { FIELD_KINDS, JsonText, titleOf, validate } from "./fields.js";
import { cell } from "./cell.js";
import { PART_NAME } from "./parts.js";
import { sheetOr } from "./phone.js";
import { root } from "./root.js";
import { def } from "./def.js";
import { Tooltip } from "./primitives.js";
import { DatePicker, NumberField, PasswordInput, Segmented, Select, Slider, Switch, TagInput, TextArea, TextField, TimeInput } from "./controls.js";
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
				var _el$8 = _tmpl$4();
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
									var _el$9 = _tmpl$5();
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
	var _el$10 = _tmpl$6();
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
	var _el$11 = _tmpl$7();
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
	var _el$13 = _tmpl$8();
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
				var _el$18 = _tmpl$9();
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
				var _el$19 = _tmpl$10();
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
	var _el$20 = _tmpl$11();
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
				var _el$24 = _tmpl$12();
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
				var _el$25 = _tmpl$13();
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
	var _el$26 = _tmpl$14();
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
				var _el$29 = _tmpl$15();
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
		if (v === undefined || v === null || v === "") return _tmpl$16();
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
				var _el$31 = _tmpl$17();
				_$insert(_el$31, _$createComponent(For, {
					each: v,
					children: (t) => (() => {
						var _el$32 = _tmpl$18();
						_$insert(_el$32, () => {
							return String(t);
						});
						return _el$32;
					})()
				}));
				return _el$31;
			})() : String(v);
			case "json":
				var _el$33 = _tmpl$19();
				_$insert(_el$33, () => {
					return toJson(v);
				});
				return _el$33;
			default: return typeof v === "string" ? v : textOf(v);
		}
	};
	var _el$34 = _tmpl$5();
	_$insert(_el$34, shown);
	_$effect(() => !!p.spec.mono, (_v$) => {
		_el$34.classList.toggle("sp-mono", _v$);
	});
	return _el$34;
});
// ---------------------------------------------------------------------------------------------------------------
// Fields and forms
// ---------------------------------------------------------------------------------------------------------------
export const Field = def("sparrow.field@1", (p) => {
	const label = () => (() => {
		var _el$35 = _tmpl$20();
		var _el$36 = _el$35.firstChild;
		var _el$37 = _el$36.nextSibling;
		_$insert(_el$35, () => {
			return p.label;
		}, _el$36);
		_$insert(_el$35, (() => {
			var _c$8 = _$memo(() => {
				return !!p.required;
			});
			return () => {
				return _c$8() ? _tmpl$21() : void 0;
			};
		})(), _el$37);
		_$effect(() => {
			return {
				e: p.for,
				t: p.for ? labelIdOf(p.for) : undefined
			};
		}, ({ e, t }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$35, "for", e);
			t !== _p$?.t && _$setAttribute(_el$35, "id", t);
		});
		return _el$35;
	})();
	const notes = () => [_$memo(() => {
		return _$memo(() => {
			return !!p.error;
		})() ? (() => {
			var _el$39 = _tmpl$22();
			_$insert(_el$39, () => {
				return p.error;
			});
			return _el$39;
		})() : void 0;
	}), _$memo(() => {
		return _$memo(() => {
			return !!(p.help && !p.error);
		})() ? (() => {
			var _el$40 = _tmpl$23();
			_$insert(_el$40, () => {
				return p.help;
			});
			return _el$40;
		})() : void 0;
	})];
	return _$memo(() => {
		return _$memo(() => {
			return !!p.inline;
		})() ? (() => {
			var _el$41 = _tmpl$24();
			var _el$42 = _el$41.firstChild;
			var _el$43 = _el$42.nextSibling;
			var _el$44 = _el$43.firstChild;
			var _el$45 = _el$44.nextSibling;
			_$insert(_el$42, () => {
				return p.children;
			});
			_$insert(_el$43, label, _el$44);
			_$insert(_el$43, notes, _el$45);
			_$effect(() => {
				return {
					e: !!p.error,
					t: p.error ? "" : undefined
				};
			}, ({ e, t }, _p$) => {
				e !== _p$?.e && _el$41.classList.toggle("sp-field--error", e);
				t !== _p$?.t && _$setAttribute(_el$41, "data-invalid", t);
			});
			return _el$41;
		})() : (() => {
			var _el$46 = _tmpl$25();
			var _el$47 = _el$46.firstChild;
			var _el$48 = _el$47.nextSibling;
			var _el$49 = _el$48.nextSibling;
			_$insert(_el$46, label, _el$47);
			_$insert(_el$46, () => {
				return p.children;
			}, _el$48);
			_$insert(_el$46, notes, _el$49);
			_$effect(() => {
				return {
					e: !!p.error,
					t: p.error ? "" : undefined
				};
			}, ({ e, t }, _p$) => {
				e !== _p$?.e && _el$46.classList.toggle("sp-field--error", e);
				t !== _p$?.t && _$setAttribute(_el$46, "data-invalid", t);
			});
			return _el$46;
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
		var _el$50 = _tmpl$26();
		var _el$51 = _el$50.firstChild;
		var _el$52 = _el$51.nextSibling;
		_$insert(_el$50, _$createComponent(NumberField, {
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
		}), _el$51);
		_$insert(_el$50, _$createComponent(Segmented, {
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
		}), _el$52);
		return _el$50;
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
		var _el$53 = _tmpl$26();
		var _el$54 = _el$53.firstChild;
		var _el$55 = _el$54.nextSibling;
		_$insert(_el$53, _$createComponent(DatePicker, {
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
		}), _el$54);
		_$insert(_el$53, _$createComponent(TimeInput, {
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
		}), _el$55);
		return _el$53;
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
	var _el$56 = _tmpl$27();
	var _el$57 = _el$56.firstChild;
	var _el$58 = _el$57.nextSibling;
	_el$56.addEventListener("submit", (ev) => void submit(ev));
	_$insert(_el$56, _$createComponent(For, {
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
				var _el$59 = _tmpl$28();
				_$insert(_el$59, fields);
				return _el$59;
			})() : fields();
		}
	}), _el$57);
	_$insert(_el$56, (() => {
		var _c$9 = _$memo(() => {
			return !!error();
		});
		return () => {
			return _c$9() ? _$createComponent(Callout, {
				tone: "danger",
				get children() {
					return error();
				}
			}) : void 0;
		};
	})(), _el$58);
	_$insert(_el$58, _$createComponent(Button, {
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
		_$setAttribute(_el$56, "data-busy", _v$);
	});
	return _el$56;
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
						var _el$60 = _tmpl$29();
						var _el$61 = _el$60.firstChild;
						var _el$62 = _el$61.firstChild;
						var _el$63 = _el$62.nextSibling;
						_$insert(_el$61, _$createComponent(DialogTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}), _el$62);
						_$insert(_el$61, (() => {
							var _c$10 = _$memo(() => {
								return !!p.description;
							});
							return () => {
								return _c$10() ? _$createComponent(DialogDescription, {
									class: "sp-dialog__sub",
									get children() {
										return p.description;
									}
								}) : void 0;
							};
						})(), _el$63);
						_$insert(_el$60, _$createComponent(IconButton, {
							icon: "x",
							label: "Close",
							onClick: () => p.onClose()
						}), null);
						return _el$60;
					})(),
					_$createComponent(Show, {
						get when() {
							return p.children;
						},
						get children() {
							var _el$64 = _tmpl$30();
							_$insert(_el$64, () => {
								return p.children;
							});
							return _el$64;
						}
					}),
					_$createComponent(Show, {
						get when() {
							return p.footer;
						},
						get children() {
							var _el$65 = _tmpl$31();
							_$insert(_el$65, () => {
								return p.footer;
							});
							return _el$65;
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
	var _el$66 = _tmpl$32();
	var _el$67 = _el$66.firstChild;
	var _el$68 = _el$67.firstChild;
	var _el$69 = _el$68.nextSibling;
	var _el$70 = _el$69.nextSibling;
	var _el$71 = _el$67.nextSibling;
	var _el$72 = _el$71.firstChild;
	var _el$73 = _el$72.firstChild;
	var _el$74 = _el$73.nextSibling;
	var _el$75 = _el$74.nextSibling;
	var _el$76 = _el$75.nextSibling;
	_el$66._$$keydown = (ev) => {
		if (ev.key !== "Escape" || ev.defaultPrevented) return;
		ev.preventDefault();
		p.onClose();
	};
	_$setAttribute(_el$66, "aria-labelledby", titleId);
	_$ref(() => {
		return (el) => queueMicrotask(() => {
			if (!el.contains(document.activeElement)) el.focus();
		});
	}, _el$66);
	_$setAttribute(_el$69, "id", titleId);
	_$insert(_el$69, () => {
		return p.title;
	});
	_$insert(_el$70, _$createComponent(Button, {
		variant: "ghost",
		onClick: () => p.onClose(),
		get children() {
			return p.closeLabel ?? "Cancel";
		}
	}));
	_$insert(_el$66, (() => {
		var _c$11 = _$memo(() => {
			return !!p.steps?.length;
		});
		return () => {
			return _c$11() ? (() => {
				var _el$77 = _tmpl$33();
				_$insert(_el$77, _$createComponent(For, {
					get each() {
						return p.steps;
					},
					children: (s, i) => (() => {
						var _el$78 = _tmpl$34();
						var _el$79 = _el$78.firstChild;
						var _el$80 = _el$79.nextSibling;
						_$insert(_el$79, (() => {
							var _c$15 = _$memo(() => {
								return i() < at();
							});
							return () => {
								return _c$15() ? _$createComponent(Icon, {
									name: "check",
									size: "sm"
								}) : i() + 1;
							};
						})());
						_$insert(_el$80, () => {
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
							_$className(_el$78, e, _p$?.e);
							t !== _p$?.t && _$setAttribute(_el$78, "aria-current", t);
						});
						return _el$78;
					})()
				}));
				return _el$77;
			})() : void 0;
		};
	})(), _el$71);
	_$insert(_el$72, (() => {
		var _c$12 = _$memo(() => {
			return !!p.heading;
		});
		return () => {
			return _c$12() ? (() => {
				var _el$81 = _tmpl$35();
				_$insert(_el$81, () => {
					return p.heading;
				});
				return _el$81;
			})() : void 0;
		};
	})(), _el$73);
	_$insert(_el$72, (() => {
		var _c$13 = _$memo(() => {
			return !!p.description;
		});
		return () => {
			return _c$13() ? (() => {
				var _el$82 = _tmpl$36();
				_$insert(_el$82, () => {
					return p.description;
				});
				return _el$82;
			})() : void 0;
		};
	})(), _el$74);
	_$insert(_el$72, () => {
		return p.children;
	}, _el$75);
	_$insert(_el$72, (() => {
		var _c$14 = _$memo(() => {
			return !!(p.footer || p.onBack);
		});
		return () => {
			return _c$14() ? (() => {
				var _el$83 = _tmpl$37();
				var _el$84 = _el$83.firstChild;
				var _el$85 = _el$84.firstChild;
				var _el$86 = _el$85.nextSibling;
				_$insert(_el$84, (() => {
					var _c$16 = _$memo(() => {
						return !!p.onBack;
					});
					return () => {
						return _c$16() ? (() => {
							var _el$87 = _tmpl$38();
							_$insert(_el$87, _$createComponent(Button, {
								icon: "back",
								onClick: () => p.onBack?.(),
								children: "Back"
							}));
							return _el$87;
						})() : void 0;
					};
				})(), _el$85);
				_$insert(_el$84, () => {
					return p.footer;
				}, _el$86);
				return _el$83;
			})() : void 0;
		};
	})(), _el$76);
	_$effect(() => {
		return {
			e: p.size ?? "md",
			t: _$readShallow(["sp-flow__stage", p.size === "full" && "sp-flow__stage--full"]),
			a: ["sp-flow__card", `sp-flow__card--${p.size ?? "md"}`]
		};
	}, ({ e, t, a }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$66, "data-size", e);
		_$className(_el$71, t, _p$?.t);
		_$className(_el$72, a, _p$?.a);
	});
	return _el$66;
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
						var _el$88 = _tmpl$39();
						var _el$89 = _el$88.firstChild;
						_$insert(_el$89, _$createComponent(AlertDialogTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}));
						return _el$88;
					})(),
					_$createComponent(Show, {
						get when() {
							return p.body;
						},
						get children() {
							var _el$90 = _tmpl$30();
							_$insert(_el$90, _$createComponent(AlertDialogDescription, {
								class: "sp-muted",
								get children() {
									return p.body;
								}
							}));
							return _el$90;
						}
					}),
					(() => {
						var _el$91 = _tmpl$40();
						var _el$92 = _el$91.firstChild;
						var _el$93 = _el$92.nextSibling;
						_$insert(_el$91, _$createComponent(AlertDialogClose, {
							class: "sp-btn",
							value: "cancel",
							children: "Cancel"
						}), _el$92);
						_$insert(_el$91, _$createComponent(AlertDialogClose, {
							get "class"() {
								return ["sp-btn", p.danger ? "sp-btn--danger" : "sp-btn--primary"];
							},
							value: "confirm",
							get children() {
								return p.confirm ?? "OK";
							}
						}), _el$93);
						return _el$91;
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
						var _el$94 = _tmpl$29();
						var _el$95 = _el$94.firstChild;
						var _el$96 = _el$95.firstChild;
						var _el$97 = _el$96.nextSibling;
						_$insert(_el$95, _$createComponent(AlertDialogTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}), _el$96);
						_$insert(_el$95, (() => {
							var _c$17 = _$memo(() => {
								return !!p.body;
							});
							return () => {
								return _c$17() ? _$createComponent(AlertDialogDescription, {
									class: "sp-dialog__sub",
									get children() {
										return p.body;
									}
								}) : void 0;
							};
						})(), _el$97);
						_$insert(_el$94, _$createComponent(AlertDialogClose, {
							class: "sp-icon-btn",
							"aria-label": "Cancel",
							get children() {
								return _$createComponent(Icon, { name: "x" });
							}
						}), null);
						return _el$94;
					})(), (() => {
						var _el$98 = _tmpl$30();
						_$insert(_el$98, _$createComponent(Form, {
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
						return _el$98;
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
						var _el$99 = _tmpl$5();
						_$effect(() => _$readShallow(["sp-dot", DOT[t.data]]), (_v$, _$p) => {
							_$className(_el$99, _v$, _$p);
						});
						return _el$99;
					})(),
					(() => {
						var _el$100 = _tmpl$41();
						var _el$101 = _el$100.firstChild;
						var _el$102 = _el$101.nextSibling;
						_$insert(_el$100, _$createComponent(ToastTitle, { class: "sp-toast__title" }), _el$101);
						_$insert(_el$100, (() => {
							var _c$18 = _$memo(() => {
								return !!t.description;
							});
							return () => {
								return _c$18() ? _$createComponent(ToastDescription, { class: "sp-toast__desc" }) : void 0;
							};
						})(), _el$102);
						return _el$100;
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
