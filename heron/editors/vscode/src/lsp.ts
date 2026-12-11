// What the language client decides without VS Code or Node, so that the desktop
// and the browser bundle share it: the server's arguments, the documents it is
// sent, and how the editor's addresses map into the file system of the
// WebAssembly server.

/** The arguments the server is started with, as `heron lsp` takes them. */
export const serverArgs = ["lsp", "--stdio"];

/** The schemes of the documents the language client sends to a server that reads files: saved ones and untitled ones. */
export const fileSchemes = ["file", "untitled"];

/** The document selector for Heron's two languages in the given schemes. */
export function documentSelector(schemes: string[]): { scheme: string; language: string }[] {
  return schemes.flatMap((scheme) => ["sparrow", "sparrow-md"].map((language) => ({ scheme, language })));
}

/** The message shown when the server the extension carries can't be started. */
export function carriedFailedMessage(reason: string): string {
  return `Heron: can't start the language server the extension carries: ${reason}`;
}

/** A workspace folder as the mounts need it: its address and its name. */
export interface Folder {
  uri: string;
  name: string;
}

/**
 * Where the WASI host mounts the workspace folders: a lone folder at
 * `/workspace`, each of several at `/workspaces/<name>`.
 */
export function mounts(folders: Folder[]): { path: string; uri: string }[] {
  return folders.length === 1 ? [{ path: "/workspace", uri: folders[0].uri }] : folders.map((f) => ({ path: `/workspaces/${f.name}`, uri: f.uri }));
}

/** The address of a mount in the server's file system. */
const served = (m: { path: string }): string => "file://" + m.path.split("/").map(encodeURIComponent).join("/");

function under(value: string, base: string): boolean {
  return value === base || value.startsWith(base.endsWith("/") ? base : base + "/");
}

const swap = (value: string, from: string, to: string): string => to.replace(/\/$/, "") + value.slice(from.replace(/\/$/, "").length);

/** The address the server knows a document or folder by: its place in the mounted file system, or the address itself when no folder holds it. */
export function toServer(uri: string, folders: Folder[]): string {
  for (const m of mounts(folders)) if (under(uri, m.uri)) return swap(uri, m.uri, served(m));
  return uri;
}

/** The editor's address of what the server names by a place in the mounted file system, or the address itself when no mount holds it. */
export function fromServer(uri: string, folders: Folder[]): string {
  for (const m of mounts(folders)) if (under(uri, served(m))) return swap(uri, served(m), m.uri);
  return uri;
}
