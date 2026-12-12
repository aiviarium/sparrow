import { ICONS, iconFor } from "../../../go/cmd/sparrow/shell/icons.js";
import { index, projects } from "../../../go/cmd/sparrow/shell/nav.js";
import { describe } from "../../../go/cmd/sparrow/shell/view.js";
import { layout } from "./src/hub/sections.mjs";

export function nativeNavigation(manifest, doc, navigation, panel) {
  const m = describe(doc), nav = index(navigation.nodes ?? navigation);
  const c = manifest.contributes;
  const icons = new Map(), bindings = [];
  const all = [undefined, ...projects(m, nav).map((path) => path.at(-1))]
    .flatMap((project) => layout(m, nav, project));
  const below = panel && all.find((a) => a.nodes.some((n) => n.key === panel))?.container;
  if (panel && (!below || below === "sparrow")) throw new Error("Choose a non-project section for --panel");
  for (const a of all) {
    const { container } = a;
    if (!a.sections.some((s) => s.id !== "projects")) continue;
    if (!c.views[container]) {
      const icon = "images/" + container + ".svg";
      const name = iconFor(a.icon);
      const shape = Object.hasOwn(ICONS, name) ? ICONS[name] : ICONS.layers;
      icons.set(icon, '<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#fff" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">' + shape + '</svg>\n');
      const place = container === below ? "panel" : "activitybar";
      (c.viewsContainers[place] ??= []).push({ id: container, title: a.title, icon });
      c.views[container] = [];
    }
    for (const s of a.sections) {
      if (s.id === "projects") continue;
      const id = "sparrow." + s.id;
      if (c.views[container].some((v) => v.id === id)) continue;
      bindings.push({ area: a.title, scoped: a.scoped, id, container, nodes: s.nodes.map((n) => n.key) });
      c.views[container].push({ id, name: s.title, when: "!isWeb && " + id });
      if (!s.pages) {
        const command = id + ".open";
        c.commands.push({ command, title: "Open View", icon: "$(go-to-file)" });
        c.menus.commandPalette.push({ command, when: "false" });
        c.menus["view/title"].push({ command, when: "view == " + id, group: "navigation@0" });
      }
      if (container === below) c.menus["view/title"].push({
        command: "sparrow.showJobOutput", when: "view == " + id + " && sparrow.hasJobOutput", group: "navigation@0",
      });
    }
  }
  return { icons, bindings };
}
