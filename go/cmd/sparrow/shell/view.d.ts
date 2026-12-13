// The types of view.js, written by hand: what a renderer reads of a hub's
// OpenAPI document and of a view, and the nodes it resolves them into
// (sparrow.views.rendering). Keep it exact: test/view.test.mjs checks that it
// declares every export of view.js.

// -- The document.

/** A JSON Schema object of the document, with the `x-sparrow-*` keywords of sparrow.bridges.http.openapi. */
export type Schema = { [keyword: string]: any }
/** Steps from a value to a part of it: each a struct's field tag or a union's variant tag. */
export type Path = number[]
export type Tone = 'neutral' | 'info' | 'positive' | 'caution' | 'critical'
export type Effect = 'read' | 'create' | 'update' | 'delete' | 'run'
/** How much a command weighs among those beside it. */
export type Emphasis = 'primary' | 'secondary' | 'quiet' | 'danger'
/** How a form, or a view a link opens, is presented. */
export type Present = 'page' | 'inline' | 'dialog' | 'sheet'
export type Width = 'narrow' | 'medium' | 'wide'
export type Density = 'compact' | 'regular' | 'spacious'
export type TextRole = 'heading' | 'subheading' | 'body' | 'caption' | 'quote'
export type MediaSize = 'icon' | 'avatar' | 'small' | 'medium' | 'large' | 'banner'
export type Role = 'id' | 'title' | 'subtitle' | 'summary' | 'body' | 'media_type' | 'status' | 'progress' | 'created' | 'updated' | 'time' | 'person' | 'image' | 'url' | 'tag' | 'parent' | 'facet' | 'file_path' | 'file_revision'
export type Control = 'text' | 'multiline' | 'markdown' | 'code' | 'secret' | 'choice' | 'toggle' | 'number' | 'date' | 'time' | 'date_time' | 'file' | 'hex' | 'slider'
export type Layout = 'list' | 'table' | 'grid' | 'tree' | 'timeline' | 'board' | 'log'
/** The kind of a type, as `kind` gives it. */
export type Kind = 'unit' | 'bool' | 'number' | 'text' | 'bytes' | 'enum' | 'union' | 'struct' | 'list' | 'map' | 'dynamic' | 'any'

/** A value and the schema of its type. */
export interface Typed {
  schema: Schema
  value: any
}

export interface Method {
  id: number
  /** The route of its default call: a POST with the input as JSON. */
  path: string
  name: string
  /** The name of its service. */
  service?: string
  title: string
  description?: string
  idempotent: boolean
  effect: Effect
  icon?: string
  input: Schema
  inStream: boolean
  output: Schema
  outStream: boolean
  /** A download: the media type of the bytes it answers, which the transport gives as `Download`. */
  download?: string
  /** A download whose output is a struct: the name of its field that is the bytes; the rest of the output the transport gives as the `Download`'s `rest`. */
  downloadField?: string
  /** An upload: the name of the field of its input that is a byte stream, empty where the input is one; that field's value is the bytes, base64. */
  upload?: string
}

/** The answer of a download: its bytes and their media type. */
export interface Download { type: string; bytes?: Uint8Array; rest?: any }

export interface Facet {
  name: string
  description?: string
  version?: string
  title: string
  icon?: string
  /** It implements sparrow.views itself. */
  own: boolean
  /** The name of the facet that builds its views. */
  provider?: string
  /** The names of its views other than the main view. */
  views?: string[]
  /** The name of the interface it implements, where the document names one. */
  iface?: string
  /** A facet a client works through, which a list of facets leaves out. */
  unlisted?: boolean
  /** The code assets of its manifest. */
  code: CodeEntry[]
  methods: { [id: number]: Method }
  /** `schema` is the type's own schema, `ref` a reference to it, as a view's elements and state name it. */
  types: { [id: number]: { name: string; schema: Schema; ref: Schema } }
}

/** What the document says of the facets the caller sees. */
export interface Model {
  title?: string
  schemas: { [name: string]: Schema }
  facets: { [name: string]: Facet }
  /** The titles of the views that navigation nodes open, `facet:view` (the main view's name empty), which a renderer fills as it reads them; `titleOf` of nav.js uses them. */
  viewTitles?: Map<string, string | undefined>
}

// -- A view, in its JSON form.

export interface CallJson { method: number; set?: AssignJson[] }
export interface AssignJson { to: Path; from: SourceJson }
export type SourceJson =
  | { item: Path } | { input: Path } | { value: LiteralJson } | { state: { name: string; path?: Path } }
  /** The value of one of the view's reads, or the part of it a path reaches; absent while the read lacks a required argument. */
  | { read: { name: string; path?: Path } }
  /** A value computed from others (sparrow.views.reactive.operations). */
  | { compute: ExpressionJson }
/**
 * An operation and its arguments, typed strictly: `+` adds numbers or joins texts, `- * / %` take numbers (`-` alone
 * negates; integers divide to an integer, and by zero to absent), `== !=` compare values of one type or with `null`,
 * `< <= > >=` order numbers, texts or an enum's values, `and or not` take bools, `size` counts a list, a map, a text or
 * bytes, `if` chooses between two values of one type by a bool, and `null` (no arguments) is absent. A literal beside
 * a typed value reads as its type.
 */
export interface ExpressionJson { op: Operation; args?: SourceJson[] }
export type Operation = '+' | '-' | '*' | '/' | '%' | '==' | '!=' | '>' | '>=' | '<' | '<=' | 'and' | 'or' | 'not' | 'size' | 'if' | 'null'
/** A read a view makes by itself: a named call of an idempotent read, filled from the view's input, state and other reads. */
export interface ReadJson { name: string; call: CallJson }
export type LiteralJson = { bool: boolean } | { int: number } | { text: string }
export type ConditionJson =
  | { holds: SourceJson }
  | { compare: { source: SourceJson; op?: 'equals' | 'less' | 'greater'; value: LiteralJson } }
  | { not: ConditionJson }
  | { all: ConditionJson[] }
  | { any: ConditionJson[] }
