// An open view, held by the extension host (sparrow.heron.tools.vscode.hub_open, hub_live): the view the hub serves, its
// state, the plan view.js makes of them, and the parts that make the calls its elements name. Each change plans the view
// again and sends the page as blocks; the webview keeps what it drew for every block of the same id, so what a person
// entered, chose and scrolled stays (hub_patches). Nothing here touches VS Code, so the tests compare the messages.
import {
  ViewReads, applyWrites, carryState, checkForm, fileName, formInput, initialState, kind, lostAccess, markdown, patchView, planView, reloadable, shape, thenLink, writeState,
  type CodeEntry, type Download, type Facet, type FormNode, type LinkNode, type Node, type PatchJson, type State, type Typed, type ViewJson, type ViewNode, type WriteJson, type At,
} from "../../../../../go/cmd/sparrow/shell/view.js";
import { downloadTarget } from "./download";
import { cmdOf, cmdsOf, headingV, problemV, type Registered } from "./blocks";
import type { State as CodeState } from "./code";
import { askNative, type Host } from "./commands";
import { Lookups } from "./feed";
import type { Calls, Served } from "./hub";
import { codicon } from "./icons";
import {
  CollectionPart, ContentPart, EmbedPart, FormPart, InputPart, MetricPart, RecordPart, ResultPart, ShowPart, SubviewPart, type Part,
} from "./parts";
import type { Block, Cmd, CrumbV, FromWebview, Overlay, Page, ProblemV, ThemeV, ToWebview } from "./protocol";
import type { OpenTarget } from "./target";

/** What an editor keeps of a view across a reload of the window: the values of its state, what its parts kept and where it was scrolled. */
export interface Memo {
  state?: Record<string, unknown>;
  ui?: Record<string, unknown>;
  scroll?: number;
}

export interface SessionEnv {
  hub: string;
  facet: string;
  host: Host;
  itemTitle?: string;
  /** The name of the view, where it is one the hub serves. */
  view?: string;
  /** How long a change waits for the next before it's sent, in milliseconds. */
  delay: number;
  /** The title the editor shows, once it changes. */
  retitle?(title: string): void;
  /** A command of the view succeeded, and so may have changed what other views and the tree show. */
  changed?(): void;
  /** What the web assets of its embeds run with; without it they aren't run, and their fallbacks are drawn. */
  embeds?: {
    /** The address a web asset's frame loads from once the person lets it run; none where it doesn't run. */
    frame(f: Facet, e: CodeEntry): Promise<string | undefined>;
    /** What code keeps across runs. */
    state: CodeState;
  };
  /** The main view of a facet of the hub, where an entry of a key finds the things it offers (key_options). */
  main?(facet: string): Promise<ViewJson | undefined>;
  /** The views of a facet as the hub serves them, for a view opened where its link stands or in a dialog. */
  views?(facet: string, view: string, input: { type?: number; value: unknown } | undefined, signal: AbortSignal): AsyncIterable<Served>;
  /** What to keep of the view, whenever it changes. */
  remember?(memo: Memo): void;
  /** What was kept of it before. */
  memo?: Memo;
  /** The values of the state to start from, as a location's text holds them. */
  state?: Record<string, unknown>;
  /** The element variants the webview draws, by which a stack's enhancement is chosen; view.js's `RENDERS`, all it plans, where none. */
  supports?: ReadonlySet<string>;
}

/** A planned view: the root page's, or that of a view drawn where its link stands or in a dialog. */
export class Scope {
  view?: ViewJson;
  plan?: ViewNode;
  state?: State;
  calls!: Calls;
  item?: Typed;
  error?: string;
  /** The id of the record that stands at the head of the page (record_head). */
  headId?: string;
  /** The element that fills the view, where it is alone in it. */
  fills?: Node;
  private start?: Record<string, unknown>;
  private reads?: ViewReads;
  private replanning = false;

  constructor(
    readonly s: Session,
    readonly facet: string,
    /** The id of the element this view is drawn in; empty for the page. */
    readonly at: string,
    readonly input?: { type?: number; value: unknown },
    start?: Record<string, unknown>,
  ) {
    this.start = start;
  }

  get f(): Facet | undefined {
    return this.calls?.model.facets[this.facet];
  }

  /** A view the hub served: whole, its state carried over from the one before, or changed by `patch`, its sets made in the state. */
  take(calls: Calls, view: ViewJson, patch?: PatchJson[], item?: Typed) {
    this.calls = calls;
    if (item) this.item = item;
    if (patch && this.view && this.state) {
      const r = patchView(this.view, patch);
      this.view = r.view;
      for (const x of r.sets) if (this.state[x.name]) this.state = writeState(this.state, x.name, x.value);
      return this.replan();
    }
    this.view = view;
    const f = this.f;
    if (!f) return this.fail(`the hub has no facet ${this.facet}`);
    const init = initialState(calls.model, f, view, this.input);
    if (init.state === undefined) return this.fail(`The view's state doesn't resolve: ${init.error}`);
    let old = this.state;
    if (!old && this.start) {
      // The values a location or an editor kept, as the state's own where it declares them.
      old = {};
      for (const [name, v] of Object.entries(this.start)) if (init.state[name] && v !== undefined) old[name] = { ...init.state[name], value: v };
      this.start = undefined;
    }
    this.state = carryState(calls.model, old, init.state);
    this.replan();
  }

