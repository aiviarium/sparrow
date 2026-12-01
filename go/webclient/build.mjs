// Builds the web client into dist/: the pages in page/ (their import map filled in) and the compiled
// @aiviarium/sparrow, @aiviarium/sparrow-client and @aiviarium/sparrow-ui ESM bundles in dist/lib/, without
// source maps and type declarations. Package webclient embeds dist/ for the sparrow hub (the web client at /)
// and the desktop apps (their window). dist/ is generated only: CI rebuilds and commits it on main
// (.github/workflows/web.yml), and branches leave it alone (README.md).
//
//   node build.mjs              into dist/
//   node build.mjs --out <dir>  into <dir> instead: a development copy the Electron sidecar serves with -web-dir
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, '..', '..');
const outArg = process.argv.indexOf('--out');
const out = outArg > 0 ? resolve(process.argv[outArg + 1] ?? '') : join(here, 'dist');
if (outArg > 0 && !process.argv[outArg + 1]) {
  console.error('--out needs a directory.');
  process.exit(1);
}
const lib = join(out, 'lib');

const pkg = (name) => join(root, 'packages', name);
const tsDist = join(pkg('sparrow'), 'dist');
const clientDist = join(pkg('client'), 'dist');
const uiDist = join(pkg('ui'), 'dist');
if (![tsDist, clientDist, uiDist].every(existsSync)) {
  console.error('Build the packages first: npm run build at the repository root.');
  process.exit(1);
}

// A bundle older than its sources would ship a stale kit, and modules built against the new one fail to load.
const newest = (dir) => {
  let t = 0;
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    const p = join(dir, e.name);
    t = Math.max(t, e.isDirectory() ? newest(p) : statSync(p).mtimeMs);
  }
  return t;
};
for (const name of ['sparrow', 'client', 'ui']) {
  if (newest(join(pkg(name), 'src')) > newest(join(pkg(name), 'dist'))) {
    console.error(`packages/${name}/dist is older than its src: run npm run build at the repository root.`);
    process.exit(1);
  }
}

mkdirSync(out, { recursive: true });
for (const f of ['index.html', 'host.js']) cpSync(join(here, 'page', f), join(out, f));
rmSync(lib, { recursive: true, force: true });
mkdirSync(lib, { recursive: true });
const shipped = (src) => !src.endsWith('.map') && !src.endsWith('.d.ts');
cpSync(tsDist, join(lib, 'sparrow'), { recursive: true, filter: shipped });
// The page keeps one tree under /lib/sparrow-client: the client, the UI kit in ui/ (the specifier
// @aiviarium/sparrow-client/ui, spec/ui.md) and the shared runtime in runtime/.
cpSync(clientDist, join(lib, 'sparrow-client'), { recursive: true, filter: shipped });
const notRuntime = (src) => shipped(src) && !src.startsWith(join(uiDist, 'runtime'));
cpSync(uiDist, join(lib, 'sparrow-client', 'ui'), { recursive: true, filter: notRuntime });
cpSync(join(uiDist, 'runtime'), join(lib, 'sparrow-client', 'runtime'), { recursive: true, filter: shipped });

// The page's import map gets the shared runtime the client built (Solid 2 and ui-sdk, spec/ui.md section 1).
// Entries the page names itself stay; the runtime's are replaced, so a client upgrade never leaves stale ones.
const runtimeMap = JSON.parse(readFileSync(join(uiDist, 'runtime', 'importmap.json'), 'utf8')).imports;
const indexPath = join(out, 'index.html');
const html = readFileSync(indexPath, 'utf8');
const re = /(<script type="importmap">\s*)([\s\S]*?)(\s*<\/script>)/;
const m = re.exec(html);
if (!m) {
  console.error('page/index.html has no import map.');
  process.exit(1);
}
const current = JSON.parse(m[2]).imports;
const own = Object.fromEntries(Object.entries(current).filter(([, url]) => !url.startsWith('/lib/sparrow-client/runtime/')));
const imports = { ...own };
for (const [spec, rel] of Object.entries(runtimeMap)) imports[spec] = `/lib/sparrow-client/runtime/${rel.replace(/^\.\//, '')}`;
const indent = m[1].slice(m[1].lastIndexOf('\n') + 1);
const body = JSON.stringify({ imports }, null, 2).split('\n').join(`\n${indent}`);
writeFileSync(indexPath, html.replace(re, `$1${body}$3`));

// The UI playground at /playground, with the same import map as the page.
const playground = readFileSync(join(uiDist, 'playground', 'index.html'), 'utf8');
mkdirSync(join(out, 'playground'), { recursive: true });
writeFileSync(join(out, 'playground', 'index.html'), playground.replace(re, `$1${JSON.stringify({ imports }, null, 2).split('\n').join('\n    ')}$3`));
console.log(`Bundled @aiviarium/sparrow, @aiviarium/sparrow-client and @aiviarium/sparrow-ui into ${lib}`);
