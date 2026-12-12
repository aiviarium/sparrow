// The controls stay mounted while a search, a filter or a stream changes the entries.
import type { Block, EntryV } from "../hub/protocol";
import { attrs, badge, body, commandBar, empty, h, icon, picture, plainButton, say, time, tree } from "./dom";
import { arrange, fill, kid, live, status, type Part } from "./draw";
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
  let toolSpec = "";
  const grouped = h("div", "");
  const groups: { section: HTMLElement; header?: HTMLElement; spec?: string; list: ReturnType<typeof entryList> }[] = [];
  let list: ReturnType<typeof entryList> | undefined;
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
  function controls(x: Collection) {
    const spec = JSON.stringify([x.sorts, x.commands, x.add, search.hidden, x.layout, x.live && x.status.state === "live"]);
    if (spec === toolSpec) return;
    toolSpec = spec;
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
  }
  const draw = (x: Collection) => {
    cur = x;
    el.className = `collection layout-${x.layout} d-${x.density}`;
    search.hidden = !x.search;
    search.placeholder = x.search?.hint ?? "Filter…";
    search.setAttribute("aria-label", x.search?.hint ?? "Filter");
    if (document.activeElement !== search && !timer) search.value = x.search?.text ?? "";
    filter(x);
    controls(x);
    const active = document.activeElement as HTMLElement | null;
    const focus = active && results.contains(active) && active.matches(":focus-visible") ? active.dataset.f : undefined;
    const old = results.querySelector(".lanes, .table-wrap");
    const left = old?.scrollLeft ?? 0;
    const pinned = results.scrollTop + results.clientHeight >= results.scrollHeight - 4;
    const sets = x.lanes ?? x.groups ?? [];
    groups.length = Math.min(groups.length, sets.length);
    grouped.className = x.lanes ? "lanes" : "groups";
    if (sets.length) {
      arrange(grouped, sets.map(({ entries, ...g }, i) => {
        const part = groups[i] ??= { section: h("section", ""), list: entryList() };
        part.section.className = `${x.lanes ? "lane" : "group"} tone-${g.tone ?? "neutral"}`;
        const spec = JSON.stringify(g);
        if (!part.header || part.spec !== spec) {
          part.spec = spec;
          part.header = h("header", "", h("h3", "", "icon" in g && typeof g.icon === "string" && icon(g.icon), g.title), h("span", "count"), commandBar(g.actions, true));
        }
        part.header.querySelector(".count")!.textContent = String(entries.length);
        arrange(part.section, [part.header, part.list(x, entries)]);
        return part.section;
      }));
    } else grouped.replaceChildren();
    if (!x.entries.length) list = undefined;
    const content = sets.length ? grouped : x.entries.length ? (list ??= entryList())(x, x.entries) : undefined;
    const bulk = x.bulk && h("div", "bulk", String(x.bulk.count) + " selected", commandBar(x.bulk.cmds),
      plainButton("Clear", "close", () => say.send({ t: "choose", id, keys: [] }), "btn quiet"));
    const shape = x.layout === "grid" ? "cards" : x.layout === "board" || x.layout === "table" ? x.layout : "rows";
    const state = status(x.status, id, shape);
    const more = (x.hidden || x.more) ? plainButton(x.hidden ? `Show more (${x.hidden} remaining)` : "Load more…", "chevron-down", () => say.send({ t: "more", id })) : undefined;
    arrange(results, [bulk, state, content ?? (!state && empty(x.search?.text ? "No matches." : x.empty)), more].filter((n): n is HTMLElement => !!n));
    const scroller = results.querySelector(".lanes, .table-wrap");
    if (scroller) scroller.scrollLeft = left;
    if (focus && !active?.isConnected) results.querySelector<HTMLElement>(`[data-f="${CSS.escape(focus)}"]`)?.focus({ preventScroll: true });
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
  // Kept rows must not retain an entire previous snapshot of the feed.
  const { id } = b;
  const { key } = e;
  const toggle = b.choose === "many";
  const pick = attrs(h("input"), { type: toggle ? "checkbox" : "radio", name: id, "aria-label": "Select " + e.title, "data-f": id + "#" + key }) as HTMLInputElement;
  pick.checked = !!e.chosen;
  pick.addEventListener("change", () => say.send({ t: "choose", id, keys: [key], toggle }));
  return pick;
}

