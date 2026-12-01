// npm run dev: the Electron app on a live web client. The packages in packages/ compile in watch mode and are
// assembled into build/web (never the committed go/webclient/dist), the sidecar serves that directory with
// -web-dir, and the window reloads when it changes. Go changes still need a restart.
//
//   npm run dev [-- --recovery | --hub=<url> | sparrow://...]
import { spawn, execFileSync } from 'node:child_process';
import { createRequire } from 'node:module';
import { existsSync, watch } from 'node:fs';
import path from 'node:path';
import { fileURLToPath } from 'node:url';

const here = path.dirname(path.dirname(fileURLToPath(import.meta.url)));
const repo = path.dirname(here);
const webDir = path.join(here, 'build', 'web');
const require = createRequire(import.meta.url);
const children = new Set();

if (!existsSync(path.join(repo, 'node_modules', '@aiviarium', 'sparrow-ui'))) {
  console.error('The workspace is not installed: run npm ci at the repository root first.');
  process.exit(1);
}
const pkgDir = (name) => path.join(repo, 'packages', name);

function run(cmd, args, cwd) {
  execFileSync(cmd, args, { cwd, stdio: 'inherit' });
}

// The UI's steps after tsc, then the page assembled into build/web.
function assemble() {
  const t = Date.now();
  try {
    run(process.execPath, ['scripts/build-ui.mjs'], pkgDir('ui'));
    run(process.execPath, ['scripts/copy-ui-assets.mjs'], pkgDir('ui'));
    run(process.execPath, [path.join(repo, 'go', 'webclient', 'build.mjs'), '--out', webDir], repo);
    console.log(`dev: web client ready in ${Date.now() - t} ms`);
  } catch {
    console.error('dev: assembling the web client failed; waiting for the next change');
  }
}

let timer = null;
let started = false;
function schedule() {
  if (!started) return;
  clearTimeout(timer);
  timer = setTimeout(assemble, 150);
}

// tsc --watch for a package; resolves after its first pass, then schedules an assemble after every later one.
function tscWatch(pkg) {
  return new Promise((resolve) => {
    const tsc = require.resolve('typescript/bin/tsc', { paths: [pkgDir(pkg)] });
    const p = spawn(process.execPath, [tsc, '-p', 'tsconfig.json', '--watch', '--preserveWatchOutput'], {
      cwd: pkgDir(pkg),
      stdio: ['ignore', 'pipe', 'inherit'],
    });
    children.add(p);
    let first = true;
    p.stdout.setEncoding('utf8');
    p.stdout.on('data', (chunk) => {
      for (const line of chunk.split('\n')) {
        if (!line.trim()) continue;
        if (/error TS/.test(line) || /Found [1-9]\d* error/.test(line)) console.log(`[${pkg}] ${line}`);
        if (/Watching for file changes/.test(line)) {
          if (first) { first = false; resolve(); } else schedule();
        }
      }
    });
  });
}

// Stylesheets, brand marks and the playground page are copied, not compiled.
watch(path.join(pkgDir('ui'), 'src'), { recursive: true }, (_e, f) => {
  if (f && !/\.tsx?$/.test(f)) schedule();
});

function stopAll() {
  for (const c of children) c.kill();
}
process.on('SIGINT', () => { stopAll(); process.exit(130); });
process.on('SIGTERM', () => { stopAll(); process.exit(143); });

console.log('dev: compiling packages/ (watch mode)');
// In order: each package's types come from the one before it.
await tscWatch('sparrow');
await tscWatch('client');
await tscWatch('ui');
assemble();
started = true;

run(process.execPath, [path.join(here, 'scripts', 'build-sidecar.mjs')], here);

const electron = spawn(require('electron'), ['.', ...process.argv.slice(2)], {
  cwd: here,
  stdio: 'inherit',
  env: { ...process.env, SPARROW_ELECTRON_WEB_DIR: webDir },
});
children.add(electron);
electron.on('exit', (code) => {
  stopAll();
  process.exit(code ?? 0);
});
