import assert from "node:assert/strict";
import { test } from "node:test";
import { rootsOf } from "../../src/hub/navigator";
import { editorTitle } from "../../src/hub/target";
import { child, treeOf } from "../navtree";
import { projectsHub } from "../projects";

test("home editors distinguish areas even when the view keeps its initial title", () => {
  assert.equal(editorTitle("East", "Overview"), "East · Overview");
  assert.equal(editorTitle("West", "West"), "West");
  assert.equal(editorTitle(undefined, "Overview"), "Overview");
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
  assert.deepEqual(scoped.map((n) => tree.item(n).label), ["Board", "Operate", "Settings"]);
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
