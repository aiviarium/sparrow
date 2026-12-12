// The views as messages: a hub's document, a view and the results of its
// calls go in; the blocks the webview is sent, the calls made and the dialogs
// asked come out (sparrow.heron.tools.vscode.hub_tested_as_messages). No VS Code and no browser.
import { test } from "node:test";
import assert from "node:assert/strict";
import { entriesOf, plan, reopening, when, type CollectionNode, type FormNode, type Method } from "../../../../../go/cmd/sparrow/shell/view.js";
import { entryFields } from "../../src/hub/blocks";
import { fromWebview, type Block } from "../../src/hub/protocol";
import { Problem } from "../../src/hub/transport";
import { askFilters } from "../../src/hub/commands";
import { CollectionFeed, Run } from "../../src/hub/feed";
import { Session } from "../../src/hub/session";
import { toned } from "../../src/webview/dom";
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
  assert.equal(v.page.subtitle, undefined);
  const c = only(v.page.body[0], "collection");
  assert.equal(c.status.state, "done");
  assert.deepEqual(
    c.entries.map((e) => [e.title, e.status?.text, e.status?.tone, e.time?.full === when(e.time!.full).full, e.opens, e.actions.map((a) => [a.label, a.kind, a.emphasis])]),
    [
      ["Plan the week", "Published", "positive", true, true, [["Archive note", "action", "secondary"], ["Delete note", "action", "danger"]]],
      ["Ideas", "Draft", "info", true, true, [["Archive note", "action", "secondary"], ["Delete note", "action", "danger"]]],
    ],
  );
  assert.equal(c.search?.text, "", "it has a search box");
  assert.deepEqual([c.add?.label, c.add?.kind], ["Create note", "form"]);
  assert.deepEqual(v.calls.log, [{ method: "listNotes", input: undefined }]);
  v.session.dispose();
});

test("a timeline offers Markdown content and opens the original linked thing", async () => {
  const v = await openView(nm, "acme.notes", { body: [{ collection: {
    call: { method: 0 }, layout: "timeline", item: { title: [2] },
    open: { view: "note", input: { type: 64, set: [{ to: [], from: { item: [0] } }] } },
  } }] }, { listNotes: () => [n7] });
  const c = only(v.page.body[0], "collection");
  assert.equal(c.entries[0].body?.kind, "markdown");
  assert.ok(c.entries[0].body?.md?.length);
  assert.ok(c.entries[0].opens);
  await v.session.receive({ t: "open", id: c.id, key: c.entries[0].key });
  assert.equal(v.seen.opened[0].input?.value, n7.id);
  v.session.dispose();
});

test("the editor acknowledges each successful inline creation once and keeps the text on failure", async () => {
  let fails = true;
  const v = await openView(nm, "acme.notes", { body: [{ form: {
    call: { method: 2, set: [{ to: [0], from: { value: { text: "Report" } } }] },
    label: "Write a note", submit: "Send", present: "inline", fields: [{ path: [1], control: "multiline", placeholder: "Write a note" }],
  } }] }, { createNote: () => { if (fails) throw Error("offline"); return n7; } });
  const f = only(v.page.body[0], "form");
  assert.ok(f.prompt);
  const send = async () => {
    await v.session.receive({ t: "submit", id: f.id, entered: { body: "Ready" } });
    return only((await v.blocks())[f.id], "form");
  };
  const failed = await send();
  assert.equal(failed.out?.kind, "error");
  assert.equal(failed.created, undefined);
  fails = false;
  assert.equal((await send()).created, 1);
  assert.equal((await send()).created, 2);
  assert.deepEqual(v.calls.log.at(-1), { method: "createNote", input: { title: "Report", body: "Ready" } });
  v.session.dispose();
});

test("refreshing a single result keeps its inline draft and rereads its collection", async (t) => {
  let note = n7;
  const v = await openView(nm, "acme.notes", { body: [{ show: {
    call: { method: 1, set: [{ to: [0], from: { value: { text: n7.id } } }] },
    display: { fields: [], each: [
      { collection: { call: { method: 0 } } },
      { form: {
        call: { method: 2, set: [{ to: [0], from: { value: { text: "Report" } } }] },
        label: "Write a note", submit: "Send", present: "inline", fields: [{ path: [1], control: "multiline", placeholder: "Write a note" }],
      } },
    ] },
  } }] }, { getNote: () => note, listNotes: () => [note], createNote: () => { note = { ...n7, title: "Posted" }; return n8; } });
  t.after(() => v.session.dispose());
  const form = () => only(only(v.session.page.body[0], "show").items[0].each[1], "form");
  const id = form().id;
  await v.session.receive({ t: "submit", id, entered: { body: "Ready" } });
  await settle();
  assert.equal(form().id, id);
  assert.equal(form().created, 1);
  assert.equal(v.calls.log.filter((c) => c.method === "listNotes").length, 2);
  note = { ...n7, title: "Revised" };
  v.session.reload();
  await settle();
  assert.equal(form().id, id);
  assert.equal(v.calls.log.filter((c) => c.method === "listNotes").length, 3);
});

