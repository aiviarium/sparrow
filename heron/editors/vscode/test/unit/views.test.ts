// The views as messages: a hub's document, a view and the results of its
// calls go in; the blocks the webview is sent, the calls made and the dialogs
// asked come out (sparrow.heron.tools.vscode.hub_tested_as_messages). No VS Code and no browser.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { entriesOf, plan, reopening, when, type CollectionNode, type FormNode, type Method } from "../../../../../go/cmd/sparrow/shell/view.js";
import { entryFields } from "../../src/hub/blocks";
import { fromWebview, type Block } from "../../src/hub/protocol";
import { Problem } from "../../src/hub/transport";
import { Hubs } from "../../src/hub/hub";
import { itemOf, toneColors } from "../../src/hub/items";
import { labelOf, Outline, plural } from "../../src/hub/outline";
import { askFilters } from "../../src/hub/commands";
import { CollectionFeed, Run } from "../../src/hub/feed";
import { toned } from "../../src/webview/dom";
import { fakeHub, withViews } from "../fakehub";
import { fakeCalls, fakeHost, feed, hosts, modelOf, n7, n8, notes, openView, parcels, settle } from "../harness";

const nm = modelOf(notes.doc);
const pm = modelOf(parcels.doc);
const hm = modelOf(hosts.doc);
const only = <T extends Block["t"]>(b: Block | undefined, t: T) => {
  assert.equal(b?.t, t);
  return b as Extract<Block, { t: T }>;
};

test("the main view of acme.notes: its collection lists the notes as entries, each with its commands, and the call is the shell's", async () => {
  const v = await openView(nm, "acme.notes", notes.main, { listNotes: () => [n7, n8] });
  assert.equal(v.page.title, "Notes");
  assert.equal(v.page.version, "1.0.0");
  const c = only(v.page.body[0], "collection");
  assert.equal(c.status.state, "done");
  assert.deepEqual(
    c.entries.map((e) => [e.title, e.status?.text, e.status?.tone, e.time?.full === when(e.time!.full).full, e.open, e.actions.map((a) => [a.label, a.kind, a.intent])]),
    [
      ["Plan the week", "Published", "positive", true, true, [["Archive note", "action", "normal"], ["Delete note", "action", "destructive"]]],
      ["Ideas", "Draft", "info", true, true, [["Archive note", "action", "normal"], ["Delete note", "action", "destructive"]]],
    ],
  );
  assert.equal(c.search, "", "it has a search box");
  assert.deepEqual([c.add?.label, c.add?.kind], ["Create note", "form"]);
  assert.deepEqual(v.calls.log, [{ method: "listNotes", input: undefined }]);
  v.session.dispose();
});

test("a search asks again with the text in the call's input, and an emptied box asks for all", async () => {
  const v = await openView(nm, "acme.notes", notes.main, { listNotes: (i) => (i?.query ? [n7] : [n7, n8]) });
  const id = v.page.body[0].id;
  await v.session.receive({ t: "search", id, text: "plan" });
  assert.deepEqual(v.calls.log.at(-1), { method: "listNotes", input: { query: "plan" } });
  assert.deepEqual(only((await v.blocks())[id], "collection").entries.map((e) => e.title), ["Plan the week"]);
  await v.session.receive({ t: "search", id, text: "  " });
  assert.deepEqual(v.calls.log.at(-1), { method: "listNotes", input: undefined });
  assert.equal(only((await v.blocks())[id], "collection").entries.length, 2);
  v.session.dispose();
});

test("an entry opens its view with the note at hand; a failing call is shown as the hub's problem", async () => {
  const v = await openView(nm, "acme.notes", notes.main, { listNotes: () => [n7] });
  const id = v.page.body[0].id;
  await v.session.receive({ t: "open", id, key: '"n_7"' });
  assert.deepEqual(v.seen.opened, [{ hub: "https://hub.example", facet: "acme.notes", view: "note", input: { type: 64, value: "n_7" } }]);
  const bad = await openView(nm, "acme.notes", notes.main, {});
  const c = only(bad.page.body[0], "collection");
  assert.equal(c.status.state, "error");
  assert.deepEqual([c.status.error?.title, c.status.error?.code], ["Not found", "not_found"]);
  v.session.dispose();
});