export interface WriteJson { state: string; from?: SourceJson }
export interface StateJson { name: string; type: number; many?: boolean; initial?: SourceJson }
/** What every element may say of itself. */
export interface Common { id?: string; when?: ConditionJson }
/** With `template`, only `each` is drawn for each item, keyed by `key`; a show of a `from` source plans those elements in its place. */
export interface DisplayJson { path?: Path; fields?: Path[]; latest?: boolean; each?: ElementJson[]; key?: Path; remove?: Path; template?: boolean }
export interface ShowJson extends Common { call?: CallJson; from?: SourceJson; display?: DisplayJson }
export interface ChoiceJson { value: LiteralJson; label?: string; icon?: string }
export interface FormFieldJson {
  path: Path; label?: string; help?: string; control?: Control; options?: CollectionJson; choices?: ChoiceJson[]
  state?: string; placeholder?: string; when?: ConditionJson; parameters?: { facet: Path; method: number; input: Path; variants?: string }
}
export interface ActionJson extends Common {
  call?: CallJson; label?: string; icon?: string; emphasis?: Emphasis; menu?: boolean; enabled?: ConditionJson; confirm?: string
  result?: DisplayJson; then?: ViewLinkJson; write?: WriteJson[]; undo?: CallJson
  /** The reads a success makes again; with none named, the ordinary refresh follows. */
  refresh?: string[]
  /** The writes made where the call fails. */
  failure?: WriteJson[]
}
export interface StepJson { title?: string; summary?: string; fields: FormFieldJson[] }
export interface FormJson extends Omit<ActionJson, 'call' | 'undo'> {
  call: CallJson; fields?: FormFieldJson[]; load?: CallJson; initial?: AssignJson[]; present?: Present; steps?: StepJson[]; summary?: string; submit?: string
}
export interface ViewLinkJson extends Common {
  view?: string; label?: string; icon?: string; facet?: SourceJson; input?: { type?: number; set: AssignJson[] }
  emphasis?: Emphasis; menu?: boolean; present?: Present; url?: SourceJson
  /** In place of `label`: text literals as authored Markdown, other sources as their values' text. */
  parts?: SourceJson[]
}
export interface SectionJson extends Common { title?: string; summary?: string; icon?: string; collapsed?: boolean; actions?: ElementJson[]; emphasis?: Emphasis; body: ElementJson[] }
export interface ItemJson { title?: Path; subtitle?: Path; summary?: Path; status?: Path; time?: Path; person?: Path; image?: Path; badges?: Path[] }
export interface SortJson { path: Path; label?: string; descending?: boolean }
export interface FollowJson { after: Path; done?: Path; total?: Path; note?: Path }
export interface Progress { done?: number; total?: number; note?: string }
export interface CollectionJson extends Common {
  follow?: FollowJson
  /** `from` is the value its things are of, in place of `call`; so for a record, a content and a metric. */
  call?: CallJson; from?: SourceJson; path?: Path; key?: Path; remove?: Path; item?: ItemJson; columns?: Path[]; layout?: Layout; parent?: Path; group?: Path
  open?: ViewLinkJson; actions?: ElementJson[]; commands?: ElementJson[]; bulk?: ElementJson[]; group_actions?: ElementJson[]; add?: FormJson
  query?: Path; filters?: FormFieldJson[]; page?: { token: Path; next: Path }; empty?: string; select?: { state: string; many?: boolean }
  each?: ElementJson[]; sort?: SortJson[]; search?: boolean; density?: Density
}
export interface RecordJson extends Common { call?: CallJson; from?: SourceJson; path?: Path; item?: ItemJson; groups?: { title?: string; fields: Path[]; columns?: number }[]; actions?: ElementJson[] }
export interface ContentJson extends Common { call?: CallJson; from?: SourceJson; path?: Path; media_type?: string; actions?: ElementJson[] }
export interface MetricJson extends Common { call?: CallJson; from?: SourceJson; path?: Path; label?: string; of?: Path }
export interface NoticeJson extends Common { tone: Tone; title?: string; text: string; actions?: ElementJson[] }
export interface PaneJson extends Common { title?: string; width?: Width; body: ElementJson[] }
export interface InputJson extends Common {
  state: string; label?: string; help?: string; control?: Control; options?: CollectionJson; choices?: ChoiceJson[]; placeholder?: string
  min?: LiteralJson; max?: LiteralJson; step?: LiteralJson
}
export type ElementJson =
  /** `parts`, in place of `text`: text literals as authored Markdown, other sources as their values' text, escaped. */
  | { text: Common & { text: string; role?: TextRole; parts?: SourceJson[] } }
  | { show: ShowJson }
  | { form: FormJson }
  | { action: ActionJson }
  | { link: ViewLinkJson }
  | { section: SectionJson }
  | { collection: CollectionJson }
  | { record: RecordJson }
  | { content: ContentJson }
  | { metric: MetricJson }
  | { notice: NoticeJson }
  | { tabs: Common & { tabs: SectionJson[]; state?: string } }
  | { embed: Common & { web: string; height?: number; fallback?: ElementJson[] } }
  | { stack: Common & { axis?: 'vertical' | 'horizontal'; wrap?: boolean; align?: 'start' | 'center' | 'end' | 'stretch'; justify?: 'start' | 'center' | 'end' | 'between'; density?: Density; body: ElementJson[]; enhancements?: EnhancementJson[]; capability?: string; arguments?: { name: string; source: SourceJson }[] } }
  | { grid: Common & { columns?: number; tile?: Width; density?: Density; body: ElementJson[] } }
  | { card: Common & { title?: string; summary?: string; icon?: string; actions?: ElementJson[]; emphasis?: Emphasis; open?: ViewLinkJson; body: ElementJson[] } }
  | { split: Common & { panes: PaneJson[] } }
  | { divider: Common & { label?: string } }
  | { input: InputJson }
  | { media: Common & { url: SourceJson; media_type?: string; alt?: string; size?: MediaSize } }
  | { icon: Common & { name: string; tone?: Tone; label?: string } }
  | { menu: Common & { label: string; icon?: string; emphasis?: Emphasis; items: ElementJson[] } }
