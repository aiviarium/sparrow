// What a webview draws for what view.js plans: nodes and the values they read become the plain blocks of protocol.ts.
// Nothing here makes a call or touches VS Code, so the tests compare these blocks for given views and results.
import {
  controlOf, itemsOf, kind, lookupOf, markdown, members, problem, shape, title, valueTitle, when,
  type Badge, type Body, type Control, type Entry, type Facet, type FormEntry, type Lookup, type Model, type Node, type RecordView, type Schema,
} from "../../../../../go/cmd/sparrow/shell/view.js";
import { codicon, commandIcon } from "./icons";
import type { BadgeV, BodyV, ChoiceV, Cmd, EntryFieldV, HeadingV, ProblemV, Spec } from "./protocol";
import { Problem } from "./transport";
import type { Scope } from "./session";

/** The node a command's id names, with what the session runs it with. */
export interface Registered {
  node: Node;
  scope: Scope;
}

/**
 * A command node as the webview draws it, kept in `reg` under its id so the host runs the node it was drawn from.
 * Only `action`, `form`, `link` and `menu` nodes are commands; any other is none.
 */
export function cmdOf(n: Node, id: string, reg: Map<string, Registered>, scope: Scope): Cmd | undefined {
  switch (n.t) {
    case "action": case "form":
      id = scope.s.controlId(scope, n, id);
      reg.set(id, { node: n, scope });
      return {
        id, kind: n.t, label: n.label, icon: n.emphasis === "quiet" && !n.icon ? undefined : commandIcon(n.icon, n.me?.effect), emphasis: n.emphasis,
        ...(n.menu ? { menu: true } : {}), ...(n.enabled ? {} : { disabled: true }),
      };
    case "link":
      id = scope.s.controlId(scope, n, id);
      reg.set(id, { node: n, scope });
      return {
        id, kind: "link", label: n.label, icon: n.icon ? codicon(n.icon) : n.url ? "link-external" : undefined, emphasis: n.emphasis,
        ...(n.menu ? { menu: true } : {}), ...(n.url ? { url: n.url } : {}),
      };
    case "menu": {
      const items = cmdsOf(n.items, id, reg, scope);
      return { id, kind: "menu", label: n.label, icon: n.icon ? codicon(n.icon) : undefined, emphasis: n.emphasis, items };
    }
  }
  return undefined;
}

/** The commands among nodes, each by its slot under `prefix`. */
export function cmdsOf(nodes: Node[], prefix: string, reg: Map<string, Registered>, scope: Scope): Cmd[] {
  return nodes.flatMap((n, i) => cmdOf(n, `${prefix}/${n.slot ?? "c" + i}`, reg, scope) ?? []);
}

export const badgeV = (b: Badge): BadgeV => ({ text: b.text, tone: b.tone, ...(b.icon ? { icon: codicon(b.icon) } : {}) });

/** What a failed call says: the status's title, code, message and details, and whether a sign-in may help. */
export function problemV(m: Model | undefined, f: Facet | undefined, e: unknown): ProblemV {
  if (!(e instanceof Problem)) return { title: "Error", detail: e instanceof Error ? e.message : String(e) };
  const p = problem(m ?? { schemas: {}, facets: {} }, f, e.problem);
  return { ...p, ...(p.code === "unauthenticated" || p.status === 401 ? { signIn: true } : {}) };
}

export const timeV = (t: string | undefined) => (t === undefined ? undefined : when(t));

/** The parts of an entry, without its commands and what it holds. */
export const entryParts = (e: Entry) => ({
  ...(e.body ? { body: bodyV(e.body) } : {}),
  key: e.key ?? e.title, title: e.title, ...(e.subtitle ? { subtitle: e.subtitle } : {}), ...(e.summary ? { summary: e.summary } : {}),
  ...(e.status ? { status: badgeV(e.status) } : {}), ...(e.time ? { time: timeV(e.time) } : {}), ...(e.person ? { person: e.person } : {}),
  ...(e.image ? { image: e.image } : {}), ...(e.badges?.length ? { badges: e.badges.map(badgeV) } : {}), ...(e.cells ? { cells: e.cells } : {}),
});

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

