// The shell's compiled fixtures served by a test hub. The independent
// publisher contributes its own page to the existing projects.
import { readFileSync } from "node:fs";
import { join } from "node:path";
import { fakeHub, type FakeHub, type FakeHubOptions } from "./fakehub";

// The tests are bundled into out/<suite>, two folders below the extension.
const fixtures = join(__dirname, "../../../../../go/cmd/sparrow/shell/test");
const read = (name: string): any => JSON.parse(readFileSync(join(fixtures, name), "utf8"));

/** The hub's views facet: `open` and `navigation`, as the bridge lists them. */
const viewsFacet = {
  tags: [{ name: "sparrow.views", "x-sparrow-title": "Views", "x-sparrow-version": "3.0.0" }],
  paths: Object.fromEntries(
    (["open", "navigation"] as const).map((name, i) => [
      `/sparrow/call/sparrow.views/${name}`,
      {
        post: {
          operationId: `sparrow.views/${name}`, tags: ["sparrow.views"], summary: name === "open" ? "Open" : "Navigation", "x-sparrow-method": i,
          "x-sparrow-effect": "read", "x-sparrow-idempotent": true,
          requestBody: { required: true, content: { "application/json": { schema: { type: "object", properties: { facet: { type: "string" }, view: { type: "string" } } } } } },
          responses: { 200: { content: { "application/x-ndjson": { schema: { type: "object" } } } } },
        },
      },
    ]),
  ),
};

const merge = (...docs: any[]) => ({
  openapi: "3.1.0", info: { title: "Acme" },
  tags: docs.flatMap((d) => d.tags), paths: Object.assign({}, ...docs.map((d) => d.paths)),
  components: { schemas: Object.assign({}, ...docs.map((d) => d.components?.schemas ?? {})) },
});

/** The OpenAPI document of the hub: the example facets and the views facet. */
export const projectsDoc = (): any => merge(read("projects.openapi.json"), read("builds.openapi.json"), read("bulletins.openapi.json"), viewsFacet);

/** The views each facet serves, by facet and name ("" for the main view). */
export const projectViews: Record<string, Record<string, any>> = {
  "acme.projects": { "": read("projects.main.json"), overview: read("projects.overview.json"), board: read("projects.board.json"), settings: read("projects.settings.json"), workspace: read("projects.workspace.json"), project: read("projects.project.json"), task: read("projects.task.json") },
  "field.bulletins": { "": read("bulletins.main.json"), editions: read("bulletins.editions.json") },
  "acme.builds": { "": read("builds.main.json"), pipeline: read("builds.pipeline.json"), build: read("builds.build.json") },
};

/** The merged navigation the views facet serves. */
export const projectsNavigation = (): any => read("projects.navigation.json");

const day = (d: number, h = 9) => new Date(Date.UTC(2026, 11, d, h, 0, 0)).toISOString();

