// A stack's enhancements as messages: a view and the element variants a renderer draws go in; the nodes it plans, and so
// the calls and commands it has, come out (sparrow.views.enhancements).
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { CORE, RENDERS, describe, patchView, planView, resolveView } from '../view.js'
import { openapi } from './facet.mjs'

// The facet acme.desk: rows to list and archive.
const m = describe(openapi([16, 'acme.desk', '1.0.0', [
  [3, 64, 'RowId', 6, {}],
  [0, 65, 'Row', [[0, 'id', 64, 0, {}], [1, 'title', 6, 0, {}]], 0, {}],
  [0, 66, 'Rows', [[0, 'rows', [0, 65], 0, {}]], 0, {}],
  [0, 67, 'Pick', [[0, 'id', 64, 0, {}]], 0, {}],
], [[0, 'Desk', [[0, 'list', 0, 66, [], 1, {}], [1, 'archive', 67, 0, [], 0, {}]], {}]], [], null, [], {}]))
const f = m.facets['acme.desk']
const [LIST, ARCHIVE] = [0, 1]

const text = (s) => ({ text: { text: s } })
const stack = (body, enhancements, more = {}) => ({ stack: { ...more, body, enhancements } })
const kinds = (ns) => ns.map((n) => (n.t === 'text' ? n.text : n.t))
const drawn = (v, supports) => planView(m, f, v, undefined, undefined, undefined, supports).body[0].body
const only = (...names) => new Set([...CORE, ...names])

test('a renderer draws every variant it plans, of which the core ones', () => {
  for (const t of CORE) assert.ok(RENDERS.has(t))
  for (const t of ['grid', 'metric', 'collection', 'card', 'tabs', 'split', 'embed', 'menu']) assert.ok(RENDERS.has(t))
})

test('an enhancement that requires a variant the renderer does not draw, or one no renderer knows, falls back to the body', () => {
  const v = { body: [stack([text('plain')], [{ requires: ['hologram'], body: [text('fancy')] }])] }
  assert.deepEqual(kinds(drawn(v)), ['plain'])
  const g = { body: [stack([text('plain')], [{ requires: ['grid'], body: [{ grid: { body: [text('tile')] } }] }])] }
  assert.deepEqual(kinds(drawn(g, only())), ['plain'])
  assert.deepEqual(kinds(drawn(g, only('grid'))), ['grid'])
})

test('an enhancement holds only where the renderer meets every requirement', () => {
  const v = { body: [stack([text('plain')], [{ requires: ['grid', 'metric'], body: [{ grid: { body: [text('tile')] } }] }])] }
  assert.deepEqual(kinds(drawn(v, only('grid'))), ['plain'])
  assert.deepEqual(kinds(drawn(v, only('grid', 'metric'))), ['grid'])
})

test('an enhancement whose elements, nested ones too, the renderer does not all draw is passed over for the next', () => {
  const v = { body: [stack([text('plain')], [
    { requires: ['grid'], body: [{ grid: { body: [{ card: { body: [text('deep')] } }] } }] },
    { requires: ['grid'], body: [{ grid: { body: [text('flat')] } }] },
  ])] }
  assert.deepEqual(kinds(drawn(v, only('grid'))[0].body), ['flat'])
  assert.deepEqual(kinds(drawn(v, only('grid', 'card'))[0].body), ['card'])
})

test('the first enhancement a renderer draws comes first; an empty one is none', () => {
  const v = { body: [stack([text('plain')], [{ requires: ['grid'], body: [] }, { requires: ['card'], body: [text('first')] }, { requires: [], body: [text('second')] }])] }
  assert.deepEqual(kinds(drawn(v)), ['first'])
  assert.deepEqual(kinds(drawn(v, only())), ['second'])
})

test('a stack within a stack chooses its own enhancement, and its body where the renderer draws only the core', () => {
  const inner = stack([text('inner plain')], [{ requires: ['divider'], body: [{ divider: {} }] }])
  const v = { body: [stack([text('outer plain')], [{ requires: ['grid'], body: [{ grid: { body: [inner] } }] }, { requires: [], body: [inner] }])] }
  assert.deepEqual(kinds(drawn(v, only('grid', 'divider'))[0].body[0].body), ['divider'])
  assert.deepEqual(kinds(drawn(v, only('grid'))[0].body[0].body), ['inner plain'])
  assert.deepEqual(kinds(drawn(v, only())[0].body), ['inner plain'])
})

