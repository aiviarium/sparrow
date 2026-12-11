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

const problem = (status, code, message) => Object.assign(new Error(message), { problem: { status, code } })

/** The bytes the code sent, as a Uint8Array: one already, a buffer or the base64 text of its JSON form (sparrow.views.code.bytes_as_arrays). */
function bytesOf(x) {
  if (ArrayBuffer.isView(x)) return new Uint8Array(x.buffer, x.byteOffset, x.byteLength)
  if (Object.prototype.toString.call(x) === '[object ArrayBuffer]') return new Uint8Array(x)
  if (typeof x === 'string') return Uint8Array.from(atob(x.replaceAll('-', '+').replaceAll('_', '/')), (c) => c.charCodeAt(0))
  throw problem(400, 'invalid_argument', 'bytes is a Uint8Array or base64 text')
}

/**
 * What a host without channels offers for a stream call: its `start()` is the
 * call of a server stream, as `call` makes it, and its items go to the sink as
 * they arrive. Such a call has no input to send.
 */
export function serverStream(start, sink, signal) {
  void (async () => {
    try {
      const items = await start()
      if (typeof items?.[Symbol.asyncIterator] !== 'function') throw new Error('it answers no stream')
      for await (const value of items) {
        if (signal.aborted) break
        sink.item(value)
      }
      sink.end()
    } catch (e) {
      if (!signal.aborted) sink.end({ error: e.message })
    }
  })()
  const none = () => { throw new Error('the call takes no input stream') }
  return { send: none, write: none, close() {} }
}

/**
 * The bridge one piece of code talks to. host makes what it asks for:
 * context(), call(facet, method, input, signal) with the result or, for a
 * server stream, an async iterator of its items, open(target), notify(notice),
 * getState(), setState(value) and resize(height), and, where it carries calls
 * of every shape, stream(facet, method, input, sink, signal): the call, made
 * as the person, and its channel, the {send(value), write(path, bytes, fin),
 * close()} that make its input, each held back for the call's credit and
 * made in order; the sink is {item(value), data(path, bytes, fin),
 * end({value} or {error})} for its output, and the signal ends the call. A
 * call the facet refuses, by throwing, ends with its message. send(message)
 * delivers a JSON-RPC message to the code. receive answers what the code
 * sends.
 */
export function bridge(host, send) {
  const calls = new Map()
  let ready = false
  let next = 0
  const notify = (method, params) => send({ jsonrpc: '2.0', method, params })
  const fail = (id, code, message, data) => id !== undefined && send({ jsonrpc: '2.0', id, error: { code, message, ...(data && { data }) } })
  const failure = (id, e) => fail(id, rpcCode(e.problem), e.message, e.problem?.code && { id: e.problem.code })
  const over = () => problem(404, 'not_found', 'the call has ended')

  function stream(id, req) {
    const sid = String(++next)
    const call = { ac: new AbortController() }
    let stop
    call.over = new Promise((_, reject) => (stop = reject))
    call.over.catch(() => {})
    // The call is done with: nothing more is made of it, and what waits on it fails.
    call.drop = (abort) => {
      if (calls.get(sid) !== call) return false
      calls.delete(sid)
      stop(over())
      if (abort) call.ac.abort()
      return true
    }
    call.end = (r = {}, abort = false) => call.drop(abort) && notify('end', { id: sid, ...(r.value !== undefined && { value: r.value }), ...(r.error !== undefined && { error: r.error }) })
    const sink = {
      item: (value) => calls.get(sid) === call && notify('item', { id: sid, value }),
      data: (path, bytes, fin) => calls.get(sid) === call && notify('data', { id: sid, path, bytes, ...(fin && { fin: true }) }),
      end: (r) => call.end(r),
    }
    calls.set(sid, call)
    send({ jsonrpc: '2.0', id, result: sid })
    const { signal } = call.ac
    call.tail = (async () => {
      call.channel = await (host.stream ? host.stream(req.facet, req.method, req.input, sink, signal) : serverStream(() => host.call(req.facet, req.method, req.input, signal), sink, signal))
    })().catch((e) => call.end({ error: e.message }, true))
  }

  // What the code does to a call's input, one thing after another: it fails
  // where the call is over, and a failure of the host's ends the call.
  function input(id, make) {
    const call = calls.get(id)
    if (!call) return Promise.reject(over())
    const run = call.tail.then(() => (calls.get(id) === call ? Promise.race([call.over, make(call.channel)]) : Promise.reject(over())))
    call.tail = run.catch((e) => call.end({ error: e.message }, true))
    return run
  }

  const methods = {
    initialize: async () => {
      ready = true
      return host.context()
    },
    call: async (p) => {
      const out = await host.call(p.facet, p.method, p.input)
      if (out && typeof out[Symbol.asyncIterator] === 'function') throw problem(400, 'invalid_argument', `${p.method} answers a stream: ask with stream`)
      return out ?? null
    },
    write: async (p) => {
      const bytes = bytesOf(p?.bytes)
      await input(p.id, (c) => c.write(p.path ?? '', bytes, !!p.fin))
      return null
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
      if (method === 'cancel') return calls.get(params?.id)?.drop(true)
      if (method === 'send') return void input(params?.id, (c) => c.send(params.value)).catch(() => {})
      if (method === 'close') return void input(params?.id, (c) => c.close()).catch(() => {})
      if (method === 'resize') return ready && Number.isFinite(params?.height) && host.resize(params.height)
      if (method !== 'initialize' && !ready) return fail(id, -32002, 'initialize first')
      if (method === 'stream') return stream(id, params ?? {})
      const m = Object.hasOwn(methods, method) && methods[method]
      if (!m) return fail(id, -32601, `no method ${method}`)
      try {
        const result = await m(params)
        if (id !== undefined) send({ jsonrpc: '2.0', id, result })
      } catch (e) {
        failure(id, e)
      }
    },
    /** Tells the code something: theme or context. */
    event: (method, params) => ready && notify(method, params),
    /** Ends every call of the code, as the code goes away. */
    close() {
      for (const call of [...calls.values()]) call.drop(true)
    },
  }
}

