// The file system of the scheme `sparrow` (sparrow.heron.tools.vscode.hub_files): a facet's files, by their URI
// `sparrow://<hub authority>/<facet>/<path>`, as a folder of a window. It holds nothing of its own: mount.ts makes the
// calls, and this makes of them what VS Code's file system API asks.
import * as vscode from "vscode";
import { Drafts } from "./drafts";
import { FilesError } from "./files";
import { Mount, UnknownHub, type Edge } from "./mount";

/** What a failure the person can do something about asks of the editor. */
export interface FilesAsks {
  /** The hub wants the caller signed in. */
  signIn(hub: string): void;
  /** No hub the person keeps has this authority. */
  addHub(authority: string): void;
}

const types = { created: vscode.FileChangeType.Created, changed: vscode.FileChangeType.Changed, deleted: vscode.FileChangeType.Deleted } as const;

/** The same ask not twice within this long, as an explorer that reads a folder again asks again. */
const quiet = 20_000;
const dirty = (key: string) => vscode.workspace.textDocuments.some((d) => d.uri.toString() === key && d.isDirty);

export class SparrowFiles implements vscode.FileSystemProvider, vscode.Disposable {
  private readonly changed = new vscode.EventEmitter<vscode.FileChangeEvent[]>();
  readonly onDidChangeFile = this.changed.event;
  private readonly drafts = new Drafts();
  private readonly closed = vscode.workspace.onDidCloseTextDocument((doc) => this.drafts.forget(doc.uri.toString()));
  private readonly asked = new Map<string, number>();

  constructor(
    private readonly mount: Mount,
    private readonly asks: FilesAsks,
  ) {}

  private ask(key: string, f: () => void) {
    if ((this.asked.get(key) ?? 0) > Date.now() - quiet) return;
    this.asked.set(key, Date.now());
    f();
  }

  /** The error VS Code is given for a failure, with what the person can do about it asked of them. */
  private fail(e: unknown, uri: vscode.Uri): never {
    if (!(e instanceof FilesError)) throw e;
    if (e instanceof UnknownHub) this.ask("hub " + e.authority, () => this.asks.addHub(e.authority));
    const hub = e.hub;
    if (e.signIn && hub) this.ask("sign in " + hub, () => this.asks.signIn(hub));
    switch (e.kind) {
      case "notFound": throw vscode.FileSystemError.FileNotFound(uri);
      case "exists": throw vscode.FileSystemError.FileExists(uri);
      case "denied": throw vscode.FileSystemError.NoPermissions(e.message);
      case "isDirectory": throw vscode.FileSystemError.FileIsADirectory(e.message);
      case "notDirectory": throw vscode.FileSystemError.FileNotADirectory(e.message);
      case "unavailable": throw vscode.FileSystemError.Unavailable(e.message);
      default: throw new vscode.FileSystemError(e.message);
    }
  }

  /** Runs a call, and tells VS Code what it failed with. */
  private async run<T>(uri: vscode.Uri, f: () => Promise<T>): Promise<T> {
    try {
      return await f();
    } catch (e) {
      return this.fail(e, uri);
    }
  }

  /** Makes the watches that stopped for want of a login, or of a hub, again; the explorer reads what it couldn't again. */
  retry() {
    this.mount.retry();
    void vscode.commands.executeCommand("workbench.files.action.refreshFilesExplorer");
  }

  watch(uri: vscode.Uri, o: { recursive: boolean; excludes: readonly string[] }): vscode.Disposable {
    const toEvent = (e: Edge): vscode.FileChangeEvent => ({ type: types[e.kind], uri: uri.with({ authority: e.authority, path: e.path }) });
    return new vscode.Disposable(this.mount.watch(uri.authority, uri.path, o.recursive, o.excludes, (edges) => this.changed.fire(edges.map(toEvent))));
  }

  stat(uri: vscode.Uri): Promise<vscode.FileStat> {
    return this.run(uri, async () => {
      const s = await this.mount.stat(uri.authority, uri.path);
      return {
        type: (s.type === "directory" ? vscode.FileType.Directory : vscode.FileType.File) | (s.link ? vscode.FileType.SymbolicLink : 0),
        ctime: s.created,
        mtime: s.modified,
        size: s.size,
        ...(s.readonly ? { permissions: vscode.FilePermission.Readonly } : {}),
      };
    });
  }

  readDirectory(uri: vscode.Uri): Promise<[string, vscode.FileType][]> {
    return this.run(uri, async () =>
      (await this.mount.list(uri.authority, uri.path)).map((e): [string, vscode.FileType] => [e.name, (e.type === "directory" ? vscode.FileType.Directory : vscode.FileType.File) | (e.link ? vscode.FileType.SymbolicLink : 0)]),
    );
  }

  readFile(uri: vscode.Uri): Promise<Uint8Array> {
    const key = uri.toString();
    return this.run(uri, () => this.drafts.read(key, this.mount, uri, () => dirty(key)));
  }

  writeFile(uri: vscode.Uri, content: Uint8Array, o: { create: boolean; overwrite: boolean }): Promise<void> {
    const key = uri.toString();
    return this.run(uri, () => this.drafts.write(key, this.mount, uri, content, o, dirty(key)));
  }

  createDirectory(uri: vscode.Uri): Promise<void> {
    return this.run(uri, () => this.mount.makeDirectory(uri.authority, uri.path));
  }

  delete(uri: vscode.Uri, o: { recursive: boolean }): Promise<void> {
    return this.run(uri, () => this.mount.delete(uri.authority, uri.path, o.recursive));
  }

  rename(from: vscode.Uri, to: vscode.Uri, o: { overwrite: boolean }): Promise<void> {
    return this.run(from, async () => {
      if (await this.mount.rename(from, to, o.overwrite) === "renamed") this.drafts.rename(from.toString(), to.toString());
    });
  }

  dispose() {
    this.closed.dispose();
    this.mount.dispose();
    this.changed.dispose();
  }
}