/** A branch of a stack a renderer draws in place of its body where it draws every element variant `requires` names, and every element of `body`. */
export interface EnhancementJson { requires?: string[]; body: ElementJson[] }
export interface ViewJson {
  title?: string; summary?: string; icon?: string; input?: number; state?: StateJson[]; actions?: ElementJson[]; body: ElementJson[]
  width?: Width; fill?: boolean; rest?: string; reads?: ReadJson[]
}
export type PatchJson =
  | { insert: { into?: string; before?: string; elements: ElementJson[] } }
  | { replace: ElementJson }
  | { remove: string }
  | { set: { name: string; value?: { type: number; value: any } } }
/** What an `open` call yields: a whole view, or changes to the one drawn. */
export type ViewUpdateJson = { view: ViewJson } | { patch: PatchJson[] }

// -- State: the values a view's elements read and write.

/** One value of a view's state, with its type; `many` for a list of them. */
export interface StateValue { schema: Schema; many: boolean; value?: any }
/** The state of a view, by name. */
export interface State { [name: string]: StateValue }

// -- Nodes: what to draw.

/** What is at hand for the elements of a view: the item an entry or a record is for, the view's input and its state, and the view's reads, opaque, whose values its sources reach (none in a copy). */
export interface At { item?: Typed; input?: Typed; state?: State; ids?: Set<string>; purpose?: object; reads?: object }

/** What every node says of itself, once planned: its `slot` among its siblings, by which the next plan's node of it is found, and its `sig`, which changes with the node apart from the elements it holds. */
export interface Planned { slot: string; sig: string; /** The element's `id`, where it has one that is valid and no other element's. */ id?: string }

/**
 * An element that doesn't resolve, in its place; or one whose source waits on the view's `read`: `loading` until it
 * first answers, or its `problem` where it failed or access to it is lost.
 */
export interface NoteNode { t: 'note'; text: string; read?: string; loading?: boolean; problem?: { code?: string; status?: number; detail?: string } }
/** `markdown` where its text is Markdown, made of parts: draw it with `markdown`. */
export interface TextNode { t: 'text'; text: string; role: TextRole; markdown?: boolean }
export interface NoticeNode { t: 'notice'; tone: Tone; title?: string; text: string; actions: Node[] }
export interface SectionNode { t: 'section'; title?: string; summary?: string; icon?: string; collapsed: boolean; emphasis?: Emphasis; actions: Node[]; body: Node[] }
/** Sections of which one is shown at a time; `state` is the text of the view's state that holds which, where there is one. */
export interface TabsNode { t: 'tabs'; state?: { name: string; value?: string }; tabs: SectionNode[] }
/** A way to another view, of the same facet or of `facet`, a listed name, or to a web address (`url`); `input` is what the view takes, typed by it where it has no `type`. */
export interface LinkNode {
  t: 'link'; facet?: string; view: string; label: string; icon?: string; emphasis: Emphasis; menu: boolean; present: Present; url?: string
  input?: { type?: number; schema?: Schema; value: any }
  /** A label made of parts as Markdown, of which `label` is the text alone. */
  markdown?: string
}
/** One place an entry of a key finds things: a facet's view of a reference, with the prefix of its keys and the facet's title where there are several, or the facet's own things of a key alias. */
export interface LookupTarget { facet: string; view?: string; alias?: number; prefix?: string; title?: string }
/** Where an entry of a key finds the things it chooses among (key_options). */
export interface Lookup { targets: LookupTarget[] }
/** A reference to another facet's view of a thing, with the prefix its keys start with where there are several. */
export interface Ref { facet: string; view: string; prefix?: string }
/** A value as it is: of a call, or of the item at hand (`value`, with no `me`). */
export interface ShowNode { t: 'show'; me?: Method; input?: any; scopePath?: Path; value?: any; schema: Schema; display?: DisplayJson; f: Facet; at: At }
export interface DividerNode { t: 'divider'; label?: string }
export interface IconNode { t: 'icon'; name: string; tone?: Tone; label?: string }
export interface StackNode { t: 'stack'; capability?: string; arguments?: Record<string, Typed>; axis: 'vertical' | 'horizontal'; wrap: boolean; align?: string; justify?: string; density: Density; body: Node[] }
export interface GridNode { t: 'grid'; columns?: number; tile: Width; density: Density; body: Node[] }
export interface CardNode { t: 'card'; title?: string; summary?: string; icon?: string; emphasis?: Emphasis; open?: LinkNode | NoteNode | TextNode; actions: Node[]; body: Node[] }
export interface PaneNode { t: 'pane'; title?: string; width?: Width; body: Node[] }
export interface SplitNode { t: 'split'; panes: PaneNode[] }
export interface MenuNode { t: 'menu'; label: string; icon?: string; emphasis: Emphasis; items: Node[] }
/** An image, a video or a sound; `url` is none where it isn't an `https` or a `data` URL (draw its `alt`). */
export interface MediaNode { t: 'media'; url?: string; kind: 'image' | 'video' | 'audio'; alt: string; size: MediaSize }
/** One value of the view's state a person sets. */
export interface InputNode {
  t: 'input'; f: Facet; at: At; name: string; schema: Schema; value?: any; label?: string; help?: string; placeholder?: string
  control?: Control; options?: CollectionNode | NoteNode; choices?: { value: any; label: string; icon?: string }[]; min?: any; max?: any; step?: any
}

/** One entry of a form, for a field of the call's input. */
export interface FormEntry {
  parameters?: import('./parameters.js').ParameterPlan<Schema>
  /** Its path's field names joined by `.`; empty for a whole input. */
  name: string
  path: Path
  schema: Schema
  required: boolean
  label: string
  help?: string
  placeholder?: string
  /** How it asks; none for a struct, a union, a list or a map, which are drawn entry by entry. */
  control?: Control
  /** The things to choose from, where the view names them. */
  options?: CollectionNode | NoteNode
  /** The values to choose from. */
  choices?: { value: any; label: string; icon?: string }[]
  /** The name of the value of the view's state it starts from and writes, and the value now. */
  state?: string
  stateValue?: any
  /** Where the things to choose from are, read when the person turns to the entry, for a key with no `options`. */
  lookup?: Lookup
  /** A required filter, asked in a form at the head of its collection. */
  head?: boolean
  /** The index of its step, for a form with steps. */
  step?: number
}

