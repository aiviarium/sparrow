// The JSON form of a facet's values (sparrow.bridges.json), over the value representation of ./value.ts: what a
// client that speaks JSON, as the code a facet brings does, reads and writes for a call over a Sparrow session.
//
// read takes parsed JSON (or what the structured clone of a message carries) and makes the value a Codec encodes;
// write takes what a Codec decodes and makes JSON. It follows go/value/json.go: the names, the forms the table
// reads, absent lists and maps read as empty, and the `$.path` of the value that has the wrong form in a refusal.
// Two things come of JavaScript: a 64-bit integer that is not a safe integer is written as a string of its digits,
// and a timestamp reads as a number of epoch seconds, so its fraction isn't cut to a millisecond.
//
// A byte stream has no JSON form. Where a caller passes `streams`, each [4] inside a value is a byte token and
// `streams` gets its JSON pointer: reading an input gives each [4] the next token (whatever JSON holds there,
// absent too), writing an output takes the tokens it holds, and a whole-value [4] is token 0 at the pointer ''.
// The JSON holds null in their place.

import { T, isByteStream, isOptional, isRemoved, isSparse, typeIndex, type Facet, type Field, type Sigil, type TypeDef, type TypeRef } from './schema.js';
import { MAX_VALUE_DEPTH, ValueError, uuidToString, type DynamicValue, type UnionValue } from './value.js';

/** The names a protocol's annotation gives, `sparrow.http` or `sparrow.jsonrpc`; empty for Sparrow's own. */
export type JsonProtocol = 'http' | 'jsonrpc' | '';

/** The JSON pointers of the byte streams of a value, by token. */
export type ByteStreams = Map<number, string>;

const INT_TEXT = /^-?\d+$/;
const DECIMAL = /^-?\d+(\.\d+)?([eE][+-]?\d+)?$/;
const UUID = /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
const TIME = /^(\d{4})-(\d\d)-(\d\d)T(\d\d):(\d\d):(\d\d)(?:\.(\d+))?(Z|[+-]\d\d:\d\d)$/;
const I64_MIN = -(1n << 63n);
const I64_MAX = (1n << 63n) - 1n;
const U64_MAX = (1n << 64n) - 1n;
const SAFE = BigInt(Number.MAX_SAFE_INTEGER);

type Obj = Record<string, unknown>;
type Enum = TypeDef & { kind: 'enum' };

const isObject = (x: unknown): x is Obj => x !== null && typeof x === 'object' && !Array.isArray(x) && !(x instanceof Map) && !ArrayBuffer.isView(x);
const put = (o: Obj, k: string, v: unknown) => void Object.defineProperty(o, k, { value: v, enumerable: true, writable: true, configurable: true });
const pointer = (parent: string, key: string | number) => `${parent}/${String(key).replaceAll('~', '~0').replaceAll('/', '~1')}`;

function refuse(path: string, what: string): never {
  throw new ValueError(path, what);
}

/** The name a field's annotation gives: the member `name` of its map. */
function annotatedName(a: unknown): string | undefined {
  const n = a instanceof Map ? a.get('name') : isObject(a) ? a.name : undefined;
  return typeof n === 'string' && n !== '' ? n : undefined;
}

/** The JSON form of the values of one facet, with the JSON names of a protocol. */
export class JsonForm {
  private readonly types: Map<number, TypeDef>;
  private readonly sigils = new Map<number, Sigil>();
  private readonly names = new Map<TypeDef, Map<number, string>>();

  constructor(
    readonly facet: Facet,
    protocol: JsonProtocol = '',
  ) {
    this.types = typeIndex(facet.types);
    for (const s of facet.sigils) this.sigils.set(s.id, s);
    if (!protocol) return;
    // Names that clash within a type count as absent (sparrow.bridges.annotations.malformed_annotations).
    for (const t of facet.types) {
      if (t.kind !== 'struct' && t.kind !== 'union') continue;
      const own = new Map<number, string>();
      const seen = new Set<string>();
      let clash = false;
      for (const f of t.kind === 'struct' ? t.fields : t.variants) {
        if (isRemoved(f)) continue;
        const n = annotatedName(f.annotations[`sparrow.${protocol}`]);
        if (n !== undefined) own.set(f.tag, n);
        clash ||= seen.has(n ?? f.name);
        seen.add(n ?? f.name);
      }
      if (own.size && !clash) this.names.set(t, own);
    }
  }

