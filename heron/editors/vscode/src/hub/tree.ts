// The Sparrow tree of the activity bar: the hubs a person added, each holding its navigation, and in a window of a
// workspace that workspace's own places (sparrow.heron.tools.vscode.hub_tree, hub_workspace_scope).
import * as vscode from "vscode";
import type { Hubs } from "./hub";
import { itemOf, type ItemInfo, type TreeNode } from "./items";
import type { Navigators } from "./navigator";
import { Outline } from "./outline";
import type { WindowContext } from "./windows";

/** The tree item a node's description makes. */
export function treeItem(i: ItemInfo): vscode.TreeItem {
  const t = new vscode.TreeItem(i.label, vscode.TreeItemCollapsibleState[i.collapsible === "none" ? "None" : i.collapsible === "expanded" ? "Expanded" : "Collapsed"]);
  t.id = i.id;
  t.description = i.description;
  if (i.tooltip) t.tooltip = new vscode.MarkdownString(i.tooltip);
  if (i.icon) t.iconPath = new vscode.ThemeIcon(i.icon, i.color ? new vscode.ThemeColor(i.color) : undefined);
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
    navigators: Navigators,
    hubs: Hubs,
    private readonly urls: () => string[],
    /** The place the window belongs to, and the title of its workspace, which the tree shows beside its name. */
    private readonly window: () => WindowContext | undefined,
    private readonly titled: (title?: string) => void,
  ) {
    this.outline = new Outline(navigators, hubs, (n) => this.fire(n));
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
    return treeItem(itemOf(this.outline.item(n)));
  }

  getChildren(n?: TreeNode): Promise<TreeNode[]> {
    return n ? this.outline.children(n) : this.outline.roots(this.urls(), this.window(), this.titled);
  }

  dispose() {
    clearTimeout(this.timer);
    this.outline.dispose();
    this.changed.dispose();
  }
}
