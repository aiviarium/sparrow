// The messages between the extension host, which makes every call, and the webview of an open view, which only draws
// what it's sent and says what the person did (sparrow.heron.tools.vscode.hub_webview_csp). The webview is no more
// trusted than what it shows: the host reads each message it gets as data. A page is the view as blocks of plain data,
// planned by the shell's view.js; no block holds code, HTML or an address the webview may fetch.
//
// Every block has an `id`, the path of its element's slots from the view's root, which stays the same while the element
// does: the webview keeps the part it drew for an id, with what the person entered, chose and scrolled, and the host
// names the element by it.
import type { MdBlock, Tone, Tree } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { Crumb } from "./target";

export type { MdBlock, Tone, Tree };
export type Emphasis = "primary" | "secondary" | "quiet" | "danger";
export type Width = "narrow" | "medium" | "wide";
export type Density = "compact" | "regular" | "spacious";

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

/** Where an element that waits for a call stands. */
export interface Status {
  state: "loading" | "live" | "ended" | "done" | "error";
  error?: ProblemV;
}

/** A command: an action, a form that opens its entries once it's chosen, a way to another view, or a menu of more. */
export interface Cmd {
  /** What `run` names it by. */
  id: string;
  kind: "action" | "form" | "link" | "menu";
  label: string;
  /** A codicon's name. */
  icon?: string;
  emphasis: Emphasis;
  /** In its place's menu of more commands, never as a button. */
  menu?: boolean;
  /** It can't be pressed now. */
  disabled?: boolean;
  /** Its call is running. */
  running?: boolean;
  /** A link's web address, shown as it goes outside the editor. */
  url?: string;
  /** A menu's commands. */
  items?: Cmd[];
}

/** A thing's entry in a collection. */
export interface EntryV {
  /** Its key as JSON text, or its position where it has none. */
  key: string;
  title: string;
  body?: BodyV;
  subtitle?: string;
  summary?: string;
  status?: BadgeV;
  time?: { text: string; full: string };
  person?: string;
  /** A data URL or an `https` address of an image. */
  image?: string;
  badges?: BadgeV[];
  /** A table's cells, one for each column. */
  cells?: Tree[];
  /** It opens a view. */
  opens?: boolean;
  chosen?: boolean;
  actions: Cmd[];
  /** The elements drawn in place of the entry (`each`). */
  each?: Block[];
  /** The entries under it, in a tree. */
  children?: EntryV[];
}

export interface LaneV {
  title: string;
  tone?: Tone;
  icon?: string;
  entries: EntryV[];
  actions: Cmd[];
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
  | { kind: "block"; block: Block }
  | { kind: "url"; href: string; text: string }
  | { kind: "image"; src: string }
  | { kind: "id"; text: string }
  | { kind: "ref"; text: string; cmd: Cmd }
  | { kind: "badge"; badge: BadgeV }
  | { kind: "value"; tree: Tree }
);

/** How a form entry asks for its value. */
export type Spec =
  /** `lookup` is the key a webview asks for the things an entry of a key may be with (`lookup`), when the person turns to it, and as they type where `search`. */
  | { k: "input"; control: "text" | "multiline" | "markdown" | "code" | "secret" | "number" | "date" | "time" | "date_time"; integer?: boolean; min?: number; max?: number; placeholder?: string; lookup?: string }
  | { k: "slider"; min: number; max: number; step?: number }
  | { k: "toggle" }
  | { k: "file" }
  /** Bytes asked as text, as hexadecimal digits or as text of a control, sent as base64; a person may pick a file instead. */
  | { k: "bytes"; control: "hex" | "text" | "multiline" | "markdown" | "code" | "secret" }
  /** One of the options, or for `many` several of them, in their order. */
  | { k: "choice"; options: ChoiceV[]; many?: boolean }
  | { k: "struct"; fields: { name: string; label: string; help?: string; required: boolean; spec: Spec }[] }
  | { k: "union"; variants: { name: string; label: string; help?: string; spec: Spec }[] }
  | { k: "list"; item: Spec; max?: number }
  | { k: "map"; key: Spec; value: Spec; pairs: boolean; max?: number }
  | { k: "json" }
  | { k: "unit" };

