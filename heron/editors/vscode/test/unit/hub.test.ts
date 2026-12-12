// The hub client's parts that need no VS Code, against a hub and its
// identity provider that the test runs: the hubs setting, signing in and
// out, tokens renewed, calls over the HTTP bridge, the tree's items and the
// page of a view.
import { test } from "node:test";
import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { discover, HubLogin, pickIssuer, signIn, type Login } from "../../src/hub/auth";
import { Hub, readModel } from "../../src/hub/hub";
import type { ViewJson } from "../../../../../go/cmd/sparrow/shell/view.js";
import { hubUrl, readHubs, withHub, withoutHub } from "../../src/hub/hubs";
import { codicon, iconTable } from "../../src/hub/icons";
import { byTitle, facetId, itemOf } from "../../src/hub/items";
import { viewPage, viewPolicy } from "../../src/hub/page";
import { Problem, Transport } from "../../src/hub/transport";
import { fakeHub, withViews } from "../fakehub";
import { notes } from "../harness";
import { projectsDoc, projectsNavigation } from "../projects";
import { nativeNavigation } from "../../navigation-manifest.mjs";

const root = join(__dirname, "../..");
const manifest = JSON.parse(readFileSync(join(root, "package.json"), "utf8"));
const parcels = JSON.parse(readFileSync(join(root, "../../../go/cmd/sparrow/shell/test/parcels.openapi.json"), "utf8"));

const secrets = () => {
  const m = new Map<string, string>();
  return { get: async (k: string) => m.get(k), store: async (k: string, v: string) => void m.set(k, v), delete: async (k: string) => void m.delete(k), m };
};

test("the hubs setting: web addresses, each once, as sparrow login names them", () => {
  assert.equal(hubUrl(" https://hub.example.com/ "), "https://hub.example.com");
  assert.equal(hubUrl("http://127.0.0.1:8080/base//"), "http://127.0.0.1:8080/base");
  for (const bad of ["", "hub.example.com", "ftp://hub.example.com", "https://hub.example.com/sparrow/ws"]) assert.equal(hubUrl(bad), undefined, bad);
  assert.deepEqual(readHubs(["https://a.example", 7, "nope", "https://a.example/", "https://b.example"]), ["https://a.example", "https://b.example"]);
  assert.deepEqual(readHubs(undefined), []);
  assert.deepEqual(withHub(["https://a.example"], "https://a.example"), ["https://a.example"]);
  assert.deepEqual(withoutHub(withHub([], "https://a.example"), "https://a.example"), []);
});

test("the manifest: project tools, live places, hub commands and settings on desktop", () => {
  assert.equal(manifest.name, "heron");
  assert.equal(manifest.displayName, "Sparrow and Heron");
  const { activitybar } = manifest.contributes.viewsContainers;
  assert.deepEqual(activitybar.map((c: any) => c.id), ["sparrow", "sparrow-places", "sparrow-hubs"]);
  assert.deepEqual(activitybar.map((c: any) => c.icon), ["projects", "resources", "hubs"].map((id) => `images/${id}.svg`));
  const views = manifest.contributes.views;
  assert.deepEqual(views.sparrow.map((v: any) => v.id), ["sparrow.projects"]);
  assert.equal(views["sparrow-hubs"][0].id, "sparrow.hubs");
  const indicator = manifest.contributes.menus["statusBar/remoteIndicator"];
  assert.equal(indicator[0].command, "sparrow.switchProject");
  assert.match(indicator[0].group, /^virtualfs_\d\d_sparrow_/);
  assert.equal(manifest.contributes.resourceLabelFormatters.find((f: any) => f.scheme === "sparrow").formatting.workspaceSuffix, "Sparrow");
  const projectActions = manifest.contributes.menus["view/title"].filter((m: any) => m.when === "view == sparrow.projects && sparrow.projectActive");
  assert.deepEqual(projectActions.map((m: any) => m.command), ["sparrow.project.pin", "sparrow.project.workspace"]);
  assert.deepEqual(views["sparrow-places"], [{ id: "sparrow.places", name: "Places", when: "!isWeb && sparrow.hasPlaces" }]);
  for (const v of [...views.sparrow, ...views["sparrow-places"]]) assert.match(v.when, /!isWeb/);
  const hubs = manifest.contributes.configuration.flatMap((c: any) => Object.entries(c.properties)).find(([k]: [string]) => k === "sparrow.hubs");
  assert.deepEqual(hubs?.[1].items, { type: "string" });
  const approve = manifest.contributes.configuration.flatMap((c: any) => Object.entries(c.properties)).find(([k]: [string]) => k === "sparrow.code.approve");
  assert.deepEqual([approve?.[1].enum, approve?.[1].default, approve?.[1].scope], [["ask", "always", "never"], "ask", "application"], "code runs after a question, unless the person chose otherwise for every hub");
  const sparrow = manifest.contributes.commands.filter((c: any) => c.category === "Sparrow").map((c: any) => c.title);
  assert.deepEqual(sparrow, ["Add Hub…", "Remove Hub", "Sign In", "Sign Out", "Show Job Output", "Refresh", "Go to…", "Copy Link", "Open Link…", "Open Files in New Window", "Open as Workspace", "Switch Workspace…", "Add Facet Files to Workspace", "Open View", "Open", "Open in New Tab", "Primary Action", "Destructive Action", "Actions…", "Add", "Show More", "Load More", "Facet Commands…", "View Actions…", "Switch Project…", "Toggle Project Pin", "Open as Workspace", "Actions…"]);
  const palette = Object.fromEntries(manifest.contributes.menus.commandPalette.map((m: any) => [m.command, m.when]));
  for (const c of manifest.contributes.commands.filter((c: any) => c.category === "Sparrow")) assert.ok(palette[c.command], `${c.command} is hidden on the web or everywhere`);
});

