// The elements of an open view that wait for calls, held by the extension host: each keeps what its call answered and
// what the person did to it (searched, sorted, chose, entered), and says what to draw as a block. A part lasts as long
// as the plan has a node of its slot and sig (sparrow.heron.tools.vscode.hub_patches); a node that is the same but for
// what it holds is handed to `update`.
import { bridge, type Bridge } from "../../../../../go/cmd/sparrow/shell/code.js";
import {
  along, beginForm, bulkOf, checkForm, choose, contentOf, eachOf, entryOf, groupCommands, groupEntries, isChosen, keyed, lanes, lostAccess, metricOf, nest, present, recordOf,
  progressRead, reloadable, searchEntries, sortEntries, sortWay,
  type At, type Body, type CollectionNode, type ContentNode, type DisplayJson, type EmbedNode, type Entry, type Facet, type FormEntry, type FormNode, type InputNode,
  type LinkNode, type MetricNode, type Model, type Node, type RecordNode, type RecordView, type Schema, type ShowNode,
} from "../../../../../go/cmd/sparrow/shell/view.js";
import { badgeV, bodyV, choicesV, cmdOf, entryFields, entryParts, headingV, lookupAt, problemV, specOf } from "./blocks";
import { codeHost } from "./code";
import { CollectionFeed, optionsOf, Run } from "./feed";
import { codicon } from "./icons";
import type { Block, ChoiceV, EntryV, FieldV, FromWebview, Outcome, ShowItemV, Status, ThemeV } from "./protocol";
import type { Render, Scope } from "./session";

const done: Status = { state: "done" };
/** How many entries a collection draws before a person asks for more. */
export const shown = 50;

/** An element that waits for calls, or keeps what a person did to it. */
export abstract class Part<N extends Node = Node> {
  constructor(
    readonly id: string,
    public n: N,
    readonly scope: Scope,
  ) {}
  get model(): Model {
    return this.scope.calls.model;
  }
  protected changed = () => this.scope.s.touch();
  /** Makes its calls, once it is first drawn. */
  start(): void {}
  update(n: N): void {
    this.n = n;
  }
  abstract block(r: Render): Block;
  dispose(): void {}
  /** Reads again what a command that succeeded may have changed. */
  reload(): void {}
  handle?(m: FromWebview): Promise<void> | void;
  theme?(t: ThemeV): void;
  /** What a part of the same slot starts from, where it is drawn again. */
  keep?(): unknown;
}

/** Answers an entry of a key, by the key it asks with, with the things it may be (key_options). */
async function answerLookup(p: Part, f: Facet | undefined, entries: FormEntry[], m: Extract<FromWebview, { t: "lookup" }>) {
  const look = lookupAt(p.model, f, entries, m.entry);
  const got = look && (await p.scope.s.lookups().choices(look, m.text));
  if (got) p.scope.s.post({ t: "options", id: p.id, entry: m.entry, options: got.options, search: got.search });
}

/** The things the `options` of entries offer, by entry name, read once. */
async function choicesFor(p: Part, entries: FormEntry[]): Promise<Record<string, ChoiceV[]>> {
  const out: Record<string, ChoiceV[]> = {};
  for (const e of entries) if (e.options?.t === "collection") {
    const c = await optionsOf(p.scope.calls, e.options);
    if (c) out[e.name] = c;
  }
  return out;
}

// -- Collections.

type Memo = { local?: string; sort?: number; reverse?: boolean; chosen?: string[]; limit?: number; filters?: Record<string, unknown> };

export class CollectionPart extends Part<CollectionNode> {
  private feed: CollectionFeed;
  private local: string;
  private sort?: number;
  private reverse: boolean;
  private limit: number;
  /** The keys chosen where no state keeps them, for the commands on several. */
  private chosen: Set<string>;
  private options: Record<string, ChoiceV[]> = {};

