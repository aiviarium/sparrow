// Reads, computed values and templates as messages (sparrow.views.reactive): a view, its state and the answers of its
// reads go in; the calls a renderer makes and the nodes it plans come out.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { ViewReads, applyWrites, contentOf, describe, entriesOf, markdown, metricOf, planView, plainText, present, writeState } from '../view.js'
import { openapi } from './facet.mjs'

// The facet acme.journal: readings to list, get, add and delete.
const m = describe(openapi([16, 'acme.journal', '1.0.0', [
  [3, 64, 'ReadingId', 6, {}],
  [0, 65, 'Reading', [[0, 'id', 64, 0, {}], [1, 'name', 6, 0, {}], [2, 'count', 2, 0, {}], [3, 'notes', 6, 1, {}]], 0, {}],
  [0, 66, 'Pick', [[0, 'id', 64, 0, {}]], 0, {}],
  [0, 67, 'Draft', [[0, 'name', 6, 0, {}], [1, 'count', 2, 0, {}]], 0, {}],
  [0, 68, 'Created', [[0, 'id', 64, 0, {}]], 0, {}],
], [[0, 'Journal', [
  [0, 'list_readings', 0, [0, 65], [], 1, {}], [1, 'get_reading', 66, 65, [], 1, {}], [2, 'add_reading', 67, 68, [], 0, {}],
  [3, 'delete_reading', 66, 0, [], 0, {}], [4, 'reset_readings', 0, 0, [], 1, {}], [5, 'watch_readings', 0, [3, 65], [], 1, {}],
], {}]], [], null, [], {}]))
const f = m.facets['acme.journal']
const [LIST, GET, ADD, DEL, RESET, WATCH] = [0, 1, 2, 3, 4, 5]

const lit = (v) => ({ value: typeof v === 'number' ? { int: v } : typeof v === 'boolean' ? { bool: v } : { text: v } })
const st = (name, path) => ({ state: { name, ...(path ? { path } : {}) } })
const rd = (name, path) => ({ read: { name, ...(path ? { path } : {}) } })
const op = (o, ...args) => ({ compute: { op: o, args } })
const flush = () => new Promise((done) => setTimeout(done, 0))

const STATE = [
  { name: 'count', type: 2, initial: lit(0) },
  { name: 'label', type: 6, initial: lit('ab') },
  { name: 'selected', type: 64 },
]
const READS = [
  { name: 'readings', call: { method: LIST } },
  { name: 'reading', call: { method: GET, set: [{ to: [0], from: st('selected') }] } },
]
const A = { id: 'r1', name: 'A *b* <i>', count: 2 }
const B = { id: 'r2', name: 'B', count: 5 }

// A host of one open view: what it calls, how often it is told to plan again, and its plans.
function host(body, more = {}) {
  const view = { state: STATE, reads: READS, body, ...more }
  const calls = []
  let changes = 0
  const reads = new ViewReads((me, input, signal) => new Promise((resolve, reject) => calls.push({ name: me.name, input, signal, resolve, reject })), () => changes++)
  let state
  const plan = () => {
    const p = planView(m, f, view, undefined, state, undefined, undefined, reads)
    state = p.state
    return p
  }
  return { calls, reads, plan, set: (name, v) => { state = writeState(state, name, v) }, get state() { return state }, get changes() { return changes } }
}

test('a read is made once for every source that names it, and its value flows into text, metrics and computations', async () => {
  const size = op('size', rd('readings'))
  const h = host([
    { text: { parts: [lit('**Total:** '), size] } },
    { metric: { from: size, label: 'Readings' } },
  ])
  let p = h.plan()
  await flush()
  assert.deepEqual(h.calls.map((c) => c.name), ['list_readings'], 'two sources of one read make one call')
  assert.deepEqual(p.body.map((n) => [n.t, n.loading]), [['note', true], ['note', true]], 'a source with no value yet plans as loading')
  h.calls[0].resolve([A, B])
  await flush()
  assert.equal(h.changes, 1, 'the answer asks for one plan again')
  p = h.plan()
  assert.deepEqual([p.body[0].text, p.body[0].markdown], ['**Total:** 2', true])
  assert.deepEqual(metricOf(m, p.body[1]), { label: 'Readings', text: '2' })
  await flush()
  assert.equal(h.calls.length, 1, 'planning again makes no call again')
})