test("packaging gives unknown groups separate views, with the same project sections the live client sees", () => {
  const nav = projectsNavigation();
  for (const n of nav.nodes) if (n.facet === "acme.builds") {
    n.group = "Work";
    delete n.destination;
  }
  nav.nodes.push({ facet: "acme.projects", id: "about", kind: "page", group: "Work", title: "About work", purpose: "browse", open: { view: "overview" } });
  const copy = structuredClone(manifest);
  const { bindings, icons } = nativeNavigation(copy, projectsDoc(), nav, "acme.builds:pipeline");
  const { panel, activitybar } = copy.contributes.viewsContainers;
  assert.equal(panel.length, 1);
  assert.equal(panel[0].title, "Work");
  assert.match(icons.get(panel[0].icon), /<svg/);
  const views = copy.contributes.views[panel[0].id];
  assert.equal(views.length, 3);
  assert.ok(views.some((v: any) => v.name === "About work"));
  assert.equal(new Set(bindings.map((b) => b.id)).size, bindings.length);
  for (const v of views) {
    assert.ok(bindings.some((b) => b.scoped === (v.name !== "About work") && b.container === panel[0].id && b.id === v.id));
    assert.equal(v.when, "!isWeb && " + v.id);
    assert.ok(copy.contributes.commands.some((c: any) => c.command === v.id + ".open"));
  }
  assert.ok(activitybar.some((a: any) => a.title === "Newsletters"));
  assert.doesNotMatch(JSON.stringify(copy), /acme\.builds|field\.bulletins|project-builds/);
});

test("icons: each Lucide name maps to a codicon the font has, and the rest to symbol-misc", () => {
  const css = readFileSync(join(root, "../../../node_modules/@vscode/codicons/dist/codicon.css"), "utf8");
  const has = (n: string) => new RegExp(`\\.codicon-${n}::?before`).test(css);
  for (const [lucide, name] of Object.entries(iconTable)) assert.ok(has(name), `${lucide} is ${name}, which the codicon font lacks`);
  assert.ok(has("symbol-misc"));
  assert.equal(codicon("package"), "package");
  assert.equal(codicon("trash-2"), "trash");
  assert.equal(codicon("no-such-icon"), "symbol-misc");
  assert.equal(codicon(undefined), "symbol-misc");
});

