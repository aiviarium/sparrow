// What a 3.0 view does with its state, conditions, commands and patches, as messages: a document, a view and what a
// person does go in; the nodes drawn and the calls made come out (sparrow.views.state, .rendering).
import assert from 'node:assert/strict'
import { test } from 'node:test'
import {
  applyWrites, bulkOf, carryState, checkForm, choose, commands, describe, entriesOf, formInput, groupEntries, holds, initialState, isChosen, patchView, plan, planView, request, searchEntries, sortEntries, startValues, test as when, typeById, writeState,
} from '../view.js'
import { openapi } from './facet.mjs'

// The facet acme.desk: rows to list, pick, make, archive, delete and restore.
const m = describe(openapi([16, 'acme.desk', '1.0.0', [
  [3, 64, 'RowId', 6, {}],
  [0, 65, 'Row', [[0, 'id', 64, 0, {}], [1, 'title', 6, 0, {}], [2, 'weight', 3, 1, {}]], 0, {}],
  [0, 66, 'Rows', [[0, 'rows', [0, 65], 0, {}]], 0, {}],
  [0, 67, 'Pick', [[0, 'id', 64, 0, {}]], 0, {}],
  [0, 68, 'Make', [[0, 'title', 6, 0, {}], [1, 'note', 6, 1, {}]], 0, {}],
], [[0, 'Desk', [
  [0, 'list', 0, 66, [], 1, {}], [1, 'get', 67, 65, [], 1, {}], [2, 'make', 68, 65, [], 0, {}], [3, 'archive', 67, 0, [], 0, {}], [4, 'delete', 67, 0, [], 0, {}], [5, 'restore', 67, 0, [], 0, {}],
], {}]], [], null, [], {}]))
const f = m.facets['acme.desk']
const [LIST, GET, MAKE, ARCHIVE, DELETE, RESTORE] = [0, 1, 2, 3, 4, 5]
const ROW = f.types[65].ref
const rows = { rows: [{ id: 'r_1', title: 'Cheese', weight: 9 }, { id: 'r_2', title: 'Apples', weight: 3 }, { id: 'r_3', title: 'Bread' }] }
const text = (s) => ({ text: s })
const picked = { state: { name: 'picked' } }
const set = (to, from) => ({ to, from })

const masterDetail = {
  state: [{ name: 'picked', type: 64 }],
  body: [{ split: { panes: [
    { width: 'narrow', body: [{ collection: { id: 'rows', call: { method: LIST }, path: [0], select: { state: 'picked' } } }] },
    { body: [
      { record: { id: 'row', when: { holds: picked }, call: { method: GET, set: [set([0], picked)] } } },
      { text: { id: 'hint', when: { not: { holds: picked } }, text: 'Choose a row.' } },
    ] },
  ] } }],
}

test('a view holds state its elements read: the record beside a list is made only once a row is chosen, with the key chosen', () => {
  const view = planView(m, f, masterDetail)
  const [list, detail] = view.body[0].panes
  assert.deepEqual(detail.body.map((n) => n.t), ['text']) // nothing chosen: no record, so no call
  const [rowsNode] = list.body
  assert.deepEqual(rowsNode.select, { state: 'picked', many: false, value: undefined })
  // The person chooses r_2: the state is written with the key of the entry, and the elements that read it are drawn again.
  const entries = entriesOf(m, rowsNode, rows)
  const state = writeState(view.state, 'picked', choose(rowsNode, entries, [entries[1]]))
  const next = planView(m, f, masterDetail, undefined, state)
  const [, after] = next.body[0].panes
  assert.deepEqual(after.body.map((n) => n.t), ['record'])
  assert.equal(request(m, after.body[0].me, after.body[0].input).body, '{"id":"r_2"}')
  assert.equal(isChosen(next.body[0].panes[0].body[0], entries[1]), true)
  assert.equal(isChosen(next.body[0].panes[0].body[0], entries[0]), false)
  // The slots hold from one plan to the next, so a renderer finds the same element again: the list stays, the hint goes.
  assert.deepEqual(list.body.map((n) => n.slot), next.body[0].panes[0].body.map((n) => n.slot))
  assert.deepEqual([detail.body[0].slot, after.body[0].slot], ['text#hint', 'record#row'])
  assert.equal(list.body[0].sig, next.body[0].panes[0].body[0].sig) // the list itself said nothing new
})

