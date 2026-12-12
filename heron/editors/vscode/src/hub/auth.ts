// Signing in to a hub as `sparrow login` does (sparrow.heron.tools.vscode.hub_sign_in): the hub's
// /sparrow/auth discovery, then an OpenID Connect authorization code request
// with PKCE (S256) for the client the hub names, with a loopback redirect on
// 127.0.0.1 (RFC 8252). The tokens are kept in the extension's secret
// storage and renewed with their refresh token before they run out.
import { createHash, randomBytes } from "node:crypto";
import { createServer, type Server } from "node:http";
import type { AddressInfo } from "node:net";
import type { Credentials, Fetch } from "./transport";

/** An issuer a hub trusts, as /sparrow/auth lists it. */
export interface Issuer {
  id?: string;
  issuer: string;
  clientId: string;
  scopes?: string[];
}

export interface Discovery {
  modes?: string[];
  oidc?: Issuer;
  issuers?: Issuer[];
}

/** The endpoints of an issuer's discovery document. */
export interface Provider {
  issuer: string;
  authorization_endpoint: string;
  token_endpoint: string;
  revocation_endpoint?: string;
}

/** What a sign-in leaves: the issuer it was with, and the tokens, with when the access token runs out (ms since the epoch). */
export interface Login {
  issuer: string;
  clientId: string;
  scopes?: string[];
  account?: string;
  access: string;
  refresh?: string;
  expiry: number;
}

/** An OAuth error answer (RFC 6749 section 5.2), or a status the provider answered without one. */
export class TokenError extends Error {
  constructor(
    readonly code: string,
    description: string,
    readonly status = 0,
  ) {
    super(description ? `${code}: ${description}` : code);
  }
  /** Whether the provider refused for good: only a new sign-in helps. Its own failures, and answers that say nothing of the grant, are worth another try. */
  get permanent(): boolean {
    if (this.code === "server_error" || this.code === "temporarily_unavailable") return false;
    return this.code !== "error" || this.status === 400 || this.status === 401;
  }
}

/** The hub's sign-in discovery; a hub that doesn't answer it offers none. */
export async function discover(f: Fetch, base: string, signal?: AbortSignal): Promise<Discovery> {
  const res = await f(base + "/sparrow/auth", { signal });
  return res.ok ? ((await res.json()) as Discovery) : {};
}

/** The issuer to sign in with: the one with the given id, else the first. */
export function pickIssuer(d: Discovery, id?: string): Issuer | undefined {
  const list = d.issuers?.length ? d.issuers : d.oidc ? [d.oidc] : [];
  return list.find((i) => i.issuer && (!id || i.id === id));
}

/** The scopes to ask: the issuer's, or what `sparrow login` asks by default. */
export const scopesOf = (i: { scopes?: string[] }): string => (i.scopes?.length ? i.scopes : ["openid", "profile", "email", "offline_access"]).join(" ");

export async function provider(f: Fetch, issuer: string, signal?: AbortSignal): Promise<Provider> {
  const res = await f(issuer.replace(/\/+$/, "") + "/.well-known/openid-configuration", { signal });
  if (!res.ok) throw new Error(`the identity provider at ${issuer} answered ${res.status} for its discovery document`);
  const p = (await res.json()) as Provider;
  if (!p.token_endpoint || !p.authorization_endpoint) throw new Error(`the discovery document of ${issuer} lacks endpoints`);
  return p;
}

const b64url = (b: Buffer) => b.toString("base64url");

/** A PKCE verifier, its S256 challenge (RFC 7636), and a state. */
export function pkce(random: (n: number) => Buffer = randomBytes) {
  const verifier = b64url(random(32));
  return { verifier, challenge: b64url(createHash("sha256").update(verifier).digest()), state: b64url(random(16)) };
}

/** The address the person signs in at. */
export function authorizationUrl(p: Provider, i: Issuer, redirect: string, c: { challenge: string; state: string }): string {
  const q = new URLSearchParams({
    client_id: i.clientId, redirect_uri: redirect, response_type: "code", scope: scopesOf(i),
    state: c.state, code_challenge: c.challenge, code_challenge_method: "S256",
  });
  return `${p.authorization_endpoint}?${q}`;
}

