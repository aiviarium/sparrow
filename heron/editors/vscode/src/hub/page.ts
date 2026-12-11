// The page of a view's webview: one document, whose style and script run only
// under its own nonce (sparrow.heron.tools.vscode.hub_webview_csp). The script draws what the
// host sends; the style wears VS Code's theme and its codicons.
import { webviewPolicy } from "../core";

export interface Assets {
  /** The webview's `cspSource`. */
  cspSource: string;
  /** The webview address of the script. */
  script: string;
  /** The webview address of the codicon font. */
  font: string;
  /** The origin the frames of embeds load from. */
  frames: string;
  /** The stylesheet: codicons and the page's own, with the codicon font by its name. */
  css: string;
}

/** The webview's content security policy: images from the extension's files, data: and blobs the host hands it, frames from the origin that serves the extension's storage of approved code, and no network. */
export const viewPolicy = (n: string, cspSource: string, frames: string): string => `${webviewPolicy(n, cspSource, ["data:", "blob:"])}; frame-src ${frames}`;

const escape = (s: string) => s.replace(/[&<>"]/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;" })[c]!);

export function viewPage(n: string, a: Assets, title: string): string {
  // The codicon stylesheet names its font by a path next to it; the webview gets it by its own address. A stylesheet can't end its element.
  const css = a.css.replace(/url\("\.\/codicon\.ttf[^"]*"\)/, `url("${a.font}")`).replace(/<\/style/gi, "<\\/style");
  return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="${viewPolicy(n, a.cspSource, a.frames)}">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>${escape(title)}</title>
<style nonce="${n}">${css}</style>
</head>
<body>
<main id="page"></main>
<script nonce="${n}" src="${a.script}"></script>
</body>
</html>`;
}
