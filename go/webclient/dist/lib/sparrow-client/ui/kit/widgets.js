import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { setStyleProperty as _$setStyleProperty } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<span class=sp-widget__unit>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<span class=sp-widget__figure><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-widget__title>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-widget__value><!><!>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span class=sp-widget__eyebrow>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=sp-widget__head><!><!>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<div class=sp-widget__axis aria-hidden=true>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<span class=sp-widget__caption>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<button type=button class="sp-widget sp-widget--open"data-part=widget>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-widget data-part=widget>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<div class=sp-spark data-part=sparkline role=img>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<span class=sp-spark__bar>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<svg viewBox="0 0 220 64"preserveAspectRatio=none class=sp-gauge__svg aria-hidden=true><path class=sp-gauge__track pathLength=100 d="M10 58 Q110 -18 210 58"></path><path class=sp-gauge__fill pathLength=100 d="M10 58 Q110 -18 210 58">`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<span class=sp-gauge__value aria-hidden=true>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<svg viewBox="0 0 36 36"class=sp-ring__svg aria-hidden=true><circle class=sp-ring__track cx=18 cy=18 r=15.5></circle><circle class=sp-ring__fill cx=18 cy=18 r=15.5>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<span class=sp-ring__value aria-hidden=true>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<div class=sp-uptime data-part=uptime role=img>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<span class=sp-uptime__cell>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class=sp-meters data-part=meters role=group>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<span class=sp-meters__value>`);
/// <reference lib="dom" />
// Widgets (spec/ui.md section 3): a small card (WidgetCard, since Widget is the registry's type in nav.ts) with one live reading, and the live parts that go in it (a
// sparkline, a gauge, a ring, an uptime strip, meters). Ported from Nocturne's Widget family. A widget board is
// the shell's, not the kit's.
import { For, Show } from "solid-js";
import { Meter as MeterRoot, MeterIndicator, MeterLabel, MeterTrack, MeterValue } from "@ui-sdk/solid/meter";
import { def } from "./def.js";
const pct = (n) => Math.max(0, Math.min(100, Number.isFinite(n) ? n : 0));
/** The colours meters take in turn when they name none: the label hues, so neighbours differ. */
export const PART_HUES = [
	"accent",
	"sky",
	"orchid",
	"amber",
	"teal",
	"ember",
	"rose",
	"mint"
];
const hueVar = (h, i) => {
	const hue = h ?? PART_HUES[i % PART_HUES.length];
	return hue === "accent" ? "var(--sp-accent-text)" : `var(--sp-hue-${hue})`;
};
export const WidgetCard = def("sparrow.widget@1", (p) => {
	const size = () => p.size ?? "md";
	const unit = () => _$memo(() => {
		return _$memo(() => {
			return !!p.unit;
		})() ? (() => {
			var _el$ = _tmpl$();
			_$insert(_el$, () => {
				return p.unit;
			});
			return _el$;
		})() : void 0;
	});
	const lead = () => _$memo(() => {
		return _$memo(() => {
			return p.figure !== undefined;
		})() ? (() => {
			var _el$2 = _tmpl$2();
			var _el$3 = _el$2.firstChild;
			var _el$4 = _el$3.nextSibling;
			_$insert(_el$2, () => {
				return p.figure;
			}, _el$3);
			_$insert(_el$2, unit, _el$4);
			return _el$2;
		})() : _$createComponent(Show, {
			get when() {
				return p.title;
			},
			get children() {
				var _el$5 = _tmpl$3();
				_$insert(_el$5, () => {
					return p.title;
				});
				return _el$5;
			}
		});
	});
	const value = () => _$memo(() => {
		return _$memo(() => {
			return p.value !== undefined;
		})() ? (() => {
			var _el$6 = _tmpl$4();
			var _el$7 = _el$6.firstChild;
			var _el$8 = _el$7.nextSibling;
			_$insert(_el$6, () => {
				return p.value;
			}, _el$7);
			_$insert(_el$6, _$createComponent(Show, {
				get when() {
					return p.figure === undefined;
				},
				get children() {
					return unit();
				}
			}), _el$8);
			return _el$6;
		})() : void 0;
	});
	const body = () => _$memo(() => {
		return _$memo(() => {
			return size() !== "row";
		})() ? [
			_$createComponent(Show, {
				get when() {
					return _$memo(() => {
						return !!p.title;
					})() ? p.figure !== undefined : p.title;
				},
				get children() {
					var _el$9 = _tmpl$5();
					_$insert(_el$9, () => {
						return p.title;
					});
					return _el$9;
				}
			}),
			_$createComponent(Show, {
				get when() {
					return p.title || p.figure !== undefined || p.value !== undefined;
				},
				get children() {
					var _el$10 = _tmpl$6();
					var _el$11 = _el$10.firstChild;
					var _el$12 = _el$11.nextSibling;
					_$insert(_el$10, lead, _el$11);
					_$insert(_el$10, value, _el$12);
					return _el$10;
				}
			}),
			_$memo(() => {
				return p.children;
			}),
			_$createComponent(Show, {
				get when() {
					return p.axis?.length;
				},
				get children() {
					var _el$13 = _tmpl$7();
					_$insert(_el$13, _$createComponent(For, {
						get each() {
							return p.axis;
						},
						children: (mark) => (() => {
							var _el$15 = _tmpl$9();
							_$insert(_el$15, mark);
							return _el$15;
						})()
					}));
					return _el$13;
				}
			}),
			_$createComponent(Show, {
				get when() {
					return p.caption;
				},
				get children() {
					var _el$14 = _tmpl$8();
					_$insert(_el$14, () => {
						return p.caption;
					});
					return _el$14;
				}
			}),
			_$createComponent(Show, {
				get when() {
					return size() === "lg";
				},
				get children() {
					return p.foot;
				}
			})
		] : [
			_$memo(() => {
				return p.children;
			}),
			_$memo(lead),
			_$memo(value)
		];
	});
	return _$memo(() => {
		return _$memo(() => {
			return !!p.onOpen;
		})() ? (() => {
			var _el$16 = _tmpl$10();
			_el$16._$$click = () => p.onOpen?.();
			_$insert(_el$16, body);
			_$effect(() => {
				return {
					e: p.hue ?? "accent",
					t: size(),
					a: p.label
				};
			}, ({ e, t, a }, _p$) => {
				e !== _p$?.e && _$setAttribute(_el$16, "data-hue", e);
				t !== _p$?.t && _$setAttribute(_el$16, "data-size", t);
				a !== _p$?.a && _$setAttribute(_el$16, "aria-label", a);
			});
			return _el$16;
		})() : (() => {
			var _el$17 = _tmpl$11();
			_$insert(_el$17, body);
			_$effect(() => {
				return {
					e: p.hue ?? "accent",
					t: size(),
					a: p.label ? "group" : undefined,
					o: p.label
				};
			}, ({ e, t, a, o }, _p$) => {
				e !== _p$?.e && _$setAttribute(_el$17, "data-hue", e);
				t !== _p$?.t && _$setAttribute(_el$17, "data-size", t);
				a !== _p$?.a && _$setAttribute(_el$17, "role", a);
				o !== _p$?.o && _$setAttribute(_el$17, "aria-label", o);
			});
			return _el$17;
		})();
	});
});
export const Sparkline = def("sparrow.sparkline@1", (p) => {
	const max = () => Math.max(1, ...p.values.map((v) => Math.abs(v)));
	var _el$18 = _tmpl$12();
	_$insert(_el$18, _$createComponent(For, {
		get each() {
			return p.values;
		},
		children: (v) => (() => {
			var _el$19 = _tmpl$13();
			_$effect(() => `${Math.max(8, Math.abs(v) / max() * 100)}%`, (_v$) => {
				_$setStyleProperty(_el$19, "height", _v$);
			});
			return _el$19;
		})()
	}));
	_$effect(() => {
		return {
			e: p.variant === "wave" ? "wave" : undefined,
			t: p.label
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$18, "data-variant", e);
		t !== _p$?.t && _$setAttribute(_el$18, "aria-label", t);
	});
	return _el$18;
});
export const Gauge = def("sparrow.gauge@1", (p) => _$createComponent(MeterRoot, {
	class: "sp-gauge",
	"data-part": "gauge",
	get value() {
		return pct(p.value);
	},
	get "aria-label"() {
		return p.label;
	},
	get children() {
		return [(() => {
			var _el$20 = _tmpl$14();
			var _el$21 = _el$20.firstChild;
			var _el$22 = _el$21.nextSibling;
			_$effect(() => `${pct(p.value)} 200`, (_v$) => {
				_$setAttribute(_el$22, "stroke-dasharray", _v$);
			});
			return _el$20;
		})(), (() => {
			var _el$23 = _tmpl$15();
			_$insert(_el$23, () => {
				return p.display ?? `${Math.round(pct(p.value))}%`;
			});
			return _el$23;
		})()];
	}
}));
export const Ring = def("sparrow.ring@1", (p) => {
	const r = 15.5;
	const length = 2 * Math.PI * r;
	return _$createComponent(MeterRoot, {
		class: "sp-ring",
		"data-part": "ring",
		get "data-size"() {
			return p.size ?? "sm";
		},
		get value() {
			return pct(p.value);
		},
		get "aria-label"() {
			return p.label;
		},
		get children() {
			return [(() => {
				var _el$24 = _tmpl$16();
				var _el$25 = _el$24.firstChild;
				var _el$26 = _el$25.nextSibling;
				_$effect(() => `${pct(p.value) / 100 * length} ${length}`, (_v$) => {
					_$setAttribute(_el$26, "stroke-dasharray", _v$);
				});
				return _el$24;
			})(), _$createComponent(Show, {
				get when() {
					return p.size === "md";
				},
				get children() {
					var _el$27 = _tmpl$17();
					_$insert(_el$27, () => {
						return Math.round(pct(p.value));
					});
					return _el$27;
				}
			})];
		}
	});
});
export const Uptime = def("sparrow.uptime@1", (p) => (() => {
	var _el$28 = _tmpl$18();
	_$insert(_el$28, _$createComponent(For, {
		get each() {
			return p.days;
		},
		children: (d) => (() => {
			var _el$29 = _tmpl$19();
			_$setAttribute(_el$29, "data-state", d);
			return _el$29;
		})()
	}));
	_$effect(() => p.label, (_v$) => {
		_$setAttribute(_el$28, "aria-label", _v$);
	});
	return _el$28;
})());
export const Meters = def("sparrow.meters@1", (p) => (() => {
	var _el$30 = _tmpl$20();
	_$insert(_el$30, _$createComponent(For, {
		get each() {
			return p.items;
		},
		children: (m, i) => _$createComponent(MeterRoot, {
			class: "sp-meters__row",
			get value() {
				return pct(m.value);
			},
			get style() {
				return { "--sp-part": hueVar(m.hue, i()) };
			},
			get children() {
				return [
					_$createComponent(MeterLabel, {
						class: "sp-meters__label",
						get children() {
							return m.label;
						}
					}),
					_$createComponent(MeterTrack, {
						class: "sp-meters__track",
						get children() {
							return _$createComponent(MeterIndicator, { class: "sp-meters__bar" });
						}
					}),
					_$createComponent(Show, {
						get when() {
							return m.display;
						},
						get fallback() {
							return _$createComponent(MeterValue, { class: "sp-meters__value" });
						},
						get children() {
							var _el$31 = _tmpl$21();
							_$insert(_el$31, () => {
								return m.display;
							});
							return _el$31;
						}
					})
				];
			}
		})
	}));
	_$effect(() => p.label, (_v$) => {
		_$setAttribute(_el$30, "aria-label", _v$);
	});
	return _el$30;
})());
_$delegateEvents(["click"]);
