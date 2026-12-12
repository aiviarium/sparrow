// What the view tests run against: the hub's documents and views of the shell's
// test fixtures, calls answered by the test and recorded, and dialogs answered
// by the test and recorded. Nothing here starts VS Code or a browser.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { describe, planView, type Facet, type Method, type Model, type ViewJson } from "../../../../go/cmd/sparrow/shell/view.js";
import type { CommandEnv, Host, Target } from "../src/hub/commands";
import type { Calls } from "../src/hub/hub";
import type { Block, Page, ToWebview } from "../src/hub/protocol";
import { Session, type SessionEnv } from "../src/hub/session";
import { Problem } from "../src/hub/transport";

// The tests are bundled into out/unit, two folders below the extension.
const fixtures = join(__dirname, "../../../../../go/cmd/sparrow/shell/test");
export const fixture = (name: string): any => JSON.parse(readFileSync(join(fixtures, name), "utf8"));

export const notes = { doc: fixture("notes.openapi.json"), main: fixture("notes.main.json") as ViewJson, note: fixture("notes.note.json") as ViewJson };
export const parcels = { doc: fixture("parcels.openapi.json"), track: fixture("parcels.track.json") as ViewJson };

export const n7 = { id: "n_7", title: "Plan the week", body: "# Plan\n\nMonday first.", state: "published", updatedAt: "2026-01-02T03:04:05Z" };
export const n8 = { id: "n_8", title: "Ideas", body: "Later.", state: "draft", updatedAt: "2026-01-01T03:04:05Z" };

/** A facet of hosts whose lister needs a zone, for a collection's filters, and whose State has tones, for badges. */
const ref = (n: string) => ({ $ref: `#/components/schemas/acme.hosts.${n}` });
const struct = (type: number, props: Record<string, unknown>, required: string[] = []) => ({
  type: "object", additionalProperties: false, properties: props, required, "x-sparrow-type": type, "x-sparrow-tags": Object.fromEntries(Object.keys(props).map((k, i) => [k, i])),
});
export const hosts = {
  doc: {
    info: { title: "Hub" },
    tags: [{ name: "acme.hosts", "x-sparrow-title": "Hosts", "x-sparrow-version": "2.0.0" }],
    components: {
      schemas: {
        "acme.hosts.State": { type: "string", enum: ["online", "offline"], "x-sparrow-type": 1, "x-sparrow-tones": { online: "positive", offline: "critical" } },
        "acme.hosts.Host": struct(2, { id: { type: "string", "x-sparrow-role": "id" }, name: { type: "string", "x-sparrow-role": "title" }, state: { ...ref("State"), "x-sparrow-role": "status" } }, ["id", "name"]),
        "acme.hosts.Page": struct(3, { hosts: { type: "array", items: ref("Host") } }, ["hosts"]),
        "acme.hosts.ListInput": struct(4, { zone: { type: "string" }, state: ref("State") }, ["zone"]),
      },
    },
    paths: {
      "/sparrow/call/acme.hosts/listHosts": {
        post: {
          operationId: "acme.hosts/listHosts", summary: "List hosts", tags: ["acme.hosts"], "x-sparrow-method": 0, "x-sparrow-effect": "read",
          requestBody: { content: { "application/json": { schema: ref("ListInput") } } },
          responses: { 200: { content: { "application/json": { schema: ref("Page") } } } },
        },
      },
    },
  },
  /** A collection of hosts with a required filter and an optional one, set to the zone and state paths. */
  main: { body: [{ collection: { call: { method: 0 }, path: [0], filters: [{ path: [0], label: "Zone" }, { path: [1] }] } }] } as ViewJson,
  /** The same, as a table: the state column is a badge. */
  table: { body: [{ collection: { call: { method: 0, set: [{ to: [0], from: { value: { text: "eu" } } }] }, path: [0], layout: "table" } }] } as ViewJson,
};

export const modelOf = (doc: unknown): Model => describe(doc);

export type Answer = (input: any, signal: AbortSignal) => unknown;

