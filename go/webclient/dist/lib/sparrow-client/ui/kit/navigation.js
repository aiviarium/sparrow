import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { spread as _$spread } from "@solidjs/web";
import { ref as _$ref } from "@solidjs/web";
import { readShallow as _$readShallow } from "@solidjs/web";
import { className as _$className } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<nav class=sp-trail data-part=trail><ol class=sp-trail__list></ol><span class=sp-trail__title aria-hidden=true></span><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-trail__back>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<li class=sp-trail__crumb><!><!>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<button type=button class=sp-trail__link><span class=sp-trail__label></span><!>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<span class=sp-trail__here aria-current=page><span class=sp-trail__label></span><!>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<span class=sp-trail__view>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<button>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<span class=sp-stepper data-part=stepper><span class=sp-stepper__pos> of <!></span><!><!>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<ul class=sp-side__rows><!><!>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<li><button type=button class=sp-side__more>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<li class=sp-side__item><div class=sp-side__row><button type=button class=sp-side__open><span class=sp-side__label></span><!><!>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<span class=sp-side__icon><!><!>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<span class=sp-side__meta>`);
var _tmpl$15 = /* @__PURE__ */ _$template(`<span class=sp-side__menu>`);
var _tmpl$16 = /* @__PURE__ */ _$template(`<section class=sp-side__section><!><!>`);
var _tmpl$17 = /* @__PURE__ */ _$template(`<h3 class=sp-side__heading>`);
var _tmpl$18 = /* @__PURE__ */ _$template(`<button type=button class=sp-side__heading-open><span>`);
var _tmpl$19 = /* @__PURE__ */ _$template(`<nav class=sp-side data-part=nav-sidebar><!><!><!>`);
var _tmpl$20 = /* @__PURE__ */ _$template(`<div class=sp-side__scope><button type=button class=sp-side__up><span></span></button><div class=sp-side__title><strong class=sp-side__name></strong><!>`);
var _tmpl$21 = /* @__PURE__ */ _$template(`<span class=sp-history data-part=history-arrows><span></span><span>`);
/// <reference lib="dom" />
// Navigation parts (spec/ui.md 5.8 to 5.13): the trail and stepper, the lens switch, the sidebar and the history
// arrows. Each draws what Nav computes (nav.trail(), nav.lenses(), nav.sidebar(), nav.stops()) and moves through
// the callbacks in it, so a shell passes the model and a playground can pass a made-up one.
import { For, Show, createMemo, createSignal } from "solid-js";
import { MenuContent, MenuItem as MenuEntry, Menu as MenuRoot, MenuTrigger } from "@ui-sdk/solid/menu";
import { SegmentedControl, SegmentedControlIndicator, SegmentedControlItem } from "@ui-sdk/solid/segmented-control";
import { def } from "./def.js";
import { Icon, IconButton, Menu } from "./kit.js";
import { itemMenu } from "./menus.js";
import { PointMenu } from "./overlays.js";
import { Count } from "./primitives.js";
import { sheetOr } from "./phone.js";
const DOT = {
	info: "sp-dot--live",
	ok: "sp-dot--ok",
	warn: "sp-dot--warn",
	danger: "sp-dot--error"
};
/** A button that opens a list of rows to pick from: a crumb's siblings, a scope's switcher. */
function PickMenu(p) {
	return _$createComponent(MenuRoot, {
		get presentation() {
			return sheetOr("popover");
		},
		onAction: (v) => setTimeout(() => p.rows()[Number(v)]?.open(), 0),
		get children() {
			return [_$createComponent(MenuTrigger, { get render() {
				return p.trigger;
			} }), _$createComponent(MenuContent, {
				class: "sp-ui sp-menu sp-pick",
				sideOffset: 4,
				get "aria-label"() {
					return p.label;
				},
				get children() {
					return _$createComponent(For, {
						get each() {
							return p.rows();
						},
						children: (r, i) => _$createComponent(MenuEntry, {
							get value() {
								return String(i());
							},
							get label() {
								return r.label;
							},
							class: "sp-menu__item",
							get "data-current"() {
								return r.current ? "" : undefined;
							},
							get children() {
								return [
									_$createComponent(Show, {
										get when() {
											return r.icon;
										},
										children: (n) => _$createComponent(Icon, {
											get name() {
												return n();
											},
											size: "sm"
										})
									}),
									(() => {
										var _el$ = _tmpl$();
										_$insert(_el$, () => {
											return r.label;
										});
										return _el$;
									})(),
									_$createComponent(Show, {
										get when() {
											return r.current;
										},
										get children() {
											return _$createComponent(Icon, {
												name: "check",
												size: "sm"
											});
										}
									})
								];
							}
						})
					});
				}
			})];
		}
	});
}
export const Trail = def("sparrow.trail@1", (p) => {
	const last = () => p.crumbs[p.crumbs.length - 1];
	const up = () => [...p.crumbs].reverse().find((c) => c.go);
	var _el$2 = _tmpl$2();
	var _el$3 = _el$2.firstChild;
	var _el$4 = _el$3.nextSibling;
	var _el$5 = _el$4.nextSibling;
	_$insert(_el$2, _$createComponent(Show, {
		get when() {
			return up();
		},
		children: (u) => (() => {
			var _el$6 = _tmpl$3();
			_$insert(_el$6, _$createComponent(IconButton, {
				icon: "arrow-left",
				get label() {
					return `Back to ${u().label}`;
				},
				size: "sm",
				onClick: () => u().go()
			}));
			return _el$6;
		})()
	}), _el$3);
	_$insert(_el$3, _$createComponent(For, {
		get each() {
			return p.crumbs;
		},
		children: (c) => (() => {
			var _el$7 = _tmpl$4();
			var _el$8 = _el$7.firstChild;
			var _el$9 = _el$8.nextSibling;
			_$insert(_el$7, (() => {
				var _c$ = _$memo(() => {
					return !!c.go;
				});
				return () => {
					return _c$() ? (() => {
						var _el$10 = _tmpl$5();
						var _el$11 = _el$10.firstChild;
						var _el$12 = _el$11.nextSibling;
						_el$10._$$click = () => c.go();
						_$insert(_el$10, _$createComponent(Show, {
							get when() {
								return c.icon;
							},
							children: (n) => _$createComponent(Icon, {
								get name() {
									return n();
								},
								size: "sm"
							})
						}), _el$11);
						_$insert(_el$11, () => {
							return c.label;
						});
						_$insert(_el$10, (() => {
							var _c$2 = _$memo(() => {
								return !!c.view;
							});
							return () => {
								return _c$2() ? (() => {
									var _el$16 = _tmpl$7();
									_$insert(_el$16, () => {
										return c.view;
									});
									return _el$16;
								})() : void 0;
							};
						})(), _el$12);
						return _el$10;
					})() : (() => {
						var _el$13 = _tmpl$6();
						var _el$14 = _el$13.firstChild;
						var _el$15 = _el$14.nextSibling;
						_$insert(_el$13, _$createComponent(Show, {
							get when() {
								return c.icon;
							},
							children: (n) => _$createComponent(Icon, {
								get name() {
									return n();
								},
								size: "sm"
							})
						}), _el$14);
						_$insert(_el$14, () => {
							return c.label;
						});
						_$insert(_el$13, (() => {
							var _c$3 = _$memo(() => {
								return !!c.view;
							});
							return () => {
								return _c$3() ? (() => {
									var _el$17 = _tmpl$7();
									_$insert(_el$17, () => {
										return c.view;
									});
									return _el$17;
								})() : void 0;
							};
						})(), _el$15);
						return _el$13;
					})();
				};
			})(), _el$8);
			_$insert(_el$7, _$createComponent(Show, {
				get when() {
					return c.siblings;
				},
				children: (sib) => _$createComponent(PickMenu, {
					get rows() {
						return sib();
					},
					get label() {
						return `Switch ${c.noun ?? "item"}`;
					},
					trigger: (t) => (() => {
						var _el$18 = _tmpl$8();
						_$spread(_el$18, [t, {
							type: "button",
							class: "sp-trail__switch",
							get "aria-label"() {
								return `Switch ${c.noun ?? "item"}`;
							},
							get title() {
								return `Switch ${c.noun ?? "item"}`;
							}
						}], true);
						_$insert(_el$18, _$createComponent(Icon, {
							name: "chevrons-up-down",
							size: "sm"
						}));
						return _el$18;
					})()
				})
			}), _el$9);
			_$effect(() => c.current ? "" : undefined, (_v$) => {
				_$setAttribute(_el$7, "data-current", _v$);
			});
			return _el$7;
		})()
	}));
	_$insert(_el$4, () => {
		return last()?.label;
	});
	_$insert(_el$2, _$createComponent(Show, {
		get when() {
			return p.stepper;
		},
		children: (s) => (() => {
			var _el$19 = _tmpl$9();
			var _el$20 = _el$19.firstChild;
			var _el$21 = _el$20.firstChild;
			var _el$22 = _el$21.nextSibling;
			var _el$23 = _el$20.nextSibling;
			var _el$24 = _el$23.nextSibling;
			_$insert(_el$20, () => {
				return s().index + 1;
			}, _el$21);
			_$insert(_el$20, () => {
				return s().count;
			}, _el$22);
			_$insert(_el$19, _$createComponent(IconButton, {
				icon: "chevron-up",
				size: "sm",
				get label() {
					return `Previous ${s().noun}`;
				},
				shortcut: "alt+arrowup",
				get disabled() {
					return !s().prev;
				},
				onClick: () => s().prev?.()
			}), _el$23);
			_$insert(_el$19, _$createComponent(IconButton, {
				icon: "chevron-down",
				size: "sm",
				get label() {
					return `Next ${s().noun}`;
				},
				shortcut: "alt+arrowdown",
				get disabled() {
					return !s().next;
				},
				onClick: () => s().next?.()
			}), _el$24);
			return _el$19;
		})()
	}), _el$5);
	_$effect(() => p.label ?? "Trail", (_v$) => {
		_$setAttribute(_el$2, "aria-label", _v$);
	});
	return _el$2;
});
export const LensSwitch = def("sparrow.lens-switch@1", (p) => {
	const shown = () => p.lenses.filter((l) => !l.hidden || l.current);
	const current = () => p.lenses.find((l) => l.current)?.id ?? null;
	return _$memo(() => {
		return _$memo(() => {
			return shown().length > 1;
		})() ? _$createComponent(SegmentedControl, {
			class: "sp-segmented sp-lenses",
			"data-part": "lens-switch",
			"data-size": "sm",
			get value() {
				return current();
			},
			get "aria-label"() {
				return p.label ?? "Lens";
			},
			onValueChange: (v) => v !== null && v !== current() && p.lenses.find((l) => l.id === v)?.put(),
			get children() {
				return [_$createComponent(SegmentedControlIndicator, { class: "sp-segmented__indicator" }), _$createComponent(For, {
					get each() {
						return shown();
					},
					children: (l) => _$createComponent(SegmentedControlItem, {
						get value() {
							return l.id;
						},
						class: "sp-segmented__item sp-lens",
						get "data-hue"() {
							return l.hue;
						},
						get title() {
							return _$memo(() => {
								return !!l.key;
							})() ? `${l.label} (${l.key})` : l.label;
						},
						get children() {
							return [_$createComponent(Show, {
								get when() {
									return l.icon;
								},
								children: (n) => _$createComponent(Icon, {
									get name() {
										return n();
									},
									size: "sm"
								})
							}), (() => {
								var _el$25 = _tmpl$();
								_$insert(_el$25, () => {
									return l.label;
								});
								return _el$25;
							})()];
						}
					})
				})];
			}
		}) : void 0;
	});
});
const FOLD_KEY = "sparrow.ui.unfolded";
const loadUnfolded = () => {
	try {
		const v = JSON.parse(localStorage.getItem(FOLD_KEY) || "[]");
		return Array.isArray(v) ? v.filter((x) => typeof x === "string") : [];
	} catch {
		return [];
	}
};
/** The rows that show of a folded list: the first `limit`, and the current one wherever it is. */
export function foldRows(rows, limit, open) {
	if (open || limit === undefined || rows.length <= limit) return {
		shown: [...rows],
		more: 0
	};
	const shown = rows.slice(0, limit);
	const cur = rows.findIndex((r) => r.current || r.within);
	if (cur >= limit) shown.push(rows[cur]);
	return {
		shown,
		more: rows.length - shown.length
	};
}
export const NavSidebar = def("sparrow.nav-sidebar@1", (p) => {
	const [unfolded, setUnfolded] = createSignal(loadUnfolded());
	const toggle = (key) => {
		const next = unfolded().includes(key) ? unfolded().filter((k) => k !== key) : [...unfolded(), key];
		setUnfolded(next);
		try {
			localStorage.setItem(FOLD_KEY, JSON.stringify(next));
		} catch {}
	};
	const sections = createMemo(() => [...p.top ?? [], ...p.sidebar.sections]);
	function Rows(r) {
		const open = () => unfolded().includes(r.fold);
		const folded = () => foldRows(r.rows, r.limit, open());
		var _el$26 = _tmpl$10();
		var _el$27 = _el$26.firstChild;
		var _el$28 = _el$27.nextSibling;
		_$insert(_el$26, _$createComponent(For, {
			get each() {
				return folded().shown;
			},
			children: (row) => _$createComponent(Row, {
				row,
				get fold() {
					return `${r.fold}/${row.id}`;
				},
				get depth() {
					return r.depth;
				}
			})
		}), _el$27);
		_$insert(_el$26, (() => {
			var _c$4 = _$memo(() => {
				return !!(folded().more > 0 || open() && r.limit !== undefined && r.rows.length > r.limit);
			});
			return () => {
				return _c$4() ? (() => {
					var _el$29 = _tmpl$11();
					var _el$30 = _el$29.firstChild;
					_el$30._$$click = () => toggle(r.fold);
					_$insert(_el$30, (() => {
						var _c$5 = _$memo(() => {
							return !!open();
						});
						return () => {
							return _c$5() ? "Show fewer" : `Show ${folded().more} more`;
						};
					})());
					_$effect(() => open() ? "true" : "false", (_v$) => {
						_$setAttribute(_el$30, "aria-expanded", _v$);
					});
					return _el$29;
				})() : void 0;
			};
		})(), _el$28);
		_$effect(() => r.depth, (_v$) => {
			_$setAttribute(_el$26, "data-depth", _v$);
		});
		return _el$26;
	}
	function Row(r) {
		const row = () => r.row;
		var _el$31 = _tmpl$12();
		var _el$32 = _el$31.firstChild;
		var _el$33 = _el$32.firstChild;
		var _el$34 = _el$33.firstChild;
		var _el$35 = _el$34.nextSibling;
		var _el$36 = _el$35.nextSibling;
		var _ref$ = itemMenu(() => row().menu ?? [], { label: `${row().label} actions` });
		(typeof _ref$ === "function" || Array.isArray(_ref$)) && _$ref(() => {
			return _ref$;
		}, _el$32);
		_el$33._$$click = () => row().open();
		_$insert(_el$33, _$createComponent(Show, {
			get when() {
				return row().icon;
			},
			get fallback() {
				var _el$37 = _tmpl$();
				_$effect(() => _$readShallow(["sp-dot", DOT[row().tone ?? ""] ?? "sp-dot--idle"]), (_v$, _$p) => {
					_$className(_el$37, _v$, _$p);
				});
				return _el$37;
			},
			children: (n) => (() => {
				var _el$38 = _tmpl$13();
				var _el$39 = _el$38.firstChild;
				var _el$40 = _el$39.nextSibling;
				_$insert(_el$38, _$createComponent(Icon, {
					get name() {
						return n();
					},
					size: "sm"
				}), _el$39);
				_$insert(_el$38, (() => {
					var _c$9 = _$memo(() => {
						return !!(row().tone && row().tone !== "neutral");
					});
					return () => {
						return _c$9() ? (() => {
							var _el$41 = _tmpl$();
							_$effect(() => _$readShallow([
								"sp-dot",
								"sp-side__status",
								DOT[row().tone]
							]), (_v$, _$p) => {
								_$className(_el$41, _v$, _$p);
							});
							return _el$41;
						})() : void 0;
					};
				})(), _el$40);
				return _el$38;
			})()
		}), _el$34);
		_$insert(_el$34, () => {
			return row().label;
		});
		_$insert(_el$33, _$createComponent(Show, {
			get when() {
				return row().count;
			},
			children: (n) => _$createComponent(Count, { get value() {
				return n();
			} })
		}), _el$35);
		_$insert(_el$33, (() => {
			var _c$6 = _$memo(() => {
				return !!row().meta;
			});
			return () => {
				return _c$6() ? (() => {
					var _el$42 = _tmpl$14();
					_$insert(_el$42, () => {
						return row().meta;
					});
					return _el$42;
				})() : void 0;
			};
		})(), _el$36);
		_$insert(_el$32, (() => {
			var _c$7 = _$memo(() => {
				return !!row().menu?.length;
			});
			return () => {
				return _c$7() ? (() => {
					var _el$43 = _tmpl$15();
					_$insert(_el$43, _$createComponent(Menu, {
						get items() {
							return row().menu;
						},
						get label() {
							return `${row().label} actions`;
						}
					}));
					return _el$43;
				})() : void 0;
			};
		})(), null);
		_$insert(_el$31, (() => {
			var _c$8 = _$memo(() => {
				return !!row().entries?.length;
			});
			return () => {
				return _c$8() ? _$createComponent(Rows, {
					get rows() {
						return row().entries;
					},
					get limit() {
						return row().limit;
					},
					get fold() {
						return r.fold;
					},
					get depth() {
						return r.depth + 1;
					}
				}) : void 0;
			};
		})(), null);
		_$effect(() => {
			return {
				e: row().current ? "" : undefined,
				t: row().within ? "" : undefined,
				a: row().current ? "page" : undefined
			};
		}, ({ e, t, a }, _p$) => {
			e !== _p$?.e && _$setAttribute(_el$32, "data-current", e);
			t !== _p$?.t && _$setAttribute(_el$32, "data-within", t);
			a !== _p$?.a && _$setAttribute(_el$33, "aria-current", a);
		});
		return _el$31;
	}
	function Section(s) {
		const sec = () => s.section;
		const fold = () => `${p.sidebar.key}/${sec().id}`;
		var _el$44 = _tmpl$16();
		var _el$45 = _el$44.firstChild;
		var _el$46 = _el$45.nextSibling;
		_$insert(_el$44, (() => {
			var _c$10 = _$memo(() => {
				return !!sec().title;
			});
			return () => {
				return _c$10() ? (() => {
					var _el$47 = _tmpl$17();
					_$insert(_el$47, (() => {
						var _c$11 = _$memo(() => {
							return !!sec().open;
						});
						return () => {
							return _c$11() ? (() => {
								var _el$48 = _tmpl$18();
								var _el$49 = _el$48.firstChild;
								_el$48._$$click = () => sec().open();
								_$insert(_el$48, _$createComponent(Show, {
									get when() {
										return sec().icon;
									},
									children: (n) => _$createComponent(Icon, {
										get name() {
											return n();
										},
										size: "sm"
									})
								}), _el$49);
								_$insert(_el$49, () => {
									return sec().title;
								});
								_$effect(() => sec().current ? "page" : undefined, (_v$) => {
									_$setAttribute(_el$48, "aria-current", _v$);
								});
								return _el$48;
							})() : (() => {
								var _el$50 = _tmpl$();
								_$insert(_el$50, () => {
									return sec().title;
								});
								return _el$50;
							})();
						};
					})());
					_$effect(() => sec().current ? "" : undefined, (_v$) => {
						_$setAttribute(_el$47, "data-current", _v$);
					});
					return _el$47;
				})() : void 0;
			};
		})(), _el$45);
		_$insert(_el$44, _$createComponent(Rows, {
			get rows() {
				return sec().rows;
			},
			get limit() {
				return sec().limit;
			},
			get fold() {
				return fold();
			},
			depth: 0
		}), _el$46);
		_$effect(() => sec().id, (_v$) => {
			_$setAttribute(_el$44, "data-section", _v$);
		});
		return _el$44;
	}
	var _el$51 = _tmpl$19();
	var _el$52 = _el$51.firstChild;
	var _el$53 = _el$52.nextSibling;
	var _el$54 = _el$53.nextSibling;
	_$insert(_el$51, _$createComponent(Show, {
		get when() {
			return p.sidebar.up;
		},
		children: (u) => (() => {
			var _el$55 = _tmpl$20();
			var _el$56 = _el$55.firstChild;
			var _el$57 = _el$56.firstChild;
			var _el$58 = _el$56.nextSibling;
			var _el$59 = _el$58.firstChild;
			var _el$60 = _el$59.nextSibling;
			_el$56._$$click = () => u().go();
			_$insert(_el$56, _$createComponent(Icon, {
				name: "arrow-left",
				size: "sm"
			}), _el$57);
			_$insert(_el$57, () => {
				return u().label;
			});
			_$insert(_el$58, _$createComponent(Show, {
				get when() {
					return p.sidebar.icon;
				},
				children: (n) => _$createComponent(Icon, { get name() {
					return n();
				} })
			}), _el$59);
			_$insert(_el$59, () => {
				return p.sidebar.title;
			});
			_$insert(_el$58, _$createComponent(Show, {
				get when() {
					return p.sidebar.switcher;
				},
				children: (sw) => _$createComponent(PickMenu, {
					rows: () => sw().rows,
					get label() {
						return `Switch ${sw().noun}`;
					},
					trigger: (t) => (() => {
						var _el$61 = _tmpl$8();
						_$spread(_el$61, [t, {
							type: "button",
							class: "sp-side__switch",
							get "aria-label"() {
								return `Switch ${sw().noun}`;
							},
							get title() {
								return `Switch ${sw().noun}`;
							}
						}], true);
						_$insert(_el$61, _$createComponent(Icon, {
							name: "chevrons-up-down",
							size: "sm"
						}));
						return _el$61;
					})()
				})
			}), _el$60);
			_$insert(_el$55, _$createComponent(LensSwitch, { get lenses() {
				return p.sidebar.lenses;
			} }), null);
			return _el$55;
		})()
	}), _el$52);
	_$insert(_el$51, () => {
		return p.header;
	}, _el$53);
	_$insert(_el$51, _$createComponent(For, {
		get each() {
			return sections();
		},
		children: (s) => _$createComponent(Section, { section: s })
	}), _el$54);
	_$effect(() => {
		return {
			e: p.sidebar.up ? "" : undefined,
			t: p.label ?? "Navigation"
		};
	}, ({ e, t }, _p$) => {
		e !== _p$?.e && _$setAttribute(_el$51, "data-scope", e);
		t !== _p$?.t && _$setAttribute(_el$51, "aria-label", t);
	});
	return _el$51;
});
export const HistoryArrows = def("sparrow.history-arrows@1", (p) => {
	const [at, setAt] = createSignal();
	const list = (ev, which) => {
		const stops = p[which];
		if (stops.length === 0) return;
		ev.preventDefault();
		const el = ev.currentTarget;
		const box = el.getBoundingClientRect();
		setAt({
			x: box.left,
			y: box.bottom + 4,
			back: el,
			items: stops.map((s) => ({
				label: s.view ? `${s.label}: ${s.view}` : s.label,
				...s.icon ? { icon: s.icon } : {},
				run: s.go
			}))
		});
	};
	var _el$62 = _tmpl$21();
	var _el$63 = _el$62.firstChild;
	var _el$64 = _el$63.nextSibling;
	_el$63._$$contextmenu = (e) => list(e, "behind");
	_$insert(_el$63, _$createComponent(IconButton, {
		icon: "arrow-left",
		size: "sm",
		label: "Back",
		shortcut: "mod+[",
		get disabled() {
			return p.behind.length === 0;
		},
		onClick: () => p.onBack()
	}));
	_el$64._$$contextmenu = (e) => list(e, "ahead");
	_$insert(_el$64, _$createComponent(IconButton, {
		icon: "arrow-right",
		size: "sm",
		label: "Forward",
		shortcut: "mod+]",
		get disabled() {
			return p.ahead.length === 0;
		},
		onClick: () => p.onForward()
	}));
	_$insert(_el$62, _$createComponent(PointMenu, {
		get at() {
			return at();
		},
		onClose: () => setAt(undefined),
		label: "History"
	}), null);
	return _el$62;
});
_$delegateEvents(["click", "contextmenu"]);