/** A form or an action: a button that makes `me`'s call, where it has one. */
export interface FormNode extends Planned {
  t: 'form' | 'action'
  /** One bound command per selected item for a bulk operation. */
  each?: FormNode[]
  /** One multiline entry with a prompt that can stand without a heading. */
  prompt?: boolean
  /** After creating, clear just the unchanged text that was submitted. */
  clearOnCreate?: boolean
  me?: Method
  f: Facet
  at: At
  label: string
  icon?: string
  /** Its emphasis, or else `danger` for an effect of `delete`. */
  emphasis: Emphasis
  /** In its place's menu of more commands. */
  menu: boolean
  /** Whether it can be pressed or sent. */
  enabled: boolean
  /** The question to answer first: the view's, or else one for a danger command with nothing to undo it. */
  confirm?: string
  result?: DisplayJson
  then?: ViewLinkJson
  /** The writes to the view's state, made once the call succeeds, or at once with no call. */
  write: WriteJson[]
  /** The reads of the view made again once the call succeeds (`ViewReads.refresh`); where none, the ordinary refresh. */
  refresh?: string[]
  /** The writes made where the call fails; what was entered stays. */
  failure: WriteJson[]
  /** The call that undoes it, resolved with what is at hand. */
  undo?: { me: Method; input?: any }
  /** The input the view's `set` fills and any values kept for this edit. */
  base?: any
  entries: FormEntry[]
  /** Forms only: how it is presented, its summary at the head and the text of the button that makes the call. */
  present?: Present
  summary?: string
  submit?: string
  steps?: { title?: string; summary?: string; entries: FormEntry[] }[]
  /** One entry for the whole input. */
  whole?: boolean
  /** The call made when the form is drawn, whose result `startValues` reads. */
  load?: { me: Method; input?: any }
  initial?: AssignJson[]
  /** Explicit assignments that fill neither an entry nor a part the call binds. */
  kept?: Path[]
  /** The values the entries start with, by entry name, where there is no `load`. */
  start?: { [name: string]: any }
}

/** Where a collection's entry parts are, each a path into a thing. */
export interface ItemPaths {
  title?: Path; subtitle?: Path; summary?: Path; status?: Path; person?: Path; image?: Path; time?: Path
  badges: Path[]
  id?: Path; parent?: Path; body?: Path
}
export interface Column { path: Path; schema: Schema; title: string }
/** The source of a node: the result of its call (`me`, with its `input`), or the item at hand (`value`). */
export interface Source { me?: Method; input?: any; schema: Schema; value?: any }

export interface CollectionNode extends Source {
  follow?: FollowJson
  scopePath?: Path
  t: 'collection'
  f: Facet
  at: At
  /** Its call answers a stream. */
  stream: boolean
  path: Path
  /** The schema of one thing. */
  thing: Schema
  item: ItemPaths
  key?: Path
  remove?: Path
  columns: Column[]
  layout: Layout
  parent?: Path
  /** The part of a thing that says its group: set, or for a board its status. */
  group?: Path
  /** For a board: its lanes in the order of the group's enum. */
  lanes?: (Badge & { value: string })[]
  open?: ViewLinkJson
  /** The commands on each entry and the elements drawn for each, templates: planned for a thing by `entryOf` and `eachOf`. */
  actions: ElementJson[]
  each?: ElementJson[]
  density: Density
  /** What a person chooses writes: the state, whether several, and its value now. */
  select?: { state: string; many: boolean; value?: any }
  /** A search box narrows the entries by their titles. */
  search: boolean
  /** What the box of a query says in it: the description of the field it fills. */
  hint?: string
  sorts: { path: Path; descending: boolean; label: string }[]
  /** The commands on the collection as a whole, as nodes. */
  commands: Node[]
  /** The commands on chosen entries and on each group, templates: planned by `bulkOf` and `groupCommands`. */
  bulk: ElementJson[]
  groupActions: ElementJson[]
  add?: Node
  /** The part of the call's input a search box fills. */
  query?: Path
  /** The parts of the call's input a person sets above the entries, asked as a form's entries are. */
  filters: FormEntry[]
  page?: { token: Path; next: Path }
  empty?: string
}

export interface RecordNode extends Source {
  t: 'record'
  f: Facet
  at: At
  path: Path
  thing: Schema
  item: ItemPaths
  groups?: { title?: string; fields: Path[]; columns?: number }[]
  actions: ElementJson[]
  /** Where a card without a title is headed by this record: the card's icon, link and commands, to draw in the heading. */
  lead?: { icon?: string; open?: LinkNode | NoteNode | TextNode; actions: Node[] }
}

export interface ContentNode extends Source {
  t: 'content'
  f: Facet
  at: At
  path: Path
  mediaType?: string
  /** Where the value of the field of role `media_type` beside the body is. */
  mediaPath?: Path
  /** The body is `bytes`, base64 in JSON. */
  bytes: boolean
  /** Its call answers a stream: each item adds to the body. */
  stream: boolean
  actions: ElementJson[]
}

export interface MetricNode extends Source {
  t: 'metric'
  f: Facet
  at: At
  path: Path
  /** The schema of the part shown. */
  shown: Schema
  label: string
  of?: Path
}

export type Node = (
  | NoteNode | TextNode | NoticeNode | SectionNode | TabsNode | LinkNode | ShowNode | FormNode
  | CollectionNode | RecordNode | ContentNode | MetricNode | EmbedNode | DividerNode | IconNode | StackNode | GridNode
  | CardNode | PaneNode | SplitNode | MenuNode | MediaNode | InputNode
) & Partial<Planned>

