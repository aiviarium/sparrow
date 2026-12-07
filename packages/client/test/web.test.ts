import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { FacetBuilder, cbor, makeSchema, schema as spSchema } from '@aiviarium/sparrow';
import {
  HOST_API_MISMATCH,
  InvalidManifestError,
  WebClient,
  acceptModules,
  assetHash,
  assetUrl,
  decodeManifest,
  decodeHash,
  encodeHash,
  encodeManifest,
  extractTopLevelWeb,
  facetManifestHash,
  facetWebKeys,
  modulesOf,
  moduleInFacet,
  parseRange,
  rangeContains,
  type AssetManifest,
  type FetchLike,
} from '../src/index.js';
import { makeAsset, makeBundle, makeModule } from './hub-fixtures.js';

describe('hostApi semver ranges', () => {
  it('supports ^, ~, comparators, wildcards and ||', () => {
    expect(rangeContains(parseRange('^3.1'), '3.1.0')).toBe(true);
    expect(rangeContains(parseRange('^3.1'), '3.9.4')).toBe(true);
    expect(rangeContains(parseRange('^3.1'), '4.0.0')).toBe(false);
    expect(rangeContains(parseRange('^3.1'), '3.0.9')).toBe(false);
    expect(rangeContains(parseRange('~3.1.2'), '3.1.9')).toBe(true);
    expect(rangeContains(parseRange('~3.1.2'), '3.2.0')).toBe(false);
    expect(rangeContains(parseRange('^0.2.3 || >=1.0.0 <2.0.0'), '0.2.9')).toBe(true);
    expect(rangeContains(parseRange('^0.2.3 || >=1.0.0 <2.0.0'), '1.5.0')).toBe(true);
    expect(rangeContains(parseRange('^0.2.3 || >=1.0.0 <2.0.0'), '0.3.0')).toBe(false);
    expect(rangeContains(parseRange('*'), '1.2.3')).toBe(true);
  });
});

