import { test } from "node:test";
import assert from "node:assert/strict";
import { plan, type CollectionNode, type Model, type Progress } from "../../../../../go/cmd/sparrow/shell/view.js";
import { CollectionFeed } from "../../src/hub/feed";
import { Session } from "../../src/hub/session";
import { Hub, readModel } from "../../src/hub/hub";
import { tailText, Watches, type ShowLog } from "../../src/hub/watches";
import { doc, path, row, work } from "../work";
import { fakeHub } from "../fakehub";
import { fakeCalls, fakeHost, feed, settle } from "../harness";

const secrets = { get: async () => undefined, store: async () => {}, delete: async () => {} };
function log(model: Model, id = "build-3"): CollectionNode {
  const [node] = plan(model, model.facets["acme.work"], work(id).body);
  assert.ok(node.t === "collection" && node.follow);
  return node;
}

function monitor() {
  const seen: string[] = [];
  const reports: Progress[] = [];
  let tail = "";
  const show: ShowLog = (_hub, facet) => {
    seen.push(facet);
    return {
      update(entries, progress) {
        tail = tailText(entries);
        if (progress) reports.push(progress);
      },
      end: () => seen.push("end"),
      dispose: () => seen.push("dispose"),
    };
  };
  return { show, seen, reports, tail: () => tail };
}

test("two editors share the same watch, resume the read once and detach without any action", { timeout: 5000 }, async () => {
  const output = monitor();
  let opens = 0;
  const server = await fakeHub({ openapi: doc, call: () => ({
    lines: ++opens === 1 ? [row(1), { done: 1, total: 2, note: "Working" }, { error: { status: 503, code: "unavailable" } }] : [row(1), row(2)],
  }) });
  try {
    const hub = new Hub(server.url, secrets, fetch, [0], output.show);
    const m = await hub.model();
    let finish!: () => void;
    const ended = new Promise<void>((done) => { finish = done; });
    const first = new CollectionFeed(hub.callsOf(m), log(m), () => {});
    const second = new CollectionFeed(hub.callsOf(m), log(m), () => { if (second.status.state === "ended") finish(); });
    await Promise.all([first.load(), second.load(), ended]);
    assert.deepEqual(server.requests.slice(1).map((r) => [r.path, JSON.parse(r.body)]), [[path, { id: "build-3" }], [path, { id: "build-3", since: 1 }]]);
    assert.deepEqual(output.seen, ["acme.work", "end"]);
    assert.deepEqual(output.reports, [{ done: 1, total: 2, note: "Working" }]);
    assert.equal(output.tail(), "step 1\nstep 2\n");
    first.stop();
    const later = new CollectionFeed(hub.callsOf(m), log(m), () => {});
    await later.load();
    assert.deepEqual(later.entries.map((e) => e.id), [1, 2]);
    assert.notEqual(later.entries[0], second.entries[0], "commands belong to each reader");
    later.stop();
    assert.deepEqual(output.seen, ["acme.work", "end"]);
    second.stop();
    assert.deepEqual(output.seen, ["acme.work", "end", "dispose"]);
    assert.equal(opens, 2);
    await hub.close();
  } finally {
    await server.close();
  }
});

test("only the last detach stops a live read, and a lost method clears every reader", async () => {
  const output = monitor();
  const watches = new Watches("https://work.example", output.show);
  const m = readModel(doc);
  const signals: AbortSignal[] = [];
  const calls = fakeCalls(m, { events: (_input, signal) => {
    signals.push(signal);
    const f = feed(signal);
    f.push(row(1));
    return f.items;
  } });
  const reader = (id?: string) => new CollectionFeed({ ...calls, watches }, log(m, id), () => {});
  const a = reader(), b = reader(), other = reader("build-8");
  await Promise.all([a.load(), b.load(), other.load()]);
  await settle();
  assert.deepEqual(signals.map((s) => s.aborted), [false, false]);
  assert.equal(a.entries[0].title, "step 1");
  a.stop();
  assert.equal(signals[0].aborted, false);
  b.stop();
  assert.equal(signals[0].aborted, true);
  watches.clear(m);
  assert.equal(other.entries.length, 1);
  watches.clear(readModel({ ...doc, paths: {} }));
  assert.equal(other.entries.length, 0);
  assert.equal(signals[1].aborted, true);
  assert.deepEqual(calls.log.map((c) => c.method), ["events", "events"]);
  assert.deepEqual(output.seen, ["acme.work", "acme.work", "dispose", "dispose"]);
  other.stop();
});

