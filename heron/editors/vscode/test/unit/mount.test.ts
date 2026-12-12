// The files of a whole hub as one file system (src/hub/mount.ts): where a URI leads, moves between facets, and the
// watches an editor keeps, over facets served in memory.
import { after, test } from "node:test";
import assert from "node:assert/strict";
import { Session, SparrowError, memPair } from "@aiviarium/sparrow";
import { Drafts } from "../../src/hub/drafts";
import { FilesError } from "../../src/hub/files";
import { channelByNumbers } from "../../src/hub/hub";
import { authorityOf, globTest, guessHub, Mount, namesAbove, UnknownHub, type Edge, type MountedHub } from "../../src/hub/mount";
import { Problem } from "../../src/hub/transport";
import { serve } from "../fileshub";

const sessions: Session[] = [];
after(() => Promise.all(sessions.map((s) => s.close().catch(() => undefined))));

/** A hub at an address whose facets are served in memory, each over a session of its own. */
async function hubAt(url: string, trees: Record<string, Record<string, string | null>>) {
  const served: Record<string, ReturnType<typeof serve>["served"]> = {};
  const live = new Map<string, Session>();
  for (const [name, tree] of Object.entries(trees)) {
    const s = serve(name, tree);
    const [a, b] = memPair();
    const [accepted, client] = await Promise.all([Session.accept(b, { schema: s.schema, handlers: s.handlers }), Session.connect(a, {})]);
    sessions.push(accepted, client);
    s.served.sessions.push(accepted);
    live.set(name, client);
    served[name] = s.served;
  }
  const asked: boolean[] = [];
  const hub: MountedHub & { facetNames: string[]; asked: boolean[]; failing?: unknown } = {
    url,
    facetNames: Object.keys(trees),
    asked,
    async facets(fresh) {
      asked.push(!!fresh);
      if (hub.failing) throw hub.failing;
      return hub.facetNames;
    },
    open: (facet, method, input, sink, signal) => channelByNumbers(live.get(facet)!, facet, 0, method, input, sink, signal),
  };
  return { hub, served };
}

const text = (b: Uint8Array) => new TextDecoder().decode(b);
const bytes = (s: string) => new TextEncoder().encode(s);
const kind = (k: string) => (e: unknown) => e instanceof FilesError && e.kind === k;
const quick = { waits: { retry: [0], reopen: [0], quiet: 0, cause: 10 }, batchMs: 5, watchWaits: [5] };

test("an authority is the host and port of a hub's address, and an address is guessed from one", () => {
  assert.equal(authorityOf("https://Hub.Example.com/team"), "hub.example.com");
  assert.equal(authorityOf("http://127.0.0.1:8080"), "127.0.0.1:8080");
  assert.equal(authorityOf("nonsense"), undefined);
  assert.equal(guessHub("127.0.0.1:8080"), "http://127.0.0.1:8080");
  assert.equal(guessHub("localhost:3000"), "http://localhost:3000");
  assert.equal(guessHub("hub.example.com"), "https://hub.example.com");
});

test("a glob tests a path as an editor's exclude lists mean it", () => {
  const t = (glob: string, path: string) => globTest(glob)(path);
  assert.ok(t("**/node_modules/**", "node_modules"), "`/**` is the folder too");
  assert.ok(t("**/node_modules/**", "a/b/node_modules/x/y.js"));
  assert.ok(!t("**/node_modules/**", "a/xnode_modules/y"));
  assert.ok(t("**/.git/objects/**", ".git/objects/ab/cd"));
  assert.ok(t("**/*.log", "a.log") && t("**/*.log", "x/y/a.log") && !t("**/*.log", "a.logs"));
  assert.ok(t("*.log", "a.log") && !t("*.log", "x/a.log"), "`*` stops at a `/`");
  assert.ok(t("src/**/*.{ts,js}", "src/a.ts") && t("src/**/*.{ts,js}", "src/a/b.js") && !t("src/**/*.{ts,js}", "src/a.css"));
  assert.ok(t("a?c", "abc") && !t("a?c", "a/c"));
  assert.ok(t("[a-c]x", "bx") && !t("[a-c]x", "dx") && t("[!a-c]x", "dx"));
  assert.ok(t("a.b+c", "a.b+c") && !t("a.b+c", "axb+c"), "what is no glob is as it is");
});