/** A code asset of a facet, as the tag's `x-sparrow-code` lists it (sparrow.views.code). */
export interface CodeEntry {
  kind: 'sparrow.web' | 'sparrow.module'
  name?: string
  /** 0x01 || SHA-256, base64url without padding. */
  hash: string
  mediaType: string
  size: number
  /** The hosts a module is written for, as `vscode` or `web`. */
  hosts?: string[]
}

/** An embed: the web asset it names, where the manifest has it, and what to draw instead. */
export interface EmbedNode {
  t: 'embed'
  web: string
  asset?: CodeEntry
  height?: number
  item?: any
  input?: any
  fallback: Node[]
}

/** A view as what to draw, with its state. */
export interface ViewNode { title: string; summary?: string; icon?: string; width?: Width; fill: boolean; state: State; actions: Node[]; body: Node[] }

// -- What a node reads from a value.

/** A value as a badge: its title, tone and icon. */
export interface Badge { text: string; tone: Tone; icon?: string }

/** The entry of a thing in a collection. */
export interface Entry {
  title: string
  /** The content of a timeline entry whose title has role body. */
  body?: Body
  subtitle?: string
  summary?: string
  status?: Badge
  /** The timestamp as it is; `when` makes the text. */
  time?: string
  person?: string
  /** An image to show: a URL or a data URL. */
  image?: string
  badges?: Badge[]
  thing: Typed
  /** The thing's key as it is, and as JSON text. */
  id?: any
  key?: string
  /** The key of its parent, as JSON text. */
  parent?: string
  /** The value of its group, with the group's title, tone and icon. */
  group?: Badge & { value: any }
  /** Its cells, for a table: one tree for each of the node's columns. */
  cells?: Tree[]
  /** The view it opens, with the thing at hand; text where it names a facet the caller's schema doesn't list. */
  open?: LinkNode | NoteNode | TextNode
  actions: Node[]
}

/** A field of a record, by what it is for. */
export type RecordField = { path: Path; label: string; schema: Schema; value: any } & (
  | { kind: 'content'; node: ContentNode | NoteNode }
  | { kind: 'collection'; node: CollectionNode | NoteNode }
  | { kind: 'url'; href: string }
  | { kind: 'image'; src: string }
  | { kind: 'id'; text: string }
  | { kind: 'ref'; text: string; link: LinkNode }
  | { kind: 'badge'; badge: Badge }
  | { kind: 'value'; tree: Tree; text: string }
)

/** A record read from a value. */
export interface RecordView {
  thing: Typed
  lead?: { icon?: string; open?: LinkNode | NoteNode | TextNode; actions: Node[] }
  heading: { title?: string; subtitle?: string; status?: Badge; time?: string; person?: string; image?: string; badges?: Badge[] }
  /** The numbers it has no role for, to draw large. */
  tiles: { path: Path; label: string; text: string; tone?: Tone }[]
  groups: { title?: string; fields: RecordField[] }[]
  actions: Node[]
}

/** A body of a media type, ready to draw. */
export type Body =
  | { type: string; kind: 'markdown' | 'html' | 'text'; text: string; size: number }
  | { type: string; kind: 'image'; src: string; size: number }
  | { type: string; kind: 'binary'; size: number; data: string; bytes: boolean }

export interface MetricValue { label: string; text: string; tone?: Tone; /** From 0 to 1, with an `of`. */ share?: number }

/** A value drawn by its type. */
export type Tree =
  | { k: 'none' }
  | { k: 'text'; v: string; tone?: Tone }
  | { k: 'time'; v: string }
  | { k: 'content'; c: Body }
  | { k: 'fields'; f: [string, Tree][] }
  | { k: 'variant'; title: string; v: Tree; tone?: Tone }
  | { k: 'list'; items: Tree[] }
  | { k: 'table'; head: string[]; rows: Tree[][] }
  | { k: 'map'; entries: [Tree, Tree][] }
  /** Bytes as their text, or as hexadecimal digits, with their length. */
  | { k: 'bytes'; v: string; hex?: boolean; size: number }
  /** A way to another view: of `facet`, a listed name, with the value as its input. */
  | { k: 'ref'; v: string; to: { facet: string; view: string; input?: { value: any } } }

/** A block of CommonMark. */
export type MdBlock =
  | { t: 'p'; c: MdInline[] }
  | { t: 'h'; level: number; c: MdInline[] }
  | { t: 'ul' | 'ol'; start?: number; tight: boolean; items: MdBlock[][] }
  | { t: 'quote'; c: MdBlock[] }
  | { t: 'code'; lang?: string; text: string }
  | { t: 'hr' }
export type MdInline =
  | { t: 'text'; text: string }
  | { t: 'em' | 'strong' | 'del'; c: MdInline[] }
  | { t: 'code'; text: string }
  | { t: 'br' }
  | { t: 'a'; href: string; title?: string; c: MdInline[] }
  | { t: 'img'; src: string; alt: string; title?: string }

// -- Functions.

/** A name in words (sparrow.views.descriptions.name_in_words). */
export function words(name: string): string
/** The effect of a method by the first word of its name, where its route says none. */
export function effectOf(name: string): Effect
/** What the document says of each facet the caller sees: its methods by MethodId, its types by TypeId. */
export function describe(doc: any): Model
/** The facets a person can open: all but the hub's own `sparrow.views`. */
export function methodNamed(f: Facet | undefined, name: string): { me: Method; code?: undefined; detail?: undefined } | { me?: undefined; code: 'invalid_argument' | 'not_found'; detail: string }
export function callName(me: Method): string

export function listed(m: Pick<Model, 'facets'>): Facet[]
/** The interfaces two or more listed facets implement, other than Sparrow's own, with those facets' names. */
export function interfaces(m: Pick<Model, 'facets'>): Map<string, string[]>
/** What the group of an interface is named: the title every one of its facets that has one shares, or else the interface's name. */
export function ifaceTitle(m: Pick<Model, 'facets'>, iface: string, names: string[]): string

/** The explorer of a facet, a view with a section for each method. */
export function explorer(m: Model, f: Facet): ViewJson

