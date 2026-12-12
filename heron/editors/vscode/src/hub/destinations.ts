// The same places as the Hubs tree, arranged around the chosen project.
// Only visible destinations subscribe to their page and read its collection.
import * as vscode from "vscode";
import { titleOf } from "../../../../../go/cmd/sparrow/shell/nav.js";
import { applyWrites, choose, type Node } from "../../../../../go/cmd/sparrow/shell/view.js";
import { runCommand, targetOf, type Host } from "./commands";
import { codicon } from "./icons";
import type { TreeNode } from "./items";
import type { EntryAction, ModuleCommands } from "./modulecommands";
import { idOf, type Here, type Navigators, type Snapshot } from "./navigator";
import { catalog, Destination, placesOf, type Project } from "./projects";
import type { Navigation } from "./navigate";
import type { HubTree } from "./tree";

const execute = vscode.commands.executeCommand;
interface ProjectAction {
  label: string;
  icon: string;
  hub: string;
  more?: boolean;
  run(): Thenable<unknown>;
}

class Row extends vscode.TreeItem {
  children?: Row[];
  project?: Project;
  actions?: () => Promise<void>;
  constructor(label: string, icon: string, readonly open?: () => unknown, description?: string) {
    super(label);
    this.iconPath = new vscode.ThemeIcon(icon);
    this.description = description;
    if (open) this.command = { command: "sparrow.destination.open", title: "Open", arguments: [this] };
  }
}

const hasManagement = (hubs: ReadonlyMap<string, Snapshot>) => [...hubs.values()].some((s) => s.nav.roots.some((n) => n.destination !== "project"));

type Item = Row | TreeNode;

class Rows implements vscode.TreeDataProvider<Item> {
  readonly event = new vscode.EventEmitter<Item | Item[] | undefined>();
  readonly onDidChangeTreeData = this.event.event;
  readonly view: vscode.TreeView<Item>;
  roots: Item[] = [];
  constructor(readonly id: string, readonly tree: HubTree) {
    this.view = vscode.window.createTreeView("sparrow." + id, { treeDataProvider: this });
  }
  getTreeItem(row: Item) { return row instanceof Row ? row : this.tree.getTreeItem(row); }
  getChildren(row?: Item) {
    if (!row) return this.roots;
    return row instanceof Row ? row.children ?? [] : this.tree.getChildren(row);
  }
  set(rows: Item[]) {
    this.roots = rows;
    this.event.fire(undefined);
  }
  items() {
    return this.roots.flatMap((r) => [r, ...("children" in r ? r.children ?? [] : [])]).map((r) => this.getTreeItem(r));
  }
  dispose() {
    this.event.dispose();
    this.view.dispose();
  }
}

function group(d: Destination, host: Host, changed: (hub: string, facet: string) => void, modules: ModuleCommands): Row {
  const { project: p, here } = d;
  const { nav, snapshot, hub } = p;
  const title = titleOf(snapshot.m, here.node);
  const binding = d.binding;
  const current = () => !!binding && d.binding === binding && binding.feed.status.state !== "error" && d.available;
  const page = (state?: Record<string, unknown>) => d.available && nav.open(here, state, "keep");
  const row = new Row(title, codicon(here.node.icon), () => page());
  row.id = idOf(hub, here.steps);
  row.tooltip = d.error;
  if (!binding) return row;
  const { feed, calls } = binding;
  const facet = feed.node.f.name;
  const command = async (n: Node) => {
    if (!current()) return;
    const write = async (result?: unknown) => {
      if (!current() || (n.t !== "action" && n.t !== "form") || !n.write.length) return;
      const at = n.me ? { ...n.at, item: { schema: n.me.output, value: result } } : n.at;
      const next = applyWrites(calls.model, binding.state, n.write, at);
      if (!next.state) return host.warn(next.error);
      await page(Object.fromEntries(n.write.map((w) => [w.state, next.state[w.state]?.value])));
    };
    await runCommand({ hub, facet, calls, host, changed: () => changed(hub, facet), current, write }, n);
  };
  const rows: Row[] = [];
  if (feed.status.state === "error") {
    const retry = new Row("Retry", "warning", () => d.available && d.binding === binding && feed.load());
    retry.tooltip = feed.status.error?.detail ?? feed.status.error?.title;
    rows.push(retry);
  } else {
    for (const e of feed.entries) {
      if (e.id == null) continue;
      const item = new Row(e.title, codicon(here.node.icon), () => {
        if (!current() || !feed.entries.includes(e)) return;
        const { select } = feed.node;
        if (select) return page({ [select.state]: choose(feed.node, feed.entries, [e]) });
        if (e.open?.t === "link") return command(e.open);
        return page();
      }, [e.status?.text, ...e.badges?.map((b) => b.text) ?? [], e.subtitle].filter(Boolean).join(" · "));
      item.id = row.id + "|" + e.key;
      item.tooltip = e.summary;
      const actions: EntryAction[] = [];
      for (const n of e.actions) {
        if (n.t === "link" || ((n.t === "form" || n.t === "action") && n.enabled)) actions.push({ label: n.label, run: () => command(n) });
      }
      if (e.open?.t === "link") actions.push(...modules.actions(facet, targetOf({ hub, facet }, e.open), e.thing.value));
      if (actions.length) {
        item.contextValue = "destinationActions";
        item.actions = async () => {
          if (!current() || !feed.entries.includes(e)) return;
          const pick = await host.pick({ title: e.title, items: actions.map((value) => ({ label: value.label, value })) });
          if (pick && current() && feed.entries.includes(e)) await (pick.value as EntryAction).run();
        };
      }
      rows.push(item);
    }
    if (feed.next !== undefined) rows.push(new Row("Load more…", "ellipsis", () => current() && feed.more()));
  }
  if (feed.status.state !== "error") for (const n of binding.actions) {
    if (n.t === "link" || ((n.t === "form" || n.t === "action") && n.enabled)) rows.push(new Row(n.label, codicon(n.icon), () => command(n)));
  }
  row.children = rows;
  if (rows.length) row.collapsibleState = vscode.TreeItemCollapsibleState.Expanded;
  return row;
}

