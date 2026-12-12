// The files of a facet that implements `sparrow.files` (sparrow.files, sparrow.heron.tools.vscode.hub_files),
// as plain calls over the person's Sparrow session, with no VS Code in them: stat, list, read and write as byte
// streams, folders, renames, and a watch that goes on across what passes. index.ts and filesystem.ts give them
// to VS Code as the file system of the scheme `sparrow`.
import type { Channel, ChannelSink } from "@aiviarium/sparrow-client";
import { reopening } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { Model } from "./hub";
import { Problem } from "./transport";

/** The interface's name. */
export const FILES = "sparrow.files";

/** The methods of the interface's one service, 0 `Files`, by their numbers: a facet that implements it may name them as it likes. */
export const method = { stat: 0, list: 1, read: 2, write: 3, makeDirectory: 4, delete: 5, rename: 6, watch: 7 } as const;
type Op = keyof typeof method;

/** Opens a call of one of those methods on a facet of a hub, over the session. */
export type OpenCall = (facet: string, method: number, input: unknown, sink: ChannelSink, signal: AbortSignal) => Promise<Channel> | Channel;

export interface Stat {
  type: "file" | "directory";
  size: number;
  /** Milliseconds since the epoch. */
  modified: number;
  created: number;
  revision?: string;
  readonly: boolean;
  link: boolean;
}

export interface Entry {
  name: string;
  type: "file" | "directory";
  link: boolean;
}

export interface Change {
  kind: "created" | "changed" | "deleted";
  path: string;
}

/** What a file call failed with, as VS Code's file system errors tell it (sparrow.files.clients.host_errors). */
export type Failure = "notFound" | "exists" | "denied" | "unavailable" | "isDirectory" | "notDirectory" | "other";

export class FilesError extends Error {
  /** The hub it came from, once its address is known. */
  hub?: string;
  constructor(
    readonly kind: Failure,
    message: string,
    /** The hub wants the caller signed in. */
    readonly signIn = false,
  ) {
    super(message);
  }
}

/** The status name and message a failure carries: a problem the sink ended the call with, or an error of the session. */
function describe(e: unknown): { code?: string; message: string; notDispatched: boolean } {
  if (e instanceof Problem) {
    const { code, status, detail } = e.problem;
    // A hub's HTTP answers say it by their status where they carry no code of their own.
    const byStatus = status === 401 ? "unauthenticated" : status === 403 ? "permission_denied" : status === 502 || status === 503 || status === 504 ? "unavailable" : undefined;
    return { code: code && code !== "error" ? code : byStatus, message: detail || e.message, notDispatched: false };
  }
  // A request that never reached the hub: `fetch` fails with a TypeError, and a deadline with a TimeoutError.
  if (e instanceof TypeError || (e as Error | undefined)?.name === "TimeoutError") return { code: "unavailable", message: (e as Error).message, notDispatched: false };
  const x = (e ?? {}) as { code?: unknown; rawMessage?: unknown; message?: unknown; notDispatched?: unknown };
  const message = typeof x.rawMessage === "string" && x.rawMessage ? x.rawMessage : typeof x.message === "string" ? x.message : String(e);
  return { code: typeof x.code === "string" && /^[a-z_]+$/.test(x.code) ? x.code : undefined, message, notDispatched: x.notDispatched === true };
}

/** A failure as the error a host is told of: by its status, and for `failed_precondition` by the call that made it. */
export function failure(e: unknown, op: Op): FilesError {
  if (e instanceof FilesError) return e;
  const { code, message } = describe(e);
  switch (code) {
    case "not_found": return new FilesError("notFound", message);
    case "already_exists": return new FilesError("exists", message);
    case "permission_denied": return new FilesError("denied", message);
    case "unauthenticated": return new FilesError("denied", message, true);
    case "failed_precondition": return new FilesError(op === "read" || op === "write" ? "isDirectory" : op === "list" ? "notDirectory" : "other", message);
    case "unavailable": case "going_away": case "not_ready": case "deadline_exceeded": return new FilesError("unavailable", message);
    default: return new FilesError("other", message);
  }
}

/** The text of a failure without the `sparrow: status:` the session puts before it. */
const plain = (text: string) => text.replace(/^sparrow: [a-z_()0-9]+(: )?/, "");

const toMs = (v: unknown, or = 0) => {
  const t = typeof v === "string" ? Date.parse(v) : NaN;
  return Number.isNaN(t) ? or : t;
};
const kindOf = (v: unknown): "file" | "directory" => {
  if (v === "file" || v === "directory") return v;
  throw new FilesError("other", `the facet answered a file of the type ${JSON.stringify(v)}`);
};

/** A `FileStat` as the JSON form gives it. */
export function statOf(j: unknown): Stat {
  const o = (j ?? {}) as Record<string, unknown>;
  const modified = toMs(o.modified);
  return { ...(typeof o.revision === "string" && o.revision ? { revision: o.revision } : {}), type: kindOf(o.type), size: Number(o.size ?? 0), modified, created: toMs(o.created, modified), readonly: o.readonly === true, link: o.link === true };
}

