import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<div class=sp-sheet__head><div class=sp-dialog__titles><!><!>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=sp-sheet__body>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=sp-sheet__foot>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<span class=sp-sheet__grip aria-hidden=true>`);
/// <reference lib="dom" />
// Overlays (spec/ui.md section 3): popovers, hover cards, context menus and sheets. ui-sdk opens, places, traps
// focus and dismisses them; these give them Sparrow's look. On a phone a popover becomes a bottom sheet; a context
// menu stays by the finger, as ui-sdk keeps it.
import { Show } from "solid-js";
import { Drawer, DrawerBackdrop, DrawerClose, DrawerContent, DrawerDescription, DrawerHandle, DrawerTitle } from "@ui-sdk/solid/drawer";
import { HoverCard as HoverCardRoot, HoverCardContent, HoverCardTrigger } from "@ui-sdk/solid/hover-card";
import { MenuContent, Menu as MenuRoot } from "@ui-sdk/solid/menu";
import { Popover as PopoverRoot, PopoverContent, PopoverTitle, PopoverTrigger } from "@ui-sdk/solid/popover";
import { def } from "./def.js";
import { Icon, Menu, MenuEntries, ordered, runLater } from "./kit.js";
import { sheetOr } from "./phone.js";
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
// The context trigger of sparrow.menu@1 under its own name, so overriding the menu restyles both.
export const ContextMenu = def("sparrow.context-menu@1", (p) => _$createComponent(Menu, {
	get items() {
		return p.items;
	},
	get label() {
		return p.label;
	},
	trigger: "context",
	get children() {
		return p.children;
	}
}));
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
		get onAction() {
			return runLater(items);
		},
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
					return _$createComponent(MenuEntries, { get items() {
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
							return _tmpl$4();
						},
						get children() {
							return _$createComponent(DrawerHandle, {
								class: "sp-sheet__handle",
								"aria-label": "Resize"
							});
						}
					}),
					(() => {
						var _el$ = _tmpl$();
						var _el$2 = _el$.firstChild;
						var _el$3 = _el$2.firstChild;
						var _el$4 = _el$3.nextSibling;
						_$insert(_el$2, _$createComponent(DrawerTitle, {
							class: "sp-dialog__title",
							get children() {
								return p.title;
							}
						}), _el$3);
						_$insert(_el$2, (() => {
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
						})(), _el$4);
						_$insert(_el$, _$createComponent(DrawerClose, {
							class: "sp-icon-btn",
							"aria-label": "Close",
							get children() {
								return _$createComponent(Icon, { name: "x" });
							}
						}), null);
						return _el$;
					})(),
					(() => {
						var _el$5 = _tmpl$2();
						_$insert(_el$5, () => {
							return p.children;
						});
						return _el$5;
					})(),
					_$createComponent(Show, {
						get when() {
							return p.footer;
						},
						get children() {
							var _el$6 = _tmpl$3();
							_$insert(_el$6, () => {
								return p.footer;
							});
							return _el$6;
						}
					})
				];
			}
		})];
	}
}));
