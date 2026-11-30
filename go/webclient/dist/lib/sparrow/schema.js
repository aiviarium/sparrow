// The Sparrow facet model (spec section 6): types for schemas, facets, type
// definitions, services, methods, sigils and interfaces; their CBOR codec;
// canonical form and hashes (6.6); validation (6.1-6.6); the compatibility
// check between versions of a facet (6.7); interface conformance on wire
// shapes (6.5); deltas and per-session schema state (6.6); the built-in facet
// 1, sparrow.web (9.4); and a facet builder.
import { CborError, bytesEqual, containsFloat, decode, encode, stripSelfDescribed } from './cbor.js';
import { sha256 } from './sha256.js';
// ---------------------------------------------------------------------------
// Model
// ---------------------------------------------------------------------------
export const SCHEMA_FORMAT = 2;
/** Built-in TypeIds (6.3). */
export const T = {
    unit: 0,
    bool: 1,
    int: 2,
    uint: 3,
    float32: 4,
    float64: 5,
    string: 6,
    bytes: 7,
    timestamp: 8,
    uuid: 9,
    dynamic: 10,
    symbol: 11,
};
export const BUILTIN_NAMES = Object.keys(T);
export const MAX_BUILTIN_TYPE = 11;
export const FIRST_FREE_TYPE_ID = 64;
export const FIRST_FREE_SIGIL = 64;
export const FIRST_FREE_FACET_ID = 16;
export const WEB_FACET_ID = 1;
export const WEB_FACET_NAME = 'sparrow.web';
/** Type reference constructors. */
export const list = (t) => [0, t];
export const mapOf = (k, v) => [1, k, v];
export const optional = (t) => [2, t];
export const stream = (t) => [3, t];
export const byteStream = () => [4];
/** Reports whether a reference is [3, T]. */
export function isStream(t) {
    return Array.isArray(t) && t[0] === 3;
}
/** Reports whether a reference is [4]. */
export function isByteStream(t) {
    return Array.isArray(t) && t[0] === 4;
}
export const FieldFlags = { optional: 0x1, deprecated: 0x2, removed: 0x4 };
export const StructFlags = { sparse: 0x1 };
export const MethodFlags = { idempotent: 0x1, notification: 0x2, shared: 0x4, inputEnds: 0x8, outputEnds: 0x10 };
export const SigilKind = { enumValue: 0, error: 1, symbol: 2 };
/** ID spaces of `retired` entries and conformance mismatches. */
export const Space = { type: 0, service: 1, method: 2, sigil: 3 };
const KIND_CODES = { struct: 0, enum: 1, union: 2, alias: 3 };
const KIND_BY_CODE = ['struct', 'enum', 'union', 'alias'];
/** The members of a struct or union, or [] for other kinds. */
export function members(t) {
    return t.kind === 'struct' ? t.fields : t.kind === 'union' ? t.variants : [];
}
export function isSparse(t) {
    return t.kind === 'struct' && (t.flags & StructFlags.sparse) !== 0;
}
export function isRemoved(f) {
    return (f.flags & FieldFlags.removed) !== 0;
}
export function isOptional(f) {
    return (f.flags & FieldFlags.optional) !== 0;
}
/** Finds a method by ID in any service of the facet. */
export function findMethod(f, id) {
    for (const s of f.services)
        for (const m of s.methods)
            if (m.id === id)
                return { method: m, service: s };
    return undefined;
}
/**
 * Finds a method by name: "method" or "Service.method". Throws if a bare
 * name is ambiguous.
 */
export function findMethodByName(f, name) {
    let found;
    for (const s of f.services) {
        for (const m of s.methods) {
            if (`${s.name}.${m.name}` === name)
                return { method: m, service: s };
            if (m.name === name) {
                if (found)
                    throw new Error(`schema: method name ${JSON.stringify(name)} is ambiguous in facet ${f.name}`);
                found = { method: m, service: s };
            }
        }
    }
    return found;
}
export function findType(f, id) {
    return f.types.find((t) => t.id === id);
}
export function findSigil(f, id) {
    return f.sigils.find((s) => s.id === id);
}
export function typeIndex(types) {
    return new Map(types.map((t) => [t.id, t]));
}
/** The major version: the first number of version, 0 included (6.7). */
export function major(version) {
    const i = version.indexOf('.');
    return i < 0 ? version : version.slice(0, i);
}
// ---------------------------------------------------------------------------
// Errors
// ---------------------------------------------------------------------------
/** A schema error. code is a stable identifier (the test vectors' vocabulary). */
export class SchemaError extends Error {
    code;
    detail;
    constructor(code, detail) {
        super(`schema: ${code}: ${detail}`);
        this.code = code;
        this.detail = detail;
        this.name = 'SchemaError';
    }
}
const err = (code, detail) => new SchemaError(code, detail);
// ---------------------------------------------------------------------------
// Codec
// ---------------------------------------------------------------------------
function annotationsTree(a) {
    return new Map(Object.entries(a ?? {}));
}
export function typeRefTree(t) {
    if (typeof t === 'number')
        return t;
    if (!Array.isArray(t))
        throw err('bad_type_ref', `not a type reference: ${String(t)}`);
    switch (t[0]) {
        case 0:
        case 2:
        case 3:
            return [t[0], typeRefTree(t[1])];
        case 1:
            return [1, typeRefTree(t[1]), typeRefTree(t[2])];
        case 4:
            return [4];
    }
    throw err('bad_type_ref', `unknown type-ref form ${t[0]}`);
}
function fieldTree(f) {
    return [f.tag, f.name, typeRefTree(f.type), f.flags, annotationsTree(f.annotations)];
}
function typeDefTree(t) {
    const k = KIND_CODES[t.kind];
    switch (t.kind) {
        case 'struct':
            return [k, t.id, t.name, t.fields.map(fieldTree), t.flags, annotationsTree(t.annotations)];
        case 'enum':
            return [k, t.id, t.name, [...t.values], annotationsTree(t.annotations)];
        case 'union':
            return [k, t.id, t.name, t.variants.map(fieldTree), annotationsTree(t.annotations)];
        case 'alias':
            return [k, t.id, t.name, typeRefTree(t.target), annotationsTree(t.annotations)];
    }
    throw err('malformed', `unknown type-def kind ${t.kind}`);
}
function methodTree(m) {
    return [m.id, m.name, typeRefTree(m.input), typeRefTree(m.output), [...m.errors], m.flags, annotationsTree(m.annotations)];
}
function serviceTree(s) {
    return [s.id, s.name, s.methods.map(methodTree), annotationsTree(s.annotations)];
}
function sigilTree(s) {
    return [s.id, s.name, s.kind, annotationsTree(s.annotations)];
}
export function facetTree(f) {
    return [
        f.id,
        f.name,
        f.version,
        f.types.map(typeDefTree),
        f.services.map(serviceTree),
        f.sigils.map(sigilTree),
        f.implements ?? null,
        f.retired.map(([s, id]) => [s, id]),
        annotationsTree(f.annotations),
    ];
}
export function interfaceTree(i) {
    return [i.name, i.version, i.types.map(typeDefTree), i.services.map(serviceTree), i.sigils.map(sigilTree)];
}
/**
 * A schema as it goes on the wire (6.2): a facet with the same definition
 * (facet hash) as one listed before it is written as a facet reference
 * [id, name, same_as] to the first such facet.
 */
