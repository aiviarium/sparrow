// A facet that implements `sparrow.files` over a tree in memory, and a hub that serves it to the extension: the
// facet's schema and handlers, as a Sparrow server answers them, and on top of them the Web Profile of the hub (its
// OpenAPI document, the connect request and a WebSocket), so a test can open the facet's files as a person's
// editor does, with nothing of the real hub but its protocol.
import { FacetBuilder, Session, SparrowError, SUBPROTOCOL, T, byteStream, field, list, makeSchema, optionalField, schema, stream, webSocketConn, type Schema, type WebSocketLike } from "@aiviarium/sparrow";
import { encodeHash } from "@aiviarium/sparrow-client";
import { WebSocketServer } from "ws";
import { fakeHub, type FakeHub, type FakeHubOptions } from "./fakehub";

type Node = { type: "file"; data: Uint8Array; modified: Date; created: Date } | { type: "directory"; modified: Date; created: Date };
export interface Change {
  kind: "created" | "changed" | "deleted";
  path: string;
}

const fail = (code: string, message: string) => new SparrowError(code, message);

/** The tree of a facet, with the behaviour the spec's rules ask of one (sparrow.files.serving). */
export class MemFiles {
  readonly nodes = new Map<string, Node>([["/", { type: "directory", modified: new Date(1e12), created: new Date(1e12) }]]);
  private watchers = new Set<{ path: string; recursive: boolean; push(c: Change): void }>();
  /** The paths read, written and so on, in order, as `method path`. */
  readonly log: string[] = [];
  /** A clock that moves a second for each change, so a test can tell what changed last. */
  private clock = 1.7e12;
  checked = false;

  constructor(tree: Record<string, string | null> = {}) {
    for (const [path, text] of Object.entries(tree)) {
      const parts = path.split("/").slice(1);
      for (let i = 1; i < parts.length; i++) this.dir("/" + parts.slice(0, i).join("/"));
      if (text === null) this.dir(path);
      else this.nodes.set(path, { type: "file", data: new TextEncoder().encode(text), modified: this.now(), created: this.now() });
    }
  }

  private now(): Date {
    return new Date((this.clock += 1000));
  }

  private dir(path: string) {
    if (!this.nodes.has(path)) this.nodes.set(path, { type: "directory", modified: this.now(), created: this.now() });
  }

  private check(path: unknown): string {
    if (typeof path !== "string" || !/^\/([^/]+(\/[^/]+)*)?$/.test(path) || path.split("/").some((n) => n === "." || n === "..")) throw fail("invalid_argument", `${JSON.stringify(path)} is no path`);
    return path;
  }

  private node(path: string): Node {
    const n = this.nodes.get(path);
    if (!n) throw fail("not_found", `${path} is not there`);
    return n;
  }

  private parent(path: string) {
    const at = path.slice(0, path.lastIndexOf("/")) || "/";
    const p = this.nodes.get(at);
    if (!p) throw fail("failed_precondition", `the folder ${at} is not there`);
    if (p.type !== "directory") throw fail("failed_precondition", `${at} is not a folder`);
  }

  private emit(kind: Change["kind"], path: string) {
    for (const w of this.watchers) {
      const inside = path === w.path || path.startsWith(w.path === "/" ? "/" : w.path + "/");
      const direct = (path.slice(0, path.lastIndexOf("/")) || "/") === w.path;
      if (inside && (w.recursive || direct || path === w.path)) w.push({ kind, path });
    }
  }

  watch(path: string, recursive: boolean, push: (c: Change) => void): () => void {
    const w = { path: this.check(path), recursive, push };
    this.watchers.add(w);
    return () => void this.watchers.delete(w);
  }

  get watching(): number {
    return this.watchers.size;
  }

  stat(path: string) {
    this.log.push("stat " + path);
    const n = this.node(this.check(path));
    return { type: n.type, size: n.type === "file" ? n.data.length : 0, modified: n.modified, created: n.created, ...(n.type === "file" ? { mediaType: "text/plain", ...(this.checked ? { revision: n.modified.toISOString() } : {}) } : {}) };
  }

