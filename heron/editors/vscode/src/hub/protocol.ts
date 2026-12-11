// The messages between the extension host, which makes every call, and the
// webview of an open view, which only draws what it's sent and says what the
// person did (sparrow.heron.tools.vscode.hub_webview_csp). The webview is no more trusted than
// what it shows: the host reads each message it gets as data. A page is the
// view as blocks of plain data, resolved by the shell's view.js; no block
// holds code, HTML or an address the webview may fetch.
import type { MdBlock, Tone, Tree } from "../../../../../go/cmd/sparrow/shell/view.js";

export type { MdBlock, Tone, Tree };
export type Intent = "normal" | "primary" | "destructive";

/** A value as a badge. Its icon is a codicon's name. */
export interface BadgeV {
  text: string;
  tone: Tone;
  icon?: string;
}

/** What a failed call says. */
export interface ProblemV {
  title: string;
  status?: number;
  code?: string;
  detail: string;
  details?: { title: string; tree: Tree };
  /** The hub refused the caller: a sign-in may help. */
  signIn?: boolean;
}

/** Where a block that waits for a call stands. */
export interface Status {
  state: "loading" | "live" | "ended" | "done" | "error";
  error?: ProblemV;
}

/** A button: an action, a form that asks once it's pressed, or a way to another view. */
export interface CommandV {
  id: string;
  kind: "action" | "form" | "link";
  label: string;
  /** A codicon's name. */
  icon: string;
  intent: Intent;
}

export interface EntryV {
  key: string;
  title: string;
  subtitle?: string;
  summary?: string;
  status?: BadgeV;
  time?: { text: string; full: string };
  person?: string;
  image?: string;
  badges?: BadgeV[];
  cells?: Tree[];
  /** The entry opens a view. */
  open: boolean;
  actions: CommandV[];
  children?: EntryV[];
}

export interface LaneV {
  title?: string;
  tone?: Tone;
  icon?: string;
  entries: EntryV[];
}

export interface BodyV {
  type: string;
  kind: "markdown" | "html" | "text" | "image" | "binary";
  size: number;
  /** Markdown as blocks; the text of html and text; the source of an image. */
  md?: MdBlock[];
  text?: string;
  src?: string;
}

export interface HeadingV {
  title?: string;
  subtitle?: string;
  status?: BadgeV;
  time?: { text: string; full: string };
  person?: string;
  image?: string;
  badges?: BadgeV[];
}

export type FieldV = { label: string } & (
  | { kind: "content" | "collection"; block: Block }
  | { kind: "url"; href: string }
  | { kind: "image"; src: string }
  | { kind: "id"; text: string }
  | { kind: "ref"; text: string; command: CommandV }
  | { kind: "badge"; badge: BadgeV }
  | { kind: "value"; tree: Tree }
);

/** How a form entry asks for its value. */
export type Spec =
  /** `lookup` is the key a webview asks for the things an entry of a key may be with (`lookup`), when the person turns to it, and as they type where `search`. */
  | { k: "input"; control: "text" | "multiline" | "markdown" | "code" | "secret" | "number" | "date" | "time" | "date_time"; integer?: boolean; min?: number; max?: number; placeholder?: string; lookup?: string }
  | { k: "toggle" }
  | { k: "file" }
  /** Bytes asked as text, as hexadecimal digits or as text of a control, sent as base64; a person may pick a file instead. */
  | { k: "bytes"; control: "hex" | "text" | "multiline" | "markdown" | "code" | "secret" }
  /** One of the options, or for `many` several of them, in their order. */
  | { k: "choice"; options: { title: string; value: unknown }[]; many?: boolean }
  | { k: "struct"; fields: { name: string; label: string; help?: string; required: boolean; spec: Spec }[] }
  | { k: "union"; variants: { name: string; label: string; help?: string; spec: Spec }[] }
  | { k: "list"; item: Spec; max?: number }
  | { k: "map"; key: Spec; value: Spec; pairs: boolean; max?: number }
  | { k: "json" }
  | { k: "unit" };

export interface EntryFieldV {
  name: string;
  label: string;
  help?: string;
  required: boolean;
  spec: Spec;
  initial?: unknown;
  /** A required filter, asked in a form at the head of its collection that lists when it's sent. */
  head?: boolean;
}

/** A thing an entry of a key may be: its title, and its key. */
export interface ChoiceV {
  title: string;
  value: unknown;
}

/** What a form or action says after it was pressed. */
export type Outcome =
  | { kind: "running" }
  | { kind: "done"; text: string }
  | { kind: "invalid"; messages: string[] }
  | { kind: "error"; problem: ProblemV }
  | { kind: "result"; block: Block };

export interface ShowItemV {
  tree?: Tree;
  cells?: Tree[];
  each: Block[];
}

export type Block =
  | { t: "note"; id: string; text: string }
  | { t: "text"; id: string; md: MdBlock[] }
  | { t: "notice"; id: string; tone: Tone; title?: string; md: MdBlock[] }
  | { t: "section"; id: string; title?: string; summary?: string; icon?: string; collapsed: boolean; body: Block[] }
  | { t: "tabs"; id: string; tabs: { title?: string; icon?: string; body: Block[] }[] }
  /** A button for a command. */
  | { t: "link"; id: string; command: CommandV }
  | {
      t: "collection"; id: string; status: Status; layout: string; columns: string[]; entries: EntryV[]; lanes?: LaneV[]; empty: string;
      search?: string; filters?: EntryFieldV[]; more: boolean; add?: CommandV;
    }
  | { t: "record"; id: string; status: Status; heading?: HeadingV; groups: { title?: string; fields: FieldV[] }[]; actions: CommandV[] }
  | { t: "content"; id: string; status: Status; body?: BodyV; actions: CommandV[] }
  | { t: "metric"; id: string; status: Status; label: string; text?: string; tone?: Tone; share?: number }
  | { t: "show"; id: string; status: Status; head?: string[]; items: ShowItemV[]; list: boolean }
  | ({ t: "form" } & FormV)
  | ({ t: "action" } & FormV)
  /** A web asset of the facet in a frame, once the person lets it run; else what the view says to draw in its place. */
  | { t: "embed"; id: string; status: Status; title: string; src?: string; height?: number; fill: boolean; fallback: Block[] };

