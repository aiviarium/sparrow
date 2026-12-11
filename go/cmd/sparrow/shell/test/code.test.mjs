// The bridge and the approval of code a facet brings, as messages
// (sparrow.views.code): what the code sends goes in, what the client answers
// and calls comes out.
import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { test } from 'node:test'
import { approval, bridge, matches, moduleBridge } from '../code.js'

const entry = (bytes) => ({ kind: 'sparrow.web', name: 'editor', size: bytes.length, hash: Buffer.concat([Buffer.of(1), createHash('sha256').update(bytes).digest()]).toString('base64url') })

test('bytes match an entry by size and hash', async () => {
  const bytes = new TextEncoder().encode('<p>hi</p>')
  assert.equal(await matches(entry(bytes), bytes), true)
  assert.equal(await matches(entry(bytes), new TextEncoder().encode('<p>ho</p>')), false)
  assert.equal(await matches({ ...entry(bytes), size: 3 }, bytes), false)
})

test('approval: never runs none, always runs all, and else only what was approved', () => {
  const e = { hash: 'h1' }
  assert.deepEqual([approval('never', ['h1'], e), approval('always', [], e), approval('ask', ['h1'], e), approval('ask', ['h2'], e)], ['no', 'yes', 'yes', 'ask'])
})

// A bridge with a host whose calls are recorded, and what it sent.
function rig(call) {
  const sent = []
  const aborted = []
  const host = { context: () => ({ host: 'web' }), call: (facet, method, input, signal) => (signal?.addEventListener('abort', () => aborted.push(method)), call(facet, method, input, signal)) }
  const b = bridge(host, (m) => sent.push(m))
  const ask = (id, method, params) => b.receive({ jsonrpc: '2.0', id, method, params })
  return { b, sent, ask, aborted }
}
const later = () => new Promise((r) => setTimeout(r, 5))

test('nothing but initialize is answered before it, then the context and the call result', async () => {
  const { sent, ask } = rig(async (facet, method, input) => ({ facet, method, input }))
  await ask(1, 'call', { method: 'get' })
  assert.equal(sent[0].error.code, -32002)
  await ask(2, 'initialize')
  await ask(3, 'call', { method: 'get', input: { id: 1 } })
  assert.deepEqual(sent.slice(1).map((m) => m.result), [{ host: 'web' }, { facet: undefined, method: 'get', input: { id: 1 } }])
})

test('a call that fails answers the JSON-RPC code of its status', async () => {
  const { sent, ask } = rig(async () => { throw Object.assign(new Error('no such'), { problem: { status: 404 } }) })
  await ask(1, 'initialize')
  await ask(2, 'call', { method: 'nope' })
  assert.deepEqual([sent[1].error.code, sent[1].error.message], [-32004, 'no such'])
})

test('a stream answers an id, its items and end arrive as notifications, and cancel aborts it', async () => {
  const { sent, ask, aborted, b } = rig(async function* (_f, _m, _i, signal) {
    yield 1
    yield 2
    await new Promise((r) => signal.addEventListener('abort', r))
  })
  await ask(1, 'initialize')
  void ask(2, 'stream', { method: 'watch' })
  await later()
  const sid = sent[1].result
  assert.deepEqual(sent.slice(2).map((m) => [m.method, m.params.value]), [['item', 1], ['item', 2]])
  await b.receive({ jsonrpc: '2.0', method: 'cancel', params: { id: sid } })
  await later()
  assert.deepEqual(aborted, ['watch'])
})

test('a stream that finishes says so', async () => {
  const { sent, ask } = rig(async function* () { yield 'a' })
  await ask(1, 'initialize')
  await ask(2, 'stream', { method: 'list' })
  await later()
  assert.deepEqual(sent.at(-1), { jsonrpc: '2.0', method: 'end', params: { id: sent[1].result } })
})

