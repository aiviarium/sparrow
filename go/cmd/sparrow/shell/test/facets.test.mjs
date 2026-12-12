// Views across facets, and bytes, as messages (sparrow.views 2.3): links and
// references to another facet's views, the keys a form offers from the facet
// that keeps them, uploads and downloads, and how bytes are drawn and asked.
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { choicesOf, controlOf, describe, downloaded, draw, entriesOf, explorer, fileName, formInput, fromHex, itemsOf, listed, lookupIn, lookupOf, mapValue, members as members_, namedFacet, nextToken, plan, request, thenLink, toBase64 } from '../view.js'
import { openapi } from './facet.mjs'

const merge = (...docs) => ({
  openapi: '3.1.0', tags: docs.flatMap((d) => d.tags), paths: Object.assign({}, ...docs.map((d) => d.paths)),
  components: { schemas: Object.assign({}, ...docs.map((d) => d.components.schemas)) },
})

// acme.jobs keeps jobs, shown by its view `job`; acme.machine names them by a key with sparrow.ref.
const jobs = openapi([16, 'acme.jobs', '1.0.0', [[3, 64, 'JobId', 6, {}], [0, 65, 'Job', [[0, 'id', 64, 0, {}], [1, 'name', 6, 0, {}]], 0, {}], [0, 66, 'Jobs', [[0, 'jobs', [0, 65], 0, {}]], 0, {}]],
  [[0, 'Jobs', [[0, 'listJobs', 0, 66, [], 1, {}], [1, 'getJob', 64, 65, [], 1, {}]], {}]], [], null, [], {}], ['job'])
const machine = openapi([16, 'acme.machine', '1.0.0', [
  [3, 64, 'JobId', 6, { 'sparrow.ref': { facet: 'acme.jobs', view: 'job' } }],
  [0, 65, 'Service', [[0, 'name', 6, 0, {}], [1, 'lastJob', 64, 0, {}], [2, 'facet', 6, 0, {}]], 0, {}],
  [0, 66, 'Restart', [[0, 'service', 6, 0, {}]], 0, {}],
  [0, 67, 'Started', [[0, 'job', 64, 0, {}]], 0, {}],
  [0, 68, 'Snapshot', [[0, 'name', 6, 0, {}], [1, 'data', [4], 0, {}]], 0, {}],
  [0, 69, 'Grant', [[0, 'job', 64, 0, {}]], 0, {}],
  [0, 70, 'ListServices', [[0, 'space', 6, 0, {}], [1, 'tags', [0, 6], 0, {}], [2, 'after', 3, 1, {}]], 0, {}],
  [0, 71, 'Services', [[0, 'services', [0, 65], 0, {}], [1, 'next', 3, 1, {}]], 0, {}],
  [0, 72, 'Blob', [[0, 'text', 7, 0, {}], [1, 'raw', 7, 0, {}]], 0, {}],
], [[0, 'Machine', [
  [0, 'getService', 0, 65, [], 1, {}], [1, 'restartService', 66, 67, [], 0, {}], [2, 'saveSnapshot', 68, 0, [], 0, {}],
  [3, 'exportLogs', 0, [4], [], 1, { 'sparrow.media_type': 'text/csv' }], [4, 'grant', 69, 0, [], 0, {}], [5, 'listServices', 70, 71, [], 1, {}],
], {}]], [], null, [], {}])
const m = describe(merge(machine, jobs))
const mf = m.facets['acme.machine']
const alone = describe(machine) // a caller whose schema lists no acme.jobs

test('a reference and a facet of role facet are ways to the other facet, and plain values where it isn\'t listed', () => {
  const service = { name: 'web', lastJob: 'j_1', facet: 'acme.jobs' }
  const fields = Object.fromEntries(draw(m, mf, mf.methods[0].output, service).f)
  assert.deepEqual(fields['Last job'], { k: 'ref', v: 'j_1', to: { facet: 'acme.jobs', view: 'job', input: { value: 'j_1' } } })
  assert.deepEqual(fields.Facet, { k: 'ref', v: 'acme.jobs', to: { facet: 'acme.jobs', view: '' } })
  const plain = Object.fromEntries(draw(alone, alone.facets['acme.machine'], mf.methods[0].output, service).f)
  assert.deepEqual([plain['Last job'], plain.Facet], [{ k: 'text', v: 'j_1' }, { k: 'text', v: 'acme.jobs' }])
  // Wherever the hub lists it: the steps of the view's own facet stand before the name.
  const linked = { facets: { 'n1/acme.machine': { name: 'n1/acme.machine' }, 'n1/acme.jobs': {} } }
  assert.equal(namedFacet(linked, linked.facets['n1/acme.machine'], 'acme.jobs'), 'n1/acme.jobs')
  assert.equal(namedFacet(linked, linked.facets['n1/acme.machine'], 'acme.users'), undefined)
})

