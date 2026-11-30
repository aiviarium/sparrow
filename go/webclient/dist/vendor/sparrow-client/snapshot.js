// Offline snapshots (spec 9.6): canonical CBOR snapshot encoding,
// verification, rollback state machine, and storage adapters.
// Mirrors go/web/client.go Snapshot / Snapshots.
import { cbor, schema as spSchema } from '@aiviarium/sparrow';
import { Rollback, decodeRevocation, encodeRevocation, fileHash, } from './signing.js';
import { decodeModuleEntry, encodeHash, moduleFiles } from './web.js';
export function createSnapshot(sc, props, modules, files, createdAtSeconds = Math.floor(Date.now() / 1000)) {
    const canonical = spSchema.canonicalSchema(sc);
    const schemaBytes = spSchema.schemaCanonicalBytes(canonical);
    const hash = spSchema.schemaHash(canonical);
    const propsRaw = props ? cbor.encode(props) : null;
    const copy = new Map();
    for (const f of moduleFiles(modules)) {
        const hex = cbor.toHex(f.hash);
        const data = files.get(hex);
        if (!data) {
            throw new Error(`web: snapshot: file ${encodeHash(f.hash)} of module ${f.entry.id} is missing`);
        }
        copy.set(hex, data.slice());
    }
    const snap = {
        schemaHash: hash,
        schema: schemaBytes,
        props: propsRaw,
        modules: [...modules],
        files: copy,
        createdAt: Math.trunc(createdAtSeconds),
    };
    verifySnapshot(snap);
    return snap;
}
/** Verifies schema hash and every referenced module/asset file hash (9.6 boot step 1). */
export function verifySnapshot(s) {
    const sc = spSchema.decodeSchema(s.schema, { maxBytes: 8 << 20 });
    const h = spSchema.schemaHash(sc);
    if (!cbor.bytesEqual(h, s.schemaHash)) {
        throw new Error('web: snapshot schema does not match its hash');
    }
    for (const f of moduleFiles(s.modules)) {
        const hex = cbor.toHex(f.hash);
        const data = s.files.get(hex);
        if (!data) {
            throw new Error(`web: snapshot: file ${encodeHash(f.hash)} is missing`);
        }
        if (!cbor.bytesEqual(fileHash(data), f.hash)) {
            throw new Error(`web: snapshot: file ${encodeHash(f.hash)} does not match its hash`);
        }
    }
    return sc;
}
export function decodeSnapshotProps(s) {
    if (!s.props)
        return {};
    const v = cbor.decode(s.props);
    if (v instanceof Map) {
        const out = {};
        for (const [k, val] of v) {
            if (typeof k === 'string')
                out[k] = val;
        }
        return out;
    }
    if (v && typeof v === 'object')
        return v;
    return {};
}
export function encodeSnapshot(s) {
    const filesMap = new Map();
    for (const [hex, data] of s.files) {
        filesMap.set(cbor.fromHex(hex), data);
    }
    const mods = s.modules.map((m) => {
        const entries = new Map();
        for (const [k, v] of m.record.fields)
            entries.set(k, new cbor.Raw(v));
        entries.set('sig', new cbor.Raw(cbor.encode([m.record.keyId, m.record.sig])));
        return entries;
    });
    const doc = {
        schemaHash: s.schemaHash,
        schema: s.schema,
        props: s.props ? new cbor.Raw(s.props) : null,
        modules: mods,
        files: filesMap,
        createdAt: new cbor.Tag(cbor.TAG_EPOCH_TIME, s.createdAt),
    };
    return cbor.canonical(cbor.encode(doc), { noFloats: true });
}
export function decodeSnapshot(bytes) {
    cbor.validate(bytes, {});
    const r = new cbor.Reader(bytes);
    const n = r.mapHead();
    let schemaHash;
    let schemaBytes;
    let props = null;
    let modules = [];
    const files = new Map();
    let createdAt = 0;
    for (let i = 0; i < n; i++) {
        const k = r.text();
        switch (k) {
            case 'schemaHash':
                schemaHash = r.bytes().slice();
                break;
            case 'schema':
                schemaBytes = r.bytes().slice();
                break;
            case 'props':
                if (r.peekNull())
                    r.null();
                else
                    props = r.raw().slice();
                break;
            case 'modules': {
                const m = r.arrayHead();
                modules = [];
                for (let j = 0; j < m; j++) {
                    const entry = decodeModuleEntry(r.raw());
                    modules.push(entry);
                }
                break;
            }
            case 'files': {
                const m = r.mapHead();
                for (let j = 0; j < m; j++) {
                    const h = r.bytes();
                    const data = r.bytes().slice();
                    files.set(cbor.toHex(h), data);
                }
                break;
            }
            case 'createdAt': {
                const tag = r.tag();
                if (tag !== cbor.TAG_EPOCH_TIME)
                    throw new Error('web: snapshot createdAt must have tag 1');
                const t = r.int();
                if (typeof t === 'bigint')
                    throw new Error('web: snapshot createdAt out of safe range');
                createdAt = t;
                break;
            }
            default:
                r.skip();
        }
    }
    if (!schemaHash || !schemaBytes)
        throw new Error('web: snapshot missing schema or schemaHash');
    const snap = { schemaHash, schema: schemaBytes, props, modules, files, createdAt };
    verifySnapshot(snap);
    return snap;
}
export class Snapshots {
    current;
    previous;
    isBooted = false;
    rollback = new Rollback();
    revocation;
    get bootedOnce() {
        return this.isBooted;
    }
    install(next) {
        verifySnapshot(next);
        if (this.current && this.isBooted) {
            this.previous = this.current;
        }
        this.current = next;
        this.isBooted = false;
    }
    booted() {
        if (!this.current)
            throw new Error('web: no snapshot');
        for (const e of this.current.modules) {
            this.rollback.record(e.id, e.version);
        }
        this.isBooted = true;
    }
    rollBack() {
        if (!this.previous)
            throw new Error('web: no previous snapshot');
        this.current = this.previous;
        this.previous = undefined;
        this.isBooted = true;
        return this.current;
    }
    exportStored() {
        return {
            current: this.current ? encodeSnapshot(this.current) : undefined,
            previous: this.previous ? encodeSnapshot(this.previous) : undefined,
            rollback: this.rollback.toJSON(),
            revocation: this.revocation ? encodeRevocation(this.revocation) : undefined,
            booted: this.isBooted,
        };
    }
    static fromStored(stored) {
        const s = new Snapshots();
        if (stored.rollback)
            s.rollback = new Rollback(stored.rollback);
        if (stored.revocation) {
            try {
                s.revocation = decodeRevocation(stored.revocation);
            }
            catch {
                // ignore corrupted revocation; next verified schema restores it
            }
        }
        if (stored.current) {
            try {
                s.current = decodeSnapshot(stored.current);
            }
            catch {
                s.current = undefined;
            }
        }
        if (stored.previous) {
            try {
                s.previous = decodeSnapshot(stored.previous);
            }
            catch {
                s.previous = undefined;
            }
        }
        s.isBooted = Boolean(s.current && stored.booted);
        return s;
    }
}
export class MemorySnapshotStore {
    data = null;
    async load() {
        return this.data;
    }
    async save(data) {
        this.data = data;
    }
    async clear() {
        this.data = null;
    }
}
/**
 * Browser IndexedDB snapshot store (spec 9.6: atomic single-transaction writes).
 */
