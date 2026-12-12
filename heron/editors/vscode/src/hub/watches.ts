// One read of a log per hub, login and bound input. Only the read lives
// here. Starting, retrying and cancelling work stay with the view's commands.
import { inputOf, keep, progressOf, thingsOf, type progressUpdates, type CollectionNode, type Entry, type Model, type Progress } from "../../../../../go/cmd/sparrow/shell/view.js";
import { problemV } from "./blocks";
import type { Calls } from "./hub";
import type { Status } from "./protocol";

export interface LogOutput {
  update(tail: Entry[], progress?: Progress): void;
  end(): void;
  dispose(): void;
}

export type ShowLog = (hub: string, facet: string, title: string) => LogOutput;
interface Reader {
  draw(status: Status, entries: Entry[]): void;
  updates?: ReturnType<typeof progressUpdates>;
}

// Two sets may fill the same input in different orders.
function sorted(_name: string, v: unknown) {
  return v && typeof v === "object" && !Array.isArray(v)
    ? Object.fromEntries(Object.entries(v).sort(([a], [b]) => a < b ? -1 : a > b ? 1 : 0)) : v;
}

class Watch {
  readonly readers = new Set<Reader>();
  private readonly ac = new AbortController();
  private entries: Entry[] = [];
  private status: Status = { state: "loading" };
  private output?: LogOutput;

  constructor(readonly node: CollectionNode, output?: LogOutput) {
    this.output = output;
  }

  get stopped() { return this.ac.signal.aborted; }

  add(read: Reader) {
    this.readers.add(read);
    read.draw(this.status, this.entries);
  }

  private send(status: Status) {
    this.status = status;
    for (const read of this.readers) read.draw(status, this.entries);
  }

  async start(calls: Calls) {
    const { node, ac } = this;
    const { model } = calls;
    const resume = () => inputOf(model, node, { after: this.entries.at(-1)?.id });
    try {
      const items = await calls.call(node.me!, node.input, ac.signal, resume);
      if (ac.signal.aborted) return;
      this.send({ state: "live" });
      for await (const x of items as AsyncIterable<unknown>) {
        if (ac.signal.aborted) return;
        const got = keep(model, node, this.entries, x);
        const progress = progressOf(model, node, x);
        const changed = got.at(-1) !== this.entries.at(-1);
        if (changed) {
          this.entries = got;
          this.send(this.status);
        }
        if (changed || progress) this.output?.update(this.entries, progress);
        if (progress || !thingsOf(model, node, x).length) for (const read of this.readers) read.updates?.report();
      }
      if (ac.signal.aborted) return;
      this.send({ state: "ended" });
      for (const read of this.readers) read.updates?.finish();
      this.output?.end();
    } catch (e) {
      if (!ac.signal.aborted) this.stop({ state: "error", error: problemV(model, node.f, e) });
    }
  }

  stop(status: Status = { state: "ended" }) {
    this.ac.abort();
    this.output?.dispose();
    this.output = undefined;
    this.entries = [];
    for (const read of this.readers) {
      if (status.state === "error") read.updates?.finish();
      else read.updates?.stop();
    }
    this.send(status);
  }
}

export class Watches {
  private readonly byInput = new Map<string, Watch>();

  constructor(private readonly hub: string, private readonly show?: ShowLog) {}

  listen(calls: Calls, node: CollectionNode, read: Reader): () => void {
    const key = JSON.stringify([node.f.name, node.me!.path, node.input, node.path, node.key, node.follow], sorted);
    let watch = this.byInput.get(key);
    if (!watch || watch.stopped) {
      watch = new Watch(node, this.show?.(this.hub, node.f.name, node.f.title));
      this.byInput.set(key, watch);
      void watch.start(calls);
    }
    watch.add(read);
    return () => {
      read.updates?.stop();
      if (!watch.readers.delete(read) || watch.readers.size || this.byInput.get(key) !== watch) return;
      this.byInput.delete(key);
      watch.stop();
    };
  }

  /** A change of login drops even a finished log. A refreshed document
   * retires reads the caller can no longer make. */
  clear(model?: Model) {
    for (const [key, watch] of this.byInput) {
      const { f, me } = watch.node;
      const now = model?.facets[f.name]?.methods[me!.id];
      if (now && now.path === me!.path && now.outStream && now.effect === "read") continue;
      this.byInput.delete(key);
      watch.stop();
    }
  }
}

/** Limit the channel even when a log entry is very long. */
export function tailText(entries: Pick<Entry, "title">[]): string {
  let text = "";
  for (let i = entries.length - 1; i >= 0 && text.length < 65536; i--) text = entries[i].title.slice(-65536) + "\n" + text;
  return text.slice(-65536);
}