test('a host that makes no channels makes server streams alone: input to one ends it, and a method that answers no stream ends with its error', async () => {
  const watch = rig(async function* (_f, _m, _i, signal) {
    yield 1
    await new Promise((r) => signal.addEventListener('abort', r))
  })
  await watch.ask(1, 'initialize')
  await watch.ask(2, 'stream', { method: 'watch' })
  await watch.b.receive({ jsonrpc: '2.0', method: 'send', params: { id: watch.sent[1].result, value: 'x' } })
  await later()
  assert.deepEqual(watch.sent.at(-1), { jsonrpc: '2.0', method: 'end', params: { id: watch.sent[1].result, error: 'the call takes no input stream' } })
  assert.deepEqual(watch.aborted, ['watch'])
  const unary = rig(async () => ({ not: 'a stream' }))
  await unary.ask(1, 'initialize')
  await unary.ask(2, 'stream', { method: 'get' })
  await later()
  assert.deepEqual(unary.sent.at(-1).params, { id: unary.sent[1].result, error: 'it answers no stream' })
})

// -- Channels: calls of every shape (sparrow.views.code.channels).

// A host that carries calls of every shape: each call is kept for the test to drive, and what the code did to its input is recorded.
function channels(gate = () => {}) {
  const calls = []
  const host = {
    context: () => ({ host: 'web' }),
    stream(facet, method, input, sink, signal) {
      const c = { facet, method, input, sink, signal, got: [] }
      const note = (...what) => (c.got.push(what), gate(c, what))
      c.channel = { send: (v) => note('send', v), write: (path, bytes, fin) => note('write', path, [...bytes], fin), close: () => note('close') }
      calls.push(c)
      return c.channel
    },
  }
  return { host, calls }
}
// A bridge on such a host, and the code's side of it.
async function plugged(host) {
  const sent = []
  const b = bridge(host, (m) => sent.push(m))
  const tell = (method, params) => b.receive({ jsonrpc: '2.0', method, params })
  await b.receive({ jsonrpc: '2.0', id: 1, method: 'initialize' })
  sent.length = 0
  return { b, sent, tell, ask: (id, method, params) => b.receive({ jsonrpc: '2.0', id, method, params }) }
}
const settled = () => new Promise((r) => setImmediate(r)) // what is queued has run

test('a duplex bytes call: the input byte stream is written in order and each write answered, the output bytes come back with their fin, and the end says so', async () => {
  const { host, calls } = channels()
  const { sent, ask } = await plugged(host)
  await ask(2, 'stream', { method: 'connect', input: { port: 5900 }, facet: 'acme.ports' })
  const id = sent[0].result
  assert.deepEqual([calls[0].facet, calls[0].method, calls[0].input], ['acme.ports', 'connect', { port: 5900 }])
  await Promise.all([
    ask(3, 'write', { id, path: '/data', bytes: Uint8Array.of(1, 2) }),
    ask(4, 'write', { id, path: '/data', bytes: 'AwQ=' }), // base64 text in the place of bytes
    ask(5, 'write', { id, path: '/data', bytes: new Uint8Array(0), fin: true }),
  ])
  assert.deepEqual(calls[0].got, [['write', '/data', [1, 2], false], ['write', '/data', [3, 4], false], ['write', '/data', [], true]])
  assert.deepEqual(sent.slice(1), [3, 4, 5].map((n) => ({ jsonrpc: '2.0', id: n, result: null })))
  sent.length = 0
  calls[0].sink.data('', Uint8Array.of(9), false)
  calls[0].sink.data('', new Uint8Array(0), true)
  calls[0].sink.end()
  calls[0].sink.item('late') // nothing after the end
  assert.deepEqual(sent, [
    { jsonrpc: '2.0', method: 'data', params: { id, path: '', bytes: Uint8Array.of(9) } },
    { jsonrpc: '2.0', method: 'data', params: { id, path: '', bytes: new Uint8Array(0), fin: true } },
    { jsonrpc: '2.0', method: 'end', params: { id } },
  ])
})

test('a client stream sends its items and ends with its value', async () => {
  const { host, calls } = channels()
  const { sent, ask, tell } = await plugged(host)
  await ask(2, 'stream', { method: 'upload' })
  const id = sent[0].result
  await tell('send', { id, value: 'a' })
  await tell('send', { id, value: { n: 2 } })
  await tell('close', { id })
  await settled()
  assert.deepEqual(calls[0].got, [['send', 'a'], ['send', { n: 2 }], ['close']])
  calls[0].sink.end({ value: { stored: 2 } })
  assert.deepEqual(sent.at(-1), { jsonrpc: '2.0', method: 'end', params: { id, value: { stored: 2 } } })
})

