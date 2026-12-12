import * as vscode from "vscode";
import { strict as assert } from "node:assert";
import type { HeronApi } from "../../src/extension";
import type { TreeNode } from "../../src/hub/items";
import { projectsDoc, projectsHub } from "../projects";

export function navigationTests(it: (name: string, f: () => Promise<void>) => void, getApi: () => HeronApi, until: <T>(what: string, f: () => T | undefined) => Promise<T>) {
  it("the sidebar opens a project's board with the selected project's key", async () => {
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
      await vscode.commands.executeCommand("sparrow.projects.focus");
      await until("the hidden Messages view to release its entries", () => !api.destinationItems("messages").length);
      await press(await row("projects", "Beacon"));
      await vscode.commands.executeCommand("sparrow.messages.focus");
      await row("messages", "Interruptions");
      await press(fruit); // The old project's row has been retired.
      assert.equal(calls("subscriptions").at(-1)?.site, "p_beacon");
      assert.deepEqual(calls("acknowledge"), []);
      assert.equal(calls("latest").length, 3);
      assert.ok(api.views().includes(edition));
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
