// Going to places and bringing them into windows (sparrow.heron.tools.vscode.hub_go_to, hub_uri, hub_files,
// hub_workspace_files, hub_open_workspace, hub_workspace_scope): `Sparrow: Go to…`, the links that open a place and the
// `Copy Link` of one, a place as a window, with its files as the folders where it names them, the switch from one
// workspace to another, a facet's files added to the window, and what the window knows of the place it belongs to.
import * as vscode from "vscode";
import { filesFacets } from "./files";
import { unauthenticated, type Hub, type Hubs } from "./hub";
import { hubUrl, withHub } from "./hubs";
import { formatLocation, linkOf, parseLocation, LocationError, readLink } from "./links";
import { codicon } from "./icons";
import { authorityOf } from "./mount";
import type { Panels } from "./panels";
import { facetPlaces, findPlaces, locationOfView, remember, type Place, type Places, type Recent } from "./places";
import { folderUri, inferWindow, projectMode, readWindow, workspaceOf, WINDOW_SETTING, type WindowContext } from "./windows";

export type { Place, Places, Root } from "./places";
export type { WindowContext } from "./windows";

/** Which hub and place a window belongs to, and when that changes. */
export class WindowScope implements vscode.Disposable {
  private value?: WindowContext;
  mode: ReturnType<typeof projectMode> = "empty";
  private readonly changed = new vscode.EventEmitter<WindowContext | undefined>();
  /** Fires with the window's context, or undefined where it has none. */
  readonly onDidChange = this.changed.event;
  private readonly subs: vscode.Disposable[];

  constructor(private readonly urls: () => string[]) {
    this.read();
    this.subs = [
      vscode.workspace.onDidChangeConfiguration((e) => e.affectsConfiguration(`sparrow.${WINDOW_SETTING}`) && this.read()),
      vscode.workspace.onDidChangeWorkspaceFolders(() => this.read()),
      vscode.workspace.onDidChangeConfiguration((e) => e.affectsConfiguration("sparrow.hubs") && this.read()),
    ];
  }

  /** The hub and place this window's workspace file names, else the hub whose files its folders all are; undefined in a window with neither. */
  current(): WindowContext | undefined {
    return this.value;
  }

  private read() {
    const setting = vscode.workspace.getConfiguration("sparrow").inspect(WINDOW_SETTING)?.workspaceValue;
    const folders = vscode.workspace.workspaceFolders?.map((f) => f.uri) ?? [];
    const next = readWindow(setting) ?? inferWindow(folders, this.urls());
    const mode = projectMode(next, folders, !!vscode.workspace.workspaceFile || !!vscode.env.remoteName);
    if (mode === this.mode && JSON.stringify(next) === JSON.stringify(this.value)) return;
    this.mode = mode;
    this.value = next;
    void vscode.commands.executeCommand("setContext", "sparrow.window", !!next);
    void vscode.commands.executeCommand("setContext", "sparrow.window.hub", next?.hub ?? "");
    this.changed.fire(next);
  }

  dispose() {
    for (const s of this.subs) s.dispose();
    this.changed.dispose();
  }
}

/** The windows of places: a workspace file in the extension's global storage for each, opened as a window of its own. */
export class Windows {
  constructor(private readonly dir: vscode.Uri) {}

  /** Seed each project once. VS Code also saves the user's settings here. */
  async fileOf(p: Place): Promise<vscode.Uri> {
    const w = workspaceOf(p);
    const uri = vscode.Uri.joinPath(this.dir, "windows", w.path);
    let was: Uint8Array | undefined;
    try {
      was = await vscode.workspace.fs.readFile(uri);
    } catch (e) {
      if (!(e instanceof vscode.FileSystemError && e.code === "FileNotFound")) throw e;
    }
    if (!was || (!p.projectId && Buffer.from(was).toString() !== w.content)) {
      await vscode.workspace.fs.createDirectory(vscode.Uri.joinPath(uri, ".."));
      await vscode.workspace.fs.writeFile(uri, Buffer.from(w.content));
    }
    return uri;
  }

  /** Reusing a window restarts the extension host. Webviews can have
   * drafts that VS Code doesn't track as dirty documents. */
  get busy() {
    return vscode.window.terminals.length > 0
      || vscode.workspace.textDocuments.some((d) => d.isDirty)
      || vscode.window.tabGroups.all.some((g) => g.tabs.some((t) => t.isDirty || t.input instanceof vscode.TabInputWebview));
  }