const entryOf = (j: unknown): Entry => {
  const o = (j ?? {}) as Record<string, unknown>;
  if (typeof o.name !== "string") throw new FilesError("other", "the facet answered an entry with no name");
  return { name: o.name, type: kindOf(o.type), link: o.link === true };
};

const changeOf = (j: unknown): Change => {
  const o = (j ?? {}) as Record<string, unknown>;
  if ((o.kind !== "created" && o.kind !== "changed" && o.kind !== "deleted") || typeof o.path !== "string") throw new FilesError("other", "the facet answered a change that isn't one");
  return { kind: o.kind, path: o.path };
};

/** How much of a file goes in one write of the byte stream: the session splits it further by the hub's limits, and the call can be ended between two. */
const writeChunk = 1 << 20;

/** The waits, in ms, before a call is made again that failed because the hub wasn't there. */
export const retryWaits = [250, 1000];

const sleep = (ms: number, signal?: AbortSignal) =>
  new Promise<void>((done) => {
    const stop = () => (clearTimeout(t), done());
    const t = setTimeout(() => (signal?.removeEventListener("abort", stop), done()), ms);
    signal?.addEventListener("abort", stop, { once: true });
  });

const concat = (parts: Uint8Array[]): Uint8Array => {
  const out = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
  let at = 0;
  for (const p of parts) (out.set(p, at), (at += p.length));
  return out;
};

export class FilesClient {
  constructor(
    private readonly open: OpenCall,
    /** The waits before a call is made again; the tests shorten them. */
    private readonly waits: { retry?: number[]; reopen?: number[]; cause?: number; quiet?: number } = {},
  ) {}

  /** Makes a call and settles with its result and the bytes it carried, or with how it failed; `send` makes the input's byte stream. */
  private async run(facet: string, m: number, input: unknown, signal: AbortSignal, send?: (c: Channel) => Promise<void>): Promise<{ value: unknown; bytes: Uint8Array[] }> {
    const bytes: Uint8Array[] = [];
    let settle!: (r: { value: unknown } | { error: unknown }) => void;
    const result = new Promise<{ value: unknown } | { error: unknown }>((r) => (settle = r));
    const cancel = () => settle({ error: new FilesError("other", "the call was cancelled") });
    signal.addEventListener("abort", cancel, { once: true });
    const sink: ChannelSink = {
      item() {},
      data: (_path, b) => void (b.length && bytes.push(b)),
      end: (r) => settle(r?.error !== undefined ? { error: new Problem({ code: r.code, detail: plain(r.error) }) } : { value: r?.value }),
    };
    void (async () => {
      try {
        const call = await this.open(facet, m, input, sink, signal);
        await send?.(call);
      } catch (e) {
        // The callee may refuse a call before it has read all its input: what it says is the cause, and comes in a moment.
        await Promise.race([result, sleep(this.waits.cause ?? 100)]);
        // A problem the call never started with, the hub's refusal or its not being there, is no reason to try it again.
        settle({ error: e instanceof Problem ? failure(e, "stat") : e });
      }
    })();
    try {
      const r = await result;
      if ("error" in r) throw r.error;
      return { value: r.value, bytes };
    } finally {
      signal.removeEventListener("abort", cancel);
    }
  }

  /** `run`, made again, after a wait, where the hub wasn't there: for a call that changes nothing, and for any call the session didn't send. */
  private async attempt<T>(op: Op, idempotent: boolean, signal: AbortSignal, f: () => Promise<T>): Promise<T> {
    for (let i = 0; ; i++) {
      try {
        return await f();
      } catch (e) {
        const err = failure(e, op);
        const waits = this.waits.retry ?? retryWaits;
        if (e instanceof FilesError || err.kind !== "unavailable" || !(idempotent || describe(e).notDispatched) || i >= waits.length || signal.aborted) throw err;
        await sleep(waits[i], signal);
      }
    }
  }

  async stat(facet: string, path: string, signal = new AbortController().signal): Promise<Stat> {
    return statOf((await this.attempt("stat", true, signal, () => this.run(facet, method.stat, { path }, signal))).value);
  }

  async list(facet: string, path: string, signal = new AbortController().signal): Promise<Entry[]> {
    const { value } = await this.attempt("list", true, signal, () => this.run(facet, method.list, { path }, signal));
    if (!Array.isArray(value)) throw new FilesError("other", "the facet answered a folder that isn't a list");
    return value.map(entryOf);
  }

  /** The bytes of a file, read as the session carries them. */
  async read(facet: string, path: string, signal = new AbortController().signal): Promise<Uint8Array> {
    return concat((await this.attempt("read", true, signal, () => this.run(facet, method.read, { path }, signal))).bytes);
  }

