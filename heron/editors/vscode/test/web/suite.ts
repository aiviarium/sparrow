// The extension's tests in VS Code for the Web: the browser entry activates and
// starts the language server it carries, as WebAssembly in a worker; its
// diagnostics, hover and the rendered preview answer; and the commands that
// need the heron binary say they need the desktop editor.
import * as vscode from "vscode";
import type { LanguageApi } from "../../src/language";
import type { PreviewState } from "../../src/preview";

const tests: [string, () => Promise<void>][] = [];
const it = (name: string, f: () => Promise<void>) => tests.push([name, f]);

function ok(cond: unknown, msg: string): asserts cond {
  if (!cond) throw new Error(msg);
}

async function until<T>(what: string, f: () => T | undefined | Promise<T | undefined>, ms = 60000): Promise<T> {
  const end = Date.now() + ms;
  for (;;) {
    const v = await f();
    if (v) return v;
    if (Date.now() > end) throw new Error(`timed out waiting for ${what}`);
    await new Promise((r) => setTimeout(r, 100));
  }
}

let api: LanguageApi;
const folder = () => vscode.workspace.workspaceFolders![0].uri;
const file = (name: string) => vscode.Uri.joinPath(folder(), name);

/** Runs a command whose answer is an information message and returns it. */
async function messageOf(command: string): Promise<string> {
  const shown: string[] = [];
  const w = vscode.window as unknown as { showInformationMessage(message: string): Promise<unknown> };
  const original = w.showInformationMessage;
  w.showInformationMessage = async (message: string) => {
    shown.push(message);
    return undefined;
  };
  try {
    await vscode.commands.executeCommand(command);
  } finally {
    w.showInformationMessage = original;
  }
  ok(shown.length > 0, `${command} said nothing`);
  return shown.join("\n");
}

it("the browser extension activates", async () => {
  const ext = vscode.extensions.getExtension("aiviarium.heron");
  ok(ext, "the extension isn't installed");
  api = await ext.activate();
  ok(ext.isActive, "the extension didn't activate");
  // The server is a WebAssembly module of a worker: compiling it takes a few seconds.
  await until("the language client", () => api.client()?.isRunning());
});

it("a .spar file is sparrow and a .spar.md file is sparrow-md in the browser", async () => {
  const a = await vscode.workspace.openTextDocument(file("index.spar"));
  const b = await vscode.workspace.openTextDocument(file("guide.spar.md"));
  ok(a.languageId === "sparrow", `index.spar is ${a.languageId}`);
  ok(b.languageId === "sparrow-md", `guide.spar.md is ${b.languageId}`);
});

it("a diagnostics command says it needs the desktop editor", async () => {
  await vscode.workspace.openTextDocument(file("model.spar"));
  const message = await messageOf("heron.check");
  ok(/needs the desktop editor/.test(message), `heron.check said ${JSON.stringify(message)}`);
});

it("diagnostics come from the language server it carries", async () => {
  const doc = await vscode.workspace.openTextDocument(file("model.spar"));
  await vscode.window.showTextDocument(doc);
  const ds = await until("diagnostics on model.spar", () => {
    const d = vscode.languages.getDiagnostics(doc.uri);
    return d.length ? d : undefined;
  });
  ok(ds.some((d) => d.message.includes("unknown kind or type Strng") && d.range.start.line === 5), `diagnostics: ${JSON.stringify(ds.map((d) => d.message))}`);
});

it("the preview shows the node at the cursor", async () => {
  const doc = await vscode.workspace.openTextDocument(file("index.spar"));
  const editor = await vscode.window.showTextDocument(doc, vscode.ViewColumn.One);
  const p = doc.positionAt(doc.getText().indexOf("Read [the order]"));
  editor.selection = new vscode.Selection(p, p);
  await vscode.commands.executeCommand("heron.openPreviewToSide");
  const shown = await until("the preview", () => {
    const s: PreviewState | undefined = api.preview();
    return s && s.path === "guide" && s.html.includes("before you place one") ? s : undefined;
  });
  ok(!shown.error, `the preview error: ${shown.error}`);
});

export async function run(): Promise<void> {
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
