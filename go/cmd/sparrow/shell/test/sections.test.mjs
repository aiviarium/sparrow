import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { setImmediate as flush } from 'node:timers/promises'
import { children, index, sectionEntry, walk } from '../nav.js'
import { watchSection } from '../sections.js'
import { describe, entriesOf } from '../view.js'

const read = (file) => JSON.parse(readFileSync(new URL(file + '.json', import.meta.url)))

function source() {
  const docs = [read('projects.openapi'), read('builds.openapi')]
  const model = describe({
    openapi: '3.1.0', tags: docs.flatMap((d) => d.tags), paths: Object.assign({}, ...docs.map((d) => d.paths)),
    components: { schemas: Object.assign({}, ...docs.map((d) => d.components.schemas)) },
  })
  model.facets['sparrow.views'] = { methods: [{ name: 'open' }] }
  const nav = index(read('projects.navigation').nodes)
  const project = nav.roots.find((n) => n.destination === 'project')
  const [built, node] = children(model, nav, project, true)
  const { held } = walk(model, nav, [{ facet: project.facet, node: project.id, key: 'p7' }, { facet: node.facet, node: node.id }])[1]
  return { model, nav, node, held, built }
}

test('a built section pages with its bound key and retires a late read when collapsed', async () => {
  const s = source()
  const controller = new AbortController()
  const requests = []
  const entries = (n, signal, { start, ask }) => new Promise((resolve) => {
    requests.push({ signal, input: n.input, token: ask.token,
      finish: (id, more) => resolve({ entries: start.concat(entriesOf(s.model, n, { builds: [{ id }] })), more }) })
  })
  let last
  const watcher = watchSection({ ...s, node: s.built, entries, signal: controller.signal }, (x) => { last = x })
  assert.deepEqual(requests[0].input, { project: 'p7' })
  requests[0].finish('b_1', 'cursor')
  await flush()
  const first = last
  const more = first.more()
  first.more()
  assert.equal(requests.length, 2)
  assert.equal(requests[1].token, 'cursor')
  requests[1].finish('b_2')
  await more
  assert.deepEqual(last.entries.map((e) => e.id), ['b_1', 'b_2'])
  assert.equal(first.current(), false)
  assert.equal(last.current(), true)
  const target = sectionEntry(last.collection, last.entries, last.entries[1])
  assert.equal(target.link.input.value, 'b_2')
  watcher.reload()
  assert.equal(requests[2].token, undefined)
  const old = last
  controller.abort()
  assert.equal(requests[2].signal.aborted, true)
  requests[2].finish('b_3')
  await flush()
  assert.equal(last, old)
  assert.equal(last.current(), false)
})

test('a patch withdraws a command and list before a stale read can return', async () => {
  const s = source()
  const view = read('builds.pipeline')
  let patch
  const ready = new Promise((resolve) => { patch = resolve })
  let input
  async function *call(me, body) {
    input = body
    yield { view }
    await ready
    yield { patch: [{ remove: 'start' }, { remove: 'builds' }] }
  }
  let finish
  let signal
  const entries = (n, readSignal, { each }) => new Promise((resolve) => {
    signal = readSignal
    each([{ id: 'old' }])
    finish = () => resolve({ entries: [{ id: 'late' }] })
  })
  let last
  const watcher = watchSection({ ...s, call, entries }, (x) => { last = x })
  await flush()
  assert.deepEqual(input, { facet: s.node.facet, view: 'pipeline' })
  const before = last
  assert.equal(before.actions[0].id, 'start')
  patch()
  await flush()
  assert.ok(signal.aborted)
  finish()
  await flush()
  assert.equal(before.current(), false)
  assert.equal(last.collection, undefined)
  assert.deepEqual(last.entries, [])
  assert.deepEqual(last.actions, [])
  watcher.dispose()
})

test('a command condition finishing first cannot empty a list or hide a newly created row', async () => {
  const s = source()
  const view = read('builds.pipeline')
  const call = view.body[0].grid.body[0].metric.call
  const create = view.actions[0]
  view.actions = []
  view.body[1].split.panes[0].body.unshift({ show: { call, display: { fields: [], each: [create] } } })
  const check = s.model.facets[s.node.facet].methods[call.method]
  check.effect = 'read'
  let checks = 0
  const replies = []
  const rows = []
  const watcher = watchSection({
    ...s,
    call(me) {
      if (me !== check) return [{ view }]
      checks++
      return { builds: checks }
    },
    entries: () => new Promise((resolve) => replies.push(resolve)),
  }, (x) => rows.push(x.entries.map((e) => e.id)))
  await flush()
  assert.equal(checks, 1)
  assert.deepEqual(rows, [])
  replies[0]({ entries: [{ id: 'first' }] })
  await flush()
  watcher.reload()
  await flush()
  assert.equal(checks, 2)
  assert.deepEqual(rows, [['first']])
  replies[1]({ entries: [{ id: 'first' }, { id: 'created' }] })
  await flush()
  assert.deepEqual(rows, [['first'], ['first', 'created']])
  watcher.dispose()
})

test('permission loss withdraws a live section and cannot be undone by a stale reload', async () => {
  const s = source()
  const view = read('builds.pipeline')
  let count = 0
  let last
  const entries = async () => {
    if (count++) throw { problem: { code: 'permission_denied' } }
    return { entries: [{ id: 'b_1' }] }
  }
  const watcher = watchSection({ ...s, call: () => [{ view }], entries }, (x) => { last = x })
  await flush()
  assert.equal(last.entries[0].id, 'b_1')
  watcher.reload()
  await flush()
  assert.deepEqual(last.entries, [])
  assert.deepEqual(last.actions, [])
  assert.equal(last.error.problem.code, 'permission_denied')
  watcher.reload()
  assert.equal(count, 2)
  watcher.dispose()
})

test('a section whose view ends keeps late rows and reports the end until reopened', async () => {
  const s = source()
  const view = read('builds.pipeline')
  let finish
  let last
  const entries = () => new Promise(resolve => { finish = resolve })
  const watcher = watchSection({ ...s, call: () => [{ view }], entries }, x => { last = x })
  await flush()
  finish({ entries: [{ id: 'b_1' }] })
  await flush()
  assert.equal(last.entries[0].id, 'b_1')
  assert.match(last.error.message, /ended/)
  watcher.dispose()
  assert.equal(last.current(), false)
})
