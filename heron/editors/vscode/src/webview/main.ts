// The script of a view's webview: it draws the pages the extension host sends
// and tells it what the person does. It makes no call and runs nothing it is
// given; the host holds the hub's credentials and the calls.
import type { Block, CommandV, EntryV, FieldV, FromWebview, Page, ProblemV, ShowItemV, Status, ToWebview } from "../hub/protocol";
import { badge, body, h, icon, link, md, picture, problem, spinner, table, time, to, tones, toneIcons, tree, type Kid } from "./dom";
import { entries, type Lookup } from "./entry";
import { embed, embedOf, resize, toFrame, watchTheme } from "./frames";

declare function acquireVsCodeApi(): { postMessage(m: FromWebview): void };
const host = acquireVsCodeApi();
const send = (m: FromWebview) => host.postMessage(m);
to.open = (url) => send({ t: "external", url });
to.goto = (t) => send({ t: "goto", facet: t.facet, view: t.view, ...(t.input ? { input: t.input } : {}) });

/** The entries of keys of each block, which the host's `options` fill. */
const lookups = new Map<string, Lookup>();
const lookupOf = (id: string): Lookup => {
  const l: Lookup = { ask: (entry, text) => send({ t: "lookup", id, entry, text }), fills: new Map() };
  lookups.set(id, l);
  return l;
};

/** What was entered in the forms that are drawn, by block, to draw them again with it. */
const readers = new Map<string, { method: number; read: () => Record<string, unknown> }>();
const drafts = new Map<string, string>();

const note = (text: string, cls = "note") => h("p", cls, text);

function command(c: CommandV, extra = ""): HTMLElement {
  const b = h("button", `cmd intent-${c.intent} ${extra}`, icon(c.icon), c.label) as HTMLButtonElement;
  b.type = "button";
  b.addEventListener("click", () => send({ t: "run", id: c.id }));
  return b;
}

function status(s: Status): Kid {
  switch (s.state) {
    case "loading": return h("p", "status", spinner(), " Loading…");
    case "live": return h("p", "status live", icon("broadcast"), " Live");
    case "ended": return h("p", "status", "The stream ended.");
    case "error": return s.error && problem(s.error, () => send({ t: "signIn" }), () => send({ t: "reopen" }));
  }
  return undefined;
}

// -- Collections.

function entry(b: Extract<Block, { t: "collection" }>, e: EntryV, layout: string): HTMLElement {
  const open = (c: string) => {
    const t = h("a", c, e.title) as HTMLAnchorElement;
    t.href = "#";
    t.addEventListener("click", (ev) => {
      ev.preventDefault();
      send({ t: "open", id: b.id, key: e.key });
    });
    return t;
  };
  const title = e.open ? open("title") : h("span", "title", e.title);
  const actions = h("span", "acts", ...e.actions.map((c) => command(c)));
  const kids = e.children?.length ? h("ul", "entries nested", ...e.children.map((c) => entry(b, c, layout))) : undefined;
  return h(
    "li", "entry",
    e.image && picture(e.image),
    h(
      "div", "main",
      h("div", "line", title, e.status && badge(e.status), ...(e.badges ?? []).map(badge), e.subtitle && h("span", "sub", e.subtitle)),
      e.summary && h("div", "summary", e.summary),
      (e.person || e.time) && h("div", "meta", e.person, e.person && e.time && " · ", e.time && time(e.time)),
    ),
    actions,
    kids,
  );
}

