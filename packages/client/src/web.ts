// Sparrow Web Profile HTTP client, schema module extraction, and module loader
// (sparrow.web.connect, sparrow.web.resources and sparrow.web.modules). Mirrors go/web/client.go and go/web/modules.go.

import { cbor, schema as spSchema, type Schema } from '@aiviarium/sparrow';
import { assetHash, assetUrl, decodeManifest, facetManifestHash, isAssetHash, MAX_ASSET, MAX_MANIFEST, type AssetEntry, type AssetManifest } from './assets.js';
import { parseRange, parseVersion, rangeContains } from './semver.js';

export const CONNECT_PATH = '/sparrow/connect';
export const SCHEMA_PATH = '/sparrow/schema/';

export const ANN_APPLY = 'web.apply';

export type ApplyMode = 'hot' | 'reload' | 'prompt';

// ---------------------------------------------------------------------------
// Base64url (no padding)
// ---------------------------------------------------------------------------

export function encodeHash(bytes: Uint8Array): string {
  let bin = '';
  for (let i = 0; i < bytes.length; i++) bin += String.fromCharCode(bytes[i]);
  return btoa(bin).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/g, '');
}

export function decodeHash(s: string): Uint8Array {
  if (!/^[A-Za-z0-9_-]*$/.test(s)) throw new Error('web: invalid base64url hash');
  const pad = s.length % 4 === 0 ? '' : '='.repeat(4 - (s.length % 4));
  const bin = atob(s.replace(/-/g, '+').replace(/_/g, '/') + pad);
  const out = new Uint8Array(bin.length);
  for (let i = 0; i < bin.length; i++) out[i] = bin.charCodeAt(i);
  return out;
}

// ---------------------------------------------------------------------------
// Module scoping and schema extraction (sparrow.web.modules)
// ---------------------------------------------------------------------------

/** Strips an optional "<peer-id>/" prefix from a federated facet name (sparrow.hub.federation). */
export function splitPeerFacet(name: string): { peer: string; local: string } {
  const i = name.indexOf('/');
  return i >= 0 ? { peer: name.slice(0, i), local: name.slice(i + 1) } : { peer: '', local: name };
}

/** Reports whether s follows the module-id grammar (same as node IDs). */
export function isModuleId(s: string): boolean {
  return spSchema.isNodeId(s);
}

/**
 * Reports whether a facet may ship a module with moduleId in web.modules (sparrow.web.modules):
 * equals the unprefixed facet name or starts with it and a dot.
 */
export function moduleInFacet(facetName: string, moduleId: string): boolean {
  if (!isModuleId(moduleId)) return false;
  const { local } = splitPeerFacet(facetName);
  return moduleId === local || moduleId.startsWith(`${local}.`);
}

export interface ModuleEntry {
  facet: string;
  id: string;
  version: string;
  hash: Uint8Array;
  /** The length of the module's bytes, as its manifest entry gives it. */
  size: number;
  deps: string[];
  hostApi: string;
  load: 'eager' | 'lazy';
  /** The files the module asks the host API for, by path: web.file entries of the module's manifest. */
  files: ReadonlyMap<string, AssetEntry>;
}

export interface ModuleRejection {
  facet: string;
  id: string;
  version: string;
  reason: string;
}

/** The kinds of the web assets (sparrow.web.modules.module_entries). */
export const KIND_MODULE = 'web.module';
export const KIND_FILE = 'web.file';

function hex(b: Uint8Array): string {
  return cbor.toHex(b);
}

/**
 * Reads one web.module entry: the module, or the reason the client skips it (sparrow.web.modules.skipped_modules).
 */
function moduleOf(facet: string, e: AssetEntry, fileEntries: ReadonlyMap<string, AssetEntry>): ModuleEntry | string {
  const bad = (m: string) => `invalid_module: ${m}`;
  const name = e.name ?? '';
  if (e.mediaType !== 'text/javascript') {
    return bad(`module ${name}: media type is ${JSON.stringify(e.mediaType)}, want "text/javascript"`);
  }
  if (name === '') return bad('a web.module entry has no name');
  if (!moduleInFacet(facet, name)) return bad(`facet ${facet} may not ship module ${JSON.stringify(name)}`);
  const meta = e.meta;
  if (!meta) return bad(`module ${name} has no meta`);
  const version = meta.get('version');
  if (typeof version !== 'string' || version === '') return bad(`module ${name} has no version`);
  try {
    parseVersion(version);
  } catch (err) {
    return bad(`module ${name}: ${(err as Error).message}`);
  }
  const hostApi = meta.get('hostApi');
  if (typeof hostApi !== 'string' || hostApi === '') return bad(`module ${name} has no hostApi`);
  try {
    parseRange(hostApi);
  } catch (err) {
    return bad(`module ${name}: hostApi: ${(err as Error).message}`);
  }
  const rawDeps = meta.get('deps');
  const deps: string[] = [];
  if (rawDeps !== undefined) {
    if (!Array.isArray(rawDeps)) return bad(`module ${name}: deps must be a list of module ids`);
    for (const d of rawDeps) {
      if (typeof d !== 'string' || !isModuleId(d)) return bad(`module ${name}: deps must be a list of module ids`);
      deps.push(d);
    }
  }
  let load: 'eager' | 'lazy' = 'eager';
  const rawLoad = meta.get('load');
  if (rawLoad !== undefined) {
    if (rawLoad !== 'eager' && rawLoad !== 'lazy') return bad(`module ${name}: load must be "eager" or "lazy"`);
    load = rawLoad;
  }
  const files = new Map<string, AssetEntry>();
  const rawFiles = meta.get('files');
  if (rawFiles !== undefined) {
    if (!(rawFiles instanceof Map)) return bad(`module ${name}: files must be a map of path to hash`);
    for (const [path, h] of rawFiles) {
      if (typeof path !== 'string' || !isAssetHash(h)) return bad(`module ${name}: files must map paths to hashes in the hash format`);
      const fe = fileEntries.get(hex(h));
      if (!fe) return bad(`module ${name}: file ${JSON.stringify(path)} names no web.file entry of the manifest`);
      files.set(path, fe);
    }
  }
  return { facet, id: name, version, hash: e.hash, size: e.size, deps, hostApi, load, files };
}

