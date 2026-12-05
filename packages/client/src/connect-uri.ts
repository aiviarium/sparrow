// Shareable sparrow:// connection string parser & formatter.
//
// Supported form:
//   - sparrow://connect?url=<hub-http-url>[&name=<label>][&auth=oidc|bearer][&tok=<token>]

export interface ConnectTarget {
  kind: 'connect';
  url: string;
  name?: string;
  auth?: 'oidc' | 'bearer';
  token?: string;
}

export function parseConnectURI(raw: string): ConnectTarget {
  const trimmed = raw.trim();
  if (!trimmed.startsWith('sparrow://')) {
    throw new Error('connection string must start with sparrow://');
  }
  const u = new URL(trimmed);
  const kind = u.hostname || u.pathname.replace(/^\/+/, '');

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
      ...(authParam ? { auth: authParam as 'oidc' | 'bearer' } : {}),
      ...(token ? { token } : {}),
    };
  }

  if (kind === 'peer') {
    throw new Error('sparrow://peer links are no longer used: open the hub by its address and choose “Through this computer”.');
  }

  throw new Error(`unknown sparrow:// target: ${kind}`);
}

export function formatConnectURI(target: ConnectTarget): string {
  const params = new URLSearchParams();
  params.set('url', target.url.replace(/\/+$/, ''));
  if (target.name) params.set('name', target.name);
  if (target.auth) params.set('auth', target.auth);
  if (target.token) params.set('tok', target.token);
  return `sparrow://connect?${params.toString()}`;
}
