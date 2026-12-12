// The blocks of a page as parts that stay while their blocks do (sparrow.heron.tools.vscode.hub_patches): a block of an
// id drawn before is the same element, changed in place where the part can be, so what a person entered, chose,
// focused and scrolled stays as the host sends the page again.
import type { Block, Status } from "../hub/protocol";
import { attrs, avatar, badge, body, commandBar, empty, h, icon, md, picture, plainButton, problem, say, skeleton, time, tones, toneIcons, tree } from "./dom";
import { collectionPart } from "./collection";
import { formPart, inputPart } from "./form";
import { embed } from "./frames";

/** A block drawn: its element, and how it takes the block again where it changed. */
export interface Part {
  t: string;
  json: string;
  el: HTMLElement;
  /** Takes the block in place; without it a changed block is drawn anew. */
  update?(b: Block): void;
  dispose?(): void;
}

const parts = new Map<string, Part>();

/** Compare a container by its own data and its children's slots. A change
 * inside a slot must not detach its ancestors, losing focus or reloading
 * frames. Each child checks its own contents independently. */
function layout(b: Block, children: Block[]) {
  const slot = (child: Block) => { children.push(child); return child.id; };
  switch (b.t) {
    case "card": case "section": case "view": case "stack": case "grid":
      return { ...b, body: b.body.map(slot) };
    case "tabs": return { ...b, tabs: b.tabs.map((t) => ({ ...t, body: t.body?.map(slot) })) };
    case "split": return { ...b, panes: b.panes.map((p) => ({ ...p, body: p.body.map(slot) })) };
    case "show": return { ...b, items: b.items.map((i) => ({ ...i, each: i.each.map(slot) })) };
    case "record": return { ...b, groups: b.groups.map((g) => ({
      ...g, fields: g.fields.map((f) => f.kind === "block" ? { ...f, block: slot(f.block) } : f),
    })) };
    case "form": return b.out?.kind === "result" ? { ...b, out: { kind: "result", block: slot(b.out.block) } } : b;
    // The initial height is read when the frame mounts. Its own resize
    // message updates it in place, before the next page echoes the height.
    case "embed": return { ...b, height: undefined, fallback: b.fallback.map(slot) };
    default: return b;
  }
}

/** The element of a block: the part drawn for its id, told the block where it changed, or a new one. */
export function kid(b: Block): HTMLElement {
  const children: Block[] = [];
  const json = JSON.stringify(layout(b, children));
  const p = parts.get(b.id);
  if (p && p.t === b.t) {
    if (p.json === json) {
      children.forEach(kid);
      return p.el;
    }
    p.json = json;
    if (p.update) {
      try {
        p.update(b);
        return p.el;
      } catch {
        /* drawn anew below */
      }
    }
  }
  const next = make(b, json);
  if (p) {
    p.dispose?.();
    if (p.el.isConnected) swap(p.el, next.el);
  }
  parts.set(b.id, next);
  return next.el;
}

/** Puts an element in another's place, the focus where it was where the new one has the same control. */
function swap(old: HTMLElement, el: HTMLElement) {
  const a = document.activeElement as HTMLElement | null;
  const f = a && old.contains(a) && a.matches(":focus-visible") ? a.dataset.f : undefined;
  old.replaceWith(el);
  if (f) el.querySelector<HTMLElement>(`[data-f="${CSS.escape(f)}"]`)?.focus({ preventScroll: true });
}

/** The blocks into a box that holds nothing else, each element moved only where it isn't in its place, so focus stays. */
export function fill(box: HTMLElement, blocks: Block[]) {
  arrange(box, blocks.map(kid));
}

export function arrange(box: HTMLElement, els: HTMLElement[]) {
  const keep = new Set<Element>(els);
  for (const child of Array.from(box.children)) if (!keep.has(child)) child.remove();
  els.forEach((el, i) => {
    if (box.children[i] !== el) box.insertBefore(el, box.children[i] ?? null);
  });
}

