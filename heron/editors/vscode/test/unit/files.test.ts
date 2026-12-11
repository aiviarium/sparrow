// The files of a facet that implements sparrow.files, as the client of a hub makes them (src/hub/files.ts): over a
// Sparrow session to a facet in memory, with the failures, the byte streams and the watches of one.
import { after, test } from "node:test";
import assert from "node:assert/strict";
import { Session, SparrowError, memPair } from "@aiviarium/sparrow";
import { addressOf, FilesClient, FilesError, uriPathOf, type Change } from "../../src/hub/files";
import { channelByNumbers } from "../../src/hub/hub";
import { Problem } from "../../src/hub/transport";
import { serve } from "../fileshub";

const facet = "acme.docs";
const tree = { "/readme.md": "# Readme", "/docs/plan.md": "Plan", "/docs/notes/a.txt": "a", "/empty": null };

const sessions: Session[] = [];
after(() => Promise.all(sessions.map((s) => s.close().catch(() => undefined))));

/** A session to the facet, and a client of it whose calls go over whichever session is current: a test ends one and starts another, as a hub that restarts does. */
async function setup(files = tree, waits: ConstructorParameters<typeof FilesClient>[1] = { retry: [0, 0], reopen: [0, 0], quiet: 0 }) {
  const hub = serve(facet, files);
  const now: { session?: Session } = {};
  const connect = async () => {
    const [a, b] = memPair();
    const [, client] = await Promise.all([Session.accept(b, { schema: hub.schema, handlers: hub.handlers }).then((s) => (hub.served.sessions.push(s), sessions.push(s))), Session.connect(a, {})]);
    now.session = client;
    sessions.push(client);
    return client;
  };
  await connect();
  const client = new FilesClient((f, m, input, sink, signal) => channelByNumbers(now.session!, f, 0, m, input, sink, signal), waits);
  return { ...hub, client, connect, now };
}

const text = (b: Uint8Array) => new TextDecoder().decode(b);
const bytes = (s: string) => new TextEncoder().encode(s);
const failed = (kind: string) => (e: unknown) => e instanceof FilesError && e.kind === kind;

test("stat, list and read tell what the facet keeps: types, sizes, times, and the bytes in order", async () => {
  const { client } = await setup();
  const file = await client.stat(facet, "/docs/plan.md");
  assert.equal(file.type, "file");
  assert.equal(file.size, 4);
  assert.ok(file.modified > 1e12 && file.created > 1e12 && !file.readonly && !file.link);
  assert.equal((await client.stat(facet, "/docs")).type, "directory");
  assert.deepEqual(await client.list(facet, "/"), [
    { name: "docs", type: "directory", link: false },
    { name: "empty", type: "directory", link: false },
    { name: "readme.md", type: "file", link: false },
  ]);
  assert.equal(text(await client.read(facet, "/docs/plan.md")), "Plan");
  assert.equal((await client.read(facet, "/empty").catch((e) => e.kind)), "isDirectory", "a folder is no file to read");
});

