// The shell's logic as messages: a description of a facet and a view go in,
// what is drawn and the calls it makes come out (sparrow.views.rendering).
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { callName, check, checkForm, describe, draw, effectOf, explorer, follow, formInput, groups, hashOf, keyed, methodNamed, openBody, passes, plan, present, problem, reloadable, renewing, reopening, request, routeOf, rolesOf, shape, thenLink, valueTitle, viewsRoute, words } from '../view.js'
import { openapi } from './facet.mjs'

const json = (path) => JSON.parse(readFileSync(new URL(path, import.meta.url), 'utf8'))
const vectors = json('../../../../../test-vectors/views.json').vectors

// The parcels example as its spec wrote it for the hub: its OpenAPI document and its authored view.
const parcels = describe(json('./parcels.openapi.json'))
const track = json('./parcels.track.json')
const f = parcels.facets['acme.parcels']
const GET = 0, CREATE = 1, WATCH = 2, UPLOAD = 3 // MethodIds
const ELEMENTS = ['text', 'show', 'form', 'action', 'link', 'section', 'collection', 'record', 'content', 'metric', 'notice', 'tabs']
const known = (el) => ELEMENTS.includes(Object.keys(el)[0])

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
    const m = describe(openapi(v.facet, v.thing_views))
    const fc = m.facets[v.facet[1]]
    // A thing's view takes its key: here one of its type.
    const type = v.view_json.input
    const input = type === undefined ? {} : { input: { type, schema: fc.types[type].schema, value: { string: 'k', integer: 1 }[shape(m, fc.types[type].schema).type] } }
    // An element of a variant this renderer doesn't know is skipped, so it isn't counted.
    const count = (els) => els.reduce((n, el) => n + (known(el) ? 1 + (el.section ? count(el.section.body) : 0) : 0), 0)
    const nodes = plan(m, fc, v.view_json.body, input)
    const flat = (ns) => ns.flatMap((n) => [n, ...(n.body ? flat(n.body) : [])])
    assert.equal(flat(nodes).length, count(v.view_json.body))
    assert.deepEqual(flat(nodes).filter((n) => n.t === 'note'), [])
    for (const n of flat(nodes).filter((x) => x.me)) assert.equal(typeof request(m, n.me, undefined).path, 'string')
  })
}

// What the hub writes into its document of a facet (sparrow.bridges.http.openapi) is what the vectors give: a field's role by its annotation or its name, a method's effect.
test('the document gives each field the role of the vector, and the renderer reads it back', () => {
  const types = { string: 6, uint: 3, timestamp: 8, bool: 1, tags: [0, 6] }
  for (const e of vectors.find((v) => v.type === 'role_table').entries) {
    const fields = e.fields.map((x, i) => [i, x.name, types[x.type], 0, x.annotation ? { 'sparrow.role': x.annotation } : {}])
    const m = describe(openapi([16, 'acme.t', '1.0.0', [[0, 64, 'Thing', fields, 0, {}]], [], [], null, [], {}]))
    const by = rolesOf(m, m.facets['acme.t'].types[64].schema)
    const got = e.fields.map((_, i) => Object.entries(by).find(([, paths]) => paths.some(([tag]) => tag === i))?.[0] ?? null)
    assert.deepEqual(got, e.roles, e.note)
  }
})

test('the document gives each method the effect of the vector, which the renderer also finds by the name', () => {
  const text = (hex) => (hex && /^6[0-7]/.test(hex) ? Buffer.from(hex.slice(2), 'hex').toString() : undefined) // a CBOR text of up to 23 bytes
  for (const e of vectors.find((v) => v.type === 'effect_table').entries) {
    const ann = text(e.annotation_cbor)
    const f = [16, 'acme.t', '1.0.0', [], [[0, 'Svc', [[0, e.name, 0, 0, [], 0, ann ? { 'sparrow.effect': ann } : {}]], {}]], [], null, [], {}]
    assert.equal(describe(openapi(f)).facets['acme.t'].methods[0].effect, e.effect, e.name)
    if (e.annotation_cbor === null) assert.equal(effectOf(e.name), e.effect, e.name)
  }
})

