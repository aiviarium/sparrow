import { writeFileSync } from 'node:fs';
import { join } from 'node:path';
import { KIND_FILE, KIND_MODULE, assetHash, encodeManifest, type AssetEntry } from '../src/index.js';

export async function eventually(cond: () => boolean, what = 'condition', timeoutMs = 5000): Promise<void> {
  const deadline = Date.now() + timeoutMs;
  while (!cond()) {
    if (Date.now() >= deadline) throw new Error(`timed out waiting for ${what}`);
    await new Promise((r) => setTimeout(r, 10));
  }
}

/**
 * Writes a web module and its files to a hub's assets directory, and the manifest naming them both there and at
 * `manifestPath` (what `sparrow echo -asset-manifest` takes). Returns the module's hash.
 */
export function writeModuleBundle(
  dir: string,
  manifestPath: string,
  id: string,
  version: string,
  deps: string[],
  code: string,
  files: Record<string, { bytes: Uint8Array; mediaType: string }> = {},
): Uint8Array {
  const bytes = new TextEncoder().encode(code);
  const fileEntries = Object.entries(files).map(([path, f]) => [path, { hash: assetHash(f.bytes), kind: KIND_FILE, mediaType: f.mediaType, size: f.bytes.length }] as const);
  const meta: Record<string, unknown> = { version, deps, hostApi: '^3.1' };
  if (fileEntries.length) meta.files = new Map(fileEntries.map(([path, e]) => [path, e.hash]));
  const mod: AssetEntry = { hash: assetHash(bytes), kind: KIND_MODULE, mediaType: 'text/javascript', size: bytes.length, name: id, meta: new Map(Object.entries(meta)) };
  writeFileSync(join(dir, `${id}.js`), bytes);
  for (const [path, f] of Object.entries(files)) writeFileSync(join(dir, path), f.bytes);
  const manifest = encodeManifest({ assets: [mod, ...fileEntries.map(([, e]) => e)] });
  writeFileSync(join(dir, `${id}.manifest`), manifest);
  writeFileSync(manifestPath, manifest);
  return mod.hash;
}
