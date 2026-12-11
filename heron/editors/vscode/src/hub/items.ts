// What the Sparrow tree shows for each node, as plain data the tree view
// turns into tree items (sparrow.heron.tools.vscode.hub_tree, hub_entries), so the tests compare it
// with no VS Code.
import { when, type CollectionNode, type Entry, type Facet, type Node as ViewNodeKind, type Tone } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { CollectionFeed } from "./feed";
import { codicon } from "./icons";

/** A collection of a facet's main view, with its things once it's open. */
export interface CollectionItem {
  kind: "collection";
  id: string;
  hub: string;
  facet: string;
  label: string;
  node: CollectionNode;
  /** The values of its filters by entry name, kept for the session. */
  filters: Record<string, unknown>;
  /** Its things, read while it's expanded. */
  feed?: CollectionFeed;
}

/** One thing of a collection, with the things under it in a tree layout. */
export interface EntryItem {
  kind: "entry";
  id: string;
  collection: CollectionItem;
  entry: Entry;
  children: EntryItem[];
}

/** A node of the tree. */
export type TreeNode =
  | { kind: "hub"; url: string; state: "anonymous" | "signed in" }
  | { kind: "facet"; hub: string; facet: Facet }
  /** The facets of an interface that several implement, as one facet for each machine (facets_by_interface). */
  /** The facets of an interface several implement, under the interface's title (facets_by_interface). */
  | { kind: "iface"; hub: string; name: string; title: string; facets: Facet[] }
  | CollectionItem
  | EntryItem
  | { kind: "more"; collection: CollectionItem }
  | { kind: "message"; id: string; text: string; icon: string; command?: ItemInfo["command"] };

export interface ItemInfo {
  id: string;
  label: string;
  description?: string;
  /** CommonMark. */
  tooltip?: string;
  /** A codicon's name. */
  icon: string;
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

/** The theme colour of a tone's mark, of VS Code's own. */
export const toneColors: Partial<Record<Tone, string>> = {
  positive: "testing.iconPassed", caution: "list.warningForeground", critical: "errorForeground", info: "notificationsInfoIcon.foreground",
};

/** The commands of an entry, by what the menus ask: those that are a form, an action or a link. */
export const commandsOf = (e: Entry): Extract<ViewNodeKind, { t: "form" | "action" | "link" }>[] =>
  e.actions.filter((n): n is Extract<ViewNodeKind, { t: "form" | "action" | "link" }> => n.t === "form" || n.t === "action" || n.t === "link");

/** The line beside an entry's title: its subtitle, or else its status and time. */
export const descriptionOf = (e: Entry): string | undefined => e.subtitle ?? ([e.status?.text, e.time && when(e.time).text].filter(Boolean).join(" · ") || undefined);

export function itemOf(n: TreeNode): ItemInfo {
  switch (n.kind) {
    case "hub":
      return {
        id: "hub:" + n.url, label: hostOf(n.url), description: n.state, tooltip: n.url, icon: n.state === "signed in" ? "account" : "server",
        collapsible: "collapsed", contextValue: n.state === "signed in" ? "hub.signedIn" : "hub.signedOut",
      };
    case "facet": {
      const f = n.facet;
      return {
        id: facetId(n.hub, f.name), label: f.title, description: f.version && "v" + f.version,
        tooltip: `**${f.title}** \`${f.name}\`${f.description ? "\n\n" + f.description : ""}`, icon: codicon(f.icon),
        collapsible: "collapsed", contextValue: "facet", command: { command: "sparrow.openView", title: "Open", arguments: [n.hub, f.name] },
      };
    }
    case "iface":
      return {
        id: `iface:${n.hub}|${n.name}`, label: n.title, description: String(n.facets.length), tooltip: `**${n.title}**, ${n.facets.length} facets implementing ${n.name}`,
        icon: "symbol-interface", collapsible: "collapsed", contextValue: "interface",
      };
    case "collection": {
      const feed = n.feed;
      const q = feed?.query && `“${feed.query}”`;
      const count = feed && feed.status.state !== "loading" && feed.status.state !== "error" ? String(feed.entries.length) + (feed.next !== undefined ? "+" : "") : undefined;
      return {
        id: n.id, label: n.label, description: [q, count].filter(Boolean).join(" ") || undefined, icon: n.node.layout === "tree" ? "list-tree" : "list-flat",
        collapsible: "collapsed", contextValue: ["collection", n.node.query && "query", n.node.filters.length && "filters", n.node.add?.t === "form" || n.node.add?.t === "action" ? "add" : ""].filter(Boolean).join(" "),
      };
    }
    case "entry": {
      const e = n.entry;
      const tone = e.status?.tone;
      const cmds = commandsOf(e);
      const flags = [
        "entry", e.open?.t === "link" && "open", cmds.some((c) => c.t !== "link" && c.intent === "primary") && "primary",
        cmds.some((c) => c.t !== "link" && c.intent === "destructive") && "destructive", cmds.length && "actions",
      ].filter(Boolean);
      return {
        id: n.id, label: e.title, description: descriptionOf(e), tooltip: e.summary, icon: e.status ? codicon(e.status.icon) === "symbol-misc" ? "circle-filled" : codicon(e.status.icon) : "circle-outline",
        ...(tone && toneColors[tone] ? { color: toneColors[tone] } : {}), collapsible: n.children.length ? "collapsed" : "none", contextValue: flags.join(" "),
        ...(e.open?.t === "link" ? { command: { command: "sparrow.entry.open", title: "Open", arguments: [n] } } : {}),
      };
    }
    case "more":
      return {
        id: n.collection.id + "|more", label: "Load more…", icon: "ellipsis", collapsible: "none", contextValue: "more",
        command: { command: "sparrow.collection.more", title: "Load More", arguments: [n.collection] },
      };
    case "message":
      return { id: n.id, label: n.text, icon: n.icon, collapsible: "none", contextValue: "message", command: n.command };
  }
}

/** The facets of a model in the order the tree lists them: by title, then by name. */
export const byTitle = (facets: Facet[]): Facet[] => [...facets].sort((a, b) => a.title.localeCompare(b.title) || a.name.localeCompare(b.name));