test('a list that chooses several writes the keys in the order the entries stand', () => {
  const view = { state: [{ name: 'some', type: 64, many: true }], body: [{ collection: { call: { method: LIST }, path: [0], select: { state: 'some', many: true } } }] }
  const [c] = planView(m, f, view).body
  const entries = entriesOf(m, c, rows)
  assert.deepEqual(choose(c, entries, [entries[2], entries[0]]), ['r_1', 'r_3'])
  assert.equal(isChosen(c, entries[2], ['r_3']), true)
  // A state of the wrong type for the key is a note.
  assert.equal(planView(m, f, { state: [{ name: 'some', type: 6 }], body: [{ collection: { call: { method: LIST }, path: [0], select: { state: 'some' } } }] }).body[0].t, 'collection') // a String is a RowId's type
  assert.equal(planView(m, f, { state: [{ name: 'some', type: 2 }], body: [{ collection: { call: { method: LIST }, path: [0], select: { state: 'some' } } }] }).body[0].t, 'note')
  assert.equal(planView(m, f, { body: [{ collection: { call: { method: LIST }, path: [0], select: { state: 'none' } } }] }).body[0].t, 'note') // an undeclared state
})

test('state starts from its initial, a literal or a part of the input, and what does not resolve is a note in place of the view', () => {
  const [n] = [{ state: [{ name: 'tab', type: 6, initial: { value: text('logs') } }, { name: 'mode', type: 6 }], body: [] }]
  const init = initialState(m, f, n)
  assert.equal(init.state.tab.value, 'logs')
  assert.equal(init.state.mode.value, undefined)
  assert.equal(initialState(m, f, { state: [{ name: 'Bad', type: 6 }], body: [] }).error !== undefined, true) // a name outside the grammar
  assert.equal(initialState(m, f, { state: [{ name: 'a', type: 6 }, { name: 'a', type: 6 }], body: [] }).error !== undefined, true) // twice
  assert.equal(initialState(m, f, { state: [{ name: 'a', type: 99 }], body: [] }).error !== undefined, true) // no such type
  assert.equal(initialState(m, f, { state: [{ name: 'a', type: 1, initial: { value: text('x') } }], body: [] }).error !== undefined, true) // a literal that doesn't read as a Bool
  assert.equal(planView(m, f, { state: [{ name: 'a', type: 99 }], body: [{ text: text('x') }] }).body[0].t, 'note')
  assert.equal(typeById(f, 6).type, 'string')
})

test('state is kept across a new view of the same name and type, and dropped otherwise', () => {
  const old = { a: { schema: typeById(f, 6), many: false, value: 'kept' }, b: { schema: typeById(f, 6), many: false, value: 'gone' } }
  const next = { a: { schema: typeById(f, 6), many: false }, b: { schema: typeById(f, 2), many: false }, c: { schema: typeById(f, 6), many: false } }
  assert.deepEqual(Object.entries(carryState(m, old, next)).map(([k, v]) => [k, v.value]), [['a', 'kept'], ['b', undefined], ['c', undefined]])
})

