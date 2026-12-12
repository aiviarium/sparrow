// The same places as the Hubs tree, arranged around the chosen project.
// Only visible destinations subscribe to their page and read its collection.
import * as vscode from "vscode";
import { children, sectionCommands, sectionEntry, titleOf } from "../../../../../go/cmd/sparrow/shell/nav.js";
import { applyWrites, nest, type Node } from "../../../../../go/cmd/sparrow/shell/view.js";
import { runCommand, targetOf, type Host } from "./commands";
import { mainView } from "./feed";
import { codicon, commandIcon } from "./icons";
import type { EntryAction, ModuleCommands } from "./modulecommands";
import { idOf, nodeHere, thingHere, type Here, type Navigators, type Snapshot } from "./navigator";
import { catalog, Destination, destinations, projectRoots, type DestinationSection, type Project, type Scope } from "./projects";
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
  items() {
    const visit = (r: Row): Row[] => [r, ...r.children?.flatMap(visit) ?? []];
    return this.roots.flatMap(visit);
  }
  dispose() {
    this.event.dispose();
    this.view.dispose();
  }
}

type Nested = ReturnType<typeof nest>;
type EntryChildren = (item: Row, here: Here, below: Nested, visit: (rows: Nested) => Row[]) => void;

function group(d: Destination, host: Host, changed: (hub: string, facet: string) => void, modules: ModuleCommands, entries?: EntryChildren): Row {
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
  if (feed?.status.state !== "error") for (const n of sectionCommands(snapshot.m, snapshot.nav, here.node, here.held, binding.actions)) {
    if (n.t !== "link" && !((n.t === "form" || n.t === "action") && n.enabled)) continue;
    if (!entries && (n.t === "link" || n.me?.effect !== "create")) continue;
    const action = new Row(n.label, commandIcon(n.icon, n.t === "link" ? undefined : n.me?.effect), () => command(n));
    action.id = row.id + "|action|" + (n.id ?? rows.length);
    rows.push(action);
  }
  if (feed?.status.state === "error") {
    const retry = new Row("Retry", "warning", () => d.available && d.binding === binding && feed.load());
    retry.tooltip = feed.status.error?.detail ?? feed.status.error?.title;
    rows.push(retry);
  } else if (feed) {
    const items = (tree: Nested): Row[] => tree.flatMap(({ entry: e, children }) => {
      if (e.id == null) return [];
      const item = new Row(e.title, codicon(here.node.icon), () => {
        if (!current()) return;
        const to = sectionEntry(feed.node, feed.entries, e);
        if (!to) return;
        if (to.link?.url) return host.external(to.link.url);
        if (here.node.kind === "collection" && !to.state && (!to.link || here.node.collection?.open)) {
          return nav.open(thingHere(here, e));
        }
        if (to.link) return host.open({
          ...targetOf({ hub, facet }, to.link), title: to.title, itemTitle: to.title, places: here.steps,
          opens: to.link.present === "sheet" ? "split" : here.node.opens ?? "keep",
        });
        return page(to.state);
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
      entries?.(item, thingHere(here, e), children, items);
      return [item];
    });
    rows.push(...items(feed.node.parent ? nest(feed.entries) : feed.entries.map((entry) => ({ entry, children: [] }))));
    if (feed.next !== undefined) rows.push(new Row("Load more…", "ellipsis", () => current() && feed.more()));
  }
  row.children = rows;
  if (rows.length) row.collapsibleState = vscode.TreeItemCollapsibleState.Expanded;
  return row;
}

/** Retain subscriptions as long as their navigation and location are unchanged. */
class Sources {
  private all = new Map<string, Destination>();
  get(key: string) { return this.all.get(key); }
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

type DrawGroup = (d: Destination, entries?: EntryChildren) => Row;

function pageRow(s: DestinationSection, here: Here, live: () => boolean) {
  const { hub, nav, snapshot } = s.scope;
  const row = new Row(titleOf(snapshot.m, here.node), codicon(here.node.icon), () =>
    live() && nav.current === snapshot && nav.open(here, undefined, here.node.opens ?? "keep"));
  row.id = idOf(hub, here.steps);
  return row;
}

/** A contributed view shows one declared section. The built-in Places view
 * groups every section without a contribution, including new declarations. */
class Section extends Rows {
  private readonly sources = new Sources();
  private readonly expanded = new Map<string, boolean>();
  private places: DestinationSection[] = [];
  private project?: string;
  private active?: boolean;
  constructor(id: string, readonly render: DrawGroup) {
    super(id);
    this.view.onDidChangeVisibility(this.draw);
    const toggle = (r: Row, open: boolean) => {
      if (!r.id || !this.items().includes(r)) return;
      this.expanded.set(r.id, open);
      this.draw();
    };
    this.view.onDidExpandElement((e) => toggle(e.element, true));
    this.view.onDidCollapseElement((e) => toggle(e.element, false));
  }

  async open() {
    const choices = this.places.filter((s) => !s.pages);
    const section = choices.length <= 1 ? choices[0] : (await vscode.window.showQuickPick(
      choices.map((s) => ({ label: s.scope.hub, section: s })), { title: "Open " + choices[0].title },
    ))?.section;
    if (section) return pageRow(section, section.places[0], () => this.places.includes(section)).open?.();
  }

  bind(places: DestinationSection[], project?: Project) {
    if (this.project !== project?.projectId) {
      this.project = project?.projectId;
      this.sources.dispose();
      this.expanded.clear();
      this.roots = [];
    }
    this.places = places;
    if (this.active !== !!places.length) {
      this.active = !!places.length;
      void execute("setContext", this.id === "places" ? "sparrow.hasPlaces" : "sparrow." + this.id, this.active);
    }
    if (this.id !== "places" && places.length) this.view.title = places[0].title;
    this.draw();
  }

  private branch(row: Row, initial: boolean, read: () => Row[]) {
    const open = this.expanded.get(row.id!) ?? initial;
    row.collapsibleState = open ? vscode.TreeItemCollapsibleState.Expanded : vscode.TreeItemCollapsibleState.Collapsed;
    if (open) row.children = read();
    return row;
  }

  readonly draw = () => {
    const places = this.view.visible ? this.places : [];
    const wanted: { scope: Scope; here: Here }[] = [];
    const previous = new Map(this.items().map((r) => [r.id, r]));
    const many = new Set(places.map((s) => s.scope.hub)).size > 1;
    const forest = (s: DestinationSection): Row[] => {
      const { scope } = s;
      const { m, nav } = scope.snapshot;
      const live = () => this.places.includes(s) && this.view.visible;
      const walk = (here: Here, root = false): Row[] => {
        const { node } = here;
        const row = pageRow(s, here, live);
        const nested = children(m, nav, node);
        const header = root && !many && this.id !== "places" && !s.pages;
        const plain = node.kind !== "collection" && node.entries === undefined;
        const read = (header && !nested.length) || !plain;
        if (!read && !nested.length) return [row];
        const entries: EntryChildren = (item, thing, below, visit) => {
          const nodes = children(m, nav, thing.node, true);
          if (nodes.length || below.length) this.branch(item, false, () => [
            ...nodes.flatMap((n) => walk(nodeHere(m, thing, n))), ...visit(below),
          ]);
        };
        const contents = () => {
          const rows = nested.flatMap((n) => walk(nodeHere(m, here, n)));
          if (read) {
            wanted.push({ scope, here });
            const d = this.sources.get(row.id!);
            if (d?.scope.snapshot === scope.snapshot && d.available) {
              row.tooltip = d.error;
              const children = this.render(d, entries).children ?? [];
              if (d.pending && !children.length) return header ? this.roots : previous.get(row.id)?.children ?? rows;
              rows.push(...children);
            }
          }
          if (header && plain && !rows.length) rows.push(new Row("Open", "go-to-file", row.open));
          return rows;
        };
        // The native header is already the section, with a command to open
        // its page. Only the fallback tree or a multi-hub view needs a row.
        if (header) return contents();
        return [this.branch(row, root, contents)];
      };
      return s.places.flatMap((h) => walk(h, true));
    };
    const byArea = new Map<string, DestinationSection[]>();
    for (const s of places) {
      const key = s.scope.hub + "|" + s.area;
      if (!byArea.has(key)) byArea.set(key, []);
      byArea.get(key)!.push(s);
    }
    const rows: Row[] = [];
    for (const [key, sections] of byArea) {
      const first = sections[0];
      const hub = first.scope.hub.replace(/^https?:\/\//, "");
      const single = sections.length === 1 && first.places.length === 1 && first.title === first.label;
      if (this.id === "places" && !single && first.places[0].node.group) {
        const area = new Row(first.label, codicon(first.icon), undefined, many ? hub : undefined);
        area.id = "area|" + key;
        rows.push(this.branch(area, true, () => sections.flatMap(forest)));
      } else {
        const children = sections.flatMap(forest);
        if (many) for (const c of children) c.description = hub;
        rows.push(...children);
      }
    }
    this.sources.bind(wanted, this.draw);
    this.set(rows);
  };

  reload(hub: string, facet: string, finished = false) {
    for (const d of this.sources.visible()) {
      if (d.scope.hub !== hub || !d.binding?.feed) continue;
      const { feed } = d.binding;
      if (d.binding.facet === facet || (finished && !feed.node.stream)) void feed.load(false);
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
  const render: DrawGroup = (d, entries) => group(d, host, changed, modules, entries);
  const projectActions = new Sources();
  const views: Record<string, { id: string }[]> = ctx.extension.packageJSON.contributes.views;
  const native = new Set(Object.values(views).flat().map((v) => v.id).filter((id) => id.startsWith("sparrow.nav.")).map((id) => id.slice("sparrow.".length)));
  const sections = ["places", ...native].map((id) => new Section(id, render));
  let projectPages: DestinationSection[] = [];
  let focus = "projects";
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
    const title = p ? "Pages" : "Projects";
    if (list.view.title !== title) list.view.title = title;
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
    const manage = selected && window.mode !== "project" && scopes().some((s) => destinations(s).length) ? { label: "All resources" } : undefined;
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
      await execute("sparrow." + focus + ".focus");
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
    // Never use a hub-wide list while a mounted workspace is resolving or
    // has lost its project. New declarations need no manifest contribution.
    const all = selected ? destinations(selected, selected) : mounted() ? [] : hubs.flatMap((s) => destinations(s));
    const viewOf = (s: DestinationSection) => s.id === "projects" || native.has(s.id) ? s.id : "places";
    projectPages = all.filter((s) => viewOf(s) === "projects");
    focus = all.map(viewOf).find((id) => id !== "projects") ?? "projects";
    projectActions.bind(!selected && list.view.visible
      ? hubs.flatMap((scope) => projectRoots(scope).map((here) => ({ scope, here }))) : [], drawProjects);
    drawProjects();
    for (const section of sections) section.bind(all.filter((s) => viewOf(s) === section.id), selected);
  }

  function drawProjects() {
    const selected = current();
    const pages = projectPages.flatMap((s) => s.places.map((here) => {
      const row = pageRow(s, here, () => projectPages.includes(s));
      if (!selected && snapshots.size > 1) row.description = s.scope.hub;
      return row;
    }));
    if (selected) {
      const { nav, snapshot } = selected;
      const open = (h: Here) => selected === current() && nav.current === snapshot && nav.open(h, undefined, "keep");
      list.set(pages.length ? pages : [new Row("Overview", "home", () => open(selected.here))]);
    } else {
      const actions = extras.map((a) => new Row(a.label, a.icon, () => extras.includes(a) && a.run(), a.hub));
      const create = projectActions.visible().flatMap((d) => {
        const commands = render(d).children ?? [];
        if (snapshots.size > 1) for (const c of commands) c.description = d.scope.hub;
        return commands;
      });
      list.set([...pages, ...actions, ...create, ...choices.map(projectRow)]);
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
    projectPages = [];
    for (const section of sections) section.bind([]);
    void refresh();
  }

  const off = navs.listen((url, id) => {
    if (disposed || !releases.has(url)) return;
    if (!id) {
      const snapshot = navs.of(url).current;
      if (!snapshot) reset();
      else if (snapshots.get(url) !== snapshot) void refresh();
      else draw();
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
    ...sections.filter((s) => native.has(s.id)).map((s) => register("sparrow." + s.id + ".open", () => s.open())),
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
