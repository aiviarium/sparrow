// The extension on the desktop: the language client over the language server it
// carries, or over `heron lsp` of the heron.path binary, the live preview, the
// commands that run `heron` in a task, and the client of Sparrow hubs.
import * as vscode from "vscode";
import { LanguageClient, type LanguageClientOptions, type ServerOptions } from "vscode-languageclient/node";
import { resolveCommand } from "./command";
import { cliCommands, generateArgs, generateTargets, heronCommand, notFoundMessage } from "./core";
import { activateHubs, type HubApi } from "./hub/index";
import { activateLanguage, begin, type LanguageApi } from "./language";
import { carriedFailedMessage, documentSelector, fileSchemes, serverArgs } from "./lsp";
import { carriedServer } from "./wasm";

let stop: (() => Promise<void>) | undefined;

/** What activate returns, for the tests. */
export interface HeronApi extends LanguageApi {
  hubs: HubApi;
}

function folder(): vscode.WorkspaceFolder | undefined {
  return vscode.workspace.workspaceFolders?.[0];
}

/** The heron.path setting: empty runs the carried server for the language and `heron` from PATH for the commands. */
function path(): string {
  return (vscode.workspace.getConfiguration("heron").get<string>("path") ?? "").trim();
}

async function failed(message: string) {
  const open = "Open Settings";
  if ((await vscode.window.showErrorMessage(message, open)) === open) {
    await vscode.commands.executeCommand("workbench.action.openSettings", "heron.path");
  }
}

/** Starts the language server: `heron lsp` of the heron.path binary when it's set, else the one the extension carries. */
async function start(ctx: vscode.ExtensionContext, out: vscode.LogOutputChannel): Promise<LanguageClient | undefined> {
  if (path() === "") {
    const carried = carriedServer(ctx, out);
    const options: LanguageClientOptions = { ...carried.options, outputChannel: out };
    const client = new LanguageClient("heron", "Heron", carried.serverOptions, options);
    return begin(client, out, (reason) => void failed(carriedFailedMessage(reason)));
  }
  const cmd = heronCommand(path());
  const cwd = folder()?.uri.fsPath;
  const file = resolveCommand(cmd, process.env, cwd);
  if (!file) {
    void failed(notFoundMessage(cmd));
    return undefined;
  }
  const server: ServerOptions = { command: file, args: serverArgs, options: { cwd } };
  const options: LanguageClientOptions = { documentSelector: documentSelector(fileSchemes), outputChannel: out };
  return begin(new LanguageClient("heron", "Heron", server, options), out, () => void failed(notFoundMessage(cmd)));
}

/** Runs `heron <args>` as a task in the first workspace folder's terminal. */
async function runTask(name: string, args: string[]) {
  const f = folder();
  if (!f) {
    void vscode.window.showErrorMessage("Heron: open a folder to run heron in.");
    return;
  }
  const cmd = heronCommand(path());
  const file = resolveCommand(cmd, process.env, f.uri.fsPath);
  if (!file) {
    void failed(notFoundMessage(cmd));
    return;
  }
  const task = new vscode.Task({ type: "heron", args }, f, name, "heron", new vscode.ProcessExecution(file, args, { cwd: f.uri.fsPath }), []);
  task.presentationOptions = { reveal: vscode.TaskRevealKind.Always, clear: true };
  await vscode.tasks.executeTask(task);
}

export async function activate(ctx: vscode.ExtensionContext): Promise<HeronApi> {
  const out = vscode.window.createOutputChannel("Heron", { log: true });
  ctx.subscriptions.push(out);
  const language = activateLanguage(ctx, () => start(ctx, out));
  stop = language.stop;
  for (const [id, c] of Object.entries(cliCommands)) {
    ctx.subscriptions.push(vscode.commands.registerCommand(id, () => runTask(c.title, c.args)));
  }
  ctx.subscriptions.push(
    vscode.commands.registerCommand("heron.generate", async () => {
      const picked = await vscode.window.showQuickPick(generateTargets, {
        canPickMany: true,
        title: "Heron: Generate",
        placeHolder: "The targets to generate; none runs every target",
      });
      if (picked === undefined) return;
      await runTask(picked.length ? `generate ${picked.join(" ")}` : "generate", generateArgs(picked));
    }),
    vscode.workspace.onDidChangeConfiguration((e) => {
      if (e.affectsConfiguration("heron.path")) void language.restart();
    }),
  );
  const hubs = activateHubs(ctx);
  // The server starts in the background: compiling the module takes seconds.
  void language.restart();
  return { ...language.api, hubs };
}

export async function deactivate(): Promise<void> {
  await stop?.();
}