test("the folders above facets' names are only there to reach them", () => {
  const facets = ["acme.docs", "node-a/acme.docs", "node-a/other", "node-b/x/y"];
  assert.deepEqual(namesAbove("/", facets), ["acme.docs", "node-a", "node-b"]);
  assert.deepEqual(namesAbove("/node-a", facets), ["acme.docs", "other"]);
  assert.deepEqual(namesAbove("/node-b/", facets), ["x"]);
  assert.equal(namesAbove("/acme.docs", facets), undefined, "a facet is a facet, with files of its own");
  assert.equal(namesAbove("/node-c", facets), undefined);
});

test("a path leads to the facet it names, by the name the hub has it under, at the hub its authority names", async () => {
  const { hub } = await hubAt("http://127.0.0.1:9000", { "acme.docs": { "/a.txt": "A", "/dir/b.txt": "B" }, "node-a/acme.docs": { "/n.txt": "N" } });
  const other = await hubAt("https://hub.example.com/team", { "acme.docs": { "/a.txt": "other" } });
  const mount = new Mount(() => [hub, other.hub], quick);
  assert.equal(text(await mount.read("127.0.0.1:9000", "/acme.docs/a.txt")), "A");
  assert.equal(text(await mount.read("127.0.0.1:9000", "/node-a/acme.docs/n.txt")), "N", "a name with a / is a name");
  assert.equal(text(await mount.read("HUB.example.com", "/acme.docs/a.txt")), "other", "an authority is not case sensitive, and the path of the hub's address is no part of it");
  assert.deepEqual((await mount.list("127.0.0.1:9000", "/acme.docs")).map((e) => e.name), ["a.txt", "dir"]);
  assert.equal((await mount.stat("127.0.0.1:9000", "/acme.docs/dir/")).type, "directory");
  await assert.rejects(mount.read("nobody.example.com", "/acme.docs/a.txt"), (e) => e instanceof UnknownHub && e.authority === "nobody.example.com");
  await assert.rejects(mount.read("127.0.0.1:9000", "/acme.nothing/a.txt"), kind("notFound"));
});

test("a failure carries the hub it came from, and a hub that isn't asked as the person's, or isn't there, is told as it is", async () => {
  const { hub, served } = await hubAt("http://127.0.0.1:9000", { "acme.docs": { "/a.txt": "A" } });
  const mount = new Mount(() => [hub], quick);
  await assert.rejects(mount.read("127.0.0.1:9000", "/acme.docs/none"), (e) => e instanceof FilesError && e.kind === "notFound" && e.hub === "http://127.0.0.1:9000");
  served["acme.docs"].before = () => {
    throw new SparrowError("unauthenticated", "who are you");
  };
  await assert.rejects(mount.stat("127.0.0.1:9000", "/acme.docs/a.txt"), (e) => e instanceof FilesError && e.signIn && e.hub === "http://127.0.0.1:9000");
  hub.failing = new Problem({ status: 401, detail: "sign in" });
  await assert.rejects(mount.stat("127.0.0.1:9000", "/acme.docs/a.txt"), (e) => e instanceof FilesError && e.kind === "denied" && e.signIn && e.hub === "http://127.0.0.1:9000", "the hub's document wants a login");
  hub.failing = new TypeError("fetch failed");
  await assert.rejects(mount.stat("127.0.0.1:9000", "/acme.docs/a.txt"), kind("unavailable"));
  hub.failing = new Problem({ status: 503, detail: "restarting" });
  await assert.rejects(mount.stat("127.0.0.1:9000", "/acme.docs/a.txt"), kind("unavailable"));
  hub.failing = undefined;
  served["acme.docs"].before = undefined;
  hub.asked.length = 0;
  assert.equal((await mount.stat("127.0.0.1:9000", "/acme.docs/a.txt")).type, "file", "a hub that was down is asked again, and not what it said then");
  assert.deepEqual(hub.asked, [true]);
});

