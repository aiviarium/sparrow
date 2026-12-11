import type { CodeEntry, Facet } from './view.js'

export const WEB: 'sparrow.web'
export const MODULE: 'sparrow.module'
export function codeOf(f: Facet | undefined, kind: string, name?: string): CodeEntry | undefined
export function modulesFor(f: Facet | undefined, host: string): CodeEntry[]
export function matches(e: CodeEntry, bytes: Uint8Array): Promise<boolean>
export function question(f: Facet, e: CodeEntry, hub: string): string
export function approval(setting: string, approved: string[], e: CodeEntry): 'yes' | 'no' | 'ask'
export function rpcCode(p: { status?: number; code?: string } | undefined): number

/** What a client does for the code it runs. */
export interface CodeHost {
  context(): any
  call(facet: string | undefined, method: string, input: any, signal?: AbortSignal): Promise<any>
  open(target: { facet?: string; view?: string; input?: any }): Promise<void> | void
  notify(notice: { text: string; tone?: string }): Promise<void> | void
  getState(): Promise<any> | any
  setState(value: any): Promise<void> | void
  resize(height: number): void
}

export interface Bridge {
  receive(msg: any): Promise<void>
  event(method: 'theme' | 'context', params: any): void
  close(): void
}
export function bridge(host: CodeHost, send: (msg: any) => void): Bridge

/** The bridge a module's activate gets. */
export interface ModuleBridge {
  context(): any
  call(method: string, input?: any, facet?: string): Promise<any>
  stream(method: string, input?: any, facet?: string): AsyncGenerator<any>
  open(target: { facet?: string; view?: string; input?: any }): Promise<void>
  notify(notice: { text: string; tone?: string }): Promise<void>
  getState(): Promise<any>
  setState(state: any): Promise<void>
  on(event: 'theme' | 'context', h: (params: any) => void): { dispose(): void }
  event(method: 'theme' | 'context', params: any): void
  close(): void
}
export function moduleBridge(host: CodeHost): ModuleBridge