test('inserted values are data: they are escaped as Markdown, never read as it', async () => {
  const h = host([{ show: { from: rd('readings'), display: { template: true, key: [0], each: [
    { text: { parts: [lit('Name: '), { item: [1] }] } },
    { text: { role: 'heading', parts: [lit('**'), { item: [1] }, lit('**')] } },
  ] } } }])
  h.plan()
  await flush()
  h.calls[0].resolve([A])
  await flush()
  const [n, heading] = h.plan().body
  assert.deepEqual(markdown(n.text), [{ t: 'p', c: [{ t: 'text', text: 'Name: A *b* <i>' }] }])
  assert.equal(plainText(heading.text), 'A *b* <i>', 'a heading shows the text alone, unescaped')
})

// The value a computation gives with the view's state at hand, or the note in its place.
const calc = (expr, values = {}) => {
  let state
  for (const [k, v] of Object.entries(values)) state = writeState(state ?? planView(m, f, { state: STATE, body: [] }).state, k, v)
  const n = planView(m, f, { state: STATE, body: [{ metric: { from: expr, label: 'x' } }] }, undefined, state).body[0]
  return n.t === 'metric' ? n.value : n.text
}

test('computations: arithmetic, comparison, bools, size, choice and null, each typed', () => {
  assert.equal(calc(op('+', st('count'), lit(1)), { count: 3 }), 4)
  assert.equal(calc(op('-', st('count')), { count: 3 }), -3)
  assert.equal(calc(op('*', lit(2), lit(3), lit(4))), 24)
  assert.equal(calc(op('/', lit(7), lit(2))), 3, 'integers divide to an integer')
  assert.equal(calc(op('/', lit(7), lit(0))), undefined, 'a division by zero is absent')
  assert.equal(calc(op('%', lit(7), lit(3))), 1)
  assert.equal(calc(op('+', st('count'), lit(1))), 1)
  assert.equal(calc(op('+', st('label'), lit('c'))), 'abc', 'texts join')
  assert.equal(calc(op('size', st('label'))), 2)
  assert.equal(calc(op('>', st('count'), lit(2)), { count: 3 }), true)
  assert.equal(calc(op('<=', st('count'), lit(2)), { count: 3 }), false)
  assert.equal(calc(op('<', st('label'), lit('b'))), true, 'texts order by code points')
  assert.equal(calc(op('if', op('>', st('count'), lit(5)), lit('big'), lit('small'))), 'small')
  assert.equal(calc(op('==', st('selected'), op('null'))), true)
  assert.equal(calc(op('!=', st('selected'), op('null')), { selected: 'r1' }), true)
  assert.equal(calc(op('==', st('selected'), lit('r1')), { selected: 'r1' }), true, 'a literal reads as the type beside it')
  assert.equal(calc(op('and', op('>', st('count'), lit(-1)), op('not', op('==', st('count'), lit(0))))), false)
  assert.equal(calc(op('or', lit(false), op('==', st('count'), lit(0)))), true)
  assert.equal(calc(op('>', st('selected'), lit('a'))), false, 'an absent value orders before nothing')
})