/**
 * The web modules of a facet's manifest (its web.module entries): the modules whose fields and name follow their
 * rules, and the ones it skips with why. Entries of other kinds are ignored (sparrow.assets.manifests.unknown_kinds).
 */
export function modulesOf(facet: string, manifest: AssetManifest): { modules: ModuleEntry[]; rejected: ModuleRejection[] } {
  const fileEntries = new Map<string, AssetEntry>();
  for (const e of manifest.assets) if (e.kind === KIND_FILE) fileEntries.set(hex(e.hash), e);
  const modules: ModuleEntry[] = [];
  const rejected: ModuleRejection[] = [];
  for (const e of manifest.assets) {
    if (e.kind !== KIND_MODULE) continue;
    const r = moduleOf(facet, e, fileEntries);
    if (typeof r === 'string') rejected.push({ facet, id: e.name ?? '', version: '', reason: r });
    else modules.push(r);
  }
  return { modules, rejected };
}

export interface TopLevelWebAnnotations {
  apply: ApplyMode;
  config: Record<string, unknown>;
}

/** Reads top-level web.* annotations from a schema (sparrow.web.modules). */
export function extractTopLevelWeb(sc: Schema): TopLevelWebAnnotations {
  let apply: ApplyMode = 'hot';
  const config: Record<string, unknown> = {};
  const rawApply = sc.annotations[ANN_APPLY];
  if (rawApply === 'hot' || rawApply === 'reload' || rawApply === 'prompt') {
    apply = rawApply;
  }
  for (const [k, v] of Object.entries(sc.annotations)) {
    if (k.startsWith('web.') && k !== ANN_APPLY) {
      config[k] = v;
    }
  }
  return { apply, config };
}

/** Why a client rejects a module whose hostApi range does not contain its host API version. */
export const HOST_API_MISMATCH = 'host_api_mismatch';

/**
 * The modules a client with host API version hostApi loads from a schema's manifests, and the ones it rejects with
 * why (sparrow.web.modules). manifests holds the manifests the client fetched, by the hex of their hashes; a facet
 * whose manifest the client does not hold contributes nothing. A facet with a reserved ID is ignored
 * (sparrow.schema.ids.unknown_reserved_facets).
 */
export function acceptModules(
  sc: Schema,
  manifests: ReadonlyMap<string, AssetManifest>,
  hostApi: string,
): { accepted: ModuleEntry[]; rejected: ModuleRejection[] } {
  const accepted: ModuleEntry[] = [];
  const rejected: ModuleRejection[] = [];
  for (const f of sc.facets) {
    if (f.id < spSchema.FIRST_FREE_FACET_ID) continue;
    let h: Uint8Array | undefined;
    try {
      h = facetManifestHash(f);
    } catch {
      continue; // a malformed reference reaches nothing
    }
    const m = h && manifests.get(hex(h));
    if (!m) continue;
    const r = modulesOf(f.name, m);
    rejected.push(...r.rejected);
    for (const e of r.modules) {
      let ok = false;
      try {
        ok = rangeContains(parseRange(e.hostApi), hostApi);
      } catch {
        ok = false;
      }
      if (ok) accepted.push(e);
      else rejected.push({ facet: e.facet, id: e.id, version: e.version, reason: HOST_API_MISMATCH });
    }
  }
  return { accepted, rejected };
}

// ---------------------------------------------------------------------------
// HTTP Client (sparrow.web.connect, sparrow.web.tickets and sparrow.web.resources)
// ---------------------------------------------------------------------------

export interface ClientInfo {
  name?: string;
  version?: string;
  hostApi: string;
}

export interface ConnectResponse {
  ticket: string;
  ticketExpiresAt: string;
  sessionExpiresAt: string;
  endpoints: {
    webtransport?: string;
    websocket?: string;
  };
  protocolVersions: number[];
  schemaHash: string;
  schemaUrl: string;
  serverCertificateHashes: string[] | null;
}

