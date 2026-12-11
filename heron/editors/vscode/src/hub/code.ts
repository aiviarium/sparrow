// The code a facet brings (sparrow.heron.tools.vscode.hub_code_approval, hub_embeds): whether a
// person lets it run, its checked bytes kept as files, and the host the bridge
// makes its calls through. Nothing here touches VS Code; index.ts gives it the
// setting, the dialogs and the global state.
import { mkdir, readFile, rename, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { approval, matches, MODULE, question, serverStream, type CodeHost } from "../../../../../go/cmd/sparrow/shell/code.js";
import { methodNamed, type CodeEntry, type Facet } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { Host } from "./commands";
import type { Calls } from "./hub";
import type { ThemeV } from "./protocol";
import { Problem } from "./transport";

/** What a person's choice about code needs of VS Code. */
export interface CodeEnv {
  /** The `sparrow.code.approve` setting: `ask`, `always` or `never`. */
  setting(): string;
  /** Sets the setting to `always`, for every hub. */
  always(): Promise<void>;
  /** Asks in a modal; what was pressed, none where it was dismissed. */
  ask(text: string): Promise<"Run" | "Always" | undefined>;
  /** The extension's global state. */
  get(key: string): unknown;
  set(key: string, value: unknown): Promise<void>;
  /** The folder of the checked bytes, in the extension's global storage. */
  dir: string;
}

/** Where an asset's bytes come from: a hub. */
export interface Source {
  url: string;
  transport: { asset(hash: string, signal?: AbortSignal): Promise<Uint8Array> };
}

/** What code keeps across runs, by the hub, facet and asset it's kept for. */
export interface State {
  get(key: string): unknown;
  set(key: string, value: unknown): Promise<void>;
}

const approvedKey = "sparrow.code.approved";
const stateKey = "sparrow.code.state:";
const hashLike = /^[A-Za-z0-9_-]{44}$/;

export class Code {
  /** What this session decided for a hub and a hash, so a question is asked once. */
  private asked = new Map<string, Promise<boolean>>();
  private fetching = new Map<string, Promise<string>>();
  private tmp = 0;

  constructor(private readonly env: CodeEnv) {}

  /** Whether the person has chosen to run no code. */
  get never(): boolean {
    return this.env.setting() === "never";
  }

  get state(): State {
    return { get: (k) => this.env.get(stateKey + k), set: (k, v) => this.env.set(stateKey + k, v) };
  }

  private approved(hub: string): string[] {
    const all = this.env.get(approvedKey);
    const l = typeof all === "object" && all !== null ? (all as Record<string, unknown>)[hub] : undefined;
    return Array.isArray(l) ? l.filter((h): h is string => typeof h === "string") : [];
  }

  /** Whether an asset of a hub's facet runs: by the setting, the hashes approved for the hub, or the person's answer, asked once for the hub and hash. */
  allowed(hub: string, f: Facet, e: CodeEntry): Promise<boolean> {
    switch (approval(this.env.setting(), this.approved(hub), e)) {
      case "yes": return Promise.resolve(true);
      case "no": return Promise.resolve(false);
    }
    const k = hub + "\n" + e.hash;
    let a = this.asked.get(k);
    if (!a) this.asked.set(k, (a = this.ask(hub, f, e)));
    return a;
  }

  private async ask(hub: string, f: Facet, e: CodeEntry): Promise<boolean> {
    const pressed = await this.env.ask(question(f, e, hub));
    if (!pressed) return false;
    if (pressed === "Always") await this.env.always();
    const all = (this.env.get(approvedKey) ?? {}) as Record<string, string[]>;
    await this.env.set(approvedKey, { ...all, [hub]: [...this.approved(hub), e.hash] });
    return true;
  }

  /** The file holding an asset's checked bytes: the one kept already, if it still has the hash, else the hub's bytes, written once they have it. */
  file(src: Source, e: CodeEntry): Promise<string> {
    let p = this.fetching.get(e.hash);
    if (!p) {
      this.fetching.set(e.hash, (p = this.keep(src, e)));
      const done = () => void this.fetching.delete(e.hash);
      p.then(done, done);
    }
    return p;
  }

  private async keep(src: Source, e: CodeEntry): Promise<string> {
    const what = e.name ?? e.kind;
    if (!hashLike.test(e.hash)) throw new Error(`${what} has no hash to keep it by`);
    const path = join(this.env.dir, e.hash + (e.kind === MODULE ? ".mjs" : ".html"));
    const have = await readFile(path).catch(() => undefined);
    if (have && (await matches(e, have))) return path;
    const bytes = await src.transport.asset(e.hash);
    if (!(await matches(e, bytes))) throw new Error(`what the hub sent for ${what} isn't the asset its hash names`);
    await mkdir(this.env.dir, { recursive: true });
    const part = `${path}.${process.pid}.${++this.tmp}.tmp`;
    await writeFile(part, bytes);
    await rename(part, path);
    return path;
  }

  /** The file of an asset the person lets run; none where they don't. */
  async load(src: Source, f: Facet, e: CodeEntry): Promise<string | undefined> {
    return (await this.allowed(src.url, f, e)) ? this.file(src, e) : undefined;
  }
}

/** Where a piece of code runs, and what the client does for it. */
export interface Where {
  hub: string;
  facet: string;
  /** The asset's name, which its kept state goes by. */
  asset: string;
  /** The view an embed is drawn in, by name, empty for the main view; none for a module. */
  view?: string;
  input?: unknown;
  item?: unknown;
  calls(): Calls | Promise<Calls>;
  host: Host;
  state: State;
  theme(): ThemeV;
  /** Ends the calls code started, with the editor. */
  signal: AbortSignal;
  resize?(height: number): void;
}

const invalid = (detail: string) => new Problem({ status: 400, code: "invalid_argument", detail });

/** A part of a request that is text where it's there. */
function optional(x: unknown, what: string): string | undefined {
  if (x === undefined || x === null || typeof x === "string") return x ?? undefined;
  throw invalid(`${what} is text`);
}

/** What the bridge asks of the client (sparrow.views.code.calls_as_the_person): its calls, views and notices, made as the person. */
export function codeHost(d: Where): CodeHost {
  const key = JSON.stringify([d.hub, d.facet, d.asset]);
  /** The calls of a method of a facet the hub lists, and the method. */
  const find = async (facet: string | undefined, method: string) => {
    const calls = await d.calls();
    const name = facet ?? d.facet;
    const { me, code, detail } = methodNamed(calls.model.facets[name], method);
    if (!me) throw new Problem({ status: code === "not_found" ? 404 : 400, code, detail });
    return { calls, me };
  };
  return {
    context: () => ({
      host: "vscode", hub: d.hub, facet: d.facet,
      ...(d.view === undefined ? {} : { view: d.view }), ...(d.input === undefined ? {} : { input: d.input }), ...(d.item === undefined ? {} : { item: d.item }),
      theme: d.theme(),
    }),
    async call(facet, method, input, signal) {
      const { calls, me } = await find(facet, method);
      return calls.call(me, input, signal ?? d.signal);
    },
    async stream(facet, method, input, sink, signal) {
      const calls = await d.calls();
      if (calls.stream) return calls.stream(facet ?? d.facet, method, input, sink, signal);
      const { me } = await find(facet, method);
      return serverStream(() => calls.call(me, input, signal), sink, signal);
    },
    async open(t) {
      // The input is a value of the view's input type, which the resolver types.
      await d.host.open({ hub: d.hub, facet: optional(t.facet, "facet") ?? d.facet, view: optional(t.view, "view") ?? "", ...(t.input == null ? {} : { input: { value: t.input } }) });
    },
    notify(n) {
      if (typeof n?.text !== "string") throw invalid("a notice needs its text");
      if (n.tone === "critical") d.host.fail(n.text);
      else if (n.tone === "caution") d.host.warn(n.text);
      else d.host.info(n.text);
    },
    getState: () => d.state.get(key) ?? null,
    setState: (v) => d.state.set(key, v ?? undefined),
    resize: (h) => d.resize?.(Math.max(0, Math.round(h))),
  };
}
