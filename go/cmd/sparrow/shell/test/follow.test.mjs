import assert from 'node:assert/strict'
import { test } from 'node:test'
import { inputOf, keep, plan, progressOf, progressRead } from '../view.js'

const text = { type: 'string' }
const uint = { type: 'integer', minimum: 0 }
const struct = (properties, required = Object.keys(properties)) => ({
  type: 'object', properties, required, 'x-sparrow-tags': Object.fromEntries(Object.keys(properties).map((k, i) => [k, i])),
})
const input = struct({ task: text, since: uint }, ['task'])
const output = {
  oneOf: [struct({ line: struct({ number: uint, message: text }) }), struct({ progress: struct({ finished: uint, of: uint, status: text }) })],
  'x-sparrow-tags': { line: 2, progress: 5 },
}
const m = { schemas: {} }
const set = [{ to: [0], from: { value: { text: 'build-8' } } }]
const follow = { after: [1], done: [5, 0], total: [5, 1], note: [5, 2] }
function log(change, method) {
  const f = { methods: { 3: { input, output, effect: 'read', outStream: true, ...method } } }
  const collection = { call: { method: 3, set }, layout: 'log', path: [2], key: [0], item: { title: [1] }, follow, ...change }
  const [node] = plan(m, f, [{ collection }])
  assert.equal(node.t, method?.effect === 'run' ? 'note' : 'collection', node.text)
  return node
}

test('a follow resumes only the read at the last accepted key and reads progress without a line', () => {
  const n = log()
  assert.deepEqual(n.follow, follow)
  const event = { progress: { finished: 0, of: 6, status: 'Packing' } }
  assert.deepEqual(progressOf(m, n, event), { done: 0, total: 6, note: 'Packing' })
  const line = (number) => ({ line: { number, message: 'line ' + number } })
  let entries = []
  for (const x of [line(1), line(1), line(2), event, line(1), line(0), line(2.5), line(Number.MAX_SAFE_INTEGER + 1), line('3')]) entries = keep(m, n, entries, x)
  assert.deepEqual(entries.map((e) => [e.id, e.title]), [[1, 'line 1'], [2, 'line 2']])
  assert.deepEqual(inputOf(m, n, { after: entries.at(-1).id }), { task: 'build-8', since: 2 })
  assert.deepEqual(inputOf(m, n), { task: 'build-8' })
  assert.equal(progressOf(m, n, line(3)), undefined)
  for (let i = 3; i <= 505; i++) entries = keep(m, n, entries, line(i))
  assert.equal(entries.length, 500)
  assert.equal(entries[0].id, 6)
  assert.equal(entries.at(-1).id, 505)
})

test('incompatible follow leaves the ordinary collection and its original input', () => {
  const legacy = log({ key: [2, 0], follow: undefined })
  assert.deepEqual(legacy.key, [0])
  for (const n of [
    legacy, log({ layout: 'list' }), log({ key: [1] }), log({ query: [0] }), log({ follow: {} }),
    log({ follow: { after: [0] } }), log({ follow: { ...follow, done: [5, 2] } }), log({ follow: { ...follow, note: 4 } }),
    log({ call: { method: 3, set: [...set, { to: [1], from: { value: { int: 9 } } }] } }),
    log({}, { outStream: false }), log({}, { input: struct(input.properties) }),
    log({}, { input: struct({ task: text, since: { type: 'integer' } }, ['task']) }),
  ]) {
    assert.equal(n.follow, undefined)
    assert.deepEqual(inputOf(m, n, { after: 12 }), n.input)
  }
})

test('a follow cannot start or repeat an action', () => {
  const n = log({}, { effect: 'run' })
  assert.equal(n.t, 'note')
  assert.equal(n.me, undefined)
})

test('progress reads only a record, a metric or a shown value with a repeatable read', () => {
  const me = { effect: 'read', idempotent: true }
  for (const t of ['show', 'metric', 'record']) assert.ok(progressRead({ t, me }))
  for (const t of ['action', 'form', 'collection', 'content']) assert.ok(!progressRead({ t, me }))
  for (const change of [{ effect: 'run' }, { idempotent: false }, { download: 'text/plain' }, { outStream: true }]) {
    assert.ok(!progressRead({ t: 'show', me: { ...me, ...change } }))
  }
})
