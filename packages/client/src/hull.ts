// The minimal, design-agnostic empty hull and glue kernel (sparrow.streams.selection,
// sparrow.session.optimistic, sparrow.session.control, sparrow.web and sparrow.hub.composition). Connects to a Sparrow hub, verifies and topologically
// loads signed ESM modules (including a primary shell module and dynamically
// dialed-in feature modules), reconciles live SchemaUpdates, and provides a
// shared runtime bag + capability registry without imposing UI or CSS opinions.

import {
  Session,
  SparrowError,
  Status,
  cbor,
  realClock,
  type Clock,
  type Conn,
  type Facet,
  type Params,
  type Schema,
} from '@aiviarium/sparrow';
import { NODES_FACET_NAME, watchNodeStatus } from './nodes.js';
import { type SignatureVerifier } from './signing.js';
import {
  MemorySnapshotStore,
  Snapshots,
  createSnapshot,
  decodeSnapshotProps,
  verifySnapshot,
  type Snapshot,
  type SnapshotStore,
} from './snapshot.js';
import {
  connectBrowserTransport,
  type BrowserTransportOptions,
  type BrowserTransportResult,
  type TransportEndpoints,
} from './transport.js';
import {
  MODS_PATH,
  ModuleLoader,
  WebClient,
  decodeHash,
  encodeHash,
  extractTopLevelWeb,
  moduleFiles,
  type ApplyMode,
  type ClientInfo,
  type FetchLike,
  type ScopedRoots,
  type ModuleEntry,
  type ModuleRejection,
  type WebClientOptions,
} from './web.js';

export type ConnectionStatus = 'disconnected' | 'connecting' | 'connected' | 'offline' | 'stopped';

export interface ConnectionState {
  status: ConnectionStatus;
  binding?: 'webtransport' | 'websocket' | 'custom';
  endpoint?: string;
  session?: Session;
  error?: Error;
}

export type ModuleDisposer = void | (() => void | Promise<void>) | { dispose?: () => void | Promise<void> };
export type ModuleFactory = (host: ModuleHost) => ModuleDisposer | Promise<ModuleDisposer>;

export type ModuleImporter = (
  entry: ModuleEntry,
  bytes: Uint8Array,
  assets: ModuleAssets,
) => Promise<ModuleFactory | { default: ModuleFactory }>;

export interface LoadedModuleInfo {
  id: string;
  version: string;
  facet: string;
  hash: Uint8Array;
  load: 'eager' | 'lazy';
  /** Where the module came from: the hub's schema (web.modules), or the page itself (mountLocal). */
  source: 'hub' | 'local';
}

export interface PendingUpdateInfo {
  apply: ApplyMode;
  schema: Schema;
  hash: Uint8Array;
  accepted: ModuleEntry[];
  rejected: ModuleRejection[];
}

export interface ModuleAssets {
  get(path: string): Promise<Uint8Array>;
  url(path: string): Promise<string>;
}

/** What waitReady waits under: an abort signal and/or a deadline, both ending the wait with an `unavailable` error. */
export interface WaitReadyOptions {
  signal?: AbortSignal;
  /** How long to wait for the connection; default HullOptions.readyTimeoutMs (15 s). */
  timeoutMs?: number;
}

export interface ModuleHost {
  readonly module: {
    readonly id: string;
    readonly version: string;
    readonly facet: string;
    readonly entry: ModuleEntry;
  };
  /** The session, once it is ready (connected, with the schema reconciled); undefined while connecting, offline or down. */
  readonly session: Session | undefined;
  /** Resolves the ready session, waiting for the connection up to the deadline instead of throwing while it comes up. */
  waitReady(opts?: WaitReadyOptions): Promise<Session>;
  readonly schema: Schema;
  readonly props: Readonly<Record<string, unknown>>;
  readonly config: Readonly<Record<string, unknown>>;
  /** Host-embedded shared runtimes (e.g. SolidJS), frozen so modules never bundle duplicates (sparrow.web.modules). */
  readonly shared: Readonly<Record<string, unknown>>;
  facets(): Facet[];
  facet(nameOrId: string | number): Facet | undefined;
  implementationsOf(interfaceHash: Uint8Array): Facet[];
  defaultFor(interfaceHash: Uint8Array): Facet | undefined;
  provide<T>(key: string, value: T): () => void;
  get<T>(key: string): T | undefined;
  onCapability<T>(key: string, cb: (value: T | undefined) => void): () => void;
  readonly assets: ModuleAssets;
  loadLazy(id: string): Promise<LoadedModuleInfo>;
  onSchemaChange(cb: (schema: Schema) => void): () => void;
  onConnectionChange(cb: (state: ConnectionState) => void): () => void;
  /**
   * Whether the hub reports a facet offline (sparrow.nodes): by ID, or by name in the current schema. A facet the
   * hub does not list, one the schema does not hold, and every facet while there is no connection, are not offline.
   */
  isOffline(facet: number | string): boolean;
  /** Called with the set of offline facet IDs each time it changes, and with an empty set when the connection drops. */
  onNodeStatusChange(cb: (offline: ReadonlySet<number>) => void): () => void;
  onDispose(cb: () => void | Promise<void>): () => void;
}

/**
 * Design-agnostic capability bus: lets a baked-in shell or a primary shell
 * module expose its contribution API (e.g. routes, nav, panels) to dialed-in
 * feature modules without coupling the hull to any UI framework.
 */
export class CapabilityRegistry {
  private readonly values = new Map<string, unknown>();
  private readonly listeners = new Map<string, Set<(value: unknown) => void>>();

  provide<T>(key: string, value: T): () => void {
    this.values.set(key, value);
    this.emit(key, value);
    let active = true;
    return () => {
      if (!active) return;
      active = false;
      if (this.values.get(key) === value) {
        this.values.delete(key);
        this.emit(key, undefined);
      }
    };
  }

  get<T>(key: string): T | undefined {
    return this.values.get(key) as T | undefined;
  }

  has(key: string): boolean {
    return this.values.has(key);
  }

  on<T>(key: string, cb: (value: T | undefined) => void): () => void {
    let set = this.listeners.get(key);
    if (!set) {
      set = new Set();
      this.listeners.set(key, set);
    }
    const fn = cb as (value: unknown) => void;
    set.add(fn);
    if (this.values.has(key)) {
      cb(this.values.get(key) as T);
    }
    return () => {
      set?.delete(fn);
      if (set && set.size === 0) this.listeners.delete(key);
    };
  }

  private emit(key: string, value: unknown): void {
    const set = this.listeners.get(key);
    if (!set) return;
    for (const fn of [...set]) {
      fn(value);
    }
  }
}