/** A form or an action: a button that makes a call, and the entries that ask for its input. */
export interface FormV {
  id: string;
  method: number;
  command: CommandV;
  entries: EntryFieldV[];
  status: Status;
  out?: Outcome;
}

/** What a webview draws for a view. */
export interface Page {
  title: string;
  summary?: string;
  version?: string;
  /** The facet and its version, small under the title of a thing's view. */
  subtitle?: string;
  /** Said above the view, such as that the hub's own view of a facet stands in for its own. */
  said?: string;
  actions: CommandV[];
  body: Block[];
  /** The view ended, and why. */
  ended?: string;
  failed?: ProblemV;
}

/** How VS Code looks, for the code an embed runs: its kind, and its colours and fonts as CSS values by the names of `sparrow.views.code`. */
export interface ThemeV {
  kind: "light" | "dark" | "contrast";
  tokens: Record<string, string>;
}

/** Host to webview. A `frame` message goes on into the embed's frame; `resize` is the height its code asked for. */
export type ToWebview =
  | { t: "page"; page: Page }
  | { t: "block"; block: Block }
  | { t: "frame"; id: string; msg: unknown }
  | { t: "resize"; id: string; height: number }
  /** The things an entry of a key may be; `search` where asking again with what the person types narrows them. */
  | { t: "options"; id: string; entry: string; options: ChoiceV[]; search: boolean };

/** Webview to host. */
export type FromWebview =
  | { t: "ready" }
  | { t: "run"; id: string }
  | { t: "submit"; id: string; entered: Record<string, unknown> }
  | { t: "search"; id: string; text: string }
  | { t: "filter"; id: string; values: Record<string, unknown> }
  | { t: "more"; id: string }
  | { t: "open"; id: string; key: string }
  | { t: "toggle"; id: string }
  /** The person turned to an entry of a key, or typed in one. */
  | { t: "lookup"; id: string; entry: string; text: string }
  /** The person opened a reference: a view of a facet, with its input. */
  | { t: "goto"; facet: string; view: string; input?: { value: unknown } }
  | { t: "save"; id: string }
  | { t: "external"; url: string }
  | { t: "reopen" }
  | { t: "signIn" }
  /** What the frame of an embed said, a JSON-RPC message of the code bridge. */
  | { t: "bridge"; id: string; msg: unknown }
  | { t: "theme"; theme: ThemeV };

const str = (x: unknown): x is string => typeof x === "string";

/** A theme as the host takes it: a known kind and the tokens that are text. */
function themeOf(t: unknown): ThemeV | undefined {
  if (typeof t !== "object" || t === null) return undefined;
  const { kind, tokens } = t as Record<string, unknown>;
  if ((kind !== "light" && kind !== "dark" && kind !== "contrast") || typeof tokens !== "object" || tokens === null) return undefined;
  return { kind, tokens: Object.fromEntries(Object.entries(tokens).filter(([, v]) => str(v))) as Record<string, string> };
}

/** A message from a webview as the host takes it: one of its own kinds with the right parts, or none. */
export function fromWebview(m: unknown): FromWebview | undefined {
  if (typeof m !== "object" || m === null) return undefined;
  const x = m as Record<string, unknown>;
  switch (x.t) {
    case "ready": case "reopen": case "signIn":
      return { t: x.t };
    case "run": case "more": case "toggle": case "save":
      return str(x.id) ? { t: x.t, id: x.id } : undefined;
    case "search":
      return str(x.id) && str(x.text) ? { t: "search", id: x.id, text: x.text } : undefined;
    case "filter":
      return str(x.id) && typeof x.values === "object" && x.values !== null && !Array.isArray(x.values) ? { t: "filter", id: x.id, values: x.values as Record<string, unknown> } : undefined;
    case "open":
      return str(x.id) && str(x.key) ? { t: "open", id: x.id, key: x.key } : undefined;
    case "submit":
      return str(x.id) && typeof x.entered === "object" && x.entered !== null && !Array.isArray(x.entered) ? { t: "submit", id: x.id, entered: x.entered as Record<string, unknown> } : undefined;
    case "external":
      return str(x.url) ? { t: "external", url: x.url } : undefined;
    case "lookup":
      return str(x.id) && str(x.entry) && str(x.text) ? { t: "lookup", id: x.id, entry: x.entry, text: x.text } : undefined;
    case "goto": {
      const input = x.input as { value?: unknown } | undefined;
      if (!str(x.facet) || !str(x.view) || (input !== undefined && (typeof input !== "object" || input === null || !("value" in input)))) return undefined;
      return { t: "goto", facet: x.facet, view: x.view, ...(input ? { input: { value: input.value } } : {}) };
    }
    case "bridge":
      return str(x.id) && typeof x.msg === "object" && x.msg !== null ? { t: "bridge", id: x.id, msg: x.msg } : undefined;
    case "theme": {
      const theme = themeOf(x.theme);
      return theme && { t: "theme", theme };
    }
  }
  return undefined;
}