  constructor(id: string, n: CollectionNode, scope: Scope, memo?: Memo) {
    super(id, n, scope);
    this.local = memo?.local ?? "";
    this.sort = memo?.sort;
    this.reverse = memo?.reverse ?? false;
    this.limit = memo?.limit ?? shown;
    this.chosen = new Set(memo?.chosen ?? []);
    this.feed = new CollectionFeed(scope.calls, n, this.changed, memo?.filters ?? {}, () => {
      for (const p of scope.s.parts.values()) {
        if (p.scope === scope && !id.startsWith(p.id + "/") && progressRead(p.n)) p.reload();
      }
    });
  }
  start() {
    void choicesFor(this, this.n.filters).then((o) => ((this.options = o), this.changed()));
    void this.feed.load();
  }
  update(n: CollectionNode) {
    if (this.n === n) return;
    this.n = n;
    this.feed.node = n;
    // The entries' commands read the state at hand: planned again for what it holds now.
    this.feed.entries = this.feed.entries.map((e, i) => entryOf(this.model, n, e.thing.value, i));
  }
  dispose() {
    this.feed.stop();
  }
  reload() {
    if (reloadable(this.n)) void this.feed.load(false);
  }
  keep(): Memo {
    return { local: this.local, sort: this.sort, reverse: this.reverse, chosen: [...this.chosen], limit: this.limit, filters: this.feed.filters };
  }

  /** The entries a person sees: narrowed by a search made here, in the order they chose. */
  private all(): Entry[] {
    const n = this.n;
    let out = this.feed.entries;
    if (!(n.query && n.me) && this.local) out = searchEntries(out, this.local);
    return sortEntries(this.model, n, out, this.sort, this.reverse);
  }
  private get selectable() {
    return !!this.n.select?.many || this.n.bulk.length > 0;
  }
  private isIn(e: Entry): boolean {
    return this.n.select ? isChosen(this.n, e, this.n.select.value) : e.key !== undefined && this.chosen.has(e.key);
  }

