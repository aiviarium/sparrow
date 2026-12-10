// Sparrow Web Profile HTTP client (sparrow.web.connect, sparrow.web.tickets and sparrow.web.resources).
// Mirrors go/web/client.go.

import { cbor, schema as spSchema, type Schema } from '@aiviarium/sparrow';
import { assetHash, assetUrl, decodeManifest, MAX_ASSET, MAX_MANIFEST, type AssetManifest } from './assets.js';

export const CONNECT_PATH = '/sparrow/connect';
export const SCHEMA_PATH = '/sparrow/schema/';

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
// HTTP Client (sparrow.web.connect, sparrow.web.tickets and sparrow.web.resources)
// ---------------------------------------------------------------------------

export interface ClientInfo {
  name?: string;
  version?: string;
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

  async connect(info: ClientInfo = {}, knownSchemaHash?: Uint8Array, signal?: AbortSignal): Promise<ConnectResponse> {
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