  /**
   * The value (as ./value.ts has it) of the JSON of type t, a `[3, T]` read as its item T. Refuses with a ValueError
   * that names the path of the value that has the wrong form.
   */
  read(t: TypeRef, json: unknown, streams?: ByteStreams): unknown {
    return isByteStream(t) ? this.wholeStream(streams, '$') : this.rd(t, json, '$', '', 0, streams);
  }

  /** The JSON of a value of type t, a `[3, T]` written as its item T. */
  write(t: TypeRef, value: unknown, streams?: ByteStreams): unknown {
    return isByteStream(t) ? this.wholeStream(streams, '') : this.wr(t, value, '', 0, streams);
  }

  /** The whole input or output of a method is a byte stream: token 0 at the pointer ''. */
  private wholeStream(streams: ByteStreams | undefined, path: string): null {
    if (!streams) refuse(path, 'a byte stream has no JSON form');
    streams.set(0, '');
    return null;
  }

  private name(t: TypeDef, f: Field): string {
    return this.names.get(t)?.get(f.tag) ?? f.name;
  }

  private live(t: TypeDef): Field[] {
    return (t.kind === 'struct' ? t.fields : t.kind === 'union' ? t.variants : []).filter((f) => !isRemoved(f));
  }

  /** The type a reference stands for, through aliases. */
  private resolve(t: TypeRef): TypeRef {
    for (let i = 0; i <= MAX_VALUE_DEPTH && typeof t === 'number'; i++) {
      const d = this.types.get(t);
      if (d?.kind !== 'alias') break;
      t = d.target;
    }
    return t;
  }

  private stringKeyed(key: TypeRef): boolean {
    return this.resolve(key) === T.string;
  }

  private nullable(t: TypeRef): boolean {
    return t === T.unit || (Array.isArray(t) && t[0] === 2);
  }

  /** The name of the value of an enum: its sigil's after the enum's name and a dot. */
  private valueName(e: Enum, s: Sigil): string {
    const prefix = `${e.name}.`;
    return s.name.length > prefix.length && s.name.startsWith(prefix) ? s.name.slice(prefix.length) : s.name;
  }

  private valuesOf(e: Enum): Sigil[] {
    return e.values.map((v) => this.sigils.get(v)).filter((s): s is Sigil => !!s);
  }