  /**
   * The named reads of the view (sparrow.views.reactive.dependencies): one set while it stays open, shared by every plan
   * of it, which plans the view again once a read answers. Answers that come together are planned once.
   */
  private readsOf(): ViewReads | undefined {
    if (this.s.closed) return undefined;
    if (!this.reads) {
      this.reads = new ViewReads((me, input, signal) => this.calls.call(me, input, signal), () => {
        if (this.replanning) return;
        this.replanning = true;
        queueMicrotask(() => {
          this.replanning = false;
          if (this.reads && !this.s.closed) this.replan();
        });
      });
      this.s.readers.add(this);
    }
    return this.reads;
  }

  /** The named reads made again: those `names` names, or all of them. */
  refresh(names?: string[]) {
    this.reads?.refresh(names);
  }

  /** The view's reads stop, and what they answered is let go. */
  dispose() {
    this.reads?.dispose();
    this.reads = undefined;
    this.s.readers.delete(this);
  }

  /** The hub no longer serves this view to the caller. Keep the selection for a retry. */
  withdraw() {
    this.dispose(); // what was read is no longer the caller's to see
    this.plan = this.view = this.item = this.headId = this.fills = undefined;
    this.error = undefined;
    for (const [id, r] of this.s.cmds) if (r.scope === this) this.s.cmds.delete(id);
    for (const p of [...this.s.parts.values()]) if (p.scope === this) this.s.retire(p);
  }

  /** A view given whole, with nothing to read from the hub: a form or a result in an editor of its own. */
  fixed(calls: Calls, plan: ViewNode) {
    this.calls = calls;
    this.plan = plan;
    this.state = plan.state;
    this.headId = undefined;
    this.fills = undefined;
  }

  private fail(text: string) {
    this.error = text;
    this.s.touch();
  }

  /** Plans the view again for the state it has now. */
  replan() {
    const { view, f } = this;
    if (!view || !f) return;
    try {
      this.plan = planView(this.calls.model, f, view, this.input, this.state, this.item, this.s.env.supports, this.readsOf());
      this.state = this.plan.state;
      this.error = undefined;
      const first = this.plan.body[0];
      // A view with no title of its own whose first element is a record: the thing's view, headed by it.
      this.headId = !this.at && view.title === undefined && first?.t === "record" ? `b/${first.slot ?? "n0"}` : undefined;
      this.fills = this.plan.body.length === 1 ? this.plan.body[0] : undefined;
    } catch (e) {
      this.error = e instanceof Error ? e.message : String(e);
    }
    this.s.touch(true);
  }

  /** The state with one value written, and the view planned again for what reads it. */
  set(name: string, value: unknown) {
    // A second link can arrive before the first view. Use the latest
    // selection when the view declares the state's name and type.
    if (!this.state) {
      this.start = { ...this.start, [name]: value };
      return;
    }
    if (!this.state[name]) return;
    this.state = writeState(this.state, name, value);
    this.replan();
  }

  /** The writes of an action or a form, in order, with `at` at hand; whether they were made. */
  apply(writes: WriteJson[] | undefined, at?: At): boolean {
    if (!writes?.length || !this.state) return true;
    const r = applyWrites(this.calls.model, this.state, writes, at);
    if (r.error !== undefined) {
      this.s.env.host.fail(`The view can't keep what it was told: ${r.error}`);
      return false;
    }
    this.state = r.state;
    this.replan();
    return true;
  }

  /** The values of the state that hold something, by name. */
  values(): Record<string, unknown> {
    return Object.fromEntries(Object.entries(this.state ?? {}).filter(([, v]) => v.value !== undefined).map(([k, v]) => [k, v.value]));
  }
}

const linkTarget = (n: LinkNode) => [n.facet, n.view, n.input?.type, n.input?.value, n.url];

/** One drawing of the page: the blocks of its nodes, the parts that stand for the nodes that make calls, and the commands it drew. */
export class Render {
  loading = false;
  failed = false;
  readonly seen = new Set<string>();
  readonly fresh: Part[] = [];
  readonly refreshed = new Set<string>();
  constructor(readonly s: Session) {}

  cmds(scope: Scope, nodes: Node[], prefix: string): Cmd[] {
    return cmdsOf(nodes, prefix, this.s.cmds, scope);
  }

  nodes(scope: Scope, nodes: Node[], prefix: string): Block[] {
    return nodes.map((n, i) => this.node(scope, n, `${prefix}/${n.slot ?? "n" + i}`));
  }

  /** A node's block; one that can't be drawn is a note in its place, and the rest of the view stands (call_errors). */
  node(scope: Scope, n: Node, id: string): Block {
    try {
      const block = this.draw(scope, n, id);
      if ("status" in block) {
        this.loading ||= block.status.state === "loading";
        this.failed ||= block.status.state === "error";
      }
      return block;
    } catch (e) {
      return { t: "note", id, text: `This can't be drawn: ${e instanceof Error ? e.message : String(e)}` };
    }
  }

