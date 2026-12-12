// What pressing a command does (sparrow.heron.tools.vscode.hub_native_dialogs): a link opens its
// view; an action or a form asks what it needs with VS Code's own dialogs, a
// modal for its confirmation and an input box or a quick pick for a single
// text or choice entry, and a form of more is drawn in a webview. The calls it
// makes are the resolver's, so they are those of the hub's shell.
import { downloadTarget, type FileTarget } from "./download";
import {
  beginForm, checkForm, emptyFilters, fileName, formInput, kind, shape, thenLink, valueTitle,
  type CollectionNode, type Download, type FormEntry, type FormNode, type LinkNode, type Node, type ViewJson,
} from "../../../../../go/cmd/sparrow/shell/view.js";
import type { OpenTarget } from "./target";
import { Lookups, optionsOf } from "./feed";
import type { Calls } from "./hub";
import { problemV } from "./blocks";
import type { ProblemV } from "./protocol";

/** A view of a facet to open, with its input. */
export type Target = OpenTarget;

/** What the dialogs and the editors do for a command; VS Code's are in `host.ts`, the tests' record what they're asked. */
export interface Host {
  /** Whether the person agreed to a question, asked in a modal; `danger` where what it does can't be undone. */
  confirm(question: string, label: string, danger?: boolean): Promise<boolean>;
  /** The text of an input box; none where it was dismissed. */
  input(o: { title: string; prompt?: string; value?: string; placeholder?: string; secret?: boolean; validate?: (text: string) => string | undefined }): Promise<string | undefined>;
  /** The value of the item picked, or of each picked where `many`; none where it was dismissed. */
  pick(o: { title: string; placeholder?: string; many?: boolean; items: { label: string; description?: string; detail?: string; icon?: string; picked?: boolean; value: unknown }[] }): Promise<{ value: unknown } | undefined>;
  info(text: string): void;
  warn(text: string): void;
  /** A failure; where a sign-in may help, `signInTo` is the hub's address. */
  fail(text: string, signInTo?: string): void;
  /** A command succeeded: said in the status bar, or where `undo` can take it back, in a notification with a button for it. */
  done(text: string, undo?: () => Promise<void>): void;
  open(to: OpenTarget): Promise<void>;
  /** Draws a form in a webview editor, and where `run`, presses it with what it was given. */
  form(env: CommandEnv, node: FormNode, o?: { entered?: Record<string, unknown>; run?: boolean }): Promise<void>;
  /** Draws the result of an action in a webview editor. */
  show(env: CommandEnv, node: FormNode, result: unknown): Promise<void>;
  /** Asks where to save a file, and saves it. */
  save(file: { name: string; data: Uint8Array; target?: FileTarget }): Promise<void>;
  /** Opens a link outside the editor. */
  external(url: string): void;
  /** Puts text on the clipboard. */
  copy?(text: string): void;
}

/** Where a command runs: the facet it belongs to, its calls and what to do when it changed things. */
export interface CommandEnv {
  hub: string;
  facet: string;
  calls: Calls;
  host: Host;
  /** The command succeeded; what it changed may be read again. */
  changed(): void;
  current?(): boolean;
  write?(result?: unknown): Promise<void>;
  /** The main view of a facet of the hub, where an entry of a key finds the things it offers (key_options). */
  main?(facet: string): Promise<ViewJson | undefined>;
}

/** The view a link opens: of its own facet, or of the other it names. */
export const targetOf = (env: Pick<CommandEnv, "hub" | "facet">, l: LinkNode): OpenTarget => ({
  hub: env.hub, facet: l.facet ?? env.facet, view: l.view,
  ...(l.input ? { input: l.input.type === undefined ? { value: l.input.value } : { type: l.input.type, value: l.input.value } } : {}),
});

/** What a call made for a form did. */
export type Executed =
  | { kind: "stream"; items: AsyncIterable<unknown> }
  | { kind: "then"; link: ReturnType<typeof thenLink> }
  | { kind: "done" }
  | { kind: "result"; result: unknown }
  /** A download's bytes, to save under `name`, none where it gave none, and the rest of a result that is a struct (downloads). */
  | { kind: "download"; name: string; data?: Uint8Array; rest?: unknown };

/** Makes a form's call with the values entered. */
export async function execute(calls: Calls, node: FormNode, entered: Record<string, unknown>, signal: AbortSignal, write?: CommandEnv["write"]): Promise<Executed> {
  const { model } = calls;
  const me = node.me!;
  const out = await calls.call(me, formInput(model, node, entered), signal);
  if (me.outStream) return { kind: "stream", items: out as AsyncIterable<unknown> };
  await write?.(out);
  if (me.download) {
    const d = out as Download;
    return { kind: "download", name: fileName(me, d.type), ...(d.bytes ? { data: d.bytes } : {}), ...(d.rest === undefined ? {} : { rest: d.rest }) };
  }
  if (node.then) return { kind: "then", link: thenLink(model, node, out) };
  if (kind(shape(model, me.output)) === "unit") return { kind: "done" };
  return { kind: "result", result: out };
}

