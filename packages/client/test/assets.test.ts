import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { describe, expect, it } from 'vitest';
import { FacetBuilder, cbor } from '@aiviarium/sparrow';
import {
  InvalidManifestError,
  WebClient,
  assetHash,
  assetUrl,
  decodeManifest,
  encodeHash,
  encodeManifest,
  facetManifestHash,
  viewAssets,
  type AssetManifest,
  type FetchLike,
} from '../src/index.js';

const entry = (over: Record<string, unknown> = {}) => ({
  hash: assetHash(new Uint8Array([1])),
  kind: 'acme.icons',
  mediaType: 'image/svg+xml',
  size: 1,
  ...over,
});
const bytesOf = (v: unknown) => cbor.encode({ assets: [v] });

describe('manifests', () => {
  it('round-trips in Core Deterministic Encoding and ignores unknown keys', () => {
    const m: AssetManifest = { assets: [entry() as never, { ...entry({ size: 7 }), name: 'logo', meta: new Map([['w', 16]]) } as never] };
    expect(decodeManifest(encodeManifest(m))).toEqual(m);
    expect(decodeManifest(bytesOf(entry({ extra: 'ignored' }))).assets).toHaveLength(1);
    expect(decodeManifest(cbor.encode({ assets: [], future: 1 })).assets).toEqual([]);
  });

  it('refuses what is not valid', () => {
    // not in Core Deterministic Encoding: the entry's keys are out of order
    const e = entry();
    const raw = (...parts: (number[] | Uint8Array)[]) => Uint8Array.from(parts.flatMap((p) => [...p]));
    const nonCanonical = raw(
      [0xa1], cbor.encode('assets'), [0x81, 0xa4],
      cbor.encode('kind'), cbor.encode(e.kind), cbor.encode('hash'), cbor.encode(e.hash),
      cbor.encode('mediaType'), cbor.encode(e.mediaType), cbor.encode('size'), cbor.encode(e.size),
    );
    expect(() => decodeManifest(nonCanonical)).toThrow(/Deterministic/);
    expect(() => decodeManifest(new Uint8Array((1 << 20) + 1))).toThrow(/1 MiB/);
    expect(() => decodeManifest(bytesOf(entry({ hash: new Uint8Array(32) })))).toThrow(/hash/);
    expect(() => decodeManifest(bytesOf(entry({ kind: 'Acme.Icons' })))).toThrow(/kind/);
    expect(() => decodeManifest(bytesOf(entry({ size: '1' })))).toThrow(/size/);
    expect(() => decodeManifest(bytesOf(entry({ meta: new Map([[1, 'x']]) })))).toThrow(/meta keys/);
    expect(() => decodeManifest(bytesOf(entry({ mediaType: 5 })))).toThrow(/mediaType/);
    expect(() => decodeManifest(cbor.encode({ other: [] }))).toThrow(/assets/);
    expect(() => decodeManifest(cbor.encode([]))).toThrow();
  });

  it('reads the reference a facet holds', () => {
    const h = assetHash(new Uint8Array([9]));
    const facet = (annotations?: Record<string, unknown>) => new FacetBuilder('acme.notes', '1.0.0', { id: 16, annotations }).build();
    expect(facetManifestHash(facet({ 'sparrow.assets': h }))).toEqual(h);
    expect(facetManifestHash(facet())).toBeUndefined();
    for (const bad of ['text', new Uint8Array(32), Uint8Array.from([2, ...new Uint8Array(32)])]) {
      expect(() => facetManifestHash(facet({ 'sparrow.assets': bad }))).toThrow(/sparrow.assets/);
    }
  });
});