  block(r: Render): Block {
    const { n, feed, id } = this;
    const all = this.all();
    const draw = n.layout === "log" ? all.slice(-1000) : all.slice(0, this.limit);
    const positions = new Map(feed.entries.map((e, i) => [e, i]));
    const one = (e: Entry, children?: EntryV[]): EntryV => {
      const k = e.key ?? "#" + positions.get(e);
      const at = `${id}@${k}`;
      const each = n.each ? eachOf(this.model, n, e) : undefined;
      const open = e.open?.t === "link" ? e.open : undefined;
      return {
        ...entryParts(n.layout === "board" && e.status?.text === e.group?.text ? { ...e, status: undefined } : e), key: k, ...(open ? { opens: true } : {}), ...(this.isIn(e) ? { chosen: true } : {}),
        actions: r.cmds(this.scope, e.actions, at),
        ...(each?.length ? { each: r.nodes(this.scope, each, at) } : {}),
        ...(children?.length ? { children } : {}),
      };
    };
    let entries: EntryV[] = [];
    let lanesV, groupsV;
    if (n.layout === "board") {
      lanesV = lanes(n, draw).map((l, i) => ({
        title: l.text ?? "Other", ...(l.tone ? { tone: l.tone } : {}), ...(l.icon ? { icon: codicon(l.icon) } : {}),
        // On a board, a status that is the lane's says nothing more.
        entries: l.entries.map((e) => one(e)),
        actions: l.value === undefined ? [] : r.cmds(this.scope, groupCommands(this.model, n, l.value), `${id}#lane${i}`),
      }));
    } else if (n.group) {
      groupsV = groupEntries(n, draw).map((g, i) => ({
        title: g.text ?? "Other", ...(g.tone ? { tone: g.tone } : {}), entries: g.entries.map((e) => one(e)),
        actions: g.value === undefined ? [] : r.cmds(this.scope, groupCommands(this.model, n, g.value), `${id}#group${i}`),
      }));
    } else if (n.layout === "tree") {
      const rec = (t: ReturnType<typeof nest>[number]): EntryV => one(t.entry, t.children.map(rec));
      entries = nest(draw).map(rec);
    } else entries = (n.layout === "timeline" ? along(draw) : draw).map((e) => one(e));
    const picked = this.selectable ? all.filter((e) => this.isIn(e)) : [];
    const missing = feed.missing;
    const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);
    return {
      t: "collection", id, status: feed.status, layout: n.layout, density: n.density,
      columns: n.columns.map((c) => c.title), entries, ...(lanesV ? { lanes: lanesV } : {}), ...(groupsV ? { groups: groupsV } : {}),
      empty: missing.length ? `Set ${missing.map((e) => e.label).join(", ")} to list.` : (n.empty ?? "Nothing here yet."),
      choose: n.select ? (n.select.many ? "many" : "one") : this.selectable ? "many" : "none",
      ...(n.search || (n.query && n.me) ? { search: { text: n.query && n.me ? (feed.query ?? "") : this.local, remote: !!(n.query && n.me), hint: n.hint } } : {}),
      ...(n.sorts.length ? { sorts: { labels: n.sorts.map((s) => s.label), at: this.sort ?? -1, reverse: this.reverse, direction: sortWay(n, this.sort, this.reverse), columns: n.columns.map((c) => n.sorts.findIndex((s) => same(s.path, c.path))) } } : {}),
      ...(n.filters.length ? { filters: { entries: entryFields(this.model, n.f, n.filters, feed.filters, this.options), head: n.filters.some((e) => e.head) } } : {}),
      more: feed.next !== undefined, hidden: n.layout === "log" ? 0 : Math.max(0, all.length - draw.length), total: feed.entries.length,
      ...(n.add && n.add.t !== "note" ? { add: cmdOf(n.add, `${id}#add`, r.s.cmds, this.scope) } : {}),
      commands: r.cmds(this.scope, n.commands, `${id}#cmds`),
      ...(picked.length ? { bulk: { count: picked.length, cmds: r.cmds(this.scope, bulkOf(this.model, n, picked), `${id}#bulk`) } } : {}),
      ...(n.stream ? { live: true } : {}),
    };
  }

  async handle(m: FromWebview): Promise<void> {
    const n = this.n;
    switch (m.t) {
      case "search":
        this.limit = shown;
        if (n.query && n.me) return this.feed.search(m.text);
        this.local = m.text.trim();
        return this.changed();
      case "sort":
        this.sort = m.at < 0 ? undefined : m.at;
        this.reverse = m.at >= 0 && m.reverse;
        return this.changed();
      case "filter":
        this.limit = shown;
        return this.feed.filter(m.values);
      case "more":
        if (this.all().length > this.limit && n.layout !== "log") {
          this.limit += shown;
          return this.changed();
        }
        return this.feed.more();
      case "retry":
        return this.feed.load();
      case "lookup":
        return answerLookup(this, n.f, n.filters, m);
      case "choose": {
        const all = this.all();
        const keys = new Set(m.keys);
        const now = all.filter((e) => e.key !== undefined && (m.toggle ? this.isIn(e) !== keys.has(e.key) : keys.has(e.key)));
        if (n.select) return this.scope.set(n.select.state, choose(n, all, n.select.many ? now : now.slice(0, 1)));
        this.chosen = new Set(now.map((e) => e.key!));
        return this.changed();
      }
      case "open": {
        const e = this.feed.entries.find((x, i) => (x.key ?? "#" + i) === m.key);
        if (e?.open?.t === "link") return this.scope.s.follow(e.open, this.scope, { title: e.title });
        if (e && n.select) return this.handle({ t: "choose", id: m.id, keys: [m.key], toggle: n.select.many });
      }
    }
  }
}

// -- Records.

