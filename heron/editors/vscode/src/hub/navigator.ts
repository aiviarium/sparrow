// The navigation of the hubs as the editor reads it (sparrow.heron.tools.vscode.hub_tree, hub_live, hub_go_to): each
// hub's views facet `navigation`, kept open while something shows it; the things of its collection nodes and the badges
// of its nodes, read while they're shown; what choosing a place opens; the trail of a location; and the places `Go to…`
// finds. The tree, `Go to…` and the editors ask it; it holds no VS Code, so the tests ask it the same.
import {
  badgeCall, badgeOf, children, collectionOf, formatLocation, heldUnder, index, isWorkspace, opens, parseLocation, scope, siblingPlaces, titleOf, viewKey, walk,
  type ChainEntry, type NavNode, type NavNodeJson, type Navigation as Index,
} from "../../../../../go/cmd/sparrow/shell/nav.js";
import { listed, lostAccess, namedFacet, navigationRoute, valueAt, type Entry, type Model, type SourceJson, type Typed, type ViewJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import { CollectionFeed, Run } from "./feed";
import { FILES } from "./files";
import type { Calls, Hub, Hubs } from "./hub";
import { codicon } from "./icons";
import { Problem } from "./transport";
import { LocationError, type Step } from "./links";
import type { Place, Places, Root } from "./places";
import type { Crumb, OpenTarget, Trails } from "./target";

/** How many things of a collection node the tree shows at first, and then more by each `Show more…`. */
export const PAGE = 25;

/** The navigation a hub gave, with its model and the calls made against it. */
export interface Snapshot {
  m: Model;
  nav: Index;
  calls: Calls;
}

/** A place of the navigation: a node, or a thing of a collection node, with where it stands. */
export interface Here {
  /** The location down to it: the node's step, with the thing's key for a thing. */
  steps: Step[];
  node: NavNode;
  /** The thing's entry, where the place is a thing of the collection node and it has been read. */
  thing?: Entry;
  /** The thing at hand of the node: the key of the thing it stands under. */
  held?: Typed;
}

/** What a badge draws beside its node. */
export interface BadgeValue {
  text: string;
  tone: string;
}

const stepOf = (n: NavNode, key?: unknown): Step => ({ facet: n.facet, node: n.id, ...(key === undefined ? {} : { key }) });

/** A location's text. */
export const locationOf = (steps: Step[]): string => formatLocation({ places: steps });

/** The id of a place among all hubs'. A place's descendants' ids start with its own and a `/`. */
export const idOf = (hub: string, steps: Step[]): string => `${hub}|${locationOf(steps)}`;

/** Whether a place is a thing of its collection node. */
export const isThing = (h: Here): boolean => h.steps.at(-1)?.key !== undefined;

/** The thing at hand of the nodes under a place. */
export const under = (m: Model, h: Here): Typed | undefined => heldUnder(m, { facet: h.node.facet, node: h.node, thing: isThing(h), key: h.steps.at(-1)?.key, siblings: [], held: h.held });

/** The place of a node under another (or at the root). */
export const nodeHere = (m: Model, parent: Here | undefined, n: NavNode): Here => ({ steps: [...(parent?.steps ?? []), stepOf(n)], node: n, held: parent && under(m, parent) });

/** The place of a thing of the collection node a place is. */
export const thingHere = (h: Here, e: Entry): Here => ({ steps: [...h.steps.slice(0, -1), stepOf(h.node, e.id)], node: h.node, thing: e, held: h.held });

/** The place a chain's entry is, with its thing where it is one. */
export const hereOf = (chain: ChainEntry[], i: number, thing?: Entry): Here => ({
  steps: chain.slice(0, i + 1).map((c) => stepOf(c.node, c.thing ? c.key : undefined)),
  node: chain[i].node,
  held: chain[i].held,
  ...(thing ? { thing } : {}),
});

/** The place a thing's collection node is: the thing's own place without its key. */
export const collectionHere = (h: Here): Here => ({ ...h, steps: [...h.steps.slice(0, -1), stepOf(h.node)], thing: undefined });

/** The facets as pages, where the hub gives no navigation of its own. */
const asPages = (m: Model): NavNodeJson[] =>
  listed(m).map((f) => ({ id: "main", facet: f.name, kind: "page", title: f.title, icon: f.icon, open: {}, keywords: [f.name], ...(f.iface === FILES ? { files: [{}] } : {}) }));

/** A source of a file root that's a literal text, or reads the thing at hand. */
const textOf = (m: Model, src: SourceJson, at?: Typed): string | undefined => {
  if ("value" in src && "text" in src.value) return src.value.text;
  if ("item" in src && at) {
    const v = valueAt(m, at.schema, at.value, src.item);
    if (typeof v === "string") return v;
  }
  return undefined;
};

/** The folders of files a place names, its `files` with the facet and the path they read; none where it names none. */
export function rootsOf(m: Model, h: Here): Root[] | undefined {
  const files = h.node.files;
  if (!files?.length) return undefined;
  const at = isThing(h) ? h.thing?.thing : h.held;
  const out: Root[] = [];
  for (const r of files) {
    const text = r.facet === undefined ? undefined : textOf(m, r.facet, at);
    const facet = r.facet === undefined ? h.node.facet : text === undefined ? undefined : namedFacet(m, m.facets[h.node.facet], text);
    const path = r.path === undefined ? "/" : textOf(m, r.path, at);
    if (facet && path?.startsWith("/")) out.push({ facet, path, ...(r.label ? { label: r.label } : {}) });
  }
  return out.length ? out : undefined;
}

/** The things of one collection node at hand, read while it's shown: the collection's feed, and how many of them the tree shows. */
export class Things {
  shown = PAGE;
  private started?: Promise<void>;

  constructor(
    readonly feed: CollectionFeed,
    /** The facet that lists them. */
    readonly facet: string,
  ) {}

  /** Reads the collection, for the first time or again after it was let go; a stream's items come as they do. */
  open(): Promise<void> {
    this.started ??= this.feed.load(this.feed.entries.length === 0);
    return this.feed.node.stream ? Promise.resolve() : this.started;
  }

  stop() {
    this.feed.stop();
    this.started = undefined;
  }
}

export interface NavigatorDeps {
  /** What changed: a place's id, or everything of the hub. */
  changed(id?: string): void;
  recheck?(hub: string): void;
  /** Opens a view in an editor. */
  open(to: OpenTarget): Promise<unknown>;
  /** A place the person opened. */
  opened?(hub: string, at: string): void;
}

/** The navigation of one hub. */
export class Navigator {
  private snap?: Snapshot;
  private sig?: string;
  private error?: unknown;
  private holders = 0;
  private ac?: AbortController;
  private first: Promise<void> = Promise.resolve();
  private readonly feeds = new Map<string, Things>();
  private readonly badges = new Map<string, { run?: Run; value?: BadgeValue }>();

  constructor(
    readonly hub: Hub,
    private readonly d: NavigatorDeps,
  ) {}

  get url() {
    return this.hub.url;
  }

  /** Keeps the navigation open, and what it's read of its things, until the returned function is called. */
  attach(): () => void {
    if (this.holders++ === 0) this.start();
    let held = true;
    return () => {
      if (!held) return;
      held = false;
      if (--this.holders === 0) this.stop();
    };
  }

  private start() {
    const ac = (this.ac = new AbortController());
    this.error = undefined;
    this.first = new Promise<void>((settle) => void this.run(ac.signal, settle));
  }

  private async run(signal: AbortSignal, settle: () => void) {
    let got = false;
    try {
      let m = await this.hub.model();
      if (signal.aborted) return settle();
      const route = navigationRoute(m);
      if (!route) {
        this.use(m, asPages(m));
        return settle();
      }
      for await (const u of (await this.hub.callsOf(m).call(route, {}, signal, true)) as AsyncIterable<{ nodes?: NavNodeJson[] }>) {
        if (got) {
          this.hub.reload();
          m = await this.hub.model();
        }
        if (signal.aborted) break;
        got = true;
        this.use(m, u.nodes ?? []);
        settle();
      }
    } catch (e) {
      if (!signal.aborted) {
        this.error = e;
        if (e instanceof Problem && lostAccess(e.problem)) {
          this.forget();
          this.snap = this.sig = undefined;
          this.hub.reload();
          this.d.recheck?.(this.url);
        }
        if (got) this.d.changed();
      }
    }
    settle();
  }

  /** Takes a navigation the hub said; the same one again, as a stream that opened again says it, changes nothing. */
  private use(m: Model, nodes: NavNodeJson[]) {
    m.viewTitles ??= this.snap?.m.viewTitles ?? new Map();
    const sig = JSON.stringify([nodes, m]);
    this.error = undefined;
    if (sig === this.sig) return;
    const had = !!this.snap;
    this.sig = sig;
    this.forget();
    const snap = (this.snap = { m, nav: index(nodes.filter((n) => m.facets[n.facet])), calls: this.hub.callsOf(m) });
    this.name(snap);
    if (had) {
      this.d.changed();
      this.d.recheck?.(this.url);
    }
  }

  /** A node that names no title is titled by the view it opens (node_titles): read once, and drawn again where it gives one. */
  private name(s: Snapshot) {
    const titles = s.m.viewTitles!;
    for (const n of s.nav.all) {
      const k = viewKey(n);
      if (n.title || !k || titles.has(k)) continue;
      titles.set(k, undefined);
      const facet = typeof n.open?.facet === "string" ? n.open.facet : n.facet;
      void this.viewTitle(facet, n.open?.view ?? "").then((t) => {
        if (!t || this.snap !== s) return;
        titles.set(k, t);
        this.d.changed();
      });
    }
  }

  private async viewTitle(facet: string, view: string): Promise<string | undefined> {
    const ac = new AbortController();
    try {
      for await (const s of this.hub.views(facet, view, undefined, ac.signal)) return s.view.title;
    } catch {
      /* the node keeps the title its facet gives */
    } finally {
      ac.abort();
    }
    return undefined;
  }

  /** Lets go of what the places read: their things and badges. */
  private forget() {
    for (const t of this.feeds.values()) t.stop();
    this.feeds.clear();
    for (const b of this.badges.values()) b.run?.stop();
    this.badges.clear();
  }

  private stop() {
    this.ac?.abort();
    this.ac = undefined;
    for (const t of this.feeds.values()) t.stop();
    for (const b of this.badges.values()) b.run?.stop();
    this.badges.clear();
  }

  /** The place of an id and the places under it stop reading: they were folded. */
  stopUnder(id: string) {
    const inside = (k: string) => k === id || k.startsWith(id + "/");
    for (const [k, t] of this.feeds) if (inside(k)) t.stop();
    for (const [k, b] of this.badges) {
      if (!inside(k)) continue;
      b.run?.stop();
      this.badges.delete(k);
    }
  }

  /**
   * The navigation: the live one while something holds it open; else the one read before, or, where there's none or `fresh`
   * asks, one read now and let go. It fails with what the hub answered.
   */
  async snapshot(fresh = false): Promise<Snapshot> {
    if (!this.holders && (fresh || !this.snap || this.error)) {
      const release = this.attach();
      try {
        await this.first;
      } finally {
        release();
      }
    } else await this.first;
    if (this.error || !this.snap) throw this.error ?? new Error("the navigation was closed");
    return this.snap;
  }

  /** Reads everything again, as `Sparrow: Refresh` asks. */
  reset() {
    this.ac?.abort();
    this.forget();
    this.snap = this.sig = this.error = undefined;
    if (this.holders) this.start();
  }

  dispose() {
    this.holders = 0;
    this.stop();
    this.forget();
  }

  // -- Things and badges.

  /** The things of a collection node at hand, as they are read so far; a note where it doesn't resolve. */
  things(s: Snapshot, here: Here): Things | { note: string } {
    const id = idOf(this.url, collectionHere(here).steps);
    let t = this.feeds.get(id);
    if (!t) {
      const c = collectionOf(s.m, here.node, here.held);
      if (c?.t !== "collection") return { note: c?.t === "note" ? c.text : "the node's things don't resolve" };
      t = new Things(new CollectionFeed(s.calls, c, () => this.d.changed(id)), here.node.facet);
      this.feeds.set(id, t);
    }
    return t;
  }

  /** The things of a collection node as they are read so far; none where it hasn't been read. */
  thingsOf(here: Here): Things | undefined {
    return this.feeds.get(idOf(this.url, collectionHere(here).steps));
  }

  /** The things read so far of a collection node. */
  read(here: Here): Entry[] {
    return this.thingsOf(here)?.feed.entries ?? [];
  }

  /** The navigation as it is now, where it has been read. */
  get current(): Snapshot | undefined {
    return this.snap;
  }

  /** What the badge of the place of an id draws, as it was last read. */
  badgeValue(id: string): BadgeValue | undefined {
    return this.badges.get(id)?.value;
  }

  /** The thing of a key of a collection node, read where it isn't, page by page. */
  async thing(s: Snapshot, here: Here, key: unknown): Promise<Entry | undefined> {
    const t = this.things(s, here);
    if ("note" in t) return undefined;
    await t.open();
    const want = JSON.stringify(key);
    for (let pages = 0; ; pages++) {
      const e = t.feed.entries.find((x) => x.key === want);
      if (e || pages >= 50 || t.feed.next === undefined || t.feed.node.stream) return e;
      await t.feed.more();
    }
  }

  /** What a node's badge draws, once its call has answered: made when the node is first shown, kept up to date where it's a stream. */
  badge(s: Snapshot, here: Here): BadgeValue | undefined {
    if (!here.node.badge) return undefined;
    const id = idOf(this.url, here.steps);
    let b = this.badges.get(id);
    if (!b) {
      const entry: { run?: Run; value?: BadgeValue } = (b = {});
      this.badges.set(id, entry);
      const call = badgeCall(s.m, here.node, here.held);
      if (call && "me" in call) {
        entry.run = new Run(s.calls, s.m.facets[here.node.facet], () => undefined, () => {
          entry.value = undefined;
          this.d.changed(id);
        });
        void entry.run.go(call.me, call.input, (x) => {
          entry.value = badgeOf(s.m, call, x);
          this.d.changed(id);
        }, true);
      }
    }
    return b.value;
  }

  /** The things of the collections of a facet read again, after a command changed what it keeps. */
  reload(facet: string) {
    for (const t of this.feeds.values()) if (t.facet === facet) void t.feed.load(false);
  }

  // -- Opening.

  /** What choosing a place opens, or why it opens nothing. */
  target(s: Snapshot, h: Here): OpenTarget | { note: string } {
    const o = opens(s.m, s.nav, h.node, h.thing ? { thing: h.thing.thing.value, held: h.held } : { held: h.held });
    if (o.note !== undefined) return { note: o.note };
    const parent = h.node.in;
    const area = h.node.kind === "area" ? h.node : h.node.purpose === "home" && parent
      ? s.nav.byKey.get(`${parent.facet ?? h.node.facet}:${parent.node}`) : undefined;
    const base = {
      ...(area?.kind === "area" ? { area: titleOf(s.m, area) } : {}),
      hub: this.url,
      places: h.steps,
      title: h.thing?.title ?? titleOf(s.m, h.node),
      ...(h.thing ? { itemTitle: h.thing.title } : {}),
      ...(h.node.opens ? { opens: h.node.opens } : {}),
    };
    if (o.link) {
      const i = o.link.input;
      return { ...base, facet: o.facet, view: o.link.view, ...(i ? { input: i.type === undefined ? { value: i.value } : { type: i.type, value: i.value } } : {}) };
    }
    return { ...base, facet: o.facet, view: "", built: { id: locationOf(h.steps), view: o.view as ViewJson, ...(o.item ? { item: o.item } : {}) } };
  }

  /** Opens a place in an editor. */
  async open(h: Here, state?: OpenTarget["state"], mode?: OpenTarget["opens"]): Promise<void> {
    const s = await this.snapshot();
    if (s.nav.byKey.get(h.node.key) !== h.node) return;
    const t = this.target(s, h);
    if ("note" in t) throw new Error(t.note);
    if (mode) t.opens = mode;
    await this.d.open(state ? { ...t, state } : t);
    this.d.opened?.(this.url, formatLocation({ places: h.steps, state }));
  }

  /** Opens the place a location text names, as a link to it does: a view it names, else the last place's own. */
  async openAt(at: string): Promise<void> {
    const loc = parseLocation(at);
    if (loc.bad !== undefined) throw new LocationError(loc.bad);
    const s = await this.snapshot();
    const chain = walk(s.m, s.nav, loc.places);
    const state = Object.keys(loc.state).length ? loc.state : undefined;
    const first = loc.places[0];
    if (!chain.length && !loc.view && loc.places.length === 1 && first.node === "main" && first.key === undefined && s.m.facets[first.facet]) {
      await this.d.open({ hub: this.url, facet: first.facet, view: "", ...(state ? { state } : {}) });
      this.d.opened?.(this.url, at);
      return;
    }
    if (loc.view) {
      const { facet, name, input } = loc.view;
      const places = chain.map((c) => stepOf(c.node, c.thing ? c.key : undefined));
      await this.d.open({ hub: this.url, facet, view: name, ...(input !== undefined ? { input: { value: input } } : {}), places, ...(state ? { state } : {}) });
      return void this.d.opened?.(this.url, at);
    }
    await this.open(await this.resolve(s, chain, loc.places.length), state);
  }

  /** A built page must get its node and its thing from the new navigation. */
  async rebuilt(at: string): Promise<OpenTarget> {
    const s = await this.snapshot();
    const { places } = parseLocation(at);
    const h = await this.resolve(s, walk(s.m, s.nav, places), places.length);
    const to = this.target(s, h);
    if ("note" in to) throw new Error(to.note);
    return to;
  }

  private async resolve(s: Snapshot, chain: ChainEntry[], length: number): Promise<Here> {
    if (!chain.length || chain.length < length) throw new Error("the hub's navigation no longer has this place");
    const i = chain.length - 1;
    const c = chain[i];
    let thing: Entry | undefined;
    if (c.thing) {
      thing = await this.thing(s, hereOf(chain, i), c.key);
      if (!thing) throw new Error(`the hub has no thing ${JSON.stringify(c.key)} in ${titleOf(s.m, c.node)}`);
    }
    if (this.snap !== s) throw new Error("the hub's navigation changed");
    return hereOf(chain, i, thing);
  }

  // -- Where a person is.

  /** The trail of a location: a crumb for each place, with the places beside it to switch to. */
  async trail(steps: Step[]): Promise<Crumb[]> {
    const s = await this.snapshot();
    const chain = walk(s.m, s.nav, steps);
    if (!steps.length || chain.length < steps.length) return [];
    const out: Crumb[] = [];
    for (let i = 0; i < chain.length; i++) {
      const c = chain[i];
      const before = steps.slice(0, i);
      const icon = codicon(c.node.icon);
      if (c.thing) {
        const here = hereOf(chain, i);
        const e = await this.thing(s, here, c.key);
        const entries = this.read(here);
        const project = c.node.destination === "project";
        const siblings = project
          ? siblingPlaces(s.m, c, entries).map(({ label, place }) => ({ title: label, icon, at: locationOf([...before, place]) }))
          : entries.map((x) => ({ title: x.title, icon, at: locationOf([...before, stepOf(c.node, x.id)]) }));
        const title = e?.title ?? (typeof c.key === "string" ? c.key : JSON.stringify(c.key));
        out.push({ title, icon, at: locationOf(steps.slice(0, i + 1)), siblings, ...(project ? { project } : {}) });
      } else {
        const siblings = c.siblings.map((n) => ({ title: titleOf(s.m, n), icon: codicon(n.icon), at: locationOf([...before, stepOf(n)]) }));
        out.push({ title: titleOf(s.m, c.node), icon, at: locationOf(steps.slice(0, i + 1)), siblings });
      }
    }
    return out;
  }

  /** A place as `Go to…` and the windows know it. */
  placeOf(s: Snapshot, h: Here, parents: string[]): Place {
    const roots = rootsOf(s.m, h);
    return {
      hub: this.url,
      at: locationOf(h.steps),
      title: h.thing?.title ?? titleOf(s.m, h.node),
      facetTitle: s.m.facets[h.node.facet]?.title,
      ...(h.node.keywords?.length && !h.thing ? { keywords: h.node.keywords } : {}),
      ...(h.node.icon ? { icon: h.node.icon } : {}),
      ...(parents.length ? { parents } : {}),
      ...(roots ? { roots } : {}),
    };
  }

  /** Every place of the navigation that stands without a thing, and the things read so far with the nodes under them. */
  async places(): Promise<Place[]> {
    const s = await this.snapshot(true);
    const out: Place[] = [];
    const visit = (h: Here, parents: string[], depth: number) => {
      const p = this.placeOf(s, h, parents);
      out.push(p);
      if (depth > 12) return;
      const next = [...parents, p.title];
      for (const n of children(s.m, s.nav, h.node, isThing(h))) visit(nodeHere(s.m, h, n), next, depth + 1);
      if (!isThing(h)) for (const e of this.read(h)) visit(thingHere(h, e), next, depth + 1);
    };
    for (const n of s.nav.roots) visit(nodeHere(s.m, undefined, n), [], 0);
    return out;
  }

  /** The workspaces beside the one a location is in (workspace_scope): the other things of its collection, or the sibling nodes that are workspaces. */
  async workspaces(at: string): Promise<Place[]> {
    const s = await this.snapshot();
    const chain = walk(s.m, s.nav, parseLocation(at).places);
    const i = scope(s.m, s.nav, chain).at;
    if (i < 0) return [];
    const c = chain[i];
    const before = chain.slice(0, i);
    const parent = before.length ? hereOf(chain, i - 1) : undefined;
    if (c.thing) {
      const h = hereOf(chain, i);
      await this.thing(s, h, c.key);
      return this.read(h).map((e) => this.placeOf(s, thingHere(h, e), []));
    }
    return c.siblings.filter((n) => isWorkspace(s.m, s.nav, n, false)).map((n) => this.placeOf(s, nodeHere(s.m, parent, n), []));
  }
}

/** The navigations of the hubs a person keeps: what `Go to…` lists and links open, and what the editors ask for their trails. */
export class Navigators implements Places, Trails {
  private readonly all = new Map<string, Navigator>();
  private readonly listeners = new Set<(hub: string, id?: string) => void>();

  constructor(
    private readonly d: {
      hubs: Hubs;
      urls(): string[];
      recheck?(hub: string): void;
      open(to: OpenTarget): Promise<unknown>;
      opened?(hub: string, at: string): void;
    },
  ) {}

  /** The navigation of the hub at an address. */
  of(url: string): Navigator {
    let n = this.all.get(url);
    if (!n) {
      n = new Navigator(this.d.hubs.at(url), {
        changed: (id) => this.listeners.forEach((f) => f(url, id)),
        open: this.d.open,
        opened: this.d.opened,
        recheck: this.d.recheck,
      });
      this.all.set(url, n);
    }
    return n;
  }

  /** Tells `f` what changes: the hub, and a place's id or everything of it. */
  listen(f: (hub: string, id?: string) => void): () => void {
    this.listeners.add(f);
    return () => void this.listeners.delete(f);
  }

  /** Lets go of the hubs the person no longer keeps. */
  sync(urls: string[]) {
    for (const [url, n] of this.all) {
      if (urls.includes(url)) continue;
      n.dispose();
      this.all.delete(url);
    }
  }

  reset() {
    for (const n of this.all.values()) n.reset();
  }

  async list(): Promise<Place[]> {
    return (await Promise.all(this.d.urls().map((u) => this.of(u).places().catch(() => [] as Place[])))).flat();
  }

  open(hub: string, at: string): Promise<void> {
    return this.of(hub).openAt(at);
  }

  go = (hub: string, at: string): Promise<void> => this.open(hub, at);

  trail(hub: string, places: Step[]): Promise<Crumb[]> {
    return this.of(hub).trail(places);
  }

  /** The workspaces beside the one a location is in. */
  workspaces(hub: string, at: string): Promise<Place[]> {
    return this.of(hub).workspaces(at);
  }

  dispose() {
    for (const n of this.all.values()) n.dispose();
    this.all.clear();
    this.listeners.clear();
  }
}