test("the facets are asked for again where none holds a path, once in a while", async () => {
  const { hub } = await hubAt("http://127.0.0.1:9000", { "acme.docs": {} });
  const mount = new Mount(() => [hub], quick);
  await assert.rejects(mount.stat("127.0.0.1:9000", "/acme.new/x"), kind("notFound"));
  assert.deepEqual(hub.asked, [false, true]);
  await assert.rejects(mount.stat("127.0.0.1:9000", "/acme.new/y"), kind("notFound"));
  assert.deepEqual(hub.asked, [false, true, false], "a miss a moment later doesn't ask the hub again");
});

test("the folders above the facets are listed and read only", async () => {
  const { hub } = await hubAt("http://127.0.0.1:9000", { "acme.docs": {}, "node-a/acme.docs": {} });
  const mount = new Mount(() => [hub], quick);
  assert.deepEqual(await mount.list("127.0.0.1:9000", "/"), [
    { name: "acme.docs", type: "directory", link: false },
    { name: "node-a", type: "directory", link: false },
  ]);
  assert.deepEqual((await mount.list("127.0.0.1:9000", "/node-a")).map((e) => e.name), ["acme.docs"]);
  const st = await mount.stat("127.0.0.1:9000", "/node-a");
  assert.ok(st.type === "directory" && st.readonly);
  await assert.rejects(mount.makeDirectory("127.0.0.1:9000", "/node-a"), kind("denied"));
  await assert.rejects(mount.write("127.0.0.1:9000", "/", bytes("x"), { create: true, overwrite: true }), kind("denied"));
});

test("a rename inside a facet is the facet's own, and between facets, or hubs, a copy and a delete, of a folder with what it holds", async () => {
  const a = await hubAt("http://127.0.0.1:9000", { "acme.docs": { "/a.txt": "A", "/dir/b.txt": "B", "/dir/sub/c.txt": "C", "/dir/empty": null }, "acme.other": { "/x.txt": "X" } });
  const b = await hubAt("http://127.0.0.1:9001", { "acme.docs": {} });
  const mount = new Mount(() => [a.hub, b.hub], quick);
  const [h1, h2] = ["127.0.0.1:9000", "127.0.0.1:9001"];
  await mount.rename({ authority: h1, path: "/acme.docs/a.txt" }, { authority: h1, path: "/acme.docs/dir/a.txt" }, false);
  assert.equal(a.served["acme.docs"].files.text("/dir/a.txt"), "A");
  assert.equal(a.served["acme.docs"].calls.rename, 1);

  await mount.rename({ authority: h1, path: "/acme.docs/dir" }, { authority: h1, path: "/acme.other/dir" }, false);
  const other = a.served["acme.other"].files;
  assert.deepEqual([other.text("/dir/a.txt"), other.text("/dir/b.txt"), other.text("/dir/sub/c.txt"), other.nodes.get("/dir/empty")?.type], ["A", "B", "C", "directory"]);
  assert.equal(a.served["acme.docs"].files.nodes.has("/dir"), false, "and it is gone from where it was");

  await assert.rejects(mount.rename({ authority: h1, path: "/acme.other/x.txt" }, { authority: h1, path: "/acme.other/dir/b.txt" }, false), kind("exists"));
  await mount.makeDirectory(h2, "/acme.docs/there");
  await assert.rejects(mount.rename({ authority: h1, path: "/acme.other/dir" }, { authority: h2, path: "/acme.docs/there" }, false), kind("exists"));
  assert.equal(other.nodes.has("/dir"), true, "and it stays where it was");
  await mount.rename({ authority: h1, path: "/acme.other/dir" }, { authority: h2, path: "/acme.docs/moved" }, false);
  assert.equal(b.served["acme.docs"].files.text("/moved/sub/c.txt"), "C", "to another hub");
  assert.equal(other.nodes.has("/dir"), false);
  await mount.write(h2, "/acme.docs/over.txt", bytes("old"), { create: true, overwrite: false });
  await mount.rename({ authority: h1, path: "/acme.other/x.txt" }, { authority: h2, path: "/acme.docs/over.txt" }, true);
  assert.equal(b.served["acme.docs"].files.text("/over.txt"), "X", "over what is there, where it may");
  await assert.rejects(mount.rename({ authority: h1, path: "/acme.other" }, { authority: h1, path: "/acme.docs/x" }, false), kind("denied"), "a facet's top folder is not moved");
  await assert.rejects(mount.delete(h1, "/acme.other", true), kind("denied"), "nor deleted");
});

