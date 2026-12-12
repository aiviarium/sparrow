// The modules facets bring for VS Code (sparrow.heron.tools.vscode.hub_modules): once a hub's
// facets are listed and a module is approved, its checked bytes are imported
// and activated in the extension host with the bridge and the `vscode` API;
// what `activate` returns is disposed of when the facet leaves the list, its
// module changes or the hub is removed.
import { pathToFileURL } from "node:url";
import { moduleBridge, modulesFor, type ModuleBridge } from "../../../../../go/cmd/sparrow/shell/code.js";
import { lostAccess, type CodeEntry, type Facet } from "../../../../../go/cmd/sparrow/shell/view.js";
import { codeHost, type Code } from "./code";
import type { Host } from "./commands";
import type { Hub } from "./hub";
import { Problem } from "./transport";
import type { ModuleCommands } from "./modulecommands";
import { problemV } from "./blocks";
import type { ThemeV } from "./protocol";

export interface ModuleEnv {
  host: Host;
  commands?: ModuleCommands;
  /** The API a module is given as `host`: the `vscode` namespace. */
  vscode: unknown;
  theme(): ThemeV;
  /** Imports an ES module by its address; the extension's own `import()`, which its bundle leaves alone, where none is given. */
  load?(url: string): Promise<{ activate?: unknown }>;
}

const importModule = new Function("url", "return import(url)") as (url: string) => Promise<{ activate?: unknown }>;

/** A module that is starting or running. */
interface Running {
  hub: string;
  /** Settles once it is activated, or has been let be. */
  ready: Promise<void>;
  /** Tells it something, once it's running. */
  event(name: "theme", params: ThemeV): void;
  /** Ends it: what it was given is let go, and what `activate` returned is disposed of. */
  stop(): Promise<void>;
}

export class Modules {
  /** By hub, facet and hash: a module is activated once. */
  private running = new Map<string, Running>();
  private generation = 0;

  constructor(
    private readonly code: Code,
    private readonly env: ModuleEnv,
  ) {}

  /** Runs the modules the facets of these hubs bring, and ends those of facets that are gone, of changed modules and of hubs that aren't listed; settles when they have started and ended. */
  async sync(hubs: Hub[]): Promise<void> {
    const generation = ++this.generation;
    if (this.code.never) hubs = [];
    const urls = new Set(hubs.map((h) => h.url));
    const ended = [...this.running].filter(([, r]) => !urls.has(r.hub)).map(([k, r]) => this.end(k, r));
    await Promise.all([...ended, ...hubs.map((h) => this.one(h, generation))]);
  }

  private async one(hub: Hub, generation: number) {
    let facets: Facet[] = [];
    try {
      facets = Object.values((await hub.model()).facets);
    } catch (e) {
      if (!(e instanceof Problem && lostAccess(e.problem))) return void hub.reload(); // A transient failure leaves the modules running.
    }
    if (generation !== this.generation) return;
    const want = new Map<string, { f: Facet; e: CodeEntry }>();
    if (!this.code.never) for (const f of facets) for (const e of modulesFor(f, "vscode")) want.set(`${hub.url}\n${f.name}\n${e.hash}`, { f, e });
    // What a module changed to replaces is disposed of before the new one is activated, so they can't hold the same command.
    await Promise.all([...this.running].filter(([k, r]) => r.hub === hub.url && !want.has(k)).map(([k, r]) => this.end(k, r)));
    if (generation !== this.generation) return;
    const started = [...want].filter(([k]) => !this.running.has(k)).map(([k, w]) => {
      const r = this.start(hub, w.f, w.e);
      this.running.set(k, r);
      return r.ready;
    });
    await Promise.all(started);
  }

  private end(key: string, r: Running): Promise<void> {
    this.running.delete(key);
    return r.stop();
  }

  private start(hub: Hub, f: Facet, e: CodeEntry): Running {
    const stopped = new AbortController();
    let link: ModuleBridge | undefined;
    let out: unknown;
    const ran = (async () => {
      const file = await this.code.load(hub, f, e);
      if (!file || stopped.signal.aborted) return;
      const m = await (this.env.load ?? importModule)(pathToFileURL(file).href);
      if (stopped.signal.aborted) return;
      if (typeof m.activate !== "function") throw new Error("it exports no activate");
      link = moduleBridge(
        codeHost({
          hub: hub.url, facet: f.name, asset: e.name ?? "", calls: async () => hub.callsOf(await hub.model()), host: this.env.host,
          state: this.code.state, theme: this.env.theme, signal: stopped.signal,
        }),
      );
      const registerCommand = this.env.commands?.forModule({ hub: hub.url, facet: f.name }, stopped.signal);
      out = await m.activate(Object.assign(link, { registerCommand }), this.env.vscode);
    })().catch((err) => {
      if (stopped.signal.aborted) return;
      stopped.abort();
      link?.close();
      const p = problemV(undefined, f, err);
      this.env.host.fail(`${f.title}: can't run ${e.name ?? "its module"}: ${p.detail || p.title}`, p.signIn ? hub.url : undefined);
    });
    return {
      hub: hub.url,
      ready: ran,
      event: (name, params) => link?.event(name, params),
      async stop() {
        stopped.abort();
        await ran;
        link?.close();
        try {
          (out as { dispose?(): void } | undefined)?.dispose?.();
        } catch {
          /* a module that fails to dispose is gone all the same */
        }
      },
    };
  }

  /** A module that belongs to a previous login must let go of its commands and sessions. */
  async forget(hub: string) {
    this.generation++;
    await Promise.all([...this.running].filter(([, r]) => r.hub === hub).map(([k, r]) => this.end(k, r)));
  }

  /** Tells the modules that run how VS Code looks now. */
  theme() {
    for (const r of this.running.values()) r.event("theme", this.env.theme());
  }

  dispose() {
    this.generation++;
    for (const [k, r] of this.running) void this.end(k, r);
  }
}
