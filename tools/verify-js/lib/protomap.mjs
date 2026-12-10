// The protobuf mapping of a facet (sparrow.bridges.grpc), the gRPC codes of its errors and the
// reading of a failure back (sparrow.bridges.errors), written independently of the Go
// implementation: the package, services and methods, and the messages and enums.

import { coreStatus } from './httpmap.mjs';
import { errorStatus, jsonrpcCode } from './jsonrpcmap.mjs';

const REMOVED = 0x4;
const OPTIONAL = 0x1;
const NOTIFICATION = 0x2;
const SIGIL_ERROR = 1;
const [BOOL, INT, UINT, FLOAT32, FLOAT64, STRING, BYTES, TIMESTAMP, UUID, DYNAMIC, SYMBOL] = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11];

const EMPTY = 'google.protobuf.Empty';
const SCALAR = { [BOOL]: 'bool', [INT]: 'int64', [UINT]: 'uint64', [FLOAT32]: 'float', [FLOAT64]: 'double', [STRING]: 'string', [BYTES]: 'bytes',
  [UUID]: 'string', [SYMBOL]: 'string', [TIMESTAMP]: 'google.protobuf.Timestamp', [DYNAMIC]: 'google.protobuf.Any' };
const INT_KINDS = { int: ['int32', 'sint32', 'sint64', 'sfixed32', 'sfixed64'], uint: ['uint32', 'fixed32', 'fixed64'] };

// The words of a name, as sparrow.views.descriptions.name_in_words splits it.
const words = (name) => name.replace(/([a-z0-9])([A-Z])/g, '$1 $2').replace(/([A-Z])([A-Z][a-z])/g, '$1 $2')
  .split(/[_.\- ]+/).filter(Boolean).map((s) => s.toLowerCase());
const upperCamel = (n) => words(n).map((w) => w[0].toUpperCase() + w.slice(1)).join('');
const snake = (n) => words(n).join('_');
const lastDot = (n) => n.slice(n.lastIndexOf('.') + 1);

/** The package of a facet that names none (sparrow.bridges.grpc.derived_package). */
export function derivedPackage(listed, version) {
  const segs = listed.replaceAll('/', '.').replaceAll('-', '_').split('.').map((s) => (/^[0-9]/.test(s) ? `_${s}` : s));
  return `${segs.join('.')}.v${version.split('.')[0]}`;
}

const isObject = (x) => x !== null && typeof x === 'object' && !Array.isArray(x);
const protoOf = (ann) => (isObject(ann?.['sparrow.proto']) ? ann['sparrow.proto'] : {});
const isCount = (n) => Number.isInteger(n) && n >= 1;
const reservedOf = (ann) => (Array.isArray(protoOf(ann).reserved) ? protoOf(ann).reserved.filter(isCount) : []);