/** The schema of a type of a facet by its TypeId, a built-in one or a named one; none where the facet has no such type. */
export function typeById(f: Facet | undefined, id: number): Schema | undefined

/** The type a schema stands for, its aliases and optional passed through. */
export function shape(m: Model, s: Schema): Schema
export function kind(s: Schema): Kind
/** The fields of a struct or the variants of a union, in tag order: [name, tag, schema]. */
export function members(m: Model, s: Schema): [string, number, Schema][]
/** The title of a field, a variant or a value: its own, or its name in words. */
export function title(s: Schema | undefined, name: string): string
/** The title of an enum's value. */
export function valueTitle(u: Schema, v: string): string
/** The type a path reaches from a type, and the names it passes; undefined where it leads nowhere. */
export function typeAt(m: Model, s: Schema, path?: Path): { schema: Schema; names: string[] } | undefined
/** The part of a value a path reaches; undefined where it is absent. */
export function valueAt(m: Model, s: Schema, v: any, path?: Path): any
/** A copy of a value with the part a path reaches set. */
export function setAt(m: Model, s: Schema, base: any, path: Path, value: any): any
/** Whether a form for a type can't be drawn: it reaches dynamic values. */
export function reachesDynamic(m: Model, s: Schema): boolean

/** The role a field's schema plays in its struct, where its type can play it. */
export function roleOf(m: Model, s: Schema): Role | undefined
/** The paths of a struct's fields by role, in tag order. */
export function rolesOf(m: Model, thing: Schema): { [role in Role]?: Path[] }
/** The facet a name names, with the `<link-id>/` steps of the view's own facet; none where the caller's schema lists none. */
export function namedFacet(m: Model, f: Facet, name: any): string | undefined
/** The `x-sparrow-ref` of a field's schema or its aliases, where its type can be a key. */
export function refsOf(m: Model, s: Schema): Ref[]
export function refFor(refs: Ref[], v: any): Ref | undefined
export function itemsOf(m: Model, s: Schema): Schema
/** The way a value leads to another facet's view, where it does: a reference, or a facet's name of role `facet`. */
export function linkOf(m: Model, f: Facet | undefined, s: Schema | undefined, v: any): LinkNode | undefined
/** The tone of a value of an enum or a union, where the type gives it one. */
export function toneOf(m: Model, s: Schema, v: any): Tone | undefined
/** A value as a badge: its title, its tone (neutral where none) and its icon's name. */
export function badge(m: Model, s: Schema, v: any): Badge
/** A number with its unit: bytes, durations, shares and counts. */
export function amount(unit: string | undefined, n: number): string
export function unitOf(m: Model, s: Schema): string | undefined
/** A timestamp for a person: the time from now within a week of it, else the time in their zone; `full` is the time in full. */
export function when(v: string, now?: number, locale?: string): { text: string; full: string }
/** A value as one line of text, by its type. */
export function format(m: Model, s: Schema, v: any, now?: number): string
/** A URL a renderer may open or show; undefined for any other than http, https, mailto (not for an image) and data of an image (for an image). */
export function safeUrl(u: string, image?: boolean): string | undefined
/** Bytes from base64, and base64 from bytes. */
export function fromBase64(b64: string | undefined): Uint8Array
export function toBase64(bytes: Uint8Array): string
/** Bytes as hexadecimal digits, and back; undefined for text that isn't an even run of them. */
export function toHex(bytes: Uint8Array): string
export function fromHex(text: string): Uint8Array | undefined
/** The name a download is saved under: the method's title and the extension of its media type. */
export function fileName(me: Method, type?: string): string
export function downloaded(me: Method, status: number, type: string | null | undefined, rest: string | null | undefined, bytes: Uint8Array): Download
/** A body of a media type, ready to draw; HTML is for the renderer to sanitize. */
export function bodyOf(mediaType: string, v: string, bytes?: boolean): Body
/** A text of CommonMark as blocks of plain data, with no raw HTML and only safe links. */
export function markdown(text: string): MdBlock[]
/** The text alone of a line of Markdown, as a heading or a label shows it. */
export function plainText(md: string): string

/** The commands of an element: its action, form, link and menu elements as nodes, with `at` at hand. */
export function commands(m: Model, f: Facet, elements?: ElementJson[], at?: At): Node[]
/** The elements of a view as nodes, notes where one doesn't resolve. */
export function plan(m: Model, f: Facet, elements: ElementJson[], at?: At): Node[]
/** A link or address can carry just a value and optional type id. */
export type ViewInput = { type?: number; schema?: Schema; value: any }
/** The element variants every renderer draws, of which a stack's body is made where it has enhancements. */
export const CORE: readonly string[]
/** The element variants this renderer draws, what `planView` assumes where a host gives none. */
export const RENDERS: ReadonlySet<string>
/** A copy of a view with each stack's enhancement chosen for a renderer that draws the element variants of `supports`: its first branch that renderer draws whole, else its body. */
export function resolveView(v: ViewJson, supports?: ReadonlySet<string>): ViewJson
/**
 * A view as what to draw, for the input a link built, with `state` where it is kept from a view before (else the state it starts with), `item` at hand where it is built from a node, and the enhancements of its stacks a renderer drawing `supports` draws.
 * With `reads`, the view's reads its active elements need are made, and those neither this plan nor what was drawn of the one before used are dropped; without, a source of a read is a note.
 */
export function planView(m: Model, f: Facet, v: ViewJson, input?: ViewInput, state?: State, item?: Typed, supports?: ReadonlySet<string>, reads?: ViewReads): ViewNode

/** How a host makes a read: the call of `method` with `input`, its answer or a thrown error (with the hub's `problem`, where it has one); `signal` aborts it. */
export type ReadRun = (method: Method, input: any, signal: AbortSignal) => Promise<any>

/**
 * The reads of one open view (sparrow.views.reactive.dependencies). Make one per open view and give it to every
 * `planView` of it; plan the view again when `changed` is called, which is once for the reads that answer together,
 * and only where a value changed. Only idempotent reads of one value are made. A read is shared by every source that
 * names it with the same input, waits (no call) while its call lacks a required argument, and is dropped, its call
 * aborted, once plans stop using it; a late answer is ignored. A source of a read with no value yet plans as a
 * loading note, a failed one as a note with its `problem`.
 */