test("a slow nested list keeps its rows through a write, then replaces them without a loading page", async (t) => {
  let posted = false;
  let finish!: () => void;
  const v = await openView(nm, "acme.notes", { body: [{ show: {
    call: { method: 1, set: [{ to: [0], from: { value: { text: n7.id } } }] },
    display: { fields: [], each: [{ collection: { call: { method: 0 } } }] },
  } }], actions: [{ action: { call: { method: 4, set: [{ to: [0], from: { value: { text: n7.id } } }] } } }] }, {
    getNote: () => posted ? { ...n7, title: "Revised" } : n7,
    archiveNote: () => { posted = true; },
    listNotes: () => posted ? new Promise((resolve) => { finish = () => resolve([n8]); }) : [n7],
  });
  t.after(() => v.session.dispose());
  await v.session.run(v.page.actions[0].id);
  await settle(20);
  const rows = () => only(only(v.session.page.body[0], "show").items[0].each[0], "collection");
  assert.equal(rows().entries[0].title, n7.title);
  assert.equal(rows().status.state, "done");
  finish();
  await settle();
  assert.equal(rows().entries[0].title, n8.title);
  assert.doesNotMatch(JSON.stringify(v.sent), /"state":"loading"/);
});

test("rechecking a page retires commands immediately and keeps the drawing until success or withdrawal", async (t) => {
  const v = await openView(nm, "acme.notes", notes.main, { listNotes: () => [n7] });
  t.after(() => v.session.dispose());
  const command = only(v.page.body[0], "collection").entries[0].actions[0].id;
  v.session.withdraw(true);
  await v.session.run(command);
  v.session.flush();
  assert.equal(v.sent.length, 0);
  assert.equal(v.calls.log.length, 1);
  v.session.update({ calls: v.calls, view: notes.main });
  await settle(15);
  assert.equal(only((await v.blocks())[v.page.body[0].id], "collection").entries[0].actions[0].id, command);
  v.session.withdraw(true);
  v.session.end("Removed", { title: "Denied", detail: "", status: 403 });
  await settle();
  assert.doesNotMatch(JSON.stringify(v.sent), /Plan the week|loading/);
  assert.ok(v.sent.some((m) => m.t === "page" && m.page.failed?.status === 403));
});

test("nested reads keep the same draft, once the refreshed parent still offers the linked view", async (t) => {
  let allowed = true;
  let title = "Before";
  const calls = fakeCalls(nm, {
    getNote: ({ id }) => {
      if (id === n8.id && !allowed) throw new Problem({ status: 403, code: "permission_denied" });
      return id === n8.id ? { ...n7, title } : n7;
    },
    listNotes: () => [n7], createNote: () => n8,
  });
  const s = new Session({
    host: fakeHost().host, delay: 0, hub: "https://notes.example", facet: "acme.notes",
    async *views() {
      yield { calls, view: { input: 64, body: [{ show: {
        call: { method: 1, set: [{ to: [0], from: { input: [] } }] },
        display: { fields: [], each: [
          { collection: { call: { method: 0 } } },
          { form: {
            call: { method: 2, set: [{ to: [0], from: { value: { text: "Report" } } }] },
            label: "Write a note", submit: "Send", present: "inline", fields: [{ path: [1], control: "multiline", placeholder: "Write a note" }],
          } },
        ] },
      } }] } };
    },
  }, () => {}, "Notes");
  t.after(() => s.dispose());
  s.update({ calls, view: { body: [{ show: {
    call: { method: 1, set: [{ to: [0], from: { value: { text: n8.id } } }] },
    display: { fields: [], each: [{ link: {
      view: "note", present: "inline", input: { type: 64, set: [{ to: [], from: { item: [0] } }] },
    } }] },
  } }] } });
  await s.receive({ t: "ready" });
  await settle(20);
  const form = () => {
    const view = only(only(s.page.body[0], "show").items[0].each[0], "view");
    return only(only(view.body[0], "show").items[0].each[1], "form");
  };
  const id = form().id;
  calls.log.length = 0;
  title = "After";
  await s.receive({ t: "submit", id, entered: { body: "Ready" } });
  await settle(20);
  assert.equal(form().id, id);
  assert.equal(form().created, 1);
  assert.deepEqual(calls.log.map((c) => c.method), ["createNote", "getNote", "getNote", "listNotes"]);
  allowed = false;
  calls.log.length = 0;
  s.reload();
  await settle(20);
  assert.deepEqual(calls.log, [{ method: "getNote", input: { id: n8.id } }]);
  assert.equal(only(s.page.body[0], "show").items.length, 0);
});