/** Lets go of the parts of blocks a page no longer has. */
export function sweep(ids: Set<string>) {
  for (const [id, p] of parts) if (!ids.has(id)) (p.dispose?.(), parts.delete(id));
}

/** The ids of the blocks a value holds, at any depth. */
export function idsIn(x: unknown, out = new Set<string>()): Set<string> {
  if (Array.isArray(x)) for (const y of x) idsIn(y, out);
  else if (x && typeof x === "object") {
    const o = x as Record<string, unknown>;
    if (typeof o.t === "string" && typeof o.id === "string") out.add(o.id);
    for (const v of Object.values(o)) if (v && typeof v === "object") idsIn(v, out);
  }
  return out;
}

function make(b: Block, json: string): Part {
  let p: Omit<Part, "t" | "json">;
  try {
    p = part(b);
  } catch (e) {
    // a block that can't be drawn is a note in its place, and the rest of the view stands
    p = { el: h("p", "note", `This can't be drawn: ${e instanceof Error ? e.message : String(e)}`) };
  }
  p.el.dataset.block = b.id;
  return { t: b.t, json, ...p };
}

/** Where an element that waits for a call stands: loading in its own shape, live, or failed in its place with a way to try again. */
export function status(s: Status, id: string, shape: Parameters<typeof skeleton>[0] = "lines"): HTMLElement | undefined {
  switch (s.state) {
    case "loading": return skeleton(shape, shape === "tile" ? 1 : 3);
    case "error": return s.error && problem(s.error, () => say.send({ t: "signIn" }), () => say.send({ t: "retry", id }));
  }
  return undefined;
}

/** A pulse that says a stream is open. */
export const live = () => attrs(h("span", "live", h("span", "pulse"), "Live"), { title: "Kept up to date as it changes" });

function part(b: Block): Omit<Part, "t" | "json"> {
  switch (b.t) {
    case "note": return { el: h("p", "note", b.text) };
    case "text": return { el: text(b) };
    case "notice": {
      return {
        el: attrs(h("div", `notice tone-${b.tone}`, icon(toneIcons[b.tone]), h("div", "say", h("span", "sr", tones[b.tone] + ": "), b.title && h("b", "", b.title), md(b.md)), commandBar(b.actions)), { role: b.tone === "critical" ? "alert" : "status" }),
      };
    }
    case "section": return section(b);
    case "tabs": return tabs(b);
    case "stack": case "grid": {
      const box = h("div", "");
      const style = (x: typeof b) => {
        box.className = x.t === "stack" ? `stack ${x.axis}${x.wrap ? " wrap" : ""} d-${x.density} align-${x.align ?? "stretch"} justify-${x.justify ?? "start"}` : `grid d-${x.density} tile-${x.tile}`;
        if (x.t === "grid" && x.columns) box.style.setProperty("--cols", String(x.columns));
      };
      style(b);
      fill(box, b.body);
      return { el: box, update: (x) => (style(x as typeof b), fill(box, (x as typeof b).body)) };
    }
    case "card": {
      const inner = h("div", "card-body");
      const el = h("article", "");
      const draw = (x: Extract<Block, { t: "card" }>) => {
        el.className = `card ${x.emphasis ?? ""}${x.open ? " opens" : ""}`;
        const title = x.title && (x.open ? linkish(x.title, x.open.id) : h("span", "", x.title));
        const head = (x.title || x.icon || x.actions.length) && h("header", "", x.icon && icon(x.icon), h("div", "titles", title && h("h3", "", title), x.summary && h("p", "sub", x.summary)), commandBar(x.actions, true));
        arrange(el, head ? [head, inner] : [inner]);
        fill(inner, x.body);
        inner.hidden = !x.body.length;
      };
      draw(b);
      return { el, update: (x) => draw(x as typeof b) };
    }
    case "split": {
      const el = h("div", "split");
      const panes = new Map<string, { el: HTMLElement; body: HTMLElement }>();
      const draw = (x: Extract<Block, { t: "split" }>) => {
        el.style.setProperty("--panes", x.panes.map((p) => ({ "": "minmax(0, 1fr)", narrow: "minmax(220px, 300px)", medium: "minmax(280px, 40%)", wide: "minmax(320px, 60%)" })[p.width ?? ""] ?? "minmax(0, 1fr)").join(" "));
        const els = x.panes.map((p) => {
          let q = panes.get(p.id);
          if (!q) {
            const body = h("div", "pane-body");
            q = { el: attrs(h("section", "pane", body), { "aria-label": p.title }), body };
            panes.set(p.id, q);
          }
          const head = q.el.querySelector(":scope > h2");
          if (p.title && !head) q.el.prepend(h("h2", "pane-title", p.title));
          else if (head) head.textContent = p.title ?? "";
          fill(q.body, p.body);
          return q.el;
        });
        arrange(el, els);
      };
      draw(b);
      return { el, update: (x) => draw(x as typeof b) };
    }
    case "divider": return { el: b.label ? attrs(h("div", "divider labelled", h("span", "", b.label)), { role: "separator" }) : h("hr", "divider") };
    case "icon": return { el: attrs(h("span", `icon-el tone-${b.tone ?? "neutral"}`, icon(b.icon), b.label && h("span", "", b.label)), { title: b.label }) };
    case "media": {
      if (!b.url) return { el: h("div", `media size-${b.size} missing`, icon("file-media"), h("span", "", b.alt)) };
      const m = document.createElement(b.kind === "image" ? "img" : b.kind);
      m.className = `media size-${b.size}`;
      (m as HTMLImageElement).src = b.url;
      if (b.kind === "image") (m as HTMLImageElement).alt = b.alt;
      else attrs(m, { controls: true, "aria-label": b.alt, preload: "metadata" });
      return { el: m };
    }
    case "command": {
      const bar = commandBar([b.cmd])!;
      bar.className = "command";
      return { el: bar };
    }
    case "input": return inputPart(b);
    case "form": return formPart(b);
    case "view": return subview(b);
    case "collection": return collectionPart(b);
    case "record": return { el: record(b) };
    case "content": return { el: content(b) };
    case "metric": return { el: metric(b) };
    case "show": return { el: show(b) };
    case "embed": return { el: embed(b, kid) };
  }
}

