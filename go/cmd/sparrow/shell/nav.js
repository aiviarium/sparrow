// Navigation with no page in it (sparrow.views.navigation): the hub's merged
// nodes go in, and the tree of places, what each opens, the location text of
// where a person is and what the palette finds come out, as plain data. The web
// shell (app.js) draws them; an editor extension can draw them its own way.
//
// A node is {id, facet, kind, ...} as the hub serves it. A place is a node, or a
// thing of a collection node: {facet, node, key?}, where `key` is the thing's key.

import { carryState, choose, writeState, effectOf, kind, planView, plan, present, rolesOf, shape, thingType, typeAt, valueAt, words } from './view.js'

/** The key of a node among all of a navigation's (merging): its facet's name, `:` and its id. */
export const nodeKey = (facet, id) => `${facet}:${id}`

const push = (map, k, n) => map.set(k, [...(map.get(k) ?? []), n])
const byOrder = (a, b) => (a.order ?? 0) - (b.order ?? 0) || a.at - b.at

/**
 * The nodes of a navigation (node_tree) as what to walk: each with its `key` and its place in the listing, those `in` a
 * node by the node's key (`under`), those `for` a kind of thing by the facet's and the kind's (`forKind`), and the
 * `roots`, which have neither (and those `in` a node that isn't there), siblings in ascending `order`, then listing order.
 */
export function index(nodes) {
  const all = nodes.map((n, at) => ({ ...n, key: nodeKey(n.facet, n.id), at }))
  const byKey = new Map()
  for (const n of all) if (!byKey.has(n.key)) byKey.set(n.key, n)
  // A cycle can span facets. No node in or below it has a path from the root.
  const valid = new Map()
  for (const n of all) {
    const path = new Set()
    let p = n
    while (p && !valid.has(p) && !path.has(p)) {
      path.add(p)
      p = p.in && byKey.get(nodeKey(p.in.facet ?? p.facet, p.in.node))
    }
    const ok = !p || valid.get(p) === true
    for (const x of path) valid.set(x, ok)
  }
  for (const [k, n] of byKey) if (!valid.get(n)) byKey.delete(k)
  const under = new Map()
  const forKind = new Map()
  const roots = []
  for (const n of byKey.values()) {
    const parent = n.in && nodeKey(n.in.facet ?? n.facet, n.in.node)
    if (n.for) push(forKind, nodeKey(n.for.facet ?? n.facet, n.for.kind), n)
    else if (parent && parent !== n.key && byKey.has(parent)) push(under, parent, n)
    else roots.push(n)
  }
  for (const list of [roots, ...under.values(), ...forKind.values()]) list.sort(byOrder)
  return { all: [...byKey.values()], byKey, under, forKind, roots, memo: new Map() }
}

/** The title of a lister as a navigation names it (plain_title): its own title, or its name in words without its first word where that word gives it the effect `read`, the rest with its first letter upper-cased. */
export function plainTitle(me) {
  const [first, ...rest] = me.title.split(' ')
  return rest.length && effectOf(first) === 'read' ? rest.join(' ').replace(/^./u, (c) => c.toUpperCase()) : me.title
}

/** The key for looking up a node title from its view (node_titles). */
export function viewKey(n) {
  if (!n.open || n.open.url) return undefined
  const facet = n.open.facet ?? n.facet
  // Different instances often share the same home view title (node_titles).
  if (n.kind === 'area' && facet === n.facet && !n.open.view) return undefined
  return `${facet}:${n.open.view ?? ''}`
}

/** The title of a node (node_titles): its own, the facet's for its area, else the title of the view its `open` links to (in `m.viewTitles`, once read), its collection's lister's, or its facet's. */
export function titleOf(m, n) {
  const f = m.facets[n.facet]
  const lister = n.collection?.call && f?.methods[n.collection.call.method]
  return n.title ?? m.viewTitles?.get(viewKey(n)) ?? (lister ? plainTitle(lister) : f?.title ?? n.facet)
}