export interface HullOptions {
  baseUrl: string;
  hostApi: string;
  client?: Omit<ClientInfo, 'hostApi'>;
  rootKeys: readonly Uint8Array[];
  /** Keys trusted only for modules whose facet starts with a prefix: one hub's publisher, not every hub's. */
  scopedRootKeys?: readonly ScopedRoots[];
  allowUnsigned?: boolean;
  shared?: Record<string, unknown>;
  authorize?: WebClientOptions['authorize'];
  credentials?: WebClientOptions['credentials'];
  fetch?: FetchLike;
  snapshotStore?: SnapshotStore;
  importer?: ModuleImporter;
  connectTransport?: (endpoints: TransportEndpoints, opts: BrowserTransportOptions) => Promise<BrowserTransportResult>;
  serverCertificateHashes?: Uint8Array[];
  WebSocket?: BrowserTransportOptions['WebSocket'];
  WebTransport?: BrowserTransportOptions['WebTransport'];
  webTransportTimeoutMs?: number;
  optimistic?: boolean;
  /**
   * Reconnect after a drop (default on). Delays grow from minDelayMs (default 500) by doubling to maxDelayMs
   * (default 30 s), each with jitter, and start over after a successful connect.
   */
  reconnect?: boolean | { minDelayMs?: number; maxDelayMs?: number };
  /** The default deadline of waitReady; default 15 s. */
  readyTimeoutMs?: number;
  /** The jitter source of the reconnect delay, in [0, 1); default Math.random. */
  random?: () => number;
  now?: () => number;
  clock?: Clock;
  verify?: SignatureVerifier;
  onUpdateAvailable?: (info: PendingUpdateInfo) => void;
  onModulesChanged?: (modules: LoadedModuleInfo[]) => void;
  onModuleError?: (err: { id: string; version: string; reason: string; error?: unknown }) => void;
  /** Called after every schema with the modules the loader refused (an empty list once none are). */
  onModulesRejected?: (rejected: ModuleRejection[]) => void;
  onConnectionChange?: (state: ConnectionState) => void;
  onSchemaChange?: (schema: Schema) => void;
}

const MIME_BY_EXT: Record<string, string> = {
  js: 'text/javascript',
  mjs: 'text/javascript',
  css: 'text/css',
  json: 'application/json',
  svg: 'image/svg+xml',
  wasm: 'application/wasm',
};

function mimeForPath(p: string): string {
  const clean = p.split('?')[0].split('#')[0];
  const dot = clean.lastIndexOf('.');
  const ext = dot > 0 ? clean.slice(dot + 1).toLowerCase() : '';
  return MIME_BY_EXT[ext] ?? 'application/octet-stream';
}

/** Default browser ESM importer using hash-verified blob: URLs (sparrow.web.snapshots). */
export const blobModuleImporter: ModuleImporter = async (_entry, bytes) => {
  const URLCtor = (globalThis as { URL?: { createObjectURL?: (b: unknown) => string; revokeObjectURL?: (u: string) => void } }).URL;
  const BlobCtor = (globalThis as { Blob?: new (parts: unknown[], opts?: { type?: string }) => unknown }).Blob;
  if (!URLCtor?.createObjectURL || !BlobCtor) {
    throw new Error('hull: blob: URL import is unavailable in this environment; pass opts.importer');
  }
  const url = URLCtor.createObjectURL(new BlobCtor([bytes], { type: 'text/javascript' }));
  try {
    return (await import(/* @vite-ignore */ url)) as ModuleFactory | { default: ModuleFactory };
  } finally {
    URLCtor.revokeObjectURL?.(url);
  }
};

/**
 * A module the page brings with it rather than one the hub serves: the client app's own shell or an integration it
 * ships. It gets the same ModuleHost as a served module, without the signing, fetching or reconciling: a schema
 * change never disposes it, and stop() does.
 */
export interface LocalModule {
  id: string;
  version: string;
  /** The facet it works for, as the page picked it (host.module.facet). */
  facet: string;
  register: ModuleFactory;
  /** What host.loadLazy(id) resolves for this module; ids not listed fall through to the hub's lazy modules. */
  lazy?: Readonly<Record<string, () => Promise<ModuleFactory | { default: ModuleFactory }>>>;
}

interface ActiveModule {
  entry: ModuleEntry;
  disposers: Array<() => void | Promise<void>>;
  deps: string[];
  source: 'hub' | 'local';
}

/** A module's identity in the hull's one registry: its facet and its id. A hub's module and a local one meet here. */
const moduleKey = (facet: string, id: string) => `${facet}\u0000${id}`;

interface PendingSnapshotUpdate {
  apply: ApplyMode;
  schema: Schema;
  props: Record<string, unknown>;
  accepted: ModuleEntry[];
  rejected: ModuleRejection[];
  files: Map<string, Uint8Array>;
  snapshot: Snapshot;
}

function sameBytes(a: Uint8Array, b: Uint8Array): boolean {
  return cbor.bytesEqual(a, b);
}

/**
 * Topologically orders modules so every dependency loads before its dependents.
 * Reports modules with missing dependencies or dependency cycles.
 */
function topoOrder(entries: readonly ModuleEntry[]): {
  ordered: ModuleEntry[];
  bad: Array<{ entry: ModuleEntry; reason: string }>;
} {
  const byId = new Map<string, ModuleEntry>();
  const duplicates: Array<{ entry: ModuleEntry; reason: string }> = [];
  for (const e of entries) {
    if (byId.has(e.id)) {
      duplicates.push({ entry: e, reason: 'duplicate_module_id' });
    } else {
      byId.set(e.id, e);
    }
  }

  const state = new Map<string, 'visiting' | 'visited' | 'failed'>();
  const ordered: ModuleEntry[] = [];
  const bad: Array<{ entry: ModuleEntry; reason: string }> = [...duplicates];

  const visit = (id: string, stack: string[]): boolean => {
    const st = state.get(id);
    if (st === 'visited') return true;
    if (st === 'failed') return false;
    if (st === 'visiting') return false;
    const entry = byId.get(id);
    if (!entry) return false;

    state.set(id, 'visiting');
    for (const dep of entry.deps) {
      if (stack.includes(dep) || dep === id) {
        state.set(id, 'failed');
        bad.push({ entry, reason: 'dependency_cycle' });
        return false;
      }
      if (!byId.has(dep)) {
        state.set(id, 'failed');
        bad.push({ entry, reason: `missing_dependency: ${dep}` });
        return false;
      }
      if (!visit(dep, [...stack, id])) {
        state.set(id, 'failed');
        bad.push({ entry, reason: `failed_dependency: ${dep}` });
        return false;
      }
    }
    state.set(id, 'visited');
    ordered.push(entry);
    return true;
  };

  for (const e of byId.values()) {
    visit(e.id, []);
  }

  return { ordered, bad };
}

export class Hull {
  readonly capabilities = new CapabilityRegistry();
  readonly shared: Readonly<Record<string, unknown>>;
  readonly web: WebClient;

  private readonly opts: HullOptions;
  private readonly store: SnapshotStore;
  private readonly importer: ModuleImporter;
  private readonly clock: Clock;
  private readonly nowMs: () => number;
  private readonly connectTransportFn: NonNullable<HullOptions['connectTransport']>;
  private readonly transportPref = new Map<string, 'webtransport' | 'websocket'>();

