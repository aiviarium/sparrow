// A signed-module hub over in-memory sessions, shared by the hull tests: fetch and transport mocks, and hooks to
// inject the faults a real link has (a refused claim, a slow module download, a dropped link).
import {
  FacetBuilder,
  Session,
  T,
  field,
  list,
  stream,
  type Conn,
  cbor,
  makeSchema,
  memPair,
  schema as spSchema,
  sha256,
} from '@aiviarium/sparrow';
import { createPrivateKey, createPublicKey, sign as nodeSign } from 'node:crypto';
import { NODES_INTERFACE_HASH, encodeHash, fileHash, type FetchLike } from '../src/index.js';

export function rootKeys() {
  const seed = new Uint8Array(32).fill(9);
  const pkcs8 = Buffer.concat([Buffer.from('302e020100300506032b657004220420', 'hex'), seed]);
  const priv = createPrivateKey({ key: pkcs8, format: 'der', type: 'pkcs8' });
  const spki = createPublicKey(priv).export({ format: 'der', type: 'spki' });
  const pub = new Uint8Array(spki.subarray(spki.length - 32));
  const kid = sha256(pub).subarray(0, 16);
  return { priv, pub, kid };
}

export function makeSignedModule(
  id: string,
  version: string,
  deps: string[] = [],
  extra: Record<string, unknown> = {},
) {
  const { priv, kid } = rootKeys();
  const code = `// ${id}@${version}`;
  const bytes = new TextEncoder().encode(code);
  const hash = fileHash(bytes);
  const unsigned = {
    id,
    version,
    hash,
    url: `/sparrow/mods/${encodeHash(hash)}.js`,
    deps,
    hostApi: '^3.1',
    ...extra,
  };
  const sig = new Uint8Array(nodeSign(null, cbor.canonical(cbor.encode(['sparrow-module-v1', unsigned]), { noFloats: true }), priv));
  return {
    id,
    version,
    bytes,
    hash,
    rawEntry: { ...unsigned, sig: [kid, sig] },
  };
}

/** The facet a hub publishes for sparrow.nodes 1.0.0 under `id`, as the Go hub builds it. */
export function nodesFacet(id: number) {
  const b = new FacetBuilder('sparrow.nodes', '1.0.0', { id });
  const status = b.struct('NodeStatus', [field('offline', list(T.uint))], { id: 64 });
  b.service('Nodes').method('watch', T.unit, stream(status));
  return b.implementsInterface(NODES_INTERFACE_HASH).build();
}

/**
 * The state behind a test hub's sparrow.nodes watch: set() is the hub's offline list, and every open watch sends it
 * (the first one at once, the others whenever it changes), as a hub's watch does.
 */
export function nodeStatusSource() {
  let offline: number[] = [];
  let version = 0;
  const wake = new Set<() => void>();
  let watches = 0;
  return {
    /** How many watches are open now. */
    get watches() {
      return watches;
    },
    set(ids: number[]) {
      offline = [...ids].sort((a, b) => a - b);
      version++;
      for (const w of [...wake]) w();
    },
    handler: async function* (_input: unknown, ctx: { signal: AbortSignal }) {
      watches++;
      try {
        let seen = -1;
        while (!ctx.signal.aborted) {
          if (seen !== version) {
            seen = version;
            yield { offline: [...offline] };
          } else {
            await new Promise<void>((resolve) => {
              const done = () => {
                wake.delete(done);
                ctx.signal.removeEventListener('abort', done);
                resolve();
              };
              wake.add(done);
              ctx.signal.addEventListener('abort', done, { once: true });
            });
          }
        }
      } finally {
        watches--;
      }
    },
  };
}

