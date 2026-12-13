// What a renderer decides, with no page in it (sparrow.views.rendering): the
// hub's OpenAPI document, a view, the state it holds and what a person does go
// in; what to draw and which calls to make come out, as plain data. The web
// shell (app.js) and the editor extension each draw these nodes in their own
// way; view.d.ts types them. nav.js does the same for a navigation.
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
// node's own `value`, into what is drawn. Every planned node has a `slot`, by which a
// renderer carries what a person did to it over to the node of the next plan,
// and a `sig`, which says whether the node itself, apart from the elements it
// holds, is the one it drew.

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
    if (f && schema['x-sparrow-type'] !== undefined) f.types[schema['x-sparrow-type']] = { name: key.slice(name.length + 1), schema, ref: { $ref: '#/components/schemas/' + key } }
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

// The built-in types by TypeId (sparrow.schema.types), as the document writes their schemas.
const BUILTIN = [
  { type: 'null' }, { type: 'boolean' }, { type: 'integer' }, { type: 'integer', minimum: 0 }, { type: 'number' }, { type: 'number' }, { type: 'string' },
  { type: 'string', contentEncoding: 'base64' }, { type: 'string', format: 'date-time' }, { type: 'string', format: 'uuid' },
  { type: 'object', required: ['type', 'value'], additionalProperties: false, properties: { type: { type: 'integer', minimum: 0 }, value: {} } }, { type: 'string' },
]

/** The schema of a type of a facet by its TypeId, a built-in one or a named one (as the alias that names it, so its roles and references stay); none where the facet has no such type. */
export const typeById = (f, id) => (id < 32 ? BUILTIN[id] : f?.types[id]?.ref)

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
    const summary = [me.service, me.name].filter(Boolean).join('.')
    return { section: { title: me.title, collapsed: true, summary, body: [...(me.description ? [{ text: { text: me.description } }] : []), element] } }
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
    case 'title': case 'subtitle': case 'summary': case 'body': case 'media_type': case 'url': case 'facet': case 'file_path': case 'file_revision': return k === 'text'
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
  if (k === 'struct') {
    const path = rolesOf(m, u).title?.[0]
    const text = path && valueAt(m, u, v, path)
    if (text) return { text, tone }
  }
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

// -- Sources, state and conditions (sparrow.views.state).
//
// What is at hand is `at`: `item` and `input`, each {schema, value}, and `state`, by name {schema, value, many}.

const STATE_NAME = /^[a-z][a-z0-9_]*$/
const ID_RE = /^[A-Za-z0-9_.-]{1,64}$/
const LITERALS = { bool: 'boolean', int: 'integer', text: 'string' }

// The value a source reaches, with its schema, or the problem. A literal alone has the type of its kind; the part of a value that is absent has no value.
// `typeOnly` checks a source and gives its schema with no value, so a read it names isn't made. A read with no value
// yet, or one that failed, throws `Waiting` (sparrow.views.reactive.dependencies).
function sourceAt(m, from, at, typeOnly = false) {
  const [k] = Object.keys(from ?? {})
  if (k === 'value') {
    const [[t, v]] = Object.entries(from.value)
    return { schema: { type: LITERALS[t] }, value: v }
  }
  if (k === 'read') return at.reads instanceof ReadScope ? at.reads.read(m, from.read, typeOnly) : { error: `the read ${from.read?.name} is in a view without reads` }
  if (k === 'compute') return computeAt(m, from.compute, at, typeOnly)
  let src
  let path
  if (k === 'state') {
    src = at.state?.[from.state.name]
    path = from.state.path ?? []
    if (!src) return { error: `the state ${from.state.name} isn't declared` }
  } else if (k === 'item' || k === 'input') {
    src = at[k]
    path = from[k]
    if (!src) return { error: k === 'item' ? 'an item source has no item at hand' : 'an input source is in a view without an input' }
  } else return { error: "a source of a kind this renderer doesn't know" }
  const t = typeAt(m, src.schema, path)
  return t ? { schema: t.schema, value: valueAt(m, src.schema, src.value, path) } : { error: `[${path}] leads nowhere from where it starts` }
}

// What a source gives the part of type `s` that it sets (assign_sources, assign_items, literal_conversion): {v}, {} where it reaches no value, or {error}. `current` is what the part holds, to which a value of the type of a list's items is added.
function take(m, s, from, at, current) {
  if (from.value) {
    const target = shape(m, s)
    const adds = kind(target) === 'list'
    const lit = literal(m, adds ? target.items : s, from.value)
    if (!lit) return { error: `the literal ${JSON.stringify(from.value)} doesn't read as the value it sets` }
    return { v: adds ? [...(current ?? []), lit.v] : lit.v }
  }
  const r = sourceAt(m, from, at)
  if (r.error) return r
  const adds = kind(shape(m, s)) === 'list' && sig(m, r.schema) === sig(m, shape(m, s).items)
  if (!adds && sig(m, r.schema) !== sig(m, s)) return { error: 'a source reaches a value of another type than the part it sets' }
  if (r.value === undefined) return {}
  return { v: adds ? [...(current ?? []), r.value] : r.value }
}

// Addresses keep only the value and optional type id. Read the type from
// the opened facet for both the initial state and the elements (input_restored).
function viewInput(f, v, input) {
  if (!input || v.input === undefined || (input.type !== undefined && input.type !== v.input)) return
  const schema = typeById(f, v.input)
  if (schema) return { type: v.input, schema, value: input.value }
}

/** The state a view declares, by name: {schema, many, value} each, the value from its `initial`; or `{error}` where it doesn't resolve (state_unresolved, state_initial). */
export function initialState(m, f, v, input) {
  input = viewInput(f, v, input)
  const state = {}
  for (const d of v.state ?? []) {
    const base = typeById(f, d.type)
    if (!STATE_NAME.test(d.name ?? '') || d.name in state || !base) return { error: `the view's state ${d.name} doesn't resolve: its name breaks the grammar or is declared twice, or its type is none` }
    state[d.name] = { schema: d.many ? { type: 'array', items: base } : base, many: !!d.many }
  }
  for (const d of v.state ?? []) {
    if (!d.initial) continue
    const r = take(m, state[d.name].schema, d.initial, { input }, undefined)
    if (r.error) return { error: `the state ${d.name} starts from something that doesn't resolve: ${r.error}` }
    state[d.name].value = r.v
  }
  return { state }
}

/** The state of a new view, the values of the old one kept for each name and type the new one declares too (state_kept). */
export function carryState(m, old, next) {
  const out = {}
  for (const [name, s] of Object.entries(next)) out[name] = old?.[name] && sig(m, old[name].schema) === sig(m, s.schema) && old[name].many === s.many ? { ...s, value: old[name].value } : s
  return out
}

/** The state with one value written, as a person sets it; the same where the state isn't declared. */
export const writeState = (state, name, value) => (state[name] ? { ...state, [name]: { ...state[name], value } } : state)

/**
 * The state after the writes of an action or a form, in order, each from the values at hand with the writes before it done
 * (writes, write_timing); `{error}` where one doesn't resolve. A write with no `from` unsets.
 */
export function applyWrites(m, state, writes = [], at = {}) {
  return writeValues(m, state, writes, at, false)
}

// During planning, resolve the sources into a temporary state in write order. Let the enclosing node
// wait for any missing read before offering the command. The real writes use the values at execution.
function writeValues(m, state, writes, at, planning) {
  let st = state
  for (const w of writes) {
    const s = st[w.state]
    if (!s) return { error: `the state ${w.state} isn't declared` }
    const value = () => w.from ? take(m, s.schema, w.from, { ...at, state: st }, undefined) : {}
    const r = planning ? value() : waiting(value, (e) => ({ error: e.message }))
    if (r.error) return { error: `a write to ${w.state}: ${r.error}` }
    st = writeState(st, w.state, r.v)
  }
  return { state: st }
}

/** Whether a value holds something (holds_value): it is there and is none of `false`, empty text, an empty list, set or map. */
export function holds(m, s, v) {
  if (v === undefined || v === null || v === false || v === '') return false
  if (Array.isArray(v)) return v.length > 0
  return !(kind(shape(m, s ?? {})) === 'map' && typeof v === 'object' && !Object.keys(v).length)
}

const byPoints = (a, b) => { const [x, y] = [[...a], [...b]]; for (let i = 0; i < Math.min(x.length, y.length); i++) if (x[i] !== y[i]) return x[i].codePointAt(0) - y[i].codePointAt(0); return x.length - y.length }

// How the value a source reaches compares with the literal, converted to the value's type.
function compare(m, c, at) {
  const r = sourceAt(m, c.source, at)
  if (r.error) throw new Error(r.error)
  const lit = literal(m, r.schema, c.value)
  if (!lit) throw new Error(`the literal ${JSON.stringify(c.value)} doesn't read as the value it is compared with`)
  if (r.value === undefined || r.value === null) return false
  const u = shape(m, r.schema)
  const order = { number: () => r.value - lit.v, text: () => byPoints(r.value, lit.v), enum: () => u.enum.indexOf(r.value) - u.enum.indexOf(lit.v) }[kind(u)]
  switch (c.op ?? 'equals') {
    case 'equals': return order ? order() === 0 : r.value === lit.v
    case 'less': return order ? order() < 0 : false
    case 'greater': return order ? order() > 0 : false
  }
  throw new Error("a comparison this renderer doesn't know")
}

/** Whether a condition is true of the values at hand (condition_values); throws where it doesn't resolve (condition_unresolved). */
export function test(m, cond, at = {}) {
  const [k] = Object.keys(cond)
  switch (k) {
    case 'holds': {
      const r = sourceAt(m, cond.holds, at)
      if (r.error) throw new Error(r.error)
      return holds(m, r.schema, r.value)
    }
    case 'compare': return compare(m, cond.compare, at)
    case 'not': return !test(m, cond.not, at)
    case 'all': return cond.all.map((c) => test(m, c, at)).every(Boolean)
    case 'any': return cond.any.map((c) => test(m, c, at)).some(Boolean)
  }
  throw new Error("a condition of a kind this renderer doesn't know")
}

// -- Reads and computed values (sparrow.views.reactive).
//
// A view declares its reads, each a name and a call; a source `{read: {name, path}}` reaches the value of one, and
// `{compute: {op, args}}` computes from other sources. A read is made only where an active element's source needs it
// (dependencies): planning a view with a `ViewReads` finds which ones, by evaluating its sources. Once a read answers,
// the host plans the view again.

/** What a source needs and doesn't have yet: a read still on its way, or one that failed (`problem`). */
class Waiting extends Error {
  constructor(read, problem) {
    super(problem ? `the read ${read} failed: ${problem.detail || words(problem.code ?? 'error')}` : `the read ${read} has no value yet`)
    this.read = read
    this.problem = problem
  }
}

// What `fn` gives, or what `or` makes of the Waiting it throws.
function waiting(fn, or) {
  try {
    return fn()
  } catch (e) {
    if (e instanceof Waiting) return or(e)
    throw e
  }
}

// A pending condition hides or disables its element. A rejected one explains the failure there.
function condition(m, cond, at) {
  return waiting(() => test(m, cond, at), (e) => {
    if (e.problem) throw e
    return false
  })
}

// The node in place of an element whose source waits: loading, or the read's failure.
const waitNode = (e) => (e.problem ? { t: 'note', text: e.message, read: e.read, problem: e.problem } : { t: 'note', text: 'Loading…', read: e.read, loading: true })

/** Whether a method is a read a view may make by itself (typed_bindings): idempotent, of effect read, with one value in and one out, no bytes. */
const safeRead = (me) => me.idempotent && me.effect === 'read' && !me.inStream && !me.outStream && !me.download && me.upload === undefined

// Whether an input lacks what its call needs: a required field, however deep, or the whole of a required one. A list
// or a map absent is empty.
function missing(m, s, v) {
  const u = shape(m, s)
  const k = kind(u)
  if (k === 'struct' && v === undefined && !u.required?.length) return false
  if (v === undefined || v === null) return !['unit', 'list', 'map'].includes(k) && !s?.anyOf?.some((x) => x.type === 'null')
  if (k !== 'struct') return false
  return members(m, u).some(([name, , c]) => (v[name] === undefined ? (u.required ?? []).includes(name) && missing(m, c, undefined) : missing(m, c, v[name])))
}

const same = (a, b) => JSON.stringify(a ?? null) === JSON.stringify(b ?? null)

// The ways into a ViewReads that planning uses, and no one else.
let readUse, readTouch, readSweep