test('a view with no enhancements plans as it did where the renderer draws it, and as its core expansion where it draws only the core', () => {
  const v = { body: [{ grid: { body: [text('tile')] } }, { stack: { body: [{ divider: {} }] } }] }
  const rich = planView(m, f, v).body
  assert.deepEqual(kinds(rich), ['grid', 'stack'])
  assert.deepEqual(kinds(rich[1].body), ['divider'])
  const core = planView(m, f, v, undefined, undefined, undefined, only()).body
  assert.deepEqual(core.map((n) => [n.t, n.axis, n.wrap]), [['stack', 'horizontal', true], ['stack', 'vertical', false]])
  assert.deepEqual(kinds(core[0].body), ['tile'])
  assert.deepEqual(core[1].body.map((n) => [n.t, n.role]), [['text', 'caption']])
})

test('conditions hold of the stack and of the elements of the branch chosen', () => {
  const v = { state: [{ name: 'on', type: 1 }], body: [
    stack([text('plain')], [{ requires: ['grid'], body: [{ grid: { body: [{ text: { text: 'shown', when: { not: { holds: { state: { name: 'on' } } } } } }, text('always')] } }] }]),
    stack([text('hidden')], [{ body: [text('hidden too')] }], { when: { holds: { state: { name: 'on' } } } }),
  ] }
  const body = planView(m, f, v).body
  assert.equal(body.length, 1)
  assert.deepEqual(kinds(body[0].body[0].body), ['shown', 'always'])
})

test('only the chosen body makes calls and has commands; ids are counted in every branch', () => {
  const archive = (id) => ({ action: { id, call: { method: ARCHIVE, set: [{ to: [0], from: { value: { text: 'r_1' } } }] } } })
  const v = { body: [stack(
    [{ link: { id: 'rows', label: 'Rows' } }, archive('archive'), archive('twice')],
    [{ requires: ['collection'], body: [{ collection: { id: 'list', call: { method: LIST }, path: [0] } }, archive('archive-all'), archive('twice')] }],
  )] }
  const rich = drawn(v)
  assert.deepEqual(rich.map((n) => [n.t, n.id, n.me?.name]), [['collection', 'list', 'list'], ['action', 'archive-all', 'archive'], ['action', undefined, 'archive']])
  const core = drawn(v, only())
  assert.deepEqual(core.map((n) => [n.t, n.id, n.me?.name]), [['link', 'rows', undefined], ['action', 'archive', 'archive'], ['action', undefined, 'archive']])
})

test('a stack whose body is no portable baseline is drawn by its body alone', () => {
  const branch = [{ requires: ['divider'], body: [{ divider: {} }] }]
  assert.deepEqual(kinds(drawn({ body: [stack([{ grid: { body: [text('tile')] } }], branch)] })), ['grid'])
  assert.deepEqual(kinds(drawn({ body: [stack([], branch)] })), [])
  assert.deepEqual(kinds(drawn({ body: [stack([stack([{ card: { body: [] } }])], branch)] })[0].body), ['card'])
})

test('a patch reaches the elements of every branch, and what it inserts into a stack is drawn in its body', () => {
  const v = { body: [stack([text('plain')], [{ requires: [], body: [{ text: { id: 'gone', text: 'x' } }, text('kept')] }], { id: 'box' })] }
  assert.deepEqual(kinds(drawn(patchView(v, [{ remove: 'gone' }]).view)), ['kept'])
  const r = patchView(v, [{ insert: { into: 'box', elements: [text('added')] } }])
  assert.equal(r.skipped, 0)
  assert.deepEqual(kinds(drawn(r.view)), ['plain', 'added'])
})

test('a stack in any list of elements is resolved: results, options of fields, steps and filters, and the form a collection adds with', () => {
  const display = { each: [stack([text('plain')], [{ requires: ['divider'], body: [{ divider: {} }] }])] }
  const options = { call: { method: LIST }, path: [0], ...display }
  const v = { body: [
    { show: { call: { method: LIST }, display } },
    { action: { call: { method: ARCHIVE }, result: display } },
    { form: { call: { method: ARCHIVE }, result: display, fields: [{ path: [0], options }], steps: [{ fields: [{ path: [0], options }] }] } },
    { collection: { call: { method: LIST }, path: [0], add: { call: { method: ARCHIVE }, result: display }, filters: [{ path: [0], options }], ...display } },
  ] }
  assert.doesNotMatch(JSON.stringify(resolveView(v, only())), /enhancements|divider/)
  assert.equal(JSON.stringify(resolveView(v, only('divider'))).match(/divider/g).length, 8)
})

