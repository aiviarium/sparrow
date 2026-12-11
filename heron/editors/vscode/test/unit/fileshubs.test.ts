// The files of a facet over a real hub client (src/hub/hub.ts, mount.ts): the person's Sparrow session to a hub's
// WebSocket, its sign-in, and a hub that restarts, with the Web Profile of a facet served in memory.
import { test } from "node:test";
import assert from "node:assert/strict";
import { filesFacets, FilesError } from "../../src/hub/files";
import { Hub } from "../../src/hub/hub";
import { Mount, type Edge, type MountedHub } from "../../src/hub/mount";
import { Problem } from "../../src/hub/transport";
import { filesHub } from "../fileshub";

const secrets = () => {
  const m = new Map<string, string>();
  return { get: async (k: string) => m.get(k), store: async (k: string, v: string) => void m.set(k, v), delete: async (k: string) => void m.delete(k) };
};
const mountedAt = (h: Hub): MountedHub => ({ url: h.url, facets: async (fresh) => (fresh && h.reload(), filesFacets(await h.model())), open: (f, m, i, s, sig) => h.channel(f, 0, m, i, s, sig) });
const text = (b: Uint8Array) => new TextDecoder().decode(b);
const authority = (url: string) => new URL(url).host;

test("a hub that wants a login refuses the person's session as unauthenticated at once, and once they have signed in the files are theirs", async () => {
  const hub = await filesHub("acme.docs", { "/a.txt": "A" }, { oidc: true });
  const h = new Hub(hub.url, secrets());
  const mount = new Mount(() => [mountedAt(h)], { waits: { retry: [0], reopen: [0], quiet: 0 }, batchMs: 5 });
  try {
    await assert.rejects(mount.read(authority(hub.url), "/acme.docs/a.txt"), (e) => e instanceof FilesError && e.signIn && e.hub === hub.url, "the hub's document is refused");
    await assert.rejects(h.channel("acme.docs", 0, 2, { path: "/a.txt" }, { item() {}, data() {}, end() {} }, new AbortController().signal), (e) => e instanceof Problem && e.problem.code === "unauthenticated", "and the session too, without waiting for it");
    await h.signIn(async (u) => void (await fetch(u)));
    assert.equal(text(await mount.read(authority(hub.url), "/acme.docs/a.txt")), "A");
    await mount.write(authority(hub.url), "/acme.docs/b.txt", new TextEncoder().encode("B"), { create: true, overwrite: false });
    assert.equal(hub.served.files.text("/b.txt"), "B");
    assert.deepEqual((await mount.list(authority(hub.url), "/acme.docs")).map((e) => e.name), ["a.txt", "b.txt"]);
  } finally {
    mount.dispose();
    await h.close();
    await hub.close();
  }
});

test("the files go on across a hub that drops the session: calls wait for the next one, and a watch is opened again and says its path changed", async () => {
  const hub = await filesHub("acme.docs", { "/docs/a.txt": "A" });
  const h = new Hub(hub.url, secrets());
  const mount = new Mount(() => [mountedAt(h)], { waits: { retry: [250, 1000], reopen: [100], quiet: 0 }, batchMs: 5, watchWaits: [50] });
  const edges: Edge[] = [];
  const off = mount.watch(authority(hub.url), "/acme.docs/docs", true, [], (b) => void edges.push(...b));
  const until = async (f: () => boolean) => {
    for (let i = 0; i < 600 && !f(); i++) await new Promise((r) => setTimeout(r, 10));
    assert.ok(f(), "timed out");
  };
  try {
    assert.equal(text(await mount.read(authority(hub.url), "/acme.docs/docs/a.txt")), "A");
    await until(() => hub.served.files.watching === 1);
    hub.served.files.put("/docs/b.txt", "B");
    await until(() => edges.length === 1);
    assert.deepEqual(edges[0], { kind: "created", authority: authority(hub.url), path: "/acme.docs/docs/b.txt" });

    await hub.served.drop();
    assert.equal(text(await mount.read(authority(hub.url), "/acme.docs/docs/b.txt")), "B", "a call after the drop is made over the session that follows");
    await until(() => hub.served.files.watching === 1 && edges.length === 2);
    assert.deepEqual(edges[1], { kind: "changed", authority: authority(hub.url), path: "/acme.docs/docs" }, "the watch that was dropped says where it may have missed something");
    hub.served.files.put("/docs/c.txt", "C");
    await until(() => edges.length === 3);
    assert.equal(edges[2].path, "/acme.docs/docs/c.txt");
  } finally {
    off();
    mount.dispose();
    await h.close();
    await hub.close();
  }
});
