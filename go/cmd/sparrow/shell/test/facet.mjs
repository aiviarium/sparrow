// The OpenAPI document the hub would serve for a facet of the test vectors,
// which give a facet in the encoding of the Sparrow schema: the same ids,
// tags and JSON Schema as the bridge writes (sparrow.bridges.http.openapi),
// and what it writes of meaning: the roles of fields (by their annotation or
// their name), the effects of methods and the names of the facet's views. The
// tables of names are the vectors' (`role_table` and `effect_table`).
import { readFileSync } from 'node:fs'
import { roleOf, words } from '../view.js'

const entries = (type) => JSON.parse(readFileSync(new URL('../../../../../test-vectors/views.json', import.meta.url), 'utf8')).vectors.find((v) => v.type === type).entries
const key = (name) => words(name).toLowerCase()
const ROLES = Object.fromEntries(entries('role_table').filter((e) => e.fields.length === 1 && !e.fields[0].annotation && e.roles[0]).map((e) => [key(e.fields[0].name), e.roles[0]]))
const EFFECTS = Object.fromEntries(entries('effect_table').filter((e) => e.annotation_cbor === null && e.effect !== 'run').map((e) => [key(e.name).split(' ')[0], e.effect]))
const EFFECT_NAMES = ['read', 'create', 'update', 'delete', 'run']

// The effect of a method: its sparrow.effect where that is one of the five, else by the first word of its name.
const effect = (name, annotations = {}) => (EFFECT_NAMES.includes(annotations['sparrow.effect']) ? annotations['sparrow.effect'] : EFFECTS[key(name).split(' ')[0]] ?? 'run')

// The role of each live field of a struct, in tag order (sparrow.views.descriptions.roles.role): its sparrow.role where its type can play it,
// else the role its name gives where no other field has that role already; none where the type can't play it.
function rolesIn(schemas, fields) {
  const plays = (f, role) => roleOf({ schemas }, { ...f.schema, 'x-sparrow-role': role }) === role
  const roles = fields.map((f) => (f.role && plays(f, f.role) ? f.role : undefined))
  fields.forEach((f, i) => {
    const role = ROLES[key(f.name)]
    if (roles[i] || !role || roles.includes(role) || !plays(f, role)) return
    roles[i] = role
  })
  return roles
}

const builtin = [
  { type: 'null' }, { type: 'boolean' }, { type: 'integer' }, { type: 'integer', minimum: 0 }, { type: 'number' }, { type: 'number' },
  { type: 'string' }, { type: 'string', contentEncoding: 'base64' }, { type: 'string', format: 'date-time' }, { type: 'string', format: 'uuid' },
  { type: 'object', required: ['type', 'value'], additionalProperties: false, properties: { type: { type: 'integer', minimum: 0 }, value: {} } },
  { type: 'string' },
]
const OPTIONAL = 1
const REMOVED = 4

