import { describe, expect, it } from 'vitest';
import { FacetBuilder, makeSchema, schema as spSchema } from '@aiviarium/sparrow';
import { WebClient, decodeHash, encodeHash, type FetchLike } from '../src/index.js';

describe('WebClient', () => {
  it('handles connect, refresh, schema hash verification, and HTTP errors', async () => {
    const fb = new FacetBuilder('acme.notes', '1.0.0', { id: 16 });
    const sc = makeSchema('app', '1.0.0', [fb.build()]);
    const scBytes = spSchema.encodeSchema(sc);
    const scHash = spSchema.schemaHash(sc);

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
        if (body.client?.name === 'refused') {
          return { ok: false, status: 403, headers, text: async () => 'refused', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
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
      return { ok: false, status: 404, headers, text: async () => 'not found', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
    };

    let token = 'bad';
    const client = new WebClient({
      baseUrl: 'https://example.com',
      fetch: fetchMock,
      authorize: ({ headers }) => {
        headers.Authorization = `Bearer ${token}`;
      },
    });

    await expect(client.connect({ name: 'test' })).rejects.toMatchObject({ status: 401 });
    token = 'alice';
    await expect(client.connect({ name: 'refused' })).rejects.toMatchObject({ status: 403 });

    const resp = await client.connect({ name: 'test' }, scHash);
    expect(resp.ticket).toBe('t1');
    expect(await client.refresh('wss://example.com/sparrow/ws')).toBe('new-ticket');

    const fetchedSchema = await client.fetchSchema(resp.schemaUrl, decodeHash(resp.schemaHash));
    expect(fetchedSchema.schema.facets[0].name).toBe('acme.notes');
    await expect(client.fetchSchema(resp.schemaUrl, new Uint8Array(33))).rejects.toThrow(/hash/);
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