  /** The part of a node: the one drawn for the same slot where it is the same node, else a new one. */
  private part<N extends Node>(scope: Scope, n: N, id: string, make: (memo: unknown) => Part<N>): Part<N> {
    const s = this.s;
    // A parent can change without changing a read, an inline target or
    // a pending create. Keep their results and drafts. CollectionPart
    // replans the entries' actions against the new parent.
    const sig = n.t === "collection" && n.me && !n.stream && !n.filters.length
      ? JSON.stringify([n.t, n.f.name, n.me.id, n.input, n.path, n.key, n.query, n.page]) :
      n.t === "link" ? JSON.stringify(linkTarget(n)) :
      n.t === "form" && n.clearOnCreate ? n.entries[0].name :
      n.sig ?? JSON.stringify([n.t, (n as { me?: { id: number } }).me?.id, (n as { input?: unknown }).input, (n as { value?: unknown }).value]);
    let p = s.parts.get(id) as (Part<N> & { sig?: string }) | undefined;
    if (p && p.n.t === n.t && p.sig === sig && p.scope === scope) p.update(n);
    else {
      if (p) s.retire(p);
      p = make(s.ui.get(id)) as Part<N> & { sig?: string };
      p.sig = sig;
      s.parts.set(id, p);
      this.fresh.push(p);
    }
    this.seen.add(id);
    return p;
  }

  private draw(scope: Scope, n: Node, id: string): Block {
    const s = this.s;
    switch (n.t) {
      case "note": return { t: "note", id, text: n.text };
      case "text": return { t: "text", id, role: n.role, md: markdown(n.text) };
      case "notice": return { t: "notice", id, tone: n.tone, ...(n.title ? { title: n.title } : {}), md: markdown(n.text), actions: this.cmds(scope, n.actions, id + "#acts") };
      case "section": {
        const open = !n.collapsed || (s.ui.get(id) as { open?: boolean } | undefined)?.open === true;
        return {
          t: "section", id, ...(n.title ? { title: n.title } : {}), ...(n.summary ? { summary: n.summary } : {}), ...(n.icon ? { icon: codicon(n.icon) } : {}),
          ...(n.emphasis ? { emphasis: n.emphasis } : {}), folds: n.collapsed, open, actions: this.cmds(scope, n.actions, id + "#acts"), body: open ? this.nodes(scope, n.body, id) : [],
        };
      }
      case "tabs": {
        const ids = n.tabs.map((t) => (t as { id?: string }).id);
        const memo = (s.ui.get(id) as { at: number; mounted: number[] } | undefined) ?? { at: 0, mounted: [] };
        let at = n.state ? ids.indexOf(n.state.value) : -1;
        if (at < 0) at = Math.max(0, Math.min(memo.at, n.tabs.length - 1));
        const mounted = new Set([...memo.mounted, at]);
        s.ui.set(id, { at, mounted: [...mounted] });
        s.tabs.set(id, { scope, n });
        return {
          t: "tabs", id, at,
          tabs: n.tabs.map((t, i) => ({ title: t.title ?? `Tab ${i + 1}`, ...(t.icon ? { icon: codicon(t.icon) } : {}), ...(mounted.has(i) ? { body: this.nodes(scope, t.body, `${id}/${(t as Node).slot ?? i}`) } : {}) })),
        };
      }
      case "stack": return { t: "stack", id, axis: n.axis, wrap: n.wrap, ...(n.align ? { align: n.align } : {}), ...(n.justify ? { justify: n.justify } : {}), density: n.density, body: this.nodes(scope, n.body, id) };
      case "grid": return { t: "grid", id, ...(n.columns ? { columns: n.columns } : {}), tile: n.tile, density: n.density, body: this.nodes(scope, n.body, id) };
      case "card": {
        const open = n.open?.t === "link" ? cmdOf(n.open, id + "#open", s.cmds, scope) : undefined;
        return {
          t: "card", id, ...(n.title ? { title: n.title } : {}), ...(n.summary ? { summary: n.summary } : {}), ...(n.icon ? { icon: codicon(n.icon) } : {}),
          ...(n.emphasis ? { emphasis: n.emphasis } : {}), ...(open ? { open } : {}), actions: this.cmds(scope, n.actions, id + "#acts"), body: this.nodes(scope, n.body, id),
        };
      }
      case "split": return { t: "split", id, panes: n.panes.map((p, i) => { const pid = `${id}/${(p as Node).slot ?? i}`; return { id: pid, ...(p.title ? { title: p.title } : {}), ...(p.width ? { width: p.width } : {}), body: this.nodes(scope, p.body, pid) }; }) };
      case "pane": return { t: "stack", id, axis: "vertical", wrap: false, density: "regular", body: this.nodes(scope, n.body, id) };
      case "divider": return { t: "divider", id, ...(n.label ? { label: n.label } : {}) };
      case "icon": return { t: "icon", id, icon: codicon(n.name), ...(n.tone ? { tone: n.tone } : {}), ...(n.label ? { label: n.label } : {}) };
      case "media": return { t: "media", id, ...(n.url ? { url: n.url } : {}), kind: n.kind, alt: n.alt, size: n.size };
      case "menu": case "action": return { t: "command", id, cmd: cmdOf(n, id, s.cmds, scope)! };
      case "link":
        if (n.present === "inline" && !n.url) return this.part(scope, n, id, () => new SubviewPart(id, n, scope)).block(this);
        return { t: "command", id, cmd: cmdOf(n, id, s.cmds, scope)! };
      case "form":
        if (n.present !== "inline") return { t: "command", id, cmd: cmdOf(n, id, s.cmds, scope)! };
        id = s.controlId(scope, n, id);
        return this.part(scope, n, id, () => new FormPart(id, n, scope)).block(this);
      case "input": return this.part(scope, n, id, () => new InputPart(id, n, scope)).block(this);
      case "collection": return this.part(scope, n, id, (memo) => new CollectionPart(id, n, scope, memo as never)).block(this);
      case "record": return this.part(scope, n, id, () => new RecordPart(id, n, scope)).block(this);
      case "content": return this.part(scope, n, id, () => new ContentPart(id, n, scope)).block(this);
      case "metric": return this.part(scope, n, id, () => new MetricPart(id, n, scope)).block(this);
      case "show": return this.part(scope, n, id, () => new ShowPart(id, n, scope)).block(this);
      case "embed": return this.part(scope, n, id, () => new EmbedPart(id, n, scope)).block(this);
    }
    return { t: "note", id, text: `This can't be drawn here: ${(n as Node).t}.` };
  }
}

