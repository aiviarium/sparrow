// An open view, held by the extension host: the nodes the shell's resolver
// makes of the view's elements, each kept up to date by the calls it names, as
// the blocks a webview draws (sparrow.heron.tools.vscode.hub_open, hub_live). The webview sends
// what a person did; the host answers with calls and with new blocks. Nothing
// here touches VS Code, so the tests compare the messages it sends.
import { bridge, type Bridge } from "../../../../../go/cmd/sparrow/shell/code.js";
import {
  checkForm, contentOf, keyed, lanes, markdown, metricOf, nest, along, present, recordOf, reloadable, words,
  type At, type Body, type CodeEntry, type CollectionNode, type ContentNode, type DisplayJson, type EmbedNode, type Entry, type Facet, type FormEntry, type FormNode, type MetricNode, type Model, type Node, type RecordNode, type Schema, type ShowNode, type ViewJson, type ViewNode,
} from "../../../../../go/cmd/sparrow/shell/view.js";
import { codeHost, type State } from "./code";
import { bodyV, Commands, entryFields, entryV, fieldsV, headingV, lookupAt, problemV } from "./blocks";
import { execute, runCommand, startOf, targetOf, type CommandEnv, type Host } from "./commands";
import { CollectionFeed, Lookups, optionsOf, Run } from "./feed";
import type { Calls } from "./hub";
import { codicon } from "./icons";
import type { Block, EntryV, FromWebview, Outcome, Page, ProblemV, ShowItemV, Status, ThemeV, ToWebview } from "./protocol";

export interface SessionEnv {
  hub: string;
  facet: string;
  host: Host;
  /** The name of the view, where it is one the hub serves. */
  view?: string;
  /** How long a change waits for the next before it's sent, in milliseconds. */
  delay: number;
  /** The view's title, once known. */
  retitle?(title: string): void;
  /** A command of the view succeeded, and so may have changed what other views and the tree show. */
  changed?(): void;
  /** What the web assets of its embeds run with; without it they aren't run, and their fallbacks are drawn. */
  embeds?: {
    /** The address a web asset's frame loads from once the person lets it run; none where it doesn't run. */
    frame(f: Facet, e: CodeEntry): Promise<string | undefined>;
    /** What code keeps across runs. */
    state: State;
  };
  /** The main view of a facet of the hub, where an entry of a key finds the things it offers (key_options). */
  main?(facet: string): Promise<ViewJson | undefined>;
}

/** A node drawn as a block, kept up to date by its calls. */
interface Binding {
  readonly id: string;
  cmds: Commands;
  block(): Block;
  start(): void;
  stop(): void;
  /** Reads again what a command that succeeded may have changed. */
  reload(): void;
  handle?(m: FromWebview): Promise<void> | void;
  /** The theme changed. */
  theme?(t: ThemeV): void;
}

interface Ctx {
  calls: Calls;
  env: CommandEnv;
  bind(n: Node, id: string): Binding;
  changed(b: Binding): void;
  /** The values of the collections' filters, kept while the view is open (filters_kept). */
  kept: Map<string, Record<string, unknown>>;
  lookups: Lookups;
  /** What an embed reaches of the session: its environment, theme and webview, and the node that fills the view. */
  embed: { env: SessionEnv; theme(): ThemeV; post(m: ToWebview): void; fill?: Node };
}

const done: Status = { state: "done" };

/** A binding's block; one that can't be drawn is a note in its place, and the rest of the view stands (call_errors). */
function blockOf(b: Binding): Block {
  try {
    return b.block();
  } catch (e) {
    return { t: "note", id: b.id, text: `This can't be drawn: ${e instanceof Error ? e.message : String(e)}` };
  }
}

/** Answers an entry of a key, by the key it asks with, with the things it may be (key_options). */
async function answerLookup(x: Ctx, id: string, model: Model, f: Facet | undefined, entries: FormEntry[], m: Extract<FromWebview, { t: "lookup" }>) {
  const look = lookupAt(model, f, entries, m.entry);
  const got = look && (await x.lookups.choices(look, m.text));
  if (got) x.embed.post({ t: "options", id, entry: m.entry, options: got.options, search: got.search });
}