test('a command that starts a job opens the job where the facet that keeps jobs shows it', () => {
  const then = (facet, input = { set: [{ to: [], from: { item: [0] } }] }) => ({ action: { call: { method: 1, set: [{ to: [0], from: { value: { text: 'web' } } }] }, then: { facet, view: 'job', input } } })
  const [restart] = plan(m, mf, [then({ value: { text: 'acme.jobs' } })])
  assert.deepEqual(request(m, restart.me, formInput(m, restart, {})).body, '{"service":"web"}')
  assert.deepEqual(thenLink(m, restart, { job: 'j_9' }), { t: 'link', facet: 'acme.jobs', view: 'job', label: 'Job', icon: undefined, emphasis: 'secondary', menu: false, present: 'page', input: { value: 'j_9' } })
  // No way past what the caller may see; an input of a type of this facet can't cross.
  assert.deepEqual(thenLink(alone, plan(alone, alone.facets['acme.machine'], [then({ value: { text: 'acme.jobs' } })])[0], { job: 'j_9' }), { t: 'text', text: 'acme.jobs', role: 'body' })
  assert.equal(thenLink(m, plan(m, mf, [then({ value: { text: 'acme.jobs' } }, { type: 64, set: [{ to: [], from: { item: [0] } }] })])[0], { job: 'j' }).t, 'note')
  assert.equal(plan(m, mf, [{ link: { view: 'job', facet: { value: { text: 'acme.jobs' } }, label: 'Jobs' } }])[0].facet, 'acme.jobs')
})

// The main view of acme.jobs: its jobs, each opening the job's view.
const jobsMain = { body: [{ text: { text: 'Jobs' } }, { section: { body: [{ collection: { call: { method: 0 }, path: [0], open: { view: 'job', input: { type: 64, set: [{ to: [], from: { item: [0] } }] } } } }] } }] }

test('an entry of a key offers the things of the facet that keeps them, read from its main view', () => {
  const [grant] = plan(m, mf, [{ form: { call: { method: 4 } } }])
  assert.deepEqual(grant.entries[0].lookup, { targets: [{ facet: 'acme.jobs', view: 'job' }] })
  const c = lookupIn(m, grant.entries[0].lookup.targets[0], jobsMain)
  assert.equal(c.me.name, 'listJobs')
  assert.deepEqual(choicesOf(entriesOf(m, c, { jobs: [{ id: 'j_1', name: 'Backup' }, { id: 'j_2', name: 'Sync' }] })), [{ title: 'Backup', value: 'j_1' }, { title: 'Sync', value: 'j_2' }])
  assert.equal(lookupIn(m, { facet: 'acme.jobs', view: 'other' }, jobsMain), undefined)
  // A thing of the facet itself, by its key type, from the facet's own main view.
  const [get] = plan(m, m.facets['acme.jobs'], [{ form: { call: { method: 1 } } }])
  assert.deepEqual(get.entries[0].lookup, { targets: [{ facet: 'acme.jobs', alias: 64 }] })
  assert.equal(lookupIn(m, get.entries[0].lookup.targets[0], jobsMain).me.name, 'listJobs')
})

test('a map keeps the chosen variants, including explicit null, and every entry needs its own key and value', () => {
  const rows = [['note', { text: 'Ready' }], ['previous', { null: null }], ['count', { int: 0 }]]
  assert.deepEqual(mapValue(rows, false), { note: { text: 'Ready' }, previous: { null: null }, count: { int: 0 } })
  assert.throws(() => mapValue([['note', undefined]], false), /needs a value/)
  assert.throws(() => mapValue([[undefined, false]], true), /needs a key/)
  assert.throws(() => mapValue([...rows, ['note', { bool: true }]], false), /entries 1 and 4/)
  assert.throws(() => mapValue([[7, 'a'], [7, 'b']], true), /entries 1 and 2/)
  assert.deepEqual(mapValue([[7, false], [8, true]], true), [[7, false], [8, true]])
})

test('a required filter is asked at the head of its collection, and a page token may be of any type', () => {
  const [c] = plan(m, mf, [{ collection: { call: { method: 5 }, path: [0], filters: [{ path: [0] }, { path: [1] }], page: { token: [2], next: [1] } } }])
  assert.deepEqual(c.filters.map((e) => [e.name, !!e.head]), [['space', true], ['tags', false]])
  assert.equal(nextToken(m, c, { services: [], next: 40 }), 40)
  assert.equal(nextToken(m, c, { services: [] }), undefined)
})