/** What a form's or an action's call gave: a stream to draw as it comes, or its result, with what to show of it. */
type Called = { kind: "stream"; items: AsyncIterable<unknown> } | { kind: "done"; result: unknown; show?: unknown };

/** What a person reads once a call of an effect succeeded. */
const doneWords: Record<string, string> = { create: "Created", update: "Saved", delete: "Deleted", run: "Done", read: "Done" };

interface Over {
  id: string;
  kind: Overlay["kind"];
  title: string;
  icon?: string;
  part: Part;
}

/** A view that is open: what its page is, and what to do with what the webview says. */
export class Session {
  readonly root: Scope;
  /** The parts drawn, by the id of their block. */
  readonly parts = new Map<string, Part>();
  /** The commands drawn, by id. */
  readonly cmds = new Map<string, Registered>();
  private readonly controls = new Map<string, { target: string; id: string }>();
  /** What the person did to blocks that hold no part, and what parts let go of kept, by id. */
  readonly ui = new Map<string, unknown>();
  /** The tabs drawn, by id, for a choice of one to write the state. */
  readonly tabs = new Map<string, { scope: Scope; n: Extract<Node, { t: "tabs" }> }>();
  /** The views of the page, its own and those drawn in it, that hold named reads. */
  readonly readers = new Set<Scope>();
  private overlays: Over[] = [];
  // A preview panel can outlive its session. Its old controls must never
  // match those of the next target while that target is opening.
  private static seq = 0;
  private timer?: ReturnType<typeof setTimeout>;
  private ready = false;
  private readonly lifetime = new AbortController();
  private drawn = false;
  private checking = false;
  private placeholder?: ReturnType<typeof setTimeout>;
  private said?: string;
  private ended?: string;
  private failed?: ProblemV;
  private found?: { calls: Calls; lookups: Lookups };
  private scroll?: number;
  private running = new Set<string>();
  crumbs?: CrumbV[];
  /** How VS Code looks, as its webview last said. */
  theme: ThemeV = { kind: "dark", tokens: {} };
  title: string;

  constructor(
    readonly env: SessionEnv,
    private readonly out: (m: ToWebview) => void,
    title: string,
    input?: { type?: number; value: unknown },
  ) {
    this.title = title;
    const memo = env.memo;
    for (const [k, v] of Object.entries(memo?.ui ?? {})) this.ui.set(k, v);
    this.scroll = memo?.scroll;
    this.root = new Scope(this, env.facet, "", input, { ...(memo?.state ?? {}), ...(env.state ?? {}) });
  }

  /** A scope for a view drawn in an element of this one. */
  scope(facet: string, at: string, input?: { type?: number; value: unknown }): Scope {
    return new Scope(this, facet, at, input);
  }

  /** The same slot can now act on a different thing. Keep its input on this
   * side of the webview and give the replacement a fresh id (hub_bound_commands). */
  controlId(scope: Scope, n: FormNode | LinkNode, slot: string): string {
    const to = n.t === "link" ? linkTarget(n) :
      n.me ? [n.me.id, n.base, n.load?.input, n.each?.map((e) => e.base)] : [n.write, n.at.item?.value];
    const target = JSON.stringify([scope.facet, scope.input, n.t, to]);
    const old = this.controls.get(slot);
    if (old?.target === target) return old.id;
    const at = slot.lastIndexOf("/") + 1;
    const id = slot.slice(0, at) + "~" + ++Session.seq + "/" + slot.slice(at);
    this.controls.set(slot, { target, id });
    return id;
  }

