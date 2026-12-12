// A small reader that knows only channels. The shell opens the locations
// it supplies. Neither needs to know which publisher has been installed.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'
import { children, destination, formatLocation, index, opens, parseLocation, projects, walk } from '../nav.js'
import { choose, describe, entriesOf, formInput, inputOf, lostAccess, planView, recordOf, writeState } from '../view.js'

const read = (file) => JSON.parse(readFileSync(new URL(file + '.json', import.meta.url)))
const docs = ['projects', 'bulletins'].map((name) => read(name + '.openapi'))
const m = describe({
  openapi: '3.1.0', tags: docs.flatMap((d) => d.tags), paths: Object.assign({}, ...docs.map((d) => d.paths)),
  components: { schemas: Object.assign({}, ...docs.map((d) => d.components.schemas)) },
})
const nav = index(read('projects.navigation').nodes)
const [[project]] = projects(m, nav)
const page = children(m, nav, project, true).find((n) => n.destination === 'channel')
const places = [{ facet: project.facet, node: project.id, key: 'p_alpha' }, { facet: page.facet, node: page.id }]
const { held } = walk(m, nav, places)[1]
const view = read('bulletins.editions')

function channels(model, page, view, read) {
  if (page.destination !== 'channel') return []
  const c = destination(model, page, held, view)?.collection
  if (!c?.select || c.select.many) return []
  const entries = entriesOf(model, c, read(c.me, inputOf(model, c)))
  return entries.map((e) => ({
    title: e.title, badges: e.badges.map((b) => b.text),
    at: formatLocation({ places, state: { [c.select.state]: choose(c, entries, [e]) } }),
  }))
}

test('a publisher joins an existing project and a channel link opens the same issue on its page', () => {
  const calls = []
  const [link] = channels(m, page, view, (me, input) => {
    calls.push([me.path, input])
    return [{ id: 'birds & bees', name: 'Field reports', unread: 2 }]
  })
  assert.deepEqual(calls, [['/sparrow/call/field.bulletins/subscriptions', { site: 'p_alpha' }]])
  assert.equal(link.title, 'Field reports')
  assert.deepEqual(link.badges, ['Unread 2'])
  const at = parseLocation(link.at)
  assert.deepEqual(at.places, places)
  assert.deepEqual(at.state, { letter: 'birds & bees' })
  const last = walk(m, nav, at.places).at(-1)
  const target = opens(m, nav, last.node, last)
  assert.equal(target.facet, 'field.bulletins')
  assert.equal(target.link.view, 'editions')
  const f = m.facets[target.facet]
  const plain = planView(m, f, view, target.link.input)
  assert.deepEqual(plain.body[0].panes[1].body, [])
  const state = writeState(plain.state, 'letter', at.state.letter)
  const [list, article] = planView(m, f, view, target.link.input, state).body[0].panes
  assert.deepEqual(list.body[0].input, calls[0][1])
  const latest = article.body[0]
  assert.equal(latest.me.name, 'latest')
  assert.deepEqual(latest.input, { letter: 'birds & bees' })
  const [mark] = recordOf(m, latest, { headline: 'Summer nests', number: 7, body: 'In the oak.' }).actions
  assert.equal(mark.me.name, 'acknowledge')
  assert.deepEqual(formInput(m, mark, {}), { letter: 'birds & bees', number: 7 })
})

test('an unsupported or ambiguous channel binding reads nothing and the ordinary page remains available', () => {
  const never = () => assert.fail('unexpected read')
  const duplicate = structuredClone(view)
  duplicate.body[0].split.panes[1].body.push(duplicate.body[0].split.panes[0].body[0])
  assert.deepEqual(channels(m, page, duplicate, never), [])
  for (const change of [{ destination: 'unknown' }, { entries: undefined }, { entries: 'latest' }]) {
    const n = { ...page, ...change }
    assert.deepEqual(channels(m, n, view, never), [])
    assert.equal(opens(m, nav, n, { held }).link.view, 'editions')
  }
  for (const change of [{ effect: 'run' }, { idempotent: false }]) {
    const model = structuredClone(m)
    Object.assign(destination(model, page, held, view).collection.me, change)
    assert.deepEqual(channels(model, page, view, never), [])
  }
})

test('only refusals and missing data retire a read on error', () => {
  for (const code of ['unauthenticated', 'permission_denied', 'not_found']) assert.ok(lostAccess({ code }))
  for (const status of [401, 403, 404]) assert.ok(lostAccess({ status }))
  for (const problem of [undefined, {}, { status: 503, code: 'unavailable' }, { code: 'aborted' }]) assert.ok(!lostAccess(problem))
})
