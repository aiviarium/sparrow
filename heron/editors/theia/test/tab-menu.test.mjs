import { test } from 'node:test'
import assert from 'node:assert/strict'
import { closeTargets, tabLink } from '../tab-menu.js'
import { target } from '../targets.js'

test('tab actions follow the addressed group and its current order', () => {
  const [a, b, c, d] = ['a', 'b', 'c', 'd'].map(id => ({ id }))
  const tabs = [c, a, b]
  assert.deepEqual(closeTargets(tabs, a, 'one'), [a])
  assert.deepEqual(closeTargets(tabs, a, 'others'), [c, b])
  assert.deepEqual(closeTargets(tabs, a, 'right'), [b])
  assert.deepEqual(closeTargets(tabs, b, 'right'), [])
  assert.deepEqual(closeTargets(tabs, a, 'all'), tabs)
  assert.deepEqual(closeTargets([a, b, c], a, 'right'), [b, c])
  assert.deepEqual(closeTargets(tabs, d, 'all'), [])
  assert.deepEqual(closeTargets([a], a, 'others'), [])
})

test('a background tab has its own typed link, including the original selection', () => {
  const base = 'https://reader@example.test/editor?theme=dark#/?view=example.alpha:current'
  const t = { facet: 'example.notes', view: 'inspect', input: { type: 67, value: { id: 'a#1', counter: 0 } }, address: { chosen: 'b&c' } }
  const link = new URL(tabLink(t, base))
  assert.equal(link.origin + link.pathname, 'https://example.test/editor')
  assert.equal(link.search, '')
  assert.equal(link.username, '')
  assert.deepEqual(target(link.hash), t)
  assert.deepEqual(target(new URL(tabLink({ api: 'example.beta' }, base)).hash), { api: 'example.beta' })
  assert.equal(tabLink({ facet: t.facet, built: { body: [] } }, base), undefined)
  assert.equal(tabLink({ url: 'https://elsewhere.test' }, base), undefined)
})
