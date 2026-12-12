// The files of a facet as one file system for a whole editor, with no VS Code in it
// (sparrow.heron.tools.vscode.hub_files): where a `sparrow:` URI leads, what is done there, and the watches the editor
// keeps there, over the hubs a person has added. filesystem.ts hands it to VS Code.
import { addressOf, failure, FilesClient, FilesError, uriPathOf, type Change, type Entry, type OpenCall, type Stat } from "./files";

/** A hub as the files see it. */
export interface MountedHub {
  url: string;
  /** The names of its facets that implement `sparrow.files`; with `fresh`, as the hub says them now. */
  facets(fresh?: boolean): Promise<string[]>;
  /** A call of one of the interface's methods on a facet of the hub. */
  open: OpenCall;
}

/** The authority of a hub's URL (sparrow.files.clients.files_uri): its host and port, in lower case. */
export function authorityOf(url: string): string | undefined {
  try {
    return new URL(url).host.toLowerCase();
  } catch {
    return undefined;
  }
}

/** The address a person most likely means by an authority no hub has: plain `http` for a machine of their own, `https` for the rest. */
export function guessHub(authority: string): string {
  const host = authority.replace(/:\d+$/, "").replace(/^\[|\]$/g, "");
  const here = host === "localhost" || host.endsWith(".localhost") || host.endsWith(".local") || host === "::1" || /^127\./.test(host);
  return `${here ? "http" : "https"}://${authority}`;
}

/** A URI whose authority names no hub of the person's. */
export class UnknownHub extends FilesError {
  constructor(readonly authority: string) {
    super("unavailable", `Sparrow has no hub at ${authority}.`);
  }
}

/** What a path is: a folder of a facet, a path in one, or the folders above the facets, which are only there to reach them. */
type Where = { kind: "files"; hub: MountedHub; client: FilesClient; facet: string; path: string } | { kind: "above"; names: string[] };

const folder: Stat = { type: "directory", size: 0, modified: 0, created: 0, readonly: true, link: false };

/** The names under a path that is the start of facets' names, as `/a` is of `a/b`: undefined for a path that is not. */
export function namesAbove(path: string, facets: readonly string[]): string[] | undefined {
  const at = path === "/" ? [] : path.replace(/\/+$/, "").split("/").slice(1);
  const names = new Set<string>();
  for (const f of facets) {
    const parts = f.split("/");
    if (parts.length > at.length && at.every((p, i) => parts[i] === p)) names.add(parts[at.length]);
  }
  return names.size ? [...names].sort() : undefined;
}

export type Edge = { kind: "created" | "changed" | "deleted"; authority: string; path: string };

/**
 * A glob of the kind an editor's exclude lists use as a test of a path with no leading `/`: `*` and `?` stop at a `/`,
 * `**` doesn't, `**` and its `/` may be no folders at all, `{a,b}` is either, and `[a-z]` one of a range.
 */
export function globTest(glob: string): (path: string) => boolean {
  let re = "";
  let depth = 0;
  for (let i = 0; i < glob.length; i++) {
    const c = glob[i];
    if (c === "*" && glob[i + 1] === "*") {
      if (glob[i + 2] === "/") ((re += "(?:.*/)?"), (i += 2));
      else if (i === glob.length - 2 && glob[i - 1] === "/") (re = re.slice(0, -1) + "(?:/.*)?"), i++; // `a/**` is `a` too
      else ((re += ".*"), i++);
    } else if (c === "*") re += "[^/]*";
    else if (c === "?") re += "[^/]";
    else if (c === "{") (depth++, (re += "(?:"));
    else if (c === "}" && depth) (depth--, (re += ")"));
    else if (c === "," && depth) re += "|";
    else if (c === "[" && glob.indexOf("]", i + 2) > 0) {
      const end = glob.indexOf("]", i + 2);
      const set = glob.slice(i + 1, end).replace(/^!/, "^").replace(/[\\\]]/g, "\\$&");
      re += `[${set}]`;
      i = end;
    } else re += c.replace(/[.+^$()|\\\]{}[]/g, "\\$&");
  }
  const test = new RegExp(`^${re}$`, "s");
  return (path) => test.test(path);
}

