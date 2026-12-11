// Runs the end-to-end suite in a real VS Code, downloaded by
// @vscode/test-electron (or the one VSCODE_EXECUTABLE names), on a copy of
// test/fixture/tree, with the language server the extension carries: no heron
// binary is on PATH or named by heron.path. The WASI host the server runs on,
// the extension ms-vscode.wasm-wasi-core that the manifest depends on, is
// installed first, from the marketplace. HERON_BIN names a heron binary for the
// one test of the heron.path override.
import { downloadAndUnzipVSCode, resolveCliArgsFromVSCodeExecutablePath, runTests } from "@vscode/test-electron";
import { execFileSync } from "node:child_process";
import { cpSync, mkdtempSync } from "node:fs";
import { tmpdir } from "node:os";
import { join, resolve } from "node:path";

function hasVale(): boolean {
  try {
    execFileSync("vale", ["--version"], { stdio: "ignore" });
    return true;
  } catch {
    return false;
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
}

main().catch((e) => {
  console.error(e);
  process.exit(1);
});
