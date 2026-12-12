// The same places as the Hubs tree, arranged around the chosen project.
// Only visible destinations subscribe to their page and read its collection.
import * as vscode from "vscode";
import { titleOf } from "../../../../../go/cmd/sparrow/shell/nav.js";
import { applyWrites, choose, type Node } from "../../../../../go/cmd/sparrow/shell/view.js";
import { runCommand, targetOf, type Host } from "./commands";
import { mainView } from "./feed";
import { codicon, commandIcon } from "./icons";
import type { EntryAction, ModuleCommands } from "./modulecommands";
import { idOf, type Here, type Navigators, type Snapshot } from "./navigator";
import { catalog, Destination, placesOf, roots, type Project, type Scope } from "./projects";
import type { Navigation } from "./navigate";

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

class Rows implements vscode.TreeDataProvider<Row> {
  readonly event = new vscode.EventEmitter<Row | undefined>();
  readonly onDidChangeTreeData = this.event.event;
  readonly view: vscode.TreeView<Row>;
  roots: Row[] = [];
  constructor(readonly id: string) {
    this.view = vscode.window.createTreeView("sparrow." + id, { treeDataProvider: this });
  }
  getTreeItem(row: Row) { return row; }
  getChildren(row?: Row) { return row ? row.children ?? [] : this.roots; }
  set(rows: Row[]) {
    this.roots = rows;
    this.event.fire(undefined);
  }
  items() { return this.roots.flatMap((r) => [r, ...r.children ?? []]); }
  dispose() {
    this.event.dispose();
    this.view.dispose();
  }
}

