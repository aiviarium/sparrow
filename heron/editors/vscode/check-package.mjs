// Checks that the .vsix keeps every file the extension loads
// (sparrow.heron.tools.vscode.package.package_complete): the files the manifest
// names and those the build leaves in dist/, each against what `vsce ls` says
// the package holds. Run it after build.mjs.
import { execFileSync } from "node:child_process";
import { readdirSync, readFileSync } from "node:fs";
import { dirname, join, normalize, relative } from "node:path";
import { fileURLToPath } from "node:url";

const here = dirname(fileURLToPath(import.meta.url));
const manifest = JSON.parse(readFileSync(join(here, "package.json"), "utf8"));

// A file the manifest names: the value of a key that holds one, unless it is a codicon ($(name)) or a URL.
const fileKeys = new Set(["icon", "main", "browser", "path", "configuration", "light", "dark"]);
const named = new Map();
const walk = (v, key, at) => {
  if (typeof v === "string") {
    if (fileKeys.has(key) && !/^(\$\(|\w+:)/.test(v)) named.set(normalize(v), at);
  } else if (v && typeof v === "object") {
    for (const [k, w] of Object.entries(v)) walk(w, Array.isArray(v) ? key : k, `${at}.${k}`);
  }
};
walk(manifest, "", "package.json");

// Every file the build leaves in dist/ is one the extension loads: the bundles, and the webview's script, stylesheet and font.
for (const f of readdirSync(join(here, "dist"), { recursive: true, withFileTypes: true }).filter((e) => e.isFile()))
  named.set(relative(here, join(f.parentPath, f.name)), "the build");

const packed = new Set(
  execFileSync("npx", ["--no-install", "vsce", "ls", "--no-dependencies"], { cwd: here, encoding: "utf8" })
    .split("\n")
    .filter(Boolean)
    .map(normalize),
);
const missing = [...named].filter(([f]) => !packed.has(f));
for (const [f, at] of missing) console.error(`${f} is missing from the .vsix, named by ${at}: add it to .vscodeignore`);
if (missing.length) process.exit(1);
console.log(`the .vsix keeps the ${named.size} files the extension names`);
