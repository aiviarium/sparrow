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
import { Show, onCleanup } from "solid-js";
import { Drawer, DrawerBackdrop, DrawerClose, DrawerContent, DrawerDescription, DrawerHandle, DrawerTitle } from "@ui-sdk/solid/drawer";
import { HoverCard as HoverCardRoot, HoverCardContent, HoverCardTrigger } from "@ui-sdk/solid/hover-card";
import { MenuContent, Menu as MenuRoot, createMenuController } from "@ui-sdk/solid/menu";
import { Popover as PopoverRoot, PopoverContent, PopoverTitle, PopoverTrigger } from "@ui-sdk/solid/popover";
import { def } from "./def.js";
import { Icon, Menu, MenuEntries, entryJustRan, ordered, runLater } from "./kit.js";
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
* rails, an editor). It takes focus when it opens, so the arrows and Escape reach it from a text field too, and
* focus goes back to `back` (default: what had focus) when it closes. Escape closes it and goes no further. Each
* opening draws a menu of its own, so one opened while the last is still closing (a group opened from an entry)
* starts from nothing of the old one's.
*/
export function PointMenu(p) {
	return _$createComponent(Show, {
		get when() {
			return p.at;
		},
		keyed: true,
		children: (at) => _$createComponent(OnePointMenu, {
			at,
			get label() {
				return p.label ?? "Actions";
			},
			onClose: () => {
				// A menu that a newer opening replaced closes without closing that one.
				if (p.at === at) p.onClose();
			}
		})
	});
}
function OnePointMenu(p) {
	const ctl = createMenuController();
	const items = () => ordered(p.at.items);
	const back = p.at.back !== undefined ? p.at.back : document.activeElement;
	const presentation = sheetOr("popover");
	// A sheet opened by an entry of the one that just closed (a group, as an editor's "Turn into…") takes its place
	// at once rather than sliding up again: it is drawn open, which ui-sdk shows without the slide. A sheet still
	// sliding in sits below the screen for its first frames, and a tap or a test aimed at an entry then misses it.
	const inPlace = presentation === "sheet" && entryJustRan();
	if (!inPlace) {
		// After the flush, so the entries are drawn when it opens and focus can land in it.
		const timer = setTimeout(() => void ctl.open({
			anchor: {
				x: p.at.x,
				y: p.at.y
			},
			focus: "popup"
		}), 0);
		onCleanup(() => clearTimeout(timer));
	}
	const takeFocus = (el) => {
		// Drawn open, ui-sdk leaves focus where it is; the menu takes it, as an opened one does.
		if (inPlace) requestAnimationFrame(() => el.isConnected && el.focus({ preventScroll: true }));
	};
	return _$createComponent(MenuRoot, {
		controller: ctl,
		defaultOpen: inPlace,
		presentation,
		onOpenChange: (open) => {
			if (!open) p.onClose();
		},
		get onAction() {
			return runLater(items);
		},
		get children() {
			return _$createComponent(MenuContent, {
				class: "sp-ui sp-menu",
				"data-part": "point-menu",
				get "aria-label"() {
					return p.label;
				},
				get anchor() {
					return {
						x: p.at.x,
						y: p.at.y
					};
				},
				collisionPadding: 8,
				finalFocus: () => back,
				ref: (el) => {
					holdEscape(() => ctl.close({ reason: "escape-key" }))(el);
					takeFocus(el);
				},
				get children() {
					return _$createComponent(MenuEntries, { get items() {
						return items();
					} });
				}
			});
		}
	});
}
/**
* Escape in a menu closes it and stops there (spec/ui.md 5.14): the key is marked handled and goes no further than
* the menu, so neither a shell nor a module's own handler on the page also takes it as "back". A ref for the
* menu's content.
*/
export const holdEscape = (close) => (el) => {
	el.addEventListener("keydown", (e) => {
		if (e.key !== "Escape" || e.defaultPrevented || e.isComposing) return;
		e.preventDefault();
		e.stopPropagation();
		close();
	});
};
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
