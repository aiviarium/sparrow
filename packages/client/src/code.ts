// The bridge to the client, for a web asset a facet brings (sparrow.views.code.bridge_section, channels): JSON-RPC 2.0
// over postMessage from inside the asset's frame, and a stand-in for a WebSocket over the bytes of a call. Bundle it
// into the asset; it needs nothing but the frame it runs in.

/** The theme the client wears, as CSS values by name. */
export interface CodeTheme {
  kind: 'light' | 'dark' | 'contrast';
  tokens: Record<string, string>;
}

/** Where the asset runs. */
export interface CodeContext {
  /** The client, as `vscode` or `web`. */
  host: string;
  hub: string;
  facet: string;
  /** The view the asset is drawn in; empty for the main view. */
  view?: string;
  input?: unknown;
  item?: unknown;
  theme: CodeTheme;
}

/** A call of a method of any shape, made with `stream`. */
export interface CodeCall extends AsyncIterable<unknown> {
  /** Settles when the call ends: with its result where its output is a single value, or its error; at once, empty, where the code cancelled it. */
  readonly done: Promise<unknown>;
  /** An item of the input stream. */
  send(value: unknown): void;
  /**
   * Bytes of the input's byte stream at the JSON pointer `path` (`/data`), empty where the whole input is bytes; `fin`
   * ends that stream. The bytes are copied. Kept once the call has taken them, as its credit allows, in order; rejected
   * where the call is over.
   */
  write(path: string, bytes: Uint8Array, fin?: boolean): Promise<void>;
  /** Ends the input: its items and each byte stream not yet ended. */
  close(): void;
  /** Ends the call, both ways. */
  cancel(): void;
  /** Takes the bytes of the output's byte stream at `path`; those that came before it was set are handed to it at once. */
  ondata: ((path: string, bytes: Uint8Array, fin: boolean) => void) | undefined;
}

export interface CodeBridge {
  readonly context: CodeContext;
  /** A call that answers one value. */
  call(method: string, input?: unknown, facet?: string): Promise<unknown>;
  /** A call of any other shape: iterate it for its output items. */
  stream(method: string, input?: unknown, facet?: string): CodeCall;
  open(target: { facet?: string; view?: string; input?: unknown }): Promise<void>;
  notify(notice: { text: string; tone?: 'info' | 'caution' | 'critical' }): Promise<void>;
  getState(): Promise<unknown>;
  setState(state: unknown): Promise<void>;
  /** Asks for this height, in CSS pixels. */
  resize(height: number): void;
  /** Takes the theme and the context as they change. */
  on(event: 'theme', h: (theme: CodeTheme) => void): { dispose(): void };
  on(event: 'context', h: (context: CodeContext) => void): { dispose(): void };
}

interface Handlers {
  item(p: { value: unknown }): void;
  data(p: { path: string; bytes: Uint8Array; fin?: boolean }): void;
  end(p: { value?: unknown; error?: string }): void;
}