/** The batches a watch tells, as they come. */
const batches = () => {
  const got: Edge[][] = [];
  return { got, tell: (e: Edge[]) => void got.push(e), flat: () => got.flat() };
};
const until = async (f: () => boolean) => {
  for (let i = 0; i < 400 && !f(); i++) await new Promise((r) => setTimeout(r, 5));
  assert.ok(f(), "timed out");
};

test("a watch tells the changes of a moment together, once each, with the paths of a URI, and watches of one place are one watch of the facet", async () => {
  const { hub, served } = await hubAt("http://127.0.0.1:9000", { "acme.docs": { "/docs/a": "1" }, "node-a/acme.docs": { "/x": "x" } });
  const mount = new Mount(() => [hub], quick);
  const one = batches();
  const two = batches();
  const off1 = mount.watch("127.0.0.1:9000", "/acme.docs/docs", true, [], one.tell);
  const off2 = mount.watch("127.0.0.1:9000", "/acme.docs/docs", true, [], two.tell);
  await until(() => served["acme.docs"].files.watching === 1);
  assert.equal(served["acme.docs"].calls.watch, 1);
  const files = served["acme.docs"].files;
  files.put("/docs/b", "1");
  files.put("/docs/b", "2");
  files.put("/docs/a", "2");
  files.put("/docs/a", "3");
  await until(() => one.flat().length >= 2 && two.flat().length >= 2);
  assert.deepEqual(one.got, [[{ kind: "created", authority: "127.0.0.1:9000", path: "/acme.docs/docs/b" }, { kind: "changed", authority: "127.0.0.1:9000", path: "/acme.docs/docs/a" }]], "a path made and then changed is made");
  assert.deepEqual(two.got, one.got);
  off1();
  files.put("/docs/c", "1");
  await until(() => two.flat().length === 3);
  assert.equal(one.flat().length, 2, "a watch that is ended hears no more");
  off2();
  await until(() => files.watching === 0);

  // A facet whose name has a / has it in the paths it tells.
  const nested = batches();
  const off = mount.watch("127.0.0.1:9000", "/node-a/acme.docs", false, [], nested.tell);
  await until(() => served["node-a/acme.docs"].files.watching === 1);
  served["node-a/acme.docs"].files.put("/y", "y");
  await until(() => nested.flat().length === 1);
  assert.deepEqual(nested.flat(), [{ kind: "created", authority: "127.0.0.1:9000", path: "/node-a/acme.docs/y" }]);
  off();
});

test("a watch leaves out what its excludes name, by the path in the folder it watches", async () => {
  const { hub, served } = await hubAt("http://127.0.0.1:9000", { "acme.docs": { "/p/keep": "k" } });
  const mount = new Mount(() => [hub], quick);
  const w = batches();
  const off = mount.watch("127.0.0.1:9000", "/acme.docs/p", true, ["**/node_modules/**", "**/*.tmp"], w.tell);
  await until(() => served["acme.docs"].files.watching === 1);
  const files = served["acme.docs"].files;
  files.put("/p/node_modules/x", "1");
  files.put("/p/a.tmp", "1");
  files.put("/p/deep/b.tmp", "1");
  files.put("/p/real", "1");
  await until(() => w.flat().length > 0);
  assert.deepEqual(w.flat().map((e) => e.path), ["/acme.docs/p/real"]);
  off();
});

