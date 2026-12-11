// What a renderer decides, with no page in it (sparrow.views.rendering): the
// hub's OpenAPI document, a view and what a person does go in; what to draw
// and which calls to make come out, as plain data. The web shell (app.js)
// and the editor extension each draw these nodes in their own way; view.d.ts
// types them.
//
// A view names methods, types and fields by id. The document carries them as
// x-sparrow-method, x-sparrow-type and x-sparrow-tags, and the JSON Schema of
// every type says the rest: roles, tones, units, media types and icons of
// values, the effects of methods (sparrow.bridges.http.openapi).
//
// A node says what to draw and holds what it needs: `me` the method of its
// call and `input` the input its `set` filled, or, where it has no call,
// `value` of `schema` from the item at hand. The functions of a node's kind
// (entriesOf, recordOf, contentOf, metricOf) read a result of its call, or the
// node's own `value`, into what is drawn.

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

// What a method does by the first word of its name (sparrow.views.descriptions.effects.effect).
const EFFECTS = { read: 'get list watch read search find show', create: 'create add new make post invite', update: 'update set edit rename move change describe', delete: 'delete remove destroy revoke purge drop' }

/** The effect a method has when its route says none: from the first word of its name. */
export function effectOf(name) {
  const first = words(name).split(' ')[0].toLowerCase()
  return Object.keys(EFFECTS).find((e) => EFFECTS[e].split(' ').includes(first)) ?? 'run'
}

/**
 * What the document says of each facet the caller sees: its methods by
 * MethodId, each with the schema of its input and output, its effect and
 * icon, and its types by TypeId.
 */