/** A thing or a value an entry may be: its title, and its value. */
export interface ChoiceV {
  title: string;
  value: unknown;
  /** A codicon's name. */
  icon?: string;
}

export interface EntryFieldV {
  parameters?: import("../../../../../go/cmd/sparrow/shell/parameters.js").ParameterPlan<Spec>;
  name: string;
  label: string;
  help?: string;
  placeholder?: string;
  required: boolean;
  spec: Spec;
  initial?: unknown;
  /** The step of a form with steps it stands in. */
  step?: number;
  /** It writes the view's state as the person changes it. */
  bound?: boolean;
}

/** What a form or an action says after it was pressed. */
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

/** A form's entries and its buttons. */
export interface FormV {
  id: string;
  prompt?: boolean;
  /** Count successful creates so the editor can clear the text it sent once. */
  created?: number;
  label: string;
  icon?: string;
  summary?: string;
  submit: string;
  emphasis: Emphasis;
  entries: EntryFieldV[];
  /** Its steps, where it asks in steps, and the one shown. */
  steps?: { title: string; summary?: string }[];
  step: number;
  /** Its `load`: entries start once it's read. */
  status: Status;
  disabled?: boolean;
  out?: Outcome;
  /** The form is closed once its call succeeds: it is a dialog's, a sheet's or a page's. */
  presented?: boolean;
}

export type Block =
  | { t: "note"; id: string; text: string }
  | { t: "text"; id: string; role: "heading" | "subheading" | "body" | "caption" | "quote"; md: MdBlock[] }
  | { t: "notice"; id: string; tone: Tone; title?: string; md: MdBlock[]; actions: Cmd[] }
  | { t: "section"; id: string; title?: string; summary?: string; icon?: string; emphasis?: Emphasis; folds: boolean; open: boolean; actions: Cmd[]; body: Block[] }
  /** Sections of which one is shown, the one `at`; a section's body is there once it was shown. */
  | { t: "tabs"; id: string; at: number; tabs: { title: string; icon?: string; body?: Block[] }[] }
  | { t: "stack"; id: string; axis: "vertical" | "horizontal"; wrap: boolean; align?: string; justify?: string; density: Density; body: Block[] }
  | { t: "grid"; id: string; columns?: number; tile: Width; density: Density; body: Block[] }
  | { t: "card"; id: string; title?: string; summary?: string; icon?: string; emphasis?: Emphasis; open?: Cmd; actions: Cmd[]; body: Block[] }
  | { t: "split"; id: string; panes: { id: string; title?: string; width?: Width; body: Block[] }[] }
  | { t: "divider"; id: string; label?: string }
  | { t: "icon"; id: string; icon: string; tone?: Tone; label?: string }
  | { t: "media"; id: string; url?: string; kind: "image" | "video" | "audio"; alt: string; size: string }
  /** A command standing in the view's body, as a button. */
  | { t: "command"; id: string; cmd: Cmd }
  /** One value of the view's state a person sets. */
  | { t: "input"; id: string; entry: EntryFieldV; value?: unknown }
  | ({ t: "form" } & FormV)
  /** Another view drawn where its link stands, or in a dialog: its title, its commands and its elements. */
  | { t: "view"; id: string; title: string; status: Status; actions: Cmd[]; body: Block[] }
  | {
      t: "collection"; id: string; status: Status; layout: "list" | "table" | "grid" | "tree" | "timeline" | "board" | "log"; density: Density;
      columns: string[]; entries: EntryV[]; lanes?: LaneV[]; groups?: { title: string; tone?: Tone; entries: EntryV[]; actions: Cmd[] }[];
      empty: string;
      /** How a person chooses entries: one, several, or none. */
      choose: "none" | "one" | "many";
      /** The search box's text, where it has one; `remote` where the call is made again with it. */
      search?: { text: string; remote: boolean; hint?: string };
      /** The orders a person can choose, the one they're in (-1 for none) and whether it's reversed, and for each column of a table the order it sorts by (-1 for none). */
      sorts?: { labels: string[]; at: number; reverse: boolean; direction: "ascending" | "descending"; columns: number[] };
      /** Filters asked above the entries, with their values; `head` where a required one is asked before the first call. */
      filters?: { entries: EntryFieldV[]; head: boolean };
      /** The call has another page to get. */
      more: boolean;
      /** How many entries there are beyond those drawn, which `more` draws too. */
      hidden: number;
      /** How many entries there are before the search, where it narrows them here. */
      total: number;
      add?: Cmd;
      commands: Cmd[];
      /** The commands on the entries chosen, and how many there are. */
      bulk?: { count: number; cmds: Cmd[] };
      /** Things there are in all, where entries are kept as a stream. */
      live?: boolean;
    }
  | { t: "record"; id: string; status: Status; heading?: HeadingV; head: boolean; tiles: { label: string; text: string; tone?: Tone }[]; groups: { title?: string; columns?: number; fields: FieldV[] }[]; actions: Cmd[] }
  | { t: "content"; id: string; status: Status; body?: BodyV; actions: Cmd[]; stream: boolean }
  | { t: "metric"; id: string; status: Status; label: string; text?: string; tone?: Tone; share?: number }
  | { t: "show"; id: string; status: Status; head?: string[]; items: ShowItemV[]; list: boolean; keyed: boolean }
  /** A web asset of the facet in a frame, once the person lets it run; else what the view says to draw in its place. */
  | { t: "embed"; id: string; status: Status; title: string; src?: string; height?: number; fill: boolean; fallback: Block[] };

