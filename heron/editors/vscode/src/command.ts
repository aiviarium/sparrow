// Finding the command the extension runs: a path as it is, or a name on PATH.
import { accessSync, constants, statSync } from "node:fs";
import { delimiter, isAbsolute, join } from "node:path";

function executable(p: string): boolean {
  try {
    if (!statSync(p).isFile()) return false;
    accessSync(p, process.platform === "win32" ? constants.F_OK : constants.X_OK);
    return true;
  } catch {
    return false;
  }
}

/**
 * Resolves a command to the file it starts: a path as it is, a bare name
 * on PATH (with PATHEXT's extensions on Windows), or undefined.
 */
export function resolveCommand(cmd: string, env: NodeJS.ProcessEnv = process.env, cwd = process.cwd()): string | undefined {
  if (isAbsolute(cmd) || cmd.includes("/") || cmd.includes("\\")) {
    const p = isAbsolute(cmd) ? cmd : join(cwd, cmd);
    return executable(p) ? p : undefined;
  }
  const exts = process.platform === "win32" ? (env.PATHEXT ?? ".EXE;.CMD;.BAT").split(";").concat([""]) : [""];
  for (const dir of (env.PATH ?? "").split(delimiter)) {
    if (!dir) continue;
    for (const ext of exts) {
      const p = join(dir, cmd + ext);
      if (executable(p)) return p;
    }
  }
  return undefined;
}
