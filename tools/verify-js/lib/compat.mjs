// compat.json (specs: sparrow/spec/compat.heron), transcribed independently of
// the generator and of the libraries: the release manifest, the check, its
// messages and the finding of facets by name and range.
import { decode } from 'cbor2';
import { hex, unhex } from './cbor.mjs';

const EXACT = /^(0|[1-9][0-9]{0,14})\.(0|[1-9][0-9]{0,14})\.(0|[1-9][0-9]{0,14})$/;
const SEMVER = /^(0|[1-9][0-9]{0,14})\.(0|[1-9][0-9]{0,14})\.(0|[1-9][0-9]{0,14})(?:-((?:0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*)(?:\.(?:0|[1-9][0-9]*|[0-9]*[A-Za-z-][0-9A-Za-z-]*))*))?(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$/;

/** [major, minor, patch, pre] or null. */
function semver(s) {
  const m = SEMVER.exec(s);
  return m ? [BigInt(m[1]), BigInt(m[2]), BigInt(m[3]), m[4] ?? null] : null;
}
const sign = (a, b) => (a < b ? -1 : a > b ? 1 : 0);
const NUM = /^[0-9]+$/;
function cmpPre(a, b) {
  if (a === b) return 0;
  if (a === null) return 1;
  if (b === null) return -1;
  const x = a.split('.');
  const y = b.split('.');
  for (let i = 0; i < Math.min(x.length, y.length); i++) {
    const [p, q] = [x[i], y[i]];
    if (p === q) continue;
    const [pn, qn] = [NUM.test(p), NUM.test(q)];
    if (pn && qn) return sign(BigInt(p), BigInt(q));
    if (pn) return -1;
    if (qn) return 1;
    return sign(p, q);
  }
  return sign(x.length, y.length);
}
function cmp(a, b) {
  for (let i = 0; i < 3; i++) if (a[i] !== b[i]) return sign(a[i], b[i]);
  return cmpPre(a[3], b[3]);
}
/** [major, minor, patch, null] of a caret range, or null. */
function caret(s) {
  if (!s.startsWith('^')) return null;
  const m = EXACT.exec(s.slice(1));
  return m ? [BigInt(m[1]), BigInt(m[2]), BigInt(m[3]), null] : null;
}
const utf8 = (s) => Buffer.from(s, 'utf8');
const byBytes = (a, b) => Buffer.compare(utf8(a), utf8(b));

function problemOf(contract, have, want, kind) {
  return { contract, have, want, kind, severity: kind === 'older-minor' ? 'warning' : 'error' };
}

/** The kind of a problem of a version against a caret range, or null. */
function kindOf(have, want) {
  if (have[0] > want[0]) return 'newer-major';
  if (have[0] < want[0]) return 'older-major';
  return cmp(have, want) < 0 ? 'older-minor' : null;
}

function checkContracts(requires, provides) {
  const out = [];
  for (const name of Object.keys(requires).sort(byBytes)) {
    const want = caret(requires[name]);
    const hs = Object.hasOwn(provides, name) ? provides[name] : undefined;
    const have = hs === undefined ? null : semver(hs);
    if (!have) { out.push(problemOf(name, '', requires[name], 'missing')); continue; }
    const k = kindOf(have, want);
    if (k) out.push(problemOf(name, hs, requires[name], k));
  }
  return out;
}

const cap = (s) => s.charAt(0).toUpperCase() + s.slice(1);

function words(v) {
  const me = `${cap(v.component)} ${v.version}`;
  const meName = cap(v.component);
  if (v.type === 'host-api-message') return `The hub needs host API ${v.min}, and ${me} has ${v.have}. Update ${meName}.`;
  if (v.type === 'protocol-message') {
    const server = Math.max(...v.versions);
    const client = Math.max(...v.offered);
    const action = server < Math.min(...v.offered) ? 'Upgrade the hub' : `Update ${meName}`;
    return `The hub speaks Sparrow protocol ${server}, and ${me} speaks ${client}. ${action}.`;
  }
  const first = v.contract.split('.')[0];
  const provider = v.provider ? cap(v.provider) : first === 'sparrow' ? 'The hub' : cap(first);
  const upgrade = provider === 'The hub' ? 'the hub' : provider;
  const lead = `${provider} serves ${v.contract} ${v.have}`;
  switch (v.kind) {
    case 'newer-major': return `${lead}, and ${me} needs ${v.want}. Update ${meName}.`;
    case 'older-major': return `${lead}, and ${me} needs ${v.want}. Upgrade ${upgrade}.`;
    case 'older-minor': return `${lead}, older than the ${v.want.slice(1)} ${me} is built for, so some actions are unavailable. Upgrade ${upgrade}.`;
    case 'missing': return `${provider} serves no ${v.contract}, and ${me} needs ${v.want}.`;
  }
  return null;
}

/** The field and reason a manifest document is invalid, or null when it is valid. */
function manifestFault(text) {
  let doc;
  try { doc = JSON.parse(text); } catch { return ''; }
  if (doc === null || typeof doc !== 'object' || Array.isArray(doc)) return '';
  if (!('schema' in doc)) return 'schema';
  if (typeof doc.schema !== 'number' || !Number.isInteger(doc.schema) || doc.schema !== 1) return 'schema';
  for (const f of ['component', 'version', 'commit']) {
    if (!(f in doc)) return f;
    if (typeof doc[f] !== 'string') return f;
  }
  for (const f of ['provides', 'requires']) {
    if (!(f in doc)) return f;
    const m = doc[f];
    if (m === null || typeof m !== 'object' || Array.isArray(m)) return f;
    for (const k of Object.keys(m).sort(byBytes)) if (typeof m[k] !== 'string') return `${f}.${k}`;
  }
  if (!/^[a-z0-9-]+$/.test(doc.component)) return 'component';
  if (!semver(doc.version)) return 'version';
  if (!/^[0-9a-f]{40}$/.test(doc.commit)) return 'commit';
  for (const k of Object.keys(doc.provides).sort(byBytes)) if (!EXACT.test(doc.provides[k])) return `provides.${k}`;
  for (const k of Object.keys(doc.requires).sort(byBytes)) if (!caret(doc.requires[k])) return `requires.${k}`;
  return null;
}

/** The sparrow.interfaces annotation of a vector: its list, and the CBOR it is checked against. */
function annotationOf(v, c) {
  if (!v.annotation_cbor) { c.check(!v.annotation, v, 'an annotation without its CBOR'); return []; }
  const m = decode(unhex(v.annotation_cbor));
  c.check(m instanceof Map || (m !== null && typeof m === 'object' && Object.keys(m).length === 0), v, 'annotation is not a map');
  if (!(m instanceof Map)) return [];
  const entries = [...m].map(([k, x]) => ({ hash: hex(k), name: x[0], version: x[1] }));
  const want = (v.annotation ?? v.entries).map(([h, n, ver]) => `${h} ${n} ${ver}`).sort();
  c.checkEq(entries.map((e) => `${e.hash} ${e.name} ${e.version}`).sort().join('|'), want.join('|'), v, 'annotation CBOR against its list');
  return entries;
}

function providesOf(entries) {
  const best = {};
  for (const e of entries) {
    const s = semver(e.version);
    if (!s) continue;
    if (!best[e.name] || cmp(s, best[e.name].s) > 0) best[e.name] = { s, version: e.version };
  }
  return Object.fromEntries(Object.entries(best).map(([n, b]) => [n, b.version]));
}

function facetsOf(v, entries) {
  const want = caret(v.range);
  const names = new Map();
  for (const e of entries) names.set(e.hash, e);
  for (const k of v.known) names.set(k.hash, k); // the client's documents come first
  const cands = v.facets
    .map((f) => ({ id: f.id, doc: names.get(f.implements) }))
    .filter((c) => c.doc && c.doc.name === v.wants && semver(c.doc.version))
    .map((c) => ({ id: c.id, ver: c.doc.version, s: semver(c.doc.version) }))
    .sort((a, b) => a.id - b.id);
  const same = cands.filter((c) => c.s[0] === want[0]);
  const problems = [];
  if (same.length && same.every((c) => cmp(c.s, want) < 0)) {
    const top = same.reduce((a, b) => (cmp(b.s, a.s) > 0 ? b : a));
    problems.push(problemOf(v.wants, top.ver, v.range, 'older-minor'));
  }
  const seen = new Set();
  for (const c of cands.filter((x) => x.s[0] !== want[0])) {
    if (seen.has(c.ver)) continue;
    seen.add(c.ver);
    problems.push(problemOf(v.wants, c.ver, v.range, kindOf(c.s, want)));
  }
  if (!cands.length) problems.push(problemOf(v.wants, '', v.range, 'missing'));
  return { matches: same.map((c) => c.id), problems };
}

/** Verifies one vector of compat.json; `c` has check(cond, vec, what) and checkEq(got, want, vec, what). */
export function checkCompat(v, c) {
  const same = (got, want, what) => c.checkEq(JSON.stringify(got), JSON.stringify(want), v, what);
  switch (v.type) {
    case 'manifest': {
      const fault = manifestFault(v.input);
      c.checkEq(fault === null, v.expected_valid, v, 'validity');
      if (fault !== null) c.checkEq(fault, v.error_field, v, 'the field named');
      else same(JSON.parse(v.input).provides, v.manifest.provides, 'provides');
      break;
    }
    case 'check':
      same(checkContracts(v.requires, v.provides), v.problems, 'problems');
      for (const [n, r] of Object.entries(v.requires)) c.check(caret(r) !== null, v, `requires ${n} is not a caret range`);
      for (const [n, p] of Object.entries(v.provides)) c.check(semver(p) !== null, v, `provides ${n} is not a version`);
      break;
    case 'message':
    case 'protocol-message':
    case 'host-api-message':
      c.checkEq(words(v), v.message, v, 'message');
      break;
    case 'provides':
      same(providesOf(annotationOf(v, c)), v.provides, 'provides');
      break;
    case 'facets': {
      const r = facetsOf(v, annotationOf(v, c));
      same(r.matches, v.matches, 'matches');
      same(r.problems, v.problems, 'problems');
      break;
    }
    default:
      c.check(false, v, `unknown vector type ${v.type}`);
  }
}
