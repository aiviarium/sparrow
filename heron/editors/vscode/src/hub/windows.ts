// A place as a window of the editor (sparrow.heron.tools.vscode.hub_workspace_files): the workspace file that names
// its folders and remembers which hub and place the window belongs to, and how a window reads that back. Pure, with no VS Code.
import { createHash } from "node:crypto";
import { uriPathOf } from "./files";
import { hubUrl } from "./hubs";
import { authorityOf } from "./mount";
import type { Place } from "./places";

/** The setting a window's workspace file holds, and the context a window reads from it. */
export const WINDOW_SETTING = "window";

/** Which hub and which place of it a window belongs to; `at` is empty where only the hub is known. */
export interface WindowContext {
  hub: string;
  /** Its [location text](#sparrow.views.navigation.location_text). */
  at: string;
  title?: string;
  projectId?: string;
}

/** The context a setting's value holds, where it is one: a hub's web address and a location's text. */
export function readWindow(v: unknown): WindowContext | undefined {
  if (typeof v !== "object" || v === null) return undefined;
  const { hub, at, title, projectId } = v as Record<string, unknown>;
  const url = typeof hub === "string" ? hubUrl(hub) : undefined;
  if (!url || typeof at !== "string") return undefined;
  return { hub: url, at, ...(typeof title === "string" && title ? { title } : {}), ...(typeof projectId === "string" && projectId ? { projectId } : {}) };
}

/** The context of a window of nothing but folders of one hub's files, which is the hub: where no workspace file says more. */
export function inferWindow(folders: readonly { scheme: string; authority: string }[], hubs: readonly string[]): WindowContext | undefined {
  const one = new Set(folders.map((f) => (f.scheme === "sparrow" ? f.authority.toLowerCase() : "")));
  if (one.size !== 1) return undefined;
  const hub = hubs.find((h) => authorityOf(h) === [...one][0]);
  return hub ? { hub, at: "" } : undefined;
}

/** Only a project window owns its folders. Even an empty local workspace
 * file can carry settings the person wants to keep. */
export function projectMode(w: WindowContext | undefined, folders: readonly { scheme: string; authority: string }[], hasWorkspace: boolean) {
  if (w?.at && (w.projectId || folders.length) && folders.every((f) => f.scheme === "sparrow" && f.authority === authorityOf(w.hub))) return "project";
  return hasWorkspace || folders.length ? "local" : "empty";
}

/** A folder's URI as text: `sparrow://`, the hub's authority, the facet and the path, each step percent-encoded. */
export function folderUri(authority: string, facet: string, path: string): string {
  return `sparrow://${authority}${uriPathOf(facet, path).split("/").map(encodeURIComponent).join("/")}`;
}

/** The last step of a path, which names a folder where its root has no label. */
const last = (path: string) => path.split("/").filter(Boolean).at(-1);

/**
 * The workspace file of a place: its folders, one for each root (none where it has none), named by its label, else by the
 * last step of its path, else by the title of its facet or of the place, and the context its window reads back. It is at
 * the same path for the same place, so a place opens as the same workspace again, and it is named by the place's title,
 * which the window shows.
 */
export function workspaceOf(p: Place): { path: string; content: string } {
  const authority = authorityOf(p.hub);
  if (!authority) throw new Error(`${p.hub} is no hub's address`);
  const folders = (p.roots ?? []).map((r) => ({ name: r.label || last(r.path) || p.facetTitle || p.title, uri: folderUri(authority, r.facet, r.path) }));
  const context: WindowContext = { hub: p.hub, at: p.at, ...(p.title ? { title: p.title } : {}), ...(p.projectId ? { projectId: p.projectId } : {}) };
  const name = p.title.replace(/[\\/:*?"<>|\u0000-\u001f]+/g, " ").replace(/\s+/g, " ").trim().slice(0, 80) || "Sparrow";
  // Keep old place paths. A different account or set of roots gets a
  // separate file so reopening a project never overwrites local edits.
  const key = [p.hub, p.at, p.roots ?? []];
  if (p.projectId) key.push(p.projectId);
  const id = createHash("sha256").update(JSON.stringify(key)).digest("hex").slice(0, p.projectId ? 32 : 8);
  return { path: `${id}/${name}.code-workspace`, content: JSON.stringify({ folders, settings: { [`sparrow.${WINDOW_SETTING}`]: context } }, null, 2) + "\n" };
}