export class RecordPart extends Part<RecordNode> {
  private run: Run;
  rec?: RecordView;
  constructor(id: string, n: RecordNode, scope: Scope) {
    super(id, n, scope);
    this.run = new Run(scope.calls, n.f, this.changed, () => { this.rec = undefined; });
  }
  private read = (v?: unknown) => {
    this.rec = this.n.me ? recordOf(this.model, this.n, v) : recordOf(this.model, this.n);
  };
  start() {
    if (this.n.me) void this.run.go(this.n.me, this.n.input, this.read);
    else {
      this.read();
      this.run.set(done);
    }
  }
  update(n: RecordNode) {
    this.n = n;
    if (!n.me) this.read();
  }
  dispose() {
    this.run.stop();
  }
  reload() {
    if (this.n.me && reloadable(this.n)) void this.run.go(this.n.me, this.n.input, this.read, true);
  }
  handle(m: FromWebview) {
    if (m.t === "retry") this.start();
  }
  /** The record stands at the head of the page: it is the first element of a view with no title of its own (record_head). */
  get head(): boolean {
    return this.scope.headId === this.id;
  }
  block(r: Render): Block {
    const { id } = this;
    const rec = this.rec;
    const field = (f: RecordView["groups"][number]["fields"][number], at: string): FieldV => {
      switch (f.kind) {
        case "content": case "collection": return { label: f.label, kind: "block", block: r.node(this.scope, f.node, at) };
        case "url": return { label: f.label, kind: "url", href: f.href, text: String(f.value) };
        case "image": return { label: f.label, kind: "image", src: f.src };
        case "id": return { label: f.label, kind: "id", text: f.text };
        case "ref": return { label: f.label, kind: "ref", text: f.text, cmd: cmdOf(f.link, at, r.s.cmds, this.scope)! };
        case "badge": return { label: f.label, kind: "badge", badge: badgeV(f.badge) };
        default: return { label: f.label, kind: "value", tree: f.tree };
      }
    };
    return {
      t: "record", id, status: this.run.status, ...(rec ? { heading: headingV(rec.heading) } : {}), head: this.head,
      tiles: rec?.tiles.map((t) => ({ label: t.label, text: t.text, ...(t.tone ? { tone: t.tone } : {}) })) ?? [],
      groups: (rec?.groups ?? []).map((g, i) => ({
        ...(g.title ? { title: g.title } : {}), ...(this.n.groups?.[i]?.columns ? { columns: this.n.groups[i].columns } : {}),
        fields: g.fields.map((f, j) => field(f, `${id}/g${i}.${j}`)),
      })),
      actions: r.cmds(this.scope, rec?.actions ?? [], `${id}#acts`),
    };
  }
}

// -- Content and metrics.

export class ContentPart extends Part<ContentNode> {
  private run: Run;
  private body?: Body & { actions: Node[] };
  constructor(id: string, n: ContentNode, scope: Scope) {
    super(id, n, scope);
    this.run = new Run(scope.calls, n.f, this.changed, () => { this.body = undefined; });
  }
  private take(v: unknown, more: boolean) {
    const b = contentOf(this.model, this.n, v);
    if (!b) return;
    const old = this.body;
    // each item of a stream adds to the body
    this.body = more && old && old.kind === b.kind && "text" in old && "text" in b ? { ...b, text: old.text + b.text, size: old.size + b.size } : b;
  }
  start() {
    if (!this.n.me) {
      this.take(this.n.value, false);
      this.run.set(done);
    } else void this.run.go(this.n.me, this.n.input, (v) => this.take(v, this.n.stream), false, () => (this.body = undefined));
  }
  dispose() {
    this.run.stop();
  }
  reload() {
    if (this.n.me && reloadable(this.n) && !this.n.stream) void this.run.go(this.n.me, this.n.input, (v) => this.take(v, false), true);
  }
  block(r: Render): Block {
    return { t: "content", id: this.id, status: this.run.status, ...(this.body ? { body: bodyV(this.body) } : {}), actions: r.cmds(this.scope, this.body?.actions ?? [], `${this.id}#acts`), stream: this.n.stream };
  }
  handle(m: FromWebview) {
    const b = this.body;
    if (m.t === "retry") return this.start();
    if (m.t !== "save" || !b || b.kind !== "binary") return;
    const data = b.bytes ? Uint8Array.from(Buffer.from(b.data, "base64")) : new TextEncoder().encode(b.data);
    return this.scope.s.env.host.save({ name: this.n.f.title + (extensions[b.type] ?? ".bin"), data });
  }
}

const extensions: Record<string, string> = { "application/pdf": ".pdf", "application/zip": ".zip", "application/json": ".json", "text/plain": ".txt" };

