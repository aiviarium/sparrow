import { test } from 'node:test'
import assert from 'node:assert/strict'
import { sectionUpdates } from '../updates.js'

test('a stream draws the latest list once and a folded or superseded section cannot paint', () => {
  const pending = new Map()
  const frames = {
    requestAnimationFrame(fn) { pending.set(0, fn); return 0 },
    cancelAnimationFrame(id) { pending.delete(id) },
  }
  const paint = () => {
    const next = pending.get(0)
    pending.clear()
    next()
  }
  let emit, stopped, active = true
  const shown = []
  const feed = sectionUpdates(send => {
    emit = entries => send({ entries, current: () => active })
    emit([])
    return { dispose() { stopped = true } }
  }, snapshot => shown.push(snapshot.entries), frames)
  emit(['east'])
  emit(['east', 'west'])
  paint()
  assert.deepEqual(shown, [['east', 'west']])
  emit(['late'])
  active = false
  paint()
  assert.equal(shown.length, 1)
  active = true
  emit(['closing'])
  feed.dispose()
  assert.ok(stopped)
  assert.equal(pending.size, 0)
})
