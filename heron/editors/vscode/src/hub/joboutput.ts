// The editor's presentation of a log read. No job input goes into the
// channel name and no VS Code cancellation can reach the work.
import * as vscode from "vscode";
import type { Entry, Progress } from "../../../../../go/cmd/sparrow/shell/view.js";
import { tailText, type ShowLog } from "./watches";

export function jobOutput(ctx: vscode.ExtensionContext, finished: (hub: string, facet: string) => void): ShowLog {
  let next = 0;
  const open = new Set<{ label: string; description: string; channel: vscode.OutputChannel }>();
  const context = () => void vscode.commands.executeCommand("setContext", "sparrow.hasJobOutput", open.size > 0);
  ctx.subscriptions.push(vscode.commands.registerCommand("sparrow.showJobOutput", async () => {
    const choices = [...open];
    const choice = choices.length <= 1 ? choices[0] : await vscode.window.showQuickPick(choices, { title: "Show Job Output" });
    if (choice && open.has(choice)) choice.channel.show(true);
  }));
  return (hub, facet, title) => {
    const label = `${title || facet} #${++next}`;
    const channel = vscode.window.createOutputChannel("Sparrow · " + label);
    const item = { label, description: hub, channel };
    open.add(item);
    context();
    let report: vscode.Progress<{ message?: string }> | undefined;
    let end!: () => void;
    const completion = new Promise<void>((done) => { end = done; });
    void vscode.window.withProgress({ location: vscode.ProgressLocation.Window, title: label }, (p) => {
      report = p;
      return completion;
    });

    let tail: Entry[] = [];
    let timer: ReturnType<typeof setTimeout> | undefined;
    const flush = () => {
      clearTimeout(timer);
      timer = undefined;
      channel.replace(tailText(tail));
    };
    return {
      update(entries: Entry[], progress?: Progress) {
        if (tail !== entries) {
          tail = entries;
          timer ??= setTimeout(flush, 150);
        }
        if (progress) {
          const { done, total, note } = progress;
          const count = done === undefined ? "" : total === undefined ? String(done) : `${done}/${total}`;
          report?.report({ message: [count, note?.slice(0, 160)].filter(Boolean).join(" · ") });
        }
      },
      end() {
        if (timer) flush();
        end();
        finished(hub, facet);
      },
      dispose() {
        clearTimeout(timer);
        end();
        open.delete(item);
        context();
        channel.dispose();
      },
    };
  };
}
