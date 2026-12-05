// Semver 2.0 precedence, hostApi ranges, file hashes and facet web.* keys (sparrow.web.modules).
// Mirrors go/web/semver.go and go/web/modules.go.

import { sha256 } from '@aiviarium/sparrow';

/** File hash in schema-hash format: 0x01 || SHA-256(data) (sparrow.web.modules). */
export function fileHash(data: Uint8Array): Uint8Array {
  const h = sha256(data);
  const out = new Uint8Array(1 + h.length);
  out[0] = 0x01;
  out.set(h, 1);
  return out;
}

export interface Semver {
  major: bigint;
  minor: bigint;
  patch: bigint;
  pre: string[];
  build: string;
}

function isNumeric(s: string): boolean {
  if (!s) return false;
  for (let i = 0; i < s.length; i++) {
    const c = s.charCodeAt(i);
    if (c < 48 || c > 57) return false;
  }
  return true;
}

function validIdents(s: string, pre: boolean): boolean {
  for (const id of s.split('.')) {
    if (!id) return false;
    for (let i = 0; i < id.length; i++) {
      const c = id.charCodeAt(i);
      const ok = (c >= 48 && c <= 57) || (c >= 97 && c <= 122) || (c >= 65 && c <= 90) || c === 45;
      if (!ok) return false;
    }
    if (pre && isNumeric(id) && id.length > 1 && id[0] === '0') return false;
  }
  return true;
}

export function parseVersion(s: string): Semver {
  let rest = s;
  let build = '';
  let pre: string[] = [];
  const plus = rest.indexOf('+');
  if (plus >= 0) {
    build = rest.slice(plus + 1);
    rest = rest.slice(0, plus);
    if (!validIdents(build, false)) throw new Error(`websign: bad build metadata in ${JSON.stringify(s)}`);
  }
  const dash = rest.indexOf('-');
  if (dash >= 0) {
    const p = rest.slice(dash + 1);
    rest = rest.slice(0, dash);
    if (!validIdents(p, true)) throw new Error(`websign: bad pre-release in ${JSON.stringify(s)}`);
    pre = p.split('.');
  }
  const parts = rest.split('.');
  if (parts.length !== 3) throw new Error(`websign: ${JSON.stringify(s)} is not MAJOR.MINOR.PATCH`);
  const nums: bigint[] = [];
  for (const p of parts) {
    if (!isNumeric(p) || (p.length > 1 && p[0] === '0')) {
      throw new Error(`websign: bad version number ${JSON.stringify(p)} in ${JSON.stringify(s)}`);
    }
    const n = BigInt(p);
    if (n >= 1n << 64n) throw new Error(`websign: version number overflow in ${JSON.stringify(s)}`);
    nums.push(n);
  }
  return { major: nums[0], minor: nums[1], patch: nums[2], pre, build };
}

function cmpBig(a: bigint, b: bigint): number {
  return a < b ? -1 : a > b ? 1 : 0;
}

export function compareParsedVersions(a: Semver, b: Semver): number {
  let c = cmpBig(a.major, b.major);
  if (c !== 0) return c;
  c = cmpBig(a.minor, b.minor);
  if (c !== 0) return c;
  c = cmpBig(a.patch, b.patch);
  if (c !== 0) return c;
  if (a.pre.length === 0 && b.pre.length === 0) return 0;
  if (a.pre.length === 0) return 1;
  if (b.pre.length === 0) return -1;
  for (let i = 0; i < a.pre.length && i < b.pre.length; i++) {
    const x = a.pre[i];
    const y = b.pre[i];
    const xn = isNumeric(x);
    const yn = isNumeric(y);
    if (xn && yn) {
      if (x.length !== y.length) return x.length < y.length ? -1 : 1;
      if (x !== y) return x < y ? -1 : 1;
    } else if (xn) {
      return -1;
    } else if (yn) {
      return 1;
    } else if (x !== y) {
      return x < y ? -1 : 1;
    }
  }
  return a.pre.length < b.pre.length ? -1 : a.pre.length > b.pre.length ? 1 : 0;
}

export function compareVersions(a: string, b: string): number {
  return compareParsedVersions(parseVersion(a), parseVersion(b));
}

interface Comparator {
  op: '=' | '>' | '>=' | '<' | '<=';
  v: Semver;
}

export interface SemverRange {
  sets: Comparator[][];
}

const U64_MAX = (1n << 64n) - 1n;

