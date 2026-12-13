// Portable expansion as messages: a view and the element variants a renderer draws go in; core elements that keep what
// each element showed, its calls, commands and selection, come out (sparrow.views.reactive.expansion).
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { CORE, RENDERS, describe, planView, present, resolveView, typeById } from '../view.js'
import { openapi } from './facet.mjs'

// The facet acme.desk: rows to list, get, make, archive, delete and restore.
const m = describe(openapi([16, 'acme.desk', '1.0.0', [
  [3, 64, 'RowId', 6, {}],
  [0, 65, 'Row', [[0, 'id', 64, 0, {}], [1, 'title', 6, 0, {}], [2, 'weight', 3, 1, {}]], 0, {}],
  [0, 66, 'Rows', [[0, 'rows', [0, 65], 0, {}]], 0, {}],
  [0, 67, 'Pick', [[0, 'id', 64, 0, {}]], 0, {}],
  [0, 68, 'Make', [[0, 'title', 6, 0, {}], [1, 'note', 6, 1, {}]], 0, {}],
], [[0, 'Desk', [
  [0, 'list', 0, 66, [], 1, {}], [1, 'get', 67, 65, [], 1, {}], [2, 'make', 68, 65, [], 0, {}], [3, 'archive', 67, 0, [], 0, {}], [4, 'delete', 67, 0, [], 0, {}], [5, 'restore', 67, 0, [], 0, {}],
], {}]], [], null, [], {}]))
const f = m.facets['acme.desk']
const [LIST, GET, MAKE, ARCHIVE, DELETE, RESTORE] = [0, 1, 2, 3, 4, 5]
const rows = { rows: [{ id: 'r_1', title: 'Cheese', weight: 9 }, { id: 'r_2', title: 'Apples', weight: 3 }] }
const picked = { state: { name: 'picked' } }
const byPicked = (method) => ({ method, set: [{ to: [0], from: picked }] })
const byItem = (method) => ({ method, set: [{ to: [0], from: { item: [0] } }] })
const only = (...names) => new Set([...CORE, ...names])

// A detailed view of every built-in variant beyond the core, none in a stack with enhancements.
const detailed = {
  state: [{ name: 'picked', type: 64 }],
  actions: [{ menu: { label: 'More', items: [{ action: { label: 'Archive', call: byPicked(ARCHIVE) } }] } }],
  body: [
    { section: { id: 'top', title: 'Desk', summary: 'Rows at hand', actions: [{ form: { call: { method: MAKE } } }], body: [
      { grid: { body: [{ metric: { call: byPicked(GET), path: [2], label: 'Weight' } }] } },
      { divider: {} },
      { notice: { tone: 'caution', text: 'Heavy *rows* sink.' } },
    ] } },
    { tabs: { tabs: [
      { id: 'all', title: 'All', body: [{ collection: { id: 'rows', call: { method: LIST }, path: [0], select: { state: 'picked' }, actions: [{ action: { call: byItem(DELETE) } }] } }] },
      { title: 'One', body: [{ card: { title: 'Picked', body: [{ record: { call: byPicked(GET), actions: [{ action: { call: byItem(RESTORE) } }] } }] } }] },
    ] } },
    { split: { panes: [
      { title: 'Left', body: [{ icon: { name: 'star', label: 'Starred' } }, { media: { url: { value: { text: 'https://example.com/a.png' } }, alt: 'A row' } }] },
      { body: [{ embed: { web: 'board', fallback: [{ text: { text: 'No board here' } }] } }, { content: { call: byPicked(GET), path: [1] } }] },
    ] } },
  ],
}

const ELEMENTS = new Set(RENDERS)
// The element variants a value holds, however deep.
function variants(x, out = new Set()) {
  if (Array.isArray(x)) for (const y of x) variants(y, out)
  else if (x && typeof x === 'object') {
    const [k, ...more] = Object.keys(x)
    if (!more.length && ELEMENTS.has(k) && x[k] && typeof x[k] === 'object' && !Array.isArray(x[k])) out.add(k)
    for (const v of Object.values(x)) variants(v, out)
  }
  return out
}
const count = (x, s) => JSON.stringify(x).split(s).length - 1
// The kinds of the nodes a plan draws, the bodies of its stacks too.
const kinds = (ns) => ns.flatMap((n) => [n.t, ...kinds(n.body ?? [])])
const find = (ns, fn) => { for (const n of ns) { if (fn(n)) return n; const hit = find(n.body ?? [], fn); if (hit) return hit } }

test('a renderer that draws every variant draws the view as it is', () => {
  assert.deepEqual(resolveView(detailed, RENDERS, m, f), detailed)
  assert.deepEqual(variants(resolveView(detailed, RENDERS, m, f)), variants(detailed))
})