export class ViewReads {
  constructor(run: ReadRun, changed: () => void)
  /** Whether any read is on its way. */
  readonly busy: boolean
  /** The reads of these names made again, of all where none are named, each keeping its value until its answer replaces it, unless that answer is that access is lost. */
  refresh(names?: string[]): void
  /** Every read aborted and forgotten; `changed` isn't called again. */
  dispose(): void
}

// -- State and conditions.

/** The state a view declares, each value from its `initial`; or the problem. */
export function initialState(m: Model, f: Facet, v: ViewJson, input?: ViewInput): { state: State; error?: undefined } | { error: string; state?: undefined }
/** The state of a new view, the values of the old one kept for each name and type the new one declares too. */
export function carryState(m: Model, old: State | undefined, next: State): State
/** The state with one value written. */
export function writeState(state: State, name: string, value: any): State
/** The state after the writes of an action or a form, in order, with `at` at hand; or the problem. */
export function applyWrites(m: Model, state: State, writes?: WriteJson[], at?: At): { state: State; error?: undefined } | { error: string; state?: undefined }
/** Whether a value holds something: it is there, and is none of `false`, empty text or an empty list, set or map. */
export function holds(m: Model, s: Schema, v: any): boolean
/** Whether a condition is true of the values at hand; throws where it doesn't resolve. */
export function test(m: Model, cond: ConditionJson, at?: At): boolean
/** A literal as a value of the type it sets; none where it doesn't read as one. */
export function literal(m: Model, s: Schema, lit: LiteralJson): { v: any } | undefined
/** A view with the patches of a `patch` applied in order, with the `sets` they make of its state and how many `skipped` for naming what the view doesn't have. */
export function patchView(view: ViewJson, patches: PatchJson[]): { view: ViewJson; sets: { name: string; value?: any }[]; skipped: number }

/** The control an entry asks with, by its type and description. */
export function controlOf(m: Model, s: Schema): Control | undefined
/** Whether an optional entry of a type is left unset by leaving it empty, with no switch of its own. */
export function emptyIsAbsent(m: Model, s: Schema): boolean
/** Where an entry of a type finds the things it chooses among, where the type is a key. */
export function lookupOf(m: Model, f: Facet, s: Schema): Lookup | undefined
/** The collection of a facet's main view whose things a target of an entry's lookup offers; none where there is none, or its call needs a filter. */
export function lookupIn(m: Model, target: LookupTarget, main: ViewJson | undefined): CollectionNode | undefined
/** The things to choose among, from entries: each by its title, with its key. */
export function choicesOf(entries: Entry[], target?: LookupTarget): { title: string; value: any }[]
/** A form ready to edit and submit, retaining the assignments from this load. */
export function beginForm(m: Model, node: FormNode, item?: Typed): FormNode & { start: Record<string, any> }
/** The entries alone, by name. Use beginForm to keep the submission values too. */
export function startValues(m: Model, node: FormNode, item?: Typed): { [name: string]: any }
/** The input a form's call is made with, from what was entered by entry name. */
export function optionRows(entries: Entry[], selected: Iterable<string>): (Pick<Entry, "title" | "subtitle" | "summary"> & { key: string; missing?: boolean })[]
export function optionValues(rows: { key: string }[], selected: Set<string>): any[]
export function formInput(m: Model, node: FormNode, entered: { [name: string]: any }): any
/** Whether a node's call is made again after a form or action of the view succeeds. */
export function reloadable(n: Node): boolean
export function progressRead(n: Node): boolean
export function progressUpdates(refresh: () => void): { report(): void; finish(): void; stop(): void }
/** The view a form's `then` opens with the result at hand; text where it names a facet the caller's schema doesn't list. */
export function thenLink(m: Model, node: FormNode, result: any): LinkNode | NoteNode | TextNode

/** The things a result, or an item of a stream, holds for a collection. */
export function thingsOf(m: Model, node: CollectionNode, value: any): any[]
/** The entry of one thing; `index` is its position, for a title it lacks. */
export function entryOf(m: Model, node: CollectionNode, value: any, index?: number): Entry
/** The entries after a result or an item of a stream. */
export function keep(m: Model, node: CollectionNode, entries: Entry[], x: any): Entry[]
/** A progress report from a log stream, independent of its log entries. */
export function progressOf(m: Model, node: CollectionNode, x: any): Progress | undefined
/** The entries of a result, or of the node's own value. */
export function entriesOf(m: Model, node: CollectionNode, value?: any): Entry[]
/** The input of a collection's call for the text of its search box and the token of the page to get. */
export function inputOf(m: Model, node: CollectionNode, ask?: { query?: string; token?: any; filters?: Record<string, any>; after?: number }): any
/** The required filters that have no value yet; no call is made while there are any. */
export function emptyFilters(node: CollectionNode, filters?: Record<string, any>): FormEntry[]
/** The token of the next page a result holds, of whatever type. */
export function nextToken(m: Model, node: CollectionNode, result: any): any
/** Entries as a tree: a thing whose parent isn't there at the top. */
export function nest(entries: Entry[]): { entry: Entry; children: ReturnType<typeof nest> }[]
/** Entries in the lanes of a board. */
export function lanes(node: CollectionNode, entries: Entry[]): (Partial<Badge> & { value?: any; entries: Entry[] })[]
/** Entries along their time, those without one last. */
export function along(entries: Entry[]): Entry[]
/** The type of the things a collection draws of a value of a type: the items of the list its path reaches, or what it reaches. */
export function thingType(m: Model, schema: Schema, path?: Path): Schema | undefined
/** The elements a collection with `each` draws for an entry, in place of the entry. */
export function eachOf(m: Model, node: CollectionNode, entry: Entry): Node[]
/** The entries whose titles hold the text, without case. */
export function searchEntries(entries: Entry[], text: string): Entry[]
/** The entries in the order of one of the collection's sorts, by its index; as they came without one; turned about where `turned`. */
export function sortEntries(m: Model, node: CollectionNode, entries: Entry[], sort?: number, turned?: boolean): Entry[]
/** The way a collection's sort runs, by its index and whether it is turned about. */
export function sortWay(node: CollectionNode, sort: number | undefined, turned?: boolean): 'ascending' | 'descending'
/** Entries under a heading for each value of the collection's group. */
export function groupEntries(node: CollectionNode, entries: Entry[]): (Partial<Badge> & { value?: any; entries: Entry[] })[]
/** The commands of one group of a collection, the group's value the item at hand. */
export function groupCommands(m: Model, node: CollectionNode, value: any): Node[]
/** The bulk commands for the entries chosen: each planned for the first, with `each` the nodes for every one, which one press makes the calls of. */
export function bulkOf(m: Model, node: CollectionNode, chosen: Entry[]): (Node & { each: Node[] })[]
/** The state a choice in a collection with `select` writes: the key of the entry chosen, or with `many` the keys of those chosen. */
export function choose(node: CollectionNode, entries: Entry[], chosen: Entry[]): any
/** Whether an entry is chosen by what the collection's state holds. */
export function isChosen(node: CollectionNode, entry: Entry, value?: any): boolean
/** A record read from a result, or from the node's own value; none where the thing is absent. */
export function recordOf(m: Model, node: RecordNode, value?: any): RecordView | undefined
/** A content's body from a result, or an item of a stream; none where it is absent. */
export function contentOf(m: Model, node: ContentNode, value?: any): (Body & { actions: Node[] }) | undefined
/** A metric's value; none where it is absent. */
export function metricOf(m: Model, node: MetricNode, value?: any): MetricValue | undefined

