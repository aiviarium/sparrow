// The bridge of a web asset, from inside its frame (src/code.ts): what it sends the client and what it does with what the client tells it, and the WebSocket stand-in over a call's bytes, driven as noVNC drives a raw channel.
import { describe, expect, it } from 'vitest';
import { connect, socketOf, type CodeCall } from '../src/code.js';

const later = () => new Promise<void>((r) => setImmediate(r));

const context = { host: 'web', hub: 'https://hub.example', facet: 'acme.ports', theme: { kind: 'dark', tokens: {} } };

/** The client's end of the bridge: what the code posts is recorded, answered by `answer`, and what the client says is told to the code. */
function client(answer: (m: any) => unknown = () => null) {
  const sent: any[] = [];
  let listener: (e: { source: unknown; data: any }) => void = () => {};
  const parent = {
    postMessage(m: any) {
      sent.push(m);
      if (m.id === undefined) return;
      const r = m.method === 'initialize' ? context : answer(m);
      queueMicrotask(() => say({ jsonrpc: '2.0', id: m.id, ...(r instanceof Error ? { error: { code: -32004, message: r.message } } : { result: r }) }));
    },
  };
  const say = (data: unknown) => listener({ source: parent, data });
  const self = { addEventListener: (_: 'message', h: typeof listener) => void (listener = h) };
  return { parent, self, sent, say };
}
const note = (method: string, params: unknown) => ({ jsonrpc: '2.0', method, params });

describe('connect', () => {
  it('initializes, calls, and tells the theme and the context as they change', async () => {
    const c = client((m) => ({ echoed: m.params }));
    const b = await connect(c);
    expect(b.context).toEqual(context);
    expect(await b.call('get', { id: 1 }, 'acme.other')).toEqual({ echoed: { method: 'get', input: { id: 1 }, facet: 'acme.other' } });
    const themes: unknown[] = [];
    const sub = b.on('theme', (t) => themes.push(t));
    c.say(note('theme', { kind: 'light', tokens: {} }));
    sub.dispose();
    c.say(note('theme', { kind: 'dark', tokens: {} }));
    expect(themes).toEqual([{ kind: 'light', tokens: {} }]);
    b.resize(300);
    expect(c.sent.at(-1)).toEqual(note('resize', { height: 300 }));
  });

  it('makes a duplex bytes call: writes are copied, wait for the id and are kept once the client answers, output bytes before ondata is set are kept, and done is the result', async () => {
    let streams = 0;
    const c = client((m) => (m.method === 'stream' ? `c${++streams}` : m.params.id === 'c1' ? null : new Error('the call has ended')));
    const b = await connect(c);
    const call = b.stream('connect', { port: 5900 }, 'acme.ports');
    const buf = Uint8Array.of(1, 2);
    const first = call.write('/data', buf);
    buf[0] = 9;
    const last = call.write('/data', Uint8Array.of(3), true);
    call.close();
    await Promise.all([first, last]);
    expect(c.sent.slice(1).map((m) => [m.method, m.params])).toEqual([
      ['stream', { method: 'connect', input: { port: 5900 }, facet: 'acme.ports' }],
      ['write', { id: 'c1', path: '/data', bytes: Uint8Array.of(1, 2) }],
      ['write', { id: 'c1', path: '/data', bytes: Uint8Array.of(3), fin: true }],
      ['close', { id: 'c1' }],
    ]);
    c.say(note('data', { id: 'c1', path: '', bytes: Uint8Array.of(7) }));
    const got: unknown[] = [];
    call.ondata = (path, bytes, fin) => got.push([path, [...bytes], fin]);
    c.say(note('data', { id: 'c1', path: '', bytes: new Uint8Array(0), fin: true }));
    c.say(note('end', { id: 'c1', value: 'ok' }));
    expect(got).toEqual([['', [7], false], ['', [], true]]);
    expect(await call.done).toBe('ok');
    const over = b.stream('connect');
    await expect(over.write('/data', Uint8Array.of(1))).rejects.toThrow('the call has ended');
  });

  it('iterates items, cancels a call whose iteration is left, and rejects with a failure or a refusal', async () => {
    const c = client((m) => 's' + m.id);
    const b = await connect(c);
    const a = b.stream('watch');
    await later();
    c.say(note('item', { id: 's2', value: 1 }));
    c.say(note('item', { id: 's2', value: 2 }));
    const seen: unknown[] = [];
    for await (const x of a) {
      seen.push(x);
      if (seen.length === 2) break;
    }
    await later();
    expect(seen).toEqual([1, 2]);
    expect(c.sent.at(-1)).toEqual(note('cancel', { id: 's2' }));
    expect(await a.done).toBeUndefined();

    const f = b.stream('watch');
    await later();
    c.say(note('end', { id: 's3', error: 'gone' }));
    await expect(f.done).rejects.toThrow('gone');
    await expect(async () => { for await (const _ of f); }).rejects.toThrow('gone');

    const refused = b.stream('nope');
    c.say({ jsonrpc: '2.0', id: 4, error: { code: -32004, message: 'no such method' } });
    await expect(refused.done).rejects.toThrow('no such method');
  });
});

