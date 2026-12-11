// The tree's children, with no VS Code in it: the hubs, their facets, and under
// a facet the collections of its main view with their things, read while
// their nodes are expanded and let go when they fold (sparrow.heron.tools.vscode.hub_tree, hub_live).
import { along, ifaceTitle, interfaces, listed, nest, planView, shape, words, type CollectionNode, type Model, type Node as ViewNodeKind } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { CommandEnv, Host } from "./commands";
import { CollectionFeed, mainView } from "./feed";
import { unauthenticated, type Calls, type Hub, type Hubs } from "./hub";
import { byTitle, facetId, type CollectionItem, type EntryItem, type TreeNode } from "./items";
import { Problem } from "./transport";

/** The collections of a view, each with the title of the section it stands in. */
export function collectionsOf(nodes: ViewNodeKind[], under?: string): { label?: string; node: CollectionNode }[] {
  return nodes.flatMap((n) => {
    switch (n.t) {
      case "collection": return [{ label: under, node: n }];
      case "section": return collectionsOf(n.body, n.title ?? under);
      case "tabs": return n.tabs.flatMap((t) => collectionsOf(t.body, t.title ?? under));
      default: return [];
    }
  });
}

/** The English plural of a word: `y` after a consonant becomes `ies`, a sibilant takes `es`, else `s`. */
export const plural = (w: string) => (/[^aeiou]y$/i.test(w) ? w.slice(0, -1) + "ies" : /(s|x|z|ch|sh)$/i.test(w) ? w + "es" : w + "s");

/** What a collection is called in the tree: its things' type in the plural, by the type's title or else its name in words, or else the title of the section it stands in. */
export function labelOf(m: Model, c: { label?: string; node: CollectionNode }): string {
  const t = c.node.thing as { $ref?: string; title?: string };
  const name = t.$ref?.split(/[/.]/).pop();
  const one = shape(m, c.node.thing).title ?? t.title ?? (name && words(name));
  return one ? plural(one) : (c.label ?? c.node.me?.title ?? "Items");
}

/** What the tree reads of one facet while its node is expanded: its main view, kept open. */
class FacetState {
  calls?: Calls;
  collections: CollectionItem[] = [];
  error?: unknown;
  private abort?: AbortController;
  private first?: Promise<void>;

  constructor(
    private readonly hub: Hub,
    readonly facet: string,
    private readonly changed: (n?: TreeNode) => void,
    private readonly node: () => TreeNode | undefined,
  ) {}

  /** Opens the view if it isn't open; settles when the first of its versions is read. */
  open(): Promise<void> {
    return (this.first ??= new Promise<void>((settle) => {
      const ac = (this.abort = new AbortController());
      void (async () => {
        let got = false;
        try {
          for await (const s of this.hub.views(this.facet, "", undefined, ac.signal)) {
            const f = s.calls.model.facets[this.facet];
            if (!f) throw new Error(`the hub has no facet ${this.facet}`);
            this.calls = s.calls;
            this.use(planView(s.calls.model, f, s.view).body);
            if (got) this.changed(this.node());
            got = true;
            settle();
          }
        } catch (e) {
          if (!ac.signal.aborted) {
            this.error = e;
            if (got) this.changed(this.node());
          }
        }
        settle();
      })();
    }));
  }

  /** The collections of a new version of the view: those that are there as before stay the same nodes. */
  private use(body: ViewNodeKind[]) {
    const next = collectionsOf(body);
    const model = this.calls?.model;
    const old = this.collections;
    for (const c of old) c.feed?.stop();
    this.collections = next.map((c, i) => {
      const label = model ? labelOf(model, c) : (c.label ?? c.node.me?.title ?? "Items");
      const was = old[i]?.label === label ? old[i] : undefined;
      const item: CollectionItem = was ?? { kind: "collection", id: `collection:${this.hub.url}|${this.facet}|${i}`, hub: this.hub.url, facet: this.facet, label, node: c.node, filters: {} };
      item.node = c.node;
      item.feed = undefined;
      return item;
    });
  }