test('a condition holds, compares, negates and joins the values at hand', () => {
  const st = initialState(m, f, { state: [{ name: 'tab', type: 6, initial: { value: text('logs') } }, { name: 'n', type: 2, initial: { value: { int: 5 } } }, { name: 'none', type: 6 }, { name: 'ids', type: 64, many: true }], body: [] }).state
  const at = { state: st }
  const t = (c) => when(m, c, at)
  const tab = { state: { name: 'tab' } }
  assert.deepEqual([t({ holds: tab }), t({ holds: { state: { name: 'none' } } }), t({ holds: { state: { name: 'ids' } } })], [true, false, false])
  assert.equal(t({ compare: { source: tab, value: text('logs') } }), true)
  assert.equal(t({ compare: { source: tab, op: 'less', value: text('metrics') } }), true) // by code points
  assert.equal(t({ compare: { source: { state: { name: 'n' } }, op: 'greater', value: text('4') } }), true) // the literal is converted to the value's type
  assert.equal(t({ compare: { source: { state: { name: 'n' } }, value: { int: 5 } } }), true)
  assert.equal(t({ compare: { source: { state: { name: 'none' } }, value: text('') } }), false) // an absent value is none
  assert.deepEqual([t({ not: { holds: tab } }), t({ all: [] }), t({ any: [] }), t({ all: [{ holds: tab }, { not: { holds: { state: { name: 'none' } } } }] }), t({ any: [{ holds: { state: { name: 'none' } } }, { holds: tab }] })], [false, true, false, true, true])
  assert.equal(holds(m, typeById(f, 1), false), false)
  assert.equal(holds(m, typeById(f, 2), 0), true)
  assert.throws(() => t({ holds: { state: { name: 'nope' } } })) // a state that isn't there doesn't resolve
  assert.throws(() => t({ compare: { source: { state: { name: 'n' } }, value: text('x') } })) // a literal that doesn't read as the value's type
  assert.throws(() => t({ holds: { item: [0] } })) // no item at hand
})

test('an element whose condition is false is left out, with every element it holds and the calls they make; one that does not resolve is a note in its place', () => {
  const body = [
    { section: { id: 'a', when: { holds: picked }, body: [{ show: { call: { method: LIST } } }] } },
    { text: { text: 'always' } },
    { text: { when: { holds: { state: { name: 'nope' } } }, text: 'never resolves' } },
  ]
  const view = planView(m, f, { state: [{ name: 'picked', type: 64 }], body })
  assert.deepEqual(view.body.map((n) => [n.t, n.slot]), [['text', 'text~0'], ['note', 'text~1']]) // the unconditional text keeps its place
})

test('a form is drawn where it stands only where it is the purpose of its view, and otherwise as a button that opens a dialog', () => {
  const make = { form: { call: { method: MAKE } } }
  assert.equal(planView(m, f, { body: [make, { collection: { call: { method: LIST }, path: [0] } }] }).body[0].present, 'dialog')
  assert.equal(planView(m, f, { body: [make] }).body[0].present, 'inline')
  assert.equal(planView(m, f, { body: [{ notice: { tone: 'info', text: 'Make a row.' } }, make, text('x') && { text: { text: 'x' } }] }).body[1].present, 'inline')
  assert.equal(planView(m, f, { body: [{ form: { call: { method: MAKE }, present: 'sheet' } }] }).body[0].present, 'sheet') // what the view says
  assert.equal(planView(m, f, { body: [make, make] }).body[0].present, 'dialog') // two forms: neither is its purpose
})

test('a form with steps asks its entries step by step, and checks the step it is on', () => {
  const [form] = plan(m, f, [{ form: { call: { method: MAKE }, present: 'dialog', summary: 'A new row.', submit: 'Make it', steps: [{ title: 'What', fields: [{ path: [0] }] }, { title: 'More', summary: 'If any.', fields: [{ path: [1], placeholder: 'Anything' }] }] } }])
  assert.deepEqual([form.summary, form.submit, form.steps.map((s) => [s.title, s.entries.map((e) => e.name)])], ['A new row.', 'Make it', [['What', ['title']], ['More', ['note']]]])
  assert.equal(form.entries[1].placeholder, 'Anything')
  assert.deepEqual(form.entries.map((e) => e.step), [0, 1])
  assert.deepEqual(checkForm(m, form, {}, 0).map((x) => x.at), [['Title']]) // the first step needs a title
  assert.deepEqual(checkForm(m, form, { title: 'x' }, 0), [])
  assert.deepEqual(checkForm(m, form, { title: 'x' }), []) // the optional note may stay unset
  assert.equal(request(m, form.me, formInput(m, form, { title: 'x', note: 'y' })).body, '{"title":"x","note":"y"}')
})