test("a watch the hub refuses for want of a login is made when the person has signed in, and one of a hub unknown until it is added", async () => {
  const { hub, served } = await hubAt("http://127.0.0.1:9000", { "acme.docs": { "/a": "1" } });
  const hubs: MountedHub[] = [];
  const log: string[] = [];
  const mount = new Mount(() => hubs, { ...quick, log: (t) => log.push(t) });
  const w = batches();
  const off = mount.watch("127.0.0.1:9000", "/acme.docs", true, [], w.tell);
  await until(() => log.length === 1);
  assert.match(log[0], /no hub at 127\.0\.0\.1:9000/);
  hubs.push(hub);
  served["acme.docs"].before = (m) => {
    if (m === "watch") throw new SparrowError("unauthenticated", "who are you");
  };
  mount.retry(); // the hubs changed
  await until(() => log.length === 2);
  assert.match(log[1], /wants you signed in/);
  served["acme.docs"].before = undefined;
  mount.retry(); // signed in
  await until(() => served["acme.docs"].files.watching === 1);
  served["acme.docs"].files.put("/b", "1");
  await until(() => w.flat().length === 1);
  assert.equal(w.flat()[0].path, "/acme.docs/b");
  off();
  mount.dispose();
});

test("a hub that isn't there is tried again for a watch, after a wait", async () => {
  const { hub, served } = await hubAt("http://127.0.0.1:9000", { "acme.docs": {} });
  hub.failing = new TypeError("fetch failed");
  const mount = new Mount(() => [hub], quick);
  const w = batches();
  const off = mount.watch("127.0.0.1:9000", "/acme.docs", true, [], w.tell);
  await until(() => hub.asked.length >= 3);
  hub.failing = undefined;
  await until(() => served["acme.docs"].files.watching === 1);
  off();
  mount.dispose();
});

test("a draft uses the revision read, even after a comparison, and advances only on a successful save", async () => {
  const name = "acme.docs";
  const { hub, served } = await hubAt("https://example.test", { [name]: { "/note": "one" } });
  const files = served[name].files;
  files.checked = true;
  const mount = new Mount(() => [hub], quick);
  const file = { authority: "example.test", path: "/" + name + "/note" };
  const draft = new Drafts();
  const read = (dirty = false) => draft.read("a", mount, file, () => dirty);
  const save = (s: string) => draft.write("a", mount, file, bytes(s), { create: true, overwrite: true });
  assert.equal(text(await read()), "one");
  await save("two");
  await save("three");
  files.put("/note", "outside");
  assert.equal(text(await read(true)), "outside");
  await assert.rejects(save("late"), /file changed/);
  await assert.rejects(save("again"), /file changed/);
  assert.equal(files.text("/note"), "outside");
  await read();
  await save("merged");
  assert.equal(files.text("/note"), "merged");
  mount.dispose();
});

test("a rename keeps a draft's revision and a restored draft cannot blindly replace a checked file", async () => {
  const name = "acme.docs";
  const { hub, served } = await hubAt("https://example.test", { [name]: { "/old/note": "one" } });
  const files = served[name].files;
  files.checked = true;
  // The list of hubs can be built afresh for each lookup.
  const mount = new Mount(() => [{ ...hub }], quick);
  const at = (path: string) => ({ authority: "example.test", path: "/" + name + path });
  const draft = new Drafts();
  const save = () => draft.write("new/note", mount, at("/new/note"), bytes("late"), { create: true, overwrite: true }, true);
  await draft.read("old/note", mount, at("/old/note"), () => false);
  assert.equal(await mount.rename(at("/old"), at("/new"), false), "renamed");
  draft.rename("old", "new");
  files.put("/new/note", "someone else");
  await assert.rejects(save(), /file changed/);
  draft.forget("new/note");
  await assert.rejects(save(), /original revision is unknown/);
  assert.equal(files.text("/new/note"), "someone else");
  mount.dispose();
});

test("a file replaced during a read has no draft revision", async () => {
  const name = "acme.docs";
  const { hub, served } = await hubAt("https://example.test", { [name]: { "/note": "one" } });
  const files = served[name].files;
  files.checked = true;
  const mount = new Mount(() => [hub], quick);
  const file = { authority: "example.test", path: "/" + name + "/note" };
  const draft = new Drafts();
  const read = mount.read.bind(mount);
  mount.read = async (...args) => {
    const data = await read(...args);
    files.put("/note", "two");
    return data;
  };
  await assert.rejects(draft.read("a", mount, file, () => false), /changed while it was being read/);
  await assert.rejects(draft.write("a", mount, file, bytes("late"), { create: true, overwrite: true }, true), /original revision/);
  mount.dispose();
});