/** The protobuf mapping of the facet, listed under its own name: its methods and its messages and enums. */
export function protoMapping(facet) {
  const types = new Map(facet[3].map((t) => [t[1], t]));
  const sigils = new Map(facet[5].map((s) => [s[0], s]));
  const isStream = (r) => Array.isArray(r) && r[0] === 3;
  const item = (r) => (isStream(r) ? r[1] : r);
  const unalias = (r) => { while (!Array.isArray(r) && types.get(r)?.[0] === 3) r = types.get(r)[3]; return r; };
  const live = (t) => t[3].filter((f) => !(f[3] & REMOVED));
  const pkg = typeof protoOf(facet[8]).package === 'string' && protoOf(facet[8]).package !== '' ? protoOf(facet[8]).package : derivedPackage(facet[1], facet[2]);
  const typeName = (t) => t[2].replaceAll('.', '_');
  const full = (t) => `${pkg}.${typeName(t)}`;
  const isStructOf = (r) => { const t = Array.isArray(r) ? undefined : types.get(r); return t?.[0] === 0 ? t : undefined; };

  // sparrow.bridges.grpc.messages.unmappable
  const memo = new Map();
  const mappable = (ref, top) => {
    const r = unalias(ref);
    const elem = (e) => { const x = unalias(e); return !Array.isArray(x) && mappable(x, false); };
    if (Array.isArray(r)) {
      if (r[0] === 2) return top && mappable(r[1], false);
      if (r[0] === 0) return elem(r[1]);
      if (r[0] === 1) return [BOOL, INT, UINT, STRING].includes(unalias(r[1])) && elem(r[2]);
      return false;
    }
    const t = types.get(r);
    if (!t) return true;
    if (memo.has(t[1])) return memo.get(t[1]);
    memo.set(t[1], true); // a type that reaches itself is as good as its other parts
    let good = true;
    if (t[0] === 0) for (const f of live(t)) good = good && mappable(f[2], true);
    if (t[0] === 2) for (const f of live(t)) good = good && elem(f[2]);
    memo.set(t[1], good);
    return good;
  };

  const number = (f) => {
    const n = protoOf(f[4]).number;
    return Number.isInteger(n) && n >= 1 && n <= 536870911 && !(n >= 19000 && n <= 19999) ? n : f[0] + 1;
  };
  const scalarOf = (r, override) => {
    if (r === INT && INT_KINDS.int.includes(override)) return override;
    if (r === UINT && INT_KINDS.uint.includes(override)) return override;
    return SCALAR[r];
  };
  const one = (ref, override) => {
    const r = unalias(ref);
    if (!Array.isArray(r) && r <= SYMBOL) return r === 0 ? EMPTY : scalarOf(r, override);
    return full(types.get(r));
  };
  const isMessage = (ref) => { const r = unalias(ref); return r === 0 || r === TIMESTAMP || r === DYNAMIC || (!Array.isArray(r) && [0, 2].includes(types.get(r)?.[0])); };
  /** A field's type, as `string`, `repeated string`, `optional uint64` or `map<string, uint64>`. */
  const typeText = (ref, optional, override) => {
    let r = unalias(ref);
    if (Array.isArray(r) && r[0] === 2) { optional = true; r = unalias(r[1]); }
    if (Array.isArray(r) && r[0] === 0) return `repeated ${one(r[1], override)}`;
    if (Array.isArray(r) && r[0] === 1) return `map<${one(r[1])}, ${one(r[2])}>`;
    return optional && !isMessage(r) ? `optional ${one(r, override)}` : one(r, override);
  };
  const fieldRow = (f, oneof) => {
    const row = { name: snake(f[1]), number: number(f), type: typeText(f[2], !oneof && (f[3] & OPTIONAL) !== 0, protoOf(f[4]).type) };
    return oneof ? { ...row, oneof } : row;
  };

  // The methods: carried where gRPC has their shape and writes every type they reach.
  const taken = new Set([...types.values()].map(typeName));
  const used = new Set();
  const methods = facet[4].flatMap((s) => s[2].map((m) => ({ s, m })));
  const rows = [];
  const messages = [];
  const roots = [];
  for (const { s, m } of methods) {
    const row = { method: m[1], path: null, request: null, response: null };
    rows.push(row);
    if (m[5] & NOTIFICATION || m[2][0] === 4 || m[3][0] === 4) continue;
    const a = protoOf(m[6]);
    const input = item(m[2]);
    const output = item(m[3]);
    const service = protoOf(s[3]).name || (upperCamel(s[1]).endsWith('Service') ? upperCamel(s[1]) : `${upperCamel(s[1])}Service`);
    const name = typeof a.name === 'string' && a.name !== '' ? a.name : upperCamel(m[1]);
    const path = `/${pkg}.${service}/${name}`;
    const st = isStructOf(unalias(input));
    const wrap = typeof a.request === 'string' && a.request !== '' ? a.request : st ? null : 'value';
    const streamsIn = isStream(m[2]);
    // The input fields that travel as metadata, with their lower-case keys.
    const meta = {};
    if (st && !wrap && !streamsIn && isObject(a.metadata)) {
      for (const [field, key] of Object.entries(a.metadata)) {
        if (live(st).some((f) => f[1] === field) && typeof key === 'string') meta[key.toLowerCase()] = field;
      }
    }
    const fields = st && !wrap ? live(st).filter((f) => !Object.values(meta).includes(f[1])) : [];
    if (unalias(input) !== 0 && !(wrap ? mappable(input, true) : fields.every((f) => mappable(f[2], true)))) continue;
    if (unalias(output) !== 0 && !mappable(output, true)) continue;
    if (used.has(path)) continue;
    used.add(path);

    const reqName = `${name}Request`;
    let respName = `${name}Response`;
    if (taken.has(respName)) respName = `${service}${respName}`;
    Object.assign(row, { path, request: unalias(input) === 0 ? EMPTY : `${pkg}.${reqName}`, response: unalias(output) === 0 ? EMPTY : `${pkg}.${respName}`,
      connect_get: a.idempotency === 0, metadata: meta });
    if (Number.isInteger(a.timeoutMs) && a.timeoutMs > 0) row.timeout_ms = a.timeoutMs;
    if (unalias(input) !== 0) {
      const fs = wrap ? [{ name: wrap, number: 1, type: typeText(input, false) }] : fields.map((f) => fieldRow(f));
      messages.push({ name: `${pkg}.${reqName}`, fields: fs });
      roots.push(...(wrap ? [input] : fields.map((f) => f[2])));
    }
    if (unalias(output) !== 0) {
      let r = unalias(output);
      while (Array.isArray(r) && r[0] === 2) r = unalias(r[1]);
      const named = !Array.isArray(r) && types.get(r);
      const out = Array.isArray(r) ? (r[0] === 0 ? 'items' : r[0] === 1 ? 'entries' : 'value') : named ? snake(named[2]) : 'value';
      messages.push({ name: `${pkg}.${respName}`, fields: [{ name: out, number: 1, type: typeText(output, false) }] });
      roots.push(output);
    }
  }

  // The messages and enums of the types the methods reach, and of the error structs.
  const seen = new Set();
  const enums = [];
  const reach = (ref) => {
    const r = unalias(ref);
    if (Array.isArray(r)) { r.slice(1).forEach((x) => { if (typeof x === 'number' || Array.isArray(x)) reach(x); }); return; }
    const t = types.get(r);
    if (!t || seen.has(t[1])) return;
    seen.add(t[1]);
    const ann = t[t.length - 1];
    if (t[0] === 1) {
      const prefix = snake(t[2]).toUpperCase();
      const values = [{ name: `${prefix}_UNSPECIFIED`, number: 0 }];
      t[3].forEach((id, i) => {
        const sg = sigils.get(id);
        const n = protoOf(sg[3]).number;
        values.push({ name: `${prefix}_${snake(lastDot(sg[1])).toUpperCase()}`, number: Number.isInteger(n) && n >= 1 && n <= 2147483647 ? n : i + 1 });
      });
      enums.push({ name: full(t), values, reserved: reservedOf(ann) });
      return;
    }
    const fs = live(t);
    const removed = t[3].filter((f) => f[3] & REMOVED).map((f) => f[0] + 1);
    const reserved = [...removed, ...reservedOf(ann)].sort((x, y) => x - y);
    const row = { name: full(t), fields: t[0] === 2 ? fs.map((f) => fieldRow(f, snake(t[2]))) : fs.map((f) => fieldRow(f)) };
    messages.push(reserved.length ? { ...row, reserved } : row);
    fs.forEach((f) => reach(f[2]));
  };
  roots.forEach(reach);
  for (const t of types.values()) if (t[0] === 0 && isObject(t[t.length - 1]['sparrow.error'])) reach(t[1]);
  return { package: pkg, methods: rows, messages: messages.sort((x, y) => (x.name < y.name ? -1 : 1)), enums };
}

