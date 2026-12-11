// What a webview draws for what view.js resolves: nodes and the values they
// read become the plain blocks of protocol.ts. Nothing here makes a call or
// touches VS Code, so the tests compare these blocks for given views and results.
import {
  controlOf, itemsOf, kind, lookupOf, markdown, members, problem, shape, title, valueTitle, when,
  type Badge, type Body, type Control, type Entry, type Facet, type FormEntry, type FormNode, type LinkNode, type Lookup, type Model, type Node, type RecordView, type Schema,
} from "../../../../../go/cmd/sparrow/shell/view.js";
import { codicon, commandIcon } from "./icons";
import type { BadgeV, Block, BodyV, CommandV, EntryFieldV, EntryV, FieldV, HeadingV, ProblemV, Spec } from "./protocol";
import { Problem } from "./transport";

/** The commands of one block: each gets an id the webview names it by, and the node the host runs for it. */
export class Commands {
  readonly nodes = new Map<string, FormNode | LinkNode>();
  constructor(private readonly prefix: string) {}

  add(n: FormNode | LinkNode, scope = ""): CommandV {
    const id = `${this.prefix}${scope}#${this.nodes.size}`;
    this.nodes.set(id, n);
    if (n.t === "link") return { id, kind: "link", label: n.label, icon: n.icon ? codicon(n.icon) : "arrow-right", intent: "normal" };
    return { id, kind: n.t, label: n.label, icon: commandIcon(n.icon, n.me.effect), intent: n.intent };
  }

  /** The commands among nodes; a note or any other node isn't one. */
  all(nodes: Node[], scope = ""): CommandV[] {
    return nodes.flatMap((n) => (n.t === "form" || n.t === "action" || n.t === "link" ? [this.add(n, scope)] : []));
  }
}

export const badgeV = (b: Badge): BadgeV => ({ text: b.text, tone: b.tone, ...(b.icon ? { icon: codicon(b.icon) } : {}) });

/** What a failed call says: the status's title, code, message and details, and whether a sign-in may help. */
export function problemV(m: Model | undefined, f: Facet | undefined, e: unknown): ProblemV {
  if (!(e instanceof Problem)) return { title: "Error", detail: e instanceof Error ? e.message : String(e) };
  const p = problem(m ?? { schemas: {}, facets: {} }, f, e.problem);
  return { ...p, ...(p.code === "unauthenticated" || p.status === 401 ? { signIn: true } : {}) };
}

const timeV = (t: string | undefined) => (t === undefined ? undefined : when(t));

/** An entry of a collection; the commands of its actions are made by `cmds`, the entry's key naming where they stand. */
export function entryV(e: Entry, cmds: Commands, children?: EntryV[]): EntryV {
  return {
    key: e.key ?? e.title, title: e.title, subtitle: e.subtitle, summary: e.summary, status: e.status && badgeV(e.status), time: timeV(e.time), person: e.person,
    image: e.image, badges: e.badges?.map(badgeV), cells: e.cells, open: e.open?.t === "link", actions: cmds.all(e.actions, "/" + (e.key ?? e.title)),
    ...(children ? { children } : {}),
  };
}

export function headingV(h: RecordView["heading"]): HeadingV {
  return { ...h, status: h.status && badgeV(h.status), time: timeV(h.time), badges: h.badges?.map(badgeV) };
}

export function bodyV(b: Body): BodyV {
  const base = { type: b.type, size: b.size };
  switch (b.kind) {
    case "markdown": return { ...base, kind: "markdown", md: markdown(b.text) };
    case "image": return { ...base, kind: "image", src: b.src };
    case "binary": return { ...base, kind: "binary" };
    default: return { ...base, kind: b.kind, text: b.text };
  }
}

/** A record's fields, by what each is for. `block` builds the block of a field that holds a collection or a body. */
export function fieldsV(g: RecordView["groups"][number], cmds: Commands, block: (n: Node) => Block): FieldV[] {
  return g.fields.map((f): FieldV => {
    switch (f.kind) {
      case "content": case "collection": return { label: f.label, kind: f.kind, block: block(f.node) };
      case "url": return { label: f.label, kind: "url", href: f.href };
      case "image": return { label: f.label, kind: "image", src: f.src };
      case "id": return { label: f.label, kind: "id", text: f.text };
      case "ref": return { label: f.label, kind: "ref", text: f.text, command: cmds.add(f.link) };
      case "badge": return { label: f.label, kind: "badge", badge: badgeV(f.badge) };
      case "value": return { label: f.label, kind: "value", tree: f.tree };
    }
  });
}

// -- Forms: how each entry asks, from the JSON Schema of its type.

