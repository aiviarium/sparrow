// What a person does with the files and the places of hubs from the editor itself (sparrow.heron.tools.vscode.hub_files,
// hub_go_to, hub_uri, hub_workspace_files): the questions they are asked, a link that is copied and opened, `Go to…`,
// and the window made for a place. The questions are answered by the test, and a new window isn't opened.
import * as vscode from "vscode";
import { readFileSync } from "node:fs";
import type { HeronApi } from "../../src/extension";
import { linkOf } from "../../src/hub/links";
import { fakeHub, withViews, type FakeHub } from "../fakehub";
import { filesDoc, filesHub } from "../fileshub";

function ok(cond: unknown, msg: string): asserts cond {
  if (!cond) throw new Error(msg);
}

async function until<T>(what: string, f: () => T | undefined | Promise<T | undefined>, ms = 20000): Promise<T> {
  const end = Date.now() + ms;
  for (;;) {
    const v = await f();
    if (v) return v;
    if (Date.now() > end) throw new Error(`timed out waiting for ${what}`);
    await new Promise((r) => setTimeout(r, 50));
  }
}

/** Replaces functions of VS Code's API for a step, and gives them back. */
async function stubbed<T>(stubs: [object, string, (...a: any[]) => unknown][], step: () => Promise<T>): Promise<T> {
  const was = stubs.map(([o, k]) => (o as any)[k]);
  stubs.forEach(([o, k, f]) => ((o as any)[k] = f));
  try {
    return await step();
  } finally {
    stubs.forEach(([o, k], i) => ((o as any)[k] = was[i]));
  }
}

const setHubs = (urls: string[]) => vscode.workspace.getConfiguration("sparrow").update("hubs", urls, vscode.ConfigurationTarget.Global);
const keptHubs = () => vscode.workspace.getConfiguration("sparrow").get<string[]>("hubs") ?? [];
const text = (b: Uint8Array) => new TextDecoder().decode(b);
const asCode = async (p: Thenable<unknown>) => {
  const e = (await Promise.resolve(p).then(() => undefined, (e) => e)) as vscode.FileSystemError | undefined;
  return e ? `${e.code ?? e.name}` : "none";
};

/** A quick pick the test drives: what it lists, what is typed, what is chosen. */
function pickDouble() {
  const on = { value: [] as ((v: string) => void)[], accept: [] as (() => void)[], hide: [] as (() => void)[] };
  const qp: any = {
    items: [], value: "", selectedItems: [], busy: true, title: "", placeholder: "", matchOnDescription: false, show() {}, dispose() {},
    hide: () => on.hide.forEach((f) => f()),
    onDidChangeValue: (f: (v: string) => void) => (on.value.push(f), { dispose() {} }),
    onDidAccept: (f: () => void) => (on.accept.push(f), { dispose() {} }),
    onDidHide: (f: () => void) => (on.hide.push(f), { dispose() {} }),
  };
  return {
    qp,
    labels: () => (qp.items as vscode.QuickPickItem[]).map((i) => i.label),
    type: (v: string) => ((qp.value = v), on.value.forEach((f) => f(v))),
    choose: (i: number) => ((qp.selectedItems = [qp.items[i]]), on.accept.forEach((f) => f())),
  };
}