/** A store of made-up projects, tasks, activity and builds, with the calls of their facets. */
export function projectsStore() {
  const projects = [
    { id: "p_alpha", name: "Alpha", summary: "The garden planner, from seed to harvest.", state: "active", readme: "# Alpha\n\nPlans a garden **season by season**.\n\n- Beds\n- Seeds\n- Harvests", openTasks: 4, doneTasks: 6, members: 5, updatedAt: day(10) },
    { id: "p_beacon", name: "Beacon", summary: "Status pages for small teams.", state: "paused", readme: "# Beacon\n\nOn hold until spring.", openTasks: 2, doneTasks: 11, members: 3, updatedAt: day(8) },
    { id: "p_cedar", name: "Cedar", summary: "A recipe box that scales servings.", state: "active", readme: "# Cedar", openTasks: 7, doneTasks: 2, members: 2, updatedAt: day(11) },
  ];
  const tasks = [
    { id: "t_1", project: "p_alpha", title: "Sketch the beds", state: "done", assignee: "Mara", updatedAt: day(2) },
    { id: "t_2", project: "p_alpha", title: "Order the seeds", state: "doing", assignee: "Ilya", updatedAt: day(9) },
    { id: "t_3", project: "p_alpha", title: "Pick tomato varieties", state: "todo", assignee: "Ilya", parent: "t_2", updatedAt: day(9, 11) },
    { id: "t_4", project: "p_alpha", title: "Water schedule", state: "todo", updatedAt: day(10) },
    { id: "t_5", project: "p_beacon", title: "Uptime widget", state: "doing", assignee: "Sol", updatedAt: day(7) },
  ];
  const activity = [
    { id: "a_1", who: "Mara", what: "finished Sketch the beds", at: day(2) },
    { id: "a_2", who: "Ilya", what: "started Order the seeds", at: day(9) },
  ];
  const builds = [
    { id: "b_12", project: "p_alpha", ref: "main", state: "passed", startedAt: day(10, 8), duration: 312, testsPassed: 214, testsFailed: 0 },
    { id: "b_13", project: "p_alpha", ref: "feature/beds", state: "failed", startedAt: day(10, 14), duration: 98, testsPassed: 190, testsFailed: 3 },
    { id: "b_14", project: "p_alpha", ref: "main", state: "running", startedAt: day(11, 7), duration: 40, testsPassed: 0, testsFailed: 0 },
  ];
  const letters = [
    { site: "p_alpha", id: "birds & bees", name: "Field reports", unread: 2 },
    { site: "p_alpha", id: "fruit", name: "Orchards", unread: 1 },
    { site: "p_beacon", id: "outages", name: "Interruptions", unread: 0 },
  ];
  const removed = new Map<string, unknown>();
  let n = 100;
  const need = <T>(x: T | undefined, what: string): T => {
    if (x === undefined) throw Object.assign(new Error(`no ${what}`), { status: 404, code: "not_found" });
    return x;
  };
  const project = (id: string) => need(projects.find((p) => p.id === id), `project ${id}`);
  const mentions = (q: string | undefined, ...texts: (string | undefined)[]) => !q || texts.some((t) => t?.toLowerCase().includes(q.toLowerCase()));
  const calls: Record<string, (input: any) => unknown> = {
    subscriptions: (i) => letters.filter((l) => l.site === i.site).map(({ id, name, unread }) => ({ id, name, unread })),
    latest: (i) => ({ number: 7, headline: i.letter === "birds & bees" ? "Summer nests" : "Harvest time", body: "In the oak." }),
    acknowledge: (i) => void (need(letters.find((l) => l.id === i.letter), "newsletter").unread = 0),
    listProjects: (i) => projects.filter((p) => mentions(i?.query, p.name, p.summary)),
    getProject: (i) => project(i.id),
    createProject: (i) => {
      const p = { id: `p_${++n}`, name: i.name, summary: i.summary ?? "", ...(i.cover ? { cover: i.cover } : {}), state: "active", readme: "", openTasks: 0, doneTasks: 0, members: 1, updatedAt: day(11, 12) };
      projects.push(p);
      return p;
    },
    updateProject: (i) => Object.assign(project(i.id), Object.fromEntries(Object.entries(i).filter(([k, v]) => k !== "id" && v !== undefined)), { updatedAt: day(11, 13) }),
    archiveProject: (i) => void (project(i.id).state = "archived"),
    restoreProject: (i) => void (project(i.id).state = "active"),
    deleteProject: (i) => {
      const at = projects.findIndex((p) => p.id === i.id);
      if (at >= 0) removed.set(i.id, projects.splice(at, 1)[0]);
      return null;
    },
    listTasks: (i) => tasks.filter((t) => t.project === i.project && mentions(i.query, t.title)),
    getTask: (i) => need(tasks.find((t) => t.id === i.id), `task ${i.id}`),
    createTask: (i) => {
      const t = { id: `t_${++n}`, project: i.project, title: i.title, state: i.state ?? "todo", ...(i.assignee ? { assignee: i.assignee } : {}), ...(i.parent ? { parent: i.parent } : {}), updatedAt: day(11, 12) };
      tasks.push(t);
      return t;
    },
    moveTask: (i) => Object.assign(need(tasks.find((t) => t.id === i.id), `task ${i.id}`), { state: i.state, updatedAt: day(11, 14) }),
    deleteTask: (i) => {
      const at = tasks.findIndex((t) => t.id === i.id);
      if (at >= 0) removed.set(i.id, tasks.splice(at, 1)[0]);
      return null;
    },
    restoreTask: (i) => {
      const t = removed.get(i.id) as (typeof tasks)[number] | undefined;
      if (t) (tasks.push(t), removed.delete(i.id));
      return null;
    },
    countOpenTasks: (i) => tasks.filter((t) => t.project === i.project && t.state !== "done").length,
    watchActivity: () => ({ lines: activity }),
    listBuilds: (i) => {
      const all = builds.filter((b) => b.project === i.project && (!i.state || b.state === i.state) && mentions(i.query, b.ref)).sort((a, b) => b.startedAt.localeCompare(a.startedAt));
      const from = Number(i.pageToken ?? 0);
      const page = all.slice(from, from + 2);
      return { builds: page, ...(from + 2 < all.length ? { nextPageToken: String(from + 2) } : {}) };
    },
    getBuild: (i) => need(builds.find((b) => b.id === i.id), `build ${i.id}`),
    startBuild: (i) => {
      const b = { id: `b_${++n}`, project: i.project, ref: i.ref ?? "main", state: "running", startedAt: day(11, 15), duration: 0, testsPassed: 0, testsFailed: 0 };
      builds.push(b);
      return b;
    },
    cancelBuild: (i) => void (need(builds.find((b) => b.id === i.id), `build ${i.id}`).state = "cancelled"),
    deleteBuild: () => null,
    buildLog: (i) => ({ lines: ["$ make test", "ok  garden/beds   0.41s", "ok  garden/seeds  0.12s", `build ${i.id} passed`].map((text, k) => ({ n: k + 1, text, at: day(10, 8) })) }),
    buildStats: () => ({ builds: builds.length, passed: builds.filter((b) => b.state === "passed").length, medianDuration: 98 }),
  };
  return { projects, tasks, builds, calls };
}

