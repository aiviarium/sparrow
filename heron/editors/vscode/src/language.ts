// What the desktop and the browser extension share: the language client's life,
// restarted when asked and when the workspace's folders change, and the preview
// that asks it.
import * as vscode from "vscode";
import type { BaseLanguageClient } from "vscode-languageclient";
import { Preview, type PreviewState } from "./preview";

/** What activate returns for the language server, for the tests. */
export interface LanguageApi {
  client(): BaseLanguageClient | undefined;
  preview(): PreviewState | undefined;
  onPreview: vscode.Event<PreviewState>;
}

/** Starts a language client; when it can't start, reports why and gives none. */
export async function begin<C extends BaseLanguageClient>(client: C, out: vscode.LogOutputChannel, report: (reason: string) => void): Promise<C | undefined> {
  try {
    await client.start();
    return client;
  } catch (e) {
    const reason = e instanceof Error ? e.message : String(e);
    out.error(reason);
    report(reason);
    return undefined;
  }
}

/**
 * Wires the preview and the restart command to a language client that `start`
 * makes, started: undefined when it couldn't start. Returns what the entry
 * point needs to start, restart and stop it.
 */
export function activateLanguage(ctx: vscode.ExtensionContext, start: () => Promise<BaseLanguageClient | undefined>) {
  let client: BaseLanguageClient | undefined;
  const preview = new Preview(() => client);
  const stop = async () => {
    const c = client;
    client = undefined;
    if (c) await c.stop().catch(() => undefined);
  };
  const restart = async () => {
    await stop();
    client = await start();
    if (client) preview.refresh();
  };
  ctx.subscriptions.push(
    preview,
    vscode.commands.registerCommand("heron.openPreviewToSide", () => preview.open(vscode.window.activeTextEditor)),
    vscode.commands.registerCommand("heron.restartServer", restart),
    // The carried server sees the folders it was started with.
    vscode.workspace.onDidChangeWorkspaceFolders(() => void restart()),
  );
  const api: LanguageApi = { client: () => client, preview: () => preview.state, onPreview: preview.onShown.event };
  return { api, restart, stop };
}
