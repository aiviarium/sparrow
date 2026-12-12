// VS Code's own dialogs and editors for what a command asks (sparrow.heron.tools.vscode.hub_native_dialogs).
import * as vscode from "vscode";
import { safeUrl, type FormNode } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { CommandEnv, Host } from "./commands";
import type { FileTarget } from "./download";
import type { Panels } from "./panels";
import type { OpenTarget } from "./target";

export interface HostDeps {
  revision?(target: FileTarget, data: Uint8Array): Promise<boolean>;
  panels: () => Panels;
  open(to: OpenTarget): Promise<void>;
  signIn(hub: string): Promise<unknown>;
}

export function vscodeHost(d: HostDeps): Host {
  return {
    async confirm(question, label) {
      return (await vscode.window.showWarningMessage(question, { modal: true }, label)) === label;
    },
    input: (o) =>
      Promise.resolve(vscode.window.showInputBox({
        title: o.title, prompt: o.prompt, value: o.value, placeHolder: o.placeholder, password: o.secret, ignoreFocusOut: true,
        ...(o.validate ? { validateInput: o.validate } : {}),
      })),
    async pick(o) {
      const items = o.items.map((i) => ({ label: i.icon ? `$(${i.icon}) ${i.label}` : i.label, description: i.description, detail: i.detail, picked: i.picked, value: i.value }));
      if (o.many) {
        const p = await vscode.window.showQuickPick(items, { title: o.title, placeHolder: o.placeholder, canPickMany: true, matchOnDescription: true });
        return p && { value: p.map((x) => x.value) };
      }
      const p = await vscode.window.showQuickPick(items, { title: o.title, placeHolder: o.placeholder, matchOnDescription: true });
      return p && { value: p.value };
    },
    info: (text) => void vscode.window.showInformationMessage(text),
    warn: (text) => void vscode.window.showWarningMessage(text),
    fail(text, signInTo) {
      const signIn = "Sign In";
      void vscode.window.showErrorMessage(text, ...(signInTo ? [signIn] : [])).then((pressed) => {
        if (pressed === signIn && signInTo) void d.signIn(signInTo);
      });
    },
    done(text, undo) {
      if (!undo) return void vscode.window.setStatusBarMessage(`$(check) ${text}`, 4000);
      const button = "Undo";
      void vscode.window.showInformationMessage(text, button).then(async (pressed) => {
        if (pressed !== button) return;
        try {
          await undo();
          vscode.window.setStatusBarMessage("$(discard) Undone.", 4000);
        } catch (e) {
          void vscode.window.showErrorMessage(`Can't undo: ${e instanceof Error ? e.message : e}`);
        }
      });
    },
    open: (to) => d.open(to),
    form: (env: CommandEnv, node: FormNode, o) =>
      d.panels().openNode(env, node.label, [{ ...node, present: "inline" }], o?.run ? (e) => void e.run(o.entered ?? {}) : undefined),
    show: (env, node, result) =>
      d.panels().openNode(env, node.label, [{ t: "show", value: result, schema: node.me!.output, display: node.result, f: node.f, at: node.at }]),
    async save(file) {
      if (file.target && d.revision) {
        try {
          if (await d.revision(file.target, file.data)) return;
        } catch (e) {
          void vscode.window.showWarningMessage(e instanceof Error ? e.message : String(e));
        }
      }
      const uri = await vscode.window.showSaveDialog({ defaultUri: vscode.Uri.file(file.name) });
      if (uri) await vscode.workspace.fs.writeFile(uri, file.data);
    },
    external(url) {
      const safe = safeUrl(url);
      if (safe) void vscode.env.openExternal(vscode.Uri.parse(safe));
    },
    copy: (text) => void vscode.env.clipboard.writeText(text),
  };
}
