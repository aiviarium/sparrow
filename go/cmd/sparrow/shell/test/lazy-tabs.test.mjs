import assert from 'node:assert/strict'
import { test } from 'node:test'
import { ViewReads, describe, planView } from '../view.js'
import { openapi } from './facet.mjs'

const m = describe(openapi([16, 'acme.sky', '1.0.0', [], [[0, 'Sky', [
  [0, 'getCount', 0, 2, [], 1, {}],
], {}]], [], null, [], {}]))
const f = m.facets['acme.sky']

test('a tab only needs its read when a renderer visits the body', async (t) => {
  let calls = 0
  const reads = new ViewReads(async () => { calls++; return 7 }, () => {})
  t.after(() => reads.dispose())
  const view = {
    reads: [{ name: 'count', call: { method: 0 } }],
    body: [{ tabs: { tabs: [
      { id: 'notes', title: 'Notes', body: [{ text: { text: 'Today' } }] },
      { id: 'total', title: 'Total', body: [{ text: { parts: [{ read: { name: 'count' } }] } }] },
    ] } }],
  }
  const plan = () => planView(m, f, view, undefined, undefined, undefined, undefined, reads).body[0].tabs
  const [first, second] = plan()
  assert.equal(first.body[0].text, 'Today')
  assert.equal(second.title, 'Total')
  await new Promise((resolve) => setImmediate(resolve))
  assert.equal(calls, 0)
  assert.equal(second.body[0].loading, true)
  assert.equal(second.body, second.body)
  await new Promise((resolve) => setImmediate(resolve))
  assert.equal(plan()[1].body[0].text, '7')
  assert.equal(plan()[1].body[0].text, '7')
  assert.equal(calls, 1)
})