test('a renderer that draws only the core draws every element as core elements, with each call made once and the ids kept', () => {
  const before = structuredClone(detailed)
  const r = resolveView(detailed, only(), m, f)
  assert.deepEqual(detailed, before) // a copy
  for (const k of variants(r)) assert.ok(CORE.includes(k), k)
  assert.equal(count(r, '"method":'), count(detailed, '"method":'))
  for (const id of ['"id":"top"', '"id":"all"', '"id":"rows"']) assert.equal(count(r, id), 1, id)
  const plan = planView(m, f, detailed, undefined, undefined, undefined, only())
  assert.deepEqual(plan.actions.map((n) => [n.t, n.label]), [['action', 'Archive']]) // the menu's commands where it stood
  const ts = kinds(plan.body)
  assert.ok(!ts.includes('note'), ts.join())
  for (const t of ts) assert.ok(CORE.includes(t), t)
  assert.equal(find(plan.body, (n) => n.id === 'top').body[0].text, 'Desk')
  assert.ok(find(plan.body, (n) => n.t === 'text' && n.text === 'No board here')) // an embed's fallback
  assert.ok(find(plan.body, (n) => n.t === 'link' && n.url === 'https://example.com/a.png' && n.label === 'A row'))
  assert.ok(find(plan.body, (n) => n.t === 'text' && n.text === 'Heavy *rows* sink.' && n.markdown)) // a notice's CommonMark
  assert.deepEqual(['make', 'list', 'get'].map((name) => !!find(plan.body, (n) => n.me?.name === name)), [true, true, true])
})

test('a renderer that draws some variants keeps those and expands the rest', () => {
  const r = resolveView(detailed, only('grid', 'metric', 'collection'), m, f)
  assert.deepEqual([...variants(r)].filter((k) => !CORE.includes(k)).sort(), ['collection', 'grid', 'metric'])
})

test('a collection chooses an entry by its key, the chosen one pressed already, its commands on each entry', () => {
  const v = { state: [{ name: 'picked', type: 64 }], body: [{ collection: { id: 'rows', call: { method: LIST }, path: [0], select: { state: 'picked' }, actions: [{ action: { call: byItem(DELETE) } }] } }] }
  const draw = (state) => {
    const [node] = planView(m, f, v, undefined, state, undefined, only()).body
    assert.deepEqual([node.t, node.id, node.me.name], ['show', 'rows', 'list'])
    return present(m, f, node.schema, rows, node.display, node.at).blocks.map((b) => b.each[0].body.map((n) => [n.me?.name ?? n.label, n.enabled]))
  }
  assert.deepEqual(draw(), [[['delete', true], ['Select', true]], [['delete', true], ['Select', true]]])
  const state = { picked: { schema: typeById(f, 64), many: false, value: 'r_2' } }
  assert.deepEqual(draw(state).map((b) => b[1][1]), [true, false])
  const [node] = planView(m, f, v, undefined, undefined, undefined, only()).body
  const select = present(m, f, node.schema, rows, node.display, node.at).blocks[1].each[0].body[1]
  assert.deepEqual(select.write, [{ state: 'picked', from: { item: [0] } }])
})

test('a metric draws its label and value as text, and a collection with filters asks them in a form that shows its result', () => {
  const [t] = planView(m, f, { body: [{ metric: { from: { value: { int: 5 } }, label: 'Count' } }] }, undefined, undefined, undefined, only()).body
  assert.deepEqual([t.t, t.text, t.markdown], ['text', 'Count: 5', true])
  const filters = [{ path: [0], label: 'Title' }]
  const [form] = resolveView({ body: [{ collection: { call: { method: LIST }, path: [0], filters, query: [1] } }] }, only(), m, f).body
  assert.deepEqual([form.form.call, form.form.fields, form.form.result.path], [{ method: LIST }, [...filters, { path: [1], label: 'Search' }], [0]])
})

test('an enhancement that needs an expanded element is passed over for the baseline, and a stack with no baseline is expanded', () => {
  const grid = { grid: { body: [{ text: { text: 'tile' } }] } }
  const chosen = (stack) => resolveView({ body: [{ stack }] }, only(), m, f).body[0].stack.body
  assert.deepEqual(chosen({ body: [{ text: { text: 'plain' } }], enhancements: [{ requires: [], body: [grid] }] }), [{ text: { text: 'plain' } }])
  assert.deepEqual(chosen({ body: [grid], enhancements: [{ requires: [], body: [{ text: { text: 'branch' } }] }] }), [{ stack: { axis: 'horizontal', wrap: true, body: [{ text: { text: 'tile' } }] } }])
  // A custom element the renderer doesn't draw is its fallback body, expanded in turn.
  const custom = chosen({ capability: 'progress', arguments: [], body: [{ card: { title: 'Progress', body: [{ divider: { label: 'half' } }] } }] })
  assert.deepEqual(custom, [{ stack: { body: [{ text: { text: 'Progress', role: 'subheading' } }, { text: { text: 'half', role: 'caption' } }] } }])
})
