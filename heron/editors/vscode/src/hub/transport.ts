// Calls over a hub's HTTP bridge, as the hub's own shell makes them: a POST
// to a method's route with its input as JSON, a stream answered as
// newline-delimited JSON, and the hub's OpenAPI document
// (sparrow.bridges.http). It runs in the extension host, so a call never
// depends on the hub's CORS policy.
import { downloaded, request, type Method, type Model } from "../../../../../go/cmd/sparrow/shell/view.js";

/** An error the hub answered, as `application/problem+json`. */
export interface ProblemBody {
  status?: number;
  title?: string;
  detail?: string;
  code?: string;
  details?: { type: number; value: unknown };
}

export class Problem extends Error {
  constructor(readonly problem: ProblemBody) {
    super(problem.detail || problem.title || problem.code || "the call failed");
  }
}

/** Where a transport gets the credential of each call: none for an anonymous one. */
export interface Credentials {
  token(): Promise<string | undefined>;
  /** Gets a new token after the hub refused `stale`; whether there is one to try. */
  renew(stale: string | undefined): Promise<boolean>;
}

export type Fetch = typeof fetch;

/** Reads a failed response as a problem. */
async function problemOf(res: Response): Promise<Problem> {
  const text = await res.text().catch(() => "");
  try {
    const p = JSON.parse(text);
    if (p && typeof p === "object") return new Problem(p);
  } catch {
    /* not JSON: the status says what it can */
  }
  const code = res.status === 401 ? "unauthenticated" : "error";
  return new Problem({ status: res.status, code, detail: text.slice(0, 1024).trim() || res.statusText });
}

/** The lines of a newline-delimited JSON body, each parsed; a last line `{"error": ...}` is thrown. */
export async function* lines(body: ReadableStream<Uint8Array>): AsyncGenerator<unknown> {
  const dec = new TextDecoder();
  const reader = body.getReader();
  let buf = "";
  for (;;) {
    const { done, value } = await reader.read();
    buf += dec.decode(value, { stream: !done });
    for (let i = buf.indexOf("\n"); i >= 0; i = buf.indexOf("\n")) {
      const line = buf.slice(0, i).trim();
      buf = buf.slice(i + 1);
      if (line) yield item(JSON.parse(line));
    }
    if (done) break;
  }
  if (buf.trim()) yield item(JSON.parse(buf));
}

function item(x: unknown): unknown {
  if (x && typeof x === "object" && "error" in x && (x as { error?: ProblemBody }).error) throw new Problem((x as { error: ProblemBody }).error);
  return x;
}

export class Transport {
  constructor(
    readonly base: string,
    private readonly credentials: Credentials,
    private readonly fetchImpl: Fetch = fetch,
  ) {}

  /** One request, carrying the credential; sent again once with a new token after the hub refuses the first. */
  async send(url: string, init: RequestInit): Promise<Response> {
    const go = async (token: string | undefined) => {
      const headers = new Headers(init.headers);
      if (token) headers.set("Authorization", "Bearer " + token);
      return this.fetchImpl(url, { ...init, headers });
    };
    const used = await this.credentials.token();
    const res = await go(used);
    if (res.status !== 401 || !used || !(await this.credentials.renew(used))) return res;
    return go(await this.credentials.token());
  }

  /** The hub's OpenAPI document for the caller. */
  async openapi(signal?: AbortSignal): Promise<unknown> {
    const res = await this.send(this.base + "/sparrow/openapi.json", { signal });
    if (!res.ok) throw await problemOf(res);
    return res.json();
  }

  /** The bytes of an asset by its hash (sparrow.views.code), for the caller to check. */
  async asset(hash: string, signal?: AbortSignal): Promise<Uint8Array> {
    const res = await this.send(`${this.base}/sparrow/assets/${encodeURIComponent(hash)}`, { signal });
    if (!res.ok) throw await problemOf(res);
    return new Uint8Array(await res.arrayBuffer());
  }

  /**
   * A call of a method: its result, or for a method whose output is a stream
   * an iterator of its items that ends when the stream does, as `signal` may
   * end it; for a download, its bytes and their type (a `Download`).
   */
  async call(model: Model, me: Method, input: unknown, signal?: AbortSignal): Promise<unknown> {
    const q = request(model, me, input);
    const res = await this.send(this.base + q.path, { method: "POST", headers: { "Content-Type": q.type }, body: q.body as BodyInit, signal });
    if (!res.ok) throw await problemOf(res);
    if (me.outStream) return res.body ? lines(res.body) : (async function* () {})();
    if (me.download) return downloaded(me, res.status, res.headers.get("Content-Type"), res.headers.get("Sparrow-Output"), new Uint8Array(await res.arrayBuffer()));
    const text = await res.text();
    return text ? JSON.parse(text) : null;
  }
}
