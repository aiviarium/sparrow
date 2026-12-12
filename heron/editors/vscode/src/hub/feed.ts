// The calls a view keeps running, the same for a tree and for a webview: a
// result or the items of a stream read into what to show, with the state of
// the call beside it.
import { choicesOf, emptyFilters, entriesOf, entryOf, inputOf, keep, lookupIn, lostAccess, nextToken, onReopen, progressUpdates, type CollectionNode, type Entry, type Facet, type Lookup, type LookupTarget, type Method, type ViewJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import { problemV } from "./blocks";
import type { Calls, Hub } from "./hub";
import type { ChoiceV, Status } from "./protocol";

/** One call at a time, made again on request, whose state is `status`. */
export class Run {
  status: Status = { state: "loading" };
  private ac?: AbortController;

  constructor(
    private readonly calls: Calls,
    private readonly f: Facet | undefined,
    private readonly changed: () => void,
    private readonly withdraw: () => void,
  ) {}

  set(status: Status) {
    this.status = status;
    if (lostAccess(status.error)) this.withdraw();
    this.changed();
  }

  /**
   * Makes the call, which a stream keeps open across what passes (hub_stream_reopen); each result, or item of a
   * stream, goes to `item`. Where `item` adds to what it holds, `reopened` drops it as the first item of a stream
   * that opened again arrives, so no entry shows twice. It settles when the call has ended or was stopped.
   */
  async go(me: Method, input: unknown, item: (x: unknown) => void, quiet = false, reopened?: () => void): Promise<void> {
    this.stop();
    const ac = (this.ac = new AbortController());
    if (!quiet) this.set({ state: "loading" });
    try {
      const out = await this.calls.call(me, input, ac.signal, true);
      if (ac.signal.aborted) return;
      if (me.outStream) {
        if (reopened) onReopen(out, reopened);
        this.set({ state: "live" });
        for await (const x of out as AsyncIterable<unknown>) {
          if (ac.signal.aborted) return;
          item(x);
          this.changed();
        }
        if (!ac.signal.aborted) this.set({ state: "ended" });
      } else {
        if (ac.signal.aborted) return;
        item(out);
        this.set({ state: "done" });
      }
    } catch (e) {
      if (!ac.signal.aborted) this.set({ state: "error", error: problemV(this.calls.model, this.f, e) });
    }
  }

  stop() {
    this.ac?.abort();
    this.ac = undefined;
  }
}

/** The things of a collection: read from its call with its search and filters, paged, and kept up to date from a stream. */
export class CollectionFeed {
  entries: Entry[] = [];
  query?: string;
  /** The token of the next page, of whatever type, where there is one. */
  next?: unknown;
  private readonly run: Run;
  private release?: () => void;

  constructor(
    private readonly calls: Calls,
    public node: CollectionNode,
    changed: () => void,
    /** The values of its filters by entry name, which a person's changes replace. */
    public filters: Record<string, unknown> = {},
    private readonly refreshRecord?: () => void,
  ) {
    this.run = new Run(calls, node.f, changed, () => {
      this.entries = [];
      this.next = undefined;
    });
  }

  /** The required filters that have no value: while there are any, no call is made. */
  get missing() {
    return emptyFilters(this.node, this.filters);
  }

  get status(): Status {
    return this.run.status;
  }

  /** Reads the collection again, from its first page; the entries stay where they are until the result comes, unless `fresh`. */
  load(fresh = true): Promise<void> {
    return this.read(undefined, fresh);
  }

  /** The next page, where the last result named one. */
  more(): Promise<void> {
    return this.next !== undefined ? this.read(this.next, false) : Promise.resolve();
  }

  search(text: string): Promise<void> {
    this.query = text.trim() || undefined;
    return this.refine();
  }

  filter(values: Record<string, unknown>): Promise<void> {
    this.filters = values;
    return this.refine();
  }

  private refine() {
    // Keep the page in place until the new query answers. A continuation
    // belongs to the previous query and cannot be used with the new one.
    this.next = undefined;
    return this.load(this.node.stream || this.status.state !== "done");
  }

  stop() {
    this.release?.();
    this.release = undefined;
    this.run.stop();
  }

  private async read(token: unknown, fresh: boolean): Promise<void> {
    const { model } = this.calls;
    const node = this.node;
    this.stop();
    if (!node.me) {
      this.entries = entriesOf(model, node);
      this.run.set({ state: "done" });
      return;
    }
    if (fresh || node.stream || this.missing.length) {
      this.entries = [];
      this.next = undefined;
    }
    if (this.missing.length) {
      return this.run.set({ state: "done" });
    }
    if (node.follow && this.calls.watches) {
      this.release = this.calls.watches.listen(this.calls, node, {
        updates: this.refreshRecord && progressUpdates(this.refreshRecord),
        draw: (status, entries) => {
          // Share values alone. Each reader has its own actions, state and links.
          const kept = new Map(this.entries.map((e) => [e.id, e]));
          this.entries = entries.map((e, i) => kept.get(e.id) ?? entryOf(model, this.node, e.thing.value, i));
          this.run.set(status);
        },
      });
      return;
    }
    await this.run.go(
      node.me,
      inputOf(model, node, { query: this.query, token, filters: this.filters }),
      (x) => {
        if (node.stream) this.entries = keep(model, node, this.entries, x);
        else {
          const got = entriesOf(model, this.node, x);
          this.entries = token !== undefined ? [...this.entries, ...got] : got;
          this.next = nextToken(model, node, x);
        }
      },
      !fresh,
      () => {
        if (!node.key) this.entries = [];
      },
    );
  }
}

/** The things a form's entry chooses among, each by its title with its key as the value; none where they can't be read. */
export async function optionsOf(calls: Calls, node: CollectionNode): Promise<{ title: string; value: unknown }[] | undefined> {
  if (node.stream) return undefined;
  const feed = new CollectionFeed(calls, node, () => {});
  await feed.load();
  if (feed.status.state !== "done") return undefined;
  return feed.entries.flatMap((e) => (e.id === undefined ? [] : [{ title: e.title, value: e.id }]));
}

/** The main view of a facet as the hub first serves it, the stream it came on let go; none where it can't be had. */
export async function mainView(hub: Pick<Hub, "views">, facet: string): Promise<ViewJson | undefined> {
  const ac = new AbortController();
  try {
    for await (const s of hub.views(facet, "", undefined, ac.signal)) return s.view;
  } catch {
    /* no view, no choices */
  } finally {
    ac.abort();
  }
  return undefined;
}

/** Where an entry of a key finds its things: the collection of the main view of the facet that keeps them (key_options), found once. */
export class Lookups {
  private found = new Map<string, Promise<CollectionNode | undefined>>();
  constructor(
    private readonly calls: Calls,
    private readonly main: ((facet: string) => Promise<ViewJson | undefined>) | undefined,
  ) {}

  /** The things an entry's lookup offers, from each of its targets, narrowed by `query` where a collection has a search; none where there are none to offer. */
  async choices(lookup: Lookup, query = ""): Promise<{ options: ChoiceV[]; search: boolean } | undefined> {
    const got = (await Promise.all(lookup.targets.map((t) => this.of(t, query)))).filter((x) => x !== undefined);
    return got.length ? { options: got.flatMap((x) => x.options), search: got.some((x) => x.search) } : undefined;
  }

  private async of(target: LookupTarget, query: string): Promise<{ options: ChoiceV[]; search: boolean } | undefined> {
    const main = this.main;
    if (!main) return undefined;
    const key = JSON.stringify(target);
    let at = this.found.get(key);
    if (!at) this.found.set(key, (at = main(target.facet).then((v) => lookupIn(this.calls.model, target, v))));
    const c = await at;
    if (!c || c.stream) return undefined;
    const feed = new CollectionFeed(this.calls, c, () => {});
    if (c.query && query.trim()) feed.query = query.trim();
    await feed.load();
    return feed.status.state === "done" ? { options: choicesOf(feed.entries, target), search: !!c.query } : undefined;
  }
}