export function schemaTree(s) {
    const first = new Map();
    const facets = s.facets.map((f) => {
        const h = hexOf(facetHash(f));
        const same = first.get(h);
        if (same !== undefined)
            return [f.id, f.name, same];
        first.set(h, f.id);
        return facetTree(f);
    });
    return [s.format, s.name, s.version, facets, annotationsTree(s.annotations)];
}
/** Finds, by facet hash, a facet of the schema at the current point of a delta. */
class DefIndex {
    byHash = new Map();
    byId = new Map();
    constructor(base) {
        for (const f of base?.facets ?? [])
            this.add(f);
    }
    find(f) {
        return this.byHash.get(hexOf(facetHash(f)));
    }
    add(f) {
        const h = hexOf(facetHash(f));
        this.byId.set(f.id, h);
        if (!this.byHash.has(h))
            this.byHash.set(h, f.id);
    }
    remove(id) {
        const h = this.byId.get(id);
        if (h === undefined)
            return;
        this.byId.delete(id);
        if (this.byHash.get(h) !== id)
            return;
        this.byHash.delete(h);
        for (const [other, oh] of this.byId) {
            if (oh === h) {
                this.byHash.set(h, other);
                break;
            }
        }
    }
}
/**
 * A delta as it goes on the wire: a put whose facet has the definition of a
 * facet in the schema at that point (base, if given, with the delta's
 * earlier operations applied) is written as a facet reference (6.6).
 */
export function deltaTree(d, base) {
    const defs = new DefIndex(base);
    return d.map((op) => {
        switch (op.op) {
            case 'put': {
                defs.remove(op.facet.id);
                const same = defs.find(op.facet);
                defs.add(op.facet);
                return same === undefined ? [0, facetTree(op.facet)] : [0, [op.facet.id, op.facet.name, same]];
            }
            case 'remove':
                defs.remove(op.facetId);
                return [1, op.facetId];
            case 'annotations':
                return [2, annotationsTree(op.annotations)];
            case 'version':
                return [3, op.version];
        }
        throw err('unknown_delta_op', `delta op ${op.op}`);
    });
}
/** Encodes a schema as it is (list order kept; maps in deterministic order). */
export function encodeSchema(s) {
    return encode(schemaTree(s));
}
export function encodeFacet(f) {
    return encode(facetTree(f));
}
export function encodeInterface(i) {
    return encode(interfaceTree(i));
}
/** Encodes a delta to be applied to base (see deltaTree). */
export function encodeDelta(d, base) {
    return encode(deltaTree(d, base));
}
export function encodeTypeRef(t) {
    return encode(typeRefTree(t));
}
// --- decoding from the generic tree
function arr(v, what, ...want) {
    if (!Array.isArray(v))
        throw err('malformed', `${what}: expected an array`);
    if (want.length && !want.includes(v.length))
        throw err('malformed', `${what}: array of ${v.length} elements, want ${want.join(' or ')}`);
    return v;
}
function uintOf(v, what) {
    if (typeof v === 'number' && Number.isInteger(v) && v >= 0)
        return v;
    if (typeof v === 'bigint')
        throw err('malformed', `${what}: ${v} is beyond 2^53 - 1`);
    throw err('malformed', `${what}: expected a uint`);
}
function textOf(v, what) {
    if (typeof v !== 'string')
        throw err('malformed', `${what}: expected a text string`);
    return v;
}
function annotationsOf(v, what) {
    if (!(v instanceof Map))
        throw err('malformed', `${what}: expected a map`);
    const out = {};
    for (const [k, x] of v) {
        if (typeof k !== 'string')
            throw err('malformed', `${what}: keys must be text`);
        Object.defineProperty(out, k, { value: x, enumerable: true, writable: true, configurable: true });
    }
    return out;
}
export function typeRefOf(v) {
    if (typeof v === 'number')
        return uintOf(v, 'type-ref');
    if (typeof v === 'bigint')
        throw err('malformed', `type-ref: ${v} is beyond 2^53 - 1`);
    if (!Array.isArray(v))
        throw err('malformed', 'type-ref: expected a uint or an array');
    if (v.length === 0)
        throw err('bad_type_ref', 'empty type-ref');
    const op = uintOf(v[0], 'type-ref form');
    const arity = { 0: 2, 1: 3, 2: 2, 3: 2, 4: 1 };
    if (arity[op] !== v.length)
        throw err('bad_type_ref', `type-ref form ${op} with ${v.length} elements`);
    switch (op) {
        case 0:
        case 2:
        case 3:
            return [op, typeRefOf(v[1])];
        case 1:
            return [1, typeRefOf(v[1]), typeRefOf(v[2])];
        default:
            return [4];
    }
}
function fieldsOf(v, what) {
    return arr(v, what).map((x) => {
        const f = arr(x, 'field', 5);
        return {
            tag: uintOf(f[0], 'field tag'),
            name: textOf(f[1], 'field name'),
            type: typeRefOf(f[2]),
            flags: uintOf(f[3], 'field flags'),
            annotations: annotationsOf(f[4], 'field annotations'),
        };
    });
}
function typeDefOf(v) {
    const t = arr(v, 'type-def', 5, 6);
    const k = uintOf(t[0], 'type-def kind');
    const kind = KIND_BY_CODE[k];
    if (!kind)
        throw err('malformed', `unknown type-def kind ${k}`);
    const want = kind === 'struct' ? 6 : 5;
    if (t.length !== want)
        throw err('malformed', `${kind} type-def has ${t.length} elements, want ${want}`);
    const id = uintOf(t[1], 'type id');
    const name = textOf(t[2], 'type name');
    switch (kind) {
        case 'struct':
            return { kind, id, name, fields: fieldsOf(t[3], 'fields'), flags: uintOf(t[4], 'struct flags'), annotations: annotationsOf(t[5], 'type annotations') };
        case 'union':
            return { kind, id, name, variants: fieldsOf(t[3], 'variants'), annotations: annotationsOf(t[4], 'type annotations') };
        case 'enum':
            return { kind, id, name, values: arr(t[3], 'enum values').map((x) => uintOf(x, 'enum value')), annotations: annotationsOf(t[4], 'type annotations') };
        default:
            return { kind: 'alias', id, name, target: typeRefOf(t[3]), annotations: annotationsOf(t[4], 'type annotations') };
    }
}
function methodOf(v) {
    const m = arr(v, 'method', 7);
    return {
        id: uintOf(m[0], 'method id'),
        name: textOf(m[1], 'method name'),
        input: typeRefOf(m[2]),
        output: typeRefOf(m[3]),
        errors: arr(m[4], 'method errors').map((x) => uintOf(x, 'method error')),
        flags: uintOf(m[5], 'method flags'),
        annotations: annotationsOf(m[6], 'method annotations'),
    };
}
function serviceOf(v) {
    const s = arr(v, 'service', 4);
    return {
        id: uintOf(s[0], 'service id'),
        name: textOf(s[1], 'service name'),
        methods: arr(s[2], 'methods').map(methodOf),
        annotations: annotationsOf(s[3], 'service annotations'),
    };
}
function sigilOf(v) {
    const s = arr(v, 'sigil', 4);
    return { id: uintOf(s[0], 'sigil id'), name: textOf(s[1], 'sigil name'), kind: uintOf(s[2], 'sigil kind'), annotations: annotationsOf(s[3], 'sigil annotations') };
}
export function facetOf(v) {
    const f = arr(v, 'facet', 9);
    const impl = f[6];
    if (impl !== null && !(impl instanceof Uint8Array))
        throw err('malformed', 'implements: expected bytes or null');
    return {
        id: uintOf(f[0], 'facet id'),
        name: textOf(f[1], 'facet name'),
        version: textOf(f[2], 'facet version'),
        types: arr(f[3], 'types').map(typeDefOf),
        services: arr(f[4], 'services').map(serviceOf),
        sigils: arr(f[5], 'sigils').map(sigilOf),
        implements: impl,
        retired: arr(f[7], 'retired').map((x) => {
            const r = arr(x, 'retired entry', 2);
            return [uintOf(r[0], 'retired space'), uintOf(r[1], 'retired id')];
        }),
        annotations: annotationsOf(f[8], 'facet annotations'),
    };
}
export function interfaceOf(v) {
    const i = arr(v, 'interface', 5);
    return {
        name: textOf(i[0], 'interface name'),
        version: textOf(i[1], 'interface version'),
        types: arr(i[2], 'types').map(typeDefOf),
        services: arr(i[3], 'services').map(serviceOf),
        sigils: arr(i[4], 'sigils').map(sigilOf),
    };
}
/** A facet or a facet reference [id, name, same_as] (6.2). */
function facetOrRef(v) {
    if (Array.isArray(v) && v.length === 3) {
        return { id: uintOf(v[0], 'facet id'), name: textOf(v[1], 'facet name'), same: uintOf(v[2], 'same_as') };
    }
    return facetOf(v);
}
/** The facet a reference stands for: the definition of src, sealed, under another ID and name. */
function resolveRef(list, i, id, name) {
    if (!sealedBody(list[i]))
        list[i] = { ...sealFacet(list[i]) };
    return { ...list[i], id, name };
}
export function schemaOf(v) {
    const s = arr(v, 'schema', 5);
    const format = uintOf(s[0], 'schema format');
    if (format !== SCHEMA_FORMAT)
        throw err('unsupported_format', `schema format ${format}, want ${SCHEMA_FORMAT}`);
    const facets = [];
    const at = new Map();
    for (const x of arr(s[3], 'facets')) {
        const f = facetOrRef(x);
        let g;
        if ('same' in f) {
            const i = at.get(f.same);
            if (i === undefined)
                throw err('unknown_facet', `facet ${f.id} refers to facet ${f.same}, which is not listed before it`);
            g = resolveRef(facets, i, f.id, f.name);
        }
        else {
            g = f;
        }
        at.set(g.id, facets.length);
        facets.push(g);
    }
    return {
        format,
        name: textOf(s[1], 'schema name'),
        version: textOf(s[2], 'schema version'),
        facets,
        annotations: annotationsOf(s[4], 'schema annotations'),
    };
}
/**
 * Decodes a delta tree. A facet reference resolves against the schema as it
 * stands at that point: base (if given) with the delta's earlier operations
 * applied (6.6).
 */
