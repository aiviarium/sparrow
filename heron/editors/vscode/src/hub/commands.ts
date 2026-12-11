// What pressing a command does (sparrow.heron.tools.vscode.hub_native_dialogs): a link opens its
// view; an action or a form asks what it needs with VS Code's own dialogs, a
// modal for its confirmation and an input box or a quick pick for a single
// text or choice entry, and a form of more is drawn in a webview. The calls it
// makes are the resolver's, so they are those of the hub's shell.
import {
  checkForm, emptyFilters, formInput, kind, shape, startValues, thenLink, valueTitle,
  type CollectionNode, type FormEntry, type FormNode, type LinkNode, type Node,
} from "../../../../../go/cmd/sparrow/shell/view.js";
import { optionsOf } from "./feed";
import type { Calls } from "./hub";
import { problemV } from "./blocks";
import type { ProblemV } from "./protocol";

/** A view of a facet to open, with its input. */
export interface Target {
  hub: string;
  facet: string;
  view: string;
  /** Typed where a link built it; code opens a view with the value alone, which is the view's own type. */
  input?: { type?: number; value: unknown };
}

/** What the dialogs and the editors do for a command; VS Code's are in `host.ts`, the tests' record what they're asked. */
export interface Host {
  /** Whether the person agreed to a question, asked in a modal. */
  confirm(question: string, label: string): Promise<boolean>;
  /** The text of an input box; none where it was dismissed. */
  input(o: { title: string; prompt?: string; value?: string; secret?: boolean }): Promise<string | undefined>;
  /** The value of the item picked; none where it was dismissed. */
  pick(o: { title: string; items: { label: string; description?: string; value: unknown }[] }): Promise<{ value: unknown } | undefined>;
  info(text: string): void;
  warn(text: string): void;
  /** A failure; where a sign-in may help, `signInTo` is the hub's address. */
  fail(text: string, signInTo?: string): void;
  open(to: Target): Promise<void>;
  /** Draws a form in a webview editor, and where `run`, presses it with what it was given. */
  form(env: CommandEnv, node: FormNode, o?: { entered?: Record<string, unknown>; run?: boolean }): Promise<void>;
  /** Draws the result of an action in a webview editor. */
  show(env: CommandEnv, node: FormNode, result: unknown): Promise<void>;
  /** Asks where to save a file, and saves it. */
  save(file: { name: string; data: Uint8Array }): Promise<void>;
  /** Opens a link outside the editor. */
  external(url: string): void;
}

/** Where a command runs: the facet it belongs to, its calls and what to do when it changed things. */
export interface CommandEnv {
  hub: string;
  facet: string;
  calls: Calls;
  host: Host;
  /** The command succeeded; what it changed may be read again. */
  changed(): void;
}

export const targetOf = (env: Pick<CommandEnv, "hub" | "facet">, l: LinkNode): Target => ({
  hub: env.hub, facet: env.facet, view: l.view, ...(l.input ? { input: { type: l.input.type, value: l.input.value } } : {}),
});

/** What a call made for a form did. */
export type Executed =
  | { kind: "stream"; items: AsyncIterable<unknown> }
  | { kind: "then"; link: ReturnType<typeof thenLink> }
  | { kind: "done" }
  | { kind: "result"; result: unknown };

/** Makes a form's call with the values entered. */
export async function execute(calls: Calls, node: FormNode, entered: Record<string, unknown>, signal: AbortSignal): Promise<Executed> {
  const { model } = calls;
  const out = await calls.call(node.me, formInput(model, node, entered), signal);
  if (node.me.outStream) return { kind: "stream", items: out as AsyncIterable<unknown> };
  if (node.then) return { kind: "then", link: thenLink(model, node, out) };
  if (kind(shape(model, node.me.output)) === "unit") return { kind: "done" };
  return { kind: "result", result: out };
}

/** The values a form's entries start with: from its `load` call, else as its view says. */
export async function startOf(calls: Calls, node: FormNode, signal: AbortSignal): Promise<Record<string, unknown>> {
  if (!node.load) return node.start ?? {};
  const result = await calls.call(node.load.me, node.load.input, signal);
  return startValues(calls.model, node, { schema: node.load.me.output, value: result });
}

const failure = (env: CommandEnv, e: unknown) => {
  const p: ProblemV = problemV(env.calls.model, undefined, e);
  env.host.fail([p.title, p.detail].filter(Boolean).join(": "), p.signIn ? env.hub : undefined);
};

