import { describe, expect, it } from 'vitest';
import { formatConnectURI, parseConnectURI } from '../src/index.js';

const RK = '8a88e3dd7409f195fd52db2d3cba5d72ca6709bf1d94121bf3748801b40f6f5c';
const PIN = 'b6d5793e00e6be363d23054e1459dcc056acfb786ba4cb14896eb4b9a8e55ffd';

describe('sparrow:// connection strings', () => {
  it('round-trips sparrow://connect URIs', () => {
    const uri = formatConnectURI({
      kind: 'connect',
      url: 'https://hub.example.com/',
      name: 'Prod Hub',
      rootKeys: [RK],
      auth: 'oidc',
    });
    expect(uri.startsWith('sparrow://connect?')).toBe(true);
    const parsed = parseConnectURI(uri);
    expect(parsed).toEqual({
      kind: 'connect',
      url: 'https://hub.example.com',
      name: 'Prod Hub',
      rootKeys: [RK],
      auth: 'oidc',
    });
  });

  it('round-trips sparrow://peer URIs', () => {
    const uri = formatConnectURI({
      kind: 'peer',
      id: 'remote',
      url: 'https://hub.example.com:4433/sparrow/wt',
      credential: 'secret-123',
      pin: PIN,
      webBaseUrl: 'https://hub.example.com/',
      rootKeys: [RK],
    });
    expect(uri.startsWith('sparrow://peer?')).toBe(true);
    expect(parseConnectURI(uri)).toEqual({
      kind: 'peer',
      id: 'remote',
      url: 'https://hub.example.com:4433/sparrow/wt',
      credential: 'secret-123',
      pin: PIN,
      webBaseUrl: 'https://hub.example.com',
      rootKeys: [RK],
    });
  });

  it('rejects malformed URIs and bad root keys', () => {
    expect(() => parseConnectURI('https://example.com')).toThrow();
    expect(() => parseConnectURI('sparrow://connect?url=ftp://bad')).toThrow();
    expect(() => parseConnectURI('sparrow://connect?url=https://hub.example.com&rk=nothex')).toThrow();
    expect(() => parseConnectURI('sparrow://peer?id=remote')).toThrow();
  });
});