  post(m: ToWebview) {
    if (this.ready) this.out(m);
  }

  /** What the hub served for the view: a whole view, or a patch of it. */
  update(got: Served, item?: Typed) {
    this.said = got.said;
    this.ended = this.failed = undefined;
    this.root.take(got.calls, got.view, got.patch, item);
  }

  /** A view given whole: a form or a result in an editor of its own. */
  fixed(calls: Calls, plan: ViewNode) {
    this.root.fixed(calls, plan);
    this.touch(true);
  }

  /** The view ended, or couldn't be had. */
  end(text: string, failed?: ProblemV) {
    if (lostAccess(failed)) this.withdraw();
    this.ended = text;
    this.failed = failed;
    this.touch(true);
  }

  /** Stop the previous calls and commands before rechecking access. The
   * webview can keep its drawing and drafts until the fresh reads arrive. */
  withdraw(recheck = false) {
    this.checking = recheck && this.drawn && (!!this.root.plan || this.checking);
    this.root.withdraw();
    for (const o of this.overlays.splice(0)) o.part.dispose();
    for (const p of [...this.parts.values()]) this.retire(p);
    this.cmds.clear();
    if (!this.checking) this.controls.clear();
    this.tabs.clear();
    this.crumbs = this.found = this.said = undefined;
    if (!this.checking) {
      this.title = this.root.f?.title ?? this.env.facet;
      this.env.retitle?.(this.title);
    }
    this.ended = this.failed = undefined;
    this.touch(true);
  }

  lookups(): Lookups {
    const calls = this.root.calls;
    if (this.found?.calls !== calls) this.found = { calls, lookups: new Lookups(calls, this.env.main && ((f) => this.env.main!(f))) };
    return this.found.lookups;
  }

  /** A part let go: its calls stop, and what it keeps stays for one drawn in its place. */
  retire(p: Part) {
    const kept = p.keep?.();
    if (kept !== undefined) this.ui.set(p.id, kept);
    p.dispose();
    if (this.parts.get(p.id) === p) this.parts.delete(p.id);
  }

  /** Something changed: the page is sent again once the changes that come together have. `now` where the plan changed. */
  touch(_now = false) {
    if (!this.ready) return;
    this.timer ??= setTimeout(() => this.flush(), this.placeholder || this.checking ? 0 : this.env.delay);
  }

  /** Whether the editor of the view closed. */
  get closed(): boolean {
    return this.lifetime.signal.aborted;
  }

  /** Reads again what may have changed: the calls of the elements and the named reads of every view of the page. A read answering never comes here, so reads don't refresh in a loop. */
  reload() {
    for (const s of [...this.readers]) s.refresh();
    this.reloadBelow(new Set([""]));
  }

  /** A read waits for its nearest enclosing display. Only the children
   * still offered after that display answers can be read again. */
  private reloadBelow(roots: Set<string>, fresh: Part[] = []) {
    const parents = [...this.parts.values()].filter((p) => p.n.t === "show" && reloadable(p.n))
      .map((p) => p.id + "/").sort((a, b) => b.length - a.length);
    for (const p of this.parts.values()) {
      const parent = parents.find((prefix) => p.id.startsWith(prefix)) ?? "";
      if (roots.has(parent) && !fresh.includes(p)) p.reload();
    }
  }

  /** The title of the editor: the thing's where the view is a thing's, else the view's. */
  private titleOf(head?: RecordPart): string {
    const t = head?.rec?.heading.title;
    if (t) return t;
    if (this.root.plan && this.env.itemTitle) return this.env.itemTitle;
    if (this.root.view?.title !== undefined) return this.root.plan?.title ?? this.title;
    return this.title;
  }

  /** Whether the view has commands of its own, for the editor's title. */
  get hasActions(): boolean {
    return !!this.root.plan?.actions.length;
  }

  get page(): Page {
    return this.render(new Render(this));
  }