describe('WebClient', () => {
  it('handles connect, refresh, schema hash verification, file hash verification, and HTTP errors', async () => {
    const fb = new FacetBuilder('acme.notes', '1.0.0', { id: 16 });
    const sc = makeSchema('app', '1.0.0', [fb.build()]);
    const scBytes = spSchema.encodeSchema(sc);
    const scHash = spSchema.schemaHash(sc);
    const modBytes = new TextEncoder().encode('export default function() {}');
    const modHash = assetHash(modBytes);

    const fetchMock: FetchLike = async (url, init) => {
      const headers = { get: () => null };
      if (url.endsWith('/sparrow/connect')) {
        const body = JSON.parse(init?.body ?? '{}');
        if (init?.headers?.Authorization !== 'Bearer alice') {
          return { ok: false, status: 401, headers, text: async () => 'unauthorized', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
        }
        if (body.refresh) {
          return { ok: true, status: 200, headers, text: async () => '', json: async () => ({ ticket: 'new-ticket' }), arrayBuffer: async () => new ArrayBuffer(0) };
        }
        if (body.client?.hostApi === '1.0.0') {
          return { ok: false, status: 426, headers, text: async () => 'upgrade required', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
        }
        return {
          ok: true,
          status: 200,
          headers,
          text: async () => '',
          json: async () => ({
            ticket: 't1',
            ticketExpiresAt: '2026-11-28T20:00:00Z',
            sessionExpiresAt: '2026-11-29T04:00:00Z',
            endpoints: { websocket: 'wss://example.com/sparrow/ws' },
            protocolVersions: [1],
            schemaHash: encodeHash(scHash),
            schemaUrl: `/sparrow/schema/${encodeHash(scHash)}`,
            serverCertificateHashes: null,
          }),
          arrayBuffer: async () => new ArrayBuffer(0),
        };
      }
      if (url.includes('/sparrow/schema/')) {
        return {
          ok: true,
          status: 200,
          headers,
          text: async () => '',
          json: async () => ({}),
          arrayBuffer: async () => scBytes.slice().buffer,
        };
      }
      if (url.includes('/sparrow/assets/') && !url.endsWith(encodeHash(modHash))) {
        const bad = new TextEncoder().encode('tampered');
        return { ok: true, status: 200, headers, text: async () => '', json: async () => ({}), arrayBuffer: async () => bad.buffer };
      }
      return { ok: true, status: 200, headers, text: async () => '', json: async () => ({}), arrayBuffer: async () => modBytes.slice().buffer };
    };

    let token = 'bad';
    const client = new WebClient({
      baseUrl: 'https://example.com',
      fetch: fetchMock,
      authorize: ({ headers }) => {
        headers.Authorization = `Bearer ${token}`;
      },
    });

    await expect(client.connect({ hostApi: '3.2.0' })).rejects.toMatchObject({ status: 401 });
    token = 'alice';
    await expect(client.connect({ hostApi: '1.0.0' })).rejects.toMatchObject({ status: 426 });

    const resp = await client.connect({ hostApi: '3.2.0' }, scHash);
    expect(resp.ticket).toBe('t1');
    expect(await client.refresh('wss://example.com/sparrow/ws')).toBe('new-ticket');

    const fetchedSchema = await client.fetchSchema(resp.schemaUrl, decodeHash(resp.schemaHash));
    expect(fetchedSchema.schema.facets[0].name).toBe('acme.notes');
    await expect(client.fetchSchema(resp.schemaUrl, new Uint8Array(33))).rejects.toThrow(/hash/);

    const fetched = await client.fetchAsset(modHash);
    expect(fetched.bytes).toEqual(modBytes);
    // Bytes that do not have the hash asked for are refused.
    await expect(client.fetchAsset(assetHash(new TextEncoder().encode('another asset')))).rejects.toThrow(/hash/);
  });

  it('binds globalThis.fetch so browsers do not throw Illegal invocation', async () => {
    const orig = (globalThis as { fetch?: unknown }).fetch;
    let seenThis: unknown;
    (globalThis as { fetch?: unknown }).fetch = function (this: unknown) {
      seenThis = this;
      return Promise.resolve({
        ok: true,
        status: 200,
        headers: { get: () => null },
        text: async () => '',
        json: async () => ({ ticket: 'ok' }),
        arrayBuffer: async () => new ArrayBuffer(0),
      });
    };
    try {
      const client = new WebClient({ baseUrl: 'https://example.com' });
      expect(await client.refresh('wss://example.com/sparrow/ws')).toBe('ok');
      expect(seenThis).toBe(globalThis);
    } finally {
      (globalThis as { fetch?: unknown }).fetch = orig;
    }
  });
});

describe('manifests', () => {
  const entry = (over: Record<string, unknown> = {}) => ({ hash: assetHash(new Uint8Array([1])), kind: 'web.file', mediaType: 'text/css', size: 1, ...over });
  const bytesOf = (v: unknown) => cbor.encode({ assets: [v] });

  it('round-trips in Core Deterministic Encoding and ignores unknown keys', () => {
    const m: AssetManifest = { assets: [entry() as never, { ...entry({ kind: 'acme.icon', size: 7 }), name: 'logo', meta: new Map([['w', 16]]) } as never] };
    const b = encodeManifest(m);
    expect(decodeManifest(b)).toEqual(m);
    expect(decodeManifest(bytesOf(entry({ extra: 'ignored' }))).assets).toHaveLength(1);
    expect(decodeManifest(cbor.encode({ assets: [], future: 1 })).assets).toEqual([]);
  });

  it('refuses what is not valid', () => {
    // not in Core Deterministic Encoding: the entry's keys are out of order
    const e = entry();
    const nonCanonical = cbor.fromHex(
      'a16661737365747381a4646b696e64687765622e66696c6564686173685821' + cbor.toHex(e.hash) + '696d656469615479706568746578742f6373736473697a6501',
    );
    expect(() => decodeManifest(nonCanonical)).toThrow(/Deterministic/);
    expect(() => decodeManifest(new Uint8Array((1 << 20) + 1))).toThrow(/1 MiB/);
    expect(() => decodeManifest(bytesOf(entry({ hash: new Uint8Array(32) })))).toThrow(/hash/);
    expect(() => decodeManifest(bytesOf(entry({ hash: new Uint8Array(33) })))).toThrow(/hash/);
    expect(() => decodeManifest(bytesOf(entry({ kind: 'Web.File' })))).toThrow(/kind/);
    expect(() => decodeManifest(bytesOf(entry({ size: '1' })))).toThrow(/size/);
    expect(() => decodeManifest(bytesOf(entry({ meta: new Map([[1, 'x']]) })))).toThrow(/meta keys/);
    expect(() => decodeManifest(bytesOf(entry({ mediaType: 5 })))).toThrow(/mediaType/);
    expect(() => decodeManifest(cbor.encode({ other: [] }))).toThrow(/assets/);
    expect(() => decodeManifest(cbor.encode([]))).toThrow();
    const missing: Record<string, unknown> = entry();
    delete missing.size;
    expect(() => decodeManifest(bytesOf(missing))).toThrow(/size/);
  });

  it('reads the reference a facet holds', () => {
    const h = assetHash(new Uint8Array([9]));
    expect(facetManifestHash(new FacetBuilder('acme.notes', '1.0.0', { id: 16, annotations: { 'sparrow.assets': h } }).build())).toEqual(h);
    expect(facetManifestHash(new FacetBuilder('acme.notes', '1.0.0', { id: 16 }).build())).toBeUndefined();
    for (const bad of ['text', new Uint8Array(32), Uint8Array.from([2, ...new Uint8Array(32)])]) {
      const f = new FacetBuilder('acme.notes', '1.0.0', { id: 16, annotations: { 'sparrow.assets': bad } }).build();
      expect(() => facetManifestHash(f)).toThrow(/sparrow.assets/);
    }
  });
});

describe('acceptModules & scoping', () => {
  const schemaOf = (...facets: Array<[string, number, AssetManifest | undefined]>) => {
    const manifests = new Map<string, AssetManifest>();
    const built = facets.map(([name, id, m]) => {
      const annotations: Record<string, unknown> = {};
      if (m) {
        const h = assetHash(encodeManifest(m));
        manifests.set(cbor.toHex(h), m);
        annotations['sparrow.assets'] = h;
      }
      return new FacetBuilder(name, '1.0.0', { id, annotations }).build();
    });
    return { sc: spSchema.decodeSchema(spSchema.encodeSchema(makeSchema('app', '1.0.0', built, { 'web.apply': 'prompt', 'web.title': 'Demo' }))), manifests };
  };

  it('accepts modules, rejects hostApi mismatch and out-of-scope modules', () => {
    const m1 = makeModule('acme.notes.ui', '1.0.0');
    const m2 = makeModule('acme.notes.old', '1.0.0', [], { hostApi: '^1.0' });
    const m3 = makeModule('other.ui', '1.0.0');
    const { sc, manifests } = schemaOf(
      ['acme.notes', 16, { assets: [m1.entry, m2.entry] }],
      ['acme.bad', 17, { assets: [m3.entry] }],
    );

    const top = extractTopLevelWeb(sc);
    expect(top.apply).toBe('prompt');
    expect(top.config).toEqual({ 'web.title': 'Demo' });

    const res = acceptModules(sc, manifests, '3.2.0');
    expect(res.accepted.map((m) => m.id)).toEqual(['acme.notes.ui']);
    expect(res.rejected.map((r) => [r.id, r.reason.split(':')[0]])).toEqual([
      ['acme.notes.old', HOST_API_MISMATCH],
      ['other.ui', 'invalid_module'],
    ]);
  });

  it('takes meta defaults, and files only from web.file entries of the same manifest', () => {
    const withFile = makeModule('acme.notes.ui', '1.0.0', [], {}, { 'a.css': { text: 'a {}', mediaType: 'text/css' } });
    const dangling = makeModule('acme.notes.two', '1.0.0');
    // `files` that names an entry which is not a web.file, and one that is not in the manifest at all
    dangling.entry.meta!.set('files', new Map([['x.css', makeAsset('acme.other', 'text/css', 'x').entry.hash]]));
    const notFile = makeModule('acme.notes.three', '1.0.0');
    const other = makeAsset('acme.other', 'text/css', 'not a web file');
    notFile.entry.meta!.set('files', new Map([['a.css', other.entry.hash]]));
    const r = modulesOf('acme.notes', { assets: [...withFile.assets.map((a) => a.entry), dangling.entry, notFile.entry, other.entry] });
    expect(r.modules).toHaveLength(1);
    expect(r.modules[0]).toMatchObject({ id: 'acme.notes.ui', deps: [], load: 'eager' });
    expect([...r.modules[0].files.keys()]).toEqual(['a.css']);
    expect(r.modules[0].files.get('a.css')!.mediaType).toBe('text/css');
    expect(r.rejected.map((x) => x.id).sort()).toEqual(['acme.notes.three', 'acme.notes.two']);
    expect(r.rejected.every((x) => /web\.file entry/.test(x.reason))).toBe(true);
  });

  it('ignores a facet with a reserved ID', () => {
    const m = makeModule('acme.notes.ui', '1.0.0');
    const { sc, manifests } = schemaOf(['acme.notes', 1, { assets: [m.entry] }], ['acme.charts', 16, undefined]);
    expect(acceptModules(sc, manifests, '3.2.0')).toEqual({ accepted: [], rejected: [] });
  });
});

describe('fetching manifests and assets', () => {
  it('fetchManifest tells an invalid manifest from one that cannot be fetched', async () => {
    const good = makeBundle([makeAsset('web.file', 'text/css', 'a {}')]);
    const invalid = new TextEncoder().encode('not cbor at all');
    const bodies = new Map<string, Uint8Array>([
      [encodeHash(assetHash(good.manifest)), good.manifest],
      [encodeHash(assetHash(invalid)), invalid],
    ]);
    const fetchMock: FetchLike = async (url) => {
      const b = bodies.get(url.split('/sparrow/assets/')[1]);
      const headers = { get: (n: string) => (n === 'content-type' ? 'application/cbor' : null) };
      if (!b) return { ok: false, status: 404, headers, text: async () => 'not found', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
      return { ok: true, status: 200, headers, text: async () => '', json: async () => ({}), arrayBuffer: async () => b.slice().buffer };
    };
    const client = new WebClient({ baseUrl: 'https://example.com', fetch: fetchMock });
    expect((await client.fetchManifest(assetHash(good.manifest))).assets).toHaveLength(1);
    await expect(client.fetchManifest(assetHash(invalid))).rejects.toBeInstanceOf(InvalidManifestError);
    // not served at all: a fetch failure, not an invalid manifest
    const err = await client.fetchManifest(assetHash(new Uint8Array([7]))).catch((e) => e);
    expect(err).toMatchObject({ status: 404 });
    expect(assetUrl(assetHash(invalid))).toBe(`/sparrow/assets/${encodeHash(assetHash(invalid))}`);
    expect(decodeHash(encodeHash(good.ref))).toEqual(good.ref);
  });
});

describe('assets.json vectors', () => {
  const doc = JSON.parse(readFileSync(join(dirname(fileURLToPath(import.meta.url)), '../../../test-vectors/assets.json'), 'utf8')) as {
    vectors: Array<Record<string, unknown> & { name: string; type: string }>;
  };
  for (const v of doc.vectors) {
    it(v.name, () => {
      switch (v.type) {
        case 'manifest_case': {
          const b = cbor.fromHex(v.manifest_cbor as string);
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
          if (!m) break;
          const r = modulesOf(v.facet_name as string, m);
          expect(r.modules.map((x) => x.id).sort()).toEqual([...(v.client_uses as string[])].sort());
          expect(r.rejected.map((x) => x.id).sort()).toEqual([...(v.skipped_modules as string[])].sort());
          break;
        }
        case 'asset_reference': {
          const f = new FacetBuilder('acme.charts', '1.0.0', { id: 16 }).build();
          f.annotations['sparrow.assets'] = cbor.decode(cbor.fromHex(v.annotation_cbor as string));
          if (v.expected_ok) expect(cbor.toHex(facetManifestHash(f)!)).toBe(v.hash);
          else expect(() => facetManifestHash(f)).toThrow();
          break;
        }
        case 'module_scope':
          expect(moduleInFacet(v.facet_name as string, v.module_id as string)).toBe(v.expected_valid);
          break;
        case 'facet_web_keys': {
          const r = facetWebKeys(Object.keys(v.facet_annotations as object));
          expect(r.honoured.sort()).toEqual((v.honoured_web_keys as string[]).sort());
          expect(r.ignored.sort()).toEqual((v.ignored_web_keys as string[]).sort());
          break;
        }
        default:
          throw new Error(`unknown vector type ${v.type}`);
      }
    });
  }
});
