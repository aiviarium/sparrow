#!/usr/bin/env node
// Independent verifier for the Sparrow test vectors.
//
//   node verify.mjs [path/to/test-vectors]
//
// Re-checks every vector with cbor2 and Node's crypto, without using any
// output of the Go generator other than the vector files themselves.

import { readFileSync, readdirSync } from 'node:fs';
import { join, dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { decode } from 'cbor2';
import {
  concat, decodeCDE, decodeTJ, encTJ, eqTJ, fmtFloat, hex, unhex, varintDecode, varintEncode,
} from './lib/cbor.mjs';
import {
  P, SchemaState, DeltaError, canonicalFacet, canonicalIface, canonicalSchema, compactSchema, facetHash, facetHashInput, ifaceHash,
  schemaHash, schemaHashInput, conforms, validateFacet, validateIface, validateSchema, validateSentSchema,
} from './lib/schema.mjs';
import { checkValue } from './lib/value.mjs';
import { checkCompat } from './lib/compat.mjs';
import { Refusal, canon, jsonForm, parseJSON, tree } from './lib/jsonform.mjs';
import { coreStatus, httpInput, httpOutput, httpRoutes, httpStatus } from './lib/httpmap.mjs';
import { jsonrpcCode, jsonrpcError, jsonrpcInput, jsonrpcMethods } from './lib/jsonrpcmap.mjs';
import { GRPC_NUMBER, derivedPackage, failureStatus, grpcCode, protoMapping } from './lib/protomap.mjs';
import {
  assetHash, compositePublicFromSeed, compositeRepresentative, compositeVerify, ed25519Sign, ed25519Verify, hasMLDSA,
  privateKeyFromSeed, publicKeyRaw, sha256,
} from './lib/signing.mjs';

const here = dirname(fileURLToPath(import.meta.url));
const dir = process.argv[2] ?? join(here, '..', '..', 'test-vectors');
const files = Object.fromEntries(
  readdirSync(dir).filter((f) => f.endsWith('.json')).sort().map((f) => [f, JSON.parse(readFileSync(join(dir, f), 'utf8'))]),
);
const scenarioDir = join(dir, 'scenarios');
const scenarioFiles = readdirSync(scenarioDir).filter((f) => f.endsWith('.json')).sort()
  .map((f) => [f, JSON.parse(readFileSync(join(scenarioDir, f), 'utf8'))]);
const byName = new Map();
for (const doc of Object.values(files)) for (const v of doc.vectors) {
  if (byName.has(v.name)) throw new Error(`duplicate vector name ${v.name}`);
  byName.set(v.name, v);
}

const failures = [];
let checks = 0;

function check(cond, vec, what) {
  checks++;
  if (!cond) failures.push(`${vec.name}: ${what}`);
  return cond;
}
function checkEq(got, want, vec, what) {
  return check(got === want, vec, `${what}: got ${got}, want ${want}`);
}
function expectError(fn, code, vec, what) {
  try {
    fn();
    check(false, vec, `${what}: accepted, expected ${code}`);
  } catch (e) {
    if (!(e instanceof DeltaError)) throw e;
    checkEq(e.code, code, vec, `${what} error code`);
  }
}
function expectOk(fn, vec, what) {
  try { fn(); check(true, vec, ''); } catch (e) { check(false, vec, `${what}: ${e.message}`); }
}

/** encode(value) == cbor and decode(cbor) == value */
function roundTrip(vec, tj, cborHex, label = '') {
  const p = label ? `${label} ` : '';
  checkEq(hex(encTJ(tj)), cborHex, vec, `${p}cbor2 encoding`);
  let decoded;
  try { decoded = decodeTJ(unhex(cborHex)); } catch (e) { return check(false, vec, `${p}decode failed: ${e.message}`); }
  check(eqTJ(decoded, tj), vec, `${p}decoded value differs: ${JSON.stringify(decoded)}`);
}

function checkCanonical(vec, cborHex, label) {
  expectOk(() => decodeCDE(unhex(cborHex)), vec, `${label} not accepted by cbor2 CDE decoder`);
}

const knownHash = (h) => [...byName.values()].some((s) => s.hash === h);

// ---------------------------------------------------------------------------
// encoding.json

function structFromFields(fields) {
  const present = (fields ?? []).filter((f) => f.value !== null);
  const max = Math.max(-1, ...present.map((f) => f.tag));
  const arr = Array(max + 1).fill(null);
  for (const f of present) arr[f.tag] = f.value;
  return arr;
}

/** Nesting level as sparrow.encoding.allowed_cbor counts it: arrays, maps and tags; scalars add none. */
function tjDepth(t) {
  if (t === null || typeof t !== 'object') return 0;
  if (Array.isArray(t)) return 1 + Math.max(0, ...t.map(tjDepth));
  if ('$bytes' in t || '$int' in t || '$float' in t) return 0;
  if ('$tag' in t) return 1 + tjDepth(t.value);
  if ('$map' in t) return 1 + Math.max(0, ...t.$map.flatMap(([k, x]) => [tjDepth(k), tjDepth(x)]));
  return 1 + Math.max(0, ...Object.values(t).map(tjDepth));
}

/** Nesting level computed from the bytes, independently of the tree. */
function byteDepth(u8) {
  let off = 0;
  let maxSeen = 0;
  const arg = (info) => {
    if (info < 24) return info;
    const n = 1 << (info - 24);
    let x = 0;
    for (let i = 0; i < n; i++) x = x * 256 + u8[off++];
    return x;
  };
  const item = (level) => {
    const ib = u8[off++];
    const major = ib >> 5;
    const a = arg(ib & 0x1f);
    if (major === 2 || major === 3) { off += a; return; }
    if (major === 4 || major === 5 || major === 6) {
      maxSeen = Math.max(maxSeen, level);
      const n = major === 4 ? a : major === 5 ? 2 * a : 1;
      for (let i = 0; i < n; i++) item(level + 1);
    }
  };
  item(1);
  if (off !== u8.length) throw new Error('trailing bytes');
  return maxSeen;
}

function checkEncoding(v) {
  if (v.type === 'depth') {
    roundTrip(v, v.message, v.cbor);
    checkMessageFields(v, v.message);
    checkEq(tjDepth(v.message), v.depth, v, 'depth from the value tree');
    checkEq(byteDepth(unhex(v.cbor)), v.depth, v, 'depth from the bytes');
    checkEq(v.max_depth, 64, v, 'limit');
    checkEq(v.expected_valid, v.depth <= 64, v, 'verdict');
    return;
  }
  if (v.type === 'integer_range') {
    roundTrip(v, v.message, v.cbor);
    checkMessageFields(v, v.message);
    checkEq(v.expected_valid, withinBound(v.message) && withinTime(v.message), v, 'verdict: every integer within ±(2^53 - 1) and every timestamp in the Date range');
    if (!v.expected_valid) checkEq(v.expected_error, 'protocol_error', v, 'error');
    return;
  }
  if (v.type === 'non_shortest') {
    let d;
    try { d = decodeTJ(unhex(v.cbor)); } catch (e) { check(false, v, `decode: ${e.message}`); return; }
    check(eqTJ(d, v.message), v, 'non-shortest bytes decode to the message');
    checkEq(hex(encTJ(v.message)), v.shortest_cbor, v, 'shortest encoding');
    check(v.cbor !== v.shortest_cbor, v, 'bytes differ from the shortest encoding');
    checkMessageFields(v, v.message);
    return;
  }
  if (v.type === 'decode_only') {
    const d = decode(unhex(v.cbor));
    checkEq(Number(d), Number(v.decoded_float), v, 'integer-on-wire decodes to the float value');
    checkEq(hex(encTJ({ $float: v.decoded_float })), v.canonical_cbor, v, 'shortest float encoding');
    return;
  }
  roundTrip(v, v.value, v.cbor);
  const L = v.logical;
  switch (v.rule) {
    case 'int':
    case 'literal':
      check(eqTJ(L.value, v.value), v, 'logical value != value');
      break;
    case 'float': {
      let x = Number(L.value);
      if (L.declared === 'float32') x = Math.fround(x);
      check(eqTJ({ $float: fmtFloat(x) }, v.value) && Object.is(Number(v.value.$float), x), v, `float value ${fmtFloat(x)}`);
      break;
    }
    case 'struct':
      check(eqTJ(structFromFields(L.fields), v.value), v, 'struct positional encoding');
      break;
    case 'sparse_struct': {
      const m = { $map: (L.fields ?? []).filter((f) => f.value !== null).map((f) => [f.tag, f.value]) };
      checkEq(hex(encTJ(m)), v.cbor, v, 'sparse struct map encoding');
      break;
    }
    case 'enum': check(eqTJ(L.sigil, v.value), v, 'enum sigil'); break;
    case 'union': check(eqTJ([L.variant_tag, L.value], v.value), v, 'union [tag, value]'); break;
    case 'dynamic': check(eqTJ([L.type_id, L.value], v.value), v, 'dynamic [type_id, value]'); break;
    case 'symbol': check(eqTJ(L.sigil ?? L.text, v.value), v, 'symbol'); break;
    case 'map':
      checkEq(hex(encTJ({ $map: L.entries })), v.cbor, v, 'map key order');
      checkCanonical(v, v.cbor, 'map');
      break;
    default:
      check(false, v, `unknown rule ${v.rule}`);
  }
}

// ---------------------------------------------------------------------------
// messages

const LAYOUT = { // kind -> [name, array length]
  0: ['Hello', 8], 1: ['Welcome', 7], 2: ['Ready', 2], 3: ['SchemaUpdate', 4], 4: ['SchemaAck', 2],
  5: ['AuthRefresh', 2], 6: ['AuthStatus', 3], 7: ['Ping', 2], 8: ['Pong', 2], 9: ['GoAway', 5],
  16: ['Request', 6], 17: ['Response', 3], 18: ['Item', 3], 19: ['End', 3], 20: ['Error', 5],
  21: ['Progress', 5], 22: ['Headers', 3], 23: ['Cancel', 3], 24: ['Credit', 3], 25: ['Bytes', 5],
};

const stateCache = new Map();
/** Schema state after the named schema vector (base or delta chain), recomputed in JS. */
function stateOf(name) {
  if (stateCache.has(name)) return stateCache.get(name);
  const v = byName.get(name);
  const st = v.type === 'schema' ? new SchemaState(v.input) : stateOf(v.from).apply(v.delta);
  stateCache.set(name, st);
  return st;
}

function checkOffer(v, offer) {
  const h = offer[1].$bytes;
  switch (offer[0]) {
    case 0: check(knownHash(h), v, 'offer [0] names a known hash'); break;
    case 1: {
      const from = [...byName.values()].find((s) => s.type === 'schema' && s.hash === offer[2].$bytes)
        ?? [...byName.values()].find((s) => s.type === 'delta' && s.expected_valid && s.hash === offer[2].$bytes);
      if (!check(from, v, 'delta offer: unknown from hash')) return;
      checkEq(hex(schemaHash(stateOf(from.name).apply(offer[3]).doc)), h, v, 'delta offer: hash after applying delta');
      break;
    }
    case 2:
      checkEq(hex(schemaHash(offer[2])), h, v, 'inline schema hash');
      expectOk(() => validateSentSchema(offer[2]), v, 'inline schema invalid');
      break;
    case 3:
      checkEq(offer[2], `/sparrow/schema/${Buffer.from(unhex(h)).toString('base64url')}`, v, 'out-of-band location');
      break;
    default: check(false, v, 'bad schema-offer');
  }
}

const MAX_SAFE = 2n ** 53n - 1n;
/** A typed-JSON integer as a BigInt, or null for anything else. */
const tjInt = (x) => (typeof x === 'number' && Number.isInteger(x) ? BigInt(x) : x && typeof x === 'object' && '$int' in x ? BigInt(x.$int) : null);
/** The entries of a typed-JSON map. */
const tjEntries = (x) => (x && x.$map ? x.$map : Object.entries(x ?? {}));

/**
 * The integers a message defines itself (sparrow.encoding.allowed_cbor), from its typed JSON: the kind,
 * IDs, counts, credit, durations, timestamps, metadata sigil keys with the
 * deadline (32) and credit (35) values, params values, versions and offer
 * forms. Payloads, caps, props, auth and schemas are not among them.
 */
function definedInts(m) {
  const out = [m[0]];
  const at = (...i) => { for (const j of i) if (m[j] !== null) out.push(m[j]); };
  const list = (x) => { if (Array.isArray(x)) out.push(...x); };
  const md = (x) => {
    for (const [k, val] of tjEntries(x)) {
      const key = typeof k === 'string' ? null : tjInt(k);
      if (key === null) continue;
      out.push(k);
      if ((key === 32n || key === 35n) && tjInt(val) !== null) out.push(val);
    }
  };
  const params = (x) => { for (const [, val] of tjEntries(x)) out.push(val); };
  switch (m[0]) {
    case 0: list(m[1]); params(m[6]); break;
    case 1: at(1); out.push(m[5][0]); params(m[6]); break;
    case 3: case 4: case 7: case 8: at(1); break;
    case 6: at(1); if (m[2] && m[2].$tag === 1) out.push(m[2].value); break;
    case 9: at(1, 3); list(m[4]); break;
    case 16: at(1, 2, 3); md(m[4]); break;
    case 17: case 18: at(1); break;
    case 19: case 22: at(1); md(m[2]); break;
    case 20: case 23: case 24: case 25: at(1, 2); break;
    case 21: at(1, 2, 3); break;
  }
  return out.map(tjInt).filter((x) => x !== null);
}

const withinBound = (m) => definedInts(m).every((x) => x <= MAX_SAFE && x >= -MAX_SAFE);

/** The seconds of every tag-1 timestamp in a TJ message. */
const definedTimes = (v, out = []) => {
  if (Array.isArray(v)) for (const e of v) definedTimes(e, out);
  else if (v && typeof v === 'object') {
    if (v.$tag === 1) out.push(v.value);
    for (const e of Object.values(v)) definedTimes(e, out);
  }
  return out;
};

/** Every timestamp's seconds are a Date's (sparrow.schema.types). */
const withinTime = (m) => definedTimes(m).every((s) => Number.isFinite(Number(s)) && Math.abs(Number(s)) <= 8.64e12);

function checkMessageFields(v, m) {
  const lay = LAYOUT[m[0]];
  if (!check(lay, v, `unknown kind ${m[0]}`)) return;
  checkEq(m.length, lay[1], v, `${lay[0]} array length`);
  const core = (s) => Number.isInteger(s) && s >= 0 && s <= 22;
  if (m[0] === 23 || m[0] === 9 || m[0] === 6) check(core(m[m[0] === 23 ? 2 : 1]), v, 'Cancel/GoAway/AuthStatus carry core codes only');
  if (v.type !== 'integer_range') check(withinBound(m), v, 'every integer the message defines is within ±(2^53 - 1)');
}

function checkMessage(v) {
  roundTrip(v, v.message, v.cbor);
  const b = unhex(v.cbor);
  checkEq(v.length, b.length, v, 'length');
  checkEq(v.framed, hex(concat(varintEncode(b.length), b)), v, 'framed = varint(length) || cbor');
  const m = v.message;
  checkMessageFields(v, m);
  checkEq(v.kind_name, LAYOUT[m[0]]?.[0], v, 'kind name');
  if (v.matches_spec) checkEq(v.framed, v.spec_framed, v, 'bytes from the spec text');
  if (m[0] === 0) {
    if (m[4] !== null) check(knownHash(m[4].$bytes), v, 'known_schema is a known schema hash');
    if (m[5] !== null) {
      checkEq(m[5][0], 2, v, 'client_schema tag');
      checkEq(hex(schemaHash(m[5][2])), m[5][1].$bytes, v, 'client_schema hash');
      expectOk(() => validateSentSchema(m[5][2]), v, 'client schema invalid');
    }
    if (m[7] === true) checkEq(m[1].length, 1, v, 'optimistic Hello lists exactly one version');
  }
  if (m[0] === 1) { checkEq(m[3].$bytes.length, 32, v, 'session_id is 16 bytes'); checkOffer(v, m[5]); }
  if (m[0] === 2) check(knownHash(m[1].$bytes), v, 'Ready names a known hash');
  if (m[0] === 3) {
    const want = byName.get(v.refs.hash).hash;
    checkEq(m[2].$bytes, want, v, 'SchemaUpdate hash');
    checkEq(hex(schemaHash(stateOf('schema/server-base').apply(m[3]).doc)), want, v, 'SchemaUpdate delta applied in JS');
  }
  if (m[0] === 16 && m[1] === 0) check(true, v, '');
}

const HEADER = (byte, opener, sharedOpen) => {
  if (byte === 0x00) return opener === 'client' && !sharedOpen ? 'shared_lane' : 'protocol_error';
  if (byte === 0x01) return 'leased_stream';
  if (byte >= 0x40 && byte <= 0x7f) return 'profile_reserved';
  return 'protocol_error';
};
const KIND = (k) => (k <= 47 ? ['core', 'close_protocol_error'] : k <= 63 ? ['core', 'ignore']
  : k <= 111 ? ['profile', 'close_protocol_error'] : k <= 127 ? ['profile', 'ignore'] : ['invalid', 'close_protocol_error']);

function checkFraming(v) {
  switch (v.type) {
    case 'quic_varint': {
      const d = varintDecode(unhex(v.encoded));
      checkEq(d.value.toString(), String(v.value.$int ?? v.value), v, 'varint decode');
      checkEq(d.length, v.encoded.length / 2, v, 'varint length');
      const shortest = hex(varintEncode(BigInt(v.value.$int ?? v.value)));
      if (v.decode_only) check(shortest !== v.encoded, v, 'non-minimal form differs from the shortest form');
      else checkEq(shortest, v.encoded, v, 'varint encode');
      break;
    }
    case 'stream_header_table':
      for (const e of v.entries) checkEq(HEADER(parseInt(e.byte, 16), e.opener, e.shared_lane_open), e.result, v, `header ${e.byte} from ${e.opener}`);
      break;
    case 'kind_range_table':
      for (const e of v.entries) {
        const [owner, action] = KIND(e.kind);
        checkEq(e.owner, owner, v, `kind ${e.kind} owner`);
        checkEq(e.if_unknown, action, v, `kind ${e.kind} action`);
      }
      break;
    case 'message': checkMessage(v); break;
    case 'stream': {
      const all = unhex(v.bytes);
      checkEq(hex(concat(...v.parts.map((p) => unhex(p.hex)))), v.bytes, v, 'stream bytes = parts');
      for (const p of v.parts) {
        if (!p.ref) continue;
        const r = byName.get(p.ref);
        checkEq(p.hex, p.what.startsWith('framed') ? r.framed : r.cbor, v, `facet ${p.what}`);
      }
      const off = v.parts[0].what.startsWith('stream header') ? 1 : 0;
      const len = varintDecode(all.subarray(off));
      checkEq(Number(len.value), all.length - off - len.length, v, 'length prefix covers the rest');
      const msg = all.subarray(off + len.length);
      expectOk(() => checkMessageFields(v, decodeTJ(msg)), v, 'framed message decodes');
      if (v.reverse_bytes) {
        const ref = byName.get(v.reverse_ref ?? 'example-7.7/response');
        checkEq(v.reverse_bytes, ref.framed, v, 'reverse direction');
      }
      break;
    }
    case 'websocket':
      checkEq(v.ws_messages[0], byName.get('example-7.7/request').cbor, v, 'ws message 1');
      checkEq(v.ws_messages[1], byName.get('example-7.7/response').cbor, v, 'ws message 2');
      break;
    default: check(false, v, `unknown type ${v.type}`);
  }
}

function checkUnimplemented(v) {
  for (const [k, m] of [['request', v.request], ['error', v.error]]) { roundTrip(v, m.message, m.cbor, k); checkMessageFields(v, m.message); }
  const req = v.request.message;
  const err = v.error.message;
  const schema = canonicalSchema(byName.get(v.schema).input);
  const facet = schema[3].find((p) => p[P.id] === req[2]);
  const has = facet && facet[P.services].some((s) => s[2].some((m) => m[0] === req[3]));
  check(!has, v, 'request names a facet or method the callee does not have');
  checkEq(err[0], 20, v, 'answer is Error');
  checkEq(err[1], req[1], v, 'same call ID');
  checkEq(err[2], 12, v, 'status unimplemented');
}

// ---------------------------------------------------------------------------
// credit.json

function counted(msg) {
  if (msg[0] === 18 || msg[0] === 21) return encTJ(msg).length;
  if (msg[0] === 25) return unhex(msg[3].$bytes).length;
  return 0;
}

function checkCredit(v) {
  if (v.type === 'credit_count') {
    roundTrip(v, v.message, v.cbor);
    checkMessageFields(v, v.message);
    checkEq(counted(v.message), v.counted_bytes, v, 'counted bytes');
    const len = unhex(v.cbor).length;
    checkEq(v.framed_length, varintEncode(len).length + len, v, 'framed length');
    return;
  }
  let remaining = v.initial_credit;
  for (const [i, s] of v.steps.entries()) {
    if (s.action === 'send') {
      check(remaining > 0 || counted(s.message) === 0, v, `step ${i}: send allowed only with credit > 0, or when it counts zero bytes`);
      roundTrip(v, s.message, s.cbor, `step ${i}`);
      remaining -= counted(s.message);
      checkEq(s.counted_bytes, counted(s.message), v, `step ${i} counted`);
      checkEq(s.remaining_after, remaining, v, `step ${i} remaining`);
    } else if (s.action === 'violation') {
      roundTrip(v, s.message, s.cbor, `step ${i}`);
      checkEq(s.counted_bytes, counted(s.message), v, `step ${i} counted`);
      check(remaining <= 0 && counted(s.message) > 0, v, `step ${i}: a violation sends counted data with no credit left`);
      checkEq(s.remaining, remaining, v, `step ${i} remaining`);
      roundTrip(v, s.answer.message, s.answer.cbor, `step ${i} answer`);
      check(eqTJ(s.answer.message, [23, s.message[1], 17]), v, `step ${i}: caller answers Cancel(protocol_error)`);
    } else if (s.action === 'receive_credit') {
      remaining += s.message[2];
      checkEq(s.remaining_after, remaining, v, `step ${i} remaining`);
    } else {
      checkEq(s.may_send, remaining > 0, v, `step ${i} may_send`);
      checkEq(s.remaining, remaining, v, `step ${i} remaining`);
    }
  }
}

// ---------------------------------------------------------------------------
// schema.json

function facetHashesOf(doc) {
  return canonicalSchema(doc)[3].map((p) => ({ facet_id: p[P.id], facet_name: p[P.name], facet_hash: hex(facetHash(p)) }));
}

function checkSchema(v) {
  switch (v.type) {
    case 'facet': {
      expectOk(() => validateFacet(v.input), v, 'JS facet validation');
      check(eqTJ(canonicalFacet(v.input), v.canonical), v, 'canonical facet');
      checkEq(hex(encTJ(canonicalFacet(v.input))), v.canonical_cbor, v, 'canonical facet bytes');
      checkEq(hex(encTJ(facetHashInput(v.input))), v.hash_input_cbor, v, 'facet hash input (id 0, name "")');
      checkEq(hex(facetHash(v.input)), v.facet_hash, v, 'facet hash');
      checkCanonical(v, v.canonical_cbor, 'canonical facet');
      break;
    }
    case 'interface':
      if (v.expected_valid) {
        expectOk(() => validateIface(v.input), v, 'JS interface validation');
        check(eqTJ(canonicalIface(v.input), v.canonical), v, 'canonical interface');
        checkEq(hex(encTJ(canonicalIface(v.input))), v.canonical_cbor, v, 'canonical interface bytes');
        checkEq(hex(ifaceHash(v.input)), v.hash, v, 'interface hash');
      } else expectError(() => validateIface(v.input), v.expected_error, v, 'interface');
      break;
    case 'conformance': {
      expectOk(() => validateFacet(v.facet), v, 'facet validation');
      const iface = byName.get(v.interface).input;
      const got = conforms(v.facet, iface);
      checkEq(got === null, v.expected_conforms, v, 'conforms');
      check(eqTJ(got, v.first_mismatch), v, `first mismatch ${JSON.stringify(got)}`);
      if (v.facet[P.implements]) checkEq(v.facet[P.implements].$bytes, hex(ifaceHash(iface)), v, 'implements = interface hash');
      break;
    }
    case 'schema': {
      expectOk(() => validateSentSchema(v.input), v, 'JS schema validation (as sent)');
      check(eqTJ(compactSchema(canonicalSchema(v.input)), v.canonical), v, 'canonical schema');
      checkEq(hex(encTJ(compactSchema(canonicalSchema(v.input)))), v.canonical_cbor, v, 'canonical schema bytes (JS canonicalised from unsorted input)');
      checkEq(unhex(v.canonical_cbor).length, v.canonical_length, v, 'canonical length');
      check(eqTJ(facetHashesOf(v.input), v.facet_hashes), v, 'facet hashes');
      check(eqTJ(schemaHashInput(v.input), v.hash_input), v, 'schema hash input');
      checkEq(hex(encTJ(schemaHashInput(v.input))), v.hash_input_cbor, v, 'schema hash input bytes');
      checkEq(hex(schemaHash(v.input)), v.hash, v, 'schema hash');
      checkCanonical(v, v.canonical_cbor, 'canonical schema');
      roundTrip(v, v.canonical, v.canonical_cbor, 'canonical');
      break;
    }
    case 'schema_sent':
      expectOk(() => validateSchema(v.input), v, 'contents valid');
      expectError(() => validateSentSchema(v.input), v.expected_error, v, 'sent schema');
      checkEq(hex(schemaHash(v.input)), byName.get('schema/server-base').hash, v, 'canonicalised hash equals server-base');
      break;
    case 'facet_hash_invariance': {
      const [pa] = v.schema_a[3];
      const [pb] = v.schema_b[3];
      check(pa[P.id] !== pb[P.id] && pa[P.name] !== pb[P.name], v, 'facets differ in id and name');
      checkEq(hex(facetHash(pa)), v.facet_hash, v, 'facet hash a');
      checkEq(hex(facetHash(pb)), v.facet_hash, v, 'facet hash b');
      checkEq(hex(schemaHash(v.schema_a)), v.schema_hash_a, v, 'schema hash a');
      checkEq(hex(schemaHash(v.schema_b)), v.schema_hash_b, v, 'schema hash b');
      check(v.schema_hash_a !== v.schema_hash_b, v, 'schema hashes differ');
      break;
    }
    case 'delta': {
      checkEq(hex(schemaHash(stateOf(v.from).doc)), v.from_hash, v, 'from_hash');
      if (v.expected_valid) {
        const st = stateOf(v.name);
        checkEq(hex(encTJ(compactSchema(st.doc))), v.canonical_cbor, v, 'canonical bytes after delta');
        check(eqTJ(facetHashesOf(st.doc), v.facet_hashes), v, 'facet hashes after delta');
        checkEq(hex(schemaHash(st.doc)), v.hash, v, 'hash after delta');
        check(eqTJ(st.removedIds(), v.removed_facet_ids_after), v, `removed facet ids ${JSON.stringify(st.removedIds())}`);
        const u = v.schema_update;
        roundTrip(v, u.message, u.cbor, 'SchemaUpdate');
        check(u.message[0] === 3 && u.message[1] === v.epoch && u.message[2].$bytes === v.hash && eqTJ(u.message[3], v.delta), v, 'SchemaUpdate fields');
      } else {
        expectError(() => stateOf(v.from).apply(v.delta), v.expected_error, v, 'delta');
      }
      break;
    }
    default: check(false, v, `unknown type ${v.type}`);
  }
}

// ---------------------------------------------------------------------------
// status.json

const CORE_NAMES = ['ok', 'cancelled', 'unknown', 'invalid_argument', 'deadline_exceeded', 'not_found', 'already_exists',
  'permission_denied', 'resource_exhausted', 'failed_precondition', 'aborted', 'out_of_range', 'unimplemented', 'internal',
  'unavailable', 'data_loss', 'unauthenticated', 'protocol_error', 'schema_mismatch', 'unsupported_version', 'not_ready',
  'going_away', 'message_too_large'];
const ws = (s) => (s === 0 ? 1000 : 4000 + s);

function checkStatus(v) {
  if (v.type === 'status_table') {
    checkEq(v.entries.length, 23, v, 'all 23 core statuses present');
    checkEq(v.websocket_reason_max_bytes, 123, v, 'ws reason limit');
    checkEq(v.webtransport_reason_max_bytes, 1024, v, 'wt reason limit');
    for (const e of v.entries) {
      checkEq(e.name, CORE_NAMES[e.status], v, `name of ${e.status}`);
      checkEq(e.websocket_close_code, ws(e.status), v, `ws close for ${e.status}`);
      checkEq(e.webtransport_session_close_code, e.status, v, `wt session close for ${e.status}`);
      checkEq(e.webtransport_stream_reset_code, e.status, v, `wt reset for ${e.status}`);
    }
  } else if (v.type === 'status_reserved') {
    for (const e of v.entries) {
      check(e.status >= 23 && e.status <= 31, v, 'reserved range');
      checkEq(e.websocket_close_code, ws(e.status), v, `ws close for ${e.status}`);
    }
  } else if (v.type === 'reason_truncation') {
    const trunc = (str, n) => {
      const b = Buffer.from(str, 'utf8');
      if (b.length <= n) return str;
      let k = n;
      while (k > 0 && (b[k] & 0xc0) === 0x80) k--;
      return b.subarray(0, k).toString('utf8');
    };
    checkEq(v.cases.map((c) => c.max_bytes).join(','), '123,1024', v, 'WebSocket and WebTransport limits');
    for (const t of v.cases) {
      checkEq(Buffer.byteLength(t.reason_utf8), t.reason_length, v, 'reason length');
      const got = trunc(t.reason_utf8, t.max_bytes);
      checkEq(got, t.truncated_utf8, v, `truncated to ${t.max_bytes}`);
      checkEq(Buffer.byteLength(got), t.truncated_length, v, 'truncated length');
      check(Buffer.byteLength(got) <= t.max_bytes && !got.includes('\ufffd') && t.reason_utf8.startsWith(got), v, 'fits and ends on a character boundary');
    }
  } else if (v.type === 'status_scope') {
    check(v.status > 31, v, 'non-core status');
    check(eqTJ(v.allowed_in, ['Error']), v, 'only Error carries non-core statuses');
  } else check(false, v, `unknown type ${v.type}`);
}

// ---------------------------------------------------------------------------
// hub.json

const NODE_ID = /^[a-z0-9-]+(\.[a-z0-9-]+)*$/;
const PRINCIPAL = /^(user|group|node|key|anon):(?:[A-Za-z0-9._@-]|%[0-9A-F]{2})+$/;
// The id holds "@" at most once.
const localPrincipal = (p) => PRINCIPAL.test(p) && (p.split(':').slice(1).join(':').match(/@/g) || []).length <= 1;
function validPrincipal(p) {
  if (!p.startsWith('peer:')) return localPrincipal(p);
  const rest = p.slice(5);
  const i = rest.indexOf('/');
  return i >= 0 && NODE_ID.test(rest.slice(0, i)) && localPrincipal(rest.slice(i + 1));
}
function encodeName(s) {
  let out = '';
  for (const b of new TextEncoder().encode(s)) {
    const c = String.fromCharCode(b);
    out += /[A-Za-z0-9._-]/.test(c) ? c : `%${b.toString(16).toUpperCase().padStart(2, '0')}`;
  }
  return out;
}
const TARGET = /^(\*|(?:[a-z0-9-]+(?:\.[a-z0-9-]+)*\/)?(?:\*|[a-z0-9-]+(?:\.[a-z0-9-]+)*(?:\.\*)?))$/;
function targetMatches(target, listed) {
  if (target === '*') return true;
  const split = (s) => (s.includes('/') ? [s.slice(0, s.indexOf('/')), s.slice(s.indexOf('/') + 1)] : [null, s]);
  const [tp, tn] = split(target);
  const [lp, ln] = split(listed);
  if (tp !== lp) return false;
  if (tn === '*') return true;
  if (tn.endsWith('.*')) return ln === tn.slice(0, -2) || ln.startsWith(tn.slice(0, -1));
  return ln === tn;
}
// The issuer ID of a person or group principal: the node-ID after its one "@".
function issuerOf(p) {
  if (!/^(user|group):/.test(p) || !localPrincipal(p)) return null;
  const at = p.indexOf('@');
  if (at < 0) return null;
  const id = p.slice(at + 1);
  return NODE_ID.test(id) ? id : null;
}

// The acting principals of a call, and the groups of the last one.
function actingPrincipals(e, trusted = []) {
  if (e.from === 'client_session') return { principals: [e.session_principal], groups: [] };
  if (e.from === 'node') return { principals: e.context ? [e.context.split(' ').pop(), `node:${e.node_id}`] : [`node:${e.node_id}`], groups: [] };
  if (e.from === 'peer_hub') {
    const self = `node:${e.node_id}`;
    if (!e.principal) return { principals: [self], groups: [] };
    if (e.principal.startsWith('peer:') || !validPrincipal(e.principal)) return null;
    if (e.principal.startsWith('key:')) return { principals: [self, e.principal], groups: [] };
    const issuer = issuerOf(e.principal);
    if (issuer !== null && e.principal.startsWith('user:') && trusted.includes(issuer)) {
      return { principals: [self, e.principal], groups: e.groups.filter((g) => g.startsWith('group:') && issuerOf(g) === issuer) };
    }
    return { principals: [self, `peer:${e.node_id}/${e.principal}`], groups: [] };
  }
  throw new Error(e.from);
}
const msgTail = (msgHex, payloadHex) => msgHex.endsWith(payloadHex);
const mdGet = (md, k) => md.$map?.find(([kk]) => kk === k)?.[1];

// hub.interface_documents.cases, transcribed independently of the Go hub: the
// documents a hub gains from a node's `sparrow.interfaceDocuments` and the
// facet it admits.
function checkInterfaceDocuments(v) {
  const byHash = new Map(); // interface hash -> [name, interface]
  for (const i of v.interfaces) {
    const iface = decodeTJ(unhex(i.canonical_cbor));
    expectOk(() => validateIface(iface), v, `interface ${i.name}`);
    checkEq(hex(ifaceHash(iface)), i.hash, v, `hash of interface ${i.name}`);
    byHash.set(i.hash, [i.name, iface]);
  }
  const facets = new Map();
  for (const f of v.facets) {
    const facet = decodeTJ(unhex(f.canonical_cbor));
    expectOk(() => validateFacet(facet), v, `facet ${f.name}`);
    checkEq(facet[P.implements]?.$bytes ?? null, f.implements, v, `implements of facet ${f.name}`);
    facets.set(f.name, facet);
  }
  const named = new Map([...byHash].map(([h, [n]]) => [n, h]));
  check(v.entries.length >= 7, v, 'the canonical cases');
  for (const e of v.entries) {
    const what = `${e.claims} (${e.note})`;
    const facet = facets.get(e.claims);
    const claim = facet[P.implements]?.$bytes ?? null;
    const held = new Set(e.held_before.map((n) => named.get(n)));
    // Entries are kept for a hash the facet claims, when they are valid documents.
    const entries = e.annotation_cbor === null ? [] : decodeTJ(unhex(e.annotation_cbor));
    check(e.annotation_cbor === null || Array.isArray(entries), v, `${what}: the annotation is an array`);
    check(eqTJ(e.annotation === null ? null : e.annotation.map((h) => ({ $bytes: h })), e.annotation_cbor === null ? null : entries), v, `${what}: annotation entries`);
    for (const entry of Array.isArray(entries) ? entries : []) {
      if (entry === null || typeof entry !== 'object' || !('$bytes' in entry)) continue;
      try {
        const iface = decodeTJ(unhex(entry.$bytes));
        validateIface(iface);
        const h = hex(ifaceHash(iface));
        if (h === claim) held.add(h);
      } catch { /* not a valid document: ignored */ }
    }
    let admitted = true;
    if (claim !== null) {
      const doc = held.has(claim) ? byHash.get(claim)?.[1] : undefined;
      admitted = doc !== undefined && conforms(facet, doc) === null;
    }
    checkEq(admitted ? 'admitted' : 'quarantined', e.acme_charts, v, `${what}: outcome`);
    if (!admitted) checkEq(claim, e.implements, v, `${what}: implements`);
    const after = [...held].filter((h) => admitted && h === claim).map((h) => byHash.get(h)[0]);
    check(eqTJ(after, e.held_after), v, `${what}: held after ${JSON.stringify(after)}`);
  }
}

function checkHub(v) {
  const msgOk = (m, label) => { roundTrip(v, m.message, m.cbor, label); checkMessageFields(v, m.message); };
  switch (v.type) {
    case 'forward': {
      const cr = v.client_request.message;
      const fr = v.forwarded_request.message;
      msgOk(v.client_request, 'client request');
      msgOk(v.forwarded_request, 'forwarded request');
      msgOk(v.node_response, 'node response');
      msgOk(v.relayed_response, 'relayed response');
      check(cr[1] !== fr[1], v, 'call_id differs between hops');
      checkEq(fr[1] % 2, 1, v, 'hub is the Sparrow server on the link of a node that dialed in, so its call ID is odd');
      checkEq(cr[2], v.facet_map.hub_facet_id, v, 'client uses the hub facet ID');
      checkEq(fr[2], v.facet_map.node_facet_id, v, 'forwarded call uses the node facet ID');
      checkEq(cr[3], fr[3], v, 'same method ID');
      check(eqTJ(cr[5], fr[5]), v, 'same input value');
      const pl = v.payload_cbor;
      checkEq(hex(encTJ(cr[5])), pl, v, 'payload bytes');
      check(msgTail(v.client_request.cbor, pl) && msgTail(v.forwarded_request.cbor, pl), v, 'payload bytes identical in both messages');
      // Metadata rules.
      checkEq(mdGet(fr[4], 32), mdGet(cr[4], 32) - v.elapsed_ms, v, 'deadline lowered by elapsed time');
      checkEq(mdGet(fr[4], 37), v.session_principal, v, 'principal set by the hub');
      const cc = mdGet(cr[4], 35) ?? v.caller_default_credit;
      checkEq(v.caller_default_credit, v.caller_stream === 'leased' ? 1048576 : 65536, v, 'default credit of the caller stream');
      check(mdGet(fr[4], 35) === undefined || mdGet(fr[4], 35) <= cc, v, 'forwarded credit no higher than the caller\'s');
      check(mdGet(cr[4], 37) !== v.session_principal, v, 'caller-sent principal replaced');
      const ctx = mdGet(fr[4], 36);
      check(ctx && ctx.$bytes.length >= 32 && ctx.$bytes !== mdGet(cr[4], 36)?.$bytes, v, 'context: >= 128 bits, issued by the hub');
      check(eqTJ(mdGet(fr[4], 'x-tenant'), mdGet(cr[4], 'x-tenant')), v, 'other metadata copied');
      // Response relay.
      const nr = v.node_response.message;
      const rr = v.relayed_response.message;
      checkEq(nr[1], fr[1], v, 'node answers the forwarded call');
      checkEq(rr[1], cr[1], v, 'relayed response uses the client call ID');
      check(msgTail(v.node_response.cbor, v.response_payload_cbor) && msgTail(v.relayed_response.cbor, v.response_payload_cbor), v, 'response payload identical');
      // Facet identity across hops.
      const hubFacet = byName.get('schema/server-base').input[3].find((p) => p[P.id] === v.facet_map.hub_facet_id);
      const nodeFacet = byName.get('schema/node-acme-charts').input[3].find((p) => p[P.id] === v.facet_map.node_facet_id);
      checkEq(hex(facetHash(hubFacet)), v.facet_map.facet_hash, v, 'hub facet hash');
      checkEq(hex(facetHash(nodeFacet)), v.facet_map.facet_hash, v, 'node facet hash (same facet)');
      break;
    }
    case 'forward_notification': {
      msgOk(v.client_request, 'client notification');
      msgOk(v.forwarded_request, 'forwarded notification');
      const cr = v.client_request.message;
      const fr = v.forwarded_request.message;
      check(cr[1] === 0 && fr[1] === 0, v, 'call ID 0 on both hops');
      checkEq(cr[2], v.facet_map.hub_facet_id, v, 'hub facet id');
      checkEq(fr[2], v.facet_map.node_facet_id, v, 'node facet id');
      checkEq(mdGet(fr[4], 36), undefined, v, 'no context on a forwarded notification');
      checkEq(mdGet(fr[4], 37), v.session_principal, v, 'principal replaced');
      checkEq(hex(encTJ(cr[5])), v.payload_cbor, v, 'payload');
      check(msgTail(v.client_request.cbor, v.payload_cbor) && msgTail(v.forwarded_request.cbor, v.payload_cbor), v, 'payload identical');
      const facet = byName.get('schema/server-base').input[3].find((p) => p[P.id] === cr[2]);
      const m = facet[P.services].flatMap((s) => s[2]).find((x) => x[0] === cr[3]);
      check(m && (m[5] & 0x2), v, 'method is a notification');
      break;
    }
    case 'relay': {
      msgOk(v.from_node, 'from node');
      msgOk(v.to_client, 'to client');
      const a = v.from_node.message;
      const b = v.to_client.message;
      checkEq(a[1], v.call_id_map.node, v, 'node call id');
      checkEq(b[1], v.call_id_map.client, v, 'client call id');
      check(eqTJ(a.slice(2), b.slice(2)) && eqTJ(a[0], b[0]), v, 'only the call ID changes');
      break;
    }
    case 'message_with_principals': {
      msgOk(v.request, 'request');
      const m = v.request.message;
      checkEq(m[1] % 2, 0, v, 'node is the Sparrow client: even call ID');
      const fwd = byName.get('forward/unary').forwarded_request.message;
      checkEq(mdGet(m[4], 36).$bytes, mdGet(fwd[4], 36).$bytes, v, 'node passes the context it received');
      check(eqTJ(v.acting_principals, [mdGet(fwd[4], 37), 'node:acme.charts']), v, 'acting principals');
      const welcome = byName.get(v.refs.schema).message;
      const facet = welcome[5][2][3].find((p) => p[P.id] === m[2]);
      check(facet && facet[P.services].some((s) => s[2].some((mm) => mm[0] === m[3])), v, 'method exists in the hub schema the node sees');
      break;
    }
    case 'schema_view': {
      const base = byName.get(v.from);
      const view = canonicalSchema(base.input);
      view[3] = view[3].filter((p) => !v.omitted_facet_ids.includes(p[P.id]));
      checkEq(hex(schemaHash(view)), v.hash, v, 'view hash');
      const w = byName.get('welcome/node-dial-in').message;
      checkEq(w[5][1].$bytes, v.hash, v, 'welcome/node-dial-in offers this view');
      break;
    }
    case 'node_id_table':
      for (const e of v.entries) checkEq(NODE_ID.test(e.node_id), e.valid, v, `node id ${JSON.stringify(e.node_id)}`);
      break;
    case 'facet_owner_table':
      for (const e of v.entries) checkEq(e.facet_name === e.node_id || e.facet_name.startsWith(`${e.node_id}.`), e.allowed, v, `${e.node_id} / ${e.facet_name}`);
      break;
    case 'imported_name': {
      checkEq(`${v.peer_id}/${v.facet_name}`, v.imported_name, v, 'imported name');
      const inv = byName.get('schema/facet-hash-invariance');
      checkEq(inv.schema_b[3][0][P.name], v.imported_name, v, 'matches the invariance vector');
      break;
    }
    case 'principal_table':
      for (const e of v.entries) checkEq(validPrincipal(e.principal), e.valid, v, `principal ${e.principal}`);
      break;
    case 'subject_encoding_table':
      check(v.entries.length > 0, v, 'entries');
      for (const e of v.entries) {
        checkEq(encodeName(e.name), e.encoded, v, `encoded ${JSON.stringify(e.name)}`);
        checkEq(`${e.kind}:${e.encoded}@${e.issuer_id}`, e.principal, v, `principal for ${JSON.stringify(e.name)}`);
        check(validPrincipal(e.principal), v, `${e.principal} is valid`);
      }
      break;
    case 'target_table':
      check(v.entries.length > 0 && v.invalid_targets.length > 0, v, 'entries');
      for (const e of v.entries) {
        check(TARGET.test(e.target), v, `target ${e.target} is valid`);
        checkEq(targetMatches(e.target, e.listed_name), e.matches, v, `${e.target} against ${e.listed_name}`);
      }
      for (const t of v.invalid_targets) check(!TARGET.test(t), v, `target ${JSON.stringify(t)} is invalid`);
      break;
    case 'grant_decision_table': {
      const rank = { none: 0, view: 1, use: 2, manage: 3 };
      check(v.grants.length > 0 && v.entries.length > 0, v, 'entries');
      for (const g of v.grants) check(TARGET.test(g.target) && g.level in rank && g.level !== 'none', v, `grant ${JSON.stringify(g)}`);
      for (const e of v.entries) {
        let best = 0; // the document's grants alone; a hub's fixed grants are not a document's
        for (const g of v.grants) {
          if (!targetMatches(g.target, e.facet)) continue;
          if (g.principal === '*' || g.principal === e.principal || e.groups.includes(g.principal)) best = Math.max(best, rank[g.level]);
        }
        const what = `${e.principal} on ${e.facet}`;
        checkEq(Object.keys(rank)[best], e.level, v, `level of ${what}`);
        checkEq(best >= 1, e.visible, v, `visible ${what}`);
        checkEq(best >= 1 && best >= rank[e.needs], e.allowed, v, `allowed ${what}`);
      }
      break;
    }
    case 'acting_principals_table':
      check(v.trusted_issuers.length > 0 && v.trusted_issuers.every((id) => NODE_ID.test(id)), v, 'trusted issuers');
      for (const e of v.entries) {
        const got = actingPrincipals(e, v.trusted_issuers);
        check(eqTJ(got ? got.principals : null, e.acting), v, `acting principals for ${JSON.stringify(e)}`);
        if (e.from === 'peer_hub' && got) check(eqTJ(got.groups, e.acting_groups), v, `acting groups for ${JSON.stringify(e)}`);
      }
      break;
    case 'static_principal_table':
      check(v.entries.length > 0, v, 'entries');
      for (const e of v.entries) {
        const issuer = issuerOf(e.principal);
        const refused = issuer !== null && v.trusted_issuers.includes(issuer);
        checkEq(!refused, e.accepted, v, `static principal ${e.principal}`);
      }
      break;
    case 'interface_documents_table':
      checkInterfaceDocuments(v);
      break;
    case 'offline_table':
      checkOffline(v);
      break;
    case 'mount_imports_table':
      checkMountImports(v);
      break;
    case 'mount_calls_table':
      checkMountCalls(v);
      break;
    case 'key_credential': {
      const pub = unhex(v.public_key);
      checkEq(hex(publicKeyRaw(privateKeyFromSeed(unhex(v.seed)))), v.public_key, v, 'public key of the seed');
      checkEq(hex(sha256(pub)), v.fingerprint, v, 'fingerprint is the SHA-256 of the public key');
      checkEq(v.principal, `key:${v.fingerprint}`, v, 'principal');
      const signedAt = new Uint8Array(8);
      new DataView(signedAt.buffer).setBigUint64(0, BigInt(v.signed_at));
      const signed = concat(new TextEncoder().encode('sparrow-key-v1'), [0], new TextEncoder().encode(v.audience), [0], signedAt, unhex(v.nonce), pub);
      checkEq(hex(signed), v.signed_bytes, v, 'signed bytes');
      checkEq(hex(ed25519Sign(unhex(v.seed), signed)), v.signature, v, 'Ed25519 signature (deterministic)');
      const credential = (fields) => encTJ([{ $bytes: fields.pub }, fields.at, fields.aud, { $bytes: fields.nonce }, { $bytes: fields.sig }]);
      checkEq(hex(credential({ pub: v.public_key, at: v.signed_at, aud: v.audience, nonce: v.nonce, sig: v.signature })), v.credential_cbor, v, 'credential encoding');
      check(v.checks.length > 0, v, 'checks');
      for (const c of v.checks) {
        // What a hub does: decode the five fields, check the time, the audience and the signature.
        const f = decode(unhex(c.credential));
        let accepted = Array.isArray(f) && f.length === 5 && f[0].length === 32 && f[3].length === 16;
        if (accepted) {
          const [cpub, at, aud, nonce, sig] = f;
          const bytes = new Uint8Array(8);
          new DataView(bytes.buffer).setBigUint64(0, BigInt(at));
          const msg = concat(new TextEncoder().encode('sparrow-key-v1'), [0], new TextEncoder().encode(aud), [0], bytes, nonce, cpub);
          accepted = Math.abs(Number(at) - c.now) <= 120 && aud.toLowerCase() === c.audience.toLowerCase() && ed25519Verify(cpub, msg, sig);
        }
        checkEq(accepted, c.accepted, v, `key credential: ${c.name}`);
      }
      break;
    }
    case 'key_credential_v2': {
      // ML-DSA-65 is in node:crypto from Node 24.7; the vectors job runs Node 24.
      check(hasMLDSA(), v, 'this Node has no ML-DSA-65 (Node 24.7 or later)');
      if (!hasMLDSA()) break;
      const pub = unhex(v.public_key);
      checkEq(v.key_type, 'mldsa65-ed25519', v, 'key type');
      checkEq(hex(compositePublicFromSeed(unhex(v.seed))), v.public_key, v, 'public key of the seed');
      checkEq(hex(sha256(pub)), v.fingerprint, v, 'fingerprint is the SHA-256 of the public key');
      checkEq(v.principal, `key:${v.fingerprint}`, v, 'principal');
      const signedAt = new Uint8Array(8);
      new DataView(signedAt.buffer).setBigUint64(0, BigInt(v.signed_at));
      const signed = concat(new TextEncoder().encode(v.audience), [0], signedAt, unhex(v.nonce), pub);
      checkEq(hex(signed), v.signed_bytes, v, 'signed bytes');
      checkEq(hex(compositeRepresentative(signed, v.context)), v.message_representative, v, "M'");
      // Ed25519 is deterministic, so its half is reproduced; the ML-DSA half verifies.
      checkEq(hex(ed25519Sign(unhex(v.seed).subarray(32), unhex(v.message_representative))), v.signature.slice(-128), v, 'the Ed25519 half');
      check(compositeVerify(pub, signed, unhex(v.signature), v.context), v, 'the composite signature verifies');
      const credential = encTJ([v.key_type, { $bytes: v.public_key }, v.signed_at, v.audience, { $bytes: v.nonce }, { $bytes: v.signature }]);
      checkEq(hex(credential), v.credential_cbor, v, 'credential encoding');
      check(v.checks.length > 0, v, 'checks');
      for (const c of v.checks) {
        // What a hub does: tell the formats apart by length, refuse an unknown type,
        // check the time, the audience and the signature of the type.
        const f = decode(unhex(c.credential));
        let accepted = false;
        if (Array.isArray(f) && f.length === 6 && f[0] === 'mldsa65-ed25519' && f[1].length === 1984 && f[4].length === 16) {
          const [, cpub, at, aud, nonce, sig] = f;
          const bytes = new Uint8Array(8);
          new DataView(bytes.buffer).setBigUint64(0, BigInt(at));
          const msg = concat(new TextEncoder().encode(aud), [0], bytes, nonce, cpub);
          accepted = Math.abs(Number(at) - c.now) <= 120 && aud.toLowerCase() === c.audience.toLowerCase() && compositeVerify(cpub, msg, sig, 'sparrow-key-v2');
        } else if (Array.isArray(f) && f.length === 5 && f[0].length === 32 && f[3].length === 16) {
          const [cpub, at, aud, nonce, sig] = f;
          const bytes = new Uint8Array(8);
          new DataView(bytes.buffer).setBigUint64(0, BigInt(at));
          const msg = concat(new TextEncoder().encode('sparrow-key-v1'), [0], new TextEncoder().encode(aud), [0], bytes, nonce, cpub);
          accepted = (c.classical_keys ?? 'accept') !== 'refuse' && Math.abs(Number(at) - c.now) <= 120 &&
            aud.toLowerCase() === c.audience.toLowerCase() && ed25519Verify(cpub, msg, sig);
        }
        checkEq(accepted, c.accepted, v, `key credential v2: ${c.name}`);
      }
      break;
    }
    default: check(false, v, `unknown type ${v.type}`);
  }
}

// ---------------------------------------------------------------------------
// bridges.json (sparrow.bridges)

function checkBridges(v) {
  if (v.type === 'facet') return checkSchema(v);
  const facet = v.facet && byName.get(v.facet).input;
  const sameTree = (got, want, what) => check(canon(got) === canon(want), v, `${what}: got ${canon(got)}, want ${canon(want)}`);
  switch (v.type) {
    case 'json_form': {
      const f = jsonForm(facet, v.protocol);
      expectOk(() => checkValue(f.types, v.ref, v.value), v, 'the value fits its type');
      checkEq(hex(encTJ(v.value)), v.cbor, v, 'cbor');
      sameTree(f.write(v.ref, v.value), parseJSON(v.json), 'written JSON');
      for (const text of [v.json, ...(v.reads ?? [])]) {
        let got;
        try { got = f.read(v.ref, parseJSON(text)); } catch (e) { check(false, v, `reading ${text}: ${e.message}`); continue; }
        check(eqTJ(got, v.value), v, `${text} reads as ${JSON.stringify(got)}`);
      }
      break;
    }
    case 'json_refused': {
      let refused = null;
      try { jsonForm(facet, v.protocol).read(v.ref, parseJSON(v.json)); } catch (e) { if (!(e instanceof Refusal)) throw e; refused = e; }
      check(refused !== null, v, 'the JSON is read');
      if (refused) checkEq(refused.path, v.path, v, 'path of the refusal');
      break;
    }
    case 'http_routes':
      check(eqTJ(httpRoutes(facet), v.methods), v, `routes ${JSON.stringify(httpRoutes(facet))}`);
      break;
    case 'http_input': {
      const f = jsonForm(facet, 'http');
      for (const c of v.cases) {
        const got = httpInput(facet, f, c.method, c.request);
        sameTree(got, tree(c.input), `${c.method}: input`);
        expectOk(() => f.read(f.unalias(facet[4].flatMap((s) => s[2]).find((m) => m[1] === c.method)[2]), got), v, `${c.method}: the input reads`);
      }
      break;
    }
    case 'http_output': {
      const f = jsonForm(facet, 'http');
      for (const c of v.cases) {
        const got = httpOutput(facet, f, c.method, tree(c.output));
        checkEq(got.status, c.status, v, `${c.method}: status`);
        sameTree(got.headers, c.headers, `${c.method}: headers`);
        sameTree(got.body, tree(c.body), `${c.method}: body`);
      }
      break;
    }
    case 'http_status_core':
      for (const c of v.codes) checkEq(coreStatus(c.code), c.status, v, `status of ${c.code}`);
      break;
    case 'http_status':
      for (const c of v.cases) {
        const got = httpStatus(facet, c.code, c.details);
        checkEq(got.status, c.status, v, `${c.code}: status`);
        checkEq(got.name, c.name, v, `${c.code}: name`);
      }
      break;
    case 'jsonrpc_methods':
      check(eqTJ(jsonrpcMethods(facet), v.methods), v, `methods ${JSON.stringify(jsonrpcMethods(facet))}`);
      break;
    case 'jsonrpc_params': {
      const f = jsonForm(facet, 'jsonrpc');
      for (const c of v.cases) {
        const got = jsonrpcInput(facet, f, c.method, c.params === null ? null : parseJSON(c.params));
        sameTree(got, tree(c.input), `${c.method}: input`);
        expectOk(() => f.read(f.unalias(facet[4].flatMap((s) => s[2]).find((m) => m[1] === c.method)[2]), got), v, `${c.method}: the input reads`);
      }
      break;
    }
    case 'jsonrpc_params_refused': {
      const f = jsonForm(facet, 'jsonrpc');
      for (const c of v.cases) {
        let refused = false;
        try { jsonrpcInput(facet, f, c.method, parseJSON(c.params)); } catch { refused = true; }
        check(refused, v, `${c.method} ${c.params}: refused`);
      }
      break;
    }
    case 'jsonrpc_code_core':
      for (const c of v.codes) checkEq(jsonrpcCode([0, '', '', [], [], [], null, null, {}], c.code, null), c.rpc_code, v, `code of ${c.code}`);
      break;
    case 'jsonrpc_error':
      for (const c of v.cases) {
        const got = jsonrpcError(facet, c.code, c.details, c.message, c.details_json === null ? null : parseJSON(c.details_json));
        sameTree(got, tree(c.error), `${c.code}: error object`);
      }
      break;
    case 'proto_package':
      for (const c of v.cases) checkEq(derivedPackage(c.listed, c.version), c.package, v, `package of ${c.listed} ${c.version}`);
      break;
    case 'proto_methods': {
      const got = protoMapping(facet);
      checkEq(got.package, v.package, v, 'package');
      sameTree(tree(got.methods), tree(v.methods), 'methods');
      break;
    }
    case 'proto_messages': {
      const got = protoMapping(facet);
      const byName = (xs) => [...xs].sort((a, b) => (a.name < b.name ? -1 : 1));
      sameTree(tree(byName(got.messages)), tree(byName(v.messages)), 'messages');
      sameTree(tree(byName(got.enums)), tree(byName(v.enums)), 'enums');
      break;
    }
    case 'grpc_code_core': {
      const none = [0, '', '', [], [], [], null, null, {}];
      for (const c of v.codes) {
        checkEq(grpcCode(none, c.code, null), c.grpc_code, v, `code of ${c.code}`);
        checkEq(GRPC_NUMBER[c.grpc_code], c.number, v, `number of ${c.grpc_code}`);
      }
      break;
    }
    case 'grpc_error':
      // A status name is the core code's or the sigil's, which is the code the case names.
      for (const c of v.cases) {
        checkEq(grpcCode(facet, c.code, c.details), c.grpc_code, v, `${c.code}: code`);
        checkEq(c.reason, c.code, v, `${c.code}: reason`);
      }
      break;
    case 'from_failure':
      for (const c of v.cases) {
        const got = failureStatus(facet, c.method, c.via, c.name, c.number);
        checkEq(got.code, c.code, v, `${c.method} ${c.via} ${c.name} ${c.number}: code`);
        checkEq(got.details, c.details, v, `${c.method} ${c.via} ${c.name} ${c.number}: details`);
      }
      break;
    default: check(false, v, `unknown type ${v.type}`);
  }
}

// ---------------------------------------------------------------------------

const dispatch = {
  'encoding.json': checkEncoding,
  'framing.json': checkFraming,
  'handshake.json': (v) => (v.type === 'params_table' ? checkParams(v) : checkMessage(v)),
  'calls.json': (v) => (v.type === 'unimplemented' ? checkUnimplemented(v) : checkMessage(v)),
  'credit.json': checkCredit,
  'schema.json': checkSchema,
  'status.json': checkStatus,
  'hub.json': checkHub,
  'admin.json': checkAdmin,
  'directory.json': checkDirectory,
  'files.json': checkFiles,
  'hubfacets.json': checkHubfacets,
  'views.json': checkViews,
  'assets.json': checkAssets,
  'compat.json': (v) => checkCompat(v, { check, checkEq }),
  'bridges.json': checkBridges,
};

// ---------------------------------------------------------------------------
// params (sparrow.session.messages)

const PARAM_DEFAULTS = { maxMessageSize: 1048576, maxInlineBytes: 65536, maxConcurrentCalls: 100, maxStreams: null, sharedCredit: 65536, leaseCredit: 1048576, idleTimeoutMs: 30000 };
const PARAM_MIN = { maxMessageSize: 16384, maxInlineBytes: 16384, sharedCredit: 16384, leaseCredit: 16384, maxConcurrentCalls: 1 };

function checkParams(v) {
  check(eqTJ(v.minimums, PARAM_MIN), v, 'minimums');
  for (const e of v.entries) {
    checkEq(hex(encTJ(e.params)), e.params_cbor, v, `params cbor ${e.note}`);
    const p = e.params.$map ? Object.fromEntries(e.params.$map) : e.params;
    const bad = Object.keys(PARAM_DEFAULTS).find((k) => k in p && k in PARAM_MIN && p[k] < PARAM_MIN[k]);
    if (bad) {
      checkEq(e.expected, 'goaway', v, `${e.note}: verdict`);
      checkEq(e.key, bad, v, `${e.note}: key`);
      checkEq(e.status, 3, v, `${e.note}: invalid_argument`);
      continue;
    }
    checkEq(e.expected, 'ok', v, `${e.note}: verdict`);
    const eff = {};
    for (const [k, d] of Object.entries(PARAM_DEFAULTS)) eff[k] = k in p ? p[k] : (d ?? (e.sent_in === 'Hello' ? 4 : 16));
    check(eqTJ(eff, e.effective), v, `${e.note}: effective limits ${JSON.stringify(eff)}`);
  }
}

// ---------------------------------------------------------------------------
// admin.json (sparrow.hub_admin)

// sparrow.hub_admin.interface, transcribed independently of the generator.
const ADMIN_TYPES = [
  [64, 'Config', 'struct'], [65, 'NodeConfig', 'struct'], [66, 'Link', 'union'], [67, 'Dial', 'struct'], [68, 'Snapshot', 'struct'],
  [69, 'CommitRequest', 'struct'], [70, 'ValidateRequest', 'struct'], [71, 'Problem', 'struct'], [72, 'Problems', 'alias'], [73, 'Secret', 'struct'],
  [74, 'Names', 'alias'], [75, 'Event', 'union'], [76, 'RevisionEvent', 'struct'], [77, 'RevisionState', 'enum'], [78, 'NodeEvent', 'struct'],
  [79, 'NodeState', 'enum'], [80, 'QuarantinedFacet', 'struct'], [81, 'Grant', 'struct'], [82, 'Level', 'enum'], [83, 'Slice', 'struct'],
  [84, 'Mount', 'union'], [85, 'MountKey', 'struct'], [86, 'MountLogin', 'struct'], [87, 'Hosting', 'struct'], [88, 'Protocol', 'enum'],
  [89, 'Bridge', 'struct'], [90, 'Endpoint', 'union'],
];
const ADMIN_FIELDS = { // type -> [tag, name, type, optional]
  64: [[0, 'nodes', [1, 6, 65]], [1, 'defaults', [1, 7, 6], 1], [2, 'extensions', [1, 6, 7], 1], [3, 'grants', [0, 81], 1], [4, 'slices', [1, 6, 83], 1], [5, 'host', 87, 1]],
  65: [[0, 'link', 66], [1, 'peer', 1, 1], [2, 'enabled', 1, 1], [3, 'extensions', [1, 6, 7], 1]],
  66: [[0, 'dial', 67], [1, 'credential', 6], [2, 'mount', 84], [3, 'bridge', 89]],
  67: [[0, 'url', 6], [1, 'pin', 7], [2, 'credential', 6]],
  68: [[0, 'revision', 3], [1, 'config', 64], [2, 'state', 77], [3, 'confirmInMs', 3, 1]],
  69: [[0, 'base', 3], [1, 'config', 64], [2, 'confirmWithinMs', 3]],
  70: [[0, 'base', 3], [1, 'config', 64]],
  71: [[0, 'path', [0, 6]], [1, 'message', 6]],
  73: [[0, 'name', 6], [1, 'value', 7]],
  75: [[0, 'snapshot', 68], [1, 'revision', 76], [2, 'node', 78]],
  76: [[0, 'revision', 3], [1, 'state', 77], [2, 'confirmInMs', 3, 1]],
  78: [[0, 'node', 6], [1, 'revision', 3], [2, 'state', 79], [3, 'message', 6, 1], [4, 'quarantined', [0, 80], 1], [5, 'slice', 6, 1]],
  80: [[0, 'facet', 6], [1, 'reason', 6], [2, 'implements', 7, 1]],
  81: [[0, 'principal', 6], [1, 'target', 6], [2, 'level', 82]],
  83: [[0, 'scope', [0, 6]]],
  84: [[0, 'key', 85], [1, 'login', 86]],
  85: [[0, 'url', 6], [1, 'secret', 6], [2, 'pin', 7, 1]],
  86: [[0, 'origin', 6], [1, 'source', 6], [2, 'pin', 7, 1]],
  87: [[0, 'protocols', [0, 88]], [1, 'anonymousRate', 3, 1], [2, 'trustForwarded', 1, 1]],
  89: [[0, 'protocol', 88], [1, 'at', 90], [2, 'facet', 7], [3, 'secret', 6, 1], [4, 'header', 6, 1], [5, 'pin', 7, 1]],
  90: [[0, 'url', 6], [1, 'command', 6]],
};
const ADMIN_ALIASES = { 72: [0, 71], 74: [0, 6] };
const ADMIN_ENUMS = { 77: [64, 65, 66], 79: [67, 68, 69, 70], 82: [71, 72, 73], 88: [74, 75, 76, 77, 78] };
const ADMIN_SIGILS = ['RevisionState.pending', 'RevisionState.confirmed', 'RevisionState.rolledBack',
  'NodeState.connected', 'NodeState.offline', 'NodeState.disabled', 'NodeState.removed', 'Level.view', 'Level.use', 'Level.manage',
  'Protocol.http', 'Protocol.jsonrpc', 'Protocol.grpc', 'Protocol.grpcWeb', 'Protocol.connect'];
const IDEM = 0x1;
const ADMIN_METHODS = [ // id, name, input, output, flags
  [0, 'get', 0, 68, IDEM], [1, 'validate', 70, 72, IDEM], [2, 'commit', 69, 3, 0], [3, 'confirm', 3, 0, IDEM],
  [4, 'rollback', 3, 3, 0], [5, 'setSecret', 73, 0, 0], [6, 'deleteSecret', 6, 0, IDEM], [7, 'listSecrets', 0, 74, IDEM],
  [8, 'watch', 0, [3, 75], 0x10],
];
const KIND_NAMES = ['struct', 'enum', 'union', 'alias'];

function checkAdminInterface(v, iface) {
  checkEq(iface[0], 'sparrow.hub.admin', v, 'interface name');
  checkEq(iface[1], '1.4.0', v, 'interface version');
  const types = canonicalIface(iface)[2];
  check(eqTJ(types.map((t) => [t[1], t[2], KIND_NAMES[t[0]]]), ADMIN_TYPES), v, 'types 64-90 with names and kinds');
  for (const t of types) {
    if (ADMIN_FIELDS[t[1]]) {
      const want = ADMIN_FIELDS[t[1]].map(([tag, name, ty, optional]) => [tag, name, ty, optional ? 1 : 0, {}]); // optional: flag 0x1, plain type
      check(eqTJ(t[3], want), v, `fields of type ${t[1]} ${t[2]}`);
    }
    if (t[0] === 0) checkEq(t[4], 0, v, `type ${t[1]} is not sparse`);
    if (ADMIN_ALIASES[t[1]]) check(eqTJ(t[3], ADMIN_ALIASES[t[1]]), v, `alias ${t[1]}`);
    if (ADMIN_ENUMS[t[1]]) check(eqTJ(t[3], ADMIN_ENUMS[t[1]]), v, `enum ${t[1]}`);
  }
  const sig = canonicalIface(iface)[4];
  check(eqTJ(sig, ADMIN_SIGILS.map((n, i) => [64 + i, n, 0, {}])), v, 'sigils 64-78, kind 0');
  const svcs = canonicalIface(iface)[3];
  checkEq(svcs.length, 1, v, 'one service');
  checkEq(svcs[0][0], 0, v, 'service 0');
  checkEq(svcs[0][1], 'Admin', v, 'service name');
  check(eqTJ(svcs[0][2], ADMIN_METHODS.map(([id, n, i, o, f]) => [id, n, i, o, [], f, {}])), v, 'methods 0-8 with inputs, outputs and flags');
}

// directory.json (specs: sparrow/spec/directory/interface.spar), transcribed independently of the generator.
const DIRECTORY_TYPES = [
  [64, 'DirectoryEntry', 'struct'], [65, 'DirectoryEntries', 'alias'], [66, 'Principals', 'alias'], [67, 'DirectorySearch', 'struct'], [68, 'Avatar', 'struct'],
];
const DIRECTORY_FIELDS = { // type -> [tag, name, type, optional]
  64: [[0, 'principal', 6], [1, 'name', 6], [2, 'avatar', 7, 1], [3, 'groups', [0, 6], 1]],
  67: [[0, 'text', 6], [1, 'kinds', [0, 6], 1], [2, 'limit', 3, 1]],
  68: [[0, 'mediaType', 6], [1, 'data', 7]],
};
const DIRECTORY_ALIASES = { 65: [0, 64], 66: [0, 6] };
const DIRECTORY_METHODS = [[0, 'self', 0, 64, IDEM], [1, 'lookup', 66, 65, IDEM], [2, 'search', 67, 65, IDEM], [3, 'avatar', 7, 68, IDEM]];

function checkDirectory(v) {
  check(v.type === 'interface', v, `unknown type ${v.type}`);
  checkSchema(v);
  const iface = v.input;
  checkEq(iface[0], 'sparrow.directory', v, 'interface name');
  checkEq(iface[1], '1.0.0', v, 'interface version');
  const c = canonicalIface(iface);
  check(eqTJ(c[2].map((t) => [t[1], t[2], KIND_NAMES[t[0]]]), DIRECTORY_TYPES), v, 'types 64-68 with names and kinds');
  for (const t of c[2]) {
    if (DIRECTORY_FIELDS[t[1]]) {
      const want = DIRECTORY_FIELDS[t[1]].map(([tag, name, ty, optional]) => [tag, name, ty, optional ? 1 : 0, {}]);
      check(eqTJ(t[3], want), v, `fields of type ${t[1]} ${t[2]}`);
    }
    if (t[0] === 0) checkEq(t[4], 0, v, `type ${t[1]} is not sparse`);
    if (DIRECTORY_ALIASES[t[1]]) check(eqTJ(t[3], DIRECTORY_ALIASES[t[1]]), v, `alias ${t[1]}`);
  }
  check(eqTJ(c[4], []), v, 'no sigils');
  checkEq(c[3].length, 1, v, 'one service');
  checkEq(c[3][0][0], 0, v, 'service 0');
  checkEq(c[3][0][1], 'Directory', v, 'service name');
  check(eqTJ(c[3][0][2], DIRECTORY_METHODS.map(([id, n, i, o, f]) => [id, n, i, o, [], f, {}])), v, 'methods 0-3 with inputs, outputs and flags');
}

// files.json (spec: sparrow/files/contract.spar), transcribed independently of the generator. Scalars: 0 unit,
// 1 bool, 3 uint, 6 string, 8 timestamp; [4] is a byte stream. read and watch end their output (0x10), write its input (0x8).
const FILES_TYPES = [
  [1, 64, 'FileType', [64, 65], {}],
  [0, 65, 'FileStat', [[0, 'type', 64, 0, {}], [1, 'size', 3, 0, {}], [2, 'modified', 8, 0, {}], [3, 'created', 8, 1, {}], [4, 'readonly', 1, 1, {}], [5, 'link', 1, 1, {}], [6, 'mediaType', 6, 1, {}], [7, 'revision', 6, 1, {}]], 0, {}],
  [0, 66, 'FileEntry', [[0, 'name', 6, 0, {}], [1, 'type', 64, 0, {}], [2, 'size', 3, 1, {}], [3, 'modified', 8, 1, {}], [4, 'link', 1, 1, {}]], 0, {}],
  [3, 67, 'FileEntries', [0, 66], {}],
  [1, 68, 'ChangeKind', [66, 67, 68], {}],
  [0, 69, 'FileChange', [[0, 'kind', 68, 0, {}], [1, 'path', 6, 0, {}]], 0, {}],
  [0, 70, 'StatInput', [[0, 'path', 6, 0, {}]], 0, {}],
  [0, 71, 'ListInput', [[0, 'path', 6, 0, {}]], 0, {}],
  [0, 72, 'ReadInput', [[0, 'path', 6, 0, {}], [1, 'offset', 3, 1, {}], [2, 'length', 3, 1, {}]], 0, {}],
  [0, 73, 'WriteInput', [[0, 'path', 6, 0, {}], [1, 'data', [4], 0, {}], [2, 'create', 1, 1, {}], [3, 'overwrite', 1, 1, {}], [4, 'revision', 6, 1, {}]], 0, {}],
  [0, 74, 'MakeDirectoryInput', [[0, 'path', 6, 0, {}]], 0, {}],
  [0, 75, 'DeleteInput', [[0, 'path', 6, 0, {}], [1, 'recursive', 1, 1, {}]], 0, {}],
  [0, 76, 'RenameInput', [[0, 'from', 6, 0, {}], [1, 'to', 6, 0, {}], [2, 'overwrite', 1, 1, {}]], 0, {}],
  [0, 77, 'WatchInput', [[0, 'path', 6, 0, {}], [1, 'recursive', 1, 1, {}]], 0, {}],
];
const FILES_SIGILS = [
  [64, 'FileType.file', 0, {}], [65, 'FileType.directory', 0, {}], [66, 'ChangeKind.created', 0, {}],
  [67, 'ChangeKind.changed', 0, {}], [68, 'ChangeKind.deleted', 0, {}]
];
const FILES_METHODS = [
  [0, 'stat', 70, 65, [], 0x1, {}],
  [1, 'list', 71, 67, [], 0x1, {}],
  [2, 'read', 72, [4], [], 0x11, {}],
  [3, 'write', 73, 65, [], 0x8, {}],
  [4, 'makeDirectory', 74, 0, [], 0x0, {}],
  [5, 'delete', 75, 0, [], 0x0, {}],
  [6, 'rename', 76, 0, [], 0x0, {}],
  [7, 'watch', 77, [3, 69], [], 0x10, {}]
];

function checkFiles(v) {
  check(v.type === 'interface', v, `unknown type ${v.type}`);
  checkSchema(v);
  const iface = v.input;
  checkEq(iface[0], 'sparrow.files', v, 'interface name');
  checkEq(iface[1], '1.1.0', v, 'interface version');
  const c = canonicalIface(iface);
  check(eqTJ(c[2], FILES_TYPES), v, 'types 64-77 with names, fields and flags');
  check(eqTJ(c[4], FILES_SIGILS), v, 'the sigils of FileType and ChangeKind');
  checkEq(c[3].length, 1, v, 'one service');
  check(eqTJ(c[3][0], [0, 'Files', FILES_METHODS, {}]), v, 'service 0 Files and methods 0-7 with no errors and no annotations');
}

// The problems of a document under slices (hub-admin slices), transcribed
// independently of the Go implementation, as paths joined by "/".
const SCOPE_PATTERN = /^([a-z0-9-]+(?:\.[a-z0-9-]+)*)\.\*$/;
const scopeName = (p) => {
  const m = SCOPE_PATTERN.exec(p);
  return m && m[1] !== 'sparrow' && !m[1].startsWith('sparrow.') ? m[1] : null;
};
const under = (name, base) => name === base || name.startsWith(`${base}.`);
// A node ID or facet name lies in a scope; "<link>/<name>" counts by its link.
const inScope = (scope, name) => {
  const n = name.includes('/') ? name.slice(0, name.indexOf('/')) : name;
  return scope.some((p) => scopeName(p) !== null && under(n, scopeName(p)));
};
function sliceProblems(e, hubSlices, adminHash) {
  const out = [];
  const c = e.config;
  const nodes = Object.keys(c.nodes ?? {}).sort();
  const grants = c.grants ?? [];
  const targetOk = (t) => TARGET.test(t);
  if (e.document === 'hub') {
    const slices = c.slices ?? {};
    const ids = Object.keys(slices).sort();
    ids.forEach((id, i) => {
      if (!NODE_ID.test(id)) out.push(`slices/${id}`);
      const scope = slices[id].scope;
      if (scope.length === 0) out.push(`slices/${id}/scope`);
      scope.forEach((p, j) => {
        const name = scopeName(p);
        if (name === null) return out.push(`slices/${id}/scope/${j}`);
        const clash = ids.slice(0, i).some((o) => slices[o].scope.some((q) => {
          const other = scopeName(q);
          return other !== null && (under(name, other) || under(other, name));
        }));
        if (clash) out.push(`slices/${id}/scope/${j}`);
      });
    });
    for (const n of nodes) if (ids.some((id) => inScope(slices[id].scope, n))) out.push(`nodes/${n}`);
    grants.forEach((g, i) => { if (!targetOk(g.target)) out.push(`grants/${i}/target`); });
    for (const k of Object.keys(c.defaults ?? {})) if (k === adminHash) out.push(`defaults/${k}`);
    return out;
  }
  const id = e.document.slice('slice:'.length);
  const scope = hubSlices[id].scope;
  for (const n of nodes) if (!inScope(scope, n)) out.push(`nodes/${n}`);
  grants.forEach((g, i) => { if (!targetOk(g.target) || g.target === '*' || !inScope(scope, g.target)) out.push(`grants/${i}/target`); });
  if (Object.keys(c.defaults ?? {}).length) out.push('defaults');
  if (Object.keys(c.extensions ?? {}).length) out.push('extensions');
  if (Object.keys(c.slices ?? {}).length) out.push('slices');
  return out;
}

// The problems of the node office, a mount (hub-admin document, valid_mounts),
// transcribed independently of the Go implementation, as paths joined by "/".
function mountProblems(e, secrets, sources) {
  const out = [];
  const n = e.config.nodes.office;
  const at = (...p) => out.push(['nodes', 'office', ...p].join('/'));
  const hexLen = (h) => h.length / 2;
  const sessionUrl = (u) => {
    try {
      const p = new URL(u);
      return (p.protocol === 'https:' || p.protocol === 'wss:') && p.host !== '';
    } catch { return false; }
  };
  const originOk = (o) => {
    try {
      const p = new URL(o);
      return p.protocol === 'https:' && p.host !== '' && (p.pathname === '/' || p.pathname === '') && p.search === '' && p.hash === '' && !o.includes('#') && !o.includes('?');
    } catch { return false; }
  };
  if (n.peer === true) at('peer');
  const m = n.link.mount;
  if (m.key) {
    if (!sessionUrl(m.key.url)) at('link', 'mount', 'key', 'url');
    if (m.key.pin !== undefined && hexLen(m.key.pin) !== 32) at('link', 'mount', 'key', 'pin');
    if (!(m.key.secret in secrets) || hexLen(secrets[m.key.secret]) !== 32) at('link', 'mount', 'key', 'secret');
  } else {
    if (!originOk(m.login.origin)) at('link', 'mount', 'login', 'origin');
    if (!sources.includes(m.login.source)) at('link', 'mount', 'login', 'source');
    if (m.login.pin !== undefined && hexLen(m.login.pin) !== 32) at('link', 'mount', 'login', 'pin');
  }
  return out;
}

// hubfacets.json (specs: sparrow/spec/hub_facets), transcribed independently of the generator.
// The type ids of the scalar types: 3 uint, 7 bytes, 0 unit.
const HUB_FACETS = {
  'sparrow.interfaces': {
    version: '1.0.0',
    types: [],
    service: [0, 'Interfaces', [[0, 'get', 7, 7, [], IDEM, {}]], {}],
  },
  'sparrow.nodes': {
    version: '1.0.0',
    // 64 NodeStatus: struct, one field 0 offline, list of uint; watch has flag 0x10 (output end) only.
    types: [[0, 64, 'NodeStatus', [[0, 'offline', [0, 3], 0, {}]], 0, {}]],
    service: [0, 'Nodes', [[0, 'watch', 0, [3, 64], [], 0x10, {}]], {}],
  },
  // sparrow.views 3.6 (spec/sparrow/views/contract.spar): 79 types, 64 View to 142 Argument. Scalars: 0 unit, 1 bool,
  // 2 int, 3 uint, 6 string, 7 bytes, 10 dynamic. The enums' values are the sigils 64 to 138, named Enum.value.
  'sparrow.views': {
    version: '3.6.0',
    types: [
      [0, 64, 'View', [[0, 'title', 6, 1, {}], [1, 'summary', 6, 1, {}], [2, 'icon', 6, 1, {}], [3, 'input', 3, 1, {}], [4, 'state', [0, 65], 1, {}], [5, 'actions', [0, 66], 1, {}], [6, 'body', [0, 66], 0, {}], [7, 'width', 98, 1, {}], [8, 'fill', 1, 1, {}], [9, 'rest', 6, 1, {}], [10, 'reads', [0, 140], 1, {}]], 0, {}],
      [0, 65, 'State', [[0, 'name', 6, 0, {}], [1, 'type', 3, 0, {}], [2, 'many', 1, 1, {}], [3, 'initial', 75, 1, {}]], 0, {}],
      [2, 66, 'Element', [[0, 'text', 70, 0, {}], [1, 'show', 79, 0, {}], [2, 'form', 84, 0, {}], [3, 'action', 83, 0, {}], [4, 'link', 89, 0, {}], [5, 'section', 91, 0, {}], [6, 'collection', 111, 0, {}], [7, 'record', 116, 0, {}], [8, 'content', 118, 0, {}], [9, 'metric', 119, 0, {}], [10, 'notice', 121, 0, {}], [11, 'tabs', 93, 0, {}], [12, 'embed', 92, 0, {}], [13, 'stack', 99, 0, {}], [14, 'grid', 100, 0, {}], [15, 'card', 101, 0, {}], [16, 'split', 102, 0, {}], [17, 'divider', 104, 0, {}], [18, 'input', 105, 0, {}], [19, 'media', 106, 0, {}], [20, 'icon', 108, 0, {}], [21, 'menu', 109, 0, {}]], {}],
      [2, 67, 'Condition', [[0, 'holds', 75, 0, {}], [1, 'compare', 68, 0, {}], [2, 'not', 67, 0, {}], [3, 'all', [0, 67], 0, {}], [4, 'any', [0, 67], 0, {}]], {}],
      [0, 68, 'Comparison', [[0, 'source', 75, 0, {}], [1, 'op', 69, 1, {}], [2, 'value', 77, 0, {}]], 0, {}],
      [1, 69, 'CompareOp', [64, 65, 66], {}],
      [0, 70, 'Text', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'text', 6, 0, {}], [3, 'role', 71, 1, {}], [4, 'parts', [0, 75], 1, {}]], 0, {}],
      [1, 71, 'TextRole', [67, 68, 69, 70, 71], {}],
      [0, 72, 'Call', [[0, 'method', 3, 0, {}], [1, 'set', [0, 73], 1, {}]], 0, {}],
      [0, 73, 'Assign', [[0, 'to', 74, 0, {}], [1, 'from', 75, 0, {}]], 0, {}],
      [3, 74, 'Path', [0, 3], {}],
      [2, 75, 'Source', [[0, 'item', 74, 0, {}], [1, 'input', 74, 0, {}], [2, 'value', 77, 0, {}], [3, 'state', 76, 0, {}], [4, 'read', 76, 0, {}], [5, 'compute', 141, 0, {}]], {}],
      [0, 76, 'StateRef', [[0, 'name', 6, 0, {}], [1, 'path', 74, 1, {}]], 0, {}],
      [2, 77, 'Literal', [[0, 'bool', 1, 0, {}], [1, 'int', 2, 0, {}], [2, 'text', 6, 0, {}]], {}],
      [0, 78, 'Write', [[0, 'state', 6, 0, {}], [1, 'from', 75, 1, {}]], 0, {}],
      [0, 79, 'Show', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'call', 72, 1, {}], [3, 'from', 75, 1, {}], [4, 'display', 80, 1, {}]], 0, {}],
      [0, 80, 'Display', [[0, 'path', 74, 1, {}], [1, 'fields', [0, 74], 1, {}], [2, 'latest', 1, 1, {}], [3, 'each', [0, 66], 1, {}], [4, 'key', 74, 1, {}], [5, 'remove', 74, 1, {}], [6, 'template', 1, 1, {}]], 0, {}],
      [1, 81, 'Emphasis', [72, 73, 74, 75], {}],
      [1, 82, 'Present', [76, 77, 78, 79], {}],
      [0, 83, 'Action', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'call', 72, 1, {}], [3, 'label', 6, 1, {}], [4, 'icon', 6, 1, {}], [5, 'emphasis', 81, 1, {}], [6, 'menu', 1, 1, {}], [7, 'enabled', 67, 1, {}], [8, 'confirm', 6, 1, {}], [9, 'result', 80, 1, {}], [10, 'then', 89, 1, {}], [11, 'write', [0, 78], 1, {}], [12, 'undo', 72, 1, {}], [13, 'refresh', [0, 6], 1, {}], [14, 'failure', [0, 78], 1, {}]], 0, {}],
      [0, 84, 'Form', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'call', 72, 0, {}], [3, 'label', 6, 1, {}], [4, 'icon', 6, 1, {}], [5, 'emphasis', 81, 1, {}], [6, 'menu', 1, 1, {}], [7, 'enabled', 67, 1, {}], [8, 'confirm', 6, 1, {}], [9, 'result', 80, 1, {}], [10, 'then', 89, 1, {}], [11, 'write', [0, 78], 1, {}], [12, 'fields', [0, 86], 1, {}], [13, 'load', 72, 1, {}], [14, 'initial', [0, 73], 1, {}], [15, 'present', 82, 1, {}], [16, 'steps', [0, 85], 1, {}], [17, 'summary', 6, 1, {}], [18, 'submit', 6, 1, {}], [19, 'refresh', [0, 6], 1, {}], [20, 'failure', [0, 78], 1, {}]], 0, {}],
      [0, 85, 'Step', [[0, 'title', 6, 1, {}], [1, 'summary', 6, 1, {}], [2, 'fields', [0, 86], 0, {}]], 0, {}],
      [0, 86, 'FormField', [[0, 'path', 74, 0, {}], [1, 'label', 6, 1, {}], [2, 'help', 6, 1, {}], [3, 'control', 88, 1, {}], [4, 'options', 111, 1, {}], [5, 'choices', [0, 87], 1, {}], [6, 'state', 6, 1, {}], [7, 'placeholder', 6, 1, {}], [8, 'when', 67, 1, {}], [9, 'parameters', 138, 1, {}]], 0, {}],
      [0, 87, 'Choice', [[0, 'value', 77, 0, {}], [1, 'label', 6, 1, {}], [2, 'icon', 6, 1, {}]], 0, {}],
      [1, 88, 'Control', [80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93], {}],
      [0, 89, 'ViewLink', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'view', 6, 1, {}], [3, 'label', 6, 1, {}], [4, 'icon', 6, 1, {}], [5, 'input', 90, 1, {}], [6, 'facet', 75, 1, {}], [7, 'emphasis', 81, 1, {}], [8, 'menu', 1, 1, {}], [9, 'present', 82, 1, {}], [10, 'url', 75, 1, {}], [11, 'parts', [0, 75], 1, {}]], 0, {}],
      [0, 90, 'ViewInput', [[0, 'type', 3, 1, {}], [1, 'set', [0, 73], 0, {}]], 0, {}],
      [0, 91, 'Section', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'title', 6, 1, {}], [3, 'summary', 6, 1, {}], [4, 'icon', 6, 1, {}], [5, 'collapsed', 1, 1, {}], [6, 'actions', [0, 66], 1, {}], [7, 'emphasis', 81, 1, {}], [8, 'body', [0, 66], 0, {}]], 0, {}],
      [0, 92, 'Embed', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'web', 6, 0, {}], [3, 'height', 3, 1, {}], [4, 'fallback', [0, 66], 1, {}]], 0, {}],
      [0, 93, 'Tabs', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'tabs', [0, 91], 0, {}], [3, 'state', 6, 1, {}]], 0, {}],
      [1, 94, 'Axis', [94, 95], {}],
      [1, 95, 'Align', [96, 97, 98, 99], {}],
      [1, 96, 'Justify', [100, 101, 102, 103], {}],
      [1, 97, 'Density', [104, 105, 106], {}],
      [1, 98, 'Width', [107, 108, 109], {}],
      [0, 99, 'Stack', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'axis', 94, 1, {}], [3, 'wrap', 1, 1, {}], [4, 'align', 95, 1, {}], [5, 'justify', 96, 1, {}], [6, 'density', 97, 1, {}], [7, 'body', [0, 66], 0, {}], [8, 'enhancements', [0, 139], 1, {}], [9, 'capability', 6, 1, {}], [10, 'arguments', [0, 142], 1, {}]], 0, {}],
      [0, 100, 'Grid', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'columns', 3, 1, {}], [3, 'tile', 98, 1, {}], [4, 'density', 97, 1, {}], [5, 'body', [0, 66], 0, {}]], 0, {}],
      [0, 101, 'Card', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'title', 6, 1, {}], [3, 'summary', 6, 1, {}], [4, 'icon', 6, 1, {}], [5, 'actions', [0, 66], 1, {}], [6, 'emphasis', 81, 1, {}], [7, 'open', 89, 1, {}], [8, 'body', [0, 66], 0, {}]], 0, {}],
      [0, 102, 'Split', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'panes', [0, 103], 0, {}]], 0, {}],
      [0, 103, 'Pane', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'title', 6, 1, {}], [3, 'width', 98, 1, {}], [4, 'body', [0, 66], 0, {}]], 0, {}],
      [0, 104, 'Divider', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'label', 6, 1, {}]], 0, {}],
      [0, 105, 'Input', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'state', 6, 0, {}], [3, 'label', 6, 1, {}], [4, 'help', 6, 1, {}], [5, 'control', 88, 1, {}], [6, 'options', 111, 1, {}], [7, 'choices', [0, 87], 1, {}], [8, 'placeholder', 6, 1, {}], [9, 'min', 77, 1, {}], [10, 'max', 77, 1, {}], [11, 'step', 77, 1, {}]], 0, {}],
      [0, 106, 'Media', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'url', 75, 0, {}], [3, 'mediaType', 6, 1, {}], [4, 'alt', 6, 1, {}], [5, 'size', 107, 1, {}]], 0, {}],
      [1, 107, 'MediaSize', [110, 111, 112, 113, 114, 115], {}],
      [0, 108, 'Icon', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'name', 6, 0, {}], [3, 'tone', 120, 1, {}], [4, 'label', 6, 1, {}]], 0, {}],
      [0, 109, 'Menu', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'label', 6, 0, {}], [3, 'icon', 6, 1, {}], [4, 'emphasis', 81, 1, {}], [5, 'items', [0, 66], 0, {}]], 0, {}],
      [1, 110, 'Layout', [116, 117, 118, 119, 120, 121, 122], {}],
      [0, 111, 'Collection', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'call', 72, 1, {}], [3, 'path', 74, 1, {}], [4, 'key', 74, 1, {}], [5, 'remove', 74, 1, {}], [6, 'item', 114, 1, {}], [7, 'columns', [0, 74], 1, {}], [8, 'layout', 110, 1, {}], [9, 'parent', 74, 1, {}], [10, 'group', 74, 1, {}], [11, 'open', 89, 1, {}], [12, 'actions', [0, 66], 1, {}], [13, 'commands', [0, 66], 1, {}], [14, 'bulk', [0, 66], 1, {}], [15, 'groupActions', [0, 66], 1, {}], [16, 'add', 84, 1, {}], [17, 'query', 74, 1, {}], [18, 'filters', [0, 86], 1, {}], [19, 'page', 115, 1, {}], [20, 'empty', 6, 1, {}], [21, 'select', 112, 1, {}], [22, 'each', [0, 66], 1, {}], [23, 'sort', [0, 113], 1, {}], [24, 'search', 1, 1, {}], [25, 'density', 97, 1, {}], [26, 'follow', 137, 1, {}], [27, 'from', 75, 1, {}]], 0, {}],
      [0, 112, 'Selection', [[0, 'state', 6, 0, {}], [1, 'many', 1, 1, {}]], 0, {}],
      [0, 113, 'Sort', [[0, 'path', 74, 0, {}], [1, 'label', 6, 1, {}], [2, 'descending', 1, 1, {}]], 0, {}],
      [0, 114, 'Item', [[0, 'title', 74, 1, {}], [1, 'subtitle', 74, 1, {}], [2, 'summary', 74, 1, {}], [3, 'status', 74, 1, {}], [4, 'time', 74, 1, {}], [5, 'person', 74, 1, {}], [6, 'image', 74, 1, {}], [7, 'badges', [0, 74], 1, {}]], 0, {}],
      [0, 115, 'Paging', [[0, 'token', 74, 0, {}], [1, 'next', 74, 0, {}]], 0, {}],
      [0, 116, 'Record', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'call', 72, 1, {}], [3, 'path', 74, 1, {}], [4, 'item', 114, 1, {}], [5, 'groups', [0, 117], 1, {}], [6, 'actions', [0, 66], 1, {}], [7, 'from', 75, 1, {}]], 0, {}],
      [0, 117, 'FieldGroup', [[0, 'title', 6, 1, {}], [1, 'fields', [0, 74], 0, {}], [2, 'columns', 3, 1, {}]], 0, {}],
      [0, 118, 'Content', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'call', 72, 1, {}], [3, 'path', 74, 1, {}], [4, 'mediaType', 6, 1, {}], [5, 'actions', [0, 66], 1, {}], [6, 'from', 75, 1, {}]], 0, {}],
      [0, 119, 'Metric', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'call', 72, 1, {}], [3, 'path', 74, 1, {}], [4, 'label', 6, 1, {}], [5, 'of', 74, 1, {}], [6, 'from', 75, 1, {}]], 0, {}],
      [1, 120, 'Tone', [123, 124, 125, 126, 127], {}],
      [0, 121, 'Notice', [[0, 'id', 6, 1, {}], [1, 'when', 67, 1, {}], [2, 'tone', 120, 0, {}], [3, 'title', 6, 1, {}], [4, 'text', 6, 0, {}], [5, 'actions', [0, 66], 1, {}]], 0, {}],
      [2, 122, 'ViewUpdate', [[0, 'view', 64, 0, {}], [1, 'patch', [0, 123], 0, {}]], {}],
      [2, 123, 'Patch', [[0, 'insert', 124, 0, {}], [1, 'replace', 66, 0, {}], [2, 'remove', 6, 0, {}], [3, 'set', 125, 0, {}]], {}],
      [0, 124, 'Insert', [[0, 'into', 6, 1, {}], [1, 'before', 6, 1, {}], [2, 'elements', [0, 66], 0, {}]], 0, {}],
      [0, 125, 'SetState', [[0, 'name', 6, 0, {}], [1, 'value', 10, 1, {}]], 0, {}],
      [0, 126, 'OpenView', [[0, 'facet', 6, 1, {}], [1, 'view', 6, 1, {}], [2, 'input', 10, 1, {}]], 0, {}],
      [0, 127, 'OpenNavigation', [[0, 'facet', 6, 1, {}]], 0, {}],
      [0, 128, 'Navigation', [[0, 'nodes', [0, 129], 0, {}]], 0, {}],
      [0, 129, 'NavNode', [[0, 'id', 6, 0, {}], [1, 'facet', 6, 1, {}], [2, 'kind', 130, 0, {}], [3, 'title', 6, 1, {}], [4, 'icon', 6, 1, {}], [5, 'summary', 6, 1, {}], [6, 'in', 133, 1, {}], [7, 'for', 134, 1, {}], [8, 'purpose', 131, 1, {}], [9, 'group', 6, 1, {}], [10, 'order', 2, 1, {}], [11, 'open', 89, 1, {}], [12, 'collection', 111, 1, {}], [13, 'badge', 135, 1, {}], [14, 'keywords', [0, 6], 1, {}], [15, 'opens', 132, 1, {}], [16, 'files', [0, 136], 1, {}], [17, 'destination', 6, 1, {}], [18, 'entries', 6, 1, {}]], 0, {}],
      [1, 130, 'NodeKind', [128, 129, 130, 131], {}],
      [1, 131, 'Purpose', [132, 133, 134, 135], {}],
      [1, 132, 'OpenMode', [136, 137, 138], {}],
      [0, 133, 'NodeRef', [[0, 'node', 6, 0, {}], [1, 'facet', 6, 1, {}]], 0, {}],
      [0, 134, 'ThingKind', [[0, 'kind', 6, 0, {}], [1, 'facet', 6, 1, {}]], 0, {}],
      [0, 135, 'Badge', [[0, 'call', 72, 0, {}], [1, 'path', 74, 1, {}]], 0, {}],
      [0, 136, 'FileRoot', [[0, 'facet', 75, 1, {}], [1, 'path', 75, 1, {}], [2, 'label', 6, 1, {}]], 0, {}],
      [0, 137, 'Follow', [[0, 'after', 74, 0, {}], [1, 'done', 74, 1, {}], [2, 'total', 74, 1, {}], [3, 'note', 74, 1, {}]], 0, {}],
      [0, 138, 'Parameters', [[0, 'facet', 74, 0, {}], [1, 'method', 3, 0, {}], [2, 'input', 74, 0, {}], [3, 'variants', 6, 1, {}]], 0, {}],
      [0, 139, 'Enhancement', [[0, 'requires', [0, 6], 0, {}], [1, 'body', [0, 66], 0, {}]], 0, {}],
      [0, 140, 'Read', [[0, 'name', 6, 0, {}], [1, 'call', 72, 0, {}]], 0, {}],
      [0, 141, 'Expression', [[0, 'op', 6, 0, {}], [1, 'args', [0, 75], 0, {}]], 0, {}],
      [0, 142, 'Argument', [[0, 'name', 6, 0, {}], [1, 'source', 75, 0, {}]], 0, {}],
    ],
    sigils: [
      [64, 'CompareOp.equals', 0, {}], [65, 'CompareOp.less', 0, {}], [66, 'CompareOp.greater', 0, {}], [67, 'TextRole.heading', 0, {}], [68, 'TextRole.subheading', 0, {}], [69, 'TextRole.body', 0, {}],
      [70, 'TextRole.caption', 0, {}], [71, 'TextRole.quote', 0, {}], [72, 'Emphasis.primary', 0, {}], [73, 'Emphasis.secondary', 0, {}], [74, 'Emphasis.quiet', 0, {}], [75, 'Emphasis.danger', 0, {}],
      [76, 'Present.page', 0, {}], [77, 'Present.inline', 0, {}], [78, 'Present.dialog', 0, {}], [79, 'Present.sheet', 0, {}], [80, 'Control.text', 0, {}], [81, 'Control.multiline', 0, {}],
      [82, 'Control.markdown', 0, {}], [83, 'Control.code', 0, {}], [84, 'Control.secret', 0, {}], [85, 'Control.choice', 0, {}], [86, 'Control.toggle', 0, {}], [87, 'Control.number', 0, {}],
      [88, 'Control.date', 0, {}], [89, 'Control.time', 0, {}], [90, 'Control.dateTime', 0, {}], [91, 'Control.file', 0, {}], [92, 'Control.hex', 0, {}], [93, 'Control.slider', 0, {}],
      [94, 'Axis.vertical', 0, {}], [95, 'Axis.horizontal', 0, {}], [96, 'Align.start', 0, {}], [97, 'Align.center', 0, {}], [98, 'Align.end', 0, {}], [99, 'Align.stretch', 0, {}],
      [100, 'Justify.start', 0, {}], [101, 'Justify.center', 0, {}], [102, 'Justify.end', 0, {}], [103, 'Justify.between', 0, {}], [104, 'Density.compact', 0, {}], [105, 'Density.regular', 0, {}],
      [106, 'Density.spacious', 0, {}], [107, 'Width.narrow', 0, {}], [108, 'Width.medium', 0, {}], [109, 'Width.wide', 0, {}], [110, 'MediaSize.icon', 0, {}], [111, 'MediaSize.avatar', 0, {}],
      [112, 'MediaSize.small', 0, {}], [113, 'MediaSize.medium', 0, {}], [114, 'MediaSize.large', 0, {}], [115, 'MediaSize.banner', 0, {}], [116, 'Layout.list', 0, {}], [117, 'Layout.table', 0, {}],
      [118, 'Layout.grid', 0, {}], [119, 'Layout.tree', 0, {}], [120, 'Layout.timeline', 0, {}], [121, 'Layout.board', 0, {}], [122, 'Layout.log', 0, {}], [123, 'Tone.neutral', 0, {}],
      [124, 'Tone.info', 0, {}], [125, 'Tone.positive', 0, {}], [126, 'Tone.caution', 0, {}], [127, 'Tone.critical', 0, {}], [128, 'NodeKind.page', 0, {}], [129, 'NodeKind.area', 0, {}],
      [130, 'NodeKind.collection', 0, {}], [131, 'NodeKind.set', 0, {}], [132, 'Purpose.home', 0, {}], [133, 'Purpose.browse', 0, {}], [134, 'Purpose.operate', 0, {}], [135, 'Purpose.configure', 0, {}],
      [136, 'OpenMode.tab', 0, {}], [137, 'OpenMode.keep', 0, {}], [138, 'OpenMode.split', 0, {}]
    ],
    // open takes an OpenView and returns a stream of ViewUpdate, navigation an OpenNavigation and a stream of
    // Navigation; the flags of both are 0x10 (output end) only.
    service: [0, 'Views', [
      [0, 'open', 126, [3, 122], [], 0x10, {}],
      [1, 'navigation', 127, [3, 128], [], 0x10, {}]
    ], {}],
  },
};