abstract class Base implements Binding {
  cmds: Commands;
  constructor(readonly id: string, protected readonly x: Ctx) {
    this.cmds = new Commands(id + "!");
  }
  protected fresh(): Commands {
    return (this.cmds = new Commands(this.id + "!"));
  }
  protected changed = () => this.x.changed(this);
  abstract block(): Block;
  start() {}
  stop() {}
  reload() {}
}

/** An element that is no more than what it says, or a command. */
function plain(n: Node, id: string, cmds: Commands): Block {
  switch (n.t) {
    case "note": return { t: "note", id, text: n.text };
    case "text": return { t: "text", id, md: markdown(n.text) };
    case "notice": return { t: "notice", id, tone: n.tone, title: n.title, md: markdown(n.text) };
    case "link": case "form": case "action": return { t: "link", id, command: cmds.add(n) };
  }
  return { t: "note", id, text: `This can't be drawn here: ${n.t}.` };
}

class Plain extends Base {
  constructor(id: string, x: Ctx, private readonly n: Node) {
    super(id, x);
  }
  block(): Block {
    return plain(this.n, this.id, this.fresh());
  }
}

class Section extends Base {
  private open: boolean;
  private kids: Binding[];
  constructor(id: string, x: Ctx, private readonly n: Extract<Node, { t: "section" }>) {
    super(id, x);
    this.open = !n.collapsed;
    this.kids = n.body.map((c, i) => x.bind(c, `${id}.${i}`));
  }
  block(): Block {
    const n = this.n;
    return { t: "section", id: this.id, title: n.title, summary: n.summary, icon: n.icon && codicon(n.icon), collapsed: n.collapsed, body: this.kids.map(blockOf) };
  }
  // A folded section makes its calls when it's opened.
  start() {
    if (this.open) for (const k of this.kids) k.start();
  }
  handle(m: FromWebview) {
    if (m.t === "toggle" && !this.open) {
      this.open = true;
      this.start();
    }
  }
  stop() {
    for (const k of this.kids) k.stop();
  }
  reload() {
    if (this.open) for (const k of this.kids) k.reload();
  }
}

class Tabs extends Base {
  private tabs: Binding[][];
  constructor(id: string, x: Ctx, private readonly n: Extract<Node, { t: "tabs" }>) {
    super(id, x);
    this.tabs = n.tabs.map((t, i) => t.body.map((c, j) => x.bind(c, `${id}.${i}.${j}`)));
  }
  block(): Block {
    return { t: "tabs", id: this.id, tabs: this.n.tabs.map((t, i) => ({ title: t.title, icon: t.icon && codicon(t.icon), body: this.tabs[i].map(blockOf) })) };
  }
  start() {
    for (const k of this.tabs.flat()) k.start();
  }
  stop() {
    for (const k of this.tabs.flat()) k.stop();
  }
  reload() {
    for (const k of this.tabs.flat()) k.reload();
  }
}

class Collection extends Base {
  readonly feed: CollectionFeed;
  private choices: Record<string, { title: string; value: unknown }[]> = {};
  private readonly keptAs: string;
  constructor(id: string, x: Ctx, private readonly n: CollectionNode) {
    super(id, x);
    this.keptAs = JSON.stringify([n.me?.id, n.path, n.filters.map((e) => e.name)]);
    this.feed = new CollectionFeed(x.calls, n, this.changed, x.kept.get(this.keptAs) ?? {});
  }
  async start() {
    for (const e of this.n.filters) if (e.options?.t === "collection") {
      const c = await optionsOf(this.x.calls, e.options);
      if (c) this.choices[e.name] = c;
    }
    void this.feed.load();
  }
  stop() {
    this.feed.stop();
  }
  reload() {
    if (reloadable(this.n)) void this.feed.load(false);
  }
  block(): Block {
    const { n, feed } = this;
    const c = this.fresh();
    const one = (e: Entry, children?: EntryV[]) => entryV(e, c, children);
    let entries: EntryV[] = [];
    let groups;
    switch (n.layout) {
      case "tree": {
        const rec = (t: ReturnType<typeof nest>[number]): EntryV => one(t.entry, t.children.length ? t.children.map(rec) : undefined);
        entries = nest(feed.entries).map(rec);
        break;
      }
      case "timeline": entries = along(feed.entries).map((e) => one(e)); break;
      case "board": groups = lanes(n, feed.entries).map((l) => ({ title: l.text, tone: l.tone, icon: l.icon && codicon(l.icon), entries: l.entries.map((e) => one(e)) })); break;
      default: entries = feed.entries.map((e) => one(e));
    }
    return {
      t: "collection", id: this.id, status: feed.status, layout: n.layout, columns: n.columns.map((k) => k.title), entries, ...(groups ? { lanes: groups } : {}),
      empty: feed.missing.length ? `Set ${feed.missing.map((e) => e.label).join(", ")} to list.` : (n.empty ?? "Nothing here yet."),
      ...(n.filters.length ? { filters: entryFields(this.x.calls.model, { entries: n.filters, f: n.f }, feed.filters, this.choices) } : {}), ...(n.query ? { search: feed.query ?? "" } : {}), more: feed.next !== undefined,
      ...(n.add?.t === "form" || n.add?.t === "action" ? { add: c.add(n.add) } : {}),
    };
  }
  async handle(m: FromWebview) {
    if (m.t === "search") await this.feed.search(m.text);
    else if (m.t === "filter") {
      this.x.kept.set(this.keptAs, m.values);
      await this.feed.filter(m.values);
    } else if (m.t === "lookup") await answerLookup(this.x, this.id, this.x.calls.model, this.n.f, this.n.filters, m);
    else if (m.t === "more") await this.feed.more();
    else if (m.t === "open") {
      const link = this.feed.entries.find((e) => e.key === m.key)?.open;
      if (link?.t === "link") await this.x.env.host.open(targetOf(this.x.env, link));
    }
  }
}

