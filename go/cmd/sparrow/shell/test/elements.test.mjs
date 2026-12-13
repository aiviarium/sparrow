// The elements of sparrow.views 2.0.0 as messages: a document, a view and what
// a person does go in; the nodes drawn and the calls made come out
// (sparrow.views.rendering).
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import {
  along, amount, badge, beginForm, bodyOf, checkForm, pack, unpack, contentOf, controlOf, describe, draw, emptyFilters, entriesOf, formInput, inputOf, keep, lanes, metricOf, nest, nextToken, optionRows, optionValues, plan, planView, recordOf, reloadable,
  request, rolesOf, startValues, thenLink, toneOf, when,
} from '../view.js'

const json = (path) => JSON.parse(readFileSync(new URL(path, import.meta.url), 'utf8'))

// The facet acme.notes of the derived cases, as its document and its two views are written.
const notes = describe(json('./notes.openapi.json'))
const nf = notes.facets['acme.notes']
const [LIST, GET, CREATE, UPDATE, ARCHIVE, DELETE] = [0, 1, 2, 3, 4, 5]
const NOTE_ID = 64
const n7 = { id: 'n_7', title: 'Plan the week', body: '# Plan\n\nMonday first.', state: 'published', updatedAt: '2026-01-02T03:04:05Z' }
const n8 = { id: 'n_8', title: 'Ideas', body: 'Later.', state: 'draft', updatedAt: '2026-01-01T03:04:05Z' }
const body = (m, node, input) => request(m, node.me, input).body
const callOf = (node, ask) => ({ method: node.me.name, body: request(notes, node.me, inputOf(notes, node, ask)).body })

const mainView = planView(notes, nf, json('./notes.main.json'))
const [list] = mainView.body

test('the main view of acme.notes: a collection, whose call lists the notes and whose search box fills the query', () => {
  assert.equal(list.t, 'collection')
  assert.deepEqual(callOf(list), { method: 'listNotes', body: '{}' })
  assert.deepEqual(callOf(list, { query: 'plan' }), { method: 'listNotes', body: '{"query":"plan"}' })
  assert.deepEqual(callOf(list, { query: '' }), { method: 'listNotes', body: '{}' }) // an emptied box asks for all again
  assert.equal(list.add.t, 'form') // the form that makes a note, next to the list
  assert.deepEqual(list.add.entries.map((e) => [e.name, e.control]), [['title', 'text'], ['body', 'markdown']]) // the body's type is the alias Markdown
  assert.deepEqual(list.add.entries.map((e) => e.help), [undefined, 'Text in CommonMark.']) // an entry says what its alias says
})

test('an entry draws a thing by the roles of its fields, with its state as a badge in its tone', () => {
  const [a, b] = entriesOf(notes, list, [n7, n8])
  assert.deepEqual([a.title, a.key, a.id], ['Plan the week', '"n_7"', 'n_7'])
  assert.deepEqual(a.status, { text: 'Published', tone: 'positive' })
  assert.deepEqual(b.status, { text: 'Draft', tone: 'info' })
  assert.equal(a.time, '2026-01-02T03:04:05Z') // the field of role updated
  assert.equal(a.summary, undefined) // the body is not a summary
})

test('opening an entry opens the view of the thing, with its key as the input', () => {
  const [a] = entriesOf(notes, list, [n7])
  assert.deepEqual([a.open.t, a.open.view, a.open.input.type, a.open.input.value], ['link', 'note', NOTE_ID, 'n_7'])
})

test('the commands of an entry: archive, and delete as a warning that asks first, then the list is made again', () => {
  const [a] = entriesOf(notes, list, [n7])
  assert.deepEqual(a.actions.map((x) => [x.label, x.emphasis, x.menu]), [['Archive note', 'secondary', false], ['Delete note', 'danger', true]])
  const [archive, del] = a.actions
  assert.equal(archive.confirm, undefined)
  assert.equal(del.confirm, 'Delete note: Plan the week?') // the command and the thing it is on
  assert.equal(body(notes, del, formInput(notes, del, {})), '{"id":"n_7"}')
  assert.equal(reloadable(list), true) // listNotes is made again once the call succeeds
  assert.deepEqual(callOf(list), { method: 'listNotes', body: '{}' })
})

test('a command that carries its own question and emphasis keeps them', () => {
  const el = { action: { call: { method: ARCHIVE, set: [{ to: [0], from: { item: [0] } }] }, emphasis: 'primary', confirm: 'Really?' } }
  const [a] = plan(notes, nf, [el], { item: { schema: list.thing, value: n7 } })
  assert.deepEqual([a.emphasis, a.confirm], ['primary', 'Really?'])
})

// The view `note`, opened on n_7.
const input = { type: NOTE_ID, schema: nf.types[NOTE_ID].schema, value: 'n_7' }
const noteView = planView(notes, nf, json('./notes.note.json'), input)
const [rec] = noteView.body

test('the view note: its record calls getNote with the id from the view input', () => {
  assert.equal(rec.t, 'record')
  assert.deepEqual([rec.me.name, rec.input], ['getNote', { id: 'n_7' }])
  const r = recordOf(notes, rec, n7)
  assert.equal(r.heading.title, 'Plan the week')
  assert.deepEqual(r.heading.status, { text: 'Published', tone: 'positive' })
  // The fields the heading doesn't show, the body as content of its media type.
  const fields = r.groups[0].fields
  assert.deepEqual(fields.map((x) => [x.label, x.kind]), [['Id', 'id'], ['Body', 'content']])
  const [content] = [fields[1].node] // its media type is the alias Markdown's
  assert.deepEqual([content.mediaType, contentOf(notes, content).kind], ['text/markdown', 'markdown'])
})

