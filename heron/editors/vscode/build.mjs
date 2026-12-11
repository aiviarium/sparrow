// Builds the extension: the TextMate grammars copied from
// grammar/textmate, where internal/tools/textmate publishes them, the
// language server as WebAssembly, dist/heron-lsp.wasm (it needs Go), and the
// esbuild bundles: dist/extension.js for the desktop, dist/web.js for the
// browser, and the script, stylesheet and codicon font of a view's webview,
// dist/webview.js, dist/webview.css and dist/codicon.ttf. With --tests it
// also bundles the tests into out/.
import { build } from "esbuild";
import { execFileSync } from "node:child_process";
import { copyFileSync, mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const grammars = join(here, "../../grammar/textmate");

mkdirSync(join(here, "syntaxes"), { recursive: true });
for (const name of ["sparrow.tmLanguage.json", "sparrow-md.tmLanguage.json"]) {
  copyFileSync(join(grammars, name), join(here, "syntaxes", name));
}

// The webview wears VS Code's theme and its codicons: the stylesheet is the codicons' and the view's own.
const codicons = join(here, "../../../node_modules/@vscode/codicons/dist");
mkdirSync(join(here, "dist"), { recursive: true });
copyFileSync(join(codicons, "codicon.ttf"), join(here, "dist/codicon.ttf"));
writeFileSync(join(here, "dist/webview.css"), readFileSync(join(codicons, "codicon.css"), "utf8") + readFileSync(join(here, "src/webview/view.css"), "utf8"));

// The language server the extension carries: `heron lsp` for the WASI host, from the Heron command that serves it alone.
try {
  execFileSync("go", ["build", "-trimpath", "-ldflags=-s -w", "-o", join(here, "dist/heron-lsp.wasm"), "./cmd/heron-lsp"], {
    cwd: join(here, "../.."),
    env: { ...process.env, GOOS: "wasip1", GOARCH: "wasm" },
    stdio: "inherit",
  });
} catch (e) {
  throw new Error(`building the language server needs Go (https://go.dev/dl/): ${e.message}`);
}

const common = { bundle: true, sourcemap: false, logLevel: "warning", target: "es2022" };
await build({
  ...common,
  entryPoints: [join(here, "src/extension.ts")],
  outfile: join(here, "dist/extension.js"),
  platform: "node",
  format: "cjs",
  external: ["vscode"],
  minify: true,
});
await build({
  ...common,
  entryPoints: [join(here, "src/web.ts")],
  outfile: join(here, "dist/web.js"),
  platform: "browser",
  format: "cjs",
  external: ["vscode"],
  minify: true,
});

await build({
  ...common,
  entryPoints: [join(here, "src/webview/main.ts")],
  outfile: join(here, "dist/webview.js"),
  platform: "browser",
  format: "iife",
  minify: true,
});

if (process.argv.includes("--tests")) {
  rmSync(join(here, "out"), { recursive: true, force: true });
  const unit = readdirSync(join(here, "test/unit")).filter((f) => f.endsWith(".test.ts"));
  await build({
    ...common,
    entryPoints: unit.map((f) => join(here, "test/unit", f)),
    outdir: join(here, "out/unit"),
    outExtension: { ".js": ".cjs" },
    platform: "node",
    format: "cjs",
  });
  await build({
    ...common,
    entryPoints: [join(here, "test/e2e/run.ts"), join(here, "test/e2e/suite.ts")],
    outdir: join(here, "out/e2e"),
    platform: "node",
    format: "cjs",
    external: ["vscode", "@vscode/test-electron"],
  });
  await build({
    ...common,
    entryPoints: [join(here, "test/web/suite.ts")],
    outdir: join(here, "out/web"),
    platform: "browser",
    format: "cjs",
    external: ["vscode"],
  });
}
