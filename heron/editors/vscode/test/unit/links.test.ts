// Locations, links, places and the windows of places (src/hub/links.ts, places.ts, windows.ts): the text a link
// carries, what Go to… lists and matches, and the workspace file a place opens as, with no VS Code.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { formatLocation, linkOf, LocationError, parseLocation, readLink, type Location } from "../../src/hub/links";
import { readModel } from "../../src/hub/hub";
import { itemOf } from "../../src/hub/items";
import { facetPlaces, findPlaces, locationOfView, remember, type Place } from "../../src/hub/places";
import { folderUri, inferWindow, projectMode, readWindow, workspaceOf } from "../../src/hub/windows";
import { filesDoc } from "../fileshub";

const manifest = JSON.parse(readFileSync(join(__dirname, "../../package.json"), "utf8"));

test("a location is written as its text says, and read back", () => {
  const history: Location = { places: [{ facet: "acme.notes", node: "notes", key: "n_7" }, { facet: "acme.notes", node: "history" }] };
  assert.equal(formatLocation(history), "/acme.notes:notes@%22n_7%22/acme.notes:history", "the example of the specification");
  assert.deepEqual(parseLocation("/acme.notes:notes@%22n_7%22/acme.notes:history"), history);

  const full: Location = {
    places: [{ facet: "node-a/acme.docs", node: "main" }, { facet: "acme.docs", node: "docs", key: { id: 1, tags: ["a", "b"] } }],
    view: { facet: "acme.docs", name: "edit", input: { path: "/a b/(c)!.md" } },
    state: { tab: "diff", "n:1": 3, off: null },
  };
  const text = formatLocation(full);
  assert.equal(text, "/node-a%2Facme.docs:main/acme.docs:docs@%7B%22id%22%3A1%2C%22tags%22%3A%5B%22a%22%2C%22b%22%5D%7D?view=acme.docs:edit&input=%7B%22path%22%3A%22%2Fa%20b%2F%28c%29%21.md%22%7D&state.tab=%22diff%22&state.n%3A1=3&state.off=null");
  assert.deepEqual(parseLocation(text), full);
  assert.doesNotMatch(text.replace(/[:/?&=@]/g, ""), /[^A-Za-z0-9._~%-]/, "everything but the unreserved characters is percent-encoded");
  assert.deepEqual(parseLocation(""), { places: [] });
  assert.deepEqual(parseLocation("?view=acme.notes:list"), { places: [], view: { facet: "acme.notes", name: "list" } });
  assert.equal(formatLocation(parseLocation("?view=acme.notes:list")), "?view=acme.notes:list");
});