test('the view note: Update note loads the note, starts the entries from it, and sends what was changed with what was kept', () => {
  const [update] = recordOf(notes, rec, n7).actions
  assert.deepEqual([update.t, update.label, update.load.me.name, body(notes, { me: update.load.me }, update.load.input)], ['form', 'Update note', 'getNote', '{"id":"n_7"}'])
  assert.deepEqual(update.entries.map((e) => [e.name, e.required, e.control]), [['title', false, 'text'], ['body', false, 'markdown']])
  assert.equal(update.entries[1].schema.$ref, '#/components/schemas/acme.notes.Markdown') // the body is of the alias Markdown, which carries the media type
  const start = startValues(notes, update, { schema: update.load.me.output, value: n7 })
  assert.deepEqual(start, { title: 'Plan the week', body: '# Plan\n\nMonday first.' })
  assert.equal(body(notes, update, formInput(notes, update, { ...start, title: 'Plan the month' })), '{"id":"n_7","title":"Plan the month","body":"# Plan\\n\\nMonday first."}')
})

test('the view note: delete returns to the main view, archive stays', () => {
  const [, archive, del] = recordOf(notes, rec, n7).actions
  assert.equal(body(notes, archive, formInput(notes, archive, {})), '{"id":"n_7"}')
  const back = thenLink(notes, del, null)
  assert.deepEqual([back.t, back.view, back.input], ['link', '', undefined])
})

test('a view and an input of other types are a note in place of the body', () => {
  assert.equal(planView(notes, nf, json('./notes.note.json')).body[0].t, 'note') // the view takes an input, and the link built none
  assert.equal(planView(notes, nf, json('./notes.main.json'), input).body[0].t, 'note') // the view takes none
})

test('a saved link restores its input for state, actions and the body against the current schema', () => {
  const [{ open }] = entriesOf(notes, list, [n7])
  const { type, value } = open.input
  const page = { ...json('./notes.note.json'), state: [{ name: 'picked', type, initial: { input: [] } }],
    actions: [{ action: { call: { method: ARCHIVE, set: [{ to: [0], from: { input: [] } }] } } }] }
  for (const address of [{ type, value }, { value }]) {
    const restored = planView(notes, nf, page, address)
    assert.equal(restored.state.picked.value, n7.id)
    assert.deepEqual(restored.actions[0].base, { id: n7.id })
    assert.deepEqual(restored.body[0].input, { id: n7.id })
  }
  assert.equal(planView(notes, nf, page, { type: type + 1, value }).body[0].t, 'note')
  assert.equal(planView(notes, nf, { body: [] }, { value }).body[0].t, 'note')
})

// -- A facet of tasks, for the layouts of a collection, streams and paging.

const ref = (name) => ({ $ref: `#/components/schemas/acme.tasks.${name}` })
const struct = (type, props, required = []) => ({ type: 'object', additionalProperties: false, properties: props, required, 'x-sparrow-type': type, 'x-sparrow-tags': Object.fromEntries(Object.keys(props).map((k, i) => [k, i])) })
const role = (r, s) => ({ ...s, 'x-sparrow-role': r })
const stamp = { type: 'string', format: 'date-time' }
const schemas = {
  'acme.tasks.TaskId': { type: 'string', 'x-sparrow-type': 64 },
  'acme.tasks.State': { type: 'string', enum: ['todo', 'doing', 'done', 'dropped'], 'x-sparrow-type': 65, 'x-sparrow-tones': { doing: 'info', done: 'positive', dropped: 'critical' }, 'x-sparrow-titles': { doing: 'In progress' } },
  'acme.tasks.Task': struct(66, {
    id: role('id', ref('TaskId')), name: role('title', { type: 'string' }), parent: role('parent', ref('TaskId')), state: role('status', ref('State')), due: role('time', stamp),
    labels: role('tag', { type: 'array', items: { type: 'string' } }), owner: role('person', { type: 'string' }), notes: { type: 'string', 'x-sparrow-role': 'summary' }, size: { type: 'integer', 'x-sparrow-unit': 'By' },
  }, ['id', 'name']),
  'acme.tasks.Page': struct(67, { tasks: { type: 'array', items: ref('Task') }, next: { type: 'string' } }, ['tasks']),
  'acme.tasks.ListInput': struct(68, { token: { type: 'string' }, search: { type: 'string' } }),
  'acme.tasks.Event': { oneOf: [{ type: 'object', properties: { changed: ref('Task') }, required: ['changed'] }, { type: 'object', properties: { removed: ref('TaskId') }, required: ['removed'] }, { type: 'object', properties: { synced: { type: 'null' } }, required: ['synced'] }], 'x-sparrow-type': 69, 'x-sparrow-tags': { changed: 0, removed: 1, synced: 2 } },
  'acme.tasks.Doc': struct(70, { id: role('id', { type: 'string' }), body: role('body', { type: 'string' }), mime: role('media_type', { type: 'string' }), site: role('url', { type: 'string' }), logo: role('image', { type: 'string' }), owner: ref('TaskId'), stats: { type: 'object', additionalProperties: false, properties: { used: { type: 'integer' }, total: { type: 'integer' } }, required: ['used', 'total'], 'x-sparrow-type': 71, 'x-sparrow-tags': { used: 0, total: 1 } } }, ['id', 'body', 'mime']),
  'acme.tasks.PickInput': struct(72, { task: ref('TaskId'), when: stamp, secret: { type: 'string', format: 'password' }, count: { type: 'integer' }, on: { type: 'boolean' }, state: ref('State'), file: { type: 'string', contentEncoding: 'base64' }, memo: { type: 'string', format: 'multiline' }, code: { type: 'string', contentMediaType: 'text/x-python' }, day: { type: 'string', format: 'date' } }, ['task']),
  'acme.tasks.ByOwner': struct(73, { owner: { type: 'string' }, state: ref('State'), search: { type: 'string' } }, ['owner']),
}
const op = (id, name, input, output, extra = {}) => ({ [`/sparrow/call/acme.tasks/${name}`]: { post: {
  operationId: `acme.tasks/${name}`, summary: name, tags: ['acme.tasks'], 'x-sparrow-method': id, requestBody: { content: { 'application/json': { schema: input } } },
  responses: { 200: { content: output && { [extra.stream ? 'application/x-ndjson' : 'application/json']: { schema: output } } } }, ...(extra.effect ? { 'x-sparrow-effect': extra.effect } : {}) } } })
