// Sparrow Web Profile HTTP client, schema module extraction, and module loader
// (spec 9.1, 9.3, 9.4, 9.5). Mirrors go/web/client.go and go/web/modules.go.
import { cbor, schema as spSchema } from '@aiviarium/sparrow';
import { Rollback, Verifier, VerifyReason, decodeCertificate, decodeModuleRecord, decodeRevocation, fileHash, parseRange, parseVersion, rangeContains, selectRevocation, } from './signing.js';
export const CONNECT_PATH = '/sparrow/connect';
export const SCHEMA_PATH = '/sparrow/schema/';
export const MODS_PATH = '/sparrow/mods/';
export const ANN_MODULES = 'web.modules';
export const ANN_KEYS = 'web.keys';
export const ANN_REVOKED = 'web.revoked';
export const ANN_APPLY = 'web.apply';
// ---------------------------------------------------------------------------
// Base64url (no padding)
// ---------------------------------------------------------------------------
export function encodeHash(bytes) {
    let bin = '';
    for (let i = 0; i < bytes.length; i++)
        bin += String.fromCharCode(bytes[i]);
    return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
}
export function decodeHash(s) {
    if (!/^[A-Za-z0-9_-]*$/.test(s))
        throw new Error('web: invalid base64url hash');
    const pad = s.length % 4 === 0 ? '' : '='.repeat(4 - (s.length % 4));
    const bin = atob(s.replace(/-/g, '+').replace(/_/g, '/') + pad);
    const out = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++)
        out[i] = bin.charCodeAt(i);
    return out;
}
// ---------------------------------------------------------------------------
// Module scoping and schema extraction (9.4)
// ---------------------------------------------------------------------------
/** Strips an optional "<peer-id>/" prefix from a federated facet name (10.8). */
export function splitPeerFacet(name) {
    const i = name.indexOf('/');
    return i >= 0 ? { peer: name.slice(0, i), local: name.slice(i + 1) } : { peer: '', local: name };
}
/** Reports whether s follows the module-id grammar (same as node IDs). */
export function isModuleId(s) {
    return spSchema.isNodeId(s);
}
/**
 * Reports whether a facet may ship a module with moduleId in web.modules (9.4):
 * equals the unprefixed facet name or starts with it and a dot.
 */
