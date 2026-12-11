// The webview editors of the views a person opens (sparrow.heron.tools.vscode.hub_open): one for
// each hub, facet, view and input, opened again instead of twice. The host
// makes every call; the webview draws what it's sent.
import { readFile } from "node:fs/promises";
import * as vscode from "vscode";
import { planView, type Node, type ViewNode } from "../../../../../go/cmd/sparrow/shell/view.js";
import { nonce } from "../core";
import { problemV } from "./blocks";
import { mainView } from "./feed";
import type { CommandEnv, Host } from "./commands";
import type { Code } from "./code";
import type { FrameServer } from "./frameserver";
import type { Hubs } from "./hub";
import { viewPage } from "./page";
import { fromWebview, type Page } from "./protocol";
import { Session } from "./session";

/** What identifies a view's editor: the hub, the facet, the view's name and its input. */
export interface ViewKey {
  hub: string;
  facet: string;
  view: string;
  input?: { type?: number; value: unknown };
}

export const keyOf = (k: ViewKey): string => JSON.stringify([k.hub, k.facet, k.view, k.input ?? null]);

/** An open view editor, for the tests. */
export interface OpenView {
  key?: ViewKey;
  title: string;
  page: Page;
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
}

class Editor implements OpenView, vscode.Disposable {
  readonly session: Session;
  private subs: vscode.Disposable[] = [];
  private abort = new AbortController();

  constructor(
    readonly panel: vscode.WebviewPanel,
    readonly hub: string,
    readonly facet: string,
    readonly key: ViewKey | undefined,
    deps: PanelDeps,
    changed: () => void,
    shown: () => void,
    delay: number,
    private readonly begin: (e: Editor, signal: AbortSignal) => void,
    onClose: () => void,
  ) {
    this.session = new Session(
      {
        hub, facet, view: key?.view || undefined, host: deps.host(), delay,
        retitle: (t) => {
          panel.title = t;
          shown();
        },
        changed,
        // An embed's asset runs in a frame of this webview, loaded from the extension's storage of approved code.
        embeds: {
          frame: async (f, e) => {
            const file = await deps.code.load(deps.hubs.at(hub), f, e);
            return file && deps.frames.serve(file, e);
          },
          state: deps.code.state,
        },
        main: (f) => mainView(deps.hubs.at(hub), f),
      },
      (m) => void panel.webview.postMessage(m),
      panel.title,
    );
    this.subs.push(
      panel.webview.onDidReceiveMessage((raw) => {
        const m = fromWebview(raw);
        if (!m) return;
        if (m.t === "reopen") this.start();
        else if (m.t === "signIn") void deps.signIn(hub).then(() => this.start());
        else void this.session.receive(m);
      }),
      panel.onDidDispose(() => {
        this.dispose();
        onClose();
      }),
    );
  }

  get title() {
    return this.panel.title;
  }

  get page() {
    return this.session.page;
  }

  /** Opens the view's calls, for the first time or again. */
  start() {
    this.abort.abort();
    this.abort = new AbortController();
    this.begin(this, this.abort.signal);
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

/** The context key of the editor title's button for a view's actions. */
const hasActions = "sparrow.view.actions";

export class Panels implements vscode.Disposable {
  private editors = new Map<string, Editor>();
  private extra = new Set<Editor>();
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
  active(): { page: Page; run(id: string): Promise<void> } | undefined {
    const e = this.focused;
    return e && { page: e.page, run: (id) => e.session.receive({ t: "run", id }) };
  }

  /** Reads again the views of a facet, after a command changed what they show. */
  reload(hub: string, facet: string, except?: unknown) {
    for (const e of [...this.editors.values(), ...this.extra]) if (e.hub === hub && e.facet === facet && e !== except) e.session.reload();
  }

  private async create(title: string, hub: string, facet: string, key: ViewKey | undefined, begin: (e: Editor, signal: AbortSignal) => void, onClose: () => void): Promise<Editor> {
    const dist = vscode.Uri.joinPath(this.extension, "dist");
    const panel = vscode.window.createWebviewPanel("sparrow.view", title, vscode.ViewColumn.Active, {
      enableScripts: true,
      localResourceRoots: [dist],
      retainContextWhenHidden: true,
    });
    const web = panel.webview;
    const changed = () => {
      this.deps.changed(hub, facet);
      this.reload(hub, facet, editor);
    };
    const editor = new Editor(panel, hub, facet, key, this.deps, changed, () => this.focused === editor && this.focus(editor), this.delay, begin, () => {
      if (this.focused === editor) void vscode.commands.executeCommand("setContext", hasActions, false);
      onClose();
    });
    editor.panel.onDidChangeViewState((e) => {
      if (e.webviewPanel.active) this.focus(editor);
      else if (this.focused === editor) {
        this.focused = undefined;
        void vscode.commands.executeCommand("setContext", hasActions, false);
      }
    });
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
    this.focus(editor);
    return editor;
  }

  private focus(e: Editor) {
    this.focused = e;
    void vscode.commands.executeCommand("setContext", hasActions, e.session.hasActions);
  }

  /** Shows a view's editor: the one that's open for it, or a new one. */
  async open(key: ViewKey): Promise<OpenView> {
    const id = keyOf(key);
    const open = this.editors.get(id);
    if (open) {
      open.reveal();
      return open;
    }
    const hub = this.deps.hubs.at(key.hub);
    const begin = (e: Editor, signal: AbortSignal) => void this.serve(e, hub, key, signal);
    const title = (await hub.model().catch(() => undefined))?.facets[key.facet]?.title ?? key.facet;
    const editor = await this.create(title, key.hub, key.facet, key, begin, () => this.editors.delete(id));
    this.editors.set(id, editor);
    editor.start();
    this.onDidOpen.fire(editor);
    return editor;
  }

  /** Reads the views the hub serves into the editor's session while the editor is open. */
  private async serve(e: Editor, hub: ReturnType<Hubs["at"]>, key: ViewKey, signal: AbortSignal) {
    try {
      for await (const s of hub.views(key.facet, key.view, key.input, signal)) {
        const f = s.calls.model.facets[key.facet];
        if (!f) throw new Error(`the hub has no facet ${key.facet}`);
        // An input without a type, as code opens a view with, goes on as it is: the resolver types it as the view's own.
        const k = key.input;
        const t = k?.type === undefined ? undefined : f.types[k.type];
        const input = k && (k.type === undefined ? { value: k.value } : t && { type: k.type, schema: t.schema, value: k.value });
        e.session.show(s.calls, planView(s.calls.model, f, s.view, input), s.said);
      }
      if (!signal.aborted) e.session.end("The view ended.");
    } catch (err) {
      if (signal.aborted) return;
      const model = await hub.model().catch(() => undefined);
      e.session.end("The view can't be opened.", problemV(model, model?.facets[key.facet], err));
    }
  }

  /** Draws a form, or the result of an action, in an editor of its own. */
  async openNode(env: CommandEnv, title: string, body: Node[], then?: (e: { run(entered: Record<string, unknown>): Promise<void> }) => void): Promise<void> {
    const view: ViewNode = { title, actions: [], body };
    const editor = await this.create(title, env.hub, env.facet, undefined, (e) => e.session.show(env.calls, view), () => this.extra.delete(editor));
    this.extra.add(editor);
    editor.start();
    then?.({ run: (entered) => editor.session.receive({ t: "submit", id: "0", entered }) });
    this.onDidOpen.fire(editor);
  }

  dispose() {
    for (const e of [...this.editors.values(), ...this.extra]) e.panel.dispose();
    this.onDidOpen.dispose();
  }
}
