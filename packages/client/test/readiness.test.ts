// Fault injection for the hull's connection: a dropped link, a slow schema, a refused claim, an offline boot. A
// session is ready only with its schema reconciled, callers wait for it with a deadline, and reconnects back off.
import { describe, expect, it } from 'vitest';
import { FacetBuilder, SparrowError, Status } from '@aiviarium/sparrow';
import { MemorySnapshotStore, createHull, type ConnectionState, type Hull, type HullOptions, type ModuleHost } from '../src/index.js';
import { FakeClock, flush } from './fake-clock.js';
import { eventually } from './helpers.js';
import { buildTestServer, makeSignedModule, rootKeys } from './hub-fixtures.js';

/**
 * Notes the time of every attempt to open a transport, and fails the ones `fails` says to: the gaps between the
 * times are the reconnect delays as the hub sees them.
 */
function watchAttempts(srv: ReturnType<typeof setup>['srv'], clock: FakeClock, fails: (n: number) => boolean = () => false) {
  const times: number[] = [];
  srv.faults.transport = () => {
    times.push(clock.now());
    if (fails(times.length)) throw new Error('hub is down');
  };
  return {
    times,
    /** The delays between attempts. */
    gaps() {
      return times.slice(1).map((t, i) => t - times[i]);
    },
  };
}

/** A promise held shut until open() is called: a download or a claim that is slow. */
function gate() {
  let open!: () => void;
  const promise = new Promise<void>((r) => (open = r));
  return { promise, open };
}

function setup(over: Partial<HullOptions> = {}, clock: FakeClock = new FakeClock()) {
  const { pub } = rootKeys();
  const shellMod = makeSignedModule('shell.app', '1.0.0');
  const shellFacet = new FacetBuilder('shell.app', '1.0.0', { id: 16, annotations: { 'web.modules': [shellMod.rawEntry] } }).build();
  const srv = buildTestServer([shellFacet]);
  srv.addFile(shellMod.hash, shellMod.bytes);
  const registered: ModuleHost[] = [];
  const hull: Hull = createHull({
    baseUrl: 'https://mock.local',
    hostApi: '3.2.0',
    rootKeys: [pub],
    fetch: srv.fetchMock,
    connectTransport: srv.connectTransport,
    importer: async () => (host: ModuleHost) => {
      registered.push(host);
    },
    clock,
    random: () => 0,
    reconnect: { minDelayMs: 100, maxDelayMs: 1000 },
    ...over,
  });
  return { hull, srv, clock, shellFacet, shellMod, registered };
}

/** Runs the clock, one reconnect step at a time, until the hull is connected; an attempt in flight gets to finish. */
async function untilConnected(hull: Hull, clock: FakeClock, stepMs = 1000, steps = 20): Promise<void> {
  for (let i = 0; i < steps && hull.state.status !== 'connected'; i++) {
    await clock.advance(stepMs);
    if (hull.state.status === 'connecting') await eventually(() => hull.state.status !== 'connecting', 'the attempt to finish');
  }
  expect(hull.state.status).toBe('connected');
}

