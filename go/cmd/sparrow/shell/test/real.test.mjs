// The views, places and OpenAPI documents the hub writes for the projects example (the fixtures of go/cmd/sparrow/shell_test.go), drawn as messages:
// every view plans to the element it says and none to a note, the places walk and open, and every icon they name is one the shell has.
import assert from 'node:assert/strict'
import { readFileSync, readdirSync } from 'node:fs'
import { test } from 'node:test'
import { iconFor } from '../icons.js'
import { badgeCall, children, formatLocation, index, isWorkspace, kindOfNode, opens, parseLocation, scope, titleOf, viewKey, walk } from '../nav.js'
import { describe, entriesOf, initialState, planView, startValues } from '../view.js'

const read = (name) => JSON.parse(readFileSync(new URL(name, import.meta.url), 'utf8'))
const docs = ['projects', 'builds', 'bulletins'].map((n) => read(`./${n}.openapi.json`))
const m = describe({ openapi: '3.1.0', tags: docs.flatMap((d) => d.tags), paths: Object.assign({}, ...docs.map((d) => d.paths)), components: { schemas: Object.assign({}, ...docs.map((d) => d.components.schemas)) } })
const nav = index(read('./projects.navigation.json').nodes)
const views = { 'acme.projects': ['main', 'board', 'overview', 'project', 'task', 'settings', 'workspace'], 'acme.builds': ['main', 'build', 'pipeline'], 'field.bulletins': ['main', 'editions'] }

/** The notes a plan holds, wherever they are: a note says what couldn't be drawn. */
const notes = (nodes, out = []) => {
  for (const n of nodes ?? []) {
    if (n?.t === 'note') out.push(n.text)
    for (const k of ['body', 'tabs', 'panes', 'actions', 'each']) if (Array.isArray(n?.[k])) notes(n[k], out)
  }
  return out
}

for (const [facet, names] of Object.entries(views)) {
  for (const name of names) {
    test(`the view ${facet}:${name} plans with no note`, () => {
      const f = m.facets[facet]
      const v = read(`./${facet.split('.')[1]}.${name}.json`)
      const input = v.input === undefined ? undefined : { type: v.input, schema: f.types[v.input].ref, value: 'x_1' }
      const plan = planView(m, f, v, input)
      assert.deepEqual([...notes(plan.body), ...notes(plan.actions)], [])
      assert.ok(plan.body.length > 0)
      if (name === 'board') assert.equal(plan.body.find((n) => n.t === 'collection').hint, 'Filter tasks')
      assert.equal(initialState(m, f, v, input).error, undefined)
    })
  }
}

test('the places stand as the hub merges them: a workspace for each project, its pages and the builds of another facet under it', () => {
  assert.deepEqual(nav.roots.map((n) => n.key), ['acme.projects:home', 'acme.projects:projects', 'acme.projects:workspace'])
  const projects = nav.byKey.get('acme.projects:projects')
  assert.equal(kindOfNode(m, projects), 'project')
  assert.equal(isWorkspace(m, nav, projects, true), true)
  assert.deepEqual(children(m, nav, projects, true).map((n) => n.key), ['acme.builds:project-builds', 'acme.builds:pipeline', 'acme.projects:board', 'field.bulletins:letters', 'acme.projects:settings'])
  const chain = walk(m, nav, parseLocation('/acme.projects:projects@%22p_1%22/acme.builds:pipeline').places)
  assert.deepEqual(chain.map((c) => [c.node.key, c.thing]), [['acme.projects:projects', true], ['acme.builds:pipeline', false]])
  assert.deepEqual(scope(m, nav, chain).nodes.map((n) => n.key), children(m, nav, projects, true).map((n) => n.key))
  assert.equal(formatLocation({ places: [{ facet: 'acme.projects', node: 'projects', key: 'p_1' }, { facet: 'acme.builds', node: 'pipeline' }] }), '/acme.projects:projects@%22p_1%22/acme.builds:pipeline')
})

