import * as vscode from "vscode";
import { strict as assert } from "node:assert";
import type { HeronApi } from "../../src/extension";
import type { TreeNode } from "../../src/hub/items";
import { projectsDoc, projectsHub } from "../projects";

export function navigationTests(it: (name: string, f: () => Promise<void>) => void, getApi: () => HeronApi, until: <T>(what: string, f: () => T | undefined) => Promise<T>) {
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
      await until("Beacon selected", () => api.destinationItems("projects").find((r) => r.label === "Beacon" && r.command?.command === "sparrow.switchProject"));
      await until("Beacon open", () => api.views().find((v) => v.key?.input?.value === "p_beacon"));
      assert.ok(api.views().includes(view));
      assert.equal(view.key?.input?.value, "p_alpha");
      assert.equal(view.page.crumbs?.find((c) => c.project)?.title, "Alpha");
      await view.receive({ t: "place", at: project.at });
      await until("Alpha selected again", () => api.destinationItems("projects").find((r) => r.label === "Alpha" && r.command?.command === "sparrow.switchProject"));
    } finally {
      await vscode.commands.executeCommand("workbench.action.closeAllEditors");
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
    const switchByName = async (view: string, current: string, next: string) => {
      const active = await row(view, current);
      assert.equal(active.command?.command, "sparrow.switchProject");
      assert.match(String(active.description), /Switch/);
      assert.match(active.accessibilityInformation?.label ?? "", /switch project/i);
      if (view !== "projects") assert.equal(api.destinationItems(view)[0], active);
      const w = vscode.window as unknown as { showQuickPick(items: vscode.QuickPickItem[], options: vscode.QuickPickOptions): Promise<vscode.QuickPickItem | undefined> };
      const was = w.showQuickPick;
      w.showQuickPick = async (items, options) => {
        assert.equal(options.title, "Switch Project");
        assert.deepEqual(items.filter((i) => i.description === "Current").map((i) => i.label), [current]);
        return items.find((item) => item.label === next);
      };
      try {
        await press(active);
      } finally {
        w.showQuickPick = was;
      }
      await until("active " + next, () => api.destinationItems(view).find((r) => r.label === next && r.command?.command === "sparrow.switchProject"));
    };
    const calls = (suffix: string) => hub.requests.filter((r) => r.path.endsWith("/" + suffix)).map((r) => JSON.parse(r.body));
    try {
      await settings.update("hubs", [hub.url], vscode.ConfigurationTarget.Global);
      await vscode.commands.executeCommand("sparrow.projects.focus");
      await press(await row("projects", "Alpha"));
      await vscode.commands.executeCommand("sparrow.messages.focus");
      const reports = await row("messages", "Field reports");
      const fruit = await row("messages", "Orchards");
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
      await switchByName("messages", "Alpha", "Beacon");
      await row("messages", "Interruptions");
      assert.equal(calls("subscriptions").at(-1)?.site, "p_beacon");
      await vscode.commands.executeCommand("sparrow.resources.focus");
      await until("the hidden Messages view to release its entries", () => !api.destinationItems("messages").length);
      await switchByName("resources", "Beacon", "Alpha");
      await until("the selected project's builds", () => calls("listBuilds").find((i) => i.project === "p_alpha"));
      await vscode.commands.executeCommand("sparrow.projects.focus");
      await switchByName("projects", "Alpha", "Beacon");
      await vscode.commands.executeCommand("sparrow.messages.focus");
      await row("messages", "Interruptions");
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
      const stale = await until("the refreshed subscription", () => api.destinationItems("messages").find((r) => r.label === "Interruptions"));
      delete doc.paths["/sparrow/call/field.bulletins/acknowledge"];
      await vscode.commands.executeCommand("sparrow.refresh");
      await until("the article without a command", () => JSON.stringify(edition.page).includes("Summer nests") && !JSON.stringify(edition.page).includes("Mark read"));
      for (const path of Object.keys(doc.paths)) if (path.includes("/field.bulletins/")) delete doc.paths[path];
      doc.tags = doc.tags.filter((t: { name: string }) => t.name !== "field.bulletins");
      await vscode.commands.executeCommand("sparrow.refresh");
      await until("the withdrawn page", () => edition.page.failed);
      assert.doesNotMatch(JSON.stringify(edition.page), /Summer nests|Mark read/);
      assert.deepEqual(api.destinationItems("messages"), []);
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
    }
  });
}
