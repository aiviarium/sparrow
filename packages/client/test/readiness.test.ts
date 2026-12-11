// Fault injection for the connection to a hub: a dropped link, a slow or refused claim, a changed schema. A session is
// ready only with its schema applied, callers wait for it with a deadline, and reconnects back off.
import { describe, expect, it } from 'vitest';
import { FacetBuilder, SparrowError, Status } from '@aiviarium/sparrow';
import { createHubConnection, type ConnectionState, type HubConnection, type HubConnectionOptions } from '../src/index.js';
import { FakeClock, flush } from './fake-clock.js';
import { eventually } from './helpers.js';
import { buildTestServer } from './hub-fixtures.js';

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

/** A promise held shut until open() is called: a claim that is slow. */
function gate() {
  let open!: () => void;
  const promise = new Promise<void>((r) => (open = r));
  return { promise, open };
}

function setup(over: Partial<HubConnectionOptions> = {}, clock: FakeClock = new FakeClock()) {
  const mainFacet = new FacetBuilder('app.main', '1.0.0', { id: 16 }).build();
  const srv = buildTestServer([mainFacet]);
  const conn: HubConnection = createHubConnection({
    baseUrl: 'https://mock.local',
    fetch: srv.fetchMock,
    connectTransport: srv.connectTransport,
    clock,
    random: () => 0,
    reconnect: { minDelayMs: 100, maxDelayMs: 1000 },
    ...over,
  });
  return { conn, srv, clock, mainFacet };
}

/** Runs the clock, one reconnect step at a time, until the connection is up; an attempt in flight gets to finish. */
async function untilConnected(conn: HubConnection, clock: FakeClock, stepMs = 1000, steps = 20): Promise<void> {
  for (let i = 0; i < steps && conn.state.status !== 'connected'; i++) {
    await clock.advance(stepMs);
    if (conn.state.status === 'connecting') await eventually(() => conn.state.status !== 'connecting', 'the attempt to finish');
  }
  expect(conn.state.status).toBe('connected');
}

describe('a session is ready only with its schema applied', () => {
  it('stays "connecting" and hides the session while the claim is slow, then connects over the current schema', async () => {
    const { conn, srv } = setup();
    const claim = gate();
    srv.faults.claim = () => claim.promise;
    const seen: string[] = [];
    conn.onConnectionChange((st) => seen.push(`${st.status}:${conn.schema.name || '-'}:${conn.session ? 'session' : 'none'}`));

    const started = conn.start();
    await flush();
    expect(conn.state.status).toBe('connecting');
    expect(conn.session).toBeUndefined();
    let ready = false;
    void conn.waitReady().then(() => (ready = true));
    await flush();
    expect(ready).toBe(false);

    claim.open();
    await started;
    expect(conn.state.status).toBe('connected');
    expect(ready).toBe(true);
    // No listener saw a session before its schema: "connected" came with the schema and the session together.
    expect(seen).toEqual(['connecting:-:none', 'connected:app:session']);
    await conn.stop();
  });

  it('keeps a reconnect "connecting" until the changed schema is applied, and never connects over the old one', async () => {
    const { conn, srv, mainFacet, clock } = setup();
    await conn.start();

    const extraFacet = new FacetBuilder('app.extra', '1.0.0', { id: 17 }).build();
    const claim = gate();
    srv.faults.claim = () => claim.promise;
    const atConnected: number[] = [];
    conn.onConnectionChange((st) => {
      if (st.status === 'connected') atConnected.push(conn.schema.facets.length);
    });

    await srv.dropLink();
    await srv.updateSchema([mainFacet, extraFacet]); // the hub changed while the link was down
    await clock.advance(1000);
    expect(conn.state.status).toBe('connecting');
    expect(conn.session).toBeUndefined();

    claim.open();
    await untilConnected(conn, clock);
    expect(atConnected).toEqual([2]); // both facets: never the old schema
    await conn.stop();
  });
});

