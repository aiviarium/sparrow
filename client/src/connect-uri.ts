// Shareable sparrow:// connection string parser & formatter.
//
// Supported forms:
//   - sparrow://connect?url=<hub-http-url>[&rk=<hex-root-key>][&name=<label>][&auth=oidc|bearer][&tok=<token>]
//   - sparrow://peer?id=<peer-id>&url=<wt-or-ws-url>&cred=<secret>[&pin=<spki-hex>][&web=<web-base-url>][&rk=<hex-root-key>]

export interface DirectConnectTarget {
  kind: 'connect';
  url: string;
  name?: string;
  rootKeys: string[];
  auth?: 'oidc' | 'bearer';
  token?: string;
}

export interface PeerConnectTarget {
  kind: 'peer';
  id: string;
  url: string;
  credential: string;
  pin?: string;
  webBaseUrl?: string;
  rootKeys: string[];
}

export type ConnectTarget = DirectConnectTarget | PeerConnectTarget;

const HEX64 = /^[0-9a-fA-F]{64}$/;

export function parseConnectURI(raw: string): ConnectTarget {
  const trimmed = raw.trim();
  if (!trimmed.startsWith('sparrow://')) {
    throw new Error('connection string must start with sparrow://');
  }
  const u = new URL(trimmed);
  const kind = u.hostname || u.pathname.replace(/^\/+/, '');
  const rootKeys = u.searchParams
    .getAll('rk')
    .map((k) => k.trim().toLowerCase())
    .filter(Boolean);
  for (const rk of rootKeys) {
    if (!HEX64.test(rk)) throw new Error(`invalid root key (expected 64 hex chars): ${rk}`);
  }

  if (kind === 'connect') {
    const hubUrl = (u.searchParams.get('url') ?? '').trim().replace(/\/+$/, '');
    if (!hubUrl || (!hubUrl.startsWith('http://') && !hubUrl.startsWith('https://'))) {
      throw new Error('sparrow://connect requires an http:// or https:// url parameter');
    }
    const authParam = u.searchParams.get('auth') ?? undefined;
    if (authParam && authParam !== 'oidc' && authParam !== 'bearer') {
      throw new Error(`unsupported auth mode: ${authParam}`);
    }
    const name = u.searchParams.get('name')?.trim() || undefined;
    const token = u.searchParams.get('tok')?.trim() || undefined;
    return {
      kind: 'connect',
      url: hubUrl,
      ...(name ? { name } : {}),
      rootKeys,
      ...(authParam ? { auth: authParam as 'oidc' | 'bearer' } : {}),
      ...(token ? { token } : {}),
    };
  }

  if (kind === 'peer') {
    const id = (u.searchParams.get('id') ?? '').trim();
    const peerUrl = (u.searchParams.get('url') ?? '').trim();
    const credential = (u.searchParams.get('cred') ?? '').trim();
    if (!id || !peerUrl || !credential) {
      throw new Error('sparrow://peer requires id, url, and cred parameters');
    }
    const pin = u.searchParams.get('pin')?.trim().toLowerCase() || undefined;
    if (pin && !HEX64.test(pin)) {
      throw new Error(`invalid peer pin (expected 64 hex chars): ${pin}`);
    }
    const webBaseUrl = u.searchParams.get('web')?.trim().replace(/\/+$/, '') || undefined;
    return {
      kind: 'peer',
      id,
      url: peerUrl,
      credential,
      ...(pin ? { pin } : {}),
      ...(webBaseUrl ? { webBaseUrl } : {}),
      rootKeys,
    };
  }

  throw new Error(`unknown sparrow:// target: ${kind}`);
}

export function formatConnectURI(target: ConnectTarget): string {
  const params = new URLSearchParams();
  if (target.kind === 'connect') {
    params.set('url', target.url.replace(/\/+$/, ''));
    if (target.name) params.set('name', target.name);
    for (const rk of target.rootKeys) params.append('rk', rk.toLowerCase());
    if (target.auth) params.set('auth', target.auth);
    if (target.token) params.set('tok', target.token);
    return `sparrow://connect?${params.toString()}`;
  }
  params.set('id', target.id);
  params.set('url', target.url);
  params.set('cred', target.credential);
  if (target.pin) params.set('pin', target.pin.toLowerCase());
  if (target.webBaseUrl) params.set('web', target.webBaseUrl.replace(/\/+$/, ''));
  for (const rk of target.rootKeys) params.append('rk', rk.toLowerCase());
  return `sparrow://peer?${params.toString()}`;
}
