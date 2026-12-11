// The Sparrow tree of the activity bar: the hubs a person added, each holding
// its facets, and under each the collections of its main view with their
// things (sparrow.heron.tools.vscode.hub_tree, hub_entries).
import * as vscode from "vscode";
import type { Hubs } from "./hub";
import { itemOf, type ItemInfo, type TreeNode } from "./items";
import { Outline } from "./outline";

/** The tree item a node's description makes. */
export function treeItem(i: ItemInfo): vscode.TreeItem {
  const t = new vscode.TreeItem(i.label, vscode.TreeItemCollapsibleState[i.collapsible === "none" ? "None" : i.collapsible === "expanded" ? "Expanded" : "Collapsed"]);
  t.id = i.id;
  t.description = i.description;
  if (i.tooltip) t.tooltip = new vscode.MarkdownString(i.tooltip);
  t.iconPath = new vscode.ThemeIcon(i.icon, i.color ? new vscode.ThemeColor(i.color) : undefined);
  t.contextValue = i.contextValue;
  t.command = i.command;
  return t;
}

export class HubTree implements vscode.TreeDataProvider<TreeNode>, vscode.Disposable {
  private changed = new vscode.EventEmitter<TreeNode | TreeNode[] | undefined>();
  readonly onDidChangeTreeData = this.changed.event;
  readonly outline: Outline;
  private pending = new Set<TreeNode | undefined>();
  private timer?: ReturnType<typeof setTimeout>;

  constructor(
    hubs: Hubs,
    private readonly urls: () => string[],
  ) {
    this.outline = new Outline(hubs, (n) => this.fire(n));
  }

  /** Tells the tree what changed, once for the changes of a moment, as a stream may make many. */
  private fire(n: TreeNode | undefined) {
    this.pending.add(n);
    this.timer ??= setTimeout(() => {
      const all = [...this.pending];
      this.pending.clear();
      this.timer = undefined;
      this.changed.fire(all.includes(undefined) ? undefined : (all as TreeNode[]));
    }, 50);
  }

  /** Reads the whole tree again. */
  refresh() {
    this.outline.reset();
    this.changed.fire(undefined);
  }

  getTreeItem(n: TreeNode): vscode.TreeItem {
    return treeItem(itemOf(n));
  }

  getChildren(n?: TreeNode): Promise<TreeNode[]> {
    return n ? this.outline.children(n) : this.outline.roots(this.urls());
  }

  dispose() {
    clearTimeout(this.timer);
    this.outline.dispose();
    this.changed.dispose();
  }
}