test("Delete asks first in a modal, as its view's command is destructive, calls only when agreed, and reads the list again", async () => {
  const left = [n7, n8];
  const answers = { listNotes: () => [...left], deleteNote: ({ id }: { id: string }) => (left.splice(left.findIndex((n) => n.id === id), 1), null) };
  const no = await openView(nm, "acme.notes", notes.main, answers, { confirm: false });
  const del = only(no.page.body[0], "collection").entries[0].actions[1];
  await no.session.receive({ t: "run", id: del.id });
  assert.equal(no.seen.confirmed.length, 1);
  assert.match(no.seen.confirmed[0], /\[Delete note\]$/);
  assert.deepEqual(no.calls.log.map((c) => c.method), ["listNotes"], "declined: no call");
  no.session.dispose();

  const yes = await openView(nm, "acme.notes", notes.main, answers, { confirm: true });
  await yes.session.receive({ t: "run", id: only(yes.page.body[0], "collection").entries[0].actions[1].id });
  assert.deepEqual(yes.calls.log, [{ method: "listNotes", input: undefined }, { method: "deleteNote", input: { id: "n_7" } }, { method: "listNotes", input: undefined }]);
  assert.deepEqual(only((await yes.blocks())[yes.page.body[0].id], "collection").entries.map((e) => e.title), ["Ideas"]);
  assert.deepEqual(yes.seen.infos, ["Delete note: done."]);
  yes.session.dispose();
});

test("an action with no confirmation runs at once; its result is told in a toast and what it changed is read again", async () => {
  const v = await openView(nm, "acme.notes", notes.main, { listNotes: () => [n7], archiveNote: () => null });
  await v.session.receive({ t: "run", id: only(v.page.body[0], "collection").entries[0].actions[0].id });
  assert.equal(v.seen.confirmed.length, 0);
  assert.deepEqual(v.calls.log.map((c) => [c.method, c.input]), [["listNotes", undefined], ["archiveNote", { id: "n_7" }], ["listNotes", undefined]]);
  v.session.dispose();
});

test("a record view reads its note; its form of two entries is drawn in a webview, not asked in dialogs", async () => {
  const input = { type: 64, schema: nm.facets["acme.notes"].types[64].schema, value: "n_7" };
  const v = await openView(nm, "acme.notes", notes.note, { getNote: () => n7, updateNote: () => n7 }, { input: "Plan the month" }, input);
  const r = only(v.page.body[0], "record");
  assert.equal(r.heading?.title, "Plan the week");
  assert.deepEqual([r.heading?.status?.text, r.heading?.status?.tone], ["Published", "positive"]);
  const content = r.groups.flatMap((g) => g.fields).find((f) => f.kind === "content");
  assert.ok(content && content.kind === "content", "the body is a content block");
  assert.deepEqual(r.actions.map((a) => [a.label, a.kind, a.intent]), [["Update note", "form", "normal"], ["Archive note", "action", "normal"], ["Delete note", "action", "destructive"]]);
  assert.deepEqual(v.calls.log[0], { method: "getNote", input: { id: "n_7" } });
  // Update: two entries (title, body), so it is a form in a webview of its own, not an input box.
  await v.session.receive({ t: "run", id: r.actions[0].id });
  assert.deepEqual(v.seen.forms.map((f) => f.label), ["Update note"]);
  assert.equal(v.seen.inputs.length, 0);
  v.session.dispose();
});