export class MetricPart extends Part<MetricNode> {
  private run: Run;
  private value?: ReturnType<typeof metricOf>;
  constructor(id: string, n: MetricNode, scope: Scope) {
    super(id, n, scope);
    this.run = new Run(scope.calls, n.f, this.changed, () => { this.value = undefined; });
  }
  private take = (v: unknown) => (this.value = metricOf(this.model, this.n, v) ?? this.value);
  start() {
    if (this.n.me) void this.run.go(this.n.me, this.n.input, this.take);
    else {
      this.take(this.n.value);
      this.run.set(done);
    }
  }
  dispose() {
    this.run.stop();
  }
  reload() {
    if (this.n.me && reloadable(this.n)) void this.run.go(this.n.me, this.n.input, this.take, true);
  }
  handle(m: FromWebview) {
    if (m.t === "retry") this.start();
  }
  block(): Block {
    const v = this.value;
    return { t: "metric", id: this.id, status: this.run.status, label: v?.label ?? this.n.label, ...(v ? { text: v.text } : {}), ...(v?.tone ? { tone: v.tone } : {}), ...(v?.share === undefined ? {} : { share: v.share }) };
  }
}

// -- Values as a display says.

/** The items a display of a call's result or stream keeps (sparrow.views.rendering.watched). */
export class ShowState {
  private head?: string[];
  private list = true;
  private items = new Map<string, ReturnType<typeof present>["blocks"]>();
  private seq = 0;

  constructor(
    private readonly model: () => Model,
    private readonly f: Facet,
    private readonly schema: Schema,
    private readonly display: DisplayJson | undefined,
    private readonly at: At,
  ) {}

  clear() {
    const hadItems = this.items.size > 0;
    this.items.clear();
    this.seq = 0;
    return hadItems;
  }
  /** A stream opened again: with no key, what it drew is drawn anew by its first item, so no item shows twice. */
  reopened() {
    if (!this.display?.key) this.items.clear();
  }
  /** What a result, or an item of a stream, adds. */
  add(x: unknown) {
    const m = this.model();
    const k: { key?: string; remove?: string } | undefined = this.display?.key ? keyed(m, this.schema, x, this.display) : {};
    if (!k) return; // draws nothing
    if (k.remove !== undefined) {
      this.items.delete("k" + k.remove);
      return;
    }
    if (this.display?.latest) this.items.clear();
    const p = present(m, this.f, this.schema, x, this.display, this.at);
    this.head = p.head;
    this.list = !!p.list;
    this.items.set(k.key !== undefined ? "k" + k.key : "#" + this.seq++, p.blocks);
  }
  block(id: string, status: Status, r: Render, scope: Scope): Block {
    const items: ShowItemV[] = [...this.items].flatMap(([k, bs]) => bs.map((b, j) => ({
      ...(b.tree ? { tree: b.tree } : {}), ...(b.cells ? { cells: b.cells } : {}), each: r.nodes(scope, b.each, `${id}/${k}.${j}`),
    })));
    return { t: "show", id, status, ...(this.head ? { head: this.head } : {}), items, list: this.list, keyed: !!this.display?.key };
  }
}

export class ShowPart extends Part<ShowNode> {
  private run: Run;
  private state: ShowState;
  private refreshed = false;
  constructor(id: string, n: ShowNode, scope: Scope) {
    super(id, n, scope);
    this.run = new Run(scope.calls, n.f, this.changed, () => { this.state.clear(); });
    this.state = new ShowState(() => this.model, n.f, n.schema, n.display, n.at);
  }
  private take = (v: unknown) => {
    if (!this.n.me?.outStream) this.refreshed = this.state.clear();
    this.state.add(v);
  };
  start() {
    if (this.n.me) void this.run.go(this.n.me, this.n.input, this.take, false, () => this.state.reopened());
    else {
      this.take(this.n.value);
      this.run.set(done);
    }
  }
  update(n: ShowNode) {
    this.n = n;
  }
  dispose() {
    this.run.stop();
  }
  reload() {
    if (this.n.me && reloadable(this.n)) void this.run.go(this.n.me, this.n.input, this.take, true);
  }
  handle(m: FromWebview) {
    if (m.t === "retry") this.start();
  }
  block(r: Render): Block {
    if (this.refreshed) {
      r.refreshed.add(this.id + "/");
      this.refreshed = false;
    }
    return this.state.block(this.id, this.run.status, r, this.scope);
  }
}

