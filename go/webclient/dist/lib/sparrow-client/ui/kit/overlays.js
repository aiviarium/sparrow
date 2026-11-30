import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<span>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-sheet__head><div class=sp-dialog__titles><!><!>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=sp-sheet__body>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=sp-sheet__foot>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<span class=sp-sheet__grip aria-hidden=true>`);
/// <reference lib="dom" />
// Overlays (spec/ui.md section 3): popovers, hover cards, context menus and sheets. ui-sdk opens, places, traps
// focus and dismisses them; these give them Sparrow's look. On a phone a popover becomes a bottom sheet; a context
// menu stays by the finger, as ui-sdk keeps it.
import { For, Show } from "solid-js";
import { Drawer, DrawerBackdrop, DrawerClose, DrawerContent, DrawerDescription, DrawerHandle, DrawerTitle } from "@ui-sdk/solid/drawer";
import { HoverCard as HoverCardRoot, HoverCardContent, HoverCardTrigger } from "@ui-sdk/solid/hover-card";
import { MenuContent, MenuContextTrigger, MenuItem as MenuEntry, Menu as MenuRoot, MenuSeparator } from "@ui-sdk/solid/menu";
import { Popover as PopoverRoot, PopoverContent, PopoverTitle, PopoverTrigger } from "@ui-sdk/solid/popover";
import { def } from "./def.js";
import { Icon } from "./kit.js";
import { sheetOr } from "./phone.js";
/** Destructive actions last, behind a line. */
export const ordered = (items) => [...items.filter((m) => !m.danger), ...items.filter((m) => m.danger)];
/** A menu's entries; each one's value is its index in `items`. */
function Entries(p) {
	return _$createComponent(For, {
		get each() {
			return p.items;
		},
		children: (m, i) => [_$memo(() => {
			return _$memo(() => {
				return !!(m.danger && i() > 0 && !p.items[i() - 1].danger);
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
				return [_$createComponent(Icon, {
					get name() {
						return m.icon ?? "command";
					},
					size: "sm"
				}), (() => {
					var _el$ = _tmpl$();
					_$insert(_el$, () => {
						return m.label;
					});
					return _el$;
				})()];
			}
		})]
	});
}
// An item runs once the menu has closed, so a dialog it opens takes focus from where the menu was opened.
const runLater = (items) => (value) => {
	setTimeout(() => items[Number(value)]?.run(), 0);
};
export const Popover = def("sparrow.popover@1", (p) => _$createComponent(PopoverRoot, {
	get open() {
		return p.open;
	},
	onOpenChange: (open) => p.onOpenChange?.(open),
	get presentation() {
		return sheetOr("popover");
	},
	get children() {
		return [_$createComponent(PopoverTrigger, { render: (t) => p.trigger(t) }), _$createComponent(PopoverContent, {
			class: "sp-ui sp-pop",
			"data-part": "popover",
			get side() {
				return p.side ?? "bottom";
			},
			align: "start",
			sideOffset: 6,
			collisionPadding: 8,
			get children() {
				return [_$createComponent(Show, {
					get when() {
						return p.title;
					},
					get children() {
						return _$createComponent(PopoverTitle, {
							class: "sp-pop__title",
							get children() {
								return p.title;
							}
						});
					}
				}), _$memo(() => {
					return p.children;
				})];
			}
		})];
	}
}));
export const HoverCard = def("sparrow.hover-card@1", (p) => _$createComponent(HoverCardRoot, {
	get delay() {
		return p.delay ?? 500;
	},
	closeDelay: 150,
	get children() {
		return [_$createComponent(HoverCardTrigger, { render: (t) => p.trigger(t) }), _$createComponent(HoverCardContent, {
			class: "sp-ui sp-pop sp-hover-card",
			"data-part": "hover-card",
			get side() {
				return p.side ?? "bottom";
			},
			align: "start",
			sideOffset: 6,
			collisionPadding: 8,
			get children() {
				return p.children;
			}
		})];
	}
}));
export const ContextMenu = def("sparrow.context-menu@1", (p) => {
	const items = () => ordered(p.items);
	return _$createComponent(MenuRoot, {
		onAction: (v) => runLater(items())(v),
		get children() {
			return [_$createComponent(MenuContextTrigger, {
				class: "sp-context",
				"data-part": "context-menu",
				tabindex: 0,
				get children() {
					return p.children;
				}
			}), _$createComponent(MenuContent, {
				class: "sp-ui sp-menu",
				get "aria-label"() {
					return p.label ?? "Actions";
				},
				get children() {
					return _$createComponent(Entries, { get items() {
						return items();
					} });
				}
			})];
		}
	});
});
/**
* A menu opened at a point by code, for a surface that finds its actions itself (the immersive shell's rows and
* rails). Focus goes back to `back` when it closes.
*/
export function PointMenu(p) {
	const items = () => ordered(p.at?.items ?? []);
	return _$createComponent(MenuRoot, {
		get open() {
			return !!p.at;
		},
		get presentation() {
			return sheetOr("popover");
		},
		onOpenChange: (open) => {
			if (!open) p.onClose();
		},
		onAction: (v) => runLater(items())(v),
		get children() {
			return _$createComponent(MenuContent, {
				class: "sp-ui sp-menu",
				get "aria-label"() {
					return p.label ?? "Actions";
				},
				get anchor() {
					return _$memo(() => {
						return !!p.at;
					})() ? {
						x: p.at.x,
						y: p.at.y
					} : null;
				},
				finalFocus: () => p.at?.back ?? null,
				get children() {
					return _$createComponent(Entries, { get items() {
						return items();
					} });
				}
			});
		}
	});
}
export const Sheet = def("sparrow.sheet@1", (p) => _$createComponent(Drawer, {
	get open() {
		return p.open;
	},
	get side() {
		return p.side ?? "bottom";
	},
	get snapPoints() {
		return p.snapPoints;
	},
	onOpenChange: (open) => {
		if (!open) p.onClose();
	},
	get children() {
		return [_$createComponent(DrawerBackdrop, { class: "sp-ui sp-scrim" }), _$createComponent(DrawerContent, {
			class: "sp-ui sp-sheet",
			"data-part": "sheet",
			get "data-side"() {
				return p.side ?? "bottom";
			},
			get children() {
				return [
					_$createComponent(Show, {
						get when() {
							return (p.snapPoints?.length ?? 0) > 1;
						},
						get fallback() {
							return _tmpl$5();
						},
						get children() {
							return _$createComponent(DrawerHandle, {
								class: "sp-sheet__handle",
								"aria-label": "Resize"
							});
						}
					}),
					(() => {
						var _el$2 = _tmpl$2();
						var _el$3 = _el$2.firstChild;
						var _el$4 = _el$3.firstChild;
						var _el$5 = _el$4.nextSibling;
						_$insert(_el$3, _$createComponent(DrawerTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}), _el$4);
						_$insert(_el$3, (() => {
							var _c$ = _$memo(() => {
								return !!p.description;
							});
							return () => {
								return _c$() ? _$createComponent(DrawerDescription, {
									class: "sp-dialog__sub",
									get children() {
										return p.description;
									}
								}) : void 0;
							};
						})(), _el$5);
						_$insert(_el$2, _$createComponent(DrawerClose, {
							class: "sp-icon-btn",
							"aria-label": "Close",
							get children() {
								return _$createComponent(Icon, { name: "x" });
							}
						}), null);
						return _el$2;
					})(),
					(() => {
						var _el$6 = _tmpl$3();
						_$insert(_el$6, () => {
							return p.children;
						});
						return _el$6;
					})(),
					_$createComponent(Show, {
						get when() {
							return p.footer;
						},
						get children() {
							var _el$7 = _tmpl$4();
							_$insert(_el$7, () => {
								return p.footer;
							});
							return _el$7;
						}
					})
				];
			}
		})];
	}
}));