test("a view's form is drawn with its entries, checked, called with the entered values, and its result drawn; a stream goes on while it's open", async () => {
  let stream: ReturnType<typeof feed<unknown>> | undefined;
  const v = await openView(pm, "acme.parcels", parcels.track, {
    getParcel: ({ id }) => ({ id, status: "in_transit", weight_grams: 1200 }),
    watchParcel: (_i, signal) => (stream = feed(signal)).items,
  });
  const [find, follow] = v.page.body.filter((b) => b.t === "form") as Extract<Block, { t: "form" | "action" }>[];
  assert.deepEqual(find.entries.map((e) => [e.name, e.required, e.spec.k]), [["id", true, "input"], ["tenant", false, "input"]]);
  // Nothing entered: the form says what's missing and makes no call.
  await v.session.receive({ t: "submit", id: find.id, entered: {} });
  const invalid = only((await v.blocks())[find.id], "form");
  assert.equal(invalid.out?.kind, "invalid");
  assert.equal(v.calls.log.length, 0);
  await v.session.receive({ t: "submit", id: find.id, entered: { id: "p_1" } });
  assert.deepEqual(v.calls.log, [{ method: "getParcel", input: { id: "p_1" } }]);
  const out = only((await v.blocks())[find.id], "form").out;
  assert.equal(out?.kind, "result");
  const shown = only((out as { block: Block }).block, "show");
  assert.equal(shown.items.length, 1);
  assert.deepEqual(shown.items[0].tree?.k === "fields" && shown.items[0].tree.f.map((x) => x[0]), ["Id", "Status", "Weight grams"]);
  // The stream: items arrive while the form's result is open, and the stream is closed when the view is.
  const done = v.session.receive({ t: "submit", id: follow.id, entered: { id: "p_1" } });
  await settle();
  stream!.push({ status: "in_transit", place: "Depot 4" });
  await settle();
  let f = only((await v.blocks())[follow.id], "form");
  const live = only((f.out as { block: Block }).block, "show");
  assert.equal(live.status.state, "live");
  assert.equal(live.items.length, 1);
  stream!.push({ status: "delivered", place: "Locker 9" });
  await settle();
  f = only((await v.blocks())[follow.id], "form");
  assert.equal(only((f.out as { block: Block }).block, "show").items.length, 1, "latest keeps one");
  v.session.dispose();
  await done;
});

test("what the webview says is read as data: a message of an unknown kind or the wrong parts is none", () => {
  assert.deepEqual(fromWebview({ t: "run", id: "0!#0" }), { t: "run", id: "0!#0" });
  assert.deepEqual(fromWebview({ t: "submit", id: "1", entered: { a: 1 } }), { t: "submit", id: "1", entered: { a: 1 } });
  for (const bad of [null, "run", 7, {}, { t: "run" }, { t: "run", id: 7 }, { t: "submit", id: "1", entered: [] }, { t: "submit", id: "1" }, { t: "eval", code: "x" }, { t: "open", id: "1" }, { t: "external" }]) assert.equal(fromWebview(bad), undefined, JSON.stringify(bad));
});

// A facet of two methods written by hand, for the dialogs the fixtures don't need: a choice among an enum's values, and one among the things of a collection.
const demo = (() => {
  const call = (id: number, name: string, summary: string, input: unknown, output: unknown) => ({
    post: {
      operationId: `acme.demo/${name}`, tags: ["acme.demo"], summary, "x-sparrow-method": id,
      requestBody: { required: true, content: { "application/json": { schema: input } } },
      responses: { 200: { content: { "application/json": { schema: output } } } },
    },
  });
  return {
    openapi: "3.1.0",
    tags: [{ name: "acme.demo", "x-sparrow-title": "Demo", "x-sparrow-version": "1.0.0" }],
    paths: {
      "/sparrow/call/acme.demo/listThings": call(0, "listThings", "List things", { type: "object", properties: {}, required: [] }, { type: "array", items: { $ref: "#/components/schemas/acme.demo.Thing" } }),
      "/sparrow/call/acme.demo/setPhase": call(1, "setPhase", "Set phase", { $ref: "#/components/schemas/acme.demo.Phase" }, { type: "null" }),
      "/sparrow/call/acme.demo/assign": call(2, "assign", "Assign", { $ref: "#/components/schemas/acme.demo.AssignInput" }, { type: "null" }),
    },
    components: {
      schemas: {
        "acme.demo.Phase": { type: "string", enum: ["open", "closed"], "x-sparrow-type": 64 },
        "acme.demo.Thing": { type: "object", properties: { id: { type: "string", "x-sparrow-role": "id" }, name: { type: "string", "x-sparrow-role": "title" } }, required: ["id", "name"], "x-sparrow-tags": { id: 0, name: 1 }, "x-sparrow-type": 65 },
        "acme.demo.AssignInput": { type: "object", properties: { thing: { type: "string" } }, required: ["thing"], "x-sparrow-tags": { thing: 0 }, "x-sparrow-type": 66 },
      },
    },
  };
})();

