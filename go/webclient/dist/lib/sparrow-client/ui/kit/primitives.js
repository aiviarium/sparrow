import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { spread as _$spread } from "@solidjs/web";
import { style as _$style } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<button>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<span data-part=avatar-stack role=group><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span aria-hidden=true>+`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<svg class=sp-identicon data-part=identicon viewBox="-1 -1 7 7">`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<svg><rect width=1 height=1></svg>`, 2);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span class=sp-count data-part=count>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<span class=sp-chip data-part=chip><span class=sp-chip__label></span><!>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<button type=button class=sp-chip__remove aria-label=Remove>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<span class=sp-status-dot data-part=status-dot>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<kbd class=sp-kbd data-part=kbd>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<span class=sp-truncate data-part=truncate>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<span class=sp-skeleton-lines data-part=skeleton data-shape=text aria-hidden=true>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<span class=sp-skeleton data-part=skeleton aria-hidden=true>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<span class=sp-skeleton data-shape=text>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<span class=sp-spin data-part=spinner role=status>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<div class=sp-progress__head><!><!>`);
/// <reference lib="dom" />
// Primitives (spec/ui.md section 3): tooltips, avatars, identicons, counts, chips, dots, keys, truncation and
// loading marks. Behaviour that ui-sdk ships (tooltip, avatar, progress) comes from it; these draw Sparrow's look.
import { For, Show, createUniqueId } from "solid-js";
import { Avatar as AvatarRoot, AvatarFallback, AvatarImage } from "@ui-sdk/solid/avatar";
import { Progress as ProgressRoot, ProgressIndicator, ProgressLabel, ProgressTrack, ProgressValue } from "@ui-sdk/solid/progress";
import { Tooltip as TooltipRoot, TooltipContent, TooltipShortcut, TooltipTrigger } from "@ui-sdk/solid/tooltip";
import { formatShortcut } from "@ui-sdk/solid/shortcuts";
import { def } from "./def.js";
import { phone, touchScreen } from "./phone.js";
import { Icon } from "./kit.js";
export const HUES = [
	"sky",
	"teal",
	"mint",
	"amber",
	"ember",
	"rose",
	"orchid"
];
/** A 32-bit FNV-1a hash: the same text always gives the same number. */
export function hashOf(text) {
	let h = 2166136261;
	for (let i = 0; i < text.length; i++) {
		h ^= text.charCodeAt(i);
		h = Math.imul(h, 16777619);
	}
	return h >>> 0;
}
/** The hue a name gets when none is chosen. */
export const hueOf = (name) => HUES[hashOf(name.trim().toLowerCase()) % HUES.length];
/** Up to two letters of a name: "Ada Lovelace" → "AL", "ada" → "AD", "" → "?". */
export function initialsOf(name) {
	const words = name.trim().split(/[\s._-]+/).filter(Boolean);
	if (!words.length) return "?";
	if (words.length === 1) return [...words[0]].slice(0, 2).join("").toUpperCase();
	return ([...words[0]][0] + [...words[words.length - 1]][0]).toUpperCase();
}
/** The filled cells of a 5×5 grid mirrored left to right, from a seed; never empty. */
export function identiconCells(seed) {
	const h = hashOf(seed);
	const cells = [];
	for (let y = 0; y < 5; y++) for (let x = 0; x < 3; x++) if (h >>> y * 3 + x & 1) {
		cells.push([x, y]);
		if (x < 2) cells.push([4 - x, y]);
	}
	if (!cells.length) cells.push([2, 2]);
	return {
		cells,
		hue: HUES[(h >>> 15) % HUES.length]
	};
}
/** "sha256:3f9a7c…" → "sha256:3f9…c1d2": the head and the tail of a long id, `keep` characters in all. */
export function middleText(text, keep = 24) {
	if (text.length <= keep + 1) return text;
	const tail = Math.floor(keep / 3);
	return `${text.slice(0, keep - tail)}…${text.slice(-tail)}`;
}
/** A press by a finger or pen, which has no hover to show a tooltip by. */
const notMouse = (ev) => typeof PointerEvent !== "undefined" && ev instanceof PointerEvent && ev.pointerType !== "" && ev.pointerType !== "mouse";
// A tooltip needs hover: none shows on a phone or a touch screen, or for a finger, where it would stay over the
// content after a tap. The label stays the trigger's name.
export const Tooltip = def("sparrow.tooltip@1", (p) => _$createComponent(TooltipRoot, {
	delay: 500,
	closeDelay: 80,
	get shortcut() {
		return p.shortcut;
	},
	get type() {
		return p.type;
	},
	get disabled() {
		return phone() || touchScreen();
	},
	onOpenChange: (open, details) => {
		if (open && notMouse(details.event)) details.cancel();
	},
	get children() {
		return [_$createComponent(TooltipTrigger, { render: (t) => p.children(t) }), _$createComponent(TooltipContent, {
			class: "sp-ui sp-tooltip",
			"data-part": "tooltip",
			get side() {
				return p.side ?? "top";
			},
			sideOffset: 6,
			collisionPadding: 8,
			get children() {
				return [_$memo(() => {
					return p.content;
				}), _$createComponent(Show, {
					get when() {
						return p.shortcut;
					},
					get children() {
						return _$createComponent(TooltipShortcut, { class: "sp-tooltip__keys" });
					}
				})];
			}
		})];
	}
}));
export const InfoTip = def("sparrow.info-tip@1", (p) => _$createComponent(
	TooltipRoot,
	// A press opens it too, so a touch screen can read it.
	{
		delay: 200,
		toggleable: true,
		type: "description",
		get children() {
			return [_$createComponent(TooltipTrigger, { render: (t) => (() => {
				var _el$ = _tmpl$();
				_$spread(_el$, [t, {
					type: "button",
					class: "sp-info-tip",
					"data-part": "info-tip",
					get "aria-label"() {
						return p.label ?? "More information";
					}
				}], true);
				_$insert(_el$, _$createComponent(Icon, {
					name: "info",
					size: "sm"
				}));
				return _el$;
			})() }), _$createComponent(TooltipContent, {
				class: "sp-ui sp-tooltip sp-tooltip--wide",
				side: "top",
				sideOffset: 6,
				collisionPadding: 8,
				get children() {
					return p.children;
				}
			})];
		}
	}
));
export const Avatar = def("sparrow.avatar@1", (p) => _$createComponent(AvatarRoot, {
	get "class"() {
		return [
			"sp-avatar",
			`sp-avatar--${p.size ?? "md"}`,
			{ "sp-avatar--thing": p.kind === "thing" }
		];
	},
	"data-part": "avatar",
	get "data-size"() {
		return p.size ?? "md";
	},
	get "data-kind"() {
		return p.kind ?? "person";
	},
	get "data-hue"() {
		return p.hue ?? hueOf(p.name);
	},
	get role() {
		return p.decorative ? undefined : "img";
	},
	get "aria-label"() {
		return _$memo(() => {
			return !!p.decorative;
		})() ? undefined : p.name;
	},
	get "aria-hidden"() {
		return p.decorative ? "true" : undefined;
	},
	get children() {
		return [_$createComponent(Show, {
			get when() {
				return p.src;
			},
			children: (src) => _$createComponent(AvatarImage, {
				class: "sp-avatar__img",
				get src() {
					return src();
				},
				alt: ""
			})
		}), _$createComponent(AvatarFallback, {
			class: "sp-avatar__initials",
			get delay() {
				return p.src ? 300 : undefined;
			},
			get children() {
				return _$memo(() => {
					return p.kind === "thing";
				})() ? initialsOf(p.name).slice(0, 1) : initialsOf(p.name);
			}
		})];
	}
}));
export const AvatarStack = def("sparrow.avatar-stack@1", (p) => {
	const max = () => p.max ?? 4;
	const shown = () => p.people.slice(0, p.people.length > max() ? max() - 1 : max());
	const rest = () => p.people.length - shown().length;
	var _el$2 = _tmpl$2();
	var _el$3 = _el$2.firstChild;
	var _el$4 = _el$3.nextSibling;
	_$insert(_el$2, _$createComponent(For, {
		get each() {
			return shown();
		},
		children: (x) => _$createComponent(Avatar, {
			get name() {
				return x.name;
			},
			get src() {
				return x.src;
			},
			get size() {
				return p.size ?? "sm";
			},
			decorative: true
		})
	}), _el$3);
	_$insert(_el$2, (() => {
		var _c$ = _$memo(() => {
			return rest() > 0;
		});
		return () => {
			return _c$() ? (() => {
				var _el$5 = _tmpl$3();
				_$insert(_el$5, rest, null);
				_$effect(() => [
					"sp-avatar",
					`sp-avatar--${p.size ?? "sm"}`,
					"sp-avatar--more"
				], (_v$, _$p) => {
					_$className(_el$5, _v$, _$p);
				});
				return _el$5;
			})() : void 0;
		};
	})(), _el$4);
	_$effect(() => {
		return {
			e: ["sp-avatar-stack", `sp-avatar-stack--${p.size ?? "sm"}`],
			t: p.people.map((x) => x.name).join(", ")
		};
	}, ({ e, t }, _p$) => {
		_$className(_el$2, e, _p$?.e);
		t !== _p$?.t && _$setAttribute(_el$2, "aria-label", t);
	});
	return _el$2;
});
export const Identicon = def("sparrow.identicon@1", (p) => {
	const drawn = () => identiconCells(p.seed);
	var _el$7 = _tmpl$4();
	_$insert(_el$7, _$createComponent(For, {
		get each() {
			return drawn().cells;
		},
		children: (c) => (() => {
			var _el$8 = _tmpl$5();
			_$effect(() => {
				return {
					e: c[0],
					t: c[1]
				};
			}, ({ e, t }, _p$) => {
				e !== _p$?.e && _$setAttribute(_el$8, "x", e);
				t !== _p$?.t && _$setAttribute(_el$8, "y", t);
			});
			return _el$8;
		})()
	}));
	_$effect(() => {
		return {
			e: !!(p.size === "md"),
			t: drawn().hue,
			a: p.label ? "img" : undefined,
			o: p.label,
			i: p.label ? undefined : "true"
		};
	}, ({ e, t, a, o, i }, _p$) => {
		e !== _p$?.e && _el$7.classList.toggle("sp-identicon--md", e);
		t !== _p$?.t && _$setAttribute(_el$7, "data-hue", t);
		a !== _p$?.a && _$setAttribute(_el$7, "role", a);
		o !== _p$?.o && _$setAttribute(_el$7, "aria-label", o);
		i !== _p$?.i && _$setAttribute(_el$7, "aria-hidden", i);
	});
	return _el$7;
});
export const Count = def("sparrow.count@1", (p) => {
	const max = () => p.max ?? 99;
	var _el$9 = _tmpl$6();
	_$insert(_el$9, (() => {
		var _c$2 = _$memo(() => {
			return p.value > max();
		});
		return () => {
			return _c$2() ? `${max()}+` : String(p.value);
		};
	})());
	_$effect(() => {
		return {
			e: p.tone ?? "neutral",
			t: p.value > max() ? `More than ${max()}` : undefined
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$9, "data-tone", e);
		t !== _p$?.t && _$setAttribute(_el$9, "aria-label", t);
	});
	return _el$9;
});
export const Chip = def("sparrow.chip@1", (p) => {
	const id = createUniqueId();
	var _el$10 = _tmpl$7();
	var _el$11 = _el$10.firstChild;
	var _el$12 = _el$11.nextSibling;
	_$insert(_el$10, _$createComponent(Show, {
		get when() {
			return p.icon;
		},
		children: (n) => _$createComponent(Icon, {
			get name() {
				return n();
			},
			size: "sm"
		})
	}), _el$11);
	_$setAttribute(_el$11, "id", `${id}-l`);
	_$insert(_el$11, () => {
		return p.children;
	});
	_$insert(_el$10, (() => {
		var _c$3 = _$memo(() => {
			return !!p.onRemove;
		});
		return () => {
			return _c$3() ? (() => {
				var _el$13 = _tmpl$8();
				_el$13._$$click = () => p.onRemove?.();
				_$setAttribute(_el$13, "id", `${id}-b`);
				_$setAttribute(_el$13, "aria-labelledby", `${id}-b ${id}-l`);
				_$insert(_el$13, _$createComponent(Icon, {
					name: "x",
					size: "sm"
				}));
				_$effect(() => p.disabled, (_v$) => {
					_$setAttribute(_el$13, "disabled", _v$);
				});
				return _el$13;
			})() : void 0;
		};
	})(), _el$12);
	_$effect(() => {
		return {
			e: p.hue,
			t: p.disabled ? "" : undefined
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$10, "data-hue", e);
		t !== _p$?.t && _$setAttribute(_el$10, "data-disabled", t);
	});
	return _el$10;
});
export const StatusDot = def("sparrow.status-dot@1", (p) => (() => {
	var _el$14 = _tmpl$9();
	_$effect(() => {
		return {
			e: p.tone,
			t: p.pulse ? "" : undefined,
			a: p.label ? "img" : undefined,
			o: p.label,
			i: p.label ? undefined : "true"
		};
	}, ({ e, t, a, o, i }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$14, "data-tone", e);
		t !== _p$?.t && _$setAttribute(_el$14, "data-pulse", t);
		a !== _p$?.a && _$setAttribute(_el$14, "role", a);
		o !== _p$?.o && _$setAttribute(_el$14, "aria-label", o);
		i !== _p$?.i && _$setAttribute(_el$14, "aria-hidden", i);
	});
	return _el$14;
})());
export const Kbd = def("sparrow.kbd@1", (p) => (() => {
	var _el$15 = _tmpl$10();
	_$insert(_el$15, () => {
		return p.children ?? (p.keys ? formatShortcut(p.keys) : "");
	});
	return _el$15;
})());
export const Truncate = def("sparrow.truncate@1", (p) => (() => {
	var _el$16 = _tmpl$11();
	_$insert(_el$16, (() => {
		var _c$4 = _$memo(() => {
			return !!p.middle;
		});
		return () => {
			return _c$4() ? middleText(p.text) : p.text;
		};
	})());
	_$effect(() => {
		return {
			e: !!((p.lines ?? 1) > 1),
			t: !!p.mono,
			a: p.lines && p.lines > 1 ? String(p.lines) : undefined,
			o: p.text
		};
	}, ({ e, t, a, o }, _p$) => {
		e !== _p$?.e && _el$16.classList.toggle("sp-truncate--lines", e);
		t !== _p$?.t && _el$16.classList.toggle("sp-mono", t);
		a !== _p$?.a && _$setAttribute(_el$16, "data-lines", a);
		o !== _p$?.o && _$setAttribute(_el$16, "title", o);
	});
	return _el$16;
})());
export const Skeleton = def("sparrow.skeleton@1", (p) => {
	const style = () => p.width || p.height ? {
		...p.width ? { "--skeleton-w": p.width } : {},
		...p.height ? { "--skeleton-h": p.height } : {}
	} : undefined;
	return _$memo(() => {
		return _$memo(() => {
			return (p.shape ?? "text") === "text";
		})() ? (() => {
			var _el$17 = _tmpl$12();
			_$insert(_el$17, _$createComponent(For, {
				get each() {
					return Array.from({ length: p.lines ?? 1 }, (_, i) => i);
				},
				children: () => _tmpl$14()
			}));
			_$effect(() => _$readShallow(style()), (_v$, _$p) => {
				_$style(_el$17, _v$, _$p);
			});
			return _el$17;
		})() : (() => {
			var _el$18 = _tmpl$13();
			_$effect(() => {
				return {
					e: p.shape,
					t: _$readShallow(style())
				};
			}, ({ e, t }, _p$) => {
				e !== _p$?.e && _$setAttribute(_el$18, "data-shape", e);
				_$style(_el$18, t, _p$?.t);
			});
			return _el$18;
		})();
	});
});
export const Spinner = def("sparrow.spinner@1", (p) => (() => {
	var _el$20 = _tmpl$15();
	_$effect(() => {
		return {
			e: p.size ?? "md",
			t: p.label ?? "Loading"
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$20, "data-size", e);
		t !== _p$?.t && _$setAttribute(_el$20, "aria-label", t);
	});
	return _el$20;
})());
export const Progress = def("sparrow.progress@1", (p) => _$createComponent(ProgressRoot, {
	class: "sp-progress",
	"data-part": "progress",
	get "data-tone"() {
		return p.tone ?? "neutral";
	},
	get value() {
		return p.value;
	},
	get max() {
		return p.max ?? 100;
	},
	get children() {
		return [_$createComponent(Show, {
			get when() {
				return p.label || p.showValue;
			},
			get children() {
				var _el$21 = _tmpl$16();
				var _el$22 = _el$21.firstChild;
				var _el$23 = _el$22.nextSibling;
				_$insert(_el$21, (() => {
					var _c$5 = _$memo(() => {
						return !!p.label;
					});
					return () => {
						return _c$5() ? _$createComponent(ProgressLabel, {
							class: "sp-progress__label",
							get children() {
								return p.label;
							}
						}) : void 0;
					};
				})(), _el$22);
				_$insert(_el$21, (() => {
					var _c$6 = _$memo(() => {
						return !!(p.showValue && p.value !== null);
					});
					return () => {
						return _c$6() ? _$createComponent(ProgressValue, { class: "sp-progress__value" }) : void 0;
					};
				})(), _el$23);
				return _el$21;
			}
		}), _$createComponent(ProgressTrack, {
			class: "sp-progress__track",
			get children() {
				return _$createComponent(ProgressIndicator, { class: "sp-progress__bar" });
			}
		})];
	}
}));
_$delegateEvents(["click"]);
