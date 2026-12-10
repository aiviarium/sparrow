// The JSON form of a value (sparrow.bridges.json), written independently of the Go
// implementation, over a facet's types and the typed JSON of the vectors' values.
//
// JSON numbers are kept as text (Num), so 18446744073709551615 and -9223372036854775808
// lose nothing, and a tree of JSON compares by canon().

import { encTJ, fmtFloat } from './cbor.mjs';

const REMOVED = 0x4;
const OPTIONAL = 0x1;
const SIGIL_SYMBOL = 2;
const INT_TEXT = /^-?\d+$/;
const MAX_SAFE = BigInt(Number.MAX_SAFE_INTEGER);
const RFC3339 = /^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(\.\d+)?(Z|[+-]\d\d:\d\d)$/;
const UUID = /^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$/;
const DECIMAL = /^-?\d+(\.\d+)?([eE][+-]?\d+)?$/;
const BASE64 = /^[A-Za-z0-9+/_-]*={0,2}$/;

/** A JSON number, kept as text. */
export class Num {
  constructor(text) { this.text = text; }

  get canon() { return INT_TEXT.test(this.text) ? BigInt(this.text).toString() : String(Number(this.text)); }
}

/** A JSON text the JSON form refuses, at the path of the value that has the wrong form. */
export class Refusal extends Error {
  constructor(path, message) {
    super(`${path}: ${message}`);
    this.path = path;
  }
}

/** JSON text to null, booleans, strings, Num, arrays and objects. */
export const parseJSON = (text) => JSON.parse(text, (_, v, { source }) => (typeof v === 'number' ? new Num(source) : v));

/** A JSON value of JavaScript, as a vector holds one, to the same tree. */
export function tree(x) {
  if (typeof x === 'number') return new Num(String(x));
  if (Array.isArray(x)) return x.map(tree);
  if (x !== null && typeof x === 'object') return Object.fromEntries(Object.entries(x).map(([k, v]) => [k, tree(v)]));
  return x;
}

/** A tree as text that is equal for equal trees. */
export function canon(x) {
  if (x instanceof Num) return x.canon;
  if (Array.isArray(x)) return `[${x.map(canon).join(',')}]`;
  if (x !== null && typeof x === 'object') return `{${Object.keys(x).sort().map((k) => `${JSON.stringify(k)}:${canon(x[k])}`).join(',')}}`;
  return JSON.stringify(x);
}

const isObject = (x) => x !== null && typeof x === 'object' && !Array.isArray(x) && !(x instanceof Num);
const intText = (v) => (typeof v === 'number' ? String(v) : v.$int);
const floatOf = (v) => (typeof v === 'number' ? v : '$int' in v ? Number(v.$int) : Number(v.$float));
const intTJ = (big) => (big > MAX_SAFE || big < -MAX_SAFE ? { $int: big.toString() } : Number(big));
const uuidText = (h) => `${h.slice(0, 8)}-${h.slice(8, 12)}-${h.slice(12, 16)}-${h.slice(16, 20)}-${h.slice(20)}`;

/**
 * The JSON form of the facet's values for a protocol: 'http', 'jsonrpc' or '' for Sparrow's own names.
 * A struct field or union variant is [tag, name, type, flags, annotations].
 */