  close() {
    this.abort?.abort();
    this.abort = this.first = this.calls = undefined;
    this.error = undefined;
    for (const c of this.collections) c.feed?.stop();
    this.collections = [];
  }
}

const message = (id: string, text: string, icon: string, command?: { command: string; title: string; arguments: unknown[] }): TreeNode => ({ kind: "message", id, text, icon, command });

/** What a failure of a stream or call offers: to sign in where the hub refused the caller, and else to try again, which reads it all again. */
const answer = (hub: string, signedOut: boolean) => (signedOut ? { command: "sparrow.signIn", title: "Sign In", arguments: [hub] } : { command: "sparrow.refresh", title: "Retry", arguments: [] });

/** A person's way of telling what went wrong: a failure as one line of text. */
const why = (e: unknown) => (e instanceof Problem || e instanceof Error ? e.message : String(e));

export class Outline {
  private facets = new Map<string, FacetState>();
  private nodes = new Map<string, TreeNode>();

  constructor(
    private readonly hubs: Hubs,
    private readonly changed: (n?: TreeNode) => void,
  ) {}

  /** The node of an id, made once, so the tree sees the same node each time. */
  private keep<T extends TreeNode>(id: string, make: () => T): T {
    let n = this.nodes.get(id) as T | undefined;
    if (!n) this.nodes.set(id, (n = make()));
    return n;
  }

  async roots(urls: string[]): Promise<TreeNode[]> {
    const hubs = this.hubs.sync(urls);
    for (const [id, s] of this.facets) if (!urls.some((u) => id.startsWith(`facet:${u}|`))) (s.close(), this.facets.delete(id)); // a hub that was removed
    return Promise.all(hubs.map(async (h) => ({ kind: "hub", url: h.url, state: (await h.login.current()) ? "signed in" : "anonymous" }) as TreeNode));
  }

  async children(n: TreeNode): Promise<TreeNode[]> {
    switch (n.kind) {
      case "hub": return this.facetNodes(this.hubs.at(n.url));
      case "iface": return byTitle(n.facets).map((facet) => this.keep(facetId(n.hub, facet.name), () => ({ kind: "facet", hub: n.hub, facet }) as TreeNode));
      case "facet": return this.collectionNodes(n.hub, n.facet.name);
      case "collection": return this.entryNodes(n);
      case "entry": return n.children;
      default: return [];
    }
  }

  private async facetNodes(hub: Hub): Promise<TreeNode[]> {
    try {
      const m = await hub.model();
      // The facets a person opens, those of an interface several implement under one node of it (views_facet_unlisted, facets_by_interface).
      const ifaces = interfaces(m);
      const grouped = new Set([...ifaces.values()].flat());
      const nodes: { label: string; node: TreeNode }[] = [
        ...[...ifaces].map(([name, names]) => {
          const title = ifaceTitle(m, name, names);
          return { label: title, node: { kind: "iface", hub: hub.url, name, title, facets: names.map((x) => m.facets[x]) } as TreeNode };
        }),
        ...listed(m).filter((f) => !grouped.has(f.name)).map((facet) => ({ label: facet.title, node: this.keep(facetId(hub.url, facet.name), () => ({ kind: "facet", hub: hub.url, facet }) as TreeNode) })),
      ];
      return nodes.length
        ? nodes.sort((a, b) => a.label.localeCompare(b.label)).map((x) => x.node)
        : [message(`message:${hub.url}|none`, "The hub lists no facets.", "info")];
    } catch (e) {
      if (unauthenticated(e)) return [message(`message:${hub.url}|signin`, "Sign in to list the facets", "key", { command: "sparrow.signIn", title: "Sign In", arguments: [hub.url] })];
      return [message(`message:${hub.url}|failed`, `Can't use the hub: ${why(e)}`, "warning", { command: "sparrow.refresh", title: "Retry", arguments: [] })];
    }
  }

  private stateOf(hub: string, facet: string): FacetState {
    const id = facetId(hub, facet);
    let s = this.facets.get(id);
    if (!s) this.facets.set(id, (s = new FacetState(this.hubs.at(hub), facet, this.changed, () => this.nodes.get(id))));
    return s;
  }