function checkHubfacets(v) {
  checkSchema(v);
  const iface = v.type === 'interface' ? v.input : byName.get(v.interface).input;
  const name = iface[0];
  const want = HUB_FACETS[name];
  check(want !== undefined, v, `a known hub facet ${name}`);
  checkEq(iface[1], want.version, v, 'interface version');
  const c = canonicalIface(iface);
  check(eqTJ(c[2], want.types), v, 'types');
  check(eqTJ(c[4], want.sigils ?? []), v, want.sigils ? 'the sigils of its enums' : 'no sigils');
  checkEq(c[3].length, 1, v, 'one service');
  check(eqTJ(c[3][0], want.service), v, `service 0 ${want.service[1]} and its methods, with no errors and no annotations`);
  if (v.type === 'facet') {
    check(conforms(v.input, iface) === null, v, 'the facet conforms to the interface');
    checkEq(v.input[P.implements].$bytes, byName.get(v.interface).hash, v, 'implements = interface hash');
    checkEq(v.input[P.name], name, v, 'facet name');
    checkEq(v.input[P.version], want.version, v, 'facet version');
  }
  if (v.name === 'hubfacets/nodes/interface') checkNodesConstant(v);
}

// views.json (spec/sparrow/views). The derived views are tested as values: the verifier checks that each
// facet is valid, that its view is a View in canonical encoding and that its JSON form is the view's, and
// leaves the derivation to the implementations. The descriptions it does check, by its own reading of the rules.
const viewTypes = () => {
  const i = canonicalIface(byName.get('views/interface').input);
  const types = new Map(i[2].map((t) => [t[1], t]));
  types.sigils = new Map(i[4].map((g) => [g[0], g[1]])); // an enum's values are named by their sigils
  return types;
};