export type ProjectsStore = ReturnType<typeof projectsStore>;

/** What the hub answers for a request of its HTTP bridge: a view or the navigation of the views facet, or a call of the store. */
export function projectsAnswer(store: ProjectsStore, nav = projectsNavigation) {
  return (r: { path: string; body: string }): ReturnType<NonNullable<FakeHubOptions["call"]>> => {
    const m = /^\/sparrow\/call\/([^/]+)\/([^/]+)$/.exec(r.path);
    if (!m) return undefined;
    const [, facet, method] = m;
    const body = r.body ? JSON.parse(r.body) : {};
    if (facet === "sparrow.views") {
      if (method === "navigation") return { lines: [nav()] };
      const v = projectViews[body.facet]?.[body.view ?? ""];
      return v ? { lines: [{ view: v }] } : undefined;
    }
    const f = store.calls[method];
    if (!f) return undefined;
    try {
      const out = f(body);
      return out === undefined ? null : out;
    } catch {
      return undefined;
    }
  };
}

/** A fake hub serving the projects example. */
export async function projectsHub(store = projectsStore(), openapi = projectsDoc()): Promise<FakeHub & { store: ProjectsStore }> {
  const hub = await fakeHub({ openapi, call: projectsAnswer(store) });
  return Object.assign(hub, { store });
}

/** Use the example's paged collection as an independent project source. */
export function pagedProjectsHub() {
  const store = projectsStore();
  store.builds[0].ref = "June release";
  const nav = projectsNavigation();
  const builds = nav.nodes.find((n: { id: string }) => n.id === "project-builds");
  delete builds.for;
  builds.destination = "project";
  builds.collection.call.set = [{ to: [0], from: { value: { text: "p_alpha" } } }];
  return fakeHub({ openapi: projectsDoc(), call: projectsAnswer(store, () => nav) });
}
