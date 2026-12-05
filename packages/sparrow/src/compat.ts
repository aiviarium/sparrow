// Release compatibility (specs: sparrow/spec/compat.heron): the release
// manifest, the check of what a component requires against what a peer
// provides, the one function that words a problem, and the finding of the
// facets of a schema that implement an interface by its name and a range.
//
// It reads no network and no clock, and it is the same function as
// go/compat: both run the vectors of test-vectors/compat.json.

/** The number of the release manifest format. */
export const SCHEMA_VERSION = 1;

/** The schema annotation by which a hub names the interfaces its facets implement. */
export const INTERFACES_ANNOTATION = 'sparrow.interfaces';

/** A version number has at most this many digits, so every language reads the same value. */
const MAX_DIGITS = 15;

/** A parsed semver version; `pre` is the pre-release part, and the build part is dropped. */
export interface Version {
  major: number;
  minor: number;
  patch: number;
  pre: string;
}

const isDigits = (s: string): boolean => /^[0-9]+$/.test(s);
const isIdent = (s: string): boolean => /^[0-9A-Za-z-]+$/.test(s);

function parseNumber(s: string): number | undefined {
  if (!isDigits(s) || s.length > MAX_DIGITS || (s.length > 1 && s[0] === '0')) return undefined;
  return Number(s);
}

function parseCore(s: string): Version | undefined {
  const p = s.split('.');
  if (p.length !== 3) return undefined;
  const [major, minor, patch] = p.map((x) => parseNumber(x));
  if (major === undefined || minor === undefined || patch === undefined) return undefined;
  return { major, minor, patch, pre: '' };
}

/**
 * Reads a semver version: three numbers, then an optional pre-release part
 * after "-" and an optional build part after "+". The numbers have no leading
 * zeros and at most 15 digits. Returns undefined when it is malformed.
 */
export function parseVersion(s: string): Version | undefined {
  const plus = s.indexOf('+');
  const build = plus >= 0 ? s.slice(plus + 1) : undefined;
  let core = plus >= 0 ? s.slice(0, plus) : s;
  if (build !== undefined && !build.split('.').every(isIdent)) return undefined;
  const dash = core.indexOf('-');
  const pre = dash >= 0 ? core.slice(dash + 1) : undefined;
  if (dash >= 0) core = core.slice(0, dash);
  const v = parseCore(core);
  if (!v) return undefined;
  if (pre !== undefined) {
    if (!pre.split('.').every((id) => isIdent(id) && !(isDigits(id) && id.length > 1 && id[0] === '0'))) return undefined;
    v.pre = pre;
  }
  return v;
}

/** Reads a version of exactly three numbers, as a `provides` value is written. */
export function parseExact(s: string): Version | undefined {
  return parseCore(s);
}

export function versionString(v: Version): string {
  return `${v.major}.${v.minor}.${v.patch}${v.pre ? `-${v.pre}` : ''}`;
}

function cmpNum(a: number, b: number): number {
  return a < b ? -1 : a > b ? 1 : 0;
}

function cmpIdent(a: string, b: string): number {
  const an = isDigits(a);
  const bn = isDigits(b);
  if (an && bn) return a.length !== b.length ? cmpNum(a.length, b.length) : cmpStr(a, b);
  if (an) return -1;
  if (bn) return 1;
  return cmpStr(a, b);
}

/** Compares two strings by their UTF-8 bytes, which is the order of their code points. */
export function compareBytes(a: string, b: string): number {
  const x = Array.from(a);
  const y = Array.from(b);
  for (let i = 0; i < x.length && i < y.length; i++) {
    const c = cmpNum(x[i]!.codePointAt(0)!, y[i]!.codePointAt(0)!);
    if (c !== 0) return c;
  }
  return cmpNum(x.length, y.length);
}

const cmpStr = compareBytes;

