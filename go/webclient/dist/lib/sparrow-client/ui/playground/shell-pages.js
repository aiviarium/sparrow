import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<p class=pg-note>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<div class=pg-row><div class=pg-rail>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=pg-split>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=pg-pane>Sidebar`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=pg-pane>Content`);
// Playground pages for the shell parts: the command palette, the panel rail, a split and the appearance settings.
import { createSignal } from "solid-js";
import { AppearanceSettings, CommandPalette, PanelRail, Split } from "../kit/shell.js";
import { Button } from "../kit/kit.js";
import { shellUi } from "../kit/index.js";
const ui = shellUi("playground-shell");
const say = (title) => () => ui.toast({ title });
const Note = (p) => (() => {
	var _el$ = _tmpl$();
	_$insert(_el$, () => {
		return p.children;
	});
	return _el$;
})();
const HOSTS = [
	"build-01",
	"db-primary",
	"staging-web",
	"gpu-lab",
	"edge-ams",
	"edge-fra"
];
const search = () => [{
	title: "Places",
	commands: [
		"Machines",
		"Projects",
		"People"
	].map((l) => ({
		id: `p:${l}`,
		label: l,
		icon: "apps",
		run: say(`Go to ${l}`)
	}))
}, {
	title: "Machines",
	commands: HOSTS.map((h) => ({
		id: `h:${h}`,
		label: h,
		hint: "Machine",
		icon: "server",
		run: say(`Open ${h}`)
	}))
}];
const actions = [{
	title: "Actions",
	commands: [
		{
			id: "a:theme",
			label: "Switch theme",
			icon: "sun",
			run: say("Switch theme")
		},
		{
			id: "a:imm",
			label: "Immersive view",
			icon: "expand",
			shortcut: "mod+b",
			run: say("Immersive")
		},
		{
			id: "a:hub",
			label: "Switch hub",
			icon: "globe",
			shortcut: "mod+shift+k",
			run: say("Switch hub")
		}
	]
}];
export const SHELL_PAGES = {
	"sparrow.command-palette@1": {
		group: "Navigation",
		about: "One field over everything a shell can go to or do: places, records, hub screens and commands. > lists only actions.",
		demos: [{
			title: "Palette",
			note: "Ctrl+K (⌘K on a Mac) opens it in the console, and Ctrl+Shift+P opens it from anywhere, a text field too. Type “db”, or “>” for actions. On a phone it fills the screen.",
			render: () => {
				const [open, setOpen] = createSignal(false);
				return [_$createComponent(Button, {
					icon: "search",
					onClick: () => setOpen(true),
					children: "Open the palette"
				}), _$createComponent(CommandPalette, {
					get open() {
						return open();
					},
					onClose: () => setOpen(false),
					search,
					actions
				})];
			}
		}]
	},
	"sparrow.panel-rail@1": {
		group: "Navigation",
		about: "The panels that can open beside the view, one button each, pressed while open. Panels under the view sit at the bottom.",
		demos: [{
			title: "Rail",
			render: () => {
				const [open, setOpen] = createSignal("details");
				var _el$2 = _tmpl$2();
				var _el$3 = _el$2.firstChild;
				_$insert(_el$3, _$createComponent(PanelRail, {
					panels: [
						{
							id: "details",
							label: "Details",
							icon: "info"
						},
						{
							id: "activity",
							label: "Activity",
							icon: "history"
						},
						{
							id: "logs",
							label: "Logs",
							icon: "terminal",
							at: "bottom"
						}
					],
					get open() {
						return open();
					},
					onToggle: (id) => setOpen(open() === id ? undefined : id)
				}));
				_$insert(_el$2, _$createComponent(Note, { get children() {
					return ["Open: ", _$memo(() => {
						return open() ?? "none";
					})];
				} }), null);
				return _el$2;
			}
		}]
	},
	"sparrow.split@1": {
		group: "Navigation",
		about: "Two panes with a handle between them. Drag it or use the arrow keys; Enter folds a pane that may fold. Sizes are kept on the device.",
		demos: [{
			title: "Sidebar and content",
			render: () => (() => {
				var _el$4 = _tmpl$3();
				_$insert(_el$4, _$createComponent(Split, {
					id: "playground",
					collapsible: true,
					label: "Resize the sidebar",
					get first() {
						return _tmpl$4();
					},
					get second() {
						return _tmpl$5();
					}
				}));
				return _el$4;
			})()
		}]
	},
	"sparrow.appearance-settings@1": {
		group: "Navigation",
		about: "Theme, accent, corners and density, applied to the whole page and kept on this device.",
		demos: [{
			title: "Appearance",
			note: "This changes the playground itself, as its own controls at the top do.",
			render: () => _$createComponent(AppearanceSettings, {})
		}]
	}
};
