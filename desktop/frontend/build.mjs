// Copies compiled @aiviarium/sparrow and @aiviarium/sparrow-client ESM bundles
// into frontend/dist/vendor/ so Wails embeds the immutable empty hull cleanly.
import { cpSync, existsSync, mkdirSync, readFileSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';

const here = dirname(fileURLToPath(import.meta.url));
const root = join(here, '..', '..');
const vendor = join(here, 'dist', 'vendor');

const tsDist = join(root, 'ts', 'dist');
const clientDist = join(root, 'client', 'dist');
if (!existsSync(tsDist) || !existsSync(clientDist)) {
  console.error('Build ts/ and client/ first (npm run build in ts/ and client/).');
  process.exit(1);
}

mkdirSync(vendor, { recursive: true });
cpSync(tsDist, join(vendor, 'sparrow'), { recursive: true });
cpSync(clientDist, join(vendor, 'sparrow-client'), { recursive: true });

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
const own = Object.fromEntries(Object.entries(current).filter(([, url]) => !url.startsWith('/vendor/sparrow-client/runtime/')));
const imports = { ...own };
for (const [spec, rel] of Object.entries(runtimeMap)) imports[spec] = `/vendor/sparrow-client/runtime/${rel.replace(/^\.\//, '')}`;
const indent = m[1].slice(m[1].lastIndexOf('\n') + 1);
const body = JSON.stringify({ imports }, null, 2).split('\n').join(`\n${indent}`);
writeFileSync(indexPath, html.replace(re, `$1${body}$3`));
console.log('Bundled @aiviarium/sparrow and @aiviarium/sparrow-client into desktop/frontend/dist/vendor/');