/**
 * The reads of one open view (sparrow.views.reactive.dependencies): `run(method, input, signal)` makes a call, and
 * `changed()` is called, once for any number of reads that answer together, where the view is to be planned again. A
 * read is shared by every source that names it with the same input, made only where a plan needs it, and dropped,
 * its call aborted, where two plans in a row don't. An answer that comes after its read was dropped, made again or
 * disposed is ignored; one equal to the value before changes nothing.
 */
export class ViewReads {
  #run
  #changed
  #entries = new Map()
  #epoch = 0
  #disposed = false
  #queued = false

  static {
    readUse = (r, name, me, input) => r.#use(name, me, input)
    readTouch = (r, e) => { e.seen = r.#epoch }
    readSweep = (r) => r.#sweep()
  }

  constructor(run, changed) {
    this.#run = run
    this.#changed = changed
  }

  /** Whether any read is on its way. */
  get busy() {
    return [...this.#entries.values()].some((e) => e.ctl)
  }

  /** The reads of these names made again, of all where none are named; each keeps its value until the answer replaces it, unless the answer says access is lost. */
  refresh(names) {
    const want = names && new Set(names)
    for (const e of this.#entries.values()) if (!want || want.has(e.name)) this.#fetch(e)
  }

  /** Every read stopped and forgotten; `changed` isn't called again. */
  dispose() {
    this.#disposed = true
    for (const e of this.#entries.values()) e.ctl?.abort()
    this.#entries.clear()
  }

  // The entry of a read for its input, made where there is none.
  #use(name, me, input) {
    if (this.#disposed) return { status: 'loading' }
    const key = JSON.stringify([name, me.id, input ?? null])
    let e = this.#entries.get(key)
    if (!e) {
      e = { key, name, me, input, status: 'loading' }
      this.#entries.set(key, e)
      this.#fetch(e)
    }
    e.seen = this.#epoch
    return e
  }

  // After a plan: the reads neither it nor anything since the plan before used are dropped.
  #sweep() {
    for (const [key, e] of this.#entries) {
      if (e.seen >= this.#epoch) continue
      e.ctl?.abort()
      this.#entries.delete(key)
    }
    this.#epoch++
  }

  #fetch(e) {
    e.ctl?.abort()
    const ctl = (e.ctl = new AbortController())
    const live = () => !this.#disposed && e.ctl === ctl && this.#entries.get(e.key) === e
    Promise.resolve()
      .then(() => (live() ? this.#run(e.me, e.input, ctl.signal) : ctl))
      .then((v) => {
        if (v === ctl || !live()) return
        e.ctl = undefined
        const kept = e.status === 'ready' && same(e.value, v)
        Object.assign(e, { status: 'ready', value: v, error: undefined })
        if (!kept) this.#notify()
      }, (err) => {
        if (!live()) return
        e.ctl = undefined
        const p = err?.problem ?? { detail: err?.message ?? String(err) }
        if (e.status === 'ready' && !lostAccess(p)) { e.error = p; return } // a refresh that fails keeps what was shown (identity)
        Object.assign(e, { status: 'failed', value: undefined, error: p })
        this.#notify()
      })
  }

  #notify() {
    if (this.#queued || this.#disposed) return
    this.#queued = true
    queueMicrotask(() => {
      this.#queued = false
      if (!this.#disposed) this.#changed()
    })
  }
}

// The reads of one plan of a view: its declarations, the ViewReads that makes them, if any, and the view's input and
// state, in which a read's call is filled (typed_bindings). Its fields are its own, so a copy of a node's `at` carries
// none of it.
class ReadScope {
  #f
  #decls
  #live
  #scope
  #memo = new Map()
  #stack = new Set()

  constructor(f, decls, live, scope) {
    this.#f = f
    this.#decls = Array.isArray(decls) ? decls : []
    this.#live = live
    this.#scope = scope
  }

  has(name) {
    return this.#decls.some((d) => d?.name === name)
  }

  read(m, x, typeOnly) {
    const name = x?.name
    const path = x?.path ?? []
    const ds = this.#decls.filter((d) => d?.name === name)
    if (ds.length !== 1) return { error: ds.length ? `the read ${name} is declared twice` : `the read ${name} isn't declared` }
    const me = this.#f.methods[ds[0].call?.method]
    if (!me) return { error: `the read ${name} calls a method the facet doesn't have` }
    if (!safeRead(me)) return { error: `the read ${name} calls ${me.title}, which isn't a read a view makes by itself` }
    const t = typeAt(m, me.output, path)
    if (!t) return { error: `[${path}] leads nowhere from the read ${name}` }
    if (typeOnly) return { schema: t.schema }
    const r = this.#resolve(m, ds[0], me)
    if (r.error) return r
    const e = r.entry
    if (!e) return { schema: t.schema, value: undefined } // suspended: its call lacks what it needs
    if (e.status === 'loading') throw new Waiting(name)
    if (e.status === 'failed') throw new Waiting(name, e.error)
    return { schema: t.schema, value: valueAt(m, me.output, e.value, path) }
  }

  // The entry of a read for the input its call is filled with now; none where it lacks what it needs.
  #resolve(m, d, me) {
    const hit = this.#memo.get(d.name)
    if (hit) {
      if (hit.entry && this.#live) readTouch(this.#live, hit.entry)
      return hit
    }
    if (!this.#live) return { error: `the read ${d.name} needs a renderer that makes reads` }
    if (this.#stack.has(d.name)) return { error: `the read ${d.name} depends on itself` }
    this.#stack.add(d.name)
    try {
      const r = fill(m, me.input, d.call.set, { ...this.#scope, reads: this })
      const out = r.error ? { error: `the read ${d.name}: ${r.error}` } : missing(m, me.input, r.input) ? {} : { entry: readUse(this.#live, d.name, me, r.input) }
      this.#memo.set(d.name, out)
      return out
    } finally {
      this.#stack.delete(d.name)
    }
  }
}

// The operations a view computes with (sparrow.views.reactive.operations), with the least and most arguments each takes.
const OPS = {
  null: [0, 0], not: [1, 1], size: [1, 1], if: [3, 3], '-': [1, 2], '/': [2, 2], '%': [2, 2],
  '+': [2, Infinity], '*': [2, Infinity], and: [2, Infinity], or: [2, Infinity],
  '==': [2, 2], '!=': [2, 2], '<': [2, 2], '<=': [2, 2], '>': [2, 2], '>=': [2, 2],
}
const INT = { type: 'integer' }
const BOOL = { type: 'boolean' }

class Bad extends Error {}

// The type of a computation and, unless `typeOnly`, its value, or the problem (operations): its arguments are checked
// first, all of them, and only those the value needs are evaluated, so an alternative not taken reads nothing. A
// literal beside a typed value reads as that value's type. An absent operand of arithmetic leaves the result absent, as
// does a division by zero or a result no number holds.
function computeAt(m, x, at, typeOnly) {
  const op = x?.op
  const args = Array.isArray(x?.args) ? x.args : []
  const arity = Object.hasOwn(OPS, op) ? OPS[op] : undefined
  if (!arity) return { error: `${JSON.stringify(op)} is no operation a view computes` }
  if (args.length < arity[0] || args.length > arity[1]) return { error: `${op} takes ${arity[0] === arity[1] ? arity[0] : `${arity[0]} or more`} arguments, not ${args.length}` }
  const ts = args.map((a) => sourceAt(m, a, at, true))
  const bad = ts.find((t) => t.error)
  if (bad) return { error: `${op}: ${bad.error}` }
  // A literal beside a typed value reads as its type.
  const lits = []
  if (args.length === 2 || op === 'if') {
    const [i, j] = op === 'if' ? [1, 2] : [0, 1]
    for (const [a, b] of [[i, j], [j, i]]) {
      if (!args[a].value || args[b].value) continue
      if (kind(shape(m, ts[b].schema)) === 'unit') continue
      const lit = literal(m, ts[b].schema, args[a].value)
      if (!lit) return { error: `${op}: the literal ${JSON.stringify(args[a].value)} doesn't read as the value beside it` }
      lits[a] = lit.v
      ts[a] = { schema: ts[b].schema }
    }
  }
  const ks = ts.map((t) => kind(shape(m, t.schema)))
  const all = (k) => ks.every((x) => x === k)
  const comparable = () => sig(m, ts[0].schema) === sig(m, ts[1].schema)
  let schema
  switch (op) {
    case 'null': schema = { type: 'null' }; break
    case 'not': case 'and': case 'or':
      if (!all('bool')) return { error: `${op} takes bools` }
      schema = BOOL
      break
    case '==': case '!=':
      if (!comparable() && !ks.includes('unit')) return { error: `${op} compares values of different types` }
      schema = BOOL
      break
    case '<': case '<=': case '>': case '>=':
      if (!comparable() || !['number', 'text', 'enum'].includes(ks[0])) return { error: `${op} orders numbers, texts or values of one enum alike` }
      schema = BOOL
      break
    case '+': case '-': case '*': case '/': case '%':
      if (op === '+' && all('text')) { schema = { type: 'string' }; break }
      if (!all('number')) return { error: `${op} takes numbers${op === '+' ? ', or texts' : ''}` }
      schema = ts.every((t) => shape(m, t.schema).type === 'integer') ? INT : { type: 'number' }
      break
    case 'size':
      if (!['list', 'map', 'text', 'bytes'].includes(ks[0])) return { error: 'size takes a list, a map, a text or bytes' }
      schema = { type: 'integer', minimum: 0 }
      break
    case 'if':
      if (ks[0] !== 'bool') return { error: 'if takes a bool first' }
      if (sig(m, ts[1].schema) !== sig(m, ts[2].schema) && ks[1] !== 'unit' && ks[2] !== 'unit') return { error: 'if gives values of different types' }
      schema = ks[1] === 'unit' ? ts[2].schema : ts[1].schema
      break
  }
  if (typeOnly) return { schema }
  const val = (i) => {
    if (i in lits) return lits[i]
    const r = sourceAt(m, args[i], at)
    if (r.error) throw new Bad(r.error)
    return r.value ?? undefined
  }
  try {
    return { schema, value: evaluate(m, op, args.length, ts, schema, val) }
  } catch (e) {
    if (e instanceof Bad) return { error: `${op}: ${e.message}` }
    throw e
  }
}

// The value of an operation whose types are checked, `val(i)` the value of its i-th argument.
function evaluate(m, op, n, ts, schema, val) {
  const each = (fn) => Array.from({ length: n }, (_, i) => fn(i))
  const order = (a, b) => (kind(shape(m, ts[0].schema)) === 'enum' ? shape(m, ts[0].schema).enum.indexOf(a) - shape(m, ts[0].schema).enum.indexOf(b) : typeof a === 'string' ? byPoints(a, b) : a - b)
  switch (op) {
    case 'null': return undefined
    case 'not': return val(0) !== true
    case 'and': for (let i = 0; i < n; i++) if (val(i) !== true) return false; return true
    case 'or': for (let i = 0; i < n; i++) if (val(i) === true) return true; return false
    case '==': return same(val(0), val(1))
    case '!=': return !same(val(0), val(1))
    case '<': case '<=': case '>': case '>=': {
      const [a, b] = [val(0), val(1)]
      if (a === undefined || b === undefined) return false
      const d = order(a, b)
      return { '<': d < 0, '<=': d <= 0, '>': d > 0, '>=': d >= 0 }[op]
    }
    case 'size': {
      const v = val(0)
      if (v === undefined) return 0
      if (kind(shape(m, ts[0].schema)) === 'bytes') return bytesLength(v)
      return typeof v === 'string' ? [...v].length : Array.isArray(v) ? v.length : Object.keys(v).length
    }
    case 'if': return val(0) === true ? val(1) : val(2)
  }
  const vs = each(val)
  if (vs.some((v) => v === undefined)) return undefined
  if (schema.type === 'string') return vs.join('')
  const int = schema.type === 'integer'
  let r
  switch (op) {
    case '+': r = vs.reduce((a, b) => a + b); break
    case '*': r = vs.reduce((a, b) => a * b); break
    case '-': r = n === 1 ? -vs[0] : vs[0] - vs[1]; break
    case '/': r = vs[1] === 0 ? undefined : int ? Math.trunc(vs[0] / vs[1]) : vs[0] / vs[1]; break
    case '%': r = vs[1] === 0 ? undefined : vs[0] % vs[1]; break
  }
  return r === undefined || (int ? !Number.isSafeInteger(r) : !Number.isFinite(r)) ? undefined : r + 0 // no -0
}

// Inserted data as Markdown that reads as the text alone (operations: inserted values are data).
const literalMarkdown = (s) => s.replace(/\s*\r?\n\s*/g, ' ').replace(/[\\`*_~[\]()!<>&#+\-.|{}=]/g, '\\$&')

// The Markdown parts make (text_parts): a text literal as it is authored, any other source as its value's text, escaped.
function partsText(m, parts, at) {
  return parts.map((p) => {
    if (p?.value && 'text' in p.value) return p.value.text
    const r = sourceAt(m, p, at)
    if (r.error) throw new Error(r.error)
    return literalMarkdown(format(m, r.schema, r.value))
  }).join('')
}

// The elements a template draws (Display.template): those of its `each` for every item its source holds, in place of
// the display, each slotted under the item's key, so a renderer keeps an item's nodes where items move, come or go
// (identity). An item with no key is slotted by its place.
function template(m, f, x, at, slot) {
  const r = x.from ? sourceAt(m, x.from, at) : at.item ?? { error: 'a template without a source has no item at hand' }
  if (r.error) throw new Error(r.error)
  const d = x.display
  const path = d.path ?? []
  const part = typeAt(m, r.schema, path)
  if (!part) throw new Error(`the display's path [${path}] leads nowhere`)
  const list = kind(shape(m, part.schema)) === 'list'
  const item = list ? itemsOf(m, part.schema) : part.schema
  if (d.key && !typeAt(m, item, d.key)) throw new Error(`the template's key [${d.key}] leads nowhere from its items`)
  const v = valueAt(m, r.schema, r.value, path)
  const items = list ? v ?? [] : v === undefined ? [] : [v]
  const seen = new Map()
  const out = []
  items.forEach((value, i) => {
    const k = d.key ? valueAt(m, item, value, d.key) : undefined
    let name = k === undefined ? `#${i}` : JSON.stringify(k)
    const nth = seen.get(name) ?? 0
    seen.set(name, nth + 1)
    if (nth) name += `~${nth}`
    for (const { id: _, ...n } of plan(m, f, d.each ?? [], { ...at, item: { schema: item, value } })) out.push({ ...n, slot: `${slot}[${name}]${n.slot}` })
  })
  return out
}

// A call's input, filled from what is at hand.
function fill(m, s, set = [], at) {
  let input
  for (const { to, from } of set) {
    const target = typeAt(m, s, to)
    if (!target) return { error: `an assignment sets [${to}], which the input doesn't have` }
    const r = take(m, target.schema, from, at, valueAt(m, s, input, to))
    if (r.error) return { error: `[${to}]: ${r.error}` }
    if (r.v !== undefined) input = setAt(m, s, input, to, r.v)
  }
  return { input }
}

// A literal as a value of the type it sets (sparrow.views.model.inputs.literal_conversion).
export function literal(m, s, lit) {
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

// What a node reads its value from: the result of its call, the value of its `from`, or the item at hand.
function source(m, f, x, at, what) {
  const call = x.call
  if (x.from) {
    if (call) return { error: `${what} has both a call and a source` }
    const r = sourceAt(m, x.from, at)
    return r.error ? r : { schema: r.schema, value: r.value }
  }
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

const COMMANDS = ['action', 'form', 'link', 'menu']
const CHILDREN = { section: ['body', 'actions'], card: ['body', 'actions'], stack: ['body'], grid: ['body'], split: ['panes'], pane: ['body'], tabs: ['tabs'], menu: ['items'], notice: ['actions'], collection: ['commands'] }
const EMPHASES = ['primary', 'secondary', 'quiet', 'danger']
const PRESENTS = ['page', 'inline', 'dialog', 'sheet']

/** The commands of an element (sparrow.views.rendering.elements.commands): its action, form, link and menu elements as nodes, with `at` at hand. */
export function commands(m, f, elements = [], at = {}) {
  return plan(m, f, elements.filter((el) => COMMANDS.includes(Object.keys(el)[0])), at)
}

/** What a node says of itself apart from the elements it holds: whether the node it was is the one it is. */
// A node whose value comes `from` a source says that value too, as it may come of state or a read, and one whose text
// or label is made of parts says what they make.
const sigOf = (t, x, n, at) => JSON.stringify([n.t, n.text, Object.fromEntries(Object.entries(x ?? {}).filter(([k]) => !CHILDREN[t]?.includes(k))), n.t === 'link' ? n.input?.value : (n.input ?? n.base), n.entries?.map((e) => e.name), n.enabled, at.item?.value, ...(x?.parts ? [n.label] : []), ...(x?.from && !n.me ? [n.value] : []),
  ...(n.t === 'tabs' ? [n.tabs.map(({ slot, title, icon }) => [slot, title, icon])] : []),
  ...(n.t === 'menu' ? [n.items.map((item) => item.sig)] : []),
  ...(n.capability ? [n.arguments] : []),
])

/**
 * The elements of a view as what to draw, one node each, and notes where one doesn't resolve. An element whose `when` is
 * false is left out (when_shown). A node has a `slot`, by which a renderer finds it again in the next plan: its `id`, or
 * else its kind, its method and how many of them came before it, and a `sig`, which changes with whatever the node
 * itself says, apart from the elements it holds.
 */
export function plan(m, f, elements, at = {}, deferTabs = false) {
  const out = []
  const seen = new Map()
  for (const el of elements) {
    const [t] = Object.keys(el)
    const x = el[t]
    const id = (at.ids ? at.ids.has(x?.id) : ID_RE.test(x?.id ?? '')) ? x.id : undefined
    const base = id === undefined ? `${t}${x?.call ? ':' + x.call.method : ''}` : `${t}#${id}`
    const nth = seen.get(base) ?? 0
    seen.set(base, nth + 1)
    const slot = id === undefined ? `${base}~${nth}` : base
    try {
      if (x?.when && !condition(m, x.when, at)) continue // shown once what it tests is known
      if (t === 'show' && x?.display?.template && !x.call) {
        out.push(...template(m, f, x, at, slot))
        continue
      }
      const n = element(m, f, el, at, deferTabs)
      if (n) out.push(Object.assign(n, { slot, ...(id === undefined ? {} : { id }), sig: sigOf(t, x, n, at) }))
    } catch (e) { // an element this renderer can't read stays in its place, and the others stand (call_errors)
      if (e instanceof Waiting) out.push({ ...waitNode(e), slot, ...(id === undefined ? {} : { id }), sig: e.message })
      else out.push({ ...note(`an element can't be drawn: ${e.message}`), slot, sig: e.message })
    }
  }
  return out
}

// Where the contract's types hold elements, by field: `el` a list of elements, else the type of the value, or of each
// value of a list, that holds some in turn. A stack's enhancements are apart; no other field, a value of state or of a
// call among them, holds any.
const LISTS = {
  view: { actions: 'el', body: 'el' },
  show: { display: 'display' },
  display: { each: 'el' },
  action: { result: 'display' },
  form: { result: 'display', fields: 'field', steps: 'step' },
  step: { fields: 'field' },
  field: { options: 'collection' },
  input: { options: 'collection' },
  section: { actions: 'el', body: 'el' },
  embed: { fallback: 'el' },
  tabs: { tabs: 'section' },
  stack: { body: 'el' },
  grid: { body: 'el' },
  card: { actions: 'el', body: 'el' },
  split: { panes: 'pane' },
  pane: { body: 'el' },
  menu: { items: 'el' },
  collection: { actions: 'el', commands: 'el', bulk: 'el', group_actions: 'el', add: 'form', filters: 'field', each: 'el' },
  record: { actions: 'el' },
  content: { actions: 'el' },
  notice: { actions: 'el' },
}

// `x`, a value of type `t`, with each list of elements it holds, however deep in values of the contract's types, replaced
// by `fn` of it, a copy where any is; `part` is given each such value on the way.
function held(t, x, fn, part) {
  let y = x
  for (const [k, u] of Object.entries(LISTS[t] ?? {})) {
    const v = x[k]
    const one = (w) => {
      if (!w || typeof w !== 'object' || Array.isArray(w)) return w
      part?.(u, w)
      return held(u, w, fn, part)
    }
    const z = u === 'el' ? (Array.isArray(v) ? fn(v) : v) : Array.isArray(v) ? v.map(one) : one(v)
    if (z !== v) {
      if (y === x) y = { ...x }
      y[k] = z
    }
  }
  return y
}

// The values other than elements whose ids are counted: the panes, the tab sections, the form a collection adds with.
const NAMED = new Set(['pane', 'section', 'form'])

// Each element of a view, in every list of elements it holds and every branch of a stack whichever is drawn
// (ids_in_branches), and each pane, tab section and form a collection adds with among them.
function walk(list, fn) {
  for (const el of list ?? []) {
    const [t] = Object.keys(el ?? {})
    const x = el?.[t]
    if (!x || typeof x !== 'object') continue
    fn(t, x)
    held(t, x, (l) => (walk(l, fn), l), (u, y) => NAMED.has(u) && fn(u, y))
    if (t === 'stack' && Array.isArray(x.enhancements)) for (const e of x.enhancements) walk(e?.body, fn)
  }
}

// The ids of a view that are element ids and that no other element has (id_grammar).
function idsOf(v) {
  const count = new Map()
  const see = (_, x) => x.id !== undefined && count.set(x.id, (count.get(x.id) ?? 0) + 1)
  walk(v.actions, see)
  walk(v.body, see)
  return new Set([...count].filter(([id, n]) => n === 1 && ID_RE.test(String(id))).map(([id]) => id))
}

// The one form of a view's body where every other element there is a text or a notice (view_purpose).
function purposeOf(v) {
  const forms = v.body.filter((el) => 'form' in el)
  return forms.length === 1 && v.body.every((el) => 'form' in el || 'text' in el || 'notice' in el) ? forms[0].form : undefined
}

// -- Enhancements (sparrow.views.enhancements): a stack's branches of elements a renderer that draws more may draw instead of its body.

/** The element variants every renderer draws, of which a stack's body is made where it has enhancements. */
export const CORE = Object.freeze(['text', 'show', 'input', 'action', 'form', 'link', 'stack'])
/** The element variants this renderer draws: what a host draws where it gives none of its own to `planView`. */
export const RENDERS = Object.freeze(new Set([...CORE, 'section', 'collection', 'record', 'content', 'metric', 'notice', 'tabs', 'embed', 'grid', 'card', 'split', 'divider', 'media', 'icon', 'menu']))

const CORE_SET = new Set(CORE)

// Whether a list holds core elements alone, however deep, each stack among them with a body that isn't empty and
// likewise, their enhancements aside: each list's answer kept in `memo`, so a baseline is walked once however many
// stacks in it have enhancements.
function core(list, memo) {
  let ok = memo.get(list)
  if (ok !== undefined) return ok
  ok = list.every((el) => {
    const [t] = Object.keys(el ?? {})
    const x = el?.[t]
    let ok = CORE_SET.has(t) && !(t === 'stack' && !x?.body?.length)
    if (ok && x && typeof x === 'object') held(t, x, (l) => ((ok &&= core(l, memo)), l))
    return ok
  })
  memo.set(list, ok)
  return ok
}

// Whether a stack's body is a portable baseline (portable_baseline): not empty, and core however deep.
const portable = (body, memo) => Array.isArray(body) && body.length > 0 && core(body, memo)

// The elements of a list with each stack's enhancement chosen and each element the renderer doesn't draw expanded, and
// whether the renderer draws every one of them as it is.
function settle(list, c) {
  let ok = true
  const out = []
  for (const el of list) {
    const r = settleOne(el, c)
    ok &&= r.ok
    if (r.els) out.push(...r.els)
    else out.push(r.el)
  }
  return { list: out, ok }
}

// One element with its stacks' enhancements chosen, in every list of elements it holds: a stack's first branch with a
// body, whose requirements the renderer meets and all of whose elements it draws as they are, else its body
// (enhancement_chosen), its enhancements ignored where its body isn't a portable baseline (no_baseline); an element of a
// variant the renderer doesn't draw as its portable expansion (expansion), which counts as not drawn, so a branch that
// needs one is passed over for the next; and whether the renderer draws all it holds.
function settleOne(el, c) {
  const { supports, memo } = c
  const [t] = Object.keys(el ?? {})
  const x = el?.[t]
  if (!x || typeof x !== 'object') return { el, ok: supports.has(t) }
  if (t === 'stack' && x.capability) {
    const { capability, arguments: args, ...rest } = x
    if (!RENDERS.has(capability) && supports.has(capability) && portable(x.body, memo)) {
      return { el: { stack: { ...rest, capability, arguments: args } }, ok: true }
    }
    return settleOne({ stack: rest }, c)
  }
  if (t === 'stack' && 'enhancements' in x) {
    const { enhancements, ...rest } = x
    for (const e of portable(x.body, memo) && Array.isArray(enhancements) ? enhancements : []) {
      if (!Array.isArray(e?.body) || !e.body.length || !(e.requires ?? []).every((r) => supports.has(r))) continue
      const r = settle(e.body, c)
      if (r.ok) return { el: { stack: { ...rest, body: r.list } }, ok: supports.has(t) }
    }
    return settleOne({ stack: rest }, c)
  }
  if (!supports.has(t) && Object.hasOwn(EXPAND, t) && CORE.every((k) => supports.has(k))) {
    return { els: settle(EXPAND[t](x, c), c).list, ok: false }
  }
  let ok = supports.has(t)
  const y = held(t, x, (l) => {
    const r = settle(l, c)
    ok &&= r.ok
    return r.list
  })
  return { el: { [t]: y }, ok }
}

// -- Portable expansion (sparrow.views.reactive.expansion): an element of a built-in variant a renderer that draws the
// core elements doesn't, as core elements that show what it shows, from the same call or source made once, with its
// commands and its selection, its id and condition on the element in its place. What they hold is expanded in turn.

const own = (x) => ({ ...(x.id === undefined ? {} : { id: x.id }), ...(x.when ? { when: x.when } : {}) })
const from = (x) => (x.call ? { call: x.call } : x.from ? { from: x.from } : {})
const box = (x, body, more = {}) => (body.length ? [{ stack: { ...own(x), ...more, body } }] : [])
const line = (s, role) => (s ? [{ text: { text: s, role } }] : [])
const row = (els = []) => (els.length ? [{ stack: { axis: 'horizontal', wrap: true, body: els } }] : [])
const TONE_WORDS = { info: 'Note', positive: 'Done', caution: 'Caution', critical: 'Critical' }

// The schema of what a collection's call or source gives, where the view at hand says: none for the item at hand.
function sourceSchema({ m, f, v }, x) {
  if (!m || !f) return undefined
  const at = (s, p) => (s && typeAt(m, s, p ?? [])?.schema)
  if (x.call) return f.methods[x.call.method]?.output
  if (x.from?.read) return at(f.methods[(v.reads ?? []).find((r) => r.name === x.from.read.name)?.call?.method]?.output, x.from.read.path)
  if (x.from?.state) {
    const d = (v.state ?? []).find((d) => d.name === x.from.state.name)
    const s = d && typeById(f, d.type)
    return at(s && d.many ? { type: 'array', items: s } : s, x.from.state.path)
  }
  return undefined
}

const EXPAND = {
  section: (x) => box(x, [...line(x.title, 'heading'), ...line(x.summary, 'caption'), ...row(x.actions), ...(x.body ?? [])]),
  card: (x) => box(x, [...line(x.title, 'subheading'), ...line(x.summary, 'caption'), ...(x.body ?? []), ...row([...(x.open ? [{ link: x.open }] : []), ...(x.actions ?? [])])]),
  tabs: (x) => box(x, (x.tabs ?? []).map((section) => ({ section }))),
  grid: (x) => box(x, x.body ?? [], { axis: 'horizontal', wrap: true, ...(x.density ? { density: x.density } : {}) }),
  split: (x) => box(x, (x.panes ?? []).flatMap((p) => box(p, [...line(p.title, 'subheading'), ...(p.body ?? [])])), { axis: 'horizontal', wrap: true }),
  divider: (x) => [{ text: { ...own(x), text: x.label ?? '—', role: 'caption' } }],
  icon: (x) => (x.label ? [{ text: { ...own(x), text: x.label, role: 'caption' } }] : []),
  media: (x) => [{ link: { ...own(x), url: x.url, label: x.alt || 'Open media' } }],
  embed: (x) => box(x, x.fallback ?? []), // drawn nowhere but by its fallback (embed_fallback)
  // A menu's commands where the menu stands, each shown only where the menu would be.
  menu: (x) => (x.items ?? []).map((el) => {
    const [t] = Object.keys(el ?? {})
    const y = el?.[t]
    return !x.when || !y || typeof y !== 'object' ? el : { [t]: { ...y, when: y.when ? { all: [x.when, y.when] } : x.when } }
  }),
  notice: (x) => box(x, [...line(x.title ?? TONE_WORDS[x.tone], 'subheading'), { text: { text: x.text ?? '', parts: [{ value: { text: x.text ?? '' } }] } }, ...row(x.actions)]),
  metric: (x, c) => {
    const s = x.path?.length && sourceSchema(c, x)
    const p = s && typeAt(c.m, s, x.path)
    const label = x.label ?? (p ? title(p.schema, p.names.at(-1)) : x.path?.length ? undefined : x.call ? c.f?.methods[x.call.method]?.title : x.from?.read && !x.from.read.path?.length ? words(x.from.read.name) : undefined)
    const parts = [...(label ? [{ value: { text: `${literalMarkdown(label)}: ` } }] : []), { item: x.path ?? [] }, ...(x.of ? [{ value: { text: ' of ' } }, { item: x.of }] : [])]
    return [{ show: { ...own(x), ...from(x), display: { template: true, latest: true, each: [{ text: { text: label ?? '', parts } }] } } }]
  },
  content: (x) => [{ show: { ...own(x), ...from(x), display: x.actions?.length
    ? { template: true, each: [{ show: { display: { ...(x.path ? { path: x.path } : {}) } } }, ...row(x.actions)] }
    : { ...(x.path ? { path: x.path } : {}) } } }],
  record: (x) => {
    const fields = x.groups?.length ? [...new Set([x.item?.title, ...x.groups.flatMap((g) => g.fields ?? [])].filter(Boolean).map((p) => JSON.stringify(p)))].map((p) => JSON.parse(p)) : undefined
    const path = x.path ? { path: x.path } : {}
    return [{ show: { ...own(x), ...from(x), display: x.actions?.length
      ? { ...path, template: true, each: [{ show: fields ? { display: { fields } } : {} }, ...row(x.actions)] }
      : { ...path, ...(fields ? { fields } : {}) } } }]
  },
  // A collection as a show of its things, each with its open link, its commands and, for one chosen, a button that
  // chooses it, pressed already for the one chosen; with filters or a query, as a form that asks them and shows the
  // result so. Its commands and the form it adds with stand before it.
  collection: (x, c) => {
    const s = sourceSchema(c, x)
    const thing = s && c.m && thingType(c.m, s, x.path ?? [])
    const key = x.key ?? (thing ? rolesOf(c.m, thing).id?.[0] : undefined)
    const sel = x.select && !x.select.many && key && { name: x.select.state }
    const entry = [...(x.open ? [{ link: x.open }] : []), ...(x.actions ?? []),
      ...(sel ? [{ action: { label: 'Select', write: [{ state: sel.name, from: { item: key } }], enabled: { holds: { compute: { op: '!=', args: [{ state: sel }, { item: key }] } } } } }] : [])]
    const it = x.item && [x.item.title, x.item.subtitle, x.item.summary, x.item.status, x.item.time, x.item.person, ...(x.item.badges ?? [])].filter(Boolean)
    const fields = x.each ? undefined : x.columns ?? (it?.length ? it : undefined)
    const me = x.call && c.f?.methods[x.call.method]
    const streamKey = me?.outStream && key && [[...(x.path ?? []), ...key], key].find((p) => typeAt(c.m, me.output, p))
    const display = {
      ...(x.path ? { path: x.path } : {}), ...(fields ? { fields } : {}), ...(x.each ? { template: true } : {}),
      ...(x.each || entry.length ? { each: [...(x.each ?? []), ...row(entry)] } : {}),
      ...(!x.call && x.each && key ? { key } : streamKey ? { key: streamKey, ...(x.remove ? { remove: x.remove } : {}) } : {}),
    }
    const asked = [...(x.filters ?? []), ...(x.query ? [{ path: x.query, label: 'Search' }] : [])]
    const main = x.call && asked.length
      ? { form: { call: x.call, label: 'Filter', submit: 'Show', present: 'inline', fields: asked, result: display } }
      : { show: { ...from(x), display } }
    const head = [...row(x.commands), ...(x.add ? [{ form: x.add }] : [])]
    return head.length ? box(x, [...head, main]) : [{ [Object.keys(main)[0]]: { ...own(x), ...Object.values(main)[0] } }]
  },
}

/**
 * A view with each stack that has enhancements holding the one a renderer that draws the element variants of `supports`
 * draws (sparrow.views.enhancements): the first with a body whose `requires` it meets and every element of which, nested
 * ones too, it draws, a nested stack's chosen the same way; else the stack's body. Where the renderer draws the core
 * elements and not some built-in variant, each element of it is its portable expansion; `m` and `f`, where given, find
 * the keys a collection's things leave out. A copy: the view stays as it was, and so does any element it draws as before.
 */
export function resolveView(v, supports = RENDERS, m, f) {
  const c = { supports, memo: new WeakMap(), m, f, v } // memo: core's answer for each list of elements, for this view alone
  return held('view', { ...v, body: v.body ?? [] }, (l) => settle(l, c).list)
}

/**
 * A view as what to draw: its title, summary, icon, width and fill, its `state` (the one given, else what the view starts
 * with), its commands and its body as nodes, for the input a link built (`input`, {type, schema, value}) and the `item` at hand
 * where it is a view built from a node, with the enhancements of its stacks that a renderer drawing `supports` draws. A view and an input of different types, or state that doesn't resolve, is a note in place of the body.
 */
export function planView(m, f, view, input, state, item, supports = RENDERS, reads) {
  try {
    return viewPlan(m, f, view, input, state, item, supports, reads)
  } finally {
    if (reads instanceof ViewReads) readSweep(reads) // the reads this plan, or what was drawn of the one before, didn't use are dropped
  }
}

function viewPlan(m, f, view, input, state, item, supports, reads) {
  const v = resolveView(view, supports, m, f)
  const out = { title: v.title ?? f.title, summary: v.summary, icon: v.icon ?? f.icon, width: v.width, fill: !!v.fill, state: {}, actions: [], body: [] }
  const typed = viewInput(f, v, input)
  if (!typed && (input || v.input !== undefined)) {
    out.body = [note(v.input === undefined ? 'The view takes no input, and the link built one.' : 'The view takes an input, and the link built none or another.')]
    return out
  }
  const init = initialState(m, f, v, typed)
  if (init.error) return { ...out, body: [note(init.error)] }
  out.state = state ?? init.state
  const scope = { ...(typed ? { input: typed } : {}), state: out.state }
  const at = { ...scope, ...(item ? { item } : {}), ids: idsOf(view), purpose: purposeOf(v) }
  if (v.reads?.length) at.reads = new ReadScope(f, v.reads, reads instanceof ViewReads ? reads : undefined, scope)
  out.actions = commands(m, f, v.actions, at)
  out.body = plan(m, f, v.body, at)
  return out
}

function element(m, f, el, at, deferTabs) {
  const [t] = Object.keys(el)
  const x = el[t]
  switch (t) {
    case 'text': return Array.isArray(x.parts) ? { t, text: partsText(m, x.parts, at), role: x.role ?? 'body', markdown: true } : { t, text: x.text, role: x.role ?? 'body' }
    case 'notice': return { t, tone: TONES.includes(x.tone) ? x.tone : 'neutral', title: x.title, text: x.text, actions: commands(m, f, x.actions, at) }
    case 'section': {
      const header = { t, title: x.title, summary: x.summary, icon: x.icon, collapsed: !!x.collapsed, emphasis: x.emphasis }
      if (!deferTabs) return { ...header, actions: commands(m, f, x.actions, at), body: plan(m, f, x.body ?? [], at) }
      // A host reads every tab title, but only draws the bodies it has mounted. Start their reads on demand.
      let actions, body
      return {
        ...header,
        get actions() { return actions ??= commands(m, f, x.actions, at) },
        get body() { return body ??= plan(m, f, x.body ?? [], at) },
      }
    }
    case 'tabs': return { t, state: x.state && stateFor(m, at, x.state, 'text'), tabs: plan(m, f, (x.tabs ?? []).map((section) => ({ section })), at, !!at.reads) }
    case 'link': return link(m, f, x, at)
    case 'show': return show(m, f, x, at)
    case 'form': case 'action': return form(t, m, f, x, at)
    case 'collection': return collection(m, f, x, at)
    case 'record': return record(m, f, x, at)
    case 'content': return content(m, f, x, at)
    case 'metric': return metric(m, f, x, at)
    case 'embed': return embed(m, f, x, at)
    case 'stack':
      if (x.capability) {
        const args = Object.fromEntries((x.arguments ?? []).map(({ name, source }) => {
          const value = sourceAt(m, source, at)
          if (value.error) throw new Error(value.error)
          return [name, value]
        }))
        return { t, axis: 'vertical', wrap: false, density: 'regular', capability: x.capability, arguments: args, body: [] }
      }
      return { t, axis: x.axis ?? 'vertical', wrap: !!x.wrap, align: x.align, justify: x.justify, density: x.density ?? 'regular', body: plan(m, f, x.body ?? [], at) }
    case 'grid': return { t, columns: x.columns, tile: x.tile ?? 'narrow', density: x.density ?? 'regular', body: plan(m, f, x.body ?? [], at) }
    case 'card': return card(m, f, x, at)
    case 'split': return { t, panes: plan(m, f, (x.panes ?? []).map((pane) => ({ pane })), at) }
    case 'pane': return { t, title: x.title, width: x.width, body: plan(m, f, x.body ?? [], at) }
    case 'divider': return { t, label: x.label }
    case 'input': return input(m, f, x, at)
    case 'media': return media(m, f, x, at)
    case 'icon': return { t, name: x.name, tone: TONES.includes(x.tone) ? x.tone : undefined, label: x.label }
    case 'menu': return { t, label: x.label, icon: x.icon, emphasis: EMPHASES.includes(x.emphasis) ? x.emphasis : 'secondary', items: commands(m, f, x.items, at) }
  }
  return undefined // a variant of a later version
}

// The value of the view's state a tabs, a select or an entry reads and writes, of the kind `want` (text, or any); where the view doesn't declare it, or it is another type, the element doesn't resolve (write_types).
function stateFor(m, at, name, want) {
  const s = at.state?.[name]
  if (!s) throw new Error(`the state ${name} isn't declared`)
  if (want && kind(shape(m, s.schema)) !== want) throw new Error(`the state ${name} is no ${want}`)
  return { name, value: s.value }
}

// A card with neither title nor summary whose first element is a record is headed by that record (card_head): the record's node holds the card's `lead`, its icon, link and commands, to draw with its own title and badges.
function card(m, f, x, at) {
  const open = x.open && link(m, f, x.open, at)
  const actions = commands(m, f, x.actions, at)
  const body = plan(m, f, x.body ?? [], at)
  if (!x.title && !x.summary && body[0]?.t === 'record') body[0] = { ...body[0], lead: { icon: x.icon, open, actions }, sig: body[0].sig + 'lead' }
  return { t: 'card', title: x.title, summary: x.summary, icon: x.icon, emphasis: x.emphasis, open, actions, body }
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
  const r = sourceAt(m, a.from, at)
  if (r.error || r.value === undefined || (r.value !== null && typeof r.value === 'object')) return note(`the link ${out.label} to another facet has no key at hand`)
  return { ...out, input: { value: r.value } }
}

// A link: to a view of the facet, of another, or to a web address. Its `present` says where the view it opens is drawn.
function link(m, f, x, at) {
  const md = Array.isArray(x.parts) ? partsText(m, x.parts, at) : undefined // a label of parts: its Markdown, and its text alone
  const out = { t: 'link', view: x.view ?? '', label: md !== undefined ? plainText(md) : x.label ?? (x.view ? words(x.view) : 'Main view'), ...(md !== undefined ? { markdown: md } : {}), icon: x.icon, emphasis: EMPHASES.includes(x.emphasis) ? x.emphasis : 'secondary', menu: !!x.menu, present: PRESENTS.includes(x.present) ? x.present : 'page' }
  if (x.url) { // opened outside the renderer, where it reaches a web address or a mail address (link_urls)
    const r = sourceAt(m, x.url, at)
    if (r.error) return note(r.error)
    const href = typeof r.value === 'string' ? safeUrl(r.value) : undefined
    return href ? { ...out, url: href } : { t: 'text', text: out.label, role: 'body' }
  }
  if (x.facet) {
    const r = sourceAt(m, x.facet, at)
    if (r.error || typeof r.value !== 'string') return note(`the link ${out.label} names its facet with no text`)
    const to = namedFacet(m, f, r.value)
    if (!to) return { t: 'text', text: x.label ?? r.value, role: 'body' } // no way past what the caller may see (unlisted_facet)
    if (to !== f.name) return otherLink(m, f, x, at, { ...out, facet: to })
  }
  if (x.input) {
    const type = typeById(f, x.input.type)
    if (!type) return note(`the link ${out.label} names a type the facet doesn't have`)
    const r = fill(m, type, x.input.set, at)
    if (r.error) return note(r.error)
    out.input = { type: x.input.type, schema: type, value: r.input ?? (kind(shape(m, type)) === 'struct' ? {} : undefined) }
  }
  return out
}

function show(m, f, x, at) {
  if (!x.call) {
    const r = x.from ? sourceAt(m, x.from, at) : at.item
    if (!r) return note('a show without a call has no item at hand')
    if (r.error) return note(r.error)
    return { t: 'show', value: r.value, schema: r.schema, display: x.display, f, at }
  }
  const c = resolveCall(m, f, x.call, at)
  if (c.error) return note(c.error)
  if (c.me.inStream) return note(`${c.me.title} takes a stream, which a view can't show`)
  const bad = keyProblem(m, c.me, x.display)
  if (bad) return note(bad)
  const scopePath = x.call.set?.find((a) => a.from.input?.length === 0)?.to
  return { t: 'show', me: c.me, input: c.input, schema: c.me.output, display: x.display, f, at, ...(scopePath ? { scopePath } : {}) }
}

// An image, a video or a sound by its web address (media): only an https or data URL is fetched.
function media(m, f, x, at) {
  const r = sourceAt(m, x.url, at)
  if (r.error) return note(r.error)
  const url = typeof r.value === 'string' && /^(https:|data:)/i.test(r.value) ? safeUrl(r.value, true) ?? (r.value.startsWith('data:') ? r.value : undefined) : undefined
  const type = (x.media_type ?? (url && /\.(mp4|webm|ogv)(\?|#|$)/i.test(url) ? 'video/*' : url && /\.(mp3|ogg|oga|wav|m4a|flac)(\?|#|$)/i.test(url) ? 'audio/*' : /^data:([^;,]+)/i.exec(url ?? '')?.[1] ?? 'image/*')).split(';')[0].trim().toLowerCase()
  return { t: 'media', url, kind: type.startsWith('video/') ? 'video' : type.startsWith('audio/') ? 'audio' : 'image', alt: x.alt ?? '', size: x.size ?? 'medium' }
}

// One value a person sets, of the view's state (input, entry_state).
function input(m, f, x, at) {
  const s = at.state?.[x.state]
  if (!s) throw new Error(`the state ${x.state} isn't declared`)
  const k = kind(shape(m, s.schema))
  const options = x.options && collection(m, f, x.options, at)
  if (options?.t === 'note') throw new Error(options.text)
  const num = (l) => (l ? Object.values(l)[0] : undefined)
  return {
    t: 'input', f, at, name: x.state, schema: s.schema, value: s.value, label: x.label ?? (x.placeholder ? undefined : words(x.state)), help: x.help, placeholder: x.placeholder,
    control: options || x.choices ? 'choice' : x.control && fits(x.control, k) ? x.control : controlOf(m, s.schema), options, choices: choicesFor(m, s.schema, x.choices),
    min: num(x.min), max: num(x.max), step: num(x.step),
  }
}

// The values to choose among, each with its label, converted to the type the entry takes (form_choices).
function choicesFor(m, s, choices) {
  return choices?.map((c) => {
    const lit = literal(m, kind(shape(m, s)) === 'list' ? shape(m, s).items : s, c.value)
    if (!lit) throw new Error(`the choice ${JSON.stringify(c.value)} doesn't read as the entry's type`)
    return { value: lit.v, label: c.label ?? String(lit.v), icon: c.icon }
  })
}

// -- Patches (sparrow.views.state.patches).

// The lists of elements a patch reaches, which are the places of an element's `body`, `tabs` and `panes` and the commands it holds once, not those a collection draws for each of its things (template); the sections of a tabs and the panes of a split stand in them bare.
const PLACES = ['body', 'panes', 'tabs', 'items', 'actions', 'commands', 'fallback']
const BARE = { panes: 'pane', tabs: 'section' }
const HOLDS = { stack: 'body', grid: 'body', card: 'body', section: 'body', pane: 'body', tabs: 'tabs', split: 'panes' }

// Where an element with an id stands: {list, index, t, x}, searching what a patch reaches.
function locate(list, id, bare) {
  for (let index = 0; index < (list?.length ?? 0); index++) {
    const t = bare ?? Object.keys(list[index])[0]
    const x = bare ? list[index] : list[index][t]
    if (!x || typeof x !== 'object') continue
    if (x.id === id) return { list, index, t, x }
    for (const k of PLACES) {
      if (t === 'collection' && k === 'actions') continue
      const hit = Array.isArray(x[k]) && locate(x[k], id, BARE[k])
      if (hit) return hit
    }
    for (const e of t === 'stack' && Array.isArray(x.enhancements) ? x.enhancements : []) { // ids_in_branches
      const hit = Array.isArray(e?.body) && locate(e.body, id)
      if (hit) return hit
    }
  }
  return undefined
}

// An element as a list of its place holds it: a section of a tabs and a pane of a split are bare.
const asHeld = (el, bare) => (bare ? el[bare] : el)

/**
 * A view with the patches of a `patch` applied in order, each to the view the ones before left (patch_order): a copy,
 * with the `sets` they make of its state, each {name, value} with the value unset where it carries none, and how many
 * `skipped` for naming what the view doesn't have (patch_unresolved).
 */
export function patchView(view, patches) {
  const v = structuredClone(view)
  const sets = []
  let skipped = 0
  for (const p of patches) {
    const [k] = Object.keys(p)
    const x = p[k]
    let ok = false
    if (k === 'insert') {
      const owner = x.into === undefined ? { x: v, t: 'view' } : locate(v.body, x.into) ?? locate(v.actions, x.into)
      const place = owner && (owner.t === 'view' ? 'body' : HOLDS[owner.t])
      const items = place && (owner.x[place] ??= [])
      const at = items && (x.before === undefined ? items.length : items.findIndex((el) => (BARE[place] ? el : el[Object.keys(el)[0]])?.id === x.before))
      const held = items && (x.elements ?? []).map((el) => asHeld(el, BARE[place])).filter(Boolean)
      if (items && at >= 0) {
        items.splice(at, 0, ...held)
        if (owner.t === 'stack' && held.length) { // what was added is drawn (inserted_stack)
          delete owner.x.enhancements
          delete owner.x.capability
          delete owner.x.arguments
        }
        ok = true
      }
    } else if (k === 'replace') {
      const [t] = Object.keys(p.replace)
      const hit = typeof p.replace[t]?.id === 'string' && (locate(v.body, p.replace[t].id) ?? locate(v.actions, p.replace[t].id))
      const held = hit && asHeld(p.replace, bareOf(hit))
      if (held) { hit.list[hit.index] = held; ok = true }
    } else if (k === 'remove') {
      const hit = locate(v.body, x) ?? locate(v.actions, x)
      if (hit) { hit.list.splice(hit.index, 1); ok = true }
    } else if (k === 'set') {
      const d = (v.state ?? []).find((s) => s.name === x.name)
      const given = x.value
      if (d && (given === undefined || (given.type === d.type && (!d.many || Array.isArray(given.value))))) { sets.push({ name: x.name, value: given?.value }); ok = true }
    }
    if (!ok) skipped++
  }
  return { view: v, sets, skipped }
}

// A replacing element stands bare where the element it replaces is a section of a tabs or a pane of a split.
const bareOf = (hit) => (hit.t === 'section' || hit.t === 'pane' ? hit.t : undefined)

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

/**
 * Whether an optional entry of a type is left unset by leaving it empty, and needs no switch of its own (form_optional): a text, a number, a
 * choice among values or things, a key and bytes have an empty entry; a bool, a struct, a union, a list and a map have none that says absent.
 */
export const emptyIsAbsent = (m, s) => !['bool', 'unit', 'struct', 'union', 'list', 'map'].includes(kind(shape(m, s)))

// A control the view names, where the entry's type can take it.
const FITS = { toggle: 'bool', number: 'number', slider: 'number', choice: 'enum', file: 'bytes', hex: 'bytes' }
const ASK_BYTES = ['file', 'hex', 'text', 'multiline', 'markdown', 'code', 'secret'] // bytes_controls
const fits = (control, k) => (k === 'bytes' ? ASK_BYTES.includes(control) : (FITS[control] ?? 'text') === k)

const helpOf = (m, s) => s.description ?? shape(m, s).description
/** What a search box of a query says in it: the description of the field the query is, without its full stop; none where it has none (collection_query). */
const hintOf = (m, s) => helpOf(m, s)?.replace(/\.$/, '')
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

// A parameter plan pairs each input field with the matching map value
// variant. Keep it serializable so editor hosts can use the same plan.
function parameterTags(m, fields, value, seen = new Set()) {
  const record = shape(m, fields)
  if (seen.has(record)) return
  const path = new Set(seen).add(record)
  const tags = []
  for (const [name, , field] of members(m, record)) {
    const plan = parameterValue(m, field, value, path)
    if (!plan) return
    tags.push([name, plan])
  }
  return tags
}

function parameterValue(m, field, value, seen) {
  const input = shape(m, field)
  const output = shape(m, value)
  const options = kind(output) === 'union' ? members(m, output) : [[undefined, 0, output]]
  const matches = []
  for (const [tag, , schema] of options) {
    const s = shape(m, schema)
    const k = kind(input)
    if (k === 'struct' && s.additionalProperties) {
      const fields = parameterTags(m, input, s.additionalProperties, seen)
      if (fields) matches.push({ tag, fields })
    } else if (k === kind(s) && (k === 'list' || (k === 'map' && s.additionalProperties && input.additionalProperties))) {
      if (seen.has(input)) continue
      const key = k === 'list' ? 'items' : 'additionalProperties'
      const child = parameterValue(m, input[key], s[key], new Set(seen).add(input))
      if (child) matches.push({ tag, [k]: child })
    } else if (['text', 'bool', 'number', 'bytes', 'enum'].includes(k) && kind(s) !== 'enum' &&
      input.type === s.type && input.format === s.format && input.contentEncoding === s.contentEncoding) {
      matches.push({ tag })
    }
  }
  return matches.length === 1 ? matches[0] : undefined
}

// Reject unknown fields and alternatives on read so the original map
// remains editable without silently dropping data.
function convertParameter(plan, value, read) {
  const { tag, fields, list, map } = plan
  if (read && tag) {
    if (!value || !Object.hasOwn(value, tag) || Object.keys(value).length !== 1) return
    value = value[tag]
  }
  if (fields || list || map) {
    if (!value || typeof value !== 'object' || Array.isArray(value) !== !!list) return
    const children = fields && new Map(fields)
    const pairs = []
    for (const [name, v] of Object.entries(value)) {
      if (!read && v === undefined) continue
      const child = children ? children.get(name) : list ?? map
      if (!child) return
      const next = convertParameter(child, v, read)
      if (next === undefined) return
      pairs.push([name, next])
    }
    value = list ? pairs.map(([, v]) => v) : Object.fromEntries(pairs)
  }
  return !read && tag ? { [tag]: value } : value
}

export const unpack = (fields, map = {}) => convertParameter({ fields }, map, true)
export const pack = (fields, values) => convertParameter({ fields }, values, false)

// Only the form's own call is made. Select a facet or a variant within a
// fixed facet, and look up the requested group of fields in that input.
function parameters(m, me, schema, binding, base) {
  const selector = typeAt(m, me.input, binding.facet)
  const map = shape(m, schema)
  if (!selector || !map.additionalProperties) return
  const fixed = valueAt(m, me.input, base, binding.facet)
  const alternatives = []
  function add(facet, input) {
    if (fixed !== undefined && facet !== fixed) return
    const part = input && typeAt(m, input, binding.input)
    if (!part || kind(shape(m, part.schema)) !== 'struct') return
    const tags = parameterTags(m, part.schema, map.additionalProperties)
    if (tags?.length) alternatives.push({ facet, schema: part.schema, tags })
  }
  if (binding.variants) {
    const input = m.facets[binding.variants]?.methods[binding.method]?.input
    if (!input || kind(shape(m, input)) !== 'union') return
    for (const [name, , variant] of members(m, input)) add(name, variant)
  } else {
    if (kind(shape(m, selector.schema)) !== 'text') return
    for (const facet of Object.values(m.facets)) add(facet.name, facet.methods[binding.method]?.input)
  }
  if (alternatives.length) return { selector: selector.names.join('.'), fixed, alternatives, variants: !!binding.variants }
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
    const lookup = !options && !ff.options && !ff.choices && lookupOf(m, f, schema)
    const choices = ff.choices && choicesFor(m, schema, ff.choices)
    // An entry bound to the view's state starts from it and writes it, so it is of the state's type (write_types).
    const state = ff.state === undefined ? undefined : at.state?.[ff.state]
    if (ff.state !== undefined && (!state || sig(m, state.schema) !== sig(m, schema))) throw new Error(`the entry ${name || me.title} is bound to the state ${ff.state}, which the view doesn't declare as a value of its type`)
    return {
      name, path, schema, required: requiredAt(m, me.input, path),
      label: ff.label ?? (name ? title(hit.schema, hit.names.at(-1)) : (filter && typeTitle(hit.schema)) || me.title), help: ff.help ?? helpOf(m, hit.schema), placeholder: ff.placeholder,
      control: options || choices ? 'choice' : ff.control && fits(ff.control, k) ? ff.control : controlOf(m, schema), options, choices,
      ...(state ? { state: ff.state, stateValue: state.value } : {}),
      ...(lookup ? { lookup } : {}), ...(filter && requiredAt(m, me.input, path) && !['list', 'map'].includes(k) ? { head: true } : {}),
    }
  }
}

// The entries a form or a collection asks, those whose `when` is true (when_shown).
const askedFields = (m, fields, at) => fields.filter((ff) => !ff.when || condition(m, ff.when, at))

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

// The problem of the writes of an action or a form, with `at` as the values at hand when they are made (write_types).
function writeProblem(m, writes = [], at, enabled) {
  if (enabled && at.reads) return writeValues(m, at.state, writes, at, true).error
  for (const w of writes) {
    const s = at.state?.[w.state]
    if (!s) return `the write names the state ${w.state}, which the view doesn't declare`
    const r = w.from && sourceAt(m, w.from, at, true) // its type: what a write reads is read when it is made
    if (r?.error) return r.error
    const items = kind(shape(m, s.schema)) === 'list' && sig(m, shape(m, s.schema).items)
    if (r && sig(m, r.schema) !== sig(m, s.schema) && sig(m, r.schema) !== items) return `the write to ${w.state} is from a value of another type`
  }
  return undefined
}

// A form, or an action, which is a form without entries and may call nothing.
function form(t, m, f, x, at) {
  let c = {}
  if (x.call) {
    c = resolveCall(m, f, x.call, at)
    if (c.error) return note(c.error)
    const bad = keyProblem(m, c.me, x.result)
    if (bad) return note(bad)
  }
  const { me, input: base } = c
  const label = x.label ?? me?.title
  if (label === undefined) return note('an action with no call has no label')
  const enabled = !x.enabled || condition(m, x.enabled, at)
  const bad = writeProblem(m, x.write, { ...at, item: me ? { schema: me.output } : at.item }, enabled) ?? writeProblem(m, x.failure, at, enabled)
  if (bad) return note(bad)
  // The reads a success makes again (dependencies): each one the view declares.
  const stale = Array.isArray(x.refresh) ? x.refresh.find((name) => !(at.reads instanceof ReadScope && at.reads.has(name))) : undefined
  if (stale !== undefined) return note(`${label} refreshes the read ${stale}, which the view doesn't declare`)
  const undo = x.undo && resolveCall(m, f, x.undo, at)
  if (undo?.error) return note(undo.error)
  const emphasis = EMPHASES.includes(x.emphasis) ? x.emphasis : me?.effect === 'delete' ? 'danger' : 'secondary'
  // A danger command with no question of its own and nothing to undo it asks one (confirm_first, descriptions.effects).
  const on = at.item ? thingTitle(m, at.item) : undefined
  const out = {
    t, me, f, at, label, icon: x.icon ?? me?.icon, emphasis, menu: !!x.menu, enabled,
    confirm: x.confirm ?? (me && emphasis === 'danger' && !x.undo ? `${label}${on ? ': ' + on : ''}?` : undefined),
    result: x.result, then: x.then, write: x.write ?? [], undo: undo && { me: undo.me, input: undo.input }, base, entries: [],
    ...(Array.isArray(x.refresh) ? { refresh: x.refresh } : {}), failure: x.failure ?? [],
  }
  if (t === 'action') return out
  out.present = PRESENTS.includes(x.present) ? x.present : at.purpose === x ? 'inline' : 'dialog'
  out.summary = x.summary
  out.submit = x.submit ?? label
  if (me.inStream || (me.upload === undefined && reachesDynamic(m, me.input))) return note(`${me.title} can't be drawn as a form: its input reaches a stream or a dynamic value`)
  const u = shape(m, me.input)
  const set = x.call.set ?? []
  const entry = asker(m, f, me, at)
  const fieldsOf = (fields) => {
    const asked = askedFields(m, fields, at)
    const entries = asked.map((ff) => {
      const e = entry(ff.path ?? [], ff)
      if (e && ff.parameters) e.parameters = parameters(m, me, e.schema, ff.parameters, base)
      return e
    })
    const gone = entries.findIndex((e) => !e || e.options?.t === 'note')
    if (gone >= 0) throw new Error(entries[gone]?.options?.text ?? `the form's field [${asked[gone].path ?? []}] leads nowhere`)
    return entries
  }
  if (x.steps?.length) {
    out.steps = x.steps.map((s) => ({ title: s.title, summary: s.summary, entries: fieldsOf(s.fields) }))
    out.steps.forEach((s, i) => s.entries.forEach((e) => { e.step = i }))
    out.entries = out.steps.flatMap((s) => s.entries)
  } else if (x.fields) {
    out.entries = fieldsOf(x.fields)
  } else if (kind(u) === 'struct') {
    const taken = set.some((a) => !a.to.length) ? null : new Set(set.map((a) => a.to[0]))
    out.entries = taken ? members(m, u).filter((y) => !taken.has(y[1])).map((y) => entry([y[1]])) : []
  } else if (kind(u) !== 'unit' && !set.some((a) => !a.to.length)) {
    out.entries = [entry([])]
  }
  out.whole = out.entries.some((e) => !e.path.length)
  // Keep the heading if it adds information beyond the prompt or submit button.
  const single = out.entries.length === 1 ? out.entries[0] : undefined
  if (out.present === 'inline' && !out.steps && single?.required && single.control === 'multiline') {
    if (emphasis !== 'danger' && !out.summary && single.placeholder && (label === single.placeholder || label === out.submit)) out.prompt = true
    if (me.effect === 'create' && !x.load && !x.initial && single.state === undefined) out.clearOnCreate = true
  }
  if (x.load) {
    const l = resolveCall(m, f, x.load, at)
    if (l.error) return note(l.error)
    out.load = { me: l.me, input: l.input }
  }
  if (x.initial) {
    const r = fill(m, me.input, x.initial, { ...at, item: out.load ? { schema: out.load.me.output } : at.item })
    if (r.error) return note(r.error)
    out.initial = x.initial
    // Keep only explicit assignments outside every declared field (even
    // when its condition hides it) and every binding of the call.
    const fields = x.steps?.length ? x.steps.flatMap((s) => s.fields) : x.fields ?? out.entries
    const taken = [...set.map((a) => a.to), ...fields.map((e) => e.path ?? [])]
    out.kept = x.initial.map((a) => a.to).filter((path) => !taken.some((p) => overlaps(path, p)))
    if (!out.load) return beginForm(m, out, at.item)
  }
  return out
}

// Two paths overlap where one names part or all of the other.
const overlaps = (a, b) => a.slice(0, b.length).every((tag, i) => tag === b[i])

/**
 * The form for this edit. Its start holds the entries and its base keeps
 * unasked assignments from that same read (form_kept, form_load_start).
 * A second opening of the same command has a separate snapshot.
 */
export function beginForm(m, node, item) {
  const r = node.initial ? waiting(() => fill(m, node.me.input, node.initial, { ...node.at, item }), () => ({})) : {}
  let base = node.base
  for (const path of node.kept ?? []) {
    const v = valueAt(m, node.me.input, r.input, path)
    if (v !== undefined) base = setAt(m, node.me.input, base, path, v)
  }
  const start = {}
  for (const e of node.entries) {
    let v = e.stateValue ?? (r.input === undefined ? undefined : valueAt(m, node.me.input, r.input, e.path))
    if (v === undefined && node.load && !node.initial && item) v = sameNamed(m, node.me.input, e.path, item) // an edit form starts from what it loaded
    if (v !== undefined) start[e.name] = v
  }
  return { ...node, load: undefined, base, start }
}

// A list of options is ordered by the collection, independently of its
// visible filter. Keep saved keys outside this page until explicitly
// unchecked (sparrow.views.rendering.forms.form_selection).
export function optionRows(entries, selected) {
  const rows = new Map()
  for (const e of entries) if (e.key !== undefined) rows.set(e.key, e)
  for (const key of selected) if (!rows.has(key)) {
    const value = JSON.parse(key)
    rows.set(key, { key, title: typeof value === 'string' ? value : key, missing: true })
  }
  return [...rows.values()]
}

export function optionValues(rows, selected) {
  return rows.filter(e => selected.has(e.key)).map(e => JSON.parse(e.key))
}

/** The entries alone, by name. Use beginForm to keep the submission values too. */
export const startValues = (m, node, item) => beginForm(m, node, item).start

// The part of `item` that has the field names of a path of the type `s`, where its type is the one the path reaches (form_load_start).
function sameNamed(m, s, path, item) {
  const want = typeAt(m, s, path)
  if (!want) return undefined
  let [u, v] = [item.schema, item.value]
  for (const name of want.names) {
    const hit = members(m, u).find((x) => x[0] === name)
    if (!hit || v === null || typeof v !== 'object') return undefined
    ;[u, v] = [hit[2], v[name]]
  }
  return v === undefined || v === null || sig(m, u) !== sig(m, want.schema) ? undefined : v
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

/** The record beside a live log can change as the work progresses. Do
 * not rerun an operation, a list, a download or the log itself. */
export const progressRead = (n) => ['show', 'record', 'metric'].includes(n.t) && !!n.me?.idempotent && n.me.effect === 'read' && !n.me.outStream && !n.me.download

/** Group progress reports that come together. A disposed reader has no
 * pending reads and a final report need not wait for the next update. */
export function progressUpdates(refresh) {
  let timer
  const stop = () => { clearTimeout(timer); timer = undefined }
  const finish = () => { stop(); refresh() }
  return { report: () => { timer ??= setTimeout(finish, 500) }, finish, stop }
}

/** The view a form's `then` opens with the result at hand: a link node, or a note. */
export function thenLink(m, node, result) {
  return waiting(() => link(m, node.f, node.then, { ...node.at, item: { schema: node.me.output, value: result } }), waitNode)
}

// -- Collections (sparrow.views.rendering.collections).

// Where the parts of a thing's entry are, by the item given or the roles of its fields (thing_entry).
function itemPaths(m, thing, item = {}, explicit = false) {
  const roles = rolesOf(m, thing)
  const first = (r) => roles[r]?.[0]
  const keys = { title: item.title ?? first('title'), id: first('id'), parent: first('parent'), body: first('body') }
  if (explicit) return { ...keys, subtitle: item.subtitle, summary: item.summary, status: item.status,
    person: item.person, image: item.image, time: item.time, badges: item.badges ?? [] }
  return {
    ...keys, subtitle: item.subtitle ?? first('subtitle'), summary: item.summary ?? first('summary'),
    status: item.status ?? first('status'), person: item.person ?? first('person'), image: item.image ?? first('image'),
    time: item.time ?? first('updated') ?? first('created') ?? first('time'), badges: item.badges ?? roles.tag ?? [],
  }
}

const fieldTitle = (m, thing, path) => { const t = typeAt(m, thing, path); return title(t.schema, t.names.at(-1) ?? '') }

// The parts of a thing that an entry or a heading draws.
function parts(m, thing, p, value, omitZeroCounts = false) {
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
    if (Array.isArray(x.value)) return x.value.map((v) => badge(m, shape(m, x.schema).items, v))
    const b = badge(m, x.schema, x.value)
    if (kind(shape(m, x.schema)) !== 'number') return [b]
    const count = unitOf(m, x.schema)?.startsWith('{')
    if (omitZeroCounts && count && Number(x.value) === 0) return []
    const number = count ? x.value : b.text
    return [{ ...b, text: `${fieldTitle(m, thing, path)} ${number}` }] // thing_entry
  })
  const own = kind(shape(m, thing)) === 'struct' ? {} : { title: format(m, thing, value) }
  const [title, subtitle, summary] = [p.title, p.subtitle, p.summary].map(text)
  return compact({ title, subtitle, summary: summary === subtitle || summary === title ? undefined : summary, person: text(p.person), ...own, // a part isn't drawn twice where a role fills it from the field `item` gave another
    status: status && badge(m, status.schema, status.value), time: time && String(time.value), image: image && imageOf(m, image.schema, image.value), badges: badges.length ? badges : undefined })
}

// A follow can only resume the collection's own read, at a field nothing
// else writes. Bad or newer hints leave the ordinary collection intact.
function followOf(m, x, { me, schema }, thing, key) {
  const h = x.follow
  if (!h || x.layout !== 'log' || !me?.outStream || me.effect !== 'read' || me.upload !== undefined || me.download ||
      x.query || x.filters?.length || x.page || x.remove || !Array.isArray(h.after) || h.after.length !== 1) return
  const input = shape(m, me.input)
  const field = typeAt(m, input, h.after)
  const uint = (u) => u.type === 'integer' && u.minimum === 0
  if (kind(input) !== 'struct' || !field || input.required?.includes(field.names[0]) || !uint(shape(m, field.schema)) ||
      !key || !uint(shape(m, typeAt(m, thing, key)?.schema)) || x.call.set?.some((a) => !a.to?.length || a.to[0] === h.after[0])) return
  for (const p of ['done', 'total', 'note']) {
    if (h[p] === undefined) continue
    if (!Array.isArray(h[p]) || kind(shape(m, typeAt(m, schema, h[p])?.schema)) !== (p === 'note' ? 'text' : 'number')) return
  }
  return h
}

function collection(m, f, x, at) {
  const s = source(m, f, x, at, 'a collection')
  if (s.error) return note(s.error)
  if (x.follow && s.me && s.me.effect !== 'read') return note("a log to follow must name a read")
  const path = x.path ?? []
  const part = typeAt(m, s.schema, path)
  if (!part) return note(`the collection's path [${path}] leads nowhere`)
  const thing = thingType(m, s.schema, path)
  const tu = shape(m, thing)
  const item = itemPaths(m, thing, x.item, !!x.item && !!x.select && x.density === 'compact')
  let key = x.key ?? item.id
  // Older descriptions spelled a stream key from the event, including path.
  if (x.key && s.me?.outStream && path.length && !typeAt(m, thing, key) && path.every((t, i) => key[i] === t)) key = key.slice(path.length)
  const ask = s.me && asker(m, f, s.me, at, true)
  const asked = askedFields(m, x.filters ?? [], at)
  const filters = asked.map((ff) => ask?.(ff.path ?? [], ff))
  const gone = filters.findIndex((e) => !e || e.options?.t === 'note')
  if (gone >= 0) return note(filters[gone]?.options?.text ?? `the collection's filter [${asked[gone].path ?? []}] leads nowhere from the input of its call`)
  const wrong = badPath(m, thing, [...itemList(x.item), ...(x.columns ?? []), ...(x.sort ?? []).map((o) => o.path), key, x.parent, x.group].filter((p) => p !== undefined), 'path')
  if (wrong) return note(wrong)
  if (x.remove) {
    const r = typeAt(m, s.schema, x.remove)
    const k = key && typeAt(m, thing, key)
    if (!r || !k || sig(m, r.schema) !== sig(m, k.schema)) return note('the collection\'s remove leads nowhere, or reaches a value of another type than its key')
  }
  if (x.query && !(s.me && typeAt(m, s.me.input, x.query))) return note(`the collection's query [${x.query}] leads nowhere from the input of its call`)
  if (x.page && !(s.me && typeAt(m, s.me.input, x.page.token) && typeAt(m, s.schema, x.page.next))) return note("the collection's page leads nowhere")
  // What a person chooses is the key of a thing, in the state the collection names (write_types).
  let select
  if (x.select) {
    const st = at.state?.[x.select.state]
    const k = key && typeAt(m, thing, key)
    const want = k && (x.select.many ? { type: 'array', items: k.schema } : k.schema)
    if (!st || !want || sig(m, st.schema) !== sig(m, want)) return note(`the collection's select names the state ${x.select.state}, which the view doesn't declare as a ${x.select.many ? 'list of ' : ''}key of its things`)
    select = { state: x.select.state, many: !!x.select.many, value: st.value }
  }
  const auto = kind(tu) === 'struct' ? members(m, tu).filter(([, , c]) => !['id', 'body', 'summary', 'media_type', 'parent', 'image'].includes(roleOf(m, c))).map((y) => [y[1]]) : []
  const layout = LAYOUTS.includes(x.layout) ? x.layout : 'list'
  const group = x.group ?? (layout === 'board' ? rolesOf(m, thing).status?.[0] : undefined)
  const gs = group && typeAt(m, thing, group).schema
  const subject = s.me?.title?.replace(/^(list|watch|search)(?: +|$)/i, '') || f.title
  const hint = x.query && s.me ? hintOf(m, typeAt(m, s.me.input, x.query).schema) : undefined
  const add = x.add && element(m, f, { form: x.add }, at)
  return {
    t: 'collection', f, at, ...s, stream: !!s.me?.outStream, path, thing, item, key, remove: x.remove, follow: followOf(m, x, s, thing, key),
    scopePath: x.call?.set?.find((a) => a.from.input?.length === 0)?.to,
    columns: columns(m, tu, x.columns ?? (auto.length ? auto : undefined)), layout, parent: x.parent ?? item.parent, group,
    lanes: gs && kind(shape(m, gs)) === 'enum' ? shape(m, gs).enum.map((v) => ({ value: v, ...badge(m, gs, v) })) : undefined,
    open: x.open, actions: x.actions ?? [], each: x.each, density: x.density ?? 'regular', select, search: !!x.search && !x.query, empty: x.empty,
    sorts: (x.sort ?? []).map((o) => ({ path: o.path, descending: !!o.descending, label: o.label ?? title(typeAt(m, thing, o.path).schema, typeAt(m, thing, o.path).names.at(-1) ?? '') })),
    commands: commands(m, f, x.commands, at), bulk: x.bulk ?? [], groupActions: x.group_actions ?? [],
    add: add?.t === 'form' ? { ...add, emphasis: x.add.emphasis ? add.emphasis : 'primary' } : add,
    query: x.query, hint: hint || (subject && (x.query || x.search) ? 'Filter ' + subject.toLowerCase() : undefined), filters, page: x.page,
  }
}

const LAYOUTS = ['list', 'table', 'grid', 'tree', 'timeline', 'board', 'log']

/** The type of the things a collection draws of a value of type `schema`: the items of the list its `path` reaches, or what it reaches; none where it leads nowhere. */
export function thingType(m, schema, path = []) {
  const part = typeAt(m, schema, path)
  if (!part) return undefined
  const u = shape(m, part.schema)
  return kind(u) === 'list' ? u.items : part.schema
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
  const timeline = node.layout === 'timeline'
  const e = parts(m, node.thing, node.item, value, timeline || node.density === 'compact')
  if (timeline && node.item.title && !node.each && !node.select) {
    const path = node.item.title
    const v = read(path)
    if (typeof v === 'string' && roleOf(m, typeAt(m, node.thing, path)?.schema) === 'body') {
      const { type, beside, bytes } = mediaOf(m, node.thing, path)
      e.body = bodyOf(type ?? read(beside) ?? 'text/plain', v, bytes)
    }
  }
  const at = { ...node.at, item: thing }
  return {
    ...e, title: e.title ?? (id === undefined ? `#${index + 1}` : String(id)), thing, id, key: id === undefined ? undefined : JSON.stringify(id),
    ...(parent === undefined ? {} : { parent: JSON.stringify(parent) }),
    ...(group === undefined ? {} : { group: { value: group, ...badge(m, typeAt(m, node.thing, node.group).schema, group) } }),
    ...(node.layout === 'table' ? { cells: node.columns.map((c) => draw(m, node.f, c.schema, valueAt(m, node.thing, value, c.path))) } : {}),
    open: node.open && waiting(() => link(m, node.f, node.open, at), waitNode), actions: commands(m, node.f, node.actions, at),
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
    if (node.follow) {
      if (Number.isSafeInteger(e.id) && e.id > (out.at(-1)?.id ?? 0)) out.push(e)
      continue
    }
    const at = e.key === undefined ? -1 : out.findIndex((o) => o.key === e.key)
    if (at < 0) out.push(e)
    else out[at] = e
  }
  return node.follow ? out.slice(-500) : out
}

/** A progress report from a log stream, independent of its log entries. */
export function progressOf(m, node, x) {
  const read = (p) => p && valueAt(m, node.schema, x, p)
  const { done, total, note } = node.follow ?? {}
  const a = read(done), b = read(total), text = read(note)
  if (Number.isFinite(a) || Number.isFinite(b) || typeof text === 'string') {
    return compact({ done: Number.isFinite(a) ? a : undefined, total: Number.isFinite(b) ? b : undefined, note: typeof text === 'string' ? text : undefined })
  }
}

/** The entries of a result: the things of a collection from its call, or from its item at hand. */
export const entriesOf = (m, node, value = node.value) => keep(m, node, [], value)

/** The input of a collection's call for what a person asked: the text of its search box, the values of its filters by entry name and the token of the page to get. */
export function inputOf(m, node, { query, token, filters = {}, after } = {}) {
  let input = node.input
  for (const e of node.filters) if (filters[e.name] !== undefined) input = setAt(m, node.me.input, input, e.path, filters[e.name])
  if (query && node.query) input = setAt(m, node.me.input, input, node.query, query)
  if (token !== undefined && node.page) input = setAt(m, node.me.input, input, node.page.token, token)
  if (node.follow && Number.isSafeInteger(after) && after > 0) input = setAt(m, node.me.input, input, node.follow.after, after)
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

/** The elements a collection with `each` draws for an entry, in place of the entry, the thing the item at hand. */
export const eachOf = (m, node, entry) => plan(m, node.f, node.each ?? [], { ...node.at, item: entry.thing })

/** The entries whose titles hold the text, without case (collection_search). */
export const searchEntries = (entries, text) => {
  const t = text.trim().toLowerCase()
  return t ? entries.filter((e) => (e.title ?? '').toLowerCase().includes(t)) : entries
}

// The value of a thing at a path as a sort compares it: a number, the text, or an enum's place; none where it is absent.
function sortKey(m, node, e, path) {
  const hit = typeAt(m, node.thing, path)
  const v = hit && valueAt(m, node.thing, e.thing.value, path)
  if (v === undefined || v === null) return undefined
  const u = shape(m, hit.schema)
  return kind(u) === 'enum' ? u.enum.indexOf(v) : typeof v === 'boolean' ? +v : v
}

/**
 * The entries in the order of one of a collection's `sorts` (by its index; the order they came in without one), the greatest first
 * where it is descending, those with no value last, and turned about where `turned` (collection_sort).
 */
export function sortEntries(m, node, entries, sort, turned = false) {
  const o = node.sorts[sort]
  if (!o) return entries
  const keyed = entries.map((e, i) => ({ e, i, k: sortKey(m, node, e, o.path) }))
  const cmp = (a, b) => (typeof a === 'string' && typeof b === 'string' ? byPoints(a, b) : a - b)
  const way = o.descending !== turned ? -1 : 1
  return keyed.sort((a, b) => (a.k === undefined) - (b.k === undefined) || (a.k === undefined ? 0 : way * cmp(a.k, b.k)) || a.i - b.i).map((x) => x.e)
}

/** The way a collection's sort runs, by its index and whether it is turned about: `descending` or `ascending`. */
export const sortWay = (node, sort, turned = false) => (node.sorts[sort]?.descending !== turned ? 'descending' : 'ascending')

/** Entries under a heading for each value of the collection's `group`, in the order the values first come, an enum's in the order of its values (collection_groups): [{value, text, tone, entries}]. */
export const groupEntries = (node, entries) => lanes(node, entries).filter((l) => l.entries.length)

/** The commands of one group of a collection, the group's value the item at hand. */
export function groupCommands(m, node, value) {
  const hit = typeAt(m, node.thing, node.group)
  return commands(m, node.f, node.groupActions, { ...node.at, item: { schema: hit.schema, value } })
}

/** The bulk commands for the entries a person chose (collection_bulk): each a node planned for the first thing, its `each` the nodes for every one in the order the entries stand, which one press makes the calls of. */
export function bulkOf(m, node, chosen) {
  const per = chosen.map((e) => commands(m, node.f, node.bulk, { ...node.at, item: e.thing }))
  return per.length ? per[0].map((n) => ({ ...n, each: per.map((p) => p.find((q) => q.slot === n.slot)).filter(Boolean) })) : []
}

/** The state a choice in a collection with `select` writes (writes): the key of the entry chosen, or with `many` the keys of those chosen in the order the entries stand; unset for none. */
export function choose(node, entries, chosen) {
  const keys = new Set(chosen.map((e) => e.key))
  const ids = entries.filter((e) => keys.has(e.key)).map((e) => e.id)
  return node.select.many ? ids : ids[0]
}

/** Whether an entry is chosen, by the value its collection's state holds (choice_follows_state). */
export function isChosen(node, entry, value = node.select?.value) {
  if (!node.select || entry.id === undefined || value === undefined) return false
  return node.select.many ? value.includes(entry.id) : value === entry.id
}

// -- Records (sparrow.views.rendering.records).

function record(m, f, x, at) {
  const s = source(m, f, x, at, 'a record')
  if (s.error) return note(s.error)
  const path = x.path ?? []
  const part = typeAt(m, s.schema, path)
  if (!part) return note(`the record's path [${path}] leads nowhere`)
  const wrong = badPath(m, part.schema, [...(x.groups ?? []).flatMap((g) => g.fields), ...itemList(x.item)], 'path')
  if (wrong) return note(wrong)
  const item = itemPaths(m, part.schema, x.item, !!x.item && x.groups?.length === 0)
  return { t: 'record', f, at, ...s, path, thing: part.schema, item, groups: x.groups, actions: x.actions ?? [] }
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
  const at = { ...node.at, item: { schema: node.thing, value: thing } }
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
 * thing is absent. `tiles` are the numbers it has no role for, to draw large.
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
  // The fields of a record without groups that are numbers or durations, with no role, are drawn large (record_card).
  const tile = (p) => { const h = !node.groups && typeAt(m, node.thing, p); return h && !roleOf(m, h.schema) && kind(shape(m, h.schema)) === 'number' && valueAt(m, node.thing, thing, p) !== undefined }
  const tiles = rest.filter(tile).map((p) => { const h = typeAt(m, node.thing, p); const v = valueAt(m, node.thing, thing, p); return compact({ path: p, label: title(h.schema, h.names.at(-1)), text: format(m, h.schema, v), tone: toneOf(m, h.schema, v) }) })
  const gs = node.groups ?? [{ fields: rest.filter((p) => !tile(p)) }]
  const out = kind(u) === 'struct' ? gs.map((g) => ({ title: g.title, fields: g.fields.map((p) => fieldOf(m, node, thing, p)).filter(Boolean) })) : [{ fields: [{ label: '', kind: 'value', schema: node.thing, value: thing, path: [], tree: draw(m, node.f, node.thing, thing), text: format(m, node.thing, thing) }] }]
  const at = { ...node.at, item: { schema: node.thing, value: thing } }
  return { thing: at.item, heading, lead: node.lead, tiles, groups: out, actions: commands(m, node.f, node.actions, at) }
}

// -- Content and metrics.

function content(m, f, x, at) {
  const s = source(m, f, x, at, 'a content')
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
  return { ...bodyOf(type, v, node.bytes), actions: commands(m, node.f, node.actions, { ...node.at, item: { schema: node.schema, value } }) }
}

function metric(m, f, x, at) {
  const s = source(m, f, x, at, 'a metric')
  if (s.error) return note(s.error)
  const path = x.path ?? []
  const part = typeAt(m, s.schema, path)
  if (!part) return note(`the metric's path [${path}] leads nowhere`)
  if (x.of && kind(shape(m, typeAt(m, s.schema, x.of)?.schema ?? {})) !== 'number') return note('the metric\'s `of` is no number')
  return { t: 'metric', f, at, ...s, path, shown: part.schema, label: x.label ?? (part.names.length ? title(part.schema, part.names.at(-1)) : (s.me?.title ?? (x.from?.read && !x.from.read.path?.length ? words(x.from.read.name) : ''))), of: x.of }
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

/** The text alone of a line of Markdown, as a heading or a label shows it. */
export function plainText(md) {
  return plain(inline(md))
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

/** What the values entered in a form break, one {at, msg} each; of the entries of one step where it is given. */
export function checkForm(m, node, entered, step) {
  return node.entries.filter((e) => step === undefined || e.step === step).flatMap((e) => {
    const issues = check(m, e.schema, entered[e.name], [e.label], e.required)
    const p = e.parameters
    const match = p?.alternatives.find((a) => a.facet === (p.fixed ?? entered[p.selector]))
    const values = match && unpack(match.tags, entered[e.name])
    return values ? issues.concat(check(m, match.schema, values, [e.label])) : issues
  })
}

/** An edited map in its wire form. Check before a repeated key can overwrite a value. */
export function mapValue(entries, pairs) {
  const keys = new Map()
  for (const [i, [key, value]] of entries.entries()) {
    if (key === undefined || value === undefined) throw new Error(`Map entry ${i + 1} needs a ${key === undefined ? 'key' : 'value'}.`)
    const k = JSON.stringify(key)
    if (keys.has(k)) throw new Error(`Map entries ${keys.get(k)} and ${i + 1} need different keys.`)
    keys.set(k, i + 1)
  }
  return pairs ? entries : Object.fromEntries(entries)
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
  // A single struct with its own presentation does not need a second,
  // automatic dump of all its fields (views.rendering.elements.display_options).
  const paths = display.fields ?? (struct && !list && display.each?.length ? [] : undefined)
  // A template draws its `each` alone for each item (Display.template).
  const own = !display.template
  const blocks = (list ? (value ?? []) : value === undefined ? [] : [value]).map((x) => ({
    ...(!own ? {} : cols ? { cells: cells(m, f, shape(m, item), cols, x) } : { tree: paths ? fields(m, f, item, x, paths) : draw(m, f, item, x) }),
    each: display.each ? plan(m, f, display.each, { ...at, item: { schema: item, value: x } }) : [],
  }))
  return { head: own ? cols?.map((c) => c.title) : undefined, blocks, list }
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
export async function follow(box, items, display, decide, make, draw, none, retire) {
  const entries = new Map()
  const clear = () => {
    retire?.(box)
    box.replaceChildren()
    entries.clear()
  }
  if (!display?.key) onReopen(items, clear) // a stream that opens again says what there is anew
  const empty = display?.key && none?.()
  for await (const x of items) {
    const k = display?.key ? decide(x) : {}
    if (k?.remove !== undefined) {
      const old = entries.get(k.remove)
      if (old) { retire?.(old); old.remove() }
      entries.delete(k.remove)
    } else if (k) {
      if (display?.latest) clear()
      const into = k.key === undefined ? box : make()
      const old = entries.get(k.key)
      if (old) retire?.(old)
      draw(into, x, k.key)
      if (k.key !== undefined) {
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

/** A refused read or a thing that has gone retires the values and commands
 * it supplied. A passing network failure leaves them in place. */
export function lostAccess(p) {
  return ['unauthenticated', 'permission_denied', 'not_found'].includes(p?.code) || [401, 403, 404].includes(p?.status)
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

/** The method that gives the hub's navigation (sparrow.views.navigation): the views facet's `navigation`; none where the hub has none. */
export const navigationRoute = (m) => Object.values(m.facets['sparrow.views']?.methods ?? {}).find((x) => x.name === 'navigation' || x.name.endsWith('.navigation'))

/** The body of an `open` call for a view; its input goes to a facet's own views alone. */
export function openBody(route, view, input) {
  const body = { facet: route.facet, view }
  if (route.own && input) body.input = { type: input.type, value: input.value }
  return body
}
