// The Sparrow tree of a hub as the unit tests read it: a hub's navigators and outline with no VS Code, the views the
// tree opens kept, and the nodes drawn as the items the tree view would show.
import { Hubs } from "../src/hub/hub";
import { itemOf, type ItemInfo, type TreeNode } from "../src/hub/items";
import { Navigators } from "../src/hub/navigator";
import { Outline } from "../src/hub/outline";
import type { OpenTarget } from "../src/hub/target";
import type { WindowContext } from "../src/hub/windows";

export const secrets = () => {
  const m = new Map<string, string>();
  return { get: async (k: string) => m.get(k), store: async (k: string, v: string) => void m.set(k, v), delete: async (k: string) => void m.delete(k) };
};

/** What a tree of hubs is told and asked to open. */
export function treeOf(urls: string[], o: { waits?: number[] } = {}) {
  const hubs = new Hubs(secrets(), fetch, o.waits ?? [0]);
  const opened: OpenTarget[] = [];
  const remembered: { hub: string; at: string }[] = [];
  const navs = new Navigators({ hubs, urls: () => urls, open: async (to) => void opened.push(to), opened: (hub, at) => void remembered.push({ hub, at }) });
  const fired: (TreeNode | undefined)[] = [];
  const outline = new Outline(navs, hubs, (n) => void fired.push(n));
  const roots = (window?: WindowContext, titled?: (title?: string) => void) => outline.roots(urls, window, titled);
  /** The item of a node as the tree view draws it now. */
  const item = (n: TreeNode): ItemInfo => itemOf(outline.item(n));
  /** The labels of a node's children. */
  const labels = async (n: TreeNode) => (await outline.children(n)).map((c) => item(c).label);
  return { hubs, navs, outline, opened, remembered, fired, roots, item, labels, dispose: () => (outline.dispose(), navs.dispose()) };
}

export type Tree = ReturnType<typeof treeOf>;

/** The child of a node with a label. */
export async function child(t: Tree, n: TreeNode, label: string): Promise<TreeNode> {
  const found = (await t.outline.children(n)).find((c) => t.item(c).label === label);
  if (!found) throw new Error(`no ${label} under ${t.item(n).label}: ${JSON.stringify(await t.labels(n))}`);
  return found;
}