  async open(p: Place, reuse = false): Promise<void> {
    const file = await this.fileOf(p);
    await vscode.commands.executeCommand("vscode.openFolder", file, { forceNewWindow: !reuse || this.busy });
  }
}

export interface NavigateDeps {
  ctx: vscode.ExtensionContext;
  hubs: Hubs;
  panels: Panels;
  /** The addresses of the hubs the person keeps. */
  urls(): string[];
  /** Adds a hub to the ones the person keeps. */
  addHub(url: string): Promise<void>;
  /** The hub a command is for. */
  pick(arg: unknown, placeHolder: string): Promise<Hub | undefined>;
  /** Tells the person a call needs a sign-in, with a button for it. */
  offerSignIn(hub: Hub, what: string): Promise<void>;
  /** The workspaces beside the one a location is in, for `Switch Workspace…`. */
  workspaces(hub: string, at: string): Promise<Place[]>;
}

/** What the extension gives the renderer: where the window stands, and the places it can replace. */
export interface Navigation {
  window: WindowScope;
  windows: Windows;
  /** The places `Go to…` and links reach: those of the hubs' navigation, once they're set. */
  places: Places;
  setPlaces(p: Places): void;
  /** Goes to a location of a hub as a link to it does, telling the person what stops it. */
  go(hub: string, at: string): Promise<void>;
}

const RECENT_KEY = "sparrow.recentPlaces";
const recents = (ctx: vscode.ExtensionContext) => ctx.globalState.get<Recent[]>(RECENT_KEY) ?? [];

/** Remembers a place the person opened, for `Go to…` to list first. */
export const rememberPlace = (ctx: vscode.ExtensionContext, hub: string, at: string): void => void ctx.globalState.update(RECENT_KEY, remember(recents(ctx), hub, at));

const noPlaces: Places = { list: async () => [], open: () => Promise.reject(new Error("no hub's places are known yet")) };

const isRecord = (x: unknown): x is Record<string, unknown> => typeof x === "object" && x !== null;