/** A form POST to the provider; the answer's JSON, or the error it gave. */
async function post(f: Fetch, url: string, form: Record<string, string>, signal?: AbortSignal): Promise<Record<string, unknown>> {
  const res = await f(url, {
    method: "POST", signal, body: new URLSearchParams(form),
    headers: { "Content-Type": "application/x-www-form-urlencoded", Accept: "application/json" },
  });
  const text = await res.text();
  let body: Record<string, unknown> = {};
  try {
    body = JSON.parse(text);
  } catch {
    /* an answer that isn't JSON says what its status says */
  }
  if (!res.ok) throw new TokenError(typeof body.error === "string" ? body.error : "error", String(body.error_description ?? text.slice(0, 200)), res.status);
  return body;
}

/** A local partition for history. Authorization comes from the hub. */
function account(i: Issuer, token: unknown): string {
  if (typeof token === "string") {
    try {
      const { sub, iss } = JSON.parse(Buffer.from(token.split(".")[1], "base64url").toString());
      if (iss === i.issuer && typeof sub === "string" && sub) return createHash("sha256").update(JSON.stringify([iss, sub])).digest("hex");
    } catch { /* an opaque token */ }
  }
  return randomBytes(16).toString("hex");
}

/** The login the token endpoint's answer makes, keeping the refresh token it doesn't repeat. */
function loginOf(i: Issuer, t: Record<string, unknown>, was?: Login, now = Date.now()): Login {
  if (typeof t.access_token !== "string" || !t.access_token) throw new TokenError("error", "the token endpoint answered no access token");
  const seconds = typeof t.expires_in === "number" && t.expires_in > 0 ? t.expires_in : 3600;
  return {
    account: was?.account ?? account(i, t.id_token ?? t.access_token),
    issuer: i.issuer, clientId: i.clientId, scopes: i.scopes, access: t.access_token,
    refresh: typeof t.refresh_token === "string" ? t.refresh_token : was?.refresh, expiry: now + seconds * 1000,
  };
}

/** A loopback server that waits for the issuer's redirect: the address to give it, and the query it comes back with. */
async function loopback(): Promise<{ redirect: string; query: Promise<URLSearchParams>; close(): void }> {
  let take!: (q: URLSearchParams) => void;
  const query = new Promise<URLSearchParams>((r) => (take = r));
  const server: Server = createServer((req, res) => {
    const u = new URL(req.url ?? "/", "http://127.0.0.1");
    if (u.pathname !== "/callback") {
      res.writeHead(404).end();
      return;
    }
    const failed = u.searchParams.get("error");
    res.writeHead(200, { "Content-Type": "text/plain; charset=utf-8" });
    res.end(failed ? `Sign-in failed: ${u.searchParams.get("error_description") ?? failed}. You can close this window.\n` : "Signed in. You can close this window.\n");
    take(u.searchParams);
  });
  await new Promise<void>((ok, fail) => server.once("error", fail).listen(0, "127.0.0.1", ok));
  const port = (server.address() as AddressInfo).port;
  return { redirect: `http://127.0.0.1:${port}/callback`, query, close: () => (server.close(), server.closeAllConnections()) };
}

/** `p`, unless `ms` pass or `signal` aborts first. */
function within<T>(p: Promise<T>, ms: number, signal?: AbortSignal): Promise<T> {
  return new Promise((ok, fail) => {
    const end = () => (clearTimeout(timer), signal?.removeEventListener("abort", stop));
    const stop = () => (end(), fail(new Error("sign-in cancelled")));
    const timer = setTimeout(() => (end(), fail(new Error("the sign-in didn't finish in time; try again"))), ms);
    if (signal?.aborted) return stop();
    signal?.addEventListener("abort", stop, { once: true });
    p.then((v) => (end(), ok(v)), (e) => (end(), fail(e)));
  });
}

/** How long a person has to finish a sign-in. */
export const signInTimeout = 2 * 60_000;

/**
 * Signs in at an issuer: opens its page with `open` and waits for the
 * redirect to come back to the loopback address, then trades the code for
 * tokens. `signal` cancels it, and `timeout` ends it.
 */