  private snapshots = new Snapshots();
  private loader: ModuleLoader;
  private rejected: ModuleRejection[] = [];
  private currentSchema: Schema = { format: 2, name: '', version: '', facets: [], annotations: {} };
  private currentProps: Record<string, unknown> = {};
  private currentConfig: Record<string, unknown> = {};
  private currentAccepted = new Map<string, ModuleEntry>();
  private currentFiles = new Map<string, Uint8Array>();
  /**
   * Every mounted module, the hub's and the page's, by identity (moduleKey), in mount order. A hub module with the
   * identity of a local one replaces it while the hub offers it; the local one mounts again when it goes.
   */
  private modules = new Map<string, ActiveModule>();
  /** The modules mounted with mountLocal, mounted now or replaced by the hub's, by identity. */
  private localSpecs = new Map<string, LocalModule>();
  private moduleListeners = new Set<(modules: LoadedModuleInfo[]) => void>();
  private pendingUpdate?: PendingSnapshotUpdate;

  private connState: ConnectionState = { status: 'disconnected' };
  /** The session of the current connection, set from the handshake on; `session` exposes it only once it is ready. */
  private activeSession?: Session;
  private reconnectAttempts = 0;
  /** An attempt failed and none is scheduled (reconnect is off). */
  private gaveUp = false;
  private activeEndpoint?: string;
  private activeBinding?: 'webtransport' | 'websocket' | 'custom';
  private refreshInFlight = false;
  private knownParams?: Params;
  private consecutiveOptFailures = 0;
  private hasBootedSession = false;
  private stopped = false;
  private started = false;
  private reconnectTimer?: unknown;
  private reconcileChain: Promise<void> = Promise.resolve();
  private schemaListeners = new Set<(schema: Schema) => void>();
  private connListeners = new Set<(state: ConnectionState) => void>();
  /** The offline facet IDs of the last sparrow.nodes status, kept as sent: IDs the schema does not list yet stay. */
  private offlineIds: ReadonlySet<number> = new Set();
  private nodeListeners = new Set<(offline: ReadonlySet<number>) => void>();
  private nodeWatch?: { session: Session; facetId: number | undefined; stop: () => void };

  constructor(opts: HullOptions) {
    this.opts = opts;
    this.shared = Object.freeze({ ...(opts.shared ?? {}) });
    this.web = new WebClient({
      baseUrl: opts.baseUrl,
      fetch: opts.fetch,
      authorize: opts.authorize,
      credentials: opts.credentials,
    });
    this.store = opts.snapshotStore ?? new MemorySnapshotStore();
    this.importer = opts.importer ?? blobModuleImporter;
    this.clock = opts.clock ?? realClock;
    this.nowMs = opts.now ?? (() => this.clock.now());
    this.connectTransportFn = opts.connectTransport ?? connectBrowserTransport;
    this.loader = new ModuleLoader({
      roots: opts.rootKeys,
      scopedRoots: opts.scopedRootKeys,
      hostApi: opts.hostApi,
      state: { rollback: this.snapshots.rollback, revocation: this.snapshots.revocation },
      nowSeconds: () => Math.floor(this.nowMs() / 1000),
      allowUnsigned: opts.allowUnsigned,
      verify: opts.verify,
    });
  }

  get state(): ConnectionState {
    return this.connState;
  }

  /** The session once it is ready: connected, with the schema reconciled. Never a half-open one. */
  get session(): Session | undefined {
    return this.connState.status === 'connected' ? this.connState.session : undefined;
  }

  /**
   * Resolves the ready session. Callers wait for the connection here instead of failing with `unavailable` while a
   * link comes up or comes back. It rejects with `unavailable` once the deadline passes or the signal aborts (the
   * message says what it waited for), at once when the hull is stopped, or when it is down for good (reconnect is off).
   * It never retries a call: writes stay the caller's decision.
   */
  waitReady(opts: WaitReadyOptions = {}): Promise<Session> {
    const ready = this.session;
    if (ready) return Promise.resolve(ready);
    const timeoutMs = opts.timeoutMs ?? this.opts.readyTimeoutMs ?? 15_000;
    return new Promise<Session>((resolve, reject) => {
      let timer: unknown;
      let off = () => {};
      const settle = (done: () => void) => {
        this.clock.clearTimeout(timer);
        off();
        opts.signal?.removeEventListener('abort', onAbort);
        done();
      };
      const fail = (why: string) => settle(() => reject(new SparrowError(Status.unavailable, why, undefined, { notDispatched: true })));
      const onAbort = () => fail(`gave up waiting for the hub (${this.describeWait()}): aborted`);
      off = this.onConnectionChange((st) => {
        if (st.status === 'connected' && st.session) settle(() => resolve(st.session!));
        else if (st.status === 'stopped') fail('the hull is stopped');
        else if (this.isDownForGood()) fail(`not connected and not reconnecting (${this.describeWait()})`);
      });
      if (opts.signal?.aborted) return onAbort();
      opts.signal?.addEventListener('abort', onAbort, { once: true });
      if (this.stopped) return fail('the hull is stopped');
      if (this.isDownForGood()) return fail(`not connected and not reconnecting (${this.describeWait()})`);
      timer = this.clock.setTimeout(() => fail(`timed out after ${timeoutMs} ms waiting for the hub (${this.describeWait()})`), timeoutMs);
    });
  }

  /** What a waiter is waiting for, for its error: the state and the last failure. */
  private describeWait(): string {
    const { status, error } = this.connState;
    return error ? `${status}: ${error.message}` : status;
  }

  /** The link dropped or never came up and reconnect is off, so nothing will connect it. */
  private isDownForGood(): boolean {
    return this.gaveUp && !this.stopped;
  }

  get schema(): Schema {
    return this.currentSchema;
  }

  get props(): Readonly<Record<string, unknown>> {
    return this.currentProps;
  }

  get config(): Readonly<Record<string, unknown>> {
    return this.currentConfig;
  }

  get snapshotState(): Snapshots {
    return this.snapshots;
  }

  /** The modules the last schema offered that the loader refused, with why (for example unknown_key). */
  rejectedModules(): ModuleRejection[] {
    return [...this.rejected];
  }

  /** Every module mounted now, the hub's and the page's (see `source`), in mount order. */
  loadedModules(): LoadedModuleInfo[] {
    return [...this.modules.values()].map(infoOf);
  }

  /** Calls cb with loadedModules() each time a module mounts or goes. */
  onModulesChange(cb: (modules: LoadedModuleInfo[]) => void): () => void {
    this.moduleListeners.add(cb);
    return () => this.moduleListeners.delete(cb);
  }

  private modulesChanged(): void {
    const now = this.loadedModules();
    for (const cb of [...this.moduleListeners]) cb(now);
    this.opts.onModulesChanged?.(now);
  }

  /** The hub's module with this id, if it is mounted. */
  private hubModule(id: string): ActiveModule | undefined {
    for (const m of this.modules.values()) if (m.source === 'hub' && m.entry.id === id) return m;
    return undefined;
  }

  private hubModuleCount(): number {
    let n = 0;
    for (const m of this.modules.values()) if (m.source === 'hub') n++;
    return n;
  }

  /** Starts the hull: boots from any verified offline snapshot, then connects online. */
  async start(): Promise<void> {
    if (this.started) return;
    this.started = true;
    this.stopped = false;
    await this.bootOfflineSnapshot();
    if (this.stopped) return;
    await this.connectOnce(true);
  }

