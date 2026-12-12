// The hub client of the desktop extension: the `sparrow.hubs` setting and its
// commands, signing in, the Sparrow tree of the hubs' navigation and the editors of views. The
// browser build leaves it out (sparrow.heron.tools.vscode.hub_desktop_only).
import { join } from "node:path";
import * as vscode from "vscode";
import { Code } from "./code";
import { intended, pickCommand, runCommand } from "./commands";
import { projectViews } from "./destinations";
import { filesFacets } from "./files";
import { revisions } from "./revisions";
import { SparrowFiles } from "./filesystem";
import { FrameServer } from "./frameserver";
import { Hub, Hubs, unauthenticated } from "./hub";
import { vscodeHost } from "./host";
import { hubUrl, hubUrlProblem, readHubs, withHub, withoutHub } from "./hubs";
import { jobOutput } from "./joboutput";
import type { MoreNode, PlaceNode } from "./items";
import { collectionOf } from "../../../../../go/cmd/sparrow/shell/nav.js";
import type { Node } from "../../../../../go/cmd/sparrow/shell/view.js";
import { Modules } from "./modules";
import { ModuleCommands } from "./modulecommands";
import { guessHub, Mount, type MountedHub } from "./mount";
import { activateNavigation, rememberPlace, type Navigation } from "./navigate";
import { Navigators } from "./navigator";
import { Panels, type OpenView } from "./panels";
import type { Cmd, ThemeV } from "./protocol";
import type { Trails } from "./target";
import { HubTree } from "./tree";

/** What the extension's tests reach of the hub client. */
export interface HubApi {
  hubs(): string[];
  hub(url: string): Hub;
  tree: HubTree;
  destinationItems(id: string): vscode.TreeItem[];
  projectStatus(): Readonly<vscode.StatusBarItem> | undefined;
  views(): OpenView[];
  onDidOpenView: vscode.Event<OpenView>;
  /** Which hub and place the window belongs to, the windows of places, and the places `Go to…` and links reach. */
  navigation: Navigation;
  /** The trails of places and the way to a location, which the editors of views ask the navigation. */
  trails: Trails;
}

const settings = () => vscode.workspace.getConfiguration("sparrow");
const configured = () => readHubs(settings().get("hubs"));

/** The kind of VS Code's theme, as code is told it. */
const kindOf = (k: vscode.ColorThemeKind): ThemeV["kind"] => (k === vscode.ColorThemeKind.Light ? "light" : k === vscode.ColorThemeKind.Dark ? "dark" : "contrast");

