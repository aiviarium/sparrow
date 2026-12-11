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
export type Intent = 'normal' | 'primary' | 'destructive'
export type Role = 'id' | 'title' | 'subtitle' | 'summary' | 'body' | 'media_type' | 'status' | 'progress' | 'created' | 'updated' | 'time' | 'person' | 'image' | 'url' | 'tag' | 'parent' | 'facet'
export type Control = 'text' | 'multiline' | 'markdown' | 'code' | 'secret' | 'choice' | 'toggle' | 'number' | 'date' | 'time' | 'date_time' | 'file' | 'hex'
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
  types: { [id: number]: { name: string; schema: Schema } }
}

/** What the document says of the facets the caller sees. */
export interface Model {
  title?: string
  schemas: { [name: string]: Schema }
  facets: { [name: string]: Facet }
}

// -- A view, in its JSON form.

export interface CallJson { method: number; set?: AssignJson[] }
export interface AssignJson { to: Path; from: SourceJson }
export type SourceJson = { item: Path } | { input: Path } | { value: LiteralJson }
export type LiteralJson = { bool: boolean } | { int: number } | { text: string }
export interface DisplayJson { path?: Path; fields?: Path[]; latest?: boolean; each?: ElementJson[]; key?: Path; remove?: Path }
export interface ShowJson { call?: CallJson; display?: DisplayJson }
export interface FormFieldJson { path: Path; label?: string; help?: string; control?: Control; options?: CollectionJson }
export interface ActionJson { call: CallJson; label?: string; icon?: string; intent?: Intent; confirm?: string; result?: DisplayJson; then?: ViewLinkJson }
export interface FormJson extends ActionJson { fields?: FormFieldJson[]; load?: CallJson; initial?: AssignJson[] }
export interface ViewLinkJson { view: string; label?: string; icon?: string; facet?: SourceJson; input?: { type?: number; set: AssignJson[] } }
export interface SectionJson { title?: string; summary?: string; icon?: string; collapsed?: boolean; body: ElementJson[] }
export interface ItemJson { title?: Path; subtitle?: Path; summary?: Path; status?: Path; time?: Path; person?: Path; image?: Path; badges?: Path[] }
export interface CollectionJson {
  call?: CallJson; path?: Path; key?: Path; remove?: Path; item?: ItemJson; columns?: Path[]; layout?: Layout; parent?: Path; group?: Path
  open?: ViewLinkJson; actions?: ElementJson[]; add?: FormJson; query?: Path; filters?: FormFieldJson[]; page?: { token: Path; next: Path }; empty?: string
}
export interface RecordJson { call?: CallJson; path?: Path; item?: ItemJson; groups?: { title?: string; fields: Path[] }[]; actions?: ElementJson[] }
export interface ContentJson { call?: CallJson; path?: Path; mediaType?: string; actions?: ElementJson[] }
export interface MetricJson { call?: CallJson; path?: Path; label?: string; of?: Path }
export interface NoticeJson { tone: Tone; title?: string; text: string }
export type ElementJson =
  | { text: string }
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
  | { tabs: { tabs: SectionJson[] } }
export interface ViewJson { title?: string; summary?: string; icon?: string; input?: number; actions?: ElementJson[]; body: ElementJson[] }

// -- Nodes: what to draw.

/** What is at hand for the elements of a view: the item an entry or a record is for, and the view's input. */
export interface At { item?: Typed; input?: Typed }