  /** Stops the hull, closes any active session, and disposes all loaded modules. */
  async stop(): Promise<void> {
    this.stopped = true;
    if (this.reconnectTimer !== undefined) {
      this.clock.clearTimeout(this.reconnectTimer);
      this.reconnectTimer = undefined;
    }
    const s = this.activeSession;
    this.activeSession = undefined;
    if (s && s.isOpen) {
      await s.close(Status.going_away, 'client stopped');
    }
    await this.reconcileChain;
    this.localSpecs.clear();
    await this.disposeAllModules();
    this.modulesChanged();
    this.setConnState({ status: 'stopped' });
  }

  /** Applies a queued update when web.apply is "prompt" or "reload". */
  async applyPendingUpdate(): Promise<void> {
    const p = this.pendingUpdate;
    if (!p) return;
    this.pendingUpdate = undefined;
    await this.commitReconcile(p);
  }

  /** Loads an accepted lazy module (and its accepted dependencies) on demand. */
  async loadLazy(id: string): Promise<LoadedModuleInfo> {
    const mounted = this.hubModule(id);
    if (mounted) return infoOf(mounted);
    const entry = this.currentAccepted.get(id);
    if (!entry) throw new Error(`hull: module ${JSON.stringify(id)} is not present in the current schema`);

    // Gather transitive dependencies.
    const needed = new Map<string, ModuleEntry>();
    const gather = (cur: ModuleEntry) => {
      if (needed.has(cur.id)) return;
      needed.set(cur.id, cur);
      for (const depId of cur.deps) {
        const dep = this.currentAccepted.get(depId);
        if (!dep) throw new Error(`hull: missing dependency ${JSON.stringify(depId)} for ${JSON.stringify(cur.id)}`);
        gather(dep);
      }
    };
    gather(entry);

    const { ordered, bad } = topoOrder([...needed.values()]);
    if (bad.length > 0) {
      throw new Error(`hull: cannot load ${id}: ${bad[0].reason}`);
    }

    // Ensure files are fetched & verified.
    const accepted = this.currentAccepted;
    await this.ensureFiles(ordered, this.currentFiles);
    for (const e of ordered) {
      // A schema that came while the files were fetched decides what loads, and the hull may have stopped.
      if (this.stopped || this.currentAccepted !== accepted) throw new Error(`hull: ${id} was not loaded: the schema changed while it loaded`);
      if (!this.hubModule(e.id)) {
        await this.loadOneModule(e, this.currentFiles);
      }
    }
    this.modulesChanged();
    const loaded = this.hubModule(id);
    if (!loaded) throw new Error(`hull: ${id} was not loaded`);
    return infoOf(loaded);
  }

  /**
   * Runs a module the page provides (LocalModule) with a ModuleHost and returns a function that disposes it. The
   * same id may be mounted once per facet. host.loadLazy(id) for an id in m.lazy mounts that factory once, for the
   * same facet, and disposes it with this module. A module the hub serves for the same facet with the same id
   * replaces it while the hub offers it: it is not run then, or disposed when that module comes, and runs again when
   * the hub's goes.
   */
  async mountLocal(m: LocalModule): Promise<() => Promise<void>> {
    const key = moduleKey(m.facet, m.id);
    if (this.localSpecs.has(key)) throw new Error(`hull: ${m.id} is already mounted for ${JSON.stringify(m.facet)}`);
    this.localSpecs.set(key, m);
    const unmount = async () => {
      if (this.localSpecs.get(key) !== m) return;
      this.localSpecs.delete(key);
      if (this.modules.get(key)?.source !== 'local') return;
      await this.unmountLocal(key);
      this.modulesChanged();
    };
    if (this.modules.get(key)?.source === 'hub') return unmount;
    try {
      await this.startLocal(key, m);
    } catch (err) {
      this.localSpecs.delete(key);
      throw err;
    }
    this.modulesChanged();
    return unmount;
  }

  /** Runs a local module under its identity, with its lazy modules loaded on demand. */
  private async startLocal(key: string, m: LocalModule): Promise<void> {
    const lazyKeys: string[] = [];
    const lazyLoads = new Map<string, Promise<LoadedModuleInfo>>();
    let self: ActiveModule | undefined;
    const loadLazy = (id: string): Promise<LoadedModuleInfo> => {
      const load = m.lazy?.[id];
      if (!load) return this.loadLazy(id);
      let p = lazyLoads.get(id);
      if (!p) {
        p = (async () => {
          const loaded = await load();
          // The module may have gone while its lazy part was imported: then nothing is left mounted.
          const gone = () => this.modules.get(key) !== self;
          if (gone()) throw new Error(`hull: ${m.id} was unmounted while ${id} loaded`);
          const factory = typeof loaded === 'function' ? loaded : loaded.default;
          const lazyKey = moduleKey(m.facet, id);
          await this.runLocal(lazyKey, { id, version: m.version, facet: m.facet, register: factory }, 'lazy', loadLazy);
          if (gone()) {
            await this.unmountLocal(lazyKey);
            throw new Error(`hull: ${m.id} was unmounted while ${id} loaded`);
          }
          lazyKeys.push(lazyKey);
          this.modulesChanged();
          return infoOf(this.modules.get(lazyKey)!);
        })();
        p.catch(() => lazyLoads.delete(id));
        lazyLoads.set(id, p);
      }
      return p;
    };
    await this.runLocal(key, m, 'eager', loadLazy);
    self = this.modules.get(key)!;
    self.disposers.unshift(async () => {
      for (const k of lazyKeys.reverse()) await this.unmountLocal(k);
    });
  }

  /** The modules mounted with mountLocal that run now, in mount order: loadedModules() with source "local". */
  localModules(): LoadedModuleInfo[] {
    return this.loadedModules().filter((m) => m.source === 'local');
  }

  private async runLocal(
    key: string,
    m: LocalModule,
    load: 'eager' | 'lazy',
    loadLazy: (id: string) => Promise<LoadedModuleInfo>,
  ): Promise<void> {
    if (typeof m.register !== 'function') throw new Error(`module ${m.id} has no register(host) function`);
    const entry: ModuleEntry = {
      facet: m.facet,
      record: { id: m.id, version: m.version, hash: new Uint8Array(), keyId: new Uint8Array(), sig: new Uint8Array(), fields: new Map() },
      id: m.id,
      version: m.version,
      hash: new Uint8Array(),
      url: '',
      deps: [],
      hostApi: this.opts.hostApi,
      assets: [],
      load,
    };
    const assets: ModuleAssets = {
      get: async (path) => {
        throw new Error(`module ${m.id}: unknown asset ${JSON.stringify(path)} (local modules have no hub assets)`);
      },
      url: async (path) => {
        throw new Error(`module ${m.id}: unknown asset ${JSON.stringify(path)} (local modules have no hub assets)`);
      },
    };
    const disposers: Array<() => void | Promise<void>> = [];
    const active: ActiveModule = { entry, disposers, deps: [], source: 'local' };
    this.modules.set(key, active);
    try {
      const inst = await m.register(this.makeHost(entry, assets, disposers, loadLazy));
      if (typeof inst === 'function') disposers.push(inst);
      else if (inst && typeof inst === 'object' && typeof inst.dispose === 'function') disposers.push(() => inst.dispose!());
    } catch (err) {
      await this.unmountLocal(key);
      throw err;
    }
  }