export function deltaOf(v, base) {
    const cur = base ? base.facets.slice() : [];
    const at = new Map(cur.map((f, i) => [f.id, i]));
    return arr(v, 'delta').map((x) => {
        const o = arr(x, 'delta-op', 2);
        const op = uintOf(o[0], 'delta-op kind');
        switch (op) {
            case 0: {
                const f = facetOrRef(o[1]);
                let g;
                if ('same' in f) {
                    const i = at.get(f.same);
                    if (i === undefined)
                        throw err('unknown_facet', `facet ${f.id} refers to facet ${f.same}, which is not in the schema`);
                    g = resolveRef(cur, i, f.id, f.name);
                }
                else {
                    g = f;
                }
                const j = at.get(g.id);
                if (j !== undefined)
                    cur[j] = g;
                else {
                    at.set(g.id, cur.length);
                    cur.push(g);
                }
                return { op: 'put', facet: g };
            }
            case 1: {
                const id = uintOf(o[1], 'removed facet id');
                at.delete(id);
                return { op: 'remove', facetId: id };
            }
            case 2:
                return { op: 'annotations', annotations: annotationsOf(o[1], 'delta annotations') };
            case 3:
                return { op: 'version', version: textOf(o[1], 'delta version') };
        }
        throw err('unknown_delta_op', `delta op ${op}`);
    });
}
function decodeDoc(b, o = {}) {
    if (o.maxBytes && b.length > o.maxBytes)
        throw err('too_large', `document of ${b.length} bytes exceeds the limit of ${o.maxBytes}`);
    try {
        const opts = { maxDepth: o.maxDepth ?? 64 };
        return decode(b, opts);
    }
    catch (e) {
        if (e instanceof CborError)
            throw err('malformed', e.message);
        throw e;
    }
}
/** Decodes a schema document (a leading tag 55799 is skipped). Does not validate; see validateSchema. */
export function decodeSchema(b, o = {}) {
    return schemaOf(decodeDoc(stripSelfDescribed(b), o));
}
export function decodeFacet(b) {
    return facetOf(decodeDoc(b));
}
export function decodeInterface(b) {
    return interfaceOf(decodeDoc(b));
}
/** Decodes a delta to be applied to base, against which its facet references resolve. */
export function decodeDelta(b, base) {
    return deltaOf(decodeDoc(b), base);
}
// ---------------------------------------------------------------------------
// Copies and canonical form (6.6)
// ---------------------------------------------------------------------------
function cloneRef(t) {
    return typeof t === 'number' ? t : t.map((x, i) => (i === 0 ? x : cloneRef(x)));
}
const cloneAnn = (a) => ({ ...(a ?? {}) });
const cloneField = (f) => ({ ...f, type: cloneRef(f.type), annotations: cloneAnn(f.annotations) });
export function cloneTypeDef(t) {
    switch (t.kind) {
        case 'struct':
            return { ...t, fields: t.fields.map(cloneField), annotations: cloneAnn(t.annotations) };
        case 'union':
            return { ...t, variants: t.variants.map(cloneField), annotations: cloneAnn(t.annotations) };
        case 'enum':
            return { ...t, values: [...t.values], annotations: cloneAnn(t.annotations) };
        case 'alias':
            return { ...t, target: cloneRef(t.target), annotations: cloneAnn(t.annotations) };
    }
}
export function cloneMethod(m) {
    return { ...m, input: cloneRef(m.input), output: cloneRef(m.output), errors: [...m.errors], annotations: cloneAnn(m.annotations) };
}
function cloneService(s) {
    return { ...s, methods: s.methods.map(cloneMethod), annotations: cloneAnn(s.annotations) };
}
const cloneSigil = (s) => ({ ...s, annotations: cloneAnn(s.annotations) });
export function cloneFacet(f) {
    return {
        ...f,
        types: f.types.map(cloneTypeDef),
        services: f.services.map(cloneService),
        sigils: f.sigils.map(cloneSigil),
        implements: f.implements ? f.implements.slice() : null,
        retired: f.retired.map(([a, b]) => [a, b]),
        annotations: cloneAnn(f.annotations),
    };
}
export function cloneSchema(s) {
    return { ...s, facets: s.facets.map(cloneFacet), annotations: cloneAnn(s.annotations) };
}
const byId = (a, b) => a.id - b.id;
const byTag = (a, b) => a.tag - b.tag;
const num = (a, b) => a - b;
function sortDefs(types, services, sigils) {
    types.sort(byId);
    for (const t of types) {
        if (t.kind === 'struct')
            t.fields.sort(byTag);
        else if (t.kind === 'union')
            t.variants.sort(byTag);
        else if (t.kind === 'enum')
            t.values.sort(num);
    }
    services.sort(byId);
    for (const s of services) {
        s.methods.sort(byId);
        for (const m of s.methods)
            m.errors.sort(num);
    }
    sigils.sort(byId);
}
const bodies = new WeakMap(); // keyed by the shared types array
const liveBodies = new Map();
const reaper = new FinalizationRegistry((key) => {
    if (!liveBodies.get(key)?.deref())
        liveBodies.delete(key);
});
const hexOf = (b) => Array.from(b, (x) => x.toString(16).padStart(2, '0')).join('');
/** The body of a sealed facet whose definition fields are still the body's. */
function sealedBody(f) {
    const b = bodies.get(f.types);
    if (!b)
        return undefined;
    const d = b.def;
    return d.services === f.services && d.sigils === f.sigils && d.retired === f.retired && d.annotations === f.annotations &&
        d.implements === f.implements && d.version === f.version
        ? b
        : undefined;
}
/** Whether a facet is sealed (see sealFacet). */
export function isSealed(f) {
    return sealedBody(f) !== undefined;
}
/**
 * Returns the facet sealed: canonical, with a definition shared by every
 * sealed facet that has the same facet hash, so a schema that lists one
 * definition many times holds it once, and its hash and validity are
 * computed once. A sealed facet's id and name may change on a copy; its
 * definition must not be modified (cloneFacet returns a modifiable copy).
 */