/** The call a `stream` request makes: request answers its id, once `on` handles what is told under it; tell makes the other requests and notifications, and answers a request. */
function callOf(request: (on: Handlers) => Promise<string>, tell: (method: string, params: object) => Promise<void> | void): CodeCall {
  const items: unknown[] = [];
  const early: { path: string; bytes: Uint8Array; fin?: boolean }[] = [];
  let ondata: CodeCall['ondata'];
  let wake: (() => void) | undefined;
  let end: { value?: unknown; error?: string } | undefined;
  let settle!: { resolve(v: unknown): void; reject(e: Error): void };
  const done = new Promise<unknown>((resolve, reject) => (settle = { resolve, reject }));
  done.catch(() => {});
  const finish = (p: { value?: unknown; error?: string }) => {
    if (end) return;
    end = p;
    if (p.error === undefined) settle.resolve(p.value);
    else settle.reject(new Error(p.error));
    wake?.();
  };
  let sid = '';
  const started = request({
    item: (p) => (items.push(p.value), wake?.()),
    data: (p) => (ondata ? ondata(p.path, p.bytes, !!p.fin) : early.push(p)),
    end: finish,
  }).then(
    (s) => void (sid = s),
    (e: Error) => {
      finish({ error: e.message });
      throw e;
    },
  );
  started.catch(() => {});
  const say = (method: string, params: object = {}) => started.then(() => tell(method, { id: sid, ...params }));
  const call: CodeCall = {
    done,
    send: (value) => void say('send', { value }).catch(() => {}),
    write: (path, bytes, fin = false) => say('write', { path, bytes: bytes.slice(), ...(fin && { fin }) }),
    close: () => void say('close').catch(() => {}),
    cancel() {
      if (end) return;
      finish({});
      void say('cancel').catch(() => {});
    },
    get ondata() {
      return ondata;
    },
    set ondata(h) {
      ondata = h;
      for (const p of early.splice(0)) h?.(p.path, p.bytes, !!p.fin);
    },
    async *[Symbol.asyncIterator]() {
      try {
        for (;;) {
          while (items.length) yield items.shift();
          if (end) break;
          await new Promise<void>((r) => (wake = r));
        }
        if (end?.error !== undefined) throw new Error(end.error);
      } finally {
        call.cancel();
      }
    },
  };
  return call;
}

/** What `connect` reads and writes: the window it runs in and the one it talks to. */
export interface CodeWindows {
  /** The client's window; `window.parent` by default. */
  parent: { postMessage(message: unknown, targetOrigin: string): void };
  /** The frame's own window; `window` by default. */
  self: { addEventListener(type: 'message', h: (e: { source: unknown; data: any }) => void): void };
}

/** Connects to the client the asset runs in, and asks it for the context it was drawn in. */
export async function connect(w?: CodeWindows): Promise<CodeBridge> {
  const g = globalThis as unknown as { parent: CodeWindows['parent']; addEventListener: CodeWindows['self']['addEventListener'] };
  const { parent, self } = w ?? { parent: g.parent, self: g };
  let id = 0;
  const pending = new Map<number, { resolve(r: any): void; reject(e: Error): void }>();
  const calls = new Map<string, Handlers>();
  const handlers: Record<string, ((params: any) => void)[]> = {};
  const tell = (method: string, params?: object) => parent.postMessage({ jsonrpc: '2.0', method, params }, '*');
  self.addEventListener('message', (e) => {
    const m = e.data;
    if (e.source !== parent || m?.jsonrpc !== '2.0') return;
    if (typeof m.method !== 'string') {
      const p = pending.get(m.id);
      pending.delete(m.id);
      return m.error ? p?.reject(Object.assign(new Error(m.error.message), { code: m.error.code, data: m.error.data })) : p?.resolve(m.result);
    }
    if (m.method === 'item' || m.method === 'data' || m.method === 'end') {
      const on: any = calls.get(m.params.id);
      if (m.method === 'end') calls.delete(m.params.id);
      return on?.[m.method](m.params);
    }
    for (const h of handlers[m.method] ?? []) h(m.params);
  });
  const ask = (method: string, params?: object, register?: (r: any) => void) =>
    new Promise<any>((resolve, reject) => {
      const n = ++id;
      pending.set(n, { resolve: (r) => (register?.(r), resolve(r)), reject });
      parent.postMessage({ jsonrpc: '2.0', id: n, method, params }, '*');
    });
  const context = (await ask('initialize')) as CodeContext;
  return {
    context,
    call: (method, input, facet) => ask('call', { method, input, facet }),
    stream: (method, input, facet) =>
      callOf(
        (on) => ask('stream', { method, input, facet }, (sid: string) => calls.set(sid, on)),
        (m, params) => {
          if (m === 'write') return ask(m, params);
          if (m === 'cancel') calls.delete((params as { id: string }).id);
          tell(m, params);
        },
      ),
    open: (target) => ask('open', target),
    notify: (notice) => ask('notify', notice),
    getState: () => ask('getState'),
    setState: (state) => ask('setState', { state }),
    resize: (height) => tell('resize', { height }),
    on: (event: string, h: (params: any) => void) => {
      (handlers[event] ??= []).push(h);
      return { dispose: () => void (handlers[event] = handlers[event].filter((x) => x !== h)) };
    },
  };
}