  private async unmountLocal(key: string): Promise<void> {
    const m = this.modules.get(key);
    if (!m || m.source !== 'local') return;
    this.modules.delete(key);
    for (let i = m.disposers.length - 1; i >= 0; i--) {
      try {
        await m.disposers[i]();
      } catch (err) {
        this.opts.onModuleError?.({ id: m.entry.id, version: m.entry.version, reason: 'dispose_failed', error: err });
      }
    }
  }

  onSchemaChange(cb: (schema: Schema) => void): () => void {
    this.schemaListeners.add(cb);
    return () => this.schemaListeners.delete(cb);
  }

  onConnectionChange(cb: (state: ConnectionState) => void): () => void {
    this.connListeners.add(cb);
    return () => this.connListeners.delete(cb);
  }

  isOffline(facet: number | string): boolean {
    const id = typeof facet === 'number' ? facet : this.currentSchema.facets.find((f) => f.name === facet)?.id;
    return id !== undefined && this.offlineIds.has(id);
  }

  onNodeStatusChange(cb: (offline: ReadonlySet<number>) => void): () => void {
    this.nodeListeners.add(cb);
    return () => this.nodeListeners.delete(cb);
  }

  private setOffline(ids: Iterable<number>): void {
    const next = new Set(ids);
    const cur = this.offlineIds;
    if (next.size === cur.size && [...next].every((n) => cur.has(n))) return;
    this.offlineIds = next;
    for (const cb of [...this.nodeListeners]) cb(next);
  }

  /**
   * Keeps the sparrow.nodes watch in step with the connection: started when it is ready, restarted when a schema
   * update moves or adds the facet, stopped, with the set cleared, when it is not.
   */
  private syncNodeWatch(): void {
    const sess = this.connState.status === 'connected' ? this.connState.session : undefined;
    if (!sess || !sess.isOpen) {
      this.nodeWatch?.stop();
      this.nodeWatch = undefined;
      this.setOffline([]);
      return;
    }
    const facetId = this.currentSchema.facets.find((f) => f.name === NODES_FACET_NAME)?.id;
    if (sess.isDraining) {
      // The last status stands until the link ends.
      this.nodeWatch?.stop();
      this.nodeWatch = undefined;
      return;
    }
    if (this.nodeWatch && this.nodeWatch.session === sess && this.nodeWatch.facetId === facetId) return;
    this.nodeWatch?.stop();
    const stop = watchNodeStatus(sess, this.currentSchema, (ids) => {
      if (this.nodeWatch?.stop === stop) this.setOffline(ids);
    });
    this.nodeWatch = { session: sess, facetId, stop };
  }

  // -------------------------------------------------------------------------
  // Offline snapshot boot (sparrow.web.snapshots)
  // -------------------------------------------------------------------------

  private async bootOfflineSnapshot(): Promise<void> {
    const stored = await this.store.load();
    if (!stored) return;
    this.snapshots = Snapshots.fromStored(stored);
    this.loader = new ModuleLoader({
      roots: this.opts.rootKeys,
      scopedRoots: this.opts.scopedRootKeys,
      hostApi: this.opts.hostApi,
      state: { rollback: this.snapshots.rollback, revocation: this.snapshots.revocation },
      nowSeconds: () => Math.floor(this.nowMs() / 1000),
      allowUnsigned: this.opts.allowUnsigned,
      verify: this.opts.verify,
    });
    const cur = this.snapshots.current;
    if (!cur) return;

    const tryBoot = async (snap: Snapshot): Promise<boolean> => {
      try {
        const sc = verifySnapshot(snap);
        const props = decodeSnapshotProps(snap);
        const top = extractTopLevelWeb(sc);
        const { accepted } = await this.loader.accept(sc);
        // Modules mount with no session. They see "offline" and wait (host.waitReady) rather than call into nothing.
        this.setConnState({ status: 'offline' });
        await this.applyLoadedSet(sc, props, top.config, accepted, snap.files, true, true);
        return true;
      } catch {
        return false;
      }
    };

    if (await tryBoot(cur)) {
      if (!this.snapshots.bootedOnce) {
        this.snapshots.booted();
        await this.persistSnapshots();
      }
      return;
    }

    // Bad snapshot: roll back to the previous snapshot if present (9.6 step 5).
    if (this.snapshots.previous) {
      await this.disposeAllModules();
      const prev = this.snapshots.rollBack();
      if (await tryBoot(prev)) {
        await this.persistSnapshots();
      }
    }
  }

  private async persistSnapshots(): Promise<void> {
    this.snapshots.revocation = this.loader.state.revocation;
    await this.store.save(this.snapshots.exportStored());
  }

  // -------------------------------------------------------------------------
  // Connection & auth lifecycle (sparrow.web.connect, sparrow.web.tickets, sparrow.session.handshake, sparrow.session.optimistic and sparrow.session.control)
  // -------------------------------------------------------------------------