class RecordB extends Base {
  private run: Run;
  private rec?: ReturnType<typeof recordOf>;
  private subs = new Map<Node, Binding>();
  private live = false;
  constructor(id: string, x: Ctx, private readonly n: RecordNode) {
    super(id, x);
    this.run = new Run(x.calls, n.f, this.changed);
    if (!n.me) this.read(undefined);
  }
  private read(value: unknown) {
    const n = this.n;
    for (const s of this.subs.values()) s.stop();
    this.subs.clear();
    this.rec = n.me ? recordOf(this.x.calls.model, n, value) : recordOf(this.x.calls.model, n);
    let k = 0;
    for (const g of this.rec?.groups ?? []) for (const f of g.fields) if (f.kind === "content" || f.kind === "collection") this.subs.set(f.node, this.x.bind(f.node, `${this.id}.f${k++}`));
    if (this.live) for (const s of this.subs.values()) s.start();
  }
  start() {
    this.live = true;
    if (this.n.me) void this.run.go(this.n.me, this.n.input, (v) => this.read(v));
    else {
      for (const s of this.subs.values()) s.start();
      this.run.set(done);
    }
  }
  stop() {
    this.live = false;
    this.run.stop();
    for (const s of this.subs.values()) s.stop();
  }
  reload() {
    if (this.n.me && reloadable(this.n)) void this.run.go(this.n.me, this.n.input, (v) => this.read(v), true);
  }
  /** The title of the thing, once it is read. */
  get heading(): string | undefined {
    return this.rec?.heading.title;
  }
  block(): Block {
    const c = this.fresh();
    const r = this.rec;
    return {
      t: "record", id: this.id, status: this.run.status, ...(r ? { heading: headingV(r.heading) } : {}),
      groups: (r?.groups ?? []).map((g) => ({ title: g.title, fields: fieldsV(g, c, (n) => blockOf(this.subs.get(n)!)) })),
      actions: c.all(r?.actions ?? []),
    };
  }
}

class ContentB extends Base {
  private run: Run;
  private body?: Body & { actions: Node[] };
  constructor(id: string, x: Ctx, private readonly n: ContentNode) {
    super(id, x);
    this.run = new Run(x.calls, n.f, this.changed);
  }
  private take(v: unknown, more: boolean) {
    const b = contentOf(this.x.calls.model, this.n, v);
    if (!b) return;
    const old = this.body;
    // each item of a stream adds to the body
    this.body = more && old && old.kind === b.kind && "text" in old && "text" in b ? { ...b, text: old.text + b.text, size: old.size + b.size } : b;
  }
  start() {
    if (!this.n.me) {
      this.take(undefined, false);
      this.run.set(done);
    } else void this.run.go(this.n.me, this.n.input, (v) => this.take(v, this.n.stream), false, () => (this.body = undefined));
  }
  stop() {
    this.run.stop();
  }
  reload() {
    if (this.n.me && reloadable(this.n)) void this.run.go(this.n.me, this.n.input, (v) => this.take(v, false), true);
  }
  block(): Block {
    const c = this.fresh();
    return { t: "content", id: this.id, status: this.run.status, ...(this.body ? { body: bodyV(this.body) } : {}), actions: c.all(this.body?.actions ?? []) };
  }
  handle(m: FromWebview) {
    const b = this.body;
    if (m.t !== "save" || !b || b.kind !== "binary") return;
    const data = b.bytes ? Uint8Array.from(Buffer.from(b.data, "base64")) : new TextEncoder().encode(b.data);
    return this.x.env.host.save({ name: this.n.f.title + extension(b.type), data });
  }
}