export function describe(doc) {
  const schemas = doc.components?.schemas ?? {}
  const facets = {}
  for (const t of doc.tags ?? []) {
    facets[t.name] = {
      name: t.name, description: t.description, version: t['x-sparrow-version'], title: t['x-sparrow-title'] ?? t.name, icon: t['x-sparrow-icon'],
      own: !!t['x-sparrow-own-views'], provider: t['x-sparrow-views-provider'], views: t['x-sparrow-views'], code: t['x-sparrow-code'] ?? [], methods: {}, types: {},
      ...(t['x-sparrow-interface'] ? { iface: t['x-sparrow-interface'] } : {}), ...(t['x-sparrow-unlisted'] ? { unlisted: true } : {}),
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
    // The method's name, after its service's where another service has a method of that name (sparrow.bridges.http.openapi.openapi_document).
    const call = op.operationId.slice(f.name.length + 1)
    const name = op['x-sparrow-service'] && call.startsWith(op['x-sparrow-service'] + '.') ? call.slice(op['x-sparrow-service'].length + 1) : call
    // A byte method (sparrow.bridges.http.openapi.openapi_bytes): a download's bytes are of the type its answer names, and its output, where it is a struct, its x-sparrow-output, the field x-sparrow-download names a byte stream; an upload's input is its x-sparrow-input, the field x-sparrow-upload names a byte stream.
    const download = ok['application/json'] || ok['application/x-ndjson'] ? undefined : Object.keys(ok)[0]
    const field = download && op['x-sparrow-download']
    const upload = op['x-sparrow-upload']
    f.methods[id] = {
      ...(download ? { download } : {}), ...(field ? { downloadField: field } : {}), ...(upload === undefined ? {} : { upload }),
      id, path, name, service: op['x-sparrow-service'],
      title: op.summary,
      description: op.description,
      idempotent: !!op['x-sparrow-idempotent'],
      effect: op['x-sparrow-effect'] ?? effectOf(name),
      icon: op['x-sparrow-icon'],
      input: upload === '' ? { ...BYTES } : upload !== undefined ? op['x-sparrow-input'] : (body['application/x-ndjson'] ?? body['application/json'])?.schema ?? { type: 'null' },
      inStream: !!body['application/x-ndjson'],
      output: (field ? op['x-sparrow-output'] : (ok['application/x-ndjson'] ?? ok['application/json'])?.schema) ?? { type: 'null' },
      outStream: !!ok['application/x-ndjson'],
    }
  }
  return { title: doc.info?.title, schemas, facets }
}

/**
 * The method a code bridge's call names (sparrow.views.code.bridge_section.method_names):
 * `Service.method`, or a bare name that one method of the facet has, as {me};
 * else the problem, as {code, detail}.
 */
export function methodNamed(f, name) {
  const all = Object.values(f?.methods ?? {})
  const me = all.find((x) => `${x.service}.${x.name}` === name)
  if (me) return { me }
  const bare = all.filter((x) => x.name === name)
  if (bare.length === 1) return { me: bare[0] }
  return bare.length
    ? { code: 'invalid_argument', detail: `method name ${JSON.stringify(name)} is ambiguous in facet ${f.name}: ${bare.map((x) => `${x.service}.${x.name}`).join(', ')}` }
    : { code: 'not_found', detail: `${f?.name ?? 'the facet'} has no method ${name}` }
}

/** A method's name as a call by name gives it: `Service.method`, which no other method shares. */
export const callName = (me) => (me.service ? `${me.service}.${me.name}` : me.name)

// -- Finding a facet and a view.

/** The facets a person can open: all the document lists but the hub's own `sparrow.views`, through which views are opened, and the others it marks as facets a client works through (views_facet_unlisted). */
export const listed = (m) => Object.values(m.facets).filter((f) => f.name !== 'sparrow.views' && !f.unlisted)

/** The interfaces two or more listed facets implement, other than Sparrow's own, each with the names of those facets (facets_by_interface). */
export function interfaces(m) {
  const by = new Map()
  for (const f of listed(m)) if (f.iface && !f.iface.startsWith('sparrow.')) by.set(f.iface, [...(by.get(f.iface) ?? []), f.name])
  return new Map([...by].filter(([, names]) => names.length > 1))
}

/** What the group of an interface is named (facets_by_interface): the title every one of its facets that has one of its own shares, or else the interface's name. */
export function ifaceTitle(m, iface, names) {
  const own = new Set(names.map((n) => m.facets[n]).filter((f) => f && f.title !== f.name).map((f) => f.title))
  return own.size === 1 ? [...own][0] : iface
}

/**
 * The facets to list for a filter, in groups: those of an interface that
 * several implement under its name (`iface`), each by its title, and the
 * others by the dotted prefix of their names (their name up to the last dot,
 * none for a name without one), each by name. The group of no prefix comes
 * first, then the others by their prefix or interface. A facet matches where
 * its name, title or description holds the filter, or its interface's name.
 */
export function groups(m, filter = '') {
  const q = filter.trim().toLowerCase()
  const ifaces = interfaces(m)
  const by = new Map()
  for (const f of listed(m)) {
    if (q && !`${f.name}\n${f.title}\n${f.description ?? ''}\n${f.iface ?? ''}`.toLowerCase().includes(q)) continue
    const key = ifaces.has(f.iface) ? 'i:' + f.iface : 'p:' + f.name.slice(0, Math.max(f.name.lastIndexOf('.'), 0))
    by.set(key, [...(by.get(key) ?? []), f.name])
  }
  const order = (a, b) => (a < b ? -1 : a > b ? 1 : 0)
  const title = (n) => m.facets[n].title
  return [...by].sort((a, b) => order(a[0].slice(2), b[0].slice(2)) || order(a[0], b[0])).map(([key, names]) => key.startsWith('i:')
    ? { iface: key.slice(2), title: ifaceTitle(m, key.slice(2), ifaces.get(key.slice(2))), count: ifaces.get(key.slice(2)).length, names: names.sort((a, b) => order(title(a), title(b)) || order(a, b)) }
    : { prefix: key.slice(2), names: names.sort(order) })
}

/** What the fragment of an address names (sparrow.views.rendering.finding.address): the facet, the view, the view's input and whether the explorer is open. */
export function routeOf(hash) {
  const p = new URLSearchParams(hash.replace(/^#/, ''))
  const route = { facet: p.get('facet') ?? '', view: p.get('view') ?? '', api: p.has('api') }
  try {
    const i = JSON.parse(p.get('input'))
    if (Number.isInteger(i?.type)) route.input = { type: i.type, value: i.value }
    else if (i && 'value' in i) route.input = { value: i.value } // typed by the view it opens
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
 * view with a section for each method, in MethodId order, holding its
 * description and the element a derived view has for it: a show of an
 * idempotent method with nothing to fill, an action where the input is unit,
 * and otherwise a form.
 */
export function explorer(m, f) {
  const body = Object.values(f.methods).sort((a, b) => a.id - b.id).map((me) => {
    const call = { call: { method: me.id } }
    const k = kind(shape(m, me.input))
    const nothing = !me.inStream && (k === 'unit' || (k === 'struct' && !shape(m, me.input).required?.length))
    const element = me.idempotent && me.effect === 'read' && !me.download && nothing ? { show: call } : k === 'unit' ? { action: call } : { form: call }
    return { section: { title: me.title, body: [...(me.description ? [{ text: me.description }] : []), element] } }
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

/** The kind of a shaped type: unit, bool, number, text, bytes, enum, union, struct, list, map or dynamic (any where the schema says nothing). */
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

/** A copy of a value with the part a path reaches set, the structs and variants on the way made. */
export function setAt(m, s, base, path, value) {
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

// -- What values mean: roles, tones, units, times, media types.

/** Whether a type can play a role (sparrow.views.descriptions.roles.role_types). */
function canPlay(m, role, u) {
  const k = kind(u)
  switch (role) {
    case 'id': case 'parent': return k === 'text' || (k === 'number' && u.type === 'integer')
    case 'title': case 'subtitle': case 'summary': case 'body': case 'media_type': case 'url': case 'facet': return k === 'text'
    case 'created': case 'updated': case 'time': return k === 'text' && u.format === 'date-time'
    case 'progress': return k === 'number'
    case 'tag': { const x = k === 'list' ? shape(m, u.items) : u; return ['text', 'enum'].includes(kind(x)) }
  }
  return true
}

/** The role a field's schema plays in its struct, or none: the document's `x-sparrow-role`, where the type can play it. */
export function roleOf(m, s) {
  const u = shape(m, s)
  const r = s?.['x-sparrow-role'] ?? u['x-sparrow-role']
  return r && canPlay(m, r, u) ? r : undefined
}

/** The paths of a struct's fields by role, in tag order: { title: [[1]], tag: [[2], [3]], ... }. */
export function rolesOf(m, thing) {
  const out = {}
  const u = shape(m, thing)
  if (kind(u) !== 'struct') return out
  for (const [, tag, s] of members(m, u)) {
    const r = roleOf(m, s)
    if (r) (out[r] ??= []).push([tag])
  }
  return out
}

// -- References to other facets (sparrow.views.descriptions.references).

/** The facet a name in a view or a description names, as the caller's schema lists it (named_facet): the name with the `<link-id>/` steps of the view's own facet before it; none where the schema lists no such facet. */
export function namedFacet(m, f, name) {
  if (typeof name !== 'string' || !name) return undefined
  const full = f.name.slice(0, f.name.lastIndexOf('/') + 1) + name
  return m.facets[full] ? full : undefined
}

// The x-sparrow-ref of a schema, else of the aliases it is, through optionals, as a list: one ref, or several, each but the last with its prefix (ref_types).
function ownRefs(m, s) {
  let r
  for (let x = s; x && !r;) {
    r = x['x-sparrow-ref']
    const any = x.anyOf
    x = x.$ref ? m.schemas[x.$ref.split('/').pop()] : any?.length === 2 && any.some((y) => y.type === 'null') ? any.find((y) => y.type !== 'null') : undefined
  }
  const rs = r === undefined ? [] : Array.isArray(r) ? r : [r]
  const ok = (x, i) => typeof x?.facet === 'string' && typeof x.view === 'string' && (x.prefix === undefined || typeof x.prefix === 'string') && (i === rs.length - 1 || !!x.prefix)
  return rs.every(ok) ? rs : []
}

/** The refs of a field's schema, else of the aliases it is, through optionals, where its type can be a key (ref_types): one, or several, each but the last with the prefix its keys start with; none otherwise. */
export function refsOf(m, s) {
  const u = shape(m, s)
  return kind(u) === 'text' || u.type === 'integer' ? ownRefs(m, s) : []
}

/** The ref a value of several takes: the first whose prefix it starts with (reference). */
export const refFor = (refs, v) => refs.find((r) => !r.prefix || String(v).startsWith(r.prefix))

/** The schema of a list's items, with the refs the list itself has, which apply to each item (reference). */
export function itemsOf(m, s) {
  const u = shape(m, s)
  const rs = ownRefs(m, s)
  return rs.length && !ownRefs(m, u.items).length ? { ...u.items, 'x-sparrow-ref': rs } : u.items
}

/** The way a value leads to another facet, where it does: a reference to its view of the thing (ref_drawn), or a facet's name of role `facet` to its main view (facet_drawn), as a link; none where the caller's schema lists no such facet. */
export function linkOf(m, f, s, v) {
  if (!f || v === undefined || v === null) return undefined
  if (roleOf(m, s) === 'facet') {
    const to = namedFacet(m, f, v)
    return to && { t: 'link', facet: to, view: '', label: m.facets[to].title }
  }
  const r = refFor(refsOf(m, s), v)
  const to = r && namedFacet(m, f, r.facet)
  return to && { t: 'link', ...(to === f.name ? {} : { facet: to }), view: r.view, label: format(m, s, v), input: { value: v } }
}

const TONES = ['neutral', 'info', 'positive', 'caution', 'critical']

/** The tone of a value of an enum or a union, or none where the type gives it none. */
export function toneOf(m, s, v) {
  const u = shape(m, s)
  const name = kind(u) === 'union' ? Object.keys(v ?? {})[0] : v
  const t = u['x-sparrow-tones']?.[name]
  return TONES.includes(t) ? t : undefined
}

/** A value drawn as a badge: its title, its tone (neutral where none) and its icon's name. */
export function badge(m, s, v) {
  const u = shape(m, s)
  const k = kind(u)
  const tone = toneOf(m, s, v) ?? 'neutral'
  if (k === 'enum') return compact({ text: valueTitle(u, v), tone, icon: u['x-sparrow-icons']?.[v] })
  if (k === 'union') {
    const [name] = Object.keys(v)
    const hit = members(m, u).find((x) => x[0] === name)
    return compact({ text: hit ? title(hit[2], name) : words(name), tone, icon: u['x-sparrow-icons']?.[name] })
  }
  return { text: format(m, s, v), tone }
}

const compact = (o) => Object.fromEntries(Object.entries(o).filter(([, v]) => v !== undefined))
const round = (n) => String(+n.toFixed(1))

/** A number with its unit (sparrow.views.descriptions.units.unit_drawn): bytes, durations, shares and counts; the number and the unit's own symbol otherwise. */
export function amount(unit, n) {
  switch (unit) {
    case undefined: case '': return String(n)
    case '%': return round(n) + '%'
    case '1': return round(n * 100) + '%'
    case 'By': {
      const sizes = ['B', 'kB', 'MB', 'GB', 'TB']
      let i = 0
      while (Math.abs(n) >= 1000 && i < 4) { n /= 1000; i++ }
      return `${round(n)} ${sizes[i]}`
    }
    case 's': case 'ms': {
      const s = unit === 'ms' ? n / 1000 : n
      if (Math.abs(s) < 1 && unit === 'ms') return `${round(n)} ms`
      const [div, name] = [[86400, 'd'], [3600, 'h'], [60, 'min'], [1, 's']].find(([d]) => Math.abs(s) >= d) ?? [1, 's']
      return `${round(s / div)} ${name}`
    }
  }
  return unit.startsWith('{') ? `${n} ${unit.slice(1, -1)}` : `${n} ${unit}`
}

/** The sparrow.unit of a number's schema: the field's own, which an optional one's wrapper carries, else its aliases' (unit_drawn). */
export function unitOf(m, s) {
  for (let x = s; x;) {
    if (x['x-sparrow-unit'] !== undefined) return x['x-sparrow-unit']
    const any = x.anyOf
    x = x.$ref ? m.schemas[x.$ref.split('/').pop()] : any?.length === 2 && any.some((y) => y.type === 'null') ? any.find((y) => y.type !== 'null') : undefined
  }
  return undefined
}

/** A timestamp for a person (sparrow.views.descriptions.units.timestamps_drawn): the time from now within a week of it, else the time in their zone; `full` is the time in full. */
export function when(v, now = Date.now(), locale) {
  const t = Date.parse(v)
  if (Number.isNaN(t)) return { text: String(v), full: String(v) }
  const full = new Date(t).toLocaleString(locale)
  const d = t - now
  if (Math.abs(d) >= 7 * 86400e3) return { text: full, full }
  const units = [['day', 86400e3], ['hour', 3600e3], ['minute', 60e3], ['second', 1e3]]
  const [unit, ms] = units.find(([, x]) => Math.abs(d) >= x) ?? units.at(-1)
  return { text: new Intl.RelativeTimeFormat(locale, { numeric: 'auto' }).format(Math.round(d / ms), unit), full }
}

/** A value as one line of text, by its type: an enum by its title, a number with its unit, a timestamp as `when` gives it. */
export function format(m, s, v, now) {
  if (v === undefined || v === null) return ''
  const u = shape(m, s)
  switch (kind(u)) {
    case 'enum': return valueTitle(u, v)
    case 'number': return amount(unitOf(m, s), v)
    case 'bytes': return `${bytesLength(v)} bytes`
    case 'text': return u.format === 'date-time' ? when(v, now).text : String(v)
    case 'union': return badge(m, s, v).text
  }
  return typeof v === 'object' ? JSON.stringify(v) : String(v)
}

/** A URL a renderer may open or show: http and https, mailto for a link, data of an image for an image; undefined for any other. */
export function safeUrl(u, image = false) {
  try {
    const x = new URL(u)
    if (['http:', 'https:'].includes(x.protocol) || (!image && x.protocol === 'mailto:') || (image && x.protocol === 'data:' && /^data:image\//i.test(u))) return x.href
  } catch { /* not a URL */ }
  return undefined
}

const bytesLength = (b64) => Math.floor((b64.replace(/=+$/, '').length * 3) / 4)

/** The schema of `bytes`, which a byte stream is asked and sent as. */
const BYTES = { type: 'string', contentEncoding: 'base64' }

/** Bytes from base64, and base64 from bytes. */
export const fromBase64 = (b64) => Uint8Array.from(atob(b64 ?? ''), (c) => c.charCodeAt(0))
export function toBase64(bytes) {
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}
/** Bytes as hexadecimal digits, and back; undefined for text that isn't an even run of them. */
export const toHex = (bytes) => Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
export function fromHex(text) {
  const t = text.replace(/\s+/g, '')
  if (t.length % 2 || /[^0-9a-f]/i.test(t)) return undefined
  return Uint8Array.from(t.match(/../g) ?? [], (x) => parseInt(x, 16))
}
const utf8 = (bytes) => { try { return new TextDecoder('utf-8', { fatal: true }).decode(bytes) } catch { return undefined } }

/** Bytes drawn (draw_bytes): of a media type other than text, as content of it; else as their text where they are text, or as hexadecimal digits; with their length. */
function bytesTree(u, v) {
  const type = u.contentMediaType
  if (type && !type.toLowerCase().startsWith('text/')) return { k: 'content', c: bodyOf(type, v, true) }
  const b = fromBase64(v)
  const text = u.format === 'hex' ? undefined : utf8(b)
  return text === undefined ? { k: 'bytes', v: toHex(b), hex: true, size: b.length } : { k: 'bytes', v: text, size: b.length }
}

const EXTENSIONS = { 'application/json': '.json', 'application/pdf': '.pdf', 'application/zip': '.zip', 'application/gzip': '.gz', 'application/x-tar': '.tar', 'text/csv': '.csv', 'text/plain': '.txt', 'text/markdown': '.md', 'text/html': '.html', 'image/png': '.png', 'image/jpeg': '.jpg', 'image/svg+xml': '.svg', 'application/x-ndjson': '.ndjson', 'application/yaml': '.yaml' }

/**
 * A download's answer (downloads), from the HTTP response: its bytes and
 * their media type, none where the response is 204, and for an output that
 * is a struct the rest of it, which the header Sparrow-Output carries.
 */
export function downloaded(me, status, type, rest, bytes) {
  return { type: type || me.download, ...(status === 204 ? {} : { bytes }), ...(me.downloadField ? { rest: rest ? JSON.parse(rest) : {} } : {}) }
}

/** The name a download is saved under (downloads): the method's title and the extension of its media type. */
export const fileName = (me, type = me.download) => me.title + (EXTENSIONS[(type ?? '').split(';')[0].trim().toLowerCase()] ?? '')

// The image a value is: the bytes of an image type, or a URL of one.
function imageOf(m, s, v) {
  const u = shape(m, s)
  if (kind(u) === 'bytes') return u.contentMediaType?.startsWith('image/') ? `data:${u.contentMediaType};base64,${v}` : undefined
  return typeof v === 'string' ? safeUrl(v, true) : undefined
}

/**
 * A body of a media type, ready to draw (sparrow.views.descriptions.media_types):
 * `kind` markdown, html and text hold `text`; an image holds its `src`; any
 * other holds its `size` and what to save as `data`, base64 where `bytes`.
 * HTML is for the renderer to sanitize.
 */
export function bodyOf(mediaType, v, bytes = false) {
  const type = mediaType.split(';')[0].trim().toLowerCase()
  const size = bytes ? bytesLength(v) : new TextEncoder().encode(v).length
  if (type.startsWith('image/')) {
    const src = bytes ? `data:${type};base64,${v}` : safeUrl(v, true)
    if (src) return { type, kind: 'image', src, size }
  } else if (type.startsWith('text/')) {
    const text = bytes ? new TextDecoder().decode(Uint8Array.from(atob(v), (c) => c.charCodeAt(0))) : v
    return { type, kind: type === 'text/markdown' ? 'markdown' : type === 'text/html' ? 'html' : 'text', text, size }
  }
  return { type, kind: 'binary', size, data: v, bytes }
}

// The media type of a body at a path of a struct: the field's own, else the value of the field of role media_type beside it.
function mediaOf(m, s, path) {
  const field = typeAt(m, s, path)
  if (!field) return {}
  const own = shape(m, field.schema).contentMediaType
  const parent = path.length ? typeAt(m, s, path.slice(0, -1)) : undefined
  const beside = parent && rolesOf(m, parent.schema).media_type?.[0]
  return { type: own, beside: beside && [...path.slice(0, -1), ...beside], bytes: kind(shape(m, field.schema)) === 'bytes' }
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
      // A value of the type of a list's items is added to it (assign_items).
      const adds = kind(shape(m, target.schema)) === 'list' && sig(m, t.schema) === sig(m, shape(m, target.schema).items)
      if (!adds && sig(m, t.schema) !== sig(m, target.schema)) return { error: `[${path}] is of another type than [${to}]` }
      v = valueAt(m, src.schema, src.value, path)
      if (v === undefined) continue
      if (adds) v = [...(valueAt(m, s, input, to) ?? []), v]
    }
    input = setAt(m, s, input, to, v)
  }
  return { input }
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

// The method of a call and its input, or what doesn't resolve.
function resolveCall(m, f, c, at) {
  const me = f.methods[c.method]
  if (!me) return { error: `the facet has no method ${c.method}` }
  return { me, ...fill(m, me.input, c.set, at) }
}

// What a node reads its value from: the result of its call, or the item at hand.
function source(m, f, call, at, what) {
  if (!call) return at.item ? { schema: at.item.schema, value: at.item.value } : { error: `${what} without a call has no item at hand` }
  const c = resolveCall(m, f, call, at)
  if (c.error) return c
  if (c.me.inStream) return { error: `${c.me.title} takes a stream, which a view can't show` }
  return { me: c.me, input: c.input, schema: c.me.output }
}

// The paths a node names must lead through the type they start from.
const badPath = (m, s, paths, what) => {
  const bad = paths.find((p) => p && !typeAt(m, s, p))
  return bad && `the ${what} [${bad}] leads nowhere`
}

// The paths an item names, its badges' too.
const itemList = (item = {}) => Object.values(item).flatMap((p) => (Array.isArray(p?.[0]) ? p : [p]))

const COMMANDS = ['action', 'form', 'link']

/** The commands of an element (sparrow.views.rendering.elements.commands): its action, form and link elements as nodes, with `at` at hand. */
export function commands(m, f, elements = [], at = {}) {
  return plan(m, f, elements.filter((el) => COMMANDS.includes(Object.keys(el)[0])), at)
}

/** The elements of a view as what to draw, one node each, and notes where one doesn't resolve. */
export function plan(m, f, elements, at = {}) {
  return elements.map((el) => {
    try {
      return element(m, f, el, at)
    } catch (e) { // an element this renderer can't read stays in its place, and the others stand (call_errors)
      return note(`an element can't be drawn: ${e.message}`)
    }
  }).filter(Boolean)
}

/**
 * A view as what to draw: its title, summary and icon, its commands and its
 * body as nodes, for the input a link built (`input`, {type, schema, value}).
 * A view and an input of different types is a note in place of the body.
 */
export function planView(m, f, v, input) {
  const out = { title: v.title ?? f.title, summary: v.summary, icon: v.icon ?? f.icon, actions: [], body: [] }
  // An input without a type, as code opens a view with (sparrow.views.code), is the view's.
  if (input && input.type === undefined && f.types[v.input]) input = { type: v.input, schema: f.types[v.input].schema, value: input.value }
  if (input?.type !== v.input) {
    out.body = [note(v.input === undefined ? 'The view takes no input, and the link built one.' : 'The view takes an input, and the link built none or another.')]
    return out
  }
  const at = input ? { input } : {}
  out.actions = commands(m, f, v.actions, at)
  out.body = plan(m, f, v.body, at)
  return out
}

function element(m, f, el, at) {
  const [t] = Object.keys(el)
  const x = el[t]
  switch (t) {
    case 'text': return { t, text: x }
    case 'notice': return { t, tone: TONES.includes(x.tone) ? x.tone : 'neutral', title: x.title, text: x.text }
    case 'section': return section(m, f, x, at)
    case 'tabs': return { t, tabs: x.tabs.map((s) => section(m, f, s, at)) }
    case 'link': return link(m, f, x, at)
    case 'show': return show(m, f, x, at)
    case 'form': case 'action': return form(t, m, f, x, at)
    case 'collection': return collection(m, f, x, at)
    case 'record': return record(m, f, x, at)
    case 'content': return content(m, f, x, at)
    case 'metric': return metric(m, f, x, at)
    case 'embed': return embed(m, f, x, at)
  }
  return undefined // a variant of a later version
}

// An embed: the web asset it names where the facet's manifest has it, and
// what to draw instead wherever it doesn't run (sparrow.views.code).
function embed(m, f, x, at) {
  const asset = (f.code ?? []).find((e) => e.kind === 'sparrow.web' && e.name === x.web)
  return { t: 'embed', web: x.web, asset, height: x.height, item: at.item?.value, input: at.input?.value, fallback: plan(m, f, x.fallback ?? [], at) }
}

// A link to another facet's view (other_facet_input): its input, where it has one, is one value of a built-in type, which the opened view's own input types.
function otherLink(m, f, x, at, out) {
  if (!x.input) return out
  const [a, ...more] = x.input.set ?? []
  if (x.input.type !== undefined || more.length || !a || a.to.length) return note(`the link ${out.label} to another facet sets its input other than from one value`)
  const src = a.from.value ? undefined : at[a.from.item ? 'item' : 'input']
  const v = a.from.value ? Object.values(a.from.value)[0] : src && valueAt(m, src.schema, src.value, a.from.item ?? a.from.input)
  if (v === undefined || (v !== null && typeof v === 'object')) return note(`the link ${out.label} to another facet has no key at hand`)
  return { ...out, input: { value: v } }
}

const section = (m, f, x, at) => ({ t: 'section', title: x.title, summary: x.summary, icon: x.icon, collapsed: !!x.collapsed, body: plan(m, f, x.body, at) })

function link(m, f, x, at) {
  const out = { t: 'link', view: x.view, label: x.label ?? (x.view ? words(x.view) : 'Main view'), icon: x.icon }
  if (x.facet) {
    const name = x.facet.value ? x.facet.value.text : (x.facet.item || x.facet.input) && at[x.facet.item ? 'item' : 'input'] && valueAt(m, at[x.facet.item ? 'item' : 'input'].schema, at[x.facet.item ? 'item' : 'input'].value, x.facet.item ?? x.facet.input)
    if (typeof name !== 'string') return note(`the link ${out.label} names its facet with no text`)
    const to = namedFacet(m, f, name)
    if (!to) return { t: 'text', text: x.label ?? name } // no way past what the caller may see (unlisted_facet)
    if (to !== f.name) return otherLink(m, f, x, at, { ...out, facet: to })
  }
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

// -- Forms and actions (sparrow.views.rendering.calls).

// The control an entry asks with, by its type and description (form_controls); none for a struct, a union, a list or a map, which are drawn entry by entry.
export function controlOf(m, s) {
  const u = shape(m, s)
  switch (kind(u)) {
    case 'bool': return 'toggle'
    case 'number': return 'number'
    case 'enum': return 'choice'
    case 'bytes': {
      const t = u.contentMediaType?.split(';')[0].trim().toLowerCase()
      if (u.format === 'password') return 'secret'
      if (u.format === 'multiline') return 'multiline'
      if (u.format === 'hex') return 'hex'
      if (t === 'text/markdown') return 'markdown'
      if (t === 'text/plain') return 'text'
      return t?.startsWith('text/') ? 'code' : 'file'
    }
    case 'text': {
      if (u.format === 'password') return 'secret'
      if (u.format === 'multiline') return 'multiline'
      if (u.contentMediaType === 'text/markdown') return 'markdown'
      if (u.contentMediaType?.startsWith('text/') && u.contentMediaType !== 'text/plain') return 'code'
      return { date: 'date', time: 'time', 'date-time': 'date_time' }[u.format] ?? 'text'
    }
  }
  return undefined
}

// A control the view names, where the entry's type can take it.
const FITS = { toggle: 'bool', number: 'number', choice: 'enum', file: 'bytes', hex: 'bytes' }
const ASK_BYTES = ['file', 'hex', 'text', 'multiline', 'markdown', 'code', 'secret'] // bytes_controls
const fits = (control, k) => (k === 'bytes' ? ASK_BYTES.includes(control) : (FITS[control] ?? 'text') === k)

const helpOf = (m, s) => s.description ?? shape(m, s).description
const requiredAt = (m, s, path) => {
  for (const tag of path) {
    const u = shape(m, s)
    const st = step(m, s, tag)
    if (kind(u) === 'struct' && !u.required.includes(st.name)) return false
    s = st.schema
  }
  return true
}

// The title of a thing, as an entry has it: its title, else its key.
function thingTitle(m, item) {
  const p = itemPaths(m, item.schema)
  const key = p.id && valueAt(m, item.schema, item.value, p.id)
  return parts(m, item.schema, p, item.value).title ?? (key === undefined ? undefined : String(key))
}

// What a form's entry, or a collection's filter, asks for at a path of a call's input, as the field of the view and the schema give it; none where the path leads nowhere. A filter that is the whole input is named by its type rather than by the call.
function asker(m, f, me, at, filter = false) {
  const typeTitle = (s) => (s?.$ref ? title(m.schemas[s.$ref.split('/').pop()], s.$ref.split('/').pop().split('.').pop()) : s?.title)
  return (path, ff = {}) => {
    const hit = typeAt(m, me.input, path)
    if (!hit) return undefined
    const options = ff.options && collection(m, f, ff.options, at)
    const name = hit.names.join('.')
    // An upload's byte stream is asked as a file (uploads).
    const schema = me.upload !== undefined && me.upload !== '' && path.length === 1 && name === me.upload ? { ...BYTES, description: hit.schema.description } : hit.schema
    const k = kind(shape(m, schema))
    const lookup = !options && !ff.options && lookupOf(m, f, schema)
    return {
      name, path, schema, required: requiredAt(m, me.input, path),
      label: ff.label ?? (name ? title(hit.schema, hit.names.at(-1)) : (filter && typeTitle(hit.schema)) || me.title), help: ff.help ?? helpOf(m, hit.schema),
      control: options ? 'choice' : ff.control && fits(ff.control, k) ? ff.control : controlOf(m, schema), options,
      ...(lookup ? { lookup } : {}), ...(filter && requiredAt(m, me.input, path) && !['list', 'map'].includes(k) ? { head: true } : {}),
    }
  }
}

// -- Keys to choose (sparrow.views.rendering.calls.key_options).

/**
 * Where the things an entry of a key chooses among are (key_options), as
 * {targets}: for a reference, each facet it names, with the view that shows
 * one and the prefix of its keys, and the facet's title where there are
 * several; for a thing's key type, the facet's own things keyed by that
 * alias. None where the type is no key or the caller's schema lists none.
 */
export function lookupOf(m, f, s) {
  const k = kind(shape(m, s))
  if (k !== 'text' && k !== 'number') return undefined
  const rs = refsOf(m, s).map((r) => ({ r, to: namedFacet(m, f, r.facet) })).filter((x) => x.to)
  if (rs.length) {
    return { targets: rs.map(({ r, to }) => ({ facet: to, view: r.view, ...(r.prefix ? { prefix: r.prefix } : {}), ...(rs.length > 1 ? { title: m.facets[to].title } : {}) })) }
  }
  const alias = typeOfAlias(m, s)
  return alias !== undefined && Object.values(f.types).some((t) => keyAlias(m, t.schema) === alias) ? { targets: [{ facet: f.name, alias }] } : undefined
}

// The alias a thing's one key field is, where it is one.
const keyAlias = (m, thing) => {
  const [id, ...more] = rolesOf(m, thing).id ?? []
  return id && !more.length ? typeOfAlias(m, typeAt(m, thing, id).schema) : undefined
}

/**
 * The collection of a facet's main view whose things a target of an entry's
 * `lookup` offers (key_options): the first whose `open` links to the
 * reference's view, or whose things are keyed by the alias; none where there
 * is none or its call needs a filter, which no one has set.
 */
export function lookupIn(m, target, main) {
  const f = m.facets[target.facet]
  if (!f || !main) return undefined
  const all = (ns) => ns.flatMap((n) => (n.t === 'collection' ? [n] : n.t === 'section' ? all(n.body) : n.t === 'tabs' ? n.tabs.flatMap((t) => all(t.body)) : []))
  const fits = (n) => (target.view !== undefined ? n.open?.view === target.view && !n.open.facet : keyAlias(m, n.thing) === target.alias)
  const hit = all(planView(m, f, main).body).find(fits)
  return hit && !emptyFilters(hit).length ? hit : undefined
}

/** The things to choose among, from a result of a lookup's collection: each by its title, with its key; for a target of a lookup, those whose keys start with its prefix, with its facet's title beside them where it has one. */
export const choicesOf = (entries, target = {}) => entries
  .filter((e) => e.id !== undefined && (!target.prefix || String(e.id).startsWith(target.prefix)))
  .map((e) => ({ title: target.title ? `${e.title} (${target.title})` : e.title, value: e.id }))

function form(t, m, f, x, at) {
  const c = resolveCall(m, f, x.call, at)
  if (c.error) return note(c.error)
  const { me } = c
  const bad = keyProblem(m, me, x.result)
  if (bad) return note(bad)
  const label = x.label ?? me.title
  const intent = ['normal', 'primary', 'destructive'].includes(x.intent) ? x.intent : me.effect === 'delete' ? 'destructive' : 'normal'
  const on = intent === 'destructive' && !x.confirm && at.item ? thingTitle(m, at.item) : undefined
  const out = { t, me, f, at, label, icon: x.icon ?? me.icon, intent, confirm: x.confirm ?? (intent === 'destructive' ? `${label}${on ? ': ' + on : ''}?` : undefined), result: x.result, then: x.then, base: c.input, entries: [] }
  if (t === 'action') return out
  if (me.inStream || (me.upload === undefined && reachesDynamic(m, me.input))) return note(`${me.title} can't be drawn as a form: its input reaches a stream or a dynamic value`)
  const u = shape(m, me.input)
  const set = x.call.set ?? []
  const entry = asker(m, f, me, at)
  if (x.fields) {
    out.entries = x.fields.map((ff) => entry(ff.path ?? [], ff))
    const gone = x.fields.findIndex((ff, i) => !out.entries[i] || out.entries[i].options?.t === 'note')
    if (gone >= 0) return note(out.entries[gone]?.options?.text ?? `the form's field [${x.fields[gone].path ?? []}] leads nowhere`)
  } else if (kind(u) === 'struct') {
    const taken = set.some((a) => !a.to.length) ? null : new Set(set.map((a) => a.to[0]))
    out.entries = taken ? members(m, u).filter((y) => !taken.has(y[1])).map((y) => entry([y[1]])) : []
  } else if (kind(u) !== 'unit' && !set.some((a) => !a.to.length)) {
    out.entries = [entry([])]
  }
  out.whole = out.entries.some((e) => !e.path.length)
  if (x.load) {
    const l = resolveCall(m, f, x.load, at)
    if (l.error) return note(l.error)
    out.load = { me: l.me, input: l.input }
  }
  if (x.initial) {
    const r = fill(m, me.input, x.initial, { item: out.load ? { schema: out.load.me.output } : at.item, input: at.input })
    if (r.error) return note(r.error)
    out.initial = x.initial
    if (!out.load) out.start = startValues(m, out, at.item)
  }
  return out
}

/**
 * The values a form's entries start with, by entry name: its `initial` set from
 * `item`, {schema, value}, which is the result of its `load` or else the item
 * at hand (form_initial). The form's `start` holds them where it has no load.
 */
export function startValues(m, node, item) {
  const r = node.initial ? fill(m, node.me.input, node.initial, { item, input: node.at.input }) : {}
  const out = {}
  for (const e of node.entries) {
    const v = r.input === undefined ? undefined : valueAt(m, node.me.input, r.input, e.path)
    if (v !== undefined) out[e.name] = v
  }
  return out
}

/** The input a form's call is made with, from what was entered by entry name (undefined for unset). */
export function formInput(m, node, entered) {
  if (node.whole) return entered['']
  if (kind(shape(m, node.me.input)) !== 'struct') return node.base
  let input = node.base ?? {}
  for (const e of node.entries) if (entered[e.name] !== undefined) input = setAt(m, node.me.input, input, e.path, entered[e.name])
  return input
}

/** Whether a node is a call made again after a form or action of the view succeeds (sparrow.views.rendering.calls.reload_shows). */
export const reloadable = (n) => ['show', 'collection', 'record', 'content', 'metric'].includes(n.t) && !!n.me && !n.me.outStream

/** The view a form's `then` opens with the result at hand: a link node, or a note. */
export function thenLink(m, node, result) {
  return link(m, node.f, node.then, { item: { schema: node.me.output, value: result }, input: node.at.input })
}

// -- Collections (sparrow.views.rendering.collections).

// Where the parts of a thing's entry are, by the item given or the roles of its fields (thing_entry).
function itemPaths(m, thing, item = {}) {
  const roles = rolesOf(m, thing)
  const first = (r) => roles[r]?.[0]
  return {
    title: item.title ?? first('title'), subtitle: item.subtitle ?? first('subtitle'), summary: item.summary ?? first('summary'),
    status: item.status ?? first('status'), person: item.person ?? first('person'), image: item.image ?? first('image'),
    time: item.time ?? first('updated') ?? first('created') ?? first('time'), badges: item.badges ?? roles.tag ?? [],
    id: first('id'), parent: first('parent'), body: first('body'),
  }
}

// The parts of a thing that an entry or a heading draws.
function parts(m, thing, p, value) {
  const at = (path) => {
    const t = path && typeAt(m, thing, path)
    const v = t && valueAt(m, thing, value, path)
    return v === undefined ? undefined : { schema: t.schema, value: v }
  }
  const text = (path) => { const x = at(path); return x && format(m, x.schema, x.value) }
  const status = at(p.status)
  const time = at(p.time)
  const image = at(p.image)
  const badges = p.badges.flatMap((path) => {
    const x = at(path)
    if (!x) return []
    return Array.isArray(x.value) ? x.value.map((v) => badge(m, shape(m, x.schema).items, v)) : [badge(m, x.schema, x.value)]
  })
  const own = kind(shape(m, thing)) === 'struct' ? {} : { title: format(m, thing, value) }
  return compact({ title: text(p.title), subtitle: text(p.subtitle), summary: text(p.summary), person: text(p.person), ...own,
    status: status && badge(m, status.schema, status.value), time: time && String(time.value), image: image && imageOf(m, image.schema, image.value), badges: badges.length ? badges : undefined })
}

function collection(m, f, x, at) {
  const s = source(m, f, x.call, at, 'a collection')
  if (s.error) return note(s.error)
  const path = x.path ?? []
  const part = typeAt(m, s.schema, path)
  if (!part) return note(`the collection's path [${path}] leads nowhere`)
  const pu = shape(m, part.schema)
  const thing = kind(pu) === 'list' ? pu.items : part.schema
  const tu = shape(m, thing)
  const item = itemPaths(m, thing, x.item)
  const key = x.key ?? item.id
  const ask = s.me && asker(m, f, s.me, at, true)
  const filters = (x.filters ?? []).map((ff) => ask?.(ff.path ?? [], ff))
  const gone = filters.findIndex((e) => !e || e.options?.t === 'note')
  if (gone >= 0) return note(filters[gone]?.options?.text ?? `the collection's filter [${x.filters[gone].path ?? []}] leads nowhere from the input of its call`)
  const wrong = badPath(m, thing, [...itemList(x.item), ...(x.columns ?? []), x.key, x.parent, x.group].filter((p) => p !== undefined), 'path')
  if (wrong) return note(wrong)
  if (x.remove) {
    const r = typeAt(m, s.schema, x.remove)
    const k = key && typeAt(m, thing, key)
    if (!r || !k || sig(m, r.schema) !== sig(m, k.schema)) return note('the collection\'s remove leads nowhere, or reaches a value of another type than its key')
  }
  if (x.query && !(s.me && typeAt(m, s.me.input, x.query))) return note(`the collection's query [${x.query}] leads nowhere from the input of its call`)
  if (x.page && !(s.me && typeAt(m, s.me.input, x.page.token) && typeAt(m, s.schema, x.page.next))) return note("the collection's page leads nowhere")
  const auto = kind(tu) === 'struct' ? members(m, tu).filter(([, , c]) => !['id', 'body', 'summary', 'media_type', 'parent', 'image'].includes(roleOf(m, c))).map((y) => [y[1]]) : []
  const group = x.group ?? rolesOf(m, thing).status?.[0]
  const gs = group && typeAt(m, thing, group).schema
  return {
    t: 'collection', f, at, ...s, stream: !!s.me?.outStream, path, thing, item, key, remove: x.remove,
    columns: columns(m, tu, x.columns ?? (auto.length ? auto : undefined)), layout: x.layout ?? 'list', parent: x.parent ?? item.parent, group,
    lanes: gs && kind(shape(m, gs)) === 'enum' ? shape(m, gs).enum.map((v) => ({ value: v, ...badge(m, gs, v) })) : undefined,
    open: x.open, actions: x.actions ?? [], add: x.add && element(m, f, { form: x.add }, at), query: x.query, filters, page: x.page, empty: x.empty,
  }
}

/** The things a result, or an item of a stream, holds for a collection: the part its path reaches, each item of it where that is a list. */
export function thingsOf(m, node, value) {
  const v = valueAt(m, node.schema, value, node.path)
  return Array.isArray(v) ? v : v === undefined ? [] : [v]
}

/**
 * The entry of one thing (sparrow.views.rendering.collections.thing_entry):
 * `key`, the thing's key as text, and `id` the key itself; `title` (the key,
 * else the position, where it has none), `subtitle`, `summary`, `status` and
 * `badges` as {text, tone, icon}, `time` as the timestamp's text, `person`,
 * `image` as a source to show, `parent` and `group` for a tree and a board, `cells`
 * for a table, the `open` link and the entry's commands as nodes.
 */
export function entryOf(m, node, value, index = 0) {
  const thing = { schema: node.thing, value }
  const read = (path) => (path ? valueAt(m, node.thing, value, path) : undefined)
  const [id, parent, group] = [node.key, node.parent, node.group].map(read)
  const e = parts(m, node.thing, node.item, value)
  const at = { item: thing, input: node.at.input }
  return {
    ...e, title: e.title ?? (id === undefined ? `#${index + 1}` : String(id)), thing, id, key: id === undefined ? undefined : JSON.stringify(id),
    ...(parent === undefined ? {} : { parent: JSON.stringify(parent) }),
    ...(group === undefined ? {} : { group: { value: group, ...badge(m, typeAt(m, node.thing, node.group).schema, group) } }),
    ...(node.layout === 'table' ? { cells: node.columns.map((c) => draw(m, node.f, c.schema, valueAt(m, node.thing, value, c.path))) } : {}),
    open: node.open && link(m, node.f, node.open, at), actions: commands(m, node.f, node.actions, at),
  }
}

/**
 * The entries after a result or an item of a stream (collection_keys): the
 * things it holds come after those kept, one that has the key of an entry
 * replacing it where it stands, and an item whose `remove` path reaches a key
 * drops that entry and holds nothing else.
 */
export function keep(m, node, entries, x) {
  const gone = node.remove && valueAt(m, node.schema, x, node.remove)
  if (gone !== undefined) return entries.filter((e) => e.key !== JSON.stringify(gone))
  const out = [...entries]
  for (const thing of thingsOf(m, node, x)) {
    const e = entryOf(m, node, thing, out.length)
    const at = e.key === undefined ? -1 : out.findIndex((o) => o.key === e.key)
    if (at < 0) out.push(e)
    else out[at] = e
  }
  return out
}

/** The entries of a result: the things of a collection from its call, or from its item at hand. */
export const entriesOf = (m, node, value = node.value) => keep(m, node, [], value)

/** The input of a collection's call for what a person asked: the text of its search box, the values of its filters by entry name and the token of the page to get. */
export function inputOf(m, node, { query, token, filters = {} } = {}) {
  let input = node.input
  for (const e of node.filters) if (filters[e.name] !== undefined) input = setAt(m, node.me.input, input, e.path, filters[e.name])
  if (query && node.query) input = setAt(m, node.me.input, input, node.query, query)
  if (token !== undefined && node.page) input = setAt(m, node.me.input, input, node.page.token, token)
  return input
}

/** The required filters of a collection that have no value yet, as the entries a person is to set (collection_filters); the collection makes no call while there are any. Those of them that are `head` are asked in a form at the collection's head, whose button lists. */
export const emptyFilters = (node, filters = {}) => node.filters.filter((e) => e.required && (filters[e.name] === undefined || filters[e.name] === ''))

/** The token of the next page a result holds, or none (collection_pages). */
export function nextToken(m, node, result) {
  const t = node.page && valueAt(m, node.schema, result, node.page.next)
  return t === null || t === '' ? undefined : t
}

/** Entries as a tree (the `tree` layout): {entry, children}, a thing whose parent isn't there at the top. */
export function nest(entries) {
  const by = new Map()
  const keys = new Set(entries.map((e) => e.key))
  for (const e of entries) if (e.parent !== undefined && keys.has(e.parent) && e.parent !== e.key) by.set(e.parent, [...(by.get(e.parent) ?? []), e])
  const seen = new Set()
  const build = (e) => {
    seen.add(e)
    return { entry: e, children: (by.get(e.key) ?? []).filter((c) => !seen.has(c)).map(build) }
  }
  return entries.filter((e) => e.parent === undefined || !keys.has(e.parent) || e.parent === e.key).map(build)
}

/** Entries in the columns of a board (the `board` layout): a lane {value, text, tone, entries} for each value of the group, in the enum's order where it is one; entries with no group in a last lane without a value. */
export function lanes(node, entries) {
  const out = (node.lanes ?? []).map((l) => ({ ...l, entries: entries.filter((e) => e.group?.value === l.value) }))
  for (const e of entries) if (e.group && !out.some((l) => l.value === e.group.value)) out.push({ ...e.group, entries: entries.filter((x) => x.group?.value === e.group.value) })
  const none = entries.filter((e) => !e.group)
  return none.length ? [...out, { entries: none }] : out
}

/** Entries along their time (the `timeline` layout), the earliest first, those without a time last. */
export const along = (entries) => entries.map((e, i) => [e, i]).sort(([a, i], [b, j]) => (Date.parse(a.time) || Infinity) - (Date.parse(b.time) || Infinity) || i - j).map(([e]) => e)

// -- Records (sparrow.views.rendering.records).

function record(m, f, x, at) {
  const s = source(m, f, x.call, at, 'a record')
  if (s.error) return note(s.error)
  const path = x.path ?? []
  const part = typeAt(m, s.schema, path)
  if (!part) return note(`the record's path [${path}] leads nowhere`)
  const wrong = badPath(m, part.schema, [...(x.groups ?? []).flatMap((g) => g.fields), ...itemList(x.item)], 'path')
  if (wrong) return note(wrong)
  return { t: 'record', f, at, ...s, path, thing: part.schema, item: itemPaths(m, part.schema, x.item), groups: x.groups, actions: x.actions ?? [] }
}

// The view a facet lists for the thing whose key type is the alias `alias`, a TypeId (thing_view_names and thing_view_name).
function thingView(m, f, alias) {
  for (const t of Object.values(f.types)) {
    const [id, ...more] = rolesOf(m, t.schema).id ?? []
    const name = words(t.name).toLowerCase().replaceAll(' ', '-')
    if (id && !more.length && typeOfAlias(m, typeAt(m, t.schema, id).schema) === alias && f.views?.includes(name)) return name
  }
  return undefined
}

// A field of a record, by what it is for (field_kinds): `kind` body (as `content`), list of things (as `collection`), url, image, id, ref (a way to open the thing a key names), badge or value.
function fieldOf(m, node, thing, path) {
  const hit = typeAt(m, node.thing, path)
  const value = hit && valueAt(m, node.thing, thing, path)
  if (value === undefined) return undefined
  const s = hit.schema
  const u = shape(m, s)
  const base = { path, label: title(s, hit.names.at(-1)), schema: s, value }
  const role = roleOf(m, s)
  const at = { item: { schema: node.thing, value: thing }, input: node.at.input }
  if (role === 'body') return { ...base, kind: 'content', node: content(m, node.f, { path }, at) }
  if (kind(u) === 'list' && rolesOf(m, u.items).id?.length === 1) return { ...base, kind: 'collection', node: collection(m, node.f, { path }, at) }
  if (role === 'url' && safeUrl(value)) return { ...base, kind: 'url', href: safeUrl(value) }
  if (role === 'image' && imageOf(m, s, value)) return { ...base, kind: 'image', src: imageOf(m, s, value) }
  if (role === 'id') return { ...base, kind: 'id', text: format(m, s, value) }
  const to = linkOf(m, node.f, s, value)
  if (to) return { ...base, kind: 'ref', text: to.label, link: to }
  const alias = typeOfAlias(m, s)
  const view = alias !== undefined && thingView(m, node.f, alias)
  if (view) return { ...base, kind: 'ref', text: format(m, s, value), link: { t: 'link', view, label: format(m, s, value), input: { type: alias, schema: node.f.types[alias].schema, value } } }
  if (role === 'status' || ['enum', 'union'].includes(kind(u))) return { ...base, kind: 'badge', badge: badge(m, s, value) }
  return { ...base, kind: 'value', tree: draw(m, node.f, s, value), text: format(m, s, value) }
}

// The TypeId of the alias a field's type is, through optionals; none where it is no alias.
function typeOfAlias(m, s) {
  for (;;) {
    if (s?.$ref) return m.schemas[s.$ref.split('/').pop()]?.['x-sparrow-type']
    const any = s?.anyOf
    if (any?.length !== 2 || !any.some((x) => x.type === 'null')) return undefined
    s = any.find((x) => x.type !== 'null')
  }
}

/**
 * A record of a result of its call, or of its item at hand: `heading` as an
 * entry's parts without a summary (its title the key where it has none), `groups` of fields, each {label, kind,
 * ...} by what the field is for, and its `actions` as nodes. None where the
 * thing is absent.
 */
export function recordOf(m, node, value = node.value) {
  const thing = valueAt(m, node.schema, value, node.path)
  if (thing === undefined) return undefined
  const { summary: _, ...heading } = parts(m, node.thing, node.item, thing)
  const key = node.item.id && valueAt(m, node.thing, thing, node.item.id)
  if (heading.title === undefined && key !== undefined) heading.title = String(key)
  const shown = new Set(['title', 'subtitle', 'status', 'time', 'person', 'image'].map((p) => node.item[p]).concat(node.item.badges).filter((p) => p?.length === 1).map((p) => p[0]))
  const u = shape(m, node.thing)
  const rest = kind(u) === 'struct' ? members(m, u).filter((y) => !shown.has(y[1])).map((y) => [y[1]]) : []
  const gs = node.groups ?? [{ fields: rest }]
  const out = kind(u) === 'struct' ? gs.map((g) => ({ title: g.title, fields: g.fields.map((p) => fieldOf(m, node, thing, p)).filter(Boolean) })) : [{ fields: [{ label: '', kind: 'value', schema: node.thing, value: thing, path: [], tree: draw(m, node.f, node.thing, thing), text: format(m, node.thing, thing) }] }]
  const at = { item: { schema: node.thing, value: thing }, input: node.at.input }
  return { thing: at.item, heading, groups: out, actions: commands(m, node.f, node.actions, at) }
}

// -- Content and metrics.

function content(m, f, x, at) {
  const s = source(m, f, x.call, at, 'a content')
  if (s.error) return note(s.error)
  const path = x.path ?? []
  if (!typeAt(m, s.schema, path)) return note(`the content's path [${path}] leads nowhere`)
  const { type, beside, bytes } = mediaOf(m, s.schema, path)
  return { t: 'content', f, at, ...s, path, mediaType: x.mediaType ?? type, mediaPath: beside, bytes, stream: !!s.me?.outStream, actions: x.actions ?? [] }
}

/** The body a result, or an item of a stream, gives a content (see bodyOf), and its commands with that value at hand; none where the body is absent. */
export function contentOf(m, node, value = node.value) {
  const v = valueAt(m, node.schema, value, node.path)
  if (typeof v !== 'string') return undefined
  const type = node.mediaType ?? (node.mediaPath && valueAt(m, node.schema, value, node.mediaPath)) ?? 'text/plain'
  return { ...bodyOf(type, v, node.bytes), actions: commands(m, node.f, node.actions, { item: { schema: node.schema, value }, input: node.at.input }) }
}

function metric(m, f, x, at) {
  const s = source(m, f, x.call, at, 'a metric')
  if (s.error) return note(s.error)
  const path = x.path ?? []
  const part = typeAt(m, s.schema, path)
  if (!part) return note(`the metric's path [${path}] leads nowhere`)
  if (x.of && kind(shape(m, typeAt(m, s.schema, x.of)?.schema ?? {})) !== 'number') return note('the metric\'s `of` is no number')
  return { t: 'metric', f, at, ...s, path, shown: part.schema, label: x.label ?? (part.names.length ? title(part.schema, part.names.at(-1)) : (s.me?.title ?? '')), of: x.of }
}

/** A metric's value: its `label`, `text` by its type and unit, `tone` where the value has one, and its `share` of `of`, from 0 to 1; none where the value is absent. */
export function metricOf(m, node, value = node.value) {
  const v = valueAt(m, node.schema, value, node.path)
  if (v === undefined) return undefined
  const max = node.of && valueAt(m, node.schema, value, node.of)
  return compact({ label: node.label, text: format(m, node.shown, v), tone: toneOf(m, node.shown, v), share: typeof max === 'number' && max > 0 && typeof v === 'number' ? Math.min(Math.max(v / max, 0), 1) : undefined })
}

// -- CommonMark, without raw HTML (sparrow.views.descriptions.media_types.commonmark_safe).

/**
 * A text of CommonMark as blocks of plain data, which a renderer draws in its
 * own way: p, h (level), ul and ol (items of blocks, tight), quote, code
 * (lang), hr; and inlines: text, em, strong, del, code, br, a (href, only a
 * safe one) and img (src, alt). Raw HTML stays text. It reads headings,
 * paragraphs, lists, quotes, code, emphasis, links and images, not tables or
 * references.
 */
export function markdown(text) {
  return blocks(text.replace(/\r\n?/g, '\n').split('\n'))
}

const LIST = /^( {0,3})([-+*]|\d{1,9}[.)])([ \t]+|$)(.*)$/
const FENCE = /^ {0,3}(`{3,}|~{3,})[ \t]*([^`\s]*)[^`]*$/
const HR = /^ {0,3}([-*_])([ \t]*\1){2,}[ \t]*$/
const ATX = /^ {0,3}(#{1,6})(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$/
const startsBlock = (l) => FENCE.test(l) || ATX.test(l) || HR.test(l) || /^ {0,3}>/.test(l) || (LIST.test(l) && /^ {0,3}([-+*]|1[.)])([ \t]+\S|$)/.test(l))

function blocks(lines) {
  const out = []
  let para = []
  const end = () => { if (para.length) out.push({ t: 'p', c: inline(para.join('\n').trim()) }); para = [] }
  for (let i = 0; i < lines.length;) {
    const line = lines[i]
    let hit
    if (!line.trim()) { end(); i++; continue }
    if ((hit = FENCE.exec(line))) {
      end()
      const body = []
      for (i++; i < lines.length && !new RegExp(`^ {0,3}${hit[1][0]}{${hit[1].length},}[ \\t]*$`).test(lines[i]); i++) body.push(lines[i])
      i++
      out.push({ t: 'code', lang: hit[2] || undefined, text: body.join('\n') })
    } else if ((hit = ATX.exec(line))) {
      end()
      out.push({ t: 'h', level: hit[1].length, c: inline(hit[2] ?? '') })
      i++
    } else if (para.length && (hit = /^ {0,3}(=+|-+)[ \t]*$/.exec(line))) {
      out.push({ t: 'h', level: hit[1][0] === '=' ? 1 : 2, c: inline(para.join('\n').trim()) })
      para = []
      i++
    } else if (HR.test(line)) {
      end()
      out.push({ t: 'hr' })
      i++
    } else if (/^ {0,3}>/.test(line)) {
      end()
      const body = []
      for (; i < lines.length && lines[i].trim() && (/^ {0,3}>/.test(lines[i]) || !startsBlock(lines[i])); i++) body.push(lines[i].replace(/^ {0,3}> ?/, ''))
      out.push({ t: 'quote', c: blocks(body) })
    } else if ((hit = LIST.exec(line)) && (!para.length || startsBlock(line))) {
      end()
      i = list(lines, i, out)
    } else if (!para.length && /^( {4}|\t)/.test(line)) {
      const body = []
      for (; i < lines.length && (!lines[i].trim() || /^( {4}|\t)/.test(lines[i])); i++) body.push(lines[i].replace(/^( {4}|\t)/, ''))
      while (!body.at(-1)?.trim() && body.length) body.pop()
      out.push({ t: 'code', text: body.join('\n') })
    } else {
      para.push(line.trimStart())
      i++
    }
  }
  end()
  return out
}

// A list from line i: items of blocks. Returns the line after it.
function list(lines, i, out) {
  const ordered = /\d/.test(LIST.exec(lines[i])[2])
  const items = []
  const first = LIST.exec(lines[i])
  let tight = true
  while (i < lines.length) {
    const hit = LIST.exec(lines[i])
    if (!hit || /\d/.test(hit[2]) !== ordered || (!ordered && hit[2] !== first[2]) || HR.test(lines[i])) break
    const width = hit[1].length + hit[2].length + (hit[3].length > 4 || !hit[4] ? 1 : hit[3].length)
    const body = [hit[4]]
    let blank = false
    for (i++; i < lines.length; i++) {
      const l = lines[i]
      if (!l.trim()) { body.push(''); blank = true; continue }
      if (/^ */.exec(l)[0].length >= width) { body.push(l.slice(width)); blank = false; continue }
      if (blank || startsBlock(l) || LIST.test(l)) break
      body.push(l.trim()) // lazy continuation of a paragraph
    }
    const trailing = body.length && !body.at(-1)
    while (body.length && !body.at(-1)) body.pop()
    if (body.includes('') || (trailing && i < lines.length && LIST.test(lines[i]))) tight = false
    items.push(blocks(body))
  }
  out.push({ t: ordered ? 'ol' : 'ul', ...(ordered ? { start: Number(first[2].slice(0, -1)) } : {}), tight, items })
  return i
}

const PUNCT = /[!-/:-@[-`{-~]/
const ENTITIES = { '&amp;': '&', '&lt;': '<', '&gt;': '>', '&quot;': '"', '&#39;': "'" }

function inline(s) {
  const out = []
  let text = ''
  const flush = () => {
    if (text) out.push({ t: 'text', text })
    text = ''
  }
  const alnum = (c) => /[\p{L}\p{N}]/u.test(c ?? '')
  for (let i = 0; i < s.length;) {
    const c = s[i]
    const rest = s.slice(i)
    let hit
    if (c === '\\' && PUNCT.test(s[i + 1] ?? '')) { text += s[i + 1]; i += 2 } else if (c === '\\' && s[i + 1] === '\n') { flush(); out.push({ t: 'br' }); i += 2 } else if (c === '\n') {
      const hard = / {2,}$/.test(text)
      text = text.replace(/ +$/, '')
      if (hard) { flush(); out.push({ t: 'br' }) } else text += '\n'
      i++
    } else if (c === '`') {
      const run = /^`+/.exec(rest)[0]
      const close = new RegExp('(?<!`)' + run + '(?!`)').exec(s.slice(i + run.length))
      if (!close) { text += run; i += run.length } else {
        flush()
        out.push({ t: 'code', text: s.slice(i + run.length, i + run.length + close.index).replace(/\n/g, ' ').replace(/^ (.*\S.*) $/, '$1') })
        i += run.length + close.index + run.length
      }
    } else if (c === '<' && (hit = /^<([a-z][a-z0-9+.-]*:[^\s<>]*)>/i.exec(rest))) {
      flush()
      const href = safeUrl(hit[1])
      out.push(href ? { t: 'a', href, c: [{ t: 'text', text: hit[1] }] } : { t: 'text', text: hit[0] })
      i += hit[0].length
    } else if ((c === '[' || (c === '!' && s[i + 1] === '[')) && (hit = linkAt(s, i + (c === '!' ? 1 : 0)))) {
      flush()
      const image = c === '!'
      if (image) out.push((hit.src = safeUrl(hit.dest, true)) ? { t: 'img', src: hit.src, alt: plain(inline(hit.label)), ...(hit.title ? { title: hit.title } : {}) } : { t: 'text', text: plain(inline(hit.label)) })
      else {
        const href = safeUrl(hit.dest)
        const kids = inline(hit.label)
        if (href) out.push({ t: 'a', href, ...(hit.title ? { title: hit.title } : {}), c: kids })
        else out.push(...kids)
      }
      i = hit.end
    } else if ((hit = /^(\*\*\*|\*\*|__|~~|\*|_)(?=\S)/.exec(rest)) && !(hit[1][0] === '_' && alnum(s[i - 1])) && (hit.close = closer(s, i, hit[1])) > 0) {
      flush()
      const kids = inline(s.slice(i + hit[1].length, hit.close))
      out.push(hit[1] === '***' ? { t: 'em', c: [{ t: 'strong', c: kids }] } : { t: { '**': 'strong', __: 'strong', '~~': 'del' }[hit[1]] ?? 'em', c: kids })
      i = hit.close + hit[1].length
    } else if (c === '&' && (hit = /^&(?:amp|lt|gt|quot|#39);/.exec(rest))) { text += ENTITIES[hit[0]]; i += hit[0].length } else { text += c; i++ }
  }
  flush()
  return out.reduce((all, n) => (n.t === 'text' && all.at(-1)?.t === 'text' ? [...all.slice(0, -1), { t: 'text', text: all.at(-1).text + n.text }] : [...all, n]), [])
}

// Where the run that closes the emphasis opened at i ends: not after white space, and for _ not before a letter.
function closer(s, i, d) {
  for (let j = i + d.length; j < s.length; j++) {
    if (s[j] === '\\') { j++; continue }
    if (s[j] === '`') { const k = s.indexOf('`', j + 1); if (k > 0) j = k; continue }
    if (!s.startsWith(d, j)) continue
    if (d.length === 1 && (s[j + 1] === d || s[j - 1] === d)) { if (s[j + 1] === d) j++; continue }
    if (/\s/.test(s[j - 1]) || (d[0] === '_' && /[\p{L}\p{N}]/u.test(s[j + d.length] ?? ''))) continue
    return j
  }
  return -1
}

// A link or an image's [label](dest "title") that starts at the [ at i.
function linkAt(s, i) {
  let depth = 0
  let j = i
  for (; j < s.length; j++) {
    if (s[j] === '\\') j++
    else if (s[j] === '[') depth++
    else if (s[j] === ']' && !--depth) break
  }
  const tail = /^\(\s*(<[^>\n]*>|[^\s()]*(?:\([^\s()]*\)[^\s()]*)*)(?:\s+(?:"([^"]*)"|'([^']*)'))?\s*\)/.exec(s.slice(j + 1))
  if (j >= s.length || !tail) return undefined
  return { label: s.slice(i + 1, j), dest: tail[1].replace(/^<|>$/g, ''), title: tail[2] ?? tail[3], end: j + 1 + tail[0].length }
}

// The text of inlines, as an image's alt text.
const plain = (nodes) => nodes.map((n) => n.text ?? (n.c ? plain(n.c) : n.t === 'br' ? ' ' : (n.alt ?? ''))).join('')

// -- Constraints.

// What each format of a string holds (sparrow.views.descriptions.constraint_formats); a password has no shape.
const SHAPES = {
  email: [/^[^\s@]+@[^\s@]+$/, 'an e-mail address'],
  uri: [/^[a-z][a-z0-9+.-]*:\S*$/i, 'a URI'],
  date: [/^\d{4}-\d{2}-\d{2}$/, 'a date, as 2026-01-31'],
  time: [/^\d{2}:\d{2}:\d{2}(\.\d+)?(z|[+-]\d{2}:\d{2})$/i, 'a time, as 12:30:00Z'],
  hex: [/^[0-9a-f]*$/i, 'hexadecimal digits'],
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
  return node.entries.flatMap((e) => check(m, e.schema, entered[e.name], [e.label], e.required))
}

// -- Values.

// The columns of a table of structs: a field each, or the paths of a display.
const columns = (m, item, paths) =>
  (paths ?? members(m, item).map((x) => [x[1]])).flatMap((p) => {
    const t = typeAt(m, item, p)
    return t ? [{ path: p, schema: t.schema, title: title(t.schema, t.names.at(-1) ?? '') }] : []
  })
const cells = (m, f, item, cols, x) => cols.map((c) => draw(m, f, c.schema, valueAt(m, item, x, c.path)))

/**
 * A value drawn by its type (sparrow.views.rendering.elements.draw_values), as
 * a tree of text, fields, lists, tables and maps. An enum value or a union's
 * variant has its `tone` where the type gives one, a timestamp is `time`, a
 * struct's body is `content`, a number is its text with its unit.
 */
export function draw(m, f, s, v) {
  const u = shape(m, s)
  const k = kind(u)
  if (v === null || v === undefined || k === 'unit') return { k: 'none' }
  const to = linkOf(m, f, s, v)
  if (to) return { k: 'ref', v: to.label, to: { facet: to.facet ?? f.name, view: to.view, ...(to.input ? { input: to.input } : {}) } }
  switch (k) {
    case 'struct': return { k: 'fields', f: members(m, u).filter(([name]) => v[name] != null).map(([name, tag, c]) => [title(c, name), roleOf(m, c) === 'body' && typeof v[name] === 'string' ? bodyField(m, u, v, tag, name) : draw(m, f, c, v[name])]) }
    case 'union': {
      const [name] = Object.keys(v)
      const hit = members(m, u).find((x) => x[0] === name)
      return compact({ k: 'variant', title: hit ? title(hit[2], name) : name, v: draw(m, f, hit?.[2], v[name]), tone: toneOf(m, s, v) })
    }
    case 'enum': return compact({ k: 'text', v: valueTitle(u, v), tone: toneOf(m, s, v) })
    case 'list': {
      const item = shape(m, u.items)
      if (kind(item) !== 'struct') return { k: 'list', items: v.map((x) => draw(m, f, itemsOf(m, s), x)) }
      const cols = columns(m, item)
      return { k: 'table', head: cols.map((c) => c.title), rows: v.map((x) => cells(m, f, item, cols, x)) }
    }
    case 'map': {
      const pairs = u.items ? v : Object.entries(v)
      const [ks, vs] = u.items ? u.items.prefixItems : [{ type: 'string' }, u.additionalProperties]
      return { k: 'map', entries: pairs.map(([a, b]) => [draw(m, f, ks, a), draw(m, f, vs, b)]) }
    }
    case 'bytes': return bytesTree(u, v)
    case 'number': return { k: 'text', v: amount(unitOf(m, s), v) }
    case 'dynamic': {
      const t = f.types[v.type]
      return t ? { k: 'variant', title: words(t.name), v: draw(m, f, t.schema, v.value) } : { k: 'text', v: JSON.stringify(v.value) }
    }
    case 'text': if (u.format === 'date-time') return { k: 'time', v }
  }
  return { k: 'text', v: String(v) }
}

// A struct's field of role body, drawn as content of its media type (draw_values).
function bodyField(m, u, v, tag, name) {
  const { type, beside, bytes } = mediaOf(m, u, [tag])
  return { k: 'content', c: bodyOf(type ?? (beside && valueAt(m, u, v, beside)) ?? 'text/plain', v[name], bytes) }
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
  if (!display?.key) onReopen(items, () => box.replaceChildren()) // a stream that opens again says what there is anew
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

/**
 * The request of a call: a POST to the method's route with its input as JSON;
 * for an upload, its byte stream's bytes (base64 in the input) as the body and
 * the rest of its input as the query parameter `input` (byte_routes).
 */
export function request(m, me, input) {
  if (me.upload !== undefined) {
    if (me.upload === '') return { path: me.path, body: fromBase64(input), type: 'application/octet-stream' }
    const { [me.upload]: data, ...rest } = input ?? {}
    return { path: me.path + (Object.keys(rest).length ? '?input=' + encodeURIComponent(JSON.stringify(rest)) : ''), body: fromBase64(data), type: 'application/octet-stream' }
  }
  const wrap = input ?? (kind(shape(m, me.input)) === 'struct' ? {} : null)
  return { path: me.path, body: JSON.stringify(wrap), type: 'application/json' }
}

/** What a failed call says (sparrow.views.rendering.calls.call_errors): its title, status, code and message, and its details drawn by their type. */
export function problem(m, f, p) {
  const t = f?.types[p.details?.type]
  return {
    title: words(p.code ?? 'error'), status: p.status, code: p.code, detail: p.detail ?? '',
    details: t ? { title: words(t.name), tree: draw(m, f, t.schema, p.details.value) } : undefined,
  }
}

/** How long, in ms, a stream waits before each try to open again; a stream that fails once more after these are used, with no item between, gives up. */
export const reopenWaits = [500, 1000, 2000, 4000, 8000, 16000]

/** Whether a call's failure is one a later try may not meet (sparrow.views.rendering.calls.reopen): the hub going away or unavailable, a gateway answering for a hub that restarts, or a connection that dropped, which `fetch` reports as a TypeError. */
export function passes(e) {
  const p = e?.problem
  return p ? p.code === 'going_away' || p.code === 'unavailable' || p.status === 502 || p.status === 503 || p.status === 504 : e instanceof TypeError
}

/**
 * The items of a stream that `open` makes, opened again after a wait where it fails for a reason that `passes`
 * (sparrow.views.rendering.calls.reopen), so that its reader sees the items alone and keeps what it drew. `again`
 * may answer a failure by another way, such as a renewed token, and is asked once between two items; where it
 * says so the stream opens again at once. A failure that doesn't pass, or one after the last of `waits` with no item
 * between, goes to the reader, as does an abort of `signal`. A reader that adds items to what it holds says through
 * `onReopen` what to drop when the first item of a stream that opened again arrives.
 */
export function reopening(open, { signal, again, waits = reopenWaits } = {}) {
  let fresh
  let reopened = false
  const items = (async function* () {
    let failed = 0
    let answered = false
    for (;;) {
      try {
        for await (const x of await open()) {
          failed = 0
          answered = false
          if (reopened) {
            reopened = false
            fresh?.()
          }
          yield x
        }
        return
      } catch (e) {
        if (signal?.aborted) throw e
        if (!answered && again && (await again(e))) {
          answered = true
          reopened = true
          continue
        }
        if (!passes(e) || failed >= waits.length) throw e
        reopened = true
        await new Promise((done) => {
          const stop = () => (clearTimeout(t), done())
          const t = setTimeout(() => (signal?.removeEventListener('abort', stop), done()), waits[failed++])
          signal?.addEventListener('abort', stop, { once: true })
        })
        if (signal?.aborted) throw e
      }
    }
  })()
  items.onReopen = (f) => (fresh = f)
  return items
}

/**
 * The `again` of `reopening` for a stream the hub ends as `unauthenticated` once the token that opened it runs out
 * (sparrow.reference_server.shell_renew, sparrow.heron.tools.vscode.hub_tokens): it asks `renew(used)` for a token to
 * open the stream with, `used` being what `used()` says the stream was opened with, and answers the failure where
 * there is one. A stream opened with no token has none to renew.
 */
export const renewing = (used, renew) => async (e) => {
  const was = used()
  return (e?.problem?.code === 'unauthenticated' || e?.problem?.status === 401) && was !== undefined && !!(await renew(was))
}

/** Has `fresh` called before the first item of `items` that follows its opening again, where `items` can open again: a reader that adds each item to what it holds drops it there, so no entry shows twice. */
export const onReopen = (items, fresh) => void items.onReopen?.(fresh)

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
