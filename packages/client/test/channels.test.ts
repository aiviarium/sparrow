// Calls of every shape for the code a facet brings (src/channels.ts), over a session to a TS server: the input and
// output as JSON, byte streams at their JSON pointers, and a write answered once the call has taken the bytes.
import { describe, expect, it } from 'vitest';
import { FacetBuilder, Session, T, byteStream, field, makeSchema, memPair, stream } from '@aiviarium/sparrow';
import { openChannel, type ChannelSink } from '../src/index.js';
import { eventually } from './helpers.js';

const b = new FacetBuilder('acme.ports', '1.0.0', { id: 16 });
const connect = b.struct('PortConnect', [field('port', T.uint), field('data', byteStream())]);
const parcel = b.struct('Parcel', [field('label', T.string), field('content', byteStream())]);
const ports = b.service('Ports');
ports.method('connect', connect, byteStream()); // a TCP connection: the port in the input, its bytes both ways
ports.method('chat', stream(T.string), stream(T.string));
ports.method('sum', stream(T.uint), T.uint);
ports.method('fetch', T.string, parcel);
ports.method('refuse', T.unit, T.unit);
const files = b.service('Files'); // a second service, with a method of a name Ports has too
files.method('read', T.unit, T.string);
files.method('refuse', T.unit, T.unit);

async function pair() {
  const [a, c] = memPair();
  const [, cli] = await Promise.all([
    Session.accept(c, {
      schema: makeSchema('acme.hub', '1.0.0', [b.build()]),
      handlers: {
        'acme.ports': {
          connect: async (input: { port: number; data: number }, ctx: any) => {
            // The connection reaches its port: the bytes come back with the port in front.
            await ctx.sendBytes(0, new TextEncoder().encode(`:${input.port}`), false);
            for await (const chunk of ctx.byteChunks(input.data)) await ctx.sendBytes(0, chunk, false);
            await ctx.sendBytes(0, new Uint8Array(0), true);
          },
          chat: async function* (items: AsyncIterable<string>) {
            for await (const s of items) yield s.toUpperCase();
          },
          sum: async (items: AsyncIterable<number | bigint>) => {
            let n = 0;
            for await (const v of items) n += Number(v);
            return n;
          },
          fetch: async (label: string, ctx: any) => {
            // Its bytes go before the result that names their stream.
            await ctx.sendBytes(1, new TextEncoder().encode('hi'), true);
            return { label, content: 1 };
          },
          refuse: () => {
            throw new Error('not now');
          },
          read: () => 'read',
        },
      },
    }),
    Session.connect(a, {}),
  ]);
  return cli;
}

/** A sink that remembers what it is given. */
function sink() {
  const got = { items: [] as unknown[], data: [] as [string, number[], boolean][], end: undefined as undefined | { value?: unknown; error?: string; code?: string } };
  const s: ChannelSink = {
    item: (v) => got.items.push(v),
    data: (path, bytes, fin = false) => got.data.push([path, [...bytes], fin]),
    end: (r = {}) => (got.end = r),
  };
  return { s, got, ended: () => eventually(() => got.end !== undefined, 'the call to end') };
}
const never = () => new AbortController().signal;

describe('openChannel', () => {
  it('carries a TCP connection: the port in the input, bytes written at /data, the output bytes, and the end', async () => {
    const cli = await pair();
    const { s, got, ended } = sink();
    const ch = openChannel(cli, 'acme.ports', 'connect', { port: 5900 }, s, never());
    await ch.write('/data', Uint8Array.of(1, 2), false);
    await ch.write('/data', Uint8Array.of(3), false);
    await ch.close();
    await ended();
    expect(got.data).toEqual([['', [58, 53, 57, 48, 48], false], ['', [1, 2], false], ['', [3], false], ['', [], true]]);
    expect(got.end).toEqual({});
    await expect(ch.write('/other', Uint8Array.of(1), false)).rejects.toThrow('no byte stream at "/other"');
  });

  it('carries streams of items both ways, and the result of a client stream', async () => {
    const cli = await pair();
    const chat = sink();
    const ch = openChannel(cli, 'acme.ports', 'chat', undefined, chat.s, never());
    await ch.send('hello');
    await ch.send('world');
    await ch.close();
    await chat.ended();
    expect([chat.got.items, chat.got.end]).toEqual([['HELLO', 'WORLD'], {}]);

    const sum = sink();
    const up = openChannel(cli, 'acme.ports', 'sum', undefined, sum.s, never());
    for (const n of [1, 2, '3']) await up.send(n); // a number also from its digits
    await up.close();
    await sum.ended();
    expect([sum.got.items, sum.got.end]).toEqual([[], { value: 6 }]);
    await expect(up.write('', Uint8Array.of(1), false)).rejects.toThrow(); // the call is over
  });

  it('refuses what has no method or is not the JSON of its input, and ends with the error a facet fails with', async () => {
    const cli = await pair();
    const { s, got, ended } = sink();
    expect(() => openChannel(cli, 'acme.nothing', 'connect', {}, s, never())).toThrow('no facet "acme.nothing"');
    expect(() => openChannel(cli, 'acme.ports', 'nothing', {}, s, never())).toThrow('no method "nothing"');
    expect(() => openChannel(cli, 'acme.ports', 'refuse', null, s, never())).toThrow('ambiguous in facet acme.ports: Ports.refuse, Files.refuse');
    expect(() => openChannel(cli, 'acme.ports', 'connect', { port: 'x' }, s, never())).toThrow('$.port: want an unsigned integer');
    openChannel(cli, 'acme.ports', 'Ports.refuse', null, s, never());
    await ended();
    expect(got.end?.error).toContain('not now');
    expect(got.end?.code).toBe('unknown'); // the status it ends with, for a caller to tell a failure by
  });

  it('carries a result that holds a byte stream: its bytes at their pointer, then the end with the rest', async () => {
    const cli = await pair();
    const { s, got, ended } = sink();
    openChannel(cli, 'acme.ports', 'fetch', 'x', s, never());
    await ended();
    expect(got.data).toEqual([['/content', [104, 105], false], ['/content', [], true]]);
    expect(got.end).toEqual({ value: { label: 'x', content: null } });
  });

  it('names a method as Service.method, or by a name no other service has (method_names)', async () => {
    const cli = await pair();
    for (const name of ['Files.read', 'read']) {
      const { s, got, ended } = sink();
      openChannel(cli, 'acme.ports', name, null, s, never());
      await ended();
      expect(got.end).toEqual({ value: 'read' });
    }
  });

  it('ends the call at its signal, with no end for the code that cancelled, and fails a write waiting for it', async () => {
    const cli = await pair();
    const { s, got } = sink();
    const ac = new AbortController();
    const ch = openChannel(cli, 'acme.ports', 'chat', undefined, s, ac.signal);
    await ch.send('one');
    await eventually(() => got.items.length === 1, 'the first item');
    ac.abort();
    await expect(ch.send('two')).rejects.toThrow();
    await new Promise((r) => setTimeout(r, 20));
    expect(got.end).toBeUndefined();
  });
});
