// The JSON form (src/json.ts) against the vectors of ../test-vectors/bridges.json, and what the vectors don't
// say: the byte streams of a call, which the code bridge writes at their JSON pointers.
import { describe, expect, it } from 'vitest';
import { FacetBuilder, T, byteStream, facetOf, field, list, optional, optionalField, stream, type TypeRef } from '../src/schema.js';
import { Codec, ValueError } from '../src/value.js';
import { JsonForm, type ByteStreams, type JsonProtocol } from '../src/json.js';
import { byName, fromTJ, hex, loadVectors } from './helpers/tjson.js';

// JSON a JavaScript client holds: an integer beyond 2^53 is its digits, as the form writes it.
const parse = (text: string): unknown => (JSON.parse as (t: string, r: (k: string, v: unknown, c: { source: string }) => unknown) => unknown)(text, (_, v, c) => (typeof v === 'number' && Number.isInteger(v) && !Number.isSafeInteger(v) ? c.source : v));

describe('the JSON form of the vectors', () => {
  const doc = loadVectors('bridges.json');
  const facets = new Map<string, { codec: Codec; forms: Map<string, JsonForm> }>();
  const of = (name: string, protocol: string) => {
    let f = facets.get(name);
    if (!f) {
      const facet = facetOf(fromTJ(byName().get(name).input));
      facets.set(name, (f = { codec: new Codec(facet), forms: new Map() }));
    }
    if (!f.forms.has(protocol)) f.forms.set(protocol, new JsonForm(f.codec.facet, protocol as JsonProtocol));
    return { codec: f.codec, form: f.forms.get(protocol)! };
  };

  for (const v of doc.vectors.filter((x) => x.type === 'json_form')) {
    it(`${v.name}: writes ${v.json.slice(0, 40)} and reads it back, and what else reads as the same`, () => {
      const { codec, form } = of(v.facet, v.protocol);
      const ref = v.ref as TypeRef;
      expect(form.write(ref, codec.decode(ref, Buffer.from(v.cbor, 'hex')))).toEqual(parse(v.json));
      for (const text of [v.json, ...(v.reads ?? [])]) expect(hex(codec.encode(ref, form.read(ref, parse(text)))), text).toBe(v.cbor);
    });
  }

  for (const v of doc.vectors.filter((x) => x.type === 'json_refused')) {
    it(`${v.name}: refuses at ${v.path}`, () => {
      const { form } = of(v.facet, v.protocol);
      const e = (() => { try { form.read(v.ref, parse(v.json)); } catch (x) { return x; } })();
      expect(e).toBeInstanceOf(ValueError);
      expect((e as ValueError).path).toBe(v.path);
    });
  }
});

describe('the byte streams of a call', () => {
  const b = new FacetBuilder('acme.ports', '1.0.0');
  const connect = b.struct('Connect', [field('port', T.uint), field('data', byteStream()), optionalField('note', T.string)]);
  const bundle = b.struct('Bundle', [field('name', T.string), field('parts', list(byteStream())), field('cover', optional(byteStream()))]);
  const form = new JsonForm(b.build());

  it('opens each [4] of an input as the next token at its JSON pointer, whatever JSON holds there', () => {
    const streams: ByteStreams = new Map();
    expect(form.read(connect, { port: 5900, data: 'anything' }, streams)).toEqual({ port: 5900, data: 1 });
    expect(streams).toEqual(new Map([[1, '/data']]));
    const many: ByteStreams = new Map();
    expect(form.read(bundle, { name: 'a~/b', parts: [null, null], cover: {} }, many)).toEqual({ name: 'a~/b', parts: [1, 2], cover: 3 });
    expect(many).toEqual(new Map([[1, '/parts/0'], [2, '/parts/1'], [3, '/cover']]));
    const absent: ByteStreams = new Map();
    expect(form.read(connect, { port: 1 }, absent)).toEqual({ port: 1, data: 1 }); // a field needs no JSON where it is a stream
    expect(() => form.read(connect, { port: 1 })).toThrow('a byte stream has no JSON form');
    // An optional stream is opened too, absent or null: the code has no other way to ask for it.
    const optionals: ByteStreams = new Map();
    expect(form.read(bundle, { name: 'a', parts: [] }, optionals)).toEqual({ name: 'a', parts: [], cover: 1 });
    expect(form.read(bundle, { name: 'a', parts: [], cover: null }, new Map())).toEqual({ name: 'a', parts: [], cover: 1 });
    expect(optionals).toEqual(new Map([[1, '/cover']]));
    expect(form.read(bundle, { name: 'a', parts: [] })).toEqual({ name: 'a', parts: [] }); // with no streams to open, absent stays absent
  });

  it('writes an output with the tokens it holds as null, and where their streams are', () => {
    const streams: ByteStreams = new Map();
    expect(form.write(bundle, { name: 'x', parts: [7, 9], cover: null }, streams)).toEqual({ name: 'x', parts: [null, null], cover: null });
    expect(streams).toEqual(new Map([[7, '/parts/0'], [9, '/parts/1']]));
  });

  it('takes a whole-value [4] as token 0 at the pointer that is empty, and a stream as the form of its item', () => {
    const streams: ByteStreams = new Map();
    expect([form.read(byteStream(), undefined, streams), form.write(byteStream(), undefined, streams), [...streams]]).toEqual([null, null, [[0, '']]]);
    expect(form.read(stream(T.uint), '7')).toBe(7);
  });
});