function group(d: Destination, host: Host, changed: (hub: string, facet: string) => void, modules: ModuleCommands): Row {
  const { scope: p, here } = d;
  const { nav, snapshot, hub } = p;
  const title = titleOf(snapshot.m, here.node);
  const binding = d.binding;
  const current = () => !!binding && d.binding === binding && binding.feed?.status.state !== "error" && d.available;
  const page = (state?: Record<string, unknown>) => d.available && nav.open(here, state, "keep");
  const row = new Row(title, codicon(here.node.icon), () => page());
  row.id = idOf(hub, here.steps);
  row.tooltip = d.error;
  if (!binding) return row;
  const { feed, calls, facet } = binding;
  const command = async (n: Node) => {
    if (!current()) return;
    const write = async (result?: unknown) => {
      if (!current() || (n.t !== "action" && n.t !== "form") || !n.write.length) return;
      const at = n.me ? { ...n.at, item: { schema: n.me.output, value: result } } : n.at;
      const next = applyWrites(calls.model, binding.state, n.write, at);
      if (!next.state) return host.warn(next.error);
      await page(Object.fromEntries(n.write.map((w) => [w.state, next.state[w.state]?.value])));
    };
    await runCommand({ hub, facet, calls, host, main: (f) => mainView(nav.hub, f), changed: () => changed(hub, facet), current, write }, n);
  };
  const rows: Row[] = [];
  if (feed?.status.state !== "error") for (const n of binding.actions) {
    if (n.t !== "link" && !((n.t === "form" || n.t === "action") && n.enabled)) continue;
    const create = n.t !== "link" && n.me?.effect === "create";
    if (!here.node.for && !create && (n.emphasis !== "primary" || here.node.destination === "project")) continue;
    const action = new Row(n.label, commandIcon(n.icon, n.t === "link" ? undefined : n.me?.effect), () => command(n));
    action.id = row.id + "|action|" + (n.id ?? rows.length);
    rows.push(action);
  }
  if (feed?.status.state === "error") {
    const retry = new Row("Retry", "warning", () => d.available && d.binding === binding && feed.load());
    retry.tooltip = feed.status.error?.detail ?? feed.status.error?.title;
    rows.push(retry);
  } else if (feed) {
    for (const e of feed.entries) {
      if (e.id == null) continue;
      const item = new Row(e.title, codicon(here.node.icon), () => {
        if (!current() || !feed.entries.includes(e)) return;
        const { select } = feed.node;
        if (select && !select.many) return page({ [select.state]: choose(feed.node, feed.entries, [e]) });
        if (e.open?.t === "link") return command(e.open);
        return page();
      }, [e.status?.text, ...e.badges?.map((b) => b.text) ?? [], !e.status && e.subtitle].filter(Boolean).join(" · "));
      item.id = row.id + "|" + e.key;
      item.tooltip = [e.subtitle, e.summary].filter(Boolean).join("\n") || undefined;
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
  row.children = rows;
  if (rows.length) row.collapsibleState = vscode.TreeItemCollapsibleState.Expanded;
  return row;
}

/** Retain subscriptions as long as their navigation and location are unchanged. */
class Sources {
  private all = new Map<string, Destination>();
  bind(places: { scope: Scope; here: Here }[], draw: () => void) {
    const next = new Map<string, Destination>();
    const start: Destination[] = [];
    for (const { scope, here } of places) {
      const key = idOf(scope.hub, here.steps);
      const old = this.all.get(key);
      if (old?.scope.snapshot === scope.snapshot && old.available) next.set(key, old);
      else {
        const d = new Destination(scope, here, draw);
        next.set(key, d);
        start.push(d);
      }
    }
    for (const [k, d] of this.all) if (next.get(k) !== d) d.dispose();
    this.all = next;
    for (const d of start) void d.start();
  }
  visible() { return [...this.all.values()].filter((d) => d.available); }
  dispose() {
    for (const d of this.all.values()) d.dispose();
    this.all.clear();
  }
}

type DrawGroup = (d: Destination) => Row;

class Section extends Rows {
  private readonly sources = new Sources();
  private places: { scope: Scope; here: Here }[] = [];
  constructor(id: string, readonly role: string, readonly render: DrawGroup) {
    super(id);
    this.view.onDidChangeVisibility(() => this.sync());
  }
  readonly draw = () => {
    const hubs = new Set(this.places.map(({ scope }) => scope.hub));
    const rows = this.sources.visible().map((d) => {
      const row = this.render(d);
      if (hubs.size > 1) row.description = d.scope.hub.replace(/^https?:\/\//, "");
      if (d.pending) {
        row.collapsibleState = vscode.TreeItemCollapsibleState.Expanded;
        return this.roots.find((r) => r.id === row.id) ?? row;
      }
      return row;
    });
    this.set(rows);
  };

  bind(p: Project | undefined, hubs: Scope[]) {
    this.places = p ? placesOf(p).filter((h) => h.node.destination === this.role && h.node.entries).map((here) => ({ scope: p, here }))
      : hubs.flatMap((scope) => roots(scope, this.role).map((here) => ({ scope, here })));
    void execute("setContext", "sparrow." + this.role, !!this.places.length);
    this.sync();
  }
  private sync() {
    this.sources.bind(this.view.visible ? this.places : [], this.draw);
    this.draw();
  }
  reload(hub: string, facet: string, finished = false) {
    for (const d of this.sources.visible()) {
      if (d.scope.hub !== hub || !d.binding?.feed) continue;
      const { feed } = d.binding;
      if (d.binding.facet === facet || (finished && this.role === "resource" && !feed.node.stream)) void feed.load(false);
    }
  }
  dispose() {
    this.sources.dispose();
    super.dispose();
  }
}

export function projectViews(ctx: vscode.ExtensionContext, navs: Navigators, urls: () => string[], navigation: Navigation, host: Host, changed: (hub: string, facet: string) => void, modules: ModuleCommands) {
  const list = new Rows("projects");
  // Keep the switcher beside the window controls, ahead of diagnostics and progress.
  const status = vscode.window.createStatusBarItem("sparrow.project", vscode.StatusBarAlignment.Left, 10001);
  status.name = "Sparrow Project";
  status.command = "sparrow.switchProject";
  const snapshots = new Map<string, Snapshot>();
  const scopes = (): Scope[] => [...snapshots].map(([hub, snapshot]) => ({ hub, snapshot, nav: navs.of(hub) }));
  const render = (d: Destination) => group(d, host, changed, modules);
  const projectActions = new Sources();
  const sections = [
    new Section("resources", "resource", render),
    new Section("messages", "channel", render),
    new Section("jobs", "job", render),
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
    const manage = selected && window.mode !== "project" && scopes().some((s) => roots(s, "resource").length) ? { label: "All resources" } : undefined;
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
    const hubs = scopes();
    projectActions.bind(!selected && list.view.visible
      ? hubs.flatMap((scope) => roots(scope, "project").map((here) => ({ scope, here }))) : [], drawProjects);
    drawProjects();
    // A project workspace can still be resolving its key or have lost access.
    // In either case it must never subscribe to the hub-wide inventories.
    for (const section of sections) section.bind(selected, mounted() ? [] : hubs);
  }

  function drawProjects() {
    const selected = current();
    if (selected) {
      const { nav, snapshot } = selected;
      const places = placesOf(selected);
      const open = (h: Here) => selected === current() && nav.current === snapshot && nav.open(h, undefined, "keep");
      list.set(places.length
        ? places.map((h) => new Row(titleOf(snapshot.m, h.node), codicon(h.node.icon), () => open(h)))
        : [new Row("Overview", "home", () => open(selected.here))]);
    } else {
      const actions = extras.map((a) => new Row(a.label, a.icon, () => extras.includes(a) && a.run(), a.hub));
      const create = projectActions.visible().flatMap((d) => {
        const commands = render(d).children ?? [];
        if (snapshots.size > 1) for (const c of commands) c.description = d.scope.hub;
        return commands;
      });
      list.set([...actions, ...create, ...choices.map(projectRow)]);
    }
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
    projectActions.dispose();
    for (const section of sections) section.bind(undefined, []);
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
    list, status, projectActions, list.view.onDidChangeVisibility(draw), ...sections,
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
    reload(hub: string, facet: string, finished = false) { for (const section of sections) section.reload(hub, facet, finished); },
  };
}
