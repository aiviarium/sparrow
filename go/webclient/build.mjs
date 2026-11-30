// Copies the compiled @aiviarium/sparrow and @aiviarium/sparrow-client ESM
// bundles into dist/lib/, without source maps and type declarations. The
// result is committed: package webclient embeds it for the sparrow hub (the
// web client at /) and the desktop app (its window).
import { cpSync, existsSync, mkdirSync, readFileSync, readdirSync, rmSync, statSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, '..', '..');
const lib = join(here, 'dist', 'lib');

const tsDist = join(root, 'ts', 'dist');
const clientDist = join(root, 'client', 'dist');
if (!existsSync(tsDist) || !existsSync(clientDist)) {
  console.error('Build ts/ and client/ first (npm run build in ts/ and client/).');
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
for (const [src, dist, name] of [
  [join(root, 'ts', 'src'), tsDist, 'ts'],
  [join(root, 'client', 'src'), clientDist, 'client'],
]) {
  if (newest(src) > newest(dist)) {
    console.error(`${name}/dist is older than ${name}/src: run npm run build in ${name}/ first.`);
    process.exit(1);
  }
}

rmSync(lib, { recursive: true, force: true });
mkdirSync(lib, { recursive: true });
const shipped = (src) => !src.endsWith('.map') && !src.endsWith('.d.ts');
cpSync(tsDist, join(lib, 'sparrow'), { recursive: true, filter: shipped });
cpSync(clientDist, join(lib, 'sparrow-client'), { recursive: true, filter: shipped });

// The page's import map gets the shared runtime the client built (Solid 2 and ui-sdk, spec/ui.md section 1).
// Entries the page names itself stay; the runtime's are replaced, so a client upgrade never leaves stale ones.
const runtimeMap = JSON.parse(readFileSync(join(clientDist, 'runtime', 'importmap.json'), 'utf8')).imports;
const indexPath = join(here, 'dist', 'index.html');
const html = readFileSync(indexPath, 'utf8');
const re = /(<script type="importmap">\s*)([\s\S]*?)(\s*<\/script>)/;
const m = re.exec(html);
if (!m) {
  console.error('dist/index.html has no import map.');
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
const playground = readFileSync(join(clientDist, 'ui', 'playground', 'index.html'), 'utf8');
mkdirSync(join(here, 'dist', 'playground'), { recursive: true });
writeFileSync(join(here, 'dist', 'playground', 'index.html'), playground.replace(re, `$1${JSON.stringify({ imports }, null, 2).split('\n').join('\n    ')}$3`));
console.log('Bundled @aiviarium/sparrow and @aiviarium/sparrow-client into go/webclient/dist/lib/');