/** Orders two versions by semver precedence: -1, 0 or 1. */
export function compareVersions(a: Version, b: Version): number {
  const c = cmpNum(a.major, b.major) || cmpNum(a.minor, b.minor) || cmpNum(a.patch, b.patch);
  if (c !== 0) return c;
  if (a.pre === b.pre) return 0;
  if (a.pre === '') return 1;
  if (b.pre === '') return -1;
  const x = a.pre.split('.');
  const y = b.pre.split('.');
  for (let i = 0; i < x.length && i < y.length; i++) {
    const d = cmpIdent(x[i]!, y[i]!);
    if (d !== 0) return d;
  }
  return cmpNum(x.length, y.length);
}

/**
 * A caret range ^X.Y.Z: every version with the major version X that is at
 * least X.Y.Z. The major version is the first number even when it is 0, so
 * ^0.3.0 accepts 0.4.0 and rejects 1.0.0.
 */
export interface Range {
  min: Version;
}

/** Reads a caret range of exactly three numbers, such as ^1.4.0; undefined when malformed. */
export function parseRange(s: string): Range | undefined {
  if (!s.startsWith('^')) return undefined;
  const min = parseExact(s.slice(1));
  return min ? { min } : undefined;
}

export function rangeContains(r: Range, v: Version): boolean {
  return v.major === r.min.major && compareVersions(v, r.min) >= 0;
}

// ---------------------------------------------------------------------------
// The release manifest

/** The release.json of one release of one component. */
export interface Manifest {
  schema: number;
  component: string;
  version: string;
  commit: string;
  /** Contract name to the exact version the release provides. */
  provides: Record<string, string>;
  /** Contract name to the caret range it requires. */
  requires: Record<string, string>;
}

/** A field of a manifest that is missing or malformed ('' for the document as a whole). */
export class ManifestError extends Error {
  readonly field: string;
  readonly reason: string;
  constructor(field: string, reason: string) {
    super(field === '' ? `release manifest: ${reason}` : `release manifest: field ${field}: ${reason}`);
    this.name = 'ManifestError';
    this.field = field;
    this.reason = reason;
  }
}

const bad = (field: string, reason: string): ManifestError => new ManifestError(field, reason);

const own = (o: object, k: string): boolean => Object.prototype.hasOwnProperty.call(o, k);

function put(o: Record<string, string>, k: string, v: string): void {
  Object.defineProperty(o, k, { value: v, enumerable: true, writable: true, configurable: true });
}

const sortedKeys = (o: Record<string, string>): string[] => Object.keys(o).sort(compareBytes);

/**
 * Checks a manifest against the format: a known schema, a component name of
 * lower case letters, digits and hyphens, a semver version, a commit of 40
 * lower case hexadecimal digits, provides values of exactly three numbers and
 * requires values of the form ^X.Y.Z. Throws a ManifestError naming the first
 * field that fails, schema first.
 */
export function validateManifest(m: Manifest): void {
  if (m.schema !== SCHEMA_VERSION) throw bad('schema', `unknown schema ${m.schema}`);
  if (!/^[a-z0-9-]+$/.test(m.component)) throw bad('component', 'not lower case letters, digits and hyphens');
  if (parseVersion(m.version) === undefined) throw bad('version', 'not a semver version without a leading v');
  if (!/^[0-9a-f]{40}$/.test(m.commit)) throw bad('commit', 'not 40 lower case hexadecimal digits');
  if (!m.provides) throw bad('provides', 'missing');
  if (!m.requires) throw bad('requires', 'missing');
  for (const n of sortedKeys(m.provides)) {
    if (n === '') throw bad('provides', 'empty contract name');
    if (parseExact(m.provides[n]!) === undefined) throw bad(`provides.${n}`, 'not a version of three numbers');
  }
  for (const n of sortedKeys(m.requires)) {
    if (n === '') throw bad('requires', 'empty contract name');
    if (parseRange(m.requires[n]!) === undefined) throw bad(`requires.${n}`, 'not a caret range ^X.Y.Z');
  }
}

