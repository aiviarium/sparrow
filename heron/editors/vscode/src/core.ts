// What the extension decides without VS Code, in the desktop and the browser:
// the arguments of each `heron` command, and the preview's page and policy.

/** The built-in generation targets `heron generate` lists. */
export const generateTargets = ["ts", "docs", "agents", "proto", "openrpc", "sparrow"];

/** The `heron` arguments of each command the extension runs in a task. */
export const cliCommands: Record<string, { title: string; args: string[] }> = {
  "heron.check": { title: "check", args: ["check"] },
  "heron.lint": { title: "lint", args: ["lint"] },
  "heron.generateDocs": { title: "generate docs", args: ["generate", "docs"] },
};

/** The arguments of Generate… with the targets picked; none runs them all. */
export function generateArgs(picked: string[]): string[] {
  return ["generate", ...picked];
}

/** The command the extension runs for its tasks, and for the language server when heron.path is set: the heron.path setting, or heron. */
export function heronCommand(setting: string | undefined): string {
  const s = (setting ?? "").trim();
  return s === "" ? "heron" : s;
}

/** The message shown when the command can't be started. */
export function notFoundMessage(cmd: string): string {
  return `Heron: can't start \`${cmd} lsp\`: no such command. Install heron, or set heron.path to the heron binary.`;
}

/** A nonce for one webview: 32 random characters. */
export function nonce(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(24));
  return btoa(String.fromCharCode(...bytes)).replace(/\+/g, "-").replace(/\//g, "_");
}

/**
 * A webview's content security policy: nothing by default, its style and its
 * one script only by the nonce, images and fonts only from the extension's
 * own files and the sources listed, and no network.
 */
export function webviewPolicy(n: string, cspSource: string, images: string[] = [], fonts: string[] = []): string {
  return [
    "default-src 'none'",
    `style-src 'nonce-${n}'`,
    `script-src 'nonce-${n}'`,
    `img-src ${[cspSource, ...images].join(" ")}`,
    `font-src ${[cspSource, ...fonts].join(" ")}`,
  ].join("; ");
}

/** The preview's content security policy: the webview's, with images and fonts from data: URLs too. */
export const previewPolicy = (n: string, cspSource: string): string => webviewPolicy(n, cspSource, ["data:"], ["data:"]);

/** The preview's script: it shows each page it's sent, keeps the last page under an error, and leaves links inert. */
const previewScript = `
const host = acquireVsCodeApi();
const page = document.getElementById("page");
const error = document.getElementById("error");
const theme = () => {
  const dark = document.body.classList.contains("vscode-dark") || document.body.classList.contains("vscode-high-contrast");
  document.documentElement.dataset.theme = dark ? "dark" : "light";
};
theme();
new MutationObserver(theme).observe(document.body, { attributes: true, attributeFilter: ["class"] });
document.addEventListener("click", (e) => {
  if (e.target instanceof Element && e.target.closest("a")) e.preventDefault();
});
window.addEventListener("message", (e) => {
  const m = e.data;
  if (m.error) {
    error.textContent = m.error;
    error.hidden = false;
    return;
  }
  error.hidden = true;
  page.innerHTML = m.html;
});
host.postMessage({ ready: true });
`;

/** The preview's page, its stylesheet and script under the nonce. */
export function previewPage(n: string, cspSource: string, styles: string): string {
  // A stylesheet can't end the style element it's in.
  const css = styles.replace(/<\/style/gi, "<\\/style");
  return `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta http-equiv="Content-Security-Policy" content="${previewPolicy(n, cspSource)}">
<meta name="viewport" content="width=device-width, initial-scale=1">
<style nonce="${n}">${css}
body { padding: 0 16px 24px; }
#error { color: var(--h-status-error, #e5484d); border: 1px solid currentColor; border-radius: 6px; padding: 8px 12px; margin: 12px 0; white-space: pre-wrap; }
</style>
</head>
<body>
<div id="error" role="alert" hidden></div>
<main id="page"></main>
<script nonce="${n}">${previewScript}</script>
</body>
</html>`;
}