// -- Forms: how each entry asks, from the JSON Schema of its type.

const help = (m: Model, s: Schema): string | undefined => s.description ?? shape(m, s).description;
const num = (x: unknown): number | undefined => (x === undefined || x === null || Number.isNaN(Number(x)) ? undefined : Number(x));
const deepest = 5; // a type that holds itself, drawn this deep, is asked for as JSON below
const textControls: string[] = ["multiline", "markdown", "code", "secret", "date", "time", "date_time"];
const bytesControls: string[] = ["hex", "text", "multiline", "markdown", "code", "secret"];
type TextControl = Extract<Spec, { k: "input" }>["control"];
type BytesControl = Extract<Spec, { k: "bytes" }>["control"];

/**
 * How an entry of a type asks: by its `control` where the view names one, else by the type and its description.
 * `look` gives the key an entry of a key at `at`, the steps to it from the entry, asks for its things with
 * (key_options): `/` and a member's name for a field or a variant, `/*` for a list's item, `/*k` and `/*v` for a
 * map's key and value. `range` is the least, greatest and step of a slider where the view gives them.
 */
export function specOf(m: Model, s: Schema, control?: Control, depth = 0, look?: (s: Schema, at: string) => string | undefined, at = "", range?: { min?: unknown; max?: unknown; step?: unknown }): Spec {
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
    case "number": {
      const min = num(range?.min) ?? num(u.minimum);
      const max = num(range?.max) ?? num(u.maximum);
      if ((control ?? "") === "slider" && min !== undefined && max !== undefined) return { k: "slider", min, max, ...(num(range?.step) ? { step: num(range?.step) } : {}) };
      return { k: "input", control: "number", integer: u.type === "integer", ...(min === undefined ? {} : { min }), ...(max === undefined ? {} : { max }) };
    }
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

/** The values a `choices` offers, each with its label and icon. */
export const choicesV = (choices: { value: unknown; label: string; icon?: string }[]): ChoiceV[] =>
  choices.map((c) => ({ title: c.label, value: c.value, ...(c.icon ? { icon: codicon(c.icon) } : {}) }));

/**
 * The entries of a form or a collection's filters: how each asks and what it starts with; `options` hold the things a
 * view's `options` give, by entry name, several for a list (form_options).
 */
export function entryFields(m: Model, f: Facet | undefined, entries: FormEntry[], start: Record<string, unknown> = {}, options: Record<string, ChoiceV[]> = {}): EntryFieldV[] {
  return entries.map((e) => {
    // The key an entry of a key inside it asks with: its own name, and the steps from it (key_options).
    const look = (s: Schema, at: string) => (at ? (f && lookupOf(m, f, s) ? e.name + at : undefined) : e.lookup ? e.name : undefined);
    const many = kind(shape(m, e.schema)) === "list";
    const spec: Spec = options[e.name]
      ? { k: "choice", options: options[e.name], ...(many ? { many: true } : {}) }
      : e.choices
        ? { k: "choice", options: choicesV(e.choices), ...(many ? { many: true } : {}) }
        : specOf(m, e.schema, e.control, 0, look);
    const initial = e.state !== undefined && e.stateValue !== undefined ? e.stateValue : start[e.name];
    return {
      ...(e.parameters ? { parameters: { ...e.parameters, alternatives: e.parameters.alternatives.map((a) => ({ ...a, schema: specOf(m, a.schema) })) } } : {}),
      name: e.name, label: e.label, ...(e.help ? { help: e.help } : {}), ...(e.placeholder ? { placeholder: e.placeholder } : {}), required: e.required, spec,
      ...(initial === undefined ? {} : { initial }), ...(e.step === undefined ? {} : { step: e.step }), ...(e.state !== undefined ? { bound: true } : {}),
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