  list(path: string) {
    this.log.push("list " + path);
    const n = this.node(this.check(path));
    if (n.type !== "directory") throw fail("failed_precondition", `${path} is not a folder`);
    const prefix = path === "/" ? "/" : path + "/";
    return [...this.nodes]
      .filter(([p]) => p !== "/" && p.startsWith(prefix) && !p.slice(prefix.length).includes("/"))
      .map(([p, x]) => ({ name: p.slice(prefix.length), type: x.type, size: x.type === "file" ? x.data.length : 0, modified: x.modified }))
      .sort((a, b) => (a.name < b.name ? -1 : 1));
  }

  read(path: string, offset = 0, length?: number): Uint8Array {
    this.log.push("read " + path);
    const n = this.node(this.check(path));
    if (n.type !== "file") throw fail("failed_precondition", `${path} is a folder`);
    return n.data.subarray(Math.min(offset, n.data.length), length === undefined ? undefined : Math.min(offset + length, n.data.length));
  }

  write(path: string, data: Uint8Array, create: boolean, overwrite: boolean) {
    this.log.push("write " + path);
    this.check(path);
    const was = this.nodes.get(path);
    if (was?.type === "directory") throw fail("failed_precondition", `${path} is a folder`);
    if (!was && !create) throw fail("not_found", `${path} is not there`);
    if (was && !overwrite) throw fail("already_exists", `${path} is there`);
    this.parent(path);
    this.nodes.set(path, { type: "file", data, modified: this.now(), created: was?.created ?? this.now() });
    this.emit(was ? "changed" : "created", path);
    return this.stat(path);
  }

  mkdir(path: string) {
    this.log.push("mkdir " + path);
    this.check(path);
    if (this.nodes.has(path)) throw fail("already_exists", `${path} is there`);
    this.parent(path);
    this.dir(path);
    this.emit("created", path);
  }

  delete(path: string, recursive: boolean) {
    this.log.push("delete " + path);
    const n = this.node(this.check(path));
    const inside = [...this.nodes.keys()].filter((p) => p.startsWith(path + "/"));
    if (n.type === "directory" && inside.length && !recursive) throw fail("failed_precondition", `${path} is a folder that isn't empty`);
    for (const p of [...inside, path]) {
      this.nodes.delete(p);
      this.emit("deleted", p);
    }
  }

  rename(from: string, to: string, overwrite: boolean) {
    this.log.push(`rename ${from} ${to}`);
    this.node(this.check(from));
    this.check(to);
    if (this.nodes.has(to) && !overwrite) throw fail("already_exists", `${to} is there`);
    this.parent(to);
    for (const [p, x] of [...this.nodes].filter(([p]) => p === from || p.startsWith(from + "/"))) {
      this.nodes.delete(p);
      this.emit("deleted", p);
      const q = to + p.slice(from.length);
      this.nodes.set(q, x);
      this.emit("created", q);
    }
  }

  /** The text of a file. */
  text(path: string): string | undefined {
    const n = this.nodes.get(path);
    return n?.type === "file" ? new TextDecoder().decode(n.data) : undefined;
  }

  /** Changes a file as another client would, with a change told to the watchers. */
  put(path: string, text: string) {
    const was = this.nodes.get(path);
    this.nodes.set(path, { type: "file", data: new TextEncoder().encode(text), modified: this.now(), created: was?.created ?? this.now() });
    this.emit(was ? "changed" : "created", path);
  }
}

