// What the webview draws values with: plain DOM, built from text nodes and
// elements, never from HTML a view or a hub gave (sparrow.heron.tools.vscode.hub_webview_csp).
import { markdown, safeUrl, when, type MdBlock, type MdInline, type Tone, type Tree } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { BadgeV, BodyV, Cmd, FromWebview, ProblemV } from "../hub/protocol";
import { fallbackIcon } from "../hub/icons";

export type Kid = Node | string | false | null | undefined;

/** An element of a class with its children. */
export function h(tag: string, cls?: string, ...kids: Kid[]): HTMLElement {
  const e = document.createElement(tag);
  if (cls) e.className = cls;
  e.append(...kids.filter((k): k is Node | string => !!k || k === ""));
  return e;
}

export const icon = (name: string): HTMLElement => {
  const e = h("span", `codicon codicon-${name}`);
  e.setAttribute("aria-hidden", "true");
  return e;
};

export const spinner = () => icon("loading codicon-modifier-spin");

/** What the page says to the host; set by the script. */
export const say: { send(m: FromWebview): void } = { send: () => undefined };

/** An element with attributes, for what `h` can't say. */
export function attrs<E extends HTMLElement>(e: E, a: Record<string, string | number | boolean | undefined>): E {
  for (const [k, v] of Object.entries(a)) if (v !== undefined && v !== false) e.setAttribute(k, v === true ? "" : String(v));
  return e;
}

/** A button of the page's own, not a view's command. */
export function plainButton(label: string, ico: string | undefined, on: (ev: MouseEvent) => void, cls = "btn secondary", tip?: string): HTMLButtonElement {
  const b = h("button", cls, ico && icon(ico), label && h("span", "label", label)) as HTMLButtonElement;
  b.type = "button";
  if (!label && tip) attrs(b, { "aria-label": tip, title: tip });
  else if (tip) b.title = tip;
  b.addEventListener("click", (ev) => {
    ev.stopPropagation();
    on(ev);
  });
  return b;
}

/** A command as a button by its emphasis: a menu opens its items, a link that leaves the editor says so. `compact` draws an icon with the label as its tooltip. */
export function button(c: Cmd, compact = false): HTMLButtonElement {
  const small = (compact || c.emphasis === "quiet") && !!c.icon && c.icon !== fallbackIcon;
  const b = h(
    "button", `btn ${c.emphasis}${small ? " icon-only" : ""}${c.running ? " running" : ""}`,
    c.running ? spinner() : c.icon && icon(c.icon), !small && h("span", "label", c.label),
    c.kind === "menu" && !small && icon("chevron-down"), c.url && !small && icon("link-external"),
  ) as HTMLButtonElement;
  b.type = "button";
  b.dataset.f = c.id;
  b.disabled = !!c.disabled || !!c.running;
  if (small) attrs(b, { "aria-label": c.label, title: c.label });
  else if (c.url) b.title = c.url;
  if (c.kind === "menu") {
    attrs(b, { "aria-haspopup": "menu", "aria-expanded": "false" });
    b.addEventListener("click", (ev) => (ev.stopPropagation(), menu(b, c.items ?? [])));
  } else b.addEventListener("click", (ev) => (ev.stopPropagation(), say.send({ t: "run", id: c.id })));
  return b;
}

/** The commands of a place in a row: those of a menu of more in one behind `…`, the others as buttons. */
export function commandBar(cmds: Cmd[], compact = false, cls = "acts"): HTMLElement | undefined {
  if (!cmds.length) return undefined;
  const more = cmds.filter((c) => c.menu);
  const shown = cmds.filter((c) => !c.menu);
  const bar = h("div", cls, ...shown.map((c) => button(c, compact)));
  attrs(bar, { role: "toolbar" });
  if (more.length) bar.append(button({ id: "", kind: "menu", label: "More Actions…", icon: "ellipsis", emphasis: "quiet", items: more }, true));
  return bar;
}

let openMenu: { el: HTMLElement; from: HTMLElement; close(): void } | undefined;