/**
 * Reads a release.json and validates it. An unknown field is ignored, and an
 * unknown schema, a missing field or a malformed value throws a ManifestError
 * naming the field.
 */
export function parseManifest(text: string): Manifest {
  let top: unknown;
  try {
    top = JSON.parse(text);
  } catch {
    throw bad('', 'not a JSON object');
  }
  if (typeof top !== 'object' || top === null || Array.isArray(top)) throw bad('', 'not a JSON object');
  const t = top as Record<string, unknown>;
  if (!own(t, 'schema')) throw bad('schema', 'missing');
  const schema = t.schema;
  if (typeof schema !== 'number' || !Number.isInteger(schema) || schema < 0) throw bad('schema', 'not a number');
  if (schema !== SCHEMA_VERSION) throw bad('schema', `unknown schema ${schema}`);
  const m = { schema, provides: {}, requires: {} } as unknown as Manifest;
  for (const f of ['component', 'version', 'commit'] as const) {
    if (!own(t, f)) throw bad(f, 'missing');
    if (typeof t[f] !== 'string') throw bad(f, 'not a string');
    m[f] = t[f] as string;
  }
  for (const f of ['provides', 'requires'] as const) {
    if (!own(t, f)) throw bad(f, 'missing');
    const vals = t[f];
    if (typeof vals !== 'object' || vals === null || Array.isArray(vals)) throw bad(f, 'not an object');
    const out: Record<string, string> = {};
    for (const k of Object.keys(vals).sort(compareBytes)) {
      const x = (vals as Record<string, unknown>)[k];
      if (typeof x !== 'string') throw bad(`${f}.${k}`, 'not a string');
      put(out, k, x);
    }
    m[f] = out;
  }
  validateManifest(m);
  return m;
}

// ---------------------------------------------------------------------------
// The check

export type Kind = 'missing' | 'older-minor' | 'older-major' | 'newer-major';
export type Severity = 'warning' | 'error';

/** One entry the check returns; `have` is empty when the peer provides nothing. */
export interface Problem {
  contract: string;
  have: string;
  want: string;
  kind: Kind;
  severity: Severity;
}

/** The severity of a kind: older-minor is a warning, and the others are errors. */
export function severityOf(k: Kind): Severity {
  return k === 'older-minor' ? 'warning' : 'error';
}

function problem(contract: string, have: string, want: string, kind: Kind): Problem {
  return { contract, have, want, kind, severity: severityOf(kind) };
}

function classify(have: Version, want: Range): Kind | undefined {
  if (have.major > want.min.major) return 'newer-major';
  if (have.major < want.min.major) return 'older-major';
  if (compareVersions(have, want.min) < 0) return 'older-minor';
  return undefined;
}

/**
 * Compares what a component requires (contract name to caret range) with
 * what a peer provides (contract name to version). It returns at most one
 * problem for each required contract, in the byte order of the names, and none
 * for a provided contract that is not required.
 *
 * The values must have been validated (parseManifest does it): an entry of
 * `requires` that is not a caret range is skipped, and a provided version
 * that does not parse counts as not provided.
 */
export function check(requires: Record<string, string>, provides: Record<string, string>): Problem[] {
  const out: Problem[] = [];
  for (const n of sortedKeys(requires)) {
    const rng = requires[n]!;
    const want = parseRange(rng);
    if (!want) continue;
    const hs = own(provides, n) ? provides[n]! : undefined;
    const have = hs === undefined ? undefined : parseVersion(hs);
    if (hs === undefined || !have) {
      out.push(problem(n, '', rng, 'missing'));
      continue;
    }
    const k = classify(have, want);
    if (k) out.push(problem(n, hs, rng, k));
  }
  return out;
}

/** The version of the contract sparrow.protocol for a protocol version N: N.0.0. */
export function protocolVersion(n: number): string {
  return `${n}.0.0`;
}