function collection(b: Extract<Block, { t: "collection" }>): HTMLElement {
  const box = h("div", `collection layout-${b.layout}`);
  if (b.search !== undefined) {
    const s = h("input", "search") as HTMLInputElement;
    s.type = "search";
    s.placeholder = "Search";
    s.setAttribute("aria-label", "Search");
    s.setAttribute("data-keep", b.id + ":search");
    s.value = drafts.get(b.id) ?? b.search;
    s.addEventListener("input", () => drafts.set(b.id, s.value));
    s.addEventListener("keydown", (ev) => {
      if (ev.key === "Enter") send({ t: "search", id: b.id, text: s.value });
    });
    box.append(h("div", "toolbar", icon("search"), s, b.add && command(b.add)));
  } else if (b.add) box.append(h("div", "toolbar", command(b.add)));
  if (b.filters) {
    // The required filters are a form at the head, which lists when it's sent; the others list as they change (collection_filters).
    const look = lookupOf(b.id);
    const heads = entries(b.filters.filter((x) => x.head), {}, "", look);
    const rest = entries(b.filters.filter((x) => !x.head), {}, "", look);
    const ask = () => {
      try {
        send({ t: "filter", id: b.id, values: { ...heads.read(), ...rest.read() } });
      } catch (err) {
        box.querySelector(".filters")?.append(h("p", "problem", err instanceof Error ? err.message : String(err)));
      }
    };
    if (heads.els.length) {
      const go = h("button", "cmd intent-primary", icon("list-flat"), "List") as HTMLButtonElement;
      go.type = "submit";
      const f = h("form", "filters head", ...heads.els, go) as HTMLFormElement;
      f.noValidate = true;
      f.addEventListener("submit", (ev) => (ev.preventDefault(), ask()));
      box.append(f);
    }
    if (rest.els.length) {
      const f = h("div", "filters", ...rest.els);
      f.addEventListener("change", ask);
      box.append(f);
    }
  }
  const state = status(b.status);
  if (state) box.append(state);
  const loaded = b.status.state !== "loading" && b.status.state !== "error";
  const empty = !b.entries.length && !b.lanes?.some((l) => l.entries.length);
  if (loaded && empty) box.append(note(b.empty));
  if (b.layout === "table" && b.entries.length) {
    box.append(
      table(b.columns, b.entries.map((e) => ({
        cells: (e.cells ?? []).map((c, i) => (i === 0 && e.open ? Object.assign(h("a", "title", tree(c)), { href: "#", onclick: (ev: Event) => (ev.preventDefault(), send({ t: "open", id: b.id, key: e.key })) }) : tree(c))),
        more: e.actions.map((c) => command(c)),
      }))),
    );
  } else if (b.lanes) {
    box.append(h("div", "lanes", ...b.lanes.map((l) => h("section", "lane", h("h4", "", l.icon && icon(l.icon), l.title ?? "Other"), h("ul", "entries", ...l.entries.map((e) => entry(b, e, b.layout)))))));
  } else if (b.entries.length) box.append(h("ul", "entries", ...b.entries.map((e) => entry(b, e, b.layout))));
  if (b.more) {
    const m = h("button", "cmd", "Load more…") as HTMLButtonElement;
    m.addEventListener("click", () => send({ t: "more", id: b.id }));
    box.append(m);
  }
  return box;
}

// -- Records, content, metrics and shows.

function field(f: FieldV): Kid[] {
  const v = ((): Kid => {
    switch (f.kind) {
      case "content": case "collection": return render(f.block);
      case "url": return link(f.href, f.href);
      case "image": return picture(f.src, f.label);
      case "id": return h("code", "", f.text);
      case "ref": {
        const b = h("a", "ref", f.text) as HTMLAnchorElement;
        b.href = "#";
        b.addEventListener("click", (ev) => (ev.preventDefault(), send({ t: "run", id: f.command.id })));
        return b;
      }
      case "badge": return badge(f.badge);
      case "value": return tree(f.tree);
    }
  })();
  return [h("dt", "", f.label), h("dd", "", v)];
}

function record(b: Extract<Block, { t: "record" }>): HTMLElement {
  const hd = b.heading;
  return h(
    "div", "record", status(b.status),
    hd && h(
      "header", "heading",
      hd.image && picture(hd.image),
      h("div", "", h("h2", "", hd.title ?? ""), h("div", "line", hd.status && badge(hd.status), ...(hd.badges ?? []).map(badge), hd.subtitle && h("span", "sub", hd.subtitle), hd.person, hd.time && time(hd.time))),
    ),
    ...b.groups.map((g) => h("section", "group", g.title && h("h3", "", g.title), h("dl", "fields", ...g.fields.flatMap(field)))),
    b.actions.length ? h("div", "acts", ...b.actions.map((c) => command(c))) : undefined,
  );
}