export function buildTestServer(initialFacets: ReturnType<FacetBuilder['build']>[], topAnn: Record<string, unknown> = {}) {
  const webF = spSchema.webFacet();
  let currentSchema = makeSchema('app', '1.0.0', [webF, ...initialFacets], topAnn);
  const files = new Map<string, Uint8Array>();
  const nodes = nodeStatusSource();
  const rejectedReports: Array<string[]> = [];
  const authRefreshCalls: string[] = [];
  /** Fault hooks: each runs at its point in the connect and may wait on a gate or throw. */
  const faults: {
    /** The claim answer (POST /sparrow/connect). */
    claim?: () => void | Promise<void>;
    /** Refuse the claim with this HTTP status. */
    refuseClaim?: number;
    /** Opening the transport. */
    transport?: () => void | Promise<void>;
    /** Serving a module file. */
    file?: () => void | Promise<void>;
    /** The schema hash the claim advertises instead of the current one: a hub whose web endpoint is behind its sessions. */
    advertiseHash?: Uint8Array;
  } = {};
  let transports = 0;
  let activeSrv: Session | undefined;
  let ticketCounter = 0;

  const fetchMock: FetchLike = async (url, init) => {
    const headers = { get: () => null };
    if (url.endsWith('/sparrow/connect')) {
      await faults.claim?.();
      if (faults.refuseClaim) {
        return { ok: false, status: faults.refuseClaim, headers, text: async () => 'refused', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
      }
      const body = JSON.parse(init?.body ?? '{}');
      if (body.refresh) {
        return {
          ok: true,
          status: 200,
          headers,
          text: async () => '',
          json: async () => ({ ticket: `refreshed-${++ticketCounter}` }),
          arrayBuffer: async () => new ArrayBuffer(0),
        };
      }
      const scHash = faults.advertiseHash ?? spSchema.schemaHash(currentSchema);
      return {
        ok: true,
        status: 200,
        headers,
        text: async () => '',
        json: async () => ({
          ticket: `ticket-${++ticketCounter}`,
          ticketExpiresAt: '2026-11-28T20:00:00Z',
          sessionExpiresAt: '2026-11-29T04:00:00Z',
          endpoints: { websocket: 'wss://mock.local/sparrow/ws' },
          protocolVersions: [1],
          schemaHash: encodeHash(scHash),
          schemaUrl: `/sparrow/schema/${encodeHash(scHash)}`,
          serverCertificateHashes: null,
        }),
        arrayBuffer: async () => new ArrayBuffer(0),
      };
    }
    if (url.includes('/sparrow/mods/')) {
      await faults.file?.();
      const name = url.split('/sparrow/mods/')[1];
      const hs = name.split('.')[0];
      const bytes = files.get(hs);
      if (!bytes) {
        return { ok: false, status: 404, headers, text: async () => 'not found', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
      }
      return { ok: true, status: 200, headers, text: async () => '', json: async () => ({}), arrayBuffer: async () => bytes.slice().buffer };
    }
    return { ok: false, status: 404, headers, text: async () => 'not found', json: async () => ({}), arrayBuffer: async () => new ArrayBuffer(0) };
  };

  // Helper so Session.accept runs concurrently with Session.connect:
  const connectTransportConcurrent = async (): Promise<{ conn: Conn; binding: 'websocket'; endpoint: string }> => {
    await faults.transport?.();
    transports++;
    const [cliConn, srvConn] = memPair();
    const srvPromise = Session.accept(srvConn, {
      schema: currentSchema,
      props: { appName: 'Sparrow Test' },
      handlers: {
        'sparrow.web': {
          moduleRejected: (args: string[]) => {
            rejectedReports.push(args);
          },
        },
        'sparrow.nodes': { watch: nodes.handler },
        'feat.notes': {
          list: () => ['note-1', 'note-2'],
        },
      },
      onAuthRefresh: (_s, auth) => {
        authRefreshCalls.push(String(auth.credentials));
        return Math.floor(Date.now() / 1000) + 3600;
      },
    });
    // The hub refuses an optimistic start over a stale schema: that accept rejects, which the client side reports.
    void srvPromise.then(
      (s) => {
        activeSrv = s;
      },
      () => {},
    );
    return { conn: cliConn, binding: 'websocket' as const, endpoint: 'wss://mock.local/sparrow/ws' };
  };

  return {
    files,
    faults,
    /** The hub's sparrow.nodes status; the schema holds the facet only when the test adds nodesFacet(). */
    nodes,
    /** The hash of the schema the hub serves now. */
    get schemaHash(): Uint8Array {
      return spSchema.schemaHash(currentSchema);
    },
    /** How many transports the hull opened. */
    get transports() {
      return transports;
    },
    rejectedReports,
    authRefreshCalls,
    fetchMock,
    connectTransport: connectTransportConcurrent,
    get session(): Session | undefined {
      return activeSrv;
    },
    async updateSchema(nextFacets: ReturnType<FacetBuilder['build']>[], nextTopAnn: Record<string, unknown> = {}) {
      currentSchema = makeSchema('app', '1.0.0', [webF, ...nextFacets], nextTopAnn);
      if (activeSrv) await activeSrv.updateSchema(currentSchema);
    },
    addFile(hash: Uint8Array, bytes: Uint8Array) {
      files.set(encodeHash(hash), bytes);
    },
    /** Ends the hub's side of the current session, as a dropped link does. */
    async dropLink() {
      const s = activeSrv;
      activeSrv = undefined;
      if (s) await s.close();
    },
    async closeServer() {
      if (activeSrv) await activeSrv.close();
    },
  };
}

