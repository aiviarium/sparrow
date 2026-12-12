import { test } from "node:test";
import assert from "node:assert/strict";
import type { Target } from "../../src/hub/commands";
import { ModuleCommands } from "../../src/hub/modulecommands";
import { fakeHost } from "../harness";

const left = { hub: "https://east.test", facet: "acme.notes" };
const right = { hub: "https://west.test", facet: "acme.notes" };
const record = { ...right, view: "note", input: { type: 6, value: "n_7" } };

function setup() {
  const { host, seen } = fakeHost({ pick: 1 });
  const commands = new Map<string, (arg?: unknown) => unknown>();
  const menu: boolean[] = [];
  let active: Target | undefined;
  const registry = new ModuleCommands(host, (id, run) => {
    assert.ok(!commands.has(id), "only one registration per command");
    commands.set(id, run);
    return { dispose() { commands.delete(id); } };
  }, () => active, (has) => menu.push(has));
  const calls: unknown[] = [];
  const bind = (where: typeof left) => {
    const stop = new AbortController();
    const register = registry.forModule(where, stop.signal);
    const r = register("acme.notes.read", (t) => calls.push(t), { title: "Read note", view: "note" });
    return { stop, register, r };
  };
  return { host, seen, commands, calls, registry, menu, bind, focus(t: Target) { active = t; } };
}

test("a shared command uses the selected hub and view and survives removal of the other hub", async () => {
  const { commands, calls, registry, bind, seen, menu, focus } = setup();
  const a = bind(left);
  const b = bind(right);
  const run = commands.get("acme.notes.read")!;
  await run();
  assert.deepEqual(calls, [right]);
  assert.equal(seen.picks.length, 1);
  focus({ ...record, state: { unrelated: true } });
  await registry.menu();
  await run(left);
  await run({ ...record, ...left });
  assert.deepEqual(calls, [right, record, left, { ...record, ...left }]);
  assert.equal(seen.picks.length, 1);
  b.stop.abort();
  assert.equal(commands.size, 1);
  await run();
  await run(record);
  await run({ ...record, ...left, view: "different" });
  await run({ ...left, input: record.input });
  await run("bad argument");
  assert.equal(calls.length, 4, "a missing or malformed target never falls through to a different hub");
  a.r.dispose();
  assert.equal(commands.size, 0);
  assert.equal(menu.at(-1), false);
  a.stop.abort();
  assert.throws(() => b.register("gone", () => {}), /stopped/);
});

test("entry commands need a typed link to the same facet, a matching predicate and a live registration", async () => {
  const { calls, registry, bind } = setup();
  const b = bind(right);
  const opts = { title: "Print", view: "note", entry: (item: unknown) => item === "published" };
  b.register("print", (t) => calls.push(t), opts);
  b.register("broken", () => assert.fail(), { ...opts, entry: () => { throw Error("unrecognized"); } });
  const entries = (t: Target = record, item = "published") => registry.actions(right.facet, t, item);
  assert.deepEqual(entries(record, "draft"), []);
  assert.deepEqual(entries({ ...record, ...left }), []);
  assert.deepEqual(entries({ ...record, facet: "unrelated" }), []);
  assert.deepEqual(entries({ ...record, input: { value: "n_7" } }), []);
  assert.deepEqual(entries({ ...record, view: "notes" }), []);
  const [action] = entries();
  assert.equal(action.label, "Print");
  await action.run();
  b.stop.abort();
  await action.run();
  assert.deepEqual(calls, [record]);
  assert.deepEqual(entries(), []);
});

test("a pick already in progress cannot outlive the module it would run", async () => {
  const { host, bind, calls, commands } = setup();
  bind(left);
  const b = bind(right);
  host.pick = async (o) => {
    b.stop.abort();
    bind(right);
    return o.items[1];
  };
  await commands.get("acme.notes.read")!();
  assert.deepEqual(calls, []);
});
