import { describe, expect, it } from 'vitest';
import { createOidcClient, discoverHubAuth, pkceChallengeS256 } from '../src/index.js';

describe('OIDC PKCE client', () => {
  it('computes RFC 7636 S256 PKCE challenge and completes login + silent refresh', async () => {
    // RFC 7636 Appendix B test vector
    const challenge = await pkceChallengeS256('dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk');
    expect(challenge).toBe('E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM');

    let refreshCount = 0;
    const mockFetch: typeof globalThis.fetch = async (input, init) => {
      const url = String(input);
      if (url.endsWith('/sparrow/auth')) {
        return new Response(
          JSON.stringify({
            modes: ['oidc', 'bearer'],
            oidc: { issuer: 'https://idp.example', clientId: 'sparrow-web', scopes: ['openid', 'offline_access'] },
          }),
          { status: 200 },
        );
      }
      if (url.endsWith('/.well-known/openid-configuration')) {
        return new Response(
          JSON.stringify({
            issuer: 'https://idp.example',
            authorization_endpoint: 'https://idp.example/oauth/v2/authorize',
            token_endpoint: 'https://idp.example/oauth/v2/token',
          }),
          { status: 200 },
        );
      }
      if (url.endsWith('/oauth/v2/token')) {
        const params = new URLSearchParams(String(init?.body ?? ''));
        if (params.get('grant_type') === 'authorization_code') {
          expect(params.get('code')).toBe('auth-code-1');
          expect(params.get('code_verifier')).toBeTruthy();
          return new Response(
            JSON.stringify({ access_token: 'tok-1', refresh_token: 'ref-1', expires_in: 10 }),
            { status: 200 },
          );
        }
        if (params.get('grant_type') === 'refresh_token') {
          refreshCount++;
          expect(params.get('refresh_token')).toBe('ref-1');
          return new Response(
            JSON.stringify({ access_token: 'tok-2', refresh_token: 'ref-2', expires_in: 3600 }),
            { status: 200 },
          );
        }
      }
      return new Response('not found', { status: 404 });
    };

    const hubAuth = await discoverHubAuth('https://hub.example', mockFetch);
    expect(hubAuth.modes).toContain('oidc');
    expect(hubAuth.oidc?.issuer).toBe('https://idp.example');

    const oidc = createOidcClient({
      issuer: hubAuth.oidc!.issuer,
      clientId: hubAuth.oidc!.clientId,
      redirectUri: 'https://app.example/callback',
      fetch: mockFetch,
    });

    const { url, verifier } = await oidc.beginLogin();
    const parsed = new URL(url);
    expect(parsed.searchParams.get('code_challenge_method')).toBe('S256');
    expect(parsed.searchParams.get('code_challenge')).toBe(await pkceChallengeS256(verifier));

    const toks = await oidc.exchangeCode('auth-code-1', verifier);
    expect(toks.accessToken).toBe('tok-1');

    // Because expires_in was 10s (< 60s threshold), authorize() refreshes silently!
    const headers: Record<string, string> = {};
    await oidc.authorize()({ headers });
    expect(refreshCount).toBe(1);
    expect(headers.Authorization).toBe('Bearer tok-2');
  });
});