test('an upload sends its file as the body and the rest of its input in the query; a download is saved', () => {
  const [save] = plan(m, mf, [{ form: { call: { method: 2 } } }])
  assert.deepEqual(save.entries.map((e) => [e.name, e.control]), [['name', 'text'], ['data', 'file']])
  const q = request(m, save.me, formInput(m, save, { name: 'nightly', data: toBase64(new TextEncoder().encode('hi')) }))
  assert.deepEqual([q.path, [...q.body], q.type], ['/sparrow/call/acme.machine/saveSnapshot?input=%7B%22name%22%3A%22nightly%22%7D', [104, 105], 'application/octet-stream'])
  const logs = mf.methods[3]
  assert.deepEqual([logs.download, fileName(logs)], ['text/csv', 'Export logs.csv'])
  assert.deepEqual(explorer(m, mf).body[3].section.body.at(-1), { action: { call: { method: 3 } } }) // pressed, not shown on open
})

test('bytes are drawn as their text, as hexadecimal digits or as content of their media type, and asked by their format', () => {
  const blob = m.facets['acme.machine'].types[72].schema
  const t = draw(m, mf, blob, { text: toBase64(new TextEncoder().encode('hello')), raw: toBase64(Uint8Array.of(0xff, 0x00)) }).f
  assert.deepEqual(t, [['Text', { k: 'bytes', v: 'hello', size: 5 }], ['Raw', { k: 'bytes', v: 'ff00', hex: true, size: 2 }]])
  assert.equal(draw(m, mf, { type: 'string', contentEncoding: 'base64', contentMediaType: 'image/png' }, 'iVBO').c.kind, 'image')
  const bytes = (more) => ({ type: 'string', contentEncoding: 'base64', ...more })
  assert.deepEqual([bytes(), bytes({ format: 'hex' }), bytes({ format: 'password' }), bytes({ contentMediaType: 'text/plain' }), bytes({ contentMediaType: 'text/markdown' })].map((s) => controlOf(m, s)), ['file', 'hex', 'secret', 'text', 'markdown'])
  assert.deepEqual([...fromHex('ff 00')], [255, 0])
  assert.equal(fromHex('f'), undefined)
})

test('an element that can\'t be read is a note in its place, and the others stand', () => {
  const nodes = plan(m, mf, [{ collection: { call: { method: 5 }, filters: 5 } }, { show: { call: { method: 0 } } }])
  assert.deepEqual(nodes.map((n) => n.t), ['note', 'show'])
})

// acme.teams names people and groups of two other facets: a Member by the prefix of its key, a Principal by its variant;
// it adds members, grants, and backs a team up as a file with its name beside.
const keeper = (id, name, thing, list) => openapi([id, name, '1.0.0', [[0, 64, thing, [[0, 'id', 6, 0, {}], [1, 'name', 6, 0, {}]], 0, {}], [0, 65, list, [[0, 'items', [0, 64], 0, {}]], 0, {}]],
  [[0, list, [[0, 'list' + list, 0, 65, [], 1, {}]], {}]], [], null, [], {}])
const users = keeper(17, 'acme.users', 'User', 'Users')
const groups = keeper(18, 'acme.groups', 'Group', 'Groups')
const [userRef, groupRef] = [{ facet: 'acme.users', view: 'user', prefix: 'user:' }, { facet: 'acme.groups', view: 'group', prefix: 'group:' }]
const teams = openapi([19, 'acme.teams', '1.0.0', [
  [3, 64, 'Member', 6, { 'sparrow.ref': [userRef, groupRef] }],
  [2, 65, 'Principal', [[0, 'user', 6, 0, { 'sparrow.ref': { facet: 'acme.users', view: 'user' } }], [1, 'group', 6, 0, { 'sparrow.ref': { facet: 'acme.groups', view: 'group' } }]], {}],
  [0, 66, 'AddMembers', [[0, 'team', 6, 0, {}], [1, 'members', [0, 64], 0, {}]], 0, {}],
  [0, 67, 'Grant', [[0, 'who', 65, 0, {}]], 0, {}],
  [0, 68, 'Backup', [[0, 'name', 6, 0, {}], [1, 'data', [4], 0, {}]], 0, {}],
], [[0, 'Teams', [
  [0, 'addMembers', 66, 0, [], 0, {}], [1, 'grant', 67, 0, [], 0, {}], [2, 'backupTeam', 0, 68, [], 1, { 'sparrow.media_type': 'application/zip' }],
], {}]], [], null, [], {}])
const t = describe(merge(teams, users, groups))
const tf = t.facets['acme.teams']
const mainOf = (view) => ({ body: [{ collection: { call: { method: 0 }, path: [0], open: { view, input: { type: 64, set: [{ to: [], from: { item: [0] } }] } } } }] })