test('a place opens a view, and a node that names no title takes the title of the view it opens, once that is read', () => {
  const chain = walk(m, nav, parseLocation('/acme.projects:projects@%22p_1%22').places)
  const held = { schema: m.facets['acme.projects'].types[64].ref, value: 'p_1' }
  for (const n of children(m, nav, chain[0].node, true)) {
    const o = opens(m, nav, n, { held })
    assert.equal(o.note, undefined, `${n.key}: ${o.note}`)
    assert.ok(o.link || o.view, n.key)
  }
  const pipeline = nav.byKey.get('acme.builds:pipeline')
  assert.equal(viewKey(pipeline), 'acme.builds:pipeline')
  assert.equal(titleOf(m, pipeline), 'Builds') // the facet's, until the view is read
  m.viewTitles = new Map([[viewKey(pipeline), 'Pipeline']])
  assert.equal(titleOf(m, pipeline), 'Pipeline')
  delete m.viewTitles
})

test('a badge calls with the thing at hand', () => {
  const board = nav.byKey.get('acme.projects:board')
  const held = { schema: m.facets['acme.projects'].types[64].ref, value: 'p_1' }
  const call = badgeCall(m, board, held)
  assert.equal(call.error, undefined)
  assert.deepEqual(call.input, { project: 'p_1' })
})

test('every icon the fixtures name is one the shell draws', () => {
  const names = new Set()
  const walkIcons = (x) => {
    if (Array.isArray(x)) x.forEach(walkIcons)
    else if (x && typeof x === 'object') {
      for (const [k, v] of Object.entries(x)) {
        if (typeof v === 'string' && (k === 'icon' || (k === 'name' && 'label' in x && !('type' in x)))) names.add(v)
        walkIcons(v)
      }
    }
  }
  for (const f of readdirSync(new URL('.', import.meta.url)).filter((f) => /^(projects|builds|bulletins)\./.test(f) && !f.includes('openapi'))) walkIcons(read(`./${f}`))
  for (const d of docs) JSON.stringify(d, (k, v) => (k === 'x-sparrow-icon' && names.add(v), v))
  assert.ok(names.size > 10)
  assert.deepEqual([...names].filter((n) => !iconFor(n)), [])
})

test('an input asks as its control says: a slider for a bounded number; and an entry draws no summary its subtitle already says', () => {
  const f = m.facets['acme.projects']
  const workspace = planView(m, f, read('./projects.workspace.json'))
  const zoom = workspace.body.find((n) => n.t === 'input')
  assert.deepEqual([zoom.control, zoom.min, zoom.max], ['slider', 1, 4])
  const overview = planView(m, f, read('./projects.overview.json'))
  const list = overview.body.find((n) => n.t === 'split').panes[0].body.find((n) => n.t === 'collection')
  const e = entriesOf(m, list, [{ id: 'p_1', name: 'Atlas', summary: 'Move the storage tier.', state: 'active', updatedAt: '2026-01-01T00:00:00Z' }])[0]
  assert.deepEqual([e.title, e.subtitle, e.summary], ['Atlas', 'Move the storage tier.', undefined])
})

test('an edit form with a load and no initial starts each entry with the loaded part of the same field names, whatever the tags', () => {
  const f = m.facets['acme.projects']
  const settings = read('./projects.settings.json')
  const input = { type: settings.input, schema: f.types[settings.input].ref, value: 'p_1' }
  const form = planView(m, f, settings, input).body.find((n) => n.t === 'form')
  assert.ok(form.load && !form.initial)
  const project = { id: 'p_1', name: 'Atlas', summary: 'Move storage.', readme: '# Atlas', state: 'active', members: 5, updatedAt: '2026-01-01T00:00:00Z' }
  const start = startValues(m, form, { schema: form.load.me.output, value: project })
  assert.deepEqual(form.entries.map((e) => [e.name, start[e.name]]), [['name', 'Atlas'], ['summary', 'Move storage.'], ['readme', '# Atlas']])
  assert.deepEqual(startValues(m, form, { schema: form.load.me.output, value: { id: 'p_1', name: 'Atlas' } }), { name: 'Atlas' }) // what the result lacks is unset
})