function checkViews(v) {
  const types = viewTypes();
  const asView = (x) => { checkValue(types, 64, x); return true; };
  switch (v.type) {
    case 'interface':
    case 'facet':
      checkHubfacets(v);
      break;
    case 'derived_view':
      expectOk(() => validateFacet(v.facet), v, 'JS facet validation');
      roundTrip(v, v.view, v.view_cbor);
      checkCanonical(v, v.view_cbor, 'view');
      expectOk(() => asView(v.view), v, 'a View');
      check(eqTJ(viewJSON(types, 64, v.view), v.view_json), v, `JSON form ${JSON.stringify(viewJSON(types, 64, v.view))}`);
      check(baselinesGiven(types, v.view), v, 'every stack with enhancements has a portable baseline');
      check(['use', 'manage'].includes(v.caller_level), v, 'caller level');
      checkEq(typeof v.view_name, 'string', v, 'view name');
      check(v.thing_views.every((n, i) => /^[a-z0-9]+(-[a-z0-9]+)*$/.test(n) && (i === 0 || v.thing_views[i - 1] < n)), v, 'the names of the things\' views, in ascending order');
      check(v.view_name === '' || v.thing_views.includes(v.view_name), v, 'a thing view is one of those the facet has');
      break;
    case 'no_derived_view':
      check(['use', 'manage'].includes(v.caller_level), v, 'caller level');
      for (const c of v.cases) {
        expectOk(() => validateFacet(c.facet), v, 'JS facet validation');
        check(c.view_names.length > 0, v, 'names');
      }
      break;
    case 'role_table':
      for (const e of v.entries) {
        const got = rolesOf(e.fields.map((f) => [f.name, f.type, f.annotation]));
        check(eqTJ(got, e.roles), v, `${e.note}: ${JSON.stringify(got)}`);
      }
      break;
    case 'effect_table':
      for (const e of v.entries) {
        const a = e.annotation_cbor === null ? null : decodeTJ(unhex(e.annotation_cbor));
        checkEq(effectOf(e.name, a), e.effect, v, `${e.name} (${JSON.stringify(a)})`);
      }
      break;
    case 'meaning_table':
      for (const e of v.entries) {
        const a = decodeTJ(unhex(e.annotation_cbor));
        const want = typeof a === 'string' && (e.key !== 'sparrow.tone' || TONES.includes(a)) ? a : null;
        checkEq(want, e.value, v, `${e.note}`);
      }
      break;
    case 'name_in_words':
      for (const e of v.entries) checkEq(inWords(e.name), e.words, v, `${e.name} in words`);
      break;
    case 'title_table':
      for (const e of v.entries) {
        const t = e.annotation_cbor === null ? null : decodeTJ(unhex(e.annotation_cbor));
        checkEq(typeof t === 'string' ? t : inWords(e.name), e.title, v, `${e.name} (${e.note}) title`);
      }
      break;
    case 'constraints_table':
      for (const e of v.entries) check(eqTJ(constraintsOf(decodeTJ(unhex(e.annotation_cbor))), e.constraints), v, `${e.note}`);
      break;
    case 'ref_table':
      for (const e of v.entries) check(eqTJ(refsOf(decodeTJ(unhex(e.annotation_cbor))), e.refs), v, `${e.note}`);
      break;
    case 'examples_table':
      for (const e of v.entries) check(eqTJ(examplesOf(decodeTJ(unhex(e.annotation_cbor))), e.examples), v, `${e.note}`);
      break;
    case 'keyed_stream':
      checkKeyedStream(v, types);
      break;
    case 'view_patch': {
      for (const [x, raw, what] of [[v.old, v.old_cbor, 'old'], [v.new, v.new_cbor, 'new']]) {
        roundTrip(v, x, raw);
        checkCanonical(v, raw, what);
        expectOk(() => asView(x), v, `the ${what} view`);
        check(baselinesGiven(types, x), v, `every stack with enhancements in the ${what} view has a portable baseline`);
      }
      const [before, after] = [viewJSON(types, 64, v.old), viewJSON(types, 64, v.new)];
      if (v.update === null) {
        check(eqTJ(before, after) && v.update_cbor === null && v.update_json === null, v, 'nothing is sent for an equal view');
        break;
      }
      roundTrip(v, v.update, v.update_cbor);
      checkCanonical(v, v.update_cbor, 'update');
      expectOk(() => checkValue(types, 122, v.update), v, 'a ViewUpdate');
      check(eqTJ(viewJSON(types, 122, v.update), v.update_json), v, 'JSON form of the update');
      check(eqTJ(applyUpdate(before, v.update_json), after), v, 'the update applied to the old view is the new one');
      break;
    }
    case 'navigation':
      for (const f of v.facets) expectOk(() => validateFacet(f), v, 'JS facet validation');
      check(['use', 'manage'].includes(v.caller_level), v, 'caller level');
      roundTrip(v, v.navigation, v.navigation_cbor);
      checkCanonical(v, v.navigation_cbor, 'navigation');
      expectOk(() => checkValue(types, 128, v.navigation), v, 'a Navigation');
      check(eqTJ(viewJSON(types, 128, v.navigation), v.navigation_json), v, 'JSON form of the navigation');
      break;
    case 'authored_views':
      for (const e of v.entries) {
        const a = decodeTJ(unhex(e.annotation_cbor));
        const named = isPlainMap(a) && Object.entries(a).every(([n, x]) => /^([a-z0-9-]+(\.[a-z0-9-]+)*)?$/.test(n) && (() => { try { return asView(x); } catch { return false; } })());
        check(eqTJ(named ? Object.keys(a).sort() : [], e.names), v, `${e.note}`);
      }
      break;
    default: check(false, v, `unknown type ${v.type}`);
  }
}