/** The one entry of a form that an input box or a quick pick can ask for, with the things it chooses among where it has them. */
async function simple(env: CommandEnv, node: FormNode): Promise<{ entry: FormEntry; choices?: { title: string; value: unknown }[] } | undefined> {
  if (node.entries.length !== 1) return undefined;
  const [entry] = node.entries;
  if (entry.options?.t === "collection") {
    const choices = await optionsOf(env.calls, entry.options as CollectionNode);
    if (choices) return { entry, choices };
  }
  const k = kind(shape(env.calls.model, entry.schema));
  return k === "text" || k === "enum" ? { entry } : undefined;
}

/** Presses a command as a person did, in a tree, a menu or a title bar. */
export async function runCommand(env: CommandEnv, node: Node): Promise<void> {
  const { host } = env;
  if (node.t === "link") return host.open(targetOf(env, node));
  if (node.t !== "form" && node.t !== "action") return;
  const none = new AbortController().signal;
  try {
    const one = node.entries.length ? await simple(env, node) : undefined;
    if (node.entries.length && !one) return host.form(env, node);
    let entered: Record<string, unknown> = {};
    if (one) {
      const start = (await startOf(env.calls, node, none))[one.entry.name];
      const got = await ask(env, node.label, one.entry, one.choices, start);
      if (got === undefined) return;
      entered = { [one.entry.name]: got.value };
    }
    const bad = checkForm(env.calls.model, node, entered);
    if (bad.length) return host.fail(bad.map((b) => [...b.at, b.msg].join(" ")).join("\n"));
    if (node.confirm && !(await host.confirm(node.confirm, node.label))) return;
    if (node.me.outStream) return host.form(env, node, { entered, run: true }); // its items are drawn as they come
    const done = await execute(env.calls, node, entered, none);
    env.changed();
    switch (done.kind) {
      case "stream": return;
      case "then": return done.link.t === "link" ? host.open(targetOf(env, done.link)) : host.info(done.link.text);
      case "done": return host.info(`${node.label}: done.`);
      case "result": return host.show(env, node, done.result);
    }
  } catch (e) {
    failure(env, e);
  }
}

/** Asks for one entry's value: none where the person gave up, `{value}` otherwise (the value undefined where an optional entry was left empty). */
async function ask(env: CommandEnv, title: string, e: FormEntry, choices: { title: string; value: unknown }[] | undefined, start: unknown): Promise<{ value: unknown } | undefined> {
  const m = env.calls.model;
  const u = shape(m, e.schema);
  const items =
    choices?.map((c) => ({ label: c.title, value: c.value })) ??
    (kind(u) === "enum" ? (u.enum as string[]).map((v) => ({ label: valueTitle(u, v), value: v })) : undefined);
  const bool = kind(u) === "bool" && !items ? [{ label: "Yes", value: true }, { label: "No", value: false }] : undefined;
  if (items ?? bool) {
    const picked = await env.host.pick({ title: `${title}: ${e.label}`, items: e.required ? (items ?? bool)! : [{ label: "(none)", value: undefined }, ...(items ?? bool)!] });
    return picked;
  }
  const text = await env.host.input({
    title, prompt: [e.label, e.help].filter(Boolean).join(": "), value: typeof start === "string" ? start : undefined, secret: e.control === "secret",
  });
  if (text === undefined) return undefined;
  if (text === "") return { value: e.required ? text : undefined };
  return { value: kind(u) === "number" ? Number(text) : text };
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
export const intended = (intent: "primary" | "destructive") => (n: Node) => (n.t === "form" || n.t === "action") && n.intent === intent;

/** The command a person picks among several, or the one there is. */
export async function pickCommand(host: Host, title: string, actions: Node[], only?: (n: Node) => boolean): Promise<Node | undefined> {
  const list = actions.filter((n) => (n.t === "form" || n.t === "action" || n.t === "link") && (!only || only(n)));
  if (list.length <= 1) return list[0];
  const items: { label: string; description?: string; value: unknown }[] = [];
  for (const n of list) if (n.t === "form" || n.t === "action") items.push({ label: n.label, description: n.intent === "normal" ? undefined : n.intent, value: n });
  else if (n.t === "link") items.push({ label: n.label, value: n });
  const p = await host.pick({ title, items });
  return p?.value as Node | undefined;
}
