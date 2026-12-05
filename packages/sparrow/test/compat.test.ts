// Conformance: the vectors of test-vectors/compat.json (the release
// manifest, the check, its messages, and facets by name and range).
import { describe, expect, it } from 'vitest';
import { cbor, compat } from '../src/index.js';
import { fromHex } from '../src/cbor.js';
import { loadVectors } from './helpers/tjson.js';

const vectors = loadVectors('compat.json').vectors;
const of = (type: string) => vectors.filter((v) => v.type === type);

describe('compat.json manifests', () => {
  for (const v of of('manifest')) {
    it(v.name, () => {
      if (!v.expected_valid) {
        let err: unknown;
        try {
          compat.parseManifest(v.input);
        } catch (e) {
          err = e;
        }
        expect(err).toBeInstanceOf(compat.ManifestError);
        expect((err as compat.ManifestError).field).toBe(v.error_field);
        return;
      }
      expect(compat.parseManifest(v.input)).toEqual(v.manifest);
    });
  }
});

describe('compat.json check', () => {
  for (const v of of('check')) it(v.name, () => expect(compat.check(v.requires, v.provides)).toEqual(v.problems));
});

describe('compat.json messages', () => {
  const self = (v: any) => ({ name: v.component, version: v.version });
  for (const v of of('message')) {
    it(v.name, () => {
      const p = { contract: v.contract, kind: v.kind, have: v.have, want: v.want, severity: compat.severityOf(v.kind) };
      expect(compat.message(self(v), p, v.provider)).toBe(v.message);
    });
  }
  for (const v of of('protocol-message')) it(v.name, () => expect(compat.protocolMessage(self(v), v.versions, v.offered)).toBe(v.message));
  for (const v of of('host-api-message')) it(v.name, () => expect(compat.hostApiMessage(self(v), v.min, v.have)).toBe(v.message));
});

// The schema of a vector: its facets and the annotation as the hub encodes it.
function schemaOf(v: any) {
  const annotations: Record<string, unknown> = {};
  if (v.annotation_cbor) annotations[compat.INTERFACES_ANNOTATION] = cbor.decode(fromHex(v.annotation_cbor));
  return { facets: (v.facets ?? []).map((f: any) => ({ id: f.id, implements: fromHex(f.implements) })), annotations };
}

describe('compat.json provides', () => {
  for (const v of of('provides')) it(v.name, () => expect(compat.providesFromSchema(schemaOf(v))).toEqual(v.provides));
});

describe('compat.json facets', () => {
  for (const v of of('facets')) {
    it(v.name, () => {
      const known = v.known.map((k: any) => ({ hash: fromHex(k.hash), name: k.name, version: k.version }));
      const res = compat.facetsImplementing(schemaOf(v), v.wants, v.range, known);
      expect(res.matches.map((m) => m.id)).toEqual(v.matches);
      expect(res.problems).toEqual(v.problems);
    });
  }
});

describe('compat edge cases', () => {
  it('rejects malformed ranges', () => {
    for (const s of ['1.4.0', '~1.4.0', '^1.4', '^1.4.0-rc.1', '^01.4.0', '>=1.4.0', '', '^1.1234567890123456.0']) {
      expect(compat.parseRange(s), s).toBeUndefined();
    }
    expect(() => compat.facetsImplementing(null, 'acme.a', '1.4.0')).toThrow(RangeError);
  });
  it('orders versions by semver precedence', () => {
    const order = ['1.0.0-alpha', '1.0.0-alpha.1', '1.0.0-alpha.beta', '1.0.0-beta', '1.0.0-beta.2', '1.0.0-beta.11', '1.0.0-rc.1', '1.0.0', '1.0.1', '1.1.0', '2.0.0'];
    for (let i = 0; i < order.length; i++) {
      for (let j = 0; j < order.length; j++) {
        const c = compat.compareVersions(compat.parseVersion(order[i]!)!, compat.parseVersion(order[j]!)!);
        expect(c, `${order[i]} ${order[j]}`).toBe(Math.sign(i - j));
      }
    }
  });
  it('skips malformed annotation entries and reads no annotation as none', () => {
    const m = new Map<unknown, unknown>([
      [new Uint8Array([1]), ['acme.a', '1.0.0']],
      [new Uint8Array([2]), ['acme.b']],
      [new Uint8Array([3]), ['acme.c', 'x']],
      [new Uint8Array([4]), 7],
    ]);
    expect(compat.providesFromSchema({ facets: [], annotations: { [compat.INTERFACES_ANNOTATION]: m } })).toEqual({ 'acme.a': '1.0.0' });
    expect(compat.providesFromSchema(null)).toEqual({});
    expect(compat.providesFromSchema({ facets: [], annotations: {} })).toEqual({});
  });
  it('has no message for an unknown kind', () => {
    expect(compat.message({ name: 'gizmo', version: '1.0.0' }, { contract: 'a.b', have: '', want: '^1.0.0', kind: 'x' as never, severity: 'error' })).toBe('');
  });
});