const tasksDoc = {
  info: { title: 'Hub' }, tags: [{ name: 'acme.tasks', 'x-sparrow-title': 'Tasks', 'x-sparrow-views': ['task'] }], components: { schemas },
  paths: {
    ...op(0, 'listPage', ref('ListInput'), ref('Page')), ...op(1, 'watchTasks', { type: 'null' }, ref('Event'), { stream: true }), ...op(2, 'getDoc', { type: 'null' }, ref('Doc')),
    ...op(3, 'pick', ref('PickInput'), { type: 'null' }), ...op(4, 'dropTask', ref('ListInput'), { type: 'null' }), ...op(5, 'watchLog', { type: 'null' }, { type: 'string' }, { stream: true }),
    ...op(6, 'listBy', ref('ByOwner'), ref('Page')), ...op(7, 'listUnder', ref('TaskId'), ref('Page')),
  },
}
const tm = describe(tasksDoc)
const tf = tm.facets['acme.tasks']
const view = (...body) => planView(tm, tf, { body }).body
const task = (id, name, extra = {}) => ({ id, name, ...extra })

test('an edit sends the revision that started it alongside the entered text', () => {
  const text = { type: 'string' }
  const revision = { type: 'integer', minimum: 0 }
  const m = describe({ ...tasksDoc, paths: {
    ...op(0, 'read', ref('TaskId'), struct(75, { text, revision })),
    ...op(1, 'save', struct(76, { id: ref('TaskId'), revision, text, reason: text }, ['id', 'revision', 'text']), { type: 'null' }),
  } })
  const f = m.facets['acme.tasks']
  const page = { input: 64, body: [{ form: {
    call: { method: 1, set: [{ to: [0], from: { input: [] } }] },
    load: { method: 0, set: [{ to: [], from: { input: [] } }] },
    initial: [{ to: [2], from: { item: [0] } }, { to: [1], from: { item: [1] } },
      { to: [0], from: { value: { text: 'other' } } }, { to: [3], from: { value: { text: 'hidden' } } }],
    fields: [{ path: [2] }, { path: [3], when: { holds: { value: { bool: false } } } }],
  } }] }
  const [form] = planView(m, f, page, { type: 64, value: 't1' }).body
  assert.equal(form.load.input, 't1')
  const edit = (revision) => beginForm(m, form, { schema: form.load.me.output, value: { text: 'draft', revision } })
  const first = edit(0)
  const second = edit(3)
  assert.deepEqual(first.start, { text: 'draft' })
  for (const [node, revision] of [[first, 0], [second, 3]]) {
    const input = formInput(m, node, { text: 'done', id: 'other', revision: 9, reason: 'ignored' })
    assert.deepEqual(JSON.parse(body(m, node, input)), { id: 't1', revision, text: 'done' })
  }
  assert.deepEqual(form.base, { id: 't1' })
})

test('the roles of a thing come from the document, where its types can play them', () => {
  assert.deepEqual(rolesOf(tm, ref('Task')), { id: [[0]], title: [[1]], parent: [[2]], status: [[3]], time: [[4]], tag: [[5]], person: [[6]], summary: [[7]] })
  // A role a type can't play is ignored: a title on a number, a time on text.
  const odd = { ...tm, schemas: { ...tm.schemas, 'acme.tasks.Odd': struct(99, { n: role('title', { type: 'integer' }), s: role('time', { type: 'string' }) }) } }
  assert.deepEqual(rolesOf(odd, ref('Odd')), {})
})

test('an entry has the parts its roles say, the time of role time where there is no updated or created, and badges from the tags', () => {
  const [c] = view({ collection: { call: { method: 0 }, path: [0] } })
  const [e] = entriesOf(tm, c, { tasks: [task('t1', 'Write', { state: 'doing', due: '2026-03-01T10:00:00Z', labels: ['a', 'b'], owner: 'Kim', notes: 'Soon.' })] })
  assert.deepEqual([e.title, e.subtitle, e.summary, e.person, e.time], ['Write', undefined, 'Soon.', 'Kim', '2026-03-01T10:00:00Z'])
  assert.deepEqual(e.status, { text: 'In progress', tone: 'info' }) // the enum's own title
  assert.deepEqual(e.badges.map((x) => x.text), ['a', 'b'])
})

test('a compact choice keeps the requested parts, nonzero counts and zero measurements', () => {
  const taskType = struct(66, {
    id: role('id', ref('TaskId')), name: role('title', { type: 'string' }), owner: role('person', { type: 'string' }),
    made: role('created', stamp), unread: { type: 'integer', 'x-sparrow-unit': '{issue}' }, weight: { type: 'integer', 'x-sparrow-unit': 'kg' },
  })
  const m = describe({ ...tasksDoc, components: { schemas: { ...schemas, 'acme.tasks.Task': taskType } } })
  const f = m.facets['acme.tasks']
  const model = { state: [{ name: 'picked', type: 64 }] }
  const list = { call: { method: 0 }, path: [0], select: { state: 'picked' }, item: { title: [1], badges: [[4], [5]] } }
  const one = task('t', 'Test', { owner: 'Kim', made: '2026-03-01T10:00:00Z', unread: 0, weight: 0 })
  const get = (opts) => {
    const [c] = planView(m, f, { ...model, body: [{ collection: { ...list, ...opts } }] }).body
    return entriesOf(m, c, { tasks: [one, { ...one, id: 'b', unread: 2 }] })
  }
  const [a, b] = get({ density: 'compact' })
  assert.deepEqual([a.title, a.id, a.person, a.time], ['Test', 't', undefined, undefined])
  assert.deepEqual(a.badges.map((x) => x.text), ['Weight 0 kg'])
  assert.deepEqual(b.badges.map((x) => x.text), ['Unread 2', 'Weight 0 kg'])
  const [direct] = get({ density: 'compact', select: undefined })
  assert.deepEqual(direct.badges.map((x) => x.text), ['Weight 0 kg'])
  const [ordinary] = get({})
  assert.deepEqual([ordinary.person, ordinary.time, ordinary.badges[0].text], ['Kim', one.made, 'Unread 0'])
  const [head] = plan(m, f, [{ record: { groups: [], item: { title: [1] } } }], { item: { schema: ref('Task'), value: one } })
  assert.deepEqual(recordOf(m, head).heading, { title: 'Test' })
})

