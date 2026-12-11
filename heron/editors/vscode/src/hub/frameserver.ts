// Where the frames of embeds load from (sparrow.heron.tools.vscode.hub_embeds). VS Code serves a
// webview's files to the webview alone, never to a frame inside it, so the
// extension serves the web assets it kept on a loopback port of its own: only
// those the person approved, each checked again as it is sent, and each in a
// sandbox of its own whoever opens it.
import { readFile } from "node:fs/promises";
import { createServer, type IncomingMessage, type Server, type ServerResponse } from "node:http";
import type { AddressInfo } from "node:net";
import { matches } from "../../../../../go/cmd/sparrow/shell/code.js";
import type { CodeEntry } from "../../../../../go/cmd/sparrow/shell/view.js";

export class FrameServer {
  private server?: Server;
  private listening?: Promise<string>;
  private assets = new Map<string, { entry: CodeEntry; path: string }>();

  /** The origin the frames load from; the server starts the first time it's asked for. */
  origin(): Promise<string> {
    this.listening ??= new Promise<string>((ok, no) => {
      const s = (this.server = createServer((req, res) => void this.answer(req, res)));
      s.once("error", no);
      s.listen(0, "127.0.0.1", () => ok(`http://127.0.0.1:${(s.address() as AddressInfo).port}`));
    }).catch((e) => {
      this.listening = undefined;
      throw e;
    });
    return this.listening;
  }

  /** Serves the kept file of a web asset, and says where. */
  async serve(path: string, entry: CodeEntry): Promise<string> {
    this.assets.set(entry.hash, { entry, path });
    return `${await this.origin()}/${entry.hash}.html`;
  }

  private async answer(req: IncomingMessage, res: ServerResponse) {
    const hash = /^\/([A-Za-z0-9_-]{44})\.html$/.exec(req.url ?? "")?.[1];
    const asset = hash && (req.method === "GET" || req.method === "HEAD") && req.headers.host === `127.0.0.1:${(this.server?.address() as AddressInfo).port}` ? this.assets.get(hash) : undefined;
    const bytes = asset && (await readFile(asset.path).catch(() => undefined));
    if (!asset || !bytes || !(await matches(asset.entry, bytes))) return void res.writeHead(404).end();
    res.writeHead(200, {
      "Content-Type": "text/html; charset=utf-8",
      "Content-Security-Policy": "sandbox allow-scripts allow-forms allow-popups allow-modals",
      "X-Content-Type-Options": "nosniff",
      "Cache-Control": "no-store",
    });
    res.end(req.method === "HEAD" ? undefined : bytes);
  }

  dispose() {
    this.server?.close();
    this.server?.closeAllConnections();
    this.assets.clear();
  }
}
