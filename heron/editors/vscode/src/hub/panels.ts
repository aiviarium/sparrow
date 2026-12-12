// The webview editors of the views a person opens (sparrow.heron.tools.vscode.hub_open): one for each hub, facet, view
// and input, opened again instead of twice, in the tab the next place replaces, in one of its own or beside, as the
// place says (hub_open_modes). The host makes every call; the webview draws what it's sent. What a person did in a view
// is kept for its editor, across a reload of the window too (hub_view_kept).
import { readFile } from "node:fs/promises";
import * as vscode from "vscode";
import type { Node, ViewNode } from "../../../../../go/cmd/sparrow/shell/view.js";
import { nonce } from "../core";
import { problemV } from "./blocks";
import type { Code } from "./code";
import type { CommandEnv, Host } from "./commands";
import { mainView } from "./feed";
import type { FrameServer } from "./frameserver";
import type { Hubs } from "./hub";
import { viewPage } from "./page";
import { fromWebview, type Page } from "./protocol";
import { Session, type Memo } from "./session";
import { editorTitle, type OpenTarget, type Trails } from "./target";

/** What identifies a view's editor: the hub, the facet, the view's name and its input. */
export interface ViewKey {
  hub: string;
  facet: string;
  view: string;
  input?: { type?: number; value: unknown };
}

export const keyOf = (k: ViewKey): string => JSON.stringify([k.hub, k.facet, k.view, k.input?.value ?? null]);
/** The id of a target's editor: a view the hub serves by its key, one built here by its own id. */
export const idOf = (to: OpenTarget): string => (to.built ? JSON.stringify([to.hub, "built", to.built.id]) : keyOf(to));

/** An open view editor, for the tests. */
export interface OpenView {
  key?: ViewKey;
  target?: OpenTarget;
  title: string;
  page: Page;
  /** What the webview would say: a person's doing, for the tests. */
  receive(m: unknown): Promise<void>;
  reveal(): void;
}

export interface PanelDeps {
  hubs: Hubs;
  /** The code facets bring: whether it runs, and its checked bytes. */
  code: Code;
  /** Where the frames of embeds load from. */
  frames: FrameServer;
  host: () => Host;
  /** A command of a view succeeded: what the tree and other views show of the facet may have changed. */
  changed(hub: string, facet: string): void;
  signIn(hub: string): Promise<void>;
  /** Where what a person did in each view is kept. */
  memo?: vscode.Memento;
  /** The trails of places, from the navigation. */
  trails?: () => Trails | undefined;
}

const memoKey = (id: string) => "sparrow.view " + id;

class Editor implements OpenView, vscode.Disposable {
  session!: Session;
  private subs: vscode.Disposable[] = [];
  private abort = new AbortController();
  private saving?: ReturnType<typeof setTimeout>;
  /** It is the tab the next place replaces: opened so, and the person hasn't worked in it yet. */
  transient = false;

  constructor(
    readonly panel: vscode.WebviewPanel,
    public target: OpenTarget,
    public id: string,
    private readonly deps: PanelDeps,
    private readonly changed: (e: Editor) => void,
    private readonly focus: (e: Editor) => void,
    private readonly delay: number,
    onClose: (e: Editor) => void,
  ) {
    this.session = this.make();
    this.subs.push(
      panel.webview.onDidReceiveMessage((raw) => void this.receive(raw)),
      panel.onDidDispose(() => {
        this.dispose();
        onClose(this);
      }),
    );
  }

  get hub() {
    return this.target.hub;
  }
  get facet() {
    return this.target.facet;
  }
  get key(): ViewKey | undefined {
    const t = this.target;
    return t.built ? undefined : { hub: t.hub, facet: t.facet, view: t.view, ...(t.input ? { input: t.input } : {}) };
  }

  private make(): Session {
    const { deps, target: to, panel } = this;
    const hub = deps.hubs.at(to.hub);
    const key = memoKey(this.id);
    return new Session(
      {
        hub: to.hub, facet: to.facet, view: to.built ? undefined : to.view, host: deps.host(), delay: this.delay,
        retitle: (t) => {
          panel.title = editorTitle(to.area, t);
          this.focus(this);
        },
        changed: () => this.changed(this),
        // An embed's asset runs in a frame of this webview, loaded from the extension's storage of approved code.
        embeds: {
          frame: async (f, e) => {
            const file = await deps.code.load(hub, f, e);
            return file && deps.frames.serve(file, e);
          },
          state: deps.code.state,
        },
        main: (f) => mainView(hub, f),
        views: (f, v, input, signal) => hub.views(f, v, input, signal),
        memo: deps.memo?.get<Memo>(key),
        ...(to.state ? { state: to.state } : {}),
        remember: (m) => {
          clearTimeout(this.saving);
          this.saving = setTimeout(() => void deps.memo?.update(key, m), 300);
        },
      },
      (m) => void panel.webview.postMessage(m),
      to.title ?? panel.title,
      to.input,
    );
  }