test('code names a method as Service.method, or by a name no other service has (method_names)', () => {
  const m = describe(openapi([0, 'acme.ports', '1.0.0', [], [
    [0, 'Ports', [[0, 'connect', 0, 0, [], 0, {}], [1, 'list', 0, 0, [], 0, {}]], {}],
    [1, 'Files', [[2, 'list', 0, 0, [], 0, {}]], {}],
  ], []]))
  const p = m.facets['acme.ports']
  const named = (name) => { const r = methodNamed(p, name); return r.me ? r.me.id : [r.code, r.detail] }
  assert.deepEqual([named('connect'), named('Ports.connect'), named('Files.list'), named('Ports.list')], [0, 0, 2, 1])
  assert.deepEqual(named('list'), ['invalid_argument', 'method name "list" is ambiguous in facet acme.ports: Ports.list, Files.list'])
  assert.deepEqual(named('nope'), ['not_found', 'acme.ports has no method nope'])
  assert.equal(callName(p.methods[2]), 'Files.list')
})

test('the parcels example: an authored view, each form a call on the facet', () => {
  const nodes = plan(parcels, f, track.body)
  assert.deepEqual(nodes.map((n) => n.t), ['text', 'form', 'form'])
  const [, find, follow] = nodes
  assert.equal(find.label, 'Find')
  assert.deepEqual(find.entries.map((e) => [e.name, e.required]), [['id', true], ['tenant', false]])
  // The person enters an id and presses: getParcel with {"id": "p_1042"}.
  assert.deepEqual(request(parcels, find.me, formInput(parcels, find, { id: 'p_1042', tenant: undefined })), { path: '/sparrow/call/acme.parcels/getParcel', body: '{"id":"p_1042"}', type: 'application/json' })
  assert.equal(follow.me.name, 'watchParcel')
  // Find draws the fields the view names, in its order, under their titles; the destination is absent.
  const [block] = present(parcels, f, find.me.output, { id: 'p_1', status: 'INTRANSIT', weight_grams: 1250, labels: {} }, find.result).blocks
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

// The facet `acme.desk`: a list of rows, and the cancelling of one.
const desk = () => {
  const m = describe(openapi([16, 'acme.desk', '1.0.0', [[0, 64, 'Row', [[0, 'id', 6, 0, {}], [1, 'note', 6, 1, {}]], 0, {}], [0, 65, 'Rows', [[0, 'rows', [0, 64], 0, {}]], 0, {}]],
    [[0, 'Desk', [[0, 'list', 0, 65, [], 1, {}], [1, 'cancel', 64, 0, [], 0, {}]], {}]], [], null, [], {}]))
  return [m, m.facets['acme.desk']]
}
const cancelEach = [{ action: { call: { method: 1, set: [{ to: [0], from: { item: [0] } }] }, label: 'Cancel', confirm: 'Cancel this row?' } }]

test('a display shows a part, the items, and what to draw with each', () => {
  const [m, d] = desk()
  const [shown] = plan(m, d, [{ show: { call: { method: 0 }, display: { path: [0], fields: [[0]], each: cancelEach } } }])
  const { head, blocks } = present(m, d, shown.schema, { rows: [{ id: 'a' }, { id: 'b', note: 'x' }] }, shown.display, shown.at)
  assert.deepEqual(head, ['Id']) // the columns the display names
  assert.deepEqual(blocks[1].cells, [{ k: 'text', v: 'b' }])
  const cancel = blocks[1].each[0]
  assert.deepEqual([cancel.t, cancel.confirm, request(m, cancel.me, formInput(m, cancel, {})).body], ['action', 'Cancel this row?', '{"id":"b"}'])
  const [latest] = plan(m, d, [{ show: { call: { method: 0 }, display: { path: [0, 5] } } }])
  assert.equal(latest.t, 'show') // a path that leads nowhere is drawn as a note
  assert.equal(present(m, d, latest.schema, { rows: [] }, latest.display).blocks[0].each[0].t, 'note')
})

test('a list of structs is a table of every field under its title, an absent one an empty cell', () => {
  const [m, d] = desk()
  const rows = [{ id: 'a' }, { id: 'b', note: 'x' }]
  const t = draw(m, d, d.methods[0].output, { rows }).f[0][1]
  assert.deepEqual(t, { k: 'table', head: ['Id', 'Note'], rows: [[{ k: 'text', v: 'a' }, { k: 'none' }], [{ k: 'text', v: 'b' }, { k: 'text', v: 'x' }]] })
  const p = present(m, d, d.methods[0].output, { rows }, { path: [0] })
  assert.deepEqual([p.head, p.blocks.map((b) => b.cells.length)], [['Id', 'Note'], [2, 2]])
  assert.equal(present(m, d, d.methods[0].output, { rows }, { path: [0], fields: [[1], [0]] }).head.join(), 'Note,Id') // in the display's order
  // A struct that isn't in a list is drawn as its fields.
  assert.equal(present(m, d, d.methods[1].input, { id: 'a' }).head, undefined)
})

test('a display with nothing to show says what is missing', () => {
  const [m, d] = desk()
  const none = present(m, d, d.methods[0].output, { rows: [] }, { path: [0] })
  assert.deepEqual([none.blocks.length, none.list], [0, true]) // a list with no items
  const absent = present(m, d, d.methods[1].input, { id: 'a' }, { path: [1] }) // a note that isn't there
  assert.deepEqual([absent.blocks.length, absent.list], [0, false])
})

// The facet `acme.things`: a watch answers the things there are, then a marker that all were sent, then each change; forget drops a thing.
const things = () => {
  const m = describe(openapi([16, 'acme.things', '1.0.0', [
    [0, 64, 'Thing', [[0, 'id', 6, 0, {}], [1, 'name', 6, 0, {}], [2, 'state', 6, 0, {}]], 0, {}],
    [2, 65, 'Event', [[0, 'changed', 64, 0, {}], [1, 'removed', 6, 0, {}], [2, 'synced', 0, 0, {}]], {}],
    [0, 66, 'Forget', [[0, 'id', 6, 0, {}]], 0, {}],
  ], [[0, 'Things', [[0, 'watch', 0, [3, 65], [], 0x11, {}], [1, 'forget', 66, 0, [], 0, {}]], {}]], [], null, [], {}]))
  return [m, m.facets['acme.things']]
}
const changed = (id, name, state) => ({ changed: { id, name, state } })
const events = [changed('t1', 'Lamp', 'on'), changed('t2', 'Desk', 'on'), { synced: null }, changed('t1', 'Lamp', 'off'), { removed: 't2' }, { removed: 't9' }]
const forget = (id) => ({ action: { call: { method: 1, set: [{ to: [0], from: { item: id } }] }, label: 'Forget' } })

// What the page's nodes do for a stream: a box of nodes, each of which can be replaced or removed.
class Node {
  constructor(item) {
    this.kids = []
    this.item = item
  }
  append(...ns) { ns.forEach((n) => { n.parent = this; this.kids.push(n) }) }
  replaceChildren() { this.kids.forEach((n) => { n.parent = undefined }); this.kids = [] }
  replaceWith(n) { n.parent = this.parent; this.parent.kids[this.parent.kids.indexOf(this)] = n }
  remove() { this.parent?.kids.splice(this.parent.kids.indexOf(this), 1); this.parent = undefined }
}
async function* from(xs) { yield* xs }

// The items a display of method 0 draws of a stream, in order, each as the items it was drawn from.
async function drawn(m, t, display, items, none) {
  const [n] = plan(m, t, [{ show: { call: { method: 0 }, display } }])
  assert.equal(n.t, 'show')
  const box = new Node()
  await follow(box, Array.isArray(items) ? from(items) : items, n.display, (x) => keyed(m, n.schema, x, n.display), () => new Node(), (into, x) => into.append(new Node(x)), none)
  return box.kids.map((k) => (k.kids.length ? k.kids[0].item : k.item))
}

test('a watch with a key draws an entry for each thing: a change replaces it, a removal drops it, the marker draws nothing', async () => {
  const [m, t] = things()
  const whole = { key: [0, 0], remove: [1], fields: [[0, 1], [0, 2]], each: [forget([0, 0])] } // the item is the event
  const viaPath = { key: [0, 0], remove: [1], path: [0], fields: [[1], [2]], each: [forget([0])] } // the item is the thing a change holds
  for (const display of [whole, viaPath]) {
    const [shown] = plan(m, t, [{ show: { call: { method: 0 }, display } }])
    assert.deepEqual(events.map((x) => keyed(m, shown.schema, x, shown.display)),
      [{ key: '"t1"' }, { key: '"t2"' }, undefined, { key: '"t1"' }, { remove: '"t2"' }, { remove: '"t9"' }])
    // What a change draws is its own: the later change of t1 has the state it ended in, and its button forgets t1.
    const [block] = present(m, t, shown.schema, events[3], shown.display, shown.at).blocks
    assert.deepEqual(block.tree.f, [['Name', { k: 'text', v: 'Lamp' }], ['State', { k: 'text', v: 'off' }]])
    assert.equal(request(m, block.each[0].me, formInput(m, block.each[0], {})).body, '{"id":"t1"}')
    // The page keeps t1 with its last change, and t2 is gone; every thing there is stays.
    assert.deepEqual(await drawn(m, t, display, events.slice(0, 5)), [events[3]])
    assert.deepEqual(await drawn(m, t, display, events.slice(0, 2)), events.slice(0, 2))
  }
})

test('a watch with a key that holds no entry says so from the first item on, until an entry comes', async () => {
  const [m, t] = things()
  const none = () => new Node('nothing')
  const nothing = (kept) => kept.length === 1 && kept[0] === 'nothing'
  for (const display of [{ key: [0, 0], remove: [1] }, { key: [0, 0], remove: [1], latest: true }]) {
    assert.deepEqual(await drawn(m, t, display, [], none), []) // no item yet: it is not known that there is nothing
    assert.ok(nothing(await drawn(m, t, display, [events[2]], none))) // the marker alone: the things there are, none
    assert.ok(nothing(await drawn(m, t, display, [events[0], { removed: 't1' }], none))) // the only entry was removed
    assert.deepEqual(await drawn(m, t, display, [events[2], events[0]], none), [events[0]]) // an entry takes the note's place
    assert.ok(nothing(await drawn(m, t, display, [events[2], events[0], { removed: 't1' }], none))) // and it returns
  }
  assert.deepEqual(await drawn(m, t, {}, [events[2]], none), [events[2]]) // a stream without a key leaves it to the item
})

test('a stream without a key draws every item, and with latest only the latest', async () => {
  const [m, t] = things()
  assert.deepEqual(await drawn(m, t, {}, events), events)
  assert.deepEqual(await drawn(m, t, { latest: true }, events), [events.at(-1)])
})

test('a stream that opens again draws what it says anew where its display has no key, so no item shows twice, and entry by entry where it has one', async () => {
  const [m, t] = things()
  // Two items, the connection drops, and the new stream says the same two again.
  const dropped = () => {
    let opens = 0
    return reopening(async () => (async function* () { yield* events.slice(0, 2); if (++opens === 1) throw problemOf('unavailable', 503) })(), { waits: [0] })
  }
  assert.deepEqual(await drawn(m, t, {}, dropped()), events.slice(0, 2))
  assert.deepEqual(await drawn(m, t, { key: [0, 0], remove: [1] }, dropped()), events.slice(0, 2))
})

for (const v of vectors.filter((x) => x.type === 'keyed_stream')) {
  test(`the watch ${v.name} keeps the entries the vector gives after each item`, async () => {
    const m = describe(openapi(v.facet))
    const fc = m.facets[v.facet[1]]
    for (let i = 0; i < v.items.length; i++) {
      const kept = await drawn(m, fc, v.display_json, v.items.slice(0, i + 1))
      assert.deepEqual(kept.map((x) => v.items.indexOf(x)), v.entries[i].map(([, n]) => n), `after item ${i}`)
    }
  })
}

test('a key and a remove that cannot work are a note, and a value that is no stream ignores them', () => {
  const [m, t] = things()
  const one = (el) => plan(m, t, [el])[0].t
  const show = (display, method = 0) => ({ show: { call: { method }, display } })
  assert.equal(one(show({ key: [0, 0], remove: [1] })), 'show')
  assert.equal(one(show({ remove: [1] })), 'note') // nothing to say which entry
  assert.equal(one(show({ key: [0, 7] })), 'note') // leads nowhere
  assert.equal(one(show({ key: [0, 0], remove: [0] })), 'note') // a thing and a string are no key of one kind
  assert.equal(one({ form: { call: { method: 0 }, result: { key: [0, 0], remove: [7] } } }), 'note') // a form's result too
  assert.equal(one(show({ key: [7] }, 1)), 'show') // forget answers no stream
})

test('an error draws its status, its message and its details by their type', () => {
  const p = { code: 'not_found', detail: 'No parcel has the id p_0000.', status: 404, details: { type: 75, value: { id: 'p_0000' } } }
  const e = problem(parcels, f, p)
  assert.deepEqual([e.title, e.status, e.code, e.detail], ['Not found', 404, 'not_found', 'No parcel has the id p_0000.'])
  assert.deepEqual([e.details.title, e.details.tree], ['Parcel not found', { k: 'fields', f: [['Id', { k: 'text', v: 'p_0000' }]] }])
  const plain = problem(parcels, f, { code: 'unavailable', detail: 'sensor offline' })
  assert.deepEqual([plain.title, plain.detail, plain.details], ['Unavailable', 'sensor offline', undefined])
  assert.equal(problem(parcels, undefined, { code: 'error' }).detail, '') // a facet that has gone
})

// A facet as a document gives it, with the descriptions and constraints a bridge writes.
const forms = {
  info: { title: 'Hub' }, components: { schemas: {
    'acme.forms.Item': { type: 'object', required: ['name', 'qty'], additionalProperties: false, 'x-sparrow-type': 64, 'x-sparrow-tags': { name: 0, qty: 1, mail: 2, tags: 3 },
      properties: { name: { type: 'string', title: 'Item name', minLength: 2, pattern: '[a-z]+' }, qty: { type: 'integer', minimum: 1, maximum: 9 }, mail: { type: 'string', format: 'email' }, tags: { type: 'array', items: { type: 'string', maxLength: 3 }, maxItems: 2 } } },
    'acme.forms.Order': { type: 'object', required: ['items'], additionalProperties: false, 'x-sparrow-type': 65, 'x-sparrow-tags': { items: 0, pay: 1 },
      properties: { items: { type: 'array', items: { $ref: '#/components/schemas/acme.forms.Item' }, minItems: 1 }, pay: { oneOf: [{ type: 'object', properties: { card: { type: 'string', minLength: 4 } }, required: ['card'] }, { type: 'object', properties: { cash: { type: 'null' } }, required: ['cash'] }], 'x-sparrow-tags': { card: 0, cash: 1 } } } },
  } },
  tags: [{ name: 'acme.forms', description: 'Orders of items.', 'x-sparrow-version': '2.1.0', 'x-sparrow-title': 'Order forms', 'x-sparrow-icon': 'package', 'x-sparrow-views': ['audit', 'track'] }],
  paths: { '/sparrow/call/acme.forms/order': { post: { operationId: 'acme.forms/order', tags: ['acme.forms'], summary: 'Order', description: 'Places an order.', 'x-sparrow-method': 0, 'x-sparrow-idempotent': true,
    requestBody: { content: { 'application/json': { schema: { $ref: '#/components/schemas/acme.forms.Order' } } } }, responses: { 200: {} } } } },
}

test('the document gives a facet its description, its methods theirs and the hub its title', () => {
  const m = describe(forms)
  assert.deepEqual([m.title, m.facets['acme.forms'].description, m.facets['acme.forms'].methods[0].description], ['Hub', 'Orders of items.', 'Places an order.'])
})

test('the document gives a facet its version, title, icon and views, and a method whether it is idempotent', () => {
  const m = describe(forms)
  const { version, title, icon, views, methods } = m.facets['acme.forms']
  assert.deepEqual([version, title, icon, views, methods[0].idempotent], ['2.1.0', 'Order forms', 'package', ['audit', 'track'], true])
  const plain = describe({ tags: [{ name: 'acme.plain' }], paths: {}, components: {} }).facets['acme.plain']
  assert.deepEqual([plain.title, plain.icon, plain.views, plain.own], ['acme.plain', undefined, undefined, false]) // a facet that describes nothing is its name
})

test('an enum value is drawn under its title, or else its name in words', () => {
  const m = describe({ tags: [{ name: 'acme.state' }], paths: {}, components: { schemas: { 'acme.state.State': { type: 'string', enum: ['packed', 'on_the_way'], 'x-sparrow-type': 64, 'x-sparrow-titles': { on_the_way: 'On its way' } } } } })
  const s = { $ref: '#/components/schemas/acme.state.State' }
  assert.deepEqual(['on_the_way', 'packed'].map((v) => draw(m, m.facets['acme.state'], s, v).v), ['On its way', 'Packed'])
  assert.deepEqual(['on_the_way', 'packed'].map((v) => valueTitle(m.schemas['acme.state.State'], v)), ['On its way', 'Packed'])
})

test('a value is checked against its constraints, and each failure says where', () => {
  const m = describe(forms)
  const order = m.facets['acme.forms'].methods[0]
  const msgs = (v) => check(m, order.input, v).map((x) => [...x.at, x.msg].join(' '))
  assert.deepEqual(msgs({ items: [{ name: 'ab', qty: 1 }], pay: { cash: null } }), [])
  assert.deepEqual(msgs({}), ['Items is required']) // an optional union is left unset
  assert.deepEqual(msgs({ items: [] }), ['Items must have at least 1 items'])
  assert.deepEqual(msgs({ items: [{ name: 'A', qty: 0, mail: 'x', tags: ['abcd', 'b', 'c'] }] }), [
    'Items #1 Item name must have at least 2 characters',
    'Items #1 Item name must match [a-z]+',
    'Items #1 Qty must be at least 1',
    'Items #1 Mail must be an e-mail address',
    'Items #1 Tags must have at most 2 items',
    'Items #1 Tags #1 must have at most 3 characters',
  ])
  assert.deepEqual(msgs({ items: [{ name: 'ab' }] }), ['Items #1 Qty is required'])
  assert.deepEqual(msgs({ items: [{ name: 'ab', qty: 2.5 }] }), ['Items #1 Qty must be a whole number'])
  assert.deepEqual(msgs({ items: [{ name: 'ab', qty: 10 }], pay: { card: 'x' } }), ['Items #1 Qty must be at most 9', 'Pay Card must have at least 4 characters'])
})

test('a form checks what was entered, by entry', () => {
  const m = describe(forms)
  const node = plan(m, m.facets['acme.forms'], [{ form: { call: { method: 0 } } }])[0]
  assert.deepEqual(node.entries.map((e) => [e.name, e.required]), [['items', true], ['pay', false]])
  assert.deepEqual(checkForm(m, node, { items: [{ name: 'ab', qty: 1 }], pay: undefined }), [])
  assert.deepEqual(checkForm(m, node, { items: undefined }).map((x) => [x.at, x.msg]), [[['Items'], 'is required']])
})

test('facets are listed in groups by their dotted prefix, as a filter leaves them, and the hub\'s views facet is not one to open', () => {
  const facet = (name, description, title = name) => [name, { name, description, title }]
  const m = { facets: Object.fromEntries([facet('sparrow.views'), facet('acme.parcels', 'Tracks parcels.'), facet('echo'), facet('office/acme.docs'), facet('acme.desk', undefined, 'Front desk'), facet('sparrow.hub.admin')]) }
  assert.deepEqual(groups(m).map((g) => [g.prefix, g.names]), [
    ['', ['echo']], ['acme', ['acme.desk', 'acme.parcels']], ['office/acme', ['office/acme.docs']], ['sparrow.hub', ['sparrow.hub.admin']],
  ])
  assert.deepEqual(groups(m, ' DESK ').map((g) => g.names), [['acme.desk']]) // by name, in any case
  assert.deepEqual(groups(m, 'front').map((g) => g.names), [['acme.desk']]) // by title
  assert.deepEqual(groups(m, 'tracks').map((g) => g.names), [['acme.parcels']]) // or by description
  assert.deepEqual(groups(m, 'nothing like it'), [])
})

test('facets of one interface are listed together, each by its title, where two or more are listed', () => {
  const facet = (name, iface, title = name) => [name, { name, title, iface }]
  const m = { facets: Object.fromEntries([
    facet('n1/acme.machine', 'acme.machine', 'north-1'), facet('n2/acme.machine', 'acme.machine', 'east-2'), facet('acme.jobs', 'acme.jobs'),
    facet('acme.views', 'sparrow.views'), facet('other.views', 'sparrow.views'),
  ]) }
  assert.deepEqual(groups(m).map((g) => [g.iface ?? g.prefix, g.names]), [
    ['acme', ['acme.jobs', 'acme.views']], ['acme.machine', ['n2/acme.machine', 'n1/acme.machine']], ['other', ['other.views']],
  ]) // by title within; one of a kind, or of Sparrow's own, by prefix
  assert.equal(groups(m)[1].iface, 'acme.machine')
  assert.deepEqual(groups(m, 'east').map((g) => g.names), [['n2/acme.machine']])
  // The group is named by the title its facets share, with how many it holds; else by the interface's name.
  assert.deepEqual([groups(m)[1].title, groups(m, 'east')[0].count], ['acme.machine', 2])
  const hosts = (...titles) => ({ facets: Object.fromEntries(titles.map((t, i) => facet(`n${i}/acme.host`, 'acme.host', t))) })
  assert.deepEqual(groups(hosts('Host', 'Host', undefined)).map((g) => [g.title, g.count]), [['Host', 3]])
  assert.deepEqual(groups(hosts(undefined, undefined)).map((g) => g.title), ['acme.host'])
})

test('the address names the facet, the view and its input, and reads back as it was written', () => {
  const route = { facet: 'office/acme.docs', view: 'doc-1', input: { type: 77, value: { id: 'p 1&2' } }, api: false }
  assert.deepEqual(routeOf(hashOf(route)), route)
  assert.deepEqual(routeOf(hashOf({ facet: 'acme.parcels', api: true })), { facet: 'acme.parcels', view: '', api: true })
  assert.equal(hashOf({}), '#')
  // What an address can't say is no route: the token is read elsewhere, and an input that doesn't read is none.
  assert.deepEqual(routeOf('#token=abc'), { facet: '', view: '', api: false })
  assert.equal(routeOf('#facet=a&input=%7Bnot').input, undefined)
  assert.equal(routeOf('#facet=a&input=%7B%22type%22%3A%22x%22%7D').input, undefined)
})

test('the explorer is a view of every method, which the renderer draws as any other', () => {
  const view = explorer(parcels, f)
  assert.deepEqual(view.body.map((g) => g.section.title), ['Get parcel', 'Create label', 'Watch parcel', 'Upload scans']) // in MethodId order
  const nodes = plan(parcels, f, view.body)
  assert.deepEqual(nodes.map((n) => n.body.map((x) => x.t)), [['form'], ['form'], ['form'], ['note']]) // a stream can't be a form, and says so
  assert.equal(nodes[2].body[0].me.name, 'watchParcel')
  const [m, d] = desk()
  const withDoc = { ...d, methods: { 0: { ...d.methods[0], description: 'Lists the rows.' } } }
  assert.deepEqual(explorer(m, withDoc).body[0].section.body.map((x) => Object.keys(x)[0]), ['text', 'show']) // the description first
})

// What the document can't tell, an optional field from a required one that may be null, is a form where the derived view has a show.
test('the explorer gives each method the element a derived view gives it', () => {
  const nodes = (els) => els.flatMap((e) => (e.section ? nodes(e.section.body) : [e]))
  for (const v of vectors.filter((x) => x.type === 'derived_view' && x.name !== 'views/derived/idempotent-required-nullable')) {
    const m = describe(openapi(v.facet, v.thing_views))
    const fc = m.facets[v.facet[1]]
    const mine = Object.fromEntries(explorer(m, fc).body.map((g) => [g.section.body.at(-1)[Object.keys(g.section.body.at(-1))[0]].call.method, g.section.body.at(-1)]))
    for (const e of nodes(v.view_json.body).filter((x) => x.show || x.form || x.action)) {
      const want = e.show ?? e.form ?? e.action
      const { then: _, ...plain } = want // a form that opens a thing by its key opens it; the explorer's shows the result
      assert.deepEqual(mine[want.call.method], { [Object.keys(e)[0]]: plain }, v.name)
    }
  }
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

// -- Streams that open again (sparrow.views.rendering.calls.reopen).

const problemOf = (code, status) => Object.assign(new Error(code), { problem: { code, status } })
const waits = [0, 0, 0]

/** A stream made of `runs`: each open gives the items of the next, ending in its error where it has one. */
function stream(...runs) {
  let opened = 0
  const open = async () => {
    const run = runs[Math.min(opened++, runs.length - 1)]
    if (run.refuse) throw run.refuse
    return (async function* () {
      yield* run.items ?? []
      if (run.error) throw run.error
    })()
  }
  return { open, opened: () => opened }
}
const read = async (it) => {
  const got = []
  for await (const x of it) got.push(x)
  return got
}

test('a failure passes where the hub goes away or is unavailable, a gateway answers for it, or the connection drops', () => {
  for (const e of [problemOf('going_away', 503), problemOf('unavailable', 503), problemOf('error', 502), problemOf('error', 504), new TypeError('terminated')]) assert.equal(passes(e), true, e.message)
  for (const e of [problemOf('permission_denied', 403), problemOf('unauthenticated', 401), problemOf('error', 500), new SyntaxError('bad line'), new Error('nope'), undefined]) assert.equal(passes(e), false, String(e?.message))
})

test('a stream the hub ends as going_away opens again, and its reader sees the items of both and no end between them', async () => {
  const s = stream({ items: [1, 2], error: problemOf('going_away', 503) }, { items: [3] })
  assert.deepEqual(await read(reopening(s.open, { waits })), [1, 2, 3])
  assert.equal(s.opened(), 2)
})

test('a stream opens again whether it fails to open or fails while open, and a dropped connection is one failure', async () => {
  const s = stream({ refuse: problemOf('unavailable', 503) }, { items: ['a'], error: new TypeError('terminated') }, { items: ['b'] })
  assert.deepEqual(await read(reopening(s.open, { waits })), ['a', 'b'])
  assert.equal(s.opened(), 3)
})

test('a stream that keeps failing is given up after the last wait, with the failure; each item starts the waits over', async () => {
  const down = problemOf('unavailable', 503)
  const s = stream({ refuse: down })
  await assert.rejects(read(reopening(s.open, { waits })), (e) => e === down)
  assert.equal(s.opened(), waits.length + 1, 'one try, and one after each wait')
  // One failure between two items, however long the stream has run, never uses the waits up.
  const flaky = stream(...Array.from({ length: 10 }, (_, i) => ({ items: [i], error: problemOf('going_away', 503) })), { items: ['end'] })
  assert.deepEqual(await read(reopening(flaky.open, { waits })), [0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 'end'])
})

test('a failure that does not pass goes to the reader at once, and so does a stream that ends without one', async () => {
  const denied = problemOf('permission_denied', 403)
  const s = stream({ items: [1], error: denied }, { items: [2] })
  const got = []
  await assert.rejects(async () => { for await (const x of reopening(s.open, { waits })) got.push(x) }, (e) => e === denied)
  assert.deepEqual([got, s.opened()], [[1], 1])
  const whole = stream({ items: [1, 2] }, { items: [3] })
  assert.deepEqual(await read(reopening(whole.open, { waits })), [1, 2], 'a view the hub ends is ended')
  assert.equal(whole.opened(), 1)
})

test('an answer to a failure, such as a renewed token, opens the stream at once, once between two items', async () => {
  const stale = problemOf('unauthenticated', 401)
  const asked = []
  const again = async (e) => (asked.push(e), true)
  const s = stream({ items: [1], error: stale }, { items: [2], error: stale }, { error: stale })
  await assert.rejects(read(reopening(s.open, { waits, again })), (e) => e === stale)
  assert.equal(asked.length, 2, 'one for each failure after an item, none for the one that follows a refused one')
  assert.equal(s.opened(), 3)
})

test('a stream the hub ends as unauthenticated opens again with a renewed token, and only where it was opened with one that renewal can replace', async () => {
  const stale = problemOf('unauthenticated', 401)
  // Each open takes the token held then; a renewal answers for the token it was asked about, as a shell does.
  const held = { token: 'token-1' }
  const opened = []
  const open = async () => {
    opened.push(held.token)
    return (async function* () {
      yield `item-of-${held.token}`
      if (held.token === 'token-1') throw stale
    })()
  }
  let used
  const renewed = []
  const renew = async (was) => (renewed.push(was), (held.token = 'token-2'), true)
  const items = reopening(async () => ((used = held.token), open()), { waits, again: renewing(() => used, renew) })
  assert.deepEqual(await read(items), ['item-of-token-1', 'item-of-token-2'])
  assert.deepEqual([renewed, opened], [['token-1'], ['token-1', 'token-2']], 'asked once, for the token that opened it')

  // A renewal that fails, a stream opened with no token, and a failure of another kind go to the reader, with no renewal for the last two.
  const refused = renewing(() => 'token-1', async () => false)
  assert.equal(await refused(stale), false)
  const never = async () => assert.fail('asked to renew')
  assert.equal(await renewing(() => undefined, never)(stale), false)
  assert.equal(await renewing(() => 'token-1', never)(problemOf('permission_denied', 403)), false)
  assert.equal(await renewing(() => 'token-1', async () => true)(problemOf('error', 401)), true, 'a 401 is as unauthenticated as its code')
})

test('ending the stream ends the waits and the failure goes to the reader', async () => {
  const down = problemOf('unavailable', 503)
  const ac = new AbortController()
  const s = stream({ refuse: down })
  const got = read(reopening(s.open, { signal: ac.signal, waits: [60_000] }))
  await new Promise((r) => setImmediate(r))
  ac.abort()
  await assert.rejects(got, (e) => e === down)
  assert.equal(s.opened(), 1)
})
