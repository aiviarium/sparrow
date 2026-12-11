// The bridge and the approval of code a facet brings, as messages
// (sparrow.views.code): what the code sends goes in, what the client answers
// and calls comes out.
import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { test } from 'node:test'
import { approval, bridge, matches } from '../code.js'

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