describe('a session is ready only with its schema reconciled', () => {
  it('stays "connecting" and hides the session while modules load, then connects over the current schema', async () => {
    const { hull, srv } = setup();
    const download = gate();
    srv.faults.file = () => download.promise;
    const seen: string[] = [];
    hull.onConnectionChange((st) => seen.push(`${st.status}:${hull.schema.name || '-'}:${hull.session ? 'session' : 'none'}`));

    const started = hull.start();
    await flush();
    expect(hull.state.status).toBe('connecting');
    expect(hull.session).toBeUndefined();
    let ready = false;
    void hull.waitReady().then(() => (ready = true));
    await flush();
    expect(ready).toBe(false);

    download.open();
    await started;
    expect(hull.state.status).toBe('connected');
    expect(ready).toBe(true);
    // No listener saw a session before its schema: "connected" came with the schema and the session together.
    expect(seen).toEqual(['connecting:-:none', 'connected:app:session']);
    await hull.stop();
  });

  it('lets a module use the session in its own register: it loads after the state turned connected', async () => {
    const { hull, srv } = setup({
      importer: async () => async (host: ModuleHost) => {
        const session = await host.waitReady({ timeoutMs: 1000 }); // would deadlock if connect waited for the modules
        seenByModule.push({ status: hull.state.status, same: session === host.session, facets: host.schema.facets.length });
      },
    });
    const seenByModule: Array<{ status: string; same: boolean; facets: number }> = [];
    await hull.start();
    expect(seenByModule).toEqual([{ status: 'connected', same: true, facets: 2 }]);
    expect(srv.transports).toBe(1);
    await hull.stop();
  });

  it('keeps a reconnect "connecting" until the changed schema is reconciled', async () => {
    const { hull, srv, shellFacet, clock } = setup();
    await hull.start();

    const featMod = makeSignedModule('feat.ui', '1.0.0', ['shell.app']);
    srv.addFile(featMod.hash, featMod.bytes);
    const featFacet = new FacetBuilder('feat.ui', '1.0.0', { id: 17, annotations: { 'web.modules': [featMod.rawEntry] } }).build();
    const download = gate();
    srv.faults.file = () => download.promise;
    const atConnected: number[] = [];
    hull.onConnectionChange((st) => {
      if (st.status === 'connected') atConnected.push(hull.schema.facets.length);
    });

    await srv.dropLink();
    await srv.updateSchema([shellFacet, featFacet]); // the hub changed while the link was down
    await clock.advance(1000);
    expect(hull.state.status).toBe('connecting');
    expect(hull.session).toBeUndefined();

    download.open();
    await untilConnected(hull, clock);
    expect(atConnected).toEqual([3]); // web, shell and feat: never the old two
    await hull.stop();
  });
});

describe('reconnect backoff', () => {
  it('doubles the delay with jitter up to maxDelayMs and starts over after a successful connect', async () => {
    const clock = new FakeClock();
    const { hull, srv } = setup({ random: () => 0.5 }, clock);
    const at = watchAttempts(srv, clock, (n) => n <= 6);

    await hull.start(); // the first attempt fails; the hull keeps trying
    await clock.advance(4000);
    await eventually(() => hull.state.status === 'connected', 'connected');
    // Steps 100, 200, 400, 800, 1000 (capped) at three quarters of the step, for random() = 0.5.
    expect(at.gaps()).toEqual([75, 150, 300, 600, 750, 750]);

    const droppedAt = clock.now();
    const attempts = at.times.length;
    await srv.dropLink();
    await clock.advance(1000);
    expect(at.times.slice(attempts).map((t) => t - droppedAt)).toEqual([75]); // the counter reset with the connect
    await hull.stop();
  });

  it('keeps every delay within [step / 2, step] and never past maxDelayMs', async () => {
    const clock = new FakeClock();
    const rolls = [0, 0.999999];
    let n = 0;
    const { hull, srv } = setup({ random: () => rolls[n++ % 2] }, clock);
    const at = watchAttempts(srv, clock, () => true);
    await hull.start();
    await clock.advance(10_000);
    const gaps = at.gaps();
    expect(gaps.length).toBeGreaterThan(8);
    gaps.forEach((gap, i) => {
      const step = Math.min(1000, 100 * 2 ** i);
      expect(gap).toBeGreaterThanOrEqual(Math.floor(step / 2));
      expect(gap).toBeLessThanOrEqual(step);
    });
    await hull.stop();
  });

  it("follows the hub's retry-after, within the cap", async () => {
    const clock = new FakeClock();
    const { hull, srv } = setup({}, clock);
    const at = watchAttempts(srv, clock);
    await hull.start();
    const goAway = async (retryAfterMs: number) => {
      const sentAt = clock.now();
      const attempts = at.times.length;
      srv.session!.goAway(Status.unavailable, 'restarting', retryAfterMs);
      await clock.advance(5000);
      await eventually(() => hull.state.status === 'connected', 'connected');
      return at.times.slice(attempts).map((t) => t - sentAt);
    };
    expect(await goAway(400)).toEqual([400]);
    expect(await goAway(60_000)).toEqual([1000]); // capped at maxDelayMs
    await hull.stop();
  });
});