test("a form of one choice is a quick pick of the values' titles, and one of a key chooses among the things of its collection", async () => {
  const dm = modelOf(demo);
  const view = { title: "Demo", actions: [{ form: { call: { method: 1 } } }, { form: { call: { method: 2 }, fields: [{ path: [0], options: { call: { method: 0 } } }] } }], body: [] };
  const v = await openView(dm, "acme.demo", view, { listThings: () => [{ id: "t1", name: "First" }, { id: "t2", name: "Second" }], setPhase: () => null, assign: () => null }, { pick: 1 });
  const [phase, assign] = v.page.actions;
  await v.session.receive({ t: "run", id: phase.id });
  assert.deepEqual((v.seen.picks[0] as { items: { label: string }[] }).items.map((i) => i.label), ["Open", "Closed"]);
  assert.deepEqual(v.calls.log.at(-1), { method: "setPhase", input: "closed" });
  await v.session.receive({ t: "run", id: assign.id });
  assert.deepEqual((v.seen.picks[1] as { items: { label: string }[] }).items.map((i) => i.label), ["First", "Second"]);
  assert.deepEqual(v.calls.log.slice(-2).map((c) => [c.method, c.input]), [["listThings", undefined], ["assign", { thing: "t2" }]]);
  v.session.dispose();
});

test("a form of one text entry is an input box; a result worth reading is shown in an editor, a failure in an error message", async () => {
  const view = { title: "Go", actions: [{ form: { call: { method: 1 }, label: "Find note" } }], body: [] };
  const v = await openView(nm, "acme.notes", view, { getNote: ({ id }) => (id === "n_7" ? n7 : Promise.reject(new Problem({ status: 404, code: "not_found", detail: "no such note" }))) }, { input: "n_7" });
  await v.session.receive({ t: "run", id: v.page.actions[0].id });
  assert.deepEqual(v.calls.log, [{ method: "getNote", input: { id: "n_7" } }]);
  assert.equal((v.seen.inputs[0] as { title: string }).title, "Find note");
  assert.deepEqual(v.seen.shown.map((s) => s.label), ["Find note"]);
  const gone = await openView(nm, "acme.notes", view, { getNote: () => Promise.reject(new Problem({ status: 404, code: "not_found", detail: "no such note" })) }, { input: "n_9" });
  await gone.session.receive({ t: "run", id: gone.page.actions[0].id });
  assert.deepEqual(gone.seen.fails, ["Not found: no such note"]);
  assert.equal(gone.seen.shown.length, 0);
  v.session.dispose();
  gone.session.dispose();
});

const secrets = () => {
  const m = new Map<string, string>();
  return { get: async (k: string) => m.get(k), store: async (k: string, v: string) => void m.set(k, v), delete: async (k: string) => void m.delete(k) };
};