  private async connectOnce(initial: boolean): Promise<void> {
    if (this.stopped) return;
    this.gaveUp = false;
    this.setConnState({ status: 'connecting' });

    let sess: Session | undefined;
    try {
      const cached = this.snapshots.current;
      const info: ClientInfo = {
        name: this.opts.client?.name ?? 'sparrow-hull',
        version: this.opts.client?.version ?? '0.1.0',
        hostApi: this.opts.hostApi,
      };
      const resp = await this.web.connect(info, cached?.schemaHash);
      if (this.stopped) return;

      const remoteHash = decodeHash(resp.schemaHash);
      const cachedMatches = Boolean(cached && sameBytes(cached.schemaHash, remoteHash));
      const canOptimistic =
        (this.opts.optimistic ?? true) &&
        cachedMatches &&
        this.consecutiveOptFailures < 2 &&
        (!this.knownParams || !belowServerDefaults(this.knownParams));

      const certHashes =
        resp.serverCertificateHashes?.map(decodeHash) ?? this.opts.serverCertificateHashes;

      const tr = await this.connectTransportFn(resp.endpoints, {
        serverCertificateHashes: certHashes,
        WebSocket: this.opts.WebSocket,
        WebTransport: this.opts.WebTransport,
        webTransportTimeoutMs: this.opts.webTransportTimeoutMs,
        preferenceCache: this.transportPref,
      });

      if (this.stopped) {
        await tr.conn.close(Status.going_away, 'stopped');
        return;
      }

      const knownSchema = cached ? verifySnapshot(cached) : undefined;
      let latestParams: Params | undefined;
      let latestSchema: Schema | undefined;

      sess = await Session.connect(tr.conn, {
        auth: { scheme: 'bearer', credentials: resp.ticket },
        knownSchema,
        knownParams: this.knownParams,
        optimistic: canOptimistic,
        clock: this.clock,
        fetchSchema: async (loc, hash) => {
          const res = await this.web.fetchSchema(loc || resp.schemaUrl, hash);
          return res.schema;
        },
        onServerSchema: (_hash, sc, params) => {
          latestSchema = sc;
          latestParams = params;
          this.knownParams = params;
        },
        onPeerSchemaUpdate: (_s, u) => {
          // rule 1 of sparrow.schema.canonical_form / 10.3: return immediately so SchemaAck goes out before module downloads.
          this.enqueueSchema(u.schema, this.currentProps, false);
        },
        // A draining session closes once its calls end, so the open watch ends at the hub's GoAway.
        onGoAway: (s) => {
          if (this.nodeWatch?.session === s) this.syncNodeWatch();
        },
        onAuthStatus: (s, status, expiresAt) => {
          const nowSec = Math.floor(this.nowMs() / 1000);
          if (status === Status.ok && expiresAt !== null && expiresAt - nowSec <= 120 && !this.refreshInFlight && this.activeEndpoint) {
            void this.refreshSessionAuth(s, this.activeEndpoint);
          }
        },
      });

      if (this.stopped) {
        await sess.close(Status.going_away, 'stopped');
        return;
      }

      // An optimistic connect resolves before the Welcome, so only an accepted Welcome shows that the cached schema
      // held; the refused ones are counted when the hub's GoAway ends the session (watchClosed).
      void sess.welcomed.then((ok) => {
        if (ok) this.consecutiveOptFailures = 0;
      });
      this.activeSession = sess;
      this.activeEndpoint = tr.endpoint;
      this.activeBinding = tr.binding;
      this.watchClosed(sess);

      const sc = sess.peerSchema ?? latestSchema;
      const props = (sess.welcome?.props ?? this.currentProps) as Record<string, unknown>;
      if (latestParams) this.knownParams = latestParams;

      // The session is ready once the schema is applied: host.schema current and the schema listeners told, which
      // includes fetching and verifying the modules. Until then the state stays "connecting", so no listener or
      // waiter sees a connected session over a stale schema. The modules load after that, and may wait for
      // readiness themselves, so this does not wait for them; it flips the state in the same tick they start in.
      const markReady = () => {
        // The link may have dropped while the schema was fetched: watchClosed has already moved the state on.
        if (this.stopped || this.activeSession !== sess || !sess!.isOpen) return;
        this.reconnectAttempts = 0;
        this.setConnState({ status: 'connected', binding: tr.binding, endpoint: tr.endpoint, session: sess });
      };
      if (sc) {
        const { applied, done } = this.reconcileUntilApplied(sc, props, !this.hasBootedSession, markReady);
        await applied;
        await done; // start() resolves with the modules loaded
        this.hasBootedSession = true;
      } else {
        markReady();
      }
    } catch (err) {
      if (err instanceof SparrowError && err.notDispatched && err.status === Status.schema_mismatch) {
        this.consecutiveOptFailures++;
      }
      if (this.stopped) return;
      if (sess) {
        // Reconciling failed after the handshake: do not keep a session no module can use. If the session itself
        // ended first, watchClosed has the reconnect in hand.
        if (this.activeSession !== sess) return;
        this.activeSession = undefined;
        this.activeEndpoint = undefined;
        void sess.close(Status.internal, 'schema reconcile failed').catch(() => {});
      }
      const fatal = initial && !this.opts.reconnect;
      if (fatal) this.gaveUp = true;
      else this.scheduleReconnect();
      this.setConnState({
        status: this.snapshots.current ? 'offline' : 'disconnected',
        error: err as Error,
      });
      if (fatal) throw err;
    }
  }

  /** Moves the state to "disconnected" when the session ends and schedules the reconnect. */
  private watchClosed(sess: Session): void {
    void sess.closed.then((info) => {
      if (this.activeSession === sess) {
        this.activeSession = undefined;
        this.activeEndpoint = undefined;
      }
      if (this.stopped) return;
      const go = sess.goAwayReceived;
      if (go && (go.status === Status.schema_mismatch || go.status === Status.failed_precondition)) {
        this.consecutiveOptFailures++;
      }
      // Schedule first, so a listener that asks for the connection in this very callback sees a reconnect coming.
      this.scheduleReconnect(go?.retryAfterMs ?? undefined);
      this.setConnState({
        status: 'disconnected',
        error: new SparrowError(info.code, info.reason, undefined, { remote: info.remote }),
      });
    });
  }

  private async refreshSessionAuth(sess: Session, endpoint: string): Promise<void> {
    if (this.refreshInFlight) return;
    this.refreshInFlight = true;
    try {
      const ticket = await this.web.refresh(endpoint);
      if (sess.isOpen && !sess.isDraining) {
        sess.refreshAuth({ scheme: 'bearer', credentials: ticket });
      }
    } catch (err) {
      this.opts.onModuleError?.({
        id: 'sparrow.web',
        version: '1.0.0',
        reason: 'auth_refresh_failed',
        error: err,
      });
    } finally {
      this.refreshInFlight = false;
    }
  }

  /**
   * Waits before the next attempt: doubling from the minimum to the maximum, each delay with jitter (half to all of
   * the step), so clients of a restarted hub do not return together. A GoAway's retryAfterMs replaces the step.
   * connectOnce resets the counter once a connection is ready.
   */
  private scheduleReconnect(retryAfterMs?: number): void {
    if (this.stopped) return;
    const rc = this.opts.reconnect;
    if (rc === false) {
      this.gaveUp = true;
      return;
    }
    const min = typeof rc === 'object' && rc.minDelayMs !== undefined ? rc.minDelayMs : 500;
    const max = typeof rc === 'object' && rc.maxDelayMs !== undefined ? rc.maxDelayMs : 30_000;
    const attempt = this.reconnectAttempts++;
    const step = Math.min(max, min * 2 ** Math.min(attempt, 30));
    const jittered = Math.floor(step / 2 + (this.opts.random ?? Math.random)() * (step / 2));
    const delay = Math.min(max, Math.max(0, retryAfterMs ?? jittered));
    if (this.reconnectTimer !== undefined) this.clock.clearTimeout(this.reconnectTimer);
    this.reconnectTimer = this.clock.setTimeout(() => {
      this.reconnectTimer = undefined;
      void this.connectOnce(false);
    }, delay);
  }

  // -------------------------------------------------------------------------
  // Schema reconciliation & module lifecycle (sparrow.web.modules and sparrow.web.snapshots)
  // -------------------------------------------------------------------------

  private enqueueSchema(sc: Schema, props: Record<string, unknown>, initialBoot: boolean, onApplied?: () => void): Promise<void> {
    this.reconcileChain = this.reconcileChain.then(
      () => this.reconcileSchema(sc, props, initialBoot, onApplied),
      () => this.reconcileSchema(sc, props, initialBoot, onApplied),
    );
    return this.reconcileChain;
  }

  /**
   * Reconciles a new connection's schema. `applied` settles when the schema is applied (or queued as a pending
   * update), and onApplied runs at that moment, before the modules load: from there host.schema is current and the
   * session may be handed out. `done` settles when the modules have loaded too. A failure before the schema is
   * applied rejects both.
   */
  private reconcileUntilApplied(
    sc: Schema,
    props: Record<string, unknown>,
    initialBoot: boolean,
    onApplied: () => void,
  ): { applied: Promise<void>; done: Promise<void> } {
    let markApplied = () => {};
    const done = this.enqueueSchema(sc, props, initialBoot, () => markApplied());
    const applied = new Promise<void>((resolve, reject) => {
      markApplied = () => {
        onApplied();
        resolve();
      };
      done.then(resolve, reject);
    });
    done.catch(() => {}); // the caller awaits it; this only keeps a rejection of applied from also being unhandled
    return { applied, done };
  }

