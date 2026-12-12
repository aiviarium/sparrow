// A revision is the exact download the caller received. Its URI grants no
// further access and cannot be used to start a call.
import { randomUUID } from "node:crypto";
import * as vscode from "vscode";
import type { FileTarget } from "./download";
import { authorityOf, type Mount } from "./mount";
import { folderUri } from "./windows";

export function revisions(ctx: vscode.ExtensionContext, mount: Mount) {
  const texts = new Map<string, string>();
  ctx.subscriptions.push(
    vscode.workspace.registerTextDocumentContentProvider("sparrow-revision", {
      provideTextDocumentContent: (uri) => texts.get(uri.toString()),
    }),
    vscode.workspace.onDidCloseTextDocument((doc) => texts.delete(doc.uri.toString())),
  );

  return async (target: FileTarget, data: Uint8Array): Promise<boolean> => {
    const authority = authorityOf(target.hub);
    if (!authority || data.length > 1 << 20) return false;
    let text: string;
    try {
      text = new TextDecoder("utf-8", { fatal: true }).decode(data);
    } catch {
      return false;
    }
    const current = vscode.Uri.parse(folderUri(authority, target.facet, target.path));
    const label = target.path.split("/").pop()!;
    const choice = await vscode.window.showQuickPick(["Save As…", "Open Current File", "Open Read-Only Revision", "Compare with Current File"], { title: label });
    if (!choice) return true;
    if (choice === "Save As…") return false;
    if (choice !== "Open Read-Only Revision") {
      const stat = await mount.stat(authority, current.path);
      if (stat.type !== "file" || stat.revision !== target.revision) {
        void vscode.window.showWarningMessage("The file changed or moved. Refresh the view before opening it.");
        return false;
      }
    }
    if (choice === "Open Current File") {
      await vscode.window.showTextDocument(current, { preview: false });
      return true;
    }
    const revision = vscode.Uri.from({ scheme: "sparrow-revision", path: "/" + randomUUID() + "/" + label });
    texts.set(revision.toString(), text);
    try {
      if (choice === "Open Read-Only Revision") await vscode.window.showTextDocument(revision, { preview: false });
      else await vscode.commands.executeCommand("vscode.diff", revision, current, label + " (revision ↔ current)");
    } finally {
      if (!vscode.workspace.textDocuments.some((d) => d.uri.toString() === revision.toString())) texts.delete(revision.toString());
    }
    return true;
  };
}