test('a key of one of several facets leads to the facet its prefix names, and a union to the facet of its variant', () => {
  const member = tf.types[64].schema
  assert.deepEqual([draw(t, tf, member, 'user:ada').to, draw(t, tf, member, 'group:ops').to],
    [{ facet: 'acme.users', view: 'user', input: { value: 'user:ada' } }, { facet: 'acme.groups', view: 'group', input: { value: 'group:ops' } }])
  assert.deepEqual(draw(t, tf, tf.types[65].schema, { group: 'g_1' }).v.to, { facet: 'acme.groups', view: 'group', input: { value: 'g_1' } })
})

test('an entry of a list of keys of several facets offers the things of each, by their prefix, with the facet beside them', () => {
  const [add] = plan(t, tf, [{ form: { call: { method: 0 } } }])
  const members = add.entries.find((e) => e.name === 'members')
  const item = lookupOf(t, tf, itemsOf(t, members.schema))
  assert.deepEqual(item, { targets: [{ facet: 'acme.users', view: 'user', prefix: 'user:', title: 'acme.users' }, { facet: 'acme.groups', view: 'group', prefix: 'group:', title: 'acme.groups' }] })
  const [u] = item.targets
  const c = lookupIn(t, u, mainOf('user'))
  assert.equal(c.me.name, 'listUsers')
  assert.deepEqual(choicesOf(entriesOf(t, c, { items: [{ id: 'user:ada', name: 'Ada' }, { id: 'bot:7', name: 'Bot' }] }), u), [{ title: 'Ada (acme.users)', value: 'user:ada' }])
  // A variant of a union keyed by its own facet: the entry of the variant offers that facet's things.
  const [grant] = plan(t, tf, [{ form: { call: { method: 1 } } }])
  const who = grant.entries[0].schema
  assert.deepEqual(members_(t, who).map(([n, , s]) => [n, lookupOf(t, tf, s)]), [['user', { targets: [{ facet: 'acme.users', view: 'user' }] }], ['group', { targets: [{ facet: 'acme.groups', view: 'group' }] }]])
})

test('a value of the type of a list\'s items is added to the list it sets', () => {
  const at = { item: { schema: tf.types[64].schema, value: 'user:ada' }, input: { schema: { $ref: '#/components/schemas/acme.teams.Member' }, value: 'group:ops' } }
  const [add] = plan(t, tf, [{ form: { call: { method: 0, set: [{ to: [1], from: { item: [] } }, { to: [1], from: { input: [] } }] } } }], at)
  assert.deepEqual(JSON.parse(request(t, add.me, formInput(t, add, { team: 'core' })).body), { members: ['user:ada', 'group:ops'], team: 'core' })
})

test('literal assignments append in order and check each item type', () => {
  const grant = (...values) => plan(t, tf, [{ form: { call: { method: 0, set: values.map((value) => ({ to: [1], from: { value } })) } } }])[0]
  const add = grant({ text: 'group:ops' }, { text: 'user:ada' })
  assert.deepEqual(formInput(t, add, { team: 'core' }).members, ['group:ops', 'user:ada'])
  assert.equal(grant({ int: 3 }).t, 'note')
})

test('a download whose result is a struct offers its file and draws the rest; one without the file says so', () => {
  const backup = tf.methods[2]
  assert.deepEqual([backup.download, backup.downloadField, fileName(backup)], ['application/zip', 'data', 'Backup team.zip'])
  assert.deepEqual(explorer(t, tf).body.flatMap((e) => e.section?.body ?? [e]).find((e) => e.action?.call.method === 2), { action: { call: { method: 2 } } })
  const got = downloaded(backup, 200, 'application/zip', '{"name":"core"}', Uint8Array.of(1))
  assert.deepEqual(got, { type: 'application/zip', bytes: Uint8Array.of(1), rest: { name: 'core' } })
  assert.deepEqual(downloaded(backup, 204, null, '{"name":"core"}', new Uint8Array(0)), { type: 'application/zip', rest: { name: 'core' } })
  assert.deepEqual(downloaded(m.facets['acme.machine'].methods[3], 200, 'text/csv', null, Uint8Array.of(2)), { type: 'text/csv', bytes: Uint8Array.of(2) })
})

test('a facet a client works through is not one to open', () => {
  const doc = merge(users, groups)
  doc.tags[1]['x-sparrow-unlisted'] = true
  assert.deepEqual(listed(describe(doc)).map((f) => f.name), ['acme.users'])
})