const help = (m: Model, s: Schema): string | undefined => s.description ?? shape(m, s).description;
const num = (x: unknown): number | undefined => (x === undefined || Number.isNaN(Number(x)) ? undefined : Number(x));
const deepest = 5; // a type that holds itself, drawn this deep, is asked for as JSON below
const textControls: string[] = ["multiline", "markdown", "code", "secret", "date", "time", "date_time"];
const bytesControls: string[] = ["hex", "text", "multiline", "markdown", "code", "secret"];
type TextControl = Extract<Spec, { k: "input" }>["control"];
type BytesControl = Extract<Spec, { k: "bytes" }>["control"];

/**
 * How an entry of a type asks: by its `control` where the view names one, else by the type and its description.
 * `look` gives the key an entry of a key at `at`, the steps to it from the entry, asks for its things with
 * (key_options): `/` and a member's name for a field or a variant, `/*` for a list's item, `/*k` and `/*v` for a
 * map's key and value.
 */
export function specOf(m: Model, s: Schema, control?: Control, depth = 0, look?: (s: Schema, at: string) => string | undefined, at = ""): Spec {
  const u = shape(m, s);
  if (depth > deepest) return { k: "json" };
  const sub = (c: Schema, step: string) => specOf(m, c, undefined, depth + 1, look, at + step);
  const key = look?.(s, at);
  if (key !== undefined && (kind(u) === "text" || kind(u) === "number")) return { k: "input", control: kind(u) === "number" ? "number" : "text", ...(u.type === "integer" ? { integer: true } : {}), lookup: key };
  switch (kind(u)) {
    case "unit": return { k: "unit" };
    case "bool": return { k: "toggle" };
    case "bytes": {
      const c = control ?? controlOf(m, s);
      return c && bytesControls.includes(c) ? { k: "bytes", control: c as BytesControl } : { k: "file" };
    }
    case "enum": return { k: "choice", options: u.enum.map((v: string) => ({ title: valueTitle(u, v), value: v })) };
    case "number": return { k: "input", control: "number", integer: u.type === "integer", min: num(u.minimum), max: num(u.maximum) };
    case "text": {
      const c = control ?? controlOf(m, s);
      return { k: "input", control: c && textControls.includes(c) ? (c as TextControl) : "text" };
    }
    case "struct":
      return { k: "struct", fields: members(m, u).map(([name, , c]) => ({ name, label: title(c, name), help: help(m, c), required: u.required.includes(name), spec: sub(c, "/" + name) })) };
    case "union": return { k: "union", variants: members(m, u).map(([name, , c]) => ({ name, label: title(c, name), help: help(m, c), spec: sub(c, "/" + name) })) };
    case "list": return { k: "list", item: sub(itemsOf(m, s), "/*"), max: u.maxItems };
    case "map": {
      const pairs = !!u.items;
      const [ks, vs] = pairs ? u.items.prefixItems : [{ type: "string" }, u.additionalProperties];
      return { k: "map", key: sub(ks, "/*k"), value: sub(vs, "/*v"), pairs, max: u.maxItems };
    }
  }
  return { k: "json" };
}

/** The entries of a form: how each asks and what it starts with; `choices` hold the things a view's `options` give, by entry name, several for a list (form_options). */
export function entryFields(m: Model, node: Pick<FormNode, "entries" | "f">, start: Record<string, unknown> = {}, choices: Record<string, { title: string; value: unknown }[]> = {}): EntryFieldV[] {
  return node.entries.map((e: FormEntry) => {
    // The key an entry of a key inside it asks with: its own name, and the steps from it (key_options).
    const look = (s: Schema, at: string) => (at ? (node.f && lookupOf(m, node.f, s) ? e.name + at : undefined) : e.lookup ? e.name : undefined);
    const spec: Spec = choices[e.name]
      ? { k: "choice", options: choices[e.name], ...(kind(shape(m, e.schema)) === "list" ? { many: true } : {}) }
      : specOf(m, e.schema, e.control, 0, look);
    return {
      name: e.name, label: e.label, help: e.help, required: e.required, spec,
      ...(start[e.name] === undefined ? {} : { initial: start[e.name] }), ...(e.head ? { head: true } : {}),
    };
  });
}

/** The lookup of the entry of a key a form's key names: an entry's own, or that of the part the steps after its name reach (specOf). */
export function lookupAt(m: Model, f: Facet | undefined, entries: FormEntry[], key: string): Lookup | undefined {
  const cut = key.indexOf("/");
  const e = entries.find((y) => y.name === (cut < 0 ? key : key.slice(0, cut)));
  if (!e || cut < 0) return e?.lookup;
  let s: Schema | undefined = e.schema;
  for (const step of key.slice(cut + 1).split("/")) {
    if (!s) return undefined;
    const u = shape(m, s);
    if (step === "*") s = kind(u) === "list" ? itemsOf(m, s) : undefined;
    else if (step === "*k" || step === "*v") s = kind(u) !== "map" ? undefined : u.items ? u.items.prefixItems[step === "*k" ? 0 : 1] : step === "*k" ? { type: "string" } : u.additionalProperties;
    else s = members(m, u).find(([name]) => name === step)?.[2];
  }
  return s && f ? lookupOf(m, f, s) : undefined;
}