test('timeline content follows the declared media type and leaves the original open link intact', () => {
  const item = { title: [1] }
  const [timeline, plain] = view(
    { collection: { call: { method: 2 }, layout: 'timeline', item, open: { view: 'task' } } },
    { collection: { call: { method: 2 }, item } },
  )
  const value = { id: 'note', body: 'A **message** and [its site](https://site.test)', mime: 'text/markdown' }
  const [e] = entriesOf(tm, timeline, value)
  assert.deepEqual(e.body, bodyOf(value.mime, value.body))
  assert.equal(e.open.view, 'task')
  assert.equal(entriesOf(tm, plain, value)[0].body, undefined)
  assert.equal(entriesOf(tm, timeline, { ...value, mime: 'text/plain' })[0].body.kind, 'text')
  assert.equal(badge(tm, ref('Task'), task('one', 'Collect')).text, 'Collect')
})

test('an entry with no title takes its key, and a thing with neither its position', () => {
  const [c] = view({ collection: { call: { method: 0 }, path: [0], item: { title: [7] } } })
  assert.equal(entriesOf(tm, c, { tasks: [task('t1', 'x')] })[0].title, 't1')
  const [anon] = view({ collection: { call: { method: 0 }, path: [0], item: { title: [7] }, key: [7] } })
  assert.deepEqual(entriesOf(tm, anon, { tasks: [task('t1', 'x'), task('t2', 'y')] }).map((e) => e.title), ['#1', '#2'])
})

test('a collection reads its things from the part its path reaches, and lists the columns of a table by the roles', () => {
  const [c] = view({ collection: { call: { method: 0 }, path: [0], layout: 'table' } })
  assert.deepEqual(c.columns.map((x) => x.title), ['Name', 'State', 'Due', 'Labels', 'Owner', 'Size']) // not the id, the parent or the summary
  const [e] = entriesOf(tm, c, { tasks: [task('t1', 'Write', { state: 'done', size: 1500 })] })
  assert.deepEqual(e.cells.map((x) => x.k === 'text' ? x.v : x.k), ['Write', 'Done', 'none', 'none', 'none', '1.5 kB'])
  const [named] = view({ collection: { call: { method: 0 }, path: [0], layout: 'table', columns: [[3], [1]] } })
  assert.deepEqual(named.columns.map((x) => x.title), ['State', 'Name'])
})

test('a tree nests entries under the key their parent names, a thing whose parent is not there at the top', () => {
  const [c] = view({ collection: { call: { method: 0 }, path: [0], layout: 'tree' } })
  const es = entriesOf(tm, c, { tasks: [task('a', 'A'), task('b', 'B', { parent: 'a' }), task('c', 'C', { parent: 'b' }), task('d', 'D', { parent: 'gone' }), task('e', 'E', { parent: 'a' })] })
  const names = (ns) => ns.map((n) => [n.entry.title, names(n.children)])
  assert.deepEqual(names(nest(es)), [['A', [['B', [['C', []]]], ['E', []]]], ['D', []]])
})

test('a board has a lane for each value of its group, in the enum order; a timeline goes along the times', () => {
  const [c] = view({ collection: { call: { method: 0 }, path: [0], layout: 'board' } })
  const es = entriesOf(tm, c, { tasks: [task('a', 'A', { state: 'done' }), task('b', 'B', { state: 'todo' }), task('c', 'C'), task('d', 'D', { state: 'done' })] })
  assert.deepEqual(lanes(c, es).map((l) => [l.value, l.text, l.entries.map((e) => e.title)]), [['todo', 'Todo', ['B']], ['doing', 'In progress', []], ['done', 'Done', ['A', 'D']], ['dropped', 'Dropped', []], [undefined, undefined, ['C']]])
  const at = entriesOf(tm, c, { tasks: [task('a', 'A', { due: '2026-02-01T00:00:00Z' }), task('b', 'B'), task('c', 'C', { due: '2026-01-01T00:00:00Z' })] })
  assert.deepEqual(along(at).map((e) => e.title), ['C', 'A', 'B'])
})

test('a page of things asks for more with its token, and adds the things after those drawn; a search box starts again', () => {
  const [c] = view({ collection: { call: { method: 0 }, path: [0], query: [1], page: { token: [0], next: [1] } } })
  const first = { tasks: [task('a', 'A')], next: 'p2' }
  assert.equal(nextToken(tm, c, first), 'p2')
  assert.equal(nextToken(tm, c, { tasks: [] }), undefined)
  assert.equal(body(tm, c, inputOf(tm, c, { token: 'p2', query: 'x' })), '{"search":"x","token":"p2"}')
  const all = keep(tm, c, entriesOf(tm, c, first), { tasks: [task('b', 'B')] })
  assert.deepEqual(all.map((e) => e.title), ['A', 'B'])
})

