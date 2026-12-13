import { test } from 'node:test'
import assert from 'node:assert/strict'
import { headerActions, href, pickerRows, scopedDestinations, projectAreas, scopedAreas, tabKey, target } from '../targets.js'

test('links carry only the type and wire value, including cross-facet inputs', () => {
  const link = { facet: 'example.notes', view: 'inspect', input: { type: 76, value: 'blue/#1', schema: {} } }
  const route = target(href(link, undefined, 'example.catalogue'))
  assert.deepEqual(route, { facet: link.facet, view: link.view, input: { type: 76, value: 'blue/#1' }, address: {} })
  assert.equal(tabKey('north', route), tabKey('north', link))
  assert.notEqual(tabKey('north', route), tabKey('south', route))
  assert.notEqual(tabKey('north', route), tabKey('north', { ...route, input: { value: 'blue/#1' } }))
})

test('local links use the issuing facet and reject malformed input', () => {
  const t = target(href({ view: 'entry', input: { value: 0 } }, undefined, 'example.journal'))
  assert.equal(t.facet, 'example.journal')
  assert.deepEqual(t.input, { value: 0 })
  assert.equal(target('#/?view=unknown'), undefined)
  assert.equal(target('#/?view=a:b&input=%7B'), undefined)
  assert.deepEqual(target('#/?api=example.entries'), { api: 'example.entries' })
  assert.notEqual(tabKey('', { place: 'a' }), tabKey('', { place: 'b' }))
})

test('withdrawing the last local section never substitutes an unfiltered hub section', () => {
  const group = 'Observations'
  const scoped = { scoped: true, nodes: [{ key: 'example.project:readings', group }] }
  const global = { scoped: false, nodes: [{ key: 'example.thermometer:list', group }] }
  const other = { scoped: false, nodes: [{ key: 'example.catalogue:tags' }] }
  const previous = projectAreas([scoped, other])
  assert.deepEqual(scopedAreas([other, global], previous), [other])
  assert.deepEqual(scopedAreas([other, scoped], previous), [other, scoped])
  assert.deepEqual(scopedAreas([other, global], new Set()), [other, global])
})

test('header buttons leave ambiguous, dangerous and extra commands in the named menu', () => {
  const commands = [{ icon: 'plus' }, { icon: 'plus' }, {}, { icon: 'trash', danger: true },
    { icon: 'edit' }, { icon: 'mail' }]
  const result = headerActions(commands)
  assert.deepEqual(result.buttons, [commands[0], commands[4]])
  assert.deepEqual(result.menu, [commands[1], commands[2], commands[3], commands[5]])
})

test('toolbar keeps the highlighted project on refresh and searches facet ids with paging last', () => {
  const items = [{ id: 'a', label: 'Notes', keywords: ['example.notes'], current: true },
    { id: '', label: 'All resources' }, { id: 'next', label: 'More', more: true }]
  assert.equal(pickerRows(items, '').index, 0)
  assert.equal(pickerRows(items, '', '').index, 1)
  assert.deepEqual(pickerRows(items, ' example.no ').rows.map(r => r.id), ['a', 'next'])
  assert.equal(pickerRows(items.slice(0, 2), 'xyz').index, -1)
})

test('a same-name tab from another scope never outranks the current place', () => {
  const tabs = [{ id: 'all', label: 'Notes' }, { id: 'north', scopeId: 'n', label: 'Notes' }]
  const places = [{ id: 'place', label: 'Notes' }]
  const ids = scope => pickerRows(scopedDestinations(scope, tabs, places), 'notes').rows.map(e => e.id)
  assert.deepEqual(ids('s'), ['place', 'all', 'north'])
  assert.deepEqual(ids('n'), ['north', 'place', 'all'])
  assert.deepEqual(ids(undefined), ['all', 'place', 'north'])
})
