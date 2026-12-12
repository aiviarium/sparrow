// Navigation as messages: the nodes the hub merges go in; the tree of places, what choosing one opens, the location
// text and what the palette finds come out (sparrow.views.navigation).
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { describe, entriesOf, formInput, request } from '../view.js'
import {
  areas, badgeCall, badgeOf, children, directPage, formatLocation, grouped, index, isThingLink, isWorkspace, kindOfNode, opens, parseLocation, place, plainTitle, rank, scope, section, sectionActions, sectionCommands, sectionEntry, siblingPlaces, titleOf, viewKey, walk,
} from '../nav.js'
import { openapi } from './facet.mjs'

const vectors = JSON.parse(readFileSync(new URL('../../../../../test-vectors/views.json', import.meta.url), 'utf8')).vectors
const notesCase = vectors.find((v) => v.type === 'navigation')
const merge = (...docs) => ({ openapi: '3.1.0', tags: docs.flatMap((d) => d.tags), paths: Object.assign({}, ...docs.map((d) => d.paths)), components: { schemas: Object.assign({}, ...docs.map((d) => d.components.schemas)) } })

// The merged navigation of the canonical acme.notes, as the hub gives it: the facet's main page, an area, and its notes under it.
const nm = describe(openapi(notesCase.facets[0], ['note']))
const nnav = index(notesCase.navigation_json.nodes)

test('a containment loop across facets and its descendants stay out of the tree and palette', () => {
  const nav = index([
    { facet: 'a', id: 'one', in: { facet: 'b', node: 'two' } },
    { facet: 'b', id: 'two', in: { facet: 'a', node: 'one' } },
    { facet: 'a', id: 'child', in: { node: 'one' } },
    { facet: 'a', id: 'self', in: { node: 'self' } },
    { facet: 'a', id: 'ok', in: { node: 'missing' } },
  ])
  assert.deepEqual(nav.all.map((x) => x.id), ['ok'])
  assert.deepEqual(nav.roots, nav.all)
})

test('the notes navigation is an area with a collection of notes under it, titled as the hub titles them', () => {
  assert.deepEqual(nnav.roots.map((n) => n.key), ['acme.notes:main'])
  assert.deepEqual(children(nm, nnav, nnav.roots[0]).map((n) => [n.id, titleOf(nm, n)]), [['list-notes', 'Notes']])
  assert.equal(kindOfNode(nm, nnav.byKey.get('acme.notes:list-notes')), 'note') // the thing view name of the struct its things are
  assert.equal(plainTitle({ title: 'List notes' }), 'Notes')
  assert.equal(plainTitle({ title: 'Archive note' }), 'Archive note') // only a first word of effect read is dropped
  assert.equal(plainTitle({ title: 'List' }), 'List')
})

test('choosing the area opens its main view, the collection node a list of its things, and a thing the view its collection opens with the thing', () => {
  const [main, list] = [nnav.byKey.get('acme.notes:main'), nnav.byKey.get('acme.notes:list-notes')]
  const home = opens(nm, nnav, main)
  assert.deepEqual([home.facet, home.link.t, home.link.view], ['acme.notes', 'link', '']) // the facet's main view
  const page = opens(nm, nnav, list)
  assert.deepEqual([page.facet, page.view.title, Object.keys(page.view.body[0])], ['acme.notes', 'Notes', ['collection']])
  const thing = { id: 'n_7', title: 'Plan', body: 'x', state: 'draft', updatedAt: '2026-01-01T00:00:00Z' }
  const note = opens(nm, nnav, list, { thing })
  assert.deepEqual([note.facet, note.link.view, note.link.input.type, note.link.input.value], ['acme.notes', 'note', 64, 'n_7'])
  assert.equal(isThingLink(list, note.link), true)
  assert.equal(isThingLink(list, { view: 'other' }), false)
})