/** What is drawn over the view, or in place of it: a form or another view in a dialog, a form in a sheet beside it, a form as a page, or a call's result. */
export interface Overlay {
  id: string;
  kind: "dialog" | "sheet" | "page";
  title: string;
  icon?: string;
  block: Block;
}

/** One place of the trail, with its siblings. */
export type CrumbV = Crumb;

/** What a webview draws for a view. */
export interface Page {
  title: string;
  icon?: string;
  summary?: string;
  /** Small beside the title: the facet and its version, or the thing's subtitle. */
  subtitle?: string;
  /** The thing a view of one is about, drawn as the head: its status, time, person, picture and badges. */
  heading?: HeadingV;
  /** Said above the view, such as that the hub's own view of a facet stands in for its own. */
  said?: string;
  /** Where the view stands among the places of the hub. */
  crumbs?: CrumbV[];
  actions: Cmd[];
  body: Block[];
  width?: Width;
  fill: boolean;
  /** Dialogs and sheets over the view, the last on top. */
  overlays: Overlay[];
  /** The view is being opened: nothing of it has come yet. */
  loading?: boolean;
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
  | { t: "page"; page: Page; scroll?: number }
  | { t: "frame"; id: string; msg: unknown }
  | { t: "resize"; id: string; height: number }
  /** The things an entry of a key may be; `search` where asking again with what the person types narrows them. */
  | { t: "options"; id: string; entry: string; options: ChoiceV[]; search: boolean }
  /** Move the focus to an element, as after a dialog closes. */
  | { t: "focus"; id: string }
  /** What the editor shows, which the webview keeps so a reload of the window opens it again. */
  | { t: "target"; target: unknown };

/** Webview to host. `id` names a block, or a command for `run`. */
export type FromWebview =
  | { t: "ready" }
  | { t: "run"; id: string }
  | { t: "submit"; id: string; entered: Record<string, unknown> }
  | { t: "back"; id: string }
  /** The person closed an overlay: with Escape, its close button or Cancel. */
  | { t: "close"; id: string }
  /** A value the person set in an `input`, or in a form's entry bound to the state (`entry`). */
  | { t: "set"; id: string; value: unknown; entry?: string }
  | { t: "choose"; id: string; keys: string[]; toggle?: boolean }
  | { t: "tab"; id: string; at: number }
  | { t: "fold"; id: string; open: boolean }
  | { t: "sort"; id: string; at: number; reverse: boolean }
  | { t: "search"; id: string; text: string }
  | { t: "filter"; id: string; values: Record<string, unknown> }
  | { t: "more"; id: string }
  | { t: "open"; id: string; key: string }
  | { t: "retry"; id: string }
  /** The person turned to an entry of a key, or typed in one. */
  | { t: "lookup"; id: string; entry: string; text: string }
  /** The person opened a reference: a view of a facet, with its input. */
  | { t: "goto"; facet: string; view: string; input?: { value: unknown } }
  /** The person chose a place of the trail. */
  | { t: "place"; at: string }
  | { t: "save"; id: string }
  | { t: "external"; url: string }
  | { t: "copy"; text: string }
  | { t: "scroll"; top: number }
  | { t: "reopen" }
  | { t: "signIn" }
  /** What the frame of an embed said, a JSON-RPC message of the code bridge. */
  | { t: "bridge"; id: string; msg: unknown }
  | { t: "theme"; theme: ThemeV };

const str = (x: unknown): x is string => typeof x === "string";
const num = (x: unknown): x is number => typeof x === "number" && Number.isFinite(x);
const obj = (x: unknown): x is Record<string, unknown> => typeof x === "object" && x !== null && !Array.isArray(x);

/** A theme as the host takes it: a known kind and the tokens that are text. */
function themeOf(t: unknown): ThemeV | undefined {
  if (!obj(t)) return undefined;
  const { kind, tokens } = t;
  if ((kind !== "light" && kind !== "dark" && kind !== "contrast") || !obj(tokens)) return undefined;
  return { kind, tokens: Object.fromEntries(Object.entries(tokens).filter(([, v]) => str(v))) as Record<string, string> };
}

/** A message from a webview as the host takes it: one of its own kinds with the right parts, or none. */
export function fromWebview(m: unknown): FromWebview | undefined {
  if (!obj(m)) return undefined;
  const x = m;
  const id = str(x.id) ? x.id : undefined;
  switch (x.t) {
    case "ready": case "reopen": case "signIn":
      return { t: x.t };
    case "run": case "more": case "retry": case "save": case "back": case "close":
      return id !== undefined ? { t: x.t, id } : undefined;
    case "search":
      return id !== undefined && str(x.text) ? { t: "search", id, text: x.text } : undefined;
    case "filter":
      return id !== undefined && obj(x.values) ? { t: "filter", id, values: x.values } : undefined;
    case "open":
      return id !== undefined && str(x.key) ? { t: "open", id, key: x.key } : undefined;
    case "submit":
      return id !== undefined && obj(x.entered) ? { t: "submit", id, entered: x.entered } : undefined;
    case "set":
      return id !== undefined && "value" in x ? { t: "set", id, value: x.value, ...(str(x.entry) ? { entry: x.entry } : {}) } : undefined;
    case "choose":
      return id !== undefined && Array.isArray(x.keys) && x.keys.every(str) ? { t: "choose", id, keys: x.keys as string[], ...(x.toggle === true ? { toggle: true } : {}) } : undefined;
    case "tab":
      return id !== undefined && num(x.at) ? { t: x.t, id, at: x.at } : undefined;
    case "sort":
      return id !== undefined && num(x.at) ? { t: x.t, id, at: x.at, reverse: x.reverse === true } : undefined;
    case "fold":
      return id !== undefined && typeof x.open === "boolean" ? { t: "fold", id, open: x.open } : undefined;
    case "external":
      return str(x.url) ? { t: "external", url: x.url } : undefined;
    case "copy":
      return str(x.text) ? { t: "copy", text: x.text } : undefined;
    case "place":
      return str(x.at) ? { t: "place", at: x.at } : undefined;
    case "scroll":
      return num(x.top) ? { t: "scroll", top: x.top } : undefined;
    case "lookup":
      return id !== undefined && str(x.entry) && str(x.text) ? { t: "lookup", id, entry: x.entry, text: x.text } : undefined;
    case "goto": {
      const input = x.input;
      if (!str(x.facet) || !str(x.view) || (input !== undefined && (!obj(input) || !("value" in input)))) return undefined;
      return { t: "goto", facet: x.facet, view: x.view, ...(input ? { input: { value: (input as { value: unknown }).value } } : {}) };
    }
    case "bridge":
      return id !== undefined && obj(x.msg) ? { t: "bridge", id, msg: x.msg } : undefined;
    case "theme": {
      const theme = themeOf(x.theme);
      return theme && { t: "theme", theme };
    }
  }
  return undefined;
}