test("the tree: a hub, and its facets by title with version, icon and tooltip, from the hub's OpenAPI document", () => {
  const m = readModel(parcels);
  m.facets["acme.parcels"].icon = "package";
  m.facets["acme.parcels"].description = "Parcels and their labels.";
  const other = { name: "acme.admin", title: "Admin", version: "2.1.0", icon: "unheard-of", own: false, code: [], methods: {}, types: {} };
  const [b, a] = byTitle([other, ...Object.values(m.facets)]);
  assert.equal(b.name, "acme.parcels", "acme.parcels comes before Admin");
  assert.deepEqual(itemOf({ kind: "facet", hub: "https://hub.example", facet: b }), {
    id: facetId("https://hub.example", "acme.parcels"), label: "acme.parcels", description: "v1.0.0",
    tooltip: "**acme.parcels** `acme.parcels`\n\nParcels and their labels.", icon: "package", collapsible: "none", contextValue: "facet",
    command: { command: "sparrow.openView", title: "Open", arguments: ["https://hub.example", "acme.parcels"] },
  });
  const i = itemOf({ kind: "facet", hub: "https://hub.example", facet: a });
  assert.equal(i.icon, "symbol-misc");
  assert.equal(i.description, "v2.1.0");
  assert.deepEqual([itemOf({ kind: "hub", url: "https://hub.example", state: "anonymous" }).contextValue, itemOf({ kind: "hub", url: "https://hub.example", state: "signed in" }).contextValue], ["hub.signedOut", "hub.signedIn"]);
});

test("the webview: nothing by default, its style and script only by its own nonce, no network", () => {
  const csp = viewPolicy("abc", "vscode-resource:", "http://127.0.0.1:4321");
  assert.match(csp, /^default-src 'none';/);
  assert.match(csp, /style-src 'nonce-abc'(;|$)/);
  assert.match(csp, /script-src 'nonce-abc'(;|$)/);
  assert.match(csp, /img-src vscode-resource: data: blob:(;|$)/);
  assert.match(csp, /font-src vscode-resource:(;|$)/);
  assert.match(csp, /frame-src http:\/\/127\.0\.0\.1:4321$/, "frames only from where the extension serves the code it kept");
  assert.doesNotMatch(csp.replace(/; frame-src .*$/, ""), /unsafe-inline|unsafe-eval|https?:|connect-src|\*/);
  const css = '@font-face { src: url("./codicon.ttf?x") format("truetype"); } .a { color: red } </style><script>x()</script>';
  const page = viewPage("abc", { cspSource: "vscode-resource:", script: "vscode-resource:/main.js", font: "vscode-resource:/codicon.ttf", frames: "http://127.0.0.1:4321", css }, 'The "<b>" view');
  assert.match(page, /url\("vscode-resource:\/codicon\.ttf"\)/, "the font by the webview's address");
  assert.equal(page.match(/<\/style>/g)?.length, 1, "the stylesheet can't close its element");
  assert.equal(page.match(/<script nonce=/g)?.length, 1, "one script");
  assert.match(page, /<script nonce="abc" src="vscode-resource:\/main\.js"><\/script>/);
  assert.match(page, /<title>The &quot;&lt;b&gt;&quot; view<\/title>/);
});

