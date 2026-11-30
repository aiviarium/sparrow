// Zero-dependency browser OIDC Discovery + Authorization Code PKCE (S256)
// client for @aiviarium/sparrow-client (compatible with Zitadel and any
// standard OIDC provider).
function b64url(bytes) {
    let s = '';
    for (const b of bytes)
        s += String.fromCharCode(b);
    return btoa(s).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '');
}
function randomVerifier(byteLen = 32) {
    const buf = new Uint8Array(byteLen);
    globalThis.crypto.getRandomValues(buf);
    return b64url(buf);
}
export async function pkceChallengeS256(verifier) {
    const digest = await globalThis.crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier));
    return b64url(new Uint8Array(digest));
}
function resolveFetch(fn) {
    if (fn)
        return fn;
    return globalThis.fetch.bind(globalThis);
}
/** Queries GET <baseUrl>/sparrow/auth to discover supported auth modes & OIDC config. */
export async function discoverHubAuth(baseUrl, fetchFn) {
    const f = resolveFetch(fetchFn);
    const res = await f(`${baseUrl.replace(/\/+$/, '')}/sparrow/auth`, { method: 'GET' });
    if (!res.ok) {
        return { modes: ['bearer'] };
    }
    return (await res.json());
}
/** Fetches <issuer>/.well-known/openid-configuration. */
export async function discoverOidcProvider(issuer, fetchFn) {
    const f = resolveFetch(fetchFn);
    const res = await f(`${issuer.replace(/\/+$/, '')}/.well-known/openid-configuration`, { method: 'GET' });
    if (!res.ok)
        throw new Error(`oidc discovery failed: HTTP ${res.status}`);
    return (await res.json());
}
export class OidcClient {
    opts;
    f;
    scopes;
    storageKey;
    meta;
    tokens;
    constructor(opts) {
        this.opts = opts;
        this.f = resolveFetch(opts.fetch);
        this.scopes = opts.scopes?.length ? opts.scopes : ['openid', 'profile', 'email', 'offline_access'];
        this.storageKey = opts.storageKey ?? `sparrow.oidc.${opts.clientId}`;
    }
    async metadata() {
        if (!this.meta) {
            this.meta = await discoverOidcProvider(this.opts.issuer, this.f);
        }
        return this.meta;
    }
    /** Builds the authorization URL and returns { url, state, verifier }. */
    async beginLogin() {
        const meta = await this.metadata();
        const verifier = randomVerifier(32);
        const state = randomVerifier(16);
        const challenge = await pkceChallengeS256(verifier);
        const u = new URL(meta.authorization_endpoint);
        u.searchParams.set('response_type', 'code');
        u.searchParams.set('client_id', this.opts.clientId);
        u.searchParams.set('redirect_uri', this.opts.redirectUri);
        u.searchParams.set('scope', this.scopes.join(' '));
        u.searchParams.set('state', state);
        u.searchParams.set('code_challenge', challenge);
        u.searchParams.set('code_challenge_method', 'S256');
        return { url: u.toString(), state, verifier };
    }
    /** Exchanges an authorization code + PKCE verifier for a token set. */
    async exchangeCode(code, verifier) {
        const meta = await this.metadata();
        const body = new URLSearchParams({
            grant_type: 'authorization_code',
            client_id: this.opts.clientId,
            code,
            redirect_uri: this.opts.redirectUri,
            code_verifier: verifier,
        });
        const res = await this.f(meta.token_endpoint, {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: body.toString(),
        });
        if (!res.ok) {
            throw new Error(`oidc token exchange failed: HTTP ${res.status}`);
        }
        const json = (await res.json());
        this.tokens = {
            accessToken: json.access_token,
            refreshToken: json.refresh_token,
            idToken: json.id_token,
            expiresAtMs: Date.now() + (json.expires_in ?? 3600) * 1000,
        };
        return this.tokens;
    }
    /** Refreshes the access token using the stored refresh_token. */
    async refresh() {
        if (!this.tokens?.refreshToken) {
            throw new Error('oidc: no refresh token available');
        }
        const meta = await this.metadata();
        const body = new URLSearchParams({
            grant_type: 'refresh_token',
            client_id: this.opts.clientId,
            refresh_token: this.tokens.refreshToken,
        });
        const res = await this.f(meta.token_endpoint, {
            method: 'POST',
            headers: { 'Content-Type': 'application/x-www-form-urlencoded' },
            body: body.toString(),
        });
        if (!res.ok) {
            throw new Error(`oidc refresh failed: HTTP ${res.status}`);
        }
        const json = (await res.json());
        this.tokens = {
            accessToken: json.access_token,
            refreshToken: json.refresh_token ?? this.tokens.refreshToken,
            idToken: json.id_token ?? this.tokens.idToken,
            expiresAtMs: Date.now() + (json.expires_in ?? 3600) * 1000,
        };
        return this.tokens;
    }
    /** Returns a valid access token, refreshing silently within 3 min of expiry (the hub warns 60 s before a session's sign-in ends). */
    async getAccessToken() {
        if (!this.tokens)
            throw new Error('oidc: not logged in');
        if (Date.now() >= this.tokens.expiresAtMs - 180_000 && this.tokens.refreshToken) {
            await this.refresh();
        }
        return this.tokens.accessToken;
    }
    /** Returns a Hull-compatible `authorize` hook. */
    authorize() {
        return async ({ headers }) => {
            const tok = await this.getAccessToken();
            headers.Authorization = `Bearer ${tok}`;
        };
    }
    setTokens(tokens) {
        this.tokens = tokens;
    }
    getTokens() {
        return this.tokens;
    }
    get key() {
        return this.storageKey;
    }
}
export function createOidcClient(opts) {
    return new OidcClient(opts);
}
//# sourceMappingURL=oidc.js.map