test('a collection\'s filters are asked as a form\'s entries, and set their values in the call after what set fills; a required one empty means no call', () => {
  const [c] = view({ collection: { call: { method: 6, set: [{ to: [1], from: { value: { text: 'doing' } } }] }, path: [0], query: [2], filters: [{ path: [0], label: 'Who' }, { path: [1] }] } })
  assert.deepEqual(c.filters.map((e) => [e.name, e.label, e.required, e.control]), [['owner', 'Who', true, 'text'], ['state', 'State', false, 'choice']])
  assert.deepEqual(emptyFilters(c, {}).map((e) => e.name), ['owner'])
  assert.deepEqual(emptyFilters(c, { owner: '' }).map((e) => e.name), ['owner'])
  assert.deepEqual(emptyFilters(c, { owner: 'Kim' }), [])
  assert.equal(body(tm, c, inputOf(tm, c, { filters: { owner: 'Kim' } })), '{"state":"doing","owner":"Kim"}') // set first, the filters over it
  assert.equal(body(tm, c, inputOf(tm, c, { filters: { owner: 'Kim', state: 'done' }, query: 'x' })), '{"state":"done","owner":"Kim","search":"x"}')
  const bad = view({ collection: { call: { method: 6 }, path: [0], filters: [{ path: [9] }] } })[0]
  assert.equal(bad.t, 'note')
  assert.equal(view({ collection: { call: { method: 0 }, path: [0] } })[0].filters.length, 0)
  // A filter that is the whole input is named by its type, not by the call.
  const [whole] = view({ collection: { call: { method: 7 }, path: [0], filters: [{ path: [] }] } })
  assert.deepEqual(whole.filters.map((e) => [e.name, e.label, e.required]), [['', 'Task id', true]])
  assert.equal(body(tm, whole, inputOf(tm, whole, { filters: { '': 't_1' } })), '"t_1"')
})

test('a stream of events keeps one entry for each key, replaced where it stands and dropped by a removal', () => {
  const [c] = view({ collection: { call: { method: 1 }, path: [0], remove: [1] } })
  assert.equal(c.stream, true)
  const events = [{ changed: task('a', 'A') }, { changed: task('b', 'B') }, { synced: null }, { changed: task('a', 'A again') }, { removed: 'b' }, { removed: 'zz' }]
  const kept = events.map((_, i) => events.slice(0, i + 1).reduce((es, x) => keep(tm, c, es, x), []).map((e) => e.title))
  assert.deepEqual(kept, [['A'], ['A', 'B'], ['A', 'B'], ['A again', 'B'], ['A again'], ['A again']])
})

test('a collection whose paths lead nowhere is a note, and makes no call', () => {
  const bad = (x) => assert.equal(view({ collection: x })[0].t, 'note', JSON.stringify(x))
  bad({ call: { method: 0 }, path: [9] })
  bad({ call: { method: 0 }, path: [0], columns: [[9]] })
  bad({ call: { method: 0 }, path: [0], remove: [0] }) // a list is no key
  bad({ call: { method: 1 }, path: [0], remove: [0] }) // a thing and its key are of different types
  bad({ call: { method: 0 }, path: [0], query: [9] })
  bad({ call: { method: 0 }, path: [0], page: { token: [0], next: [9] } })
  bad({ call: { method: 9 } })
  bad({}) // no item at hand
  assert.equal(view({ record: { call: { method: 0 }, path: [0, 0] } })[0].t, 'note') // a path through a list
  assert.equal(view({ content: { call: { method: 2 }, path: [9] } })[0].t, 'note')
  assert.equal(view({ metric: { call: { method: 2 }, path: [9] } })[0].t, 'note')
  assert.equal(view({ metric: { call: { method: 2 }, path: [0], of: [0] } })[0].t, 'note') // a share of what isn't a number
})

test('a record has a heading, its fields by what they are for, a link and an image only where they are safe', () => {
  const doc = { id: 'd1', body: '<b>hi</b>', mime: 'text/html', site: 'https://example.com/x', logo: 'https://example.com/l.png', stats: { used: 3, total: 4 } }
  const [r] = view({ record: { call: { method: 2 } } })
  const read = recordOf(tm, r, doc)
  const fields = Object.fromEntries(read.groups[0].fields.map((x) => [x.label, x]))
  assert.deepEqual(Object.fromEntries(Object.entries(fields).map(([k, x]) => [k, x.kind])), { Id: 'id', Body: 'content', Mime: 'value', Site: 'url', Stats: 'value' })
  assert.equal(read.heading.image, 'https://example.com/l.png') // the image is in the heading, not among the fields
  assert.equal(fields.Site.href, 'https://example.com/x')
  const content = contentOf(tm, fields.Body.node)
  assert.deepEqual([content.kind, content.type], ['html', 'text/html']) // the type the field beside it gives
  const unsafe = recordOf(tm, r, { ...doc, site: 'javascript:alert(1)', logo: 'file:///etc/passwd' })
  assert.deepEqual([unsafe.groups[0].fields.some((x) => x.kind === 'url'), unsafe.heading.image], [false, undefined])
})

test('a record that names its fields draws them in its groups, under their titles', () => {
  const [r] = view({ record: { call: { method: 2 }, groups: [{ title: 'Links', fields: [[3], [4]] }, { fields: [[5]] }] } })
  const doc = { id: 'd1', body: 'x', mime: 'text/plain', site: 'https://example.com', logo: 'https://example.com/a.png' }
  assert.deepEqual(recordOf(tm, r, doc).groups.map((g) => [g.title, g.fields.map((x) => x.kind)]), [['Links', ['url', 'image']], [undefined, []]]) // an absent field is left out
  assert.equal(recordOf(tm, r, undefined), undefined)
})

test('the content of a record is a collection when it holds a list of things', () => {
  const [r] = view({ record: { call: { method: 0 } } })
  const [field] = recordOf(tm, r, { tasks: [task('t1', 'A')] }).groups[0].fields
  assert.equal(field.kind, 'collection')
  assert.deepEqual(entriesOf(tm, field.node).map((e) => e.title), ['A']) // the value at hand is the thing's own
})

test('a field of the key type of a thing the facet lists a view for opens that thing', () => {
  const [r] = view({ record: { call: { method: 2 } } })
  const owner = recordOf(tm, r, { id: 'd1', body: 'x', mime: 'text/plain', owner: 't1' }).groups[0].fields.find((x) => x.label === 'Owner')
  assert.deepEqual([owner.kind, owner.link.view, owner.link.input.type, owner.link.input.value], ['ref', 'task', 64, 't1'])
})

