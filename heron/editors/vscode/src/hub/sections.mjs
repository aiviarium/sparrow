// The same structural identities at packaging time and in a running editor.
// VS Code declares containers and views in the manifest. A new declaration
// always has a home in the live Places tree, even in an older package.
import { createHash } from "node:crypto";
import { areas, children, projects, titleOf } from "../../../../../go/cmd/sparrow/shell/nav.js";

/** @param {...string[]} parts */
const key = (...parts) => createHash("sha256").update(JSON.stringify(parts)).digest("hex").slice(0, 20);

/**
 * @typedef {import("../../../../../go/cmd/sparrow/shell/nav.js").NavNode} NavNode
 * @typedef {{id:string, title:string, nodes:NavNode[], pages:boolean}} NativeSection
 * @param {import("../../../../../go/cmd/sparrow/shell/view.js").Model} m
 * @param {import("../../../../../go/cmd/sparrow/shell/nav.js").Navigation} nav
 * @param {NavNode} [project]
 * @param {import("../../../../../go/cmd/sparrow/shell/view.js").Typed} [held]
 */
export function layout(m, nav, project, held) {
  const selectors = new Set(projects(m, nav).map((path) => path.at(-1)));
  const roots = areas(m, nav);
  const home = new Set(roots.filter((a) => a.nodes.some((n) => selectors.has(n))).map((a) => a.id));
  return (project ? areas(m, nav, project, held) : roots).map((a) => {
    // A view's title may arrive asynchronously. Only publisher-supplied
    // declaration fields can identify the contribution before that read.
    const root = roots.find((r) => r.id === a.id) ?? a;
    const id = key(a.id, a.nodes[0].group ?? a.nodes[0].title ?? "", root.icon ?? "");
    const container = home.has(a.id) ? "sparrow" : "sparrow-" + id;
    /** @type {NativeSection[]} */
    const sections = [];
    /** @type {NavNode[]} */
    const pages = [];
    for (const n of a.nodes) {
      if (selectors.has(n)) continue;
      if (n.kind !== "collection" && n.entries === undefined && !children(m, nav, n).length) {
        pages.push(n);
      } else {
        sections.push({ id: "nav." + key(id, n.key), title: titleOf(m, n), nodes: [n], pages: false });
      }
    }
    const inProjects = home.has(a.id) || (a.scoped && !a.nodes[0].group);
    if (pages.length === 1 && !inProjects) {
      // One page gets its own commands and heading in the native view.
      const [n] = pages;
      sections.push({ id: "nav." + key(id, n.key), title: titleOf(m, n), nodes: pages, pages: false });
    } else if (pages.length) {
      sections.push({ id: inProjects ? "projects" : "nav." + key(id), title: inProjects ? a.title : "Pages", nodes: pages, pages: true });
    }
    sections.sort((x, y) => a.nodes.indexOf(x.nodes[0]) - a.nodes.indexOf(y.nodes[0]));
    return { ...a, container, sections };
  });
}