test("the tree: a hub, its facets, under a facet the collections of its main view, and under those the things, with the hub's calls", async () => {
  const hub = await fakeHub({
    openapi: withViews(notes.doc),
    call: (r) => (r.path.endsWith("/sparrow.views/open") ? { lines: [notes.main] } : r.path.endsWith("/listNotes") ? [n7, n8] : undefined),
  });
  try {
    const fired: unknown[] = [];
    const outline = new Outline(new Hubs(secrets()), (n) => void fired.push(n));
    const [h] = await outline.roots([hub.url]);
    const [facet] = await outline.children(h);
    assert.equal(facet.kind === "facet" && facet.facet.name, "acme.notes");
    const [coll, ...none] = await outline.children(facet);
    assert.deepEqual(none, []);
    assert.deepEqual(JSON.parse(hub.requests.find((r) => r.path.endsWith("/sparrow.views/open"))!.body), { facet: "acme.notes", view: "" }, "the main view of the facet, by the hub's views facet");
    const c = itemOf(coll);
    assert.deepEqual([c.label, c.collapsible, c.contextValue, c.icon], ["Notes", "collapsed", "collection query add", "list-flat"]);
    const [a, b] = await outline.children(coll);
    assert.deepEqual(itemOf(a), {
      id: `${coll.kind === "collection" && coll.id}|"n_7"`, label: "Plan the week", description: `Published · ${when(n7.updatedAt).text}`, tooltip: undefined, icon: "circle-filled", color: "testing.iconPassed",
      collapsible: "none", contextValue: "entry open destructive actions", command: { command: "sparrow.entry.open", title: "Open", arguments: [a] },
    });
    const i = itemOf(b);
    assert.deepEqual([i.label, i.icon, i.color], ["Ideas", "circle-filled", "notificationsInfoIcon.foreground"]);
    assert.equal(itemOf(coll).description, "2");
    // Folding lets go of what it read, and the tree is told to ask again.
    outline.collapsed(coll);
    assert.deepEqual(fired.at(-1), coll);
    assert.equal(coll.kind === "collection" && coll.feed, undefined);
    outline.dispose();
  } finally {
    await hub.close();
  }
});

const unavailable = { error: { status: 503, code: "unavailable", detail: "session closed: idle" } };

test("the tree keeps what it shows while the hub ends the view's stream for a reason that passes, and draws the next view of it", async () => {
  let opens = 0;
  let facet: unknown;
  const told: unknown[] = [];
  let toldOnce!: () => void;
  const next = new Promise<void>((ok) => (toldOnce = ok));
  const hub = await fakeHub({
    openapi: withViews(notes.doc),
    call: (r) => {
      if (r.path.endsWith("/listNotes")) return [n7, n8];
      if (!r.path.endsWith("/sparrow.views/open")) return undefined;
      // The same view after each break, and a changed one the third time, which is the first the tree is told of.
      return { lines: ++opens < 3 ? [notes.main, unavailable] : [{ ...notes.main, title: "Notes, changed" }] };
    },
  });
  try {
    const outline = new Outline(new Hubs(secrets(), fetch, [0, 0]), (n) => void (n !== undefined && n === facet && (told.push(n), toldOnce())));
    const [h] = await outline.roots([hub.url]);
    [facet] = await outline.children(h);
    const [coll] = await outline.children(facet as never);
    assert.equal(coll.kind, "collection");
    assert.equal((await outline.children(coll)).length, 2);
    await next;
    assert.deepEqual([opens, told.length], [3, 1], "the views the hub said again were not drawn again");
    assert.equal((await outline.children(facet as never))[0], coll, "the collection is the node it was, with what it read");
    outline.dispose();
  } finally {
    await hub.close();
  }
});

