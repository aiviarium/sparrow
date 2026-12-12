import assert from "node:assert/strict";
import { test } from "node:test";
import { nodeHere, rootsOf } from "../../src/hub/navigator";
import { catalog, Destination, destinations, projectId } from "../../src/hub/projects";
import { editorTitle } from "../../src/hub/target";
import { child, treeOf } from "../navtree";
import { fakeHub } from "../fakehub";
import { pagedProjectsHub, projectsAnswer, projectsDoc, projectsHub, projectsNavigation, projectsStore, projectViews } from "../projects";
import { fakeCalls, fakeHost, modelOf, settle } from "../harness";
import { Session } from "../../src/hub/session";
import { Problem } from "../../src/hub/transport";

test("home editors distinguish areas even when the view keeps its initial title", () => {
  assert.equal(editorTitle("East", "Overview"), "East · Overview");
  assert.equal(editorTitle("West", "West"), "West");
  assert.equal(editorTitle(undefined, "Overview"), "Overview");
});

test("an entry keeps its name when the view supplies a generic page title", () => {
  const calls = fakeCalls(modelOf(projectsDoc()), {});
  const s = new Session({
    hub: "https://news.example", facet: "field.bulletins", host: fakeHost().host, delay: 0, itemTitle: "Orchards",
  }, () => {}, "Orchards");
  try {
    s.update({ calls, view: { title: "Subscription", body: [] } });
    assert.equal(s.page.title, "Orchards");
  } finally { s.dispose(); }
});

test("a workspace scopes the sidebar, passes its key to other facets and opens folders from its whole entry", async (t) => {
  const hub = await projectsHub();
  const tree = treeOf([hub.url]);
  t.after(async () => { tree.dispose(); await hub.close(); });
  const [server] = await tree.roots();
  const projects = await child(tree, server, "Projects");
  assert.deepEqual(await tree.labels(projects), ["Alpha", "Beacon", "Cedar"]);
  const alpha = await child(tree, projects, "Alpha");
  assert.equal(alpha.kind, "place");
  if (alpha.kind !== "place") return;
  assert.match(tree.item(alpha).contextValue ?? "", /workspace/);
  const nav = tree.navs.of(hub.url);
  const s = await nav.snapshot();
  const at = '/acme.projects:projects@%22p_alpha%22';
  await nav.open(alpha.here, undefined, "keep");
  assert.equal(tree.opened.pop()?.opens, "keep");
  const scoped = await tree.roots({ hub: hub.url, at, title: "Alpha" });
  assert.deepEqual(scoped.map((n) => tree.item(n).label), ["Board", "Newsletters", "Operate", "Settings"]);
  await nav.openAt(at + "/acme.builds:pipeline");
  assert.equal(tree.opened[0].facet, "acme.builds");
  assert.equal(tree.opened[0].input?.value, "p_alpha");
  await nav.openAt(at + "?state.mode=%22history%22");
  assert.deepEqual(tree.opened[1].state, { mode: "history" });
  await nav.openAt("/acme.projects:main");
  assert.equal(tree.opened[2].view, "");
  assert.equal(tree.opened[2].facet, "acme.projects");
  const h = alpha.here;
  const node = { ...h.node, files: [{ path: { item: [1] } }, { path: { item: [999] } }] };
  const entry = h.thing!;
  const thing = { ...entry, thing: { ...entry.thing, value: { id: "p_alpha", name: "/alpha" } } };
  assert.deepEqual(rootsOf(s.m, { ...h, node, thing }), [{ facet: "acme.projects", path: "/alpha" }]);
  assert.equal(rootsOf(s.m, { ...h, node, thing: undefined }), undefined);
});

test("hub resources expose an area and a paged collection without a project, with no row for an empty list", async (t) => {
  const store = projectsStore();
  const nav = projectsNavigation();
  const builds = nav.nodes.find((n: { id: string }) => n.id === "project-builds");
  delete builds.for;
  builds.group = "Operations";
  builds.collection.call.set = [{ to: [0], from: { value: { text: "p_alpha" } } }];
  builds.collection.empty = "Start a build to see it here.";
  nav.nodes.push({ facet: "acme.projects", id: "area", kind: "area", title: "Teams", purpose: "browse", group: "Operations", open: { view: "overview" } });
  const a = await fakeHub({ openapi: projectsDoc(), call: projectsAnswer(store, () => nav) });
  const b = await projectsHub();
  const tree = treeOf([a.url, b.url]);
  t.after(async () => { tree.dispose(); await a.close(); await b.close(); });
  const first = await tree.navs.of(a.url).snapshot();
  const scope = { hub: a.url, nav: tree.navs.of(a.url), snapshot: first };
  const places = destinations(scope).filter((s) => s.label === "Operations").flatMap((s) => s.places);
  assert.deepEqual(places.map((h) => h.node.title), ["Builds", "Teams"]);
  await scope.nav.open(places[1]);
  assert.equal(tree.opened[0].view, "overview");
  const list = new Destination(scope, places[0], () => {});
  t.after(() => list.dispose());
  await list.start();
  await settle();
  const feed = list.binding!.feed!;
  await feed.load();
  assert.deepEqual(feed.entries.map((e) => e.title), ["main", "feature/beds"]);
  assert.ok(feed.next);
  await feed.more();
  assert.equal(feed.entries.length, 3);
  store.builds.length = 0;
  await feed.load();
  assert.deepEqual(feed.entries, []);
  assert.ok(!destinations({ hub: b.url, nav: tree.navs.of(b.url), snapshot: await tree.navs.of(b.url).snapshot() }).some((s) => s.label === "Operations"));
});

