// The shell's logic as messages: a description of a facet and a view go in,
// what is drawn and the calls it makes come out (sparrow.views.rendering).
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { describe, draw, formInput, openBody, plan, present, problemText, reloadable, request, thenLink, viewsRoute, words } from '../view.js'
import { openapi } from './facet.mjs'

const json = (path) => JSON.parse(readFileSync(new URL(path, import.meta.url), 'utf8'))
const vectors = json('../../../../../test-vectors/views.json').vectors

// The parcels example as Heron wrote it for the hub: its OpenAPI document and its authored view.
const parcels = describe(json('./parcels.openapi.json'))
const track = json('./parcels.track.json')
const f = parcels.facets['acme.parcels']
const GET = 0, CREATE = 1, WATCH = 2, UPLOAD = 3 // MethodIds

const form = (call, rest = {}) => ({ form: { call, ...rest } })
const planOne = (el, at) => plan(parcels, f, [el], at)[0]
const text = (s) => ({ text: s })
const fill = { to: [0], from: { value: text('p_1042') } }

test('names in words, as the vectors give them', () => {
  for (const { name, words: want } of vectors.find((v) => v.type === 'name_in_words').entries) assert.equal(words(name), want, name)
})

test('the document says each method and type by id', () => {
  assert.deepEqual(Object.values(f.methods).map((m) => [m.id, m.name]), [[0, 'getParcel'], [1, 'createLabel'], [2, 'watchParcel'], [3, 'uploadScans']])
  assert.equal(f.methods[WATCH].outStream, true)
  assert.equal(f.methods[UPLOAD].inStream, true)
  assert.equal(f.types[64].name, 'Parcel')
})

for (const v of vectors.filter((x) => x.type === 'derived_view')) {
  test(`the derived view ${v.name} resolves, an element for a node`, () => {
    const m = describe(openapi(v.facet))
    const fc = m.facets[v.facet[1]]
    const count = (els) => els.reduce((n, el) => n + 1 + (el.group ? count(el.group.body) : 0), 0)
    const nodes = plan(m, fc, v.view_json.body)
    const flat = (ns) => ns.flatMap((n) => [n, ...(n.body ? flat(n.body) : [])])
    assert.equal(flat(nodes).length, count(v.view_json.body))
    assert.deepEqual(flat(nodes).filter((n) => n.t === 'note'), [])
    for (const n of flat(nodes).filter((x) => x.me)) assert.equal(typeof request(m, n.me, undefined).path, 'string')
  })
}

test('the parcels example: an authored view, each form a call on the facet', () => {
  const nodes = plan(parcels, f, track.body)
  assert.deepEqual(nodes.map((n) => n.t), ['text', 'form', 'form'])
  const [, find, follow] = nodes
  assert.equal(find.label, 'Find')
  assert.deepEqual(find.entries.map((e) => [e.name, e.required]), [['id', true], ['tenant', false]])
  // The person enters an id and presses: getParcel with {"id": "p_1042"}.
  assert.deepEqual(request(parcels, find.me, formInput(parcels, find, { id: 'p_1042', tenant: undefined })), { path: '/sparrow/call/acme.parcels/getParcel', body: '{"id":"p_1042"}' })
  assert.equal(follow.me.name, 'watchParcel')
  // Find draws the fields the view names, in its order, under their titles; the destination is absent.
  const [block] = present(parcels, f, find.me.output, { id: 'p_1', status: 'INTRANSIT', weight_grams: 1250, labels: {} }, find.result)
  assert.deepEqual(block.tree.f.map((x) => x[0]), ['Id', 'Status', 'Weight grams'])
  assert.equal(block.tree.f[1][1].v, 'Intransit')
})

test('a form leaves out what its set fills', () => {
  const node = planOne(form({ method: GET, set: [fill] }))
  assert.deepEqual(node.entries.map((e) => e.name), ['tenant'])
  assert.equal(request(parcels, node.me, formInput(parcels, node, {})).body, '{"id":"p_1042"}')
  assert.equal(request(parcels, node.me, formInput(parcels, node, { tenant: 'acme' })).body, '{"id":"p_1042","tenant":"acme"}')
})