test("the tree says what's wrong where the view keeps ending, and offers to try again", async () => {
  const hub = await fakeHub({ openapi: withViews(notes.doc), call: (r) => (r.path.endsWith("/sparrow.views/open") ? { lines: [unavailable] } : undefined) });
  try {
    const outline = new Outline(new Hubs(secrets(), fetch, [0]), () => undefined);
    const [h] = await outline.roots([hub.url]);
    const [facet] = await outline.children(h);
    const [m] = await outline.children(facet);
    assert.deepEqual(m.kind === "message" && [m.text, m.command?.command, m.command?.title], ["Can't open the view: session closed: idle", "sparrow.refresh", "Retry"]);
    outline.dispose();
  } finally {
    await hub.close();
  }
});

test("a stream collection without a key that opens again holds what the new stream says, and not the old with the new", async () => {
  const [c] = plan(hm, hm.facets["acme.hosts"], hosts.main.body) as CollectionNode[];
  const say = { hosts: [{ id: "h1", name: "alpha", state: "online" }, { id: "h2", name: "beta", state: "online" }] };
  let n = 0;
  const calls = { ...fakeCalls(hm, {}), call: async (_me: Method, _input: unknown, signal: AbortSignal) => reopening(async () => (async function* () { yield say; if (++n === 1) throw new Problem({ status: 503, code: "unavailable", detail: "session closed: idle" }); })(), { signal, waits: [0] }) };
  const f = new CollectionFeed(calls, { ...c, stream: true, me: { ...c.me!, outStream: true }, key: undefined } as CollectionNode, () => undefined, { zone: "eu" });
  await f.load();
  assert.equal(f.status.state, "ended");
  assert.deepEqual(f.entries.map((e) => e.title), ["alpha", "beta"], "each thing once");
});

test("the calls a view keeps running are made to go on across what passes, which a person's are not", async () => {
  const asked: (boolean | undefined)[] = [];
  const calls = { model: nm, call: async (_me: Method, _input: unknown, _signal: AbortSignal, reopen?: boolean) => (asked.push(reopen), (async function* () {})()) };
  const me = Object.values(nm.facets["acme.notes"].methods)[0];
  await new Run(calls, undefined, () => undefined).go({ ...me, outStream: true }, {}, () => undefined);
  assert.deepEqual(asked, [true]);
});

