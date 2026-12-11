// Code a facet brings (sparrow.views.code): finding its assets, checking their
// bytes, and the bridge the client answers it with. The shell and the editor
// extension share it, each with its own calls, approval and frames.

export const WEB = 'sparrow.web'
export const MODULE = 'sparrow.module'

/** The code entry of a facet of a kind and, for a web asset, a name. */
export const codeOf = (f, kind, name) => (f?.code ?? []).find((e) => e.kind === kind && (name === undefined || e.name === name))

/** The module assets of a facet written for a host. */
export const modulesFor = (f, host) => (f?.code ?? []).filter((e) => e.kind === MODULE && (e.hosts ?? []).includes(host))

const b64url = (b) => btoa(String.fromCharCode(...b)).replaceAll('+', '-').replaceAll('/', '_').replace(/=+$/, '')

/** Whether bytes have an entry's hash, 0x01 || SHA-256, and its size. */
export async function matches(e, bytes) {
  if (bytes.length !== e.size) return false
  const h = new Uint8Array(await crypto.subtle.digest('SHA-256', bytes))
  return b64url(Uint8Array.of(1, ...h)) === e.hash
}

/** The question a client asks before it runs an asset. */
export const question = (f, e, hub) => `Run ${e.kind === WEB ? 'the editor' : 'the module'} ${e.name ?? ''} that ${f.title ?? f.name} brings, from ${hub}?`.replace('  ', ' ')

/** Whether to run an asset by the setting and the hashes approved for a hub. */
export function approval(setting, approved, e) {
  if (setting === 'never') return 'no'
  if (setting === 'always' || approved.includes(e.hash)) return 'yes'
  return 'ask'
}

/** The JSON-RPC code of a problem's HTTP status (sparrow.bridges.errors.hosted_jsonrpc_code). */
export function rpcCode(p) {
  const s = p?.status ?? 500
  if (p?.code === 'unimplemented' || s === 501) return -32601
  if (s >= 400 && s <= 499) return -32000 - (s - 400)
  return -32603
}

/**
 * The bridge one piece of code talks to. host makes what it asks for:
 * context(), call(facet, method, input, signal) with the result or, for a
 * stream, an async iterator of its items, open(target), notify(notice),
 * getState(), setState(value) and resize(height); send(message) delivers a
 * JSON-RPC message to the code. receive answers what the code sends.
 */
export function bridge(host, send) {
  const streams = new Map()
  let ready = false
  let next = 0
  const notify = (method, params) => send({ jsonrpc: '2.0', method, params })
  const fail = (id, code, message, data) => id !== undefined && send({ jsonrpc: '2.0', id, error: { code, message, ...(data && { data }) } })

  async function stream(id, req) {
    const sid = String(++next)
    const ac = new AbortController()
    streams.set(sid, ac)
    send({ jsonrpc: '2.0', id, result: sid })
    try {
      for await (const value of await host.call(req.facet, req.method, req.input, ac.signal)) {
        if (ac.signal.aborted) break
        notify('item', { id: sid, value })
      }
      notify('end', { id: sid })
    } catch (e) {
      if (!ac.signal.aborted) notify('end', { id: sid, error: e.message })
    } finally {
      streams.delete(sid)
    }
  }

  const methods = {
    initialize: async () => {
      ready = true
      return host.context()
    },
    call: async (p) => {
      const out = await host.call(p.facet, p.method, p.input)
      if (out && typeof out[Symbol.asyncIterator] === 'function') throw Object.assign(new Error(`${p.method} answers a stream: ask with stream`), { problem: { status: 400 } })
      return out ?? null
    },
    open: async (p) => (await host.open(p ?? {}), null),
    notify: async (p) => (await host.notify(p), null),
    getState: async () => (await host.getState()) ?? null,
    setState: async (p) => (await host.setState(p?.state ?? null), null),
  }

  return {
    async receive(msg) {
      if (!msg || msg.jsonrpc !== '2.0' || typeof msg.method !== 'string') return
      const { id, method, params } = msg
      if (method === 'cancel') return streams.get(params?.id)?.abort()
      if (method === 'resize') return ready && Number.isFinite(params?.height) && host.resize(params.height)
      if (method !== 'initialize' && !ready) return fail(id, -32002, 'initialize first')
      if (method === 'stream') return stream(id, params ?? {})
      const m = Object.hasOwn(methods, method) && methods[method]
      if (!m) return fail(id, -32601, `no method ${method}`)
      try {
        const result = await m(params)
        if (id !== undefined) send({ jsonrpc: '2.0', id, result })
      } catch (e) {
        fail(id, rpcCode(e.problem), e.message, e.problem?.code && { id: e.problem.code })
      }
    },
    /** Tells the code something: theme or context. */
    event: (method, params) => ready && notify(method, params),
    close() {
      for (const ac of streams.values()) ac.abort()
      streams.clear()
    },
  }
}

/**
 * The bridge as a module gets it: an async method for each request, stream
 * as an async iterator, and on(event, handler) for theme and context.
 */
export function moduleBridge(host) {
  const handlers = {}
  let id = 0
  const pending = new Map()
  const queues = new Map()
  const b = bridge(host, (m) => {
    if (m.id !== undefined) {
      const p = pending.get(m.id)
      pending.delete(m.id)
      return m.error ? p?.reject(Object.assign(new Error(m.error.message), { code: m.error.code })) : p?.resolve(m.result)
    }
    if (m.method === 'item' || m.method === 'end') return queues.get(m.params.id)?.(m.method, m.params)
    for (const h of handlers[m.method] ?? []) h(m.params)
  })
  const ask = (method, params) => new Promise((resolve, reject) => {
    const n = ++id
    pending.set(n, { resolve, reject })
    void b.receive({ jsonrpc: '2.0', id: n, method, params })
  })
  // A module is initialized as it starts: its context is host.context().
  pending.set(0, { resolve() {}, reject() {} })
  void b.receive({ jsonrpc: '2.0', id: 0, method: 'initialize' })
  return {
    context: () => host.context(),
    call: (method, input, facet) => ask('call', { method, input, facet }),
    async *stream(method, input, facet) {
      const items = []
      let wake
      let done = false
      let error
      const sid = await new Promise((resolve, reject) => {
        const n = ++id
        pending.set(n, { resolve: (s) => { queues.set(s, (kind, p) => { if (kind === 'item') items.push(p.value); else { done = true; error = p.error } wake?.() }); resolve(s) }, reject })
        void b.receive({ jsonrpc: '2.0', id: n, method: 'stream', params: { method, input, facet } })
      })
      try {
        for (;;) {
          while (items.length) yield items.shift()
          if (done) break
          await new Promise((r) => (wake = r))
        }
        if (error) throw new Error(error)
      } finally {
        queues.delete(sid)
        if (!done) void b.receive({ jsonrpc: '2.0', method: 'cancel', params: { id: sid } })
      }
    },
    open: (target) => ask('open', target),
    notify: (notice) => ask('notify', notice),
    getState: () => ask('getState'),
    setState: (state) => ask('setState', { state }),
    on(event, h) {
      ;(handlers[event] ??= []).push(h)
      return { dispose: () => (handlers[event] = handlers[event].filter((x) => x !== h)) }
    },
    event: b.event,
    close: b.close,
  }
}