test("an inline form rejects a draft from a previous selection", async (t) => {
  const calls = fakeCalls(nm, { updateNote: () => n8 });
  const s = new Session({
    host: fakeHost().host, delay: 0, hub: "https://notes.example", facet: "acme.notes", state: { picked: n7.id },
    async *views() {
      yield { calls, view: { input: 64, body: [{ form: {
        id: "edit", call: { method: 3, set: [{ to: [0], from: { input: [] } }] },
        present: "inline", fields: [{ path: [2], control: "multiline" }],
      } }] } };
    },
  }, () => {}, "Notes");
  t.after(() => s.dispose());
  s.update({ calls, view: { state: [{ name: "picked", type: 64 }], body: [{ link: {
    view: "note", present: "inline", input: { type: 64, set: [{ to: [], from: { state: { name: "picked" } } }] },
  } }] } });
  await s.receive({ t: "ready" });
  await settle();
  const id = () => only(only(s.page.body[0], "view").body[0], "form").id;
  const old = id();
  assert.equal(id(), old);
  s.root.set("picked", n8.id);
  await settle();
  const now = id();
  await s.receive({ t: "submit", id: old, entered: { body: "Wrong note" } });
  assert.deepEqual(calls.log, []);
  await s.receive({ t: "submit", id: now, entered: { body: "Right note" } });
  assert.deepEqual(calls.log, [{ method: "updateNote", input: { id: n8.id, body: "Right note" } }]);
});

test("quick changes of selection paint only the last answer, even when the previous call finishes late", async (t) => {
  let late!: () => void;
  const v = await openView(nm, "acme.notes", {
    state: [{ name: "picked", type: 64 }],
    body: [{ show: {
      when: { holds: { state: { name: "picked" } } },
      call: { method: 1, set: [{ to: [0], from: { state: { name: "picked" } } }] },
    } }],
  }, {
    getNote: ({ id }) => id === n7.id ? new Promise((resolve) => { late = () => resolve(n7); }) : n8,
  });
  t.after(() => v.session.dispose());
  v.session.root.set("picked", n7.id);
  v.session.flush();
  assert.equal(v.sent.length, 0);
  v.session.root.set("picked", n8.id);
  v.session.flush();
  late();
  await settle();
  assert.match(JSON.stringify(v.sent), /Ideas/);
  assert.doesNotMatch(JSON.stringify(v.sent), /Plan the week|loading/);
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
  assert.deepEqual(v.seen.opened, [{ hub: "https://hub.example", facet: "acme.notes", view: "note", title: "Plan the week", itemTitle: "Plan the week", input: { type: 64, value: "n_7" } }]);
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
  assert.deepEqual(yes.seen.infos, ["Delete note: deleted."]);
  yes.session.dispose();
});

test("a confirmation cannot run a command disabled while the question was open", async (t) => {
  const v = await openView(nm, "acme.notes", {
    state: [{ name: "locked", type: 1 }],
    actions: [{ action: {
      call: { method: 5, set: [{ to: [0], from: { value: { text: n7.id } } }] },
      enabled: { not: { holds: { state: { name: "locked" } } } },
    } }], body: [],
  }, { deleteNote: () => null });
  t.after(() => v.session.dispose());
  const id = v.page.actions[0].id;
  v.host.confirm = async () => {
    v.session.root.set("locked", true);
    await settle();
    return true;
  };
  await v.session.run(id);
  assert.ok(v.session.page.actions[0].disabled);
  assert.deepEqual(v.calls.log, []);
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
  const content = r.groups.flatMap((g) => g.fields).find((f) => f.kind === "block" && f.block.t === "content");
  assert.ok(content && content.kind === "block", "the body is a content block");
  assert.deepEqual(r.actions.map((a) => [a.label, a.kind, a.emphasis]), [["Update note", "form", "secondary"], ["Archive note", "action", "secondary"], ["Delete note", "action", "danger"]]);
  assert.deepEqual(v.calls.log[0], { method: "getNote", input: { id: "n_7" } });
  // Update: two entries (title, body), so it is a form in a webview of its own, not an input box.
  await v.session.receive({ t: "run", id: r.actions[0].id });
  assert.deepEqual(v.session.page.overlays.map((f) => f.title), ["Update note"]);
  assert.equal(v.seen.inputs.length, 0);
  v.session.dispose();
});