test('a write is answered once the call\'s credit lets it go, and what follows it waits for it: nothing is dropped or reordered', async () => {
  let release
  const { host, calls } = channels((_c, what) => (what[0] === 'write' && what[1] === '/slow' ? new Promise((r) => (release = r)) : undefined))
  const { sent, ask, tell } = await plugged(host)
  await ask(2, 'stream', { method: 'connect' })
  const id = sent[0].result
  sent.length = 0
  const writes = [
    ask(3, 'write', { id, path: '/slow', bytes: Uint8Array.of(1) }),
    tell('send', { id, value: 'x' }),
    ask(4, 'write', { id, path: '/data', bytes: Uint8Array.of(2), fin: true }),
    tell('close', { id }),
  ]
  await settled()
  assert.deepEqual([calls[0].got.map((g) => g[0]), sent], [['write'], []], 'held until the credit is there, unanswered')
  release()
  await Promise.all(writes)
  assert.deepEqual(calls[0].got.map((g) => g.slice(0, 2)), [['write', '/slow'], ['send', 'x'], ['write', '/data'], ['close']])
  assert.deepEqual(sent.map((m) => m.id), [3, 4])
})

test('cancel ends the call both ways, answers its waiting writes with an error and tells no end; the end of the frame ends every call', async () => {
  const { host, calls } = channels(() => new Promise(() => {})) // credit never comes
  const { b, sent, ask, tell } = await plugged(host)
  await ask(2, 'stream', { method: 'one' })
  await ask(3, 'stream', { method: 'two' })
  const [one, two] = sent.map((m) => m.result)
  sent.length = 0
  const waiting = ask(4, 'write', { id: one, path: '', bytes: Uint8Array.of(1) })
  const waiting2 = ask(5, 'write', { id: two, path: '', bytes: Uint8Array.of(1) })
  await tell('cancel', { id: one })
  await waiting
  assert.deepEqual([calls[0].signal.aborted, calls[1].signal.aborted, sent.map((m) => [m.id, m.error?.code])], [true, false, [[4, -32004]]])
  calls[0].sink.end({ error: 'cancelled' })
  assert.equal(sent.length, 1, 'the code that cancelled is not told')
  await ask(6, 'write', { id: one, path: '', bytes: Uint8Array.of(1) })
  assert.equal(sent.at(-1).error.message, 'the call has ended')
  b.close()
  await waiting2
  assert.deepEqual([calls[1].signal.aborted, sent.at(-1).id, sent.at(-1).error.code], [true, 5, -32004])
})

test('a call the facet refuses ends with the problem, once the id is answered; one that fails later, also where its input fails', async () => {
  const refusing = { context: () => ({}), stream: async () => { throw Object.assign(new Error('not yours'), { problem: { status: 403, code: 'permission_denied' } }) } }
  const refused = await plugged(refusing)
  await refused.ask(2, 'stream', { method: 'connect' })
  await settled()
  const id = refused.sent[0].result
  assert.deepEqual(refused.sent, [{ jsonrpc: '2.0', id: 2, result: id }, { jsonrpc: '2.0', method: 'end', params: { id, error: 'not yours' } }])
  await refused.ask(3, 'write', { id, path: '', bytes: Uint8Array.of(1) })
  assert.equal(refused.sent.at(-1).error.code, -32004)

  const { host, calls } = channels((_c, what) => { if (what[0] === 'write') throw new Error('the connection reset') })
  const { sent, ask, tell } = await plugged(host)
  await ask(2, 'stream', { method: 'connect' })
  await ask(3, 'stream', { method: 'connect' })
  const [one, two] = sent.map((m) => m.result)
  sent.length = 0
  calls[0].sink.end({ error: 'the facet went away' })
  await ask(4, 'write', { id: two, path: '', bytes: Uint8Array.of(1) })
  await tell('send', { id: two, value: 'after' })
  await settled()
  assert.deepEqual(sent.filter((m) => m.method).map((m) => [m.method, m.params.id, m.params.error]), [['end', one, 'the facet went away'], ['end', two, 'the connection reset']])
  assert.equal(sent.find((m) => m.id === 4).error.message, 'the connection reset', 'the write that failed is told')
  assert.equal(calls[1].signal.aborted, true, 'a call whose input failed is ended both ways')
})