/** Visits each value of a struct, union or alias type in x, through lists and optionals, by the type map of an interface, x first; visit returns false to skip what a value holds. */
function walkTyped(types, ref, x, visit) {
  if (x == null) return;
  if (Array.isArray(ref)) { if (ref[0] === 0) x.forEach((e) => walkTyped(types, ref[1], e, visit)); else if (ref[0] === 2) walkTyped(types, ref[1], x, visit); return; }
  const t = types.get(ref);
  if (!t || t[0] === 1 || visit(ref, x) === false) return;
  if (t[0] === 3) walkTyped(types, t[3], x, visit);
  else if (t[0] === 2) walkTyped(types, t[3].find((m) => m[0] === x[0])[2], x[1], visit);
  else for (const f of t[3]) walkTyped(types, f[2], x[f[0]], visit);
}

// sparrow.views.model.enhancements: the core elements by variant name; a capability is any variant's name.
const CORE_ELEMENTS = new Set(['text', 'show', 'input', 'action', 'form', 'link', 'stack']);

/**
 * sparrow.views.model.enhancements.baseline_given, which served views keep (serving served_enhancements): every
 * stack in the view (66 Element, 99 Stack, 139 Enhancement) with enhancements has a portable baseline, and each
 * enhancement a body that isn't empty and requires that are Element variants' names.
 */