export function jsonForm(facet, protocol) {
  const types = new Map(facet[3].map((t) => [t[1], t]));
  const sigils = new Map(facet[5].map((s) => [s[0], s]));
  const jname = (f) => (protocol && f[4]?.[`sparrow.${protocol}`]?.name) || f[1];
  const live = (t) => t[3].filter((f) => !(f[3] & REMOVED));
  const unalias = (ref) => {
    while (!Array.isArray(ref) && types.get(ref)?.[0] === 3) ref = types.get(ref)[3];
    return ref;
  };
  const nullable = (ref) => ref === 0 || (Array.isArray(ref) && ref[0] === 2);
  const stringKeyed = (ref) => unalias(ref) === 6;
  const emptyJSON = (ref) => {
    const r = unalias(ref);
    return Array.isArray(r) && r[0] < 2 ? (r[0] === 1 && stringKeyed(r[1]) ? {} : []) : undefined;
  };
  const enumValue = (t, name) => (name.startsWith(`${t[2]}.`) ? name.slice(t[2].length + 1) : name);

  function write(ref, v) {
    if (Array.isArray(ref)) {
      switch (ref[0]) {
        case 0: return v.map((e) => write(ref[1], e));
        case 1: {
          const entries = v.$map ?? Object.entries(v);
          if (stringKeyed(ref[1])) return Object.fromEntries(entries.map(([k, x]) => [k, write(ref[2], x)]));
          return entries.map(([k, x]) => [write(ref[1], k), write(ref[2], x)]);
        }
        case 2: return v === null ? null : write(ref[1], v);
        default: throw new Error(`${JSON.stringify(ref)} is not a value type`);
      }
    }
    switch (ref) {
      case 0: return null;
      case 1: case 6: return v;
      case 2: case 3: return new Num(intText(v));
      case 4: case 5: {
        const n = floatOf(v);
        return Number.isFinite(n) ? new Num(String(n)) : String(n);
      }
      case 7: return Buffer.from(v.$bytes, 'hex').toString('base64');
      case 8: // fractional seconds only as far as they aren't zero
        return new Date(Math.round(floatOf(v.value) * 1000)).toISOString().replace(/\.(\d*?)0*Z$/, (_, f) => (f ? `.${f}Z` : 'Z'));
      case 9: return uuidText(v.value.$bytes);
      case 10: return { type: new Num(String(v[0])), value: write(v[0], v[1]) };
      case 11: return typeof v === 'string' ? v : sigils.get(v)[1];
      default: break;
    }
    const t = types.get(ref);
    switch (t[0]) {
      case 0: {
        const out = {};
        for (const f of live(t)) {
          const x = f[0] < v.length ? v[f[0]] : null;
          if (x !== null) out[jname(f)] = write(f[2], x);
          else if (!(f[3] & OPTIONAL) && nullable(f[2])) out[jname(f)] = null; // a value that is null, not an optional field that is absent
        }
        return out;
      }
      case 1: return enumValue(t, sigils.get(v)[1]);
      case 2: {
        const f = t[3].find((x) => x[0] === v[0]);
        return { [jname(f)]: write(f[2], v[1]) };
      }
      default: return write(t[3], v);
    }
  }

  /** The value of a tree as typed JSON, or a Refusal. */
  function read(ref, x, path = '$') {
    const bad = (what) => { throw new Refusal(path, what); };
    if (Array.isArray(ref)) {
      switch (ref[0]) {
        case 0:
          if (!Array.isArray(x)) bad('an array is expected');
          return x.map((e, i) => read(ref[1], e, `${path}[${i}]`));
        case 1: {
          let entries;
          if (stringKeyed(ref[1])) {
            if (!isObject(x)) bad('an object is expected');
            entries = Object.entries(x).map(([k, e]) => [k, read(ref[2], e, `${path}[${JSON.stringify(k)}]`)]);
            return entries.some(([k]) => k.startsWith('$')) ? { $map: entries } : Object.fromEntries(entries);
          }
          if (!Array.isArray(x) || !x.every((e) => Array.isArray(e) && e.length === 2)) bad('an array of [key, value] arrays is expected');
          entries = x.map(([k, e], i) => [read(ref[1], k, `${path}[${i}][0]`), read(ref[2], e, `${path}[${i}][1]`)]);
          entries.sort((a, b) => Buffer.compare(Buffer.from(encTJ(a[0])), Buffer.from(encTJ(b[0]))));
          return entries.length ? { $map: entries } : {}; // an empty map has no key that isn't text
        }
        case 2: return x === null ? null : read(ref[1], x, path);
        default: throw new Error(`${JSON.stringify(ref)} is not a value type`);
      }
    }
    switch (ref) {
      case 0: if (x !== null) bad('null is expected'); return null;
      case 1: if (typeof x !== 'boolean') bad('a boolean is expected'); return x;
      case 6: if (typeof x !== 'string') bad('a string is expected'); return x;
      case 2: case 3: {
        const text = x instanceof Num ? x.text : x;
        if (typeof text !== 'string' || !INT_TEXT.test(text)) bad('an integer is expected');
        const n = BigInt(text);
        if (ref === 3 ? n < 0n || n >= 2n ** 64n : n < -(2n ** 63n) || n >= 2n ** 63n) bad('out of range');
        return intTJ(n);
      }
      case 4: case 5: {
        if (!(x instanceof Num || (typeof x === 'string' && (['NaN', 'Infinity', '-Infinity'].includes(x) || DECIMAL.test(x))))) bad('a number is expected');
        return { $float: fmtFloat(Number(x instanceof Num ? x.text : x)) };
      }
      case 7:
        if (typeof x !== 'string' || !BASE64.test(x)) bad('base64 is expected');
        return { $bytes: Buffer.from(x, 'base64').toString('hex') };
      case 8: {
        if (!(x instanceof Num || (typeof x === 'string' && RFC3339.test(x)))) bad('an RFC 3339 time is expected');
        const s = x instanceof Num ? Number(x.text) : Date.parse(x) / 1000;
        if (Number.isNaN(s)) bad('not a time');
        return { $tag: 1, value: Number.isInteger(s) ? s : { $float: fmtFloat(s) } };
      }
      case 9:
        if (typeof x !== 'string' || !UUID.test(x)) bad('a UUID is expected');
        return { $tag: 37, value: { $bytes: x.replaceAll('-', '').toLowerCase() } };
      case 10: {
        if (!isObject(x) || Object.keys(x).sort().join() !== 'type,value' || !(x.type instanceof Num) || !/^\d+$/.test(x.type.text)) {
          bad('{"type": <type id>, "value": <value>} is expected');
        }
        const id = Number(x.type.text);
        return [id, read(id, x.value, `${path}.value`)];
      }
      case 11: {
        if (typeof x !== 'string') bad('a symbol name is expected');
        const s = [...sigils.values()].find((g) => g[2] === SIGIL_SYMBOL && g[1] === x);
        return s ? s[0] : x;
      }
      default: break;
    }
    const t = types.get(ref);
    if (!t) bad(`unknown type ${ref}`);
    switch (t[0]) {
      case 0: {
        if (!isObject(x)) bad('an object is expected');
        const fields = live(t);
        const slots = [];
        for (const k of Object.keys(x)) {
          const f = fields.find((g) => jname(g) === k);
          if (!f) bad(`${t[2]} has no member ${JSON.stringify(k)}`);
          if (x[k] === null && f[3] & OPTIONAL) continue;
          slots[f[0]] = read(f[2], x[k], `${path}.${k}`);
        }
        for (const f of fields) {
          if (slots[f[0]] !== undefined || f[3] & OPTIONAL || nullable(f[2])) continue;
          const empty = emptyJSON(f[2]); // an absent list or map reads as empty
          if (empty === undefined) bad(`${t[2]} needs ${JSON.stringify(jname(f))}`);
          slots[f[0]] = read(f[2], empty, `${path}.${jname(f)}`);
        }
        const out = Array.from({ length: slots.length }, (_, i) => slots[i] ?? null);
        while (out.length && out[out.length - 1] === null) out.pop();
        return out;
      }
      case 1: {
        const id = t[3].find((i) => [sigils.get(i)[1], enumValue(t, sigils.get(i)[1])].includes(x));
        if (id === undefined) bad(`not a value of ${t[2]}`);
        return id;
      }
      case 2: {
        if (!isObject(x) || Object.keys(x).length !== 1) bad('an object with one member is expected');
        const [k] = Object.keys(x);
        const f = live(t).find((g) => jname(g) === k);
        if (!f) bad(`${t[2]} has no variant ${JSON.stringify(k)}`);
        return [f[0], read(f[2], x[k], `${path}.${k}`)];
      }
      default: return read(t[3], x, path);
    }
  }

  return { write, read, jname, live, unalias, types };
}