  private render(r: Render): Page {
    this.cmds.clear();
    this.tabs.clear();
    const root = this.root;
    const p = root.plan;
    const f = root.f;
    let body: Block[] = [];
    let actions: Cmd[] = [];
    if (root.error) body = [{ t: "note", id: "error", text: root.error }];
    else if (p) {
      body = r.nodes(root, p.body, "b");
      actions = r.cmds(root, p.actions, "h");
    }
    const overlays: Overlay[] = this.overlays.map((o) => {
      let block: Block;
      try {
        block = o.part.block(r);
      } catch (e) {
        block = { t: "note", id: o.id, text: `This can't be drawn: ${e instanceof Error ? e.message : String(e)}` };
      }
      return { id: o.id, kind: o.kind, title: o.part instanceof SubviewPart ? o.part.title : o.title, ...(o.icon ? { icon: o.icon } : {}), block };
    });
    for (const [id, part] of [...this.parts]) if (!r.seen.has(id)) this.retire(part);
    if (!this.checking || (p && !r.loading)) {
      for (const [slot, c] of this.controls) if (!this.cmds.has(c.id) && !r.seen.has(c.id)) this.controls.delete(slot);
    }
    if (r.refreshed.size) this.reloadBelow(r.refreshed, r.fresh);
    for (const part of r.fresh) part.start();
    const head = root.headId ? (this.parts.get(root.headId) as RecordPart | undefined) : undefined;
    const title = this.titleOf(head);
    if (title !== this.title) {
      this.title = title;
      this.env.retitle?.(title);
    }
    this.remember();
    const marks = (cs: Cmd[]): Cmd[] => cs.map((c) => ({ ...c, ...(this.running.has(c.id) ? { running: true } : {}), ...(c.items ? { items: marks(c.items) } : {}) }));
    return {
      title, ...(p?.icon ? { icon: codicon(p.icon) } : f?.icon ? { icon: codicon(f.icon) } : {}),
      ...(p?.summary ? { summary: p.summary } : {}),
      ...(head?.rec ? { heading: headingV(head.rec.heading) } : {}),
      ...(head && f && f.title !== title ? { subtitle: f.title } : {}),
      ...(this.said ? { said: this.said } : {}), ...(this.crumbs?.length ? { crumbs: this.crumbs } : {}),
      actions: marks(actions), body, ...(p?.width ? { width: p.width } : {}), fill: !!p?.fill, overlays,
      ...(this.ended ? { ended: this.ended } : {}), ...(this.failed ? { failed: this.failed } : {}),
      ...(!p && !root.error && !this.ended ? { loading: true } : {}),
    };
  }

  private remember() {
    if (!this.env.remember || !this.root.state) return;
    const ui: Record<string, unknown> = Object.fromEntries(this.ui);
    for (const [id, p] of this.parts) {
      const k = p.keep?.();
      if (k !== undefined) ui[id] = k;
    }
    this.env.remember({ state: this.root.values(), ui, ...(this.scroll === undefined ? {} : { scroll: this.scroll }) });
  }

  /** Sends the page as it is now. */
  flush(showLoading = false) {
    clearTimeout(this.timer);
    this.timer = undefined;
    if (!this.ready) return;
    const r = new Render(this);
    const page = this.render(r);
    // Start dependent reads immediately, but paint a quick navigation in
    // one pass. One deadline covers the entire chain of nested views.
    if (!page.ended && !this.root.error && !r.failed && (page.loading || r.loading)) {
      if (this.checking) return;
      if (!showLoading) {
        this.placeholder ??= setTimeout(() => this.flush(true), 160);
        return;
      }
    }
    clearTimeout(this.placeholder);
    this.placeholder = undefined;
    this.checking = false;
    const first = !this.drawn;
    this.drawn = true;
    this.out({ t: "page", page, ...(first && this.scroll !== undefined ? { scroll: this.scroll } : {}) });
  }

  // -- Commands.

  /** Opens an overlay over the view. */
  private overlay(kind: Over["kind"], title: string, make: (id: string) => Part, icon?: string): string {
    const id = `~${++Session.seq}`;
    const part = make(id);
    this.overlays.push({ id, kind, title, part, ...(icon ? { icon } : {}) });
    part.start();
    this.touch(true);
    return id;
  }

  /** Closes an overlay, and those over it. */
  close(id: string) {
    const at = this.overlays.findIndex((o) => o.id === id);
    if (at < 0) return;
    for (const o of this.overlays.splice(at)) {
      o.part.dispose();
      for (const [k, p] of [...this.parts]) if (k.startsWith(o.id + "/")) this.retire(p);
    }
    this.touch(true);
  }

  /** Follows a link: to a web address, to a view over this one, or to an editor of its own. */
  follow(l: LinkNode, scope: Scope, o: { title?: string } = {}): Promise<void> | void {
    const { host, hub } = this.env;
    if (l.url) return host.external(l.url);
    if (l.present === "dialog") {
      this.overlay(l.present, o.title ?? l.label, (id) => new SubviewPart(id, l, scope), l.icon && codicon(l.icon));
      return;
    }
    const to: OpenTarget = {
      hub, facet: l.facet ?? scope.facet, view: l.view, ...(l.present === "sheet" ? { opens: "split" as const } : {}),
      ...(l.input ? { input: l.input.type === undefined ? { value: l.input.value } : { type: l.input.type, value: l.input.value } } : {}),
      ...(o.title ? { title: o.title, itemTitle: o.title } : {}),
    };
    return host.open(to);
  }

  /** Makes the call of an action or a form with what was entered: once for each thing chosen where it is a bulk command. */
  async call(n: FormNode, entered: Record<string, unknown>, signal: AbortSignal): Promise<Called> {
    const { calls } = this.root;
    const model = calls.model;
    const me = n.me!;
    let out: unknown;
    for (const x of n.each ?? [n]) {
      out = await calls.call(x.me!, formInput(model, x, entered), signal);
      if (me.outStream && (n as { each?: unknown }).each) for await (const y of out as AsyncIterable<unknown>) void y;
    }
    if (me.outStream && !(n as { each?: unknown }).each) return { kind: "stream", items: out as AsyncIterable<unknown> };
    if (me.download) {
      const d = out as Download;
      if (d.bytes) await this.env.host.save({ name: fileName(me, d.type), data: d.bytes, target: downloadTarget(this.env.hub, model, n, d.rest) });
      return { kind: "done", result: d.rest, ...(d.rest !== undefined ? { show: d.rest } : {}) };
    }
    const shows = !!n.result && !n.then && kind(shape(model, me.output)) !== "unit";
    return { kind: "done", result: out, ...(shows ? { show: out } : {}) };
  }

