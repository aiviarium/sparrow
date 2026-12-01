import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { spread as _$spread } from "@solidjs/web";
import { mergeProps as _$mergeProps } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=sp-palette__field><!><!><!>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-palette__foot><span> <!> move</span><span> open</span><span> actions`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<button type=button class=sp-palette__cancel>Cancel`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-palette__label>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span class=sp-palette__hint>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span> lenses`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<button>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<aside class=sp-rail data-part=panel-rail><div class=sp-rail__group></div><span class=sp-rail__grow>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<div class=sp-rail__group>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<span class=sp-appearance__accent><input id=sp-appearance-accent type=color>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<div class=sp-appearance data-part=appearance-settings><!><!><!><!>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<button type=button class="sp-btn sp-btn--ghost sp-btn--sm">Theme’s own`);
/// <reference lib="dom" />
// Parts a shell is built from, after Nocturne's shell: the command palette, the panel rail, a resizable split and the
// appearance settings. Each takes what to show as props, so the console, the immersive shell on a phone and a
// module's own shell use the same ones.
import { For, Show, createMemo, createSignal, onCleanup, untrack } from "solid-js";
import { Command, CommandEmpty, CommandGroup, CommandGroupLabel, CommandInput, CommandItem, CommandList } from "@ui-sdk/solid/command";
import { Dialog as DialogRoot, DialogBackdrop, DialogContent } from "@ui-sdk/solid/dialog";
import { Resizable, ResizableHandle, ResizablePanel } from "@ui-sdk/solid/resizable";
import { def } from "./def.js";
import { Field, Icon } from "./kit.js";
import { Kbd, Tooltip } from "./primitives.js";
import { Segmented, Slider } from "./controls.js";
import { phone } from "./phone.js";
import { appearance as shared } from "./appearance.js";
/** How well a command matches: the label's start, a word's start, anywhere in the label, then its hint or keywords. */
export function paletteScore(query, c) {
	const q = query.trim().toLowerCase();
	if (!q) return 1;
	const label = c.label.toLowerCase();
	if (label.startsWith(q)) return 4;
	if (label.includes(` ${q}`)) return 3;
	if (label.includes(q)) return 2;
	const hay = `${label} ${c.hint ?? ""} ${(c.keywords ?? []).join(" ")}`.toLowerCase();
	return q.split(/\s+/).every((w) => hay.includes(w)) ? 1 : 0;
}
/** Ranks each section's commands for a query, best first, and keeps at most `limit` of each. */
export function rankPalette(q, sections, limit) {
	return sections.map((s) => ({
		title: s.title,
		commands: s.commands.map((c, i) => ({
			c,
			i,
			score: paletteScore(q, c)
		})).filter((x) => x.score > 0).sort((a, b) => b.score - a.score || a.i - b.i).map((x) => x.c).slice(0, limit)
	})).filter((s) => s.commands.length > 0);
}
/**
* The command palette: a field over everything a shell can go to or do. Typing searches; `>` lists only actions
* and `:` only lenses. ↑/↓ move, Enter runs, Esc clears the field and then closes. On a phone it fills the screen.
*/
export const CommandPalette = def("sparrow.command-palette@1", (p) => _$createComponent(DialogRoot, {
	get open() {
		return p.open;
	},
	closeOnOutsidePress: true,
	onOpenChange: (next) => {
		if (!next) p.onClose();
	},
	get children() {
		return _$memo(() => {
			return _$memo(() => {
				return !!p.open;
			})() ? _$createComponent(PaletteSurface, p) : void 0;
		});
	}
}));
function PaletteSurface(p) {
	const [query, setQuery] = createSignal("");
	let input;
	const opener = typeof document === "undefined" ? null : document.activeElement;
	// The surface unmounts as it closes, so it hands focus back itself, unless a press outside already moved it.
	onCleanup(() => setTimeout(() => {
		const now = document.activeElement;
		if ((!now || now === document.body) && opener?.isConnected) opener.focus();
	}, 0));
	const mode = () => query().startsWith(">") ? "actions" : query().startsWith(":") ? "lenses" : "all";
	const text = () => (mode() === "all" ? query() : query().slice(1)).trim();
	const sections = createMemo(() => {
		const q = text();
		if (mode() === "actions") return rankPalette(q, p.actions ?? [], 12);
		if (mode() === "lenses") return rankPalette(q, [{
			title: "Lenses",
			commands: p.lenses ?? []
		}], 20);
		return rankPalette(q, p.search(q), q ? 8 : 6);
	});
	const run = (id) => {
		for (const s of sections()) {
			const c = s.commands.find((x) => x.id === id);
			if (c) {
				p.onClose();
				c.run();
				return;
			}
		}
	};
	const full = untrack(phone);
	return [_$createComponent(DialogBackdrop, { class: "sp-ui sp-scrim sp-palette-scrim" }), _$createComponent(DialogContent, {
		class: "sp-ui sp-palette",
		"data-part": "command-palette",
		"data-full": full ? "" : undefined,
		get "aria-label"() {
			return p.label ?? "Command palette";
		},
		initialFocus: () => input,
		get children() {
			return _$createComponent(Command, {
				class: "sp-palette__command",
				filter: false,
				loop: true,
				get query() {
					return query();
				},
				onQueryChange: (q) => setQuery(q),
				onAction: (v) => run(v),
				get children() {
					return [
						(() => {
							var _el$ = _tmpl$();
							var _el$2 = _el$.firstChild;
							var _el$3 = _el$2.nextSibling;
							var _el$4 = _el$3.nextSibling;
							_$insert(_el$, _$createComponent(Icon, {
								name: "search",
								size: "sm"
							}), _el$2);
							_$insert(_el$, _$createComponent(CommandInput, {
								ref: (el) => input = el,
								class: "sp-palette__input",
								get "aria-label"() {
									return p.label ?? "Command palette";
								},
								get placeholder() {
									return p.placeholder ?? "Go to, search, or > for actions";
								},
								spellcheck: false,
								autocomplete: "off"
							}), _el$3);
							_$insert(_el$, full ? (() => {
								var _el$14 = _tmpl$3();
								_el$14._$$click = () => p.onClose();
								return _el$14;
							})() : _$createComponent(Kbd, { keys: "esc" }), _el$4);
							return _el$;
						})(),
						_$createComponent(CommandList, {
							class: "sp-palette__list",
							get children() {
								return [_$createComponent(For, {
									get each() {
										return sections();
									},
									children: (s) => _$createComponent(CommandGroup, {
										class: "sp-palette__group",
										get children() {
											return [_$createComponent(CommandGroupLabel, {
												class: "sp-palette__title",
												get children() {
													return s.title;
												}
											}), _$createComponent(For, {
												get each() {
													return s.commands;
												},
												children: (c) => _$createComponent(CommandItem, {
													get value() {
														return c.id;
													},
													get label() {
														return c.label;
													},
													class: "sp-palette__item",
													get children() {
														return [
															_$createComponent(Icon, {
																get name() {
																	return c.icon ?? "arrow-right";
																},
																size: "sm"
															}),
															(() => {
																var _el$15 = _tmpl$4();
																_$insert(_el$15, () => {
																	return c.label;
																});
																return _el$15;
															})(),
															_$createComponent(Show, {
																get when() {
																	return c.hint;
																},
																get children() {
																	var _el$16 = _tmpl$5();
																	_$insert(_el$16, () => {
																		return c.hint;
																	});
																	return _el$16;
																}
															}),
															_$createComponent(Show, {
																get when() {
																	return c.shortcut;
																},
																children: (k) => _$createComponent(Kbd, { get keys() {
																	return k();
																} })
															})
														];
													}
												})
											})];
										}
									})
								}), _$createComponent(CommandEmpty, {
									class: "sp-palette__empty",
									get children() {
										return [
											"No results for “",
											_$memo(() => {
												return text();
											}),
											"”"
										];
									}
								})];
							}
						}),
						_$createComponent(Show, {
							when: !full,
							get children() {
								var _el$5 = _tmpl$2();
								var _el$6 = _el$5.firstChild;
								var _el$7 = _el$6.firstChild;
								var _el$8 = _el$7.nextSibling;
								var _el$10 = _el$6.nextSibling;
								var _el$11 = _el$10.firstChild;
								var _el$12 = _el$10.nextSibling;
								var _el$13 = _el$12.firstChild;
								_$insert(_el$6, _$createComponent(Kbd, { keys: "up" }), _el$7);
								_$insert(_el$6, _$createComponent(Kbd, { keys: "down" }), _el$8);
								_$insert(_el$10, _$createComponent(Kbd, { keys: "enter" }), _el$11);
								_$insert(_el$12, _$createComponent(Kbd, { children: ">" }), _el$13);
								_$insert(_el$5, (() => {
									var _c$ = _$memo(() => {
										return !!p.lenses?.length;
									});
									return () => {
										return _c$() ? (() => {
											var _el$17 = _tmpl$6();
											var _el$18 = _el$17.firstChild;
											_$insert(_el$17, _$createComponent(Kbd, { children: ":" }), _el$18);
											return _el$17;
										})() : void 0;
									};
								})(), null);
								return _el$5;
							}
						})
					];
				}
			});
		}
	})];
}
/**
* The panel rail at a view's edge: one button per panel, pressed while it is open. The top group opens panels at the
* side, the bottom group under the view.
*/
export const PanelRail = def("sparrow.panel-rail@1", (p) => {
	const of = (at) => p.panels.filter((x) => (x.at ?? "right") === at);
	const Btn = (b) => _$createComponent(Tooltip, {
		get content() {
			return b.panel.label;
		},
		get shortcut() {
			return b.panel.shortcut;
		},
		side: "left",
		type: "label",
		children: (t) => (() => {
			var _el$19 = _tmpl$7();
			_$spread(_el$19, [t, {
				type: "button",
				class: "sp-rail__btn",
				get "data-panel"() {
					return b.panel.id;
				},
				get "aria-label"() {
					return b.panel.label;
				},
				get "aria-pressed"() {
					return p.open === b.panel.id ? "true" : "false";
				},
				onClick: () => p.onToggle(b.panel.id)
			}], true);
			_$insert(_el$19, _$createComponent(Icon, { get name() {
				return b.panel.icon ?? "sidebar";
			} }));
			return _el$19;
		})()
	});
	return _$memo(() => {
		return _$memo(() => {
			return p.panels.length > 0;
		})() ? (() => {
			var _el$20 = _tmpl$8();
			var _el$21 = _el$20.firstChild;
			_$insert(_el$21, _$createComponent(For, {
				get each() {
					return of("right");
				},
				children: (x) => _$createComponent(Btn, { panel: x })
			}));
			_$insert(_el$20, (() => {
				var _c$2 = _$memo(() => {
					return !!of("bottom").length;
				});
				return () => {
					return _c$2() ? (() => {
						var _el$23 = _tmpl$9();
						_$insert(_el$23, _$createComponent(For, {
							get each() {
								return of("bottom");
							},
							children: (x) => _$createComponent(Btn, { panel: x })
						}));
						return _el$23;
					})() : void 0;
				};
			})(), null);
			_$effect(() => p.label ?? "Panels", (_v$) => {
				_$setAttribute(_el$20, "aria-label", _v$);
			});
			return _el$20;
		})() : void 0;
	});
});
/**
* Two panes with a handle between them, dragged or moved with the arrow keys; Enter on the handle folds the first
* pane when it may fold. Sizes are kept on the device under `id`.
*/
export const Split = def("sparrow.split@1", (p) => {
	const sized = (pane) => pane === "b" === !!p.end;
	const bounds = (pane) => sized(pane) ? {
		defaultSize: p.size ?? 30,
		minSize: p.min ?? 15,
		maxSize: p.max ?? 70,
		collapsible: p.collapsible
	} : {};
	return _$createComponent(Resizable, {
		class: "sp-split",
		"data-part": "split",
		get orientation() {
			return p.orientation ?? "horizontal";
		},
		get autoSaveId() {
			return _$memo(() => {
				return !!p.id;
			})() ? `sparrow.split.${p.id}` : undefined;
		},
		get children() {
			return [
				_$createComponent(ResizablePanel, _$mergeProps({
					id: "a",
					class: "sp-split__pane"
				}, () => {
					return bounds("a");
				}, { get children() {
					return p.first;
				} })),
				_$createComponent(ResizableHandle, {
					class: "sp-split__handle",
					get "aria-label"() {
						return p.label ?? "Resize";
					}
				}),
				_$createComponent(ResizablePanel, _$mergeProps({
					id: "b",
					class: "sp-split__pane"
				}, () => {
					return bounds("b");
				}, { get children() {
					return p.second;
				} }))
			];
		}
	});
});
const THEMES = [
	{
		value: "system",
		label: "System"
	},
	{
		value: "light",
		label: "Light"
	},
	{
		value: "dark",
		label: "Dark"
	}
];
/** Theme, accent, corner radius and density, kept on this device (kit/appearance.ts). */
export const AppearanceSettings = def("sparrow.appearance-settings@1", (p) => {
	const a = () => p.appearance ?? shared();
	const accent = () => a().get().accent || getComputedStyle(document.documentElement).getPropertyValue("--sp-accent").trim();
	var _el$24 = _tmpl$11();
	var _el$25 = _el$24.firstChild;
	var _el$28 = _el$25.nextSibling;
	var _el$29 = _el$28.nextSibling;
	var _el$30 = _el$29.nextSibling;
	_$insert(_el$24, _$createComponent(Field, {
		label: "Theme",
		get children() {
			return _$createComponent(Segmented, {
				get value() {
					return a().get().theme ?? a().resolved();
				},
				options: THEMES,
				onChange: (v) => a().set({ theme: v }),
				label: "Theme"
			});
		}
	}), _el$25);
	_$insert(_el$24, _$createComponent(Field, {
		label: "Accent",
		for: "sp-appearance-accent",
		get children() {
			var _el$26 = _tmpl$10();
			var _el$27 = _el$26.firstChild;
			_el$27._$$input = (e) => a().set({ accent: e.currentTarget.value });
			_$insert(_el$26, (() => {
				var _c$3 = _$memo(() => {
					return !!a().get().accent;
				});
				return () => {
					return _c$3() ? (() => {
						var _el$31 = _tmpl$12();
						_el$31._$$click = () => a().set({ accent: "" });
						return _el$31;
					})() : void 0;
				};
			})(), null);
			_$effect(() => accent(), (_v$) => {
				_el$27.value = _v$ ?? "";
			});
			return _el$26;
		}
	}), _el$28);
	_$insert(_el$24, _$createComponent(Field, {
		label: "Corners",
		get children() {
			return _$createComponent(Slider, {
				get value() {
					return a().get().radius;
				},
				min: 0,
				max: 2,
				step: .25,
				onChange: (v) => a().set({ radius: v }),
				label: "Corners",
				unit: "×"
			});
		}
	}), _el$29);
	_$insert(_el$24, _$createComponent(Field, {
		label: "Density",
		get children() {
			return _$createComponent(Slider, {
				get value() {
					return a().get().density;
				},
				min: .75,
				max: 1.5,
				step: .125,
				onChange: (v) => a().set({ density: v }),
				label: "Density",
				unit: "×"
			});
		}
	}), _el$30);
	return _el$24;
});
_$delegateEvents(["click", "input"]);