const extension = (type: string) => ({ "application/pdf": ".pdf", "application/zip": ".zip", "application/json": ".json" })[type] ?? ".bin";

class MetricB extends Base {
  private run: Run;
  private value?: ReturnType<typeof metricOf>;
  constructor(id: string, x: Ctx, private readonly n: MetricNode) {
    super(id, x);
    this.run = new Run(x.calls, n.f, this.changed);
  }
  private take = (v: unknown) => (this.value = metricOf(this.x.calls.model, this.n, v) ?? this.value);
  start() {
    if (this.n.me) void this.run.go(this.n.me, this.n.input, this.take);
    else {
      this.take(undefined);
      this.run.set(done);
    }
  }
  stop() {
    this.run.stop();
  }
  reload() {
    if (this.n.me && reloadable(this.n)) void this.run.go(this.n.me, this.n.input, this.take, true);
  }
  block(): Block {
    const v = this.value;
    return { t: "metric", id: this.id, status: this.run.status, label: v?.label ?? this.n.label, text: v?.text, tone: v?.tone, share: v?.share };
  }
}

/** The items a display of a call's result or stream keeps (sparrow.views.rendering.watched). */
export class ShowState {
  private head?: string[];
  private list = true;
  private items = new Map<string, ReturnType<typeof present>["blocks"]>();
  private seq = 0;

  constructor(
    private readonly calls: Calls,
    private readonly f: Facet,
    private readonly schema: Schema,
    private readonly display: DisplayJson | undefined,
    private readonly at: At,
  ) {}

  clear() {
    this.items.clear();
  }

  /** A stream opened again: with no key, what it drew is drawn anew by its first item, so no item shows twice. */
  reopened() {
    if (!this.display?.key) this.items.clear();
  }

  /** What a result, or an item of a stream, adds. */
  add(x: unknown) {
    const { model } = this.calls;
    const k: { key?: string; remove?: string } | undefined = this.display?.key ? keyed(model, this.schema, x, this.display) : {};
    if (!k) return; // draws nothing
    if (k.remove !== undefined) {
      this.items.delete(k.remove);
      return;
    }
    if (this.display?.latest) this.items.clear();
    const p = present(model, this.f, this.schema, x, this.display, this.at);
    this.head = p.head;
    this.list = !!p.list;
    this.items.set(k.key !== undefined ? "k" + k.key : "#" + this.seq++, p.blocks);
  }

  block(id: string, status: Status, c: Commands): Block {
    const items: ShowItemV[] = [...this.items.values()].flat().map((b, i) => ({
      ...(b.tree ? { tree: b.tree } : {}), ...(b.cells ? { cells: b.cells } : {}), each: b.each.map((n, j) => plain(n, `${id}.${i}.${j}`, c)),
    }));
    return { t: "show", id, status, ...(this.head ? { head: this.head } : {}), items, list: this.list };
  }
}

class ShowB extends Base {
  private run: Run;
  private state: ShowState;
  constructor(id: string, x: Ctx, private readonly n: ShowNode) {
    super(id, x);
    this.run = new Run(x.calls, n.f, this.changed);
    this.state = new ShowState(x.calls, n.f, n.schema, n.display, n.at);
  }
  private take = (v: unknown) => {
    if (!this.n.me?.outStream) this.state.clear();
    this.state.add(v);
  };
  start() {
    if (this.n.me) void this.run.go(this.n.me, this.n.input, this.take, false, () => this.state.reopened());
    else {
      this.take(this.n.value);
      this.run.set(done);
    }
  }
  stop() {
    this.run.stop();
  }
  reload() {
    if (this.n.me && reloadable(this.n)) void this.run.go(this.n.me, this.n.input, this.take, true);
  }
  block(): Block {
    return this.state.block(this.id, this.run.status, this.fresh());
  }
}