// A facet of hosts: each host has its logs and an overview, and the system has its settings.
const hm = describe(openapi([16, 'acme.hosts', '1.0.0', [
  [3, 64, 'HostId', 6, {}],
  [0, 65, 'Host', [[0, 'id', 64, 0, {}], [1, 'name', 6, 0, {}]], 0, {}],
  [0, 66, 'Hosts', [[0, 'hosts', [0, 65], 0, {}]], 0, {}],
  [0, 67, 'Count', [[0, 'errors', 3, 0, {}]], 0, {}],
  [0, 68, 'HostKey', [[0, 'host', 64, 0, {}]], 0, {}],
], [[0, 'Hosts', [[0, 'listHosts', 0, 66, [], 1, {}], [1, 'getHost', 68, 65, [], 1, {}], [2, 'countErrors', 68, 67, [], 1, {}]], {}]], [], null, [], {}], ['host', 'logs']))
const ofHost = { type: 64, set: [{ to: [], from: { item: [] } }] }
const hostNodes = [
  { facet: 'acme.hosts', id: 'main', kind: 'area', title: 'Hosts', open: {}, group: 'Fleet' },
  { facet: 'acme.hosts', id: 'hosts', kind: 'collection', in: { node: 'main' }, purpose: 'browse', collection: { call: { method: 0 }, path: [0], open: { view: 'host', input: ofHost } } },
  { facet: 'acme.hosts', id: 'settings', kind: 'page', in: { node: 'main' }, purpose: 'configure', order: 5, title: 'Settings' },
  { facet: 'acme.hosts', id: 'logs', kind: 'page', for: { kind: 'host' }, purpose: 'operate', title: 'Logs', keywords: ['journal'], open: { view: 'logs', input: ofHost }, badge: { call: { method: 2, set: [{ to: [0], from: { item: [] } }] }, path: [0] } },
  { facet: 'acme.hosts', id: 'overview', kind: 'page', for: { kind: 'host' }, purpose: 'home', title: 'Overview', open: { view: 'host', input: ofHost } },
  { facet: 'acme.hosts', id: 'disks', kind: 'page', for: { kind: 'host' }, purpose: 'browse', order: -1, title: 'Disks' },
  { facet: 'sparrow.admin', id: 'main', kind: 'page', purpose: 'configure', title: 'Admin' },
  { facet: 'acme.hosts', id: 'lost', kind: 'page', in: { node: 'nowhere' }, title: 'Lost' },
]
const hnav = index(hostNodes)
const hosts = hnav.byKey.get('acme.hosts:hosts')

test('nodes stand under their parent, or for a kind of thing under each thing of it, in order, and a node with no parent stands at the root', () => {
  assert.deepEqual(hnav.roots.map((n) => n.id), ['main', 'main', 'lost']) // a node in a node that isn't there is at the root
  assert.deepEqual(children(hm, hnav, hnav.byKey.get('acme.hosts:main')).map((n) => n.id), ['hosts', 'settings'])
  assert.deepEqual(children(hm, hnav, hosts, true).map((n) => n.id), ['disks', 'logs', 'overview']) // by order, then as listed
  assert.equal(titleOf(hm, hosts), 'Hosts')
})

test('a place with a node to browse under it is a workspace, which scopes the places a person sees', () => {
  // A thing of a collection node is the node with its key, in the place of the node's own.
  const where = walk(hm, hnav, [{ facet: 'acme.hosts', node: 'main' }, { facet: 'acme.hosts', node: 'hosts', key: 'h_1' }, { facet: 'acme.hosts', node: 'logs' }])
  assert.deepEqual(where.map((p) => p.thing), [false, true, false])
  assert.equal(isWorkspace(hm, hnav, where[0].node, false), true) // the area has hosts to browse
  assert.equal(isWorkspace(hm, hnav, where[1].node, true), true) // and a host has its disks
  assert.deepEqual([scope(hm, hnav, where.slice(0, 1)).at, scope(hm, hnav, where.slice(0, 1)).nodes.map((n) => n.id)], [0, ['hosts', 'settings']])
  assert.deepEqual([scope(hm, hnav, where).at, scope(hm, hnav, where).nodes.map((n) => n.id)], [1, ['disks', 'logs', 'overview']])
  assert.deepEqual([scope(hm, hnav, []).at, scope(hm, hnav, []).nodes.length], [-1, 3])
  // The thing at hand of a node under a thing is its key; a place that doesn't stand under the one before ends the chain.
  assert.deepEqual([where[2].held.value, where[2].held.schema.$ref], ['h_1', '#/components/schemas/acme.hosts.HostId'])
  assert.equal(walk(hm, hnav, [{ facet: 'acme.hosts', node: 'logs' }]).length, 0)
  assert.equal(walk(hm, hnav, [{ facet: 'acme.hosts', node: 'main' }, { facet: 'acme.hosts', node: 'settings', key: 'x' }]).length, 1)
})