test('an entry is asked only while its condition is true, starts from the state it is bound to and fills a choice from the values given', () => {
  const view = planView(m, f, {
    state: [{ name: 'quick', type: 1 }, { name: 'draft', type: 6, initial: { value: text('Untitled') } }],
    body: [{ form: { present: 'inline', call: { method: MAKE }, fields: [
      { path: [0], state: 'draft', choices: [{ value: text('Untitled') }, { value: text('Plan'), label: 'A plan' }] },
      { path: [1], when: { not: { holds: { state: { name: 'quick' } } } } },
    ] } }],
  })
  const [form] = view.body
  assert.deepEqual(form.entries.map((e) => [e.name, e.state, e.control]), [['title', 'draft', 'choice'], ['note', undefined, 'text']])
  assert.deepEqual(form.entries[0].choices, [{ value: 'Untitled', label: 'Untitled', icon: undefined }, { value: 'Plan', label: 'A plan', icon: undefined }])
  assert.deepEqual(startValues(m, form), { title: 'Untitled' })
  const quick = planView(m, f, { state: [{ name: 'quick', type: 1 }], body: [{ form: { call: { method: MAKE }, fields: [{ path: [0] }, { path: [1], when: { not: { holds: { state: { name: 'quick' } } } } }] } }] })
  assert.deepEqual(quick.body[0].entries.map((e) => e.name), ['title', 'note'])
  const on = planView(m, f, { state: [{ name: 'quick', type: 1 }], body: [{ form: { call: { method: MAKE }, fields: [{ path: [0] }, { path: [1], when: { not: { holds: { state: { name: 'quick' } } } } }] } }] }, undefined, writeState(quick.state, 'quick', true))
  assert.deepEqual(on.body[0].entries.map((e) => e.name), ['title'])
  // An entry bound to a state of another type is a note.
  assert.equal(planView(m, f, { state: [{ name: 'n', type: 2 }], body: [{ form: { call: { method: MAKE }, fields: [{ path: [0], state: 'n' }] } }] }).body[0].t, 'note')
})

test('an action with no call writes state when it is pressed, and one with a call once it succeeds, from its result', () => {
  const st = initialState(m, f, { state: [{ name: 'tab', type: 6 }, { name: 'picked', type: 64 }], body: [] }).state
  const [tab] = commands(m, f, [{ action: { label: 'Logs', write: [{ state: 'tab', from: { value: text('logs') } }] } }], { state: st })
  assert.deepEqual([tab.t, tab.me, tab.label], ['action', undefined, 'Logs'])
  assert.equal(applyWrites(m, st, tab.write, tab.at).state.tab.value, 'logs')
  const [make] = commands(m, f, [{ form: { call: { method: MAKE }, write: [{ state: 'picked', from: { item: [0] } }] } }], { state: st })
  const after = applyWrites(m, st, make.write, { ...make.at, item: { schema: make.me.output, value: { id: 'r_9', title: 'New' } } })
  assert.equal(after.state.picked.value, 'r_9')
  assert.equal(applyWrites(m, after.state, [{ state: 'picked' }]).state.picked.value, undefined) // a write with no `from` unsets
  // A write to a state the view doesn't declare, or from a value of another type, is a note.
  assert.equal(commands(m, f, [{ action: { label: 'x', write: [{ state: 'nope', from: { value: text('a') } }] } }], { state: st })[0].t, 'note')
  assert.equal(commands(m, f, [{ action: { label: 'x', write: [{ state: 'picked', from: { value: { bool: true } } }] } }], { state: st })[0].t, 'note')
  assert.equal(commands(m, f, [{ action: { write: [] } }], { state: st })[0].t, 'note') // no call, no label
})

test('a command weighs as it says, or as its method does; menu and enabled and undo are kept, and a danger one with nothing to undo it asks first', () => {
  const at = { item: { schema: ROW, value: { id: 'r_1', title: 'Cheese' } }, state: initialState(m, f, { state: [{ name: 'busy', type: 1 }], body: [] }).state }
  const onRow = [set([0], { item: [0] })]
  const [a, b, c, d] = commands(m, f, [
    { action: { call: { method: DELETE, set: onRow }, menu: true } },
    { action: { call: { method: DELETE, set: onRow }, undo: { method: RESTORE, set: onRow } } },
    { action: { call: { method: ARCHIVE, set: onRow }, emphasis: 'primary', enabled: { not: { holds: { state: { name: 'busy' } } } } } },
    { action: { call: { method: ARCHIVE, set: onRow }, enabled: { holds: { state: { name: 'busy' } } } } },
  ], at)
  assert.deepEqual([a.emphasis, a.menu, a.confirm], ['danger', true, 'Delete: Cheese?'])
  assert.deepEqual([b.confirm, b.undo.me.name, request(m, b.undo.me, b.undo.input).body], [undefined, 'restore', '{"id":"r_1"}']) // one press, undone with another
  assert.deepEqual([c.emphasis, c.enabled, d.enabled], ['primary', true, false])
})