describe('reconnect backoff', () => {
  it('doubles the delay with jitter up to maxDelayMs and starts over after a successful connect', async () => {
    const clock = new FakeClock();
    const { conn, srv } = setup({ random: () => 0.5 }, clock);
    const at = watchAttempts(srv, clock, (n) => n <= 6);

    await conn.start(); // the first attempt fails; the connection keeps trying
    await clock.advance(4000);
    await eventually(() => conn.state.status === 'connected', 'connected');
    // Steps 100, 200, 400, 800, 1000 (capped) at three quarters of the step, for random() = 0.5.
    expect(at.gaps()).toEqual([75, 150, 300, 600, 750, 750]);

    const droppedAt = clock.now();
    const attempts = at.times.length;
    await srv.dropLink();
    await clock.advance(1000);
    expect(at.times.slice(attempts).map((t) => t - droppedAt)).toEqual([75]); // the counter reset with the connect
    await conn.stop();
  });

  it('keeps every delay within [step / 2, step] and never past maxDelayMs', async () => {
    const clock = new FakeClock();
    const rolls = [0, 0.999999];
    let n = 0;
    const { conn, srv } = setup({ random: () => rolls[n++ % 2] }, clock);
    const at = watchAttempts(srv, clock, () => true);
    await conn.start();
    await clock.advance(10_000);
    const gaps = at.gaps();
    expect(gaps.length).toBeGreaterThan(8);
    gaps.forEach((gap, i) => {
      const step = Math.min(1000, 100 * 2 ** i);
      expect(gap).toBeGreaterThanOrEqual(Math.floor(step / 2));
      expect(gap).toBeLessThanOrEqual(step);
    });
    await conn.stop();
  });

  it("follows the hub's retry-after, within the cap", async () => {
    const clock = new FakeClock();
    const { conn, srv } = setup({}, clock);
    const at = watchAttempts(srv, clock);
    await conn.start();
    const goAway = async (retryAfterMs: number) => {
      const sentAt = clock.now();
      const attempts = at.times.length;
      srv.session!.goAway(Status.unavailable, 'restarting', retryAfterMs);
      await clock.advance(5000);
      await eventually(() => conn.state.status === 'connected', 'connected');
      return at.times.slice(attempts).map((t) => t - sentAt);
    };
    expect(await goAway(400)).toEqual([400]);
    expect(await goAway(60_000)).toEqual([1000]); // capped at maxDelayMs
    await conn.stop();
  });
});

describe('wake', () => {
  it('reconnects at once and starts the delays over from the first', async () => {
    const clock = new FakeClock();
    const { conn, srv } = setup({ random: () => 0 }, clock);
    // The first three transports fail, so the connection is down and has already backed off when wake() is called.
    const at = watchAttempts(srv, clock, (n) => n <= 3);
    void conn.start();
    await flush();
    await clock.advance(50); // the second attempt fails, and 100 ms is now scheduled
    await flush();
    expect(conn.state.status).toBe('disconnected');
    expect(at.times).toHaveLength(2);

    const wokeAt = clock.now();
    conn.wake();
    await flush();
    expect(at.times).toHaveLength(3);
    expect(at.times[2]).toBe(wokeAt);

    // The counter started over: the next attempt is the first delay (50 ms at random() = 0), not the third.
    await clock.advance(49);
    expect(at.times).toHaveLength(3);
    await clock.advance(1);
    await eventually(() => conn.state.status === 'connected', 'connected');
    expect(at.times).toHaveLength(4);
    await conn.stop();
  });

  it('does nothing while connected, and after stop', async () => {
    const clock = new FakeClock();
    const { conn, srv } = setup({}, clock);
    await conn.start();
    const connected = srv.transports;
    conn.wake();
    await flush();
    expect(srv.transports).toBe(connected);
    expect(conn.state.status).toBe('connected');

    await srv.dropLink();
    await flush();
    expect(conn.state.status).toBe('disconnected');
    await conn.stop();
    const stopped = srv.transports;
    conn.wake();
    await clock.advance(5000);
    expect(srv.transports).toBe(stopped);
    expect(conn.state.status).toBe('stopped');
  });
});