export function sealFacet(f) {
    if (sealedBody(f))
        return f;
    const def = { ...canonicalFacet(f), id: 0, name: '' };
    const hash = hashBytes(encode(facetTree(def)));
    const key = hexOf(hash);
    let b = liveBodies.get(key)?.deref();
    if (!b) {
        b = { hash, def };
        liveBodies.set(key, new WeakRef(b));
        reaper.register(b, key);
        bodies.set(def.types, b);
    }
    return { ...b.def, id: f.id, name: f.name };
}
/** A sorted deep copy of the facet (6.6); for a sealed facet, a copy sharing its definition. */
export function canonicalFacet(f) {
    if (sealedBody(f))
        return { ...f };
    const c = cloneFacet(f);
    sortDefs(c.types, c.services, c.sigils);
    c.retired.sort((a, b) => a[0] - b[0] || a[1] - b[1]);
    return c;
}
export function canonicalInterface(i) {
    const c = { ...i, types: i.types.map(cloneTypeDef), services: i.services.map(cloneService), sigils: i.sigils.map(cloneSigil) };
    sortDefs(c.types, c.services, c.sigils);
    return c;
}
/** A sorted deep copy of the schema, facets sorted by ID. */
export function canonicalSchema(s) {
    const c = { ...s, facets: s.facets.map(canonicalFacet), annotations: cloneAnn(s.annotations) };
    c.facets.sort(byId);
    return c;
}
/** The Core Deterministic Encoding of the canonical facet. */
export function facetCanonicalBytes(f) {
    return encode(facetTree(canonicalFacet(f)));
}
/** What a facet hash covers: the canonical facet with id 0 and name "". */
export function facetHashInput(f) {
    const c = canonicalFacet(f);
    c.id = 0;
    c.name = '';
    return encode(facetTree(c));
}
/** 0x01 || SHA-256(b). */
export function hashBytes(b) {
    const out = new Uint8Array(33);
    out[0] = 0x01;
    out.set(sha256(b), 1);
    return out;
}
export function facetHash(f) {
    return sealedBody(f)?.hash ?? hashBytes(facetHashInput(f));
}
export function interfaceCanonicalBytes(i) {
    return encode(interfaceTree(canonicalInterface(i)));
}
export function interfaceHash(i) {
    return hashBytes(interfaceCanonicalBytes(i));
}
export function schemaCanonicalBytes(s) {
    return encode(schemaTree(canonicalSchema(s)));
}
/** [format, name, version, [* [facet_id, facet_name, facet_hash]], annotations], facets sorted by ID. */
export function schemaHashInputTree(s) {
    const c = canonicalSchema(s);
    return [c.format, c.name, c.version, c.facets.map((f) => [f.id, f.name, facetHash(f)]), annotationsTree(c.annotations)];
}
export function schemaHashInput(s) {
    return encode(schemaHashInputTree(s));
}
export function schemaHash(s) {
    return hashBytes(schemaHashInput(s));
}
// ---------------------------------------------------------------------------
// Names (6.1)
// ---------------------------------------------------------------------------
const NODE_ID = /^[a-z0-9-]+(\.[a-z0-9-]+)*$/;
/** [a-z0-9-]+(\.[a-z0-9-]+)*: node IDs, facet names and module ids. */
export function isNodeId(s) {
    return NODE_ID.test(s);
}
/** A facet name: the node-ID grammar, optionally prefixed with "<peer-id>/" by a hub (10.8). */
export function isFacetName(s) {
    const i = s.indexOf('/');
    if (i < 0)
        return isNodeId(s);
    return isNodeId(s.slice(0, i)) && isNodeId(s.slice(i + 1));
}
export function isAscii(s) {
    for (let i = 0; i < s.length; i++)
        if (s.charCodeAt(i) >= 0x80)
            return false;
    return true;
}
// ---------------------------------------------------------------------------
// Validation
// ---------------------------------------------------------------------------
function annFloat(a) {
    return Object.values(a ?? {}).some(containsFloat);
}
function defsHaveFloat(types, services, sigils) {
    for (const t of types) {
        if (annFloat(t.annotations))
            return true;
        for (const f of members(t))
            if (annFloat(f.annotations))
                return true;
    }
    for (const s of services) {
        if (annFloat(s.annotations))
            return true;
        for (const m of s.methods)
            if (annFloat(m.annotations))
                return true;
    }
    return sigils.some((s) => annFloat(s.annotations));
}
function checkAsciiNames(where, types, services, sigils) {
    const bad = (kind, n) => err('invalid_name', `${where}: ${kind} name ${JSON.stringify(n)} is not ASCII`);
    for (const t of types) {
        if (!isAscii(t.name))
            throw bad('type', t.name);
        for (const f of members(t))
            if (!isAscii(f.name))
                throw bad('field or variant', f.name);
    }
    for (const s of services) {
        if (!isAscii(s.name))
            throw bad('service', s.name);
        for (const m of s.methods)
            if (!isAscii(m.name))
                throw bad('method', m.name);
    }
    for (const s of sigils)
        if (!isAscii(s.name))
            throw bad('sigil', s.name);
}
/** Reports whether [4] is reachable from r, following the facet's types (tombstones excepted). */
export function reachesByteStream(r, types, seen = new Set()) {
    if (typeof r !== 'number') {
        switch (r[0]) {
            case 4:
                return true;
            case 1:
                return reachesByteStream(r[1], types, seen) || reachesByteStream(r[2], types, seen);
            default:
                return reachesByteStream(r[1], types, seen);
        }
    }
    const t = types.get(r);
    if (!t || seen.has(r))
        return false;
    seen.add(r);
    if (t.kind === 'alias')
        return reachesByteStream(t.target, types, seen);
    return members(t).some((f) => !isRemoved(f) && reachesByteStream(f.type, types, seen));
}
/** Whether a method half with this type must end with End: a stream, or [4] reachable. */
export function needsEnd(r, types) {
    return isStream(r) || reachesByteStream(r, types);
}
function validateDefs(where, types, services, sigils, retired) {
    checkAsciiNames(where, types, services, sigils);
    const ret = new Set();
    for (const [sp, id] of retired) {
        if (sp > Space.sigil)
            throw err('bad_retired_entry', `${where}: retired space ${sp}`);
        ret.add(`${sp}:${id}`);
    }
    const isRet = (sp, id) => ret.has(`${sp}:${id}`);
    const ix = { types: new Map(), sigils: new Map(), methods: new Map(), services: new Map() };
    for (const t of types) {
        if (t.id < FIRST_FREE_TYPE_ID)
            throw err('reserved_id', `${where}: type ${t.id} is reserved`);
        if (ix.types.has(t.id))
            throw err('duplicate_id', `${where}: type ${t.id}`);
        if (isRet(Space.type, t.id))
            throw err('retired_id_reused', `${where}: type ${t.id} is retired`);
        if (!(t.kind in KIND_CODES))
            throw err('malformed', `${where}: type ${t.id} has an unknown kind`);
        ix.types.set(t.id, t);
    }
    for (const s of sigils) {
        if (s.id < FIRST_FREE_SIGIL)
            throw err('reserved_id', `${where}: sigil ${s.id} is reserved`);
        if (ix.sigils.has(s.id))
            throw err('duplicate_id', `${where}: sigil ${s.id}`);
        if (isRet(Space.sigil, s.id))
            throw err('retired_id_reused', `${where}: sigil ${s.id} is retired`);
        if (s.kind > SigilKind.symbol)
            throw err('bad_sigil_kind', `${where}: sigil ${s.id} has kind ${s.kind}`);
        ix.sigils.set(s.id, s);
    }
    // Sigil names are unique within a facet or interface (6.5).
    const sigilNames = new Set();
    for (const s of sigils) {
        if (sigilNames.has(s.name))
            throw err('duplicate_sigil_name', `${where}: sigil ${s.id} is named ${JSON.stringify(s.name)} like another`);
        sigilNames.add(s.name);
    }
    for (const s of services) {
        if (ix.services.has(s.id))
            throw err('duplicate_id', `${where}: service ${s.id}`);
        if (isRet(Space.service, s.id))
            throw err('retired_id_reused', `${where}: service ${s.id} is retired`);
        ix.services.set(s.id, s);
        for (const m of s.methods) {
            if (ix.methods.has(m.id))
                throw err('duplicate_id', `${where}: method ${m.id} appears twice`);
            if (isRet(Space.method, m.id))
                throw err('retired_id_reused', `${where}: method ${m.id} is retired`);
            ix.methods.set(m.id, m);
        }
    }
    const checkRef = (r, at, top) => {
        if (typeof r === 'number') {
            if (r >= 12 && r <= 31)
                throw err('reserved_type_id', `${at} references type ${r}; TypeIds 12-31 are reserved for later built-ins`);
            if (r <= MAX_BUILTIN_TYPE || ix.types.has(r))
                return;
            throw err('dangling_reference', `${at} references type ${r}, not defined in this facet`);
        }
        switch (r[0]) {
            case 0:
            case 2:
                checkRef(r[1], at, false);
                return;
            case 1:
                checkRef(r[1], at, false);
                checkRef(r[2], at, false);
                return;
            case 3:
                if (!top)
                    throw err('stream_type_misplaced', `${at}: [3, T] is only allowed as a method's whole input or output`);
                checkRef(r[1], at, false);
                return;
            case 4:
                return;
        }
        throw err('bad_type_ref', at);
    };
    const enumOf = new Map(); // kind-0 sigil -> the enum listing it
    for (const t of types) {
        const at = `${where}: type ${t.id}`;
        if (t.kind === 'struct' || t.kind === 'union') {
            const tags = new Set();
            for (const f of members(t)) {
                if (tags.has(f.tag))
                    throw err('duplicate_id', `${at}: tag ${f.tag} appears twice`);
                tags.add(f.tag);
                if (isRemoved(f))
                    continue;
                checkRef(f.type, at, false);
            }
        }
        else if (t.kind === 'enum') {
            const seen = new Set();
            for (const v of t.values) {
                if (seen.has(v))
                    throw err('duplicate_id', `${at} lists sigil ${v} twice`);
                seen.add(v);
                const s = ix.sigils.get(v);
                if (!s || s.kind !== SigilKind.enumValue)
                    throw err('dangling_reference', `${at} lists sigil ${v}, not a kind-0 sigil of this facet`);
                // A kind-0 sigil is a value of exactly one enum (6.5).
                const other = enumOf.get(v);
                if (other !== undefined)
                    throw err('sigil_in_two_enums', `${at} lists sigil ${v}, a value of type ${other} too`);
                enumOf.set(v, t.id);
            }
        }
        else {
            checkRef(t.target, at, false);
        }
    }
    for (const s of services) {
        for (const m of s.methods) {
            const at = `${where}: method ${m.id}`;
            checkRef(m.input, at, true);
            checkRef(m.output, at, true);
            for (const e of m.errors) {
                if (e < 32)
                    continue;
                const sg = ix.sigils.get(e);
                if (!sg || sg.kind !== SigilKind.error)
                    throw err('dangling_reference', `${at} lists error ${e}, not a kind-1 sigil of this facet`);
            }
            if (m.flags & MethodFlags.notification) {
                if (m.output !== T.unit)
                    throw err('invalid_notification', `${at}: a notification (flag 0x2) must have output unit`);
                if (reachesByteStream(m.input, ix.types))
                    throw err('invalid_notification', `${at}: a notification (flag 0x2) must not have [4] in its input`);
            }
            if (needsEnd(m.input, ix.types) && !(m.flags & MethodFlags.inputEnds)) {
                throw err('missing_end_flag', `${at}: input is a stream or reaches [4], so flag 0x8 is required`);
            }
            if (needsEnd(m.output, ix.types) && !(m.flags & MethodFlags.outputEnds)) {
                throw err('missing_end_flag', `${at}: output is a stream or reaches [4], so flag 0x10 is required`);
            }
        }
    }
    return ix;
}
function validateFacetIndex(f) {
    const b = sealedBody(f);
    if (b && isFacetName(f.name)) {
        if (!b.checked) {
            try {
                b.checked = { index: checkFacet({ ...b.def, name: 'x' }) };
            }
            catch (e) {
                b.checked = { error: e };
            }
        }
        if (b.checked.index)
            return b.checked.index;
    }
    return checkFacet(f); // also reports an invalid sealed facet under its own ID
}
function checkFacet(f) {
    const where = `facet ${f.id}`;
    if (annFloat(f.annotations) || defsHaveFloat(f.types, f.services, f.sigils))
        throw err('float_in_canonical_data', `${where} contains a float`);
    if (!isFacetName(f.name))
        throw err('invalid_name', `${where}: facet name ${JSON.stringify(f.name)} does not match the facet-name grammar`);
    return validateDefs(where, f.types, f.services, f.sigils, f.retired);
}
/** Checks one facet on its own (no floats, name grammar, definitions); not the facet-ID rules. */
export function validateFacet(f) {
    validateFacetIndex(f);
}
/** Checks an interface: its definitions, and that it holds exactly what its services reach (6.5). */
export function validateInterface(i) {
    if (defsHaveFloat(i.types, i.services, i.sigils))
        throw err('float_in_canonical_data', 'interface contains a float');
    const ix = validateDefs('interface', i.types, i.services, i.sigils, []);
    const seenT = new Set();
    const seenS = new Set();
    const walk = (r) => {
        if (typeof r !== 'number') {
            if (r[0] === 4)
                return;
            if (r[0] === 1) {
                walk(r[1]);
                walk(r[2]);
                return;
            }
            walk(r[1]);
            return;
        }
        const t = ix.types.get(r);
        if (!t || seenT.has(r))
            return;
        seenT.add(r);
        if (t.kind === 'enum')
            for (const v of t.values)
                seenS.add(v);
        else if (t.kind === 'alias')
            walk(t.target);
        else
            for (const f of members(t))
                if (!isRemoved(f))
                    walk(f.type);
    };
    for (const m of ix.methods.values()) {
        walk(m.input);
        walk(m.output);
        for (const e of m.errors)
            seenS.add(e);
    }
    for (const t of i.types)
        if (!seenT.has(t.id))
            throw err('interface_not_closed', `type ${t.id} is not reached from the interface's services`);
    for (const s of i.sigils)
        if (!seenS.has(s.id))
            throw err('interface_not_closed', `sigil ${s.id} is not reached from the interface's services`);
}
/**
 * Checks a received schema document (6.6 rule 3, 6.1): the format, no floats,
 * facets listed sorted by ID (unless allowUnsorted), unique facet IDs and
 * names, no reserved facet ID but 1, facet 1 matching sparrow.web, and every
 * facet valid.
 */