  doneText(n: FormNode): string {
    return doneWords[n.me?.effect ?? "run"] ?? "Done";
  }

  /**
   * What follows a call that succeeded (rendering.calls, sparrow.views.reactive.dependencies): its writes together, the view
   * it opens, a way to undo it, and the reads it names made again, or the calls of the views where it names none.
   */
  succeeded(n: FormNode, scope: Scope, result: unknown, o: { say?: boolean; close?: string } = {}) {
    const { host } = this.env;
    if (o.close) this.close(o.close);
    const at = { ...n.at, item: n.me ? { schema: n.me.output, value: result } : n.at.item };
    if (!scope.apply(n.write, at)) return;
    const then = n.then ? thenLink(scope.calls.model, n, result) : undefined;
    if (then?.t === "link") void this.follow(then, scope);
    else if (then) host.warn(then.text);
    const undos = (n.each ?? [n]).map((x) => x.undo).filter((u) => !!u);
    const text = `${n.label}: ${this.doneText(n).toLowerCase()}.`;
    const after = () => {
      if (n.refresh?.length) scope.refresh(n.refresh);
      else this.reload();
      this.env.changed?.();
    };
    if (undos.length)
      host.done(text, async () => {
        for (const u of undos) await scope.calls.call(u.me, u.input, new AbortController().signal);
        after();
      });
    else if (o.say !== false && !then) host.done(text);
    after();
  }

  /** A command that failed writes what it says it writes on failure, and only then (sparrow.views.reactive.dependencies); what was entered stays. */
  failure(n: FormNode, scope: Scope) {
    if (n.failure?.length && !this.closed) scope.apply(n.failure, n.at);
  }

  /** A command outside a form owns its call until its result dialog or its editor closes. */
  private async invoke(n: FormNode, entered: Record<string, unknown>, scope: Scope) {
    const ac = new AbortController();
    const signal = AbortSignal.any([this.lifetime.signal, ac.signal]);
    const got = await this.call(n, entered, signal);
    signal.throwIfAborted();
    if (got.kind === "stream") this.overlay("dialog", n.label, (id) => new StreamPart(id, n, scope, got.items, ac));
    else if (got.show !== undefined) this.overlay("dialog", n.label, (id) => new ResultPart(id, n, scope, { value: got.show }));
    return got;
  }

  /** While a native prompt is open the view can withdraw or disable the command, or change its question. */
  private available(id: string, n: FormNode, scope: Scope): boolean {
    const r = this.cmds.get(id);
    return !this.lifetime.signal.aborted && !!scope.plan && r?.scope === scope &&
      (r.node.t === "form" || r.node.t === "action") && r.node.enabled && r.node.confirm === n.confirm;
  }

  /** Presses an action: asks its question, makes its call and what follows it. */
  private async act(id: string, n: FormNode, scope: Scope) {
    const { host, hub } = this.env;
    if (!n.enabled || this.running.has(id)) return;
    if (n.confirm && !(await host.confirm(n.confirm, n.label, n.emphasis === "danger"))) return;
    if (!this.available(id, n, scope) || this.running.has(id)) return;
    if (!n.me) return void scope.apply(n.write, n.at); // a button that only switches what's shown makes no call
    this.running.add(id);
    this.touch();
    try {
      const got = await this.invoke(n, {}, scope);
      const result = got.kind === "done" ? got.result : undefined;
      this.succeeded(n, scope, result, { say: got.kind === "done" && got.show === undefined });
    } catch (e) {
      if (this.lifetime.signal.aborted) return;
      this.failure(n, scope);
      const p = problemV(scope.calls.model, n.f, e);
      host.fail(`${n.label} failed: ${p.detail || p.title}`, p.signIn ? hub : undefined);
    } finally {
      this.running.delete(id);
      this.touch();
    }
  }

  /**
   * Presents a form (hub_native_dialogs): one that asks a single simple value, in a dialog of its view, with VS Code's
   * input box or quick pick; any other over the view, as a dialog, a sheet or a page as the view says.
   */
  private async present(id: string, n: FormNode, scope: Scope) {
    if (!n.enabled) return;
    const kindOf = n.present === "sheet" ? "sheet" : n.present === "page" ? "page" : "dialog";
    if (kindOf === "dialog" && !n.steps) {
      const asked = await askNative(this.commandEnv(scope), n, 1);
      if (asked === "dismissed" || !this.available(id, n, scope)) return;
      if (asked) {
        const { form, entered } = asked;
        const bad = checkForm(scope.calls.model, form, entered);
        if (!bad.length) return this.submitNow(id, form, scope, entered);
        this.overlay(kindOf, n.label, (id) => new FormPart(id, form, scope, { presented: true, entered, out: { kind: "invalid", messages: bad.map((b) => [...b.at, b.msg].join(" ")) } }), n.icon && codicon(n.icon));
        return;
      }
    }
    this.overlay(kindOf, n.label, (id) => new FormPart(id, n, scope, { presented: true }), n.icon && codicon(n.icon));
  }