/** A web asset of the facet in a frame, with the bridge its code asks the host through, or what the view draws where it doesn't run (sparrow.views.code.running). */
class EmbedB extends Base {
  private status: Status = { state: "loading" };
  private src?: string;
  private height?: number;
  private link?: Bridge;
  private kids: Binding[];
  private gone = new AbortController();

  constructor(id: string, x: Ctx, private readonly n: EmbedNode) {
    super(id, x);
    this.height = n.height;
    this.kids = n.fallback.map((c, i) => x.bind(c, `${id}.${i}`));
  }
  start() {
    const { n, x } = this;
    const f = x.calls.model.facets[x.env.facet];
    const frame = x.embed.env.embeds?.frame;
    if (!n.asset || !f || !frame) return this.settle();
    frame(f, n.asset).then(
      (src) => this.settle(src),
      (e) => {
        const p = problemV(x.calls.model, f, e);
        x.env.host.fail(`${f.title}: can't run ${n.web}: ${p.detail || p.title}`, p.signIn ? x.env.hub : undefined);
        this.settle();
      },
    );
  }
  private settle(src?: string) {
    if (this.gone.signal.aborted) return;
    this.src = src;
    this.status = done;
    if (!src) for (const k of this.kids) k.start();
    this.changed();
  }
  stop() {
    this.gone.abort();
    this.link?.close();
    for (const k of this.kids) k.stop();
  }
  reload() {
    if (!this.src) for (const k of this.kids) k.reload();
  }
  block(): Block {
    const { n, x } = this;
    return {
      t: "embed", id: this.id, status: this.status, title: n.web, ...(this.src ? { src: this.src } : {}), ...(this.height === undefined ? {} : { height: this.height }),
      fill: x.embed.fill === n, fallback: this.src ? [] : this.kids.map((k) => k.block()),
    };
  }
  /** A bridge for the frame as it is now, with its code's calls made as the person. */
  private connect(): Bridge {
    const { n, x, id } = this;
    const { env } = x.embed;
    this.link?.close();
    return (this.link = bridge(
      codeHost({
        hub: x.env.hub, facet: x.env.facet, asset: n.web, view: env.view ?? "", input: n.input, item: n.item,
        calls: () => x.calls, host: x.env.host, state: env.embeds!.state, theme: x.embed.theme, signal: this.gone.signal,
        resize: (height) => {
          this.height = height;
          x.embed.post({ t: "resize", id, height });
        },
      }),
      (msg) => x.embed.post({ t: "frame", id, msg }),
    ));
  }
  handle(m: FromWebview) {
    if (m.t !== "bridge" || !this.src) return;
    // A frame that loads again asks `initialize` again: its bridge starts afresh.
    if (!this.link || (m.msg as { method?: unknown }).method === "initialize") this.connect();
    return this.link!.receive(m.msg);
  }
  theme(t: ThemeV) {
    this.link?.event("theme", t);
  }
}

class FormB extends Base {
  private status: Status = { state: "loading" };
  private initial: Record<string, unknown> = {};
  private choices: Record<string, { title: string; value: unknown }[]> = {};
  private outcome?: Outcome;
  private result?: { show: ShowState; status: Status };
  private busy = false;
  private ac = new AbortController();