/** The collection a node holds, as a view's `collection` element plans it, with `held` the item at hand; a note where it doesn't resolve. */
export function collectionOf(m, n, held) {
  const f = m.facets[n.facet]
  return f && n.collection ? plan(m, f, [{ collection: n.collection }], held ? { item: held } : {})[0] : undefined
}

// What a collection node's things are, from the output of its lister alone: {thing, key}, the type of a thing and of its key.
const things = new WeakMap()
function thingsOf(m, n) {
  const hit = things.get(n)
  if (hit?.m === m) return hit.v
  const f = m.facets[n.facet]
  const me = f && n.collection?.call && f.methods[n.collection.call.method]
  const thing = me && thingType(m, me.output, n.collection.path)
  const path = thing && (n.collection.key ?? rolesOf(m, thing).id?.[0])
  const key = path && typeAt(m, thing, path)
  const t = thing && f.types[shape(m, thing)['x-sparrow-type']]
  const v = key && t ? { thing, key: key.schema, kind: words(t.name).toLowerCase().replaceAll(' ', '-') } : undefined
  things.set(n, { m, v })
  return v
}

/** The kind of the things a collection node holds (thing_kind): the thing view name of their struct, in its facet. */
export const kindOfNode = (m, n) => thingsOf(m, n)?.kind

/** The nodes under a place: those `in` a node, and for a thing of a collection node those `for` its kind. */
export function children(m, nav, node, thing = false) {
  if (!node) return nav.roots
  if (!thing) return nav.under.get(node.key) ?? []
  const k = kindOfNode(m, node)
  return (k && nav.forKind.get(nodeKey(node.facet, k))) || []
}

/**
 * The places of a location that stand: each {facet, node, key?, thing, siblings, held}, up to the first whose node doesn't
 * stand under the one before (under it, or for the kind of its thing), with `siblings` the nodes it was chosen among and `held` the
 * thing at hand of its node (node_thing), {schema, value}: the key of the nearest thing it stands under.
 */
export function walk(m, nav, places) {
  const chain = []
  let parent
  let held
  for (const p of places) {
    const node = nav.byKey.get(nodeKey(p.facet, p.node))
    const siblings = children(m, nav, parent?.node, parent?.thing)
    if (!node || !siblings.includes(node) || (p.key !== undefined && !kindOfNode(m, node))) break
    const here = parent?.thing ? { schema: thingsOf(m, parent.node).key, value: parent.key } : held
    chain.push({ ...p, node, thing: p.key !== undefined, siblings, held: here })
    held = here
    parent = chain.at(-1)
  }
  return chain
}

/** The thing at hand of the nodes under a place of a chain (node_thing): its own key for a thing, else the one its node stands under. */
export const heldUnder = (m, entry) => (entry.thing ? { schema: thingsOf(m, entry.node).key, value: entry.key } : entry.held)

/** Whether a place is a workspace (workspace): a node, or a thing of its collection, that a node of purpose `browse` stands under. */
export function isWorkspace(m, nav, node, thing) {
  return children(m, nav, node, thing).some((n) => n.purpose === 'browse')
}

/** The places a person sees: those of the deepest workspace they're in, or the root's (workspace_scope); `at` is its index in `chain` (-1 for the root), `nodes` what stands under it. */
export function scope(m, nav, chain) {
  let at = chain.length - 1
  while (at >= 0 && !isWorkspace(m, nav, chain[at].node, chain[at].thing)) at--
  return { at, nodes: at < 0 ? nav.roots : children(m, nav, chain[at].node, chain[at].thing) }
}

/** Other places at this step of the trail (workspace_scope). A thing switches only among keyed entries of its own list. */
export function siblingPlaces(m, c, entries = []) {
  if (c.thing) {
    const current = JSON.stringify(c.key)
    return entries.filter((e) => e.id != null && e.key !== current)
      .map((e) => ({ label: e.title, place: { facet: c.facet, node: c.node.id, key: e.id } }))
  }
  return c.siblings.filter((n) => n !== c.node)
    .map((n) => ({ label: titleOf(m, n), icon: n.icon, place: { facet: n.facet, node: n.id } }))
}

