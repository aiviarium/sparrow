// The extension's parts that need no VS Code: its manifest, its language
// configuration, its grammars, the commands it runs and the preview's page.
import { test } from "node:test";
import assert from "node:assert/strict";
import { chmodSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { resolveCommand } from "../../src/command";
import { cliCommands, generateArgs, generateTargets, heronCommand, nonce, notFoundMessage, previewPage, previewPolicy } from "../../src/core";
import { carriedFailedMessage, fromServer, mounts, serverArgs, toServer } from "../../src/lsp";

const root = join(__dirname, "../..");
const manifest = JSON.parse(readFileSync(join(root, "package.json"), "utf8"));

test("languages: sparrow for .spar and sparrow-md for .spar.md, each with its grammar", () => {
  const langs = Object.fromEntries(manifest.contributes.languages.map((l: any) => [l.id, l]));
  assert.deepEqual(langs.sparrow.extensions, [".spar"]);
  assert.deepEqual(langs["sparrow-md"].extensions, [".spar.md"]);
  const grammars = Object.fromEntries(manifest.contributes.grammars.map((g: any) => [g.language, g]));
  assert.equal(grammars.sparrow.scopeName, "source.sparrow");
  assert.equal(grammars["sparrow-md"].scopeName, "text.sparrow.markdown");
  assert.deepEqual(grammars["sparrow-md"].embeddedLanguages, { "meta.embedded.block.sparrow": "sparrow" });
});

test("grammars: the extension's are the published ones, as the generator writes them", () => {
  for (const name of ["sparrow.tmLanguage.json", "sparrow-md.tmLanguage.json"]) {
    const built = readFileSync(join(root, "syntaxes", name), "utf8");
    const published = readFileSync(join(root, "../../grammar/textmate", name), "utf8");
    assert.equal(built, published, `${name} differs from grammar/textmate`);
  }
  const md = readFileSync(join(root, "syntaxes/sparrow-md.tmLanguage.json"), "utf8");
  assert.match(md, /"contentName": "meta\.embedded\.block\.sparrow"/);
});

test("a macro's template file, name.macro.spar, is sparrow, and its inserts where a value stands are scoped as inserts", () => {
  const langs = manifest.contributes.languages.filter((l: any) => l.extensions.some((e: string) => "kinds.macro.spar".endsWith(e)));
  assert.deepEqual(langs.map((l: any) => l.id), ["sparrow"]);
  const g = JSON.parse(readFileSync(join(root, "syntaxes/sparrow.tmLanguage.json"), "utf8"));
  const insert = g.repository.structure.patterns.find((p: any) => p.name === "variable.other.insert.sparrow");
  assert.ok(insert && new RegExp(insert.match).test("rule($author)"));
});

test("language configuration: comments, brackets, auto-closing, folding and words", () => {
  const conf = JSON.parse(readFileSync(join(root, "language-configuration.json"), "utf8"));
  for (const l of manifest.contributes.languages) assert.equal(l.configuration, "./language-configuration.json");
  assert.equal(conf.comments.lineComment, "//");
  assert.deepEqual(conf.brackets, [["{{", "}}"], ["{", "}"], ["[", "]"], ["(", ")"]]);
  const closing = Object.fromEntries(conf.autoClosingPairs.map((p: any) => [p.open, p]));
  for (const o of ["{", "[", "("]) assert.ok(closing[o], o);
  for (const o of ['"', "`"]) assert.deepEqual(closing[o].notIn, ["string", "comment"]);
  assert.equal(conf.folding.offSide, true);
  assert.equal(conf.wordPattern, "[A-Za-z_][A-Za-z0-9_]*");
});

test("bundles: one for the desktop and one for the browser, and no publish step", () => {
  assert.equal(manifest.main, "./dist/extension.js");
  assert.equal(manifest.browser, "./dist/web.js");
  for (const [name, script] of Object.entries<string>(manifest.scripts)) {
    assert.doesNotMatch(script, /vsce publish|ovsx publish/, name);
  }
  const ids = manifest.contributes.commands.filter((c: any) => c.category === "Heron").map((c: any) => `${c.category}: ${c.title}`);
  assert.deepEqual(ids, ["Heron: Check", "Heron: Lint", "Heron: Generate Docs", "Heron: Generate…", "Heron: Open Preview to the Side", "Heron: Restart Language Server"]);
});

test("the heron binary: heron.path, or heron on PATH, run as heron lsp --stdio when heron.path is set, and for the commands", () => {
  assert.equal(heronCommand(undefined), "heron");
  assert.equal(heronCommand("  "), "heron");
  assert.equal(heronCommand("/opt/heron/bin/heron"), "/opt/heron/bin/heron");
  assert.deepEqual(serverArgs, ["lsp", "--stdio"]);
  const dir = mkdtempSync(join(tmpdir(), "heron-path-"));
  const bin = join(dir, "heron");
  writeFileSync(bin, "#!/bin/sh\n");
  chmodSync(bin, 0o755);
  assert.equal(resolveCommand("heron", { PATH: `/nowhere:${dir}` }), bin);
  assert.equal(resolveCommand(bin, { PATH: "" }), bin);
});

test("the carried server: carried in the package, with the WASI host it runs on as a dependency", () => {
  assert.deepEqual(manifest.extensionDependencies, ["ms-vscode.wasm-wasi-core"]);
  const ignore = readFileSync(join(root, ".vscodeignore"), "utf8").split("\n");
  assert.ok(ignore.includes("!dist/heron-lsp.wasm"), "the .vsix keeps the server's module");
  assert.match(carriedFailedMessage("no host"), /carries: no host/);
});

test("the carried server sees the workspace: folders mount in its file system and addresses map both ways", () => {
  const one = [{ uri: "file:///home/ann/tree", name: "tree" }];
  assert.deepEqual(mounts(one), [{ path: "/workspace", uri: "file:///home/ann/tree" }]);
  assert.equal(toServer("file:///home/ann/tree/sub/a.spar", one), "file:///workspace/sub/a.spar");
  assert.equal(toServer("file:///home/ann/tree", one), "file:///workspace");
  assert.equal(fromServer("file:///workspace/sub/a.spar", one), "file:///home/ann/tree/sub/a.spar");
  // Not in a folder, or only alike in its name: left as it is.
  assert.equal(toServer("file:///home/ann/tree2/a.spar", one), "file:///home/ann/tree2/a.spar");
  assert.equal(toServer("untitled:Untitled-1", one), "untitled:Untitled-1");
  assert.equal(fromServer("heron:/std/sparrow@3/index.spar", one), "heron:/std/sparrow@3/index.spar");

  // A virtual workspace, as VS Code for the Web gives, and one folder's root with a trailing slash.
  const virtual = [{ uri: "vscode-vfs://github/org/repo", name: "repo" }];
  assert.equal(toServer("vscode-vfs://github/org/repo/index.spar", virtual), "file:///workspace/index.spar");
  assert.equal(fromServer("file:///workspace/index.spar", virtual), "vscode-vfs://github/org/repo/index.spar");
  const root = [{ uri: "vscode-test-web://mount/", name: "mount" }];
  assert.equal(toServer("vscode-test-web://mount/index.spar", root), "file:///workspace/index.spar");
  assert.equal(fromServer("file:///workspace/index.spar", root), "vscode-test-web://mount/index.spar");

  // Several folders mount under their names, as the host does.
  const many = [
    { uri: "file:///a/one", name: "one" },
    { uri: "file:///b/two words", name: "two words" },
  ];
  assert.equal(toServer("file:///a/one/x.spar", many), "file:///workspaces/one/x.spar");
  assert.equal(toServer("file:///b/two words/x.spar", many), "file:///workspaces/two%20words/x.spar");
  assert.equal(fromServer("file:///workspaces/two%20words/x.spar", many), "file:///b/two words/x.spar");
});

test("no server: a message that names the command and the heron.path setting", () => {
  assert.equal(resolveCommand("heron", { PATH: "/nowhere" }), undefined);
  assert.equal(resolveCommand("/nowhere/heron", {}), undefined);
  const m = notFoundMessage("heron");
  assert.match(m, /`heron lsp`/);
  assert.match(m, /heron\.path/);
});

test("commands: check, lint, generate docs, and generate with the targets picked", () => {
  assert.deepEqual(cliCommands["heron.check"].args, ["check"]);
  assert.deepEqual(cliCommands["heron.lint"].args, ["lint"]);
  assert.deepEqual(cliCommands["heron.generateDocs"].args, ["generate", "docs"]);
  assert.deepEqual(generateArgs(["ts", "proto"]), ["generate", "ts", "proto"]);
  assert.deepEqual(generateArgs([]), ["generate"]);
  assert.deepEqual(generateTargets, ["ts", "docs", "agents", "proto", "openrpc", "sparrow"]);
});

test("a nonce is 32 characters of base64url, made afresh", () => {
  assert.match(nonce(), /^[A-Za-z0-9_-]{32}$/);
  assert.notEqual(nonce(), nonce());
});

test("the preview's policy: nothing by default, style and script by nonce, no network", () => {
  const csp = previewPolicy("abc", "vscode-resource:");
  assert.match(csp, /^default-src 'none';/);
  assert.match(csp, /style-src 'nonce-abc'(;|$)/);
  assert.match(csp, /script-src 'nonce-abc'(;|$)/);
  assert.match(csp, /img-src vscode-resource: data:/);
  assert.doesNotMatch(csp, /unsafe-inline|unsafe-eval|https?:|connect-src/);
  const page = previewPage("abc", "vscode-resource:", "a { color: red } </style><script>x()</script>");
  assert.equal(page.match(/<\/style>/g)?.length, 1, "the stylesheet ends where the page ends it");
  assert.equal(page.match(/<script nonce=/g)?.length, 1, "one script");
  assert.match(page, /<script nonce="abc">/);
  assert.match(page, /<style nonce="abc">/);
  assert.doesNotMatch(page, /<\/style><script>x\(\)/, "the stylesheet can't close its element");
  assert.match(page, /closest\("a"\)\) e\.preventDefault\(\)/, "links are inert");
});

test("icon: Heron's icon, a 128 px PNG the manifest names", () => {
  assert.equal(manifest.icon, "images/icon.png");
  const png = readFileSync(join(root, manifest.icon));
  assert.equal(png.subarray(1, 4).toString(), "PNG");
  assert.equal(png.readUInt32BE(16), 128, "width");
  assert.equal(png.readUInt32BE(20), 128, "height");
});