/** Each native dialog keeps the result of its own load through submission. */
async function loadForm(calls: Calls, node: FormNode, signal: AbortSignal): Promise<FormNode> {
  if (!node.load) return node;
  const result = await calls.call(node.load.me, node.load.input, signal);
  return beginForm(calls.model, node, { schema: node.load.me.output, value: result });
}

const failure = (env: CommandEnv, e: unknown) => {
  const p: ProblemV = problemV(env.calls.model, undefined, e);
  env.host.fail([p.title, p.detail].filter(Boolean).join(": "), p.signIn ? env.hub : undefined);
};

/** The controls of text an input box asks with: one line. */
const oneLine = new Set([undefined, "text", "secret", "number", "date", "time", "date_time", "choice", "toggle"]);

/** Whether an entry is one VS Code's input box or quick pick asks well: one line of text, a number, a yes or no, or one of some things. */
function simple(env: CommandEnv, e: FormEntry): boolean {
  if (e.options || e.choices || e.lookup) return true;
  if (!oneLine.has(e.control)) return false;
  const k = kind(shape(env.calls.model, e.schema));
  return k === "text" || k === "number" || k === "enum" || k === "bool";
}

/**
 * Asks a form's entries with VS Code's own input box and quick picks (hub_native_dialogs): where it has no steps and
 * at most `max` entries, each `simple`. The values entered; `dismissed` where the person gave up; none where the form
 * isn't one to ask so, and is drawn instead.
 */
export async function askNative(env: CommandEnv, node: FormNode, max: number): Promise<{ form: FormNode; entered: Record<string, unknown> } | "dismissed" | undefined> {
  const list = node.entries;
  if (node.steps || !list.length || list.length > max || !list.every((e) => simple(env, e))) return undefined;
  const form = await loadForm(env.calls, node, new AbortController().signal);
  const start = form.start ?? {};
  const out: Record<string, unknown> = {};
  for (const [i, e] of list.entries()) {
    const title = list.length > 1 ? `${node.label} (${i + 1}/${list.length})` : node.label;
    let choices: { title: string; value: unknown }[] | undefined;
    let typed = false;
    if (e.options?.t === "collection") choices = await optionsOf(env.calls, e.options as CollectionNode);
    else if (e.choices) choices = e.choices.map((c) => ({ title: c.label, value: c.value }));
    else if (e.lookup) {
      const got = await new Lookups(env.calls, env.main).choices(e.lookup);
      if (got?.options.length) [choices, typed] = [got.options, true];
    }
    const got = await ask(env, title, e, choices, e.state !== undefined && e.stateValue !== undefined ? e.stateValue : start[e.name], typed);
    if (got === undefined) return "dismissed";
    if (got.value !== undefined) out[e.name] = got.value;
  }
  return { form, entered: out };
}

/** Says a command succeeded, with a way to undo it where it has one. */
function said(env: CommandEnv, node: FormNode) {
  const undo = node.undo;
  const text = `${node.label}: ${({ create: "created", update: "saved", delete: "deleted" } as Record<string, string>)[node.me?.effect ?? ""] ?? "done"}.`;
  env.host.done(text, undo && (async () => {
    if (env.current && !env.current()) return;
    await env.calls.call(undo.me, undo.input, new AbortController().signal);
    env.changed();
  }));
}

/** Presses a command as a person did, in a tree, a menu or the palette: with no view to draw a form over, a form of up to four simple entries asks in steps of VS Code's own, and any other opens in an editor. */
export async function runCommand(env: CommandEnv, node: Node): Promise<void> {
  const { host } = env;
  if (env.current && !env.current()) return;
  if (node.t === "link") return node.url ? host.external(node.url) : host.open(targetOf(env, node));
  if (node.t !== "form" && node.t !== "action") return;
  if (!node.enabled) return;
  const none = new AbortController().signal;
  try {
    let entered: Record<string, unknown> = {};
    if (node.t === "form" && node.steps) return host.form(env, node);
    if (node.t === "form" && node.entries.length) {
      const got = await askNative(env, node, 4);
      if (got === "dismissed" || (env.current && !env.current())) return;
      if (!got) return host.form(env, node);
      node = got.form;
      entered = got.entered;
      const bad = checkForm(env.calls.model, node, entered);
      if (bad.length) return host.form(env, node, { entered });
    } else if (node.t === "form") node = await loadForm(env.calls, node, none);
    if (!node.me) return env.write?.();
    if (node.me.outStream) return host.form(env, { ...node, t: "form" }, { entered, run: true }); // its items are drawn as they come
    if (node.confirm && !(await host.confirm(node.confirm, node.label, node.emphasis === "danger"))) return;
    if (env.current && !env.current()) return;
    const done = await execute(env.calls, node, entered, none, env.write);
    env.changed();
    switch (done.kind) {
      case "stream": return;
      case "then": return done.link.t === "link" ? host.open(targetOf(env, done.link)) : host.info(done.link.text);
      case "done": return said(env, node);
      case "result": return node.result ? host.show(env, node, done.result) : said(env, node);
      case "download":
        if (done.data) await host.save({ name: done.name, data: done.data, target: downloadTarget(env.hub, env.calls.model, node, done.rest) });
        return done.rest === undefined ? (done.data ? undefined : host.info(`${node.label}: it gave no file.`)) : host.show(env, node, done.rest);
    }
  } catch (e) {
    failure(env, e);
  }
}