  private rd(t: TypeRef, x: unknown, path: string, ptr: string, depth: number, streams?: ByteStreams): unknown {
    if (depth > MAX_VALUE_DEPTH) refuse(path, 'nested too deeply');
    if (Array.isArray(t)) {
      switch (t[0]) {
        case 0:
          if (!Array.isArray(x)) refuse(path, 'want an array');
          return x.map((e, i) => this.rd(t[1], e, `${path}[${i}]`, pointer(ptr, i), depth + 1, streams));
        case 1: {
          if (this.stringKeyed(t[1])) {
            if (!isObject(x)) refuse(path, 'want an object');
            const out: Obj = {};
            for (const [k, e] of Object.entries(x)) put(out, k, this.rd(t[2], e, `${path}.${k}`, pointer(ptr, k), depth + 1, streams));
            return out;
          }
          if (!Array.isArray(x)) refuse(path, 'want an array of [key, value] arrays');
          return new Map(
            x.map((e, i): [unknown, unknown] => {
              if (!Array.isArray(e) || e.length !== 2) refuse(`${path}[${i}]`, 'want [key, value]');
              return [this.rd(t[1], e[0], `${path}[${i}][0]`, `${pointer(ptr, i)}/0`, depth + 1, streams), this.rd(t[2], e[1], `${path}[${i}][1]`, `${pointer(ptr, i)}/1`, depth + 1, streams)];
            }),
          );
        }
        case 2:
          return x === null || x === undefined ? null : this.rd(t[1], x, path, ptr, depth + 1, streams);
        case 3:
          return this.rd(t[1], x, path, ptr, depth + 1, streams);
        default:
          if (!streams) refuse(path, 'a byte stream has no JSON form');
          streams.set(streams.size + 1, ptr);
          return streams.size;
      }
    }
    switch (t) {
      case T.unit:
        return x === null || x === undefined ? null : refuse(path, 'want null');
      case T.bool:
        return typeof x === 'boolean' ? x : refuse(path, 'want true or false');
      case T.string:
        return typeof x === 'string' ? x : refuse(path, 'want a string');
      case T.int:
      case T.uint:
        return this.readInt(x, t === T.int, path);
      case T.float32:
      case T.float64:
        return this.readFloat(x, path);
      case T.bytes:
        return this.readBytes(x, path);
      case T.timestamp:
        return this.readTime(x, path);
      case T.uuid:
        return typeof x === 'string' && UUID.test(x) ? x.toLowerCase() : refuse(path, 'want a UUID of 36 characters');
      case T.symbol:
        return typeof x === 'string' ? x : refuse(path, 'want a symbol name');
      case T.dynamic: {
        if (!isObject(x) || Object.keys(x).length !== 2 || !('value' in x)) refuse(path, 'want {"type": <TypeId>, "value": <value>}');
        const id = Number(this.readInt(x.type, false, `${path}.type`));
        if (id > 11 && !this.types.has(id)) refuse(path, `type ${id} is not defined`);
        return { type: id, value: this.rd(id, x.value, `${path}.value`, '', depth + 1) } satisfies DynamicValue;
      }
    }
    const d = this.types.get(t);
    if (!d) return refuse(path, `unknown type ${t}`);
    switch (d.kind) {
      case 'alias':
        return this.rd(d.target, x, path, ptr, depth + 1, streams);
      case 'enum': {
        const found = typeof x === 'string' ? this.valuesOf(d).find((s) => s.name === x || this.valueName(d, s) === x) : undefined;
        return found ? this.valueName(d, found) : refuse(path, `want one of ${this.valuesOf(d).map((s) => JSON.stringify(this.valueName(d, s))).join(', ')}`);
      }
      case 'union': {
        const keys = isObject(x) ? Object.keys(x) : [];
        if (!isObject(x) || keys.length !== 1) refuse(path, `want an object with one member, a variant of ${d.name}`);
        const f = this.live(d).find((v) => this.name(d, v) === keys[0]);
        if (!f) refuse(path, `${d.name} has no variant ${JSON.stringify(keys[0])}`);
        return { variant: f.name, value: this.rd(f.type, x[keys[0]], `${path}.${keys[0]}`, pointer(ptr, keys[0]), depth + 1, streams) } satisfies UnionValue;
      }
      case 'struct': {
        if (!isObject(x)) refuse(path, `want an object (${d.name})`);
        const fields = this.live(d);
        const out: Obj = {};
        for (const [k, e] of Object.entries(x)) {
          const f = fields.find((g) => this.name(d, g) === k);
          if (!f) refuse(path, `${d.name} has no member ${JSON.stringify(k)}`);
          if (e === null && (isOptional(f) || (streams && this.streamOf(f.type)))) continue; // a stream is opened below
          put(out, f.name, this.rd(f.type, e, `${path}.${k}`, pointer(ptr, k), depth + 1, streams));
        }
        if (isSparse(d)) return out;
        for (const f of fields) {
          if (Object.hasOwn(out, f.name)) continue;
          // A byte stream has no JSON form: where the caller opens streams, an optional one is opened as a required one is.
          const s = streams && this.streamOf(f.type);
          if (s) {
            put(out, f.name, this.rd(s, undefined, `${path}.${this.name(d, f)}`, pointer(ptr, this.name(d, f)), depth + 1, streams));
            continue;
          }
          if (isOptional(f) || this.nullable(f.type)) continue;
          const r = this.resolve(f.type);
          if (isByteStream(r)) put(out, f.name, this.rd(r, undefined, `${path}.${this.name(d, f)}`, pointer(ptr, this.name(d, f)), depth + 1, streams)); // whatever JSON holds there, nothing too
          else if (Array.isArray(r) && r[0] === 0) put(out, f.name, []);
          else if (Array.isArray(r) && r[0] === 1) put(out, f.name, this.stringKeyed(r[1]) ? {} : new Map());
          else refuse(path, `${d.name} needs ${JSON.stringify(this.name(d, f))}`);
        }
        return out;
      }
    }
  }

