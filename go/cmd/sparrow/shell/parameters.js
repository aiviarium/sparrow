// Adapt a map entry to a selected struct without losing unknown values on edit.
// Both editor hosts supply their own field factory. A switch keeps each facet's
// draft separate, even when two facets declare the same field names.
import { pack, unpack } from './view.js'

export function parameterField(plan, source, initial, make) {
  const el = document.createElement('div')
  el.className = plan.variants ? 'parameters variants' : 'parameters'
  const drafts = new Map()
  const original = source ? source.get() : plan.fixed
  let lastFallback
  const select = () => {
    const facet = source ? source.get() : plan.fixed
    const match = plan.alternatives.find((a) => a.facet === facet)
    const start = facet === original ? initial : undefined
    if (!start && ((!facet && source) || (plan.variants && !match))) {
      el.replaceChildren()
      return { get: () => undefined }
    }
    if (!drafts.has(facet)) {
      const values = match && unpack(match.tags, start)
      if (values) {
        const input = make(match.schema, values)
        drafts.set(facet, { el: input.el, get: () => pack(match.tags, input.get()) })
      } else {
        // Typing a long key should not retain one fallback form per keystroke.
        if (lastFallback !== undefined) drafts.delete(lastFallback)
        lastFallback = facet
        drafts.set(facet, make(undefined, start))
      }
    }
    const current = drafts.get(facet)
    if (el.firstChild !== current.el) el.replaceChildren(current.el)
    return current
  }
  select()
  source?.el.addEventListener('change', select)
  source?.el.addEventListener('input', select)
  return { el, plain: true, blank: true, get: () => select().get() }
}
