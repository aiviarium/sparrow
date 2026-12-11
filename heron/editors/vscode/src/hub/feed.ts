// The calls a view keeps running, the same for a tree and for a webview: a
// result or the items of a stream read into what to show, with the state of
// the call beside it.
import { emptyFilters, entriesOf, inputOf, keep, nextToken, type CollectionNode, type Entry, type Facet, type Method } from "../../../../../go/cmd/sparrow/shell/view.js";
import { problemV } from "./blocks";
import type { Calls } from "./hub";
import type { Status } from "./protocol";

/** One call at a time, made again on request, whose state is `status`. */
export class Run {
  status: Status = { state: "loading" };
  private ac?: AbortController;

  constructor(
    private readonly calls: Calls,
    private readonly f: Facet | undefined,
    private readonly changed: () => void,
  ) {}

  set(status: Status) {
    this.status = status;
    this.changed();
  }

  /** Makes the call; each result, or item of a stream, goes to `item`. It settles when the call has ended or was stopped. */
  async go(me: Method, input: unknown, item: (x: unknown) => void, quiet = false): Promise<void> {
    this.stop();
    const ac = (this.ac = new AbortController());
    if (!quiet) this.set({ state: "loading" });
    try {
      const out = await this.calls.call(me, input, ac.signal);
      if (me.outStream) {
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
  /** The token of the next page, where there is one. */
  next?: string;
  private readonly run: Run;

  constructor(
    private readonly calls: Calls,
    readonly node: CollectionNode,
    changed: () => void,
    /** The values of its filters by entry name, which a person's changes replace. */
    public filters: Record<string, unknown> = {},
  ) {
    this.run = new Run(calls, node.f, changed);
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
    return this.next ? this.read(this.next, false) : Promise.resolve();
  }

  search(text: string): Promise<void> {
    this.query = text.trim() || undefined;
    return this.load();
  }

  filter(values: Record<string, unknown>): Promise<void> {
    this.filters = values;
    return this.load();
  }

  stop() {
    this.run.stop();
  }

  private async read(token: string | undefined, fresh: boolean): Promise<void> {
    const { model } = this.calls;
    const node = this.node;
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
      this.run.stop();
      return this.run.set({ state: "done" });
    }
    await this.run.go(
      node.me,
      inputOf(model, node, { query: this.query, token, filters: this.filters }),
      (x) => {
        if (node.stream) this.entries = keep(model, node, this.entries, x);
        else {
          const got = entriesOf(model, node, x);
          this.entries = token ? [...this.entries, ...got] : got;
          this.next = nextToken(model, node, x);
        }
      },
      !fresh,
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