function checkOrder(s) {
    for (let i = 1; i < s.facets.length; i++) {
        const a = s.facets[i - 1].id;
        const b = s.facets[i].id;
        if (a === b)
            throw err('duplicate_facet_id', `facet ${b}`);
        if (a > b)
            throw err('facets_not_sorted', `facet ${b} listed after facet ${a}`);
    }
}
export function validateSchema(s, o = {}) {
    if (s.format !== SCHEMA_FORMAT)
        throw err('unsupported_format', `schema format ${s.format}, want ${SCHEMA_FORMAT}`);
    if (annFloat(s.annotations))
        throw err('float_in_canonical_data', 'schema contains a float');
    for (const f of s.facets) {
        if (sealedBody(f))
            continue; // checked once with the definition (validateFacet)
        if (annFloat(f.annotations) || defsHaveFloat(f.types, f.services, f.sigils))
            throw err('float_in_canonical_data', 'schema contains a float');
    }
    if (!o.allowUnsorted) {
        for (let i = 1; i < s.facets.length; i++) {
            const a = s.facets[i - 1].id;
            const b = s.facets[i].id;
            if (a === b)
                throw err('duplicate_facet_id', `facet ${b}`);
            if (a > b)
                throw err('facets_not_sorted', `facet ${b} listed after facet ${a}`);
        }
    }
    const ids = new Set();
    const names = new Set();
    for (const f of s.facets) {
        if (ids.has(f.id))
            throw err('duplicate_facet_id', `facet ${f.id}`);
        if (names.has(f.name))
            throw err('duplicate_facet_name', JSON.stringify(f.name));
        ids.add(f.id);
        names.add(f.name);
        if (f.id < FIRST_FREE_FACET_ID && f.id !== WEB_FACET_ID) {
            throw err('reserved_facet_id', `facet ${f.id} (${JSON.stringify(f.name)}): IDs 0 and 2-15 MUST NOT appear`);
        }
        if (f.id === WEB_FACET_ID && !isWebFacet(f)) {
            throw err('facet1_mismatch', 'facet 1 does not match the definition of sparrow.web by name and facet hash');
        }
        validateFacet(f);
    }
}
/** The deepest type-reference nesting in a schema (servers MAY reject client schemas above 32). */
export function schemaDepth(s) {
    let max = 0;
    const ref = (r, d) => {
        if (d > max)
            max = d;
        if (typeof r !== 'number')
            for (let i = 1; i < r.length; i++)
                ref(r[i], d + 1);
    };
    for (const f of s.facets) {
        for (const t of f.types) {
            for (const x of members(t))
                ref(x.type, 1);
            if (t.kind === 'alias')
                ref(t.target, 1);
        }
        for (const sv of f.services) {
            for (const m of sv.methods) {
                ref(m.input, 1);
                ref(m.output, 1);
            }
        }
    }
    return max;
}
// ---------------------------------------------------------------------------
// sparrow.web (9.4)
// ---------------------------------------------------------------------------
/** A fresh copy of facet 1, sparrow.web. */
export function webFacet() {
    return {
        id: WEB_FACET_ID,
        name: WEB_FACET_NAME,
        version: '1.0.0',
        types: [],
        services: [
            {
                id: 0,
                name: 'Client',
                methods: [{ id: 0, name: 'moduleRejected', input: [0, T.string], output: T.unit, errors: [], flags: MethodFlags.notification, annotations: {} }],
                annotations: {},
            },
        ],
        sigils: [],
        implements: null,
        retired: [],
        annotations: {},
    };
}
let webHash;
export function webFacetHash() {
    webHash ??= facetHash(webFacet());
    return webHash.slice();
}
export function isWebFacet(f) {
    return f.name === WEB_FACET_NAME && bytesEqual(facetHash(f), webFacetHash());
}
// ---------------------------------------------------------------------------
// Compatibility (6.7)
// ---------------------------------------------------------------------------
function refEqual(a, b) {
    return bytesEqual(encodeTypeRef(a), encodeTypeRef(b));
}
/** Checks that nw may replace old in place (6.7 with 6.6 rule 2). Throws SchemaError. */
export function checkCompatible(old, nw) {
    const id = old.id;
    if (old.name !== nw.name)
        throw err('facet_renamed', `facet ${id}: ${JSON.stringify(old.name)} -> ${JSON.stringify(nw.name)}`);
    const b = sealedBody(old);
    if (b && b === sealedBody(nw)) {
        validateFacet(nw); // the same definition
        return;
    }
    if (major(old.version) !== major(nw.version)) {
        throw err('major_version_changed', `facet ${id}: ${old.version} -> ${nw.version}; a new major version is a new facet`);
    }
    const newRet = new Set(nw.retired.map(([s, x]) => `${s}:${x}`));
    for (const [s, x] of old.retired) {
        if (!newRet.has(`${s}:${x}`))
            throw err('retired_not_carried_over', `facet ${id}: retired [${s}, ${x}] missing`);
    }
    const oi = validateFacetIndex(old);
    const ni = validateFacetIndex(nw);
    const dropped = (sp, x) => {
        if (!newRet.has(`${sp}:${x}`))
            throw err('dropped_id_not_retired', `facet ${id}: [${sp}, ${x}] was removed but is not in retired`);
    };
    const sorted = (m) => [...m.keys()].sort(num);
    for (const tid of sorted(oi.types)) {
        const nt = ni.types.get(tid);
        if (!nt)
            dropped(Space.type, tid);
        else
            typeCompatible(id, oi.types.get(tid), nt);
    }
    for (const sid of sorted(oi.services))
        if (!ni.services.has(sid))
            dropped(Space.service, sid);
    const fixed = MethodFlags.notification | MethodFlags.inputEnds | MethodFlags.outputEnds;
    for (const mid of sorted(oi.methods)) {
        const om = oi.methods.get(mid);
        const nm = ni.methods.get(mid);
        if (!nm) {
            dropped(Space.method, mid);
            continue;
        }
        if (!refEqual(om.input, nm.input) || !refEqual(om.output, nm.output) || (om.flags & fixed) !== (nm.flags & fixed)) {
            throw err('incompatible_change', `facet ${id}: method ${mid} changed input, output or flags 0x2/0x8/0x10`);
        }
    }
    for (const sid of sorted(oi.sigils)) {
        const ns = ni.sigils.get(sid);
        if (!ns)
            dropped(Space.sigil, sid);
        else if (ns.kind !== oi.sigils.get(sid).kind)
            throw err('incompatible_change', `facet ${id}: sigil ${sid} changed kind`);
    }
}
function typeCompatible(fid, ot, nt) {
    const bad = (m) => err('incompatible_change', `facet ${fid}: type ${ot.id}: ${m}`);
    if (ot.kind !== nt.kind)
        throw bad('kind changed');
    if (ot.kind === 'enum' && nt.kind === 'enum') {
        const nv = new Set(nt.values);
        for (const v of ot.values)
            if (!nv.has(v))
                throw bad(`enum value ${v} removed`);
        return;
    }
    if (ot.kind === 'alias' && nt.kind === 'alias') {
        if (!refEqual(ot.target, nt.target))
            throw bad('alias target changed');
        return;
    }
    const isStruct = ot.kind === 'struct';
    if (isStruct && (isSparse(ot) !== isSparse(nt)))
        throw bad('sparse flag changed');
    const newM = new Map(members(nt).map((f) => [f.tag, f]));
    const oldM = new Set();
    for (const of of members(ot)) {
        oldM.add(of.tag);
        const nf = newM.get(of.tag);
        if (!nf)
            throw bad(`tag ${of.tag} disappeared (removed members stay as tombstones)`);
        const oRem = isRemoved(of);
        const nRem = isRemoved(nf);
        if (oRem && !nRem)
            throw bad(`tag ${of.tag} reused after removal`);
        if (oRem && nRem) {
            if (!refEqual(of.type, nf.type) || of.flags !== nf.flags)
                throw bad(`tombstone ${of.tag} changed its type or flags`);
        }
        else if (nRem) {
            if (isStruct && !isOptional(of))
                throw bad(`required field ${of.tag} removed`);
            if (!refEqual(of.type, nf.type))
                throw bad(`tag ${of.tag} changed type as it became a tombstone`);
        }
        else {
            if (!refEqual(of.type, nf.type))
                throw bad(`tag ${of.tag} changed type`);
            if (isStruct && isOptional(of) && !isOptional(nf))
                throw bad(`field ${of.tag} made required`);
            if (isStruct && !isOptional(of) && isOptional(nf))
                throw bad(`required field ${of.tag} made optional`);
        }
    }
    if (isStruct) {
        for (const nf of members(nt)) {
            if (!oldM.has(nf.tag) && !isOptional(nf) && !isRemoved(nf))
                throw bad(`new field ${nf.tag} is required`);
        }
    }
}
// ---------------------------------------------------------------------------
// Interface conformance (6.5)
// ---------------------------------------------------------------------------
function typeShape(t) {
    const c = cloneTypeDef(t);
    sortDefs([c], [], []);
    c.name = '';
    c.annotations = {};
    for (const f of members(c)) {
        f.name = '';
        f.annotations = {};
        if (c.kind === 'struct')
            f.flags &= ~FieldFlags.deprecated;
    }
    return encode(typeDefTree(c));
}
function serviceShape(s) {
    return encode([s.id, '', new Map()]);
}
function methodShape(m) {
    const c = cloneMethod(m);
    c.errors.sort(num);
    c.name = '';
    c.annotations = {};
    c.flags &= ~(MethodFlags.idempotent | MethodFlags.shared);
    return encode(methodTree(c));
}
function sigilShape(s) {
    return encode(sigilTree({ ...s, name: '', annotations: {} }));
}
/**
 * Whether a facet implements an interface: returns the first mismatch as
 * [space, id] (types, then each service followed by its methods, then
 * sigils), or null when it conforms.
 */