/** A raw channel taken as noVNC takes one: it must have its members, is given its handlers, and counts as opened where it reads open as it is attached and again at each open event, so a channel opens once only where it reads connecting until its open event. */
function attach(raw: any) {
  const members = [...Object.keys(raw), ...Object.getOwnPropertyNames(Object.getPrototypeOf(raw))];
  for (const p of ['send', 'close', 'binaryType', 'onerror', 'onmessage', 'onopen', 'protocol', 'readyState']) expect(members, p).toContain(p);
  raw.binaryType = 'arraybuffer';
  const seen = { open: 0, messages: [] as number[][], closed: undefined as any, errors: 0 };
  if (raw.readyState === raw.OPEN) seen.open++;
  raw.onopen = () => seen.open++;
  raw.onmessage = (e: { data: ArrayBuffer }) => seen.messages.push([...new Uint8Array(e.data)]);
  raw.onclose = (e: any) => (seen.closed = { code: e.code, reason: e.reason, wasClean: e.wasClean });
  raw.onerror = () => seen.errors++;
  return seen;
}

/** A call a test drives. */
function stub() {
  const writes: [string, number[], boolean][] = [];
  let closed = 0;
  let end!: { resolve(v: unknown): void; reject(e: Error): void };
  const done = new Promise<unknown>((resolve, reject) => (end = { resolve, reject }));
  const call = { done, ondata: undefined, close: () => closed++, write: async (p: string, b: Uint8Array, fin = false) => void writes.push([p, [...b], fin]) } as unknown as CodeCall;
  return { call, writes, closes: () => closed, end, out: (path: string, ...b: number[]) => call.ondata?.(path, Uint8Array.from(b), false) };
}

describe('socketOf', () => {
  it('connects as it is made, opens once a microtask later, and carries bytes both ways as a raw channel does', async () => {
    const s = stub();
    const ws = socketOf(s.call, '/data', '');
    const seen = attach(ws);
    expect([ws.readyState, ws.CONNECTING, ws.OPEN, ws.CLOSING, ws.CLOSED, ws.protocol]).toEqual([0, 0, 1, 2, 3, '']);
    await Promise.resolve();
    expect([ws.readyState, seen.open]).toEqual([1, 1]);
    s.out('', 1, 2);
    s.out('/other', 9);
    s.out('', 3);
    expect(seen.messages).toEqual([[1, 2], [3]]);
    const sq = new Uint8Array(8); // a send queue that is reused, as noVNC's is
    sq.set([4, 5, 6]);
    ws.send(new Uint8Array(sq.buffer, 0, 3));
    sq.set([0, 0, 0]);
    ws.send('hi');
    ws.send(Uint8Array.of(7).buffer);
    expect(s.writes).toEqual([['/data', [4, 5, 6], false], ['/data', [104, 105], false], ['/data', [7], false]]);
    ws.addEventListener('message', () => seen.messages.push([-1]));
    s.out('', 8);
    expect(seen.messages.slice(-2)).toEqual([[8], [-1]]);
  });

  it('closes by ending the call\'s input, and is closed once the call ends, cleanly or with the problem it failed with', async () => {
    const s = stub();
    const ws = socketOf(s.call, '/data', '');
    const seen = attach(ws);
    await Promise.resolve();
    expect(seen.open).toBe(1);
    ws.close();
    expect([ws.readyState, s.closes()]).toEqual([2, 1]);
    ws.send('late');
    expect(s.writes).toEqual([]);
    s.end.resolve(undefined);
    await later();
    expect([ws.readyState, seen.closed]).toEqual([3, { code: 1000, reason: '', wasClean: true }]);

    const f = stub();
    const failing = socketOf(f.call);
    const failed = attach(failing);
    f.end.reject(new Error('the facet went away'));
    await later();
    expect([failing.readyState, failed.errors, failed.closed]).toEqual([3, 1, { code: 1006, reason: 'the facet went away', wasClean: false }]);
    f.out('', 1);
    expect(failed.messages).toEqual([]);
  });
});
