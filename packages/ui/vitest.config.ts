import { existsSync, readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { transform as solid } from '@solidjs/compiler';
import { transform as strip } from 'esbuild';
import { defineConfig } from 'vitest/config';

// Where the workspace installed a package (hoisted to the repository root, usually).
const require = createRequire(import.meta.url);
const dep = (pkg: string, file: string) => {
  // Some packages don't export package.json, so walk up from the entry to the package's root.
  let dir = dirname(require.resolve(pkg));
  while (!existsSync(join(dir, 'package.json')) || JSON.parse(readFileSync(join(dir, 'package.json'), 'utf8')).name !== pkg) dir = dirname(dir);
  return join(dir, file);
};
const sibling = (p: string) => fileURLToPath(new URL(`../${p}`, import.meta.url));

export default defineConfig({
  plugins: [
    {
      // .tsx as the build compiles it: types stripped, then Solid's compiler.
      name: 'solid-tsx',
      enforce: 'pre',
      async transform(code, id) {
        if (!id.endsWith('.tsx')) return undefined;
        const js = await strip(code, { loader: 'tsx', jsx: 'preserve', format: 'esm', sourcefile: id });
        return { code: solid(js.code, { filename: id, generate: 'dom', moduleName: '@solidjs/web', dev: true }).code, map: null };
      },
    },
  ],
  resolve: {
    // Node would pick Solid's server builds; the UI tests run the browser ones (dev builds, for their warnings).
    alias: [
      { find: /^solid-js$/, replacement: dep('solid-js', 'dist/solid.dev.js') },
      { find: /^@solidjs\/web$/, replacement: dep('@solidjs/web', 'dist/web.dev.js') },
      // The sibling packages from their sources, so the tests need no build.
      { find: /^@aiviarium\/sparrow-client$/, replacement: sibling('client/src/index.ts') },
      { find: /^@aiviarium\/sparrow$/, replacement: sibling('sparrow/src/index.ts') },
    ],
  },
  test: {
    include: ['test/**/*.test.ts', 'test/**/*.test.tsx'],
    testTimeout: 30000,
    hookTimeout: 120000,
    server: { deps: { inline: [/@ui-sdk\//, /solid-js/, /@solidjs\//] } },
  },
});