test('the id is answered before the host is asked, so what the host says at once follows it', async () => {
  const host = { context: () => ({}), stream: async (_f, _m, _i, sink) => (sink.item(1), sink.end({ value: 2 }), { close() {} }) }
  const { sent, ask } = await plugged(host)
  await ask(2, 'stream', { method: 'quick' })
  assert.deepEqual(sent.map((m) => m.result ?? [m.method, m.params.value]), ['1', ['item', 1], ['end', 2]])
})

test('a write of something that is not bytes fails alone', async () => {
  const { host, calls } = channels()
  const { sent, ask } = await plugged(host)
  await ask(2, 'stream', { method: 'connect' })
  await ask(3, 'write', { id: sent[0].result, path: '', bytes: 12 })
  assert.deepEqual([sent.at(-1).error.code, calls[0].signal.aborted], [-32000, false])
})

// A module's side: the bridge a module is given over such a host.
const echo = () => {
  const { host, calls } = channels()
  return { host, calls, module: moduleBridge(host) }
}
test('a module drives a duplex bytes call: ondata gets the output in order, a write is kept once the call took it, and done is its result', async () => {
  let release
  const { host, calls } = channels((_c, what) => (what[0] === 'write' && what[1] === '/slow' ? new Promise((r) => (release = r)) : undefined))
  const module = moduleBridge(host)
  const call = module.stream('connect', { port: 5900 })
  const buf = Uint8Array.of(1, 2)
  const first = call.write('/data', buf)
  buf[0] = 9 // the module's buffer is its own again
  const slow = call.write('/slow', Uint8Array.of(3))
  const last = call.write('/data', Uint8Array.of(4), true)
  let kept = false
  void slow.then(() => (kept = true))
  await first
  await settled()
  assert.deepEqual([calls[0].got.map((g) => g.slice(1)), kept], [[['/data', [1, 2], false], ['/slow', [3], false]], false], 'a write waits for its credit, and what follows it')
  release()
  await Promise.all([slow, last])
  assert.deepEqual(calls[0].got.at(-1), ['write', '/data', [4], true])
  calls[0].sink.data('', Uint8Array.of(7), false) // before anyone listens
  const got = []
  call.ondata = (path, bytes, fin) => got.push([path, [...bytes], fin])
  calls[0].sink.data('', Uint8Array.of(8), true)
  calls[0].sink.end({ value: 'ok' })
  assert.deepEqual(got, [['', [7], false], ['', [8], true]])
  assert.equal(await call.done, 'ok')
  await assert.rejects(call.write('/data', Uint8Array.of(5)), /the call has ended/)
})

test('a module iterates the items of a call, sends items, and a call that fails or is refused rejects done and the iteration', async () => {
  const { module, calls } = echo()
  const call = module.stream('chat')
  call.send('hi')
  call.close()
  await settled()
  assert.deepEqual(calls[0].got, [['send', 'hi'], ['close']])
  calls[0].sink.item('a')
  calls[0].sink.item('b')
  calls[0].sink.end({ error: 'gone' })
  const seen = []
  await assert.rejects(async () => { for await (const x of call) seen.push(x) }, /gone/)
  assert.deepEqual(seen, ['a', 'b'])
  await assert.rejects(call.done, /gone/)

  const refused = moduleBridge({ context: () => ({}), stream: async () => { throw new Error('no such method') } }).stream('nope')
  await assert.rejects(refused.done, /no such method/)
  await assert.rejects(async () => { for await (const _ of refused); }, /no such method/)
})

test('a module cancels a call, or leaves its iteration, and the call ends both ways', async () => {
  const { module, calls } = echo()
  const a = module.stream('a')
  const b = module.stream('b')
  await settled()
  a.cancel()
  await settled()
  assert.equal(calls[0].signal.aborted, true)
  assert.equal(await a.done, undefined, 'cancelled at the code\'s own wish: not an error')
  calls[1].sink.item(1)
  for await (const x of b) {
    assert.equal(x, 1)
    break
  }
  await settled()
  assert.equal(calls[1].signal.aborted, true, 'leaving the iteration cancels')
})