function content(b: Extract<Block, { t: "content" }>): HTMLElement {
  return h("div", "content", status(b.status), b.body && body(b.body, () => send({ t: "save", id: b.id })), b.actions.length ? h("div", "acts", ...b.actions.map((c) => command(c))) : undefined);
}

function metric(b: Extract<Block, { t: "metric" }>): HTMLElement {
  const p = h("progress", "share") as HTMLProgressElement;
  if (b.share !== undefined) {
    p.max = 1;
    p.value = b.share;
  }
  return h("div", `metric ${b.tone ? "tone-" + b.tone : ""}`, status(b.status), h("div", "label", b.label), h("div", "value", b.text ?? "—"), b.share !== undefined && p);
}

function item(i: ShowItemV): HTMLElement {
  return h("div", "item", i.tree ? tree(i.tree) : undefined, ...i.each.map(render));
}

function show(b: Extract<Block, { t: "show" }>): HTMLElement {
  const loaded = b.status.state !== "loading" && b.status.state !== "error";
  const rows = b.head ? table(b.head, b.items.map((i) => ({ cells: (i.cells ?? []).map(tree), more: i.each.map(render) }))) : h("div", "items", ...b.items.map(item));
  return h("div", "show", status(b.status), b.items.length ? rows : loaded ? note(b.list ? "No items." : "Nothing to show.") : undefined);
}

// -- Forms and actions.

function form(b: Extract<Block, { t: "form" | "action" }>, was: Record<string, unknown>): HTMLElement {
  const e = entries(b.entries, was, b.command.label, lookupOf(b.id));
  readers.set(b.id, { method: b.method, read: e.read });
  const running = b.out?.kind === "running" || b.status.state === "loading";
  const go = h("button", `cmd intent-${b.command.intent}`, icon(b.command.icon), b.command.label) as HTMLButtonElement;
  go.type = "submit";
  go.disabled = running;
  const out = h("div", "out", ...outcome(b));
  out.setAttribute("aria-live", "polite");
  const f = h("form", b.t, status(b.status), ...e.els, go, out) as HTMLFormElement;
  f.noValidate = true;
  if (running) f.setAttribute("aria-busy", "true");
  f.addEventListener("submit", (ev) => {
    ev.preventDefault();
    try {
      send({ t: "submit", id: b.id, entered: e.read() });
    } catch (err) {
      out.replaceChildren(h("p", "problem", err instanceof Error ? err.message : String(err)));
    }
  });
  return f;
}

function outcome(b: Extract<Block, { t: "form" | "action" }>): Kid[] {
  const o = b.out;
  if (!o) return [];
  switch (o.kind) {
    case "running": return [h("p", "status", spinner(), " Running…")];
    case "done": return [h("p", "ok", icon("check"), " ", o.text)];
    case "invalid": return [h("ul", "problem", ...o.messages.map((m) => h("li", "", m)))];
    case "error": return [problem(o.problem, () => send({ t: "signIn" }))];
    case "result": return [render(o.block)];
  }
}

// -- Blocks and the page.

function render(b: Block): HTMLElement {
  let e: HTMLElement;
  try {
    e = block(b);
  } catch (err) { // a block that can't be drawn is a note in its place, and the rest of the view stands
    e = note(`This can't be drawn: ${err instanceof Error ? err.message : String(err)}`);
  }
  e.setAttribute("data-block", b.id);
  return e;
}

function block(b: Block): HTMLElement {
  switch (b.t) {
    case "note": return note(b.text);
    case "text": return md(b.md);
    case "notice": return h("div", `notice tone-${b.tone}`, h("div", "head", icon(toneIcons[b.tone]), h("b", "", b.title ?? tones[b.tone])), md(b.md));
    case "section": {
      const d = h("details", "section", h("summary", "", b.icon && icon(b.icon), b.title ?? ""), b.summary && h("p", "note", b.summary), ...b.body.map(render)) as HTMLDetailsElement;
      d.open = !b.collapsed;
      if (b.collapsed) d.addEventListener("toggle", () => d.open && send({ t: "toggle", id: b.id }), { once: true });
      return d;
    }
    case "tabs": return tabs(b);
    case "link": return h("p", "", command(b.command));
    case "collection": return collection(b);
    case "record": return record(b);
    case "content": return content(b);
    case "metric": return metric(b);
    case "show": return show(b);
    case "form": case "action": return form(b, readers.get(b.id)?.read() ?? {});
    case "embed": return embed(b, render);
  }
}

