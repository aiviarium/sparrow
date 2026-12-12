// What the Sparrow tree shows for each node, as plain data the tree view turns into tree items
// (sparrow.heron.tools.vscode.hub_tree, hub_entries, hub_facets_node), so the tests compare it with no VS Code.
import { when, type Entry, type Facet, type Node as ViewNodeKind, type Tone } from "../../../../../go/cmd/sparrow/shell/view.js";
import { FILES } from "./files";
import { codicon, fallbackIcon } from "./icons";
import type { BadgeValue, Here } from "./navigator";
import type { Root } from "./places";

/** A place of the navigation in the tree: a node, or a thing of a collection node. */
export interface PlaceNode {
  kind: "place";
  id: string;
  hub: string;
  /** Its location text. */
  at: string;
  title: string;
  /** The title of its facet. */
  facetTitle?: string;
  here: Here;
  summary?: string;
  /** Whether it's a workspace: it has nodes to browse under it. */
  workspace: boolean;
  /** Whether its collection has a form to add a thing. */
  adds: boolean;
  /** The folders of files it names. */
  roots?: Root[];
  /** Whether nodes or things stand under it. */
  expandable: boolean;
  badge?: BadgeValue;
}

/** `Show more…` of the things already read, or `Load more…` of the hub's next page. */
export interface MoreNode {
  kind: "more";
  id: string;
  of: PlaceNode;
  mode: "show" | "load";
}

/** A node of the tree. */
export type TreeNode =
  | { kind: "hub"; url: string; state: "anonymous" | "signed in" }
  /** Nodes that stand together under a heading: a group, `Operate` or `Settings`. */
  | { kind: "heading"; id: string; label: string; children: TreeNode[] }
  | PlaceNode
  /** The facets of a hub as it lists them. */
  | { kind: "facets"; hub: string }
  | { kind: "facet"; hub: string; facet: Facet }
  /** The facets of an interface several implement, under the interface's title (facets_by_interface). */
  | { kind: "iface"; hub: string; name: string; title: string; facets: Facet[] }
  | MoreNode
  | { kind: "message"; id: string; tooltip?: string; icon: string; command: NonNullable<ItemInfo["command"]> };

export interface ItemInfo {
  id: string;
  label: string;
  description?: string;
  /** CommonMark. */
  tooltip?: string;
  /** A codicon's name. */
  icon?: string;
  /** The id of a theme colour. */
  color?: string;
  collapsible: "none" | "collapsed" | "expanded";
  /** What the menus of the manifest test (`viewItem`), as words. */
  contextValue: string;
  command?: { command: string; title: string; arguments: unknown[] };
}