test("native dialogs and sheets retain unasked assignments in the host for the same edit", async (t) => {
  for (const present of ["dialog", "sheet"] as const) {
    const set = [{ to: [0], from: { value: { text: n7.id } } }];
    const view = { actions: [{ form: {
      present, call: { method: 3, set }, load: { method: 1, set },
      initial: [{ to: [1], from: { item: [1] } }, { to: [2], from: { item: [2] } }], fields: [{ path: [1] }],
    } }], body: [] };
    const v = await openView(nm, "acme.notes", view, { getNote: () => n7, updateNote: () => n7 }, { input: "Revised" });
    t.after(() => v.session.dispose());
    await v.session.run(v.page.actions[0].id);
    if (present === "sheet") {
      await settle();
      const sheet = only(v.session.page.overlays[0].block, "form");
      assert.deepEqual(sheet.entries.map((e) => e.name), ["title"]);
      await v.session.receive({ t: "submit", id: sheet.id, entered: { title: "Revised", body: "ignored" } });
    } else assert.equal(v.seen.inputs.length, 1);
    assert.deepEqual(v.calls.log, [
      { method: "getNote", input: { id: n7.id } },
      { method: "updateNote", input: { id: n7.id, title: "Revised", body: n7.body } },
    ]);
  }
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
  const view = { title: "Go", actions: [{ form: { call: { method: 1 }, label: "Find note", result: {} } }], body: [] };
  const v = await openView(nm, "acme.notes", view, { getNote: ({ id }) => (id === "n_7" ? n7 : Promise.reject(new Problem({ status: 404, code: "not_found", detail: "no such note" }))) }, { input: "n_7" });
  await v.session.receive({ t: "run", id: v.page.actions[0].id });
  assert.deepEqual(v.calls.log, [{ method: "getNote", input: { id: "n_7" } }]);
  assert.equal((v.seen.inputs[0] as { title: string }).title, "Find note");
  assert.deepEqual(v.session.page.overlays.map((s) => s.title), ["Find note"]);
  const gone = await openView(nm, "acme.notes", view, { getNote: () => Promise.reject(new Problem({ status: 404, code: "not_found", detail: "no such note" })) }, { input: "n_9" });
  await gone.session.receive({ t: "run", id: gone.page.actions[0].id });
  assert.deepEqual(gone.seen.fails, ["Find note failed: no such note"]);
  assert.equal(gone.seen.shown.length, 0);
  v.session.dispose();
  gone.session.dispose();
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
  await new Run(calls, undefined, () => undefined, () => undefined).go({ ...me, outStream: true }, {}, () => undefined);
  assert.deepEqual(asked, [true]);
});

test("a form's entries ask by the types of the schema: an integer, and a union of a street address or a locker, each a struct of text", () => {
  const f = pm.facets["acme.parcels"];
  const [form] = plan(pm, f, [{ form: { call: { method: 1 } } }]) as FormNode[];
  const [request] = entryFields(pm, f, form.entries);
  assert.deepEqual([request.name, request.required, request.spec.k], ["request", true, "struct"]);
  const [weight, destination] = request.spec.k === "struct" ? request.spec.fields : [];
  assert.deepEqual(weight.spec, { k: "input", control: "number", integer: true });
  assert.equal(destination.spec.k, "union");
  const variants = destination.spec.k === "union" ? destination.spec.variants : [];
  assert.deepEqual(variants.map((v) => [v.name, v.spec.k === "struct" && v.spec.fields.map((x) => x.name)]), [["address", ["street", "postal_code", "city", "country"]], ["locker", ["code"]]]);
  assert.equal(variants[0].spec.k === "struct" && variants[0].spec.fields[3].help, "An ISO 3166 country code, such as DE.");
});

test("a thing's view is titled by the thing, with the facet as the subtitle, and by the view's name in words until it is read", async () => {
  const input = { type: 64, schema: nm.facets["acme.notes"].types[64].schema, value: "n_7" };
  let came!: () => void;
  const v = await openView(nm, "acme.notes", notes.note, { getNote: () => new Promise((r) => (came = () => r(n7))) }, {}, input, "note");
  assert.deepEqual([v.page.title, v.page.subtitle], ["Note", "Notes"]); // the first page, before the note came
  came();
  await settle();
  assert.deepEqual([v.session.page.title, v.session.page.subtitle], ["Plan the week", "Notes"]);
  assert.equal(v.sent.some((m) => m.t === "page" && m.page.title === "Plan the week"), true, "the page is sent again with the new title");
  const main = await openView(nm, "acme.notes", notes.main, { listNotes: () => [] }, {}, undefined, "");
  assert.deepEqual([main.page.title, main.page.subtitle], ["Notes", undefined]);
  v.session.dispose();
  main.session.dispose();
});

