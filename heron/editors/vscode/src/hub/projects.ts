// Project keys are independent of workspace folders. A saved key can only
// select a thing the current caller actually sees (hub_projects).
import { createHash } from "node:crypto";
import { children, destination, inventories, inventory, kindOfNode, parseLocation, projects } from "../../../../../go/cmd/sparrow/shell/nav.js";
import { patchView, type Node, type State, type ViewJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import { CollectionFeed } from "./feed";
import { unauthenticated, type Calls, type Served } from "./hub";
import { idOf, locationOf, nodeHere, thingHere, type Here, type Navigator, type Snapshot, type Things } from "./navigator";
import type { Place } from "./places";

export interface Project extends Place {
  projectId: string;
  here: Here;
  nav: Navigator;
  snapshot: Snapshot;
}

export interface Catalog {
  signIn: boolean;
  choices: Project[];
  more: Things[];
  collections: string[];
}

export function projectId(hub: string, account: string, facet: string, kind: string, key: unknown): string {
  return createHash("sha256").update(JSON.stringify([hub, account, facet, kind, key])).digest("hex");
}

export async function catalog(nav: Navigator, at?: string): Promise<Catalog> {
  const out: Catalog = { signIn: false, choices: [], more: [], collections: [] };
  try {
    const [snapshot, account, signIn] = await Promise.all([nav.snapshot(), nav.hub.login.partition(), nav.hub.offersSignIn()]);
    out.signIn = signIn;
    const { m } = snapshot;
    for (const path of projects(m, snapshot.nav)) {
      let parent: Here | undefined;
      for (const n of path) parent = nodeHere(m, parent, n);
      if (!parent || nav.current !== snapshot) continue;
      const t = nav.things(snapshot, parent);
      if ("note" in t) continue;
      out.collections.push(idOf(nav.url, parent.steps));
      const key = at && parseLocation(at).places.at(-1)?.key;
      if (key != null && locationOf([...parent.steps.slice(0, -1), { ...parent.steps.at(-1)!, key }]) === at) await nav.thing(snapshot, parent, key);
      else await t.open();
      if (nav.current !== snapshot) continue;
      if (t.feed.status.state === "error") {
        out.signIn ||= !!t.feed.status.error?.signIn;
        continue;
      }
      const node = parent.node;
      for (const e of t.feed.entries) {
        if (e.id == null) continue;
        const here = thingHere(parent, e);
        const id = projectId(nav.url, account, node.facet, kindOfNode(m, node)!, e.id);
        if (!out.choices.some((p) => p.projectId === id)) out.choices.push({ ...nav.placeOf(snapshot, here, []), projectId: id, here, nav, snapshot });
      }
      if (t.feed.next !== undefined) out.more.push(t);
    }
  } catch (e) {
    if (!unauthenticated(e)) throw e;
    out.signIn = true;
  }
  return out;
}

export const placesOf = (p: Project) => children(p.snapshot.m, p.snapshot.nav, p.here.node, true).map((n) => nodeHere(p.snapshot.m, p.here, n));

export type Scope = Pick<Project, "hub" | "nav" | "snapshot">;

export function roots(scope: Scope, role: string) {
  const { m, nav } = scope.snapshot;
  const nodes = role === "resource" ? inventories(m, nav)
    : role === "project" ? nav.roots.filter((n) => n.destination === "project" && n.kind === "collection") : [];
  return nodes.map((n) => nodeHere(m, undefined, n));
}

/** One live page and just its advertised feed. Discard its old commands
 * together with its rows before processing a replacement or a switch. */
export class Destination {
  private readonly abort = new AbortController();
  private opening = false;
  binding?: { facet: string; feed?: CollectionFeed; actions: Node[]; calls: Calls; state: State };
  error?: string;

  constructor(readonly scope: Scope, readonly here: Here, private readonly changed: () => void) {}

  get pending() { return this.opening || this.binding?.feed?.status.state === "loading"; }
  get available() { return !this.abort.signal.aborted && this.scope.nav.current === this.scope.snapshot; }

  async start() {
    const { nav, snapshot } = this.scope;
    const to = nav.target(snapshot, this.here);
    const { signal } = this.abort;
    if ("note" in to) return;
    const scoped = !!this.here.node.for;
    if (scoped ? !to.input || to.built : to.input !== undefined) return;
    this.opening = true;
    let previous: ViewJson | undefined;
    let state: State | undefined;
    try {
      const pages: Served[] | AsyncIterable<Served> = to.built
        ? [{ view: to.built.view, calls: snapshot.calls }]
        : nav.hub.views(to.facet, to.view, to.input, signal);
      for await (const s of pages) {
        if (signal.aborted || nav.current !== snapshot) return;
        this.opening = false;
        this.clear();
        const sets = previous && s.patch ? patchView(previous, s.patch).sets : [];
        previous = s.view;
        const node = this.here.node;
        const d = !s.said && (scoped
          ? destination(s.calls.model, node, this.here.held, s.view, state, sets)
          : inventory(s.calls.model, node, s.view, state, sets));
        if (d && (!d.collection || d.collection.f.name === to.facet)) {
          const c = d.collection;
          // The project catalog already owns the feed that drives the switcher.
          const feed = c && node.destination !== "project" ? new CollectionFeed(s.calls, c, this.changed) : undefined;
          state = d.page.state;
          const actions = [...d.page.actions, ...(c?.commands ?? []), ...(c?.add ? [c.add] : [])];
          this.binding = { facet: to.facet, feed, actions, calls: s.calls, state };
          if (feed) void feed.load();
        }
        this.changed();
      }
    } catch (e) {
      if (signal.aborted) return;
      this.clear();
      this.error = e instanceof Error ? e.message : String(e);
      this.changed();
    } finally {
      if (this.opening && this.available) {
        this.opening = false;
        this.changed();
      }
    }
  }

  private clear() {
    this.binding?.feed?.stop();
    this.binding = undefined;
  }

  dispose() {
    this.abort.abort();
    this.clear();
  }
}