/** What a value breaks of the constraints of its type, with the titles on the way to it. */
export function check(m: Model, s: Schema, v: any, at?: string[], required?: boolean): { at: string[]; msg: string }[]
/** What the values entered in a form break, those of one step where it is given. */
export function checkForm(m: Model, node: FormNode, entered: { [name: string]: any }, step?: number): { at: string[]; msg: string }[]
/** An edited map in its wire form, rejecting repeated keys. */
export function mapValue(entries: [any, any][], pairs: boolean): Record<string, any> | [any, any][]
/** A value drawn by its type. */
export function draw(m: Model, f: Facet, s: Schema | undefined, v: any): Tree
/** What a display makes of one result, or of one item of a stream: a block for each item. */
export function present(m: Model, f: Facet, s: Schema, v: any, display?: DisplayJson, at?: At): {
  head?: string[]
  blocks: { tree?: Tree; cells?: Tree[]; each: Node[] }[]
  list?: boolean
}
/** What an item of a stream does to the entries a display keeps: `{key}`, `{remove}`, or nothing. */
export function keyed(m: Model, s: Schema, x: any, display: DisplayJson): { key: string } | { remove: string } | undefined
/** Draws the items of a stream into a box as they arrive, one entry for each key with the display's `key`. */
export function follow<B extends { append(...n: any[]): void; replaceChildren(...n: any[]): void }, E extends { remove(): void; replaceWith(n: E): void }>(
  box: B, items: AsyncIterable<any>, display: DisplayJson | undefined, decide: (x: any) => ReturnType<typeof keyed>,
  make: () => E, draw: (into: any, x: any, key?: string) => void, none?: () => E, retire?: (entry: B | E) => void,
): Promise<void>

/** The request of a call: a POST to the method's route with its input as JSON, or an upload's bytes with the rest of its input in the query. */
export function request(m: Model, me: Method, input?: any): { path: string; body: string | Uint8Array; type: string }
/** What a failed call says: its title, status, code and message, and its details drawn by their type. */
export function lostAccess(p?: { code?: string; status?: number }): boolean
export function problem(m: Model, f: Facet | undefined, p: { code?: string; status?: number; detail?: string; details?: { type: number; value: any } }): {
  title: string; status?: number; code?: string; detail: string; details?: { title: string; tree: Tree }
}
/** Where a facet's views are opened: the open method, the `facet` it is given, and the hub's own where the facet's fall back to it. */
export function viewsRoute(m: Model, listed: string): { me?: Method; own?: boolean; facet?: string; fallback?: { me?: Method; facet: string } }
/** The method that gives the hub's navigation: the views facet's `navigation`. */
export function navigationRoute(m: Model): Method | undefined
/** The body of an `open` call for a view; its input goes to a facet's own views alone. */
export function openBody(route: { facet?: string; own?: boolean }, view: string, input?: { type?: number; value: any }): { facet?: string; view: string; input?: { type?: number; value: any } }

/** How long, in ms, a stream waits before each try to open again. */
export const reopenWaits: number[]
/** Whether a call's failure is one a later try may not meet: the hub going away or unavailable, a gateway answering for a hub that restarts, or a connection that dropped. */
export function passes(e: unknown): boolean
/** The items of a stream that `open` makes, opened again after a wait where it fails for a reason that `passes`; `again` may answer a failure by another way, such as a renewed token, once between two items. */
export function reopening<T>(
  open: () => Promise<AsyncIterable<T>> | AsyncIterable<T>,
  o?: { signal?: AbortSignal; again?: (e: unknown) => Promise<boolean> | boolean; waits?: number[] },
): AsyncGenerator<T> & { onReopen(fresh: () => void): void }
/** Has `fresh` called before the first item of `items` that follows its opening again, where `items` can open again. */
export function onReopen(items: unknown, fresh: () => void): void
/** The `again` of `reopening` for a stream the hub ends as `unauthenticated`: it asks `renew` for a token to open it with, the one `used()` says it was opened with, and answers the failure where there is one. */
export function renewing(used: () => string | undefined, renew: (used: string) => Promise<boolean> | boolean): (e: unknown) => Promise<boolean>

export function unpack(tags: [string, string | undefined][], map?: Record<string, any>): Record<string, any> | undefined
export function pack(tags: [string, string | undefined][], values: Record<string, any>): Record<string, any>