/** A watch of the editor: a place, what it leaves out, and where it tells what changed. */
class Sub {
  /** Ends its part in the watch of the facet; unset while it has none. */
  off?: () => void;
  timer?: ReturnType<typeof setTimeout>;
  dead = false;
  constructor(
    readonly authority: string,
    readonly path: string,
    readonly recursive: boolean,
    /** Whether a change is one it leaves out, by its path in the watched folder and in the facet. */
    readonly left: (inFolder: string, inFacet: string) => boolean,
    readonly onBatch: (edges: Edge[]) => void,
  ) {}
}

/** One watch of a facet's path, which every watch of the editor for it shares. */
class Shared {
  readonly subs = new Set<(c: Change) => void>();
  abort?: AbortController;
  /** The watch ended for want of a login: it is made again by `retry`. */
  signIn = false;
  constructor(
    readonly w: Extract<Where, { kind: "files" }>,
    readonly recursive: boolean,
  ) {}
}

export interface MountOptions {
  /** The waits of the files client; the tests shorten them. */
  waits?: ConstructorParameters<typeof FilesClient>[1];
  /** How long the changes of a moment are held, to be told together. */
  batchMs?: number;
  /** The waits before a watch is made again that failed for a reason that passes. */
  watchWaits?: number[];
  log?: (text: string) => void;
}

export class Mount {
  private readonly shared = new Map<string, Shared>();
  private readonly subs = new Set<Sub>();
  private readonly asked = new Map<string, number>();
  /** The hubs whose facets couldn't be read the last time: they are asked for afresh, as the failure is no answer to keep. */
  private readonly failed = new Set<string>();

  constructor(
    private readonly hubs: () => MountedHub[],
    private readonly o: MountOptions = {},
  ) {}

  private log(text: string) {
    this.o.log?.(text);
  }

  /** Where a path of an authority is, with the hub's facets asked again once where none holds it, as one may have come since. */
  private async where(authority: string, path: string): Promise<Where> {
    const hub = this.hubs().find((h) => authorityOf(h.url) === authority.toLowerCase());
    if (!hub) throw new UnknownHub(authority);
    for (const fresh of [false, true]) {
      if (fresh && (this.asked.get(hub.url) ?? 0) > Date.now() - 10_000) break;
      if (fresh) this.asked.set(hub.url, Date.now());
      const facets = await hub.facets(fresh || this.failed.delete(hub.url)).catch((e) => {
        this.failed.add(hub.url);
        throw Object.assign(failure(e, "stat"), { hub: hub.url });
      });
      const at = addressOf(path, facets);
      if (at) return { kind: "files", hub, client: new FilesClient(hub.open, this.o.waits), ...at };
      const names = namesAbove(path, facets);
      if (names) return { kind: "above", names };
    }
    throw new FilesError("notFound", `${hub.url} has no files at ${path}`);
  }

  /** Runs a call at a hub's facet, with the hub it was made at known to its failure. */
  private async at<T>(authority: string, path: string, f: (w: Extract<Where, { kind: "files" }>) => Promise<T>, aboveIs?: (names: string[]) => T): Promise<T> {
    const w = await this.where(authority, path);
    if (w.kind === "above") {
      if (aboveIs) return aboveIs(w.names);
      throw new FilesError("denied", `${path} holds the files of the hub's facets: make files in one of them`);
    }
    try {
      return await f(w);
    } catch (e) {
      throw Object.assign(e instanceof FilesError ? e : failure(e, "stat"), { hub: w.hub.url });
    }
  }

  stat(authority: string, path: string): Promise<Stat> {
    return this.at(authority, path, (w) => w.client.stat(w.facet, w.path), () => folder);
  }

  list(authority: string, path: string): Promise<Entry[]> {
    return this.at(authority, path, (w) => w.client.list(w.facet, w.path), (names) => names.map((name) => ({ name, type: "directory", link: false })));
  }