test('content is drawn by its media type; any other is its size and a way to save it', () => {
  const kinds = (type, v, bytes) => bodyOf(type, v, bytes).kind
  assert.deepEqual(['text/markdown', 'text/html', 'text/plain', 'text/x-log', 'application/json', 'image/svg+xml'].map((t) => kinds(t, 'ab')), ['markdown', 'html', 'text', 'text', 'binary', 'binary'])
  assert.deepEqual(bodyOf('image/png', 'iVBORw==', true), { type: 'image/png', kind: 'image', src: 'data:image/png;base64,iVBORw==', size: 4 })
  assert.equal(bodyOf('image/png', 'https://example.com/a.png').kind, 'image')
  assert.equal(bodyOf('image/png', 'javascript:alert(1)').kind, 'binary') // an address that isn't safe is no image
  assert.deepEqual(bodyOf('text/plain; charset=utf-8', 'aGk=', true).text, 'hi') // bytes of text are read as text
  assert.deepEqual(bodyOf('application/pdf', 'AAEC', true), { type: 'application/pdf', kind: 'binary', size: 3, data: 'AAEC', bytes: true })
  assert.equal(bodyOf('text/plain', 'héé').size, 5)
})

test('a content of a stream of text adds each item after those before', () => {
  const [c] = view({ content: { call: { method: 5 }, mediaType: 'text/plain' } })
  assert.deepEqual([c.stream, c.mediaType], [true, 'text/plain'])
  assert.deepEqual(['one', 'two'].map((x) => contentOf(tm, c, x).text), ['one', 'two'])
  assert.equal(contentOf(tm, c, undefined), undefined)
})

test('a metric draws a value by its type and unit, and a number as a share of another', () => {
  const [m1, m2, m3] = view(
    { metric: { call: { method: 2 }, path: [6, 0], of: [6, 1], label: 'Used' } },
    { metric: { call: { method: 0 }, path: [9] } },
    { metric: { call: { method: 2 }, path: [6, 7] } },
  )
  const doc = { id: 'd', body: 'x', mime: 'text/plain', stats: { used: 3, total: 4 } }
  assert.deepEqual(metricOf(tm, m1, doc), { label: 'Used', text: '3', share: 0.75 })
  assert.equal(m2.t, 'note') // the path leads nowhere
  assert.equal(m3.t, 'note')
  const [size] = view({ metric: { call: { method: 2 }, path: [0] } })
  assert.equal(metricOf(tm, size, doc).label, 'Id')
  assert.equal(metricOf(tm, size, {}), undefined)
})

test('the tone and the icon of a value come from its type', () => {
  const state = ref('State')
  assert.deepEqual([toneOf(tm, state, 'done'), toneOf(tm, state, 'todo'), toneOf(tm, state, 'nope')], ['positive', undefined, undefined])
  assert.deepEqual(badge(tm, state, 'dropped'), { text: 'Dropped', tone: 'critical' })
  assert.deepEqual(badge(tm, state, 'todo'), { text: 'Todo', tone: 'neutral' })
  const t = draw(tm, tf, state, 'done')
  assert.deepEqual(t, { k: 'text', v: 'Done', tone: 'positive' })
})

test('numbers are drawn with their units, and a time within a week as the time from now', () => {
  assert.deepEqual([amount('By', 999), amount('By', 1500), amount('By', 2.5e9)], ['999 B', '1.5 kB', '2.5 GB'])
  assert.deepEqual([amount('s', 45), amount('s', 90), amount('s', 7200), amount('s', 172800), amount('ms', 250), amount('ms', 1500)], ['45 s', '1.5 min', '2 h', '2 d', '250 ms', '1.5 s'])
  assert.deepEqual([amount('%', 12.34), amount('1', 0.256), amount('{request}', 3), amount('kg', 2), amount(undefined, 7)], ['12.3%', '25.6%', '3 request', '2 kg', '7'])
  const now = Date.parse('2026-06-10T12:00:00Z')
  assert.equal(when('2026-06-10T09:00:00Z', now, 'en').text, '3 hours ago')
  assert.equal(when('2026-06-12T12:00:00Z', now, 'en').text, 'in 2 days')
  assert.equal(when('2026-05-01T12:00:00Z', now, 'en').text, when('2026-05-01T12:00:00Z', now, 'en').full) // older than a week: the time itself
  assert.deepEqual(draw(tm, tf, stamp, '2026-06-10T09:00:00Z'), { k: 'time', v: '2026-06-10T09:00:00Z' })
  assert.equal(draw(tm, tf, { type: 'integer', 'x-sparrow-unit': 'By' }, 2048).v, '2 kB')
  // An optional field's unit is on the schema that wraps its type, as the hub writes it.
  const optional = (unit) => ({ anyOf: [{ type: 'number' }, { type: 'null' }], 'x-sparrow-unit': unit })
  assert.deepEqual([[optional('By'), 99304964096], [optional('1'), 0.25], [optional('ms'), 98754310]].map(([s, v]) => draw(tm, tf, s, v).v), ['99.3 GB', '25%', '1.1 d'])
})

test('an entry asks as its control says, or else by its type and description', () => {
  const [f] = view({ form: { call: { method: 3 } } })
  const by = Object.fromEntries(f.entries.map((e) => [e.name, [e.control, e.required]]))
  assert.deepEqual(by, {
    task: ['text', true], when: ['date_time', false], secret: ['secret', false], count: ['number', false], on: ['toggle', false], state: ['choice', false],
    file: ['file', false], memo: ['multiline', false], code: ['code', false], day: ['date', false],
  })
  assert.equal(controlOf(tm, { type: 'string', contentMediaType: 'text/markdown' }), 'markdown')
  assert.equal(controlOf(tm, { type: 'string', format: 'time' }), 'time')
  assert.equal(controlOf(tm, ref('Task')), undefined) // a struct is drawn entry by entry
  // A control the entry's type can't take is the type's own; one it can take wins.
  const [g] = view({ form: { call: { method: 3 }, fields: [{ path: [0], control: 'toggle' }, { path: [2], control: 'multiline', label: 'Pass', help: 'Hush' }] } })
  assert.deepEqual(g.entries.map((e) => [e.control, e.label, e.help]), [['text', 'Task', undefined], ['multiline', 'Pass', 'Hush']])
})