test('a show makes its call at once, and is made again after a call succeeds', () => {
  const shows = plan(parcels, f, [{ show: { call: { method: WATCH, set: [fill] } } }, { show: { call: { method: GET, set: [fill] } } }])
  assert.equal(shows[0].me.outStream, true)
  assert.equal(request(parcels, shows[0].me, shows[0].input).body, '{"id":"p_1042"}')
  assert.deepEqual(shows.filter(reloadable).map((n) => n.me.name), ['getParcel']) // a stream is kept open, not made again
})

test('an action makes its call with only what it sets, and asks first where it has a question', () => {
  const node = planOne({ action: { call: { method: GET, set: [fill] }, label: 'Look up', confirm: 'Look it up?' } })
  assert.deepEqual([node.t, node.label, node.confirm, node.entries], ['action', 'Look up', 'Look it up?', []])
  assert.equal(request(parcels, node.me, formInput(parcels, node, {})).body, '{"id":"p_1042"}')
})

test('a form that opens a view makes the link from the result', () => {
  const node = planOne(form({ method: CREATE }, { then: { view: 'parcel', input: { type: 77, set: [{ to: [0], from: { item: [0] } }] } } }))
  const link = thenLink(parcels, node, { id: 'p_9', status: 'LABELLED', weight_grams: 5, labels: {} })
  assert.deepEqual([link.t, link.view, link.input.type, link.input.value], ['link', 'parcel', 77, { id: 'p_9' }])
  // The view it opens reads the input in its `input` sources.
  const [shown] = plan(parcels, f, [{ show: { call: { method: GET, set: [{ to: [0], from: { input: [0] } }] } } }], { input: link.input })
  assert.deepEqual(shown.input, { id: 'p_9' })
})

test('an element that does not resolve is a note and makes no call', () => {
  const bad = (el, at) => assert.equal(planOne(el, at).t, 'note', JSON.stringify(el))
  bad(form({ method: 9 })) // a method the facet doesn't have
  bad(form({ method: UPLOAD })) // a stream
  bad({ show: { call: { method: WATCH, set: [{ to: [7], from: { value: text('x') } }] } } }) // a part the input doesn't have
  bad(form({ method: GET, set: [{ to: [0], from: { item: [0] } }] })) // no item at hand
  bad(form({ method: GET, set: [{ to: [0], from: { input: [0] } }] })) // a view without input
  bad(form({ method: GET, set: [{ to: [0], from: { value: { int: 5 } } }] })) // a literal that doesn't read
  bad(form({ method: GET, set: [{ to: [0], from: { item: [2] } }] }), { item: { schema: f.methods[GET].output, value: {} } }) // another type
  assert.deepEqual(plan(parcels, f, [{ glow: {} }, text('kept')]).map((n) => n.t), ['text']) // an element of a later version
})

test('a literal reads as the type it sets', () => {
  const sets = (m, to, lit) => planOne({ show: { call: { method: m, set: [{ to, from: { value: lit } }] } } })
  assert.equal(sets(GET, [0], text('p_1')).input.id, 'p_1')
  assert.equal(sets(CREATE, [0, 0], { int: 1250 }).t, 'show')
  assert.equal(sets(CREATE, [0, 0], text('2.5')).t, 'note') // an integer, not a decimal
  assert.equal(sets(CREATE, [0, 0], text('1250')).input.request.weight_grams, 1250)
})

test('values are drawn by their type', () => {
  const parcel = { id: 'p_1', status: 'DELIVERED', weight_grams: 5, labels: { fragile: 'yes' }, destination: { locker: { code: 'LEJ-17' } } }
  const t = draw(parcels, f, f.methods[GET].output, parcel)
  assert.deepEqual(t.f.map((x) => x[0]), ['Id', 'Status', 'Weight grams', 'Destination', 'Labels']) // in tag order
  assert.deepEqual(t.f[3][1], { k: 'variant', title: 'Locker', v: { k: 'fields', f: [['Code', { k: 'text', v: 'LEJ-17' }]] } })
  assert.equal(t.f[4][1].entries[0][1].v, 'yes')
  assert.deepEqual(draw(parcels, f, f.methods[GET].output, { ...parcel, destination: undefined }).f.length, 4) // an absent optional is left out
})

