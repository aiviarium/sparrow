// The tree's children, with no VS Code in it: the hubs, each holding its merged navigation, the facets it lists and,
// in a window that belongs to a workspace, that workspace's own places (sparrow.heron.tools.vscode.hub_tree,
// hub_entries, hub_facets_node, hub_live, hub_workspace_scope). What a node reads (the navigation, the things of a
// collection node, the badges) is read while its node is expanded and let go when it folds.
import { children, collectionOf, grouped, isWorkspace, parseLocation, place as placed, scope, titleOf, walk, type NavNode } from "../../../../../go/cmd/sparrow/shell/nav.js";
import { ifaceTitle, interfaces, listed, type Entry } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { CommandEnv, Host } from "./commands";
import { mainView } from "./feed";
import { unauthenticated, type Hubs } from "./hub";
import { byTitle, idOf as nodeId, type MoreNode, type PlaceNode, type TreeNode } from "./items";
import { hereOf, idOf, isThing, locationOf, nodeHere, PAGE, rootsOf, thingHere, type Here, type Navigators, type Snapshot } from "./navigator";
import { Problem } from "./transport";
import type { WindowContext } from "./windows";

/** A person's way of telling what went wrong: a failure as one line of text. */
const why = (e: unknown) => (e instanceof Problem || e instanceof Error ? e.message : String(e));

/** What a failure of a stream or call offers: to sign in where the hub refused the caller, and else to try again, which reads it all again. */
const answer = (hub: string, signedOut: boolean) => (signedOut ? { command: "sparrow.signIn", title: "Sign In", arguments: [hub] } : { command: "sparrow.refresh", title: "Retry", arguments: [] });

const message = (id: string, icon: string, command: { command: string; title: string; arguments: unknown[] }, tooltip?: string): TreeNode => ({ kind: "message", id, icon, command, tooltip });
const signIn = (hub: string) => message(`message:${hub}|signin`, "sign-in", answer(hub, true));

export class Outline {
  private readonly nodes = new Map<string, TreeNode>();
  /** The navigations held open for the hubs and windows the tree shows, by hub. */
  private readonly held = new Map<string, () => void>();
  private readonly off: () => void;

  constructor(
    private readonly navs: Navigators,
    private readonly hubs: Hubs,
    private readonly changed: (n?: TreeNode) => void,
  ) {
    // A hub's places changed, or the things or badge of one: the node that shows them reads again.
    this.off = navs.listen((hub, id) => this.changed(id === undefined ? this.nodes.get("hub:" + hub) : this.nodes.get(id)));
  }

  /** The node of an id, kept so the tree sees the same one each time, with what it holds as it is now. */
  private keep<T extends TreeNode>(n: T): T {
    const id = nodeId(n);
    const was = this.nodes.get(id);
    if (was?.kind === n.kind) return Object.assign(was, n) as T;
    this.nodes.set(id, n);
    return n;
  }

  private hold(url: string) {
    if (!this.held.has(url)) this.held.set(url, this.navs.of(url).attach());
  }

  private release(url: string) {
    this.held.get(url)?.();
    this.held.delete(url);
  }

  /** The hubs, or in a window of a workspace that workspace's own places, with its title for the tree to show. */
  async roots(urls: string[], window?: WindowContext, titled?: (title?: string) => void): Promise<TreeNode[]> {
    const hubs = this.hubs.sync(urls);
    this.navs.sync(urls);
    for (const url of [...this.held.keys()]) if (!urls.includes(url)) this.release(url);
    const scoped = window?.at && urls.includes(window.hub) ? await this.scoped(window) : undefined;
    titled?.(scoped?.title);
    return scoped?.nodes ?? Promise.all(hubs.map(async (h) => this.keep({ kind: "hub", url: h.url, state: (await h.login.current()) ? "signed in" : "anonymous" })));
  }

  /** The places of the workspace a window belongs to, where its place is one (workspace_scope). */
  private async scoped(w: WindowContext): Promise<{ title: string; nodes: TreeNode[] } | undefined> {
    this.hold(w.hub);
    let s: Snapshot;
    try {
      s = await this.navs.of(w.hub).snapshot();
    } catch (e) {
      return { title: w.title ?? w.hub, nodes: [this.failure(w.hub, e)] };
    }
    const chain = walk(s.m, s.nav, parseLocation(w.at).places);
    const at = scope(s.m, s.nav, chain).at;
    if (at < 0) {
      this.release(w.hub);
      return undefined;
    }
    const c = chain[at];
    return { title: w.title ?? (c.thing ? String(c.key) : titleOf(s.m, c.node)), nodes: this.under(w.hub, s, hereOf(chain, at)) };
  }