  /** Shows another place in this editor, the tab the next place replaces. */
  retarget(to: OpenTarget, id: string) {
    this.abort.abort();
    this.session.dispose();
    this.target = to;
    this.id = id;
    this.panel.title = editorTitle(to.area, to.title ?? to.facet);
    this.session = this.make();
    void this.receive({ t: "ready" });
    this.start();
  }

  async receive(raw: unknown) {
    const m = fromWebview(raw);
    if (!m) return;
    if (m.t !== "ready" && m.t !== "theme" && m.t !== "scroll") this.transient = false; // worked in, it is kept
    if (m.t === "reopen") return this.start();
    if (m.t === "signIn") return void this.deps.signIn(this.hub).then(() => this.start());
    if (m.t === "place") return this.deps.trails?.()?.go(this.hub, m.at);
    if (m.t === "ready") void this.panel.webview.postMessage({ t: "target", target: this.target });
    return this.session.receive(m);
  }

  get title() {
    return this.panel.title;
  }

  get page() {
    return this.session.page;
  }

  /** Opens the view's calls, for the first time or again; and its trail. */
  start() {
    this.abort.abort();
    const ac = (this.abort = new AbortController());
    void this.serve(ac.signal);
    const trails = this.deps.trails?.();
    if (trails && this.target.places?.length) {
      void trails.trail(this.hub, this.target.places).then((crumbs) => {
        if (ac.signal.aborted) return;
        this.session.crumbs = crumbs;
        this.session.touch();
      }, () => undefined);
    }
  }

  /** Reads the views the hub serves into the session while the editor is open; a built view is given whole. */
  private async serve(signal: AbortSignal) {
    const to = this.target;
    const hub = this.deps.hubs.at(to.hub);
    try {
      if (to.built) {
        const model = await hub.model();
        if (signal.aborted) return;
        this.session.update({ view: to.built.view, calls: hub.callsOf(model) }, to.built.item);
        return this.focus(this);
      }
      for await (const s of hub.views(to.facet, to.view, to.input, signal)) {
        if (signal.aborted) return;
        this.session.update(s);
        this.focus(this);
      }
      if (!signal.aborted) this.session.end("The view ended.");
    } catch (err) {
      if (signal.aborted) return;
      const model = await hub.model().catch(() => undefined);
      if (signal.aborted) return;
      this.session.end("The view can't be opened.", problemV(model, model?.facets[to.facet], err));
    }
  }

  reveal() {
    this.panel.reveal();
  }

  dispose() {
    this.abort.abort();
    this.session.dispose();
    for (const s of this.subs) s.dispose();
  }
}

/** The context keys of the editor title's buttons: the view has commands, and it is one of a place. */
const hasActions = "sparrow.view.actions";

export class Panels implements vscode.Disposable {
  private editors = new Map<string, Editor>();
  private extra = new Set<Editor>();
  private opening = new Map<string, Promise<OpenView>>();
  private focused?: Editor;
  private css: Promise<string>;
  readonly onDidOpen = new vscode.EventEmitter<OpenView>();

  constructor(
    private readonly extension: vscode.Uri,
    private readonly deps: PanelDeps,
    /** How long a change waits for the next before it's drawn. */
    private readonly delay = 50,
  ) {
    this.css = readFile(vscode.Uri.joinPath(extension, "dist", "webview.css").fsPath, "utf8");
  }

  list(): OpenView[] {
    return [...this.editors.values(), ...this.extra];
  }

  /** The editor a person is in. */
  active(): { page: Page; key?: ViewKey; target: OpenTarget; state: Record<string, unknown>; run(id: string): Promise<void>; commands: { id: string; label: string }[] } | undefined {
    const e = this.focused;
    return e && { page: e.page, key: e.key, target: e.target, state: e.session.root.values(), run: (id) => e.session.run(id), commands: e.session.headCommands };
  }

  /** Reads again the views of a facet, after a command changed what they show. */
  reload(hub: string, facet: string, except?: unknown) {
    for (const e of this.list() as Editor[]) if (e.hub === hub && e.facet === facet && e !== except) e.session.reload();
  }

  /** After a log ends, refresh queues opened separately from the work. */
  reloadLists(hub: string, facet: string) {
    for (const e of this.list() as Editor[]) if (e.hub === hub && e.facet === facet) {
      for (const p of e.session.parts.values()) {
        const n = p.n;
        if (n.t === "collection" && n.me?.effect === "read" && n.me.idempotent) p.reload();
      }
    }
  }

  private async panel(title: string, column: vscode.ViewColumn): Promise<vscode.WebviewPanel> {
    const dist = vscode.Uri.joinPath(this.extension, "dist");
    const panel = vscode.window.createWebviewPanel("sparrow.view", title, column, { enableScripts: true, localResourceRoots: [dist], retainContextWhenHidden: true });
    await this.dress(panel, title);
    return panel;
  }