/** A menu of commands under the button that opened it, moved through with the arrow keys and closed with Escape. */
export function menu(from: HTMLElement, items: Cmd[] | { label: string; icon?: string; on(): void; current?: boolean; danger?: boolean; disabled?: boolean }[]): void {
  const again = openMenu?.from === from;
  openMenu?.close();
  if (again) return;
  const list = h("div", "menu");
  attrs(list, { role: "menu" });
  const entries = items.map((x) => {
    const c = "kind" in x ? x : undefined;
    const label = x.label;
    const run = c ? () => say.send({ t: "run", id: c.id }) : (x as { on(): void }).on;
    const danger = c ? c.emphasis === "danger" : (x as { danger?: boolean }).danger;
    const disabled = c ? c.disabled || c.running : (x as { disabled?: boolean }).disabled;
    const current = !c && (x as { current?: boolean }).current;
    const b = h("button", `item${danger ? " danger" : ""}${current ? " current" : ""}`, icon(x.icon ?? (current ? "check" : "blank")), h("span", "", label), c?.url && icon("link-external")) as HTMLButtonElement;
    b.type = "button";
    b.disabled = !!disabled;
    attrs(b, { role: "menuitem", tabindex: -1 });
    b.addEventListener("click", (ev) => {
      ev.stopPropagation();
      close();
      if (c?.kind === "menu") return menu(from, c.items ?? []);
      run();
    });
    return b;
  });
  list.append(...entries);
  (from.closest("dialog") ?? document.body).append(list);
  const r = from.getBoundingClientRect();
  const w = Math.max(list.offsetWidth, 180);
  list.style.minWidth = `${Math.max(r.width, 180)}px`;
  list.style.left = `${Math.max(4, Math.min(r.left, window.innerWidth - w - 4))}px`;
  const below = r.bottom + list.offsetHeight + 4 < window.innerHeight;
  list.style.top = `${below ? r.bottom + 2 : Math.max(4, r.top - list.offsetHeight - 2)}px`;
  from.setAttribute("aria-expanded", "true");
  const live = entries.filter((b) => !b.disabled);
  live[0]?.focus();
  const keys = (ev: KeyboardEvent) => {
    const at = live.indexOf(document.activeElement as HTMLButtonElement);
    const to = { ArrowDown: at + 1, ArrowUp: at - 1, Home: 0, End: live.length - 1 }[ev.key];
    if (to !== undefined) {
      ev.preventDefault();
      live[(to + live.length) % live.length]?.focus();
    } else if (ev.key === "Escape" || ev.key === "Tab") {
      ev.preventDefault();
      ev.stopPropagation();
      close();
      from.focus();
    }
  };
  const away = (ev: Event) => {
    if (!list.contains(ev.target as Node) && !from.contains(ev.target as Node)) close();
  };
  list.addEventListener("keydown", keys);
  document.addEventListener("mousedown", away, true);
  window.addEventListener("blur", close);
  function close() {
    list.remove();
    from.setAttribute("aria-expanded", "false");
    document.removeEventListener("mousedown", away, true);
    window.removeEventListener("blur", close);
    if (openMenu?.el === list) openMenu = undefined;
  }
  openMenu = { el: list, from, close };
}

/** Never leave a menu of commands behind when its row goes away. */
export function checkMenu() {
  if (openMenu && (!openMenu.from.isConnected || openMenu.from.closest("[hidden]"))) openMenu.close();
}

/** Grey shapes where what a call answers will be, in the shape it will have. */
export function skeleton(shape: "rows" | "cards" | "lines" | "tile" | "board" | "table", n = 3): HTMLElement {
  const one = () => {
    switch (shape) {
      case "cards": return h("div", "sk sk-card", h("div", "sk-bar w60"), h("div", "sk-bar w90"), h("div", "sk-bar w40"));
      case "tile": return h("div", "sk sk-tile", h("div", "sk-bar w40"), h("div", "sk-bar big w60"));
      case "lines": return h("div", "sk-bar w" + [90, 75, 85, 60][Math.floor(Math.random() * 4)]);
      case "table": return h("div", "sk sk-row", h("div", "sk-bar w30"), h("div", "sk-bar w20"), h("div", "sk-bar w25"));
      default: return h("div", "sk sk-row", h("div", "sk-dot"), h("div", "sk-col", h("div", "sk-bar w50"), h("div", "sk-bar w30")));
    }
  };
  const box =
    shape === "board"
      ? h("div", "skeleton board", ...Array.from({ length: 3 }, () => h("div", "sk-lane", h("div", "sk-bar w40"), skeleton("cards", 2))))
      : h("div", `skeleton ${shape}`, ...Array.from({ length: n }, one));
  attrs(box, { "aria-busy": "true", "aria-label": "Loading" });
  return box;
}

/** An empty place, said in words with an icon, and what to do about it. */
export function empty(text: string, ico = "inbox", ...acts: (HTMLElement | undefined)[]): HTMLElement {
  return h("div", "empty", icon(ico), h("p", "", text), ...acts);
}

/** What the page asks of the host; set by the script: to open a link outside the editor, and a view a reference leads to. */
export const to: { open(url: string): void; goto(t: Extract<Tree, { k: "ref" }>["to"]): void } = { open: () => undefined, goto: () => undefined };

/** A link the host opens outside the editor. */
export function link(href: string, ...kids: Kid[]): HTMLElement {
  const a = h("a", "", ...kids) as HTMLAnchorElement;
  const safe = safeUrl(href);
  if (safe) {
    a.href = safe;
    a.addEventListener("click", (ev) => {
      ev.preventDefault();
      to.open(safe);
    });
  }
  return a;
}