  constructor(id: string, x: Ctx, private readonly n: FormNode) {
    super(id, x);
  }
  async start() {
    const { n } = this;
    try {
      this.initial = await startOf(this.x.calls, n, this.ac.signal);
      for (const e of n.entries) if (e.options?.t === "collection") {
        const c = await optionsOf(this.x.calls, e.options);
        if (c) this.choices[e.name] = c;
      }
      this.status = done;
    } catch (e) {
      if (this.ac.signal.aborted) return;
      this.status = { state: "error", error: problemV(this.x.calls.model, n.f, e) };
    }
    this.changed();
  }
  stop() {
    this.ac.abort();
  }
  block(): Block {
    const { n } = this;
    const c = this.fresh();
    const command = c.add(n);
    const out: Outcome | undefined = this.result ? { kind: "result", block: this.result.show.block(this.id + ".out", this.result.status, c) } : this.outcome;
    return { t: n.t, id: this.id, method: n.me.id, command, entries: entryFields(this.x.calls.model, n, this.initial, this.choices), status: this.status, ...(out ? { out } : {}) } as Block;
  }
  async handle(m: FromWebview) {
    if (m.t === "submit") await this.submit(m.entered);
    else if (m.t === "lookup") await answerLookup(this.x, this.id, this.x.calls.model, this.n.f, this.n.entries, m);
  }
  private async submit(entered: Record<string, unknown>) {
    const { n } = this;
    const { calls, env } = this.x;
    if (this.busy) return;
    const bad = checkForm(calls.model, n, entered);
    if (bad.length) {
      this.result = undefined;
      this.outcome = { kind: "invalid", messages: bad.map((b) => [...b.at, b.msg].join(" ")) };
      return this.changed();
    }
    if (n.confirm && !(await env.host.confirm(n.confirm, n.label))) return;
    this.busy = true;
    this.result = undefined;
    this.outcome = { kind: "running" };
    this.changed();
    try {
      const out = await execute(calls, n, entered, this.ac.signal);
      this.outcome = undefined;
      const show = () => new ShowState(calls, n.f, n.me.output, n.result, n.at);
      switch (out.kind) {
        case "stream": {
          const s = (this.result = { show: show(), status: { state: "live" } as Status });
          this.changed();
          for await (const x of out.items) {
            s.show.add(x);
            this.changed();
          }
          s.status = { state: "ended" };
          break;
        }
        case "then":
          if (out.link.t === "link") await env.host.open(targetOf(env, out.link));
          this.outcome = { kind: "done", text: out.link.t === "link" ? "Done." : out.link.text };
          break;
        case "done":
          this.outcome = { kind: "done", text: "Done." };
          break;
        case "download":
          if (out.data) await env.host.save({ name: out.name, data: out.data });
          this.outcome = { kind: "done", text: out.data ? `Saved ${out.name}.` : "It gave no file." };
          if (out.rest !== undefined) (this.result = { show: show(), status: done }).show.add(out.rest);
          break;
        case "result": {
          const s = (this.result = { show: show(), status: done });
          s.show.add(out.result);
        }
      }
      env.changed();
    } catch (e) {
      if (!this.ac.signal.aborted) {
        this.result = undefined;
        this.outcome = { kind: "error", problem: problemV(calls.model, n.f, e) };
      }
    } finally {
      this.busy = false;
      this.changed();
    }
  }
}

/** A view that is open: what its page is, and what to do with what the webview says. */
export class Session {
  private roots: Binding[] = [];
  private registry = new Map<string, Binding>();
  private dirty = new Set<Binding>();
  private timer?: ReturnType<typeof setTimeout>;
  private ready = false;
  private calls?: Calls;
  private view?: ViewNode;
  private said?: string;
  private ended?: string;
  private failed?: ProblemV;
  private pageCmds = new Commands("page!");
  private kept = new Map<string, Record<string, unknown>>();
  /** How VS Code looks, as its webview last said. */
  private theme: ThemeV = { kind: "dark", tokens: {} };
  title: string;

  constructor(
    private readonly env: SessionEnv,
    private readonly out: (m: ToWebview) => void,
    title: string,
  ) {
    this.title = title;
  }

  private command(): CommandEnv {
    const { hub, facet, host } = this.env;
    return {
      hub, facet, host, calls: this.calls!,
      changed: () => {
        this.reload();
        this.env.changed?.();
      },
      ...(this.env.main ? { main: (f: string) => this.env.main!(f) } : {}),
    };
  }

  /** Draws a view; what an earlier one drew is let go. */
  show(calls: Calls, view: ViewNode, said?: string) {
    this.release();
    this.calls = calls;
    this.view = view;
    this.said = said;
    this.ended = this.failed = undefined;
    this.title = view.title;
    this.env.retitle?.(view.title);
    const env = this.command();
    const ctx: Ctx = {
      calls, env, kept: this.kept, lookups: new Lookups(calls, env.main && ((f) => env.main!(f))),
      changed: (b) => this.touch(b),
      embed: { env: this.env, theme: () => this.theme, post: (m) => this.out(m), fill: view.body.length === 1 ? view.body[0] : undefined },
      bind: (n, id) => {
        const b = this.make(ctx, n, id);
        this.registry.set(id, b);
        return b;
      },
    };
    this.roots = view.body.map((n, i) => ctx.bind(n, String(i)));
    this.retitle();
    for (const b of this.roots) b.start();
    this.send();
  }