describe('waitReady', () => {
  it('resolves at once when connected and after the link comes back when it dropped', async () => {
    const { hull, srv, clock } = setup();
    await hull.start();
    const first = await hull.waitReady();
    expect(first).toBe(hull.session);

    await srv.dropLink();
    await flush();
    expect(hull.state.status).toBe('disconnected');
    const waiting = hull.waitReady();
    await untilConnected(hull, clock);
    const second = await waiting;
    expect(second).toBe(hull.session);
    expect(second).not.toBe(first);
    await hull.stop();
  });

  it('gives up at the deadline and says what it waited for', async () => {
    const { hull, srv, clock } = setup();
    const claim = gate();
    srv.faults.claim = () => claim.promise; // a slow claim: the hub accepts the connection and never answers
    void hull.start();
    const waiting = hull.waitReady({ timeoutMs: 2000 }).catch((e: unknown) => e);
    await clock.advance(1999);
    await flush();
    await clock.advance(1);
    const err = (await waiting) as SparrowError;
    expect(err).toBeInstanceOf(SparrowError);
    expect(err.status).toBe(Status.unavailable);
    expect(err.notDispatched).toBe(true);
    expect(err.message).toMatch(/timed out after 2000 ms waiting for the hub \(connecting\)/);
    claim.open();
    await hull.stop();
  });

  it('ends on an abort signal and when the hull stops, and fails at once when nothing will reconnect', async () => {
    const { hull, srv } = setup({ reconnect: false });
    const claim = gate();
    srv.faults.claim = () => claim.promise;
    const started = hull.start();
    const ac = new AbortController();
    const aborted = hull.waitReady({ signal: ac.signal }).catch((e: unknown) => e);
    ac.abort();
    expect(((await aborted) as Error).message).toMatch(/aborted/);

    srv.faults.claim = undefined;
    srv.faults.refuseClaim = 503;
    claim.open();
    await expect(started).rejects.toThrow(/503/);
    // Reconnect is off and the hub refused: waiting would be for nothing.
    await expect(hull.waitReady()).rejects.toThrow(/not connected and not reconnecting \(disconnected: web: HTTP 503/);

    const other = setup();
    other.srv.faults.claim = () => gate().promise;
    void other.hull.start();
    const pending = other.hull.waitReady().catch((e: unknown) => e);
    await other.hull.stop();
    expect(((await pending) as Error).message).toMatch(/hull is stopped/);
  });
});

describe('a refused claim', () => {
  it('shows the failure as state, keeps retrying with backoff and connects once the hub accepts', async () => {
    const clock = new FakeClock();
    const { hull, srv } = setup({}, clock);
    const at = watchAttempts(srv, clock);
    let claims = 0;
    srv.faults.refuseClaim = 403;
    srv.faults.claim = () => {
      claims++;
    };
    const states: ConnectionState[] = [];
    hull.onConnectionChange((st) => states.push(st));

    await hull.start(); // reconnect is on: a refusal is not fatal
    const waiting = hull.waitReady({ timeoutMs: 60_000 });
    await clock.advance(50 + 100 + 200);
    expect(claims).toBe(4);
    expect(at.times).toEqual([]); // refused before any transport was opened
    expect(states.filter((s) => s.status === 'disconnected').every((s) => /HTTP 403/.test(s.error?.message ?? ''))).toBe(true);
    expect(hull.state.status).toBe('disconnected');

    srv.faults.refuseClaim = undefined;
    await untilConnected(hull, clock);
    expect(await waiting).toBe(hull.session);
    await hull.stop();
  });
});

describe('a link that drops', () => {
  it('moves to "disconnected" with the reason, reconnects and hands out the new session', async () => {
    const { hull, srv, clock } = setup();
    await hull.start();
    const before = hull.session;
    const transports = srv.transports;

    await srv.dropLink();
    await flush();
    expect(hull.state.status).toBe('disconnected');
    expect(hull.state.error).toBeInstanceOf(SparrowError);
    expect(hull.session).toBeUndefined();

    await untilConnected(hull, clock);
    expect(srv.transports).toBe(transports + 1);
    expect(hull.session).not.toBe(before);
    await hull.stop();
  });

  it('is not connected when the link drops while the schema is still being reconciled', async () => {
    const { hull, srv, shellFacet, clock } = setup();
    await hull.start();
    const featMod = makeSignedModule('feat.ui', '1.0.0', ['shell.app']);
    srv.addFile(featMod.hash, featMod.bytes);
    const featFacet = new FacetBuilder('feat.ui', '1.0.0', { id: 17, annotations: { 'web.modules': [featMod.rawEntry] } }).build();
    const download = gate();
    srv.faults.file = () => download.promise;
    await srv.dropLink();
    await srv.updateSchema([shellFacet, featFacet]);
    await clock.advance(1000);
    expect(hull.state.status).toBe('connecting');

    const states: string[] = [];
    hull.onConnectionChange((st) => states.push(st.status));
    await srv.dropLink(); // the new session ends while its modules are still downloading
    await flush();
    download.open();
    await flush();
    expect(states).not.toContain('connected');
    expect(hull.session).toBeUndefined();

    srv.faults.file = undefined;
    await untilConnected(hull, clock);
    expect(states).toEqual(['disconnected', 'connecting', 'connected']);
    await hull.stop();
  });
});

describe('an offline boot', () => {
  it('mounts modules in the "offline" state with no session, and they wait for the hub', async () => {
    const store = new MemorySnapshotStore();
    const first = setup({ snapshotStore: store });
    await first.hull.start();
    await first.hull.stop();

    const second = setup({ snapshotStore: store });
    second.srv.faults.refuseClaim = 503; // the hub is not reachable yet
    const atRegister: Array<{ status: string; session: unknown }> = [];
    const hull = createHull({
      baseUrl: 'https://mock.local',
      hostApi: '3.2.0',
      rootKeys: [rootKeys().pub],
      fetch: second.srv.fetchMock,
      connectTransport: second.srv.connectTransport,
      snapshotStore: store,
      clock: second.clock,
      reconnect: { minDelayMs: 100, maxDelayMs: 1000 },
      importer: async () => (host: ModuleHost) => {
        atRegister.push({ status: hull.state.status, session: host.session });
        second.registered.push(host);
      },
    });
    void hull.start();
    await eventually(() => atRegister.length > 0, 'the module to mount from the snapshot');
    expect(atRegister).toEqual([{ status: 'offline', session: undefined }]);
    await eventually(() => hull.state.error !== undefined, 'the first attempt to fail');
    expect(hull.state.status).toBe('offline');

    const host = second.registered[0];
    const early = host.waitReady({ timeoutMs: 500 }).catch((e: unknown) => e);
    await second.clock.advance(500);
    expect(((await early) as Error).message).toMatch(/timed out after 500 ms waiting for the hub \(offline: web: HTTP 503/);

    const waiting = host.waitReady({ timeoutMs: 60_000 });
    second.srv.faults.refuseClaim = undefined;
    await untilConnected(hull, second.clock);
    expect(await waiting).toBe(hull.session);
    await hull.stop();
  });
});

describe('the optimistic start', () => {
  it('falls back to a plain handshake after two refused starts, and a refused start never resets the count', async () => {
    const store = new MemorySnapshotStore();
    const first = setup({ snapshotStore: store });
    await first.hull.start();
    await first.hull.stop();

    // A hub whose claim still names the schema the snapshot holds while its sessions already run another one.
    const second = setup({ snapshotStore: store });
    const { shellFacet } = second;
    const extra = new FacetBuilder('feat.extra', '1.0.0', { id: 17 }).build();
    await second.srv.updateSchema([shellFacet, extra]);
    second.srv.faults.advertiseHash = first.srv.schemaHash;
    await second.hull.start();
    await untilConnected(second.hull, second.clock);
    // Two optimistic starts were refused (each ended by the hub's GoAway); the third waited for the Welcome.
    expect(second.srv.transports).toBe(3);
    expect(second.hull.schema.facets.map((f) => f.name)).toContain('feat.extra');
    await second.clock.advance(60_000);
    expect(second.hull.state.status).toBe('connected');
    expect(second.srv.transports).toBe(3);
    await second.hull.stop();
  });
});