test('a form of named fields asks for those only, in that order, and a choice from a collection sets the key of the one chosen', () => {
  const options = { call: { method: 0 }, path: [0] }
  const [f] = view({ form: { call: { method: 3 }, fields: [{ path: [3] }, { path: [0], options }] } })
  assert.deepEqual(f.entries.map((e) => [e.name, e.control, e.options?.t]), [['count', 'number', undefined], ['task', 'choice', 'collection']])
  const [a, b] = entriesOf(tm, f.entries[1].options, { tasks: [task('t1', 'One'), task('t2', 'Two')] })
  assert.deepEqual([a.title, a.id, b.title, b.id], ['One', 't1', 'Two', 't2'])
  assert.equal(body(tm, f, formInput(tm, f, { count: 2, task: b.id })), '{"count":2,"task":"t2"}')
  // An entry whose path leads nowhere makes the form a note.
  assert.equal(view({ form: { call: { method: 3 }, fields: [{ path: [42] }] } })[0].t, 'note')
  assert.equal(view({ form: { call: { method: 3 }, fields: [{ path: [0], options: { call: { method: 9 } } }] } })[0].t, 'note')
})

test('a form starts from its initial values, from the item at hand where it has no load; one that reads what is not there is a note', () => {
  const item = { schema: schemas['acme.tasks.Task'], value: task('t1', 'Write') }
  const initial = [{ to: [1], from: { item: [1] } }, { to: [0], from: { value: { text: 'x' } } }]
  const [f] = plan(tm, tf, [{ form: { call: { method: 4 }, initial } }], { item })
  assert.deepEqual(f.start, { search: 'Write', token: 'x' })
  assert.equal(plan(tm, tf, [{ form: { call: { method: 4 }, initial } }])[0].t, 'note') // an item source, and no item
  // With a load, the entries start from what the load gave.
  const [loaded] = plan(tm, tf, [{ form: { call: { method: 4 }, load: { method: 2 }, initial: [{ to: [0], from: { item: [0] } }] } }])
  assert.deepEqual([loaded.load.me.name, loaded.start], ['getDoc', undefined])
  assert.deepEqual(startValues(tm, loaded, { schema: loaded.load.me.output, value: { id: 'd1' } }), { token: 'd1' })
  assert.equal(plan(tm, tf, [{ form: { call: { method: 4 }, load: { method: 2 }, initial: [{ to: [0], from: { item: [99] } }] } }])[0].t, 'note')
})

test('a command whose effect is delete is a warning that asks first, naming itself and the thing', () => {
  const el = { action: { call: { method: 4 } } }
  assert.deepEqual(plan(tm, tf, [el]).map((n) => [n.emphasis, n.confirm]), [['danger', 'dropTask?']])
  const at = { item: { schema: schemas['acme.tasks.Task'], value: task('t9', 'Old') } }
  assert.equal(plan(tm, tf, [el], at)[0].confirm, 'dropTask: Old?')
  assert.deepEqual(plan(tm, tf, [{ action: { call: { method: 3 } } }]).map((n) => [n.emphasis, n.confirm]), [['secondary', undefined]])
})

test('sections, tabs and notices resolve to nodes, and the commands of a view are only its actions, forms and links', () => {
  const v = planView(tm, tf, {
    title: 'Tasks', summary: 'All of them.', icon: 'check',
    actions: [{ action: { call: { method: 4 } } }, { text: { text: 'not a command' } }, { link: { view: 'task' } }, { notice: { tone: 'critical', text: 'no' } }, { menu: { label: 'More', items: [{ action: { call: { method: 4 } } }] } }],
    body: [
      { section: { title: 'S', collapsed: true, body: [{ text: { text: 'in it' } }, { form: { call: { method: 9 } } }] } },
      { tabs: { tabs: [{ title: 'A', body: [] }, { title: 'B', body: [{ notice: { tone: 'caution', title: 'Careful', text: 'x' } }] }] } },
      { notice: { tone: 'unknown', text: 'odd' } },
      { glow: {} },
    ],
  })
  assert.deepEqual([v.title, v.summary, v.icon], ['Tasks', 'All of them.', 'check'])
  assert.deepEqual(v.actions.map((n) => n.t), ['action', 'link', 'menu'])
  assert.deepEqual(v.body.map((n) => n.t), ['section', 'tabs', 'notice']) // a variant it doesn't know is skipped
  assert.deepEqual(v.body[0].body.map((n) => n.t), ['text', 'note']) // one stale element costs only itself
  assert.equal(v.body[0].collapsed, true)
  assert.deepEqual(v.body[1].tabs.map((t) => [t.title, t.body.map((n) => n.tone)]), [['A', []], ['B', ['caution']]])
  assert.equal(v.body[2].tone, 'neutral')
  assert.deepEqual([planView(tm, tf, { body: [] }).title, planView(tm, tf, { body: [] }).icon], ['Tasks', undefined]) // the facet's, where the view has none
})

test('a method has the effect its route says, or else the first word of its name gives', () => {
  assert.deepEqual(Object.values(notes.facets['acme.notes'].methods).map((x) => x.effect), ['read', 'read', 'create', 'update', 'run', 'delete'])
  assert.deepEqual(Object.values(tf.methods).map((x) => x.effect), ['read', 'read', 'read', 'run', 'delete', 'read', 'read', 'read'])
})

test('an embed plans with the web asset the manifest lists, or with none and its fallback to draw', () => {
  const asset = { kind: 'sparrow.web', name: 'editor', hash: 'AQ', mediaType: 'text/html', size: 1 }
  const withCode = { ...tf, code: [asset] }
  const el = { embed: { web: 'editor', height: 240, fallback: [{ text: { text: 'No editor.' } }] } }
  const [found] = plan(tm, withCode, [el])
  assert.deepEqual([found.t, found.asset, found.height, found.fallback.map((n) => n.text)], ['embed', asset, 240, ['No editor.']])
  assert.equal(plan(tm, tf, [el])[0].asset, undefined)
  assert.equal(plan(tm, withCode, [{ embed: { web: 'other' } }])[0].asset, undefined)
})

