import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { setStyleProperty as _$setStyleProperty } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=sp-row-editor data-part=row-editor role=group><!><!>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-row-editor__head aria-hidden=true><span>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<ul class=sp-row-editor__list>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-row-editor__empty>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span class=sp-row-editor__title>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<li class=sp-row-editor__row><div class=sp-row-editor__card-head><span class=sp-row-editor__card-title></span></div><!><!>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<div class=sp-row-editor__cell>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<div class=sp-row-editor__remove>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div class=sp-row-editor__foot><button type=button class="sp-btn sp-btn--sm"><!><!>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<div class=sp-setting-row data-part=setting-row><div class=sp-setting-row__text><!><!></div><div class=sp-setting-row__control>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<label class=sp-setting-row__label>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<span class=sp-setting-row__label>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<span class=sp-setting-row__description>`);
/// <reference lib="dom" />
// Forms (spec/ui.md sections 3 and 4): a form from a struct type's annotations, an editor for a list of rows
// (environment variables, ports), and a settings row.
import { For, Show, createMemo, createUniqueId } from "solid-js";
import { def } from "./def.js";
import { fieldsFor, startValues, structValue, titleOf, withChoices } from "./fields.js";
import { Control, Field, Form, Icon, IconButton, labelIdOf, textOf } from "./kit.js";
// ---------- schema form ----------
export const SchemaForm = def("sparrow.schema-form@1", (p) => {
	const fields = createMemo(() => {
		const out = fieldsFor(p.facet, p.type, { prefix: p.prefix });
		return p.choices ? withChoices(out, p.choices) : out;
	});
	return _$createComponent(Form, {
		get fields() {
			return fields();
		},
		get value() {
			return p.value;
		},
		get problems() {
			return p.problems;
		},
		get submit() {
			return p.submit;
		},
		get actions() {
			return p.actions;
		},
		onChange: (v) => p.onChange?.(structValue(fields(), v)),
		get onSubmit() {
			return p.onSubmit ? (v) => p.onSubmit(structValue(fields(), v)) : undefined;
		}
	});
});
// ---------- row editor ----------
export const RowEditor = def("sparrow.row-editor@1", (p) => {
	const base = createUniqueId();
	const indices = createMemo(() => p.value.map((_, i) => i));
	const titleAt = (i) => {
		const row = p.value[i] ?? {};
		if (p.title) return p.title(row, i);
		const first = p.columns[0];
		const v = first ? row[first.key] : undefined;
		return v !== undefined && v !== "" && typeof v !== "object" ? textOf(v) : `Row ${i + 1}`;
	};
	const set = (i, key, v) => p.onChange(p.value.map((r, j) => j === i ? {
		...r,
		[key]: v
	} : r));
	const remove = (i) => {
		p.onChange(p.value.filter((_, j) => j !== i));
		// Focus goes to the row that took its place, or the add button.
		queueMicrotask(() => {
			const next = document.getElementById(`${base}-${Math.min(i, p.value.length - 1)}-${p.columns[0]?.key}`) ?? document.getElementById(`${base}-add`);
			next?.focus();
		});
	};
	const add = () => {
		const n = p.value.length;
		p.onChange([...p.value, p.newRow ? p.newRow() : startValues(p.columns)]);
		queueMicrotask(() => document.getElementById(`${base}-${n}-${p.columns[0]?.key}`)?.focus());
	};
	const full = () => p.max !== undefined && p.value.length >= p.max;
	var _el$ = _tmpl$();
	var _el$2 = _el$.firstChild;
	var _el$3 = _el$2.nextSibling;
	_$insert(_el$, (() => {
		var _c$ = _$memo(() => {
			return p.value.length > 0;
		});
		return () => {
			return _c$() ? [(() => {
				var _el$4 = _tmpl$2();
				var _el$5 = _el$4.firstChild;
				_$insert(_el$4, _$createComponent(For, {
					get each() {
						return p.columns;
					},
					children: (c) => (() => {
						var _el$8 = _tmpl$5();
						_$insert(_el$8, () => {
							return titleOf(c);
						});
						return _el$8;
					})()
				}), _el$5);
				return _el$4;
			})(), (() => {
				var _el$6 = _tmpl$3();
				_$insert(_el$6, _$createComponent(For, {
					get each() {
						return indices();
					},
					children: (i) => (() => {
						var _el$9 = _tmpl$6();
						var _el$10 = _el$9.firstChild;
						var _el$11 = _el$10.firstChild;
						var _el$12 = _el$10.nextSibling;
						var _el$13 = _el$12.nextSibling;
						_$insert(_el$11, () => {
							return titleAt(i);
						});
						_$insert(_el$9, _$createComponent(For, {
							get each() {
								return p.columns;
							},
							children: (c) => {
								const id = `${base}-${i}-${c.key}`;
								const problem = () => p.problems?.[`${i}.${c.key}`];
								var _el$14 = _tmpl$7();
								_$insert(_el$14, _$createComponent(Field, {
									get label() {
										return titleOf(c);
									},
									for: id,
									get error() {
										return problem();
									},
									get required() {
										return c.required;
									},
									get children() {
										return _$createComponent(Control, {
											id,
											get spec() {
												return _$memo(() => {
													return !!p.readOnly;
												})() ? {
													...c,
													readOnly: true
												} : c;
											},
											get value() {
												return p.value[i]?.[c.key];
											},
											get invalid() {
												return !!problem();
											},
											onChange: (v) => set(i, c.key, v)
										});
									}
								}));
								return _el$14;
							}
						}), _el$12);
						_$insert(_el$9, (() => {
							var _c$3 = _$memo(() => {
								return !p.readOnly;
							});
							return () => {
								return _c$3() ? (() => {
									var _el$15 = _tmpl$8();
									_$insert(_el$15, _$createComponent(IconButton, {
										icon: "trash",
										size: "sm",
										variant: "ghost",
										get label() {
											return `Remove ${titleAt(i)}`;
										},
										onClick: () => remove(i)
									}));
									return _el$15;
								})() : void 0;
							};
						})(), _el$13);
						_$effect(() => titleAt(i), (_v$) => {
							_$setAttribute(_el$9, "aria-label", _v$);
						});
						return _el$9;
					})()
				}));
				return _el$6;
			})()] : _$createComponent(Show, {
				get when() {
					return p.empty;
				},
				get children() {
					var _el$7 = _tmpl$4();
					_$insert(_el$7, () => {
						return p.empty;
					});
					return _el$7;
				}
			});
		};
	})(), _el$2);
	_$insert(_el$, (() => {
		var _c$2 = _$memo(() => {
			return !!(!p.readOnly && !full());
		});
		return () => {
			return _c$2() ? (() => {
				var _el$16 = _tmpl$9();
				var _el$17 = _el$16.firstChild;
				var _el$18 = _el$17.firstChild;
				var _el$19 = _el$18.nextSibling;
				_el$17._$$click = add;
				_$setAttribute(_el$17, "id", `${base}-add`);
				_$insert(_el$17, _$createComponent(Icon, {
					name: "plus",
					size: "sm"
				}), _el$18);
				_$insert(_el$17, () => {
					return p.add ?? "Add";
				}, _el$19);
				return _el$16;
			})() : void 0;
		};
	})(), _el$3);
	_$effect(() => {
		return {
			e: p.label,
			t: String(p.columns.length)
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$, "aria-label", e);
		t !== _p$?.t && _$setStyleProperty(_el$, "--sp-row-editor-cols", t);
	});
	return _el$;
});
// ---------- setting row ----------
export const SettingRow = def("sparrow.setting-row@1", (p) => (() => {
	var _el$20 = _tmpl$10();
	var _el$21 = _el$20.firstChild;
	var _el$22 = _el$21.firstChild;
	var _el$23 = _el$22.nextSibling;
	var _el$24 = _el$21.nextSibling;
	_$insert(_el$21, (() => {
		var _c$4 = _$memo(() => {
			return !!p.for;
		});
		return () => {
			return _c$4() ? (() => {
				var _el$25 = _tmpl$11();
				_$insert(_el$25, () => {
					return p.label;
				});
				_$effect(() => {
					return {
						e: p.for,
						t: labelIdOf(p.for)
					};
				}, ({ e, t }, _p$) => {
					e !== _p$?.e && _$setAttribute(_el$25, "for", e);
					t !== _p$?.t && _$setAttribute(_el$25, "id", t);
				});
				return _el$25;
			})() : (() => {
				var _el$26 = _tmpl$12();
				_$insert(_el$26, () => {
					return p.label;
				});
				return _el$26;
			})();
		};
	})(), _el$22);
	_$insert(_el$21, (() => {
		var _c$5 = _$memo(() => {
			return !!p.description;
		});
		return () => {
			return _c$5() ? (() => {
				var _el$27 = _tmpl$13();
				_$insert(_el$27, () => {
					return p.description;
				});
				return _el$27;
			})() : void 0;
		};
	})(), _el$23);
	_$insert(_el$24, () => {
		return p.children;
	});
	_$effect(() => p.danger ? "" : undefined, (_v$) => {
		_$setAttribute(_el$20, "data-danger", _v$);
	});
	return _el$20;
})());
_$delegateEvents(["click"]);