test("a text that is no location is told what is wrong with it", () => {
  const bad = (text: string, why: RegExp) => assert.throws(() => parseLocation(text), (e) => e instanceof LocationError && why.test(e.message), text);
  bad("acme.notes:main", /starts with/);
  bad("/acme.notes", /facet's name/);
  bad("/:main", /facet's name/);
  bad("/acme.notes:main@%7B", /isn't JSON/);
  bad("/acme.notes:main@%E0%A4%A", /percent-encoded/);
  bad("/acme.notes:main?input=1", /goes with a `view`/);
  bad("/acme.notes:main?view=nothing", /facet's name/);
  bad("/acme.notes:main?other=1", /no part of a location/);
  bad("/acme.notes:main?state.x=nope", /isn't JSON/);
});

test("a link carries the hub and the location, which VS Code reads decoded: the location is the rest of the query", () => {
  const at = formatLocation({ places: [{ facet: "acme.docs", node: "main" }], view: { facet: "acme.docs", name: "edit", input: { path: "/a&b=c" } }, state: { q: "x y" } });
  const link = linkOf("https://hub.example.com/team", at);
  assert.match(link, /^vscode:\/\/aiviarium\.heron\/open\?hub=https%3A%2F%2Fhub\.example\.com%2Fteam&at=%2Facme\.docs%3Amain%3Fview%3D/);
  const query = new URL(link).search.slice(1);
  assert.deepEqual(readLink(decodeURIComponent(query)), { hub: "https://hub.example.com/team", at });
  assert.deepEqual(parseLocation(readLink(decodeURIComponent(query))!.at).view?.input, { path: "/a&b=c" }, "an & of the location is not the link's");
  assert.equal(readLink("at=/x&hub=y"), undefined);
});

test("the facets of a hub's model are places, each its main view, and the files facets have their top folder as a root", () => {
  const m = readModel(filesDoc("acme.docs", "Project files"));
  assert.deepEqual(facetPlaces("https://hub.example", m), [], "an unlisted facet is no place");
  const doc = filesDoc("acme.docs", "Project files");
  (doc.tags[0] as Record<string, unknown>)["x-sparrow-unlisted"] = false;
  assert.deepEqual(facetPlaces("https://hub.example", readModel(doc)), [
    { hub: "https://hub.example", at: "/acme.docs:main", title: "Project files", facetTitle: "Project files", keywords: ["acme.docs"], roots: [{ facet: "acme.docs", path: "/", label: "Project files" }] },
  ]);
});

test("the location of a view that is open is its facet's main place and the view where it isn't the main one", () => {
  assert.equal(formatLocation(locationOfView({ facet: "acme.notes", view: "", input: { value: 1 } })), "/acme.notes:main");
  assert.equal(formatLocation(locationOfView({ facet: "acme.notes", view: "history", input: { value: { id: 1 } } })), "/acme.notes:main?view=acme.notes:history&input=%7B%22id%22%3A1%7D");
});

test("Go to… ranks the places by what is typed, in the order they are given where nothing is, and puts the places opened lately first", () => {
  const hub = "https://hub.example";
  const p = (title: string, at: string, more: Partial<Place> = {}): Place => ({ hub, at, title, ...more });
  const places = [
    p("Handbook", "/acme.docs:main", { facetTitle: "Project files", keywords: ["wiki", "acme.docs"] }),
    p("Alpha", "/acme.projects:projects@%22p_alpha%22", { facetTitle: "Projects", parents: ["Projects"] }),
    p("Board", "/acme.projects:projects@%22p_alpha%22/acme.projects:board", { facetTitle: "Projects", parents: ["Projects", "Alpha"] }),
  ];
  const titles = (ps: Place[]) => ps.map((x) => x.title);
  assert.deepEqual(titles(findPlaces(places, "").rest), ["Handbook", "Alpha", "Board"], "in the order of the navigation");
  for (const typed of ["hand", "HANDBOOK", "wiki", "project files", "acme.docs"]) assert.deepEqual(titles(findPlaces(places, typed).rest).slice(0, 1), ["Handbook"], typed);
  assert.deepEqual(titles(findPlaces(places, "projects").rest), ["Alpha", "Board", "Handbook"], "by the title of the facet");
  assert.deepEqual(titles(findPlaces(places, "bo").rest), ["Board", "Handbook"], "the title that starts with it first, then the letters that follow in order");
  assert.deepEqual(findPlaces(places, "xyz").rest, []);
  const recent = [{ hub, at: places[2].at }, { hub, at: "/gone:main" }, { hub, at: places[0].at }];
  const found = findPlaces(places, "", recent);
  assert.deepEqual([titles(found.recent), titles(found.rest)], [["Board", "Handbook"], ["Alpha"]], "the recent ones that are still places, in the order they were opened");
  assert.deepEqual(findPlaces(places, "board", recent), { recent: [], rest: [places[2]] }, "what is typed ranks them all");
});

test("the places opened lately are remembered once each, the latest first, and only a few", () => {
  let recent = remember([], "https://a.example", "/x:main");
  recent = remember(recent, "https://b.example", "/x:main");
  recent = remember(recent, "https://a.example", "/x:main");
  assert.deepEqual(recent, [{ hub: "https://a.example", at: "/x:main" }, { hub: "https://b.example", at: "/x:main" }]);
  for (let i = 0; i < 12; i++) recent = remember(recent, "https://a.example", `/y:p${i}`);
  assert.deepEqual([recent.length, recent[0].at, recent.at(-1)?.at], [8, "/y:p11", "/y:p4"]);
});

test("a place's window is a workspace file with a folder for each root, named by its label, and the context the window reads back", () => {
  const place = {
    hub: "https://hub.example.com/team", at: "/acme.projects:main/acme.projects:projects@%22p_1%22", title: "Project: Alpha/Beta", facetTitle: "Projects",
    roots: [{ facet: "acme.projects.files", path: "/src", label: "Source" }, { facet: "node-a/acme.docs", path: "/docs/user guide" }, { facet: "acme.assets", path: "/" }],
  };
  const w = workspaceOf(place);
  assert.match(w.path, /^[0-9a-f]{8}\/Project Alpha Beta\.code-workspace$/, "the window shows the title");
  assert.deepEqual(JSON.parse(w.content), {
    folders: [
      { name: "Source", uri: "sparrow://hub.example.com/acme.projects.files/src" },
      { name: "user guide", uri: "sparrow://hub.example.com/node-a/acme.docs/docs/user%20guide" },
      { name: "Projects", uri: "sparrow://hub.example.com/acme.assets" },
    ],
    settings: { "sparrow.window": { hub: "https://hub.example.com/team", at: place.at, title: place.title } },
  });
  assert.deepEqual(workspaceOf(place), w, "the same place is the same file");
  assert.notEqual(workspaceOf({ ...place, roots: place.roots.slice(1) }).path.split("/")[0], w.path.split("/")[0]);
  assert.deepEqual(JSON.parse(workspaceOf({ ...place, roots: [] }).content).folders, [], "a workspace of nodes has no folders of files, and its window shows its places");
  assert.equal(workspaceOf({ ...place, roots: undefined }).path, workspaceOf({ ...place, roots: [] }).path);
  assert.throws(() => workspaceOf({ ...place, hub: "nonsense" }), /no hub's address/);
  assert.equal(folderUri("127.0.0.1:9000", "acme.docs", "/a/b#c"), "sparrow://127.0.0.1:9000/acme.docs/a/b%23c");
});

test("only empty windows and project windows can take a project's folders by default", () => {
  const place = { hub: "https://hub.example.com", at: "/garden:sites@1", title: "Apple", projectId: "a".repeat(64) };
  const folder = { scheme: "sparrow", authority: "hub.example.com" };
  const local = { scheme: "file", authority: "" };
  assert.equal(projectMode(undefined, [], false), "empty");
  assert.equal(projectMode(undefined, [], true), "local");
  assert.equal(projectMode(undefined, [local], false), "local");
  assert.equal(projectMode(place, [folder], true), "project");
  assert.equal(projectMode(place, [folder, local], true), "local");
  assert.equal(projectMode(place, [{ ...folder, authority: "other.example.com" }], true), "local");
  assert.equal(projectMode(inferWindow([folder], [place.hub]), [folder], false), "local");
  const w = workspaceOf(place);
  assert.deepEqual(readWindow(JSON.parse(w.content).settings["sparrow.window"]), place);
  assert.notEqual(w.path, workspaceOf({ ...place, projectId: "b".repeat(64) }).path);
});

test("a window knows its hub and place from its workspace file, and its hub from folders of its files", () => {
  assert.deepEqual(readWindow({ hub: "https://hub.example.com/", at: "/acme.docs:main", title: "Docs" }), { hub: "https://hub.example.com", at: "/acme.docs:main", title: "Docs" });
  assert.deepEqual(readWindow({ hub: "https://hub.example.com", at: "" }), { hub: "https://hub.example.com", at: "" });
  for (const v of [undefined, null, {}, { hub: "ftp://x", at: "" }, { hub: "https://hub.example.com" }, { hub: "https://hub.example.com/sparrow/ws", at: "" }, "text"]) assert.equal(readWindow(v), undefined, JSON.stringify(v));
  const hubs = ["https://other.example", "http://127.0.0.1:9000"];
  assert.deepEqual(inferWindow([{ scheme: "sparrow", authority: "127.0.0.1:9000" }, { scheme: "sparrow", authority: "127.0.0.1:9000" }], hubs), { hub: "http://127.0.0.1:9000", at: "" });
  assert.equal(inferWindow([{ scheme: "sparrow", authority: "127.0.0.1:9000" }, { scheme: "file", authority: "" }], hubs), undefined, "a window of other folders too has no one hub");
  assert.equal(inferWindow([{ scheme: "sparrow", authority: "nobody.example" }], hubs), undefined);
  assert.equal(inferWindow([], hubs), undefined);
});

test("the manifest starts the extension for a sparrow: folder and a link, and offers the files and links where the items say", () => {
  assert.ok(manifest.activationEvents.includes("onFileSystem:sparrow") && manifest.activationEvents.includes("onUri"));
  const setting = manifest.contributes.configuration.flatMap((c: any) => Object.entries(c.properties)).find(([k]: [string]) => k === "sparrow.window");
  assert.deepEqual([setting?.[1].type, setting?.[1].scope], ["object", "window"], "a window's workspace file may hold it");
  const menu: { command: string; when: string }[] = manifest.contributes.menus["view/item/context"];
  const asks = (flags: string) => menu.filter((m) => /viewItem =~ \/(.*)\//.test(m.when) && new RegExp(m.when.match(/viewItem =~ \/(.*)\//)![1]).test(flags)).map((m) => m.command);
  const facet = (iface?: string) => itemOf({ kind: "facet", hub: "https://hub.example", facet: { name: "acme.docs", title: "Docs", own: false, iface, code: [], methods: {}, types: {} } }).contextValue;
  assert.deepEqual(asks(facet()), ["sparrow.copyLink"]);
  assert.deepEqual(asks(facet("sparrow.files")), ["sparrow.copyLink", "sparrow.openFilesInNewWindow", "sparrow.addFacetFiles"]);
  assert.deepEqual(asks("collection query add").filter((c) => /copyLink|Files/.test(c)), [], "a collection has no link or files of its own yet");
});