function parsePartial(s: string): { v: Semver; given: number } {
  const v: Semver = { major: 0n, minor: 0n, patch: 0n, pre: [], build: '' };
  if (s === '*' || s === 'x' || s === 'X') return { v, given: 0 };
  const dash = s.indexOf('-');
  const core = dash >= 0 ? s.slice(0, dash) : s;
  const parts = core.split('.');
  if (parts.length > 3) throw new Error(`bad version ${JSON.stringify(s)}`);
  const nums: [bigint, bigint, bigint] = [0n, 0n, 0n];
  let given = 0;
  for (let i = 0; i < parts.length; i++) {
    const p = parts[i];
    if (p === 'x' || p === 'X' || p === '*') break;
    if (!isNumeric(p)) throw new Error(`bad version ${JSON.stringify(s)}`);
    const n = BigInt(p);
    if (n > U64_MAX) throw new Error(`bad version ${JSON.stringify(s)}`);
    nums[i] = n;
    given++;
  }
  if (dash >= 0) {
    if (given !== 3) throw new Error(`bad version ${JSON.stringify(s)}`);
    return { v: parseVersion(s), given: 3 };
  }
  v.major = nums[0];
  v.minor = nums[1];
  v.patch = nums[2];
  return { v, given };
}

function bump(v: Semver, part: number): Semver | null {
  if (part === 0) return v.major === U64_MAX ? null : { major: v.major + 1n, minor: 0n, patch: 0n, pre: [], build: '' };
  if (part === 1) return v.minor === U64_MAX ? null : { major: v.major, minor: v.minor + 1n, patch: 0n, pre: [], build: '' };
  return v.patch === U64_MAX ? null : { major: v.major, minor: v.minor, patch: v.patch + 1n, pre: [], build: '' };
}

function between(v: Semver, part: number): Comparator[] {
  const u = bump(v, part);
  return u ? [{ op: '>=', v }, { op: '<', v: u }] : [{ op: '>=', v }];
}

function parseComparator(f: string): Comparator[] {
  let op = '';
  for (const p of ['>=', '<=', '>', '<', '=', '^', '~']) {
    if (f.startsWith(p)) {
      op = p;
      f = f.slice(p.length);
      break;
    }
  }
  const { v, given } = parsePartial(f);
  const zero: Semver = { major: 0n, minor: 0n, patch: 0n, pre: [], build: '' };
  switch (op) {
    case '':
    case '=':
      if (given === 0) return [{ op: '>=', v: zero }];
      if (given === 3) return [{ op: '=', v }];
      return between(v, given - 1);
    case '^':
      if (given === 0) return [{ op: '>=', v: zero }];
      if (v.major > 0n || given === 1) return between(v, 0);
      if (v.minor > 0n || given === 2) return between(v, 1);
      return between(v, 2);
    case '~':
      if (given === 0) return [{ op: '>=', v: zero }];
      return between(v, given === 1 ? 0 : 1);
    case '>=':
    case '<':
      return [{ op, v }];
    case '>':
      if (given < 3 && given > 0) {
        const u = bump(v, given - 1);
        if (u) return [{ op: '>=', v: u }];
        return [{ op: '>', v: { major: U64_MAX, minor: U64_MAX, patch: U64_MAX, pre: [], build: '' } }];
      }
      return [{ op: '>', v }];
    case '<=':
      if (given < 3 && given > 0) {
        const u = bump(v, given - 1);
        if (u) return [{ op: '<', v: u }];
        return [{ op: '>=', v: zero }];
      }
      return [{ op: '<=', v }];
    default:
      throw new Error(`bad comparator ${JSON.stringify(f)}`);
  }
}

export function parseRange(s: string): SemverRange {
  const trimmed = s.trim();
  if (!trimmed) throw new Error('empty range');
  const sets: Comparator[][] = [];
  for (const alt of trimmed.split('||')) {
    const set: Comparator[] = [];
    for (const f of alt.trim().split(/\s+/)) {
      if (!f) continue;
      set.push(...parseComparator(f));
    }
    if (set.length === 0) throw new Error(`empty alternative in ${JSON.stringify(s)}`);
    sets.push(set);
  }
  return { sets };
}

export function rangeContains(range: SemverRange, version: string): boolean {
  let v: Semver;
  try {
    v = parseVersion(version);
  } catch {
    return false;
  }
  for (const set of range.sets) {
    let ok = true;
    let preAllowed = v.pre.length === 0;
    for (const c of set) {
      const k = compareParsedVersions(v, c.v);
      switch (c.op) {
        case '=':
          ok = ok && k === 0;
          break;
        case '>':
          ok = ok && k > 0;
          break;
        case '>=':
          ok = ok && k >= 0;
          break;
        case '<':
          ok = ok && k < 0;
          break;
        case '<=':
          ok = ok && k <= 0;
          break;
      }
      if (c.v.pre.length > 0 && c.v.major === v.major && c.v.minor === v.minor && c.v.patch === v.patch) {
        preAllowed = true;
      }
    }
    if (ok && preAllowed) return true;
  }
  return false;
}

/** Splits a facet's web.* keys into honoured (only web.modules) and ignored (sparrow.web.modules). */
export function facetWebKeys(keys: readonly string[]): { honoured: string[]; ignored: string[] } {
  const honoured: string[] = [];
  const ignored: string[] = [];
  for (const k of keys) {
    if (k === 'web.modules') honoured.push(k);
    else if (k.startsWith('web.')) ignored.push(k);
  }
  return { honoured, ignored };
}
