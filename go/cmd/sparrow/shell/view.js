// What the shell decides, with no page in it (sparrow.views.rendering): the
// hub's OpenAPI document, a view and what a person does go in; what to draw
// and which calls to make come out. app.js draws it and makes the calls.
//
// A view names methods, types and fields by id. The document carries them as
// x-sparrow-method, x-sparrow-type and x-sparrow-tags, and the JSON Schema
// of every type says the rest. A facet's tag also says its version, title,
// icon and views, a method whether it is idempotent, and an enum the titles
// of its values (sparrow.bridges.http.openapi).

/** A name in words (sparrow.views.descriptions.name_in_words). */
export function words(name) {
  const ws = []
  let cur = ''
  const cs = [...name]
  const up = (c) => c !== c.toLowerCase()
  const low = (c) => c !== c.toUpperCase()
  cs.forEach((c, i) => {
    if ('_-.'.includes(c)) {
      if (cur) ws.push(cur)
      cur = ''
      return
    }
    if (up(c) && cur) {
      const p = cur.at(-1)
      if (low(p) || (p >= '0' && p <= '9') || (up(p) && low(cs[i + 1] ?? ''))) {
        ws.push(cur)
        cur = ''
      }
    }
    cur += c
  })
  if (cur) ws.push(cur)
  const s = ws.join(' ').toLowerCase()
  return s && s[0].toUpperCase() + s.slice(1)
}

/**
 * What the document says of each facet the caller sees: its methods by
 * MethodId, each with the schema of its input and output, and its types by
 * TypeId.
 */
export function describe(doc) {
  const schemas = doc.components?.schemas ?? {}
  const facets = {}
  for (const t of doc.tags ?? []) {
    facets[t.name] = {
      name: t.name, description: t.description, version: t['x-sparrow-version'], title: t['x-sparrow-title'] ?? t.name, icon: t['x-sparrow-icon'],
      own: !!t['x-sparrow-own-views'], provider: t['x-sparrow-views-provider'], views: t['x-sparrow-views'], methods: {}, types: {},
    }
  }
  for (const [key, schema] of Object.entries(schemas)) {
    const name = key.slice(0, key.lastIndexOf('.'))
    const f = Object.values(facets).find((x) => x.name.replaceAll('/', '_') === name)
    if (f && schema['x-sparrow-type'] !== undefined) f.types[schema['x-sparrow-type']] = { name: key.slice(name.length + 1), schema }
  }
  for (const [path, item] of Object.entries(doc.paths ?? {})) {
    const op = item.post
    const f = op && facets[op.tags?.[0]]
    if (!f || op['x-sparrow-method'] === undefined) continue
    const body = op.requestBody?.content ?? {}
    const ok = Object.entries(op.responses ?? {}).find(([code]) => code.startsWith('2'))?.[1].content ?? {}
    const id = op['x-sparrow-method']
    f.methods[id] = {
      id, path,
      name: op.operationId.slice(f.name.length + 1),
      title: op.summary,
      description: op.description,
      idempotent: !!op['x-sparrow-idempotent'],
      input: (body['application/x-ndjson'] ?? body['application/json'])?.schema ?? { type: 'null' },
      inStream: !!body['application/x-ndjson'],
      output: (ok['application/x-ndjson'] ?? ok['application/json'])?.schema ?? { type: 'null' },
      outStream: !!ok['application/x-ndjson'],
    }
  }
  return { title: doc.info?.title, schemas, facets }
}

// -- Finding a facet and a view.

/**
 * The facets to list for a filter, in groups by the dotted prefix of their
 * names (their name up to the last dot, none for a name without one): the
 * group of no prefix first, then by prefix, each group's facets by name.
 * A facet matches where its name, title or description holds the filter.
 */