/** A call's result, drawn by the display of the action or form that made it, as a dialog shows it. */
export class ResultPart extends Part<FormNode> {
  protected state: ShowState;
  status: Status = done;
  constructor(id: string, n: FormNode, scope: Scope, result?: { value: unknown }) {
    super(id, n, scope);
    this.state = new ShowState(() => this.model, n.f, n.me!.output, n.result, n.at);
    if (result) this.state.add(result.value);
  }
  block(r: Render): Block {
    return this.state.block(this.id, this.status, r, this.scope);
  }
}

// -- An entry of the view's state.

export class InputPart extends Part<InputNode> {
  private options?: ChoiceV[];
  start() {
    const o = this.n.options;
    if (o?.t === "collection") void optionsOf(this.scope.calls, o).then((c) => ((this.options = c), this.changed()));
  }
  block(): Block {
    const n = this.n;
    const spec = this.options
      ? { k: "choice" as const, options: this.options }
      : n.choices
        ? { k: "choice" as const, options: choicesV(n.choices) }
        : specOf(this.model, n.schema, n.control, 0, undefined, "", { min: n.min, max: n.max, step: n.step });
    return {
      t: "input", id: this.id,
      entry: { name: n.name, label: n.label ?? "", ...(n.help ? { help: n.help } : {}), ...(n.placeholder ? { placeholder: n.placeholder } : {}), required: true, spec, bound: true },
      ...(n.value === undefined ? {} : { value: n.value }),
    };
  }
  handle(m: FromWebview) {
    if (m.t === "set") this.scope.set(this.n.name, m.value);
  }
}

// -- Forms.

/** A form's entries and its buttons: where it stands, or in a dialog, a sheet or a page, with its steps one at a time and its `load` for the values it starts from. */
export class FormPart extends Part<FormNode> {
  private status: Status;
  private edit?: FormNode;
  private created = 0;
  private start0: Record<string, unknown>;
  private reading?: AbortController;
  private options: Record<string, ChoiceV[]> = {};
  private step = 0;
  private out?: Outcome;
  private result?: { state: ShowState; status: Status };
  private busy = false;
  private ac = new AbortController();