test("the tree asks for a sign-in where the hub wants one, and says what's wrong where it can't be used", async () => {
  const hub = await fakeHub({ openapi: notes.doc, oidc: true });
  try {
    const outline = new Outline(new Hubs(secrets()), () => undefined);
    const [h] = await outline.roots([hub.url]);
    const [m] = await outline.children(h);
    assert.deepEqual(m.kind === "message" && [m.text, m.command?.command, m.command?.arguments], ["Sign in to list the facets", "sparrow.signIn", [hub.url]]);
  } finally {
    await hub.close();
  }
  const outline = new Outline(new Hubs(secrets()), () => undefined);
  const [h] = await outline.roots(["http://127.0.0.1:1"]);
  const [m] = await outline.children(h);
  assert.match(m.kind === "message" ? m.text : "", /^Can't use the hub: /);
});

test("things in a tree layout are the children of the thing they name, and a tone colours the icon of its own theme colour", () => {
  const e = (title: string) => ({ title, actions: [], thing: { schema: {}, value: {} }, key: JSON.stringify(title) });
  const child = { kind: "entry" as const, id: "c", collection: undefined as never, entry: e("Child"), children: [] };
  const parent = { kind: "entry" as const, id: "p", collection: undefined as never, entry: { ...e("Parent"), status: { text: "Failed", tone: "critical" as const } }, children: [child] };
  assert.deepEqual([itemOf(parent).collapsible, itemOf(parent).color, itemOf(parent).description, itemOf(child).collapsible, itemOf(child).icon], ["collapsed", "errorForeground", "Failed", "none", "circle-outline"]);
  assert.deepEqual(toneColors, { positive: "testing.iconPassed", caution: "list.warningForeground", critical: "errorForeground", info: "notificationsInfoIcon.foreground" });
});

test("the manifest's menus ask for what the tree's items say: inline buttons for primary and destructive, a context menu for all", () => {
  const manifest = JSON.parse(readFileSync(join(__dirname, "../../package.json"), "utf8"));
  const menu: { command: string; when: string; group: string }[] = manifest.contributes.menus["view/item/context"];
  const asks = (flags: string) => menu.filter((m) => /viewItem =~ \/(.*)\//.test(m.when) && new RegExp(m.when.match(/viewItem =~ \/(.*)\//)![1]).test(flags));
  const entry = (primary: boolean) => ({ kind: "entry" as const, id: "e", collection: undefined as never, children: [], entry: { title: "x", thing: { schema: {}, value: {} }, actions: [{ t: "action", intent: primary ? "primary" : "destructive", label: "Go", me: {} } as never] } });
  assert.deepEqual(asks(itemOf(entry(true)).contextValue).map((m) => [m.command, m.group]), [["sparrow.entry.primary", "inline@1"], ["sparrow.entry.actions", "1_actions"]]);
  assert.deepEqual(asks(itemOf(entry(false)).contextValue).map((m) => [m.command, m.group]), [["sparrow.entry.destructive", "inline@2"], ["sparrow.entry.actions", "1_actions"]]);
});

test("a form's entries ask by the types of the schema: an integer, and a union of a street address or a locker, each a struct of text", () => {
  const f = pm.facets["acme.parcels"];
  const [form] = plan(pm, f, [{ form: { call: { method: 1 } } }]) as FormNode[];
  const [request] = entryFields(pm, form);
  assert.deepEqual([request.name, request.required, request.spec.k], ["request", true, "struct"]);
  const [weight, destination] = request.spec.k === "struct" ? request.spec.fields : [];
  assert.deepEqual(weight.spec, { k: "input", control: "number", integer: true, min: undefined, max: undefined });
  assert.equal(destination.spec.k, "union");
  const variants = destination.spec.k === "union" ? destination.spec.variants : [];
  assert.deepEqual(variants.map((v) => [v.name, v.spec.k === "struct" && v.spec.fields.map((x) => x.name)]), [["address", ["street", "postal_code", "city", "country"]], ["locker", ["code"]]]);
  assert.equal(variants[0].spec.k === "struct" && variants[0].spec.fields[3].help, "An ISO 3166 country code, such as DE.");
});

test("a thing's view is titled by the thing, with the facet and its version as the subtitle, and by the view's name in words until it is read", async () => {
  const input = { type: 64, schema: nm.facets["acme.notes"].types[64].schema, value: "n_7" };
  let came!: () => void;
  const v = await openView(nm, "acme.notes", notes.note, { getNote: () => new Promise((r) => (came = () => r(n7))) }, {}, input, "note");
  assert.deepEqual([v.page.title, v.page.subtitle], ["Note", "Notes v1.0.0"]); // the first page, before the note came
  came();
  await settle();
  assert.deepEqual([v.session.page.title, v.session.page.subtitle, v.session.page.version], ["Plan the week", "Notes v1.0.0", undefined]);
  assert.equal(v.sent.some((m) => m.t === "page" && m.page.title === "Plan the week"), true, "the page is sent again with the new title");
  const main = await openView(nm, "acme.notes", notes.main, { listNotes: () => [] }, {}, undefined, "");
  assert.deepEqual([main.page.title, main.page.subtitle, main.page.version], ["Notes", undefined, "1.0.0"]);
  v.session.dispose();
  main.session.dispose();
});

test("a collection in the tree is named by its things' type in the plural, else by its section", () => {
  assert.deepEqual(["Note", "Category", "Box", "Day"].map(plural), ["Notes", "Categories", "Boxes", "Days"]);
  const [c] = plan(nm, nm.facets["acme.notes"], notes.main.body) as CollectionNode[];
  assert.equal(labelOf(nm, { node: c, label: "Section" }), "Notes");
  const loose = { ...c, thing: { type: "string" } } as CollectionNode;
  assert.equal(labelOf(nm, { node: loose, label: "Section" }), "Section");
  assert.equal(labelOf(nm, { node: loose }), "List notes");
});

test("a collection's filters are asked as form entries; with the required one empty no call is made and the block says what to set", async () => {
  const v = await openView(hm, "acme.hosts", hosts.main, { listHosts: ({ zone }) => ({ hosts: [{ id: "h1", name: "alpha", state: zone === "eu" ? "online" : "offline" }] }) });
  const c = only(v.page.body[0], "collection");
  assert.deepEqual(c.filters?.map((e) => [e.name, e.label, e.required, e.spec.k]), [["zone", "Zone", true, "input"], ["state", "State", false, "choice"]]);
  assert.deepEqual([c.entries.length, c.empty, v.calls.log.length], [0, "Set Zone to list.", 0]);
  await v.session.receive({ t: "filter", id: c.id, values: { zone: "eu", state: undefined } });
  assert.deepEqual(v.calls.log, [{ method: "listHosts", input: { zone: "eu" } }]);
  const got = only((await v.blocks())[c.id], "collection");
  assert.deepEqual([got.entries.map((e) => e.title), got.filters?.[0].initial], [["alpha"], "eu"]);
  await v.session.receive({ t: "filter", id: c.id, values: { zone: "eu", state: "offline" } });
  assert.deepEqual(v.calls.log.at(-1), { method: "listHosts", input: { zone: "eu", state: "offline" } });
  await v.session.receive({ t: "filter", id: c.id, values: { zone: "" } });
  assert.equal(v.calls.log.length, 2, "emptied: no call");
  assert.equal(only((await v.blocks())[c.id], "collection").entries.length, 0);
  v.session.dispose();
});

test("in the tree a collection with its required filter empty has one child that asks for it in a quick input, and the values stay for the session", async () => {
  const calls = fakeCalls(hm, { listHosts: ({ zone }: { zone: string }) => ({ hosts: [{ id: "h1", name: "alpha", state: "online" }, ...(zone === "eu" ? [] : [])] }) });
  const [c] = plan(hm, hm.facets["acme.hosts"], hosts.main.body) as CollectionNode[];
  const item = { kind: "collection" as const, id: "c", hub: "https://hub.example", facet: "acme.hosts", label: "Hosts", node: c, filters: {} };
  assert.match(itemOf(item).contextValue, /\bfilters\b/);
  const feed = new CollectionFeed(calls, c, () => undefined, item.filters);
  await feed.load();
  assert.deepEqual([feed.missing.map((e) => e.label), calls.log.length], [["Zone"], 0]);
  const { host, seen } = fakeHost({ input: "eu" });
  const env = { hub: item.hub, facet: item.facet, calls, host, changed: () => undefined };
  const values = await askFilters(env, c, "Filter Hosts", item.filters);
  assert.deepEqual(seen.inputs.map((i) => (i as { prompt: string }).prompt), ["Zone"]);
  assert.deepEqual(values, { zone: "eu" });
  await feed.filter(values!);
  assert.deepEqual([calls.log, feed.entries.map((e) => e.title)], [[{ method: "listHosts", input: { zone: "eu" } }], ["alpha"]]);
});

test("a value of an enum or a union that has a tone is drawn as a badge of that tone, in a table's column and a record's field", () => {
  const [c] = plan(hm, hm.facets["acme.hosts"], hosts.table.body) as CollectionNode[];
  const e = entriesOf(hm, c, { hosts: [{ id: "h1", name: "alpha", state: "online" }] })[0];
  const cell = e.cells?.[1];
  assert.deepEqual(cell, { k: "text", v: "Online", tone: "positive" });
  assert.deepEqual(toned(cell!), { text: "Online", tone: "positive" });
  assert.deepEqual(toned({ k: "variant", title: "Down", v: { k: "none" }, tone: "critical" }), { text: "Down", tone: "critical" });
  assert.equal(toned({ k: "text", v: "plain" }), undefined);
});
