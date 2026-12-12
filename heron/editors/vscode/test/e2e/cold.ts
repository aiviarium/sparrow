// The cold start of a window onto a facet's files (sparrow.heron.tools.vscode.hub_files): VS Code opens straight
// onto `sparrow:` folders, with the hubs only in the person's settings, and the extension starts for the scheme alone.
// The hub is the runner's, in another process; it makes outside changes of its files on request.
import * as vscode from "vscode";
import type { HeronApi } from "../../src/extension";

function ok(cond: unknown, msg: string): asserts cond {
  if (!cond) throw new Error(msg);
}

async function until<T>(what: string, f: () => T | undefined | Promise<T | undefined>, ms = 30000): Promise<T> {
  const end = Date.now() + ms;
  for (;;) {
    const v = await f();
    if (v) return v;
    if (Date.now() > end) throw new Error(`timed out waiting for ${what}`);
    await new Promise((r) => setTimeout(r, 100));
  }
}

const text = (b: Uint8Array) => new TextDecoder().decode(b);
const bytes = (s: string) => new TextEncoder().encode(s);
const fs = vscode.workspace.fs;

/** What the runner does to the facet's files from outside, as another client would. */
const outside = (hub: string, change: "put" | "delete", path: string, text = "") => fetch(`${hub}/e2e/${change}`, { method: "POST", body: JSON.stringify({ path, text }) });

/** Capture the workbench request before it restarts the running suite. */
async function openRequest(choose: () => Thenable<unknown>) {
  const execute = vscode.commands.executeCommand;
  const opens: { file: vscode.Uri; fresh: boolean }[] = [];
  try {
    vscode.commands.executeCommand = (id, ...args) => {
      if (id !== "vscode.openFolder") return execute(id, ...args);
      opens.push({ file: args[0], fresh: args[1].forceNewWindow });
      return Promise.resolve(undefined as never);
    };
    await choose();
    ok(opens.length === 1, `expected one workspace request, got ${opens.length}`);
    return opens[0];
  } finally {
    vscode.commands.executeCommand = execute;
  }
}

