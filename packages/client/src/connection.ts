// The connection to a Sparrow hub (sparrow.streams.selection, sparrow.session.optimistic, sparrow.session.control,
// sparrow.web and sparrow.hub.composition): connects over the Web Profile, keeps the session and its schema
// current as SchemaUpdates arrive, reconnects with backoff, refreshes the session's authentication, and tells which
// facets the hub reports offline.

import {
  Session,
  SparrowError,
  Status,
  cbor,
  realClock,
  schema as spSchema,
  type Clock,
  type Params,
  type Schema,
} from '@aiviarium/sparrow';
import { NODES_FACET_NAME, watchNodeStatus } from './nodes.js';
import {
  connectBrowserTransport,
  type BrowserTransportOptions,
  type BrowserTransportResult,
  type TransportEndpoints,
} from './transport.js';
import { WebClient, decodeHash, type ClientInfo, type FetchLike, type WebClientOptions } from './web.js';

export type ConnectionStatus = 'disconnected' | 'connecting' | 'connected' | 'stopped';

export interface ConnectionState {
  status: ConnectionStatus;
  binding?: 'webtransport' | 'websocket' | 'custom';
  endpoint?: string;
  session?: Session;
  error?: Error;
}

/** What waitReady waits under: an abort signal and/or a deadline, both ending the wait with an `unavailable` error. */
export interface WaitReadyOptions {
  signal?: AbortSignal;
  /** How long to wait for the connection; default HubConnectionOptions.readyTimeoutMs (15 s). */
  timeoutMs?: number;
}

export interface HubConnectionOptions {
  baseUrl: string;
  client?: ClientInfo;
  authorize?: WebClientOptions['authorize'];
  credentials?: WebClientOptions['credentials'];
  fetch?: FetchLike;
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
  /** Called when refreshing the session's authentication fails (the session goes on until its login ends). */
  onAuthRefreshError?: (error: unknown) => void;
  onConnectionChange?: (state: ConnectionState) => void;
  onSchemaChange?: (schema: Schema) => void;
}

function sameBytes(a: Uint8Array, b: Uint8Array): boolean {
  return cbor.bytesEqual(a, b);
}

export class HubConnection {
  readonly web: WebClient;

  private readonly opts: HubConnectionOptions;
  private readonly clock: Clock;
  private readonly nowMs: () => number;
  private readonly connectTransportFn: NonNullable<HubConnectionOptions['connectTransport']>;
  private readonly transportPref = new Map<string, 'webtransport' | 'websocket'>();

  private currentSchema: Schema = { format: 2, name: '', version: '', facets: [], annotations: {} };
  /** The last schema applied and its hash: an optimistic Hello on the next connection may name it. */
  private known?: { hash: Uint8Array; schema: Schema };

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
  private stopped = false;
  private started = false;
  private reconnectTimer?: unknown;
  private schemaListeners = new Set<(schema: Schema) => void>();
  private connListeners = new Set<(state: ConnectionState) => void>();
  /** The offline facet IDs of the last sparrow.nodes status, kept as sent: IDs the schema does not list yet stay. */
  private offlineIds: ReadonlySet<number> = new Set();
  private nodeListeners = new Set<(offline: ReadonlySet<number>) => void>();
  private nodeWatch?: { session: Session; facetId: number | undefined; stop: () => void };

