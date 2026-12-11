// What the webview draws values with: plain DOM, built from text nodes and
// elements, never from HTML a view or a hub gave (sparrow.heron.tools.vscode.hub_webview_csp).
import { markdown, safeUrl, when, type MdBlock, type MdInline, type Tone, type Tree } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { BadgeV, BodyV, ProblemV } from "../hub/protocol";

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

export const badge = (b: BadgeV): HTMLElement => h("span", `badge tone-${b.tone}`, b.icon && icon(b.icon), b.text);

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
        const s = h("button", "cmd", icon("save"), "Save…");
        s.addEventListener("click", save);
        e.append(" ", s);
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
      const copy = h("button", "cmd copy", icon("copy"), "Copy") as HTMLButtonElement;
      copy.type = "button";
      copy.addEventListener("click", () => void navigator.clipboard?.writeText(t.v));
      return h("span", "bytes", h(t.v.includes("\n") ? "pre" : "code", "", t.v), " ", h("small", "note", size(t.size)), " ", copy);
    }
  }
}

/** A table: a row of cells for each item, and a last column where an item has more (commands). */
export function table(head: string[], rows: { cells: Kid[]; more?: Kid[] }[]): HTMLElement {
  const more = rows.some((r) => r.more?.length);
  return h(
    "table", "table",
    h("thead", "", h("tr", "", ...head.map((c) => withScope(h("th", "", c))), more && withScope(h("th", "", "Actions")))),
    h("tbody", "", ...rows.map((r) => h("tr", "", ...r.cells.map((c) => h("td", "", c)), more && h("td", "acts", ...(r.more ?? []))))),
  );
}
const withScope = (e: HTMLElement) => (e.setAttribute("scope", "col"), e);

/** What a failed call says, with its code, details and a button to sign in where that helps. */
export function problem(p: ProblemV, signIn: () => void, retry?: () => void): HTMLElement {
  return h(
    "div", "problem", h("p", "", icon("error"), " ", h("b", "", p.title), " ", h("code", "", [p.status, p.code].filter(Boolean).join(" "))),
    p.detail && h("p", "", p.detail),
    p.details && h("div", "", h("b", "", p.details.title), tree(p.details.tree)),
    p.signIn && Object.assign(h("button", "cmd intent-primary", icon("sign-in"), "Sign In"), { onclick: signIn }),
    !p.signIn && retry && Object.assign(h("button", "cmd", icon("refresh"), "Try again"), { onclick: retry }),
  );
}

export const tones: Record<Tone, string> = { neutral: "Note", info: "Info", positive: "Success", caution: "Warning", critical: "Problem" };
export const toneIcons: Record<Tone, string> = { neutral: "note", info: "info", positive: "pass", caution: "warning", critical: "error" };
