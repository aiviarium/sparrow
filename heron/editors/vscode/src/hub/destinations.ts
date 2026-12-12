// The same places as the Hubs tree, arranged around the chosen project.
// Only visible destinations subscribe to their page and read its collection.
import * as vscode from "vscode";
import { titleOf } from "../../../../../go/cmd/sparrow/shell/nav.js";
import { applyWrites, choose, type Node } from "../../../../../go/cmd/sparrow/shell/view.js";
import { runCommand, targetOf, type Host } from "./commands";
import { codicon } from "./icons";
import type { EntryAction, ModuleCommands } from "./modulecommands";
import { idOf, type Navigators, type Snapshot } from "./navigator";
import { catalog, Destination, placesOf, type Project } from "./projects";
import type { WindowScope } from "./navigate";

const execute = vscode.commands.executeCommand;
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

function switcher(p: Project): Row {
  const row = new Row(p.title, "arrow-swap", undefined, "Switch…");
  row.id = p.id + "-active";
  row.command = { command: "sparrow.switchProject", title: "Switch Project…" };
  row.accessibilityInformation = { label: `${p.title}, active project, switch project` };
  row.tooltip = `Switch Project…\n${p.here.thing?.subtitle ?? p.hub}`;
  return row;
}

class Rows implements vscode.TreeDataProvider<Row> {
  readonly event = new vscode.EventEmitter<void>();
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
    this.event.fire();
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
  const row = new Row(title, codicon(here.node.icon), () => page(), d.error);
  if (!binding) return row;
  row.id = idOf(hub, here.steps);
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
  if (feed.status.state === "error") rows.push(new Row(feed.status.error?.title ?? "Unavailable", "warning", () => d.available && d.binding === binding && feed.load()));
  else {
    for (const e of feed.entries) {
      if (e.id == null) continue;
      const item = new Row(e.title, codicon(here.node.icon), () => {
        if (!current() || !feed.entries.includes(e)) return;
        const { select } = feed.node;
        if (select) return page({ [select.state]: choose(feed.node, feed.entries, [e]) });
        if (e.open?.t === "link") return command(e.open);
        return page();
      }, [e.status?.text, ...e.badges?.map((b) => b.text) ?? [], e.subtitle].filter(Boolean).join(" · "));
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
    if (!rows.length) rows.push(new Row(feed.status.state === "loading" ? "Loading…" : feed.node.empty || "No entries", "info"));
  }
  if (feed.status.state !== "error") for (const n of binding.actions) {
    if (n.t === "link" || ((n.t === "form" || n.t === "action") && n.enabled)) rows.push(new Row(n.label, codicon(n.icon), () => command(n)));
  }
  row.children = rows;
  row.collapsibleState = vscode.TreeItemCollapsibleState.Expanded;
  return row;
}

class Section extends Rows {
  private sources: Destination[] = [];
  private project?: Project;
  constructor(id: string, readonly role: string, host: Host, changed: (hub: string, facet: string) => void, modules: ModuleCommands) {
    super(id);
    this.draw = () => {
      const live = this.sources.filter((d) => d.available);
      this.set(live.length ? [switcher(live[0].project), ...live.map((d) => group(d, host, changed, modules))] : []);
    };
    this.view.onDidChangeVisibility(() => this.bind(this.project));
  }
  readonly draw: () => void;

  // Keep the container in place through a refresh. Hiding a whole Activity
  // Bar container switches the person out of it, even if it returns at once.
  bind(p?: Project, updateContext = false) {
    this.project = p;
    for (const d of this.sources) d.dispose();
    const places = p ? placesOf(p).filter((h) => h.node.destination === this.role && h.node.entries) : [];
    if (updateContext) void execute("setContext", "sparrow." + this.role, !!places.length);
    this.sources = p && this.view.visible ? places.map((h) => new Destination(p, h, this.draw)) : [];
    for (const d of this.sources) void d.start();
    this.draw();
  }

  reload(hub: string, facet: string) {
    for (const d of this.sources) if (d.project.hub === hub && d.binding?.feed.node.f.name === facet) void d.binding.feed.load();
  }