function title(b: Collection, e: EntryV, value: HTMLElement | string = e.title) {
  const { id } = b;
  const { key } = e;
  if (choice(b, e)) {
    const button = attrs(h("button", "title", value), { type: "button", "aria-pressed": String(!!e.chosen), "data-f": id + "@" + key });
    button.addEventListener("click", () => say.send({ t: "choose", id, keys: [key] }));
    return button;
  }
  if (!e.opens && b.choose === "none") return h("span", "title", value);
  const a = attrs(h("a", "title", value), { href: "#", "data-f": id + "@" + key });
  a.addEventListener("click", (ev) => {
    ev.preventDefault();
    say.send({ t: "open", id, key });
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

// Appending or selecting a row leaves its neighbors mounted, including
// nested details, menus, keyboard focus and live blocks.
function entryList() {
  let rows = new Map<string, { el: HTMLElement; spec: string }>();
  const list = h("ul", "entries");
  const tbody = h("tbody", "");
  const grid = h("table", "data", tbody);
  const wrap = h("div", "table-wrap", grid);
  let columns = "";
  return (x: Collection, entries: EntryV[]) => {
    const table = x.layout === "table";
    const cmds = table && entries.some((e) => e.actions.length);
    if (table) {
      const spec = JSON.stringify([x.choose, x.columns, x.sorts, cmds]);
      if (columns !== spec) {
        columns = spec;
        grid.querySelector("thead")?.remove();
        grid.prepend(tableHead(x, cmds));
      }
      list.replaceChildren();
    } else {
      tbody.replaceChildren();
      list.classList.toggle("stories", entries.every((e) => e.body));
    }
    const next = new Map<string, { el: HTMLElement; spec: string }>();
    arrange(table ? tbody : list, entries.map((e) => {
      const { chosen, each, time, ...data } = e;
      const spec = JSON.stringify([x.layout, x.density, x.choose, cmds, data, time?.full, !!each]);
      const old = rows.get(e.key);
      rows.delete(e.key);
      const el = old?.spec === spec ? old.el : table ? tableRow(x, e, cmds) : row(x, e);
      if (el === old?.el) {
        el.classList.toggle("chosen", !!chosen);
        const check = el.querySelector<HTMLInputElement>(table ? ":scope > td:first-child > input" : ":scope > input");
        if (check) check.checked = !!chosen;
        if (choice(x, e)) el.querySelector(".title")!.setAttribute("aria-pressed", String(!!chosen));
        if (!table && each) fill(el.querySelector<HTMLElement>(":scope > .each")!, each);
        else if (!table && time) {
          const label = el.querySelector(":scope > .main time");
          if (label && label.textContent !== time.text) label.textContent = time.text;
        }
      }
      next.set(e.key, { el, spec });
      return el;
    }));
    rows = next;
    return table ? wrap : list;
  };
}

function tableHead(b: Collection, cmds: boolean) {
  const { id, sorts: s } = b;
  const head = b.columns.map((label, i) => {
    const at = s?.columns[i] ?? -1;
    const current = at >= 0 && at === s?.at;
    const sort = () => say.send({ t: "sort", id, at, reverse: !!current && !s?.reverse });
    const cell = at < 0 ? label : plainButton(label, current ? (s?.direction === "descending" ? "arrow-down" : "arrow-up") : "arrow-swap", sort, "btn quiet");
    return attrs(h("th", "", cell), { scope: "col", "aria-sort": current ? s?.direction : undefined });
  });
  return h("thead", "", h("tr", "", b.choose !== "none" && h("th", "", "Select"), ...head, cmds && h("th", "", "Actions")));
}

function tableRow(b: Collection, e: EntryV, cmds: boolean) {
  return h("tr", e.chosen ? "chosen" : "",
    b.choose !== "none" && h("td", "", selector(b, e)),
    ...(e.cells ?? []).map((c, i) => h("td", "", i === 0 && c.k !== "ref" ? title(b, e, tree(c)) : cell(c))),
    cmds && h("td", "acts-cell", commandBar(e.actions, true)));
}