  /** The byte stream a field's type is, optional or not, or undefined. */
  private streamOf(t: TypeRef): TypeRef | undefined {
    const r = this.resolve(t);
    if (isByteStream(r)) return r;
    if (Array.isArray(r) && r[0] === 2) return this.streamOf(r[1]);
    return undefined;
  }

  private readInt(x: unknown, signed: boolean, path: string): number | bigint {
    const what = signed ? 'want an integer' : 'want an unsigned integer';
    let n: bigint;
    if (typeof x === 'number' && Number.isInteger(x) && Math.abs(x) < 2 ** 53) n = BigInt(x);
    else if (typeof x === 'bigint') n = x;
    else if (typeof x === 'string' && INT_TEXT.test(x) && (signed || x[0] !== '-')) n = BigInt(x);
    else return refuse(path, what);
    if (signed ? n < I64_MIN || n > I64_MAX : n < 0n || n > U64_MAX) refuse(path, `${what} of 64 bits, not ${n}`);
    return n >= -SAFE && n <= SAFE ? Number(n) : n;
  }

  private readFloat(x: unknown, path: string): number {
    if (typeof x === 'number') return x;
    if (typeof x === 'bigint') return Number(x);
    if (x === 'NaN') return NaN;
    if (x === 'Infinity') return Infinity;
    if (x === '-Infinity') return -Infinity;
    if (typeof x === 'string' && DECIMAL.test(x)) return Number(x);
    return refuse(path, typeof x === 'string' ? `want a number, not ${JSON.stringify(x)}` : 'want a number');
  }

  private readBytes(x: unknown, path: string): Uint8Array {
    if (x instanceof Uint8Array) return x;
    if (typeof x !== 'string') return refuse(path, 'want a base64 string');
    // Base64 with padding, or base64url padded or not; a string with `+` or `/` must be padded.
    const body = x.replace(/={0,2}$/, '');
    const padded = body.length !== x.length;
    const std = /[+/]/.test(body);
    if (!/^[A-Za-z0-9+/_-]*$/.test(body) || (std && /[-_]/.test(body)) || (padded ? x.length % 4 !== 0 : std ? x.length % 4 !== 0 : x.length % 4 === 1)) refuse(path, 'want a base64 string');
    const bin = atob(body.replaceAll('-', '+').replaceAll('_', '/').padEnd(Math.ceil(body.length / 4) * 4, '='));
    return Uint8Array.from(bin, (c) => c.charCodeAt(0));
  }

  private readTime(x: unknown, path: string): number {
    if (typeof x === 'number' && Number.isFinite(x)) return x;
    const m = typeof x === 'string' ? TIME.exec(x) : null;
    if (!m) return refuse(path, 'want an RFC 3339 time or a number of seconds');
    const [y, mo, d, h, mi, s] = m.slice(1, 7).map(Number);
    const at = new Date(Date.UTC(y, mo - 1, d, h, mi, s));
    if (at.getUTCMonth() !== mo - 1 || at.getUTCDate() !== d || h > 23 || mi > 59 || s > 59) refuse(path, 'want an RFC 3339 time or a number of seconds');
    const zone = m[8] === 'Z' ? 0 : (m[8][0] === '-' ? -1 : 1) * (Number(m[8].slice(1, 3)) * 3600 + Number(m[8].slice(4, 6)) * 60);
    return at.getTime() / 1000 - zone + (m[7] ? Number(`0.${m[7]}`) : 0);
  }