  private async collectionNodes(hub: string, facet: string): Promise<TreeNode[]> {
    const s = this.stateOf(hub, facet);
    await s.open();
    if (s.error !== undefined) {
      const signIn = unauthenticated(s.error);
      return [message(`message:${hub}|${facet}|failed`, signIn ? "Sign in to see this facet" : `Can't open the view: ${why(s.error)}`, signIn ? "key" : "warning", answer(hub, signIn))];
    }
    for (const c of s.collections) this.nodes.set(c.id, c);
    return s.collections.length ? s.collections : [message(`message:${hub}|${facet}|none`, "The main view holds no collections.", "info")];
  }

  private async entryNodes(c: CollectionItem): Promise<TreeNode[]> {
    const s = this.stateOf(c.hub, c.facet);
    if (!c.feed) {
      if (!s.calls) return [];
      c.feed = new CollectionFeed(s.calls, c.node, () => this.changed(c), c.filters);
      const first = c.feed.load();
      if (!c.node.stream) await first;
    }
    const f = c.feed;
    if (f.missing.length) return [message(c.id + "|filters", `Set ${f.missing.map((e) => e.label).join(", ")} to list`, "filter", { command: "sparrow.collection.filter", title: "Set Filters", arguments: [c] })];
    switch (f.status.state) {
      case "error": {
        const p = f.status.error;
        return [message(c.id + "|failed", p ? `${p.title}: ${p.detail}` : "Failed", p?.signIn ? "key" : "warning", answer(c.hub, !!p?.signIn))];
      }
      case "loading": return [message(c.id + "|loading", "Loading…", "loading~spin")];
    }
    if (!f.entries.length) return [message(c.id + "|empty", c.node.empty ?? "Nothing here yet.", "info")];
    const entry = (e: (typeof f.entries)[number], i: number, children: EntryItem[] = []): EntryItem => ({ kind: "entry", id: `${c.id}|${e.key ?? i}`, collection: c, entry: e, children });
    const items =
      c.node.layout === "tree"
        ? (() => {
            const rec = (t: ReturnType<typeof nest>[number], i: number): EntryItem => entry(t.entry, i, t.children.map(rec));
            return nest(f.entries).map(rec);
          })()
        : (c.node.layout === "timeline" ? along(f.entries) : f.entries).map((e, i) => entry(e, i));
    return f.next !== undefined ? [...items, { kind: "more", collection: c }] : items;
  }

  /** The command environment of a collection's things. */
  envOf(c: CollectionItem, host: Host, changed: (hub: string, facet: string) => void): CommandEnv | undefined {
    const calls = this.facets.get(facetId(c.hub, c.facet))?.calls;
    return calls && { hub: c.hub, facet: c.facet, calls, host, changed: () => changed(c.hub, c.facet), main: (f) => mainView(this.hubs.at(c.hub), f) };
  }

  /** A collection's filters set to what a person chose, kept while the session lasts; it reads again. */
  filter(c: CollectionItem, values: Record<string, unknown>) {
    c.filters = values;
    if (c.feed) void c.feed.filter(values);
    else this.changed(c);
  }

  /** A node folded: what it reads is let go, and read again if it's expanded again. */
  collapsed(n: TreeNode) {
    if (n.kind === "collection") {
      n.feed?.stop();
      n.feed = undefined;
      this.changed(n);
    } else if (n.kind === "facet") {
      this.facets.get(facetId(n.hub, n.facet.name))?.close();
      this.changed(n);
    } else if (n.kind === "hub") {
      for (const [id, s] of this.facets) if (id.startsWith(`facet:${n.url}|`)) s.close();
    }
  }

  /** The collections of a facet that are open read again, after a command changed what they hold. */
  reload(hub: string, facet: string) {
    for (const c of this.facets.get(facetId(hub, facet))?.collections ?? []) void c.feed?.load(false);
  }

  /** Reads everything again, as `Sparrow: Refresh` does. */
  reset() {
    for (const s of this.facets.values()) s.close();
    this.facets.clear();
    this.nodes.clear();
  }

  dispose() {
    this.reset();
  }
}
