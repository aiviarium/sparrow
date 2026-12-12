// A hub for the tests: its HTTP bridge (the sign-in discovery, the OpenAPI
// document and the calls) and an identity provider on the same origin, each
// request kept so a test can say what was asked.
import { createHash } from "node:crypto";
import { createServer, type IncomingMessage, type Server, type ServerResponse } from "node:http";
import type { AddressInfo } from "node:net";

export interface Req {
  method: string;
  path: string;
  headers: IncomingMessage["headers"];
  body: string;
}

export interface FakeHubOptions {
  /** The OpenAPI document the hub serves. */
  openapi: unknown;
  /** An issuer with required or optional sign-in. */
  oidc?: boolean | "optional";
  /** Seconds the access tokens it issues last. */
  expiresIn?: number;
  /** Answers a call: a JSON value, lines for a stream (that `drop` cuts off without an end, as a connection that breaks does), or bytes as they are, such as an asset's; none is a 404. */
  call?: (req: Req) => unknown | { lines: unknown[]; drop?: boolean } | Uint8Array | undefined;
}

export interface FakeHub {
  /** The HTTP server, for a test that adds an upgrade of its own, as a Sparrow session's WebSocket. */
  server: Server;
  url: string;
  issuer: string;
  requests: Req[];
  /** Resolves with the first request for `path`, now or once it comes. */
  seen(path: string): Promise<Req>;
  /** The access token the hub takes now. */
  access: string;
  /** Makes the identity provider refuse refresh tokens for good. */
  refuseRefresh: boolean;
  /** What the provider was asked for, by endpoint. */
  idp: { authorize: URLSearchParams[]; token: URLSearchParams[]; revoke: URLSearchParams[] };
  close(): Promise<void>;
}

const json = (res: ServerResponse, status: number, body: unknown, type = "application/json") => {
  res.writeHead(status, { "Content-Type": type });
  res.end(JSON.stringify(body));
};

export async function fakeHub(o: FakeHubOptions): Promise<FakeHub> {
  let n = 0;
  const codes = new Map<string, { challenge: string; redirect: string }>();
  const hub: FakeHub = {
    server: undefined as unknown as Server, url: "", issuer: "", requests: [], seen: (path) => new Promise((ok) => (waiting.push({ path, ok }), flush())), access: "", refuseRefresh: false,
    idp: { authorize: [], token: [], revoke: [] }, close: () => new Promise((ok) => (server.close(() => ok()), server.closeAllConnections())),
  };
  const waiting: { path: string; ok: (r: Req) => void }[] = [];
  const flush = () => {
    for (const w of waiting.splice(0)) {
      const r = hub.requests.find((q) => q.path === w.path);
      if (r) w.ok(r);
      else waiting.push(w);
    }
  };
  const tokens = () => ({ access_token: (hub.access = `access-${++n}`), refresh_token: `refresh-${n}`, token_type: "Bearer", expires_in: o.expiresIn ?? 3600 });
  const server: Server = createServer((req, res) => {
    const chunks: Buffer[] = [];
    req.on("data", (c) => chunks.push(c));
    req.on("end", () => {
      const u = new URL(req.url ?? "/", hub.url);
      const body = Buffer.concat(chunks).toString();
      const r: Req = { method: req.method ?? "GET", path: u.pathname, headers: req.headers, body };
      if (!u.pathname.startsWith("/idp/")) hub.requests.push(r), flush();
      const form = new URLSearchParams(body);
      switch (u.pathname) {
        case "/sparrow/auth":
          return json(res, 200, o.oidc ? { modes: ["oidc"], oidc: { id: "fake", issuer: hub.issuer, clientId: "sparrow-vscode", scopes: ["openid", "offline_access"] } } : { modes: ["bearer"] });
        case "/idp/.well-known/openid-configuration":
          return json(res, 200, {
            issuer: hub.issuer, authorization_endpoint: hub.issuer + "/authorize", token_endpoint: hub.issuer + "/token", revocation_endpoint: hub.issuer + "/revoke",
          });
        case "/idp/authorize": {
          hub.idp.authorize.push(u.searchParams);
          const redirect = u.searchParams.get("redirect_uri") ?? "";
          const code = `code-${++n}`;
          codes.set(code, { challenge: u.searchParams.get("code_challenge") ?? "", redirect });
          res.writeHead(302, { Location: `${redirect}?code=${code}&state=${u.searchParams.get("state")}` });
          return void res.end();
        }
        case "/idp/token": {
          hub.idp.token.push(form);
          if (form.get("grant_type") === "refresh_token") {
            return hub.refuseRefresh ? json(res, 400, { error: "invalid_grant", error_description: "the refresh token is revoked" }) : json(res, 200, tokens());
          }
          const c = codes.get(form.get("code") ?? "");
          const proof = createHash("sha256").update(form.get("code_verifier") ?? "").digest("base64url");
          if (!c || c.challenge !== proof || c.redirect !== form.get("redirect_uri")) return json(res, 400, { error: "invalid_grant" });
          return json(res, 200, tokens());
        }
        case "/idp/revoke":
          hub.idp.revoke.push(form);
          return void res.writeHead(200).end();
      }
      const signedIn = req.headers.authorization === "Bearer " + hub.access;
      if (o.oidc === true && !signedIn) return json(res, 401, { status: 401, title: "Unauthorized", detail: "sign in", code: "unauthenticated" }, "application/problem+json");
      if (u.pathname === "/sparrow/openapi.json") return json(res, 200, o.openapi);
      const out = o.call?.(r);
      if (out === undefined) return json(res, 404, { status: 404, title: "Not Found", detail: "no such call", code: "not_found" }, "application/problem+json");
      if (typeof out === "object" && out !== null && "bytes" in out && "output" in out && out.bytes instanceof Uint8Array) {
        res.writeHead(200, { "Content-Type": "application/octet-stream", "Sparrow-Output": JSON.stringify(out.output) });
        return void res.end(out.bytes);
      }
      if (out instanceof Uint8Array) {
        res.writeHead(200, { "Content-Type": "application/octet-stream" });
        return void res.end(out);
      }
      if (typeof out === "object" && out !== null && "lines" in out) {
        const { lines, drop } = out as { lines: unknown[]; drop?: boolean };
        res.writeHead(200, { "Content-Type": "application/x-ndjson" });
        const text = lines.map((l) => JSON.stringify(l) + "\n").join("");
        return void (drop ? res.write(text, () => res.destroy()) : res.end(text));
      }
      json(res, 200, out);
    });
  });
  hub.server = server;
  await new Promise<void>((ok) => server.listen(0, "127.0.0.1", ok));
  hub.url = `http://127.0.0.1:${(server.address() as AddressInfo).port}`;
  hub.issuer = hub.url + "/idp";
  return hub;
}

// The hub's own views facet, which a document lists beside the facets that have views.
export const withViews = (doc: any) => ({
  ...doc,
  tags: [...doc.tags, { name: "sparrow.views", "x-sparrow-title": "Views" }],
  paths: {
    ...doc.paths,
    "/sparrow/call/sparrow.views/open": {
      post: {
        operationId: "sparrow.views/open", tags: ["sparrow.views"], summary: "Open", "x-sparrow-method": 900,
        requestBody: { required: true, content: { "application/json": { schema: { type: "object", properties: { facet: { type: "string" }, view: { type: "string" } }, required: ["view"] } } } },
        responses: { 200: { content: { "application/x-ndjson": { schema: { type: "object" } } } } },
      },
    },
  },
});