test("signing in: the hub's discovery, PKCE with S256 and a loopback redirect, tokens kept in secret storage, never in the open", async () => {
  const hub = await fakeHub({ openapi: parcels, oidc: true });
  try {
    const store = secrets();
    const h = new Hub(hub.url, store);
    assert.equal(pickIssuer(await discover(fetch, hub.url), "other"), undefined);
    await assert.rejects(h.model(), (e: unknown) => e instanceof Problem && e.problem.code === "unauthenticated", "the hub wants a sign-in");
    // The person's browser follows the issuer's redirect back to the extension's loopback address.
    const visit = async (url: string) => void (await fetch(url));
    await h.signIn(visit);
    const [a] = hub.idp.authorize;
    assert.equal(a.get("response_type"), "code");
    assert.equal(a.get("client_id"), "sparrow-vscode");
    assert.equal(a.get("code_challenge_method"), "S256");
    assert.match(a.get("redirect_uri") ?? "", /^http:\/\/127\.0\.0\.1:\d+\/callback$/);
    assert.equal(a.get("scope"), "openid offline_access");
    const [t] = hub.idp.token;
    assert.equal(t.get("grant_type"), "authorization_code");
    assert.equal(t.get("redirect_uri"), a.get("redirect_uri"));
    assert.ok(t.get("code_verifier"), "the verifier goes to the token endpoint alone");
    assert.ok(![...a.values()].includes(t.get("code_verifier")!), "and never to the sign-in page");
    const kept = JSON.parse(store.m.get("sparrow.login:" + hub.url)!) as Login;
    assert.equal(kept.access, hub.access);
    assert.equal(Object.keys(await h.model().then((m) => m.facets)).join(), "acme.parcels", "calls carry the token");
    assert.equal(hub.requests.at(-1)?.headers.authorization, "Bearer " + hub.access);
    // An old command must not be sent on the next login.
    const model = await h.model();
    const old = h.callsOf(model);
    const method = Object.values(model.facets["acme.parcels"].methods)[0];
    const account = await h.login.partition();
    // Signing out revokes the refresh token and forgets both.
    await h.signOut();
    assert.notEqual(await h.login.partition(), account);
    const count = hub.requests.length;
    await assert.rejects(old.call(method, {}, new AbortController().signal), { name: "AbortError" });
    assert.equal(hub.requests.length, count);
    assert.deepEqual(hub.idp.revoke.map((f) => [f.get("token"), f.get("token_type_hint")]), [[kept.refresh, "refresh_token"]]);
    assert.equal(store.m.size, 0);
    await assert.rejects(h.model(), (e: unknown) => e instanceof Problem && e.problem.code === "unauthenticated");
  } finally {
    await hub.close();
  }
});

test("a call of any shape connects the person's Sparrow session with the login's token, and signing out lets it go", async () => {
  const hub = await fakeHub({ openapi: parcels, oidc: true });
  try {
    const h = new Hub(hub.url, secrets());
    await h.signIn(async (url) => void (await fetch(url)));
    const model = await h.model();
    const me = Object.values(model.facets["acme.parcels"].methods)[0];
    const gone = new AbortController();
    const call = h.callsOf(model).stream!("acme.parcels", me.name, {}, { item() {}, data() {}, end() {} }, gone.signal);
    // The fake hub has no Web Profile: the session never comes up, and the call is given up once the person ends it.
    const connect = await hub.seen("/sparrow/connect");
    gone.abort();
    await assert.rejects(Promise.resolve(call), /gave up waiting for the hub/);
    assert.deepEqual([connect.method, connect.headers.authorization], ["POST", "Bearer " + hub.access]);
    await h.signOut();
  } finally {
    await hub.close();
  }
});

test("signing in fails with the issuer's refusal, a wrong state, a cancel and a timeout, and keeps nothing", async () => {
  const hub = await fakeHub({ openapi: parcels, oidc: true });
  try {
    const issuer = pickIssuer(await discover(fetch, hub.url))!;
    const redirect = (u: string) => new URL(u).searchParams.get("redirect_uri")!;
    await assert.rejects(signIn(fetch, issuer, async (u) => void (await fetch(`${redirect(u)}?error=access_denied&error_description=no+thanks`))), /refused the sign-in: no thanks/);
    await assert.rejects(signIn(fetch, issuer, async (u) => void (await fetch(`${redirect(u)}?code=x&state=forged`))), /wrong state/);
    const abort = new AbortController();
    await assert.rejects(signIn(fetch, issuer, async () => abort.abort(), abort.signal), /cancelled/);
    await assert.rejects(signIn(fetch, issuer, async () => undefined, undefined, 20), /in time/);
    assert.equal(hub.idp.token.length, 0);
  } finally {
    await hub.close();
  }
});

test("tokens: renewed with the refresh token before they run out, once for a burst of calls, and ended where the provider refuses for good", async () => {
  const hub = await fakeHub({ openapi: parcels, oidc: true, expiresIn: 90 }); // under the two minutes a token must have left
  try {
    const store = secrets();
    const h = new Hub(hub.url, store);
    await h.signIn(async (u) => void (await fetch(u)));
    const first = hub.access;
    const login = new HubLogin(hub.url, store, fetch);
    const tokens = await Promise.all([login.token(), login.token(), login.token()]);
    assert.deepEqual(new Set(tokens).size, 1, "one renewal serves them all");
    assert.notEqual(tokens[0], first);
    assert.equal(hub.idp.token.filter((f) => f.get("grant_type") === "refresh_token").length, 1);
    assert.equal(hub.idp.token.at(-1)?.get("refresh_token"), `refresh-${first.split("-")[1]}`);
    assert.equal(tokens[0], hub.access, "the hub takes the new token");
    hub.refuseRefresh = true;
    assert.equal(await login.token(), undefined, "90 s tokens are always due, and the refresh is refused");
    assert.equal(store.m.size, 0, "a login the provider ended is forgotten");
  } finally {
    await hub.close();
  }
});

