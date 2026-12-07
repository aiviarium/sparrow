// A module-serving hub over in-memory sessions, shared by the hull tests: fetch and transport mocks, and hooks to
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
} from '@aiviarium/sparrow';
import {
  KIND_FILE,
  KIND_MODULE,
  NODES_INTERFACE_HASH,
  assetHash,
  encodeHash,
  encodeManifest,
  type AssetEntry,
  type FetchLike,
} from '../src/index.js';

/** A file a hub serves by its hash: its manifest entry and its bytes. */
export interface TestAsset {
  entry: AssetEntry;
  bytes: Uint8Array;
}

export function makeAsset(kind: string, mediaType: string, text: string, name?: string, meta?: Record<string, unknown>): TestAsset {
  const bytes = new TextEncoder().encode(text);
  const entry: AssetEntry = { hash: assetHash(bytes), kind, mediaType, size: bytes.length };
  if (name) entry.name = name;
  if (meta) entry.meta = new Map(Object.entries(meta));
  return { entry, bytes };
}

/**
 * A web module of a manifest. `extra` goes into the entry's meta (hostApi, load, ...); `files` are the web.file
 * entries the module reaches by path, and `assets` lists them all with the module (what a manifest holds).
 */
export function makeModule(
  id: string,
  version: string,
  deps: string[] = [],
  extra: Record<string, unknown> = {},
  files: Record<string, { text: string; mediaType: string }> = {},
) {
  const bytes = new TextEncoder().encode(`// ${id}@${version}`);
  const fileAssets = Object.entries(files).map(([path, f]) => [path, makeAsset(KIND_FILE, f.mediaType, f.text)] as const);
  const meta: Record<string, unknown> = { version, deps, hostApi: '^3.1', ...extra };
  if (fileAssets.length > 0) meta.files = new Map(fileAssets.map(([path, a]) => [path, a.entry.hash]));
  const entry: AssetEntry = {
    hash: assetHash(bytes),
    kind: KIND_MODULE,
    mediaType: 'text/javascript',
    size: bytes.length,
    name: id,
    meta: new Map(Object.entries(meta)),
  };
  const assets: TestAsset[] = [{ entry, bytes }, ...fileAssets.map(([, a]) => a)];
  return { id, version, bytes, hash: entry.hash, entry, ...makeBundle(assets) };
}

/**
 * A manifest of assets: `ref` is the sparrow.assets annotation value of a facet that brings them, and `serve` is
 * everything a hub serves for it (the assets and the manifest itself).
 */
export function makeBundle(assets: readonly TestAsset[]) {
  const manifest = encodeManifest({ assets: assets.map((a) => a.entry) });
  const ref = assetHash(manifest);
  const serve: TestAsset[] = [...assets, { entry: { hash: ref, kind: 'sparrow.manifest', mediaType: 'application/cbor', size: manifest.length }, bytes: manifest }];
  return { assets, ref, manifest, serve };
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
  let currentSchema = makeSchema('app', '1.0.0', initialFacets, topAnn);
  const files = new Map<string, Uint8Array>();
  /** The asset hashes fetched, in order, as base64url. */
  const assetFetches: string[] = [];
  const nodes = nodeStatusSource();
  const authRefreshCalls: string[] = [];
  /** Fault hooks: each runs at its point in the connect and may wait on a gate or throw. */
  const faults: {
    /** The claim answer (POST /sparrow/connect). */
    claim?: () => void | Promise<void>;
    /** Refuse the claim with this HTTP status. */
    refuseClaim?: number;
    /** Opening the transport. */
    transport?: () => void | Promise<void>;
    /** Serving an asset. */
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
    if (url.includes('/sparrow/assets/')) {
      await faults.file?.();
      assetFetches.push(url.split('/sparrow/assets/')[1]);
      const bytes = files.get(url.split('/sparrow/assets/')[1]);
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
    assetFetches,
    /** Serves what a bundle or module brings (makeBundle, makeModule). */
    serve(b: { serve: readonly TestAsset[] }): void {
      for (const a of b.serve) files.set(encodeHash(a.entry.hash), a.bytes);
    },
    /** Serves raw bytes as the manifest of a hash, whatever they are (to test manifests that are not valid). */
    serveRaw(bytes: Uint8Array): Uint8Array {
      const h = assetHash(bytes);
      files.set(encodeHash(h), bytes);
      return h;
    },
    authRefreshCalls,
    fetchMock,
    connectTransport: connectTransportConcurrent,
    get session(): Session | undefined {
      return activeSrv;
    },
    async updateSchema(nextFacets: ReturnType<FacetBuilder['build']>[], nextTopAnn: Record<string, unknown> = {}) {
      currentSchema = makeSchema('app', '1.0.0', nextFacets, nextTopAnn);
      if (activeSrv) await activeSrv.updateSchema(currentSchema);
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