// The gRPC code of each core code (sparrow.bridges.errors).
const CORE_GRPC = {
  cancelled: 'CANCELLED', unknown: 'UNKNOWN', internal: 'INTERNAL', data_loss: 'DATA_LOSS', invalid_argument: 'INVALID_ARGUMENT',
  out_of_range: 'OUT_OF_RANGE', failed_precondition: 'FAILED_PRECONDITION', deadline_exceeded: 'DEADLINE_EXCEEDED', not_found: 'NOT_FOUND',
  already_exists: 'ALREADY_EXISTS', aborted: 'ABORTED', permission_denied: 'PERMISSION_DENIED', resource_exhausted: 'RESOURCE_EXHAUSTED',
  unimplemented: 'UNIMPLEMENTED', unavailable: 'UNAVAILABLE', unauthenticated: 'UNAUTHENTICATED', protocol_error: 'INTERNAL',
  schema_mismatch: 'FAILED_PRECONDITION', unsupported_version: 'UNIMPLEMENTED', not_ready: 'UNAVAILABLE', going_away: 'UNAVAILABLE',
  message_too_large: 'RESOURCE_EXHAUSTED',
};
export const GRPC_NUMBER = Object.fromEntries(['OK', 'CANCELLED', 'UNKNOWN', 'INVALID_ARGUMENT', 'DEADLINE_EXCEEDED', 'NOT_FOUND', 'ALREADY_EXISTS',
  'PERMISSION_DENIED', 'RESOURCE_EXHAUSTED', 'FAILED_PRECONDITION', 'ABORTED', 'OUT_OF_RANGE', 'UNIMPLEMENTED', 'INTERNAL', 'UNAVAILABLE', 'DATA_LOSS',
  'UNAUTHENTICATED'].map((n, i) => [n, i]));