const text = (b: Extract<Block, { t: "text" }>): HTMLElement => {
  const e = md(b.md);
  e.className = `md text-${b.role}`;
  return e;
};

/** A title that runs a command, such as a card's that opens a view. */
export function linkish(label: string, id: string): HTMLElement {
  const a = attrs(h("a", "", label), { href: "#", "data-f": id }) as HTMLAnchorElement;
  a.addEventListener("click", (ev) => (ev.preventDefault(), ev.stopPropagation(), say.send({ t: "run", id })));
  return a;
}

function section(b: Extract<Block, { t: "section" }>): Omit<Part, "t" | "json"> {
  const body = h("div", "section-body");
  const el = h("section", "");
  const draw = (x: typeof b) => {
    el.className = `section ${x.emphasis ?? ""}${x.folds ? " folds" : ""}${x.open ? " open" : ""}`;
    const titles = h("div", "titles", (x.title || x.icon) && h("h2", "", x.icon && icon(x.icon), x.title), x.summary && h("p", "sub", x.summary));
    let head: HTMLElement;
    if (x.folds) {
      const t = attrs(h("button", "fold", icon(x.open ? "chevron-down" : "chevron-right"), titles), { type: "button", "aria-expanded": String(x.open), "data-f": x.id + "#fold" });
      t.addEventListener("click", () => say.send({ t: "fold", id: x.id, open: !x.open }));
      head = h("header", "", t, x.open && commandBar(x.actions, true));
    } else head = h("header", "", titles, commandBar(x.actions, true));
    const old = el.querySelector(":scope > header");
    if (old) swap(old as HTMLElement, head);
    else el.prepend(head);
    if (!body.isConnected) el.append(body);
    if (!(x.title || x.icon || x.summary || x.actions.length || x.folds)) head.remove();
    body.hidden = !x.open;
    fill(body, x.body);
  };
  draw(b);
  return { el, update: (x) => draw(x as typeof b) };
}