/** An element that doesn't resolve, in its place. */
export interface NoteNode { t: 'note'; text: string }
export interface TextNode { t: 'text'; text: string }
export interface NoticeNode { t: 'notice'; tone: Tone; title?: string; text: string }
export interface SectionNode { t: 'section'; title?: string; summary?: string; icon?: string; collapsed: boolean; body: Node[] }
export interface TabsNode { t: 'tabs'; tabs: SectionNode[] }
/** A way to another view, of the same facet or of `facet`, a listed name; `input` is what the view takes, typed by it where it has no `type`. */
export interface LinkNode { t: 'link'; facet?: string; view: string; label: string; icon?: string; input?: { type?: number; schema?: Schema; value: any } }
/** Where the things an entry of a key chooses among are: a facet, and the view a reference names or the alias that keys the things. */
/** One place an entry of a key finds things: a facet's view of a reference, with the prefix of its keys and the facet's title where there are several, or the facet's own things of a key alias. */
export interface LookupTarget { facet: string; view?: string; alias?: number; prefix?: string; title?: string }
/** Where an entry of a key finds the things it chooses among (key_options). */
export interface Lookup { targets: LookupTarget[] }
/** A reference to another facet's view of a thing, with the prefix its keys start with where there are several. */
export interface Ref { facet: string; view: string; prefix?: string }
/** A value as it is: of a call, or of the item at hand (`value`, with no `me`). */
export interface ShowNode { t: 'show'; me?: Method; input?: any; value?: any; schema: Schema; display?: DisplayJson; f: Facet; at: At }

/** One entry of a form, for a field of the call's input. */
export interface FormEntry {
  /** Its path's field names joined by `.`; empty for a whole input. */
  name: string
  path: Path
  schema: Schema
  required: boolean
  label: string
  help?: string
  /** How it asks; none for a struct, a union, a list or a map, which are drawn entry by entry. */
  control?: Control
  /** The things to choose from, where the view names them. */
  options?: CollectionNode | NoteNode
  /** Where the things to choose from are, read when the person turns to the entry, for a key with no `options`. */
  lookup?: Lookup
  /** A required filter, asked in a form at the head of its collection. */
  head?: boolean
}