test("the project key separates hubs, accounts, kinds and wire values", () => {
  const id = (url = "a", account = "one", kind = "p", key: unknown = 1) => projectId(url, account, "demo", kind, key);
  assert.equal(new Set([id(), id("b"), id("a", "two"), id("a", "one", "q"), id("a", "one", "p", "1")]).size, 5);
});

test("a publisher's nested collection keeps the project key through an ordinary parent page", async (t) => {
  const definition = projectsNavigation();
  const builds = definition.nodes.find((n: { id: string }) => n.id === "project-builds");
  delete builds.for;
  builds.in = { facet: "acme.projects", node: "board" };
  const hub = await fakeHub({ openapi: projectsDoc(), call: projectsAnswer(projectsStore(), () => definition) });
  const tree = treeOf([hub.url]);
  const nav = tree.navs.of(hub.url);
  const release = nav.attach();
  t.after(async () => { release(); tree.dispose(); await hub.close(); });
  const [alpha] = (await catalog(nav)).choices;
  const root = destinations(alpha, alpha).flatMap((s) => s.places);
  assert.ok(!root.some((p) => p.node.id === builds.id));
  const board = root.find((p) => p.node.id === "board")!;
  const { m, nav: index } = alpha.snapshot;
  const nested = nodeHere(m, board, index.byKey.get("acme.builds:project-builds")!);
  const d = new Destination(alpha, nested, () => {});
  t.after(() => d.dispose());
  await d.start();
  assert.deepEqual(d.binding?.feed?.node.input, { project: "p_alpha" });
  assert.deepEqual(d.here.steps.map((s) => s.node), ["projects", "board", "project-builds"]);
});

test("a workspace opened on a later project page restores its exact key", async (t) => {
  const hub = await pagedProjectsHub();
  const tree = treeOf([hub.url]);
  const nav = tree.navs.of(hub.url);
  const release = nav.attach();
  t.after(async () => { release(); tree.dispose(); await hub.close(); });
  const at = "/acme.builds:project-builds@%22b_12%22";
  const first = await catalog(nav);
  assert.ok(first.more.length && !first.choices.some((p) => p.at === at));
  const restored = await catalog(nav, at);
  assert.equal(restored.choices.find((p) => p.at === at)?.title, "June release");
});

test("in-place projects share the filtered pipeline page and its scoped paging, without opening editors", async (t) => {
  const hub = await projectsHub();
  const tree = treeOf([hub.url]);
  const nav = tree.navs.of(hub.url);
  const release = nav.attach();
  t.after(async () => { release(); tree.dispose(); await hub.close(); });
  const { choices } = await catalog(nav);
  const [a, b] = choices;
  assert.deepEqual(choices.map((p) => p.title), ["Alpha", "Beacon", "Cedar"]);
  const open = async (p: typeof a) => {
    const h = destinations(p, p).flatMap((s) => s.places).find((x) => x.node.id === "pipeline")!;
    const d = new Destination(p, h, () => {
      if (d.binding?.feed?.status.state === "done") ready();
    });
    let ready: () => void;
    const done = new Promise<void>((ok) => { ready = ok; });
    void d.start();
    t.after(() => d.dispose());
    await Promise.race([done, new Promise((_, no) => setTimeout(() => no(new Error("no entries")), 3000).unref())]);
    return d;
  };
  const alpha = await open(a);
  const feed = alpha.binding!.feed!;
  assert.deepEqual(feed.node.input, { project: "p_alpha" });
  assert.equal(feed.entries.length, 2);
  assert.equal(feed.entries[0].actions.length, 1);
  await feed.more();
  assert.equal(feed.entries.length, 3);
  alpha.dispose();
  const beacon = await open(b);
  assert.equal(alpha.binding, undefined);
  assert.deepEqual(beacon.binding?.feed?.entries, []);
  assert.deepEqual(tree.opened, []);
});

test("links to a newsletter retain both the project and the selected issue without marking it read", async (t) => {
  const hub = await projectsHub();
  const tree = treeOf([hub.url]);
  const nav = tree.navs.of(hub.url);
  const release = nav.attach();
  t.after(async () => { release(); tree.dispose(); await hub.close(); });
  await nav.openAt("/acme.projects:projects@%22p_alpha%22/field.bulletins:letters?state.letter=%22birds%20%26%20bees%22");
  const [to] = tree.opened;
  assert.equal(to.facet, "field.bulletins");
  assert.equal(to.view, "editions");
  assert.equal(to.input?.value, "p_alpha");
  assert.deepEqual(to.state, { letter: "birds & bees" });
  assert.ok(!hub.requests.some((r) => r.path.endsWith("/acknowledge")));
});