test("a collection's filters are asked as form entries; with the required one empty no call is made and the block says what to set", async () => {
  const v = await openView(hm, "acme.hosts", hosts.main, { listHosts: ({ zone }) => ({ hosts: [{ id: "h1", name: "alpha", state: zone === "eu" ? "online" : "offline" }] }) });
  const c = only(v.page.body[0], "collection");
  assert.deepEqual(c.filters?.entries.map((e) => [e.name, e.label, e.required, e.spec.k]), [["zone", "Zone", true, "input"], ["state", "State", false, "choice"]]);
  assert.deepEqual([c.entries.length, c.empty, v.calls.log.length], [0, "Set Zone to list.", 0]);
  await v.session.receive({ t: "filter", id: c.id, values: { zone: "eu", state: undefined } });
  assert.deepEqual(v.calls.log, [{ method: "listHosts", input: { zone: "eu" } }]);
  const got = only((await v.blocks())[c.id], "collection");
  assert.deepEqual([got.entries.map((e) => e.title), got.filters?.entries[0].initial], [["alpha"], "eu"]);
  await v.session.receive({ t: "filter", id: c.id, values: { zone: "eu", state: "offline" } });
  assert.deepEqual(v.calls.log.at(-1), { method: "listHosts", input: { zone: "eu", state: "offline" } });
  await v.session.receive({ t: "filter", id: c.id, values: { zone: "" } });
  assert.equal(v.calls.log.length, 2, "emptied: no call");
  assert.equal(only((await v.blocks())[c.id], "collection").entries.length, 0);
  v.session.dispose();
});

test("a collection with its required filter empty is asked for in a quick input, and the values stay for the session", async () => {
  const calls = fakeCalls(hm, { listHosts: ({ zone }: { zone: string }) => ({ hosts: [{ id: "h1", name: "alpha", state: "online" }, ...(zone === "eu" ? [] : [])] }) });
  const [c] = plan(hm, hm.facets["acme.hosts"], hosts.main.body) as CollectionNode[];
  const item = { hub: "https://hub.example", facet: "acme.hosts", filters: {} };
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

test("the project dialog advances, submits once and selects its new project in the split view", async () => {
  const { projectsDoc, projectViews, projectsStore } = await import("../projects");
  const f = "acme.projects";
  const store = projectsStore();
  const v = await openView(modelOf(projectsDoc()), f, projectViews[f].overview, {
    ...store.calls,
    watchActivity: async function* () { yield* (store.calls.watchActivity({}) as { lines: unknown[] }).lines; },
  });
  try {
    await v.session.receive({ t: "run", id: v.page.actions[0].id });
    const dialog = () => only(v.session.page.overlays[0].block, "form");
    const id = dialog().id;
    const submit = () => v.session.receive({ t: "submit", id, entered: { name: "Dahlia" } });
    assert.equal(dialog().step, 0);
    await submit();
    assert.equal(dialog().step, 1);
    assert.equal(store.projects.length, 3);
    await submit();
    await settle();
    assert.equal(v.session.page.overlays.length, 0);
    assert.equal(store.projects.length, 4);
    const split = only(v.session.page.body.at(-1), "split");
    const projects = only(split.panes[0].body[1], "collection");
    assert.deepEqual(projects.entries.filter((e) => e.chosen).map((e) => e.title), ["Dahlia"]);
    assert.equal(v.calls.log.filter((c) => c.method === "createProject").length, 1);
    assert.match(JSON.stringify(split.panes[1]), /finished Sketch the beds/);
  } finally {
    v.session.dispose();
  }
});

test("closing the result of a streaming command stops the call before the editor closes", async () => {
  let signal: AbortSignal | undefined;
  const view = { actions: [{ action: { call: { method: 2, set: [{ to: [0], from: { value: { text: "p_1" } } }] } } }], body: [] };
  const v = await openView(pm, "acme.parcels", view, { watchParcel: (_, s) => feed(signal = s).items });
  try {
    await v.session.receive({ t: "run", id: v.page.actions[0].id });
    assert.ok(signal && !signal.aborted);
    await v.session.receive({ t: "close", id: v.session.page.overlays[0].id });
    assert.ok(signal.aborted);
  } finally {
    v.session.dispose();
  }
});
