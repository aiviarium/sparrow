import { describe, expect, it } from 'vitest';
import { readFileSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { fileURLToPath } from 'node:url';
import { FacetBuilder, cbor, makeSchema, schema as spSchema } from '@aiviarium/sparrow';
import {
  HOST_API_MISMATCH,
  HttpError,
  WebClient,
  acceptModules,
  decodeModuleEntry,
  facetWebKeys,
  moduleInFacet,
  decodeHash,
  encodeHash,
  extractSchemaModules,
  extractTopLevelWeb,
  fileHash,
  parseRange,
  rangeContains,
  type FetchLike,
} from '../src/index.js';

function moduleEntry(id: string, version: string, code: string, extra: Record<string, unknown> = {}) {
  const hash = fileHash(new TextEncoder().encode(code));
  return { id, version, hash, url: `/sparrow/mods/${encodeHash(hash)}.js`, deps: [], hostApi: '^3.1', ...extra };
}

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
    const modHash = fileHash(modBytes);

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
      if (url.includes('/sparrow/mods/bad')) {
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

    const fetchedFile = await client.fetchFile(`/sparrow/mods/${encodeHash(modHash)}.js`, modHash);
    expect(fetchedFile.bytes).toEqual(modBytes);
    await expect(client.fetchFile('/sparrow/mods/bad.js', modHash)).rejects.toThrow(/hash/);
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

describe('acceptModules & scoping', () => {
  it('accepts modules, rejects hostApi mismatch and out-of-scope modules', () => {
    const m1 = moduleEntry('acme.notes.ui', '1.0.0', 'export default () => {}');
    const m2 = moduleEntry('acme.notes.old', '1.0.0', 'export default () => {}', { hostApi: '^1.0' });
    const m3 = moduleEntry('other.ui', '1.0.0', 'export default () => {}');
    const fb1 = new FacetBuilder('acme.notes', '1.0.0', { id: 16, annotations: { 'web.modules': [m1, m2] } });
    const fb2 = new FacetBuilder('acme.bad', '1.0.0', { id: 17, annotations: { 'web.modules': [m3] } });
    const sc = spSchema.decodeSchema(
      spSchema.encodeSchema(makeSchema('app', '1.0.0', [fb1.build(), fb2.build()], { 'web.apply': 'prompt', 'web.title': 'Demo' })),
    );

    const top = extractTopLevelWeb(sc);
    expect(top.apply).toBe('prompt');
    expect(top.config).toEqual({ 'web.title': 'Demo' });

    const extracted = extractSchemaModules(sc);
    expect(extracted.entries).toHaveLength(2);
    expect(extracted.rejected).toHaveLength(1);

    const res = acceptModules(sc, '3.2.0');
    expect(res.accepted.map((m) => m.id)).toEqual(['acme.notes.ui']);
    expect(res.rejected.map((r) => r.reason)).toContain(HOST_API_MISMATCH);
  });
});

describe('web.json vectors', () => {
  const doc = JSON.parse(readFileSync(join(dirname(fileURLToPath(import.meta.url)), '../../../test-vectors/web.json'), 'utf8')) as {
    vectors: Array<Record<string, unknown> & { name: string; type: string }>;
  };
  for (const v of doc.vectors) {
    it(v.name, () => {
      switch (v.type) {
        case 'module': {
          const e = decodeModuleEntry(cbor.fromHex(v.entry_cbor as string), 'acme.charts');
          expect(cbor.toHex(e.hash)).toBe(v.file_hash);
          expect(cbor.toHex(fileHash(new TextEncoder().encode(v.file_utf8 as string)))).toBe(v.file_hash);
          break;
        }
        case 'file_hash':
          expect(cbor.toHex(fileHash(new TextEncoder().encode(v.file_utf8 as string)))).toBe(v.hash);
          break;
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
