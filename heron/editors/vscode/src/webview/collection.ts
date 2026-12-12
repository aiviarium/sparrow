// The controls stay mounted while a search, a filter or a stream changes the entries.
import type { Block, EntryV } from "../hub/protocol";
import { attrs, badge, body, commandBar, empty, h, icon, picture, plainButton, say, time, tree } from "./dom";
import { kid, live, status, type Part } from "./draw";
import { entries } from "./entry";
import { forgetLookup, lookupOf } from "./form";

type Collection = Extract<Block, { t: "collection" }>;

export function collectionPart(b: Collection): Omit<Part, "t" | "json"> {
  const { id } = b;
  const search = attrs(h("input", "search"), { type: "search", placeholder: "Search…", "aria-label": "Search" }) as HTMLInputElement;
  const tools = h("div", "tools");
  const toolbar = h("div", "toolbar", search, tools);
  const filters = h("div", "");
  const results = h("div", "results");
  const stream = h("div", "stream-state");
  const el = h("div", "", toolbar, filters, h("div", "readout", results, stream));
  let timer: ReturnType<typeof setTimeout> | undefined;
  let filterSpec = "";
  let cur = b;
  const ask = () => {
    clearTimeout(timer);
    timer = undefined;
    say.send({ t: "search", id, text: search.value });
  };
  search.addEventListener("input", () => {
    clearTimeout(timer);
    timer = setTimeout(ask, cur.search?.remote ? 250 : 70);
  });
  search.addEventListener("keydown", (e) => {
    if (e.key === "Enter") ask();
  });
  function filter(x: Collection) {
    const spec = JSON.stringify(x.filters?.entries.map(({ initial, ...e }) => e));
    if (filterSpec === spec) return;
    filterSpec = spec;
    filters.replaceChildren();
    forgetLookup(id);
    if (!x.filters) return;
    const es = entries(x.filters.entries, {}, "", lookupOf(id));
    const error = attrs(h("span", "invalid"), { role: "alert" });
    const form = attrs(h("form", "filters", ...es.els, error), { novalidate: true });
    const send = () => {
      try {
        say.send({ t: "filter", id, values: es.read() });
        error.textContent = "";
      } catch (e) {
        error.textContent = e instanceof Error ? e.message : String(e);
      }
    };
    if (x.filters.head) form.append(attrs(h("button", "btn primary", "Apply"), { type: "submit" }));
    else form.addEventListener("change", send);
    form.addEventListener("submit", (ev) => (ev.preventDefault(), send()));
    filters.append(form);
  }
  const draw = (x: Collection) => {
    cur = x;
    el.className = `collection layout-${x.layout} d-${x.density}`;
    search.hidden = !x.search;
    search.placeholder = x.search?.hint ?? "Filter…";
    search.setAttribute("aria-label", x.search?.hint ?? "Filter");
    if (document.activeElement !== search && !timer) search.value = x.search?.text ?? "";
    filter(x);
    const sort = (at: number, reverse = false) => say.send({ t: "sort", id, at, reverse });
    tools.replaceChildren();
    const s = x.sorts;
    if (s) {
      const by = attrs(h("select", "", ...["Sort by…", ...s.labels].map((l) => h("option", "", l))), { "aria-label": "Sort by" }) as HTMLSelectElement;
      by.selectedIndex = s.at + 1;
      by.addEventListener("change", () => sort(by.selectedIndex - 1));
      tools.append(by);
      if (s.at >= 0) tools.append(plainButton("", s.direction === "descending" ? "arrow-down" : "arrow-up", () => sort(s.at, !s.reverse), "btn quiet icon-only", "Reverse order"));
    }
    const bar = commandBar([...x.commands, ...(x.add ? [x.add] : [])]);
    if (bar) tools.append(bar);
    toolbar.hidden = search.hidden && !tools.children.length;
    stream.replaceChildren();
    if (x.live && x.status.state === "live") {
      if (x.layout === "log" && toolbar.hidden) stream.append(live());
      else {
        tools.append(live());
        toolbar.hidden = false;
      }
    }

    const active = document.activeElement as HTMLElement | null;
    const focus = active && results.contains(active) ? active.dataset.f : undefined;
    const old = results.querySelector(".lanes, .table-wrap");
    const left = old?.scrollLeft ?? 0;
    const pinned = results.scrollTop + results.clientHeight >= results.scrollHeight - 4;
    const list = (items: EntryV[]): HTMLElement => x.layout === "table" ? table(x, items) :
      h("ul", items.every((e) => e.body) ? "entries stories" : "entries", ...items.map((e) => row(x, e)));
    const groups = x.lanes ?? x.groups;
    const content = groups?.length
      ? h("div", x.lanes ? "lanes" : "groups", ...groups.map((g) =>
        h("section", `${x.lanes ? "lane" : "group"} tone-${g.tone ?? "neutral"}`,
          h("header", "", h("h3", "", "icon" in g && typeof g.icon === "string" && icon(g.icon), g.title), h("span", "count", String(g.entries.length)), commandBar(g.actions, true)),
          list(g.entries))))
      : x.entries.length ? list(x.entries) : undefined;
    const bulk = x.bulk && h("div", "bulk", String(x.bulk.count) + " selected", commandBar(x.bulk.cmds),
      plainButton("Clear", "close", () => say.send({ t: "choose", id, keys: [] }), "btn quiet"));
    const shape = x.layout === "grid" ? "cards" : x.layout === "board" || x.layout === "table" ? x.layout : "rows";
    const state = status(x.status, id, shape);
    const more = (x.hidden || x.more) ? plainButton(x.hidden ? `Show more (${x.hidden} remaining)` : "Load more…", "chevron-down", () => say.send({ t: "more", id })) : undefined;
    results.replaceChildren(...[bulk, state, content ?? (!state && empty(x.search?.text ? "No matches." : x.empty)), more].filter((n): n is HTMLElement => !!n));
    const scroller = results.querySelector(".lanes, .table-wrap");
    if (scroller) scroller.scrollLeft = left;
    if (focus) results.querySelector<HTMLElement>(`[data-f="${CSS.escape(focus)}"]`)?.focus({ preventScroll: true });
    if (x.layout === "log" && pinned) results.scrollTop = results.scrollHeight;
  };
  draw(b);
  return { el, update: (x) => draw(x as Collection), dispose: () => { clearTimeout(timer); forgetLookup(id); } };
}