test("a hub that refuses a token the clock still calls good gets one renewed token, and one retry", async () => {
  const hub = await fakeHub({ openapi: parcels, oidc: true });
  try {
    const store = secrets();
    const h = new Hub(hub.url, store);
    await h.signIn(async (u) => void (await fetch(u)));
    await h.login.keep({ ...JSON.parse(store.m.get("sparrow.login:" + hub.url)!), access: "revoked-elsewhere" });
    const m = await h.model();
    assert.ok(m.facets["acme.parcels"]);
    const calls = hub.requests.filter((r) => r.path === "/sparrow/openapi.json").map((r) => r.headers.authorization);
    assert.deepEqual(calls, ["Bearer revoked-elsewhere", "Bearer " + hub.access]);
  } finally {
    await hub.close();
  }
});

test("a view whose stream the hub ends once its token runs out opens again with a renewed one, once per renewal", async () => {
  const ended = { error: { status: 401, code: "unauthenticated", detail: "the login session has ended" } };
  let opens = 0;
  const hub = await fakeHub({
    openapi: withViews(notes.doc), oidc: true,
    call: (r) => (r.path.endsWith("/sparrow.views/open") ? { lines: ++opens < 3 ? [{ view: notes.main }, ended] : [ended] } : undefined),
  });
  try {
    const h = new Hub(hub.url, secrets());
    await h.signIn(async (u) => void (await fetch(u)));
    let views = 0;
    await assert.rejects(async () => {
      for await (const _ of h.views("acme.notes", "", undefined, new AbortController().signal)) views++;
    }, (e: unknown) => e instanceof Problem && e.problem.code === "unauthenticated");
    assert.deepEqual([views, opens], [1, 3], "opened again after an item, not after a refusal with none between, and the view it opened with again is drawn once");
    const auth = hub.requests.filter((r) => r.path.endsWith("/sparrow.views/open")).map((r) => r.headers.authorization);
    assert.equal(new Set(auth).size, 3, "each time with a renewed token");
  } finally {
    await hub.close();
  }
});

/** The views the hub's `open` stream gives as each open of it is scripted, with the requests it saw. */
async function reopened(opens: ((n: number) => { lines: unknown[]; drop?: boolean })) {
  let n = 0;
  const hub = await fakeHub({ openapi: withViews(notes.doc), call: (r) => (r.path.endsWith("/sparrow.views/open") ? opens(++n) : undefined) });
  return { hub, opened: () => n };
}

const retitled = { ...notes.main, title: "Notes, changed" } as ViewJson;

test("a view stream the hub ends as going_away or unavailable, or that breaks off, opens again and its reader sees the views alone, the one it had not twice", async () => {
  const away = { error: { status: 503, code: "unavailable", detail: "session closed: idle" } };
  const { hub, opened } = await reopened((n) => (n === 1 ? { lines: [{ view: notes.main }, away] } : n === 2 ? { lines: [{ view: notes.main }], drop: true } : n === 3 ? { lines: [{ view: notes.main }, { error: { status: 503, code: "going_away", detail: "the hub is stopping" } }] } : { lines: [{ view: retitled }] }));
  try {
    const h = new Hub(hub.url, secrets(), fetch, [0, 0, 0]);
    const seen: ViewJson[] = [];
    for await (const s of h.views("acme.notes", "", undefined, new AbortController().signal)) seen.push(s.view);
    assert.deepEqual(seen.map((v) => v.title), [notes.main.title, "Notes, changed"]);
    assert.equal(opened(), 4);
    assert.ok(hub.requests.filter((r) => r.path === "/sparrow/openapi.json").length >= 2, "the schema is read again where the stream is open again, as it is for every new view");
  } finally {
    await hub.close();
  }
});