describe('fetching manifests and assets', () => {
  const view = (name?: string) => ({ ...entry({ kind: 'sparrow.view', mediaType: 'application/cbor' }), ...(name ? { name } : {}) });
  const good = cbor.encode({ assets: [view()] });
  const invalid = new TextEncoder().encode('not cbor at all');

  const client = () => {
    const bodies = new Map<string, Uint8Array>([
      [encodeHash(assetHash(good)), good],
      [encodeHash(assetHash(invalid)), invalid],
      // served under another hash: the bytes do not match the one asked for
      [encodeHash(assetHash(new Uint8Array([4]))), new Uint8Array([5])],
    ]);
    const fetchMock: FetchLike = async (url) => {
      const b = bodies.get(url.split('/sparrow/assets/')[1]);
      const headers = { get: (n: string) => (n === 'content-type' ? 'application/cbor' : null) };
      if (!b) return { ok: false, status: 404, headers, text: async () => 'not found', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
      return { ok: true, status: 200, headers, text: async () => '', json: async () => ({}), arrayBuffer: async () => b.slice().buffer };
    };
    return new WebClient({ baseUrl: 'https://example.com', fetch: fetchMock });
  };

  it('fetchManifest tells an invalid manifest from one that cannot be fetched', async () => {
    const c = client();
    expect((await c.fetchManifest(assetHash(good))).assets).toHaveLength(1);
    await expect(c.fetchManifest(assetHash(invalid))).rejects.toBeInstanceOf(InvalidManifestError);
    // not served at all: a fetch failure, not an invalid manifest
    const err = await c.fetchManifest(assetHash(new Uint8Array([7]))).catch((e) => e);
    expect(err).toMatchObject({ status: 404 });
    expect(err).not.toBeInstanceOf(InvalidManifestError);
  });

  it('fetchAsset checks the bytes against the hash', async () => {
    const c = client();
    expect((await c.fetchAsset(assetHash(good))).mediaType).toBe('application/cbor');
    await expect(c.fetchAsset(assetHash(new Uint8Array([4])))).rejects.toThrow(/does not match/);
    expect(assetUrl(assetHash(invalid))).toBe(`/sparrow/assets/${encodeHash(assetHash(invalid))}`);
  });
});

describe('assets.json vectors', () => {
  const doc = JSON.parse(readFileSync(join(dirname(fileURLToPath(import.meta.url)), '../../../test-vectors/assets.json'), 'utf8')) as {
    vectors: Array<Record<string, any> & { name: string; type: string }>;
  };
  const used = (m: AssetManifest) => [...viewAssets(m)].map(([name, e]) => ({ name, hash: cbor.toHex(e.hash) })).sort((a, b) => (a.name < b.name ? -1 : 1));
  for (const v of doc.vectors) {
    it(v.name, () => {
      switch (v.type) {
        case 'manifest_case': {
          const b = cbor.fromHex(v.manifest_cbor);
          expect(b.length).toBe(v.manifest_length);
          expect(cbor.toHex(assetHash(b))).toBe(v.manifest_hash);
          expect(assetUrl(assetHash(b))).toBe(v.asset_url);
          let m: AssetManifest | undefined;
          try {
            m = decodeManifest(b);
          } catch {
            m = undefined;
          }
          expect(m !== undefined).toBe(v.valid);
          if (m) expect(used(m)).toEqual([...v.client_uses].sort((a: any, c: any) => (a.name < c.name ? -1 : 1)));
          break;
        }
        case 'asset_reference': {
          const f = new FacetBuilder('acme.notes', '1.0.0', { id: 16 }).build();
          f.annotations['sparrow.assets'] = cbor.decode(cbor.fromHex(v.annotation_cbor));
          if (v.expected_ok) expect(cbor.toHex(facetManifestHash(f)!)).toBe(v.hash);
          else expect(() => facetManifestHash(f)).toThrow();
          break;
        }
        case 'view_asset_facet': {
          const m = decodeManifest(cbor.fromHex(v.manifest_cbor));
          expect(cbor.toHex(assetHash(cbor.fromHex(v.manifest_cbor)))).toBe(v.manifest_hash);
          expect(cbor.toHex(cbor.decode(cbor.fromHex(v.annotation_cbor)) as Uint8Array)).toBe(v.manifest_hash);
          expect(used(m)).toEqual(v.views.map((w: any) => ({ name: w.view_name, hash: w.hash })).sort((a: any, c: any) => (a.name < c.name ? -1 : 1)));
          for (const w of v.views) {
            expect(cbor.toHex(assetHash(cbor.fromHex(w.view_cbor)))).toBe(w.hash);
            expect(assetUrl(cbor.fromHex(w.hash))).toBe(w.asset_url);
          }
          break;
        }
        default:
          throw new Error(`unknown vector type ${v.type}`);
      }
    });
  }
});