  constructor(opts: HubConnectionOptions) {
    this.opts = opts;
    this.web = new WebClient({
      baseUrl: opts.baseUrl,
      fetch: opts.fetch,
      authorize: opts.authorize,
      credentials: opts.credentials,
    });
    this.clock = opts.clock ?? realClock;
    this.nowMs = opts.now ?? (() => this.clock.now());
    this.connectTransportFn = opts.connectTransport ?? connectBrowserTransport;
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
   * message says what it waited for), at once when the connection is stopped, or when it is down for good (reconnect is off).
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
        else if (st.status === 'stopped') fail('the connection is stopped');
        else if (this.isDownForGood()) fail(`not connected and not reconnecting (${this.describeWait()})`);
      });
      if (opts.signal?.aborted) return onAbort();
      opts.signal?.addEventListener('abort', onAbort, { once: true });
      if (this.stopped) return fail('the connection is stopped');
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

  /** Starts the connection and connects to the hub. */
  async start(): Promise<void> {
    if (this.started) return;
    this.started = true;
    this.stopped = false;
    await this.connectOnce(true);
  }

  /** Stops the connection and closes any active session. */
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
    this.setConnState({ status: 'stopped' });
  }

  /**
   * Reconnects at once when one is waiting, instead of waiting out the doubling delay. A client calls it when the
   * device comes back online or the page becomes visible. Nothing happens while connected, connecting, stopped, or
   * when reconnecting is off: only a scheduled attempt is brought forward, and the delays start over from the first.
   */
  wake(): void {
    if (this.stopped || this.connState.status !== 'disconnected' || this.reconnectTimer === undefined) return;
    this.clock.clearTimeout(this.reconnectTimer);
    this.reconnectTimer = undefined;
    this.reconnectAttempts = 0;
    void this.connectOnce(false);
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
  // Connection & auth lifecycle (sparrow.web.connect, sparrow.web.tickets, sparrow.session.handshake, sparrow.session.optimistic and sparrow.session.control)
  // -------------------------------------------------------------------------

  private async connectOnce(initial: boolean): Promise<void> {
    if (this.stopped) return;
    this.gaveUp = false;
    this.setConnState({ status: 'connecting' });

    let sess: Session | undefined;
    try {
      const cached = this.known;
      const info: ClientInfo = {
        name: this.opts.client?.name ?? 'sparrow-client',
        version: this.opts.client?.version ?? '0.1.0',
      };
      const resp = await this.web.connect(info, cached?.hash);
      if (this.stopped) return;

      const remoteHash = decodeHash(resp.schemaHash);
      const cachedMatches = Boolean(cached && sameBytes(cached.hash, remoteHash));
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

      const knownSchema = cached?.schema;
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
          this.applySchema(u.schema);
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
      if (latestParams) this.knownParams = latestParams;

      // The session is ready once the schema is applied: connection.schema is current and the schema listeners are
      // told. Until then the state stays "connecting", so no listener or waiter sees a connected session over a
      // stale schema.
      if (sc) this.applySchema(sc);
      // The link may have dropped meanwhile: watchClosed has already moved the state on.
      if (this.stopped || this.activeSession !== sess || !sess.isOpen) return;
      this.reconnectAttempts = 0;
      this.setConnState({ status: 'connected', binding: tr.binding, endpoint: tr.endpoint, session: sess });
    } catch (err) {
      if (err instanceof SparrowError && err.notDispatched && err.status === Status.schema_mismatch) {
        this.consecutiveOptFailures++;
      }
      if (this.stopped) return;
      if (sess) {
        // Applying the schema failed after the handshake: do not keep a session that has no schema to use. If the
        // session itself ended first, watchClosed has the reconnect in hand.
        if (this.activeSession !== sess) return;
        this.activeSession = undefined;
        this.activeEndpoint = undefined;
        void sess.close(Status.internal, 'schema apply failed').catch(() => {});
      }
      const fatal = initial && this.opts.reconnect === false;
      if (fatal) this.gaveUp = true;
      else this.scheduleReconnect();
      this.setConnState({
        status: 'disconnected',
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
      this.opts.onAuthRefreshError?.(err);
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
  // The schema (sparrow.schema.canonical_form)
  // -------------------------------------------------------------------------

  /** Makes sc the connection's schema: the next optimistic Hello may name it, and the listeners are told. */
  private applySchema(sc: Schema): void {
    this.currentSchema = sc;
    this.known = { hash: spSchema.schemaHash(sc), schema: sc };
    this.syncNodeWatch();
    for (const cb of [...this.schemaListeners]) cb(sc);
    this.opts.onSchemaChange?.(sc);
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

export function createHubConnection(opts: HubConnectionOptions): HubConnection {
  return new HubConnection(opts);
}