  private async reconcileSchema(
    sc: Schema,
    props: Record<string, unknown>,
    initialBoot: boolean,
    onApplied?: () => void,
  ): Promise<void> {
    if (this.stopped) return;
    const top = extractTopLevelWeb(sc);
    const { accepted, rejected } = await this.loader.accept(sc);
    this.reportRejections(rejected);
    this.rejected = rejected;
    this.opts.onModulesRejected?.(rejected);

    // Ensure files for accepted modules (eager + assets, and keep existing snapshot files).
    const files = new Map<string, Uint8Array>(this.currentFiles);
    if (this.snapshots.current) {
      for (const [k, v] of this.snapshots.current.files) {
        if (!files.has(k)) files.set(k, v);
      }
    }

    const validModules: ModuleEntry[] = [];
    for (const entry of accepted) {
      try {
        await this.ensureFiles([entry], files);
        validModules.push(entry);
      } catch (err) {
        const rej: ModuleRejection = {
          facet: entry.facet,
          id: entry.id,
          version: entry.version,
          reason: `fetch_failed: ${(err as Error).message}`,
        };
        this.reportRejections([rej]);
        this.opts.onModuleError?.({ id: entry.id, version: entry.version, reason: rej.reason, error: err });
      }
    }

    // The snapshot becomes the one to boot from only once it is applied (commitReconcile): a deferred update that is
    // never applied leaves the running one in place.
    const snap = createSnapshot(sc, props, validModules, files, Math.floor(this.nowMs() / 1000));

    const update: PendingSnapshotUpdate = {
      apply: top.apply,
      schema: sc,
      props,
      accepted: validModules,
      rejected,
      files,
      snapshot: snap,
    };

    if (initialBoot || top.apply === 'hot' || this.hubModuleCount() === 0) {
      this.pendingUpdate = undefined;
      await this.commitReconcile(update, onApplied);
    } else {
      this.pendingUpdate = update;
      this.opts.onUpdateAvailable?.({
        apply: top.apply,
        schema: sc,
        hash: snap.schemaHash,
        accepted: validModules,
        rejected,
      });
      // The hub's schema waits for the user's say (web.apply); the connection is as ready as it will get.
      onApplied?.();
    }
  }

  private async commitReconcile(u: PendingSnapshotUpdate, onApplied?: () => void): Promise<void> {
    const top = extractTopLevelWeb(u.schema);
    this.snapshots.install(u.snapshot);
    await this.persistSnapshots();
    await this.applyLoadedSet(u.schema, u.props, top.config, u.accepted, u.files, true, false, onApplied);
    this.snapshots.booted();
    await this.persistSnapshots();
  }

  private async ensureFiles(entries: readonly ModuleEntry[], files: Map<string, Uint8Array>): Promise<void> {
    for (const f of moduleFiles(entries)) {
      const hex = cbor.toHex(f.hash);
      if (files.has(hex)) continue;
      const ref = f.entry.hash === f.hash ? f.entry.url : `${MODS_PATH}${encodeHash(f.hash)}${f.ext ? '.' + f.ext : ''}`;
      const res = await this.web.fetchFile(ref, f.hash);
      files.set(hex, res.bytes);
    }
  }

  private async applyLoadedSet(
    sc: Schema,
    props: Record<string, unknown>,
    config: Record<string, unknown>,
    accepted: readonly ModuleEntry[],
    files: Map<string, Uint8Array>,
    notifySchema: boolean,
    strict = false,
    onApplied?: () => void,
  ): Promise<void> {
    this.currentSchema = sc;
    this.syncNodeWatch();
    this.currentProps = { ...props };
    this.currentConfig = { ...config };
    this.currentFiles = new Map(files);
    this.currentAccepted = new Map(accepted.map((e) => [e.id, e]));

    const eagerEntries = accepted.filter((e) => e.load === 'eager');
    const { ordered, bad } = topoOrder(eagerEntries);
    if (bad.length > 0) {
      this.reportRejections(
        bad.map((b) => ({ facet: b.entry.facet, id: b.entry.id, version: b.entry.version, reason: b.reason })),
      );
    }

    // Also keep any already-loaded lazy modules if still accepted & unchanged.
    const desired = new Map<string, ModuleEntry>(ordered.map((e) => [e.id, e]));
    for (const cur of this.modules.values()) {
      const id = cur.entry.id;
      if (cur.source === 'hub' && cur.entry.load === 'lazy') {
        const next = this.currentAccepted.get(id);
        if (next && next.deps.every((d) => desired.has(d) || this.currentAccepted.has(d))) {
          desired.set(id, next);
        }
      }
    }

    const { ordered: finalOrder } = topoOrder([...desired.values()]);

    // Determine which modules must be disposed: removed, changed hash/version, or whose dependency changed.
    const needsReload = new Set<string>();
    for (const e of finalOrder) {
      const cur = this.hubModule(e.id);
      if (!cur || !sameBytes(cur.entry.hash, e.hash) || cur.entry.version !== e.version || cur.entry.facet !== e.facet) {
        needsReload.add(e.id);
      } else if (e.deps.some((d) => needsReload.has(d))) {
        needsReload.add(e.id);
      }
    }

    // Dispose removed or invalidated modules in reverse load order.
    for (const m of [...this.modules.values()].reverse()) {
      if (m.source !== 'hub') continue;
      const id = m.entry.id;
      if (!desired.has(id) || needsReload.has(id)) {
        await this.disposeOneModule(id);
      }
    }

    if (notifySchema) {
      for (const cb of [...this.schemaListeners]) cb(sc);
      this.opts.onSchemaChange?.(sc);
    }
    onApplied?.();

    // Load new/reloaded modules in topological order.
    for (const e of finalOrder) {
      if (!this.hubModule(e.id)) {
        try {
          await this.loadOneModule(e, files);
        } catch (err) {
          this.reportRejections([{ facet: e.facet, id: e.id, version: e.version, reason: `load_failed: ${(err as Error).message}` }]);
          this.opts.onModuleError?.({ id: e.id, version: e.version, reason: 'load_failed', error: err });
          if (strict) throw err;
        }
      }
    }

    // A local module the hub's no longer replaces runs again.
    for (const [key, m] of this.localSpecs) {
      if (this.modules.has(key)) continue;
      try {
        await this.startLocal(key, m);
      } catch (err) {
        this.opts.onModuleError?.({ id: m.id, version: m.version, reason: 'load_failed', error: err });
      }
    }

    this.modulesChanged();
  }

