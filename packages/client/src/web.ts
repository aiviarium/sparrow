// Sparrow Web Profile HTTP client (sparrow.web.connect, sparrow.web.tickets and sparrow.web.resources).
// Mirrors go/web/client.go.

import { cbor, schema as spSchema, type Schema } from '@aiviarium/sparrow';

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
}
