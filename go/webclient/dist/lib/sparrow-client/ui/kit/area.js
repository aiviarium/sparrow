import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
import { mergeProps as _$mergeProps } from "@solidjs/web";
import { effect as _$effect } from "@solidjs/web";
import { setAttribute as _$setAttribute } from "@solidjs/web";
import { delegateEvents as _$delegateEvents } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=sp-area><div class=sp-area__bar><nav class=sp-trail aria-label=Location></nav><!><!></div><div class=sp-area__row><div class=sp-area__main></div><!><!></div><!><!>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<button type=button class=sp-trail__step>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<span class=sp-trail__here aria-current=page>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-tabs role=tablist>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<button type=button class=sp-tab role=tab><!><!>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<div class=sp-area__end>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<aside class=sp-area__side><div class=sp-area__side-head><span class=sp-area__side-title>`);
var _tmpl$8 = /* @__PURE__ */ _$template(`<section class=sp-area__bottom><div class=sp-area__side-head><span class=sp-area__side-title>`);
var _tmpl$9 = /* @__PURE__ */ _$template(`<footer class=sp-area__status><span class=sp-area__spacer></span><!>`);
var _tmpl$10 = /* @__PURE__ */ _$template(`<button type=button class=sp-nav__item><span class=sp-nav__text></span><!>`);
var _tmpl$11 = /* @__PURE__ */ _$template(`<span class=sp-nav__meta>`);
var _tmpl$12 = /* @__PURE__ */ _$template(`<div class=sp-nav__records>`);
var _tmpl$13 = /* @__PURE__ */ _$template(`<button type=button class="sp-nav__item sp-nav__item--record"><span class=sp-nav__text>`);
var _tmpl$14 = /* @__PURE__ */ _$template(`<button type=button class=sp-imm-tab data-nav>`);
/// <reference lib="dom" />
// The fallback's way of showing navigation (spec/ui.md 5): a breadcrumb from the stack, a tab per view when a
// thing has several, the side segment and an open panel next to it, and status items under it.
import { Errored, For, Show, createMemo } from "solid-js";
import { Dynamic, Portal, render } from "@solidjs/web";
import { Callout, Empty, Icon, IconButton, Menu, Outlet } from "./kit.js";
import { root } from "./root.js";
const nav = root.nav;
const c = root.contributions;
function labelOf(seg) {
	if (!seg.ref) return c.places.get(seg.place)?.label ?? seg.place;
	return seg.ref.label ?? seg.ref.id;
}
/** Draws something a module registered, so that its failure stays inside its own box. */
export function Guarded(props) {
	return _$createComponent(Errored, {
		fallback: (err, reset) => _$createComponent(Callout, {
			tone: "danger",
			get title() {
				return `${props.what} failed`;
			},
			get actions() {
				return _$createComponent(IconButton, {
					icon: "refresh",
					label: "Try again",
					size: "sm",
					onClick: reset
				});
			},
			get children() {
				return String(err() instanceof Error ? err().message : err());
			}
		}),
		get children() {
			return _$createComponent(Dynamic, _$mergeProps({ get component() {
				return props.component;
			} }, () => {
				return props.props;
			}));
		}
	});
}
export function SegmentView(props) {
	// The view and its target change together: a view is remounted for a new target instead of seeing it change, so
	// a record's view never runs against another place's segment (or none) while the area switches.
	let last;
	const shown = createMemo(() => {
		const view = nav.viewFor(props.seg);
		if (!view) return undefined;
		const target = props.seg?.ref;
		const key = `${view.id}\u0000${target ? `${target.kind}\u0000${target.id}` : ""}`;
		if (last?.key !== key || last.view !== view) last = {
			key,
			view,
			target
		};
		return last;
	});
	return [_$createComponent(Show, {
		get when() {
			return shown();
		},
		keyed: true,
		get fallback() {
			return _$createComponent(Empty, {
				icon: "file",
				title: "Nothing can show this",
				children: "No view is registered for it."
			});
		},
		children: (s) => _$createComponent(Guarded, {
			get component() {
				return s.view.render;
			},
			get props() {
				return { target: s.target };
			},
			get what() {
				return s.view.label;
			}
		})
	}), _$createComponent(PlaceLayer, { get seg() {
		return props.seg;
	} })];
}
/** A place's layer (Place.layer) while one of its segments without a ref is shown. */
export function PlaceLayer(props) {
	const layer = createMemo(() => props.seg && !props.seg.ref ? c.places.get(props.seg.place)?.layer : undefined);
	return _$createComponent(Show, {
		get when() {
			return layer();
		},
		keyed: true,
		children: (l) => _$createComponent(Guarded, {
			component: l,
			props: {},
			what: "the place's dialogs"
		})
	});
}
/** The current place: its trail, its views and the side segment. Draws nothing until a place is open. */
export function PlaceArea() {
	const cur = () => nav.current();
	const views = createMemo(() => nav.viewsFor(cur()));
	const active = createMemo(() => nav.viewFor(cur())?.id);
	const commands = createMemo(() => c.commands.list().filter((x) => x.when?.() !== false).map((x) => ({
		label: x.label,
		icon: x.icon,
		run: () => x.run()
	})));
	const panel = createMemo(() => {
		const id = nav.panel();
		return id ? c.panels.get(id) : undefined;
	});
	const status = () => c.status.list();
	var _el$ = _tmpl$();
	var _el$2 = _el$.firstChild;
	var _el$3 = _el$2.firstChild;
	var _el$4 = _el$3.nextSibling;
	var _el$5 = _el$4.nextSibling;
	var _el$6 = _el$2.nextSibling;
	var _el$7 = _el$6.firstChild;
	var _el$8 = _el$7.nextSibling;
	var _el$9 = _el$8.nextSibling;
	var _el$10 = _el$6.nextSibling;
	var _el$11 = _el$10.nextSibling;
	_$insert(_el$2, _$createComponent(IconButton, {
		icon: "back",
		label: "Back",
		size: "sm",
		get disabled() {
			return !nav.canBack();
		},
		onClick: () => nav.back()
	}), _el$3);
	_$insert(_el$3, _$createComponent(For, {
		get each() {
			return nav.location().stack;
		},
		children: (seg, i) => [_$memo(() => {
			return _$memo(() => {
				return i() > 0;
			})() ? _$createComponent(Icon, {
				name: "chevron-right",
				size: "sm"
			}) : void 0;
		}), _$memo(() => {
			return _$memo(() => {
				return i() < nav.location().stack.length - 1;
			})() ? (() => {
				var _el$12 = _tmpl$2();
				_el$12._$$click = () => nav.upTo(i());
				_$insert(_el$12, () => {
					return labelOf(seg);
				});
				return _el$12;
			})() : (() => {
				var _el$13 = _tmpl$3();
				_$insert(_el$13, () => {
					return labelOf(seg);
				});
				return _el$13;
			})();
		})]
	}));
	_$insert(_el$2, (() => {
		var _c$ = _$memo(() => {
			return views().length > 1;
		});
		return () => {
			return _c$() ? (() => {
				var _el$14 = _tmpl$4();
				_$insert(_el$14, _$createComponent(For, {
					get each() {
						return views();
					},
					children: (v) => (() => {
						var _el$15 = _tmpl$5();
						var _el$16 = _el$15.firstChild;
						var _el$17 = _el$16.nextSibling;
						_el$15._$$click = () => nav.setView(v.id);
						_$insert(_el$15, _$createComponent(Show, {
							get when() {
								return v.icon;
							},
							children: (n) => _$createComponent(Icon, {
								get name() {
									return n();
								},
								size: "sm"
							})
						}), _el$16);
						_$insert(_el$15, () => {
							return v.label;
						}, _el$17);
						_$effect(() => v.id === active() ? "true" : "false", (_v$) => {
							_$setAttribute(_el$15, "aria-selected", _v$);
						});
						return _el$15;
					})()
				}));
				return _el$14;
			})() : void 0;
		};
	})(), _el$4);
	_$insert(_el$2, (() => {
		var _c$2 = _$memo(() => {
			return commands().length > 0;
		});
		return () => {
			return _c$2() ? (() => {
				var _el$18 = _tmpl$6();
				_$insert(_el$18, _$createComponent(Menu, {
					get items() {
						return commands();
					},
					label: "Commands"
				}));
				return _el$18;
			})() : void 0;
		};
	})(), _el$5);
	_$insert(_el$7, (() => {
		var _c$3 = _$memo(() => {
			return !!cur();
		});
		return () => {
			return _c$3() ? _$createComponent(SegmentView, { get seg() {
				return cur();
			} }) : _$createComponent(Empty, {
				title: "Nothing is open",
				children: "Pick a place to start."
			});
		};
	})());
	_$insert(_el$6, _$createComponent(Show, {
		get when() {
			return nav.side();
		},
		children: (side) => (() => {
			var _el$19 = _tmpl$7();
			var _el$20 = _el$19.firstChild;
			var _el$21 = _el$20.firstChild;
			_$insert(_el$21, () => {
				return labelOf(side());
			});
			_$insert(_el$20, _$createComponent(IconButton, {
				icon: "x",
				label: "Close",
				size: "sm",
				onClick: () => nav.closeSide()
			}), null);
			_$insert(_el$19, _$createComponent(SegmentView, { get seg() {
				return side();
			} }), null);
			_$effect(() => labelOf(side()), (_v$) => {
				_$setAttribute(_el$19, "aria-label", _v$);
			});
			return _el$19;
		})()
	}), _el$8);
	_$insert(_el$6, _$createComponent(Show, {
		get when() {
			return _$memo(() => {
				return panel()?.side !== "bottom";
			})() ? panel() : undefined;
		},
		children: (p) => (() => {
			var _el$22 = _tmpl$7();
			var _el$23 = _el$22.firstChild;
			var _el$24 = _el$23.firstChild;
			_$insert(_el$24, () => {
				return p().label;
			});
			_$insert(_el$23, _$createComponent(IconButton, {
				icon: "x",
				label: "Close",
				size: "sm",
				onClick: () => nav.closePanel()
			}), null);
			_$insert(_el$22, _$createComponent(Guarded, {
				get component() {
					return p().render;
				},
				props: {},
				get what() {
					return p().label;
				}
			}), null);
			_$effect(() => p().label, (_v$) => {
				_$setAttribute(_el$22, "aria-label", _v$);
			});
			return _el$22;
		})()
	}), _el$9);
	_$insert(_el$, _$createComponent(Show, {
		get when() {
			return _$memo(() => {
				return panel()?.side === "bottom";
			})() ? panel() : undefined;
		},
		children: (p) => (() => {
			var _el$25 = _tmpl$8();
			var _el$26 = _el$25.firstChild;
			var _el$27 = _el$26.firstChild;
			_$insert(_el$27, () => {
				return p().label;
			});
			_$insert(_el$26, _$createComponent(IconButton, {
				icon: "x",
				label: "Close",
				size: "sm",
				onClick: () => nav.closePanel()
			}), null);
			_$insert(_el$25, _$createComponent(Guarded, {
				get component() {
					return p().render;
				},
				props: {},
				get what() {
					return p().label;
				}
			}), null);
			_$effect(() => p().label, (_v$) => {
				_$setAttribute(_el$25, "aria-label", _v$);
			});
			return _el$25;
		})()
	}), _el$10);
	_$insert(_el$, (() => {
		var _c$4 = _$memo(() => {
			return status().length > 0;
		});
		return () => {
			return _c$4() ? (() => {
				var _el$28 = _tmpl$9();
				var _el$29 = _el$28.firstChild;
				var _el$30 = _el$29.nextSibling;
				_$insert(_el$28, _$createComponent(For, {
					get each() {
						return status().filter((s) => s.align !== "end");
					},
					children: (s) => _$createComponent(Dynamic, { get component() {
						return s.render;
					} })
				}), _el$29);
				_$insert(_el$28, _$createComponent(For, {
					get each() {
						return status().filter((s) => s.align === "end");
					},
					children: (s) => _$createComponent(Dynamic, { get component() {
						return s.render;
					} })
				}), _el$30);
				return _el$28;
			})() : void 0;
		};
	})(), _el$11);
	return _el$;
}
/** A nav list of the registered places, for a shell that has a sidebar but nothing of its own to put in it. */
export function PlaceList(props) {
	const here = (id) => (props.active?.() ?? true) && nav.current()?.place === id;
	return _$createComponent(For, {
		get each() {
			return c.places.list();
		},
		children: (p) => [(() => {
			var _el$31 = _tmpl$10();
			var _el$32 = _el$31.firstChild;
			var _el$33 = _el$32.nextSibling;
			_el$31._$$click = () => {
				nav.go(p.id);
				props.onPick?.(p.id);
			};
			_$insert(_el$31, _$createComponent(Show, {
				get when() {
					return p.icon;
				},
				children: (n) => _$createComponent(Icon, { get name() {
					return n();
				} })
			}), _el$32);
			_$insert(_el$32, () => {
				return p.label;
			});
			_$insert(_el$31, _$createComponent(Show, {
				get when() {
					return p.count?.();
				},
				children: (n) => (() => {
					var _el$34 = _tmpl$11();
					_$insert(_el$34, n);
					return _el$34;
				})()
			}), _el$33);
			_$effect(() => here(p.id) ? "page" : undefined, (_v$) => {
				_$setAttribute(_el$31, "aria-current", _v$);
			});
			return _el$31;
		})(), _$memo(() => {
			return _$memo(() => {
				return !!(here(p.id) && p.records?.().length);
			})() ? (() => {
				var _el$35 = _tmpl$12();
				_$insert(_el$35, _$createComponent(For, {
					get each() {
						return p.records();
					},
					children: (r) => (() => {
						var _el$36 = _tmpl$13();
						var _el$37 = _el$36.firstChild;
						_el$36._$$click = () => nav.open(r.ref, { place: p.id });
						_$insert(_el$37, () => {
							return r.label;
						});
						_$insert(_el$36, (() => {
							var _c$5 = _$memo(() => {
								return !!r.meta;
							});
							return () => {
								return _c$5() ? (() => {
									var _el$38 = _tmpl$11();
									_$insert(_el$38, () => {
										return r.meta;
									});
									return _el$38;
								})() : void 0;
							};
						})(), null);
						return _el$36;
					})()
				}));
				return _el$35;
			})() : void 0;
		})]
	});
}
/** Mounts a Solid tree inside .sp-ui; returns the unmount. */
export function mount(el, view) {
	el.classList.add("sp-ui");
	return render(view, el);
}
/** Mounts the overlay outlet (toasts, confirm and prompt) at the end of the body, once per page. */
let outletDispose;
export function ensureOutlet(doc = document) {
	if (outletDispose) return outletDispose;
	const host = doc.createElement("div");
	host.dataset.sparrowOutlet = "";
	doc.body.appendChild(host);
	const dispose = mount(host, () => _$createComponent(Outlet, {}));
	outletDispose = () => {
		dispose();
		host.remove();
		outletDispose = undefined;
	};
	return outletDispose;
}
/**
* A view's own controls, as tiles on the immersive renderer's rail at the end of the stage, beside the thing's
* actions. Draws nothing where there is no such rail (the console): a view gives the console its controls itself.
*/
export function ViewRail(props) {
	return _$createComponent(Show, {
		get when() {
			return root.railEnd.get();
		},
		keyed: true,
		children: (el) => _$createComponent(Portal, {
			mount: el,
			get children() {
				return props.children;
			}
		})
	});
}
/** An icon tile on a rail: the label names it on hover and focus, and to screen readers. */
export function RailButton(props) {
	var _el$39 = _tmpl$14();
	_el$39._$$click = () => props.onClick?.();
	_$insert(_el$39, _$createComponent(Icon, { get name() {
		return props.icon;
	} }));
	_$effect(() => {
		return {
			e: !!props.danger,
			t: props.label,
			a: props.label,
			o: props.pressed === undefined ? undefined : props.pressed ? "true" : "false",
			i: props.disabled
		};
	}, ({ e, t, a, o, i }, _p$) => {
		e !== _p$?.e && _el$39.classList.toggle("sp-imm-tab--danger", e);
		t !== _p$?.t && _$setAttribute(_el$39, "aria-label", t);
		a !== _p$?.a && _$setAttribute(_el$39, "data-tip", a);
		o !== _p$?.o && _$setAttribute(_el$39, "aria-pressed", o);
		i !== _p$?.i && _$setAttribute(_el$39, "disabled", i);
	});
	return _el$39;
}
_$delegateEvents(["click"]);