export class HttpError extends Error {
  constructor(
    readonly status: number,
    readonly body: string,
  ) {
    super(`web: HTTP ${status}: ${body.trim()}`);
    this.name = 'HttpError';
  }
}

export type FetchLike = (input: string, init?: RequestInitLike) => Promise<ResponseLike>;

export interface RequestInitLike {
  method?: string;
  headers?: Record<string, string>;
  body?: string;
  credentials?: 'include' | 'same-origin' | 'omit';
  signal?: AbortSignal;
}

export interface ResponseLike {
  ok: boolean;
  status: number;
  headers: { get(name: string): string | null };
  text(): Promise<string>;
  json(): Promise<unknown>;
  arrayBuffer(): Promise<ArrayBuffer>;
}

export interface WebClientOptions {
  baseUrl: string;
  fetch?: FetchLike;
  credentials?: 'include' | 'same-origin' | 'omit';
  authorize?: (req: { url: string; headers: Record<string, string> }) => void | Promise<void>;
}

export class WebClient {
  readonly baseUrl: string;
  private readonly fetchFn: FetchLike;
  private readonly credentials?: 'include' | 'same-origin' | 'omit';
  private readonly authorize?: WebClientOptions['authorize'];

  constructor(opts: WebClientOptions) {
    this.baseUrl = opts.baseUrl;
    const globalFetch = (globalThis as { fetch?: FetchLike }).fetch;
    const f = opts.fetch ?? (globalFetch ? globalFetch.bind(globalThis) : undefined);
    if (!f) throw new Error('web: global fetch is unavailable; pass opts.fetch');
    this.fetchFn = f;
    this.credentials = opts.credentials;
    this.authorize = opts.authorize;
  }

  resolve(ref: string): string {
    return new URL(ref, this.baseUrl).toString();
  }

  private async request(method: string, ref: string, body?: unknown, signal?: AbortSignal): Promise<ResponseLike> {
    const url = this.resolve(ref);
    const headers: Record<string, string> = {};
    if (body !== undefined) headers['Content-Type'] = 'application/json';
    if (this.authorize) await this.authorize({ url, headers });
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

  async connect(info: ClientInfo, knownSchemaHash?: Uint8Array, signal?: AbortSignal): Promise<ConnectResponse> {
    const body: Record<string, unknown> = { client: info };
    if (knownSchemaHash) body.knownSchemaHash = encodeHash(knownSchemaHash);
    const res = await this.request('POST', CONNECT_PATH, body, signal);
    return (await res.json()) as ConnectResponse;
  }

  async refresh(endpoint: string, signal?: AbortSignal): Promise<string> {
    const res = await this.request('POST', CONNECT_PATH, { refresh: { endpoint } }, signal);
    const data = (await res.json()) as { ticket?: string };
    if (!data.ticket) throw new Error('web: refresh response holds no ticket');
    return data.ticket;
  }

  async fetchSchema(ref: string, expectedHash: Uint8Array, signal?: AbortSignal): Promise<{ schema: Schema; raw: Uint8Array }> {
    const res = await this.request('GET', ref, undefined, signal);
    const raw = new Uint8Array(await res.arrayBuffer());
    const sc = spSchema.decodeSchema(raw, { maxBytes: 8 << 20 });
    const h = spSchema.schemaHash(sc);
    if (!cbor.bytesEqual(h, expectedHash)) {
      throw new Error('web: fetched schema does not match its expected hash');
    }
    return { schema: sc, raw };
  }

  /** Fetches an asset by its hash and checks its bytes against the hash (sparrow.assets.using.check_before_use). */
  async fetchAsset(hash: Uint8Array, signal?: AbortSignal): Promise<{ bytes: Uint8Array; mediaType: string | null }> {
    const res = await this.request('GET', assetUrl(hash), undefined, signal);
    const bytes = new Uint8Array(await res.arrayBuffer());
    if (bytes.length > MAX_ASSET || !cbor.bytesEqual(assetHash(bytes), hash)) {
      throw new Error(`web: asset ${encodeHash(hash)} does not match its hash`);
    }
    return { bytes, mediaType: res.headers.get('content-type') };
  }

  /**
   * Fetches a facet's manifest by its hash. The bytes must have the hash. A manifest that is not valid throws
   * InvalidManifestError, which a caller tells apart from a fetch failure (sparrow.assets.using.invalid_manifest).
   */
  async fetchManifest(hash: Uint8Array, signal?: AbortSignal): Promise<AssetManifest> {
    const { bytes } = await this.fetchAsset(hash, signal);
    if (bytes.length > MAX_MANIFEST) throw new InvalidManifestError('the manifest is over 1 MiB');
    try {
      return decodeManifest(bytes);
    } catch (err) {
      throw new InvalidManifestError((err as Error).message);
    }
  }
}

/** A manifest whose bytes have their hash but are not a valid manifest: the facet's assets are not used. */
export class InvalidManifestError extends Error {
  constructor(reason: string) {
    super(reason);
    this.name = 'InvalidManifestError';
  }
}