test('an invalid computation is a note in its own place, and the elements beside it stand', () => {
  const bad = [
    [op('+', st('count'), st('label')), /\+ takes numbers/],
    [op('eval', lit('1')), /is no operation/],
    [op('size', st('count')), /size takes/],
    [op('not', st('count')), /bools/],
    [op('not'), /takes 1 arguments/],
    [op('if', st('count'), lit(1), lit(2)), /if takes a bool/],
    [op('==', st('count'), lit('x')), /doesn't read as the value beside it/],
    [op('<', st('count'), st('label')), /orders/],
    [op('+', st('nope'), lit(1)), /isn't declared/],
  ]
  for (const [expr, msg] of bad) assert.match(calc(expr), msg, JSON.stringify(expr))
  const body = planView(m, f, { state: STATE, body: [{ metric: { from: op('size', st('count')) } }, { text: { text: 'kept' } }] }).body
  assert.deepEqual(body.map((n) => n.t), ['note', 'text'])
})

test('a template plans its elements for each item, slotted by key, so the items keep their nodes as they move', async () => {
  const h = host([{ show: { from: rd('readings'), display: { template: true, key: [0], each: [
    { text: { id: 'line', parts: [lit('**'), { item: [1] }, lit('** · '), { item: [2] }] } },
    { action: { label: 'Delete', call: { method: DEL, set: [{ to: [0], from: { item: [0] } }] }, refresh: ['readings'] } },
  ] } } }])
  h.plan()
  await flush()
  h.calls[0].resolve([A, B])
  await flush()
  const first = h.plan().body
  assert.deepEqual(first.map((n) => n.slot), ['show~0["r1"]text#line', 'show~0["r1"]action:3~0', 'show~0["r2"]text#line', 'show~0["r2"]action:3~0'])
  assert.ok(first.every((n) => n.id === undefined), 'an id in a template is no one element\'s')
  assert.deepEqual(first[1].base, { id: 'r1' })
  assert.deepEqual([first[1].refresh, first[1].failure], [['readings'], []])

  h.reads.refresh(['readings'])
  await flush()
  assert.equal(h.calls.length, 2)
  assert.deepEqual(h.plan().body.map((n) => n.slot), first.map((n) => n.slot), 'a refresh keeps what is drawn until its answer')
  h.calls[1].resolve([B, A])
  await flush()
  const moved = h.plan().body
  assert.deepEqual(moved.map((n) => n.slot), [first[2], first[3], first[0], first[1]].map((n) => n.slot))
  const sigs = new Map(first.map((n) => [n.slot, n.sig]))
  assert.ok(moved.every((n) => sigs.get(n.slot) === n.sig), 'an item that moved is the node it was')
})

test('a template without keys slots by place, and with repeated keys tells them apart', async () => {
  const each = [{ text: { parts: [{ item: [1] }] } }]
  const keyless = host([{ show: { from: rd('readings'), display: { template: true, each } } }])
  keyless.plan()
  await flush()
  keyless.calls[0].resolve([A, A])
  await flush()
  assert.deepEqual(keyless.plan().body.map((n) => n.slot), ['show~0[#0]text~0', 'show~0[#1]text~0'])
  const twice = host([{ show: { from: rd('readings'), display: { template: true, key: [0], each } } }])
  twice.plan()
  await flush()
  twice.calls[0].resolve([A, A])
  await flush()
  assert.deepEqual(twice.plan().body.map((n) => n.slot), ['show~0["r1"]text~0', 'show~0["r1"~1]text~0'])
})

test('a template of a call draws its elements alone for each item', () => {
  const each = [{ text: { text: 'row' } }]
  const r = present(m, f, { type: 'array', items: { type: 'string' } }, ['a', 'b'], { template: true, each })
  assert.deepEqual(r.blocks.map((b) => [b.tree, b.cells, b.each.map((n) => n.text)]), [[undefined, undefined, ['row']], [undefined, undefined, ['row']]])
})

test('a read whose call lacks a required argument waits, absent; one with it is made, and a late answer is ignored', async () => {
  const h = host([{ text: { parts: [lit('Reading: '), rd('reading', [1])] } }])
  assert.equal(h.plan().body[0].text, 'Reading: ', 'no selection, no reading')
  await flush()
  assert.equal(h.calls.length, 0, 'no call without the id it needs, nor of a read nothing names')
  h.plan()
  h.set('selected', 'r1')
  assert.equal(h.plan().body[0].loading, true)
  await flush()
  h.set('selected', 'r2')
  h.plan()
  await flush()
  assert.deepEqual(h.calls.map((c) => c.input), [{ id: 'r1' }, { id: 'r2' }])
  assert.equal(h.calls[0].signal.aborted, true, 'the read for r1 is dropped once a plan after it doesn\'t use it')
  h.calls[0].resolve(A)
  await flush()
  assert.equal(h.changes, 0, 'the answer for a read dropped changes nothing')
  h.calls[1].resolve(B)
  await flush()
  assert.equal(h.changes, 1)
  assert.equal(h.plan().body[0].text, 'Reading: B')
})

test('only the reads of active elements are made: a hidden element and an alternative not taken read nothing', async () => {
  const size = op('size', rd('readings'))
  const h = host([
    { metric: { from: size, label: 'n', when: { holds: op('>', st('count'), lit(0)) } } },
    { metric: { from: op('if', op('>', st('count'), lit(0)), size, lit(0)), label: 'm' } },
  ])
  assert.deepEqual(h.plan().body.map((n) => n.value), [0])
  await flush()
  assert.equal(h.calls.length, 0)
  h.set('count', 1)
  assert.deepEqual(h.plan().body.map((n) => n.loading), [true, true])
  await flush()
  assert.equal(h.calls.length, 1)
  h.set('count', 0)
  h.plan()
  assert.equal(h.calls[0].signal.aborted, true, 'an inactive read stops immediately')
})

test('an unchanged answer asks for no plan; a failed refresh keeps the value, unless access is lost', async () => {
  const h = host([{ metric: { from: op('size', rd('readings')), label: 'n' } }])
  h.plan()
  await flush()
  h.calls[0].resolve([A])
  await flush()
  assert.equal(h.changes, 1)
  h.plan()
  h.reads.refresh()
  await flush()
  h.calls[1].resolve([A])
  await flush()
  assert.equal(h.changes, 1, 'the same value again changes nothing')
  h.reads.refresh(['reading'])
  await flush()
  assert.equal(h.calls.length, 2, 'a refresh of another read leaves this one')
  h.reads.refresh(['readings'])
  assert.equal(h.reads.busy, true)
  await flush()
  h.calls[2].reject(Object.assign(new Error('unavailable'), { problem: { code: 'unavailable', detail: 'try later' } }))
  await flush()
  assert.equal(h.reads.busy, false)
  assert.deepEqual([h.changes, h.plan().body[0].value], [1, 1], 'a passing failure keeps what is shown')
  h.reads.refresh(['readings'])
  await flush()
  h.calls[3].reject(Object.assign(new Error('denied'), { problem: { code: 'permission_denied', detail: 'no access' } }))
  await flush()
  assert.equal(h.changes, 2)
  const [n] = h.plan().body
  assert.deepEqual([n.t, n.read, n.problem.code, n.loading], ['note', 'readings', 'permission_denied', undefined], 'access lost retires the value')
  assert.match(n.text, /no access/)
})

test('a read a view may not make by itself, one it does not declare and one that depends on itself are notes, and make no call', async () => {
  const h = host([
    { metric: { from: rd('boom') } }, { metric: { from: rd('live') } }, { metric: { from: rd('nope') } }, { metric: { from: rd('a', [1]) } },
  ], { reads: [
    { name: 'boom', call: { method: RESET } }, { name: 'live', call: { method: WATCH } },
    { name: 'a', call: { method: GET, set: [{ to: [0], from: rd('b', [0]) }] } }, { name: 'b', call: { method: GET, set: [{ to: [0], from: rd('a', [0]) }] } },
  ] })
  const texts = h.plan().body.map((n) => n.text)
  assert.match(texts[0], /isn't a read a view makes by itself/)
  assert.match(texts[1], /isn't a read a view makes by itself/)
  assert.match(texts[2], /isn't declared/)
  assert.match(texts[3], /depends on itself/)
  await flush()
  assert.equal(h.calls.length, 0)
})

test('commands: writes of computed values, the reads a success refreshes, the writes of a failure, and enabled once known', async () => {
  const size = op('size', rd('readings'))
  const h = host([
    { action: { label: 'Increment', write: [{ state: 'count', from: op('+', st('count'), lit(1)) }], enabled: { holds: op('>', size, lit(0)) } } },
    { form: { call: { method: ADD, set: [{ to: [1], from: st('count') }] }, fields: [{ path: [0] }], write: [{ state: 'selected', from: { item: [0] } }], refresh: ['readings'], failure: [{ state: 'count', from: lit(0) }] } },
    { action: { label: 'Stale', refresh: ['gone'], write: [] } },
    { action: { label: 'Plain', write: [] } },
  ])
  let [inc, add, stale, plain] = h.plan().body
  assert.equal(inc.enabled, false, 'not enabled while what it tests isn\'t known')
  assert.deepEqual([add.refresh, add.failure, add.write], [['readings'], [{ state: 'count', from: lit(0) }], [{ state: 'selected', from: { item: [0] } }]])
  assert.match(stale.text, /refreshes the read gone, which the view doesn't declare/)
  assert.equal(plain.refresh, undefined, 'naming no read, the ordinary refresh follows')
  await flush()
  h.calls[0].resolve([A])
  await flush()
  ;[inc] = h.plan().body
  assert.equal(inc.enabled, true)
  const r = applyWrites(m, h.state, inc.write, inc.at)
  assert.equal(r.state.count.value, 1)
})

test('a link labelled by parts gives its Markdown and its text alone', async () => {
  const h = host([{ show: { from: rd('readings'), display: { template: true, key: [0], each: [
    { link: { view: 'detail', parts: [lit('**'), { item: [1] }, lit('** · '), { item: [2] }], input: { type: 64, set: [{ to: [], from: { item: [0] } }] } } },
  ] } } }])
  h.plan()
  await flush()
  h.calls[0].resolve([A])
  await flush()
  const [n] = h.plan().body
  assert.deepEqual([n.t, n.label, n.input.value], ['link', 'A *b* <i> · 2', 'r1'])
  assert.equal(n.markdown, '**A \\*b\\* \\<i\\>** · 2')
})

test('a collection, a record and a content read the value of a source in place of a call', async () => {
  const h = host([
    { collection: { from: rd('readings'), key: [0], select: { state: 'selected' } } },
    { record: { from: rd('reading') } },
    { content: { from: st('label') } },
  ])
  h.plan()
  h.set('selected', 'r1')
  h.plan()
  await flush()
  h.calls.find((c) => c.name === 'list_readings').resolve([A, B])
  h.calls.find((c) => c.name === 'get_reading').resolve(A)
  await flush()
  const [list, rec, text] = h.plan().body
  assert.equal(list.me, undefined)
  assert.deepEqual(entriesOf(m, list).map((e) => e.id), ['r1', 'r2'])
  assert.deepEqual(rec.value, A)
  assert.equal(contentOf(m, text).text, 'ab')
  h.reads.refresh(['readings'])
  await flush()
  h.calls.at(-1).resolve([B])
  await flush()
  assert.notEqual(h.plan().body[0].sig, list.sig, 'a new value is a new node')
})

test('a view without reads plans as before, with or without a ViewReads; a read source needs one', async () => {
  const v = { state: STATE, body: [{ text: { text: 'plain' } }, { link: { view: 'detail', label: 'Open' } }, { metric: { from: st('count') } }] }
  const reads = new ViewReads(() => assert.fail('no read'), () => assert.fail('no change'))
  assert.deepEqual(planView(m, f, v, undefined, undefined, undefined, undefined, reads), planView(m, f, v))
  const [n] = planView(m, f, { reads: READS, body: [{ metric: { from: rd('readings') } }] }).body
  assert.match(n.text, /needs a renderer that makes reads/)
  await flush()
})

test('a disposed ViewReads aborts its reads, ignores their answers and makes no more', async () => {
  const h = host([{ metric: { from: op('size', rd('readings')) } }])
  h.plan()
  await flush()
  h.reads.dispose()
  assert.equal(h.calls[0].signal.aborted, true)
  h.calls[0].resolve([A])
  await flush()
  assert.equal(h.changes, 0)
  assert.equal(h.plan().body[0].loading, true)
  await flush()
  assert.equal(h.calls.length, 1)
})

test('a node\'s `at` copies without the reads it was planned with', async () => {
  const h = host([{ action: { label: 'Go', write: [{ state: 'count', from: op('size', rd('readings')) }] } }])
  assert.ok(h.plan().body[0].loading)
  await flush()
  h.calls[0].resolve([A, B])
  await flush()
  const [n] = h.plan().body
  assert.doesNotThrow(() => structuredClone(n.at))
  assert.doesNotMatch(JSON.stringify(n.at), /list_readings/)
  await flush()
  assert.equal(applyWrites(m, h.state, n.write, n.at).state.count.value, 2)
})