function choice(b: Collection, e: EntryV) {
  return b.density === "compact" && b.layout === "list" && b.choose === "one" && !e.each && !e.opens;
}

function selector(b: Collection, e: EntryV) {
  if (b.choose === "none" || choice(b, e)) return;
  const pick = attrs(h("input"), { type: b.choose === "many" ? "checkbox" : "radio", name: b.id, "aria-label": "Select " + e.title, "data-f": b.id + "#" + e.key }) as HTMLInputElement;
  pick.checked = !!e.chosen;
  pick.addEventListener("change", () => say.send({ t: "choose", id: b.id, keys: [e.key], toggle: b.choose === "many" }));
  return pick;
}

function title(b: Collection, e: EntryV, value: HTMLElement | string = e.title) {
  if (choice(b, e)) {
    const button = attrs(h("button", "title", value), { type: "button", "aria-pressed": String(!!e.chosen), "data-f": b.id + "@" + e.key });
    button.addEventListener("click", () => say.send({ t: "choose", id: b.id, keys: [e.key] }));
    return button;
  }
  if (!e.opens && b.choose === "none") return h("span", "title", value);
  const a = attrs(h("a", "title", value), { href: "#", "data-f": b.id + "@" + e.key });
  a.addEventListener("click", (ev) => {
    ev.preventDefault();
    say.send({ t: "open", id: b.id, key: e.key });
  });
  return a;
}

function row(b: Collection, e: EntryV): HTMLElement {
  const text = e.each ? h("div", "main each", ...e.each.map(kid)) : e.body ? h("div", "main story",
    h("div", "line", title(b, e, e.person || (e.time ? time(e.time) : "Open")), e.person && e.time && time(e.time),
      e.status && badge(e.status), ...(e.badges ?? []).map(badge)),
    e.subtitle && h("div", "sub", e.subtitle), body(e.body), e.summary && h("div", "summary", e.summary)) : h("div", "main",
    h("div", "line", title(b, e), e.status && badge(e.status), ...(e.badges ?? []).map(badge)),
    e.subtitle && h("div", "sub", e.subtitle), e.summary && h("div", "summary", e.summary),
    (e.person || e.time) && h("div", "meta", e.person, e.time && time(e.time)));
  return h("li", "entry" + (e.chosen ? " chosen" : "") + (choice(b, e) ? " choice" : ""), selector(b, e), e.image && picture(e.image), text, commandBar(e.actions, true),
    !!e.children?.length && h("ul", "entries nested", ...e.children.map((c) => row(b, c))));
}

function cell(value: Parameters<typeof tree>[0]) {
  if (value.k !== "table" || !value.rows.length) return tree(value);
  const count = value.rows.length;
  return h("details", "nested", h("summary", "", count === 1 ? "1 row" : `${count} rows`), tree(value));
}

function table(b: Collection, items: EntryV[]) {
  const cmds = items.some((e) => e.actions.length);
  const s = b.sorts;
  const head = b.columns.map((label, i) => {
    const at = s?.columns[i] ?? -1;
    const current = at >= 0 && at === s?.at;
    const sort = () => say.send({ t: "sort", id: b.id, at, reverse: !!current && !s?.reverse });
    const cell = at < 0 ? label : plainButton(label, current ? (s?.direction === "descending" ? "arrow-down" : "arrow-up") : "arrow-swap", sort, "btn quiet");
    return attrs(h("th", "", cell), { scope: "col", "aria-sort": current ? s?.direction : undefined });
  });
  return h("div", "table-wrap", h("table", "data",
    h("thead", "", h("tr", "", b.choose !== "none" && h("th", "", "Select"), ...head, cmds && h("th", "", "Actions"))),
    h("tbody", "", ...items.map((e) => h("tr", e.chosen ? "chosen" : "",
      b.choose !== "none" && h("td", "", selector(b, e)),
      ...(e.cells ?? []).map((c, i) => h("td", "", i === 0 && c.k !== "ref" ? title(b, e, tree(c)) : cell(c))),
      cmds && h("td", "acts-cell", commandBar(e.actions, true)))))));
}