export function moduleInFacet(facetName, moduleId) {
    if (!isModuleId(moduleId))
        return false;
    const { local } = splitPeerFacet(facetName);
    return moduleId === local || moduleId.startsWith(`${local}.`);
}
function asString(v, what) {
    if (typeof v !== 'string')
        throw new Error(`web: ${what} must be a string`);
    return v;
}
function asBytes(v, what) {
    if (!(v instanceof Uint8Array))
        throw new Error(`web: ${what} must be bytes`);
    return v;
}
function getField(obj, key) {
    if (obj instanceof Map)
        return obj.get(key);
    if (obj && typeof obj === 'object')
        return obj[key];
    return undefined;
}
function hasField(obj, key) {
    if (obj instanceof Map)
        return obj.has(key);
    if (obj && typeof obj === 'object')
        return Object.prototype.hasOwnProperty.call(obj, key);
    return false;
}
/** Decodes a single web-module entry from raw CBOR bytes or a decoded CBOR map. */
export function decodeModuleEntry(input, facet = '') {
    const raw = input instanceof Uint8Array ? input : cbor.encode(input);
    const record = decodeModuleRecord(raw);
    if (!isModuleId(record.id))
        throw new Error(`web: module id ${JSON.stringify(record.id)} does not follow the module-id grammar`);
    parseVersion(record.version);
    if (record.hash.length !== 33 || record.hash[0] !== 0x01) {
        throw new Error(`web: module ${record.id}: hash must be 0x01 || SHA-256`);
    }
    const decoded = cbor.decode(raw, { noFloats: true });
    const url = asString(getField(decoded, 'url'), 'url');
    const hostApi = asString(getField(decoded, 'hostApi'), 'hostApi');
    parseRange(hostApi);
    const rawDeps = getField(decoded, 'deps');
    if (!Array.isArray(rawDeps))
        throw new Error(`web: module ${record.id}: deps must be a list of module ids`);
    const deps = [];
    for (const d of rawDeps) {
        if (typeof d !== 'string' || !isModuleId(d)) {
            throw new Error(`web: module ${record.id}: deps must be a list of module ids`);
        }
        deps.push(d);
    }
    const assets = [];
    if (hasField(decoded, 'assets')) {
        const rawAssets = getField(decoded, 'assets');
        if (!Array.isArray(rawAssets))
            throw new Error(`web: module ${record.id}: assets must be a list`);
        for (const a of rawAssets) {
            const p = asString(getField(a, 'path'), 'asset.path');
            const h = asBytes(getField(a, 'hash'), 'asset.hash');
            if (!p || h.length !== 33 || h[0] !== 0x01) {
                throw new Error(`web: module ${record.id}: asset must have path and 0x01||SHA-256 hash`);
            }
            assets.push({ path: p, hash: h });
        }
    }
    let load = 'eager';
    if (hasField(decoded, 'load')) {
        const l = getField(decoded, 'load');
        if (l !== 'eager' && l !== 'lazy')
            throw new Error(`web: module ${record.id}: load must be "eager" or "lazy"`);
        load = l;
    }
    return {
        facet,
        record,
        id: record.id,
        version: record.version,
        hash: record.hash,
        url,
        deps,
        hostApi,
        assets,
        load,
    };
}
/** Extracts and scope-checks web.modules from a single facet (9.4). */
export function extractFacetModules(facet) {
    const raw = facet.annotations[ANN_MODULES];
    if (raw === undefined)
        return [];
    if (!Array.isArray(raw)) {
        throw new Error(`web: facet ${facet.name}: web.modules must be a list of web-module entries`);
    }
    const out = [];
    for (let i = 0; i < raw.length; i++) {
        const entry = decodeModuleEntry(raw[i], facet.name);
        if (!moduleInFacet(facet.name, entry.id)) {
            throw new Error(`web: facet ${facet.name} may not ship module ${JSON.stringify(entry.id)} (9.4)`);
        }
        out.push(entry);
    }
    return out;
}
/** Gathers modules from all facets of a schema, reporting malformed or out-of-scope entries. */
export function extractSchemaModules(sc) {
    const entries = [];
    const rejected = [];
    for (const f of sc.facets) {
        try {
            entries.push(...extractFacetModules(f));
        }
        catch (e) {
            rejected.push({
                facet: f.name,
                id: f.name,
                version: f.version,
                reason: `invalid_modules: ${e.message}`,
            });
        }
    }
    return { entries, rejected };
}
function extOf(p) {
    const clean = p.split('?')[0].split('#')[0];
    const slash = clean.lastIndexOf('/');
    const base = slash >= 0 ? clean.slice(slash + 1) : clean;
    const dot = base.lastIndexOf('.');
    return dot > 0 ? base.slice(dot + 1) : '';
}
export function moduleFiles(entries) {
    const out = [];
    for (const entry of entries) {
        out.push({ hash: entry.hash, ext: extOf(entry.url) || 'js', entry });
        for (const a of entry.assets) {
            out.push({ hash: a.hash, ext: extOf(a.path), entry });
        }
    }
    return out;
}
/** Reads top-level web.* annotations from a schema (9.4, 9.5, 9.6). */
export function extractTopLevelWeb(sc) {
    const certificates = [];
    let revocation;
    let apply = 'hot';
    const config = {};
    const rawKeys = sc.annotations[ANN_KEYS];
    if (Array.isArray(rawKeys)) {
        for (const k of rawKeys) {
            try {
                const bytes = k instanceof Uint8Array ? k : cbor.encode(k);
                certificates.push(decodeCertificate(bytes));
            }
            catch {
                // invalid cert entry skipped; cannot sign anything
            }
        }
    }
    const rawRev = sc.annotations[ANN_REVOKED];
    if (rawRev !== undefined) {
        try {
            const bytes = rawRev instanceof Uint8Array ? rawRev : cbor.encode(rawRev);
            revocation = decodeRevocation(bytes);
        }
        catch {
            // malformed revocation ignored
        }
    }
    const rawApply = sc.annotations[ANN_APPLY];
    if (rawApply === 'hot' || rawApply === 'reload' || rawApply === 'prompt') {
        apply = rawApply;
    }
    for (const [k, v] of Object.entries(sc.annotations)) {
        if (k.startsWith('web.') && k !== ANN_KEYS && k !== ANN_REVOKED && k !== ANN_APPLY && k !== ANN_MODULES) {
            config[k] = v;
        }
    }
    return { certificates, revocation, apply, config };
}
export const LoaderReason = {
    hostApiMismatch: 'host_api_mismatch',
    rollback: 'rollback',
};
export class ModuleLoader {
    roots;
    scopedRoots;
    hostApi;
    state;
    nowSeconds;
    allowUnsigned;
    verify;
    constructor(opts) {
        this.roots = opts.roots;
        this.scopedRoots = opts.scopedRoots ?? [];
        this.hostApi = opts.hostApi;
        this.state = opts.state ?? { rollback: new Rollback() };
        this.nowSeconds = opts.nowSeconds ?? (() => Math.floor(Date.now() / 1000));
        this.allowUnsigned = opts.allowUnsigned ?? false;
        this.verify = opts.verify;
    }
    /**
     * Filters a schema's modules by hostApi, signature/cert/revocation, and rollback.
     * Updates state.revocation with the highest-seq root-signed revocation list seen.
     */
    async accept(sc) {
        const top = extractTopLevelWeb(sc);
        const rev = await selectRevocation(this.roots, [this.state.revocation, top.revocation], this.verify);
        this.state.revocation = rev;
        const now = this.nowSeconds();
        const make = (roots) => new Verifier({ roots, certificates: top.certificates, revocation: rev, nowSeconds: now, verify: this.verify });
        const verifier = make(this.roots);
        // A facet whose name starts with a scoped prefix also accepts that scope's keys.
        const scoped = new Map();
        const verifierFor = (facet) => {
            const matched = this.scopedRoots.filter((s) => facet.startsWith(s.prefix));
            if (matched.length === 0)
                return verifier;
            const key = matched.map((s) => s.prefix).join('\u0000');
            let v = scoped.get(key);
            if (!v) {
                v = make([...this.roots, ...matched.flatMap((s) => s.keys)]);
                scoped.set(key, v);
            }
            return v;
        };
        const { entries, rejected } = extractSchemaModules(sc);
        const accepted = [];
        for (const e of entries) {
            const rej = (reason) => rejected.push({ facet: e.facet, id: e.id, version: e.version, reason, keyId: cbor.toHex(e.record.keyId) });
            let rangeOk = false;
            try {
                rangeOk = rangeContains(parseRange(e.hostApi), this.hostApi);
            }
            catch {
                rangeOk = false;
            }
            if (!rangeOk) {
                rej(LoaderReason.hostApiMismatch);
                continue;
            }
            const sigReason = await verifierFor(e.facet).verify(e.record);
            if (sigReason !== VerifyReason.ok && !this.allowUnsigned) {
                rej(sigReason);
                continue;
            }
            if (!this.state.rollback.allowed(e.id, e.version)) {
                rej(LoaderReason.rollback);
                continue;
            }
            accepted.push(e);
        }
        return { accepted, rejected };
    }
}
export class HttpError extends Error {
    status;
    body;
    constructor(status, body) {
        super(`web: HTTP ${status}: ${body.trim()}`);
        this.status = status;
        this.body = body;
        this.name = 'HttpError';
    }
}
export class WebClient {
    baseUrl;
    fetchFn;
    credentials;
    authorize;
    constructor(opts) {
        this.baseUrl = opts.baseUrl;
        const globalFetch = globalThis.fetch;
        const f = opts.fetch ?? (globalFetch ? globalFetch.bind(globalThis) : undefined);
        if (!f)
            throw new Error('web: global fetch is unavailable; pass opts.fetch');
        this.fetchFn = f;
        this.credentials = opts.credentials;
        this.authorize = opts.authorize;
    }
    resolve(ref) {
        return new URL(ref, this.baseUrl).toString();
    }
    async request(method, ref, body, signal) {
        const url = this.resolve(ref);
        const headers = {};
        if (body !== undefined)
            headers['Content-Type'] = 'application/json';
        if (this.authorize)
            await this.authorize({ url, headers });
        const res = await this.fetchFn(url, {
            method,
            headers,
            body: body !== undefined ? JSON.stringify(body) : undefined,
            credentials: this.credentials,
            signal,
        });
        if (!res.ok) {
            throw new HttpError(res.status, await res.text());
        }
        return res;
    }
    async connect(info, knownSchemaHash, signal) {
        const body = { client: info };
        if (knownSchemaHash)
            body.knownSchemaHash = encodeHash(knownSchemaHash);
        const res = await this.request('POST', CONNECT_PATH, body, signal);
        return (await res.json());
    }
    async refresh(endpoint, signal) {
        const res = await this.request('POST', CONNECT_PATH, { refresh: { endpoint } }, signal);
        const data = (await res.json());
        if (!data.ticket)
            throw new Error('web: refresh response holds no ticket');
        return data.ticket;
    }
    async fetchSchema(ref, expectedHash, signal) {
        const res = await this.request('GET', ref, undefined, signal);
        const raw = new Uint8Array(await res.arrayBuffer());
        const sc = spSchema.decodeSchema(raw, { maxBytes: 8 << 20 });
        const h = spSchema.schemaHash(sc);
        if (!cbor.bytesEqual(h, expectedHash)) {
            throw new Error('web: fetched schema does not match its expected hash');
        }
        return { schema: sc, raw };
    }
    async fetchFile(ref, expectedHash, signal) {
        const res = await this.request('GET', ref, undefined, signal);
        const bytes = new Uint8Array(await res.arrayBuffer());
        if (!cbor.bytesEqual(fileHash(bytes), expectedHash)) {
            throw new Error(`web: file ${ref} does not match its signed hash`);
        }
        return { bytes, cacheControl: res.headers.get('cache-control') };
    }
}
//# sourceMappingURL=web.js.map