test("the most recent channel wins while opening, and a late issue cannot replace a new selection", async () => {
  const calls = fakeCalls(modelOf(projectsDoc()), projectsStore().calls);
  let deliver!: (x: unknown) => void;
  const waiting = new Promise((ok) => { deliver = ok; });
  const call = calls.call;
  calls.call = async (me, input, signal) => {
    const value = await call(me, input, signal);
    return me.name === "latest" && (input as { letter: string }).letter === "fruit" ? waiting : value;
  };
  const s = new Session({
    host: fakeHost().host, delay: 0, hub: "https://news.example", facet: "field.bulletins", state: { letter: "first" },
  }, () => {}, "Newsletters", { value: "p_alpha" });
  try {
    s.root.set("letter", "fruit");
    s.update({ calls, view: projectViews["field.bulletins"].editions });
    await s.receive({ t: "ready" });
    await settle();
    s.root.set("letter", "birds & bees");
    await settle();
    deliver({ number: 8, headline: "Apples", body: "Wrong channel" });
    await settle();
    assert.deepEqual(s.root.values(), { letter: "birds & bees" });
    assert.match(JSON.stringify(s.page), /Summer nests/);
    assert.doesNotMatch(JSON.stringify(s.page), /Wrong channel/);
    assert.deepEqual(calls.log, [
      { method: "subscriptions", input: { site: "p_alpha" } },
      { method: "latest", input: { letter: "fruit" } },
      { method: "latest", input: { letter: "birds & bees" } },
    ]);
  } finally {
    s.dispose();
  }
});

test("a late acknowledgement cannot mark a different newsletter read", async (t) => {
  const calls = fakeCalls(modelOf(projectsDoc()), projectsStore().calls);
  const s = new Session({
    host: fakeHost().host, delay: 0, hub: "https://news.example", facet: "field.bulletins", state: { letter: "birds & bees" },
  }, () => {}, "Newsletters", { value: "p_alpha" });
  t.after(() => s.dispose());
  s.update({ calls, view: projectViews["field.bulletins"].editions });
  await s.receive({ t: "ready" });
  await settle();
  const button = () => [...s.cmds.keys()].find((k) => k.endsWith("action#read"))!;
  const old = button();
  assert.ok(old);
  s.root.set("letter", "fruit");
  await settle();
  const now = button();
  assert.ok(now);
  await s.receive({ t: "run", id: old });
  assert.ok(!calls.log.some((x) => x.method === "acknowledge"));
  await s.receive({ t: "run", id: now });
  assert.equal(calls.log.filter((x) => x.method === "acknowledge").length, 1);
});

test("revoked reads retire their results and commands, and a withdrawn page stops all of its reads", async () => {
  const store = projectsStore();
  const answers = { ...store.calls };
  const calls = fakeCalls(modelOf(projectsDoc()), answers);
  const s = new Session({
    host: fakeHost().host, delay: 0, hub: "https://news.example", facet: "field.bulletins", state: { letter: "birds & bees" },
  }, () => {}, "Newsletters", { value: "p_alpha" });
  try {
    const served = { calls, view: projectViews["field.bulletins"].editions };
    s.update(served);
    await s.receive({ t: "ready" });
    await settle();
    const text = () => JSON.stringify(s.page);
    assert.match(text(), /Mark read/);
    const mark = [...s.cmds.keys()].find((k) => k.endsWith("action#read"))!;
    assert.ok(mark);
    answers.latest = () => { throw new Problem({ status: 503, code: "unavailable" }); };
    s.reload();
    await settle();
    assert.match(text(), /Summer nests/);
    answers.latest = () => { throw new Problem({ status: 403, code: "permission_denied" }); };
    s.reload();
    await settle();
    assert.doesNotMatch(text(), /Summer nests|Mark read/);
    assert.match(text(), /Field reports/);
    await s.run(mark);
    assert.ok(!calls.log.some((x) => x.method === "acknowledge"));
    answers.subscriptions = () => { throw new Problem({ status: 404, code: "not_found" }); };
    s.reload();
    await settle();
    assert.doesNotMatch(text(), /Field reports/);
    Object.assign(answers, store.calls);
    s.reload();
    await settle();
    assert.match(text(), /Mark read/);
    s.end("Access changed", { code: "unauthenticated", title: "Sign in", detail: "" });
    assert.equal(s.parts.size, 0);
    assert.equal(s.cmds.size, 0);
    assert.doesNotMatch(text(), /Summer nests|Mark read|Field reports/);
    s.update(served);
    await settle(15);
    assert.match(text(), /Summer nests/);
  } finally {
    s.dispose();
  }
});
