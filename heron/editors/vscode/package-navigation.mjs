// Package an ordinary extension from a snapshot of a hub's public declarations.
// Only the native manifests and icon files are generated. Calls, bindings,
// availability and rows always come from the connected hub at runtime.
import { execFileSync } from "node:child_process";
import { cpSync, mkdtempSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { fileURLToPath } from "node:url";
import { nativeNavigation } from "./navigation-manifest.mjs";

const source = fileURLToPath(new URL(".", import.meta.url));
const json = (file) => JSON.parse(readFileSync(file, "utf8"));

function main([api, nodes, output, flag, panel]) {
  if (!output || (flag && (flag !== "--panel" || !panel))) {
    throw new Error("Usage: node package-navigation.mjs openapi.json navigation.json output.vsix|--list [--panel facet:node]");
  }
  const manifest = json(join(source, "package.json"));
  const { icons, bindings } = nativeNavigation(manifest, json(api), json(nodes), panel);
  console.log(JSON.stringify(bindings, null, 2));
  if (output === "--list") return;
  const stage = mkdtempSync(join(tmpdir(), "heron-vsix-"));
  try {
    for (const path of ["README.md", "LICENSE", "language-configuration.json", "dist", "images", "syntaxes"])
      cpSync(join(source, path), join(stage, path), { recursive: true });
    cpSync(join(source, "../../../THIRD_PARTY_NOTICES.md"), join(stage, "THIRD_PARTY_NOTICES.md"));
    writeFileSync(join(stage, "package.json"), JSON.stringify(manifest, null, 2));
    for (const [file, svg] of icons) writeFileSync(join(stage, file), svg);
    const ignore = readFileSync(join(source, ".vscodeignore"), "utf8");
    writeFileSync(join(stage, ".vscodeignore"), ignore + "\n!images/sparrow-*.svg\n!THIRD_PARTY_NOTICES.md\n");
    execFileSync(join(source, "../../../node_modules/.bin/vsce"), ["package", "--no-dependencies", "--out", resolve(output)], { cwd: stage, stdio: "inherit" });
  } finally {
    rmSync(stage, { recursive: true, force: true });
  }
}

main(process.argv.slice(2));
