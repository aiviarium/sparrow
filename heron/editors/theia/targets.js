// Inputs in the location carry the wire value and optional type, never a schema.
import { formatLocation, parseLocation, rank } from '../../../go/cmd/sparrow/shell/nav.js'

export function href(link, from, facet) {
  if (link.url) return link.url
  const i = link.input
  const input = i?.type === undefined ? i?.value : { type: i.type, value: i.value }
  return '#' + formatLocation({ view: { facet: link.facet ?? facet, name: link.view, input } })
}

export function target(hash) {
  const { view, state, api, bad } = parseLocation(hash)
  if (bad) return
  if (api !== undefined) return { api }
  if (!view) return
  const i = view.input
  const input = i === undefined || (typeof i?.type === 'number' && Object.hasOwn(i, 'value') && Object.keys(i).length === 2) ? i : { value: i }
  return { facet: view.facet, view: view.name, input, address: state }
}

// A different project can open the same view with a local key of its own.
export const tabKey = (scope, t) => JSON.stringify([scope, t.facet, t.view, t.input?.type, t.input?.value, t.api, Object.keys(t.address ?? {}).length ? t.address : undefined, t.item?.value, t.place])

// A project may disappear from the caller's navigation during a refresh.
// Never replace it with an unscoped inventory until the person asks.
export function scopedAreas(groups, previous) {
  return groups.filter(area => area.scoped || !area.nodes.some(n => previous.has(n.group ?? n.key)))
}

export function projectAreas(groups) {
  return new Set(groups.filter(a => a.scoped).flatMap(a => a.nodes.map(n => n.group ?? n.key)))
}

// Iconless and ambiguous commands need a label. Bound the number of buttons
// so the place name stays visible in a narrow sidebar.
export function headerActions(commands) {
  const buttons = []
  const menu = []
  const used = new Set()
  for (const command of commands) {
    if (!command.icon || used.has(command.icon) || buttons.length >= 2 || command.menu || command.danger) menu.push(command)
    else {
      buttons.push(command)
      used.add(command.icon)
    }
  }
  return { buttons, menu }
}

// Keep a highlighted option across catalogue updates, including the empty
// key for the unscoped inventory. Typing starts at the best match.
export function pickerRows(items, query, previous) {
  const q = query.trim()
  const rows = q ? [...rank(items.filter(e => !e.more), q), ...items.filter(e => e.more)] : items
  const index = rows.findIndex(e => previous !== undefined ? e.id === previous : !q && e.current)
  return { rows, index: rows.length ? Math.max(0, index) : -1 }
}

// Search breaks ties in input order. Existing editors retain their binding
// when switching projects, even when the new project has a place of the same name.
export function scopedDestinations(scopeId, tabs, places) {
  return [...tabs.filter(t => t.scopeId === scopeId), ...places, ...tabs.filter(t => t.scopeId !== scopeId)]
}
