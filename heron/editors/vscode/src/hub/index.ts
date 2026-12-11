// The hub client of the desktop extension: the `sparrow.hubs` setting and its
// commands, signing in, the Sparrow tree and the editors of views. The
// browser build leaves it out (sparrow.heron.tools.vscode.hub_desktop_only).
import { join } from "node:path";
import * as vscode from "vscode";
import { Code } from "./code";
import { askFilters, intended, pickCommand, runCommand } from "./commands";
import { FrameServer } from "./frameserver";
import { Hub, Hubs, unauthenticated } from "./hub";
import { vscodeHost } from "./host";
import { hubUrl, hubUrlProblem, readHubs, withHub, withoutHub } from "./hubs";
import type { CollectionItem, EntryItem } from "./items";
import type { Node } from "../../../../../go/cmd/sparrow/shell/view.js";
import { Modules } from "./modules";
import { Panels, type OpenView } from "./panels";
import type { ThemeV } from "./protocol";
import { HubTree } from "./tree";

/** What the extension's tests reach of the hub client. */
export interface HubApi {
  hubs(): string[];
  hub(url: string): Hub;
  tree: HubTree;
  views(): OpenView[];
  onDidOpenView: vscode.Event<OpenView>;
}

const settings = () => vscode.workspace.getConfiguration("sparrow");
const configured = () => readHubs(settings().get("hubs"));

/** The kind of VS Code's theme, as code is told it. */
const kindOf = (k: vscode.ColorThemeKind): ThemeV["kind"] => (k === vscode.ColorThemeKind.Light ? "light" : k === vscode.ColorThemeKind.Dark ? "dark" : "contrast");

