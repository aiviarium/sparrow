// Content-addressed assets (sparrow.assets): the manifest a facet's sparrow.assets annotation names by its hash, and
// the asset hash and URL. Mirrors go/assets.

import { cbor, schema as spSchema, sha256, type Facet } from '@aiviarium/sparrow';

export const ASSETS_PATH = '/sparrow/assets/';
export const ANN_ASSETS = 'sparrow.assets';

/** The largest manifest a facet may bring (sparrow.assets.manifests.manifest_size). */
export const MAX_MANIFEST = 1 << 20;
/** The largest asset a facet may bring (sparrow.assets.manifests.asset_size). */
export const MAX_ASSET = 16 << 20;

/** An asset's hash in schema-hash format: 0x01 || SHA-256(data) (sparrow.schema.canonical_form.hash_format). */
export function assetHash(data: Uint8Array): Uint8Array {
  const h = sha256(data);
  const out = new Uint8Array(1 + h.length);
  out[0] = 0x01;
  out.set(h, 1);
  return out;
}

/** Reports whether h is a hash in the hash format. */
export function isAssetHash(h: unknown): h is Uint8Array {
  return h instanceof Uint8Array && h.length === 33 && h[0] === 0x01;
}

function b64url(bytes: Uint8Array): string {
  let bin = '';
  for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
}

/** The URL path of an asset: ASSETS_PATH and the hash in base64url without padding. */
export function assetUrl(hash: Uint8Array): string {
  return ASSETS_PATH + b64url(hash);
}

/** One entry of a manifest (the asset_manifest format). */
export interface AssetEntry {
  hash: Uint8Array;
  kind: string;
  mediaType: string;
  size: number;
  name?: string;
  /** The entry's meta map, as its kind defines it. */
  meta?: Map<unknown, unknown>;
}

export interface AssetManifest {
  assets: AssetEntry[];
}

function field(m: Map<unknown, unknown>, key: string): unknown {
  return m.get(key);
}

/**
 * Decodes and checks a manifest (sparrow.assets.valid_manifest): at most MAX_MANIFEST bytes, in Core Deterministic
 * Encoding, with every key the format requires present and of its type, every hash in the hash format and every kind
 * following the grammar of kinds. Keys the format does not name are ignored. Throws when it is not valid.
 */
export function decodeManifest(bytes: Uint8Array): AssetManifest {
  if (bytes.length > MAX_MANIFEST) throw new Error('assets: the manifest is over 1 MiB');
  const opts = { noFloats: true };
  const decoded = cbor.decode(bytes, opts);
  if (!cbor.bytesEqual(cbor.encode(decoded), bytes)) {
    throw new Error('assets: the manifest is not in Core Deterministic Encoding');
  }
  if (!(decoded instanceof Map)) throw new Error('assets: a manifest is a map with the key "assets"');
  const list = field(decoded, 'assets');
  if (!Array.isArray(list)) throw new Error('assets: the manifest lists no "assets"');
  const assets: AssetEntry[] = [];
  list.forEach((raw, i) => {
    const at = `assets: manifest entry ${i}`;
    if (!(raw instanceof Map)) throw new Error(`${at}: an entry is a map`);
    const hash = field(raw, 'hash');
    if (!isAssetHash(hash)) throw new Error(`${at}: hash must be 0x01 || SHA-256`);
    const kind = field(raw, 'kind');
    if (typeof kind !== 'string' || !spSchema.isNodeId(kind)) throw new Error(`${at}: kind must follow the grammar of kinds`);
    const mediaType = field(raw, 'mediaType');
    if (typeof mediaType !== 'string') throw new Error(`${at}: mediaType must be text`);
    let size = field(raw, 'size');
    if (typeof size === 'bigint') size = Number(size);
    if (typeof size !== 'number' || !Number.isInteger(size) || size < 0) throw new Error(`${at}: size must be an unsigned integer`);
    const entry: AssetEntry = { hash, kind, mediaType, size };
    const name = field(raw, 'name');
    if (name !== undefined) {
      if (typeof name !== 'string') throw new Error(`${at}: name must be text`);
      entry.name = name;
    }
    const meta = field(raw, 'meta');
    if (meta !== undefined) {
      if (!(meta instanceof Map)) throw new Error(`${at}: meta must be a map`);
      for (const k of meta.keys()) if (typeof k !== 'string') throw new Error(`${at}: meta keys must be text`);
      entry.meta = meta;
    }
    assets.push(entry);
  });
  return { assets };
}

/** Encodes a manifest in Core Deterministic Encoding (sparrow.assets.manifests.manifest_encoding). */
export function encodeManifest(m: AssetManifest): Uint8Array {
  return cbor.encode({
    assets: m.assets.map((e) => {
      const o: Record<string, unknown> = { hash: e.hash, kind: e.kind, mediaType: e.mediaType, size: e.size };
      if (e.name) o.name = e.name;
      if (e.meta) o.meta = e.meta;
      return o;
    }),
  });
}

/**
 * The manifest hash a facet's sparrow.assets annotation names, or undefined when the facet brings no assets. Throws
 * when the annotation is not a byte string holding a hash in the hash format (sparrow.assets.reference).
 */
export function facetManifestHash(facet: Facet): Uint8Array | undefined {
  const v = facet.annotations[ANN_ASSETS];
  if (v === undefined) return undefined;
  if (!isAssetHash(v)) {
    throw new Error(`assets: facet ${facet.name}: sparrow.assets must be a byte string holding a hash in the hash format`);
  }
  return v;
}

/** The kind of a view asset: its bytes are one encoded View of sparrow.views (sparrow.views.serving.view_assets). */
export const VIEW_ASSET_KIND = 'sparrow.view';
export const VIEW_ASSET_MEDIA_TYPE = 'application/cbor';
/** The most a view asset may take. */
export const MAX_VIEW_ASSET = 1 << 20;

/**
 * The view assets of a valid manifest by view name, "" for the main view: the first usable entry of each name. An
 * entry is usable when it has the media type, a size within MAX_VIEW_ASSET and a name that is empty or follows the
 * grammar of facet names (sparrow.views.serving.view_assets.unusable_entry and one_namespace).
 */
export function viewAssets(m: AssetManifest): Map<string, AssetEntry> {
  const out = new Map<string, AssetEntry>();
  for (const e of m.assets) {
    const name = e.name ?? '';
    if (e.kind !== VIEW_ASSET_KIND || e.mediaType !== VIEW_ASSET_MEDIA_TYPE || e.size > MAX_VIEW_ASSET) continue;
    if ((name !== '' && !spSchema.isNodeId(name)) || out.has(name)) continue;
    out.set(name, e);
  }
  return out;
}