export class IndexedDBSnapshotStore {
    dbName;
    key;
    idb;
    constructor(dbName = 'sparrow-snapshots', key = 'state', idb = globalThis.indexedDB) {
        this.dbName = dbName;
        this.key = key;
        this.idb = idb;
    }
    open() {
        if (!this.idb)
            return Promise.reject(new Error('snapshot: indexedDB is unavailable'));
        return new Promise((resolve, reject) => {
            const req = this.idb.open(this.dbName, 1);
            req.onupgradeneeded = () => {
                if (!req.result.objectStoreNames.contains('snapshots')) {
                    req.result.createObjectStore('snapshots');
                }
            };
            req.onsuccess = () => resolve(req.result);
            req.onerror = () => reject(req.error ?? new Error('snapshot: indexedDB open failed'));
        });
    }
    async load() {
        const db = await this.open();
        try {
            return await new Promise((resolve, reject) => {
                const tx = db.transaction('snapshots', 'readonly');
                const req = tx.objectStore('snapshots').get(this.key);
                req.onsuccess = () => resolve(req.result ?? null);
                req.onerror = () => reject(tx.error ?? new Error('snapshot: indexedDB read failed'));
            });
        }
        finally {
            db.close();
        }
    }
    async save(data) {
        const db = await this.open();
        try {
            await new Promise((resolve, reject) => {
                const tx = db.transaction('snapshots', 'readwrite');
                tx.objectStore('snapshots').put(data, this.key);
                tx.oncomplete = () => resolve();
                tx.onerror = () => reject(tx.error ?? new Error('snapshot: indexedDB write failed'));
            });
        }
        finally {
            db.close();
        }
    }
    async clear() {
        const db = await this.open();
        try {
            await new Promise((resolve, reject) => {
                const tx = db.transaction('snapshots', 'readwrite');
                tx.objectStore('snapshots').delete(this.key);
                tx.oncomplete = () => resolve();
                tx.onerror = () => reject(tx.error ?? new Error('snapshot: indexedDB delete failed'));
            });
        }
        finally {
            db.close();
        }
    }
}
//# sourceMappingURL=snapshot.js.map