// ---------------------------------------------------------------------------
// The messages

/** The checking component: its name and version. */
export interface Self {
  name: string;
  version: string;
}

const capitalise = (s: string): string => (s !== '' && s[0]! >= 'a' && s[0]! <= 'z' ? s[0]!.toUpperCase() + s.slice(1) : s);
const me = (s: Self): string => `${capitalise(s.name)} ${s.version}`;
const meName = (s: Self): string => capitalise(s.name);

function providerOf(contract: string, provider: string): string {
  if (provider !== '') return capitalise(provider);
  const seg = contract.split('.')[0]!;
  return seg === 'sparrow' ? 'The hub' : capitalise(seg);
}

const afterVerb = (p: string): string => (p === 'The hub' ? 'the hub' : p);

/**
 * Words a problem as one sentence with one action. `provider` is the name of
 * the component that provides the contract when a manifest says so, and empty
 * otherwise. It is the one function that builds these messages. A problem of
 * an unknown kind has no message: it returns ''.
 */
export function message(self: Self, p: Problem, provider = ''): string {
  const prov = providerOf(p.contract, provider);
  switch (p.kind) {
    case 'newer-major':
      return `${prov} serves ${p.contract} ${p.have}, and ${me(self)} needs ${p.want}. Update ${meName(self)}.`;
    case 'older-major':
      return `${prov} serves ${p.contract} ${p.have}, and ${me(self)} needs ${p.want}. Upgrade ${afterVerb(prov)}.`;
    case 'older-minor':
      return `${prov} serves ${p.contract} ${p.have}, older than the ${p.want.replace(/^\^/, '')} ${me(self)} is built for, so some actions are unavailable. Upgrade ${afterVerb(prov)}.`;
    case 'missing':
      return `${prov} serves no ${p.contract}, and ${me(self)} needs ${p.want}.`;
  }
  return '';
}

/**
 * Words a GoAway(unsupported_version) at Hello for a person: `versions` is the
 * field of the GoAway and `offered` what the client offered. The action is to
 * upgrade the hub when its highest version is below the lowest the client
 * offered, and to update the client otherwise.
 */
export function protocolMessage(self: Self, versions: number[], offered: number[]): string {
  const server = Math.max(0, ...versions);
  const client = Math.max(0, ...offered);
  const lowest = offered.length ? Math.min(...offered) : 0;
  const action = server < lowest ? 'Upgrade the hub' : `Update ${meName(self)}`;
  return `The hub speaks Sparrow protocol ${server}, and ${me(self)} speaks ${client}. ${action}.`;
}

/** Words a 426 of /connect: `min` is the minimum host API the hub is configured with and `have` the client's own. */
export function hostApiMessage(self: Self, min: string, have: string): string {
  return `The hub needs host API ${min}, and ${me(self)} has ${have}. Update ${meName(self)}.`;
}

// ---------------------------------------------------------------------------
// Facets by name and range

/** What these functions read of a schema. */
export interface SchemaLike {
  facets: ReadonlyArray<{ id: number; implements: Uint8Array | null }>;
  annotations: Record<string, unknown>;
}

const hexOf = (b: Uint8Array): string => Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('');

interface Annotated {
  hash: string;
  name: string;
  version: string;
}

/** The entries of the sparrow.interfaces annotation; one that is not a hash mapped to [name, version] with a version that parses is skipped. */
function interfaceEntries(s: SchemaLike | null | undefined): Annotated[] {
  const m = s?.annotations && own(s.annotations, INTERFACES_ANNOTATION) ? s.annotations[INTERFACES_ANNOTATION] : undefined;
  if (!(m instanceof Map)) return [];
  const out: Annotated[] = [];
  for (const [k, v] of m) {
    if (!(k instanceof Uint8Array) || !Array.isArray(v) || v.length !== 2) continue;
    const [name, version] = v;
    if (typeof name !== 'string' || typeof version !== 'string' || parseVersion(version) === undefined) continue;
    out.push({ hash: hexOf(k), name, version });
  }
  return out;
}