/** An image the page may show: only one that's data the host or the view handed over. */
const picture = (src: string, alt = ""): HTMLElement => {
  const safe = safeUrl(src, true);
  if (safe?.startsWith("data:")) {
    const i = h("img", "picture") as HTMLImageElement;
    i.src = safe;
    i.alt = alt;
    return i;
  }
  return safe ? link(safe, icon("file-media"), alt || "Image") : h("span", "note", alt || "Image");
};
export { picture };

export const badge = (b: BadgeV): HTMLElement => h("span", `badge tone-${b.tone}`, b.icon ? icon(b.icon) : b.tone !== "neutral" && h("span", "dot"), b.text);

export function time(t: { text: string; full: string }): HTMLElement {
  const e = h("time", "time", t.text);
  e.title = t.full;
  return e;
}

// -- CommonMark as the blocks of view.js's `markdown`.

function inline(i: MdInline): Kid {
  switch (i.t) {
    case "text": return i.text;
    case "em": return h("em", "", ...i.c.map(inline));
    case "strong": return h("strong", "", ...i.c.map(inline));
    case "del": return h("del", "", ...i.c.map(inline));
    case "code": return h("code", "", i.text);
    case "br": return h("br");
    case "a": return link(i.href, ...i.c.map(inline));
    case "img": return picture(i.src, i.alt);
  }
}

export function md(blocks: MdBlock[]): HTMLElement {
  const one = (b: MdBlock): HTMLElement => {
    switch (b.t) {
      case "p": return h("p", "", ...b.c.map(inline));
      case "h": return h(`h${Math.min(Math.max(b.level, 1), 6) + 1}`, "md-h", ...b.c.map(inline));
      case "ul": case "ol": {
        const l = h(b.t, b.tight ? "tight" : "", ...b.items.map((it) => h("li", "", ...it.map(one))));
        if (b.t === "ol" && b.start !== undefined) l.setAttribute("start", String(b.start));
        return l;
      }
      case "quote": return h("blockquote", "", ...b.c.map(one));
      case "code": return h("pre", "code", h("code", "", b.text));
      case "hr": return h("hr");
    }
  };
  return h("div", "md", ...blocks.map(one));
}

// -- HTML, as the elements an allow-list names and nothing else.

const keep = new Set("p br hr h1 h2 h3 h4 h5 h6 ul ol li strong b em i u s del code pre blockquote a img table thead tbody tr th td span div dl dt dd sub sup small".split(" "));
const drop = new Set(["script", "style", "iframe", "object", "embed", "template", "noscript", "svg", "math", "form", "input", "button", "textarea", "select", "link", "meta", "base"]);

/** Draws HTML into the elements of an allow-list: no attributes but a safe link's, a data image's and a cell's span. */
export function safeHtml(source: string): HTMLElement {
  const doc = new DOMParser().parseFromString(source, "text/html"); // an inert document: nothing in it runs or loads
  const copy = (from: Node, into: HTMLElement) => {
    for (const n of Array.from(from.childNodes)) {
      if (n.nodeType === Node.TEXT_NODE) into.append(n.textContent ?? "");
      else if (n instanceof Element) {
        const tag = n.tagName.toLowerCase();
        if (drop.has(tag)) continue;
        if (!keep.has(tag)) {
          copy(n, into); // its text and children, not the element
          continue;
        }
        let out: HTMLElement;
        if (tag === "a") out = link(n.getAttribute("href") ?? "");
        else if (tag === "img") {
          into.append(picture(n.getAttribute("src") ?? "", n.getAttribute("alt") ?? ""));
          continue;
        } else out = document.createElement(tag);
        if ((tag === "td" || tag === "th") && /^\d{1,3}$/.test(n.getAttribute("colspan") ?? "")) out.setAttribute("colspan", n.getAttribute("colspan")!);
        copy(n, out);
        into.append(out);
      }
    }
  };
  const root = h("div", "html");
  copy(doc.body, root);
  return root;
}

/** A body by its media type: Markdown and HTML drawn, images shown, text as it is, and the rest as a size. */
export function body(b: BodyV | { type: string; kind: "markdown" | "html" | "text" | "image" | "binary"; size: number; text?: string; src?: string }, save?: () => void): HTMLElement {
  switch (b.kind) {
    case "markdown": return md("md" in b && b.md ? b.md : markdown(b.text ?? ""));
    case "html": return safeHtml(b.text ?? "");
    case "text": return h("pre", "code", b.text ?? "");
    case "image": return picture(b.src ?? "", b.type);
    case "binary": {
      const e = h("div", "binary", icon("file-binary"), `${b.type}, ${size(b.size)}`);
      if (save) {
        e.append(" ", plainButton("Save…", "save", save));
      }
      return e;
    }
  }
}

