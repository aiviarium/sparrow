// Views across facets, and bytes, as messages (sparrow.views 2.3): a failing
// call stays in its element, a reference opens the other facet's view, an
// entry of a key asks the facet that keeps the keys once a person turns to it,
// a download is saved, and the tree lists the facets of one interface together.
import { test } from "node:test";
import assert from "node:assert/strict";
import { planView, words, type ViewJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import { entryFields } from "../../src/hub/blocks";
import { Hubs } from "../../src/hub/hub";
import { itemOf } from "../../src/hub/items";
import { Outline } from "../../src/hub/outline";
import { fromWebview, type Block, type Page, type ToWebview } from "../../src/hub/protocol";
import { Session } from "../../src/hub/session";
import { fakeHub, withViews } from "../fakehub";
import { fakeCalls, fakeHost, modelOf, settle, type Answer } from "../harness";

const ref = (f: string, n: string) => ({ $ref: `#/components/schemas/${f}.${n}` });
const struct = (type: number, props: Record<string, unknown>, required: string[]) => ({
  type: "object", additionalProperties: false, properties: props, required, "x-sparrow-type": type, "x-sparrow-tags": Object.fromEntries(Object.keys(props).map((k, i) => [k, i])),
});
const op = (facet: string, name: string, id: number, input: unknown, output: unknown, more: Record<string, unknown> = {}) => ({
  [`/sparrow/call/${facet}/${name}`]: {
    post: {
      operationId: `${facet}/${name}`, summary: words(name), tags: [facet], "x-sparrow-method": id,
      requestBody: { content: { "application/json": { schema: input } } }, responses: { 200: { content: output } }, ...more,
    },
  },
});
const json = (schema: unknown) => ({ "application/json": { schema } });

/** acme.machine names jobs by a key acme.jobs keeps, and shows them by its view `job`; two hosts implement acme.host. */
const doc = {
  info: { title: "Hub" },
  tags: [
    { name: "acme.machine", "x-sparrow-title": "Machine" }, { name: "acme.jobs", "x-sparrow-title": "Jobs" },
    { name: "n1/acme.host", "x-sparrow-title": "north-1", "x-sparrow-interface": "acme.host" }, { name: "n2/acme.host", "x-sparrow-title": "east-2", "x-sparrow-interface": "acme.host" },
  ],
  components: {
    schemas: {
      "acme.machine.JobId": { type: "string", "x-sparrow-type": 64, "x-sparrow-ref": { facet: "acme.jobs", view: "job" } },
      "acme.machine.Service": struct(65, { name: { type: "string", "x-sparrow-role": "title" }, lastJob: ref("acme.machine", "JobId") }, ["name", "lastJob"]),
      "acme.machine.Grant": struct(66, { job: ref("acme.machine", "JobId") }, ["job"]),
      "acme.machine.Member": { type: "string", "x-sparrow-type": 67, "x-sparrow-ref": [{ facet: "acme.jobs", view: "job", prefix: "j_" }, { facet: "acme.nowhere", view: "x" }] },
      "acme.machine.Crew": struct(68, { name: { type: "string" }, members: { type: "array", items: ref("acme.machine", "Member") } }, ["name", "members"]),
      "acme.machine.Stats": struct(70, Object.fromEntries([["disk", "By"], ["load", "1"], ["uptime", "ms"]].map(([k, unit]) => [k, { anyOf: [{ type: "number" }, { type: "null" }], "x-sparrow-unit": unit }])), []),
      "acme.machine.Backup": struct(69, { name: { type: "string" }, data: { type: "string", contentEncoding: "base64" } }, ["name", "data"]),
      "acme.jobs.JobId": { type: "string", "x-sparrow-type": 64 },
      "acme.jobs.Job": struct(65, { id: { ...ref("acme.jobs", "JobId"), "x-sparrow-role": "id" }, name: { type: "string", "x-sparrow-role": "title" } }, ["id", "name"]),
      "acme.jobs.Jobs": struct(66, { jobs: { type: "array", items: ref("acme.jobs", "Job") } }, []),
    },
  },
  paths: {
    ...op("acme.machine", "getService", 0, { type: "null" }, json(ref("acme.machine", "Service")), { "x-sparrow-idempotent": true }),
    ...op("acme.machine", "getDocker", 1, { type: "null" }, json(ref("acme.machine", "Service")), { "x-sparrow-idempotent": true }),
    ...op("acme.machine", "grant", 2, ref("acme.machine", "Grant"), undefined),
    ...op("acme.machine", "exportLogs", 3, { type: "null" }, { "text/csv": {} }),
    ...op("acme.machine", "getStats", 6, { type: "null" }, json(ref("acme.machine", "Stats")), { "x-sparrow-idempotent": true }),
    ...op("acme.machine", "setCrew", 4, ref("acme.machine", "Crew"), undefined),
    ...op("acme.machine", "backup", 5, { type: "null" }, { "application/zip": {} }, { "x-sparrow-download": "data", "x-sparrow-output": ref("acme.machine", "Backup") }),
    ...op("acme.jobs", "listJobs", 0, { type: "null" }, json(ref("acme.jobs", "Jobs")), { "x-sparrow-idempotent": true }),
  },
};
const m = modelOf(doc);
const jobsMain: ViewJson = { body: [{ collection: { call: { method: 0 }, path: [0], open: { view: "job", input: { type: 64, set: [{ to: [], from: { item: [0] } }] } } } }] };

async function open(view: ViewJson, answers: Record<string, Answer>) {
  const calls = fakeCalls(m, answers);
  const { host, seen } = fakeHost();
  const sent: ToWebview[] = [];
  const mains: string[] = [];
  const session = new Session(
    { hub: "https://hub.example", facet: "acme.machine", host, delay: 0, main: async (f) => (mains.push(f), f === "acme.jobs" ? jobsMain : undefined) },
    (x) => sent.push(x), "Machine",
  );
  session.show(calls, planView(m, m.facets["acme.machine"], view));
  await settle();
  await session.receive({ t: "ready" });
  const page = (sent.shift() as { t: "page"; page: Page }).page;
  return { session, calls, seen, sent, page, mains };
}

test("a call that fails is a problem in its element's place, and the elements beside it are drawn and called as before", async () => {
  const v = await open({ body: [{ show: { call: { method: 1 } } }, { show: { call: { method: 0 } } }] }, { getService: () => ({ name: "web", lastJob: "j_1" }) });
  const [bad, good] = v.page.body as Extract<Block, { t: "show" }>[];
  assert.deepEqual([bad.status.state, bad.status.error?.code], ["error", "not_found"]);
  assert.deepEqual([good.status.state, good.items.length], ["done", 1]);
  assert.deepEqual(v.calls.log.map((c) => c.method).sort(), ["getDocker", "getService"]);
  v.session.dispose();
});

test("a reference is drawn as a way to the facet that keeps the thing, which opens its view there with the key", async () => {
  const v = await open({ body: [{ show: { call: { method: 0 } } }] }, { getService: () => ({ name: "web", lastJob: "j_1" }) });
  const tree = (v.page.body[0] as Extract<Block, { t: "show" }>).items[0].tree!;
  assert.deepEqual(tree.k === "fields" && tree.f[1], ["Last job", { k: "ref", v: "j_1", to: { facet: "acme.jobs", view: "job", input: { value: "j_1" } } }]);
  const goto = fromWebview({ t: "goto", facet: "acme.jobs", view: "job", input: { value: "j_1" } })!;
  await v.session.receive(goto);
  assert.deepEqual(v.seen.opened, [{ hub: "https://hub.example", facet: "acme.jobs", view: "job", input: { value: "j_1" } }]);
  assert.equal(fromWebview({ t: "goto", facet: 3, view: "job" }), undefined);
  v.session.dispose();
});

test("an entry of a key asks for the things of the facet that keeps them only once a person turns to it", async () => {
  const v = await open({ body: [{ form: { call: { method: 2 } } }] }, { listJobs: () => ({ jobs: [{ id: "j_1", name: "Backup" }] }) });
  const form = v.page.body[0] as Extract<Block, { t: "form" }>;
  assert.deepEqual(form.entries.map((e) => [e.name, e.spec.k === "input" && e.spec.lookup]), [["job", "job"]]);
  assert.deepEqual([v.calls.log, v.mains], [[], []], "nothing is read before");
  await v.session.receive(fromWebview({ t: "lookup", id: form.id, entry: "job", text: "" })!);
  assert.deepEqual(v.mains, ["acme.jobs"]);
  assert.deepEqual(v.calls.log, [{ method: "listJobs", input: undefined }]);
  assert.deepEqual(v.sent.filter((x) => x.t === "options"), [{ t: "options", id: form.id, entry: "job", options: [{ title: "Backup", value: "j_1" }], search: false }]);
  v.session.dispose();
});

test("an entry of a key inside a list asks with the steps to it, and is offered the things whose keys start with the prefix of their facet", async () => {
  const v = await open({ body: [{ form: { call: { method: 4 } } }] }, { listJobs: () => ({ jobs: [{ id: "j_1", name: "Backup" }, { id: "x_2", name: "Other" }] }) });
  const form = v.page.body[0] as Extract<Block, { t: "form" }>;
  const members = form.entries.find((e) => e.name === "members")!.spec;
  assert.deepEqual(members, { k: "list", item: { k: "input", control: "text", lookup: "members/*" }, max: undefined });
  await v.session.receive(fromWebview({ t: "lookup", id: form.id, entry: "members/*", text: "" })!);
  assert.deepEqual(v.sent.filter((x) => x.t === "options"), [{ t: "options", id: form.id, entry: "members/*", options: [{ title: "Backup", value: "j_1" }], search: false }]);
  // Options a view gives a list are chosen several at a time.
  assert.deepEqual(entryFields(m, { entries: [{ ...(planView(m, m.facets["acme.machine"], { body: [{ form: { call: { method: 4 } } }] }).body[0] as any).entries[1] }], f: m.facets["acme.machine"] }, {}, { members: [{ title: "Backup", value: "j_1" }] })[0].spec,
    { k: "choice", options: [{ title: "Backup", value: "j_1" }], many: true });
  v.session.dispose();
});

test("a number is drawn with its unit, an optional field's too", async () => {
  const v = await open({ body: [{ show: { call: { method: 6 } } }] }, { getStats: () => ({ disk: 99304964096, load: 0.25, uptime: 98754310 }) });
  const tree = (v.page.body[0] as Extract<Block, { t: "show" }>).items[0].tree!;
  assert.deepEqual(tree.k === "fields" && tree.f.map(([k, x]) => [k, x.k === "text" && x.v]), [["Disk", "99.3 GB"], ["Load", "25%"], ["Uptime", "1.1 d"]]);
  v.session.dispose();
});

test("a download whose result is a struct saves its file and shows the rest of the result", async () => {
  const v = await open({ body: [{ action: { call: { method: 5 } } }] }, { backup: () => ({ type: "application/zip", bytes: Uint8Array.of(1), rest: { name: "nightly" } }) });
  const action = v.page.body[0] as Extract<Block, { t: "action" }>;
  await v.session.receive({ t: "submit", id: action.id, entered: {} });
  await settle();
  assert.deepEqual(v.seen.saved, ["Backup.zip"]);
  const last = v.sent.filter((x) => x.t === "block").at(-1) as { block: Extract<Block, { t: "action" }> };
  assert.equal(last.block.out?.kind, "result");
  assert.match(JSON.stringify(last.block.out), /nightly/);
  v.session.dispose();
});

test("a download is saved under the method's title and the extension of its media type", async () => {
  const v = await open({ body: [{ action: { call: { method: 3 } } }] }, { exportLogs: () => ({ type: "text/csv", bytes: new TextEncoder().encode("a,b\n") }) });
  const action = v.page.body[0] as Extract<Block, { t: "action" }>;
  await v.session.receive({ t: "submit", id: action.id, entered: {} });
  await settle();
  assert.deepEqual(v.seen.saved, ["Export logs.csv"]);
  const last = v.sent.filter((x) => x.t === "block").at(-1) as { block: Extract<Block, { t: "action" }> };
  assert.deepEqual(last.block.out, { kind: "done", text: "Saved Export logs.csv." });
  v.session.dispose();
});

test("the tree lists the facets of one interface under it, each by its title, and leaves the hub's views facet out", async () => {
  const hub = await fakeHub({ openapi: withViews(doc) });
  try {
    const secrets = { get: async () => undefined, store: async () => undefined, delete: async () => undefined };
    const outline = new Outline(new Hubs(secrets), () => undefined);
    const [h] = await outline.roots([hub.url]);
    const top = await outline.children(h);
    assert.deepEqual(top.map((n) => [n.kind, itemOf(n).label]), [["iface", "acme.host"], ["facet", "Jobs"], ["facet", "Machine"]]);
    assert.deepEqual((await outline.children(top[0])).map((n) => itemOf(n).label), ["east-2", "north-1"]);
    outline.dispose();
  } finally {
    await hub.close();
  }
});

test("the tree names a group by the title its facets share, with their number beside it, and leaves out a facet a client works through", async () => {
  const tags = [
    { name: "n1/acme.host", "x-sparrow-title": "Host", "x-sparrow-interface": "acme.host" }, { name: "n2/acme.host", "x-sparrow-title": "Host", "x-sparrow-interface": "acme.host" },
    { name: "n3/acme.host", "x-sparrow-title": "n3/acme.host", "x-sparrow-interface": "acme.host" }, { name: "acme.pipe", "x-sparrow-title": "acme.pipe", "x-sparrow-unlisted": true },
    { name: "acme.jobs", "x-sparrow-title": "Jobs" },
  ];
  const hub = await fakeHub({ openapi: withViews({ ...doc, tags }) });
  try {
    const secrets = { get: async () => undefined, store: async () => undefined, delete: async () => undefined };
    const outline = new Outline(new Hubs(secrets), () => undefined);
    const [h] = await outline.roots([hub.url]);
    const top = await outline.children(h);
    assert.deepEqual(top.map((n) => [itemOf(n).label, itemOf(n).description]), [["Host", "3"], ["Jobs", undefined]]);
    outline.dispose();
  } finally {
    await hub.close();
  }
});