const states = { CONNECTING: 0, OPEN: 1, CLOSING: 2, CLOSED: 3 };
type Listener = (e: any) => void;

/**
 * What a library that wants a WebSocket gets for the bytes of a call: `send` writes them, `message` events
 * carry what comes back as `ArrayBuffer`s (or `Blob`s, by `binaryType`), and the socket closes when the call
 * ends, with code 1000 or, where it failed, 1006 and its error. Like a WebSocket, it is `CONNECTING` when it is
 * made and `OPEN` from a microtask later, when its `open` event comes; it takes `send` and `close` while it
 * connects too, since the call's input waits for the facet anyway. `close()` ends the call's input and the socket closes once the facet has ended
 * its output; `call.cancel()` hangs up at once.
 */
export class CodeSocket extends EventTarget {
  static CONNECTING = 0;
  static OPEN = 1;
  static CLOSING = 2;
  static CLOSED = 3;
  CONNECTING = 0;
  OPEN = 1;
  CLOSING = 2;
  CLOSED = 3;
  binaryType: 'arraybuffer' | 'blob' = 'blob';
  protocol = '';
  onopen: Listener | null = null;
  onmessage: Listener | null = null;
  onclose: Listener | null = null;
  onerror: Listener | null = null;
  private state = states.CONNECTING;

  constructor(
    private readonly call: CodeCall,
    private readonly input: string,
    output: string,
  ) {
    super();
    for (const type of ['open', 'message', 'close', 'error'] as const) this.addEventListener(type, (e) => (this as unknown as Record<string, Listener | null>)['on' + type]?.(e));
    call.ondata = (at, bytes) => {
      if (at !== output || this.state === states.CLOSED) return;
      const data = this.binaryType === 'blob' ? new Blob([bytes.slice()]) : bytes.buffer.slice(bytes.byteOffset, bytes.byteOffset + bytes.byteLength);
      this.dispatchEvent(new MessageEvent('message', { data }));
    };
    call.done.then(
      () => this.closed(1000, '', true),
      (e: Error) => {
        this.dispatchEvent(new Event('error'));
        this.closed(1006, e.message, false);
      },
    );
    queueMicrotask(() => {
      if (this.state !== states.CONNECTING) return; // closed meanwhile
      this.state = states.OPEN;
      this.dispatchEvent(new Event('open'));
    });
  }

  get readyState(): number {
    return this.state;
  }

  /** Writes what a WebSocket takes: text, an `ArrayBuffer` or a typed array. Once the socket is closing, it drops what it is given. */
  send(data: string | ArrayBuffer | ArrayBufferView): void {
    if (this.state > states.OPEN) return;
    const bytes = typeof data === 'string' ? new TextEncoder().encode(data) : ArrayBuffer.isView(data) ? new Uint8Array(data.buffer, data.byteOffset, data.byteLength) : new Uint8Array(data);
    this.call.write(this.input, bytes).catch(() => {}); // a call that is over closes the socket
  }

  close(): void {
    if (this.state > states.OPEN) return;
    this.state = states.CLOSING;
    this.call.close();
  }

  private closed(code: number, reason: string, wasClean: boolean) {
    if (this.state === states.CLOSED) return;
    this.state = states.CLOSED;
    this.dispatchEvent(Object.assign(new Event('close'), { code, reason, wasClean }));
  }
}

/**
 * A WebSocket stand-in over the bytes of a call, for a library that takes one (see {@link CodeSocket}): `input` is the
 * JSON pointer of the call's input byte stream that `send` writes (`/data` where the input is `{port, data: ByteStream}`),
 * `output` that of the output's bytes it delivers; both are empty, the whole input or output, by default.
 */
export const socketOf = (call: CodeCall, input = '', output = input): CodeSocket => new CodeSocket(call, input, output);
