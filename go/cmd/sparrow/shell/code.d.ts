import type { CodeEntry, Facet } from './view.js'

export const WEB: 'sparrow.web'
export const MODULE: 'sparrow.module'
export function codeOf(f: Facet | undefined, kind: string, name?: string): CodeEntry | undefined
export function modulesFor(f: Facet | undefined, host: string): CodeEntry[]
export function matches(e: CodeEntry, bytes: Uint8Array): Promise<boolean>
export function question(f: Facet, e: CodeEntry, hub: string): string
export function approval(setting: string, approved: string[], e: CodeEntry): 'yes' | 'no' | 'ask'
export function rpcCode(p: { status?: number; code?: string } | undefined): number

/** Where a call's output goes (sparrow.views.code.channel_shapes). */
export interface ChannelSink {
  item(value: any): void
  /** Bytes of the output's byte stream at the JSON pointer `path`, empty where the whole output is bytes. */
  data(path: string, bytes: Uint8Array, fin?: boolean): void
  /** The call's end: its result where the output is a single value, or the title of the problem it failed with. */
  end(r?: { value?: any; error?: string }): void
}

/** What the code does to the input of a call, each held back until the call's credit allows it. */
export interface Channel {
  send(value: any): Promise<void> | void
  write(path: string, bytes: Uint8Array, fin: boolean): Promise<void> | void
  /** Ends the input: its items and each byte stream not yet ended. */
  close(): Promise<void> | void
}

/** What a client does for the code it runs. */
export interface CodeHost {
  context(): any
  /** The result of a unary call, or the items of a server stream as an async iterator. */
  call(facet: string | undefined, method: string, input: any, signal?: AbortSignal): Promise<any>
  /**
   * A call of any other shape, made as the person; its channel, or a throw where the facet refuses it, which
   * ends the call with the message. Without it the bridge makes server streams alone, with `call`.
   */
  stream?(facet: string | undefined, method: string, input: any, sink: ChannelSink, signal: AbortSignal): Promise<Channel> | Channel
  open(target: { facet?: string; view?: string; input?: any }): Promise<void> | void
  notify(notice: { text: string; tone?: string }): Promise<void> | void
  getState(): Promise<any> | any
  setState(value: any): Promise<void> | void
  resize(height: number): void
}

/** The channel of a server stream that `start` calls, for a host without channels: its items go to the sink. */
export function serverStream(start: () => Promise<any>, sink: ChannelSink, signal: AbortSignal): Channel

export interface Bridge {
  receive(msg: any): Promise<void>
  event(method: 'theme' | 'context', params: any): void
  close(): void
}
export function bridge(host: CodeHost, send: (msg: any) => void): Bridge

/** A call of a method of any shape, as a module holds it. */
export interface CodeCall extends AsyncIterable<any> {
  /** Settles when the call ends: with its result where its output is a single value, or its error; at once, empty, where the code cancelled it. */
  readonly done: Promise<any>
  /** An item of the input stream. */
  send(value: any): void
  /** Bytes of the input's byte stream at the JSON pointer `path`, empty where the whole input is bytes; `fin` ends that stream. Kept once the call has taken them, in the call's credit; rejected where the call is over. */
  write(path: string, bytes: Uint8Array, fin?: boolean): Promise<void>
  /** Ends the input. */
  close(): void
  /** Ends the call, both ways. */
  cancel(): void
  /** Takes the bytes of the output's byte stream at `path`; those that came before it was set are handed to it at once. */
  ondata: ((path: string, bytes: Uint8Array, fin: boolean) => void) | undefined
}

/** The bridge a module's activate gets. */
export interface ModuleBridge {
  context(): any
  call(method: string, input?: any, facet?: string): Promise<any>
  /** Makes a call of any shape: iterate it for the output items; see {@link CodeCall}. */
  stream(method: string, input?: any, facet?: string): CodeCall
  open(target: { facet?: string; view?: string; input?: any }): Promise<void>
  notify(notice: { text: string; tone?: string }): Promise<void>
  getState(): Promise<any>
  setState(state: any): Promise<void>
  on(event: 'theme' | 'context', h: (params: any) => void): { dispose(): void }
  event(method: 'theme' | 'context', params: any): void
  close(): void
}
export function moduleBridge(host: CodeHost): ModuleBridge
