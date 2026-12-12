// The types of nav.js, written by hand: the hub's navigation as places to move through, what choosing one opens, the location text
// and the palette's ranking (sparrow.views.navigation). Keep it exact: test/nav.test.mjs checks that it declares every export of nav.js.
import type { State, CollectionNode, CollectionJson, Entry, LinkNode, Method, Model, Node, Path, Schema, ShowNode, SourceJson, Typed, ViewJson, ViewLinkJson, ViewNode } from './view.js'

export type NodeKind = 'page' | 'area' | 'collection' | 'set'
export type Purpose = 'home' | 'browse' | 'operate' | 'configure'
export type OpenMode = 'keep' | 'split' | 'tab'

/** A node of the hub's navigation, as the hub serves it (`NavNode`). */
export interface NavNodeJson {
  id: string
  facet: string
  kind?: NodeKind
  title?: string
  icon?: string
  summary?: string
  /** The node it stands under; `facet` where it is another's. */
  in?: { facet?: string; node: string }
  /** Stands under each thing of this kind of the collection node it names. */
  for?: { facet?: string; kind: string }
  purpose?: Purpose
  destination?: string
  entries?: string
  group?: string
  order?: number
  open?: ViewLinkJson
  opens?: OpenMode
  collection?: CollectionJson
  badge?: { call: any; path?: Path }
  keywords?: string[]
  files?: { facet?: SourceJson; path?: SourceJson; label?: string }[]
}

/** A node as `index` keeps it. */
export interface NavNode extends NavNodeJson {
  /** `facet:id`. */
  key: string
  /** Its place in the listing. */
  at: number
}

/** The navigation as what to walk. */
export interface Navigation {
  all: NavNode[]
  byKey: Map<string, NavNode>
  under: Map<string, NavNode[]>
  forKind: Map<string, NavNode[]>
  roots: NavNode[]
  memo: Map<any, any>
}

/** A place in a location: a node, and the key of a thing of it. */
export interface PlaceRef { facet: string; node: string; key?: any }

/** A place of a chain that stands. */
export interface ChainEntry {
  facet: string
  node: NavNode
  key?: any
  thing: boolean
  siblings: NavNode[]
  /** The thing at hand of the nodes under this place. */
  held?: Typed
}

export interface Location {
  places: PlaceRef[]
  view?: { facet: string; name: string; input?: any }
  state: { [name: string]: any }
  api?: string
  /** What of the text couldn't be read. */
  bad?: string
}

export interface Opened {
  facet: string
  link?: LinkNode
  view?: ViewJson | { title: string; body: any[] }
  item?: Typed
  note?: string
}

export interface BadgeCall { me: Method; input: any; path: Path; error?: undefined }
export interface Badge { text: string; tone: string; count?: number }

export interface Found<E> { marks: [number, number][]; score: number; entry?: E }

export const nodeKey: (facet: string, id: string) => string
/** The nodes of a navigation as what to walk. */
export function index(nodes: NavNodeJson[]): Navigation
/** What a lister is named in navigation. */
export function plainTitle(me: { title: string }): string
/** The key for looking up a node title from its view. An area with its own facet's main view uses the facet title. */
export const viewKey: (n: NavNodeJson) => string | undefined
/** The title of a node: its own, else the title of the view its `open` links to (in `Model.viewTitles`, once read), its collection's lister's, or its facet's. */
export function titleOf(m: Model, n: NavNodeJson): string
/** The collection a node holds, as a view's `collection` element plans it, with `held` the item at hand. */
export function collectionOf(m: Model, n: NavNodeJson, held?: Typed): Node | undefined
/** The kind of the things a collection node holds. */
export const kindOfNode: (m: Model, n: NavNodeJson) => string | undefined
/** The nodes under a place: those `in` a node, and for a thing of a collection node those `for` its kind. */
export function children(m: Model, nav: Navigation, node?: NavNode, thing?: boolean): NavNode[]
/** The places of a location that stand, up to the first that doesn't. */
export function walk(m: Model, nav: Navigation, places: PlaceRef[]): ChainEntry[]
/** The thing at hand of the nodes under a place of a chain. */
export const heldUnder: (m: Model, entry: ChainEntry) => Typed | undefined
export function isWorkspace(m: Model, nav: Navigation, node: NavNode, thing?: boolean): boolean
/** The places a person sees: those of the deepest workspace they're in, or the root's. */
export function scope(m: Model, nav: Navigation, chain: ChainEntry[]): { at: number; nodes: NavNode[] }
export function siblingPlaces(m: Model, c: ChainEntry, entries?: Entry[]): { label: string; icon?: string; place: PlaceRef }[]
/** Nodes in sections by their `group`. */
export function grouped(nodes: NavNode[]): { group?: string; nodes: NavNode[] }[]
/** Nodes placed by their purpose. */
export function place(nodes: NavNode[], root?: boolean): { home?: NavNode; main: NavNode[]; aside: NavNode[] }
/** What choosing a place opens. */
export function opens(m: Model, nav: Navigation, node: NavNode, o?: { thing?: any; held?: Typed }): Opened
/** Whether a link a person followed from a collection node's page is the one that node's things open. */
export function isThingLink(node: NavNode, link: { view?: string; facet?: string }): boolean
export function badgeCall(m: Model, node: NavNode, held?: Typed): BadgeCall | { error: string } | undefined
export function badgeOf(m: Model, call: BadgeCall, result: any): Badge | undefined
/** A location as text, the path and query of a URI. */
export function formatLocation(l?: { places?: PlaceRef[]; view?: { facet: string; name?: string; input?: any }; state?: { [name: string]: any }; api?: string }): string
/** A location from its text. */
export function parseLocation(text: string): Location
export function score(query: string, text: string): { score: number; marks: [number, number][] }
export function rank<E extends { label: string; keywords?: string[]; facetTitle?: string }>(entries: E[], query: string): (E & { marks: [number, number][]; score: number })[]
/** What a thing a person has opened shows, as a view to plan. */
export const planOpened: (m: Model, o: { facet: string; view: ViewJson; item?: Typed }) => ViewNode
export function projects(m: Model, nav: Navigation): NavNode[][]
export interface Area { id: string; title: string; icon?: string; nodes: NavNode[]; scoped: boolean }
export function areas(m: Model, nav: Navigation, project?: NavNode, held?: Typed): Area[]
export interface Section { page: ViewNode; collection?: CollectionNode; actions: Node[]; reads: (ShowNode & {me: Method})[] }
export function section(m: Model, n: NavNode, held: Typed | undefined, view: ViewJson, old?: State, sets?: { name: string; value?: any }[]): Section | undefined
export function sectionActions(m: Model, show: ShowNode, result: unknown): Node[]
export function directPage(m: Model, nav: Navigation, node: NavNode, collection?: CollectionNode): boolean
export function sectionCommands(m: Model, nav: Navigation, node: NavNode, held: Typed | undefined, actions: Node[]): Node[]
export function sectionEntry(collection: CollectionNode, entries: Entry[], entry: Entry): { title: string; link?: LinkNode; state?: Record<string, unknown> } | undefined
export function destination(m: Model, n: NavNode, held: Typed | undefined, view: ViewJson, old?: State, sets?: { name: string; value?: any }[]): { page: ViewNode; collection: CollectionNode } | undefined