  read(authority: string, path: string): Promise<Uint8Array> {
    return this.at(authority, path, (w) => w.client.read(w.facet, w.path));
  }

  write(authority: string, path: string, data: Uint8Array, o: { create: boolean; overwrite: boolean; revision?: string }): Promise<Stat> {
    return this.at(authority, path, (w) => w.client.write(w.facet, w.path, data, o));
  }

  makeDirectory(authority: string, path: string): Promise<void> {
    return this.at(authority, path, (w) => w.client.makeDirectory(w.facet, w.path));
  }

  delete(authority: string, path: string, recursive: boolean): Promise<void> {
    return this.at(authority, path, (w) => (w.path === "/" ? top(w.facet) : w.client.delete(w.facet, w.path, recursive)));
  }

  /** Moves a path: by the facet's `rename` where it stays in a facet, and otherwise by copying it to where it goes and deleting it, as the facets know nothing of each other. */
  async rename(from: { authority: string; path: string }, to: { authority: string; path: string }, overwrite: boolean): Promise<"renamed" | "copied"> {
    const a = await this.where(from.authority, from.path);
    const b = await this.where(to.authority, to.path);
    if (a.kind === "above" || b.kind === "above") throw new FilesError("denied", "a folder that holds the files of the hub's facets can't be moved or moved to");
    const hub = a.hub.url;
    try {
      if (a.path === "/" || b.path === "/") return await top(a.path === "/" ? a.facet : b.facet);
      if (a.hub.url === b.hub.url && a.facet === b.facet) {
        await a.client.rename(a.facet, a.path, b.path, overwrite);
        return "renamed";
      }
      const exists = await b.client.stat(b.facet, b.path).then(() => true, (e: FilesError) => (e.kind === "notFound" ? false : Promise.reject(e)));
      if (exists && !overwrite) throw new FilesError("exists", `${b.path} is there`);
      if (exists) await b.client.delete(b.facet, b.path, true);
      await copyTree(a, b);
      await a.client.delete(a.facet, a.path, true);
      return "copied";
    } catch (e) {
      throw Object.assign(e instanceof FilesError ? e : failure(e, "stat"), { hub });
    }
  }

  // -- Watches.

  /**
   * Tells what changes at a path, or under it, as the editor asks for a watch of it. Watches of the same place, one for the
   * facet's own, are one; a place that can't be watched yet, for want of a login or a hub that isn't there, is watched when it can.
   */
  watch(authority: string, path: string, recursive: boolean, excludes: readonly string[], onBatch: (edges: Edge[]) => void): () => void {
    const tests = excludes.map(globTest);
    const s = new Sub(authority, path, recursive, (inFolder, inFacet) => tests.some((t) => t(inFolder) || t(inFacet.slice(1))), onBatch);
    this.subs.add(s);
    void this.attach(s, 0);
    return () => {
      s.dead = true;
      clearTimeout(s.timer);
      s.off?.();
      this.subs.delete(s);
    };
  }

  private async attach(s: Sub, tries: number): Promise<void> {
    if (s.dead || s.off) return;
    try {
      const w = await this.where(s.authority, s.path);
      if (s.dead || s.off || w.kind === "above") return;
      s.off = this.join(w, s);
    } catch (e) {
      const err = failure(e, "stat");
      if (err.kind === "unavailable" && !(e instanceof UnknownHub)) {
        const waits = this.o.watchWaits ?? [1000, 5000, 15_000, 60_000];
        s.timer = setTimeout(() => void this.attach(s, tries + 1), waits[Math.min(tries, waits.length - 1)]);
      } else this.log(`not watching ${s.authority}${s.path}: ${err.message}`);
    }
  }

  /** Makes the watches that stopped for want of a login, or of a hub the editor knew, again: after a sign-in, and when the hubs change. */
  retry(): void {
    for (const s of this.subs) {
      clearTimeout(s.timer);
      void this.attach(s, 0);
    }
    for (const sh of this.shared.values()) if (sh.signIn && ((sh.signIn = false), true)) void this.keep(sh);
  }

