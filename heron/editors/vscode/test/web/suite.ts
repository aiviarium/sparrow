// The extension's tests in VS Code for the Web: the browser entry activates,
// both languages are registered, and the commands that need the heron binary
// say they need the desktop editor. The language server, and so diagnostics
// and the rendered preview, is the desktop suite's, which @vscode/test-electron
// runs against a real heron lsp.
import * as vscode from "vscode";

const tests: [string, () => Promise<void>][] = [];
const it = (name: string, f: () => Promise<void>) => tests.push([name, f]);

function ok(cond: unknown, msg: string): asserts cond {
  if (!cond) throw new Error(msg);
}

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
  await ext.activate();
  ok(ext.isActive, "the extension didn't activate");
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

it("opening the preview says it needs the desktop editor", async () => {
  const doc = await vscode.workspace.openTextDocument(file("index.spar"));
  await vscode.window.showTextDocument(doc);
  const message = await messageOf("heron.openPreviewToSide");
  ok(/needs the desktop editor/.test(message), `heron.openPreviewToSide said ${JSON.stringify(message)}`);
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