test('switching things keeps the collection and typed keys, with no fallback to nearby nodes', () => {
  const parent = { facet: 'acme.hosts', node: 'main' }
  const here = { facet: 'acme.hosts', node: 'hosts', key: 'h_1' }
  const [, host] = walk(hm, hnav, [parent, here])
  const entry = (id) => ({ id, key: JSON.stringify(id), title: 'North' })
  assert.deepEqual(siblingPlaces(hm, host), [])
  assert.deepEqual(siblingPlaces(hm, host, [entry('h_1'), entry(undefined), entry(null)]), [])
  const [next] = siblingPlaces(hm, host, [entry('h_1'), entry('h/2')])
  assert.deepEqual(next, { label: 'North', place: { ...here, key: 'h/2' } })
  assert.deepEqual(parseLocation(formatLocation({ places: [parent, next.place] })).places, [parent, next.place])
  const [, list] = walk(hm, hnav, [parent, { facet: 'acme.hosts', node: 'hosts' }])
  assert.deepEqual(siblingPlaces(hm, list).map((s) => s.place.node), ['settings'])
})

test('a workspace puts its home first, its places to browse, and the others beside; the root has the settings apart', () => {
  const ws = place(children(hm, hnav, hosts, true), false)
  assert.deepEqual([ws.home.id, ws.main.map((n) => n.id), ws.aside.map((n) => n.id)], ['overview', ['disks'], ['logs']])
  const root = place(hnav.roots, true)
  assert.deepEqual([root.main.map((n) => n.id), root.aside.map((n) => n.facet + ':' + n.id)], [['main', 'lost'], ['sparrow.admin:main']])
  // Siblings with one group stand together, under a heading where the first of them stands.
  const mixed = [{ id: 'a', group: 'X' }, { id: 'b' }, { id: 'c', group: 'X' }, { id: 'd', group: 'Y' }, { id: 'e' }]
  assert.deepEqual(grouped(mixed).map((s) => [s.group, s.nodes.map((n) => n.id)]), [['X', ['a', 'c']], [undefined, ['b']], ['Y', ['d']], [undefined, ['e']]])
})

test('choosing a node under a thing opens its view with the thing\'s key at hand, and a badge asks with it too', () => {
  const logs = hnav.byKey.get('acme.hosts:logs')
  const held = { schema: hm.facets['acme.hosts'].types[64].ref, value: 'h_1' }
  const o = opens(hm, hnav, logs, { held })
  assert.deepEqual([o.facet, o.link.view, o.link.input.type, o.link.input.value], ['acme.hosts', 'logs', 64, 'h_1'])
  const call = badgeCall(hm, logs, held)
  assert.equal(request(hm, call.me, call.input).body, '{"host":"h_1"}')
  // An integer draws only while above 0; an enum value only in a tone that isn't neutral.
  assert.deepEqual([badgeOf(hm, call, { errors: 3 })?.text, badgeOf(hm, call, { errors: 0 })], ['3', undefined])
  const area = hnav.byKey.get('acme.hosts:main')
  assert.equal(badgeCall(hm, area), undefined)
  // A node of another host's kind doesn't resolve without its thing at hand.
  assert.equal(opens(hm, hnav, logs).note !== undefined, true)
  // An area opens its first node that opens a view; one with no such node says so.
  assert.equal(opens(hm, hnav, hnav.byKey.get('acme.hosts:main')).link.view, '')
})