/**
 * Reads what a hub provides under each interface name from the hub's
 * sparrow.interfaces annotation: the highest version for each name by semver
 * precedence. The caller adds sparrow.protocol from the protocol version the
 * session negotiated (protocolVersion).
 */
export function providesFromSchema(s: SchemaLike | null | undefined): Record<string, string> {
  const out: Record<string, string> = {};
  const best = new Map<string, Version>();
  for (const e of interfaceEntries(s)) {
    const v = parseVersion(e.version)!;
    const cur = best.get(e.name);
    if (!cur || compareVersions(v, cur) > 0) {
      best.set(e.name, v);
      put(out, e.name, e.version);
    }
  }
  return out;
}

/** An interface document a client ships with it, from which it was built. */
export interface KnownDocument {
  hash: Uint8Array;
  name: string;
  version: string;
}

/** A facet found by its interface: its ID and the version of the interface it implements. */
export interface FacetMatch {
  id: number;
  version: string;
}

export interface FacetResult {
  /** The facets that match, in ascending order of facet ID. */
  matches: FacetMatch[];
  problems: Problem[];
}

/**
 * Finds the facets of a schema that implement the interface `name` in a range,
 * given as a caret range. A facet is a candidate when its implements hash is
 * that of a known document of the name, or the schema's sparrow.interfaces
 * annotation gives the hash as [name, version] of that name, the known
 * document first. A facet is never taken because of its own name.
 *
 * Every candidate of the range's major version matches, even below its
 * minimum. When every one of them is below it, the result has the older-minor
 * problem for the highest. A candidate of another major version is reported as
 * newer-major or older-major, once for each version, in the order of the
 * lowest facet ID that has it, after the older-minor problem. With no
 * candidate the problem is missing. Throws a RangeError when the range is
 * malformed.
 */
export function facetsImplementing(s: SchemaLike | null | undefined, name: string, range: string, known: KnownDocument[] = []): FacetResult {
  const want = parseRange(range);
  if (!want) throw new RangeError(`not a caret range ^X.Y.Z: "${range}"`);
  const knownBy = new Map<string, { name: string; version: string }>();
  for (const k of known) if (!knownBy.has(hexOf(k.hash))) knownBy.set(hexOf(k.hash), k);
  const annotated = new Map<string, { name: string; version: string }>();
  for (const e of interfaceEntries(s)) if (!annotated.has(e.hash)) annotated.set(e.hash, e);
  const cands: { id: number; ver: string; v: Version }[] = [];
  for (const f of s?.facets ?? []) {
    if (!f.implements) continue;
    const h = hexOf(f.implements);
    const n = knownBy.get(h) ?? annotated.get(h);
    if (!n || n.name !== name) continue;
    const v = parseVersion(n.version);
    if (v) cands.push({ id: f.id, ver: n.version, v });
  }
  cands.sort((a, b) => a.id - b.id);
  const res: FacetResult = { matches: [], problems: [] };
  let met = false;
  let best: (typeof cands)[number] | undefined;
  const others: Problem[] = [];
  const seen = new Set<string>();
  for (const c of cands) {
    if (c.v.major !== want.min.major) {
      if (!seen.has(c.ver)) {
        seen.add(c.ver);
        others.push(problem(name, c.ver, range, classify(c.v, want)!));
      }
      continue;
    }
    res.matches.push({ id: c.id, version: c.ver });
    if (compareVersions(c.v, want.min) >= 0) met = true;
    if (!best || compareVersions(c.v, best.v) > 0) best = c;
  }
  if (best && !met) res.problems.push(problem(name, best.ver, range, 'older-minor'));
  res.problems.push(...others);
  if (cands.length === 0) res.problems.push(problem(name, '', range, 'missing'));
  return res;
}