// The code an error status derives (sparrow.language.apis.grpc.status_codes).
const DERIVED = { 400: 'INVALID_ARGUMENT', 401: 'UNAUTHENTICATED', 403: 'PERMISSION_DENIED', 404: 'NOT_FOUND', 409: 'ALREADY_EXISTS',
  429: 'RESOURCE_EXHAUSTED', 499: 'CANCELLED', 500: 'INTERNAL', 501: 'UNIMPLEMENTED', 503: 'UNAVAILABLE', 504: 'DEADLINE_EXCEEDED' };
const derivedGRPC = (st) => DERIVED[st] ?? (st >= 400 && st <= 499 ? 'FAILED_PRECONDITION' : st >= 500 && st <= 599 ? 'INTERNAL' : 'UNKNOWN');

/** The name of the gRPC code an Error is answered with (sparrow.bridges.errors.hosted_grpc_code). */
export function grpcCode(facet, code, details) {
  const { status, annotations } = errorStatus(facet, code, details);
  const named = annotations['sparrow.proto']?.code;
  if (typeof named === 'string' && GRPC_NUMBER[named] > 0) return named;
  if (CORE_GRPC[code]) return CORE_GRPC[code];
  return derivedGRPC(status);
}

const sigilsOf = (facet) => facet[5].filter((s) => s[2] === SIGIL_ERROR);
const errorOf = (t) => t[t.length - 1]['sparrow.error'];

/** The name of the struct of an error's details: a sigil's, or the one whose status is a core code's. */
function detailsOf(facet, code) {
  const structs = facet[3].filter((t) => t[0] === 0 && isObject(errorOf(t)) && Number.isInteger(errorOf(t).status));
  const sg = sigilsOf(facet).find((s) => s[1] === code);
  if (sg) {
    const id = sg[3]['sparrow.error']?.id ?? code;
    return (structs.find((t) => (errorOf(t).id ?? t[2]) === id) ?? null)?.[2] ?? null;
  }
  const hits = structs.filter((t) => errorOf(t).status === coreStatus(code));
  return hits.length === 1 ? hits[0][2] : null;
}

/** The code, and the name of the struct of the details, a failure is read as (sparrow.bridges.errors.inverse). */
export function failureStatus(facet, method, via, name, number) {
  let code = null;
  let details = null;
  const structs = facet[3].filter((t) => t[0] === 0 && isObject(errorOf(t)) && Number.isInteger(errorOf(t).status));
  if (coreStatus(name) !== undefined) code = name;
  else if (sigilsOf(facet).some((s) => s[1] === name)) code = name;
  else details = structs.find((t) => (errorOf(t).id ?? t[2]) === name)?.[2] ?? null;
  if (code === null) code = codeOf(facet, method, via, number);
  return { code, details: details ?? detailsOf(facet, code) };
}

/** A failure that names no status: the one error the method lists with its number, else the core code the number derives. */
function codeOf(facet, method, via, number) {
  const m = facet[4].flatMap((s) => s[2]).find((x) => x[1] === method);
  const numberOf = (code) => {
    const { status } = errorStatus(facet, code, null);
    return via === 'jsonrpc' ? jsonrpcCode(facet, code, null) : via === 'grpc' ? GRPC_NUMBER[grpcCode(facet, code, null)] : status;
  };
  const hits = sigilsOf(facet).filter((s) => m[4].includes(s[0])).map((s) => s[1]).filter((c) => numberOf(c) === number);
  if (hits.length === 1) return hits[0];
  if (via === 'grpc') return Object.keys(CORE_GRPC).find((c) => GRPC_NUMBER[CORE_GRPC[c]] === number && !['protocol_error', 'schema_mismatch', 'unsupported_version', 'not_ready', 'going_away', 'message_too_large'].includes(c)) ?? 'unknown';
  let status = number;
  if (via === 'jsonrpc') {
    if (number === -32601) return 'unimplemented';
    if (number > -32000 || number < -32099) return 'internal';
    status = 400 + (-32000 - number);
  }
  const named = ['invalid_argument', 'unauthenticated', 'permission_denied', 'not_found', 'already_exists', 'message_too_large', 'resource_exhausted',
    'cancelled', 'internal', 'unimplemented', 'unavailable', 'deadline_exceeded'].find((c) => coreStatus(c) === status);
  return named ?? (status >= 400 && status <= 499 ? 'failed_precondition' : status >= 500 && status <= 599 ? 'internal' : 'unknown');
}