  /** Takes a part in the facet's watch of the path, which it opens where it isn't. */
  private join(w: Extract<Where, { kind: "files" }>, s: Sub): () => void {
    const key = JSON.stringify([w.hub.url, w.facet, w.path, s.recursive]);
    let sh = this.shared.get(key);
    if (!sh) this.shared.set(key, (sh = new Shared(w, s.recursive)));
    const shared = sh;
    let queue: Edge[] = [];
    let timer: ReturnType<typeof setTimeout> | undefined;
    const tell = (c: Change) => {
      const path = uriPathOf(w.facet, c.path);
      if (s.left(c.path.slice(w.path === "/" ? 1 : w.path.length + 1), c.path)) return;
      queue.push({ kind: c.kind, authority: s.authority, path });
      timer ??= setTimeout(() => {
        const batch = dedupe(queue);
        queue = [];
        timer = undefined;
        if (!s.dead) s.onBatch(batch);
      }, this.o.batchMs ?? 50);
    };
    shared.subs.add(tell);
    if (!shared.abort) void this.keep(shared);
    return () => {
      shared.subs.delete(tell);
      clearTimeout(timer);
      if (!shared.subs.size) {
        shared.abort?.abort();
        if (this.shared.get(key) === shared) this.shared.delete(key);
      }
    };
  }

  /** The facet's watch of a path, kept open for as long as a watch of the editor wants it. */
  private async keep(sh: Shared): Promise<void> {
    const { w } = sh;
    const abort = (sh.abort ??= new AbortController());
    const waits = this.o.watchWaits ?? [1000, 5000, 15_000, 60_000];
    for (let n = 0; !abort.signal.aborted; n++) {
      try {
        for await (const c of w.client.watch(w.facet, w.path, sh.recursive, abort.signal)) {
          n = 0;
          for (const f of [...sh.subs]) f(c);
        }
      } catch (e) {
        if (abort.signal.aborted) return;
        const err = failure(e, "stat");
        if (err.signIn) return void ((sh.signIn = true), this.log(`not watching ${w.hub.url} ${w.facet}${w.path}: the hub wants you signed in`));
        if (err.kind !== "unavailable") return void this.log(`not watching ${w.hub.url} ${w.facet}${w.path}: ${err.message}`);
        await new Promise((r) => setTimeout(r, waits[Math.min(n, waits.length - 1)]));
      }
    }
  }

  dispose(): void {
    for (const s of [...this.subs]) {
      s.dead = true;
      clearTimeout(s.timer);
      s.off?.();
    }
    this.subs.clear();
    for (const sh of this.shared.values()) sh.abort?.abort();
    this.shared.clear();
  }
}

/** The changes of a moment once each: where a path was changed more than once, the last and the most that came of it. */
function dedupe(edges: Edge[]): Edge[] {
  const by = new Map<string, Edge>();
  for (const e of edges) {
    const was = by.get(e.path);
    // A path made and then changed is a made path; one deleted after it was made is gone.
    by.set(e.path, was?.kind === "created" && e.kind === "changed" ? was : e);
  }
  return [...by.values()];
}

/** A facet's top folder is the facet's: no file to delete or move. */
const top = (facet: string): Promise<never> => Promise.reject(new FilesError("denied", `the top folder of ${facet} is no file to delete or move`));

const join = (dir: string, name: string) => (dir === "/" ? "" : dir) + "/" + name;

/** Copies what is at one place to another, the folders with what they hold, where nothing is yet. */
async function copyTree(a: Extract<Where, { kind: "files" }>, b: Extract<Where, { kind: "files" }>): Promise<void> {
  const st = await a.client.stat(a.facet, a.path);
  if (st.type === "file") {
    await b.client.write(b.facet, b.path, await a.client.read(a.facet, a.path), { create: true, overwrite: false });
    return;
  }
  await b.client.makeDirectory(b.facet, b.path);
  for (const e of await a.client.list(a.facet, a.path)) await copyTree({ ...a, path: join(a.path, e.name) }, { ...b, path: join(b.path, e.name) });
}