function baselinesGiven(types, view) {
  const variants = new Map(types.get(66)[3].map((m) => [m[0], m[1]]));
  const portable = (body) => {
    let core = true;
    const visit = (ref, x) => {
      if (ref === 66 && !CORE_ELEMENTS.has(variants.get(x[0]))) core = false;
      if (ref !== 99) return core;
      if (x[7].length === 0) core = false; // a nested stack's baseline is nonempty too
      walkTyped(types, [0, 66], x[7], visit); // a stack's body, not its enhancements
      return false;
    };
    walkTyped(types, [0, 66], body, visit);
    return body.length > 0 && core;
  };
  const capabilities = new Set(variants.values());
  let ok = true;
  walkTyped(types, 64, view, (ref, x) => {
    const e = ref === 99 ? x[8] ?? [] : [];
    if (e.length > 0 && !(portable(x[7]) && e.every((b) => b[1].length > 0 && b[0].every((n) => capabilities.has(n))))) ok = false;
  });
  return ok;
}

/** A ViewUpdate applied to a view, both in JSON form (spec/sparrow/views/serving view_patch): the whole view, or the patches to the top-level body by element id, in order. */
function applyUpdate(view, u) {
  if (u.view) return u.view;
  const body = [...view.body];
  const at = (id) => body.findIndex((e) => Object.values(e)[0].id === id);
  for (const p of u.patch) {
    if ('remove' in p) body.splice(at(p.remove), 1);
    else if (p.replace) body[at(Object.values(p.replace)[0].id)] = p.replace;
    else if (p.insert) body.splice(p.insert.before === undefined ? body.length : at(p.insert.before), 0, ...p.insert.elements);
  }
  return { ...view, body };
}