/** The document for a facet of the vectors; `thingViews` are the names of the views the hub derives for its things (the vector's `thing_views`). */
export function openapi(facet, thingViews = []) {
  const [, name, version, types, services, sigils, , , annotations = {}] = facet
  const named = new Map(types.map((t) => [t[1], t]))
  const sigil = new Map(sigils.map((s) => [s[0], s[1]]))
  const ref = (id) => ({ $ref: `#/components/schemas/${name}.${named.get(id)[2]}` })
  const schema = (r) => {
    if (typeof r === 'number') return r < 64 ? { ...builtin[r] } : ref(r)
    const [k, a, b] = r
    if (k === 0) return { type: 'array', items: schema(a) }
    if (k === 1) return { type: 'object', additionalProperties: schema(b) }
    if (k === 2) return { anyOf: [schema(a), { type: 'null' }] }
    return k === 3 ? schema(a) : k === 4 ? {} : null
  }
  const schemas = {}
  for (const [kind, id, tname, a] of types) {
    const live = kind === 0 || kind === 2 ? a.filter((f) => !(f[3] & REMOVED)) : []
    const tags = Object.fromEntries(live.map((f) => [f[1], f[0]]))
    const member = (f) => (kind === 2 && f[4]?.['sparrow.ref'] ? { ...schema(f[2]), 'x-sparrow-ref': f[4]['sparrow.ref'] } : schema(f[2]))
    schemas[`${name}.${tname}`] = {
      0: () => ({ type: 'object', additionalProperties: false, properties: Object.fromEntries(live.map((f) => [f[1], member(f)])), required: live.filter((f) => !(f[3] & OPTIONAL) && !(Array.isArray(f[2]) && f[2][0] <= 1)).map((f) => f[1]), 'x-sparrow-tags': tags }),
      1: () => ({ type: 'string', enum: a.map((v) => sigil.get(v).replace(`${tname}.`, '')) }),
      2: () => ({ oneOf: live.map((f) => ({ type: 'object', additionalProperties: false, properties: { [f[1]]: member(f) }, required: [f[1]] })), 'x-sparrow-tags': tags }),
      3: () => schema(a),
    }[kind]()
    schemas[`${name}.${tname}`]['x-sparrow-type'] = id
    const ref = kind === 3 && types.find((t) => t[1] === id)[4]?.['sparrow.ref']
    if (ref) schemas[`${name}.${tname}`]['x-sparrow-ref'] = ref
  }
  for (const [kind, , tname, a] of types) {
    if (kind !== 0) continue
    const live = a.filter((f) => !(f[3] & REMOVED))
    const props = schemas[`${name}.${tname}`].properties
    const roles = rolesIn(schemas, live.map((f) => ({ name: f[1], schema: props[f[1]], role: f[4]?.['sparrow.role'] })))
    live.forEach((f, i) => roles[i] && (props[f[1]] = { ...props[f[1]], 'x-sparrow-role': roles[i] }))
    live.forEach((f) => f[4]?.['sparrow.ref'] && (props[f[1]] = { ...props[f[1]], 'x-sparrow-ref': f[4]['sparrow.ref'] }))
  }
  const paths = {}
  // A method's default route names it alone, or with its service where another service has a method of its name.
  const bare = services.flatMap((sv) => sv[2].map((x) => x[1]))
  for (const [, service, methods] of services) {
    for (const [id, mname, input, output, , flags, mann] of methods) {
      // A byte method (sparrow.bridges.http.openapi.openapi_bytes): an upload's byte stream, the input or its one field, and a download's.
      const bytes = (r) => Array.isArray(r) && r[0] === 4
      const field = typeof input === 'number' && named.get(input)?.[0] === 0 && named.get(input)[3].find((f) => bytes(f[2]) && !(f[3] & REMOVED))
      const upload = bytes(input) ? '' : field ? field[1] : undefined
      const outField = typeof output === 'number' && named.get(output)?.[0] === 0 && named.get(output)[3].find((f) => bytes(f[2]) && !(f[3] & REMOVED))
      const download = bytes(output) ? '' : outField ? outField[1] : undefined
      const media = { [mann?.['sparrow.media_type'] ?? 'application/octet-stream']: {} }
      const body = upload !== undefined ? { 'application/octet-stream': {} } : Array.isArray(input) && input[0] === 3
        ? { 'application/json': { schema: { type: 'array', items: schema(input[1]) } }, 'application/x-ndjson': { schema: schema(input[1]) } }
        : { 'application/json': { schema: schema(input) } }
      const out = schema(output)
      const streamed = Array.isArray(output) && output[0] === 3
      const call = `${bare.filter((n) => n === mname).length > 1 ? service + '.' : ''}${mname}`
      paths[`/sparrow/call/${name}/${call}`] = { post: {
        operationId: `${name}/${call}`, tags: [name], summary: words(mname), 'x-sparrow-method': id, 'x-sparrow-service': service, 'x-sparrow-idempotent': flags & 1 ? true : undefined, 'x-sparrow-effect': effect(mname, mann),
        ...(upload === undefined ? {} : { 'x-sparrow-upload': upload, ...(field ? { 'x-sparrow-input': schema(input) } : {}) }),
        ...(download === undefined ? {} : { 'x-sparrow-download': download, ...(outField ? { 'x-sparrow-output': schema(output) } : {}) }),
        requestBody: { required: true, content: body },
        responses: { 200: { content: output === 0 ? undefined : download !== undefined ? media : streamed ? { 'application/x-ndjson': { schema: out } } : { 'application/json': { schema: out } } } },
      } }
    }
  }
  // The views it names: those it authors and those the hub derives for its things.
  const views = [...new Set([...Object.keys(annotations['sparrow.views'] ?? {}), ...thingViews])].sort()
  return { openapi: '3.1.0', tags: [{ name, 'x-sparrow-version': version, 'x-sparrow-title': name, 'x-sparrow-views': views.length ? views : undefined }], paths, components: { schemas } }
}