describe('waitReady', () => {
  it('resolves at once when connected and after the link comes back when it dropped', async () => {
    const { conn, srv, clock } = setup();
    await conn.start();
    const first = await conn.waitReady();
    expect(first).toBe(conn.session);

    await srv.dropLink();
    await flush();
    expect(conn.state.status).toBe('disconnected');
    const waiting = conn.waitReady();
    await untilConnected(conn, clock);
    const second = await waiting;
    expect(second).toBe(conn.session);
    expect(second).not.toBe(first);
    await conn.stop();
  });

  it('gives up at the deadline and says what it waited for', async () => {
    const { conn, srv, clock } = setup();
    const claim = gate();
    srv.faults.claim = () => claim.promise; // a slow claim: the hub accepts the connection and never answers
    void conn.start();
    const waiting = conn.waitReady({ timeoutMs: 2000 }).catch((e: unknown) => e);
    await clock.advance(1999);
    await flush();
    await clock.advance(1);
    const err = (await waiting) as SparrowError;
    expect(err).toBeInstanceOf(SparrowError);
    expect(err.status).toBe(Status.unavailable);
    expect(err.notDispatched).toBe(true);
    expect(err.message).toMatch(/timed out after 2000 ms waiting for the hub \(connecting\)/);
    claim.open();
    await conn.stop();
  });

  it('ends on an abort signal and when the connection stops, and fails at once when nothing will reconnect', async () => {
    const { conn, srv } = setup({ reconnect: false });
    const claim = gate();
    srv.faults.claim = () => claim.promise;
    const started = conn.start();
    const ac = new AbortController();
    const aborted = conn.waitReady({ signal: ac.signal }).catch((e: unknown) => e);
    ac.abort();
    expect(((await aborted) as Error).message).toMatch(/aborted/);

    srv.faults.claim = undefined;
    srv.faults.refuseClaim = 503;
    claim.open();
    await expect(started).rejects.toThrow(/503/);
    // Reconnect is off and the hub refused: waiting would be for nothing.
    await expect(conn.waitReady()).rejects.toThrow(/not connected and not reconnecting \(disconnected: web: HTTP 503/);

    const other = setup();
    other.srv.faults.claim = () => gate().promise;
    void other.conn.start();
    const pending = other.conn.waitReady().catch((e: unknown) => e);
    await other.conn.stop();
    expect(((await pending) as Error).message).toMatch(/connection is stopped/);
  });
});

describe('a refused claim', () => {
  it('shows the failure as state, keeps retrying with backoff and connects once the hub accepts', async () => {
    const clock = new FakeClock();
    const { conn, srv } = setup({}, clock);
    const at = watchAttempts(srv, clock);
    let claims = 0;
    srv.faults.refuseClaim = 403;
    srv.faults.claim = () => {
      claims++;
    };
    const states: ConnectionState[] = [];
    conn.onConnectionChange((st) => states.push(st));

    await conn.start(); // reconnect is on: a refusal is not fatal
    const waiting = conn.waitReady({ timeoutMs: 60_000 });
    await clock.advance(50 + 100 + 200);
    expect(claims).toBe(4);
    expect(at.times).toEqual([]); // refused before any transport was opened
    expect(states.filter((s) => s.status === 'disconnected').every((s) => /HTTP 403/.test(s.error?.message ?? ''))).toBe(true);
    expect(conn.state.status).toBe('disconnected');

    srv.faults.refuseClaim = undefined;
    await untilConnected(conn, clock);
    expect(await waiting).toBe(conn.session);
    await conn.stop();
  });
});

describe('a first attempt that fails', () => {
  it('is no failure of start() while reconnect is left at its default, which is on', async () => {
    const { conn, srv } = setup({ reconnect: undefined });
    srv.faults.refuseClaim = 403;
    await conn.start();
    expect(conn.state.status).toBe('disconnected');
    await conn.stop();
  });
});

describe('a link that drops', () => {
  it('moves to "disconnected" with the reason, reconnects and hands out the new session', async () => {
    const { conn, srv, clock } = setup();
    await conn.start();
    const before = conn.session;
    const transports = srv.transports;

    await srv.dropLink();
    await flush();
    expect(conn.state.status).toBe('disconnected');
    expect(conn.state.error).toBeInstanceOf(SparrowError);
    expect(conn.session).toBeUndefined();

    await untilConnected(conn, clock);
    expect(srv.transports).toBe(transports + 1);
    expect(conn.session).not.toBe(before);
    await conn.stop();
  });
});

describe('the optimistic start', () => {
  it('falls back to a plain handshake after two refused starts, and a refused start never resets the count', async () => {
    const { conn, srv, clock, mainFacet } = setup();
    await conn.start();
    const first = srv.schemaHash;
    // While the link is down the hub moves on to another schema, but its claim still names the one the connection holds.
    await srv.dropLink();
    await srv.updateSchema([mainFacet, new FacetBuilder('feat.extra', '1.0.0', { id: 17 }).build()]);
    srv.faults.advertiseHash = first;
    await untilConnected(conn, clock);
    // Two optimistic starts were refused (each ended by the hub's GoAway); the third waited for the Welcome.
    expect(srv.transports).toBe(4);
    expect(conn.schema.facets.map((f) => f.name)).toContain('feat.extra');
    await clock.advance(60_000);
    expect(conn.state.status).toBe('connected');
    expect(srv.transports).toBe(4);
    await conn.stop();
  });

});
