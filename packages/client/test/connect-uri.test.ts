import { describe, expect, it } from 'vitest';
import { formatConnectURI, parseConnectURI } from '../src/index.js';

describe('sparrow:// connection strings', () => {
  it('round-trips sparrow://connect URIs', () => {
    const uri = formatConnectURI({
      kind: 'connect',
      url: 'https://hub.example.com/',
      name: 'Prod Hub',
      auth: 'oidc',
    });
    expect(uri.startsWith('sparrow://connect?')).toBe(true);
    const parsed = parseConnectURI(uri);
    expect(parsed).toEqual({
      kind: 'connect',
      url: 'https://hub.example.com',
      name: 'Prod Hub',
      auth: 'oidc',
    });
  });

  it('refuses sparrow://peer links, which are no longer used', () => {
    expect(() => parseConnectURI(`sparrow://peer?id=remote&url=https://hub.example.com/sparrow/wt&cred=x`)).toThrow(/no longer used/);
  });

  it('rejects malformed URIs', () => {
    expect(() => parseConnectURI('https://example.com')).toThrow();
    expect(() => parseConnectURI('sparrow://connect?url=ftp://bad')).toThrow();
    expect(() => parseConnectURI('sparrow://peer?id=remote')).toThrow();
  });
});