  /** Writes a file whole, its bytes sent as a stream, and tells what it is then. The facet leaves it as it was where the call fails or is ended before the stream is. */
  async write(facet: string, path: string, data: Uint8Array, o: { create: boolean; overwrite: boolean; revision?: string }, signal = new AbortController().signal): Promise<Stat> {
    const input = { path, create: o.create, overwrite: o.overwrite, ...(o.revision ? { revision: o.revision } : {}) };
    const send = async (c: Channel) => {
      for (let at = 0; at < data.length; at += writeChunk) await c.write("/data", data.subarray(at, at + writeChunk), false);
      await c.close(); // ends the byte stream, and the call's input
    };
    return statOf((await this.attempt("write", false, signal, () => this.run(facet, method.write, input, signal, send))).value);
  }

  async makeDirectory(facet: string, path: string, signal = new AbortController().signal): Promise<void> {
    await this.attempt("makeDirectory", false, signal, () => this.run(facet, method.makeDirectory, { path }, signal));
  }

  async delete(facet: string, path: string, recursive: boolean, signal = new AbortController().signal): Promise<void> {
    await this.attempt("delete", false, signal, () => this.run(facet, method.delete, { path, recursive }, signal));
  }

  async rename(facet: string, from: string, to: string, overwrite: boolean, signal = new AbortController().signal): Promise<void> {
    await this.attempt("rename", false, signal, () => this.run(facet, method.rename, { from, to, overwrite }, signal));
  }

  /**
   * The changes at a path, or under it where `recursive`, for as long as `signal` lasts. A watch the hub ends for a
   * reason that passes, or because it dropped changes (`resource_exhausted`), is opened again, and once it is
   * again, the path is said to have changed, for the changes that came while it wasn't (sparrow.files.serving.watch_coalesced).
   */
  async *watch(facet: string, path: string, recursive: boolean, signal: AbortSignal): AsyncGenerator<Change> {
    let opened = 0;
    yield* reopening<Change>(() => this.changes(facet, path, recursive, signal, opened++ > 0), {
      signal,
      waits: this.waits.reopen,
      again: (e) => e instanceof Problem && e.problem.code === "resource_exhausted",
    });
  }

  /** One opening of a watch: its changes as the facet sends them, and where it opens again, the path changed once the watch has lasted a moment. */
  private async *changes(facet: string, path: string, recursive: boolean, signal: AbortSignal, again: boolean): AsyncGenerator<Change> {
    const queue: unknown[] = [];
    let ended: { error?: Problem } | undefined;
    let quiet = false;
    let wake: (() => void) | undefined;
    const poke = () => (wake?.(), (wake = undefined));
    const stop = new AbortController();
    const quit = () => (stop.abort(), poke());
    signal.addEventListener("abort", quit, { once: true });
    const sink: ChannelSink = {
      item: (v) => (queue.push(v), poke()),
      data() {},
      end: (r) => ((ended = { error: r?.error === undefined ? undefined : new Problem({ code: r.code, detail: plain(r.error) }) }), poke()),
    };
    try {
      try {
        await this.open(facet, method.watch, { path, recursive }, sink, stop.signal);
      } catch (e) {
        const { code, message } = describe(e);
        throw new Problem({ code, detail: plain(message) });
      }
      let told = !again;
      if (!told) void sleep(this.waits.quiet ?? 1000, stop.signal).then(() => ((quiet = !stop.signal.aborted), poke()));
      for (;;) {
        while (queue.length) yield changeOf(queue.shift());
        if (stop.signal.aborted) return;
        // A watch is open until its caller ends it: the facet ending it is a failure, which passes where it says so.
        if (ended) throw ended.error ?? new Problem({ code: "unavailable", detail: "the watch ended" });
        if (!told && quiet) (told = true), yield { kind: "changed", path };
        else await new Promise<void>((r) => (wake = r));
      }
    } finally {
      signal.removeEventListener("abort", quit);
      stop.abort();
    }
  }
}

// -- Where a file is: sparrow://<hub authority>/<facet>/<path>.

/**
 * What a URI's path names: the facet, the longest of the `facets` of the hub that starts it, and the path in it.
 * VS Code reads a URI's path decoded, so a facet named `node/files`, which the URI has as `node%2Ffiles`, is
 * told by the names the hub has; none for a path that names no facet's.
 */
export function addressOf(uriPath: string, facets: readonly string[]): { facet: string; path: string } | undefined {
  const parts = uriPath.split("/").slice(1);
  for (let n = parts.length; n > 0; n--) {
    const facet = parts.slice(0, n).join("/");
    if (facets.includes(facet)) return { facet, path: "/" + parts.slice(n).join("/").replace(/\/+$/, "") };
  }
  return undefined;
}

/** The path of a URI for a path of a facet: `/` and the facet's name, then the path. */
export const uriPathOf = (facet: string, path: string): string => "/" + facet + (path === "/" ? "" : path);

/** The names of a hub's facets that implement `sparrow.files`. */
export const filesFacets = (m: Model): string[] => Object.values(m.facets).filter((f) => f.iface === FILES).map((f) => f.name).sort();