/**
 * keyed_stream (spec/sparrow/views/rendering watched): the display is a Display, and the stream replayed
 * through it, by this verifier's own reading of the rules, keeps the entries the vector gives after each item.
 */
function checkKeyedStream(v, types) {
  expectOk(() => validateFacet(v.facet), v, 'JS facet validation');
  roundTrip(v, v.display, v.display_cbor);
  checkCanonical(v, v.display_cbor, 'display');
  expectOk(() => checkValue(types, 80, v.display), v, 'a Display');
  check(eqTJ(viewJSON(types, 80, v.display), v.display_json), v, 'JSON form of the display');
  const own = new Map(v.facet[3].map((t) => [t[1], t]));
  const method = v.facet[4].flatMap((svc) => svc[2]).find((m) => m[0] === v.method);
  check(method && method[3][0] === 3, v, 'the method answers a stream');
  // The part of a JSON value a path of tags reaches, through aliases and optionals; undefined where it is absent.
  const read = (ref, x, path) => {
    for (const tag of path) {
      while (!Array.isArray(ref) && own.get(ref)?.[0] === 3) ref = own.get(ref)[3];
      while (Array.isArray(ref) && ref[0] === 2) ref = ref[1];
      const m = own.get(ref)?.[3].find((f) => f[0] === tag);
      if (!m || x === null || typeof x !== 'object' || !(m[1] in x)) return undefined;
      [ref, x] = [m[2], x[m[1]]];
    }
    return x ?? undefined;
  };
  const d = v.display_json;
  const kept = new Map();
  v.items.forEach((x, i) => {
    const gone = d.remove && read(method[3][1], x, d.remove);
    const key = d.key && read(method[3][1], x, d.key);
    if (gone !== undefined) kept.delete(JSON.stringify(gone));
    else if (key !== undefined) {
      if (d.latest) kept.clear();
      kept.set(JSON.stringify(key), i);
    }
    check(eqTJ([...kept].map(([k, n]) => [JSON.parse(k), n]), v.entries[i]), v, `entries after item ${i}: ${JSON.stringify([...kept])}`);
  });
  checkEq(v.entries.length, v.items.length, v, 'entries after each item');
}

