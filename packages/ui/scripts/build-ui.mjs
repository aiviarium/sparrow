// After tsc: compiles the .jsx tsc leaves for .tsx sources with Solid's compiler, and bundles the shared runtime
// (Solid 2 and ui-sdk) into dist/runtime with the import map a page needs to serve it (spec/ui.md section 1).
import { transform } from '@solidjs/compiler';
import { build } from 'esbuild';
import { readFileSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createRequire } from 'node:module';

const root = join(dirname(fileURLToPath(import.meta.url)), '..');
const dist = join(root, 'dist');

function* walk(dir) {
  for (const e of readdirSync(dir, { withFileTypes: true })) {
    const p = join(dir, e.name);
    if (e.isDirectory()) yield* walk(p);
    else yield p;
  }
}

let compiled = 0;
for (const file of [...walk(dist)]) {
  if (!file.endsWith('.jsx') || file.includes(`${join(dist, 'runtime')}`)) continue;
  const source = readFileSync(file, 'utf8').replace(/\n\/\/# sourceMappingURL=.*\n?$/, '\n');
  const out = transform(source, { filename: file, generate: 'dom', moduleName: '@solidjs/web' });
  writeFileSync(file.replace(/\.jsx$/, '.js'), out.code);
  rmSync(file);
  rmSync(`${file}.map`, { force: true });
  compiled++;
}

// The runtime: one build with code splitting, so every entry shares one copy of Solid.
const require = createRequire(import.meta.url);
const uiSdk = require('@ui-sdk/solid/package.json');
const entries = {
  'solid-js': 'solid-js',
  'solid-web': '@solidjs/web',
  'ui-sdk/core': '@ui-sdk/core',
};
for (const sub of Object.keys(uiSdk.exports)) {
  if (sub === '.' || sub.includes('*') || sub.endsWith('.json') || sub.endsWith('.css')) continue;
  entries[`ui-sdk/solid/${sub.slice(2)}`] = `@ui-sdk/solid/${sub.slice(2)}`;
}
entries['ui-sdk/solid/index'] = '@ui-sdk/solid';
// sparrow.terminal@1's emulator, loaded only when a terminal mounts.
for (const m of ['xterm', 'addon-fit', 'addon-search', 'addon-unicode-graphemes', 'addon-webgl']) entries[`xterm/${m}`] = `@xterm/${m}`;

const runtime = join(dist, 'runtime');
rmSync(runtime, { recursive: true, force: true });
await build({
  entryPoints: entries,
  bundle: true,
  splitting: true,
  format: 'esm',
  platform: 'browser',
  conditions: ['browser', 'production'],
  target: 'es2022',
  minify: true,
  legalComments: 'linked',
  outdir: runtime,
  chunkNames: 'chunks/[name]-[hash]',
  logLevel: 'warning',
});

const map = {};
for (const [out, spec] of Object.entries(entries)) map[spec] = `./${out}.js`;
writeFileSync(join(runtime, 'importmap.json'), JSON.stringify({ imports: map }, null, 2) + '\n');
console.log(`ui: compiled ${compiled} Solid files; runtime: ${Object.keys(entries).length} entries in dist/runtime`);
