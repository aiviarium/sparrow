// Runs the end-to-end suite in a real VS Code, downloaded by
// @vscode/test-electron (or the one VSCODE_EXECUTABLE names), on a copy of
// test/fixture/tree, with the language server the extension carries: no heron
// binary is on PATH or named by heron.path. The WASI host the server runs on,
// the extension ms-vscode.wasm-wasi-core that the manifest depends on, is
// installed first, from the marketplace. HERON_BIN names a heron binary for the
// one test of the heron.path override.
import { downloadAndUnzipVSCode, resolveCliArgsFromVSCodeExecutablePath, runTests } from "@vscode/test-electron";
import { execFileSync } from "node:child_process";
import { cpSync, mkdirSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";
import { filesDoc, filesHub } from "../fileshub";
import { projectsAnswer, projectsDoc, projectsNavigation, projectsStore } from "../projects";

function hasVale(): boolean {
  try {
    execFileSync("vale", ["--version"], { stdio: "ignore" });
    return true;
  } catch {
    return false;
  }
}

/**
 * A window that opens straight onto a facet's files, with nothing of the hub but the setting that names it: a hub of
 * this process that keeps a project's files, and a VS Code of its own opened onto a workspace of the place or onto a folder.
 */
async function cold(root: string, kind: "workspace" | "folder", vscodeExecutablePath: string, launchArgs: string[]) {
  const openapi = projectsDoc();
  openapi.tags.push(...filesDoc("acme.projects.files").tags);
  const nav = projectsNavigation();
  const roots = [{ facet: "acme.projects.files", path: "/src", label: "Source" }, { facet: "acme.projects.files", path: "/docs", label: "Docs" }];
  nav.nodes.find((n: { id: string }) => n.id === "projects").files = roots.map(({ facet, path, label }) => ({
    facet: { value: { text: facet } }, path: { value: { text: path } }, label,
  }));
  const answer = projectsAnswer(projectsStore(), () => nav);
  let hub: Awaited<ReturnType<typeof filesHub>> | undefined;
  hub = await filesHub(
    "acme.projects.files",
    { "/README.md": "# Alpha\n", "/src/main.go": "package main\n", "/src/util/x.go": "package util\n", "/docs/guide.md": "Guide\n" },
    {
      openapi,
      call: (r) => {
        const o = JSON.parse(r.body || "{}") as { path: string; text: string };
        if (r.path === "/e2e/put") hub!.served.files.put(o.path, o.text);
        else if (r.path === "/e2e/delete") hub!.served.files.delete(o.path, true);
        else return answer(r);
        return {};
      },
    },
  );
  const dir = mkdtempSync(join(tmpdir(), `heron-vscode-${kind}-`));
  mkdirSync(join(dir, "user", "User"), { recursive: true });
  writeFileSync(join(dir, "user", "User", "settings.json"), JSON.stringify({ "sparrow.hubs": [hub.url], "workbench.startupEditor": "none" }, null, 2));
  const args = [...launchArgs, `--user-data-dir=${join(dir, "user")}`];
  // Open the file that picking Alpha actually produced, on a fresh extension host.
  const selected = join(dir, "selected");
  const start = (stage: string, ...target: string[]) => runTests({
    vscodeExecutablePath,
    extensionDevelopmentPath: root,
    extensionTestsPath: join(__dirname, "suite.js"),
    extensionTestsEnv: { HERON_E2E: "1", SPARROW_E2E_COLD: stage, SPARROW_E2E_HUB: hub.url, SPARROW_E2E_SELECTED: selected },
    launchArgs: [...args, ...target],
  });
  try {
    if (kind === "folder") await start(kind, "--folder-uri", `sparrow://${new URL(hub.url).host}/acme.projects.files`);
    else {
      await start("empty");
      await start(kind, readFileSync(selected, "utf8"));
    }
  } finally {
    await hub.close();
  }
}

async function main() {
  const root = resolve(__dirname, "../..");
  const tree = mkdtempSync(join(tmpdir(), "heron-vscode-"));
  cpSync(join(root, "test/fixture/tree"), tree, { recursive: true });
  const env: Record<string, string> = { HERON_E2E: "1", HERON_E2E_VALE: hasVale() ? "1" : "", HERON_E2E_BIN: process.env.HERON_BIN ? resolve(process.env.HERON_BIN) : "" };
  const version = process.env.VSCODE_VERSION ?? "1.91.1";
  const vscodeExecutablePath = process.env.VSCODE_EXECUTABLE ?? (await downloadAndUnzipVSCode(version));
  // The editor's own folders, in the package's .vscode-test: the extensions the run installs stay for the next one, and no other extension is there.
  const profile = ["--user-data-dir", join(root, ".vscode-test/user-data"), "--extensions-dir", join(root, ".vscode-test/extensions")];
  const [cli, ...cliArgs] = resolveCliArgsFromVSCodeExecutablePath(vscodeExecutablePath);
  execFileSync(cli, [...cliArgs, ...profile, "--install-extension", "ms-vscode.wasm-wasi-core"], { stdio: "inherit" });
  await runTests({
    vscodeExecutablePath,
    extensionDevelopmentPath: root,
    extensionTestsPath: join(__dirname, "suite.js"),
    extensionTestsEnv: env,
    launchArgs: [tree, ...profile, "--disable-workspace-trust", "--skip-welcome", "--skip-release-notes", "--disable-gpu"],
  });
  // The windows of a facet's files have the editor's extensions (the WASI host the manifest depends on) and a user's folder of their own.
  const window = ["--extensions-dir", profile[3], "--disable-workspace-trust", "--skip-welcome", "--skip-release-notes", "--disable-gpu"];
  await cold(root, "workspace", vscodeExecutablePath, window);
  await cold(root, "folder", vscodeExecutablePath, window);
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