test('a collection with bulk commands makes each once for each thing chosen, in the order the entries stand', () => {
  const [c] = planView(m, f, { body: [{ collection: { call: { method: LIST }, path: [0], bulk: [{ action: { call: { method: ARCHIVE, set: [set([0], { item: [0] })] } } }] } }] }).body
  const entries = entriesOf(m, c, rows)
  const [archive] = bulkOf(m, c, [entries[0], entries[2]])
  assert.deepEqual(archive.each.map((n) => request(m, n.me, formInput(m, n, {})).body), ['{"id":"r_1"}', '{"id":"r_3"}'])
  assert.deepEqual(bulkOf(m, c, []), [])
})

test('entries are searched by their titles, sorted by the order chosen with those without a value last, and grouped under a heading for each value', () => {
  const view = planView(m, f, { body: [{ collection: { call: { method: LIST }, path: [0], search: true, sort: [{ path: [2], descending: true }, { path: [1] }], group: [2] } }] })
  const [c] = view.body
  const entries = entriesOf(m, c, rows)
  assert.equal(c.search, true)
  assert.deepEqual(searchEntries(entries, ' APP ').map((e) => e.id), ['r_2'])
  assert.deepEqual(sortEntries(m, c, entries, 0).map((e) => e.id), ['r_1', 'r_2', 'r_3']) // the greatest weight first, none last
  assert.deepEqual(sortEntries(m, c, entries, 1).map((e) => e.id), ['r_2', 'r_3', 'r_1']) // by title
  assert.deepEqual(sortEntries(m, c, entries).map((e) => e.id), ['r_1', 'r_2', 'r_3']) // as they came
  assert.deepEqual(c.sorts.map((s) => [s.label, s.descending]), [['Weight', true], ['Title', false]])
  assert.deepEqual(groupEntries(c, entries).map((g) => [g.value, g.entries.map((e) => e.id)]), [[9, ['r_1']], [3, ['r_2']], [undefined, ['r_3']]])
  assert.equal(planView(m, f, { body: [{ collection: { call: { method: LIST }, path: [0], sort: [{ path: [9] }] } }] }).body[0].t, 'note') // a sort that leads nowhere
})

test('elements of the layouts resolve to nodes: stack, grid, card, menu, divider, icon, media and input', () => {
  const view = planView(m, f, {
    state: [{ name: 'q', type: 6 }],
    body: [
      { stack: { axis: 'horizontal', body: [{ icon: { name: 'star', tone: 'positive', label: 'Starred' } }, { divider: { label: 'or' } }] } },
      { grid: { columns: 3, body: [{ text: { text: 'a' } }] } },
      { card: { title: 'Card', open: { view: 'row' }, actions: [{ menu: { label: 'More', items: [{ action: { call: { method: ARCHIVE, set: [set([0], { value: text('r_1') })] } } }] } }], body: [] } },
      { media: { url: { value: text('https://example.org/a.png') }, alt: 'A picture', size: 'banner' } },
      { media: { url: { value: text('javascript:alert(1)') }, alt: 'Nothing' } },
      { input: { state: 'q', label: 'Find', placeholder: 'Type' } },
    ],
  })
  const [stack, grid, card, img, bad, input] = view.body
  assert.deepEqual([stack.axis, stack.body.map((n) => n.t), stack.body[0].tone], ['horizontal', ['icon', 'divider'], 'positive'])
  assert.deepEqual([grid.columns, grid.tile], [3, 'narrow'])
  assert.deepEqual([card.open.view, card.actions[0].t, card.actions[0].items[0].t], ['row', 'menu', 'action'])
  assert.deepEqual([img.url, img.kind, img.size, bad.url, bad.alt], ['https://example.org/a.png', 'image', 'banner', undefined, 'Nothing'])
  assert.deepEqual([input.t, input.label, input.control, input.value], ['input', 'Find', 'text', undefined])
  assert.deepEqual(plan(m, f, [{ link: { url: { value: text('https://example.org') }, label: 'Docs' } }, { link: { url: { value: text('javascript:alert(1)') }, label: 'Bad' } }]).map((n) => [n.t, n.url]), [['link', 'https://example.org/'], ['text', undefined]])
})