export function conforms(f, iface) {
    const fc = canonicalFacet(f);
    const ic = canonicalInterface(iface);
    const ft = typeIndex(fc.types);
    for (const t of ic.types) {
        const x = ft.get(t.id);
        if (!x || !bytesEqual(typeShape(t), typeShape(x)))
            return [Space.type, t.id];
    }
    for (const s of ic.services) {
        const fs = fc.services.find((x) => x.id === s.id);
        if (!fs || !bytesEqual(serviceShape(s), serviceShape(fs)))
            return [Space.service, s.id];
        for (const m of s.methods) {
            const fm = fs.methods.find((x) => x.id === m.id);
            if (!fm || !bytesEqual(methodShape(m), methodShape(fm)))
                return [Space.method, m.id];
        }
    }
    for (const s of ic.sigils) {
        const x = fc.sigils.find((y) => y.id === s.id);
        if (!x || !bytesEqual(sigilShape(s), sigilShape(x)))
            return [Space.sigil, s.id];
    }
    return null;
}
/** Checks a facet's implements claim against an interface. */
export function verifyImplements(f, iface) {
    if (!f.implements)
        return;
    if (!bytesEqual(interfaceHash(iface), f.implements))
        throw err('implements_mismatch', `facet ${f.id} claims another interface`);
    const m = conforms(f, iface);
    if (m)
        throw err('implements_mismatch', `facet ${f.id}: [${m[0]}, ${m[1]}] does not match the interface`);
}
// ---------------------------------------------------------------------------
// Schema state and deltas (6.6)
// ---------------------------------------------------------------------------
/**
 * A peer's schema as tracked within one session: the canonical schema, its
 * epoch, and the last version of every facet removed during the session.
 * Immutable: apply returns a new state.
 */