test('the options of a field need no collection drawn, but the elements they hold count', () => {
  const chosen = (each) => resolveView({ body: [stack([text('plain')], [{ requires: [], body: [
    { form: { call: { method: ARCHIVE }, fields: [{ path: [0], options: { call: { method: LIST }, path: [0], each } }] } },
  ] }])] }, only()).body[0].stack.body
  assert.ok('form' in chosen([text('x')])[0])
  assert.deepEqual(chosen([{ divider: {} }]), [text('plain')])
})

test('a baseline is portable by the bodies of the stacks it holds, not their enhancements, and none of them empty', () => {
  const chosen = (base) => resolveView({ body: [stack(base, [{ requires: [], body: [text('branch')] }])] }, only()).body[0].stack.body
  assert.deepEqual(chosen([stack([text('x')], [{ requires: ['grid'], body: [{ grid: { body: [text('y')] } }] }])]), [text('branch')])
  assert.deepEqual(chosen([{ stack: { body: [] } }]), [{ stack: { body: [] } }])
  // A baseline whose form's result holds a divider isn't portable: its body is drawn, the divider as its expansion.
  const form = (el) => ({ form: { call: { method: ARCHIVE }, result: { each: [el] } } })
  assert.deepEqual(chosen([form({ divider: {} })]), [form({ text: { text: '—', role: 'caption' } })])
})

test('stacks nested deep, each with branches, resolve in time with their size', { timeout: 5000 }, () => {
  let el = text('leaf')
  for (let i = 0; i < 40; i++) el = stack([el], [{ requires: ['grid'], body: [{ grid: { body: [el] } }] }, { requires: [], body: [el] }])
  let r = resolveView({ body: [el] }, only()).body[0]
  for (let i = 0; i < 40; i++) r = r.stack.body[0]
  assert.deepEqual(r, text('leaf'))
})

test('a deep baseline whose branches the renderer does not draw is walked once, not once for each stack above it', () => {
  const reads = []
  let el = text('leaf')
  for (let i = 0; i < 200; i++) {
    const body = [el]
    const n = { reads: 0 }
    reads.push(n)
    el = { stack: { get body() { n.reads++; return body }, enhancements: [{ requires: ['grid'], body: [{ grid: { body: [text('rich')] } }] }] } }
  }
  let r = resolveView({ body: [el] }, only()).body[0]
  for (let i = 0; i < 200; i++) r = r.stack.body[0]
  assert.deepEqual(r, text('leaf'))
  assert.ok(Math.max(...reads.map((n) => n.reads)) <= 10) // a few reads each, however deep: not one for every stack above
})

test('an insert of no elements into a stack keeps its enhancements', () => {
  const v = { body: [stack([text('plain')], [{ requires: [], body: [text('branch')] }], { id: 'box' })] }
  const r = patchView(v, [{ insert: { into: 'box', elements: [] } }])
  assert.deepEqual(r.view, v)
  assert.deepEqual(kinds(drawn(r.view)), ['branch'])
})

test('ids in the templates of a result are counted', () => {
  const link = { link: { id: 'twin', label: 'Rows' } }
  const twin = { form: { call: { method: ARCHIVE }, result: { each: [{ text: { id: 'twin', text: 'x' } }] } } }
  assert.equal(planView(m, f, { body: [link] }).body[0].id, 'twin')
  assert.equal(planView(m, f, { body: [link, twin] }).body[0].id, undefined)
})

test('resolving leaves the view as it was', () => {
  const v = { actions: [stack([text('a')], [{ requires: [], body: [text('b')] }])], body: [stack([text('plain')], [{ requires: ['grid'], body: [{ grid: { body: [stack([text('x')], [{ requires: [], body: [text('y')] }])] } }] }])] }
  const before = structuredClone(v)
  const r = resolveView(v)
  planView(m, f, v)
  assert.deepEqual(v, before)
  assert.equal('enhancements' in r.body[0].stack, false)
  assert.equal('enhancements' in r.body[0].stack.body[0].grid.body[0].stack, false)
})