test("a view stream the hub keeps ending is given up on after the waits, with the hub's error", async () => {
  const { hub, opened } = await reopened(() => ({ lines: [{ error: { status: 503, code: "unavailable", detail: "session closed: idle" } }] }));
  try {
    const h = new Hub(hub.url, secrets(), fetch, [0, 0]);
    await assert.rejects(async () => {
      for await (const _ of h.views("acme.notes", "", undefined, new AbortController().signal));
    }, (e: unknown) => e instanceof Problem && e.problem.code === "unavailable");
    assert.equal(opened(), 3, "one try, and one after each wait");
  } finally {
    await hub.close();
  }
});

test("the stream of a call a view keeps running opens again, and that of an action does not", async () => {
  let watches = 0;
  const hub = await fakeHub({
    openapi: parcels,
    call: (r) => (r.path.endsWith("/watchParcel") ? { lines: ++watches === 1 ? [{ id: "p_1042", status: "LABELLED" }, { error: { status: 503, code: "unavailable", detail: "session closed: idle" } }] : [{ id: "p_1042", status: "INTRANSIT" }] } : undefined),
  });
  try {
    const h = new Hub(hub.url, secrets(), fetch, [0]);
    const calls = h.callsOf(readModel(await h.transport.openapi()));
    const watch = Object.values(calls.model.facets["acme.parcels"].methods).find((x) => x.name === "watchParcel")!;
    const items = async (reopen: boolean) => {
      const got: unknown[] = [];
      for await (const x of (await calls.call(watch, { id: "p_1042" }, new AbortController().signal, reopen)) as AsyncIterable<unknown>) got.push(x);
      return got;
    };
    await assert.rejects(items(false), (e: unknown) => e instanceof Problem && e.problem.code === "unavailable");
    assert.equal(watches, 1, "a person's call is made once");
    assert.deepEqual(await items(true), [{ id: "p_1042", status: "INTRANSIT" }]);
    assert.equal(watches, 2);
  } finally {
    await hub.close();
  }
});

test("calls over the bridge: the method's route with its input as JSON, a result, a stream as it arrives, and a problem with its code", async () => {
  const hub = await fakeHub({
    openapi: parcels,
    call: (r) => {
      if (r.path.endsWith("/getParcel")) return JSON.parse(r.body).id === "p_1042" ? { id: "p_1042", status: "INTRANSIT" } : undefined;
      if (r.path.endsWith("/watchParcel")) return { lines: [{ id: "p_1042", status: "LABELLED" }, { id: "p_1042", status: "INTRANSIT" }, { error: { status: 500, code: "internal", detail: "the watch broke" } }] };
      return undefined;
    },
  });
  try {
    const h = new Hub(hub.url, secrets());
    const m = readModel(await h.transport.openapi());
    const method = (name: string) => Object.values(m.facets["acme.parcels"].methods).find((x) => x.name === name)!;
    const get = method("getParcel");
    assert.deepEqual(await h.transport.call(m, get, { id: "p_1042" }), { id: "p_1042", status: "INTRANSIT" });
    const got = hub.requests.at(-1)!;
    assert.deepEqual([got.method, got.path, got.headers["content-type"], got.headers.authorization], ["POST", get.path, "application/json", undefined]);
    assert.deepEqual(JSON.parse(got.body), { id: "p_1042" });
    await assert.rejects(h.transport.call(m, get, { id: "p_0000" }), (e: unknown) => e instanceof Problem && e.problem.code === "not_found" && e.message === "no such call");
    const seen: unknown[] = [];
    const watch = (await h.transport.call(m, method("watchParcel"), { id: "p_1042" })) as AsyncIterable<unknown>;
    await assert.rejects(async () => { for await (const x of watch) seen.push(x); }, (e: unknown) => e instanceof Problem && e.problem.code === "internal");
    assert.deepEqual(seen, [{ id: "p_1042", status: "LABELLED" }, { id: "p_1042", status: "INTRANSIT" }], "each item before the error");
    const abort = new AbortController();
    abort.abort();
    await assert.rejects(new Transport(hub.url, h.login).call(m, get, { id: "p_1042" }, abort.signal), { name: "AbortError" });
  } finally {
    await hub.close();
  }
});