export class SchemaState {
    schema;
    epoch;
    removed;
    hashCache;
    constructor(s, epoch, removed) {
        this.schema = s;
        this.epoch = epoch;
        this.removed = removed;
    }
    /** Starts tracking a schema at epoch 0; validates it as a received document. */
    static create(s, o = {}) {
        if (!o.allowUnsorted)
            checkOrder(s);
        const c = canonicalSchema(s);
        c.facets = c.facets.map(sealFacet);
        validateSchema(c);
        return new SchemaState(c, 0, new Map());
    }
    get hash() {
        this.hashCache ??= schemaHash(this.schema);
        return this.hashCache;
    }
    /** IDs of facets removed during the session and not added back, sorted. */
    removedFacetIds() {
        return [...this.removed.keys()].sort(num);
    }
    facet(id) {
        return this.schema.facets.find((f) => f.id === id);
    }
    facetByName(name) {
        return this.schema.facets.find((f) => f.name === name);
    }
    /** Applies a delta (compatibility, the re-add rule, validity of the result) at the next epoch. */
    apply(d) {
        const removed = new Map(this.removed);
        const s = { ...this.schema, facets: this.schema.facets.slice(), annotations: { ...this.schema.annotations } };
        for (const op of d) {
            switch (op.op) {
                case 'put': {
                    const f = sealFacet(op.facet);
                    const i = s.facets.findIndex((x) => x.id === f.id);
                    if (i >= 0) {
                        checkCompatible(s.facets[i], f);
                        s.facets[i] = f;
                        break;
                    }
                    const last = removed.get(f.id);
                    if (last) {
                        if (last.name !== f.name || major(last.version) !== major(f.version)) {
                            throw err('removed_facet_mismatch', `facet ${f.id} was ${JSON.stringify(last.name)} ${last.version}; it may only come back with the same name and major version`);
                        }
                        checkCompatible(last, f);
                        removed.delete(f.id);
                    }
                    s.facets.push(f);
                    break;
                }
                case 'remove': {
                    const i = s.facets.findIndex((x) => x.id === op.facetId);
                    if (i < 0)
                        throw err('unknown_facet', `facet ${op.facetId}`);
                    removed.set(op.facetId, s.facets[i]);
                    s.facets.splice(i, 1);
                    break;
                }
                case 'annotations':
                    s.annotations = { ...op.annotations };
                    break;
                case 'version':
                    s.version = op.version;
                    break;
                default:
                    throw err('unknown_delta_op', `delta op ${op.op}`);
            }
        }
        const c = canonicalSchema(s);
        validateSchema(c);
        return new SchemaState(c, this.epoch + 1, removed);
    }
    /** Applies a SchemaUpdate: the epoch must be the next one and the new hash must match. */
    applyUpdate(epoch, hash, d) {
        if (epoch !== this.epoch + 1)
            throw err('epoch_mismatch', `epoch ${epoch} after ${this.epoch}`);
        const n = this.apply(d);
        if (!bytesEqual(n.hash, hash))
            throw err('hash_mismatch', 'the schema hash after the delta differs from the update');
        return n;
    }
}
/** A delta turning old into nw: removals, then added or changed facets, then annotations and version. */
export function diff(old, nw) {
    const oc = canonicalSchema(old);
    const nc = canonicalSchema(nw);
    const om = new Map(oc.facets.map((f) => [f.id, f]));
    const nm = new Set(nc.facets.map((f) => f.id));
    const d = [];
    for (const f of oc.facets)
        if (!nm.has(f.id))
            d.push({ op: 'remove', facetId: f.id });
    for (const f of nc.facets) {
        const of = om.get(f.id);
        if (of) {
            const b = sealedBody(f);
            if (b && b === sealedBody(of) ? of.name === f.name : bytesEqual(facetCanonicalBytes(of), facetCanonicalBytes(f)))
                continue;
        }
        d.push({ op: 'put', facet: sealedBody(f) ? { ...f } : cloneFacet(f) });
    }
    if (!bytesEqual(encode(annotationsTree(oc.annotations)), encode(annotationsTree(nc.annotations)))) {
        d.push({ op: 'annotations', annotations: { ...nc.annotations } });
    }
    if (oc.version !== nc.version)
        d.push({ op: 'version', version: nc.version });
    return d;
}
/** A required field (tags follow the previous one unless set). */
export function field(name, type, opts = {}) {
    return { name, type, tag: opts.tag, annotations: opts.annotations, flags: opts.deprecated ? FieldFlags.deprecated : 0 };
}
/** An optional field. */
export function optionalField(name, type, opts = {}) {
    return { ...field(name, type, opts), flags: FieldFlags.optional | (opts.deprecated ? FieldFlags.deprecated : 0) };
}
/** A union variant. */
export function variant(name, type = T.unit, opts = {}) {
    return { name, type, tag: opts.tag, annotations: opts.annotations, flags: 0 };
}
/**
 * Builds a facet. IDs are assigned in order (types and sigils from 64,
 * services and methods from 0) unless fixed; keep the order stable, or fix
 * the IDs, so they stay stable across restarts (6.6).
 */
