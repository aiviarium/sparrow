// The code facets bring, as messages: what a person is asked and what is kept
// (sparrow.heron.tools.vscode.hub_code_approval), what an embed's frame asks and is answered, and
// what is drawn where it doesn't run (hub_embeds), and the modules that are
// activated and disposed of (hub_modules). No VS Code and no browser.
import { test } from "node:test";
import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { request } from "node:http";
import { existsSync, mkdtempSync, readFileSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import type { CodeEntry, Model, ViewJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import { Code, type CodeEnv } from "../../src/hub/code";
import { FrameServer } from "../../src/hub/frameserver";
import { Hub } from "../../src/hub/hub";
import { Modules } from "../../src/hub/modules";
import { fromWebview, type Block, type ToWebview } from "../../src/hub/protocol";
import type { SessionEnv } from "../../src/hub/session";
import { themeOf } from "../../src/webview/theme";
import { fakeHub } from "../fakehub";
import { fakeHost, feed, modelOf, openView, parcels, settle } from "../harness";

const WEB = "sparrow.web";
const MODULE = "sparrow.module";
const hubUrl = "https://hub.example";
const pm = modelOf(parcels.doc);

/** An asset's bytes and the manifest entry that names them: the hash is 0x01 || SHA-256, in base64url. */
function asset(text: string, kind: CodeEntry["kind"], name: string, hosts?: string[]) {
  const bytes = Buffer.from(text);
  const hash = Buffer.concat([Buffer.of(1), createHash("sha256").update(bytes).digest()]).toString("base64url");
  const entry: CodeEntry = { kind, name, hash, mediaType: kind === WEB ? "text/html" : "text/javascript", size: bytes.length, ...(hosts ? { hosts } : {}) };
  return { bytes, entry };
}

/** What a person's choices and the global state do, scripted and recorded. */
function choices(setting = "ask", answers: ("Run" | "Always" | undefined)[] = []) {
  const kept = new Map<string, unknown>();
  const asked: string[] = [];
  const mine = { setting };
  const env: CodeEnv = {
    setting: () => mine.setting,
    always: async () => void (mine.setting = "always"),
    ask: async (text) => (asked.push(text), answers.shift()),
    get: (k) => kept.get(k),
    set: async (k, v) => void (v === undefined ? kept.delete(k) : kept.set(k, v)),
    dir: join(mkdtempSync(join(tmpdir(), "code-")), "code"),
  };
  return { env, asked, kept, mine };
}

const withCode = (m: Model, facet: string, ...code: CodeEntry[]): Model => ({ ...m, facets: { ...m.facets, [facet]: { ...m.facets[facet], code } } });
const facet = pm.facets["acme.parcels"];

test("code runs by the setting and the hashes approved for a hub: asked once, naming the facet, the asset and the hub; Always sets the setting; a decline stays for the session", async () => {
  const [one, two, three] = ["one", "two", "three"].map((t) => asset(t, WEB, "editor").entry);
  const c = choices("ask", ["Run", undefined, "Always"]);
  const code = new Code(c.env);
  assert.equal(await code.allowed(hubUrl, facet, one), true);
  assert.equal(c.asked.length, 1);
  assert.match(c.asked[0], /^Run the editor editor that .* brings, from https:\/\/hub\.example\?$/);
  assert.deepEqual(c.kept.get("sparrow.code.approved"), { [hubUrl]: [one.hash] });
  assert.equal(await code.allowed(hubUrl, facet, one), true, "approved for the hub and the hash");
  assert.equal(c.asked.length, 1);
  assert.equal(await code.allowed("https://other.example", facet, one), false, "another hub is asked, and dismissed");
  assert.equal(await code.allowed("https://other.example", facet, one), false);
  assert.equal(c.asked.length, 2, "a decline isn't asked again");
  assert.equal(await code.allowed(hubUrl, facet, two), true, "a new build is asked about, and Always answers it");
  assert.equal(c.mine.setting, "always");
  assert.equal(await code.allowed(hubUrl, facet, three), true, "always runs without asking");
  assert.equal(c.asked.length, 3);
  c.mine.setting = "never";
  assert.equal(await code.allowed(hubUrl, facet, one), false, "never runs none, whatever was approved");
  c.mine.setting = "ask";
  const both = await Promise.all([code.allowed("https://third.example", facet, one), code.allowed("https://third.example", facet, one)]);
  assert.equal(c.asked.length, 4, "two asks of one hub and hash make one question");
  assert.deepEqual(both, [false, false]);
});

test("an asset's bytes are kept by their hash once they check, and used again only while they still do", async () => {
  const web = asset("<p>hi</p>", WEB, "editor");
  const mod = asset("export const activate = () => {}", MODULE, "tools", ["vscode"]);
  let fetched = 0;
  const src = (bytes: Buffer) => ({ url: hubUrl, transport: { asset: async () => (fetched++, bytes) } });
  const c = choices();
  const code = new Code(c.env);
  const path = await code.file(src(web.bytes), web.entry);
  assert.equal(path.endsWith(`${web.entry.hash}.html`), true);
  assert.equal((await code.file(src(mod.bytes), mod.entry)).endsWith(`${mod.entry.hash}.mjs`), true);
  assert.equal(await code.file(src(web.bytes), web.entry), path);
  assert.equal(fetched, 2, "the kept file serves the second time");
  writeFileSync(path, "<p>changed</p>");
  assert.equal(await code.file(src(web.bytes), web.entry), path);
  assert.equal(readFileSync(path, "utf8"), "<p>hi</p>", "a file that no longer checks is fetched again");
  const other = asset("<p>other</p>", WEB, "other");
  await assert.rejects(code.file(src(web.bytes), other.entry), /isn't the asset its hash names/);
  assert.equal(existsSync(join(c.env.dir, other.entry.hash + ".html")), false, "bytes that don't check are never kept");
  await assert.rejects(code.file(src(web.bytes), { ...web.entry, hash: "../../etc/passwd" }), /no hash to keep it by/);
});

// -- An embed's frame.

test("frames load from a loopback server that sends the web assets that were kept and still check, each in a sandbox, and nothing else", async () => {
  const web = asset("<p>editor</p>", WEB, "editor");
  const c = choices("always");
  const code = new Code(c.env);
  const path = await code.file({ url: hubUrl, transport: { asset: async () => web.bytes } }, web.entry);
  const frames = new FrameServer();
  try {
    const url = await frames.serve(path, web.entry);
    assert.match(url, new RegExp(`^http://127\\.0\\.0\\.1:\\d+/${web.entry.hash}\\.html$`));
    const got = await fetch(url);
    assert.equal(await got.text(), "<p>editor</p>");
    assert.match(got.headers.get("content-type") ?? "", /^text\/html/);
    assert.match(got.headers.get("content-security-policy") ?? "", /^sandbox allow-scripts /, "it is sandboxed whoever opens it");
    const origin = await frames.origin();
    assert.equal((await fetch(`${origin}/${asset("other", WEB, "x").entry.hash}.html`)).status, 404, "an asset that wasn't served");
    assert.equal((await fetch(`${origin}/..%2f${web.entry.hash}.html`)).status, 404);
    assert.equal((await fetch(url, { method: "POST" })).status, 404);
    const rebound = await new Promise<number>((ok) => request(url, { headers: { host: "evil.example" } }, (r) => ok(r.statusCode ?? 0)).end());
    assert.equal(rebound, 404, "a name other than the loopback address");
    writeFileSync(path, "<p>changed</p>");
    assert.equal((await fetch(url)).status, 404, "a file that no longer checks");
  } finally {
    frames.dispose();
  }
});

const embedView = { body: [{ embed: { web: "editor", height: 180, fallback: [{ text: "No editor." }] } }] } as unknown as ViewJson;
const frameAt = "vscode-resource:/editor.html";
const rpc = (id: number | undefined, method: string, params?: unknown) => ({ jsonrpc: "2.0", ...(id === undefined ? {} : { id }), method, ...(params === undefined ? {} : { params }) });
const embed = (b: Block | undefined) => {
  assert.equal(b?.t, "embed");
  return b as Extract<Block, { t: "embed" }>;
};
/** What the session sent into the frame since, as the frame reads it. */
const said = (v: { sent: ToWebview[] }) => v.sent.splice(0).flatMap((m) => (m.t === "frame" ? [m.msg as any] : []));
const kept = () => {
  const m = new Map<string, unknown>();
  return { m, get: (k: string) => m.get(k), set: async (k: string, v: unknown) => void (v === undefined ? m.delete(k) : m.set(k, v)) };
};

test("an embed's frame is drawn where its asset is approved, filling the view it's alone in, and its code's requests are answered with calls made as the person", async () => {
  const web = asset("<p>editor</p>", WEB, "editor").entry;
  const state = kept();
  const asked: string[] = [];
  const v = await openView(
    withCode(pm, "acme.parcels", web), "acme.parcels", embedView, { getParcel: (i) => ({ id: i.id, status: "INTRANSIT" }) }, {}, undefined, undefined,
    { frame: async (f, e) => (asked.push(`${f.name} ${e.name}`), frameAt), state },
  );
  const b = embed(v.page.body[0]);
  assert.deepEqual([b.status.state, b.src, b.height, b.fill, b.fallback], ["done", frameAt, 180, true, []]);
  assert.deepEqual(asked, ["acme.parcels editor"]);
  const ask = async (id: number | undefined, method: string, params?: unknown) => {
    await v.session.receive({ t: "bridge", id: b.id, msg: rpc(id, method, params) });
    return said(v);
  };
  assert.equal((await ask(1, "call", { method: "getParcel" }))[0].error.code, -32002, "nothing is answered before initialize");
  assert.deepEqual((await ask(2, "initialize"))[0].result, { host: "vscode", hub: hubUrl, facet: "acme.parcels", view: "", theme: { kind: "dark", tokens: {} } });
  await v.session.receive({ t: "theme", theme: { kind: "light", tokens: { foreground: "#111" } } });
  assert.deepEqual(said(v), [{ jsonrpc: "2.0", method: "theme", params: { kind: "light", tokens: { foreground: "#111" } } }], "a new theme is told to the code");
  assert.deepEqual((await ask(3, "call", { method: "getParcel", input: { id: "p_1" } }))[0].result, { id: "p_1", status: "INTRANSIT" });
  assert.deepEqual(v.calls.log, [{ method: "getParcel", input: { id: "p_1" } }]);
  assert.equal((await ask(4, "call", { method: "unheard" }))[0].error.code, -32004, "a method the facet doesn't have is not found");
  assert.equal((await ask(5, "call", { facet: "acme.other", method: "getParcel" }))[0].error.code, -32004);
  await ask(6, "open", { view: "track", input: { id: "p_1" } });
  assert.deepEqual(v.seen.opened, [{ hub: hubUrl, facet: "acme.parcels", view: "track", input: { value: { id: "p_1" } } }], "the input is the value alone, which the resolver types");
  await ask(7, "notify", { text: "Saved." });
  await ask(8, "notify", { text: "Careful.", tone: "caution" });
  await ask(9, "notify", { text: "Broke.", tone: "critical" });
  assert.deepEqual([v.seen.infos, v.seen.warns, v.seen.fails], [["Saved."], ["Careful."], ["Broke."]]);
  await ask(10, "setState", { state: { zoom: 2 } });
  assert.deepEqual((await ask(11, "getState"))[0].result, { zoom: 2 });
  assert.deepEqual([...state.m.keys()], [JSON.stringify([hubUrl, "acme.parcels", "editor"])], "kept for the hub, the facet and the asset");
  await v.session.receive({ t: "bridge", id: b.id, msg: rpc(undefined, "resize", { height: 420 }) });
  assert.deepEqual(v.sent.splice(0), [{ t: "resize", id: b.id, height: 420 }]);
  assert.equal(embed(v.session.page.body[0]).height, 420, "a view drawn again keeps the height it asked for");
  assert.equal((await ask(12, "initialize"))[0].error, undefined, "a frame that loads again is initialized again");
  v.session.dispose();
});

test("a stream the frame asks for arrives item by item, and ends with its cancel or with the editor", async () => {
  const web = asset("<p>editor</p>", WEB, "editor").entry;
  const feeds: { push(x: unknown): void; signal: AbortSignal }[] = [];
  const v = await openView(
    withCode(pm, "acme.parcels", web), "acme.parcels", embedView, { watchParcel: (_i, signal) => { const f = feed(signal); feeds.push({ push: f.push, signal }); return f.items; } }, {}, undefined, undefined,
    { frame: async () => frameAt, state: kept() },
  );
  const id = embed(v.page.body[0]).id;
  const send = (msg: unknown) => v.session.receive({ t: "bridge", id, msg });
  await send(rpc(1, "initialize"));
  void send(rpc(2, "stream", { method: "watchParcel", input: { id: "p_1" } }));
  await settle();
  assert.deepEqual(said(v).map((m) => m.result ?? m.error), [{ host: "vscode", hub: hubUrl, facet: "acme.parcels", view: "", theme: { kind: "dark", tokens: {} } }, "1"]);
  feeds[0].push({ status: "LABELLED" });
  await settle();
  assert.deepEqual(said(v), [{ jsonrpc: "2.0", method: "item", params: { id: "1", value: { status: "LABELLED" } } }]);
  await send(rpc(undefined, "cancel", { id: "1" }));
  assert.equal(feeds[0].signal.aborted, true);
  void send(rpc(3, "stream", { method: "watchParcel", input: { id: "p_1" } }));
  await settle();
  assert.equal(feeds[1].signal.aborted, false);
  await send(rpc(4, "initialize"));
  assert.equal(feeds[1].signal.aborted, true, "a frame that loads again starts afresh, and what the old one asked for ends");
  void send(rpc(5, "stream", { method: "watchParcel", input: { id: "p_1" } }));
  await settle();
  assert.equal(feeds[2].signal.aborted, false);
  v.session.dispose();
  assert.equal(feeds[2].signal.aborted, true, "closing the editor ends what the frame started");
});

test("an embed draws what the view says in its place where its asset doesn't run: declined, not in the manifest, code off, or bytes that don't check", async () => {
  const web = asset("<p>editor</p>", WEB, "editor").entry;
  const cases: [string, Model, SessionEnv["embeds"]][] = [
    ["declined", withCode(pm, "acme.parcels", web), { frame: async () => undefined, state: kept() }],
    ["not in the manifest", pm, { frame: async () => frameAt, state: kept() }],
    ["code off", withCode(pm, "acme.parcels", web), undefined],
    ["bytes that don't check", withCode(pm, "acme.parcels", web), { frame: async () => Promise.reject(new Error("what the hub sent isn't the asset")), state: kept() }],
  ];
  for (const [why, model, embeds] of cases) {
    const v = await openView(model, "acme.parcels", embedView, {}, {}, undefined, undefined, embeds);
    const b = embed(v.page.body[0]);
    assert.deepEqual([b.status.state, b.src, b.fallback.map((x) => x.t)], ["done", undefined, ["text"]], why);
    assert.match(JSON.stringify(b.fallback), /No editor\./, why);
    await v.session.receive({ t: "bridge", id: b.id, msg: rpc(1, "initialize") });
    assert.deepEqual(v.sent, [], `${why}: nothing answers a frame that isn't there`);
    assert.deepEqual(v.seen.fails, why === "bytes that don't check" ? ["acme.parcels: can't run editor: what the hub sent isn't the asset"] : [], why);
    v.session.dispose();
  }
});

// -- Modules.

const secrets = { get: async () => undefined, store: async () => undefined, delete: async () => undefined };

test("a module runs once its hub lists its facet and it is approved, once for a hash, and is disposed of when its facet leaves, its hash changes, the hub is removed or code is off", async () => {
  const source = (n: number) => `export async function activate(bridge, host) { host.log.push("activate ${n}"); host.got = await bridge.call("getParcel", { id: "p_1" }); return { dispose() { host.log.push("dispose ${n}"); } }; }`;
  const [one, two] = [1, 2].map((n) => asset(source(n), MODULE, "tools", ["vscode"]));
  const web = asset("throw new Error('not for this host')", MODULE, "web-only", ["web"]);
  const doc = JSON.parse(JSON.stringify(parcels.doc));
  const tags = doc.tags;
  const listing = (...a: CodeEntry[]) => (doc.tags[0]["x-sparrow-code"] = a);
  listing(one.entry, web.entry);
  const files = new Map([one, two, web].map((a) => [a.entry.hash, a.bytes]));
  const hub = await fakeHub({
    openapi: doc,
    call: (r) => (r.path.startsWith("/sparrow/assets/") ? files.get(r.path.slice("/sparrow/assets/".length)) : r.path.endsWith("/getParcel") ? { id: "p_1042", status: "INTRANSIT" } : undefined),
  });
  try {
    const api = { log: [] as string[], got: undefined as unknown };
    const h = new Hub(hub.url, secrets);
    const c = choices("ask", ["Run"]);
    const modules = new Modules(new Code(c.env), { host: fakeHost().host, vscode: api, theme: () => ({ kind: "dark", tokens: {} }) });
    const fetched = () => hub.requests.filter((r) => r.path.startsWith("/sparrow/assets/")).length;
    await modules.sync([h]);
    assert.deepEqual(api.log, ["activate 1"]);
    assert.deepEqual(api.got, { id: "p_1042", status: "INTRANSIT" }, "its bridge makes the calls of its facet");
    assert.equal(c.asked.length, 1);
    assert.match(c.asked[0], new RegExp(`^Run the module tools that .* brings, from ${hub.url}\\?$`));
    await modules.sync([h]);
    assert.deepEqual(api.log, ["activate 1"], "a hash is activated once");
    assert.equal(fetched(), 1, "and its other host's module is never fetched");
    listing(two.entry, web.entry);
    h.reload();
    c.mine.setting = "always";
    await modules.sync([h]);
    assert.deepEqual(api.log, ["activate 1", "dispose 1", "activate 2"], "a new build replaces the old");
    doc.tags = [];
    h.reload();
    await modules.sync([h]);
    assert.deepEqual(api.log.slice(3), ["dispose 2"], "a facet that leaves the list takes its module");
    doc.tags = tags;
    h.reload();
    await modules.sync([h]);
    assert.deepEqual(api.log.slice(4), ["activate 2"]);
    await modules.sync([]);
    assert.deepEqual(api.log.slice(5), ["dispose 2"], "a hub that is removed takes its modules");
    await modules.sync([h]);
    c.mine.setting = "never";
    await modules.sync([h]);
    assert.deepEqual(api.log.slice(6), ["activate 2", "dispose 2"], "never ends what runs");
    modules.dispose();
  } finally {
    await hub.close();
  }
});

test("a module the person declines doesn't run, and isn't asked about again", async () => {
  const mod = asset("export const activate = () => { throw new Error('ran') }", MODULE, "tools", ["vscode"]);
  const doc = JSON.parse(JSON.stringify(parcels.doc));
  doc.tags[0]["x-sparrow-code"] = [mod.entry];
  const hub = await fakeHub({ openapi: doc, call: (r) => (r.path.startsWith("/sparrow/assets/") ? mod.bytes : undefined) });
  try {
    const c = choices("ask", [undefined]);
    const { host, seen } = fakeHost();
    const modules = new Modules(new Code(c.env), { host, vscode: {}, theme: () => ({ kind: "dark", tokens: {} }) });
    const h = new Hub(hub.url, secrets);
    await modules.sync([h]);
    await modules.sync([h]);
    assert.equal(c.asked.length, 1);
    assert.deepEqual(seen.fails, []);
    assert.equal(hub.requests.some((r) => r.path.startsWith("/sparrow/assets/")), false, "code nobody approved isn't fetched");
  } finally {
    await hub.close();
  }
});

// -- What the webview says.

test("what a webview says of an embed is read as data, and VS Code's theme is told as kind and tokens", () => {
  assert.deepEqual(fromWebview({ t: "bridge", id: "0.1", msg: { jsonrpc: "2.0", id: 1, method: "initialize" } }), { t: "bridge", id: "0.1", msg: { jsonrpc: "2.0", id: 1, method: "initialize" } });
  assert.equal(fromWebview({ t: "bridge", id: 1, msg: {} }), undefined);
  assert.equal(fromWebview({ t: "bridge", id: "0", msg: "initialize" }), undefined);
  assert.deepEqual(fromWebview({ t: "theme", theme: { kind: "dark", tokens: { foreground: "#ccc", accent: 7 } } }), { t: "theme", theme: { kind: "dark", tokens: { foreground: "#ccc" } } });
  assert.equal(fromWebview({ t: "theme", theme: { kind: "neon", tokens: {} } }), undefined);
  const css = (v: string) => ({ "--vscode-foreground": " #ccc ", "--vscode-editor-font-family": "Menlo, monospace", "--vscode-errorForeground": "#f33" })[v] ?? "";
  const on = (...names: string[]) => ({ contains: (c: string) => names.includes(c) });
  assert.deepEqual(themeOf(on("vscode-light"), css), { kind: "light", tokens: { foreground: "#ccc", mono: "Menlo, monospace", danger: "#f33" } });
  assert.equal(themeOf(on("vscode-high-contrast-light"), css).kind, "contrast");
  assert.equal(themeOf(on("vscode-dark"), css).kind, "dark");
});