/**
 * The call of a `stream` request, as code holds it: its output items to
 * iterate, its output bytes handed to ondata (those before it is set wait for
 * it), its input to send, write (a promise, kept once the call took the bytes)
 * and close, cancel, and done, which settles with the call's end: its result,
 * or the error it failed with. request(on) makes the request and answers the
 * id, once on = {item, data, end} are the handlers of what is told under it;
 * tell(method, params) makes the other requests and notifications, answering
 * a request.
 */
function callOf(request, tell) {
  const items = []
  const early = []
  let ondata
  let wake
  let end
  let settle
  const done = new Promise((resolve, reject) => (settle = { resolve, reject }))
  done.catch(() => {})
  const finish = (p) => {
    if (end) return
    end = p
    p.error === undefined ? settle.resolve(p.value) : settle.reject(new Error(p.error))
    wake?.()
  }
  let sid
  const started = request({
    item: (p) => (items.push(p.value), wake?.()),
    data: (p) => (ondata ? ondata(p.path, p.bytes, !!p.fin) : early.push(p)),
    end: finish,
  }).then((s) => (sid = s), (e) => (finish({ error: e.message }), Promise.reject(e)))
  started.catch(() => {})
  const say = (method, params) => started.then(() => tell(method, { id: sid, ...params }))
  const call = {
    done,
    send: (value) => void say('send', { value }).catch(() => {}),
    write: (path, bytes, fin = false) => say('write', { path, bytes: bytes.slice(), ...(fin && { fin }) }), // a copy: the module's buffer is its own again once written
    close: () => void say('close').catch(() => {}),
    cancel() {
      if (end) return
      finish({})
      void say('cancel').catch(() => {})
    },
    get ondata() { return ondata },
    set ondata(h) {
      ondata = h
      for (const p of early.splice(0)) h?.(p.path, p.bytes, !!p.fin)
    },
    async *[Symbol.asyncIterator]() {
      try {
        for (;;) {
          while (items.length) yield items.shift()
          if (end) break
          await new Promise((r) => (wake = r))
        }
        if (end.error !== undefined) throw new Error(end.error)
      } finally {
        call.cancel()
      }
    },
  }
  return call
}

/**
 * The bridge as a module gets it: an async method for each request, stream
 * as the call it makes, and on(event, handler) for theme and context.
 */
export function moduleBridge(host) {
  const handlers = {}
  let id = 0
  const pending = new Map()
  const calls = new Map()
  const b = bridge(host, (m) => {
    if (m.id !== undefined) {
      const p = pending.get(m.id)
      pending.delete(m.id)
      return m.error ? p?.reject(Object.assign(new Error(m.error.message), { code: m.error.code })) : p?.resolve(m.result)
    }
    if (m.method === 'item' || m.method === 'data' || m.method === 'end') {
      const on = calls.get(m.params.id)
      if (m.method === 'end') calls.delete(m.params.id)
      return on?.[m.method](m.params)
    }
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
    stream: (method, input, facet) => callOf(
      (on) => new Promise((resolve, reject) => {
        const n = ++id
        pending.set(n, { resolve: (sid) => (calls.set(sid, on), resolve(sid)), reject })
        void b.receive({ jsonrpc: '2.0', id: n, method: 'stream', params: { method, input, facet } })
      }),
      (method, params) => {
        if (method === 'write') return ask(method, params)
        if (method === 'cancel') calls.delete(params.id)
        return b.receive({ jsonrpc: '2.0', method, params })
      },
    ),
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