export class FacetBuilder {
    f;
    nextType = FIRST_FREE_TYPE_ID;
    nextSigil = FIRST_FREE_SIGIL;
    nextService = 0;
    nextMethod = 0;
    constructor(name, version, opts = {}) {
        this.f = {
            id: opts.id ?? 0,
            name,
            version,
            types: [],
            services: [],
            sigils: [],
            implements: null,
            retired: [],
            annotations: { ...(opts.annotations ?? {}) },
        };
    }
    /** Fixes the facet ID (16 and up). */
    id(id) {
        this.f.id = id;
        return this;
    }
    annotate(key, value) {
        this.f.annotations[key] = value;
        return this;
    }
    implementsInterface(hash) {
        this.f.implements = hash;
        return this;
    }
    /** Records retired IDs, for a facet that removed definitions. */
    retire(space, ...ids) {
        for (const id of ids)
            this.f.retired.push([space, id]);
        return this;
    }
    typeId(id) {
        const v = id ?? this.nextType;
        if (v >= this.nextType)
            this.nextType = v + 1;
        return v;
    }
    fields(specs) {
        let next = 0;
        return specs.map((s) => {
            const tag = s.tag ?? next;
            next = tag + 1;
            return { tag, name: s.name, type: s.type, flags: s.flags ?? 0, annotations: { ...(s.annotations ?? {}) } };
        });
    }
    /** Defines a struct; returns its TypeId. */
    struct(name, fields, opts = {}) {
        const id = this.typeId(opts.id);
        this.f.types.push({ kind: 'struct', id, name, fields: this.fields(fields), flags: 0, annotations: { ...(opts.annotations ?? {}) } });
        return id;
    }
    /** Defines a sparse struct (encoded as a map from tag to value). */
    sparseStruct(name, fields, opts = {}) {
        const id = this.typeId(opts.id);
        this.f.types.push({ kind: 'struct', id, name, fields: this.fields(fields), flags: StructFlags.sparse, annotations: { ...(opts.annotations ?? {}) } });
        return id;
    }
    /** Defines a union. */
    union(name, variants, opts = {}) {
        const id = this.typeId(opts.id);
        this.f.types.push({ kind: 'union', id, name, variants: this.fields(variants), annotations: { ...(opts.annotations ?? {}) } });
        return id;
    }
    /** Defines a named alias (needed to send a composite as dynamic). */
    alias(name, target, opts = {}) {
        const id = this.typeId(opts.id);
        this.f.types.push({ kind: 'alias', id, name, target, annotations: { ...(opts.annotations ?? {}) } });
        return id;
    }
    sigil(name, kind, id) {
        const v = id ?? this.nextSigil;
        if (v >= this.nextSigil)
            this.nextSigil = v + 1;
        this.f.sigils.push({ id: v, name, kind, annotations: {} });
        return v;
    }
    /**
     * Defines an enum; each value becomes a kind-0 sigil named `<name>.<value>`
     * (core 6.5), so two enums can both have a value `none`. Returns the TypeId
     * and the sigils, keyed by value name.
     */
    enum(name, values, opts = {}) {
        const sig = {};
        const ids = values.map((v) => (sig[v] = this.sigil(`${name}.${v}`, SigilKind.enumValue)));
        const id = this.typeId(opts.id);
        this.f.types.push({ kind: 'enum', id, name, values: ids, annotations: { ...(opts.annotations ?? {}) } });
        return { type: id, values: sig };
    }
    /** Defines an application error code (kind-1 sigil); throw new SparrowError(name or id, ...). */
    errorCode(name, opts = {}) {
        return this.sigil(name, SigilKind.error, opts.id);
    }
    /** Defines an interned symbol (kind-2 sigil). */
    symbol(name, opts = {}) {
        return this.sigil(name, SigilKind.symbol, opts.id);
    }
    /** Starts a service. */
    service(name, opts = {}) {
        const id = opts.id ?? this.nextService;
        if (id >= this.nextService)
            this.nextService = id + 1;
        const s = { id, name, methods: [], annotations: { ...(opts.annotations ?? {}) } };
        this.f.services.push(s);
        return new ServiceBuilder(this, s);
    }
    /** @internal */
    addMethod(s, name, input, output, flags, o) {
        const id = o.id ?? this.nextMethod;
        if (id >= this.nextMethod)
            this.nextMethod = id + 1;
        if (o.idempotent)
            flags |= MethodFlags.idempotent;
        if (o.shared)
            flags |= MethodFlags.shared;
        const types = typeIndex(this.f.types);
        if (needsEnd(input, types))
            flags |= MethodFlags.inputEnds;
        if (needsEnd(output, types))
            flags |= MethodFlags.outputEnds;
        const errors = (o.errors ?? []).map((e) => {
            if (typeof e === 'number')
                return e;
            const sg = this.f.sigils.find((x) => x.name === e && x.kind === SigilKind.error);
            if (!sg)
                throw new Error(`schema: no error code ${JSON.stringify(e)} in facet ${this.f.name}`);
            return sg.id;
        });
        s.methods.push({ id, name, input, output, errors, flags, annotations: { ...(o.annotations ?? {}) } });
        return id;
    }
    /** Validates and returns a copy of the facet. Flags 0x8 and 0x10 are set from the types at build time too. */
    build() {
        const f = cloneFacet(this.f);
        const types = typeIndex(f.types);
        for (const s of f.services) {
            for (const m of s.methods) {
                if (needsEnd(m.input, types))
                    m.flags |= MethodFlags.inputEnds;
                if (needsEnd(m.output, types))
                    m.flags |= MethodFlags.outputEnds;
            }
        }
        const probe = cloneFacet(f);
        if (probe.id === 0)
            probe.id = FIRST_FREE_FACET_ID;
        validateFacet(probe);
        return f;
    }
}
/** Adds methods to a service. */
export class ServiceBuilder {
    b;
    service;
    constructor(b, service) {
        this.b = b;
        this.service = service;
    }
    /** Adds a method; the call shape follows from the types ([3, T] makes a side a stream). Returns the method ID. */
    method(name, input, output, opts = {}) {
        return this.b.addMethod(this.service, name, input, output, 0, opts);
    }
    /** Adds a notification (flag 0x2, output unit). */
    notification(name, input, opts = {}) {
        return this.b.addMethod(this.service, name, input, T.unit, MethodFlags.notification, opts);
    }
}
/** Builds a schema document from facets (sorted by ID). */
export function makeSchema(name, version, facets, annotations = {}) {
    return { format: SCHEMA_FORMAT, name, version, facets: [...facets].sort(byId), annotations: { ...annotations } };
}
//# sourceMappingURL=schema.js.map