class Section extends Rows {
  private sources: Destination[] = [];
  private project?: Project;
  private readonly watch?: vscode.Disposable;
  constructor(id: string, readonly role: string, host: Host, changed: (hub: string, facet: string) => void, modules: ModuleCommands, tree: HubTree, readonly hubs?: ReadonlyMap<string, Snapshot>) {
    super(id, tree);
    this.draw = () => {
      if (!this.project && this.hubs) {
        this.set(this.view.visible ? tree.outline.management(this.hubs) : []);
        return;
      }
      const rows = this.sources.filter((d) => d.available).map((d) => {
        const row = group(d, host, changed, modules);
        // Keep the last rows of this exact place during a refresh. Their old
        // commands are inert once the previous binding has been retired.
        if (d.pending) {
          // VS Code keeps the first expansion state it sees for an id.
          row.collapsibleState = vscode.TreeItemCollapsibleState.Expanded;
          return this.roots.find((r) => r instanceof Row && r.id === row.id) ?? row;
        }
        return row;
      });
      if (rows.length !== this.roots.length || rows.some((r, i) => r !== this.roots[i])) this.set(rows);
    };
    this.view.onDidChangeVisibility(() => this.bind(this.project));
    if (this.hubs) {
      this.view.onDidCollapseElement(({ element }) => {
        if (!(element instanceof Row)) tree.outline.collapsed(element);
      });
      this.watch = tree.onDidChangeTreeData((nodes) => {
        if (!this.project && this.view.visible && nodes) this.event.fire(nodes);
      });
    }
  }
  readonly draw: () => void;

  // Keep the container in place through a refresh. Hiding a whole Activity
  // Bar container switches the person out of it, even if it returns at once.
  bind(p?: Project, updateContext = false) {
    if (updateContext && p && p.projectId === this.project?.projectId && p.at === this.project.at && p.snapshot === this.project.snapshot) return;
    this.project = p;
    for (const d of this.sources) d.dispose();
    const places = p ? placesOf(p).filter((h) => h.node.destination === this.role && h.node.entries) : [];
    const management = !p && this.hubs && hasManagement(this.hubs);
    if (updateContext) void execute("setContext", "sparrow." + this.role, !!(places.length || management));
    this.sources = p && this.view.visible ? places.map((h) => new Destination(p, h, this.draw)) : [];
    for (const d of this.sources) void d.start();
    this.draw();
  }

  reload(hub: string, facet: string) {
    for (const d of this.sources) if (d.project.hub === hub && d.binding?.feed.node.f.name === facet) void d.binding.feed.load(false);
  }

  dispose() {
    this.watch?.dispose();
    for (const d of this.sources) d.dispose();
    super.dispose();
  }
}