/** Asks for one entry's value: none where the person gave up, `{value}` otherwise (the value undefined where an optional entry was left empty). Where `typed`, a key may be typed rather than picked. */
async function ask(env: CommandEnv, title: string, e: FormEntry, choices: { title: string; value: unknown }[] | undefined, start: unknown, typed = false): Promise<{ value: unknown } | undefined> {
  const m = env.calls.model;
  const u = shape(m, e.schema);
  const many = kind(u) === "list";
  const other = {}; // the item that asks for a key instead
  const was = (v: unknown) => (many && Array.isArray(start) ? start : [start]).some((x) => JSON.stringify(x) === JSON.stringify(v));
  const items =
    choices?.map((c) => ({ label: c.title, ...(typed ? { description: String(c.value) } : {}), value: c.value as unknown, picked: was(c.value) })).concat(typed ? [{ label: "Enter a key…", value: other, picked: false }] : []) ??
    (kind(u) === "enum" ? (u.enum as string[]).map((v) => ({ label: valueTitle(u, v), value: v as unknown, picked: was(v) })) : undefined);
  const bool = kind(u) === "bool" && !items ? [{ label: "Yes", value: true as unknown, picked: start === true }, { label: "No", value: false as unknown, picked: start === false }] : undefined;
  const list = items ?? bool;
  if (list) {
    const placeholder = [e.label, e.help].filter(Boolean).join(": ");
    if (many) return env.host.pick({ title, placeholder, many: true, items: list });
    const sorted = [...list].sort((a, b) => Number(b.picked) - Number(a.picked)); // what it holds now first
    const picked = await env.host.pick({ title, placeholder, items: e.required ? sorted : [...sorted, { label: "(none)", value: undefined, picked: false }] });
    if (picked?.value !== other) return picked;
  }
  const number = kind(u) === "number";
  const text = await env.host.input({
    title, prompt: [e.label, e.help].filter(Boolean).join(": "), placeholder: e.placeholder,
    value: start === undefined || start === null ? undefined : String(start), secret: e.control === "secret",
    validate: (t) => (number && t.trim() !== "" && Number.isNaN(Number(t)) ? "Enter a number." : e.required && !t.trim() ? `${e.label} is required.` : undefined),
  });
  if (text === undefined) return undefined;
  if (text === "") return { value: e.required ? text : undefined };
  return { value: number ? Number(text) : text };
}
/** Asks for the values of a collection's filters, changing those that are empty and required, or else the one a person picks; none where they gave up. */
export async function askFilters(env: CommandEnv, node: CollectionNode, title: string, values: Record<string, unknown>): Promise<Record<string, unknown> | undefined> {
  const empty = emptyFilters(node, values);
  let todo = empty.length ? empty : node.filters;
  if (!empty.length && todo.length > 1) {
    const p = await env.host.pick({ title, items: todo.map((e) => ({ label: e.label, description: values[e.name] === undefined ? undefined : String(values[e.name]), value: e })) });
    if (!p) return undefined;
    todo = [p.value as FormEntry];
  }
  const out = { ...values };
  for (const e of todo) {
    let choices: { title: string; value: unknown }[] | undefined;
    if (e.options?.t === "collection") choices = await optionsOf(env.calls, e.options as CollectionNode);
    const got = await ask(env, title, e, choices, out[e.name]);
    if (!got) return undefined;
    out[e.name] = got.value;
  }
  return out;
}

/** Whether a node is a command of an intent. */
export const intended = (intent: "primary" | "destructive") => (n: Node) => (n.t === "form" || n.t === "action") && !n.menu && n.enabled && (intent === "primary" ? n.emphasis === "primary" : n.emphasis === "danger");

/** The command a person picks among several, or the one there is. */
export async function pickCommand(host: Host, title: string, actions: Node[], only?: (n: Node) => boolean): Promise<Node | undefined> {
  const list = actions.filter((n) => (n.t === "form" || n.t === "action" || n.t === "link") && (!only || only(n)));
  if (list.length <= 1) return list[0];
  const items: { label: string; description?: string; value: unknown }[] = [];
  for (const n of list) if (n.t === "form" || n.t === "action") items.push({ label: n.label, description: n.emphasis === "secondary" ? undefined : n.emphasis, value: n });
  else if (n.t === "link") items.push({ label: n.label, value: n });
  const p = await host.pick({ title, items });
  return p?.value as Node | undefined;
}