test('parameters follow a chosen facet and keep the original form call and value variants', () => {
  const variants = { oneOf: [{ properties: { flag: { type: 'boolean' } } }, { properties: { word: { type: 'string' } } }], 'x-sparrow-tags': { flag: 2, word: 5 } }
  const input = struct(89, { publisher: { type: 'string' }, fields: { type: 'object', additionalProperties: variants } })
  const m = describe({ ...tasksDoc, paths: op(8, 'schedule', input, { type: 'null' }) })
  const f = m.facets['acme.tasks']
  const params = struct(91, { region: { type: 'string', minLength: 3 }, warm: { type: 'boolean' } })
  const other = { name: 'acme.plots', methods: { 27: { input: struct(90, { sample: params }) } } }
  const fields = [{ path: [0] }, { path: [1], parameters: { facet: [0], method: 27, input: [0] } }]
  const command = (set = []) => plan(m, f, [{ form: { call: { method: 8, set }, fields } }])[0]
  assert.equal(command().entries[1].parameters, undefined)
  m.facets[other.name] = other
  const n = command()
  const p = n.entries[1].parameters
  assert.equal(p.selector, 'publisher')
  assert.equal(p.alternatives[0].schema, params)
  const { tags } = p.alternatives[0]
  const values = { region: 'ridge', warm: false }
  const encoded = pack(tags, values)
  assert.deepEqual(encoded, { region: { word: 'ridge' }, warm: { flag: false } })
  assert.deepEqual(unpack(tags, encoded), values)
  assert.deepEqual(pack(tags, { warm: undefined }), {})
  assert.equal(unpack(tags, { obsolete: { flag: true } }), undefined)
  assert.equal(unpack(tags, { warm: { word: 'yes' } }), undefined)
  assert.deepEqual(checkForm(m, n, { publisher: other.name, fields: encoded }), [])
  assert.equal(checkForm(m, n, { publisher: other.name, fields: { region: { word: 'a' } } })[0].at.at(-1), 'Region')
  assert.equal(n.me.name, 'schedule')
  assert.deepEqual(formInput(m, n, { publisher: other.name, fields: encoded }), { publisher: other.name, fields: encoded })
  assert.equal(command([{ to: [0], from: { value: { text: other.name } } }]).entries[1].parameters.fixed, other.name)
  variants.oneOf.push({ properties: { another: { type: 'string' } } })
  variants['x-sparrow-tags'].another = 8
  assert.equal(command().entries[1].parameters, undefined)
})

test('option lists retain saved keys across incomplete reads and submit in catalogue order', () => {
  const keys = new Set(['"old"', 'false', '2'])
  const entries = [{ key: '2', title: 'Two' }, { title: 'No key' }, { key: 'false', title: 'Off' }]
  assert.deepEqual(optionValues(optionRows([], keys), keys), ['old', false, 2])
  const rows = optionRows(entries, keys)
  assert.deepEqual(rows.map(e => e.title), ['Two', 'Off', 'old'])
  assert.deepEqual(optionValues(rows, keys), [2, false, 'old'])
  keys.delete('"old"')
  assert.deepEqual(optionValues(rows, keys), [2, false])
  keys.clear()
  assert.deepEqual(optionValues(rows, keys), [])
})

test('a selected variant supplies nested parameters without calling the template method', () => {
  const values = { oneOf: [], 'x-sparrow-tags': {}, 'x-sparrow-type': 99 }
  const map = { type: 'object', additionalProperties: values }
  const word = { type: 'string' }
  for (const [i, [name, s]] of Object.entries({ text: word, flag: { type: 'boolean' }, list: { type: 'array', items: values }, record: map }).entries()) {
    values.oneOf.push({ properties: { [name]: s } })
    values['x-sparrow-tags'][name] = i
  }
  const input = struct(93, { style: { type: 'string', enum: ['short', 'long'] }, settings: map })
  const m = describe({ ...tasksDoc, paths: op(8, 'schedule', input, { type: 'null' }) })
  const params = struct(91, { print: struct(92, { duplex: { type: 'boolean' }, inks: { type: 'array', items: word } }) })
  const source = { oneOf: [{ properties: { short: struct(94, {}) } }, { properties: { long: params } }], 'x-sparrow-tags': { short: 0, long: 1 } }
  m.facets['acme.print'] = { name: 'acme.print', methods: { 3: { input: source } } }
  const fields = [{ path: [0] }, { path: [1], parameters: { variants: 'acme.print', facet: [0], method: 3, input: [] } }]
  const n = plan(m, m.facets['acme.tasks'], [{ form: { call: { method: 8 }, fields } }])[0]
  const p = n.entries[1].parameters
  assert.deepEqual(p.alternatives.map(a => a.facet), ['long'])
  const tags = p.alternatives[0].tags
  const draft = { print: { duplex: false, inks: ['oak'] } }
  const encoded = { print: { record: { duplex: { flag: false }, inks: { list: [{ text: 'oak' }] } } } }
  assert.deepEqual(pack(tags, draft), encoded)
  assert.deepEqual(unpack(tags, encoded), draft)
  assert.equal(unpack(tags, { print: { record: { other: { flag: true } } } }), undefined)
  assert.deepEqual(formInput(m, n, { style: 'long', settings: encoded }), { style: 'long', settings: encoded })
  assert.deepEqual(formInput(m, n, {}), {})
})

test('a custom presentation consumes typed values only when the renderer supports it', () => {
  const view = { state: [{ name: 'done', type: 2, initial: { value: { int: 4 } } }], body: [{ stack: {
    capability: 'progress', arguments: [{ name: 'current', source: { state: { name: 'done' } } }],
    body: [{ text: { text: 'Progress', parts: [{ state: { name: 'done' } }] } }],
  } }] }
  assert.equal(planView(notes, nf, view).body[0].body[0].text, '4')
  const [native] = planView(notes, nf, view, undefined, undefined, undefined, new Set(['stack', 'text', 'progress'])).body
  assert.equal(native.capability, 'progress')
  assert.equal(native.arguments.current.value, 4)
  assert.deepEqual(native.body, [])
})