test("failures are told as a host's file system errors do: not found, exists, denied, and a folder where a file was wanted", async () => {
  const { client, served } = await setup();
  await assert.rejects(client.stat(facet, "/nope"), failed("notFound"));
  await assert.rejects(client.read(facet, "/nope"), failed("notFound"));
  await assert.rejects(client.list(facet, "/readme.md"), failed("notDirectory"));
  await assert.rejects(client.read(facet, "/docs"), failed("isDirectory"));
  await assert.rejects(client.makeDirectory(facet, "/docs"), failed("exists"));
  await assert.rejects(client.write(facet, "/docs/plan.md", bytes("x"), { create: true, overwrite: false }), failed("exists"));
  await assert.rejects(client.write(facet, "/docs/missing.md", bytes("x"), { create: false, overwrite: true }), failed("notFound"));
  await assert.rejects(client.delete(facet, "/docs", false), (e) => e instanceof FilesError && e.kind === "other" && /isn't empty/.test(e.message), "the facet's own words stay");
  await assert.rejects(client.stat(facet, "nope"), (e) => e instanceof FilesError && /is no path/.test(e.message));
  served.before = (m) => {
    throw new SparrowError(m === "stat" ? "unauthenticated" : "permission_denied", "no");
  };
  await assert.rejects(client.stat(facet, "/"), (e) => e instanceof FilesError && e.kind === "denied" && e.signIn);
  await assert.rejects(client.list(facet, "/"), (e) => e instanceof FilesError && e.kind === "denied" && !e.signIn);
});

test("a write is a byte stream: a file larger than any one message arrives whole, replaced or created as asked, and refused before its bytes are read", async () => {
  const { client, served } = await setup();
  const big = new Uint8Array(3 * (1 << 20) + 17).map((_, i) => (i * 31) % 251);
  const made = await client.write(facet, "/big.bin", big, { create: true, overwrite: false });
  assert.equal(made.size, big.length);
  assert.deepEqual(served.files.read("/big.bin"), big);
  assert.deepEqual(await client.read(facet, "/big.bin"), big, "and reads back whole");
  assert.equal((await client.write(facet, "/big.bin", bytes("short"), { create: false, overwrite: true })).size, 5);
  assert.equal((await client.write(facet, "/zero", new Uint8Array(0), { create: true, overwrite: false })).size, 0);
  assert.equal(served.files.text("/zero"), "");
  // The facet refuses before it reads: what it says is the cause, whatever the writer finds when the call is over.
  served.before = (m) => {
    if (m === "write") throw new SparrowError("permission_denied", "read only");
  };
  await assert.rejects(client.write(facet, "/big.bin", big, { create: false, overwrite: true }), (e) => e instanceof FilesError && e.kind === "denied" && /read only/.test(e.message));
  assert.equal(served.files.text("/big.bin"), "short", "a refused write leaves the file as it was");
});

test("folders, renames and deletes", async () => {
  const { client, served } = await setup();
  await client.makeDirectory(facet, "/new");
  await client.rename(facet, "/docs", "/new/docs", false);
  assert.equal(served.files.text("/new/docs/notes/a.txt"), "a", "a folder moves with what it holds");
  await assert.rejects(client.rename(facet, "/readme.md", "/new/docs/plan.md", false), failed("exists"));
  await client.rename(facet, "/readme.md", "/new/docs/plan.md", true);
  assert.equal(served.files.text("/new/docs/plan.md"), "# Readme");
  await client.delete(facet, "/new", true);
  assert.deepEqual((await client.list(facet, "/")).map((e) => e.name), ["empty"]);
});

test("a call that changes nothing is made again where the hub wasn't there; a write only where the session never sent it", async () => {
  const { client, now, served } = await setup();
  const real = now.session!;
  let down = 2;
  const flaky = new FilesClient(
    (f, m, input, sink, signal) => {
      if (down-- > 0) throw new SparrowError("unavailable", "gave up waiting for the hub", undefined, { notDispatched: m === 3 });
      return channelByNumbers(real, f, 0, m, input, sink, signal);
    },
    { retry: [0, 0], cause: 0 },
  );
  assert.equal((await flaky.stat(facet, "/readme.md")).size, 8, "a stat is made again, twice");
  down = 2;
  assert.equal((await flaky.write(facet, "/a", bytes("1"), { create: true, overwrite: false })).size, 1, "a write that was never sent is made again");
  down = 1;
  await assert.rejects(flaky.makeDirectory(facet, "/d"), failed("unavailable"), "a folder that may have been made isn't made twice");
  assert.equal(served.files.nodes.has("/d"), false);
  down = 3;
  await assert.rejects(flaky.stat(facet, "/"), failed("unavailable"), "and a call that fails three times fails");
});

const next = async (it: AsyncGenerator<Change>) => (await it.next()).value as Change;

test("a watch says what changes at a path, or below it, as it happens, and ends with its caller", async () => {
  const { client, served } = await setup();
  const stop = new AbortController();
  const flat = client.watch(facet, "/docs", false, stop.signal);
  const deep = client.watch(facet, "/docs", true, stop.signal);
  const first = [next(flat), next(deep)];
  await new Promise((r) => setTimeout(r, 0));
  while (served.files.watching < 2) await new Promise((r) => setTimeout(r, 1));
  served.files.put("/docs/notes/b.txt", "b");
  served.files.put("/docs/plan.md", "Plan 2");
  assert.deepEqual(await Promise.all(first), [{ kind: "changed", path: "/docs/plan.md" }, { kind: "created", path: "/docs/notes/b.txt" }]);
  assert.deepEqual(await next(deep), { kind: "changed", path: "/docs/plan.md" });
  stop.abort();
  assert.equal((await flat.next()).done, true);
  assert.equal((await deep.next()).done, true);
  while (served.files.watching) await new Promise((r) => setTimeout(r, 1));
});

test("a watch the hub ends where it dropped changes, or whose session drops, is opened again, and the path is said to have changed", async () => {
  const { client, served, connect } = await setup();
  const stop = new AbortController();
  const w = client.watch(facet, "/docs", true, stop.signal);
  const got: Change[] = [];
  const reading = (async () => {
    for await (const c of w) got.push(c);
  })();
  const seen = async (n: number) => {
    while (got.length < n) await new Promise((r) => setTimeout(r, 1));
  };
  while (served.files.watching < 1) await new Promise((r) => setTimeout(r, 1));
  served.files.put("/docs/a", "1");
  await seen(1);
  // The hub dropped what the watcher couldn't keep up with: watching again, and reading what changed, is the answer.
  served.exhaust();
  await seen(2);
  assert.deepEqual(got.slice(1), [{ kind: "changed", path: "/docs" }]);
  served.files.put("/docs/b", "2");
  await seen(3);
  // The session ends, as a link that drops does, and a new one comes: the watch goes on over it.
  await served.drop();
  await connect();
  await seen(4);
  assert.deepEqual(got.slice(3), [{ kind: "changed", path: "/docs" }]);
  served.files.put("/docs/c", "3");
  await seen(5);
  assert.deepEqual(got.at(-1), { kind: "created", path: "/docs/c" });
  stop.abort();
  await reading;
});

test("a watch that fails for good, as one the facet refuses, fails its reader, and is not opened again", async () => {
  const { client, served } = await setup();
  served.before = (m) => {
    if (m === "watch") throw new SparrowError("permission_denied", "not yours");
  };
  const w = client.watch(facet, "/docs", false, new AbortController().signal);
  await assert.rejects(w.next(), (e) => e instanceof Problem && e.problem.code === "permission_denied" && /not yours/.test(e.problem.detail ?? ""));
  assert.equal(served.calls.watch, 1);
});

test("an address is the facet and the path in it: the longest facet name that starts the URI's path, which VS Code reads decoded", () => {
  const facets = ["acme.docs", "node-a/acme.docs", "node-a"];
  assert.deepEqual(addressOf("/acme.docs/docs/plan.md", facets), { facet: "acme.docs", path: "/docs/plan.md" });
  assert.deepEqual(addressOf("/acme.docs", facets), { facet: "acme.docs", path: "/" });
  assert.deepEqual(addressOf("/acme.docs/", facets), { facet: "acme.docs", path: "/" }, "a trailing slash is the folder");
  assert.deepEqual(addressOf("/node-a/acme.docs/x", facets), { facet: "node-a/acme.docs", path: "/x" });
  assert.deepEqual(addressOf("/node-a/other", facets), { facet: "node-a", path: "/other" });
  assert.equal(addressOf("/", facets), undefined);
  assert.equal(addressOf("/acme.docsx/a", facets), undefined, "a name is whole");
  assert.equal(uriPathOf("node-a/acme.docs", "/x/y"), "/node-a/acme.docs/x/y");
  assert.equal(uriPathOf("acme.docs", "/"), "/acme.docs");
});

test("a session that has no such facet, or no such method, fails as unimplemented", async () => {
  const { now } = await setup();
  const sink = { item() {}, data() {}, end() {} };
  const go = new AbortController().signal;
  assert.throws(() => channelByNumbers(now.session!, "acme.none", 0, 0, {}, sink, go), (e) => e instanceof Problem && e.problem.code === "unimplemented");
  assert.throws(() => channelByNumbers(now.session!, facet, 0, 99, {}, sink, go), (e) => e instanceof Problem && e.problem.code === "unimplemented");
  assert.throws(() => channelByNumbers(now.session!, facet, 1, 0, {}, sink, go), (e) => e instanceof Problem && e.problem.code === "unimplemented");
});