/** The facet, as the Go hub's `sparrow.files` (sparrow.files.serving): service 0 `Files`, its methods and types by the interface's numbers. */
export function filesFacet(name: string) {
  const b = new FacetBuilder(name, "1.0.0", { id: 16 });
  const fileType = b.enum("FileType", ["file", "directory"], { id: 64 });
  const st = b.struct("FileStat", [field("type", fileType.type), field("size", T.uint), field("modified", T.timestamp), optionalField("created", T.timestamp), optionalField("readonly", T.bool), optionalField("link", T.bool), optionalField("mediaType", T.string), optionalField("revision", T.string)], { id: 65 });
  const entry = b.struct("FileEntry", [field("name", T.string), field("type", fileType.type), optionalField("size", T.uint), optionalField("modified", T.timestamp), optionalField("link", T.bool)], { id: 66 });
  const entries = b.alias("FileEntries", list(entry), { id: 67 });
  const kind = b.enum("ChangeKind", ["created", "changed", "deleted"], { id: 68 });
  const change = b.struct("FileChange", [field("kind", kind.type), field("path", T.string)], { id: 69 });
  const path = b.struct("PathInput", [field("path", T.string)], { id: 70 });
  const read = b.struct("ReadInput", [field("path", T.string), optionalField("offset", T.uint), optionalField("length", T.uint)], { id: 71 });
  const write = b.struct("WriteInput", [field("path", T.string), field("data", byteStream()), optionalField("create", T.bool), optionalField("overwrite", T.bool), optionalField("revision", T.string)], { id: 72 });
  const del = b.struct("DeleteInput", [field("path", T.string), optionalField("recursive", T.bool)], { id: 73 });
  const rename = b.struct("RenameInput", [field("from", T.string), field("to", T.string), optionalField("overwrite", T.bool)], { id: 74 });
  const watch = b.struct("WatchInput", [field("path", T.string), optionalField("recursive", T.bool)], { id: 75 });
  const files = b.service("Files", { id: 0 });
  files.method("stat", path, st, { id: 0, idempotent: true });
  files.method("list", path, entries, { id: 1, idempotent: true });
  files.method("read", read, byteStream(), { id: 2, idempotent: true });
  files.method("write", write, st, { id: 3 });
  files.method("makeDirectory", path, T.unit, { id: 4 });
  files.method("delete", del, T.unit, { id: 5 });
  files.method("rename", rename, T.unit, { id: 6 });
  files.method("watch", watch, stream(change), { id: 7 });
  return b.build();
}

/** What a served facet lets a test do to the hub's side of it. */
export interface Served {
  files: MemFiles;
  /** The sessions of the hub, the latest last. */
  sessions: Session[];
  /** Ends the watches the way a hub that drops what a caller can't keep up with does. */
  exhaust(): void;
  /** Ends every session as a link that drops does. */
  drop(): Promise<void>;
  /** How many calls of each method came in. */
  calls: Record<string, number>;
  /** Called on a call of the method, with its input, before it is served: it may throw what the facet answers. */
  before?: (method: string, input: unknown) => void | Promise<void>;
}

const CHUNK = 64 << 10;

/** The handlers of a facet that implements `sparrow.files` over a tree in memory. */
export function filesHandlers(name: string, served: Served) {
  const { files } = served;
  const counted =
    <A extends unknown[], R>(method: string, f: (...a: A) => R) =>
    async (...a: A): Promise<Awaited<R>> => {
      served.calls[method] = (served.calls[method] ?? 0) + 1;
      await served.before?.(method, a[0]);
      return (await f(...a)) as Awaited<R>;
    };
  const exhausted = new Set<() => void>();
  served.exhaust = () => exhausted.forEach((f) => f());
  return {
    [name]: {
      stat: counted("stat", (i: { path: string }) => files.stat(i.path)),
      list: counted("list", (i: { path: string }) => files.list(i.path)),
      read: counted("read", async (i: { path: string; offset?: number | bigint; length?: number | bigint }, ctx: { sendBytes(t: number, d: Uint8Array, fin?: boolean): Promise<void> }) => {
        const data = files.read(i.path, i.offset === undefined || i.offset === null ? 0 : Number(i.offset), i.length === undefined || i.length === null ? undefined : Number(i.length));
        for (let at = 0; at < data.length; at += CHUNK) await ctx.sendBytes(0, data.subarray(at, at + CHUNK), false);
        await ctx.sendBytes(0, new Uint8Array(0), true);
      }),
      write: counted("write", async (i: { path: string; data: number; create?: boolean; overwrite?: boolean; revision?: string }, ctx: { byteChunks(t: number): AsyncIterable<Uint8Array> }) => {
        const parts: Uint8Array[] = [];
        for await (const c of ctx.byteChunks(i.data)) parts.push(c);
        const data = new Uint8Array(parts.reduce((n, p) => n + p.length, 0));
        let at = 0;
        for (const p of parts) (data.set(p, at), (at += p.length));
        if (i.revision && i.revision !== files.stat(i.path).revision) throw fail("aborted", "file changed");
        return files.write(i.path, data, i.create === true, i.overwrite === true);
      }),
      makeDirectory: counted("makeDirectory", (i: { path: string }) => files.mkdir(i.path)),
      delete: counted("delete", (i: { path: string; recursive?: boolean }) => files.delete(i.path, i.recursive === true)),
      rename: counted("rename", (i: { from: string; to: string; overwrite?: boolean }) => files.rename(i.from, i.to, i.overwrite === true)),
      watch: counted("watch", async function* (i: { path: string; recursive?: boolean }, ctx: { signal: AbortSignal }) {
        const queue: Change[] = [];
        let wake: (() => void) | undefined;
        let over: SparrowError | undefined;
        const stop = files.watch(i.path, i.recursive === true, (c) => (queue.push(c), wake?.()));
        const drop = () => ((over = fail("resource_exhausted", "the caller can't keep up")), wake?.());
        exhausted.add(drop);
        ctx.signal.addEventListener("abort", () => wake?.(), { once: true });
        try {
          for (;;) {
            while (queue.length) yield queue.shift();
            if (over) throw over;
            if (ctx.signal.aborted) return;
            await new Promise<void>((r) => (wake = r));
          }
        } finally {
          stop();
          exhausted.delete(drop);
        }
      }),
    },
  };
}

