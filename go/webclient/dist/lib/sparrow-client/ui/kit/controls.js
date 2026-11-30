import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { heldRead as _$heldRead } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<span class=sp-input__suffix>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<label class=sp-choice><span class=sp-choice__label>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<label class="sp-choice sp-choice--radio"><span class=sp-choice__text><span class=sp-choice__label>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-choice__help>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span class=sp-slider__value><!><!>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<div data-part=combobox><!><!>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<span class=sp-chip__label>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<span>Add “<!>”`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<div data-part=date-picker><!><!>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-calendar__head><!><!><!>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<input data-part=inline-field class=sp-inline-field>`);
/// <reference lib="dom" />
// Controls (spec/ui.md section 3): text, numbers, switches, choices, tags, dates and times. Each is a ui-sdk
// control with Sparrow's look; ui-sdk owns the behaviour, the keyboard and the ARIA. The field kinds (kit.tsx)
// are built from these.
import { For, Show, createSignal } from "solid-js";
import { Checkbox as CheckboxRoot, CheckboxIndicator } from "@ui-sdk/solid/checkbox";
import { Combobox as ComboboxRoot, ComboboxChip, ComboboxChipRemove, ComboboxChips, ComboboxContent, ComboboxCreate, ComboboxEmpty, ComboboxInput, ComboboxItem, ComboboxItemIndicator, ComboboxList, ComboboxTrigger, ComboboxValue } from "@ui-sdk/solid/combobox";
import { CalendarDay, CalendarGrid, CalendarHeading, CalendarNext, CalendarPrevious, CalendarWeekday, CalendarWeekdays, CalendarWeeks, DatePicker as DatePickerRoot, DatePickerContent, DatePickerInput, DatePickerTrigger } from "@ui-sdk/solid/date-picker";
import { Input, InputClear, InputGroup } from "@ui-sdk/solid/input";
import { NumberInput, NumberInputControl, NumberInputDecrement, NumberInputGroup, NumberInputIncrement } from "@ui-sdk/solid/number-input";
import { PasswordInput as PasswordRoot, PasswordInputControl, PasswordInputToggle } from "@ui-sdk/solid/password-input";
import { Radio, RadioGroup as RadioGroupRoot, RadioIndicator } from "@ui-sdk/solid/radio";
import { SegmentedControl, SegmentedControlIndicator, SegmentedControlItem } from "@ui-sdk/solid/segmented-control";
import { SelectContent, SelectItem, SelectItemIndicator, SelectLabel, Select as SelectRoot, SelectTrigger, SelectValue } from "@ui-sdk/solid/select";
import { Slider as SliderRoot, SliderControl, SliderIndicator, SliderThumb, SliderTrack, SliderValue } from "@ui-sdk/solid/slider";
import { Switch as SwitchRoot, SwitchThumb } from "@ui-sdk/solid/switch";
import { Textarea } from "@ui-sdk/solid/textarea";
import { TimeInput as TimeInputRoot } from "@ui-sdk/solid/time-input";
import { def } from "./def.js";
import { Icon } from "./kit.js";
import { sheetOr } from "./phone.js";
import { Kbd, hueOf } from "./primitives.js";
const invalidAttr = (on) => on ? "true" : undefined;
const labelOf = (c) => c.label ?? c.value;
/** The look of a text box around an input and what sits beside it. */
const box = (p, extra) => [
	"sp-input sp-input--group",
	extra,
	{
		"sp-input--error": !!p.invalid,
		"sp-mono": !!p.mono
	}
];
export const TextField = def("sparrow.text-field@1", (p) => _$createComponent(InputGroup, {
	get "class"() {
		return box(p);
	},
	"data-part": "text-field",
	get "data-invalid"() {
		return p.invalid ? "" : undefined;
	},
	get children() {
		return [
			_$createComponent(Show, {
				get when() {
					return p.icon;
				},
				children: (name) => _$createComponent(Icon, {
					get name() {
						return name();
					},
					size: "sm"
				})
			}),
			_$createComponent(Input, {
				get id() {
					return p.id;
				},
				class: "sp-input__bare",
				get type() {
					return p.type ?? "text";
				},
				get value() {
					return p.value ?? "";
				},
				get placeholder() {
					return p.placeholder;
				},
				get maxlength() {
					return p.maxLength;
				},
				get readonly() {
					return p.readOnly;
				},
				get disabled() {
					return p.disabled;
				},
				get autocomplete() {
					return p.autoComplete ?? "off";
				},
				get spellcheck() {
					return p.mono ? false : undefined;
				},
				get "aria-label"() {
					return p.label;
				},
				get "aria-invalid"() {
					return invalidAttr(p.invalid);
				},
				onValueChange: (v) => p.onChange(v)
			}),
			_$createComponent(Show, {
				get when() {
					return p.suffix;
				},
				get children() {
					var _el$ = _tmpl$();
					_$insert(_el$, () => {
						return p.suffix;
					});
					return _el$;
				}
			}),
			_$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return !!p.clearable;
					})() ? !p.readOnly : p.clearable;
				},
				get children() {
					return _$createComponent(InputClear, {
						class: "sp-input__btn",
						get "aria-label"() {
							return _$memo(() => {
								return !!p.label;
							})() ? `Clear ${p.label}` : "Clear";
						},
						get children() {
							return _$createComponent(Icon, {
								name: "x",
								size: "sm"
							});
						}
					});
				}
			})
		];
	}
}));
export const SearchField = def("sparrow.search-field@1", (p) => _$createComponent(InputGroup, {
	get "class"() {
		return box({}, "sp-search");
	},
	"data-part": "search-field",
	get children() {
		return [
			_$createComponent(Icon, {
				name: "search",
				size: "sm"
			}),
			_$createComponent(Input, {
				get id() {
					return p.id;
				},
				class: "sp-input__bare",
				type: "search",
				get value() {
					return p.value ?? "";
				},
				get placeholder() {
					return p.placeholder ?? "Search";
				},
				get disabled() {
					return p.disabled;
				},
				autocomplete: "off",
				get "aria-label"() {
					return p.label ?? "Search";
				},
				onValueChange: (v) => p.onChange(v),
				onKeyDown: (ev) => {
					if (ev.key === "Enter" && !ev.isComposing) p.onSubmit?.(ev.currentTarget.value);
				}
			}),
			_$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return !!p.shortcut;
					})() ? !p.value : p.shortcut;
				},
				get children() {
					return _$createComponent(Kbd, { get keys() {
						return p.shortcut;
					} });
				}
			}),
			_$createComponent(InputClear, {
				class: "sp-input__btn",
				"aria-label": "Clear search",
				get children() {
					return _$createComponent(Icon, {
						name: "x",
						size: "sm"
					});
				}
			})
		];
	}
}));
export const TextArea = def("sparrow.text-area@1", (p) => _$createComponent(Textarea, {
	get id() {
		return p.id;
	},
	get "class"() {
		return ["sp-input sp-input--area", {
			"sp-input--error": !!p.invalid,
			"sp-mono": !!p.mono
		}];
	},
	"data-part": "text-area",
	get value() {
		return p.value ?? "";
	},
	get rows() {
		return p.rows ?? 4;
	},
	get autoResize() {
		return p.autoResize;
	},
	get placeholder() {
		return p.placeholder;
	},
	get maxlength() {
		return p.maxLength;
	},
	get readonly() {
		return p.readOnly;
	},
	get disabled() {
		return p.disabled;
	},
	get spellcheck() {
		return p.mono ? false : undefined;
	},
	get "aria-label"() {
		return p.label;
	},
	get "aria-invalid"() {
		return invalidAttr(p.invalid);
	},
	submitShortcut: "mod+enter",
	get onSubmit() {
		return p.onSubmit ? (v) => p.onSubmit?.(v) : undefined;
	},
	onValueChange: (v) => p.onChange(v)
}));
export const NumberField = def("sparrow.number-field@1", (p) => _$createComponent(NumberInput, {
	get value() {
		return p.value ?? null;
	},
	get min() {
		return p.min;
	},
	get max() {
		return p.max;
	},
	get step() {
		return p.step;
	},
	get readOnly() {
		return p.readOnly;
	},
	get disabled() {
		return p.disabled;
	},
	format: {
		maximumFractionDigits: 20,
		useGrouping: false
	},
	onValueChange: (v) => p.onChange(v ?? undefined),
	get children() {
		return _$createComponent(NumberInputGroup, {
			get "class"() {
				return box(p, "sp-number");
			},
			"data-part": "number-field",
			get "data-invalid"() {
				return p.invalid ? "" : undefined;
			},
			get children() {
				return [
					_$createComponent(Show, {
						get when() {
							return p.stepper;
						},
						get children() {
							return _$createComponent(NumberInputDecrement, {
								class: "sp-input__btn",
								"aria-label": "Decrease",
								get children() {
									return _$createComponent(Icon, {
										name: "minus",
										size: "sm"
									});
								}
							});
						}
					}),
					_$createComponent(NumberInputControl, {
						get id() {
							return p.id;
						},
						class: "sp-input__bare",
						get placeholder() {
							return p.placeholder;
						},
						get "aria-label"() {
							return p.label;
						},
						get "aria-invalid"() {
							return invalidAttr(p.invalid);
						}
					}),
					_$createComponent(Show, {
						get when() {
							return p.unit;
						},
						get children() {
							var _el$2 = _tmpl$();
							_$insert(_el$2, () => {
								return p.unit;
							});
							return _el$2;
						}
					}),
					_$createComponent(Show, {
						get when() {
							return p.stepper;
						},
						get children() {
							return _$createComponent(NumberInputIncrement, {
								class: "sp-input__btn",
								"aria-label": "Increase",
								get children() {
									return _$createComponent(Icon, {
										name: "plus",
										size: "sm"
									});
								}
							});
						}
					})
				];
			}
		});
	}
}));
export const PasswordInput = def("sparrow.password-input@1", (p) => _$createComponent(PasswordRoot, {
	get "class"() {
		return box(p);
	},
	"data-part": "password-input",
	get value() {
		return p.value ?? "";
	},
	get autoComplete() {
		return p.newPassword ? "new-password" : "current-password";
	},
	get readOnly() {
		return p.readOnly;
	},
	get disabled() {
		return p.disabled;
	},
	onValueChange: (v) => p.onChange(v),
	get children() {
		return [_$createComponent(PasswordInputControl, {
			get id() {
				return p.id;
			},
			class: "sp-input__bare",
			get placeholder() {
				return p.placeholder;
			},
			get "aria-label"() {
				return p.label;
			},
			get "aria-invalid"() {
				return invalidAttr(p.invalid);
			}
		}), _$createComponent(PasswordInputToggle, {
			class: "sp-input__btn",
			"aria-label": "Show password",
			children: (state) => _$createComponent(Icon, {
				get name() {
					return state.visible ? "eye-off" : "eye";
				},
				size: "sm"
			})
		})];
	}
}));
export const Switch = def("sparrow.switch@1", (p) => {
	const control = () => _$createComponent(SwitchRoot, {
		get id() {
			return p.id;
		},
		class: "sp-switch",
		"data-part": "switch",
		get checked() {
			return !!p.checked;
		},
		get disabled() {
			return p.disabled;
		},
		get readOnly() {
			return p.readOnly;
		},
		onCheckedChange: (on) => p.onChange(on),
		get children() {
			return _$createComponent(SwitchThumb, { class: "sp-switch__thumb" });
		}
	});
	return _$memo(() => {
		return _$memo(() => {
			return !!p.label;
		})() ? (() => {
			var _el$3 = _tmpl$2();
			var _el$4 = _el$3.firstChild;
			_$insert(_el$3, control, _el$4);
			_$insert(_el$4, () => {
				return p.label;
			});
			return _el$3;
		})() : control();
	});
});
export const Checkbox = def("sparrow.checkbox@1", (p) => {
	const control = () => _$createComponent(CheckboxRoot, {
		get id() {
			return p.id;
		},
		class: "sp-checkbox",
		"data-part": "checkbox",
		get checked() {
			return _$memo(() => {
				return p.checked === "mixed";
			})() ? "indeterminate" : !!p.checked;
		},
		get disabled() {
			return p.disabled;
		},
		get "aria-label"() {
			return p.ariaLabel;
		},
		onCheckedChange: (on) => p.onChange(on === true),
		get children() {
			return _$createComponent(CheckboxIndicator, {
				class: "sp-checkbox__mark",
				get children() {
					return _$createComponent(Icon, {
						get name() {
							return p.checked === "mixed" ? "minus" : "check";
						},
						size: "sm"
					});
				}
			});
		}
	});
	return _$memo(() => {
		return _$memo(() => {
			return !!p.label;
		})() ? (() => {
			var _el$5 = _tmpl$2();
			var _el$6 = _el$5.firstChild;
			_$insert(_el$5, control, _el$6);
			_$insert(_el$6, () => {
				return p.label;
			});
			return _el$5;
		})() : control();
	});
});
export const RadioGroup = def("sparrow.radio-group@1", (p) => _$createComponent(RadioGroupRoot, {
	get id() {
		return p.id;
	},
	class: "sp-radios",
	"data-part": "radio-group",
	get "data-orientation"() {
		return p.orientation ?? "vertical";
	},
	get value() {
		return p.value ?? null;
	},
	get disabled() {
		return p.disabled;
	},
	get readOnly() {
		return p.readOnly;
	},
	get "aria-label"() {
		return p.label;
	},
	get "aria-labelledby"() {
		return p.labelledBy;
	},
	onValueChange: (v) => v !== null && p.onChange(v),
	get children() {
		return _$createComponent(For, {
			get each() {
				return p.options;
			},
			children: (o) => (() => {
				var _el$7 = _tmpl$3();
				var _el$8 = _el$7.firstChild;
				var _el$9 = _el$8.firstChild;
				_$insert(_el$7, _$createComponent(Radio, {
					get value() {
						return o.value;
					},
					get disabled() {
						return o.disabled;
					},
					class: "sp-radio",
					get children() {
						return _$createComponent(RadioIndicator, { class: "sp-radio__dot" });
					}
				}), _el$8);
				_$insert(_el$9, () => {
					return labelOf(o);
				});
				_$insert(_el$8, (() => {
					var _c$ = _$memo(() => {
						return !!o.help;
					});
					return () => {
						return _c$() ? (() => {
							var _el$10 = _tmpl$4();
							_$insert(_el$10, () => {
								return o.help;
							});
							return _el$10;
						})() : void 0;
					};
				})(), null);
				_$effect(() => o.disabled ? "" : undefined, (_v$) => {
					_$setAttribute(_el$7, "data-disabled", _v$);
				});
				return _el$7;
			})()
		});
	}
}));
export const Segmented = def("sparrow.segmented@1", (p) => _$createComponent(SegmentedControl, {
	get id() {
		return p.id;
	},
	class: "sp-segmented",
	"data-part": "segmented",
	get "data-size"() {
		return p.size ?? "md";
	},
	get "data-fill"() {
		return p.fill ? "" : undefined;
	},
	get value() {
		return p.value ?? null;
	},
	get disabled() {
		return p.disabled;
	},
	get readOnly() {
		return p.readOnly;
	},
	get "aria-label"() {
		return p.label;
	},
	get "aria-labelledby"() {
		return p.labelledBy;
	},
	onValueChange: (v) => v !== null && p.onChange(v),
	get children() {
		return [_$createComponent(SegmentedControlIndicator, { class: "sp-segmented__indicator" }), _$createComponent(For, {
			get each() {
				return p.options;
			},
			children: (o) => _$createComponent(SegmentedControlItem, {
				get value() {
					return o.value;
				},
				get disabled() {
					return o.disabled;
				},
				class: "sp-segmented__item",
				get children() {
					return [_$createComponent(Show, {
						get when() {
							return o.icon;
						},
						children: (name) => _$createComponent(Icon, {
							get name() {
								return name();
							},
							size: "sm"
						})
					}), (() => {
						var _el$11 = _tmpl$5();
						_$insert(_el$11, () => {
							return labelOf(o);
						});
						return _el$11;
					})()];
				}
			})
		})];
	}
}));
export const Slider = def("sparrow.slider@1", (p) => _$createComponent(SliderRoot, {
	class: "sp-slider",
	"data-part": "slider",
	get value() {
		return p.value ?? p.min ?? 0;
	},
	get min() {
		return p.min ?? 0;
	},
	get max() {
		return p.max ?? 100;
	},
	get step() {
		return p.step ?? 1;
	},
	get disabled() {
		return p.disabled;
	},
	get readOnly() {
		return p.readOnly;
	},
	onValueChange: (v) => p.onChange(Array.isArray(v) ? v[0] : v),
	get children() {
		return [_$createComponent(SliderControl, {
			class: "sp-slider__control",
			get children() {
				return _$createComponent(SliderTrack, {
					class: "sp-slider__track",
					get children() {
						return [_$createComponent(SliderIndicator, { class: "sp-slider__fill" }), _$createComponent(SliderThumb, {
							get id() {
								return p.id;
							},
							class: "sp-slider__thumb",
							get "aria-label"() {
								return p.label;
							},
							get "aria-labelledby"() {
								return p.labelledBy;
							}
						})];
					}
				});
			}
		}), _$createComponent(Show, {
			get when() {
				return p.showValue !== false;
			},
			get children() {
				var _el$12 = _tmpl$6();
				var _el$13 = _el$12.firstChild;
				var _el$14 = _el$13.nextSibling;
				_$insert(_el$12, _$createComponent(SliderValue, {}), _el$13);
				_$insert(_el$12, (() => {
					var _c$2 = _$memo(() => {
						return !!p.unit;
					});
					return () => {
						return _c$2() ? _$memo(() => {
							return ` ${p.unit}`;
						}) : void 0;
					};
				})(), _el$14);
				return _el$12;
			}
		})];
	}
}));
export const Select = def("sparrow.select@1", (p) => {
	const items = () => [...p.noneLabel !== undefined ? [{
		value: "",
		label: p.noneLabel
	}] : [], ...p.options.map((o) => ({
		value: o.value,
		label: labelOf(o)
	}))];
	return _$createComponent(SelectRoot, {
		get items() {
			return items();
		},
		get presentation() {
			return sheetOr("popover");
		},
		get value() {
			return p.value || "";
		},
		get placeholder() {
			return p.placeholder ?? "Choose…";
		},
		get disabled() {
			return p.disabled || p.readOnly;
		},
		onValueChange: (v) => p.onChange(v ?? ""),
		get children() {
			return [
				_$createComponent(Show, {
					get when() {
						return _$memo(() => {
							return !!p.label;
						})() ? !p.labelledBy : p.label;
					},
					get children() {
						return _$createComponent(SelectLabel, {
							class: "sp-sr-only",
							get children() {
								return p.label;
							}
						});
					}
				}),
				_$createComponent(SelectTrigger, {
					get "class"() {
						return ["sp-input sp-select", { "sp-input--error": !!p.invalid }];
					},
					"data-part": "select",
					get "aria-labelledby"() {
						return p.labelledBy;
					},
					get "aria-invalid"() {
						return invalidAttr(p.invalid);
					},
					get children() {
						return [_$createComponent(SelectValue, { class: "sp-select__value" }), _$createComponent(Icon, {
							name: "chevron-down",
							size: "sm"
						})];
					}
				}),
				_$createComponent(SelectContent, {
					class: "sp-ui sp-menu sp-select__list",
					sideOffset: 4,
					get children() {
						return _$createComponent(For, {
							get each() {
								return items();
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
										var _el$15 = _tmpl$5();
										_$insert(_el$15, () => {
											return o.label;
										});
										_$effect(() => !!(o.value === ""), (_v$) => {
											_el$15.classList.toggle("sp-muted", _v$);
										});
										return _el$15;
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
				})
			];
		}
	});
});
/** The list part of a combobox: the choices with a check on the chosen ones. */
const ChoiceItems = (p) => _$createComponent(For, {
	get each() {
		return p.options;
	},
	children: (o) => _$createComponent(ComboboxItem, {
		get value() {
			return o.value;
		},
		get label() {
			return labelOf(o);
		},
		get disabled() {
			return o.disabled;
		},
		class: "sp-menu__item sp-select__item",
		get children() {
			return [(() => {
				var _el$16 = _tmpl$5();
				_$insert(_el$16, () => {
					return labelOf(o);
				});
				return _el$16;
			})(), _$createComponent(ComboboxItemIndicator, {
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
export const Combobox = def("sparrow.combobox@1", (p) => _$createComponent(ComboboxRoot, {
	get value() {
		return p.value || null;
	},
	get allowCustomValue() {
		return p.allowCustom;
	},
	autoHighlight: true,
	get presentation() {
		return sheetOr("popover");
	},
	get disabled() {
		return p.disabled;
	},
	get readOnly() {
		return p.readOnly;
	},
	itemToLabel: (v) => {
		const o = p.options.find((c) => c.value === v);
		return o ? labelOf(o) : v;
	},
	onValueChange: (v) => p.onChange(v ?? ""),
	get children() {
		return [(() => {
			var _el$17 = _tmpl$7();
			var _el$18 = _el$17.firstChild;
			var _el$19 = _el$18.nextSibling;
			_$insert(_el$17, _$createComponent(ComboboxInput, {
				get id() {
					return p.id;
				},
				class: "sp-input__bare",
				get placeholder() {
					return p.placeholder;
				},
				get "aria-label"() {
					return p.label;
				},
				get "aria-invalid"() {
					return invalidAttr(p.invalid);
				}
			}), _el$18);
			_$insert(_el$17, _$createComponent(ComboboxTrigger, {
				class: "sp-input__btn",
				"aria-label": "Show choices",
				get children() {
					return _$createComponent(Icon, {
						name: "chevron-down",
						size: "sm"
					});
				}
			}), _el$19);
			_$effect(() => {
				return {
					e: _$readShallow(box(p)),
					t: p.invalid ? "" : undefined
				};
			}, ({ e, t }, _p$) => {
				_$className(_el$17, e, _p$?.e);
				t !== _p$?.t && _$setAttribute(_el$17, "data-invalid", t);
			});
			return _el$17;
		})(), _$createComponent(ComboboxContent, {
			class: "sp-ui sp-menu sp-select__list",
			sideOffset: 4,
			get children() {
				return [_$createComponent(ComboboxEmpty, {
					class: "sp-menu__empty",
					get children() {
						return p.empty ?? "No matches";
					}
				}), _$createComponent(ComboboxList, { get children() {
					return _$createComponent(ChoiceItems, { get options() {
						return p.options;
					} });
				} })];
			}
		})];
	}
}));
export const TagInput = def("sparrow.tag-input@1", (p) => {
	const tags = () => p.value ?? [];
	// The suggestions, and any tag already chosen that is not one of them, so its chip and check show.
	const options = () => [...new Set([...p.suggestions ?? [], ...tags()])].map((value) => ({ value }));
	const add = (text) => {
		const tag = text.trim();
		if (tag && !tags().includes(tag)) p.onChange([...tags(), tag]);
	};
	return _$createComponent(ComboboxRoot, {
		multiple: true,
		get value() {
			return tags();
		},
		get maxSelected() {
			return p.max;
		},
		autoHighlight: true,
		get allowCustomValue() {
			return p.create !== false;
		},
		get presentation() {
			return sheetOr("popover");
		},
		get disabled() {
			return p.disabled;
		},
		get readOnly() {
			return p.readOnly;
		},
		onValueChange: (v) => p.onChange(v.map((t) => t.trim()).filter(Boolean)),
		get children() {
			return [_$createComponent(ComboboxChips, {
				get "class"() {
					return box(p, "sp-tags");
				},
				"data-part": "tag-input",
				get "data-invalid"() {
					return p.invalid ? "" : undefined;
				},
				get children() {
					return [_$createComponent(ComboboxValue, { children: (state) => _$createComponent(For, {
						get each() {
							return state.value;
						},
						children: (tag) => _$createComponent(ComboboxChip, {
							value: tag,
							class: "sp-chip",
							get "data-hue"() {
								return hueOf(tag);
							},
							get children() {
								return [(() => {
									var _el$20 = _tmpl$8();
									_$insert(_el$20, tag);
									return _el$20;
								})(), _$createComponent(Show, {
									get when() {
										return _$memo(() => {
											return !p.readOnly;
										})() && !p.disabled;
									},
									get children() {
										return _$createComponent(ComboboxChipRemove, {
											class: "sp-chip__remove",
											"aria-label": `Remove ${tag}`,
											get children() {
												return _$createComponent(Icon, {
													name: "x",
													size: "sm"
												});
											}
										});
									}
								})];
							}
						})
					}) }), _$createComponent(ComboboxInput, {
						get id() {
							return p.id;
						},
						class: "sp-input__bare",
						get placeholder() {
							return _$memo(() => {
								return !!tags().length;
							})() ? "" : p.placeholder ?? "Add a tag";
						},
						get "aria-label"() {
							return p.label;
						},
						get "aria-invalid"() {
							return invalidAttr(p.invalid);
						}
					})];
				}
			}), _$createComponent(ComboboxContent, {
				class: "sp-ui sp-menu sp-select__list",
				sideOffset: 4,
				get children() {
					return _$createComponent(ComboboxList, { get children() {
						return [_$createComponent(ChoiceItems, { get options() {
							return options();
						} }), _$createComponent(Show, {
							get when() {
								return p.create !== false;
							},
							get children() {
								return _$createComponent(ComboboxCreate, {
									class: "sp-menu__item",
									minLength: 1,
									onCreate: (query) => add(query),
									children: (state) => [_$createComponent(Icon, {
										name: "plus",
										size: "sm"
									}), (() => {
										var _el$21 = _tmpl$9();
										var _el$22 = _el$21.firstChild;
										var _el$23 = _el$22.nextSibling;
										_$insert(_el$21, () => {
											return state.query.trim();
										}, _el$23);
										return _el$21;
									})()]
								});
							}
						})];
					} });
				}
			})];
		}
	});
});
export const DatePicker = def("sparrow.date-picker@1", (p) => _$createComponent(DatePickerRoot, {
	get value() {
		return p.value || null;
	},
	get min() {
		return p.min;
	},
	get max() {
		return p.max;
	},
	get readOnly() {
		return p.readOnly;
	},
	get disabled() {
		return p.disabled;
	},
	get presentation() {
		return sheetOr("popover");
	},
	onValueChange: (v) => p.onChange(typeof v === "string" ? v : null),
	get children() {
		return [(() => {
			var _el$25 = _tmpl$10();
			var _el$26 = _el$25.firstChild;
			var _el$27 = _el$26.nextSibling;
			_$insert(_el$25, _$createComponent(DatePickerInput, {
				get id() {
					return p.id;
				},
				class: "sp-input__bare",
				get placeholder() {
					return p.placeholder;
				},
				get "aria-label"() {
					return p.label;
				},
				get "aria-invalid"() {
					return invalidAttr(p.invalid);
				}
			}), _el$26);
			_$insert(_el$25, _$createComponent(DatePickerTrigger, {
				class: "sp-input__btn",
				"aria-label": "Choose a date",
				get children() {
					return _$createComponent(Icon, {
						name: "calendar",
						size: "sm"
					});
				}
			}), _el$27);
			_$effect(() => {
				return {
					e: _$readShallow(box(p, "sp-date")),
					t: p.invalid ? "" : undefined
				};
			}, ({ e, t }, _p$) => {
				_$className(_el$25, e, _p$?.e);
				t !== _p$?.t && _$setAttribute(_el$25, "data-invalid", t);
			});
			return _el$25;
		})(), _$createComponent(DatePickerContent, {
			class: "sp-ui sp-pop sp-calendar",
			get children() {
				return [(() => {
					var _el$28 = _tmpl$11();
					var _el$29 = _el$28.firstChild;
					var _el$30 = _el$29.nextSibling;
					var _el$31 = _el$30.nextSibling;
					_$insert(_el$28, _$createComponent(CalendarPrevious, {
						class: "sp-icon-btn",
						"aria-label": "Previous month",
						get children() {
							return _$createComponent(Icon, {
								name: "chevron-left",
								size: "sm"
							});
						}
					}), _el$29);
					_$insert(_el$28, _$createComponent(CalendarHeading, { class: "sp-calendar__title" }), _el$30);
					_$insert(_el$28, _$createComponent(CalendarNext, {
						class: "sp-icon-btn",
						"aria-label": "Next month",
						get children() {
							return _$createComponent(Icon, {
								name: "chevron-right",
								size: "sm"
							});
						}
					}), _el$31);
					return _el$28;
				})(), _$createComponent(CalendarGrid, {
					class: "sp-calendar__grid",
					get children() {
						return [_$createComponent(CalendarWeekdays, { children: (index) => _$createComponent(CalendarWeekday, {
							index,
							class: "sp-calendar__weekday"
						}) }), _$createComponent(CalendarWeeks, { children: (cell) => _$createComponent(CalendarDay, {
							get value() {
								return cell.date;
							},
							class: "sp-calendar__day"
						}) })];
					}
				})];
			}
		})];
	}
}));
export const TimeInput = def("sparrow.time-input@1", (p) => _$createComponent(TimeInputRoot, {
	get id() {
		return p.id;
	},
	get "class"() {
		return ["sp-input sp-time", { "sp-input--error": !!p.invalid }];
	},
	"data-part": "time-input",
	get value() {
		return p.value || null;
	},
	get granularity() {
		return p.seconds ? "second" : "minute";
	},
	get readOnly() {
		return p.readOnly;
	},
	get disabled() {
		return p.disabled;
	},
	get "aria-label"() {
		return p.label;
	},
	get "aria-labelledby"() {
		return p.labelledBy;
	},
	get "aria-invalid"() {
		return invalidAttr(p.invalid);
	},
	onValueChange: (v) => p.onChange(v)
}));
export const InlineField = def("sparrow.inline-field@1", (p) => {
	// What was typed since the field took focus; until then, and after a commit or Escape, the saved value shows.
	const [typed, setTyped] = createSignal(undefined);
	let editing = false;
	const commit = () => {
		if (!editing) return;
		editing = false;
		const text = typed();
		setTyped(undefined);
		if (text !== undefined && text !== p.value) p.onCommit(text);
	};
	var _el$32 = _tmpl$12();
	_el$32._$$keydown = (ev) => {
		const el = ev.currentTarget;
		if (ev.key === "Escape") {
			ev.preventDefault();
			ev.stopPropagation();
			editing = false;
			el.value = p.value;
			setTyped(undefined);
			el.blur();
		} else if (ev.key === "Enter" && !ev.isComposing) {
			ev.preventDefault();
			el.blur();
		}
	};
	_el$32.addEventListener("blur", commit);
	_el$32._$$input = (ev) => setTyped(ev.currentTarget.value);
	_el$32.addEventListener("focus", () => editing = true);
	_$effect(() => {
		return {
			e: p.variant ?? "text",
			t: p.label,
			a: p.placeholder,
			o: p.readOnly,
			i: typed() ?? p.value,
			n: (typed() ?? p.value) || undefined,
			s: p.variant === "mono" ? false : undefined,
			h: _$heldRead()
		};
	}, ({ e, t, a, o, i, n, s, h }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$32, "data-variant", e);
		t !== _p$?.t && _$setAttribute(_el$32, "aria-label", t);
		a !== _p$?.a && _$setAttribute(_el$32, "placeholder", a);
		o !== _p$?.o && _$setAttribute(_el$32, "readonly", o);
		(i !== _p$?.i || !h) && (_el$32.value = i ?? "");
		n !== _p$?.n && _$setAttribute(_el$32, "title", n);
		s !== _p$?.s && _$setAttribute(_el$32, "spellcheck", s);
	});
	return _el$32;
});
_$delegateEvents(["input", "keydown"]);