/** Nodes in sections by their `group`, those of one group together under it where the first of them stands (node_tree), the others with no heading. */
export function grouped(nodes) {
  const out = []
  for (const n of nodes) {
    const at = n.group ? out.find((s) => s.group === n.group) : out.at(-1)?.group ? undefined : out.at(-1)
    if (at) at.nodes.push(n)
    else out.push({ ...(n.group ? { group: n.group } : {}), nodes: [n] })
  }
  return out
}

/**
 * Nodes placed by their purpose (purposes): `home` is the page a workspace opens on and `main` the nodes to move through, the
 * `aside` operate and configure ones beside them, a node with no purpose counting as `operate`; at the root every node but the
 * `configure` ones is `main`, those apart, after the others.
 */
export function place(nodes, root) {
  if (root) return { main: nodes.filter((n) => n.purpose !== 'configure'), aside: nodes.filter((n) => n.purpose === 'configure') }
  return { home: nodes.find((n) => n.purpose === 'home'), main: nodes.filter((n) => n.purpose === 'browse'), aside: nodes.filter((n) => n.purpose !== 'home' && n.purpose !== 'browse') }
}

// What a node's view link opens, planned with `item` at hand, as a link node.
const linked = (m, f, link, item) => plan(m, f, [{ link }], item ? { item } : {})[0]

/**
 * What choosing a place opens (node_opens): `{facet, link}` for a view the hub opens, where the node's `open` names one;
 * `{facet, view, item}` for a view built here, a list of the things of a collection node, or the page of a thing that its
 * collection has no `open` for; and `{note}` where it doesn't resolve. `thing` is the thing of a collection node's place, whole;
 * `held` the thing at hand of the node.
 */
export function opens(m, nav, node, { thing, held } = {}) {
  const f = m.facets[node.facet]
  if (!f) return { note: `the facet ${node.facet} isn't there` }
  const make = (link, item) => {
    const l = linked(m, f, link, item)
    return l?.t === 'link' ? { facet: l.facet ?? node.facet, link: l } : { note: l?.text ?? 'the node opens nothing' }
  }
  if (thing) {
    const c = collectionOf(m, node, held)
    if (c?.t !== 'collection') return { note: c?.text ?? 'a collection that does not resolve' }
    const item = { schema: c.thing, value: thing }
    return node.collection.open ? make(node.collection.open, item) : { facet: node.facet, view: { title: titleOf(m, node), body: [{ record: {} }] }, item }
  }
  if (node.open) return make(node.open, held)
  if (node.kind === 'area') {
    for (const n of children(m, nav, node)) {
      const o = opens(m, nav, n, { held })
      if (!o.note) return o
    }
    return { note: `${titleOf(m, node)} has no place that opens a view` }
  }
  if (node.collection) return { facet: node.facet, view: { title: titleOf(m, node), body: [{ collection: node.collection }] }, item: held }
  return { note: `${titleOf(m, node)} opens nothing` }
}

/** Whether a link a person followed from a collection node's page is the one that node's things open, the place being then the thing's (`@key`): the node's `open` of the same view, of the facet's own. */
export function isThingLink(node, link) {
  const open = node.collection?.open
  return !!open && !open.facet && !open.url && (open.view ?? '') === (link.view ?? '') && (!link.facet || link.facet === node.facet)
}

// -- Badges (node_badges).

/** The call of a node's badge with `held`, the thing at hand of the node, as the method, its input and the path of what is drawn; or the problem. */
export function badgeCall(m, node, held) {
  const f = m.facets[node.facet]
  const call = node.badge?.call
  if (!f || !call) return undefined
  const [n] = plan(m, f, [{ show: { call } }], held ? { item: held } : {})
  return n?.t === 'show' ? { me: n.me, input: n.input, path: node.badge.path ?? [] } : { error: n?.text }
}