test('a display shows a part, the items, and what to draw with each', () => {
  const m = describe(openapi([16, 'acme.desk', '1.0.0', [[0, 64, 'Row', [[0, 'id', 6, 0, {}], [1, 'note', 6, 1, {}]], 0, {}], [0, 65, 'Rows', [[0, 'rows', [0, 64], 0, {}]], 0, {}]],
    [[0, 'Desk', [[0, 'list', 0, 65, [], 1, {}], [1, 'cancel', 64, 0, [], 0, {}]], {}]], [], null, [], {}]))
  const d = m.facets['acme.desk']
  const view = { show: { call: { method: 0 }, display: { path: [0], fields: [[0]], each: [{ action: { call: { method: 1, set: [{ to: [0], from: { item: [0] } }] }, label: 'Cancel', confirm: 'Cancel this row?' } }] } } }
  const [shown] = plan(m, d, [view])
  const blocks = present(m, d, shown.schema, { rows: [{ id: 'a' }, { id: 'b', note: 'x' }] }, shown.display, shown.at)
  assert.equal(blocks.length, 2)
  assert.deepEqual(blocks[1].tree, { k: 'fields', f: [['Id', { k: 'text', v: 'b' }]] })
  const cancel = blocks[1].each[0]
  assert.deepEqual([cancel.t, cancel.confirm, request(m, cancel.me, formInput(m, cancel, {})).body], ['action', 'Cancel this row?', '{"id":"b"}'])
  const [latest] = plan(m, d, [{ show: { call: { method: 0 }, display: { path: [0, 5] } } }])
  assert.equal(latest.t, 'show') // a path that leads nowhere is drawn as a note
  assert.equal(present(m, d, latest.schema, { rows: [] }, latest.display)[0].each[0].t, 'note')
})

test('an error draws its status, its message and its details by their type', () => {
  const p = { code: 'not_found', detail: 'No parcel has the id p_0000.', status: 404, details: { type: 75, value: { id: 'p_0000' } } }
  assert.equal(problemText(f, p), 'Not found: No parcel has the id p_0000. (Parcel not found: {"id":"p_0000"})')
  assert.equal(problemText(f, { code: 'unavailable', detail: 'sensor offline' }), 'Unavailable: sensor offline')
})

test('a facet opens its views where it, its provider or the hub serves them', () => {
  const open = (own) => ({ own, methods: { 0: { name: 'open', id: 0 } } })
  const m = { facets: { 'sparrow.views': open(true), 'acme.agent': open(true), 'acme.plain': { methods: {} },
    'office/acme.docs': { provider: 'acme.docs.views', methods: {} }, 'office/acme.docs.views': open(true), 'acme.lost': { provider: 'acme.none', methods: {} } } }
  assert.deepEqual([viewsRoute(m, 'acme.agent').own, viewsRoute(m, 'acme.agent').facet], [true, undefined])
  assert.deepEqual([viewsRoute(m, 'acme.plain').facet, viewsRoute(m, 'acme.plain').own], ['acme.plain', undefined])
  const provided = viewsRoute(m, 'office/acme.docs')
  assert.deepEqual([provided.facet, provided.own, provided.fallback.facet], ['acme.docs', true, 'office/acme.docs'])
  assert.equal(viewsRoute(m, 'acme.lost').facet, 'acme.lost') // a provider the schema doesn't list
  // The input goes to a facet's own views alone.
  const input = { type: 77, value: { id: 'p_1' } }
  assert.deepEqual(openBody(viewsRoute(m, 'acme.agent'), 'parcel', input), { facet: undefined, view: 'parcel', input: { type: 77, value: { id: 'p_1' } } })
  assert.deepEqual(openBody(viewsRoute(m, 'acme.plain'), '', input), { facet: 'acme.plain', view: '' })
})