  constructor(
    id: string,
    n: FormNode,
    scope: Scope,
    /** It is presented over the view, and closed once its call succeeds; `entered` are values it starts from. */
    private readonly o: { presented?: boolean; entered?: Record<string, unknown>; out?: Outcome } = {},
  ) {
    super(id, n, scope);
    this.status = n.load ? { state: "loading" } : done;
    this.start0 = { ...(n.start ?? {}), ...(o.entered ?? {}) };
    this.out = o.out;
  }
  private get entries(): FormEntry[] {
    return this.n.steps ? this.n.steps.flatMap((s) => s.entries) : this.n.entries;
  }
  start() {
    void choicesFor(this, this.entries).then((o) => ((this.options = o), this.changed()));
    void this.load();
  }
  private async load() {
    const { n } = this;
    if (!n.load) return;
    this.reading?.abort();
    this.reading = new AbortController();
    const { signal } = this.reading;
    try {
      const r = await this.scope.calls.call(n.load.me, n.load.input, signal);
      if (signal.aborted) return;
      this.edit = beginForm(this.model, n, { schema: n.load.me.output, value: r });
      this.start0 = { ...this.edit.start, ...(this.o.entered ?? {}) };
      this.status = done;
    } catch (e) {
      if (signal.aborted) return;
      this.status = { state: "error", error: problemV(this.model, n.f, e) };
    }
    this.changed();
  }
  dispose() {
    this.reading?.abort();
    this.ac.abort();
  }
  reload() {
    if (this.n.load && !this.o.presented) void this.load();
  }
  block(r: Render): Block {
    const { n } = this;
    const out: Outcome | undefined = this.result ? { kind: "result", block: this.result.state.block(this.id + "/out", this.result.status, r, this.scope) } : this.out;
    return {
      t: "form", id: this.id, label: n.label, ...(n.icon ? { icon: codicon(n.icon) } : {}), ...(n.summary ? { summary: n.summary } : {}),
      ...(n.prompt && !this.o.presented ? { prompt: true } : {}),
      ...(this.created ? { created: this.created } : {}),
      submit: n.submit ?? n.label, emphasis: n.emphasis,
      entries: this.status.state === "done" ? entryFields(this.model, n.f, this.entries, this.start0, this.options) : [],
      ...(n.steps ? { steps: n.steps.map((s, i) => ({ title: s.title ?? `Step ${i + 1}`, ...(s.summary ? { summary: s.summary } : {}) })) } : {}),
      step: this.step, status: this.status, ...(n.enabled ? {} : { disabled: true }), ...(out ? { out } : {}), ...(this.o.presented ? { presented: true } : {}),
    };
  }
  async handle(m: FromWebview) {
    const { n } = this;
    switch (m.t) {
      case "submit": return this.submit(m.entered);
      case "back":
        this.step = Math.max(0, this.step - 1);
        this.out = undefined;
        return this.changed();
      case "set": {
        const e = this.entries.find((x) => x.name === m.entry);
        if (e?.state !== undefined) this.scope.set(e.state, m.value);
        return;
      }
      case "lookup": return answerLookup(this, n.f, this.entries, m);
      case "retry": return this.load();
    }
  }
  private async submit(entered: Record<string, unknown>) {
    const { n } = this;
    const s = this.scope.s;
    if (this.busy || !n.enabled || this.status.state !== "done") return;
    const last = !n.steps || this.step >= n.steps.length - 1;
    const bad = checkForm(this.model, n, entered, n.steps ? this.step : undefined);
    this.result = undefined;
    if (bad.length) {
      this.out = { kind: "invalid", messages: bad.map((b) => [...b.at, b.msg].join(" ")) };
      return this.changed();
    }
    if (!last) {
      this.step++;
      this.out = undefined;
      return this.changed();
    }
    if (n.confirm && !(await s.env.host.confirm(n.confirm, n.label, n.emphasis === "danger"))) return;
    if (this.ac.signal.aborted || this.busy || !this.n.enabled || this.n.confirm !== n.confirm) return;
    this.busy = true;
    this.out = { kind: "running" };
    this.changed();
    try {
      const got = await s.call(this.edit ?? n, entered, this.ac.signal);
      this.out = undefined;
      if (got.kind === "stream") {
        const r = (this.result = { state: new ShowState(() => this.model, n.f, n.me!.output, n.result, n.at), status: { state: "live" } as Status });
        this.changed();
        for await (const x of got.items) {
          r.state.add(x);
          this.changed();
        }
        r.status = done;
      } else if (got.show !== undefined) {
        (this.result = { state: new ShowState(() => this.model, n.f, n.me!.output, n.result, n.at), status: done }).state.add(got.show);
      }
      const shows = !!this.result;
      if (!this.o.presented && n.clearOnCreate) this.created++;
      else if (!this.o.presented && !shows) this.out = { kind: "done", text: s.doneText(n) };
      this.busy = false;
      s.succeeded(n, this.scope, got.kind === "done" ? got.result : undefined, { say: !shows || !!n.then, close: this.o.presented && !shows ? this.id : undefined });
    } catch (e) {
      if (!this.ac.signal.aborted) {
        this.out = { kind: "error", problem: problemV(this.model, n.f, e) };
        s.failure(n, this.scope);
      }
    } finally {
      this.busy = false;
      this.changed();
    }
  }
}

// -- Embeds.

/** A web asset of the facet in a frame, with the bridge its code asks the host through, or what the view draws where it doesn't run (sparrow.views.code.running). */
export class EmbedPart extends Part<EmbedNode> {
  // A new bridge needs a new frame, even for the same asset in the same slot.
  private static sequence = 0;
  readonly frameId = this.id + "/~frame" + ++EmbedPart.sequence;
  private status: Status = { state: "loading" };
  private src?: string;
  private height?: number;
  private link?: Bridge;
  private gone = new AbortController();