export function activateNavigation(d: NavigateDeps): Navigation {
  const window = new WindowScope(d.urls);
  const windows = new Windows(d.ctx.globalStorageUri);
  const hub = (url: string) => d.hubs.at(url);
  let places = noPlaces;
  const nav: Navigation = {
    window,
    windows,
    get places() {
      return places;
    },
    setPlaces: (p) => void (places = p),
    go,
  };

  /** Goes to a place, telling the person what stops it. */
  async function go(url: string, at: string) {
    try {
      await nav.places.open(url, at);
    } catch (e) {
      if (unauthenticated(e)) await d.offerSignIn(hub(url), "Can't open the place");
      else void vscode.window.showErrorMessage(`Sparrow: can't open the place: ${e instanceof Error ? e.message : e}`);
    }
  }

  /** `Sparrow: Go to…`: the places of the hubs ranked as the person types, those opened lately first while nothing is typed. */
  async function goTo() {
    if (!d.urls().length) {
      if ((await vscode.window.showInformationMessage("Sparrow: add a hub to go to its places.", "Add Hub")) === "Add Hub") await vscode.commands.executeCommand("sparrow.addHub");
      return;
    }
    type Item = vscode.QuickPickItem & { place?: Place };
    const several = d.urls().length > 1;
    const qp = vscode.window.createQuickPick<Item>();
    qp.title = "Sparrow: Go to…";
    qp.placeholder = "A place of your hubs, by its title, its keywords or its facet";
    qp.busy = true;
    let all: Place[] = [];
    // The items are in the order the ranking gives; `alwaysShow` keeps VS Code from filtering and sorting them again.
    const item = (place: Place): Item => ({
      label: `$(${codicon(place.icon)}) ${place.title}`,
      description: place.parents?.join(" › "),
      detail: several ? place.hub : undefined,
      alwaysShow: true,
      place,
    });
    const rule = (label: string): Item => ({ label, kind: vscode.QuickPickItemKind.Separator });
    const show = () => {
      const found = findPlaces(all, qp.value, recents(d.ctx));
      qp.items = found.recent.length ? [rule("Recently opened"), ...found.recent.map(item), rule("Places"), ...found.rest.map(item)] : found.rest.map(item);
    };
    qp.onDidChangeValue(show);
    qp.onDidAccept(() => {
      const p = qp.selectedItems[0]?.place;
      qp.hide();
      if (p) void go(p.hub, p.at);
    });
    qp.onDidHide(() => qp.dispose());
    qp.show();
    try {
      all = await nav.places.list();
    } finally {
      qp.busy = false;
    }
    show();
  }

  /** The hub and location a command's argument or the editor that has the focus names. */
  async function targetOf(arg: unknown): Promise<{ hub: string; at: string } | undefined> {
    if (isRecord(arg) && typeof arg.hub === "string" && typeof arg.at === "string") return { hub: arg.hub, at: arg.at };
    if (isRecord(arg) && arg.kind === "facet" && typeof arg.hub === "string" && isRecord(arg.facet) && typeof arg.facet.name === "string") {
      return { hub: arg.hub, at: formatLocation({ places: [{ facet: arg.facet.name, node: "main" }] }) };
    }
    const editor = d.panels.active();
    if (!editor) return;
    const { target, state } = editor;
    const location = locationOfView(target);
    if (target.places?.length) location.places = target.places;
    return { hub: target.hub, at: formatLocation({ ...location, state }) };
  }

  async function copyLink(arg?: unknown) {
    const t = await targetOf(arg);
    if (!t) return void vscode.window.showInformationMessage("Sparrow: this has no link to copy.");
    await vscode.env.clipboard.writeText(linkOf(t.hub, t.at));
    vscode.window.setStatusBarMessage("Sparrow: link copied", 3000);
  }

  /** The place a command is for: the one it was given, a facet of the tree that keeps files, or one a person picks among the places that name files. */
  async function filesPlace(arg: unknown): Promise<Place | undefined> {
    if (isRecord(arg) && typeof arg.hub === "string" && typeof arg.at === "string" && Array.isArray(arg.roots)) return arg as unknown as Place;
    if (isRecord(arg) && arg.kind === "facet" && typeof arg.hub === "string" && isRecord(arg.facet)) {
      const facet = arg.facet.name;
      return facetPlaces(arg.hub, await hub(arg.hub).model()).find((p) => p.roots?.some((r) => r.facet === facet));
    }
    const withFiles = (await nav.places.list()).filter((p) => p.roots?.length);
    if (!withFiles.length) return void vscode.window.showInformationMessage("Sparrow: none of your hubs' places names files.");
    const several = d.urls().length > 1;
    const one = await vscode.window.showQuickPick(
      withFiles.map((place) => ({ label: place.title, description: several ? place.hub : undefined, place })),
      { title: "Open Files in New Window", placeHolder: "A place with files" },
    );
    return one?.place;
  }

  async function openFiles(arg?: unknown) {
    try {
      const p = await filesPlace(arg);
      if (p) await windows.open(p);
    } catch (e) {
      if (unauthenticated(e) && isRecord(arg) && typeof arg.hub === "string") await d.offerSignIn(hub(arg.hub), "Can't open the files");
      else void vscode.window.showErrorMessage(`Sparrow: can't open the files: ${e instanceof Error ? e.message : e}`);
    }
  }

  /** `Open as Workspace`: a window of its own for a place, with its files as folders where it names them. */
  async function openAsWorkspace(arg?: unknown) {
    if (!isRecord(arg) || typeof arg.hub !== "string" || typeof arg.at !== "string" || typeof arg.title !== "string") return;
    try {
      await windows.open(arg as unknown as Place);
    } catch (e) {
      void vscode.window.showErrorMessage(`Sparrow: can't open the workspace: ${e instanceof Error ? e.message : e}`);
    }
  }

  /** `Switch Workspace…`: the workspace this window belongs to becomes another one beside it, in the same window. */
  async function switchWorkspace() {
    const w = window.current();
    if (!w?.at) return;
    try {
      const others = (await d.workspaces(w.hub, w.at)).filter((p) => p.at !== w.at);
      if (!others.length) return void vscode.window.showInformationMessage("Sparrow: this workspace has no other beside it to switch to.");
      const pick = await vscode.window.showQuickPick(
        others.map((place) => ({ label: `$(${codicon(place.icon)}) ${place.title}`, place })),
        { title: "Switch Workspace", placeHolder: "A workspace beside this one" },
      );
      if (pick) await windows.open(pick.place, true);
    } catch (e) {
      if (unauthenticated(e)) await d.offerSignIn(hub(w.hub), "Can't list the workspaces");
      else void vscode.window.showErrorMessage(`Sparrow: can't switch the workspace: ${e instanceof Error ? e.message : e}`);
    }
  }

  async function addFacetFiles(arg?: unknown) {
    const h = await d.pick(isRecord(arg) && arg.kind === "facet" ? arg.hub : undefined, "Add the files of a facet of which hub?");
    if (!h) return;
    try {
      const model = await h.model();
      const names = filesFacets(model);
      const authority = authorityOf(h.url);
      if (!authority) return;
      const facet = isRecord(arg) && arg.kind === "facet" && isRecord(arg.facet) && typeof arg.facet.name === "string" ? arg.facet.name : undefined;
      const name =
        facet && names.includes(facet)
          ? facet
          : (await vscode.window.showQuickPick(
              names.map((n) => ({ label: model.facets[n]?.title ?? n, description: n })),
              { title: "Add Facet Files to Workspace", placeHolder: names.length ? "A facet that keeps files" : "No facet of this hub implements sparrow.files" },
            ))?.description;
      if (!name) return;
      const uri = vscode.Uri.parse(folderUri(authority, name, "/"));
      if (vscode.workspace.workspaceFolders?.some((f) => f.uri.toString() === uri.toString())) return void vscode.window.showInformationMessage(`Sparrow: the files of ${name} are in this workspace.`);
      vscode.workspace.updateWorkspaceFolders(vscode.workspace.workspaceFolders?.length ?? 0, 0, { uri, name: model.facets[name]?.title ?? name });
    } catch (e) {
      if (unauthenticated(e)) await d.offerSignIn(h, "Can't read the hub's facets");
      else void vscode.window.showErrorMessage(`Sparrow: can't add the files: ${e instanceof Error ? e.message : e}`);
    }
  }

  /** A link `vscode://aiviarium.heron/open?hub=…&at=…`: the place on the hub, once the person has the hub. */
  async function handleUri(uri: vscode.Uri) {
    const fail = (why: string) => void vscode.window.showErrorMessage(`Sparrow: can't open the link: ${why}`);
    if (uri.path !== "/open") return fail("it isn't a link to a place.");
    const link = readLink(uri.query);
    const url = link && hubUrl(link.hub);
    if (!link || !url) return fail("it names no hub's web address.");
    try {
      parseLocation(link.at);
    } catch (e) {
      return fail(e instanceof LocationError ? e.message : String(e));
    }
    if (!d.urls().includes(url)) {
      const add = "Add Hub";
      const answer = await vscode.window.showWarningMessage(`The link is to a place on the hub at ${url}, which you haven't added. Add it and open the place? Add only hubs you trust.`, { modal: true }, add);
      if (answer !== add) return;
      await d.addHub(url);
    }
    await go(url, link.at);
  }

  /** Opens a link a person pastes, as a click on it does, which an editor that can't take a click, as one in a container, can't. */
  async function openLink(arg?: unknown) {
    const text =
      typeof arg === "string"
        ? arg
        : arg instanceof vscode.Uri
          ? arg.toString()
          : await vscode.window.showInputBox({ title: "Sparrow: Open Link", prompt: "A link to a place, copied with Copy Link", placeHolder: "vscode://aiviarium.heron/open?hub=…&at=…" });
    if (text === undefined || !text.trim()) return;
    const uri = vscode.Uri.parse(text.trim());
    if (uri.scheme !== vscode.env.uriScheme && uri.scheme !== "vscode") return void vscode.window.showErrorMessage("Sparrow: can't open the link: it isn't a link of the editor.");
    if (uri.authority.toLowerCase() !== d.ctx.extension.id.toLowerCase()) return void vscode.window.showErrorMessage("Sparrow: can't open the link: it is for another extension.");
    await handleUri(uri);
  }

  d.ctx.subscriptions.push(
    window,
    vscode.window.registerUriHandler({ handleUri }),
    vscode.commands.registerCommand("sparrow.goTo", goTo),
    vscode.commands.registerCommand("sparrow.copyLink", copyLink),
    vscode.commands.registerCommand("sparrow.openFilesInNewWindow", openFiles),
    vscode.commands.registerCommand("sparrow.openAsWorkspace", openAsWorkspace),
    vscode.commands.registerCommand("sparrow.switchWorkspace", switchWorkspace),
    vscode.commands.registerCommand("sparrow.addFacetFiles", addFacetFiles),
    vscode.commands.registerCommand("sparrow.openLink", openLink),
  );
  return nav;
}