function tabs(b: Extract<Block, { t: "tabs" }>): Omit<Part, "t" | "json"> {
  const list = attrs(h("div", "tablist"), { role: "tablist" });
  const panels = h("div", "tabpanels");
  const el = h("div", "tabset", list, panels);
  const uid = "t" + Math.random().toString(36).slice(2, 8);
  let cur = b;
  const choose = (i: number, focus = false) => {
    say.send({ t: "tab", id: cur.id, at: i });
    // Let the selected tab and its contents arrive together.
    if (focus) (list.children[i] as HTMLElement)?.focus();
  };
  const draw = (x: typeof b) => {
    cur = x;
    while (list.children.length > x.tabs.length) (list.lastElementChild!.remove(), panels.lastElementChild!.remove());
    x.tabs.forEach((t, i) => {
      let tab = list.children[i] as HTMLElement | undefined;
      let panel = panels.children[i] as HTMLElement | undefined;
      if (!tab || !panel) {
        tab = attrs(h("button", "tab"), { type: "button", role: "tab", id: `${uid}-${i}`, "aria-controls": `${uid}-p${i}` });
        tab.addEventListener("click", () => choose(i));
        tab.addEventListener("keydown", (ev) => {
          const n = cur.tabs.length;
          const to = ({ ArrowRight: (i + 1) % n, ArrowLeft: (i + n - 1) % n, Home: 0, End: n - 1 } as Record<string, number>)[ev.key];
          if (to !== undefined) (ev.preventDefault(), choose(to, true));
        });
        panel = attrs(h("div", "tabpanel"), { role: "tabpanel", id: `${uid}-p${i}`, "aria-labelledby": `${uid}-${i}` });
        list.append(tab);
        panels.append(panel);
      }
      tab.replaceChildren(...[t.icon && icon(t.icon), h("span", "", t.title)].filter((k): k is HTMLElement => !!k));
      attrs(tab, { "aria-selected": String(i === x.at), tabindex: i === x.at ? 0 : -1 });
      panel.hidden = i !== x.at;
      if (t.body) fill(panel, t.body);
    });
  };
  draw(b);
  return { el, update: (x) => draw(x as typeof b) };
}

function subview(b: Extract<Block, { t: "view" }>): Omit<Part, "t" | "json"> {
  const body = h("div", "view-body");
  const el = h("div", "subview");
  const draw = (x: typeof b) => {
    const s = status(x.status, x.id, "lines");
    arrange(el, [x.actions.length ? h("div", "subview-acts", commandBar(x.actions)) : undefined, s, body].filter((k): k is HTMLElement => !!k));
    fill(body, x.body);
  };
  draw(b);
  return { el, update: (x) => draw(x as typeof b) };
}

// -- What calls answer.

function record(b: Extract<Block, { t: "record" }>): HTMLElement {
  const hd = b.heading;
  const s = status(b.status, b.id, "lines");
  if (b.status.state === "loading" || (!hd && b.status.state === "error")) return h("div", "record", s);
  if (!hd && b.status.state === "done") return h("div", "record", empty("Nothing to show.", "circle-slash"));
  const head = hd && !b.head && h(
    "header", "heading", hd.image ? picture(hd.image) : hd.person ? avatar(hd.person) : undefined,
    h("div", "who", h("h2", "", hd.title ?? ""), hd.subtitle && h("p", "sub", hd.subtitle),
      h("div", "meta", hd.status && badge(hd.status), ...(hd.badges ?? []).map(badge), hd.person && h("span", "person", hd.person), hd.time && time(hd.time))),
    commandBar(b.actions),
  );
  const tiles = b.tiles.length ? h("div", "tiles", ...b.tiles.map((t) => h("div", `tile tone-${t.tone ?? "neutral"}`, h("span", "label", t.label), h("strong", "value", t.text)))) : undefined;
  const groups = b.groups.map((g) => {
    const dl = h("dl", "fields");
    if (g.columns) dl.style.setProperty("--cols", String(g.columns));
    const wide: HTMLElement[] = [];
    for (const f of g.fields) {
      if (f.kind === "block") {
        wide.push(h("section", "field-block", h("h3", "", f.label), kid(f.block)));
        continue;
      }
      const v = ((): HTMLElement => {
        switch (f.kind) {
          case "url": return h("span", "", icon("link-external"), " ", linkOut(f.href, f.text));
          case "image": return picture(f.src, f.label);
          case "id": return h("span", "id-value", h("code", "", f.text), plainButton("", "copy", () => say.send({ t: "copy", text: f.text }), "btn quiet icon-only small", "Copy"));
          case "ref": return linkish(f.text, f.cmd.id);
          case "badge": return badge(f.badge);
          case "value": return tree(f.tree);
        }
      })();
      dl.append(h("div", "field", h("dt", "", f.label), h("dd", "", v)));
    }
    return h("section", "group", g.title && h("h3", "group-title", g.title), dl.children.length ? dl : undefined, ...wide);
  });
  const acts = b.head && b.actions.length ? commandBar(b.actions) : undefined;
  return h("div", `record${b.head ? " at-head" : ""}`, head, s, tiles, ...groups, acts);
}