test('a location is written and read as text: places, the view, its input and its state, each part percent-encoded', () => {
  const where = { places: [{ facet: 'acme.notes', node: 'notes', key: 'n_7' }, { facet: 'acme.notes', node: 'history' }], state: {} }
  assert.equal(formatLocation(where), '/acme.notes:notes@%22n_7%22/acme.notes:history') // the spec's example
  assert.deepEqual(parseLocation('/acme.notes:notes@%22n_7%22/acme.notes:history'), where)
  const rich = { places: [{ facet: 'n1/acme.hosts', node: 'a.b-c', key: { id: "o'brien (1)" } }], view: { facet: 'n1/acme.hosts', name: 'logs', input: { host: 'ü & ?' } }, state: { tab: 'logs', picked: ['x', 'y'], none: undefined } }
  const text = formatLocation(rich)
  assert.equal(/[ &'()!*"]/.test(text.split('?')[0]), false)
  assert.deepEqual(parseLocation(text), { ...rich, state: { tab: 'logs', picked: ['x', 'y'] } })
  assert.equal(formatLocation({}), '/')
  assert.deepEqual(parseLocation('#/'), { places: [], state: {} })
  assert.deepEqual(parseLocation('/acme.hosts:main?api=acme.hosts'), { places: [{ facet: 'acme.hosts', node: 'main' }], state: {}, api: 'acme.hosts' })
  // What it can't read is kept apart, so what comes before it still opens.
  const bad = parseLocation('/acme.hosts:main/oops')
  assert.deepEqual([bad.places.length, typeof bad.bad], [1, 'string'])
  assert.equal(typeof parseLocation('/a:b@%7Bnot').bad, 'string')
})

test('the palette finds a place by its title, its keywords and its facet\'s title, the better find first, with what matched marked', () => {
  const entries = [
    { label: 'Hosts', facetTitle: 'Hosts' }, { label: 'Logs', facetTitle: 'Hosts', keywords: ['journal'] }, { label: 'Settings', facetTitle: 'Admin' }, { label: 'Disk logs', facetTitle: 'Hosts' },
  ]
  assert.deepEqual(rank(entries, 'log').map((e) => e.label), ['Logs', 'Disk logs'])
  assert.deepEqual(rank(entries, 'log')[0].marks, [[0, 3]])
  assert.deepEqual(rank(entries, 'journal').map((e) => e.label), ['Logs']) // by keyword
  assert.deepEqual(rank(entries, 'admin').map((e) => e.label), ['Settings']) // by the facet's title
  assert.deepEqual(rank(entries, 'stgs').map((e) => e.label), ['Settings']) // its letters in order
  assert.deepEqual(rank(entries, 'zzz'), [])
  assert.equal(rank(entries, '').length, 4) // no query: all, as listed
})

test('areas with the same home view title keep their facet names even when the view is unavailable', () => {
  const m = { facets: { east: { title: 'East' }, west: { title: 'West' } }, viewTitles: new Map([['east:', 'Overview']]) }
  const area = { kind: 'area', facet: 'east', open: {} }
  assert.equal(viewKey(area), undefined)
  assert.equal(titleOf(m, area), 'East')
  assert.equal(titleOf(m, { ...area, facet: 'west' }), 'West')
  assert.equal(titleOf(m, { ...area, title: 'Custom' }), 'Custom')
  assert.equal(titleOf(m, { ...area, kind: 'page' }), 'Overview')
})

test('plain pages open directly while tree and list headers survive empty results', () => {
  const page = { facet: 'example', id: 'main', open: { view: 'ledger' } }
  const nav = index([page, { facet: 'example', id: 'details', in: { node: 'main' }, open: {} }])
  const [parent] = nav.roots
  const [link] = children(nm, nav, parent)
  assert.equal(directPage(nm, nav, parent), false)
  assert.equal(directPage(nm, nav, link), true)
  assert.equal(directPage(nm, nav, link, { key: [0] }), false)
  assert.equal(directPage(nm, nav, { ...link, entries: 'rows' }), false)
  assert.equal(directPage(nm, nav, { ...link, kind: 'collection' }), false)
})

test('a command opening the same typed target as a direct leaf appears only once', () => {
  const [main] = nnav.roots
  const note = (text) => ({ view: 'note', input: { type: 64, set: [{ to: [], from: { value: { text } } }] } })
  const nav = index([main, { facet: main.facet, id: 'help', kind: 'page', in: { node: main.id }, open: note('n_7') }])
  const [root] = nav.roots
  const { actions } = section(nm, root, undefined, { actions: [{ link: note('n_7') }, { link: note('n_8') }], body: [] })
  assert.equal(actions.length, 2)
  const remaining = sectionCommands(nm, nav, root, undefined, actions)
  assert.deepEqual(remaining.map((n) => n.input.value), ['n_8'])
})

test('a publisher adds, moves and withdraws a nested collection without a known destination', () => {
  const [main, list] = nnav.all
  const group = 'Observations'
  const folder = { ...main, id: 'samples', title: 'Plots', group, icon: 'map', purpose: 'browse' }
  const ledger = { ...main, id: 'ledger', title: 'Measurements', group, icon: 'ruler', order: 2, destination: 'field-report' }
  const notes = { ...list, in: { node: folder.id } }
  const nav = index([folder, ledger, notes, ...nnav.all])
  const [area] = areas(nm, nav)
  assert.equal(areas(nm, nav).length, 1)
  assert.deepEqual([area.title, area.icon, area.scoped], [group, 'map', false])
  assert.deepEqual(area.nodes.map((n) => n.title), ['Plots', 'Measurements'])
  const [place] = children(nm, nav, area.nodes[0])
  const { collection, actions } = section(nm, place, undefined, opens(nm, nav, place).view)
  assert.deepEqual(entriesOf(nm, collection, []), [])
  assert.equal(actions[0].me.name, 'createNote')
  const rows = entriesOf(nm, collection, [{ id: 'n_7', title: 'North plot' }])
  const target = sectionEntry(collection, rows, rows[0])
  assert.deepEqual([target.title, target.link.view, target.link.input.value], ['North plot', 'note', 'n_7'])
  assert.equal(sectionEntry(collection, [], rows[0]), undefined)
  const moved = index([{ ...ledger, group: 'Surveys', order: -1 }, { ...folder, group: 'Surveys' }, { ...notes, in: { node: ledger.id } }])
  const [next] = areas(nm, moved)
  assert.deepEqual([next.title, next.icon, next.id], ['Surveys', 'ruler', area.id])
  assert.equal(children(nm, moved, next.nodes[0])[0].key, place.key)
  assert.ok(!areas(nm, nnav).some((a) => a.id === area.id))
})

test('a project substitutes its groups and cross-facet peers without losing other hub sections', () => {
  const read = (file) => JSON.parse(readFileSync(new URL(file + '.json', import.meta.url)))
  const m = describe(merge(read('projects.openapi'), read('builds.openapi')))
  const [builds, pipeline, , project] = read('projects.navigation').nodes
  const root = { facet: builds.facet, id: 'all', kind: 'page', group: 'Bench', icon: 'flask', open: {}, purpose: 'browse' }
  const peer = { ...root, id: 'reports', group: 'Data' }
  const scoped = { ...pipeline, facet: project.facet, id: 'reports', group: 'Bench', destination: undefined,
    open: { view: pipeline.open.view, facet: { value: { text: peer.facet } }, input: { set: pipeline.open.input.set } } }
  const other = { ...peer, id: 'samples', order: 9 }
  const nav = index([project, root, peer, other, scoped, builds])
  const [selected] = nav.roots
  const places = [{ facet: selected.facet, node: selected.id, key: 'p7' }, { facet: scoped.facet, node: scoped.id }]
  const { held } = walk(m, nav, places)[1]
  const [bench, list, data] = areas(m, nav, selected, held)
  assert.deepEqual([bench.scoped, list.scoped, data.scoped], [true, true, false])
  assert.equal(bench.id, areas(m, nav).find((a) => a.title === 'Bench').id)
  assert.deepEqual(data.nodes.map((n) => n.id), ['samples'])
  const page = read('builds.pipeline')
  const resolved = section(m, bench.nodes[0], held, page)
  assert.deepEqual(resolved.collection.input, { project: 'p7' })
  const [built] = list.nodes
  assert.deepEqual(section(m, built, held, opens(m, nav, built, { held }).view).collection.input, { project: 'p7' })
  assert.equal(section(m, built, undefined, opens(m, nav, built, { held }).view), undefined)
  assert.deepEqual(areas(m, index([project, root]), selected, held), [])
  const rows = entriesOf(m, resolved.collection, { builds: [{ id: 'b_1', name: 'Parcel' }] })
  const target = sectionEntry(resolved.collection, rows, rows[0])
  assert.deepEqual(target.state, { build: 'b_1' })
})

test('a command beside a project list is offered only after its own scoped read permits it', () => {
  const read = (file) => JSON.parse(readFileSync(new URL(file + '.json', import.meta.url)))
  const m = describe(merge(read('projects.openapi'), read('builds.openapi')))
  const nav = index(read('projects.navigation').nodes)
  const [project] = nav.roots.filter((n) => n.kind === 'collection')
  const page = children(m, nav, project, true).find((n) => n.id === 'pipeline')
  const { held } = walk(m, nav, [{ facet: project.facet, node: project.id, key: 'p7' }, { facet: page.facet, node: page.id }])[1]
  const view = read('builds.pipeline')
  const call = view.body[0].grid.body[0].metric.call
  const form = { id: 'create', call: { method: 2, set: call.set }, when: { compare: { source: { item: [0] }, op: 'greater', value: { int: 0 } } } }
  const show = { call, display: { fields: [], each: [{ form }] } }
  view.body[1].split.panes[0].body.unshift({ stack: { body: [{ show }] } })
  assert.deepEqual(section(m, page, held, view).reads, [])
  m.facets[page.facet].methods[call.method].effect = 'read'
  const [readCommand] = section(m, page, held, view).reads
  assert.deepEqual(readCommand.input, { project: 'p7' })
  assert.deepEqual(sectionActions(m, readCommand, { builds: 0 }), [])
  const [create] = sectionActions(m, readCommand, { builds: 1 })
  assert.equal(formInput(m, create, {}).project, 'p7')
  show.call = { method: call.method }
  assert.deepEqual(section(m, page, held, view).reads, [])
})

test('derived navigation exposes the create form and row commands of an ordinary service', () => {
  const [{ nodes: [area] }] = areas(nm, nnav)
  assert.equal(area, nnav.roots[0])
  const [list] = children(nm, nnav, area)
  const view = { body: [{ collection: list.collection }] }
  const { collection } = section(nm, area, undefined, view)
  assert.equal(collection.add.me.id, list.collection.add.call.method)
  assert.deepEqual(collection.actions, list.collection.actions)
  assert.equal(section(nm, list, undefined, view).collection.me, collection.me)
  const root = { ...list, in: undefined }
  assert.equal(section(nm, root, undefined, opens(nm, nnav, root).view).collection.me, collection.me)
  // An unrelated service with derived navigation cannot crowd out the hub's own inventories.
  const named = { ...root, id: 'named', group: 'Studio' }
  const explicit = { facet: area.facet, id: 'explicit', kind: 'page', destination: 'resource', open: {} }
  for (const n of [named, explicit]) {
    assert.deepEqual(areas(nm, index([...nnav.all, n])).flatMap((a) => a.nodes.map((x) => x.id)), [n.id])
  }
  const peers = index([{ ...area, group: named.group }, list, named])
  assert.deepEqual(areas(nm, peers).flatMap((a) => a.nodes.map((x) => x.id)), [named.id])
})

test('a use unknown to a reader still leaves the ordinary place available', () => {
  const group = 'Studio'
  const peer = { facet: 'acme.notes', group, purpose: 'browse', kind: 'page', open: {} }
  const nav = index([
    { ...peer, id: 'peer' },
    { ...peer, id: 'elsewhere', group: 'Other' },
    { ...peer, id: 'unknown', destination: 'unknown' },
    { ...peer, id: 'settings', purpose: 'configure' },
    { ...peer, id: 'child', in: { node: 'missing' } },
    { ...peer, id: 'scoped', for: { kind: 'note' } },
    { ...peer, id: 'missing', facet: 'absent' },
    { ...peer, id: 'input', open: { input: { type: 64 } } },
    { ...peer, id: 'inventory', destination: 'resource' },
    { ...peer, id: 'other', group: undefined, destination: 'resource' },
    { ...peer, id: 'ungrouped', group: undefined },
  ])
  assert.deepEqual(areas(nm, nav).flatMap((a) => a.nodes.map((n) => n.id)),
    ['peer', 'unknown', 'settings', 'input', 'inventory', 'elsewhere', 'other', 'ungrouped'])
})

test('root lists must resolve unambiguously, while independent page commands survive losing a list', () => {
  const read = (file) => JSON.parse(readFileSync(new URL(file + '.json', import.meta.url)))
  const m = describe(read('builds.openapi'))
  const view = read('builds.main')
  const list = view.body.find((e) => e.collection)
  const plain = { facet: 'acme.builds', id: 'queue', kind: 'collection', collection: list.collection, open: {} }
  assert.deepEqual(areas(m, index([plain]))[0].nodes.map((n) => n.id), ['queue'])
  const got = section(m, plain, undefined, view)
  assert.equal(got.collection.id, 'list-builds')
  assert.equal(got.page.actions[0].id, 'start-build')
  assert.equal(section(m, { ...plain, destination: 'project' }, undefined, view).page.actions[0].id, 'start-build')
  const different = { ...plain, collection: { ...plain.collection, call: { method: 0, set: [{ to: [0], from: { value: { text: 'p7' } } }] } } }
  assert.equal(section(m, different, undefined, view).collection, undefined)
  const bound = { ...different.collection, filters: [] }
  assert.deepEqual(section(m, different, undefined, { body: [{ collection: bound }] }).collection.input, { project: 'p7' })
  assert.equal(section(m, different, undefined, { body: [{ collection: different.collection }] }).collection, undefined)
  const nested = { ...view, body: [{ section: { body: [list] } }] }
  const named = { ...plain, destination: 'resource', entries: 'list-builds' }
  assert.equal(section(m, plain, undefined, nested).collection, undefined)
  assert.equal(section(m, named, undefined, nested).collection.id, 'list-builds')
  const other = { collection: { ...list.collection, id: 'other' } }
  assert.equal(section(m, plain, undefined, { ...view, body: [other, list] }).collection, undefined)
  assert.equal(section(m, named, undefined, { ...view, body: [other, list] }).collection.id, 'list-builds')
  for (const body of [[other], [list, list], []]) {
    const result = section(m, named, undefined, { ...view, body })
    assert.equal(result.collection, undefined)
    assert.equal(result.page.actions[0].id, 'start-build')
  }
  const methods = m.facets[plain.facet].methods
  methods[got.collection.me.id].idempotent = false
  assert.equal(section(m, named, undefined, view).collection, undefined)
  delete methods[got.collection.me.id]
  assert.equal(section(m, named, undefined, view).page.actions[0].id, 'start-build')
  delete methods[got.page.actions[0].me.id]
  assert.ok(!section(m, named, undefined, view).page.actions.some((x) => x.t === 'form' && x.id === 'start-build'))
})

test('a project reader can follow just a linked collection, with the same input as the page', async () => {
  const { projects, destination } = await import('../nav.js')
  const read = (file) => JSON.parse(readFileSync(new URL(file + '.json', import.meta.url)))
  const m = describe(merge(read('projects.openapi'), read('builds.openapi')))
  const nav = index(read('projects.navigation').nodes)
  const [[project]] = projects(m, nav)
  assert.deepEqual(projects(m, index([{ ...project, destination: undefined }])), [])
  const page = children(m, nav, project, true).find((n) => n.destination === 'resource')
  const held = walk(m, nav, [{ facet: project.facet, node: project.id, key: 'p7' }, { facet: page.facet, node: page.id }])[1].held
  const v = read('builds.pipeline')
  const list = v.body[1].split.panes[0].body[0]
  v.body.unshift({ collection: { ...list.collection, id: 'other' } })
  const got = destination(m, page, held, v)
  assert.equal(got.collection.id, 'builds')
  assert.deepEqual(got.collection.input, { project: 'p7' })
  assert.equal(got.collection, got.page.body[2].panes[0].body[0])
  // An existing project page can delegate to another facet without
  // changing its address. Resolve its commands against the latter facet.
  const other = { ...page, facet: project.facet, destination: 'job', open: {
    view: page.open.view, facet: { value: { text: page.facet } }, input: { set: page.open.input.set },
  } }
  const queue = destination(m, other, held, v)
  assert.equal(queue.collection.f.name, page.facet)
  assert.equal(queue.collection.me, got.collection.me)
  assert.deepEqual(queue.collection.input, got.collection.input)
  assert.equal(destination(m, other, { schema: { type: 'boolean' }, value: true }, v), undefined)
  for (const change of [{ entries: 'absent' }, { destination: undefined }, { open: {} }]) {
    assert.equal(destination(m, { ...page, ...change }, held, v), undefined)
  }
  const denied = structuredClone(m)
  delete denied.facets[page.facet].methods[got.collection.me.id]
  assert.equal(destination(denied, page, held, v), undefined)
  assert.equal(destination(denied, other, held, v), undefined)
  delete denied.facets[page.facet]
  assert.equal(destination(denied, other, held, v), undefined)
  list.collection.when = { holds: { state: { name: 'build' } } }
  assert.equal(destination(m, page, held, v), undefined)
  delete list.collection.when
  list.collection.call = { method: got.collection.me.id }
  assert.equal(destination(m, page, held, v), undefined)
})