export function activateHubs(ctx: vscode.ExtensionContext): HubApi {
  const hubs = new Hubs(ctx.secrets, fetch, undefined, jobOutput(ctx, (hub, facet) => {
    projects.reload(hub, facet, true);
    panels.reloadLists(hub, facet);
  }));
  const navigators: Navigators = new Navigators({
    hubs, urls: configured, open: (to) => panels.open(to), opened: (hub, at) => rememberPlace(ctx, hub, at),
    recheck: (url) => { panels.recheck(url, !!navigators.of(url).current); listed(); },
  });
  const log = vscode.window.createOutputChannel("Sparrow");
  // The files of a facet are a file system of the scheme `sparrow` from the start, so a window opened onto them works before a tree is shown.
  const mounted = (): MountedHub[] =>
    configured().map((url) => {
      const hub = hubs.at(url);
      return {
        url,
        facets: async (fresh) => (fresh && hub.reload(), filesFacets(await hub.model())),
        open: (facet, method, input, sink, signal) => hub.channel(facet, 0, method, input, sink, signal),
      };
    });
  const mount = new Mount(mounted, { log: (t) => log.appendLine(t) });
  const files = new SparrowFiles(mount, {
    signIn: (url) => void offerSignIn(hubs.at(url), "Can't read the files"),
    addHub: (authority) =>
      void vscode.window
        .showInformationMessage(`Sparrow: this window has files of a hub at ${authority}, which you haven't added.`, "Add Hub")
        .then((a) => a && vscode.commands.executeCommand("sparrow.addHub", guessHub(authority))),
  });
  ctx.subscriptions.push(log, files, vscode.workspace.registerFileSystemProvider("sparrow", files, { isCaseSensitive: true }));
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
    revision: revisions(ctx, mount),
    panels: () => panels,
    open: (to) => panels.open(to).then(() => undefined),
    signIn: (hub) => Promise.resolve(vscode.commands.executeCommand("sparrow.signIn", hub)),
  });
  const commands = new ModuleCommands(host, vscode.commands.registerCommand, () => panels.active()?.target, (menu) => {
    void vscode.commands.executeCommand("setContext", "sparrow.facetCommands", menu);
    projects.redraw();
  });
  const modules = new Modules(code, { host, commands, vscode, theme: () => ({ kind: kindOf(vscode.window.activeColorTheme.kind), tokens: {} }) });
  /** Lists the hubs' facets again, for the modules they bring. */
  const listed = () => void modules.sync(hubs.sync(configured()));
  const panels = new Panels(ctx.extensionUri, {
    hubs,
    code,
    frames,
    host: () => host,
    changed: (hub, facet) => { tree.outline.reload(hub, facet); projects.reload(hub, facet); },
    signIn: async (hub) => void (await vscode.commands.executeCommand("sparrow.signIn", hub)),
    rebuilt: (hub, at) => navigators.of(hub).rebuilt(at),
    memo: ctx.workspaceState,
    trails: () => trails,
  });

  /** The hub a command is for: the tree node it came from, an address it was given, or the one a person picks. */
  async function pick(arg: unknown, placeHolder: string): Promise<Hub | undefined> {
    if (typeof arg === "string" && hubUrl(arg)) return hubs.at(arg);
    if (typeof arg === "object" && arg !== null && (arg as { kind?: unknown }).kind === "hub") return hubs.at((arg as { url: string }).url);
    const urls = configured();
    if (urls.length <= 1) return urls.length ? hubs.at(urls[0]) : undefined;
    const url = await vscode.window.showQuickPick(urls, { placeHolder });
    return url ? hubs.at(url) : undefined;
  }

  /** Keeps a hub among the person's. */
  const addHub = (url: string) => Promise.resolve(settings().update("hubs", withHub(configured(), url), vscode.ConfigurationTarget.Global));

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

  const navigation = activateNavigation({ ctx, hubs, panels, urls: configured, addHub, pick, offerSignIn, workspaces: (hub, at) => navigators.workspaces(hub, at) });
  navigation.setPlaces(navigators);
  const tree = new HubTree(navigators, hubs, configured, () => navigation.window.current(), (title) => (view.description = title));
  const view = vscode.window.createTreeView("sparrow.hubs", { treeDataProvider: tree });

  const isPlace = (x: unknown): x is PlaceNode => typeof x === "object" && x !== null && (x as { kind?: unknown }).kind === "place";
  const isMore = (x: unknown): x is MoreNode => typeof x === "object" && x !== null && (x as { kind?: unknown }).kind === "more";

  /** What a command of the tree or a title changed: the tree's collections and the open views of the facet read again. */
  const changed = (hub: string, facet: string) => {
    tree.outline.reload(hub, facet);
    panels.reload(hub, facet);
    projects.reload(hub, facet);
  };

  const projects = projectViews(ctx, navigators, configured, navigation, host, changed, commands);
  const refresh = () => { tree.refresh(); projects.reset(); };
  let known = configured();
  const forget = async (url: string) => {
    panels.forget(url);
    await modules.forget(url);
  };

  /** Presses a command of a thing: the one with the intent asked for, or one a person picks. */
  async function entryCommand(arg: unknown, title: string, only?: (n: Node) => boolean) {
    if (!isPlace(arg) || !arg.here.thing) return;
    const env = tree.outline.envOf(arg, host, changed);
    const n = env && (await pickCommand(host, title, arg.here.thing.actions, only));
    if (env && n) await runCommand(env, n);
  }

  /** Opens a place of the navigation in an editor, telling the person what stops it. */
  async function openPlace(arg: unknown, mode?: "keep") {
    if (!isPlace(arg)) return;
    try {
      await navigators.of(arg.hub).open(arg.here, undefined, mode);
    } catch (e) {
      if (unauthenticated(e)) await offerSignIn(hubs.at(arg.hub), "Can't open the place");
      else void vscode.window.showErrorMessage(`Sparrow: can't open the place: ${e instanceof Error ? e.message : e}`);
    }
  }

  ctx.subscriptions.push(
    view,
    tree,
    navigators,
    panels,
    modules,
    frames,
    vscode.commands.registerCommand("sparrow.addHub", async (address?: unknown) => {
      const text = await vscode.window.showInputBox({
        title: "Sparrow: Add Hub", prompt: "The hub's web address", placeHolder: "https://hub.example.com", value: typeof address === "string" ? address : undefined,
        validateInput: (v) => (v.trim() ? hubUrlProblem(v) : undefined),
      });
      const url = text && hubUrl(text);
      if (url) await addHub(url);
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
            await forget(hub.url);
          },
        );
      } catch (e) {
        void vscode.window.showErrorMessage(`Sparrow: ${e instanceof Error ? e.message : e}`);
      }
      refresh();
      listed();
      files.retry();
    }),
    vscode.commands.registerCommand("sparrow.signOut", async (arg?: unknown) => {
      const hub = await pick(arg, "Sign out of which hub?");
      if (!hub) return;
      await forget(hub.url);
      await hub.signOut();
      refresh();
      listed();
    }),
    vscode.commands.registerCommand("sparrow.refresh", () => {
      for (const h of configured()) hubs.at(h).reload();
      tree.refresh();
      projects.recheck();
      for (const h of configured()) panels.recheck(h);
      listed();
    }),
    vscode.commands.registerCommand("sparrow.openView", openView),
    vscode.commands.registerCommand("sparrow.facetCommands", () => commands.menu()),
    vscode.commands.registerCommand("sparrow.place.open", (arg) => openPlace(arg)),
    vscode.commands.registerCommand("sparrow.place.keep", (arg) => openPlace(arg, "keep")),
    vscode.commands.registerCommand("sparrow.entry.primary", (arg?: unknown) => entryCommand(arg, "Primary Action", intended("primary"))),
    vscode.commands.registerCommand("sparrow.entry.destructive", (arg?: unknown) => entryCommand(arg, "Destructive Action", intended("destructive"))),
    vscode.commands.registerCommand("sparrow.entry.actions", (arg?: unknown) => entryCommand(arg, "Actions")),
    vscode.commands.registerCommand("sparrow.collection.add", async (arg?: unknown) => {
      if (!isPlace(arg)) return;
      const s = await navigators.of(arg.hub).snapshot().catch(() => undefined);
      const c = s && collectionOf(s.m, arg.here.node, arg.here.held);
      const env = tree.outline.envOf(arg, host, changed);
      if (env && c?.t === "collection" && (c.add?.t === "form" || c.add?.t === "action")) await runCommand(env, c.add);
    }),
    vscode.commands.registerCommand("sparrow.collection.more", (arg?: unknown) => (isMore(arg) ? tree.outline.more(arg) : undefined)),
    vscode.commands.registerCommand("sparrow.tree.showMore", (arg?: unknown) => (isMore(arg) ? tree.outline.more(arg) : undefined)),
    vscode.commands.registerCommand("sparrow.viewActions", async () => {
      const v = panels.active();
      if (!v) return;
      const flat = (cs: Cmd[]): Cmd[] => cs.flatMap((c) => (c.kind === "menu" ? flat(c.items ?? []) : [c]));
      const items = flat(v.page.actions).filter((a) => !a.disabled).map((a) => ({ label: a.icon ? `$(${a.icon}) ${a.label}` : a.label, description: a.emphasis === "danger" ? "danger" : undefined, id: a.id }));
      const one = items.length === 1 ? items[0] : await vscode.window.showQuickPick(items, { title: v.page.title });
      if (one) await v.run(one.id);
    }),
    view.onDidCollapseElement((e) => tree.outline.collapsed(e.element)),
    vscode.workspace.onDidChangeConfiguration((e) => {
      if (e.affectsConfiguration("sparrow.hubs")) {
        const urls = configured();
        for (const url of known) if (!urls.includes(url)) void forget(url);
        known = urls;
        navigators.sync(urls);
        refresh();
        files.retry();
      }
      if (e.affectsConfiguration("sparrow.hubs") || e.affectsConfiguration("sparrow.code.approve")) listed();
    }),
    vscode.window.onDidChangeActiveColorTheme(() => modules.theme()),
    // An editor of a view that a reload of the window left opens again on the place it showed (hub_view_kept).
    vscode.window.registerWebviewPanelSerializer("sparrow.view", { deserializeWebviewPanel: (panel, state) => panels.restore(panel, state) }),
  );
  ctx.subscriptions.push(navigation.window.onDidChange(refresh));
  listed();
  const trails: Trails = {
    trail: (hub, places) => navigators.trail(hub, places),
    async go(hub, at) {
      if (!await projects.selectAt(hub, at)) await navigation.go(hub, at);
    },
  };
  return { hubs: configured, hub: (url) => hubs.at(url), tree, destinationItems: projects.items, projectStatus: projects.projectStatus, views: () => panels.list(), onDidOpenView: panels.onDidOpen.event, navigation, trails };
}