/** The hub's side of a session with the facet, served over a pair of connections or a WebSocket. */
export function serve(name: string, tree: Record<string, string | null> = {}) {
  const served: Served = { files: new MemFiles(tree), sessions: [], exhaust() {}, calls: {}, async drop() { await Promise.all(this.sessions.map((s) => s.close().catch(() => undefined))); } };
  const sc: Schema = makeSchema("hub", "1.0.0", [filesFacet(name)]);
  const handlers = filesHandlers(name, served);
  return { served, schema: sc, handlers };
}

/** The OpenAPI document of a hub with the facet: listed as it implements `sparrow.files`, the interface its tag names. */
export const filesDoc = (name: string, title = "Project files") => ({
  info: { title: "Hub" },
  tags: [{ name, "x-sparrow-title": title, "x-sparrow-version": "1.0.0", "x-sparrow-interface": "sparrow.files", "x-sparrow-unlisted": true }],
  paths: {},
  components: { schemas: {} },
});

/** A hub on loopback whose one facet implements `sparrow.files`: HTTP for its document and its Web Profile, WebSocket for the person's session. */
export async function filesHub(name: string, tree: Record<string, string | null> = {}, o: Partial<FakeHubOptions> = {}): Promise<FakeHub & { served: Served }> {
  const { served, schema: sc, handlers } = serve(name, tree);
  const hash = schema.schemaHash(sc);
  let url = "";
  const hub = await fakeHub({
    openapi: filesDoc(name),
    ...o,
    call: (r) => {
      if (r.path === "/sparrow/connect") {
        const body = JSON.parse(r.body || "{}");
        if (body.refresh) return { ticket: "ticket-refresh" };
        return {
          ticket: "ticket-1", ticketExpiresAt: "2099-01-01T00:00:00Z", sessionExpiresAt: "2099-01-01T08:00:00Z", endpoints: { websocket: url.replace("http:", "ws:") + "/sparrow/ws" },
          protocolVersions: [1], schemaHash: encodeHash(hash), schemaUrl: `/sparrow/schema/${encodeHash(hash)}`, serverCertificateHashes: null,
        };
      }
      if (r.path.startsWith("/sparrow/schema/")) return schema.encodeSchema(sc);
      return o.call?.(r);
    },
  });
  url = hub.url;
  const wss = new WebSocketServer({ noServer: true, handleProtocols: (p) => (p.has(SUBPROTOCOL) ? SUBPROTOCOL : false) });
  hub.server.on("upgrade", (req, socket, head) => wss.handleUpgrade(req, socket, head, (ws) => wss.emit("connection", ws, req)));
  wss.on("connection", (ws) => {
    const p = Session.accept(webSocketConn(ws as unknown as WebSocketLike), { schema: sc, handlers });
    p.then((s) => served.sessions.push(s), () => undefined);
  });
  const close = hub.close;
  hub.close = async () => {
    wss.close();
    await close();
  };
  return Object.assign(hub, { served });
}