test("a refusal forgets the log without a retry and signing out forgets completed output", { timeout: 5000 }, async () => {
  const output = monitor();
  let visible = false;
  const server = await fakeHub({ openapi: doc, call: () => ({
    lines: visible ? [row(1)] : [row(1), { error: { status: 403, code: "permission_denied" } }],
  }) });
  try {
    const hub = new Hub(server.url, secrets, fetch, [0], output.show);
    const m = await hub.model();
    const read = (id: string) => new Promise<CollectionFeed>((done) => {
      const feed = new CollectionFeed(hub.callsOf(m), log(m, id), () => {
        if (["error", "ended"].includes(feed.status.state)) done(feed);
      });
      void feed.load();
    });
    const denied = await read("build-3");
    assert.equal(denied.status.error?.code, "permission_denied");
    assert.equal(denied.entries.length, 0);
    assert.deepEqual(output.seen, ["acme.work", "dispose"]);
    visible = true;
    const done = await read("build-3");
    denied.stop(); // the stale reader cannot detach the new watch
    assert.equal(done.entries.length, 1);
    await hub.signOut();
    assert.equal(done.entries.length, 0);
    assert.deepEqual(output.seen, ["acme.work", "dispose", "acme.work", "end", "dispose"]);
    assert.equal(server.requests.filter((r) => r.path === path).length, 2);
    await hub.close();
  } finally {
    await server.close();
  }
});

test("a single long line cannot overflow the Output tail", () => {
  const text = tailText([{ title: "x".repeat(90000) }, { title: "finished" }]);
  assert.equal(text.length, 65536);
  assert.ok(text.endsWith("\nfinished\n"));
});

test("progress refreshes a record once per burst without replaying a command or reopening the log", async () => {
  const m = readModel(doc);
  const methods = m.facets["acme.work"].methods;
  methods[9] = { ...methods[8], id: 9, name: "get", path: "/get", idempotent: true, input: { type: "null" }, output: { type: "string" }, outStream: false };
  methods[10] = { ...methods[9], id: 10, name: "start", path: "/start", effect: "run" };
  const events = feed<unknown>();
  const calls = fakeCalls(m, { get: () => "Running", events: () => events.items });
  const session = new Session({ hub: "https://work.example", facet: "acme.work", host: fakeHost().host, delay: 0 }, () => {}, "Work");
  const view = work("build-7");
  view.body.unshift({ show: { call: { method: 9 } } }, { action: { call: { method: 10 }, label: "Start" } });
  try {
    session.update({ calls: { ...calls, watches: new Watches(session.env.hub) }, view });
    await session.receive({ t: "ready" });
    await settle();
    const seen = () => calls.log.map((c) => c.method);
    assert.deepEqual(seen(), ["get", "events"]);
    events.push({ done: 1 });
    events.push({ done: 2 });
    events.push(row(1));
    await settle(600);
    assert.deepEqual(seen(), ["get", "events", "get"]);
    events.push({}); // A state change with neither a line nor progress.
    await settle(600);
    assert.deepEqual(seen(), ["get", "events", "get", "get"]);
    events.push({ done: 3 });
    events.end();
    await settle();
    assert.deepEqual(seen(), ["get", "events", "get", "get", "get"]);
  } finally {
    session.dispose();
  }
});