export function size(n: number): string {
  if (n < 1024) return `${n} bytes`;
  const u = ["KiB", "MiB", "GiB", "TiB"];
  let i = -1;
  do (n /= 1024), i++;
  while (n >= 1024 && i < u.length - 1);
  return `${n.toFixed(1)} ${u[i]}`;
}

// -- A value drawn by its type.

/** The badge a value with a tone is drawn as: an enum value's text, or a union variant's title. */
export const toned = (t: Tree): BadgeV | undefined => ((t.k === "text" || t.k === "variant") && t.tone ? { text: t.k === "text" ? t.v : t.title, tone: t.tone } : undefined);

export function tree(t: Tree): HTMLElement {
  switch (t.k) {
    case "none": return h("span", "note", "—");
    case "text": return toned(t) ? badge(toned(t)!) : h("span", "", t.v);
    case "time": {
      const w = when(t.v);
      return time(w);
    }
    case "content": return body({ type: t.c.type, kind: t.c.kind, size: t.c.size, ...("text" in t.c ? { text: t.c.text } : {}), ...("src" in t.c ? { src: t.c.src } : {}) });
    case "fields": return h("dl", "fields", ...t.f.flatMap(([k, v]) => [h("dt", "", k), h("dd", "", tree(v))]));
    case "variant": return h("span", "variant", toned(t) ? badge(toned(t)!) : h("b", "", t.title), " ", tree(t.v));
    case "list": return t.items.length ? h("ul", "values", ...t.items.map((x) => h("li", "", tree(x)))) : h("span", "note", "No items");
    case "table": return t.rows.length ? table(t.head, t.rows.map((r) => ({ cells: r.map(tree) }))) : h("span", "note", "No items");
    case "map": return t.entries.length ? h("dl", "fields", ...t.entries.flatMap(([k, v]) => [h("dt", "", tree(k)), h("dd", "", tree(v))])) : h("span", "note", "No entries");
    case "ref": {
      const a = h("a", "ref", t.v) as HTMLAnchorElement;
      a.href = "#";
      a.addEventListener("click", (ev) => (ev.preventDefault(), to.goto(t.to)));
      return a;
    }
    case "bytes": {
      const copy = plainButton("", "copy", () => say.send({ t: "copy", text: t.v }), "btn quiet icon-only", "Copy");
      return h("span", "bytes", h(t.v.includes("\n") ? "pre" : "code", "", t.v), " ", h("small", "note", size(t.size)), " ", copy);
    }
  }
}

/** A table: a row of cells for each item, and a last column where an item has more (commands). */
export function table(head: string[], rows: { cells: Kid[]; more?: Kid[] }[]): HTMLElement {
  const more = rows.some((r) => r.more?.length);
  return h(
    "table", "data",
    h("thead", "", h("tr", "", ...head.map((c) => withScope(h("th", "", c))), more && withScope(h("th", "", "Actions")))),
    h("tbody", "", ...rows.map((r) => h("tr", "", ...r.cells.map((c) => h("td", "", c)), more && h("td", "acts", ...(r.more ?? []))))),
  );
}
const withScope = (e: HTMLElement) => (e.setAttribute("scope", "col"), e);

/** What a failed call says, with its code, details and a button to sign in where that helps. */
export function problem(p: ProblemV, signIn: () => void, retry?: () => void): HTMLElement {
  const code = [p.status, p.code].filter(Boolean).join(" ");
  const box = h(
    "div", "problem", icon("error"),
    h("div", "say", h("p", "", h("b", "", p.title), code && h("code", "code-tag", code)), p.detail && h("p", "detail", p.detail),
      p.details && h("details", "", h("summary", "", p.details.title), tree(p.details.tree))),
    h("div", "acts", p.signIn && plainButton("Sign In", "sign-in", signIn, "btn primary"), !p.signIn && retry && plainButton("Try Again", "refresh", retry)),
  );
  attrs(box, { role: "alert" });
  return box;
}

export const tones: Record<Tone, string> = { neutral: "Note", info: "Info", positive: "Success", caution: "Warning", critical: "Problem" };
export const toneIcons: Record<Tone, string> = { neutral: "info", info: "info", positive: "pass-filled", caution: "warning", critical: "error" };

/** The initials of a person, drawn as an avatar. */
export function avatar(name: string): HTMLElement {
  const words = name.trim().split(/\s+/);
  const text = (words.length > 1 ? words[0][0] + words[words.length - 1][0] : name.slice(0, 2)).toUpperCase();
  let hash = 0;
  for (const c of name) hash = (hash * 31 + c.charCodeAt(0)) >>> 0;
  const e = h("span", `avatar hue-${hash % 6}`, text);
  attrs(e, { title: name, "aria-hidden": "true" });
  return e;
}
