// npm run pack: builds the protocol and client packages and packs each into a tarball, for a consumer that pins a snapshot of
// Sparrow instead of reading this checkout (Rookery and Crow vendor them: their tools/sparrow-update.ts).
//
//   node tools/pack-js.mjs [out-dir]   default: ./pack
//
// It also writes SOURCE (the commit and whether the tree was clean), which the consumer keeps next to them.
import { execFileSync } from 'node:child_process';
import { mkdirSync, readdirSync, rmSync, writeFileSync } from 'node:fs';
import { dirname, join, resolve } from 'node:path';
import { fileURLToPath } from 'node:url';

const root = resolve(dirname(fileURLToPath(import.meta.url)), '..');
const out = resolve(process.argv[2] ?? join(root, 'pack'));
const npm = process.platform === 'win32' ? 'npm.cmd' : 'npm';
const run = (cmd, args, cwd = root) => execFileSync(cmd, args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'inherit'] });

run(npm, ['run', 'build']);
mkdirSync(out, { recursive: true });
for (const f of readdirSync(out)) if (f.endsWith('.tgz')) rmSync(join(out, f));
const packed = [];
for (const pkg of ['sparrow', 'client']) {
  const [info] = JSON.parse(run(npm, ['pack', '--json', '--pack-destination', out], join(root, 'packages', pkg)));
  packed.push(`${info.filename}  ${info.name}@${info.version}  ${Math.round(info.size / 1024)} KiB`);
}
const commit = run('git', ['rev-parse', 'HEAD']).trim();
const dirty = run('git', ['status', '--porcelain', '--', 'packages']).trim() !== '';
writeFileSync(join(out, 'SOURCE'), `sparrow ${commit}${dirty ? ' (packages/ had uncommitted changes)' : ''}\n${packed.join('\n')}\n`);
console.log(`packed into ${out}:\n${packed.join('\n')}`);