/** What a badge's result draws: an integer while it's above 0, an enum value in its tone and by its title where the tone isn't `neutral`; none otherwise. */
export function badgeOf(m, call, result) {
  const hit = typeAt(m, call.me.output, call.path)
  const v = hit && valueAt(m, call.me.output, result, call.path)
  if (v === undefined || v === null) return undefined
  const u = shape(m, hit.schema)
  if (kind(u) === 'number') return Number.isInteger(v) && v > 0 ? { text: String(v), tone: 'neutral', count: v } : undefined
  if (kind(u) === 'enum') {
    const tone = u['x-sparrow-tones']?.[v]
    return tone && tone !== 'neutral' ? { text: u['x-sparrow-titles']?.[v] ?? words(v), tone } : undefined
  }
  return undefined
}

// -- Location text (location_text).

// Every octet of the UTF-8 but the unreserved characters of RFC 3986.
const enc = (s) => encodeURIComponent(s).replace(/[!'()*]/g, (c) => '%' + c.charCodeAt(0).toString(16).toUpperCase())
const dec = (s) => {
  try { return decodeURIComponent(s) } catch { throw new Error("a name or value isn't percent-encoded text") }
}
const json = (s) => {
  const text = dec(s)
  try { return JSON.parse(text) } catch { throw new Error("a key, input or state value isn't JSON") }
}

/**
 * A location as text, the path and query of a URI: for each place `/`, its facet's name, `:` and its node's id, and for a
 * thing `@` and the JSON of its key; then `?view=` and the view shown, as `facet:name`, `&input=` and the JSON of its input,
 * and `&state.<name>=` and the JSON of each value of the view's state. The explorer of a facet, which no place is, is `?api=`.
 */
export function formatLocation({ places = [], view, state = {}, api } = {}) {
  const path = places.map((p) => `/${enc(p.facet)}:${enc(p.node)}${p.key === undefined ? '' : '@' + enc(JSON.stringify(p.key))}`).join('')
  const query = []
  if (api !== undefined) query.push(`api=${enc(api)}`)
  if (view) query.push(`view=${enc(view.facet)}:${enc(view.name ?? '')}`, ...(view.input === undefined ? [] : [`input=${enc(JSON.stringify(view.input))}`]))
  for (const [name, v] of Object.entries(state)) if (v !== undefined) query.push(`state.${enc(name)}=${enc(JSON.stringify(v))}`)
  return (path || '/') + (query.length ? '?' + query.join('&') : '')
}

/** A location from its text; the places up to one it can't read, with what it couldn't as `bad`. */
export function parseLocation(text) {
  const [path, query = ''] = text.replace(/^#/, '').split('?', 2)
  const out = { places: [], state: {} }
  try {
    if (path && !path.startsWith('/')) throw new Error('a location starts with `/`')
    for (const part of path === '/' || !path ? [] : path.slice(1).split('/')) {
      const [id, key] = part.split('@', 2)
      const at = id.indexOf(':')
      if (at < 1 || at === id.length - 1) throw new Error("a place needs a facet's name and a node id")
      out.places.push({ facet: dec(id.slice(0, at)), node: dec(id.slice(at + 1)), ...(key === undefined ? {} : { key: json(key) }) })
    }
    let input
    for (const pair of query.split('&').filter(Boolean)) {
      const [name, value = ''] = pair.split('=', 2)
      if (name === 'view') {
        const at = value.indexOf(':')
        if (at < 1) throw new Error("a view needs a facet's name and a colon")
        out.view = { facet: dec(value.slice(0, at)), name: dec(value.slice(at + 1)) }
      } else if (name === 'input') input = json(value)
      else if (name === 'api') out.api = dec(value)
      else if (name.startsWith('state.')) out.state = { ...out.state, [dec(name.slice(6))]: json(value) }
      else throw new Error(name + ' is no part of a location')
    }
    if (input !== undefined) {
      if (!out.view) throw new Error('`input` goes with a `view`')
      out.view.input = input
    }
  } catch (e) {
    out.bad = e.message
  }
  return out
}

// -- Finding places (palette).

/**
 * How well a query fits a text, from 0 (not at all): all its words start words of the text, or hold in it, or its letters
 * follow in order, the better the earlier and the closer; with the places in the text to mark.
 */
export function score(query, text) {
  const q = query.trim().toLowerCase()
  const t = text.toLowerCase()
  if (!q) return { score: 1, marks: [] }
  const at = t.indexOf(q)
  if (at >= 0) return { score: (at === 0 ? 100 : /\W/.test(t[at - 1]) ? 80 : 60) - Math.min(at, 20) / 2, marks: [[at, at + q.length]] }
  const marks = []
  let from = 0
  for (const w of q.split(/\s+/)) {
    const i = t.indexOf(w, from)
    if (i < 0) break
    marks.push([i, i + w.length])
    from = i + w.length
  }
  if (marks.length === q.split(/\s+/).length) return { score: 40, marks }
  const letters = []
  let k = 0
  for (const c of q.replace(/\s+/g, '')) {
    k = t.indexOf(c, k)
    if (k < 0) return { score: 0, marks: [] }
    letters.push([k, ++k])
  }
  return { score: 20 - Math.min(k - letters[0][0] - letters.length, 15), marks: letters }
}

/** Entries, {label, detail?, keywords?, facetTitle?, ...}, that a query finds, the best first (palette): by their labels, keywords and facets' titles, a find by the label better than one by the others; each with the `marks` in its label. */
export function rank(entries, query) {
  const found = []
  entries.forEach((e, i) => {
    const l = score(query, e.label)
    const others = [...(e.keywords ?? []), e.facetTitle ?? ''].map((x) => score(query, x).score)
    const s = Math.max(l.score * 1.5, ...others)
    if (s > 0) found.push({ ...e, marks: l.score ? l.marks : [], score: s - i / 10000 })
  })
  return found.sort((a, b) => b.score - a.score)
}

/** The view a node's page is, planned for its item at hand (opens): the plan of a view built here. */
export const planOpened = (m, o) => planView(m, m.facets[o.facet], o.view, undefined, undefined, o.item)

/** Project collections a focused client can read without opening any pages (destinations). */
export function projects(m, nav) {
  const found = []
  function visit(n, parents) {
    const path = [...parents, n]
    if (n.destination === 'project' && n.kind === 'collection' && kindOfNode(m, n)) {
      const c = collectionOf(m, n)
      if (c?.t === 'collection' && c.me?.effect === 'read' && c.me.idempotent) found.push(path)
    }
    for (const child of children(m, nav, n)) visit(child, path)
  }
  for (const n of nav.roots) visit(n, [])
  return found
}

// A bare main page is the fallback a facet gets for its methods. An authored
// place has a purpose, position, target, binding or other navigation of its own.
function placed(n) {
  return n.destination || n.entries || n.collection || n.files?.length || n.order !== undefined ||
    n.badge || n.opens || n.keywords?.length || (n.purpose && (n.group || n.purpose !== 'configure')) ||
    !n.open || n.open.view || n.open.facet || n.open.input || n.open.url
}

/** Project areas replace their hub peers. The original nodes carry the rest
 * of the tree and all bindings (sparrow.views.navigation.areas). */
export function areas(m, nav, project, held) {
  if (project && (nav.byKey.get(project.key) !== project || !kindOfNode(m, project))) return []
  const visible = nav.roots.filter((n) => !n.in && m.facets[n.facet])
  let roots = visible.filter(placed)
  if (!project && !roots.length) {
    // A service with derived navigation can still supply an ordinary keyed list.
    roots = visible.filter((n) => {
      if (n.kind !== 'area' || n.purpose) return false
      const browse = children(m, nav, n).filter((c) => c.purpose === 'browse')
      return browse.length === 1 && readable(collectionOf(m, browse[0]))
    })
  }
  const local = project ? children(m, nav, project, true).filter((n) => m.facets[n.facet]) : []
  const groups = new Set(local.map((n) => n.group).filter(Boolean))
  const peers = (n, item) => {
    const f = m.facets[n.facet]
    const link = n.open?.facet && linked(m, f, { facet: n.open.facet }, item)
    const target = link?.facet ?? n.facet
    return [nodeKey(target, n.id), ...(n.entries ? [nodeKey(target, n.entries)] : [])]
  }
  const replaced = new Set(local.flatMap((n) => peers(n, held)))
  const hub = project ? roots.filter((n) => n.destination !== 'project' && !groups.has(n.group) && !peers(n).some((k) => replaced.has(k))) : roots
  const memberKeys = (nodes) => {
    const ids = new Map()
    for (const n of nodes) if (n.group && (!ids.has(n.group) || n.key < ids.get(n.group))) ids.set(n.group, n.key)
    return ids
  }
  const ids = new Map([...memberKeys(local), ...memberKeys(roots)])
  const byGroup = new Map()
  const out = []
  for (const n of [...local, ...hub].sort(byOrder)) {
    let area = n.group && byGroup.get(n.group)
    if (!area) {
      area = { id: ids.get(n.group) ?? n.key, title: n.group || titleOf(m, n), nodes: [], scoped: !!n.for }
      out.push(area)
      if (n.group) byGroup.set(n.group, area)
    }
    area.icon ??= n.icon ?? m.facets[n.facet]?.icon
    area.nodes.push(n)
  }
  return out
}

function pageOf(m, f, view, input, old, sets, item) {
  const page = planView(m, f, view, input, undefined, item)
  if (!old && !sets.length) return page
  let state = carryState(m, old, page.state)
  for (const x of sets) if (state[x.name]) state = writeState(state, x.name, x.value)
  return planView(m, f, view, input, state, item)
}

// planView only keeps ids unique across the view, even for elements hidden by a condition.
function namedCollection(nodes, id) {
  for (const child of nodes) {
    if (child.id === id && child.t === 'collection') return child
    const inside = child.body ?? child.panes ?? child.tabs
    const hit = Array.isArray(inside) && namedCollection(inside, id)
    if (hit) return hit
  }
}

const readable = (c) => c?.t === 'collection' && c.key && c.me?.effect === 'read' && c.me.idempotent

// Neither paging nor a filter may overwrite a binding.
function overrides(c, path) {
  const overlaps = (p) => p && path.slice(0, p.length).every((v, i) => v === p[i])
  return [c.page?.token, c.query, ...c.filters.map((e) => e.path)].some(overlaps)
}

// A read is scoped by the assignment from the page input (or the thing
// itself for a built collection). An unrelated list must never take its place.
function inScope(m, c, path, held) {
  if (!path || (c.t === 'collection' && overrides(c, path))) return false
  const value = JSON.stringify(valueAt(m, c.me.input, c.input, path))
  return value === JSON.stringify(held.value) || value === JSON.stringify([held.value])
}

function sectionCollection(m, n, held, page) {
  const lists = page.body.filter((x) => x.t === 'collection')
  const c = n.entries !== undefined ? namedCollection(page.body, n.entries) : lists.length === 1 && lists[0]
  if (!readable(c)) return
  if (n.kind === 'collection') {
    const root = collectionOf(m, n, held)
    if (root?.me !== c.me || JSON.stringify([root.input, root.path, root.key]) !== JSON.stringify([c.input, c.path, c.key])) return
    if (n.collection.call.set?.some(({ to }) => overrides(c, to))) return
  }
  if (held) {
    const path = n.open ? c.scopePath : n.collection.call.set?.find((a) => a.from.item?.length === 0)?.to
    if (!inScope(m, c, path, held)) return
  }
  return c
}

const available = (a) => a.t === 'link' || ((a.t === 'action' || a.t === 'form') && a.enabled)

// Only ask for commands beside the list, never a record in another pane.
function commandReads(m, body, held, collection) {
  const reads = []
  function visit(nodes) {
    let contains = false
    for (const x of nodes) {
      if (x === collection) contains = true
      if (x.t === 'show' && x.me?.effect === 'read' && x.me.idempotent && !x.me.outStream && !x.me.download &&
          x.display?.each?.some((e) => e.form || e.action) && (!held || inScope(m, x, x.scopePath, held))) reads.push(x)
      const inside = x.body ?? x.panes ?? x.tabs
      if (!Array.isArray(inside)) continue
      const start = reads.length
      if (visit(inside)) contains = true
      else if (x.t === 'pane' || x.t === 'section') reads.length = start
    }
    return contains
  }
  visit(body)
  return reads
}

/** The commands a condition on an ordinary show result makes available. */
export function sectionActions(m, show, result) {
  const display = present(m, show.f, show.schema, result, show.display, show.at)
  return display.list ? [] : display.blocks.flatMap((b) => b.each.filter(available))
}

/** Resolve a section without depending on its destination tag or position in the tree. */
export function section(m, n, held, view, old, sets = []) {
  const owner = m.facets[n.facet]
  if (!owner || (n.for && !held) || (held && held.value == null)) return
  const built = !n.open && n.kind === 'collection' && n.collection
  const link = n.open && linked(m, owner, n.open, held)
  if (!built && (link?.t !== 'link' || link.url)) return
  const f = m.facets[link?.facet ?? n.facet]
  if (!f) return
  if (held && !built) {
    const set = n.open.input?.set
    if (!Array.isArray(set) || set.length !== 1 || set[0]?.to?.length !== 0 || set[0].from?.item?.length !== 0) return
    if (link.input?.value == null || !f.types[view.input] || kind(shape(m, f.types[view.input].ref)) !== kind(shape(m, held.schema))) return
  } else if (view.input !== undefined || link?.input) return
  const page = pageOf(m, f, view, link?.input, old, sets, built ? held : undefined)
  const collection = sectionCollection(m, n, held, page)
  const actions = [...page.actions, ...(collection?.commands ?? []), ...(collection?.add ? [collection.add] : [])]
    .filter(available)
  const reads = collection ? commandReads(m, page.body, held, collection) : []
  return { page, collection, actions, reads }
}

/** Open the current entry by its declared link, otherwise by single selection on its page. */
export function sectionEntry(collection, entries, entry) {
  if (entry.id == null || !entries.includes(entry)) return
  const { title, open } = entry
  if (open?.t === 'link') return { title, link: open }
  const { select } = collection
  if (select && !select.many) return { title, state: { [select.state]: choose(collection, entries, [entry]) } }
  return { title }
}

/** A plain page has no tree of its own. The opened view can still
 * supply an implicit collection where the host resolves one. */
export function directPage(m, nav, node, collection) {
  return node.kind !== 'collection' && !node.collection && node.entries === undefined && !children(m, nav, node).length && !collection
}

/** A direct leaf already gives the person the action of opening its exact target. */
export function sectionCommands(m, nav, node, held, actions) {
  const nested = children(m, nav, node)
  if (!nested.length || !actions.some((a) => a.t === 'link' && !a.url)) return actions
  const key = (facet, link) => JSON.stringify([link.facet ?? facet, link.view, link.input?.type, link.input?.value])
  const taken = new Set()
  for (const n of nested) {
    if (!n.open || !directPage(m, nav, n)) continue
    const { facet, link } = opens(m, nav, n, { held })
    if (link && !link.url) taken.add(key(facet, link))
  }
  const { facet } = opens(m, nav, node, { held })
  return actions.filter((a) => a.t !== 'link' || a.url || !taken.has(key(facet, a)))
}

/** A focused reader requires an explicit scoped binding. The reader chooses which uses it supports. */
export function destination(m, n, held, view, old, sets = []) {
  if (!n.destination || !n.entries || !n.for || n.kind !== 'page') return
  const d = section(m, n, held, view, old, sets)
  if (d?.collection) return d
}