  async children(n: TreeNode): Promise<TreeNode[]> {
    switch (n.kind) {
      case "hub": return this.hubNodes(n.url);
      case "heading": return n.children;
      case "facets": return this.facetNodes(n.hub);
      case "iface": return byTitle(n.facets).map((facet) => this.keep({ kind: "facet", hub: n.hub, facet }));
      case "place": return this.placeNodes(n);
      default: return [];
    }
  }

  private failure(hub: string, e: unknown): TreeNode {
    return unauthenticated(e)
      ? signIn(hub)
      : message(`message:${hub}|failed`, "warning", answer(hub, false), why(e));
  }

  private async hubNodes(url: string): Promise<TreeNode[]> {
    this.hold(url);
    try {
      const [snapshot, offer] = await Promise.all([this.navs.of(url).snapshot(), this.hubs.at(url).offersSignIn()]);
      return [...(offer ? [signIn(url)] : []), ...this.under(url, snapshot), this.keep({ kind: "facets", hub: url })];
    } catch (e) {
      const usable = !unauthenticated(e) && (await this.hubs.at(url).model().then(() => true, () => false));
      return [this.failure(url, e), ...(usable ? [this.keep({ kind: "facets" as const, hub: url })] : [])];
    }
  }

  /** The facets a person may open, those of an interface several implement under one node of it (views_facet_unlisted, facets_by_interface). */
  private async facetNodes(url: string): Promise<TreeNode[]> {
    try {
      const m = await this.hubs.at(url).model();
      const ifaces = interfaces(m);
      const grouped = new Set([...ifaces.values()].flat());
      const nodes: { label: string; node: TreeNode }[] = [
        ...[...ifaces].map(([name, names]) => {
          const title = ifaceTitle(m, name, names);
          return { label: title, node: this.keep({ kind: "iface", hub: url, name, title, facets: names.map((x) => m.facets[x]) }) };
        }),
        ...listed(m).filter((f) => !grouped.has(f.name)).map((facet) => ({ label: facet.title, node: this.keep({ kind: "facet" as const, hub: url, facet }) })),
      ];
      return nodes.sort((a, b) => a.label.localeCompare(b.label)).map((x) => x.node);
    } catch (e) {
      return [this.failure(url, e)];
    }
  }

  /** The place of a node under another, as the tree shows it. */
  private placeItem(hub: string, s: Snapshot, parent: Here | undefined, n: NavNode): PlaceNode {
    const here = nodeHere(s.m, parent, n);
    const c = n.collection && collectionOf(s.m, n, here.held);
    return this.keep({
      kind: "place", id: idOf(hub, here.steps), hub, at: locationOf(here.steps), title: titleOf(s.m, n), facetTitle: s.m.facets[n.facet]?.title, here, summary: n.summary,
      workspace: isWorkspace(s.m, s.nav, n, false), adds: !!c && c.t === "collection" && (c.add?.t === "form" || c.add?.t === "action"), roots: rootsOf(s.m, here),
      expandable: n.kind === "collection" || n.kind === "set" || children(s.m, s.nav, n).length > 0, badge: this.navs.of(hub).badge(s, here),
    });
  }