export async function cold(kind: string, hub: string): Promise<void> {
  if (kind === "empty") {
    const { hubs } = await vscode.extensions.getExtension<HeronApi>("aiviarium.heron")!.activate();
    const row = await until("Alpha", () => hubs.destinationItems("projects").find((r) => r.label === "Alpha")?.command);
    const { file, fresh } = await openRequest(() => vscode.commands.executeCommand(row.command, ...(row.arguments ?? [])));
    ok(!fresh && file.path.endsWith("/Alpha.code-workspace"), "open Alpha in the empty window");
    await fs.writeFile(vscode.Uri.file(process.env.SPARROW_E2E_SELECTED!), bytes(file.fsPath));
    console.log("ok   cold empty: a file-backed project opens its workspace by default");
    return;
  }
  const tests: [string, () => Promise<void>][] = [];
  const it = (name: string, f: () => Promise<void>) => tests.push([name, f]);
  const authority = new URL(hub).host;
  const folders = vscode.workspace.workspaceFolders ?? [];
  const root = folders[0]?.uri;
  const sub = (path: string) => vscode.Uri.from({ scheme: "sparrow", authority, path: "/acme.projects.files" + path });

  it("a window opened onto a facet's folder reads it before anything else has started", async () => {
    ok(folders.length === (kind === "workspace" ? 2 : 1), `${folders.length} folders: ${folders.map((f) => f.uri)}`);
    ok(root?.scheme === "sparrow" && root.authority === authority, `the first folder is ${root}`);
    // This is the first thing the suite does: the file system is there, and with it the extension.
    const st = await fs.stat(root);
    ok(st.type === vscode.FileType.Directory, `type ${st.type}`);
    ok(folders[0].name === (kind === "workspace" ? "Source" : "acme.projects.files"), `the folder is named ${folders[0].name}`);
    const names = (await fs.readDirectory(root)).map(([n, t]) => `${n}:${t}`);
    const want = kind === "workspace" ? ["main.go:1", "util"] : ["README.md:1", "docs:2", "src:2"];
    ok(want.every((w) => names.some((n) => n.startsWith(w))), `${names}`);
  });

  let api: HeronApi;
  it("the extension is there, and the window knows the hub and the place it belongs to", async () => {
    api = await vscode.extensions.getExtension<HeronApi>("aiviarium.heron")!.activate();
    const w = api.hubs.navigation.window.current();
    const want = kind === "workspace" ? { hub, at: "/acme.projects:projects@%22p_alpha%22", title: "Alpha" } : { hub, at: "" };
    ok(w?.hub === want.hub && w.at === want.at && w.title === want.title, `the window is ${JSON.stringify(w)}`);
    if (kind === "workspace") ok(w.projectId, "the project key survived the restart");
  });

  it("files are read and written, as an editor does: a document is opened, edited and saved, and what is saved is the facet's", async () => {
    const uri = sub("/src/main.go");
    ok(text(await fs.readFile(uri)) === "package main\n", "read");
    const doc = await vscode.workspace.openTextDocument(uri);
    ok(doc.languageId === "go" || doc.languageId === "plaintext", doc.languageId);
    const edit = new vscode.WorkspaceEdit();
    edit.insert(uri, new vscode.Position(1, 0), "// saved by the editor\n");
    ok(await vscode.workspace.applyEdit(edit), "the edit applies");
    ok(await doc.save(), "the document saves");
    ok(text(await fs.readFile(uri)) === "package main\n// saved by the editor\n", `the facet has ${JSON.stringify(text(await fs.readFile(uri)))}`);
    const st = await fs.stat(uri);
    ok(st.size === 36 && st.mtime > 0 && st.ctime > 0, `${JSON.stringify(st)}`);
  });

  it("a file is made, replaced, copied, renamed and deleted, a folder with what it holds, and each failure is the file system error it should be", async () => {
    const dir = sub("/work");
    await fs.createDirectory(sub("/work/deep/er"));
    await fs.writeFile(sub("/work/a.txt"), bytes("A"));
    await fs.writeFile(sub("/work/a.txt"), bytes("A2"));
    ok(text(await fs.readFile(sub("/work/a.txt"))) === "A2", "replaced");
    await fs.copy(sub("/work/a.txt"), sub("/work/deep/b.txt"));
    ok(text(await fs.readFile(sub("/work/deep/b.txt"))) === "A2", "copied");
    await fs.rename(sub("/work/a.txt"), sub("/work/deep/er/c.txt"));
    // The error an editor's API gives for each: by VS Code's own names of them.
    const code = async (p: Thenable<unknown>) => {
      const e = (await Promise.resolve(p).then(() => undefined, (e) => e)) as vscode.FileSystemError | undefined;
      return e ? `${e.code ?? e.name}` : "none";
    };
    ok(/NotFound/.test(await code(fs.stat(sub("/work/a.txt")))), "it is gone from where it was");
    ok(/Exists/.test(await code(fs.rename(sub("/work/deep/b.txt"), sub("/work/deep/er/c.txt"), { overwrite: false }))), "no replacing");
    ok(/NotFound/.test(await code(fs.readFile(sub("/work/nothing")))), "not there");
    ok(/IsADirectory/.test(await code(fs.readFile(sub("/work/deep")))), "a folder isn't read");
    ok(/NotADirectory/.test(await code(fs.readDirectory(sub("/work/deep/b.txt")))), "a file isn't listed");
    await fs.delete(dir, { recursive: true });
    ok(/NotFound/.test(await code(fs.stat(sub("/work/deep/er")))), "deleted with what it held");
    ok(/NotFound/.test(await code(fs.stat(vscode.Uri.from({ scheme: "sparrow", authority, path: "/acme.nothing/x" })))), "no such facet");
  });

  it("a change another client makes is told to the editor: a watcher hears of it made, changed and deleted", async () => {
    const seen: string[] = [];
    const w = vscode.workspace.createFileSystemWatcher(new vscode.RelativePattern(sub(""), "**/*"));
    w.onDidCreate((u) => seen.push("created " + u.path));
    w.onDidChange((u) => seen.push("changed " + u.path));
    w.onDidDelete((u) => seen.push("deleted " + u.path));
    try {
      await new Promise((r) => setTimeout(r, 500)); // the watch is open at the hub
      await outside(hub, "put", "/outside.txt", "1");
      await until("a created", () => seen.includes("created /acme.projects.files/outside.txt"));
      await outside(hub, "put", "/outside.txt", "2");
      await until("a changed", () => seen.includes("changed /acme.projects.files/outside.txt"));
      await outside(hub, "delete", "/outside.txt");
      await until("a deleted", () => seen.includes("deleted /acme.projects.files/outside.txt"));
    } finally {
      w.dispose();
    }
  });

  it("a file the editor has open in one of the window's folders follows a change from outside", async () => {
    const uri = sub("/docs/guide.md");
    const doc = await vscode.workspace.openTextDocument(uri);
    ok(doc.getText() === "Guide\n", doc.getText());
    await outside(hub, "put", "/docs/guide.md", "Guide, changed\n");
    await until("the document to follow", () => doc.getText() === "Guide, changed\n" || undefined, 20000);
  });

  // A window that is a workspace already takes more folders with no restart of its extension host, which a window of one folder does.
  if (kind === "workspace") {
    it("the workspace restores its project without a second indicator and switches safely from the Remote menu", async () => {
      const { hubs } = api;
      const board = () => hubs.destinationItems("projects").find((r) => r.label === "Board");
      await until("Alpha's pages", board);
      ok(!hubs.projectStatus(), "no detached name in a project workspace");
      const w = vscode.window as unknown as { showQuickPick(items: vscode.QuickPickItem[]): Promise<vscode.QuickPickItem | undefined> };
      const pick = w.showQuickPick;
      const choose = () => vscode.commands.executeCommand("sparrow.switchProject");
      let terminal: vscode.Terminal | undefined;
      const write = new vscode.EventEmitter<string>();
      try {
        w.showQuickPick = async (items) => {
          ok(items.find((p) => p.label === "Alpha")?.description?.includes("Current"), "Alpha is current");
          return items.find((p) => p.label === "Beacon");
        };
        const { file, fresh } = await openRequest(choose);
        ok(!fresh, "reuse the idle project window");
        const next = JSON.parse(text(await fs.readFile(file)));
        const context = next.settings["sparrow.window"];
        ok(context.title === "Beacon" && context.at === "/acme.projects:projects@%22p_beacon%22" && context.projectId, "Beacon's key and location");
        ok(next.folders.map((f: { uri: string }) => f.uri).join() === folders.map((f) => f.uri.toString(true)).join(), "the declared folders");
        next.settings["editor.tabSize"] = 3;
        await fs.writeFile(file, bytes(JSON.stringify(next)));
        terminal = vscode.window.createTerminal({ name: "Build", pty: { onDidWrite: write.event, open() {}, close() {} } });
        await until("running terminal", () => vscode.window.terminals.find((t) => t === terminal));
        const again = await openRequest(choose);
        ok(again.fresh && again.file.toString() === file.toString(), "protect the terminal in Alpha");
        ok(JSON.parse(text(await fs.readFile(file))).settings["editor.tabSize"] === 3, "keep Beacon's settings");
        ok(board() && hubs.navigation.window.current()?.title === "Alpha", "switching never retargets the old window");
      } finally {
        terminal?.dispose();
        write.dispose();
        w.showQuickPick = pick;
      }
    });

    it("Add Facet Files to Workspace adds the top folder of a facet that keeps files to the window, which then reads it", async () => {
      let listed: vscode.QuickPickItem[] = [];
      const w = vscode.window as unknown as { showQuickPick(items: vscode.QuickPickItem[]): Promise<vscode.QuickPickItem | undefined> };
      const was = w.showQuickPick;
      w.showQuickPick = async (items) => ((listed = items), items[0]);
      try {
        await vscode.commands.executeCommand("sparrow.addFacetFiles");
      } finally {
        w.showQuickPick = was;
      }
      ok(listed.length === 1 && listed[0].description === "acme.projects.files", `the facets offered: ${JSON.stringify(listed)}`);
      const added = await until("the folder", () => vscode.workspace.workspaceFolders?.find((f) => f.uri.path === "/acme.projects.files"));
      ok(added.uri.authority === authority && added.index === 2, `${added.uri} at ${added.index}`);
      ok((await fs.readDirectory(added.uri)).map(([n]) => n).join() === "README.md,docs,src", "the folder is read");
      ok(vscode.workspace.workspaceFolders!.length === 3, "and the window's own folders stay");
    });
  }

  const failed: string[] = [];
  for (const [name, f] of tests) {
    try {
      await f();
      console.log(`ok   cold ${kind}: ${name}`);
    } catch (e) {
      console.log(`FAIL cold ${kind}: ${name}: ${e instanceof Error ? e.message : e}`);
      failed.push(name);
    }
  }
  if (failed.length) throw new Error(`${failed.length} of ${tests.length} failed`);
}