// ---------------------------------------------------------------------------
// assets.json (spec/sparrow/assets, spec/sparrow/views/serving view_assets)

const ASSET_KIND = /^[a-z0-9-]+(\.[a-z0-9-]+)*$/;
const VIEW_NAME = /^([a-z0-9-]+(\.[a-z0-9-]+)*)?$/;
const assetUrl = (hash) => `/sparrow/assets/${Buffer.from(hash).toString('base64url')}`;
const isHashBytes = (h) => h instanceof Uint8Array && h.length === 33 && h[0] === 1;

/** A field of a decoded CBOR map, however the decoder represents it. */
const field = (m, k) => (m instanceof Map ? m.get(k) : m?.[k]);

/** A CBOR map with text keys, however the decoder represents it. */
function textKeyedMap(m) {
  if (m instanceof Map) return [...m.keys()].every((k) => typeof k === 'string');
  return m !== null && typeof m === 'object' && !Array.isArray(m) && !(m instanceof Uint8Array);
}

/** The entries of a manifest, or null when the bytes are not a valid manifest: at most 1 MiB, in Core
 * Deterministic Encoding, and every entry with the keys the asset_manifest format requires, with its types. */
function manifestEntries(b) {
  if (b.length > 2 ** 20) return null;
  let m;
  try { m = decodeCDE(b); } catch { return null; }
  const entries = field(m, 'assets');
  const ok = Array.isArray(entries) && entries.every((e) => textKeyedMap(e)
    && isHashBytes(field(e, 'hash'))
    && typeof field(e, 'kind') === 'string' && ASSET_KIND.test(field(e, 'kind'))
    && typeof field(e, 'mediaType') === 'string'
    && Number.isInteger(field(e, 'size')) && field(e, 'size') >= 0
    && (field(e, 'name') === undefined || typeof field(e, 'name') === 'string')
    && (field(e, 'meta') === undefined || textKeyedMap(field(e, 'meta'))));
  return ok ? entries : null;
}

/** The view assets a client uses: the first usable sparrow.view entry of each name. */
function usedViews(entries) {
  const used = new Map();
  for (const e of entries) {
    const name = field(e, 'name') ?? '';
    if (field(e, 'kind') !== 'sparrow.view' || field(e, 'mediaType') !== 'application/cbor' || field(e, 'size') > 2 ** 20
      || !VIEW_NAME.test(name) || used.has(name)) continue;
    used.set(name, hex(field(e, 'hash')));
  }
  return used;
}

function checkAssets(v) {
  switch (v.type) {
    case 'manifest_case': {
      const b = unhex(v.manifest_cbor);
      checkEq(b.length, v.manifest_length, v, 'manifest length');
      checkEq(hex(assetHash(b)), v.manifest_hash, v, 'manifest hash');
      checkEq(assetUrl(unhex(v.manifest_hash)), v.asset_url, v, 'asset url');
      if (v.manifest) roundTrip(v, v.manifest, v.manifest_cbor);
      const entries = manifestEntries(b);
      checkEq(entries !== null, v.valid, v, 'manifest validity');
      if (!entries) break;
      const uses = [...usedViews(entries)].map(([name, hash]) => ({ name, hash })).sort((a, c) => (a.name < c.name ? -1 : 1));
      check(eqTJ(uses, [...v.client_uses].sort((a, c) => (a.name < c.name ? -1 : 1))), v, `the client uses ${JSON.stringify(uses)}`);
      break;
    }
    case 'asset_reference': {
      // A facet's sparrow.assets is a byte string holding a hash in the hash format.
      const d = decode(unhex(v.annotation_cbor));
      checkEq(isHashBytes(d), v.expected_ok, v, 'reference shape');
      if (v.expected_ok) checkEq(hex(d), v.hash, v, 'the reference names the manifest');
      break;
    }
    case 'view_asset_facet': {
      // Each file is one View: canonical, of the views interface, with the JSON form the vector gives; the
      // manifest lists the files in order and the annotation names it by its hash.
      const types = viewTypes();
      const entries = manifestEntries(unhex(v.manifest_cbor));
      check(entries !== null, v, 'the manifest is valid');
      if (!entries) break;
      checkEq(entries.length, v.views.length, v, 'one entry per view');
      v.views.forEach((w, i) => {
        const b = unhex(w.view_cbor);
        const tj = decodeTJ(b);
        checkCanonical(v, w.view_cbor, `view ${w.view_name}`);
        expectOk(() => checkValue(types, 64, tj), v, `view ${w.view_name} is a View`);
        check(eqTJ(viewJSON(types, 64, tj), w.view), v, `view ${w.view_name} JSON form`);
        checkEq(hex(assetHash(b)), w.hash, v, `view ${w.view_name} hash`);
        checkEq(assetUrl(unhex(w.hash)), w.asset_url, v, `view ${w.view_name} url`);
        const e = entries[i];
        checkEq(hex(field(e, 'hash')), w.hash, v, `entry ${i} hash`);
        checkEq(field(e, 'kind'), 'sparrow.view', v, `entry ${i} kind`);
        checkEq(field(e, 'mediaType'), 'application/cbor', v, `entry ${i} media type`);
        checkEq(field(e, 'size'), b.length, v, `entry ${i} size`);
        checkEq(field(e, 'name') ?? '', w.view_name, v, `entry ${i} name`);
      });
      checkEq(hex(assetHash(unhex(v.manifest_cbor))), v.manifest_hash, v, 'manifest hash');
      const ref = decode(unhex(v.annotation_cbor));
      check(isHashBytes(ref) && hex(ref) === v.manifest_hash, v, 'the annotation names the manifest');
      break;
    }
    default: check(false, v, `unknown type ${v.type}`);
  }
}

const isPlainMap = (x) => x !== null && typeof x === 'object' && !Array.isArray(x) && !Object.keys(x).some((k) => k.startsWith('$'));
const isCount = (x) => Number.isInteger(x) && x >= 0;

/** The JSON form of a value of a struct, union, alias, list or optional type, by the type map of an interface. */
function viewJSON(types, ref, x) {
  if (Array.isArray(ref)) return ref[0] === 0 ? x.map((e) => viewJSON(types, ref[1], e)) : x === null ? null : viewJSON(types, ref[1], x);
  const t = types.get(ref);
  if (!t) return x; // a scalar
  if (t[0] === 3) return viewJSON(types, t[3], x);
  if (t[0] === 1) return types.sigils.get(x).slice(t[2].length + 1); // an enum's value is named after the enum's name and a dot
  if (t[0] === 2) { const [, name, type] = t[3].find((m) => m[0] === x[0]); return { [name]: viewJSON(types, type, x[1]) }; }
  return Object.fromEntries(t[3].filter((f) => x[f[0]] != null).map((f) => [f[1], viewJSON(types, f[2], x[f[0]])]));
}

/** A name in words (sparrow.views.descriptions.name_in_words), by regular expressions. */
function inWords(name) {
  const w = name.replace(/([a-z0-9])([A-Z])/g, '$1 $2').replace(/([A-Z])([A-Z][a-z])/g, '$1 $2')
    .split(/[_.\- ]+/).filter(Boolean).map((s) => s.toLowerCase()).join(' ');
  return w.charAt(0).toUpperCase() + w.slice(1);
}