  /** Before a project is chosen, Resources shows the hubs' own navigation.
   * Keep the places shared with Hubs, including their live badges and paging. */
  management(hubs: ReadonlyMap<string, Snapshot>): TreeNode[] {
    const rows: TreeNode[] = [];
    for (const [hub, s] of hubs) {
      const children = this.under(hub, s, undefined, true);
      if (!children.length) continue;
      if (hubs.size === 1) return children;
      rows.push(this.keep({ kind: "heading", id: "resources:" + hub, label: hub.replace(/^https?:\/\//, ""), children }));
    }
    return rows;
  }

  /** The nodes under a place or at the root, in the order and under the headings the purposes and groups give (purposes, node_tree). */
  private under(hub: string, s: Snapshot, here?: Here, management = false): TreeNode[] {
    const nodes = management ? s.nav.roots.filter((n) => n.destination !== "project") : children(s.m, s.nav, here?.node, here ? isThing(here) : false);
    const item = (n: NavNode) => this.placeItem(hub, s, here, n);
    const heading = (label: string, ns: NavNode[]): TreeNode => this.keep({ kind: "heading", id: `${here ? idOf(hub, here.steps) : hub + (management ? "|resources" : "|")}#${label}`, label, children: ns.map(item) });
    const sections = (ns: NavNode[]) => grouped(ns).flatMap((g): TreeNode[] => (g.group ? [heading(g.group, g.nodes)] : g.nodes.map(item)));
    if (!here) {
      const p = placed(nodes, true);
      return [...sections(p.main), ...(p.aside.length ? [heading("Settings", p.aside)] : [])];
    }
    if (!nodes.some((n) => n.purpose === "browse")) return sections(nodes);
    const p = placed(nodes, false);
    const [settings, operate] = [p.aside.filter((n) => n.purpose === "configure"), p.aside.filter((n) => n.purpose !== "configure")];
    return [...(p.home ? [item(p.home)] : []), ...sections(p.main), ...(operate.length ? [heading("Operate", operate)] : []), ...(settings.length ? [heading("Settings", settings)] : [])];
  }

  private async placeNodes(p: PlaceNode): Promise<TreeNode[]> {
    const nav = this.navs.of(p.hub);
    let s: Snapshot;
    try {
      s = await nav.snapshot();
    } catch (e) {
      return [this.failure(p.hub, e)];
    }
    const nodes = this.under(p.hub, s, p.here);
    const kind = p.here.node.kind;
    return isThing(p.here) || (kind !== "collection" && kind !== "set") ? nodes : [...nodes, ...(await this.thingNodes(p, s))];
  }

  /** The things of a collection node, the first of them, read when the node is first expanded. */
  private async thingNodes(p: PlaceNode, s: Snapshot): Promise<TreeNode[]> {
    const t = this.navs.of(p.hub).things(s, p.here);
    if ("note" in t) return [message(p.id + "|note", "warning", answer(p.hub, false), t.note)];
    await t.open();
    const f = t.feed;
    if (f.missing.length) return [message(p.id + "|filters", "filter", { command: "sparrow.place.open", title: "Set filters…", arguments: [p] }, f.missing.map((e) => e.label).join(", "))];
    if (f.status.state === "error") {
      const e = f.status.error;
      return [message(p.id + "|failed", e?.signIn ? "key" : "warning", answer(p.hub, !!e?.signIn), e && `${e.title}: ${e.detail}`)];
    }
    const thing = (e: Entry): PlaceNode => {
      const here = thingHere(p.here, e);
      return this.keep({
        kind: "place", id: idOf(p.hub, here.steps), hub: p.hub, at: locationOf(here.steps), title: e.title, facetTitle: p.facetTitle, here, summary: e.summary,
        workspace: isWorkspace(s.m, s.nav, here.node, true), adds: false, roots: rootsOf(s.m, here), expandable: children(s.m, s.nav, here.node, true).length > 0,
      });
    };
    const more = (mode: "show" | "load"): TreeNode => this.keep({ kind: "more", id: `${p.id}|${mode}`, of: p, mode });
    return [...f.entries.slice(0, t.shown).map(thing), ...(f.entries.length > t.shown ? [more("show")] : f.next !== undefined ? [more("load")] : [])];
  }

  /** The item of a node, with the badge as it is read now. */
  item(n: TreeNode) {
    if (n.kind === "place") n.badge = this.navs.of(n.hub).badgeValue(n.id);
    return n;
  }

  /** The command environment of a thing of a collection node. */
  envOf(p: PlaceNode, host: Host, changed: (hub: string, facet: string) => void): CommandEnv | undefined {
    const nav = this.navs.of(p.hub);
    const calls = nav.current?.calls;
    const facet = p.here.node.facet;
    if (p.here.thing && !nav.thingsOf(p.here)?.feed.entries.includes(p.here.thing)) return;
    // Undo still belongs to this caller when a successful command removed the row.
    const current = () => nav.current?.calls === calls && nav.current?.nav.byKey.get(p.here.node.key) === p.here.node;
    return calls && current() ? { hub: p.hub, facet, calls, host, current, changed: () => changed(p.hub, facet), main: (f) => mainView(this.hubs.at(p.hub), f) } : undefined;
  }

  /** `Show more…`: 25 more of the things already read. `Load more…`: the hub's next page. */
  async more(n: MoreNode) {
    const t = this.navs.of(n.of.hub).thingsOf(n.of.here);
    if (!t) return;
    if (n.mode === "load") return t.feed.more();
    t.shown += PAGE;
    this.changed(this.nodes.get(n.of.id));
  }

  /** A node folded: what it reads is let go, and read again if it's expanded again. */
  collapsed(n: TreeNode) {
    if (n.kind === "hub") this.release(n.url);
    else if (n.kind === "place") this.navs.of(n.hub).stopUnder(n.id);
    else return;
    this.changed(n);
  }

  /** The things of a facet's collections read again, after a command changed what the facet keeps. */
  reload(hub: string, facet: string) {
    this.navs.of(hub).reload(facet);
  }

  /** Reads everything again, as `Sparrow: Refresh` does. */
  reset() {
    for (const url of [...this.held.keys()]) this.release(url);
    this.nodes.clear();
    this.navs.reset();
  }

  dispose() {
    this.off();
    this.reset();
  }
}
