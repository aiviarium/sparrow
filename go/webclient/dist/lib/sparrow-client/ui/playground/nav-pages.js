import { template as _$template } from "@solidjs/web";
import { insert as _$insert } from "@solidjs/web";
import { memo as _$memo } from "@solidjs/web";
import { createComponent as _$createComponent } from "@solidjs/web";
var _tmpl$ = /* @__PURE__ */ _$template(`<p class=pg-note>`);
var _tmpl$2 = /* @__PURE__ */ _$template(`<code class=pg-out>`);
var _tmpl$3 = /* @__PURE__ */ _$template(`<div class=pg-stack><!><!>`);
var _tmpl$4 = /* @__PURE__ */ _$template(`<div class=pg-stack><div class=pg-sidebar>`);
var _tmpl$5 = /* @__PURE__ */ _$template(`<div class=pg-stack><div class=pg-row><!><!></div><ul class=pg-list></ul><!>`);
var _tmpl$6 = /* @__PURE__ */ _$template(`<li>`);
var _tmpl$7 = /* @__PURE__ */ _$template(`<span>No stops behind.`);
// Playground pages for the navigation parts: a made-up hub with hosts that enter as scopes, two lenses over a
// host's views, jobs that drill in under a host, and a Recent section, all on a Nav of its own.
import { For, Show } from "solid-js";
import { Contributions, Nav } from "../kit/nav.js";
import { HistoryArrows, LensSwitch, NavSidebar, Trail } from "../kit/navigation.js";
import { Kbd } from "../kit/primitives.js";
const HOSTS = [
	"build-01",
	"db-primary",
	"staging-web",
	"gpu-lab",
	"edge-ams",
	"edge-fra",
	"edge-nyc",
	"edge-sin",
	"edge-syd",
	"mail"
];
const TONE = [
	"ok",
	"ok",
	"warn",
	"danger",
	"ok",
	"ok",
	"ok",
	"neutral",
	"ok",
	"ok"
];
const host = (id) => ({
	kind: "demo.host",
	id
});
const job = (h, n) => ({
	kind: "demo.job",
	id: `${h}#${n}`,
	label: `#${400 + n}`
});
const Note = (p) => (() => {
	var _el$ = _tmpl$();
	_$insert(_el$, () => {
		return p.children;
	});
	return _el$;
})();
/** A fresh demo Nav, at a host's Jobs with one job open. */
export function demoNav() {
	const c = new Contributions();
	const nav = new Nav(c);
	const hostRecs = () => HOSTS.map((h, i) => ({
		id: h,
		label: h,
		icon: "server",
		tone: TONE[i],
		ref: host(h),
		menu: [{
			label: "Restart",
			icon: "refresh",
			run: () => {}
		}]
	}));
	c.places.add({
		id: "demo.overview",
		label: "Overview",
		icon: "overview",
		order: 0,
		view: () => "overview"
	});
	c.places.add({
		id: "demo.hosts",
		label: "Hosts",
		icon: "server",
		order: 1,
		enters: true,
		noun: "host",
		count: () => HOSTS.length,
		records: hostRecs,
		view: () => "hosts"
	});
	c.places.add({
		id: "demo.keys",
		label: "Keys",
		icon: "key",
		group: "Access",
		order: 2,
		view: () => "keys"
	});
	c.places.add({
		id: "demo.people",
		label: "People",
		icon: "users",
		group: "Access",
		order: 3,
		view: () => "people"
	});
	c.places.add({
		id: "demo.hostlist",
		label: "Pinned hosts",
		icon: "pin",
		order: 4,
		entries: { limit: 3 },
		records: () => hostRecs().slice(0, 6),
		view: () => "pinned"
	});
	c.places.add({
		id: "demo.audit",
		label: "Audit log",
		icon: "history",
		section: "manage",
		view: () => "audit"
	});
	c.views.add({
		id: "demo.host.overview",
		for: "demo.host",
		label: "Overview",
		icon: "overview",
		order: 1,
		render: () => "o"
	});
	c.views.add({
		id: "demo.host.jobs",
		for: "demo.host",
		label: "Jobs",
		icon: "play",
		order: 2,
		noun: "job",
		entries: { limit: 4 },
		records: (t) => [
			1,
			2,
			3,
			4,
			5,
			6
		].map((n) => ({
			id: String(n),
			label: `#${400 + n}`,
			meta: `${n * 3}m`,
			tone: n === 2 ? "danger" : "ok",
			ref: job(t.id, n)
		})),
		render: () => "jobs"
	});
	c.views.add({
		id: "demo.host.logs",
		for: "demo.host",
		label: "Logs",
		icon: "file-text",
		order: 3,
		render: () => "logs"
	});
	c.views.add({
		id: "demo.host.files",
		for: "demo.host",
		label: "Files",
		icon: "folder",
		order: 4,
		render: () => "files"
	});
	c.views.add({
		id: "demo.host.disks",
		for: "demo.host",
		label: "Disks",
		icon: "hard-drive",
		order: 5,
		render: () => "disks"
	});
	c.views.add({
		id: "demo.job.main",
		for: "demo.job",
		label: "Job",
		render: () => "job"
	});
	c.lenses.add({
		id: "demo.run",
		for: "demo.host",
		label: "Run",
		icon: "play",
		hue: "sky",
		order: 1,
		views: [
			"demo.host.overview",
			"demo.host.jobs",
			"demo.host.logs"
		]
	});
	c.lenses.add({
		id: "demo.store",
		for: "demo.host",
		label: "Storage",
		icon: "database",
		hue: "amber",
		order: 2,
		views: ["demo.host.files", "demo.host.disks"]
	});
	nav.go("demo.hosts");
	nav.open(host("db-primary"));
	nav.setView("demo.host.jobs");
	nav.open(job("db-primary", 2), { as: "push" });
	return nav;
}
/** Where the demo Nav is, as text. */
function Where(p) {
	const text = () => p.nav.location().stack.map((s) => s.ref ? `${s.ref.label ?? s.ref.id}${s.view ? ` (${s.view.split(".").pop()})` : ""}` : s.place).join(" / ");
	var _el$2 = _tmpl$2();
	_$insert(_el$2, text);
	return _el$2;
}
export const NAV_PAGES = {
	"sparrow.trail@1": {
		group: "Navigation",
		about: "Where the person is: the place and each thing drilled into, a switcher beside each crumb, and a stepper over the list the current thing came from.",
		demos: [{
			title: "Trail and stepper",
			note: "The chevrons beside a crumb list its siblings. The stepper walks the host’s jobs. On a phone only back and the title show.",
			render: () => {
				const nav = demoNav();
				var _el$3 = _tmpl$3();
				var _el$4 = _el$3.firstChild;
				var _el$5 = _el$4.nextSibling;
				_$insert(_el$3, _$createComponent(Trail, {
					get crumbs() {
						return nav.trail();
					},
					get stepper() {
						return nav.stepper();
					}
				}), _el$4);
				_$insert(_el$3, _$createComponent(Where, { nav }), _el$5);
				return _el$3;
			}
		}]
	},
	"sparrow.lens-switch@1": {
		group: "Navigation",
		about: "Ways of looking at one kind of thing. Each lens remembers what it last showed, and switching lens does not add to the history.",
		demos: [{
			title: "Lenses",
			note: "Ctrl+1 and Ctrl+2 (⌘ on a Mac) switch in a shell. Put on Storage, then Run: the open job comes back.",
			render: () => {
				const nav = demoNav();
				var _el$6 = _tmpl$3();
				var _el$7 = _el$6.firstChild;
				var _el$8 = _el$7.nextSibling;
				_$insert(_el$6, _$createComponent(LensSwitch, { get lenses() {
					return nav.lenses();
				} }), _el$7);
				_$insert(_el$6, _$createComponent(Where, { nav }), _el$8);
				return _el$6;
			}
		}]
	},
	"sparrow.nav-sidebar@1": {
		group: "Navigation",
		about: "The places, grouped, with sections that list their records; inside a scope, the way up, a switcher, the lens and the scope’s views with their entries.",
		demos: [{
			title: "In a scope",
			note: "Jobs lists four entries and folds the rest. The arrow at the top leaves the host; the chevrons switch host.",
			render: () => {
				const nav = demoNav();
				var _el$9 = _tmpl$4();
				var _el$10 = _el$9.firstChild;
				_$insert(_el$10, _$createComponent(NavSidebar, { get sidebar() {
					return nav.sidebar();
				} }));
				_$insert(_el$9, _$createComponent(Where, { nav }), null);
				return _el$9;
			}
		}, {
			title: "Places",
			note: "Pinned hosts is a section of its own; Audit log is listed last, with the screens a shell manages.",
			render: () => {
				const nav = demoNav();
				nav.go("demo.keys");
				var _el$11 = _tmpl$4();
				var _el$12 = _el$11.firstChild;
				_$insert(_el$12, _$createComponent(NavSidebar, { get sidebar() {
					return nav.sidebar();
				} }));
				_$insert(_el$11, _$createComponent(Where, { nav }), null);
				return _el$11;
			}
		}]
	},
	"sparrow.history-arrows@1": {
		group: "Navigation",
		about: "Back and forward through the places visited. Right-click an arrow to list where it leads.",
		demos: [{
			title: "History",
			note: "Siblings replace each other, so back leads up the hierarchy rather than through every host passed on the way.",
			render: () => {
				const nav = demoNav();
				const stops = () => nav.stops();
				var _el$13 = _tmpl$5();
				var _el$14 = _el$13.firstChild;
				var _el$15 = _el$14.firstChild;
				var _el$16 = _el$15.nextSibling;
				var _el$17 = _el$14.nextSibling;
				var _el$18 = _el$17.nextSibling;
				_$insert(_el$14, _$createComponent(HistoryArrows, {
					get behind() {
						return stops().behind;
					},
					get ahead() {
						return stops().ahead;
					},
					onBack: () => nav.back(),
					onForward: () => nav.forward()
				}), _el$15);
				_$insert(_el$14, _$createComponent(Where, { nav }), _el$16);
				_$insert(_el$13, _$createComponent(Note, { get children() {
					return [
						"Keys: ",
						_$createComponent(Kbd, { keys: "mod+[" }),
						" ",
						_$createComponent(Kbd, { keys: "mod+]" }),
						", ",
						_$createComponent(Kbd, { keys: "alt+arrowleft" }),
						" ",
						_$createComponent(Kbd, { keys: "alt+arrowright" }),
						" and the mouse’s side buttons."
					];
				} }), _el$17);
				_$insert(_el$17, _$createComponent(For, {
					get each() {
						return stops().behind;
					},
					children: (s) => (() => {
						var _el$19 = _tmpl$6();
						_$insert(_el$19, () => {
							return s.label;
						});
						return _el$19;
					})()
				}));
				_$insert(_el$13, (() => {
					var _c$ = _$memo(() => {
						return stops().behind.length === 0;
					});
					return () => {
						return _c$() ? _tmpl$7() : void 0;
					};
				})(), _el$18);
				return _el$13;
			}
		}]
	}
};
