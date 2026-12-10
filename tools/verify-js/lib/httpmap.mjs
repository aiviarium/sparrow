// The HTTP mapping of a facet (sparrow.bridges.http and sparrow.bridges.errors), written
// independently of the Go implementation: its routes, how a request becomes a call's input,
// how a call's output becomes a response, and the status of an error.

import { canon, parseJSON } from './jsonform.mjs';

const VERBS = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE'];
const SIGIL_ERROR = 1;

// sparrow.bridges.errors: the HTTP status of each core code.
const CORE_STATUS = {
  cancelled: 499, unknown: 500, internal: 500, data_loss: 500, invalid_argument: 400, out_of_range: 400, failed_precondition: 400,
  deadline_exceeded: 504, not_found: 404, already_exists: 409, aborted: 409, permission_denied: 403, resource_exhausted: 429,
  unimplemented: 501, unavailable: 503, unauthenticated: 401, protocol_error: 400, schema_mismatch: 400, unsupported_version: 400,
  not_ready: 503, going_away: 503, message_too_large: 413,
};
export const coreStatus = (code) => CORE_STATUS[code];

/** A method is [id, name, input, output, errors, flags, annotations]; a stream is the type-ref [3, T]. */
const methodsOf = (facet) => facet[4].flatMap((s) => s[2]);
const basePath = (facet) => facet[8]?.['sparrow.http']?.basePath ?? '';
const isStream = (r) => Array.isArray(r) && r[0] === 3;

// The byte streams that no vector has aren't told apart here.
function shape(m) {
  if (m[5] & 0x2) return 'notification';
  const [i, o] = [isStream(m[2]), isStream(m[3])];
  return i && o ? 'bidi_stream' : i ? 'client_stream' : o ? 'server_stream' : 'unary';
}

/** The method's `sparrow.http` annotation, or null: a malformed one counts as absent. */
function routeOf(m) {
  const a = m[6]?.['sparrow.http'];
  return a && Number.isInteger(a.method) && a.method >= 0 && a.method < VERBS.length && typeof a.path === 'string' ? a : null;
}

const successStatus = (m, a) => a?.status ?? (shape(m) === 'notification' ? 202 : m[3] === 0 ? 204 : 200);

/** Every method's default route, its own route and the status of a success. */
export function httpRoutes(facet) {
  return methodsOf(facet).map((m) => {
    const sh = shape(m);
    const a = routeOf(m);
    const carried = sh !== 'bidi_stream'; // a client stream only on the default route
    return {
      method: m[1],
      shape: sh,
      default: carried ? `POST /sparrow/call/${facet[1]}/${m[1]}` : null,
      route: carried && sh !== 'client_stream' && a ? `${VERBS[a.method]} /sparrow/http/${facet[1]}${basePath(facet)}${a.path}` : null,
      status: carried ? successStatus(m, a) : 0,
    };
  });
}

const header = (headers, name) => Object.entries(headers).find(([k]) => k.toLowerCase() === name.toLowerCase())?.[1];

/** The tree of the input a request makes of a method, in the JSON form of `form`. */
export function httpInput(facet, form, name, req) {
  const m = methodsOf(facet).find((x) => x[1] === name);
  const a = routeOf(m);
  const ref = form.unalias(m[2]);
  const struct = !Array.isArray(ref) && form.types.get(ref)?.[0] === 0;
  if (!struct) { // the whole input is the body: raw under a media type other than JSON
    if (req.body_hex !== undefined) return Buffer.from(req.body_hex, 'hex').toString('base64');
    return req.body == null ? null : parseJSON(req.body);
  }

  const params = {};
  const want = `${basePath(facet)}${a.path}`.split('/');
  const got = req.path.split('/');
  if (want.length !== got.length) throw new Error(`${req.path} is not on ${want.join('/')}`);
  want.forEach((seg, i) => {
    if (seg.startsWith(':')) params[seg.slice(1)] = decodeURIComponent(got[i]);
    else if (seg !== got[i]) throw new Error(`${req.path} is not on ${want.join('/')}`);
  });

  // sparrow.bridges.http.text_values
  const text = (r, s) => {
    const u = form.unalias(r);
    if (Array.isArray(u) && u[0] === 2) return text(u[1], s);
    return [6, 7, 8, 9, 11].includes(u) || form.types.get(u)?.[0] === 1 ? s : parseJSON(s);
  };
  const out = {};
  const inBody = [];
  for (const f of form.live(form.types.get(ref))) {
    const key = form.jname(f);
    let place = a.in?.[f[1]];
    place ??= f[1] in params ? 'path' : ['GET', 'DELETE'].includes(VERBS[a.method]) ? 'query' : 'body';
    if (place === 'path') {
      if (f[1] in params) out[key] = text(f[2], params[f[1]]);
    } else if (place === 'query') {
      const xs = req.query[key];
      const r = form.unalias(f[2]);
      if (xs) out[key] = Array.isArray(r) && r[0] === 0 ? xs.map((x) => text(r[1], x)) : text(f[2], xs[0]);
    } else if (place.startsWith('header')) {
      const h = header(req.headers, place === 'header' ? key : place.slice('header:'.length));
      if (h !== undefined) out[key] = text(f[2], h);
    } else inBody.push(f);
  }
  if (inBody.length && req.body != null) {
    const body = parseJSON(req.body);
    const only = inBody.length === 1 ? form.unalias(inBody[0][2]) : null;
    if (only !== null && !Array.isArray(only) && form.types.get(only)?.[0] === 0) out[form.jname(inBody[0])] = body;
    else Object.assign(out, body);
  }
  return out;
}

/** The response to a call's output, a tree in the JSON form of `form`: its status, headers and body. */
export function httpOutput(facet, form, name, output) {
  const m = methodsOf(facet).find((x) => x[1] === name);
  const a = routeOf(m);
  const status = successStatus(m, a);
  const ref = form.unalias(m[3]);
  const headers = {};
  let body = output;
  if (a?.out && !Array.isArray(ref) && form.types.get(ref)?.[0] === 0) {
    const rest = {};
    let named;
    for (const f of form.live(form.types.get(ref))) {
      const key = form.jname(f);
      const to = a.out[f[1]];
      if (!(key in output)) continue;
      if (to === undefined) rest[key] = output[key];
      else if (to === 'body') named = output[key];
      else headers[to.slice('header:'.length)] = typeof output[key] === 'string' ? output[key] : canon(output[key]);
    }
    body = named !== undefined ? named : rest;
  }
  return { status, headers, body: status === 202 || status === 204 ? null : body };
}

/** The HTTP status of an Error, and the name of its status (sparrow.bridges.errors.error_status). */
export function httpStatus(facet, code, details) {
  const sigil = facet[5].find((s) => s[2] === SIGIL_ERROR && s[1] === code);
  if (sigil) return { status: sigil[3]['sparrow.error']?.status ?? 500, name: code };
  const t = details ? facet[3].find((x) => x[2] === details) : null;
  return { status: t?.[t.length - 1]['sparrow.error']?.status ?? coreStatus(code), name: code };
}
