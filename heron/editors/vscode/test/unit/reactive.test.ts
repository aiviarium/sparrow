// Named reads, refreshes and failure writes in an open view (sparrow.views.reactive.dependencies), as messages.
import { test } from "node:test";
import assert from "node:assert/strict";
import type { ViewJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import { Problem } from "../../src/hub/transport";
import { modelOf, n7, n8, notes, openView, settle } from "../harness";

const nm = modelOf(notes.doc);
const archive = { method: 4, set: [{ to: [0], from: { value: { text: n7.id } } }] };
const count = { text: { text: "", parts: [{ value: { text: "Notes: " } }, { compute: { op: "size", args: [{ read: { name: "notes" } }] } }] } };
const lists = (log: { method: string }[]) => log.filter((c) => c.method === "listNotes").length;

test("a failed command makes its failure writes alone; one that succeeds makes its writes", async (t) => {
  let fails = true;
  const v = await openView(nm, "acme.notes", {
    state: [{ name: "said", type: 6 }],
    actions: [{ action: {
      call: archive,
      write: [{ state: "said", from: { value: { text: "archived" } } }],
      failure: [{ state: "said", from: { value: { text: "failed" } } }],
    } }], body: [],
  } as ViewJson, { archiveNote: () => { if (fails) throw new Problem({ status: 503, code: "unavailable", detail: "offline" }); return null; } });
  t.after(() => v.session.dispose());
  await v.session.run(v.page.actions[0].id);
  assert.equal(v.session.root.state?.said.value, "failed");
  assert.equal(v.seen.fails.length, 1);
  fails = false;
  await v.session.run(v.session.page.actions[0].id);
  assert.equal(v.session.root.state?.said.value, "archived");
});

test("a command that names reads makes only those again; one that names none reads the whole view again", async (t) => {
  const view = (refresh?: string[]) => ({
    reads: [{ name: "notes", call: { method: 0 } }],
    actions: [{ action: { call: archive, ...(refresh ? { refresh } : {}) } }],
    body: [count, { collection: { call: { method: 0 } } }],
  }) as ViewJson;
  for (const [refresh, again] of [[["notes"], 1], [undefined, 2]] as const) {
    const v = await openView(nm, "acme.notes", view(refresh as string[] | undefined), { listNotes: () => [n7, n8], archiveNote: () => null });
    t.after(() => v.session.dispose());
    await settle();
    const before = lists(v.calls.log);
    await v.session.run(v.session.page.actions[0].id);
    await settle();
    assert.equal(lists(v.calls.log) - before, again, `refresh ${JSON.stringify(refresh)}`);
  }
});

test("a read answering plans the view again without reading again", async (t) => {
  let notesNow = [n7];
  const v = await openView(nm, "acme.notes", { reads: [{ name: "notes", call: { method: 0 } }], body: [count] } as ViewJson, { listNotes: () => notesNow });
  t.after(() => v.session.dispose());
  await settle(20);
  const text = () => JSON.stringify(v.session.page.body[0]);
  assert.match(text(), /Notes: 1/);
  const reads = lists(v.calls.log);
  await settle(20);
  assert.equal(lists(v.calls.log), reads, "an answer doesn't refresh what answered");
  notesNow = [n7, n8];
  v.session.reload();
  await settle(20);
  assert.match(text(), /Notes: 2/);
  assert.equal(lists(v.calls.log), reads + 1);
});

test("a closed view's reads stop and don't plan it again", async () => {
  let answer!: (x: unknown) => void;
  const v = await openView(nm, "acme.notes", { reads: [{ name: "notes", call: { method: 0 } }], body: [count] } as ViewJson, {
    listNotes: () => new Promise((r) => { answer = r; }),
  });
  await settle();
  const sent = v.sent.length;
  v.session.dispose();
  answer?.([n7]);
  await settle(20);
  assert.equal(v.sent.length, sent);
});