test('a patch changes the view as the vectors say, in order, and skips what names nothing', () => {
  const old = { body: ['a', 'b', 'c'].map((id, i) => ({ text: { id, text: ['One', 'Two', 'Three'][i] } })) }
  const patch = [
    { remove: 'b' }, { replace: { text: { id: 'c', text: 'Three!' } } },
    { insert: { before: 'a', elements: [{ text: { id: 'x', text: 'Zero' } }] } }, { insert: { elements: [{ text: { id: 'y', text: 'Four' } }, { text: { id: 'z', text: 'Five' } }] } },
  ]
  const { view, skipped } = patchView(old, patch)
  assert.deepEqual(view.body.map((e) => [e.text.id, e.text.text]), [['x', 'Zero'], ['a', 'One'], ['c', 'Three!'], ['y', 'Four'], ['z', 'Five']])
  assert.equal(skipped, 0)
  assert.equal(old.body.length, 3) // the view drawn is not changed in place
  const skips = patchView(view, [{ remove: 'nope' }, { replace: { text: { text: 'no id' } } }, { insert: { into: 'nope', elements: [] } }, { insert: { before: 'nope', elements: [] } }, { set: { name: 'unknown' } }, { remove: 'a' }])
  assert.deepEqual([skips.skipped, skips.view.body.length], [5, 4])
})

test('a patch reaches into containers, tabs and panes, but not the templates of a collection', () => {
  const view = {
    state: [{ name: 'step', type: 3 }, { name: 'tags', type: 6, many: true }],
    body: [
      { section: { id: 'steps', title: 'Steps', body: [{ notice: { id: 'one', tone: 'info', text: 'One' } }] } },
      { tabs: { id: 't', tabs: [{ id: 'logs', title: 'Logs', body: [{ text: { id: 'line', text: 'x' } }] }] } },
      { split: { id: 's', panes: [{ id: 'left', body: [{ text: { id: 'l', text: 'L' } }] }] } },
      { collection: { call: { method: LIST }, actions: [{ action: { id: 'row-action', call: { method: ARCHIVE } } }] } },
    ],
  }
  const { view: v, sets, skipped } = patchView(view, [
    { insert: { into: 'steps', elements: [{ notice: { id: 'two', tone: 'info', text: 'Two' } }] } },
    { insert: { into: 't', elements: [{ section: { id: 'more', title: 'More', body: [] } }] } },
    { insert: { into: 'left', before: 'l', elements: [{ text: { id: 'k', text: 'K' } }] } },
    { remove: 'line' },
    { replace: { action: { id: 'row-action', call: { method: DELETE } } } }, // a template: no patch reaches it
    { set: { name: 'step', value: { type: 3, value: 3 } } },
    { set: { name: 'step', value: { type: 6, value: 'x' } } }, // another type than the state's
    { set: { name: 'tags', value: { type: 6, value: ['a', 'b'] } } },
    { set: { name: 'tags' } },
  ])
  assert.deepEqual(v.body[0].section.body.map((e) => e.notice.id), ['one', 'two'])
  assert.deepEqual(v.body[1].tabs.tabs.map((t) => [t.id, t.body.length]), [['logs', 0], ['more', 0]])
  assert.deepEqual(v.body[2].split.panes[0].body.map((e) => e.text.id), ['k', 'l'])
  assert.deepEqual([skipped, sets], [2, [{ name: 'step', value: 3 }, { name: 'tags', value: ['a', 'b'] }, { name: 'tags', value: undefined }]])
})
