// Named reads in commands and conditions, the only consumers of their answers.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { ViewReads, applyWrites, describe, planView } from '../view.js'
import { openapi } from './facet.mjs'

const m = describe(openapi([16, 'acme.sky', '1.0.0', [
  [0, 64, 'Reading', [[0, 'count', 2, 0, {}]], 0, {}],
], [[0, 'Sky', [
  [0, 'getCount', 0, 2, [], 1, {}], [1, 'save', 64, 0, [], 0, {}],
], {}]], [], null, [], {}]))
const f = m.facets['acme.sky']
const count = { read: { name: 'count' } }
const when = { holds: count }
const set = { state: 'total', from: count }
const choose = (cond) => ({ state: 'total', from: { compute: { op: 'if', args: [cond, count, { value: { int: 1 } }] } } })
const turn = () => new Promise((resolve) => setImmediate(resolve))

function render(body, reads) {
  return planView(m, f, {
    state: [{ name: 'total', type: 2 }, { name: 'active', type: 1 }],
    reads: [{ name: 'count', call: { method: 0 } }], body,
  }, undefined, undefined, undefined, undefined, reads)
}

test('the first press can write a read, including one selected by a preceding write', async (t) => {
  for (const writes of [[set], [{ state: 'active', from: { value: { bool: true } } }, choose({ state: { name: 'active' } })]]) {
    let calls = 0
    const reads = new ViewReads(async () => { calls++; return 7 }, () => {})
    t.after(() => reads.dispose())
    const body = [{ action: { label: 'Count', write: writes } }]
    assert.ok(!render(body, reads).body[0].enabled)
    await turn()
    const p = render(body, reads)
    const [n] = p.body
    assert.equal(calls, 1)
    assert.equal(n.enabled, true)
    assert.equal(applyWrites(m, p.state, n.write, n.at).state.total.value, 7)
  }
})

test('a failure write is ready on the first failure without applying it on success', async (t) => {
  const reads = new ViewReads(async () => 9, () => {})
  t.after(() => reads.dispose())
  const body = [{ form: { call: { method: 1 }, failure: [set] } }]
  render(body, reads)
  await turn()
  const p = render(body, reads)
  const [n] = p.body
  assert.equal(applyWrites(m, p.state, n.write, n.at).state.total.value, undefined)
  assert.equal(applyWrites(m, p.state, n.failure, n.at).state.total.value, 9)
})

test('disabled commands and untaken branches need no reads', async (t) => {
  let calls = 0
  const reads = new ViewReads(async () => { calls++; return 7 }, () => {})
  t.after(() => reads.dispose())
  const no = { value: { bool: false } }
  const p = render([{ action: { label: 'Off', enabled: { holds: no }, write: [set] } }, { action: { label: 'One', write: [choose(no)] } }], reads)
  const [off, one] = p.body
  assert.equal(off.enabled, false)
  assert.equal(applyWrites(m, p.state, one.write, one.at).state.total.value, 1)
  await turn()
  assert.equal(calls, 0)
})

test('a rejected condition reports its error locally and recovers after refresh', async (t) => {
  let fail = true
  const reads = new ViewReads(async () => {
    if (fail) throw new Error('Count missing')
    return 3
  }, () => {})
  t.after(() => reads.dispose())
  const body = [
    { text: { text: 'Conditional', when } },
    { action: { label: 'Save', enabled: when } },
    { form: { call: { method: 1 }, fields: [{ path: [0], when }] } },
    { text: { text: 'Independent' } },
  ]
  const pending = render(body, reads)
  assert.equal(pending.body[0].enabled, false)
  await turn()
  const failed = render(body, reads)
  assert.deepEqual(failed.body.map((n) => n.t), ['note', 'note', 'note', 'text'])
  for (const n of failed.body.slice(0, 3)) assert.match(n.text, /Count missing/)
  fail = false
  reads.refresh()
  await turn()
  const recovered = render(body, reads)
  assert.deepEqual(recovered.body.map((n) => n.t), ['text', 'action', 'form', 'text'])
  assert.equal(recovered.body[3].slot, failed.body[3].slot)
  assert.equal(recovered.body[1].enabled, true)
  assert.equal(recovered.body[2].entries.length, 1)
})