function tabs(b: Extract<Block, { t: "tabs" }>): HTMLElement {
  const panels = b.tabs.map((t, i) => {
    const p = h("div", "tabpanel", ...t.body.map(render));
    p.setAttribute("role", "tabpanel");
    p.hidden = i > 0;
    return p;
  });
  const buttons = b.tabs.map((t, i) => {
    const x = h("button", "tab", t.icon && icon(t.icon), t.title ?? `Tab ${i + 1}`) as HTMLButtonElement;
    x.type = "button";
    x.setAttribute("role", "tab");
    x.setAttribute("aria-selected", String(i === 0));
    x.addEventListener("click", () => {
      buttons.forEach((o, j) => o.setAttribute("aria-selected", String(i === j)));
      panels.forEach((p, j) => (p.hidden = i !== j));
    });
    return x;
  });
  const bar = h("div", "tabs", ...buttons);
  bar.setAttribute("role", "tablist");
  return h("div", "tabbed", bar, ...panels);
}

const root = document.getElementById("page")!;

function page(p: Page) {
  // What was entered in a form stays where the same form is drawn again.
  const old = [...readers.values()].map((r) => ({ method: r.method, was: r.read(), taken: false }));
  readers.clear();
  const head = h("h1", "title", p.title, p.version && h("small", "version", "v" + p.version));
  const sub = p.subtitle && h("p", "subtitle", p.subtitle);
  const failed = (f: ProblemV) => problem(f, () => send({ t: "signIn" }));
  const view = h(
    "div", "view",
    head, sub, p.summary && h("p", "summary", p.summary), p.said && note(p.said, "said"),
    p.actions.length ? h("div", "acts page-actions", ...p.actions.map((c) => command(c))) : undefined,
    ...p.body.map((b) => withWas(b, old)),
    p.ended && h("p", "ended", p.ended, " ", Object.assign(h("button", "cmd", icon("refresh"), "Open it again"), { onclick: () => send({ t: "reopen" }) })),
    p.failed && failed(p.failed),
  );
  root.replaceChildren(view);
}

/** Draws a block of a page, its forms starting with what was entered in the form of the same call before. */
function withWas(b: Block, old: { method: number; was: Record<string, unknown>; taken: boolean }[]): HTMLElement {
  const take = (x: Block) => {
    if (x.t !== "form" && x.t !== "action") return;
    const o = old.find((y) => y.method === x.method && !y.taken);
    if (o) {
      o.taken = true;
      readers.set(x.id, { method: x.method, read: () => o.was });
    }
  };
  const walk = (x: Block) => {
    take(x);
    if (x.t === "section") x.body.forEach(walk);
    else if (x.t === "tabs") x.tabs.forEach((t) => t.body.forEach(walk));
  };
  walk(b);
  return render(b);
}

/** A block that changed: drawn again where it stands, with the form entries and the search text a person was in. */
function replace(b: Block) {
  const at = Array.from(document.querySelectorAll("[data-block]")).find((e) => e.getAttribute("data-block") === b.id);
  if (!at) return;
  const focus = document.activeElement?.getAttribute("data-keep");
  at.replaceWith(render(b));
  if (focus) (document.querySelector(`[data-keep="${CSS.escape(focus)}"]`) as HTMLElement | null)?.focus();
}

window.addEventListener("message", (e: MessageEvent<ToWebview>) => {
  // What an embed's code says goes to the host as it is; the host reads it as data.
  const from = embedOf(e.source);
  if (from !== undefined) return send({ t: "bridge", id: from, msg: e.data });
  if (e.data?.t === "page") page(e.data.page);
  else if (e.data?.t === "block") replace(e.data.block);
  else if (e.data?.t === "frame") toFrame(e.data.id, e.data.msg);
  else if (e.data?.t === "resize") resize(e.data.id, e.data.height);
  else if (e.data?.t === "options") lookups.get(e.data.id)?.fills.get(e.data.entry)?.(e.data.options, e.data.search);
});
watchTheme((theme) => send({ t: "theme", theme }));
host.postMessage({ t: "ready" });