  dispose() {
    this.bind(undefined, true);
    super.dispose();
  }
}

export function projectViews(ctx: vscode.ExtensionContext, navs: Navigators, urls: () => string[], window: WindowScope, host: Host, changed: (hub: string, facet: string) => void, modules: ModuleCommands) {
  const list = new Rows("projects");
  const sections = [new Section("resources", "resource", host, changed, modules), new Section("messages", "channel", host, changed, modules), new Section("jobs", "job", host, changed, modules)];
  const snapshots = new Map<string, Snapshot | undefined>();
  const collections = new Set<string>();
  const releases = new Map<string, () => void>();
  const saved = (name: string) => ctx.globalState.get<string[]>("sparrow.projects." + name, []);
  const pins = new Set(saved("pins"));
  let recent = saved("recent");
  let active = ctx.workspaceState.get<string>("sparrow.project");
  let choices: Project[] = [];
  let extras: Row[] = [];
  let epoch = 0;
  let disposed = false;
  const order = (p: Project) => [active, ...pins, ...recent].indexOf(p.id) >>> 0;

  function current() {
    if (active) return choices.find((p) => p.id === active);
    const w = window.current();
    return choices.find((p) => p.hub === w?.hub && p.at === w.at);
  }

  function select(p: Project) {
    if (active === p.id || !choices.includes(p) || p.nav.current !== p.snapshot) return;
    active = p.id;
    recent = [p.id, ...recent.filter((k) => k !== p.id)].slice(0, 30);
    void ctx.globalState.update("sparrow.projects.recent", recent);
    void ctx.workspaceState.update("sparrow.project", active);
    draw();
  }

  async function pick() {
    const selected = current();
    const several = urls().length > 1;
    const one = await vscode.window.showQuickPick(choices.map((p) => ({
      label: p.title,
      description: [p === selected ? "Current" : "", several ? p.hub : ""].filter(Boolean).join(" · "),
      detail: p.here.thing?.subtitle, p,
    })), { title: "Switch Project", placeHolder: "Choose a project in this window" });
    if (one) select(one.p);
  }

  function draw() {
    const selected = current();
    const several = urls().length > 1;
    choices.sort((a, b) => order(a) - order(b));
    const rows = choices.map((p) => {
      const pinned = pins.has(p.id);
      const row = selected === p ? switcher(p) : new Row(p.title, pinned ? "pinned" : "project", () => select(p),
        pinned ? "Pinned" : recent.includes(p.id) ? "Recent" : "");
      if (several) row.description = [row.description, p.hub].filter(Boolean).join(" · ");
      row.project = p;
      row.id ??= p.id;
      row.tooltip ??= p.here.thing?.subtitle ?? p.hub;
      row.contextValue = pinned ? "pinnedProject" : "project";
      if (selected === p) {
        row.collapsibleState = vscode.TreeItemCollapsibleState.Expanded;
        row.children = placesOf(p).map((h) => new Row(titleOf(p.snapshot.m, h.node), codicon(h.node.icon),
          () => choices.includes(p) && p.nav.current === p.snapshot && p.nav.open(h, undefined, "keep")));
      }
      return row;
    });
    list.set([...extras, ...rows]);
    for (const section of sections) section.bind(selected, true);
  }

  async function refresh() {
    const generation = ++epoch;
    const all = urls();
    for (const [url, release] of releases) if (!all.includes(url)) {
      release();
      releases.delete(url);
      snapshots.delete(url);
    }
    const ids = new Set<string>();
    const next: Project[] = [];
    const other: Row[] = [];
    await Promise.all(all.map(async (url) => {
      const nav = navs.of(url);
      if (!releases.has(url)) releases.set(url, nav.attach());
      try {
        const c = await catalog(nav);
        if (generation !== epoch) return;
        snapshots.set(url, nav.current);
        for (const id of c.collections) ids.add(id);
        if (c.signIn) other.push(new Row("Sign In", "sign-in", () => execute("sparrow.signIn", url), url));
        next.push(...c.choices);
        for (const t of c.more) other.push(new Row("Load more…", "ellipsis", () => t.feed.more(), url));
      } catch {
        other.push(new Row("Retry", "warning", () => execute("sparrow.refresh"), url));
      }
    }));
    if (disposed || generation !== epoch) return;
    collections.clear();
    for (const id of ids) collections.add(id);
    choices = next;
    extras = other;
    draw();
  }

  function reset() {
    choices = [];
    extras = [];
    list.set([]);
    for (const section of sections) section.bind();
    void refresh();
  }

  const off = navs.listen((url, id) => {
    if (disposed || !releases.has(url)) return;
    if (!id) {
      if (snapshots.get(url) !== navs.of(url).current) reset();
    } else if (collections.has(id)) void refresh();
  });
  const register = vscode.commands.registerCommand;
  ctx.subscriptions.push(
    { dispose() { disposed = true; off(); for (const release of releases.values()) release(); } },
    list, ...sections,
    register("sparrow.switchProject", pick),
    register("sparrow.destination.open", (r) => r instanceof Row && r.open?.()),
    register("sparrow.destination.actions", (r) => r instanceof Row && r.actions?.()),
    register("sparrow.project.workspace", (r: Row) => r.project && choices.includes(r.project) && execute("sparrow.openAsWorkspace", r.project)),
    register("sparrow.project.pin", (r: Row) => {
      const id = r.project?.id;
      if (!id) return;
      if (!pins.delete(id)) pins.add(id);
      void ctx.globalState.update("sparrow.projects.pins", [...pins]);
      draw();
    }),
  );
  void refresh();
  return {
    reset,
    selectAt(hub: string, at: string) {
      const p = choices.find((p) => p.hub === hub && p.at === at);
      if (p) select(p);
    },
    items(id: string) {
      const rows = [list, ...sections].find((s) => s.id === id)?.roots ?? [];
      return rows.flatMap((r) => [r, ...(r.children ?? [])]);
    },
    redraw() { if (!disposed) for (const section of sections) section.draw(); },
    reload(hub: string, facet: string) { for (const section of sections) section.reload(hub, facet); },
  };
}