/** Calls answered by name, and each one recorded. */
export function fakeCalls(model: Model, answers: Record<string, Answer>): Calls & { log: { method: string; input: unknown }[] } {
  const log: { method: string; input: unknown }[] = [];
  return {
    model, log,
    async call(me: Method, input, signal) {
      log.push({ method: me.name, input });
      const a = answers[me.name];
      if (!a) throw new Problem({ status: 404, code: "not_found", detail: `no ${me.name} in the test` });
      return a(input, signal);
    },
  };
}

/** The items of a stream the test feeds, one by one, and ends. */
export function feed<T>(signal?: AbortSignal) {
  const queue: T[] = [];
  let wake: (() => void) | undefined;
  let done = false;
  const poke = () => (wake?.(), (wake = undefined));
  signal?.addEventListener("abort", () => ((done = true), poke()));
  return {
    push: (x: T) => (queue.push(x), poke()),
    end: () => ((done = true), poke()),
    items: (async function* () {
      for (;;) {
        if (queue.length) yield queue.shift()!;
        else if (done) return;
        else await new Promise<void>((r) => (wake = r));
      }
    })(),
  };
}

/** Dialogs that answer as scripted, and say what they were asked. */
export function fakeHost(say: { confirm?: boolean; input?: string; pick?: number } = {}) {
  const seen = {
    confirmed: [] as string[], inputs: [] as unknown[], picks: [] as unknown[], infos: [] as string[], warns: [] as string[], fails: [] as string[],
    opened: [] as Target[], forms: [] as { label: string; entered?: unknown; run?: boolean }[], shown: [] as { label: string; result: unknown }[],
    saved: [] as string[], external: [] as string[],
  };
  const host: Host = {
    async confirm(q, label) { seen.confirmed.push(`${q} [${label}]`); return say.confirm ?? true; },
    async input(o) { seen.inputs.push(o); return say.input; },
    async pick(o) { seen.picks.push(o); const i = o.items[say.pick ?? 0]; return i && { value: i.value }; },
    done: (t) => void seen.infos.push(t),
    info: (t) => void seen.infos.push(t),
    warn: (t) => void seen.warns.push(t),
    fail: (t) => void seen.fails.push(t),
    async open(to) { seen.opened.push(to); },
    async form(_env: CommandEnv, node, o) { seen.forms.push({ label: node.label, ...o }); },
    async show(_env, node, result) { seen.shown.push({ label: node.label, result }); },
    async save(f) { seen.saved.push(f.name); },
    external: (u) => void seen.external.push(u),
  };
  return { host, seen };
}

export const settle = (ms = 5) => new Promise<void>((r) => setTimeout(r, ms));

/** A view opened in a session with the calls and dialogs of a test, and every message it sends. */
export async function openView(model: Model, facet: string, view: ViewJson, answers: Record<string, Answer>, say: Parameters<typeof fakeHost>[0] = {}, input?: { type: number; schema: any; value: unknown }, name?: string, embeds?: SessionEnv["embeds"]) {
  const calls = fakeCalls(model, answers);
  const { host, seen } = fakeHost(say);
  const sent: ToWebview[] = [];
  const f: Facet = model.facets[facet];
  let painted!: () => void;
  const firstPaint = new Promise<void>((resolve) => { painted = resolve; });
  const session = new Session({ hub: "https://hub.example", facet, host, view: name, delay: 0, embeds }, (m) => {
    sent.push(m);
    if (m.t === "page") painted();
  }, name ? name[0].toUpperCase() + name.slice(1) : f.title, input);
  session.update({ calls, view });
  await session.receive({ t: "ready" });
  await firstPaint;
  const first = sent.splice(0).filter((m) => m.t === "page").at(-1)!;
  return {
    session, calls, host, seen, sent, page: first.page, calls_: calls.log,
    /** The blocks the session sent since, the latest of each. */
    async blocks(): Promise<Record<string, Block>> {
      await settle();
      const out: Record<string, Block> = {};
      for (const m of sent.splice(0)) if (m.t === "page") for (const b of m.page.body) out[b.id] = b;
      return out;
    },
  };
}