export function groups(m, filter = '') {
  const q = filter.trim().toLowerCase()
  const by = new Map()
  for (const f of Object.values(m.facets)) {
    if (q && !`${f.name}\n${f.title}\n${f.description ?? ''}`.toLowerCase().includes(q)) continue
    const prefix = f.name.slice(0, Math.max(f.name.lastIndexOf('.'), 0))
    by.set(prefix, [...(by.get(prefix) ?? []), f.name])
  }
  const order = (a, b) => (a < b ? -1 : a > b ? 1 : 0)
  return [...by].sort((a, b) => order(a[0], b[0])).map(([prefix, names]) => ({ prefix, names: names.sort(order) }))
}

/** What the fragment of an address names (sparrow.views.rendering.finding.address): the facet, the view, the view's input and whether the explorer is open. */
export function routeOf(hash) {
  const p = new URLSearchParams(hash.replace(/^#/, ''))
  const route = { facet: p.get('facet') ?? '', view: p.get('view') ?? '', api: p.has('api') }
  try {
    const i = JSON.parse(p.get('input'))
    if (Number.isInteger(i?.type)) route.input = { type: i.type, value: i.value }
  } catch { /* no input, or none that reads */ }
  return route
}

/** The fragment that names a route; routeOf reads it back. */
export function hashOf({ facet, view, input, api }) {
  const p = new URLSearchParams()
  if (facet) p.set('facet', facet)
  if (view) p.set('view', view)
  if (input) p.set('input', JSON.stringify({ type: input.type, value: input.value }))
  if (api) p.set('api', '')
  return '#' + p
}

/**
 * The explorer of a facet (sparrow.views.rendering.finding.explorer_view): a
 * view with a group for each method, in MethodId order, holding its
 * description and the element a derived view has for it: a show of an
 * idempotent method with nothing to fill, an action where the input is unit,
 * and otherwise a form.
 */
export function explorer(m, f) {
  const body = Object.values(f.methods).sort((a, b) => a.id - b.id).map((me) => {
    const call = { call: { method: me.id } }
    const k = kind(shape(m, me.input))
    const nothing = !me.inStream && (k === 'unit' || (k === 'struct' && !shape(m, me.input).required?.length))
    const element = me.idempotent && nothing ? { show: call } : k === 'unit' ? { action: call } : { form: call }
    return { group: { title: me.title, body: [...(me.description ? [{ text: me.description }] : []), element] } }
  })
  return { body }
}

// -- Types, from JSON Schema.

const deref = (m, s) => {
  while (s?.$ref) {
    const { $ref, 'x-sparrow-type': _, ...rest } = s
    s = { ...m.schemas[$ref.split('/').pop()], ...rest }
  }
  return s
}

/** The type a schema stands for, its aliases and optional passed through. */
export function shape(m, s) {
  for (;;) {
    s = deref(m, s)
    const any = s?.anyOf
    if (any?.length !== 2 || !any.some((x) => x.type === 'null')) return s ?? {}
    s = any.find((x) => x.type !== 'null')
  }
}

export function kind(s) {
  if (s.oneOf) return 'union'
  if (s.enum) return 'enum'
  switch (s.type) {
    case 'null': return 'unit'
    case 'boolean': return 'bool'
    case 'integer': case 'number': return 'number'
    case 'string': return s.contentEncoding === 'base64' ? 'bytes' : 'text'
    case 'array': return s.items?.prefixItems ? 'map' : 'list'
    case 'object': return s['x-sparrow-tags'] ? 'struct' : s.additionalProperties ? 'map' : 'dynamic'
  }
  return 'any'
}

/** The fields of a struct or the variants of a union, in tag order: [name, tag, schema]. */
export function members(m, s) {
  const u = shape(m, s)
  const at = (name) => (u.oneOf ? u.oneOf.find((v) => name in v.properties).properties[name] : u.properties[name])
  return Object.entries(u['x-sparrow-tags'] ?? {}).sort((a, b) => a[1] - b[1]).map(([name, tag]) => [name, tag, at(name)])
}

/** The title of a field, a variant or a value: its own, or its name in words. */
export const title = (s, name) => s?.title ?? words(name)

/** The title of an enum's value: the document's, or else its name in words. */
export const valueTitle = (u, v) => u['x-sparrow-titles']?.[v] ?? words(v)

const step = (m, s, tag) => {
  const hit = members(m, s).find((x) => x[1] === tag)
  return hit && { name: hit[0], schema: hit[2] }
}

/** The type a path reaches from a type, and the names it passes; undefined where it leads nowhere. */
export function typeAt(m, s, path = []) {
  const names = []
  for (const tag of path) {
    const st = step(m, s, tag)
    if (!st) return undefined
    names.push(st.name)
    s = st.schema
  }
  return { schema: s, names }
}

/** The part of a value a path reaches; undefined where it is absent. */
export function valueAt(m, s, v, path = []) {
  for (const tag of path) {
    const st = step(m, s, tag)
    if (!st || v === null || typeof v !== 'object') return undefined
    v = v[st.name]
    s = st.schema
  }
  return v ?? undefined
}

// A path's part set in a copy of a value, the structs and variants on the way made.
function setAt(m, s, base, path, value) {
  if (!path.length) return value
  const st = step(m, s, path[0])
  const out = shape(m, s).oneOf ? {} : { ...base }
  out[st.name] = setAt(m, st.schema, out[st.name], path.slice(1), value)
  return out
}

// Two types are the same where their JSON forms are.
function sig(m, s) {
  const u = shape(m, s)
  const k = kind(u)
  if (k === 'struct' || k === 'union' || k === 'enum') return u['x-sparrow-type'] ?? JSON.stringify(u)
  if (k === 'list') return '[' + sig(m, u.items)
  if (k === 'map') return '{' + (u.items ? sig(m, u.items.prefixItems[1]) : sig(m, u.additionalProperties))
  return k
}

/** Whether a form for a type can't be drawn: it reaches dynamic values. */
export function reachesDynamic(m, s, seen = new Set()) {
  const u = shape(m, s)
  const k = kind(u)
  if (k === 'dynamic') return true
  const id = u['x-sparrow-type']
  if (id !== undefined && seen.has(id)) return false
  seen.add(id)
  if (k === 'struct' || k === 'union') return members(m, u).some((x) => reachesDynamic(m, x[2], seen))
  if (k === 'list') return reachesDynamic(m, u.items, seen)
  if (k === 'map') return reachesDynamic(m, u.items ? u.items.prefixItems[1] : u.additionalProperties, seen)
  return false
}

// A literal as a value of the type it sets (sparrow.views.model.inputs.literal_conversion).
function literal(m, s, lit) {
  const u = shape(m, s)
  const k = kind(u)
  const [[t, v]] = Object.entries(lit)
  if (t === 'bool' && k === 'bool') return { v }
  if (t === 'int' && k === 'number' && Number.isInteger(v)) return { v }
  if (t === 'text' && (k === 'text' || (k === 'enum' && u.enum.includes(v)))) return { v }
  const n = Number(v)
  if (t === 'text' && k === 'number' && v.trim() !== '' && Number.isFinite(n) && (u.type !== 'integer' || Number.isInteger(n))) return { v: n }
  return undefined
}

// -- Elements.

const note = (text) => ({ t: 'note', text })

// A call's input, filled from what is at hand: at = {item, input}, each {schema, value}.
function fill(m, s, set = [], at) {
  let input
  for (const { to, from } of set) {
    const target = typeAt(m, s, to)
    if (!target) return { error: `an assignment sets [${to}], which the input doesn't have` }
    let v
    if (from.value) {
      const lit = literal(m, target.schema, from.value)
      if (!lit) return { error: `the literal ${JSON.stringify(from.value)} doesn't read as [${to}]` }
      v = lit.v
    } else {
      const src = from.item ? at.item : at.input
      const path = from.item ?? from.input
      if (!src) return { error: from.item ? 'an item source has no item at hand' : 'an input source is in a view without an input' }
      const t = typeAt(m, src.schema, path)
      if (!t) return { error: `[${path}] leads nowhere from where it starts` }
      if (sig(m, t.schema) !== sig(m, target.schema)) return { error: `[${path}] is of another type than [${to}]` }
      v = valueAt(m, src.schema, src.value, path)
      if (v === undefined) continue
    }
    input = setAt(m, s, input, to, v)
  }
  return { input }
}

// The method of a call and its input, or what doesn't resolve.
function resolveCall(m, f, c, at) {
  const me = f.methods[c.method]
  if (!me) return { error: `the facet has no method ${c.method}` }
  return { me, ...fill(m, me.input, c.set, at) }
}

/** The elements of a view as what to draw, one node each, and notes where one doesn't resolve. */
export function plan(m, f, elements, at = {}) {
  return elements.map((el) => element(m, f, el, at)).filter(Boolean)
}

function element(m, f, el, at) {
  const [t] = Object.keys(el)
  const x = el[t]
  switch (t) {
    case 'text': return { t, text: x }
    case 'group': return { t, title: x.title, body: plan(m, f, x.body, at) }
    case 'link': return link(m, f, x, at)
    case 'show': return show(m, f, x, at)
    case 'form': case 'action': return form(t, m, f, x, at)
  }
  return undefined // a variant of a later version
}

function link(m, f, x, at) {
  const out = { t: 'link', view: x.view, label: x.label ?? (x.view ? words(x.view) : 'Main view') }
  if (x.input) {
    const type = f.types[x.input.type]
    if (!type) return note(`the link ${out.label} names a type the facet doesn't have`)
    const r = fill(m, type.schema, x.input.set, at)
    if (r.error) return note(r.error)
    out.input = { type: x.input.type, schema: type.schema, value: r.input ?? (kind(shape(m, type.schema)) === 'struct' ? {} : undefined) }
  }
  return out
}

function show(m, f, x, at) {
  if (!x.call) {
    if (!at.item) return note('a show without a call has no item at hand')
    return { t: 'show', value: at.item.value, schema: at.item.schema, display: x.display, f, at }
  }
  const c = resolveCall(m, f, x.call, at)
  if (c.error) return note(c.error)
  if (c.me.inStream) return note(`${c.me.title} takes a stream, which a view can't show`)
  const bad = keyProblem(m, c.me, x.display)
  if (bad) return note(bad)
  return { t: 'show', me: c.me, input: c.input, schema: c.me.output, display: x.display, f, at }
}

function form(t, m, f, x, at) {
  const c = resolveCall(m, f, x.call, at)
  if (c.error) return note(c.error)
  const { me } = c
  const bad = keyProblem(m, me, x.result)
  if (bad) return note(bad)
  const out = { t, me, f, at, label: x.label ?? me.title, confirm: x.confirm, result: x.result, then: x.then, base: c.input, entries: [] }
  if (t === 'action') return out
  if (me.inStream || reachesDynamic(m, me.input)) return note(`${me.title} can't be drawn as a form: its input reaches a stream or a dynamic value`)
  const u = shape(m, me.input)
  const set = x.call.set ?? []
  if (kind(u) === 'struct') {
    const taken = set.some((a) => !a.to.length) ? null : new Set(set.map((a) => a.to[0]))
    out.entries = taken ? members(m, u).filter((x) => !taken.has(x[1])).map(([name, , s]) => ({ name, schema: s, required: u.required.includes(name) })) : []
  } else if (kind(u) !== 'unit' && !set.some((a) => !a.to.length)) {
    out.whole = true
    out.entries = [{ name: '', schema: me.input, required: true }]
  }
  return out
}

/** The input a form's call is made with, from what was entered by entry name (undefined for unset). */
export function formInput(m, node, entered) {
  if (node.whole) return entered['']
  const input = { ...node.base }
  for (const [name, v] of Object.entries(entered)) if (v !== undefined) input[name] = v
  return kind(shape(m, node.me.input)) === 'struct' ? input : node.base
}

/** Whether a node is a call made again after a form or action of the view succeeds (sparrow.views.rendering.calls.reload_shows). */
export const reloadable = (n) => n.t === 'show' && !!n.me && !n.me.outStream

/** The view a form's `then` opens with the result at hand: a link node, or a note. */
export function thenLink(m, node, result) {
  return link(m, node.f, node.then, { item: { schema: node.me.output, value: result }, input: node.at.input })
}

// -- Constraints.

// What each format of a string holds (sparrow.views.descriptions.constraint_formats); a password has no shape.
const SHAPES = {
  email: [/^[^\s@]+@[^\s@]+$/, 'an e-mail address'],
  uri: [/^[a-z][a-z0-9+.-]*:\S*$/i, 'a URI'],
  date: [/^\d{4}-\d{2}-\d{2}$/, 'a date, as 2026-01-31'],
  time: [/^\d{2}:\d{2}:\d{2}(\.\d+)?(z|[+-]\d{2}:\d{2})$/i, 'a time, as 12:30:00Z'],
}

/**
 * What a value breaks of the constraints of its type, as {at, msg} with the
 * titles on the way to it (sparrow.views.descriptions.constraints_checked);
 * none where it keeps them. The callee still decides on every input.
 */
export function check(m, s, v, at = [], required = true) {
  const u = shape(m, s)
  const k = kind(u)
  if (v === undefined) return required && k !== 'unit' ? [{ at, msg: 'is required' }] : []
  const out = []
  const bad = (msg) => out.push({ at, msg })
  const sub = (c, x, name, req = true) => out.push(...check(m, c, x, [...at, name], req))
  if (k === 'number') {
    if (typeof v !== 'number' || Number.isNaN(v)) bad('must be a number')
    else if (u.type === 'integer' && !Number.isInteger(v)) bad('must be a whole number')
    else if (Number(u.minimum) > v) bad(`must be at least ${u.minimum}`)
    else if (Number(u.maximum) < v) bad(`must be at most ${u.maximum}`)
  } else if (k === 'text') {
    const n = [...v].length
    if (u.minLength > n) bad(`must have at least ${u.minLength} characters`)
    if (u.maxLength < n) bad(`must have at most ${u.maxLength} characters`)
    const [re, what] = SHAPES[u.format] ?? []
    if (re && !re.test(v)) bad(`must be ${what}`)
    if (u.pattern && !matches(u.pattern, v)) bad(`must match ${u.pattern}`)
  } else if (k === 'list' || k === 'map') {
    const items = k === 'map' && !u.items ? Object.entries(v) : v
    if (u.minItems > items.length) bad(`must have at least ${u.minItems} items`)
    if (u.maxItems < items.length) bad(`must have at most ${u.maxItems} items`)
    const [ks, vs] = k === 'list' ? [] : u.items ? u.items.prefixItems : [{ type: 'string' }, u.additionalProperties]
    items.forEach((x, i) => (k === 'list' ? sub(u.items, x, '#' + (i + 1)) : (sub(ks, x[0], `#${i + 1} key`), sub(vs, x[1], `#${i + 1} value`))))
  } else if (k === 'struct') {
    for (const [name, , c] of members(m, u)) sub(c, v[name], title(c, name), u.required.includes(name))
  } else if (k === 'union') {
    const [name] = Object.keys(v)
    const hit = members(m, u).find((x) => x[0] === name)
    if (hit) sub(hit[2], v[name], title(hit[2], name))
  }
  return out
}

// A pattern is an I-Regexp the whole string matches; one this engine can't read is left to the callee.
function matches(pattern, text) {
  try { return new RegExp(`^(?:${pattern})$`, 'u').test(text) } catch { return true }
}

/** What the values entered in a form break, one {at, msg} each. */
export function checkForm(m, node, entered) {
  return node.entries.flatMap((e) => check(m, e.schema, entered[e.name], [e.name ? title(e.schema, e.name) : node.me.title], e.required))
}

// -- Values.

const bytesLength = (b64) => Math.floor((b64.replace(/=+$/, '').length * 3) / 4)

// The columns of a table of structs: a field each, or the paths of a display.
const columns = (m, item, paths) =>
  (paths ?? members(m, item).map((x) => [x[1]])).flatMap((p) => {
    const t = typeAt(m, item, p)
    return t ? [{ path: p, schema: t.schema, title: title(t.schema, t.names.at(-1) ?? '') }] : []
  })
const cells = (m, f, item, cols, x) => cols.map((c) => draw(m, f, c.schema, valueAt(m, item, x, c.path)))

/** A value drawn by its type (sparrow.views.rendering.elements.draw_values), as a tree of text, fields, lists, tables and maps. */
export function draw(m, f, s, v) {
  const u = shape(m, s)
  const k = kind(u)
  if (v === null || v === undefined || k === 'unit') return { k: 'none' }
  switch (k) {
    case 'struct':
      return { k: 'fields', f: members(m, u).filter(([name]) => v[name] != null).map(([name, , c]) => [title(c, name), draw(m, f, c, v[name])]) }
    case 'union': {
      const [name] = Object.keys(v)
      const hit = members(m, u).find((x) => x[0] === name)
      return { k: 'variant', title: hit ? title(hit[2], name) : name, v: draw(m, f, hit?.[2], v[name]) }
    }
    case 'enum': return { k: 'text', v: valueTitle(u, v) }
    case 'list': {
      const item = shape(m, u.items)
      if (kind(item) !== 'struct') return { k: 'list', items: v.map((x) => draw(m, f, u.items, x)) }
      const cols = columns(m, item)
      return { k: 'table', head: cols.map((c) => c.title), rows: v.map((x) => cells(m, f, item, cols, x)) }
    }
    case 'map': {
      const pairs = u.items ? v : Object.entries(v)
      const [ks, vs] = u.items ? u.items.prefixItems : [{ type: 'string' }, u.additionalProperties]
      return { k: 'map', entries: pairs.map(([a, b]) => [draw(m, f, ks, a), draw(m, f, vs, b)]) }
    }
    case 'bytes': return { k: 'text', v: `${bytesLength(v)} bytes` }
    case 'dynamic': {
      const t = f.types[v.type]
      return t ? { k: 'variant', title: words(t.name), v: draw(m, f, t.schema, v.value) } : { k: 'text', v: JSON.stringify(v.value) }
    }
  }
  return { k: 'text', v: String(v) }
}

/**
 * What a display makes of one result, or of one item of a stream
 * (sparrow.views.rendering.elements.display_options): a block for each item
 * with its value drawn and the nodes of its `each`. A list of structs is
 * drawn as a table: `head` holds its column titles and each block its `cells`
 * in place of its `tree`. `list` tells a list with no items from a part that
 * is absent.
 */
export function present(m, f, s, v, display = {}, at = {}) {
  const path = display.path ?? []
  const part = typeAt(m, s, path)
  if (!part) return { blocks: [{ tree: draw(m, f, undefined), each: [note(`the display's path [${path}] leads nowhere`)] }] }
  const value = valueAt(m, s, v, path)
  const u = shape(m, part.schema)
  const list = kind(u) === 'list'
  const item = list ? u.items : part.schema
  const struct = kind(shape(m, item)) === 'struct'
  const cols = list && struct ? columns(m, shape(m, item), display.fields) : undefined
  const blocks = (list ? (value ?? []) : value === undefined ? [] : [value]).map((x) => ({
    ...(cols ? { cells: cells(m, f, shape(m, item), cols, x) } : { tree: display.fields ? fields(m, f, item, x, display.fields) : draw(m, f, item, x) }),
    each: display.each ? plan(m, f, display.each, { ...at, item: { schema: item, value: x } }) : [],
  }))
  return { head: cols?.map((c) => c.title), blocks, list }
}

// The parts of an item a display names, in its order, those that are present.
const fields = (m, f, item, x, paths) => ({
  k: 'fields',
  f: paths.flatMap((p) => {
    const t = typeAt(m, item, p)
    const c = valueAt(m, item, x, p)
    return t && c !== undefined ? [[title(t.schema, t.names.at(-1) ?? ''), draw(m, f, t.schema, c)]] : []
  }),
})

// -- Watched streams (sparrow.views.rendering.watched).

// What is wrong with the key and remove of a display of a call's stream, or nothing (key_types).
function keyProblem(m, me, d) {
  if (!me.outStream || (!d?.key && !d?.remove)) return undefined
  if (!d.key) return `${me.title} is shown with a remove and no key`
  const [k, r] = [d.key, d.remove].map((p) => p && typeAt(m, me.output, p))
  if (!k || (d.remove && !r)) return `the key or the remove of ${me.title} leads nowhere from the items of its stream`
  if (r && sig(m, k.schema) !== sig(m, r.schema)) return `the key and the remove of ${me.title} reach values of different types`
  return undefined
}

/**
 * What an item of a stream does to the entries its display keeps: `{ key }`
 * where it draws the entry of that key, `{ remove }` where it drops the entry
 * of one, and nothing where it draws nothing (keyed_entries, removed_entries
 * and keyless_items). A key is the JSON text of the value that is the key.
 */
export function keyed(m, s, x, display) {
  const at = (path) => (path && valueAt(m, s, x, path)) ?? undefined
  const gone = at(display.remove)
  if (gone !== undefined) return { remove: JSON.stringify(gone) }
  const key = at(display.key)
  return key === undefined ? undefined : { key: JSON.stringify(key) }
}

/**
 * Draws the items of a stream into a box as they arrive (sparrow.views.rendering.watched).
 * With the display's `key` there is one entry for each key, replaced where it stands by
 * a later item of the key and dropped by a removal, and an item that is neither draws
 * nothing; with `latest` only the latest entry is kept. `decide` says what an item does
 * (`keyed`), `make` makes the node of an entry, `draw` draws an item into a node and `none`
 * makes the note that a keyed display holds no entry, which stands in the box from an item
 * that leaves it with none until an entry comes.
 */
export async function follow(box, items, display, decide, make, draw, none) {
  const entries = new Map()
  const empty = display?.key && none?.()
  for await (const x of items) {
    const k = display?.key ? decide(x) : {}
    if (k?.remove !== undefined) {
      entries.get(k.remove)?.remove()
      entries.delete(k.remove)
    } else if (k) {
      if (display?.latest) {
        box.replaceChildren()
        entries.clear()
      }
      const into = k.key === undefined ? box : make()
      draw(into, x)
      if (k.key !== undefined) {
        const old = entries.get(k.key)
        old ? old.replaceWith(into) : box.append(into)
        entries.set(k.key, into)
      }
    }
    if (empty) entries.size ? empty.remove() : box.append(empty)
  }
}

// -- Calls and errors.

/** The request of a call: a POST to the method's route with its input as JSON. */
export function request(m, me, input) {
  const wrap = input ?? (kind(shape(m, me.input)) === 'struct' ? {} : null)
  return { path: me.path, body: JSON.stringify(wrap) }
}

/** What a failed call says (sparrow.views.rendering.calls.call_errors): its title, status, code and message, and its details drawn by their type. */
export function problem(m, f, p) {
  const t = f?.types[p.details?.type]
  return {
    title: words(p.code ?? 'error'), status: p.status, code: p.code, detail: p.detail ?? '',
    details: t ? { title: words(t.name), tree: draw(m, f, t.schema, p.details.value) } : undefined,
  }
}

/** Where a facet's views are opened (sparrow.views.serving.which_facet): the open method, the `facet` it is given, and the hub's own where the facet's fall back to it. */
export function viewsRoute(m, listed) {
  const f = m.facets[listed]
  const open = (on) => Object.values(m.facets[on]?.methods ?? {}).find((x) => x.name === 'open' || x.name.endsWith('.open'))
  const hub = { me: open('sparrow.views'), facet: listed }
  if (f?.own) return { me: open(listed), own: true }
  const slash = listed.lastIndexOf('/') + 1
  const provider = f?.provider && listed.slice(0, slash) + f.provider
  if (provider && m.facets[provider]?.own) return { me: open(provider), own: true, facet: listed.slice(slash), fallback: hub }
  return hub
}

/** The body of an `open` call for a view; its input goes to a facet's own views alone. */
export function openBody(route, view, input) {
  const body = { facet: route.facet, view }
  if (route.own && input) body.input = { type: input.type, value: input.value }
  return body
}
