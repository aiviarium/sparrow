import type { NavNode, Navigation } from './nav.js'
import type { CollectionNode, Entry, Method, Model, Node, Typed, ViewNode } from './view.js'

export interface SectionSource {
  model: Model
  nav: Navigation
  node: NavNode
  held?: Typed
  signal?: AbortSignal
  call(me: Method, input: unknown, signal: AbortSignal, reopen: boolean): Promise<unknown>
  entries(n: CollectionNode, signal: AbortSignal, options: { ask: { token?: unknown }; start: Entry[]; each(rows: Entry[]): void }): Promise<{ entries: Entry[]; more?: unknown }>
}

export interface SectionUpdate {
  facet: string
  page?: ViewNode
  collection?: CollectionNode
  actions: Node[]
  entries: Entry[]
  more?: () => Promise<void> | false
  error?: unknown
  current(): boolean
}

export function watchSection(source: SectionSource, emit: (update: SectionUpdate) => void): { dispose(): void; reload(options?: { snapshotsOnly?: boolean }): void }