/** A form or an action: a button that makes `me`'s call. */
export interface FormNode {
  t: 'form' | 'action'
  me: Method
  f: Facet
  at: At
  label: string
  icon?: string
  /** Its intent, or else `destructive` for an effect of `delete`. */
  intent: Intent
  /** The question to answer first: the view's, or else one for a destructive command. */
  confirm?: string
  result?: DisplayJson
  then?: ViewLinkJson
  /** The input the view's `set` fills; the entries come on top. */
  base?: any
  entries: FormEntry[]
  /** One entry for the whole input. */
  whole?: boolean
  /** The call made when the form is drawn, whose result `startValues` reads. */
  load?: { me: Method; input?: any }
  initial?: AssignJson[]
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
  group?: Path
  /** For a board: its lanes in the order of the group's enum. */
  lanes?: (Badge & { value: string })[]
  open?: ViewLinkJson
  actions: ElementJson[]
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
  groups?: { title?: string; fields: Path[] }[]
  actions: ElementJson[]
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

export type Node =
  | NoteNode | TextNode | NoticeNode | SectionNode | TabsNode | LinkNode | ShowNode | FormNode
  | CollectionNode | RecordNode | ContentNode | MetricNode | EmbedNode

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

/** A view as what to draw. */
export interface ViewNode { title: string; summary?: string; icon?: string; actions: Node[]; body: Node[] }

// -- What a node reads from a value.

/** A value as a badge: its title, tone and icon. */
export interface Badge { text: string; tone: Tone; icon?: string }

/** The entry of a thing in a collection. */
export interface Entry {
  title: string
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
  heading: { title?: string; subtitle?: string; status?: Badge; time?: string; person?: string; image?: string; badges?: Badge[] }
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
/** The facets to list for a filter, in groups: by interface where several implement one, else by the dotted prefix of their names. */
export function ifaceTitle(m: Pick<Model, 'facets'>, iface: string, names: string[]): string

export function groups(m: Pick<Model, 'facets'>, filter?: string): ({ prefix: string; iface?: undefined; names: string[] } | { iface: string; title: string; count: number; prefix?: undefined; names: string[] })[]
/** What the fragment of an address names: the facet, the view, the view's input and whether the explorer is open. */
export function routeOf(hash: string): { facet: string; view: string; api: boolean; input?: { type?: number; value: any } }
/** The fragment that names a route; routeOf reads it back. */
export function hashOf(route: { facet?: string; view?: string; input?: { type?: number; value: any }; api?: boolean }): string
/** The explorer of a facet, a view with a section for each method. */
export function explorer(m: Model, f: Facet): ViewJson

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

/** The commands of an element: its action, form and link elements as nodes, with `at` at hand. */
export function commands(m: Model, f: Facet, elements?: ElementJson[], at?: At): Node[]
/** The elements of a view as nodes, notes where one doesn't resolve. */
export function plan(m: Model, f: Facet, elements: ElementJson[], at?: At): Node[]
/** A view as what to draw, for the input a link built. */
export function planView(m: Model, f: Facet, v: ViewJson, input?: (Typed & { type: number }) | { type?: undefined; value: any }): ViewNode
/** The control an entry asks with, by its type and description. */
export function controlOf(m: Model, s: Schema): Control | undefined
/** Where an entry of a type finds the things it chooses among, where the type is a key. */
export function lookupOf(m: Model, f: Facet, s: Schema): Lookup | undefined
/** The collection of a facet's main view whose things a target of an entry's lookup offers; none where there is none, or its call needs a filter. */
export function lookupIn(m: Model, target: LookupTarget, main: ViewJson | undefined): CollectionNode | undefined
/** The things to choose among, from entries: each by its title, with its key. */
export function choicesOf(entries: Entry[], target?: LookupTarget): { title: string; value: any }[]
/** The values a form's entries start with, by entry name, from the item its `initial` reads. */
export function startValues(m: Model, node: FormNode, item?: Typed): { [name: string]: any }
/** The input a form's call is made with, from what was entered by entry name. */
export function formInput(m: Model, node: FormNode, entered: { [name: string]: any }): any
/** Whether a node's call is made again after a form or action of the view succeeds. */
export function reloadable(n: Node): boolean
/** The view a form's `then` opens with the result at hand; text where it names a facet the caller's schema doesn't list. */
export function thenLink(m: Model, node: FormNode, result: any): LinkNode | NoteNode | TextNode

/** The things a result, or an item of a stream, holds for a collection. */
export function thingsOf(m: Model, node: CollectionNode, value: any): any[]
/** The entry of one thing; `index` is its position, for a title it lacks. */
export function entryOf(m: Model, node: CollectionNode, value: any, index?: number): Entry
/** The entries after a result or an item of a stream. */
export function keep(m: Model, node: CollectionNode, entries: Entry[], x: any): Entry[]
/** The entries of a result, or of the node's own value. */
export function entriesOf(m: Model, node: CollectionNode, value?: any): Entry[]
/** The input of a collection's call for the text of its search box and the token of the page to get. */
export function inputOf(m: Model, node: CollectionNode, ask?: { query?: string; token?: any; filters?: Record<string, any> }): any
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
/** A record read from a result, or from the node's own value; none where the thing is absent. */
export function recordOf(m: Model, node: RecordNode, value?: any): RecordView | undefined
/** A content's body from a result, or an item of a stream; none where it is absent. */
export function contentOf(m: Model, node: ContentNode, value?: any): (Body & { actions: Node[] }) | undefined
/** A metric's value; none where it is absent. */
export function metricOf(m: Model, node: MetricNode, value?: any): MetricValue | undefined

/** What a value breaks of the constraints of its type, with the titles on the way to it. */
export function check(m: Model, s: Schema, v: any, at?: string[], required?: boolean): { at: string[]; msg: string }[]
/** What the values entered in a form break. */
export function checkForm(m: Model, node: FormNode, entered: { [name: string]: any }): { at: string[]; msg: string }[]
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
  make: () => E, draw: (into: any, x: any) => void, none?: () => E,
): Promise<void>

/** The request of a call: a POST to the method's route with its input as JSON, or an upload's bytes with the rest of its input in the query. */
export function request(m: Model, me: Method, input?: any): { path: string; body: string | Uint8Array; type: string }
/** What a failed call says: its title, status, code and message, and its details drawn by their type. */
export function problem(m: Model, f: Facet | undefined, p: { code?: string; status?: number; detail?: string; details?: { type: number; value: any } }): {
  title: string; status?: number; code?: string; detail: string; details?: { title: string; tree: Tree }
}
/** Where a facet's views are opened: the open method, the `facet` it is given, and the hub's own where the facet's fall back to it. */
export function viewsRoute(m: Model, listed: string): { me?: Method; own?: boolean; facet?: string; fallback?: { me?: Method; facet: string } }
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