/** sparrow.ref (sparrow.views.descriptions.references): one ref or a list of them, each a facet's published name, a view's name and a prefix where it has one, every one but the last of a list with a prefix; or null. */
function refsOf(x) {
  const one = (r) => {
    const ok = isPlainMap(r) && typeof r.facet === 'string' && /^[a-z0-9-]+(\.[a-z0-9-]+)*$/.test(r.facet) &&
      typeof r.view === 'string' && /^([a-z0-9-]+(\.[a-z0-9-]+)*)?$/.test(r.view) && (r.prefix === undefined || typeof r.prefix === 'string');
    return ok ? (r.prefix ? { facet: r.facet, view: r.view, prefix: r.prefix } : { facet: r.facet, view: r.view }) : null;
  };
  const list = Array.isArray(x) ? x : [x];
  const refs = list.map(one);
  const ok = refs.length > 0 && refs.every((r, i) => r && (!Array.isArray(x) || i === refs.length - 1 || r.prefix));
  return ok ? refs : null;
}

/** sparrow.constraints as the vectors write it: bounds as text, or null where the annotation is malformed. */
function constraintsOf(x) {
  if (!isPlainMap(x)) return null;
  const out = {};
  for (const [k, e] of Object.entries(x)) {
    if (k === 'min' || k === 'max') {
      if (Number.isInteger(e)) out[k] = String(e);
      else if (typeof e === 'string' && /^-?\d+(\.\d+)?([eE][+-]?\d+)?$/.test(e)) out[k] = e;
      else return null;
    } else if (['minLength', 'maxLength', 'minItems', 'maxItems'].includes(k)) {
      if (!isCount(e)) return null;
      out[k] = e;
    } else if (k === 'pattern') {
      if (typeof e !== 'string') return null;
      out[k] = e;
    } else if (k === 'format') {
      if (!['email', 'uri', 'date', 'time', 'password', 'multiline', 'host', 'hex'].includes(e)) return null;
      out[k] = e;
    }
  }
  return out;
}

const TONES = ['neutral', 'info', 'positive', 'caution', 'critical'];

// The roles a field takes by its name in words (sparrow.views.descriptions.roles), and the kinds of value a role
// can be played by; a role not listed in ROLE_KINDS is played by any.
const ROLE_NAMES = {
  id: ['id'], title: ['name', 'title', 'display name', 'label'], summary: ['summary', 'description', 'preview'],
  body: ['body', 'content', 'text'], media_type: ['media type', 'content type', 'mime type'], status: ['status', 'state', 'phase'],
  progress: ['progress'], created: ['created', 'created at'], updated: ['updated', 'updated at', 'modified at', 'last seen at'],
  person: ['author', 'owner', 'created by', 'by'], image: ['image', 'avatar', 'picture', 'thumbnail'], url: ['url', 'href', 'link', 'web url'],
  tag: ['tags', 'labels'], parent: ['parent', 'parent id'], facet: ['facet'],
};
const ROLE_KINDS = {
  id: ['string', 'integer', 'uuid'], parent: ['string', 'integer', 'uuid'], title: ['string'], subtitle: ['string'], summary: ['string'],
  body: ['string'], media_type: ['string'], url: ['string'], facet: ['string'], created: ['timestamp'], updated: ['timestamp'], time: ['timestamp'],
  progress: ['integer', 'float'], tag: ['string', 'enum', 'list:string', 'list:enum'],
};
const ALL_ROLES = new Set([...Object.keys(ROLE_NAMES), 'subtitle', 'time']);
const FIELD_KINDS = { string: 'string', uint: 'integer', timestamp: 'timestamp', bool: 'bool', tags: 'list:string' };

/** The role of each field of a struct, given as [name, type, annotated role], by the rules of the roles section. */
function rolesOf(fields) {
  const plays = (role, type) => !(role in ROLE_KINDS) || ROLE_KINDS[role].includes(FIELD_KINDS[type]);
  const roles = fields.map(([, type, ann]) => (typeof ann === 'string' && ALL_ROLES.has(ann) && plays(ann, type) ? ann : null));
  const had = new Set(roles.filter(Boolean));
  fields.forEach(([name, type], i) => {
    if (roles[i] !== null) return;
    const words = inWords(name).toLowerCase();
    const role = Object.keys(ROLE_NAMES).find((r) => ROLE_NAMES[r].includes(words));
    if (role && !had.has(role) && plays(role, type)) { roles[i] = role; had.add(role); }
  });
  return roles;
}

/** The effect of a method (sparrow.views.descriptions.effects.effect): its annotation, else by its name's first word. */
function effectOf(name, ann) {
  const effects = ['read', 'create', 'update', 'delete', 'run'];
  if (typeof ann === 'string' && effects.includes(ann)) return ann;
  const first = inWords(name).split(' ')[0].toLowerCase();
  const by = {
    read: ['get', 'list', 'watch', 'read', 'search', 'find', 'show'], create: ['create', 'add', 'new', 'make', 'post', 'invite'],
    update: ['update', 'set', 'edit', 'rename', 'move', 'change', 'describe'], delete: ['delete', 'remove', 'destroy', 'revoke', 'purge', 'drop'],
  };
  return Object.keys(by).find((e) => by[e].includes(first)) ?? 'run';
}

/** sparrow.examples: a list of maps with text values, or null. */
function examplesOf(x) {
  if (!Array.isArray(x)) return null;
  const out = [];
  for (const e of x) {
    if (!isPlainMap(e)) return null;
    const m = {};
    for (const k of ['name', 'input', 'output', 'error']) {
      if (!(k in e)) continue;
      if (typeof e[k] !== 'string') return null;
      m[k] = e[k];
    }
    out.push(m);
  }
  return out;
}

// The client's NODES_INTERFACE_HASH (packages/client/src/nodes.ts) is the hash of this interface document.
function checkNodesConstant(v) {
  const src = readFileSync(join(here, '..', '..', 'packages', 'client', 'src', 'nodes.ts'), 'utf8');
  const m = /NODES_INTERFACE_HASH[^=]*=\s*cbor\.fromHex\(\s*'([0-9a-f]+)'/.exec(src);
  check(m !== null, v, 'packages/client/src/nodes.ts defines NODES_INTERFACE_HASH with cbor.fromHex(...)');
  if (m) checkEq(m[1], v.hash, v, 'the client constant NODES_INTERFACE_HASH');
}

// hub.offline.cases, transcribed independently of the Go hub: whether a
// listed facet is offline.
function checkOffline(v) {
  check(v.entries.length >= 9, v, 'the canonical cases');
  const kinds = new Set(['own', 'node', 'peer', 'mount']);
  const upstream = new Set(['lists_none', 'reports_offline', 'reports_online']);
  for (const e of v.entries) {
    const what = `${e.facet} (${e.situation})`;
    check(kinds.has(e.kind) && upstream.has(e.upstream), v, `${what}: known kind and upstream`);
    let offline;
    if (e.kind === 'own') offline = false;
    else if (!e.link_ready) offline = true;
    else offline = (e.kind === 'peer' || e.kind === 'mount') && e.upstream === 'reports_offline';
    checkEq(offline, e.offline, v, `${what}: offline`);
  }
}

// hub.mounts.cases, transcribed independently of the Go hub: the facets a
// mount lists.
function checkMountImports(v) {
  check(v.entries.length >= 6, v, 'the canonical cases');
  for (const e of v.entries) {
    const skipped = e.upstream.includes('/') || e.upstream === 'sparrow' || e.upstream.startsWith('sparrow.');
    checkEq(skipped ? null : `${v.link_id}/${e.upstream}`, e.listed, v, `${e.upstream}: listed as`);
  }
}

// The outcomes of calls over a mount: the mounting hub's grants for every
// acting principal, none of them over a peer link, then the upstream's for the
// mount principal.
function checkMountCalls(v) {
  const rank = { none: 0, view: 1, use: 2, manage: 3 };
  const level = (grants, principal, facet) => {
    let best = 0;
    for (const g of grants) {
      if (targetMatches(g.target, facet) && (g.principal === '*' || g.principal === principal)) best = Math.max(best, rank[g.level]);
    }
    return best;
  };
  check(v.entries.length >= 6 && v.grants.length > 0 && v.upstream_grants.length > 0, v, 'the canonical cases');
  for (const e of v.entries) {
    const need = Math.max(rank.use, rank[e.needs]);
    const forwarded = e.acting.every((a) => !a.via_peer && level(v.grants, a.principal, v.facet) >= need);
    const outcome = !forwarded ? 'mounting_hub_denies' : level(v.upstream_grants, v.mount_principal, v.upstream_facet) >= rank[e.needs] ? 'upstream_answers' : 'upstream_denies';
    checkEq(outcome, e.outcome, v, `${e.caller} needing ${e.needs}: outcome`);
  }
}

function checkAdmin(v) {
  const iface = () => byName.get('admin/interface').input;
  const typeMap = () => new Map(canonicalIface(iface())[2].map((t) => [t[1], t]));
  switch (v.type) {
    case 'interface':
      checkSchema(v);
      checkAdminInterface(v, v.input);
      break;
    case 'facet': {
      checkSchema(v);
      check(conforms(v.input, byName.get(v.interface).input) === null, v, 'admin facet conforms to the interface');
      checkEq(v.input[P.implements].$bytes, byName.get(v.interface).hash, v, 'implements = interface hash');
      checkEq(v.input[P.name], 'sparrow.hub.admin', v, 'facet name');
      for (const m of v.input[P.services][0][2]) check(eqTJ(m[6], { 'sparrow.level': 'manage' }), v, `method ${m[1]} carries sparrow.level manage`);
      break;
    }
    case 'admin_value':
      roundTrip(v, v.value, v.cbor);
      checkEq(v.type_name, typeMap().get(v.type_id)?.[2], v, 'type name');
      expectOk(() => checkValue(typeMap(), v.type_id, v.value), v, 'value conforms to its type');
      if (v.name === 'admin/value/config') {
        checkEq(v.value[1].$map[0][0].$bytes, byName.get('interface/acme-charts-renderer').hash, v, 'defaults key is the Renderer interface hash');
        check(Object.values(v.value[0]).every((n) => Array.isArray(n[0]) && (n[0][0] === 0 || n[0][0] === 1)), v, 'every node has a link: a Dial or a dial-in credential');
      }
      break;
    case 'slice_validation_table': {
      checkEq(v.admin_interface_hash, byName.get('admin/interface').hash, v, 'admin interface hash');
      check(v.entries.length > 0, v, 'entries');
      for (const e of v.entries) {
        const got = sliceProblems(e, v.hub_slices, v.admin_interface_hash).sort();
        const want = e.problems.map((p) => p.join('/')).sort();
        checkEq(got.join(','), want.join(','), v, `${e.document}: ${e.change}`);
      }
      break;
    }
    case 'mount_validation_table': {
      check(v.entries.length > 0, v, 'entries');
      for (const e of v.entries) {
        const got = mountProblems(e, v.secrets, v.credential_sources).sort();
        const want = e.problems.map((p) => p.join('/')).sort();
        checkEq(got.join(','), want.join(','), v, e.change);
      }
      break;
    }
    case 'message': {
      checkMessage(v);
      const m = v.message;
      checkEq(m[2], 9, v, 'failed_precondition');
      checkEq(m[4][0], 72, v, 'details are dynamic Problems');
      expectOk(() => checkValue(typeMap(), 10, m[4]), v, 'details conform');
      break;
    }
    default: check(false, v, `unknown type ${v.type}`);
  }
}

// ---------------------------------------------------------------------------
// scenarios/ (behaviour scenarios: messages are checked here, behaviour by session tests)

const OUTCOMES = new Set(['session_ready', 'dispatched', 'not_dispatched', 'call_ended', 'stream_idle', 'streams_open', 'half_finished',
  'held_back', 'no_reply', 'discarded', 'violation', 'session_closed', 'transport_closed', 'client_retries']);

function checkScenario(fname, sc) {
  const v = { name: `scenarios/${fname}` };
  checkEq(sc.format, 1, v, 'format');
  checkEq(`${sc.name}.json`, fname, v, 'file name');
  const schemaVec = byName.get(sc.given.schema);
  if (!check(schemaVec && schemaVec.type === 'schema', v, 'given.schema names a schema vector')) return;
  let state = stateOf(sc.given.schema);
  let pending = null;
  const opened = new Set(sc.given.session?.startsWith('established') ? ['shared'] : []);
  const credit = new Map(Object.entries(sc.given.initial_credit ?? {}));
  const errorFor = new Map();
  for (const st of sc.steps) if (st.message && st.message[0] === 20) errorFor.set(st.message[1], st.message[2]);
  sc.steps.forEach((st, i) => {
    const at = `step ${st.step}`;
    checkEq(st.step, i + 1, v, `${at} numbering`);
    if ('expect' in st) {
      check(OUTCOMES.has(st.expect), v, `${at}: unknown outcome ${st.expect}`);
      return;
    }
    check(st.from === 'client' || st.from === 'server', v, `${at} from`);
    check(/^(shared|lease:[1-9][0-9]*)$/.test(st.stream), v, `${at} stream ${st.stream}`);
    roundTrip(v, st.message, st.cbor, at);
    checkMessageFields(v, st.message);
    const m = st.message;
    checkEq(st.kind_name, LAYOUT[m[0]]?.[0], v, `${at} kind name`);
    const opens = st.from === 'client' && !opened.has(st.stream);
    if (opens) opened.add(st.stream);
    checkEq(!!st.opens_stream, opens, v, `${at} opens_stream`);
    if (opens) checkEq(st.header, st.stream === 'shared' ? '00' : '01', v, `${at} header`);
    if (m[0] === 16) {
      if (m[1] !== 0) checkEq(m[1] % 2, st.from === 'client' ? 0 : 1, v, `${at}: client call IDs are even, server call IDs odd`);
      else checkEq(st.stream, 'shared', v, `${at}: notifications use the shared lane`);
      const facet = state.doc[3].find((f) => f[P.id] === m[2]);
      const meth = facet?.[P.services].flatMap((sv) => sv[2]).find((x) => x[0] === m[3]);
      if (!meth && m[1] === 0) check(sc.steps[i + 1]?.expect === 'no_reply', v, `${at}: a notification to a missing facet or method is dropped`);
      else if (!meth) checkEq(errorFor.get(m[1]), 12, v, `${at}: a Request to a missing facet or method is answered with Error(unimplemented)`);
      else if (m[1] === 0) check(meth[5] & 0x2, v, `${at}: call ID 0 only for notifications`);
    }
    if (m[0] === 1 && m[5][0] === 2) checkEq(hex(schemaHash(m[5][2])), m[5][1].$bytes, v, `${at}: inline schema hash`);
    if (m[0] === 1) checkEq(m[5][1].$bytes, hex(schemaHash(state.doc)), v, `${at}: Welcome offers the scenario schema`);
    if (m[0] === 3) {
      pending = state.apply(m[3]);
      checkEq(hex(schemaHash(pending.doc)), m[2].$bytes, v, `${at}: SchemaUpdate hash after applying the delta`);
      checkEq(m[2].$bytes, byName.get(sc.given.delta).hash, v, `${at}: given.delta`);
    }
    if (m[0] === 4 && pending) { state = pending; pending = null; }
    if (m[0] === 18 && Array.isArray(m[2]) && m[2][0] >= 64 && st.from === 'server') {
      check(state.doc[3][0][P.types].some((t) => t[1] === m[2][0]), v, `${at}: dynamic type ${m[2][0]} is acknowledged before use`);
    }
    if ('counted_bytes' in st) {
      checkEq(st.counted_bytes, counted(m), v, `${at} counted bytes`);
      const key = `${m[1]}/${st.from}`;
      const rem = Number(credit.get(key));
      if (st.violation) {
        check(rem <= 0 && counted(m) > 0, v, `${at}: violation = counted data with no credit left`);
        checkEq(st.credit_before, rem, v, `${at} credit before`);
      } else {
        check(rem > 0 || counted(m) === 0, v, `${at}: sent with credit left, or counts zero bytes`);
        credit.set(key, rem - counted(m));
        checkEq(st.credit_after, rem - counted(m), v, `${at} credit after`);
      }
    } else if (m[0] === 24) {
      const key = `${m[1]}/${st.from === 'client' ? 'server' : 'client'}`;
      credit.set(key, Number(credit.get(key)) + m[2]);
      checkEq(st.credit_after, credit.get(key), v, `${at} credit after grant`);
    }
  });
}

let total = 0;
for (const [f, doc] of Object.entries(files)) {
  const fn = dispatch[f];
  if (!fn) { failures.push(`${f}: no checker for this file`); continue; }
  const before = failures.length;
  for (const v of doc.vectors) {
    try { fn(v, doc); } catch (e) { failures.push(`${v.name}: exception ${e.stack}`); }
  }
  total += doc.vectors.length;
  console.log(`${f.padEnd(16)} ${String(doc.vectors.length).padStart(3)} vectors  ${failures.length === before ? 'ok' : `${failures.length - before} FAILED`}`);
}
{
  const before = failures.length;
  for (const [f, sc] of scenarioFiles) {
    try { checkScenario(f, sc); } catch (e) { failures.push(`scenarios/${f}: exception ${e.stack}`); }
  }
  console.log(`${'scenarios/'.padEnd(16)} ${String(scenarioFiles.length).padStart(3)} scenarios ${failures.length === before ? 'ok' : `${failures.length - before} FAILED`}`);
}
if (failures.length) {
  console.log(`\n${failures.length} failure(s) in ${checks} checks:`);
  for (const f of failures) console.log(`  FAIL ${f}`);
  process.exit(1);
}
console.log(`\nall ${total} vectors verified (${checks} checks)`);
