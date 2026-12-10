// The JSON-RPC mapping of a facet (sparrow.bridges.jsonrpc and sparrow.bridges.errors), written
// independently of the Go implementation: the methods it carries and their names, how params
// become a call's input, and the error object of an error.

import { Num } from './jsonform.mjs';
import { coreStatus } from './httpmap.mjs';

const SIGIL_ERROR = 1;
const REMOVED = 0x4;
const NOTIFICATION = 0x2;

/** A method is [id, name, input, output, errors, flags, annotations]; a stream is the type-ref [3, T]. */
const methodsOf = (facet) => facet[4].flatMap((s) => s[2]).sort((a, b) => a[0] - b[0]);
const isStream = (r) => Array.isArray(r) && r[0] === 3;
const annotationsOf = (def) => def[def.length - 1];

function shape(m) {
  if (m[5] & NOTIFICATION) return 'notification';
  const [i, o] = [isStream(m[2]), isStream(m[3])];
  return i && o ? 'bidi_stream' : i ? 'client_stream' : o ? 'server_stream' : 'unary';
}

/** The struct a type is, through aliases, or undefined. */
function structOf(facet, ref) {
  const types = new Map(facet[3].map((t) => [t[1], t]));
  while (!Array.isArray(ref) && types.get(ref)?.[0] === 3) ref = types.get(ref)[3];
  const t = Array.isArray(ref) ? undefined : types.get(ref);
  return t?.[0] === 0 ? t : undefined;
}

/**
 * The method's `sparrow.jsonrpc` as {name, params}, or null where it is absent or malformed: a
 * placement that is none of the three or a `field:` that the input lacks, a name that is empty or
 * JSON-RPC's own, a `notifications` that isn't a boolean.
 */
function annotationOf(facet, m) {
  const a = m[6]?.['sparrow.jsonrpc'];
  if (a === undefined || a === null || typeof a !== 'object' || Array.isArray(a)) return null;
  const st = structOf(facet, m[2]);
  const params = a.params ?? 'by_name';
  const field = typeof params === 'string' && params.startsWith('field:') ? params.slice(6) : null;
  const ok = (a.name === undefined || (typeof a.name === 'string' && a.name !== '' && !a.name.startsWith('rpc.')))
    && (a.notifications === undefined || typeof a.notifications === 'boolean')
    && (['by_name', 'by_position'].includes(params) || (field !== null && st && st[3].some((f) => f[1] === field && !(f[3] & REMOVED))));
  return ok ? { name: a.name ?? m[1], params } : null;
}

/** Each method's name over JSON-RPC, null where it isn't carried, and its params placement. */
export function jsonrpcMethods(facet) {
  const taken = new Set();
  const rows = new Map();
  for (const m of methodsOf(facet)) {
    const sh = shape(m);
    if (sh !== 'unary' && sh !== 'notification') { rows.set(m[0], { method: m[1], shape: sh, name: null, params: 'by_name' }); continue; }
    // An annotated name that is taken counts as absent, and so does a method's own that is.
    let a = annotationOf(facet, m);
    if (a && taken.has(a.name)) a = null;
    const name = a?.name ?? m[1];
    const free = !taken.has(name);
    if (free) taken.add(name);
    rows.set(m[0], { method: m[1], shape: sh, name: free ? name : null, params: a?.params ?? 'by_name' });
  }
  return facet[4].flatMap((s) => s[2]).map((m) => rows.get(m[0]));
}

const isObject = (x) => x !== null && typeof x === 'object' && !Array.isArray(x) && !(x instanceof Num);

/** The tree of the input that a request's params make of a method, in the JSON form of `form`; throws on params of another structure. */
export function jsonrpcInput(facet, form, name, params) {
  const m = methodsOf(facet).find((x) => x[1] === name);
  const a = annotationOf(facet, m);
  const st = structOf(facet, m[2]);
  // The value params holds as a whole: a struct or a list is the params, and any other value the params or the one item of an array.
  const whole = (ref) => {
    const u = form.unalias(ref);
    if (structOf(facet, u) || (Array.isArray(u) && u[0] === 0)) return params;
    if (u === 0 && (Array.isArray(params) ? params.length === 0 : isObject(params) && Object.keys(params).length === 0)) return null;
    return Array.isArray(params) && params.length === 1 ? params[0] : params;
  };
  if (!st) return whole(m[2]);
  const out = {};
  const fields = form.live(st);
  if (a?.params.startsWith('field:')) {
    const f = fields.find((x) => x[1] === a.params.slice(6));
    if (params !== null) out[form.jname(f)] = whole(f[2]);
  } else if (a?.params === 'by_position') {
    if (params !== null && !Array.isArray(params)) throw new Error('want an array');
    if ((params ?? []).length > fields.length) throw new Error('too many params');
    (params ?? []).forEach((v, i) => { out[form.jname(fields[i])] = v; });
  } else if (params !== null) {
    if (!isObject(params)) throw new Error('want an object');
    return params;
  }
  return out;
}

/** The status of an Error of the facet: its HTTP status, its name and its id. `details` is the name of the type of its details. */
export function errorStatus(facet, code, details) {
  const sigil = facet[5].find((s) => s[2] === SIGIL_ERROR && s[1] === code);
  if (sigil) return { status: sigil[3]['sparrow.error']?.status ?? 500, id: sigil[3]['sparrow.error']?.id ?? code, annotations: sigil[3] };
  const t = details ? facet[3].find((x) => x[2] === details) : null;
  const e = t && annotationsOf(t)['sparrow.error'];
  return { status: e?.status ?? coreStatus(code), id: e ? (e.id ?? t[2]) : code, annotations: t ? annotationsOf(t) : {} };
}

/** The code an Error is answered with over JSON-RPC (sparrow.bridges.errors.hosted_jsonrpc_code). */
export function jsonrpcCode(facet, code, details) {
  const { status, annotations } = errorStatus(facet, code, details);
  if (Number.isInteger(annotations['sparrow.jsonrpc']?.code)) return annotations['sparrow.jsonrpc'].code;
  if (code === 'unimplemented' || status === 501) return -32601;
  return status >= 400 && status <= 499 ? -32000 - (status - 400) : -32603;
}

/** The error object of an Error, a tree of JSON. */
export function jsonrpcError(facet, code, details, message, detailsValue) {
  const data = { id: errorStatus(facet, code, details).id };
  if (detailsValue !== null) data.details = detailsValue;
  return { code: new Num(String(jsonrpcCode(facet, code, details))), message, data };
}