export function activateHubs(ctx: vscode.ExtensionContext): HubApi {
  const hubs = new Hubs(ctx.secrets);
  const tree = new HubTree(hubs, configured);
  // The code facets bring runs once the person approves it (sparrow.heron.tools.vscode.hub_code_approval): the answers are kept in the global state.
  const code = new Code({
    setting: () => settings().get<string>("code.approve") ?? "ask",
    always: () => Promise.resolve(settings().update("code.approve", "always", vscode.ConfigurationTarget.Global)),
    ask: async (text) => {
      const [run, always] = ["Run", "Always"] as const;
      const pressed = await vscode.window.showWarningMessage(text, { modal: true }, run, always);
      return pressed === run || pressed === always ? pressed : undefined;
    },
    get: (key) => ctx.globalState.get(key),
    set: (key, value) => Promise.resolve(ctx.globalState.update(key, value)),
    dir: join(ctx.globalStorageUri.fsPath, "code"),
  });
  const frames = new FrameServer();
  const host = vscodeHost({
    panels: () => panels,
    open: (to) => panels.open(to).then(() => undefined),
    signIn: (hub) => Promise.resolve(vscode.commands.executeCommand("sparrow.signIn", hub)),
  });
  const modules = new Modules(code, { host, vscode, theme: () => ({ kind: kindOf(vscode.window.activeColorTheme.kind), tokens: {} }) });
  /** Lists the hubs' facets again, for the modules they bring. */
  const listed = () => void modules.sync(hubs.sync(configured()));
  const panels = new Panels(ctx.extensionUri, {
    hubs,
    code,
    frames,
    host: () => host,
    changed: (hub, facet) => tree.outline.reload(hub, facet),
    signIn: async (hub) => void (await vscode.commands.executeCommand("sparrow.signIn", hub)),
  });
  const view = vscode.window.createTreeView("sparrow.hubs", { treeDataProvider: tree });

  /** The hub a command is for: the tree node it came from, an address it was given, or the one a person picks. */
  async function pick(arg: unknown, placeHolder: string): Promise<Hub | undefined> {
    if (typeof arg === "string" && hubUrl(arg)) return hubs.at(arg);
    if (typeof arg === "object" && arg !== null && (arg as { kind?: unknown }).kind === "hub") return hubs.at((arg as { url: string }).url);
    const urls = configured();
    if (urls.length <= 1) return urls.length ? hubs.at(urls[0]) : undefined;
    const url = await vscode.window.showQuickPick(urls, { placeHolder });
    return url ? hubs.at(url) : undefined;
  }

  /** Tells a person a call needs a sign-in, with a button for it. */
  async function offerSignIn(hub: Hub, what: string) {
    const signIn = "Sign In";
    if ((await vscode.window.showErrorMessage(`${what}: the hub ${hub.url} wants you signed in.`, signIn)) === signIn) await vscode.commands.executeCommand("sparrow.signIn", hub.url);
  }

  async function openView(arg: unknown, facet: unknown) {
    const hub = await pick(arg, "Open a view of a facet of which hub?");
    if (!hub || typeof facet !== "string") return;
    try {
      if (!(await hub.model()).facets[facet]) throw new Error(`the hub has no facet ${facet}`);
      await panels.open({ hub: hub.url, facet, view: "" });
    } catch (e) {
      if (unauthenticated(e)) await offerSignIn(hub, "Can't open the view");
      else void vscode.window.showErrorMessage(`Sparrow: can't open the view: ${e instanceof Error ? e.message : e}`);
    }
  }

  const isEntry = (x: unknown): x is EntryItem => typeof x === "object" && x !== null && (x as { kind?: unknown }).kind === "entry";
  const isCollection = (x: unknown): x is CollectionItem => typeof x === "object" && x !== null && (x as { kind?: unknown }).kind === "collection";

  /** What a command of the tree or a title changed: the tree's collections and the open views of the facet read again. */
  const changed = (hub: string, facet: string) => {
    tree.outline.reload(hub, facet);
    panels.reload(hub, facet);
  };

  /** Presses a command of an entry: the one with the intent asked for, or one a person picks. */
  async function entryCommand(arg: unknown, title: string, only?: (n: Node) => boolean) {
    if (!isEntry(arg)) return;
    const env = tree.outline.envOf(arg.collection, host, changed);
    const n = env && (await pickCommand(host, title, arg.entry.actions, only));
    if (env && n) await runCommand(env, n);
  }

  ctx.subscriptions.push(
    view,
    tree,
    panels,
    modules,
    frames,
    vscode.commands.registerCommand("sparrow.addHub", async () => {
      const text = await vscode.window.showInputBox({
        title: "Sparrow: Add Hub", prompt: "The hub's web address", placeHolder: "https://hub.example.com",
        validateInput: (v) => (v.trim() ? hubUrlProblem(v) : undefined),
      });
      const url = text && hubUrl(text);
      if (url) await settings().update("hubs", withHub(configured(), url), vscode.ConfigurationTarget.Global);
    }),
    vscode.commands.registerCommand("sparrow.removeHub", async (arg?: unknown) => {
      const hub = await pick(arg, "Remove which hub?");
      if (!hub) return;
      await hub.signOut().catch(() => undefined); // its login goes with it
      await settings().update("hubs", withoutHub(configured(), hub.url), vscode.ConfigurationTarget.Global);
    }),
    vscode.commands.registerCommand("sparrow.signIn", async (arg?: unknown) => {
      const hub = await pick(arg, "Sign in to which hub?");
      if (!hub) return;
      try {
        await vscode.window.withProgress(
          { location: vscode.ProgressLocation.Notification, title: `Signing in to ${hub.url}…`, cancellable: true },
          async (_, cancel) => {
            const abort = new AbortController();
            cancel.onCancellationRequested(() => abort.abort());
            await hub.signIn((url) => vscode.env.openExternal(vscode.Uri.parse(url)), abort.signal);
          },
        );
      } catch (e) {
        void vscode.window.showErrorMessage(`Sparrow: ${e instanceof Error ? e.message : e}`);
      }
      tree.refresh();
      listed();
    }),
    vscode.commands.registerCommand("sparrow.signOut", async (arg?: unknown) => {
      const hub = await pick(arg, "Sign out of which hub?");
      if (!hub) return;
      await hub.signOut();
      tree.refresh();
      listed();
    }),
    vscode.commands.registerCommand("sparrow.refresh", () => {
      for (const h of configured()) hubs.at(h).reload();
      tree.refresh();
      listed();
    }),
    vscode.commands.registerCommand("sparrow.openView", openView),
    vscode.commands.registerCommand("sparrow.entry.open", async (arg?: unknown) => {
      const env = isEntry(arg) && arg.entry.open && tree.outline.envOf(arg.collection, host, changed);
      if (env && isEntry(arg) && arg.entry.open) await runCommand(env, arg.entry.open);
    }),
    vscode.commands.registerCommand("sparrow.entry.primary", (arg?: unknown) => entryCommand(arg, "Primary Action", intended("primary"))),
    vscode.commands.registerCommand("sparrow.entry.destructive", (arg?: unknown) => entryCommand(arg, "Destructive Action", intended("destructive"))),
    vscode.commands.registerCommand("sparrow.entry.actions", (arg?: unknown) => entryCommand(arg, "Actions")),
    vscode.commands.registerCommand("sparrow.collection.add", async (arg?: unknown) => {
      if (!isCollection(arg) || !(arg.node.add?.t === "form" || arg.node.add?.t === "action")) return;
      const env = tree.outline.envOf(arg, host, changed);
      if (env) await runCommand(env, arg.node.add);
    }),
    vscode.commands.registerCommand("sparrow.collection.search", async (arg?: unknown) => {
      if (!isCollection(arg) || !arg.feed) return;
      const text = await vscode.window.showInputBox({ title: `Search ${arg.label}`, value: arg.feed.query, prompt: "Leave it empty to list everything" });
      if (text !== undefined) await arg.feed.search(text);
    }),
    vscode.commands.registerCommand("sparrow.collection.filter", async (arg?: unknown) => {
      if (!isCollection(arg) || !arg.node.filters.length) return;
      const env = tree.outline.envOf(arg, host, changed);
      const values = env && (await askFilters(env, arg.node, `Filter ${arg.label}`, arg.filters));
      if (values) tree.outline.filter(arg, values);
    }),
    vscode.commands.registerCommand("sparrow.collection.more", async (arg?: unknown) => {
      if (isCollection(arg)) await arg.feed?.more();
    }),
    vscode.commands.registerCommand("sparrow.viewActions", async () => {
      const v = panels.active();
      if (!v) return;
      const items = v.page.actions.map((a) => ({ label: a.label, description: a.intent === "normal" ? undefined : a.intent, id: a.id }));
      const one = items.length === 1 ? items[0] : await vscode.window.showQuickPick(items, { title: v.page.title });
      if (one) await v.run(one.id);
    }),
    view.onDidCollapseElement((e) => tree.outline.collapsed(e.element)),
    vscode.workspace.onDidChangeConfiguration((e) => {
      if (e.affectsConfiguration("sparrow.hubs")) tree.refresh();
      if (e.affectsConfiguration("sparrow.hubs") || e.affectsConfiguration("sparrow.code.approve")) listed();
    }),
    vscode.window.onDidChangeActiveColorTheme(() => modules.theme()),
  );
  listed();
  return { hubs: configured, hub: (url) => hubs.at(url), tree, views: () => panels.list(), onDidOpenView: panels.onDidOpen.event };
}
