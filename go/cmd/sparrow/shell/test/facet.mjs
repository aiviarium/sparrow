// The OpenAPI document the hub would serve for a facet of the test vectors,
// which give a facet in the encoding of the Sparrow schema: the same ids,
// tags and JSON Schema as the bridge writes (sparrow.bridges.http.openapi).
import { words } from '../view.js'

const builtin = [
  { type: 'null' }, { type: 'boolean' }, { type: 'integer' }, { type: 'integer', minimum: 0 }, { type: 'number' }, { type: 'number' },
  { type: 'string' }, { type: 'string', contentEncoding: 'base64' }, { type: 'string', format: 'date-time' }, { type: 'string', format: 'uuid' },
  { type: 'object', required: ['type', 'value'], additionalProperties: false, properties: { type: { type: 'integer', minimum: 0 }, value: {} } },
  { type: 'string' },
]
const OPTIONAL = 1
const REMOVED = 4

export function openapi(facet) {
  const [, name, version, types, services, sigils] = facet
  const named = new Map(types.map((t) => [t[1], t]))
  const sigil = new Map(sigils.map((s) => [s[0], s[1]]))
  const ref = (id) => ({ $ref: `#/components/schemas/${name}.${named.get(id)[2]}` })
  const schema = (r) => {
    if (typeof r === 'number') return r < 64 ? { ...builtin[r] } : ref(r)
    const [k, a, b] = r
    if (k === 0) return { type: 'array', items: schema(a) }
    if (k === 1) return { type: 'object', additionalProperties: schema(b) }
    if (k === 2) return { anyOf: [schema(a), { type: 'null' }] }
    return k === 3 ? schema(a) : null
  }
  const schemas = {}
  for (const [kind, id, tname, a] of types) {
    const live = kind === 0 || kind === 2 ? a.filter((f) => !(f[3] & REMOVED)) : []
    const tags = Object.fromEntries(live.map((f) => [f[1], f[0]]))
    const member = (f) => schema(f[2])
    schemas[`${name}.${tname}`] = {
      0: () => ({ type: 'object', additionalProperties: false, properties: Object.fromEntries(live.map((f) => [f[1], member(f)])), required: live.filter((f) => !(f[3] & OPTIONAL)).map((f) => f[1]), 'x-sparrow-tags': tags }),
      1: () => ({ type: 'string', enum: a.map((v) => sigil.get(v).replace(`${tname}.`, '')) }),
      2: () => ({ oneOf: live.map((f) => ({ type: 'object', additionalProperties: false, properties: { [f[1]]: member(f) }, required: [f[1]] })), 'x-sparrow-tags': tags }),
      3: () => schema(a),
    }[kind]()
    schemas[`${name}.${tname}`]['x-sparrow-type'] = id
  }
  const paths = {}
  for (const [, , methods] of services) {
    for (const [id, mname, input, output, , flags] of methods) {
      if (Array.isArray(input) && input[0] === 4 || Array.isArray(output) && output[0] === 4) continue // a byte stream has no route
      const body = Array.isArray(input) && input[0] === 3
        ? { 'application/json': { schema: { type: 'array', items: schema(input[1]) } }, 'application/x-ndjson': { schema: schema(input[1]) } }
        : { 'application/json': { schema: schema(input) } }
      const out = schema(output)
      const streamed = Array.isArray(output) && output[0] === 3
      paths[`/sparrow/call/${name}/${mname}`] = { post: {
        operationId: `${name}/${mname}`, tags: [name], summary: words(mname), 'x-sparrow-method': id, 'x-sparrow-idempotent': flags & 1 ? true : undefined,
        requestBody: { required: true, content: body },
        responses: { 200: { content: output === 0 ? undefined : streamed ? { 'application/x-ndjson': { schema: out } } : { 'application/json': { schema: out } } } },
      } }
    }
  }
  return { openapi: '3.1.0', tags: [{ name, 'x-sparrow-version': version, 'x-sparrow-title': name }], paths, components: { schemas } }
}