  /** Makes a form's call with what a native dialog asked. */
  private async submitNow(id: string, n: FormNode, scope: Scope, entered: Record<string, unknown>) {
    const { host, hub } = this.env;
    if (n.confirm && !(await host.confirm(n.confirm, n.label, n.emphasis === "danger"))) return;
    if (!this.available(id, n, scope)) return;
    try {
      const got = await this.invoke(n, entered, scope);
      this.succeeded(n, scope, got.kind === "done" ? got.result : undefined, { say: got.kind === "done" && got.show === undefined });
    } catch (e) {
      if (this.lifetime.signal.aborted) return;
      this.failure(n, scope);
      const p = problemV(scope.calls.model, n.f, e);
      host.fail(`${n.label} failed: ${p.detail || p.title}`, p.signIn ? hub : undefined);
    }
  }

  /** What a command of the tree or the palette runs with, for this view's facet. */
  commandEnv(scope: Scope = this.root) {
    return {
      hub: this.env.hub, facet: scope.facet, calls: scope.calls, host: this.env.host,
      current: () => !this.lifetime.signal.aborted && !!scope.plan,
      changed: () => {
        this.reload();
        this.env.changed?.();
      },
      ...(this.env.main ? { main: (f: string) => this.env.main!(f) } : {}),
    };
  }

  /** Presses a command the page drew. */
  async run(id: string): Promise<void> {
    const r = this.cmds.get(id);
    if (!r) return;
    const { node: n, scope } = r;
    if (n.t === "link") return this.follow(n, scope);
    if (n.t === "action") return this.act(id, n, scope);
    if (n.t === "form") return this.present(id, n, scope);
  }

  /** The commands of the page's head, for the editor's title bar and the palette. */
  get headCommands(): { id: string; label: string; node: Node }[] {
    return [...this.cmds].filter(([id]) => id.startsWith("h/")).map(([id, r]) => ({ id, label: (r.node as { label?: string }).label ?? id, node: r.node }));
  }

  /** What the webview said. */
  async receive(m: FromWebview): Promise<void> {
    switch (m.t) {
      case "ready":
        this.ready = true;
        this.drawn = false;
        return this.flush();
      case "bridge": {
        const part = this.parts.get(m.id.slice(0, m.id.lastIndexOf("/")));
        if (part instanceof EmbedPart && part.frameId === m.id) await part.handle(m);
        return;
      }
      case "run": return this.run(m.id);
      case "external": return this.env.host.external(m.url);
      case "copy": return this.env.host.copy?.(m.text);
      case "goto": return this.env.host.open({ hub: this.env.hub, facet: m.facet, view: m.view, ...(m.input ? { input: m.input } : {}) });
      case "close": return this.close(m.id);
      case "scroll":
        this.scroll = m.top;
        return this.remember();
      case "theme":
        this.theme = m.theme;
        for (const p of this.parts.values()) p.theme?.(m.theme);
        return;
      case "fold":
        this.ui.set(m.id, { open: m.open });
        return this.touch();
      case "tab": {
        const t = this.tabs.get(m.id);
        const memo = (this.ui.get(m.id) as { at: number; mounted: number[] } | undefined) ?? { at: 0, mounted: [] };
        this.ui.set(m.id, { at: m.at, mounted: [...new Set([...memo.mounted, m.at])] });
        const tid = t && (t.n.tabs[m.at] as { id?: string } | undefined)?.id;
        if (t?.n.state && tid !== undefined) return t.scope.set(t.n.state.name, tid);
        return this.touch();
      }
    }
    if ("id" in m) {
      const p = this.overlays.find((o) => o.id === m.id)?.part ?? this.parts.get(m.id);
      await p?.handle?.(m);
    }
  }

  dispose() {
    this.ready = false;
    this.lifetime.abort();
    clearTimeout(this.placeholder);
    clearTimeout(this.timer);
    for (const o of this.overlays) o.part.dispose();
    for (const p of [...this.parts.values()]) this.retire(p);
    for (const s of [...this.readers]) s.dispose();
  }
}

/** The items of a stream an action's call answers, drawn in a dialog as they come. */
class StreamPart extends ResultPart {
  dispose() { this.ac.abort(); }
  constructor(id: string, n: FormNode, scope: Scope, items: AsyncIterable<unknown>, private readonly ac: AbortController) {
    super(id, n, scope);
    this.status = { state: "live" };
    void (async () => {
      try {
        for await (const x of items) {
          this.state.add(x);
          this.scope.s.touch();
        }
        this.status = { state: "done" };
      } catch (e) {
        this.status = { state: "error", error: problemV(this.model, n.f, e) };
      }
      this.scope.s.touch();
    })();
  }
}