export function placesTests(it: (name: string, f: () => Promise<void>) => void, getApi: () => HeronApi) {
  it("a window with files of a hub the person doesn't keep asks to add it, and reads them once it is added", async () => {
    const api = getApi();
    const hub = await filesHub("acme.docs", { "/a.txt": "A" });
    const authority = new URL(hub.url).host;
    const uri = vscode.Uri.from({ scheme: "sparrow", authority, path: "/acme.docs/a.txt" });
    try {
      await setHubs([]);
      const asked: unknown[][] = [];
      const typed: unknown[] = [];
      await stubbed(
        [
          [vscode.window, "showInformationMessage", async (...a: unknown[]) => (asked.push(a), "Add Hub")],
          [vscode.window, "showInputBox", async (o: vscode.InputBoxOptions) => (typed.push(o.value), o.value)],
        ],
        async () => {
          ok((await asCode(vscode.workspace.fs.stat(uri))) === "Unavailable", "the hub isn't known");
          await until("the hub to be added", () => keptHubs().includes(hub.url));
        },
      );
      ok(String(asked[0]?.[0]).includes(authority), `the question: ${asked[0]}`);
      ok(typed[0] === hub.url, `the address offered is ${typed[0]}`);
      ok(text(await vscode.workspace.fs.readFile(uri)) === "A", "read once the hub is kept");
      ok(api.hubs.navigation.window.current() === undefined, "an ordinary window belongs to no hub");
    } finally {
      await setHubs([]);
      await hub.close();
    }
  });

  it("a hub that wants a sign-in is asked for it, with a Sign In button, and its files are the person's once they have", async () => {
    const api = getApi();
    const hub = await filesHub("acme.docs", { "/a.txt": "A" }, { oidc: true });
    const uri = vscode.Uri.from({ scheme: "sparrow", authority: new URL(hub.url).host, path: "/acme.docs/a.txt" });
    try {
      await setHubs([hub.url]);
      const asked: unknown[][] = [];
      await stubbed([[vscode.window, "showErrorMessage", async (...a: unknown[]) => (asked.push(a), undefined)]], async () => {
        ok((await asCode(vscode.workspace.fs.stat(uri))) === "NoPermissions", "the hub wants a login");
        await until("the question", () => asked.length || undefined);
      });
      ok(String(asked[0][0]).includes(hub.url) && asked[0][1] === "Sign In", `the question: ${asked[0]}`);
      await api.hubs.hub(hub.url).signIn(async (u) => void (await fetch(u)));
      ok(text(await vscode.workspace.fs.readFile(uri)) === "A", "signed in");
      await api.hubs.hub(hub.url).signOut();
    } finally {
      await setHubs([]);
      await hub.close();
    }
  });

  let notes: FakeHub | undefined;
  const open = () => `/acme.notes:main`;
  it("Copy Link copies the link of a facet's place, and the link opens that place; a place of a hub the person doesn't keep is asked about first", async () => {
    const api = getApi();
    const doc = withViews(JSON.parse(readFileSync(`${__dirname}/../../../../../go/cmd/sparrow/shell/test/notes.openapi.json`, "utf8")));
    notes = await fakeHub({
      openapi: doc,
      call: (r) => (r.path.endsWith("/sparrow.views/open") ? { lines: [{ view: JSON.parse(readFileSync(`${__dirname}/../../../../../go/cmd/sparrow/shell/test/notes.main.json`, "utf8")) }] } : r.path.endsWith("/listNotes") ? [] : undefined),
    });
    await setHubs([notes.url]);
    const model = await api.hubs.hub(notes.url).model();
    const facet = model.facets["acme.notes"];
    await vscode.commands.executeCommand("sparrow.copyLink", { kind: "facet", hub: notes.url, facet });
    const link = await vscode.env.clipboard.readText();
    ok(link === linkOf(notes.url, open()), `the link is ${link}`);

    // A person who has the hub opens it in their editor.
    await vscode.commands.executeCommand("sparrow.openLink", link);
    await until("the view", () => api.hubs.views().find((v) => v.key?.facet === "acme.notes"));

    // One who doesn't is asked, naming the hub, and the place opens once they agree; a refusal leaves the hubs as they were.
    await setHubs([]);
    const asked: unknown[][] = [];
    await stubbed([[vscode.window, "showWarningMessage", async (...a: unknown[]) => (asked.push(a), undefined)]], () => Promise.resolve(vscode.commands.executeCommand("sparrow.openLink", link)));
    ok(String(asked[0]?.[0]).includes(notes.url) && (asked[0][1] as vscode.MessageOptions).modal === true && asked[0][2] === "Add Hub", `the question: ${JSON.stringify(asked)}`);
    ok(keptHubs().length === 0, "the hub isn't added without a yes");
    await stubbed([[vscode.window, "showWarningMessage", async () => "Add Hub"]], () => Promise.resolve(vscode.commands.executeCommand("sparrow.openLink", link)));
    ok(keptHubs().join() === notes.url, `the hubs: ${keptHubs()}`);
  });

  it("a link that is none is refused with what is wrong with it, and nothing is opened", async () => {
    const api = getApi();
    const seen: string[] = [];
    const before = api.hubs.views().length;
    await stubbed([[vscode.window, "showErrorMessage", async (t: string) => void seen.push(t)]], async () => {
      for (const bad of [
        "vscode://aiviarium.heron/other?hub=http%3A%2F%2Fx&at=%2Fa%3Ab",
        "vscode://aiviarium.heron/open?hub=ftp%3A%2F%2Fx&at=%2Fa%3Ab",
        "vscode://aiviarium.heron/open?hub=http%3A%2F%2F127.0.0.1%3A1&at=nonsense",
        "https://example.com/open",
      ])
        await vscode.commands.executeCommand("sparrow.openLink", bad);
    });
    ok(seen.length === 4 && seen.every((t) => t.startsWith("Sparrow: can't open the link")), `${JSON.stringify(seen)}`);
    ok(seen[2].includes("starts with"), seen[2]);
    ok(api.hubs.views().length === before, "no view was opened");
  });

  it("Go to… lists the places of the person's hubs, narrows as they type, and opens the one they choose", async () => {
    const api = getApi();
    await vscode.commands.executeCommand("workbench.action.closeAllEditors");
    await until("the editors to close", () => (api.hubs.views().length === 0 ? true : undefined));
    const p = pickDouble();
    await stubbed([[vscode.window, "createQuickPick", () => p.qp]], async () => {
      await vscode.commands.executeCommand("sparrow.goTo");
      await until("the places", () => (p.qp.busy ? undefined : true));
      p.type("");
      ok(p.labels().some((l) => l.endsWith("Notes")), `the places: ${p.labels()}`);
      p.type("zzz-no-such-place");
      ok(p.labels().length === 0, `${p.labels()}`);
      p.type("acme.notes");
      ok(p.labels().length === 1, `${p.labels()}`);
      p.choose(0);
    });
    await until("the view of the place", () => api.hubs.views().find((v) => v.key?.facet === "acme.notes"));
    await setHubs([]);
    await notes!.close();
  });

  it("Open Files in New Window makes the workspace file of a place that keeps files, with its folders and the place it belongs to, and opens it as a window of its own", async () => {
    const api = getApi();
    const doc = filesDoc("acme.docs", "Project files");
    delete (doc.tags[0] as Record<string, unknown>)["x-sparrow-unlisted"];
    const hub = await filesHub("acme.docs", { "/a.txt": "A" }, { openapi: doc });
    try {
      await setHubs([hub.url]);
      const facet = (await api.hubs.hub(hub.url).model()).facets["acme.docs"];
      const opened: unknown[][] = [];
      await stubbed(
        [[vscode.commands, "executeCommand", ((real) => (id: string, ...a: unknown[]) => (id === "vscode.openFolder" ? (opened.push([id, ...a]), Promise.resolve()) : real(id, ...a)))(vscode.commands.executeCommand.bind(vscode.commands))]],
        () => Promise.resolve(vscode.commands.executeCommand("sparrow.openFilesInNewWindow", { kind: "facet", hub: hub.url, facet })),
      );
      ok(opened.length === 1, `${opened.length} windows opened`);
      const [, file, how] = opened[0] as [string, vscode.Uri, { forceNewWindow: boolean }];
      ok(how.forceNewWindow === true && file.path.endsWith("/Project files.code-workspace"), `${file} ${JSON.stringify(how)}`);
      const w = JSON.parse(text(await vscode.workspace.fs.readFile(file)));
      const authority = new URL(hub.url).host;
      ok(JSON.stringify(w.folders) === JSON.stringify([{ name: "Project files", uri: `sparrow://${authority}/acme.docs` }]), JSON.stringify(w.folders));
      ok(JSON.stringify(w.settings["sparrow.window"]) === JSON.stringify({ hub: hub.url, at: "/acme.docs:main", title: "Project files" }), JSON.stringify(w.settings));
      ok((await api.hubs.navigation.windows.fileOf({ hub: hub.url, at: "/acme.docs:main", title: "Project files", roots: [{ facet: "acme.docs", path: "/", label: "Project files" }] })).toString() === file.toString(), "the same place is the same file");
    } finally {
      await setHubs([]);
      await hub.close();
    }
  });
}