  constructor(id: string, n: EmbedNode, scope: Scope) {
    super(id, n, scope);
    this.height = n.height;
  }
  start() {
    const { n, scope } = this;
    const s = scope.s;
    const f = scope.f;
    const frame = s.env.embeds?.frame;
    if (!n.asset || !f || !frame) return this.settle();
    frame(f, n.asset).then(
      (src) => this.settle(src),
      (e) => {
        const p = problemV(this.model, f, e);
        s.env.host.fail(`${f.title}: can't run ${n.web}: ${p.detail || p.title}`, p.signIn ? s.env.hub : undefined);
        this.settle();
      },
    );
  }
  private settle(src?: string) {
    if (this.gone.signal.aborted) return;
    this.src = src;
    this.status = done;
    this.changed();
  }
  dispose() {
    this.gone.abort();
    this.link?.close();
  }
  block(r: Render): Block {
    const { n } = this;
    return {
      t: "embed", id: this.frameId, status: this.status, title: n.web, ...(this.src ? { src: this.src } : {}), ...(this.height === undefined ? {} : { height: this.height }),
      fill: this.scope.fills === n || (this.scope.fills?.slot !== undefined && this.scope.fills.slot === (n as Node).slot), fallback: this.src || this.status.state === "loading" ? [] : r.nodes(this.scope, n.fallback, this.id + "/or"),
    };
  }
  /** A bridge for the frame as it is now, with its code's calls made as the person. */
  private connect(): Bridge {
    const { n, frameId: id, scope } = this;
    const s = scope.s;
    this.link?.close();
    return (this.link = bridge(
      codeHost({
        hub: s.env.hub, facet: scope.facet, asset: n.web, view: s.env.view ?? "", input: n.input, item: n.item,
        calls: () => scope.calls, host: s.env.host, state: s.env.embeds!.state, theme: () => s.theme, signal: this.gone.signal,
        resize: (height) => {
          this.height = height;
          s.post({ t: "resize", id, height });
        },
      }),
      (msg) => s.post({ t: "frame", id, msg }),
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

// -- Another view where its link stands.

/** A view a link opens where it stands (`present: inline`), or in a dialog or a sheet: its own state and calls, from the hub's stream of it. */
export class SubviewPart extends Part<LinkNode> {
  readonly child: Scope;
  private status: Status = { state: "loading" };
  private ac = new AbortController();
  constructor(id: string, n: LinkNode, scope: Scope) {
    super(id, n, scope);
    this.child = scope.s.scope(n.facet ?? scope.facet, id, n.input ? (n.input.type === undefined ? { value: n.input.value } : { type: n.input.type, value: n.input.value }) : undefined);
  }
  start() {
    void this.serve();
  }
  private async serve() {
    const { n, child } = this;
    const { signal } = this.ac;
    const s = this.scope.s;
    const views = s.env.views;
    try {
      if (!views) throw new Error("This view can't open another here.");
      for await (const got of views(child.facet, n.view, child.input, signal)) {
        if (signal.aborted) return;
        child.take(got.calls, got.view, got.patch);
        this.status = { state: "live" };
        this.changed();
      }
      if (!signal.aborted) this.status = { state: "ended" };
    } catch (e) {
      if (signal.aborted) return;
      this.status = { state: "error", error: problemV(this.model, child.f, e) };
      if (lostAccess(this.status.error)) child.withdraw();
    }
    this.changed();
  }
  dispose() {
    this.ac.abort();
    this.child.dispose();
  }
  handle(m: FromWebview) {
    if (m.t === "retry") {
      this.ac.abort();
      this.ac = new AbortController();
      this.status = { state: "loading" };
      void this.serve();
    }
  }
  get title(): string {
    return this.child.plan?.title ?? this.n.label;
  }
  block(r: Render): Block {
    const p = this.child.plan;
    return {
      t: "view", id: this.id, title: this.title, status: p && this.status.state !== "error" ? done : this.status,
      actions: p ? r.cmds(this.child, p.actions, `${this.id}#head`) : [], body: p ? r.nodes(this.child, p.body, this.id) : [],
    };
  }
}