  /** The webview's page: its script, style and policy. */
  private async dress(panel: vscode.WebviewPanel, title: string) {
    const dist = vscode.Uri.joinPath(this.extension, "dist");
    const web = panel.webview;
    web.options = { enableScripts: true, localResourceRoots: [dist] };
    web.html = viewPage(
      nonce(),
      {
        cspSource: web.cspSource,
        script: web.asWebviewUri(vscode.Uri.joinPath(dist, "webview.js")).toString(),
        font: web.asWebviewUri(vscode.Uri.joinPath(dist, "codicon.ttf")).toString(),
        frames: await this.deps.frames.origin(),
        css: await this.css,
      },
      title,
    );
  }

  /** An editor on a panel, kept among the open ones. */
  private editor(panel: vscode.WebviewPanel, to: OpenTarget, id: string, own: boolean): Editor {
    const e = new Editor(panel, to, id, this.deps, (x) => {
      this.deps.changed(x.hub, x.facet);
      this.reload(x.hub, x.facet, x);
    }, (x) => this.focused === x && this.focus(x), this.delay, (x) => {
      if (this.focused === x) {
        this.focused = undefined;
        void vscode.commands.executeCommand("setContext", hasActions, false);
      }
      if (this.editors.get(x.id) === x) this.editors.delete(x.id);
      this.extra.delete(x);
    });
    panel.onDidChangeViewState((ev) => {
      if (ev.webviewPanel.active) this.focus(e);
      else if (this.focused === e) {
        this.focused = undefined;
        void vscode.commands.executeCommand("setContext", hasActions, false);
      }
    });
    if (own) this.editors.set(id, e);
    else this.extra.add(e);
    this.focus(e);
    return e;
  }

  private focus(e: Editor) {
    this.focused = e;
    void vscode.commands.executeCommand("setContext", hasActions, e.session.hasActions);
  }

  /** Shows a view's editor: the one that's open for it, or a new one where its place says. */
  async open(to: OpenTarget): Promise<OpenView> {
    const id = idOf(to);
    const open = this.editors.get(id);
    if (open) {
      if (to.opens !== "tab") open.transient = false;
      for (const [name, value] of Object.entries(to.state ?? {})) open.session.root.set(name, value);
      open.reveal();
      return open;
    }
    const pending = this.opening.get(id);
    if (pending) return pending;
    const creating = this.create(to, id);
    this.opening.set(id, creating);
    try {
      return await creating;
    } finally {
      this.opening.delete(id);
    }
  }

  private async create(to: OpenTarget, id: string): Promise<OpenView> {
    const title = to.title ?? (await this.deps.hubs.at(to.hub).model().catch(() => undefined))?.facets[to.facet]?.title ?? to.facet;
    // The tab the last place opened in, where the person hasn't worked in it, shows the next one that opens so.
    const preview = to.opens === "tab" ? [...this.editors.values()].find((e) => e.transient) : undefined;
    if (preview) {
      this.editors.delete(preview.id);
      this.editors.set(id, preview);
      preview.retarget({ ...to, title }, id);
      preview.reveal();
      this.onDidOpen.fire(preview);
      return preview;
    }
    const panel = await this.panel(editorTitle(to.area, title), to.opens === "split" ? vscode.ViewColumn.Beside : vscode.ViewColumn.Active);
    const e = this.editor(panel, { ...to, title }, id, true);
    e.transient = to.opens === "tab";
    e.start();
    this.onDidOpen.fire(e);
    return e;
  }

  /** An editor a window reload left, opened again on the place it showed. */
  async restore(panel: vscode.WebviewPanel, state: unknown): Promise<void> {
    const to = (state as { target?: OpenTarget } | undefined)?.target;
    if (!to || typeof to.hub !== "string" || typeof to.facet !== "string" || typeof to.view !== "string") return panel.dispose();
    await this.dress(panel, panel.title);
    const id = idOf(to);
    if (this.editors.has(id)) return panel.dispose();
    this.editor(panel, to, id, true).start();
  }

  /** Draws a form, or the result of an action, in an editor of its own. */
  async openNode(env: CommandEnv, title: string, body: Node[], then?: (e: { run(entered: Record<string, unknown>): Promise<void> }) => void): Promise<void> {
    const plan: ViewNode = { title, actions: [], body, fill: false, state: {} };
    const panel = await this.panel(title, vscode.ViewColumn.Active);
    const to: OpenTarget = { hub: env.hub, facet: env.facet, view: "", title };
    const e = this.editor(panel, to, "", false);
    e.session.fixed(env.calls, plan);
    if (then) void e.session.page; // Mount the form before a command submits its values.
    then?.({ run: (entered) => e.session.receive({ t: "submit", id: `b/${body[0]?.slot ?? "n0"}`, entered }) });
    this.onDidOpen.fire(e);
  }

  dispose() {
    for (const e of this.list() as Editor[]) e.panel.dispose();
    this.onDidOpen.dispose();
  }
}