export async function signIn(
  f: Fetch,
  i: Issuer,
  open: (url: string) => PromiseLike<unknown>,
  signal?: AbortSignal,
  timeout = signInTimeout,
): Promise<Login> {
  const p = await provider(f, i.issuer, signal);
  const c = pkce();
  const lb = await loopback();
  try {
    await open(authorizationUrl(p, i, lb.redirect, c));
    const q = await within(lb.query, timeout, signal);
    if (q.get("error")) throw new Error(`the identity provider refused the sign-in: ${q.get("error_description") ?? q.get("error")}`);
    if (q.get("state") !== c.state) throw new Error("the sign-in redirect carried the wrong state; try again");
    const t = await post(f, p.token_endpoint, {
      grant_type: "authorization_code", code: q.get("code") ?? "", redirect_uri: lb.redirect, client_id: i.clientId, code_verifier: c.verifier,
    }, signal);
    return loginOf(i, t);
  } finally {
    lb.close();
  }
}

/** New tokens for a login, by its refresh token. */
export async function refresh(f: Fetch, l: Login, signal?: AbortSignal): Promise<Login> {
  if (!l.refresh) throw new TokenError("invalid_grant", "no refresh token", 400);
  const p = await provider(f, l.issuer, signal);
  const t = await post(f, p.token_endpoint, { grant_type: "refresh_token", refresh_token: l.refresh, client_id: l.clientId }, signal);
  return loginOf(l, t, l);
}

/** Revokes a login's refresh token (RFC 7009) where the provider offers revocation. */
export async function revoke(f: Fetch, l: Login, signal?: AbortSignal): Promise<void> {
  if (!l.refresh) return;
  const p = await provider(f, l.issuer, signal);
  if (!p.revocation_endpoint) return;
  await post(f, p.revocation_endpoint, { token: l.refresh, token_type_hint: "refresh_token", client_id: l.clientId }, signal).catch(() => undefined);
}

/** Where a hub's login is kept: the extension's secret storage. */
export interface Secrets {
  get(key: string): PromiseLike<string | undefined>;
  store(key: string, value: string): PromiseLike<void>;
  delete(key: string): PromiseLike<void>;
}

/** The login of one hub: its tokens in secret storage, and the credential every call carries. */
export class HubLogin implements Credentials {
  private renewing: Promise<Login | undefined> | undefined;

  constructor(
    private readonly base: string,
    private readonly secrets: Secrets,
    private readonly f: Fetch,
    private readonly now: () => number = Date.now,
  ) {}

  private key = () => "sparrow.login:" + this.base;

  async current(): Promise<Login | undefined> {
    const text = await this.secrets.get(this.key());
    try {
      return text ? (JSON.parse(text) as Login) : undefined;
    } catch {
      return undefined;
    }
  }

  /** A login saved by an older editor has no account id. Keep its history local to this instance. */
  private readonly legacy = randomBytes(16).toString("hex");
  async partition(): Promise<string> {
    const l = await this.current();
    return l ? l.account ?? this.legacy : "anonymous";
  }

  async keep(l: Login): Promise<void> {
    await this.secrets.store(this.key(), JSON.stringify(l));
  }

  /**
   * The access token, renewed when it has less than two minutes left, so the ticket a session asks for at the hub's
   * warning carries a new one and the session goes on; none where the person isn't signed in.
   */
  async token(): Promise<string | undefined> {
    const l = await this.current();
    if (!l) return undefined;
    if (l.expiry - this.now() > 120_000) return l.access;
    const n = await this.renew1(l);
    if (n) return n.access;
    return (await this.current()) && l.expiry > this.now() ? l.access : undefined; // a lost network leaves the token it has, a refusal doesn't
  }

  /** Renews after the hub refused `stale`; one renewal serves every request that was refused. */
  async renew(stale: string | undefined): Promise<boolean> {
    const l = await this.current();
    if (!l) return false;
    if (l.access !== stale) return true; // another request already renewed it
    return !!(await this.renew1(l));
  }

  // A refresh token is used once, so one renewal at a time. A provider that refuses for good ends the login.
  private renew1(l: Login): Promise<Login | undefined> {
    this.renewing ??= refresh(this.f, l)
      .then(async (n) => (await this.keep(n), n))
      .catch(async (e) => {
        if (e instanceof TokenError && e.permanent) await this.secrets.delete(this.key());
        return undefined;
      })
      .finally(() => (this.renewing = undefined));
    return this.renewing;
  }

  /** Forgets the login after revoking its refresh token where the provider offers revocation. */
  async signOut(): Promise<void> {
    const l = await this.current();
    await this.secrets.delete(this.key());
    if (l) await revoke(this.f, l).catch(() => undefined);
  }
}
