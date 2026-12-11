import * as vscode from "vscode";
import { strict as assert } from "node:assert";
import type { HeronApi } from "../../src/extension";
import type { TreeNode } from "../../src/hub/items";
import { projectsHub } from "../projects";

export function navigationTests(it: (name: string, f: () => Promise<void>) => void, getApi: () => HeronApi) {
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
      const deadline = Date.now() + 15000;
      const view = () => api.views().find((v) => v.key?.view === "board");
      while (!view() && Date.now() < deadline) await new Promise((resolve) => setTimeout(resolve, 50));
      assert.equal(view()?.key?.input?.value, "p_alpha");
    } finally {
      await vscode.commands.executeCommand("workbench.action.closeAllEditors");
      await settings.update("hubs", previous, vscode.ConfigurationTarget.Global);
      await hub.close();
    }
  });
}