  private wr(t: TypeRef, v: unknown, ptr: string, depth: number, streams?: ByteStreams): unknown {
    if (depth > MAX_VALUE_DEPTH) refuse('', 'nested too deeply');
    if (Array.isArray(t)) {
      switch (t[0]) {
        case 0:
          return (v as unknown[]).map((e, i) => this.wr(t[1], e, pointer(ptr, i), depth + 1, streams));
        case 1: {
          const entries = v instanceof Map ? [...v.entries()] : Object.entries(v as Obj);
          if (this.stringKeyed(t[1])) {
            const out: Obj = {};
            for (const [k, e] of entries) put(out, String(k), this.wr(t[2], e, pointer(ptr, String(k)), depth + 1, streams));
            return out;
          }
          return entries.map(([k, e], i) => [this.wr(t[1], k, `${pointer(ptr, i)}/0`, depth + 1, streams), this.wr(t[2], e, `${pointer(ptr, i)}/1`, depth + 1, streams)]);
        }
        case 2:
          return v === null || v === undefined ? null : this.wr(t[1], v, ptr, depth + 1, streams);
        case 3:
          return this.wr(t[1], v, ptr, depth + 1, streams);
        default:
          if (!streams) refuse('', 'a byte stream has no JSON form');
          streams.set(Number(v), ptr);
          return null;
      }
    }
    switch (t) {
      case T.unit:
        return null;
      case T.bool:
      case T.string:
        return v;
      case T.symbol:
        return typeof v === 'number' ? (this.sigils.get(v)?.name ?? String(v)) : v;
      case T.int:
      case T.uint:
        return typeof v === 'bigint' && (v > SAFE || v < -SAFE) ? v.toString() : Number(v);
      case T.float32:
      case T.float64: {
        const f = v as number;
        if (Number.isNaN(f)) return 'NaN';
        if (!Number.isFinite(f)) return f > 0 ? 'Infinity' : '-Infinity';
        if (t === T.float64) return f;
        for (let p = 1; p <= 9; p++) if (Math.fround(Number(f.toPrecision(p))) === f) return Number(f.toPrecision(p)); // the shortest that reads as the same float32
        return f;
      }
      case T.bytes: {
        const b = v as Uint8Array;
        let bin = '';
        for (let i = 0; i < b.length; i += 8192) bin += String.fromCharCode(...b.subarray(i, i + 8192));
        return btoa(bin);
      }
      case T.timestamp:
        // Fractional seconds only as far as they aren't zero.
        return (v instanceof Date ? v : new Date(Number(v) * 1000)).toISOString().replace(/\.(\d*?)0*Z$/, (_, f: string) => (f ? `.${f}Z` : 'Z'));
      case T.uuid:
        return typeof v === 'string' ? v.toLowerCase() : uuidToString(v as Uint8Array);
      case T.dynamic: {
        const { type, value } = v as DynamicValue;
        const id = typeof type === 'number' ? type : this.facet.types.find((x) => x.name === type)?.id;
        if (id === undefined) refuse('', `dynamic type ${type} is not defined`);
        return { type: id, value: this.wr(id, value, '', depth + 1) };
      }
    }
    const d = this.types.get(t);
    if (!d) return refuse('', `unknown type ${t}`);
    switch (d.kind) {
      case 'alias':
        return this.wr(d.target, v, ptr, depth + 1, streams);
      case 'enum': {
        const s = typeof v === 'number' ? this.sigils.get(v) : this.valuesOf(d).find((x) => x.name === v || this.valueName(d, x) === v);
        return s ? this.valueName(d, s) : String(v);
      }
      case 'union': {
        const u = v as UnionValue;
        const f = this.live(d).find((x) => (typeof u.variant === 'number' ? x.tag === u.variant : x.name === u.variant));
        if (!f) return refuse('', `${d.name} has no variant ${u.variant}`);
        return { [this.name(d, f)]: this.wr(f.type, u.value ?? null, pointer(ptr, this.name(d, f)), depth + 1, streams) };
      }
      case 'struct': {
        const out: Obj = {};
        for (const f of this.live(d)) {
          const x = (v as Obj)[f.name];
          const n = this.name(d, f);
          if (x !== undefined && x !== null) put(out, n, this.wr(f.type, x, pointer(ptr, n), depth + 1, streams));
          else if (!isOptional(f) && this.nullable(f.type)) put(out, n, null); // a value that is null, not an optional field that is absent
        }
        return out;
      }
    }
  }
}