  private make(x: Ctx, n: Node, id: string): Binding {
    switch (n.t) {
      case "section": return new Section(id, x, n);
      case "tabs": return new Tabs(id, x, n);
      case "collection": return new Collection(id, x, n);
      case "record": return new RecordB(id, x, n);
      case "content": return new ContentB(id, x, n);
      case "metric": return new MetricB(id, x, n);
      case "show": return new ShowB(id, x, n);
      case "form": case "action": return new FormB(id, x, n);
      case "embed": return new EmbedB(id, x, n);
      default: return new Plain(id, x, n);
    }
  }

  /** The view ended, or couldn't be had. */
  end(text: string, failed?: ProblemV) {
    this.ended = text;
    this.failed = failed;
    this.send();
  }

  private release() {
    for (const b of this.roots) b.stop();
    this.roots = [];
    this.registry.clear();
    this.dirty.clear();
  }

  /** The title of a thing's view, one that opens on a record and has no title of its own: the thing's, else the view's name in words. */
  private get thing(): string | undefined {
    const f = this.calls?.model.facets[this.env.facet];
    const r = this.roots[0];
    if (!f || this.view?.title !== f.title || !(r instanceof RecordB)) return undefined;
    return r.heading ?? (this.env.view ? words(this.env.view) : undefined);
  }

  /** Takes the title the view has now; whether it changed. */
  private retitle(): boolean {
    const t = this.thing ?? this.view?.title;
    if (t === undefined || t === this.title) return false;
    this.title = t;
    this.env.retitle?.(t);
    return true;
  }

  /** Whether the view has commands of its own, for the editor's title. */
  get hasActions(): boolean {
    return !!this.view?.actions.length;
  }

  /** Reads again what may have changed. */
  reload() {
    for (const b of this.roots) b.reload();
  }

  get page(): Page {
    const v = this.view;
    this.pageCmds = new Commands("page!");
    const f = this.calls?.model.facets[this.env.facet];
    return {
      title: this.title, ...(v?.summary ? { summary: v.summary } : {}),
      ...(this.thing && f ? { subtitle: [f.title, f.version && "v" + f.version].filter(Boolean).join(" ") } : f?.version ? { version: f.version } : {}),
      ...(this.said ? { said: this.said } : {}),
      actions: this.pageCmds.all(v?.actions ?? []),
      body: v ? this.roots.map(blockOf) : [{ t: "note", id: "opening", text: "Opening…" }],
      ...(this.ended ? { ended: this.ended } : {}), ...(this.failed ? { failed: this.failed } : {}),
    };
  }

  private send() {
    if (this.ready) this.out({ t: "page", page: this.page });
  }

  private touch(b: Binding) {
    if (!this.ready) return;
    this.dirty.add(b);
    this.timer ??= setTimeout(() => this.flush(), this.env.delay);
  }

  /** Sends the blocks that changed. */
  flush() {
    clearTimeout(this.timer);
    this.timer = undefined;
    if (this.retitle()) {
      this.dirty.clear();
      return this.send(); // the page's heading changed, so the page goes again
    }
    for (const b of this.dirty) if (this.registry.get(b.id) === b) this.out({ t: "block", block: blockOf(b) });
    this.dirty.clear();
  }

  /** What the webview said. */
  async receive(m: FromWebview): Promise<void> {
    if (m.t === "ready") {
      this.ready = true;
      this.retitle();
      return this.send();
    }
    if (m.t === "run") {
      const [at] = m.id.split("!");
      const node = (at === "page" ? this.pageCmds : this.registry.get(at)?.cmds)?.nodes.get(m.id);
      if (node && this.calls) await runCommand(this.command(), node);
      return;
    }
    if (m.t === "external") return this.env.host.external(m.url);
    if (m.t === "goto") return this.env.host.open({ hub: this.env.hub, facet: m.facet, view: m.view, ...(m.input ? { input: m.input } : {}) });
    if (m.t === "theme") {
      this.theme = m.theme;
      for (const b of this.registry.values()) b.theme?.(m.theme);
      return;
    }
    if ("id" in m) await this.registry.get(m.id)?.handle?.(m);
  }

  dispose() {
    clearTimeout(this.timer);
    this.release();
  }
}