export function projectViews(ctx: vscode.ExtensionContext, navs: Navigators, tree: HubTree, urls: () => string[], navigation: Navigation, host: Host, changed: (hub: string, facet: string) => void, modules: ModuleCommands) {
  const list = new Rows("projects", tree);
  // Keep the switcher beside the window controls, ahead of diagnostics and progress.
  const status = vscode.window.createStatusBarItem("sparrow.project", vscode.StatusBarAlignment.Left, 10001);
  status.name = "Sparrow Project";
  status.command = "sparrow.switchProject";
  const snapshots = new Map<string, Snapshot>();
  const sections = [
    new Section("resources", "resource", host, changed, modules, tree, snapshots),
    new Section("messages", "channel", host, changed, modules, tree),
    new Section("jobs", "job", host, changed, modules, tree),
  ];
  const collections = new Set<string>();
  const releases = new Map<string, () => void>();
  const saved = (name: string) => ctx.globalState.get<string[]>("sparrow.projects." + name, []);
  const pins = new Set(saved("pins"));
  let recent = saved("recent");
  let active = ctx.workspaceState.get<string>("sparrow.project");
  let choices: Project[] = [];
  let extras: ProjectAction[] = [];
  let epoch = 0;
  let disposed = false;
  const { window, windows } = navigation;
  const mounted = () => window.mode === "project" && !!vscode.workspace.workspaceFolders?.length;
  const opensWorkspace = (p: Project) => window.mode === "project" || (window.mode === "empty" && !!p.roots?.length);

  function current() {
    const w = window.current();
    if (window.mode !== "project" && active) return choices.find((p) => p.projectId === active && !opensWorkspace(p));
    return choices.find((p) => p.hub === w?.hub && p.at === w.at && (!w.projectId || p.projectId === w.projectId));
  }

  function showProject(p?: Project) {
    void execute("setContext", "sparrow.hasProjects", !!(choices.length || extras.length));
    void execute("setContext", "sparrow.projectActive", !!p);
    if (!p || mounted()) return status.hide();
    const name = p.title.replace(/\s+/g, " ").trim();
    const chars = Array.from(name);
    const short = chars.length > 32 ? chars.slice(0, 31).join("") + "…" : name;
    status.text = "$(arrow-swap) " + short.replaceAll("$(", "\\$(");
    status.tooltip = `Switch Project…\n${name}\n${p.hub}`;
    status.accessibilityInformation = { label: `Switch project from ${name}`, role: "button" };
    status.show();
  }

  /** True when a workspace takes over the navigation, including a failed
   * switch. Never follow it by opening the target in the old window. */
  async function select(p: Project): Promise<boolean> {
    if (!choices.includes(p) || p.nav.current !== p.snapshot) return true;
    if (p === current()) return false;
    recent = [p.projectId, ...recent.filter((k) => k !== p.projectId)].slice(0, 30);
    await ctx.globalState.update("sparrow.projects.recent", recent);
    if (disposed || !choices.includes(p) || p.nav.current !== p.snapshot) return true;
    if (opensWorkspace(p)) {
      try {
        await windows.open(p, true);
      } catch (e) {
        void vscode.window.showErrorMessage(`Sparrow: can't open the workspace: ${e instanceof Error ? e.message : e}`);
      }
      return true;
    }
    active = p.projectId;
    void ctx.workspaceState.update("sparrow.project", active);
    draw();
    return false;
  }

  function description(p: Project, selected?: Project) {
    const tag = pins.has(p.projectId) ? "Pinned" : p !== selected && recent.includes(p.projectId) ? "Recent" : "";
    return [p === selected ? "Current" : "", tag, releases.size > 1 ? p.hub : ""].filter(Boolean).join(" · ");
  }

  async function pick(): Promise<void> {
    const selected = current();
    const items: (vscode.QuickPickItem & { project?: Project; action?: ProjectAction })[] = choices.map((p) => ({
      label: p.title, description: description(p, selected), detail: p.here.thing?.subtitle, project: p,
    }));
    const manage = selected && window.mode !== "project" && hasManagement(snapshots) ? { label: "All resources" } : undefined;
    if (extras.length || manage) items.push({ label: "", kind: vscode.QuickPickItemKind.Separator });
    if (manage) items.push(manage);
    for (const action of extras) items.push({ label: action.label, description: action.hub, action });
    const placeHolder = window.mode === "project" && windows.busy ? "Open a project in another window" : "Choose a project";
    const one = await vscode.window.showQuickPick(items, { title: "Switch Project", placeHolder });
    if (one?.project) {
      await select(one.project);
      return;
    }
    if (manage && one === manage && current() === selected) {
      active = undefined;
      void ctx.workspaceState.update("sparrow.project", active);
      draw();
      await execute("sparrow.resources.focus");
      return;
    }
    const action = one?.action;
    if (!action || !extras.includes(action)) return;
    await action.run();
    if (action.more && !disposed) {
      await refresh();
      if (!disposed && current()?.projectId === selected?.projectId) await pick();
    }
  }

  function projectRow(p: Project) {
    const pinned = pins.has(p.projectId);
    const row = new Row(p.title, pinned ? "pinned" : "project", () => select(p), description(p));
    row.project = p;
    row.id = p.projectId;
    row.tooltip = p.here.thing?.subtitle ?? p.hub;
    row.contextValue = pinned ? "pinnedProject" : "project";
    return row;
  }

  function draw() {
    const selected = current();
    const order = (p: Project) => [selected?.projectId, ...pins, ...recent].indexOf(p.projectId) >>> 0;
    choices.sort((a, b) => order(a) - order(b));
    showProject(selected);
    if (selected) {
      const { nav, snapshot } = selected;
      const places = placesOf(selected);
      const open = (h: Here) => selected === current() && nav.current === snapshot && nav.open(h, undefined, "keep");
      list.set(places.length
        ? places.map((h) => new Row(titleOf(snapshot.m, h.node), codicon(h.node.icon), () => open(h)))
        : [new Row("Overview", "home", () => open(selected.here))]);
    } else {
      const actions = extras.map((a) => new Row(a.label, a.icon, () => extras.includes(a) && a.run(), a.hub));
      list.set([...actions, ...choices.map(projectRow)]);
    }
    for (const section of sections) section.bind(selected, true);
  }

  async function refresh() {
    const generation = ++epoch;
    const all = urls();
    for (const [url, release] of releases) if (!all.includes(url)) {
      release();
      releases.delete(url);
    }
    const available = new Map<string, Snapshot>();
    const ids = new Set<string>();
    const next: Project[] = [];
    const other: ProjectAction[] = [];
    await Promise.all(all.map(async (url) => {
      const nav = navs.of(url);
      if (!releases.has(url)) releases.set(url, nav.attach());
      try {
        const w = window.current();
        // Fetch later pages on restore only. Their own notifications must
        // not recursively start a second search for the same project.
        const selected = current();
        const restore = w?.hub === url && window.mode === "project" ? w.at : selected?.hub === url ? selected.at : undefined;
        const c = await catalog(nav, collections.size ? undefined : restore);
        if (generation !== epoch) return;
        if (nav.current) available.set(url, nav.current);
        for (const id of c.collections) ids.add(id);
        if (c.signIn) other.push({ label: "Sign In", icon: "sign-in", hub: url, run: () => execute("sparrow.signIn", url) });
        next.push(...c.choices);
        for (const t of c.more) other.push({ label: "Load more…", icon: "ellipsis", hub: url, more: true, run: () => t.feed.more() });
      } catch {
        other.push({ label: "Retry", icon: "warning", hub: url, run: () => execute("sparrow.refresh") });
      }
    }));
    if (disposed || generation !== epoch) return;
    snapshots.clear();
    for (const url of all) if (available.has(url)) snapshots.set(url, available.get(url)!);
    collections.clear();
    for (const id of ids) collections.add(id);
    choices = next;
    extras = other;
    draw();
  }

  function reset() {
    snapshots.clear();
    collections.clear();
    choices = [];
    extras = [];
    showProject();
    list.set([]);
    for (const section of sections) section.bind();
    void refresh();
  }

  const off = navs.listen((url, id) => {
    if (disposed || !releases.has(url)) return;
    if (!id) {
      const snapshot = navs.of(url).current;
      if (!snapshot) reset();
      else if (snapshots.get(url) !== snapshot) void refresh();
    } else if (collections.has(id)) void refresh();
  });
  const register = vscode.commands.registerCommand;
  const projectOf = (r?: Row) => {
    const p = r instanceof Row ? r.project : current();
    return p && choices.includes(p) && p.nav.current === p.snapshot ? p : undefined;
  };
  ctx.subscriptions.push(
    { dispose() { disposed = true; off(); for (const release of releases.values()) release(); } },
    list, status, ...sections,
    register("sparrow.switchProject", pick),
    register("sparrow.destination.open", (r) => r instanceof Row && r.open?.()),
    register("sparrow.destination.actions", (r) => r instanceof Row && r.actions?.()),
    register("sparrow.project.workspace", (r?: Row) => {
      const p = projectOf(r);
      if (p) return execute("sparrow.openAsWorkspace", p);
    }),
    register("sparrow.project.pin", (r?: Row) => {
      const id = projectOf(r)?.projectId;
      if (!id) return;
      if (!pins.delete(id)) pins.add(id);
      void ctx.globalState.update("sparrow.projects.pins", [...pins]);
      draw();
    }),
  );
  void refresh();
  return {
    reset,
    recheck() { collections.clear(); void refresh(); },
    projectStatus: () => current() && !mounted() ? status : undefined,
    selectAt(hub: string, at: string) {
      const p = choices.find((p) => p.hub === hub && p.at === at);
      return p && select(p);
    },
    items(id: string) {
      return [list, ...sections].find((s) => s.id === id)?.items() ?? [];
    },
    redraw() { if (!disposed) for (const section of sections) section.draw(); },
    reload(hub: string, facet: string) { for (const section of sections) section.reload(hub, facet); },
  };
}
