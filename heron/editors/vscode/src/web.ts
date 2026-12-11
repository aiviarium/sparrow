// The extension in a browser, as VS Code for the Web runs it: the languages and
// grammars come from package.json, the language client runs the language server
// the extension carries and the preview shows its pages; the commands that run
// the `heron` binary say they need the desktop editor. The client of Sparrow
// hubs is left out: its calls would depend on each hub's CORS policy, and its
// view and commands are hidden here by `isWeb` in the manifest.
import * as vscode from "vscode";
import { LanguageClient, type LanguageClientOptions } from "vscode-languageclient/browser";
import { activateLanguage, begin, type LanguageApi } from "./language";
import { carriedFailedMessage } from "./lsp";
import { carriedServer } from "./wasm";

const needsDesktop = ["heron.check", "heron.lint", "heron.generateDocs", "heron.generate"];

let stop: (() => Promise<void>) | undefined;

export async function activate(ctx: vscode.ExtensionContext): Promise<LanguageApi> {
  const out = vscode.window.createOutputChannel("Heron", { log: true });
  ctx.subscriptions.push(out);
  const language = activateLanguage(ctx, async () => {
    const carried = carriedServer(ctx, out);
    const options: LanguageClientOptions = { ...carried.options, outputChannel: out };
    const client = new LanguageClient("heron", "Heron", carried.serverOptions, options);
    return begin(client, out, (reason) => void vscode.window.showErrorMessage(carriedFailedMessage(reason)));
  });
  stop = language.stop;
  for (const id of needsDesktop) {
    ctx.subscriptions.push(
      vscode.commands.registerCommand(id, () =>
        vscode.window.showInformationMessage("Heron: this command runs the heron binary, which needs the desktop editor."),
      ),
    );
  }
  void language.restart();
  return language.api;
}

export async function deactivate(): Promise<void> {
  await stop?.();
}
