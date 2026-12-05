// Facets with the same definition (facet hash) are held once and sent as
// facet references (sparrow.schema.document and sparrow.schema.canonical_form).
import { describe, expect, it } from 'vitest';
import { FacetBuilder, T, field } from '../src/index.js';
import {
  SchemaState,
  decodeDelta,
  decodeSchema,
  diff,
  encodeDelta,
  encodeSchema,
  isSealed,
  schemaHash,
  type Facet,
  type Schema,
} from '../src/schema.js';

function feature(id: number, name: string): Facet {
  const b = new FacetBuilder(name, '1.0.0', { id });
  const st = b.struct('Status', [field('state', T.string)]);
  b.service('Feature').method('status', T.unit, st);
  return b.build();
}

const schemaOf = (facets: Facet[]): Schema => ({ format: 2, name: 'hub', version: '1', facets, annotations: {} });

describe('shared definitions', () => {
  it('writes a repeated definition once and shares it when decoding', () => {
    const s = schemaOf([feature(16, 'a.feat'), feature(17, 'b.feat'), feature(18, 'c.feat')]);
    const one = encodeSchema(schemaOf([feature(16, 'a.feat')]));
    const b = encodeSchema(s);
    expect(b.length).toBeLessThan(one.length + 40);
    const got = decodeSchema(b);
    expect(got.facets.map((f) => [f.id, f.name])).toEqual([
      [16, 'a.feat'],
      [17, 'b.feat'],
      [18, 'c.feat'],
    ]);
    expect(got.facets[2].types).toBe(got.facets[0].types);
    expect(isSealed(got.facets[2])).toBe(true);
    expect(schemaHash(got)).toEqual(schemaHash(s));
    const st = SchemaState.create(got);
    expect(st.schema.facets[1].services).toBe(st.schema.facets[0].services);
  });

  it('refers to the base schema in a delta', () => {
    const base = SchemaState.create(schemaOf([feature(16, 'a.feat')]));
    const nw = schemaOf([feature(16, 'a.feat'), feature(17, 'b.feat'), feature(18, 'c.feat')]);
    const d = diff(base.schema, nw);
    const raw = encodeDelta(d, base.schema);
    expect(raw.length).toBeLessThan(40);
    expect(() => decodeDelta(raw)).toThrow(/facet 17 refers to facet 16/);
    const next = base.apply(decodeDelta(raw, base.schema));
    expect(next.hash).toEqual(SchemaState.create(nw).hash);
    expect(next.schema.facets[2].types).toBe(next.schema.facets[0].types);
  });
});