function linkOut(href: string, text: string): HTMLElement {
  const a = h("a", "", text) as HTMLAnchorElement;
  a.href = href;
  a.addEventListener("click", (ev) => (ev.preventDefault(), say.send({ t: "external", url: href })));
  return a;
}

function content(b: Extract<Block, { t: "content" }>): HTMLElement {
  const s = status(b.status, b.id, "lines");
  const out = b.body ? body(b.body, () => say.send({ t: "save", id: b.id })) : b.status.state === "done" ? empty("Nothing to show.", "file") : undefined;
  const el = h("div", `content${b.stream ? " stream" : ""}`, b.stream && b.status.state === "live" && live(), s, out, commandBar(b.actions));
  if (b.stream) requestAnimationFrame(() => out && (out.scrollTop = out.scrollHeight));
  return el;
}

function metric(b: Extract<Block, { t: "metric" }>): HTMLElement {
  const loading = b.status.state === "loading";
  const share = b.share !== undefined && attrs(h("div", "meter", h("span", "", "")), { role: "meter", "aria-valuemin": 0, "aria-valuemax": 1, "aria-valuenow": b.share, "aria-label": b.label });
  if (share) (share.firstElementChild as HTMLElement).style.width = `${Math.round(b.share! * 100)}%`;
  return h(
    "div", `tile metric tone-${b.tone ?? "neutral"}`, h("span", "label", b.label),
    loading ? h("div", "sk-bar big w60") : b.status.state === "error" ? status(b.status, b.id) : h("strong", "value", b.text ?? "—"),
    share,
  );
}

function show(b: Extract<Block, { t: "show" }>): HTMLElement {
  const s = status(b.status, b.id, b.head ? "table" : "lines");
  const done = b.status.state !== "loading" && b.status.state !== "error";
  let items: HTMLElement | undefined;
  if (b.items.length && b.head) {
    items = h("div", "table-wrap", h("table", "data",
      h("thead", "", h("tr", "", ...b.head.map((c) => attrs(h("th", "", c), { scope: "col" })), b.items.some((i) => i.each.length) && h("th", "", ""))),
      h("tbody", "", ...b.items.map((i) => h("tr", "", ...(i.cells ?? []).map((c) => h("td", "", tree(c))), i.each.length ? h("td", "acts-cell", ...i.each.map(kid)) : undefined)))));
  } else if (b.items.length) {
    items = h("div", `items${b.items.some((i) => i.each.length) ? " flow" : ""}`, ...b.items.map((i) => (i.each.length ? h("div", "item each", i.tree?.k === "fields" && i.tree.f.length ? tree(i.tree) : undefined, ...i.each.map(kid)) : h("div", "item", i.tree && tree(i.tree)))));
  }
  return h("div", "show", b.status.state === "live" && live(), s, items ?? (done ? empty(b.list ? "No items." : "Nothing to show.", "circle-slash") : undefined));
}
