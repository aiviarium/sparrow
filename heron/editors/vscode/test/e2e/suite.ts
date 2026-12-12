// The end-to-end suite, run inside VS Code: it opens the sample tree, waits
// for the diagnostics of the language server the extension carries, and checks
// hover, completion, the preview following edits and the cursor, a restart,
// and heron.path in place of the carried server.
import * as vscode from "vscode";
import { createHash } from "node:crypto";
import { chmodSync, existsSync, mkdtempSync, readFileSync, unlinkSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import type { HeronApi } from "../../src/extension";
import type { TreeNode } from "../../src/hub/items";
import type { PreviewState } from "../../src/preview";
import { fakeHub, withViews, type FakeHub } from "../fakehub";
import { doc as workDoc, path as eventsPath, row, work } from "../work";
import { cold } from "./cold";
import { navigationTests } from "./navigation";
import { placesTests } from "./places";

const tests: [string, () => Promise<void>][] = [];
const it = (name: string, f: () => Promise<void>) => tests.push([name, f]);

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

const folder = () => vscode.workspace.workspaceFolders![0].uri;
const file = (name: string) => vscode.Uri.joinPath(folder(), name);
let api: HeronApi;

function at(doc: vscode.TextDocument, text: string, plus = 0): vscode.Position {
  const i = doc.getText().indexOf(text);
  ok(i >= 0, `no ${text} in ${doc.uri.path}`);
  return doc.positionAt(i + plus);
}

function previewWhere(want: (s: PreviewState) => boolean): Promise<PreviewState> {
  return until("the preview", () => {
    const s = api.preview();
    return s && want(s) ? s : undefined;
  });
}

it("the extension activates and starts the language server it carries, with no heron binary", async () => {
  const ext = vscode.extensions.getExtension<HeronApi>("aiviarium.heron");
  ok(ext, "the extension isn't installed");
  ok(vscode.workspace.getConfiguration("heron").get("path") === "", "heron.path is set");
  api = await ext.activate();
  // The server is a WebAssembly module of a worker: compiling it takes a few seconds.
  await until("the language client", () => api.client()?.isRunning(), 60000);
});

it("a .spar file is sparrow and a .spar.md file is sparrow-md", async () => {
  const a = await vscode.workspace.openTextDocument(file("index.spar"));
  const b = await vscode.workspace.openTextDocument(file("guide.spar.md"));
  ok(a.languageId === "sparrow", `index.spar is ${a.languageId}`);
  ok(b.languageId === "sparrow-md", `guide.spar.md is ${b.languageId}`);
});

it("a macro's template file is sparrow, with no errors at its inserts, and an insert leads to the macro's parameter", async () => {
  const doc = await vscode.workspace.openTextDocument(file("note.macro.spar"));
  await vscode.window.showTextDocument(doc);
  ok(doc.languageId === "sparrow", `note.macro.spar is ${doc.languageId}`);
  const locs = await until("a definition from $text", async () => {
    const l = await vscode.commands.executeCommand<(vscode.Location | vscode.LocationLink)[]>("vscode.executeDefinitionProvider", doc.uri, at(doc, "$text", 2));
    return l && l.length ? l : undefined;
  });
  const uri = (l: vscode.Location | vscode.LocationLink) => ("targetUri" in l ? l.targetUri : l.uri);
  ok(uri(locs[0]).path.endsWith("/index.spar"), `definition: ${uri(locs[0]).path}`);
  const ds = vscode.languages.getDiagnostics(doc.uri);
  ok(ds.length === 0, `diagnostics on note.macro.spar: ${JSON.stringify(ds.map((d) => d.message))}`);
});

it("diagnostics come from the language server", async () => {
  const doc = await vscode.workspace.openTextDocument(file("model.spar"));
  await vscode.window.showTextDocument(doc);
  const ds = await until("diagnostics on model.spar", () => {
    const d = vscode.languages.getDiagnostics(doc.uri);
    return d.length ? d : undefined;
  });
  ok(ds.some((d) => d.message.includes("unknown kind or type Strng") && d.range.start.line === 5), `diagnostics: ${JSON.stringify(ds.map((d) => d.message))}`);
});

it("hover shows a node's docs", async () => {
  const doc = await vscode.workspace.openTextDocument(file("index.spar"));
  const hovers = await until("a hover", async () => {
    const h = await vscode.commands.executeCommand<vscode.Hover[]>("vscode.executeHoverProvider", doc.uri, at(doc, "#Order", 2));
    return h && h.length ? h : undefined;
  });
  const text = hovers.flatMap((h) => h.contents.map((c) => (typeof c === "string" ? c : c.value))).join("\n");
  ok(text.includes("An order someone places."), `hover: ${text}`);
});

it("completion offers the tree's nodes in a link", async () => {
  const doc = await vscode.workspace.openTextDocument(file("index.spar"));
  const list = await vscode.commands.executeCommand<vscode.CompletionList>("vscode.executeCompletionItemProvider", doc.uri, at(doc, "#Order", 1));
  const labels = list.items.map((i) => (typeof i.label === "string" ? i.label : i.label.label));
  ok(labels.includes("Order"), `completion: ${labels.slice(0, 20).join(", ")}`);
});

it("the preview shows the node at the cursor and follows edits and the cursor", async () => {
  const doc = await vscode.workspace.openTextDocument(file("index.spar"));
  const editor = await vscode.window.showTextDocument(doc, vscode.ViewColumn.One);
  const p = at(doc, "Read [the order]");
  editor.selection = new vscode.Selection(p, p);
  await vscode.commands.executeCommand("heron.openPreviewToSide");
  await previewWhere((s) => s.path === "guide" && s.html.includes("before you place one"));
  await editor.edit((e) => e.replace(new vscode.Range(at(doc, "before you place one"), at(doc, "before you place one", "before you place one".length)), "when you place one"));
  await previewWhere((s) => s.path === "guide" && s.html.includes("when you place one"));
  const top = new vscode.Position(0, 0);
  editor.selection = new vscode.Selection(top, top);
  await previewWhere((s) => s.path === "" && !s.error);
});

it("a preview whose page can't be rendered shows its error", async () => {
  const doc = await vscode.workspace.openTextDocument(file("gone.spar"));
  const editor = await vscode.window.showTextDocument(doc, vscode.ViewColumn.One);
  await vscode.commands.executeCommand("heron.openPreviewToSide");
  await previewWhere((s) => s.uri === doc.uri.toString() && !s.error && s.html.length > 0);
  // Remove the page and tell the server it closed, so its next render has
  // no file to render; the preview keeps the error the request answers with.
  unlinkSync(file("gone.spar").fsPath);
  const c = api.client();
  ok(c, "the language client isn't running");
  await c.sendNotification("textDocument/didClose", { textDocument: { uri: c.code2ProtocolConverter.asUri(doc.uri) } });
  const p = doc.positionAt(doc.getText().length - 1);
  editor.selection = new vscode.Selection(p, p);
  const s = await previewWhere((x) => x.uri === doc.uri.toString() && !!x.error);
  ok(s.error && s.error.includes("no file"), `the preview error: ${s.error}`);
});

it("Restart Language Server starts a new client", async () => {
  const before = api.client();
  await vscode.commands.executeCommand("heron.restartServer");
  await until("a new running client", () => {
    const c = api.client();
    return c && c !== before && c.isRunning();
  });
});

it("heron.path runs that binary in place of the carried server, with Vale's alerts, and emptied brings the carried one back", async () => {
  const bin = process.env.HERON_E2E_BIN;
  if (!bin) {
    console.log("skip heron.path: HERON_BIN isn't set");
    return;
  }
  // A script that notes it ran, then is heron.
  const dir = mkdtempSync(join(tmpdir(), "heron-path-"));
  const ran = join(dir, "ran");
  const script = join(dir, "heron");
  writeFileSync(script, `#!/bin/sh\ntouch '${ran}'\nexec '${bin}' "$@"\n`);
  chmodSync(script, 0o755);
  const setting = vscode.workspace.getConfiguration("heron");
  const before = api.client();
  await setting.update("path", script, vscode.ConfigurationTarget.Global);
  try {
    await until("a client of the binary", () => {
      const c = api.client();
      return c && c !== before && c.isRunning() && existsSync(ran);
    }, 60000);
    const doc = await vscode.workspace.openTextDocument(file("model.spar"));
    await vscode.window.showTextDocument(doc);
    await until("diagnostics from the binary", () => vscode.languages.getDiagnostics(doc.uri).find((d) => d.message.includes("unknown kind or type Strng")));
    if (process.env.HERON_E2E_VALE === "1") {
      const vale = await vscode.workspace.openTextDocument(file("vale.spar.md"));
      await vscode.window.showTextDocument(vale);
      const ds = await until("a Vale alert", () => {
        const d = vscode.languages.getDiagnostics(vale.uri).filter((x) => x.source === "Vale");
        return d.length ? d : undefined;
      });
      ok(ds.some((d) => d.message.toLowerCase().includes("utilize")), `Vale diagnostics: ${JSON.stringify(ds.map((d) => d.message))}`);
    } else {
      console.log("skip Vale alerts: vale isn't installed");
    }
  } finally {
    const second = api.client();
    await setting.update("path", undefined, vscode.ConfigurationTarget.Global);
    await until("the carried server again", () => {
      const c = api.client();
      return c && c !== second && c.isRunning();
    }, 60000);
  }
});

// -- The hub client: a hub of the suite's own, in the extension host.

const shell = join(__dirname, "../../../../../go/cmd/sparrow/shell/test");
const fixture = (name: string) => JSON.parse(readFileSync(join(shell, name), "utf8"));
const notes = withViews(fixture("notes.openapi.json"));
notes.tags[0].description = "Notes, written in Markdown.";
const main = fixture("notes.main.json");
const note = (id: string, title: string, state: string) => ({ id, title, body: "", state, updatedAt: "2026-01-02T03:04:05Z" });
let stored = [note("n_7", "Plan the week", "published"), note("n_8", "Ideas", "draft")];
const answers = (r: { path: string; body: string }) =>
  r.path.endsWith("/sparrow.views/open") ? { lines: [{ view: main }] }
  : r.path.endsWith("/listNotes") ? stored
  : r.path.endsWith("/deleteNote") ? ((stored = stored.filter((n) => n.id !== JSON.parse(r.body).id)), null)
  : undefined;

const hubs = () => vscode.workspace.getConfiguration("sparrow");
const setHubs = (urls: string[]) => hubs().update("hubs", urls, vscode.ConfigurationTarget.Global);
const treeItem = (n: TreeNode) => api.hubs.tree.getTreeItem(n);
const icon = (t: vscode.TreeItem) => (t.iconPath as vscode.ThemeIcon).id;

it("Add Hub asks for an address and keeps it in the sparrow.hubs setting, once", async () => {
  await setHubs([]);
  const w = vscode.window as unknown as { showInputBox(o: vscode.InputBoxOptions): Promise<string | undefined> };
  const original = w.showInputBox;
  w.showInputBox = async (o) => {
    ok(o.validateInput?.("nope") && !o.validateInput("https://hub.example.com/"), "the box checks the address");
    return " https://hub.example.com/ ";
  };
  try {
    await vscode.commands.executeCommand("sparrow.addHub");
    await vscode.commands.executeCommand("sparrow.addHub");
  } finally {
    w.showInputBox = original;
  }
  ok(JSON.stringify(hubs().get("hubs")) === JSON.stringify(["https://hub.example.com"]), `sparrow.hubs: ${JSON.stringify(hubs().get("hubs"))}`);
  await setHubs([]);
});

let hub: FakeHub | undefined;
it("the Sparrow tree lists a hub, its places and, under Facets, its facets as the hub lists them", async () => {
  hub = await fakeHub({ openapi: notes, call: answers });
  await setHubs([hub.url]);
  await vscode.commands.executeCommand("sparrow.hubs.focus");
  const [h] = await api.hubs.tree.getChildren();
  ok(h && h.kind === "hub" && h.state === "anonymous", `the hub node: ${JSON.stringify(h)}`);
  const hi = treeItem(h);
  ok(hi.label === hub.url.replace("http://", "") && hi.collapsibleState === vscode.TreeItemCollapsibleState.Collapsed, `the hub item: ${hi.label}`);
  const top = await api.hubs.tree.getChildren(h);
  ok(top.map((x) => treeItem(x).label).join() === "Notes,Facets", `the places: ${top.map((x) => treeItem(x).label)}`);
  const page = treeItem(top[0]);
  ok(top[0].kind === "place" && page.command?.command === "sparrow.place.open" && page.collapsibleState === vscode.TreeItemCollapsibleState.None, "a facet the hub has no navigation for is a place, which opens its view");
  ok(top[1].kind === "facets", "the facets of the hub, as it lists them, stand last");
  const facets = await api.hubs.tree.getChildren(top[1]);
  ok(facets.map((x) => treeItem(x).label).join() === "Notes", `the facets: ${facets.map((x) => treeItem(x).label)}`);
  const f = treeItem(facets[0]);
  ok(f.label === "Notes" && f.description === "v1.0.0" && icon(f) === "symbol-misc", `the facet item: ${f.label} ${f.description} ${icon(f)}`);
  ok((f.tooltip as vscode.MarkdownString).value.includes("Notes, written in Markdown."), "the tooltip holds its description");
  ok(f.command?.command === "sparrow.openView", "a click opens its view");
});

it("a facet opens as one editor named after its view, opened again rather than twice, and draws the collection", async () => {
  const open = () => vscode.commands.executeCommand("sparrow.openView", hub!.url, "acme.notes");
  const opened = new Promise((r) => api.hubs.onDidOpenView(r));
  await open();
  await opened;
  await open();
  ok(api.hubs.views().length === 1, `${api.hubs.views().length} editors`);
  const tabs = await until("its tab", () => {
    const t = vscode.window.tabGroups.all.flatMap((g) => g.tabs).filter((t) => t.input instanceof vscode.TabInputWebview && t.input.viewType.endsWith("sparrow.view"));
    return t.length ? t : undefined;
  });
  ok(tabs.length === 1 && tabs[0].label === "Notes", `tabs: ${tabs.map((t) => t.label)}`);
  const shown = await until("the collection in the editor", () => {
    const p = api.hubs.views()[0].page;
    const b = p.body[0];
    return b?.t === "collection" && b.status.state === "done" ? p : undefined;
  });
  const list = shown.body[0];
  ok(shown.title === "Notes" && shown.subtitle === undefined && list.t === "collection" && list.entries.map((e) => e.title).join() === "Plan the week,Ideas", JSON.stringify(shown));
  await vscode.commands.executeCommand("workbench.action.closeAllEditors");
  await until("the editor to be forgotten", () => (api.hubs.views().length === 0 ? true : undefined));
});

it("a hub that wants a sign-in is signed in to, listed, and signed out of, as the person's own", async () => {
  await hub!.close();
  hub = await fakeHub({ openapi: notes, oidc: true, call: answers });
  await setHubs([hub.url]);
  api.hubs.tree.refresh();
  let [h] = await api.hubs.tree.getChildren();
  const [msg] = await api.hubs.tree.getChildren(h);
  ok(msg.kind === "message" && msg.command?.command === "sparrow.signIn", `an offer to sign in: ${JSON.stringify(msg)}`);
  ok(treeItem(h).contextValue === "hub.signedOut", "the hub's menu offers Sign In");
  await api.hubs.hub(hub.url).signIn(async (u) => void (await fetch(u)));
  api.hubs.tree.refresh();
  [h] = await api.hubs.tree.getChildren();
  ok(h.kind === "hub" && h.state === "signed in" && treeItem(h).contextValue === "hub.signedIn", "the hub is signed in");
  const top = await api.hubs.tree.getChildren(h);
  ok(top.map((x) => x.kind).join() === "place,facets", `its places: ${top.map((x) => x.kind)}`);
  const facets = await api.hubs.tree.getChildren(top[1]);
  ok(facets.length === 1 && facets[0].kind === "facet", "its facets are listed, without the views facet");
  await vscode.commands.executeCommand("sparrow.signOut", hub.url);
  ok(hub.idp.revoke.length === 1, "the refresh token was revoked");
  [h] = await api.hubs.tree.getChildren();
  ok(h.kind === "hub" && h.state === "anonymous", "the hub is signed out");
});

it("Remove Hub takes it out of the setting", async () => {
  await vscode.commands.executeCommand("sparrow.removeHub", hub!.url);
  ok((hubs().get<string[]>("hubs") ?? []).length === 0, `sparrow.hubs: ${JSON.stringify(hubs().get("hubs"))}`);
  await hub!.close();
});

// -- Code a facet brings: a module in the extension host, and an editor in a frame of the view.

const stamp = Date.now(); // new bytes for each run, so an earlier run's approval doesn't stand for these
function asset(kind: "sparrow.web" | "sparrow.module", name: string, source: string, hosts?: string[]) {
  const bytes = Buffer.from(source);
  const hash = Buffer.concat([Buffer.of(1), createHash("sha256").update(bytes).digest()]).toString("base64url");
  return { bytes, entry: { kind, name, hash, mediaType: kind === "sparrow.web" ? "text/html" : "text/javascript", size: bytes.length, ...(hosts ? { hosts } : {}) } };
}
// The editor asks the host through the bridge: initialize, a call of the facet, a notice with what it got, and a view to open.
const editor = asset("sparrow.web", "notes-editor", `<!doctype html><title>${stamp}</title><script>
let n = 0; const waiting = {};
const rpc = (method, params) => new Promise((ok, no) => { waiting[++n] = { ok, no }; parent.postMessage({ jsonrpc: "2.0", id: n, method, params }, "*"); });
addEventListener("message", (e) => { const w = waiting[e.data.id]; if (w) { delete waiting[e.data.id]; e.data.error ? w.no(e.data.error) : w.ok(e.data.result); } });
(async () => { const ctx = await rpc("initialize"); const notes = await rpc("call", { method: "listNotes" }); await rpc("notify", { text: "frame saw " + notes.length + " notes in " + ctx.facet }); await rpc("open", { view: "note", input: "n_7" }); })();
</script>`);
const tools = asset("sparrow.module", "tools", `export function activate(bridge, host) {
  return host.commands.registerCommand("acme.notes.count", async () => (await bridge.call("listNotes")).length);
}
// ${stamp}`, ["vscode"]);
const coded = JSON.parse(JSON.stringify(notes));
coded.tags[0]["x-sparrow-code"] = [editor.entry, tools.entry];
const embedMain = { body: [{ embed: { web: "notes-editor", height: 200, fallback: [{ text: "No editor." }] } }] };
const assets = new Map([editor, tools].map((a) => [a.entry.hash, a.bytes]));
const codedAnswers = (r: { path: string; body: string }) =>
  r.path.startsWith("/sparrow/assets/") ? assets.get(r.path.slice("/sparrow/assets/".length))
  : r.path.endsWith("/sparrow.views/open") ? { lines: [{ view: embedMain }] }
  : answers(r);
const hasCommand = async (id: string) => (await vscode.commands.getCommands()).includes(id);

/** Runs a step with the modal questions answered `Run`, and the information messages kept instead of shown. */
async function answering<T>(step: (seen: { asked: unknown[][]; info: string[] }) => Promise<T>): Promise<T> {
  const w = vscode.window as unknown as { showWarningMessage(...a: unknown[]): Promise<string | undefined>; showInformationMessage(...a: unknown[]): Promise<undefined> };
  const [warn, info] = [w.showWarningMessage, w.showInformationMessage];
  const seen = { asked: [] as unknown[][], info: [] as string[] };
  w.showWarningMessage = async (...a) => (seen.asked.push(a), "Run");
  w.showInformationMessage = async (text) => (seen.info.push(String(text)), undefined);
  try {
    return await step(seen);
  } finally {
    w.showWarningMessage = warn;
    w.showInformationMessage = info;
  }
}

it("a module a facet brings runs in the extension host once it's approved, and ends when its hub is removed", async () => {
  await hubs().update("code.approve", undefined, vscode.ConfigurationTarget.Global);
  hub = await fakeHub({ openapi: coded, call: codedAnswers });
  await answering(async (seen) => {
    await setHubs([hub!.url]);
    await until("the module's command", async () => ((await hasCommand("acme.notes.count")) ? true : undefined));
    const q = seen.asked[0] ?? [];
    ok(seen.asked.length === 1 && q[0] === `Run the module tools that Notes brings, from ${hub!.url}?`, `asked: ${JSON.stringify(seen.asked)}`);
    ok((q[1] as { modal: boolean }).modal && q[2] === "Run" && q[3] === "Always", `the question's buttons: ${JSON.stringify(q)}`);
    ok((await vscode.commands.executeCommand("acme.notes.count")) === stored.length, "its bridge makes the facet's calls");
    await setHubs([]);
    await until("its command to go", async () => ((await hasCommand("acme.notes.count")) ? undefined : true));
  });
});

it("a facet's own editor is drawn in a frame of its view, and the host makes its calls", async () => {
  await answering(async (seen) => {
    await setHubs([hub!.url]);
    await until("the module again", () => hasCommand("acme.notes.count"));
    seen.asked.length = 0; // the module is approved already: the editor is the question
    const listed = () => hub!.requests.filter((r) => r.path.endsWith("/listNotes")).length;
    const before = listed();
    await vscode.commands.executeCommand("sparrow.openView", hub!.url, "acme.notes");
    const shown = await until("the frame's address", () => {
      const b = api.hubs.views()[0]?.page.body[0];
      return b?.t === "embed" && b.src ? b : undefined;
    });
    ok(shown.src?.startsWith("http://127.0.0.1:") && shown.src.endsWith(`/${editor.entry.hash}.html`) && shown.height === 200 && shown.fill, `the embed: ${JSON.stringify(shown)}`);
    await until("what the editor's code said", () => seen.info.find((t) => t.startsWith("frame saw")));
    ok(seen.info.includes(`frame saw ${stored.length} notes in acme.notes`), `the editor's notice: ${seen.info}`);
    ok(listed() > before, "the host called the facet for the frame");
    const opened = await until("the view the editor opened", () => api.hubs.views().find((v) => v.key?.view === "note"));
    ok(JSON.stringify(opened.key?.input) === '{"value":"n_7"}', `its input is the value alone: ${JSON.stringify(opened.key)}`);
    ok(seen.asked.length === 1 && seen.asked[0][0] === `Run the editor notes-editor that Notes brings, from ${hub!.url}?`, `asked: ${JSON.stringify(seen.asked)}`);
    await vscode.commands.executeCommand("workbench.action.closeAllEditors");
    await until("the editor to be forgotten", () => (api.hubs.views().length === 0 ? true : undefined));
  });
  await vscode.commands.executeCommand("sparrow.removeHub", hub!.url);
  await hub!.close();
});

it("one approved command routes to its chosen hub until the last registration ends", async () => {
  const routed = asset("sparrow.module", "route", `export function activate(bridge) {
    return bridge.registerCommand("acme.notes.route", t => [bridge.context().hub, t.input?.value], { view: "note" });
  }
  // ${stamp}`, ["vscode"]);
  const doc = JSON.parse(JSON.stringify(notes));
  doc.tags[0]["x-sparrow-code"] = [routed.entry];
  const start = () => fakeHub({ openapi: doc, call: (r) => r.path.startsWith("/sparrow/assets/") ? routed.bytes : answers(r) });
  const a = await start(), b = await start();
  const id = "acme.notes.route";
  const run = (hub: string) => vscode.commands.executeCommand<string[]>(id, { hub, facet: "acme.notes", view: "note", input: { type: 6, value: "n_7" } });
  try {
    await answering(async (seen) => {
      await setHubs([a.url, b.url]);
      await until("both approved commands", async () => (await hasCommand(id)) && (await run(a.url))?.[0] === a.url && (await run(b.url))?.[0] === b.url);
      ok(seen.asked.length === 2, "each hub requires its own approval");
      ok((await run(b.url))[1] === "n_7", "the chosen record reaches the handler");
      await setHubs([a.url]);
      await until("the removed hub to stop", async () => !(await run(b.url)));
      ok((await run(a.url))[0] === a.url, "the other hub still has the command");
      await setHubs([]);
      await until("the command to go", async () => !(await hasCommand(id)));
    });
  } finally {
    await setHubs([]);
    await a.close();
    await b.close();
  }
});

it("an editor follows a job once and offers its bounded tail in Output", async () => {
  const server = await fakeHub({ openapi: withViews(workDoc), call: (r) =>
    r.path.endsWith("/sparrow.views/open") ? { lines: [{ view: work("build-8") }] }
    : r.path === eventsPath ? { lines: [row(1), { done: 1, total: 2, note: "Packing" }, row(2)] } : undefined,
  });
  try {
    await setHubs([server.url]);
    await vscode.commands.executeCommand("sparrow.openView", server.url, "acme.work");
    const log = await until("the two lines in the job editor", () => {
      const b = api.hubs.views()[0]?.page.body[0];
      return b?.t === "collection" && b.status.state === "ended" ? b : undefined;
    });
    ok(log.entries.map((e) => e.title).join() === "step 1,step 2", "the log entries in sequence");
    await vscode.commands.executeCommand("sparrow.showJobOutput");
    await until("the same lines in Output", () => vscode.workspace.textDocuments.find((d) =>
      d.uri.scheme === "output" && d.getText().includes("step 1\nstep 2")));
    ok(server.requests.filter((r) => r.path === eventsPath).length === 1, "showing Output made another call");
  } finally {
    await vscode.commands.executeCommand("workbench.action.closeAllEditors");
    await setHubs([]);
    await server.close();
  }
});

placesTests(it, () => api);
navigationTests(it, () => api, until);

export async function run(): Promise<void> {
  // A window of its own, opened onto a facet's files by the runner, runs the cold start's tests alone.
  if (process.env.SPARROW_E2E_COLD) return cold(process.env.SPARROW_E2E_COLD, process.env.SPARROW_E2E_HUB!);
  const failed: string[] = [];
  for (const [name, f] of tests) {
    try {
      await f();
      console.log(`ok   ${name}`);
    } catch (e) {
      console.log(`FAIL ${name}: ${e instanceof Error ? e.message : e}`);
      failed.push(name);
    }
  }
  if (failed.length) throw new Error(`${failed.length} of ${tests.length} failed`);
}