const hostOf = (url: string) => url.replace(/^https?:\/\//, "");

/** The id of the facet node and of the view panel, so the tree and the editors agree on what a facet is. */
export const facetId = (hub: string, facet: string) => `facet:${hub}|${facet}`;

/** The id of a node, which keeps its identity for the tree while the node is shown. */
export function idOf(n: TreeNode): string {
  switch (n.kind) {
    case "hub": return "hub:" + n.url;
    case "facets": return "facets:" + n.hub;
    case "facet": return facetId(n.hub, n.facet.name);
    case "iface": return `iface:${n.hub}|${n.name}`;
    default: return n.id;
  }
}

/** The theme colour of a tone's mark, of VS Code's own. */
export const toneColors: Partial<Record<Tone, string>> = {
  positive: "testing.iconPassed", caution: "list.warningForeground", critical: "errorForeground", info: "notificationsInfoIcon.foreground",
};

/** The commands of an entry, by what the menus ask: those that are a form, an action or a link. */
export const commandsOf = (e: Entry): Extract<ViewNodeKind, { t: "form" | "action" | "link" }>[] =>
  e.actions.filter((n): n is Extract<ViewNodeKind, { t: "form" | "action" | "link" }> => n.t === "form" || n.t === "action" || n.t === "link");

/** The line beside an entry's title: its subtitle, or else its status and time. */
export const descriptionOf = (e: Entry): string | undefined => e.subtitle ?? ([e.status?.text, e.time && when(e.time).text].filter(Boolean).join(" · ") || undefined);

/** What a node of each kind is drawn as where it names no icon. */
const kindIcon = { page: "file", area: "folder", collection: "list-flat", set: "multiple-windows" } as const;

/** The item of a thing of a collection node: its entry as `hub_entries` says. */
function thingItem(n: PlaceNode, e: Entry): ItemInfo {
  const tone = e.status?.tone;
  const cmds = commandsOf(e);
  const status = e.status && codicon(e.status.icon);
  const flags = [
    "place", "thing", n.workspace && "workspace", n.roots && "files", cmds.some((c) => c.t !== "link" && !c.menu && c.enabled && c.emphasis === "primary") && "primary",
    cmds.some((c) => c.t !== "link" && !c.menu && c.enabled && c.emphasis === "danger") && "destructive", cmds.length && "actions",
  ].filter(Boolean);
  return {
    id: n.id, label: e.title, description: descriptionOf(e), tooltip: e.summary, icon: e.status ? (status === "symbol-misc" ? "circle-filled" : status) : "circle-outline",
    ...(tone && toneColors[tone] ? { color: toneColors[tone] } : {}), collapsible: n.expandable ? "collapsed" : "none", contextValue: flags.join(" "),
    command: { command: "sparrow.place.open", title: "Open", arguments: [n] },
  };
}

export function itemOf(n: TreeNode): ItemInfo {
  switch (n.kind) {
    case "hub":
      return {
        id: idOf(n), label: hostOf(n.url), description: n.state, tooltip: n.url, icon: n.state === "signed in" ? "account" : "server",
        collapsible: "collapsed", contextValue: n.state === "signed in" ? "hub.signedIn" : "hub.signedOut",
      };
    case "heading":
      return { id: n.id, label: n.label, collapsible: "expanded", contextValue: "heading" };
    case "place": {
      if (n.here.thing) return thingItem(n, n.here.thing);
      const node = n.here.node;
      const tone = n.badge?.tone as Tone | undefined;
      const named = codicon(node.icon);
      return {
        id: n.id, label: n.title, description: n.badge?.text, tooltip: n.summary,
        icon: named === fallbackIcon ? kindIcon[node.kind ?? "page"] : named, ...(tone && toneColors[tone] ? { color: toneColors[tone] } : {}),
        collapsible: n.expandable ? "collapsed" : "none",
        contextValue: ["place", n.workspace && "workspace", n.roots && "files", n.adds && "add"].filter(Boolean).join(" "),
        command: { command: "sparrow.place.open", title: "Open", arguments: [n] },
      };
    }
    case "facets":
      return { id: idOf(n), label: "Facets", description: undefined, tooltip: "The facets of the hub, as it lists them", icon: "extensions", collapsible: "collapsed", contextValue: "facets" };
    case "facet": {
      const f = n.facet;
      return {
        id: idOf(n), label: f.title, description: f.version && "v" + f.version,
        tooltip: `**${f.title}** \`${f.name}\`${f.description ? "\n\n" + f.description : ""}`, icon: codicon(f.icon),
        collapsible: "none", contextValue: f.iface === FILES ? "facet files" : "facet", command: { command: "sparrow.openView", title: "Open", arguments: [n.hub, f.name] },
      };
    }
    case "iface":
      return {
        id: idOf(n), label: n.title, description: String(n.facets.length), tooltip: `**${n.title}**, ${n.facets.length} facets implementing ${n.name}`,
        icon: "symbol-interface", collapsible: "collapsed", contextValue: "interface",
      };
    case "more": {
      const show = n.mode === "show";
      return {
        id: n.id, label: show ? "Show more…" : "Load more…", icon: "ellipsis", collapsible: "none", contextValue: "more",
        command: { command: show ? "sparrow.tree.showMore" : "sparrow.collection.more", title: show ? "Show More" : "Load More", arguments: [n] },
      };
    }
    case "message":
      return { id: n.id, label: n.command.title, tooltip: n.tooltip, icon: n.icon, collapsible: "none", contextValue: "message", command: n.command };
  }
}

/** The facets of a model in the order the tree lists them: by title, then by name. */
export const byTitle = (facets: Facet[]): Facet[] => [...facets].sort((a, b) => a.title.localeCompare(b.title) || a.name.localeCompare(b.name));
