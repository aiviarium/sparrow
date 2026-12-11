// VS Code's own dialogs and editors for what a command asks (sparrow.heron.tools.vscode.hub_native_dialogs).
import * as vscode from "vscode";
import { safeUrl, type FormNode } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { CommandEnv, Host, Target } from "./commands";
import type { Panels } from "./panels";

export interface HostDeps {
  panels: () => Panels;
  open(to: Target): Promise<void>;
  signIn(hub: string): Promise<unknown>;
}

export function vscodeHost(d: HostDeps): Host {
  return {
    async confirm(question, label) {
      return (await vscode.window.showWarningMessage(question, { modal: true }, label)) === label;
    },
    input: (o) => Promise.resolve(vscode.window.showInputBox({ title: o.title, prompt: o.prompt, value: o.value, password: o.secret, ignoreFocusOut: true })),
    async pick(o) {
      const p = await vscode.window.showQuickPick(
        o.items.map((i) => ({ label: i.label, description: i.description, value: i.value })),
        { title: o.title, matchOnDescription: true },
      );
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
    open: (to) => d.open(to),
    form: (env: CommandEnv, node: FormNode, o) =>
      d.panels().openNode(env, node.label, [node], o?.run ? (e) => void e.run(o.entered ?? {}) : undefined),
    show: (env, node, result) =>
      d.panels().openNode(env, node.label, [{ t: "show", value: result, schema: node.me.output, display: node.result, f: node.f, at: node.at }]),
    async save(file) {
      const uri = await vscode.window.showSaveDialog({ defaultUri: vscode.Uri.file(file.name) });
      if (uri) await vscode.workspace.fs.writeFile(uri, file.data);
    },
    external(url) {
      const safe = safeUrl(url);
      if (safe) void vscode.env.openExternal(vscode.Uri.parse(safe));
    },
  };
}
