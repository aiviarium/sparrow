import * as vscode from "vscode";
import { strict as assert } from "node:assert";
import type { HeronApi } from "../../src/extension";
import type { TreeNode } from "../../src/hub/items";
import { fakeHub } from "../fakehub";
import { pagedProjectsHub, projectsDoc, projectsHub, projectsAnswer, projectsNavigation, projectsStore } from "../projects";

export function navigationTests(it: (name: string, f: () => Promise<void>) => void, getApi: () => HeronApi, until: <T>(what: string, f: () => T | undefined) => Promise<T>) {
  const activeProject = async (name: string) => {
    const api = getApi().hubs;
    const status = await until(name + " in the status bar", () => {
      const item = api.projectStatus();
      return item?.text.includes(name) ? item : undefined;
    });
    assert.equal(status.alignment, vscode.StatusBarAlignment.Left);
    assert.equal(status.command, "sparrow.switchProject");
    const label = status.accessibilityInformation?.label ?? "";
    assert.ok(label.includes(name));
    assert.match(label, /switch/i);
    for (const id of ["projects", "places"]) {
      const rows = api.destinationItems(id);
      assert.ok(!rows.some((r) => r.command?.command === "sparrow.switchProject" || r.contextValue === "project" || r.contextValue === "pinnedProject"), id);
    }
    return status;
  };

  it("a board's trail switches projects and keeps the original board with its key", async () => {
    const hub = await projectsHub();
    const settings = vscode.workspace.getConfiguration("sparrow");
    const previous = settings.inspect<string[]>("hubs")?.globalValue;
    const api = getApi().hubs;
    const tree = api.tree;
    const child = async (parent: TreeNode, label: string) => {
      const nodes = await tree.getChildren(parent);
      const n = nodes.find((x) => tree.getTreeItem(x).label === label);
      assert.ok(n, `missing ${label} among ${nodes.map((x) => tree.getTreeItem(x).label)}`);
      return n;
    };
    try {
      await settings.update("hubs", [hub.url], vscode.ConfigurationTarget.Global);
      tree.refresh();
      const [server] = await tree.getChildren();
      const alpha = await child(await child(server, "Projects"), "Alpha");
      const board = await child(alpha, "Board");
      const command = tree.getTreeItem(board).command;
      assert.ok(command);
      await vscode.commands.executeCommand(command.command, ...(command.arguments ?? []));
      const view = await until("the board", () => api.views().find((v) => v.key?.view === "board"));
      assert.equal(view.key?.input?.value, "p_alpha");
      const project = await until("the board's project", () => view.page.crumbs?.find((c) => c.project));
      assert.equal(project.title, "Alpha");
      assert.equal(view.page.crumbs?.at(-1)?.project, undefined);
      const other = project.siblings.find((s) => s.title === "Beacon");
      assert.ok(other);
      assert.ok(!project.siblings.some((s) => s.at === project.at));
      await until("the project choices", () => api.destinationItems("projects").find((r) => r.label === "Beacon"));
      await view.receive({ t: "place", at: other.at + "?state.hidden=true" });
      assert.ok(!api.views().some((v) => v.key?.input?.value === "p_beacon"));
      await view.receive({ t: "place", at: other.at });
      await activeProject("Beacon");
      await until("Beacon open", () => api.views().find((v) => v.key?.input?.value === "p_beacon"));
      assert.ok(api.views().includes(view));
      assert.equal(view.key?.input?.value, "p_alpha");
      assert.equal(view.page.crumbs?.find((c) => c.project)?.title, "Alpha");
      await view.receive({ t: "place", at: project.at });
      await activeProject("Alpha");
    } finally {
      await vscode.commands.executeCommand("workbench.action.closeAllEditors");
      await settings.update("hubs", previous, vscode.ConfigurationTarget.Global);
      await hub.close();
    }
  });

  it("an unmarked inventory shows its add and open commands before and after a project choice", async () => {
    const nav = projectsNavigation();
    const project = nav.nodes.find((n: { id: string }) => n.id === "projects");
    nav.nodes.find((n: { id: string }) => n.id === "pipeline").group = "Records";
    nav.nodes.push({ ...project, group: "Records", id: "archive", title: "Archive", destination: undefined, open: { view: "" } });
    const store = projectsStore();
    const hub = await fakeHub({ openapi: projectsDoc(), call: projectsAnswer(store, () => nav) });
    const input = vscode.window as unknown as { showInputBox(): Promise<string | undefined> };
    const previousInput = input.showInputBox;
    const values = ["Autumn", "A test project", "https://example.com/autumn"];
    input.showInputBox = async () => values.shift();
    const settings = vscode.workspace.getConfiguration("sparrow");
    const previous = settings.inspect<string[]>("hubs")?.globalValue;
    const api = getApi().hubs;
    const w = vscode.window as unknown as { showQuickPick(items: vscode.QuickPickItem[]): Promise<vscode.QuickPickItem | undefined> };
    const was = w.showQuickPick;
    const open = async (id: string, label: string) => {
      const c = await until(label, () => api.destinationItems(id).find((r) => r.label === label)?.command);
      await vscode.commands.executeCommand(c.command, ...(c.arguments ?? []));
    };
    try {
      await settings.update("hubs", [hub.url], vscode.ConfigurationTarget.Global);
      await until("project choices", () => api.destinationItems("projects").find((r) => r.label === "Beacon"));
      await vscode.commands.executeCommand("sparrow.places.focus");
      const add = await until("create command", () => api.destinationItems("places").find((r) => r.label === "Create project")?.command);
      assert.ok(api.destinationItems("places").some((r) => r.label === "Records" && r.collapsibleState));
      await vscode.commands.executeCommand(add.command, ...(add.arguments ?? []));
      await until("created record", () => api.destinationItems("places").find((r) => r.label === "Autumn"));
      assert.equal(store.projects.filter((r) => r.name === "Autumn").length, 1);
      await open("places", "Alpha");
      const overview = await until("record", () => api.views().find((v) => v.key?.view === "project"));
      assert.equal(overview.key?.input?.value, "p_alpha");
      assert.equal(api.projectStatus(), undefined);
      await open("projects", "Beacon");
      await activeProject("Beacon");
      await until("the empty pipeline", () => hub.requests.find((r) => r.path.endsWith("/listBuilds") && JSON.parse(r.body).project === "p_beacon"));
      const resources = api.destinationItems("places");
      assert.ok(resources.some((r) => r.label === "Records" && r.collapsibleState));
      assert.ok(!resources.some((r) => r.label === "Create project"));
      await vscode.commands.executeCommand(add.command, ...(add.arguments ?? []));
      assert.equal(hub.requests.filter((r) => r.path.endsWith("/createProject")).length, 1);
      w.showQuickPick = async (items) => items.find((i) => i.label === "All resources");
      await vscode.commands.executeCommand("sparrow.switchProject");
      await until("hub resources", () => api.destinationItems("places").find((r) => r.label === "Create project"));
      assert.equal(api.projectStatus(), undefined);
      assert.ok(api.views().includes(overview));
    } finally {
      input.showInputBox = previousInput;
      w.showQuickPick = was;
      await vscode.commands.executeCommand("workbench.action.closeAllEditors");
      await settings.update("hubs", previous, vscode.ConfigurationTarget.Global);
      await hub.close();
    }
  });

  it("a paged project picker offers the next page without another visit to the tree", async () => {
    const hub = await pagedProjectsHub();
    const settings = vscode.workspace.getConfiguration("sparrow");
    const previous = settings.inspect<string[]>("hubs")?.globalValue;
    const api = getApi().hubs;
    const w = vscode.window as unknown as { showQuickPick(items: vscode.QuickPickItem[]): Promise<vscode.QuickPickItem | undefined> };
    const was = w.showQuickPick;
    try {
      await settings.update("hubs", [hub.url], vscode.ConfigurationTarget.Global);
      const start = await until("Alpha", () => api.destinationItems("projects").find((r) => r.label === "Alpha")?.command);
      await vscode.commands.executeCommand(start.command, ...(start.arguments ?? []));
      await activeProject("Alpha");
      const responses = ["Load more…", "June release"];
      w.showQuickPick = async (items) => {
        const label = responses.shift();
        if (label === "Load more…") assert.ok(!items.some((i) => i.label === "June release"));
        const choice = items.find((i) => i.label === label);
        assert.ok(choice, `missing ${label} among ${items.map((i) => i.label)}`);
        return choice;
      };
      await vscode.commands.executeCommand("sparrow.switchProject");
      assert.deepEqual(responses, []);
      await activeProject("June release");
      assert.deepEqual(api.destinationItems("projects").map((r) => r.label), ["Overview"]);
    } finally {
      w.showQuickPick = was;
      await settings.update("hubs", previous, vscode.ConfigurationTarget.Global);
      await hub.close();
    }
  });

  it("Messages opens a publisher's channel by key and a project switch keeps the editor, folders and terminal", async () => {
    const doc = projectsDoc();
    const hub = await projectsHub(undefined, doc);
    const settings = vscode.workspace.getConfiguration("sparrow");
    const previous = settings.inspect<string[]>("hubs")?.globalValue;
    const api = getApi().hubs;
    const folders = () => vscode.workspace.workspaceFolders?.map((f) => f.uri.toString());
    const before = folders();
    const write = new vscode.EventEmitter<string>();
    const terminal = vscode.window.createTerminal({ name: "Survey", pty: { onDidWrite: write.event, open() {}, close() {} } });
    const row = (view: string, name: string) => until(name, () => api.destinationItems(view).find((r) => r.label === name));
    const press = async ({ command }: vscode.TreeItem) => {
      assert.ok(command);
      await vscode.commands.executeCommand(command.command, ...(command.arguments ?? []));
    };
    const switchByName = async (current: string, next: string, marker?: RegExp) => {
      const active = await activeProject(current);
      assert.ok(typeof active.command === "string");
      const w = vscode.window as unknown as { showQuickPick(items: vscode.QuickPickItem[], options: vscode.QuickPickOptions): Promise<vscode.QuickPickItem | undefined> };
      const was = w.showQuickPick;
      w.showQuickPick = async (items, options) => {
        assert.equal(options.title, "Switch Project");
        assert.deepEqual(items.filter((i) => /\bCurrent\b/.test(i.description ?? "")).map((i) => i.label), [current]);
        const choice = items.find((item) => item.label === next);
        assert.ok(choice);
        if (marker) assert.match(choice.description ?? "", marker);
        return choice;
      };
      try {
        await vscode.commands.executeCommand(active.command);
      } finally {
        w.showQuickPick = was;
      }
      await activeProject(next);
    };
    const calls = (suffix: string) => hub.requests.filter((r) => r.path.endsWith("/" + suffix)).map((r) => JSON.parse(r.body));
    try {
      await settings.update("hubs", [hub.url], vscode.ConfigurationTarget.Global);
      await vscode.commands.executeCommand("sparrow.projects.focus");
      const alpha = await row("projects", "Alpha");
      assert.equal(api.projectStatus(), undefined);
      await press(alpha);
      await activeProject("Alpha");
      const places = api.destinationItems("projects");
      for (const name of ["Board", "Settings"]) assert.ok(places.some((r) => r.label === name && r.command), name);
      assert.ok(places.every((r) => !r.collapsibleState));
      await vscode.commands.executeCommand("sparrow.project.pin");
      await vscode.commands.executeCommand("sparrow.places.focus");
      const reports = await row("places", "Field reports");
      const fruit = await row("places", "Orchards");
      assert.match(String(reports.description), /Unread 2/);
      assert.ok(calls("subscriptions").every((i) => i.site === "p_alpha"));
      assert.deepEqual(calls("latest"), []);
      await press(reports);
      const edition = await until("the selected article", () => api.views().find((v) => JSON.stringify(v.page).includes("Summer nests")));
      assert.equal(edition.key?.input?.value, "p_alpha");
      assert.deepEqual(calls("latest"), [{ letter: "birds & bees" }]);
      await press(fruit);
      await until("the other article", () => JSON.stringify(edition.page).includes("Harvest time"));
      await api.trails.go(hub.url, "/acme.projects:projects@%22p_alpha%22/field.bulletins:letters?state.letter=%22birds%20%26%20bees%22");
      await until("the original article", () => JSON.stringify(edition.page).includes("Summer nests"));
      await switchByName("Alpha", "Beacon");
      await row("places", "Interruptions");
      assert.equal(calls("subscriptions").at(-1)?.site, "p_beacon");
      await vscode.commands.executeCommand("sparrow.projects.focus");
      await until("the hidden Places view to release its entries", () => !api.destinationItems("places").length);
      await switchByName("Beacon", "Alpha", /Pinned/);
      await vscode.commands.executeCommand("sparrow.places.focus");
      await until("the selected project's builds", () => calls("listBuilds").find((i) => i.project === "p_alpha"));
      await vscode.commands.executeCommand("sparrow.projects.focus");
      await vscode.commands.executeCommand("sparrow.project.pin");
      await switchByName("Alpha", "Beacon", /Recent/);
      await vscode.commands.executeCommand("sparrow.places.focus");
      await row("places", "Interruptions");
      await press(fruit); // The old project's row has been retired.
      assert.equal(calls("subscriptions").at(-1)?.site, "p_beacon");
      assert.deepEqual(calls("acknowledge"), []);
      assert.equal(calls("latest").length, 3);
      assert.ok(api.views().includes(edition));
      assert.equal(edition.key?.input?.value, "p_alpha");
      assert.match(JSON.stringify(edition.page), /Summer nests/);
      assert.deepEqual(folders(), before);
      assert.ok(vscode.window.terminals.includes(terminal));
      // Refresh is scoped to what the caller can still see. A generic
      // request for a withdrawn facet would otherwise still get an answer.
      await vscode.commands.executeCommand("sparrow.refresh");
      await until("the original issue after refresh", () => calls("latest").length === 4 && JSON.stringify(edition.page).includes("Summer nests"));
      assert.deepEqual(calls("latest").at(-1), { letter: "birds & bees" });
      const stale = await until("the refreshed subscription", () => api.destinationItems("places").find((r) => r.label === "Interruptions"));
      delete doc.paths["/sparrow/call/field.bulletins/acknowledge"];
      await vscode.commands.executeCommand("sparrow.refresh");
      await until("the article without a command", () => JSON.stringify(edition.page).includes("Summer nests") && !JSON.stringify(edition.page).includes("Mark read"));
      for (const path of Object.keys(doc.paths)) if (path.includes("/field.bulletins/")) delete doc.paths[path];
      doc.tags = doc.tags.filter((t: { name: string }) => t.name !== "field.bulletins");
      await vscode.commands.executeCommand("sparrow.refresh");
      await until("the withdrawn page", () => edition.page.failed);
      assert.doesNotMatch(JSON.stringify(edition.page), /Summer nests|Mark read/);
      assert.ok(!api.destinationItems("places").some((r) => r.label === "Interruptions" || r.label === "Newsletters"));
      const reads = calls("latest").length;
      await press(stale);
      assert.equal(calls("latest").length, reads);
      assert.deepEqual(calls("acknowledge"), []);
      await vscode.commands.executeCommand("sparrow.signOut", hub.url);
      await until("the signed-out editor to close", () => !api.views().includes(edition));
      assert.ok(vscode.window.terminals.includes(terminal));
    } finally {
      terminal.dispose();
      write.dispose();
      await vscode.commands.executeCommand("workbench.action.closeAllEditors");
      await settings.update("hubs", previous, vscode.ConfigurationTarget.Global);
      await hub.close();
      if (!previous?.length) await until("the project status to clear", () => !api.projectStatus());
    }
  });
}