  private async loadOneModule(entry: ModuleEntry, files: ReadonlyMap<string, Uint8Array>): Promise<void> {
    const bytes = files.get(cbor.toHex(entry.hash));
    if (!bytes) throw new Error(`missing bytes for ${entry.id}`);

    const disposers: Array<() => void | Promise<void>> = [];
    const blobUrls: string[] = [];

    const assets: ModuleAssets = {
      get: async (assetPath) => {
        const ref = entry.assets.find((a) => a.path === assetPath);
        if (!ref) throw new Error(`module ${entry.id}: unknown asset ${JSON.stringify(assetPath)}`);
        const hex = cbor.toHex(ref.hash);
        const existing = this.currentFiles.get(hex) ?? files.get(hex);
        if (existing) return existing;
        const clean = assetPath.split('?')[0].split('#')[0];
        const dot = clean.lastIndexOf('.');
        const ext = dot > 0 ? clean.slice(dot + 1) : 'bin';
        const fetched = await this.web.fetchFile(`${MODS_PATH}${encodeHash(ref.hash)}.${ext}`, ref.hash);
        this.currentFiles.set(hex, fetched.bytes);
        return fetched.bytes;
      },
      url: async (assetPath) => {
        const data = await assets.get(assetPath);
        const URLCtor = (globalThis as { URL?: { createObjectURL?: (b: unknown) => string; revokeObjectURL?: (u: string) => void } }).URL;
        const BlobCtor = (globalThis as { Blob?: new (parts: unknown[], opts?: { type?: string }) => unknown }).Blob;
        if (!URLCtor?.createObjectURL || !BlobCtor) {
          throw new Error('hull: URL.createObjectURL is unavailable in this environment');
        }
        const u = URLCtor.createObjectURL(new BlobCtor([data], { type: mimeForPath(assetPath) }));
        blobUrls.push(u);
        return u;
      },
    };

    // The hub's module replaces a local one of the same identity (mountLocal).
    const key = moduleKey(entry.facet, entry.id);
    if (this.modules.get(key)?.source === 'local') await this.unmountLocal(key);

    const host = this.makeHost(entry, assets, disposers);
    const loaded = await this.importer(entry, bytes, assets);
    const factory = typeof loaded === 'function' ? loaded : loaded.default;
    if (typeof factory !== 'function') {
      throw new Error(`module ${entry.id} does not export a default register(host) function`);
    }

    const inst = await factory(host);
    if (typeof inst === 'function') {
      disposers.push(inst);
    } else if (inst && typeof inst === 'object' && typeof inst.dispose === 'function') {
      disposers.push(() => inst.dispose!());
    }

    disposers.push(() => {
      const URLCtor = (globalThis as { URL?: { revokeObjectURL?: (u: string) => void } }).URL;
      for (const u of blobUrls) URLCtor?.revokeObjectURL?.(u);
    });

    this.modules.set(key, { entry, disposers, deps: [...entry.deps], source: 'hub' });
  }

  private async disposeOneModule(id: string): Promise<void> {
    const m = this.hubModule(id);
    if (!m) return;
    this.modules.delete(moduleKey(m.entry.facet, m.entry.id));

    for (let i = m.disposers.length - 1; i >= 0; i--) {
      try {
        await m.disposers[i]();
      } catch (err) {
        this.opts.onModuleError?.({ id: m.entry.id, version: m.entry.version, reason: 'dispose_failed', error: err });
      }
    }
  }

  private async disposeAllModules(): Promise<void> {
    for (const [key, m] of [...this.modules].reverse()) {
      if (m.source === 'hub') await this.disposeOneModule(m.entry.id);
      else await this.unmountLocal(key);
    }
  }

  private makeHost(
    entry: ModuleEntry,
    assets: ModuleAssets,
    disposers: Array<() => void | Promise<void>>,
    loadLazy: (id: string) => Promise<LoadedModuleInfo> = (id) => this.loadLazy(id),
  ): ModuleHost {
    const hull = this;
    return {
      module: Object.freeze({ id: entry.id, version: entry.version, facet: entry.facet, entry }),
      get session() {
        return hull.session;
      },
      waitReady: (o) => hull.waitReady(o),
      get schema() {
        return hull.currentSchema;
      },
      get props() {
        return hull.currentProps;
      },
      get config() {
        return hull.currentConfig;
      },
      shared: hull.shared,
      facets() {
        return hull.currentSchema.facets;
      },
      facet(nameOrId) {
        return typeof nameOrId === 'number'
          ? hull.currentSchema.facets.find((f) => f.id === nameOrId)
          : hull.currentSchema.facets.find((f) => f.name === nameOrId);
      },
      implementationsOf(interfaceHash) {
        return hull.currentSchema.facets.filter(
          (f) => f.implements !== null && sameBytes(f.implements, interfaceHash),
        );
      },
      defaultFor(interfaceHash) {
        const defaults = hull.currentSchema.annotations['sparrow.defaults'];
        let facetId: number | undefined;
        if (defaults instanceof Map) {
          for (const [k, v] of defaults) {
            if (k instanceof Uint8Array && sameBytes(k, interfaceHash) && typeof v === 'number') {
              facetId = v;
              break;
            }
          }
        }
        return facetId !== undefined ? hull.currentSchema.facets.find((f) => f.id === facetId) : undefined;
      },
      provide<T>(key: string, value: T) {
        const stop = hull.capabilities.provide(key, value);
        disposers.push(stop);
        return stop;
      },
      get<T>(key: string) {
        return hull.capabilities.get<T>(key);
      },
      onCapability<T>(key: string, cb: (value: T | undefined) => void) {
        const stop = hull.capabilities.on(key, cb);
        disposers.push(stop);
        return stop;
      },
      assets,
      loadLazy,
      onSchemaChange(cb) {
        const stop = hull.onSchemaChange(cb);
        disposers.push(stop);
        return stop;
      },
      onConnectionChange(cb) {
        const stop = hull.onConnectionChange(cb);
        disposers.push(stop);
        return stop;
      },
      isOffline: (facet) => hull.isOffline(facet),
      onNodeStatusChange(cb) {
        const stop = hull.onNodeStatusChange(cb);
        disposers.push(stop);
        return stop;
      },
      onDispose(cb) {
        disposers.push(cb);
        return () => {
          const i = disposers.indexOf(cb);
          if (i >= 0) disposers.splice(i, 1);
        };
      },
    };
  }

  private reportRejections(rejs: readonly ModuleRejection[]): void {
    const s = this.activeSession;
    if (!s || !s.isOpen || s.isDraining || !s.peerFacet('sparrow.web')) return;
    for (const r of rejs) {
      try {
        s.notify('sparrow.web', 'moduleRejected', [r.id, r.version, r.reason]);
      } catch {
        // best-effort notification
      }
    }
  }

  private setConnState(st: ConnectionState): void {
    this.connState = st;
    this.syncNodeWatch();
    for (const cb of [...this.connListeners]) cb(st);
    this.opts.onConnectionChange?.(st);
  }
}

function belowServerDefaults(p: Params): boolean {
  if (p.maxMessageSize !== undefined && p.maxMessageSize < 1 << 20) return true;
  if (p.maxInlineBytes !== undefined && p.maxInlineBytes < 64 << 10) return true;
  if (p.maxConcurrentCalls !== undefined && p.maxConcurrentCalls < 100) return true;
  if (p.maxStreams !== undefined && p.maxStreams < 16) return true;
  if (p.sharedCredit !== undefined && p.sharedCredit < 64 << 10) return true;
  if (p.leaseCredit !== undefined && p.leaseCredit < 1 << 20) return true;
  if (p.idleTimeoutMs !== undefined && p.idleTimeoutMs < 30_000) return true;
  return false;
}

function infoOf(m: ActiveModule): LoadedModuleInfo {
  const e = m.entry;
  return { id: e.id, version: e.version, facet: e.facet, hash: e.hash, load: e.load, source: m.source };
}

export function createHull(opts: HullOptions): Hull {
  return new Hull(opts);
}
