// The page: signs in, lists the hub's facets, opens a facet's view and draws
// what view.js plans. It talks to the hub through the hosted HTTP bridge alone.
import { describe, formInput, kind, members, openBody, plan, present, problemText, reloadable, request, shape, thenLink, title, viewsRoute, words } from './view.js'

const el = (tag, attrs = {}, ...kids) => {
  const e = document.createElement(tag)
  for (const [k, v] of Object.entries(attrs)) {
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v)
    else if (v !== undefined) k in e ? (e[k] = v) : e.setAttribute(k, v)
  }
  e.append(...kids.flat().filter((x) => x != null))
  return e
}
const main = document.getElementById('view')
let token = ''
let model = null
let ctx = null // the open view: its listed facet, what aborts it, its forms and its shows

class Problem extends Error {
  constructor(p) {
    super(p.detail ?? p.code)
    this.problem = p
  }
}

// -- Calls over the bridge.

async function post(path, body, signal) {
  const res = await fetch(path, { method: 'POST', headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' }, body, signal })
  if (!res.ok) throw new Problem(await res.json().catch(() => ({ code: res.status === 401 ? 'unauthenticated' : 'error', detail: res.statusText })))
  return res
}

async function* lines(res) {
  const dec = new TextDecoder()
  const r = res.body.getReader()
  let buf = ''
  for (;;) {
    const { done, value } = await r.read()
    buf += dec.decode(value, { stream: !done })
    for (let i = buf.indexOf('\n'); i >= 0; i = buf.indexOf('\n')) {
      const line = buf.slice(0, i).trim()
      buf = buf.slice(i + 1)
      if (line) yield item(JSON.parse(line))
    }
    if (done) return
  }
}
const item = (x) => {
  if (x?.error) throw new Problem(x.error)
  return x
}

// A call: the result, or for a stream an iterator of its items.
async function call(me, input, signal) {
  const q = request(model, me, input)
  const res = await post(q.path, q.body, signal)
  if (me.outStream) return lines(res)
  const text = await res.text()
  return text ? JSON.parse(text) : null
}

async function load() {
  const res = await fetch('/sparrow/openapi.json', { headers: { Authorization: 'Bearer ' + token } })
  if (!res.ok) throw new Problem({ code: res.status === 401 ? 'unauthenticated' : 'error', detail: res.statusText })
  model = describe(await res.json())
}

// -- Signing in and the facets.

async function signIn(t) {
  token = t
  try {
    await load()
  } catch (e) {
    main.replaceChildren(el('p', { class: 'error' }, e.message))
    return
  }
  document.getElementById('facets').replaceChildren(...Object.keys(model.facets).map((name) => el('button', { class: 'link', onclick: () => open(name) }, name)))
  main.replaceChildren(el('p', { class: 'note' }, 'Choose a facet.'))
}

document.getElementById('login').addEventListener('submit', (e) => {
  e.preventDefault()
  signIn(document.getElementById('token').value.trim())
})
const fragment = /token=([^&]+)/.exec(location.hash)
if (fragment) {
  history.replaceState(null, '', location.pathname + location.search) // the token stays out of the history
  signIn(decodeURIComponent(fragment[1]))
}

// -- Opening a view (sparrow.views.serving.which_facet, rendering.changes).

async function open(listed, name = '', input) {
  ctx?.abort.abort()
  const c = (ctx = { listed, abort: new AbortController(), forms: [], shows: [] })
  main.replaceChildren(el('p', { class: 'note' }, 'Opening...'))
  let route = viewsRoute(model, listed)
  let said
  for (;;) {
    let first = true
    try {
      if (!route.me) throw new Problem({ code: 'unimplemented', detail: 'the hub has no views facet' })
      for await (const v of await call(route.me, openBody(route, name, input), c.abort.signal)) {
        if (c !== ctx) return
        if (!first) await load() // the new view reads the schema as it is now
        paint(c, v, input, said)
        first = false
      }
      if (c === ctx) main.append(el('p', { class: 'note' }, 'The view ended. Choose it again to reopen it.'))
      return
    } catch (e) {
      if (c !== ctx || e.name === 'AbortError') return
      if (route.fallback && ['permission_denied', 'not_found', 'unimplemented'].includes(e.problem?.code)) {
        route = route.fallback
        said = "The facet's own views aren't available; this is the hub's view of it."
        continue
      }
      main.append(failure(model.facets[listed], e))
      return
    }
  }
}

function paint(c, v, input, said) {
  const f = model.facets[c.listed]
  const kept = c.forms.map((x) => ({ id: x.id, values: x.read(), taken: false }))
  c.forms = []
  c.shows = []
  const body = el('div')
  main.replaceChildren(...[el('h1', {}, v.title ?? c.listed), said && el('p', { class: 'note' }, said), body].filter(Boolean))
  if (input?.type !== v.input) {
    body.append(el('p', { class: 'note' }, v.input === undefined ? 'The view takes no input, and the link built one.' : 'The view takes an input, and the link built none or another.'))
    return
  }
  mount(plan(model, f, v.body, input ? { input } : {}), body, c, kept)
}

function mount(nodes, parent, c, kept) {
  for (const n of nodes) parent.append(node(n, c, kept))
}

function node(n, c, kept) {
  switch (n.t) {
    case 'text': return el('p', {}, n.text)
    case 'note': return el('p', { class: 'note' }, n.text)
    case 'group': {
      const g = el('section', {}, n.title && el('h2', {}, n.title))
      mount(n.body, g, c, kept)
      return g
    }
    case 'link': return el('p', {}, el('button', { class: 'link', onclick: () => open(c.listed, n.view, n.input) }, n.label))
    case 'show': return showNode(n, c, kept)
    default: return formNode(n, c, kept)
  }
}

// -- Values and errors.

function tree(t) {
  switch (t.k) {
    case 'text': return el('span', {}, t.v)
    case 'fields': return el('dl', {}, t.f.flatMap(([k, v]) => [el('dt', {}, k), el('dd', {}, tree(v))]))
    case 'list': return el('ul', {}, t.items.map((x) => el('li', {}, tree(x))))
    case 'map': return el('dl', {}, t.entries.flatMap(([k, v]) => [el('dt', {}, tree(k)), el('dd', {}, tree(v))]))
    case 'variant': return el('span', {}, el('b', {}, t.title + ': '), tree(t.v))
  }
  return null
}

function blocks(box, list, c, kept) {
  for (const b of list) {
    const it = el('div', { class: 'item' }, tree(b.tree))
    mount(b.each, it, c, kept)
    box.append(it)
  }
}

const failure = (f, e) => el('p', { class: 'error' }, e.problem ? problemText(f, e.problem) : e.message)

// -- Shows.

function showNode(n, c, kept) {
  const list = el('div')
  const end = el('div')
  const run = async () => {
    list.replaceChildren()
    end.replaceChildren()
    try {
      if (!n.me) return blocks(list, present(model, n.f, n.schema, n.value, n.display, n.at), c, kept)
      const out = await call(n.me, n.input, c.abort.signal)
      if (!n.me.outStream) return blocks(list, present(model, n.f, n.schema, out, n.display, n.at), c, kept)
      for await (const x of out) {
        if (n.display?.latest) list.replaceChildren()
        blocks(list, present(model, n.f, n.schema, x, n.display, n.at), c, kept)
      }
      end.append(el('p', { class: 'note' }, 'The stream ended.'))
    } catch (e) {
      if (e.name !== 'AbortError') end.append(failure(n.f, e))
    }
  }
  if (reloadable(n)) c.shows.push(run)
  run()
  return el('div', {}, list, end)
}

// -- Forms and actions (sparrow.views.rendering.calls).

function formNode(n, c, kept) {
  const old = kept.find((x) => x.id === n.me.id && !x.taken)
  if (old) old.taken = true
  const rows = n.entries.map((e) => ({ name: e.name, row: row(e.name ? title(e.schema, e.name) : n.me.title, entry(e.schema, old?.values[e.name], e.required), !e.required, old?.values[e.name] !== undefined) }))
  const read = () => Object.fromEntries(rows.map((r) => [r.name, r.row.get()]))
  if (n.t === 'form') c.forms.push({ id: n.me.id, read })
  const out = el('div')
  const button = el('button', { type: 'submit' }, n.label)
  const box = el('form', {}, rows.map((r) => r.row.el), button, out)
  box.addEventListener('submit', async (ev) => {
    ev.preventDefault()
    if (n.confirm && !confirm(n.confirm)) return
    button.disabled = true // one call for each press
    out.replaceChildren()
    try {
      const result = await call(n.me, formInput(model, n, read()), c.abort.signal)
      if (n.me.outStream) {
        for await (const x of result) blocks(out, present(model, n.f, n.me.output, x, n.result, n.at), c, kept)
        out.append(el('p', { class: 'note' }, 'The stream ended.'))
      } else if (n.then) {
        const l = thenLink(model, n, result)
        return l.t === 'link' ? open(c.listed, l.view, l.input) : out.append(el('p', { class: 'note' }, l.text))
      } else {
        blocks(out, present(model, n.f, n.me.output, result, n.result, n.at), c, kept)
      }
      await Promise.all(c.shows.map((run) => run())) // what the call changed
    } catch (e) {
      if (e.name !== 'AbortError') out.append(failure(n.f, e))
    } finally {
      button.disabled = false
    }
  })
  return box
}

// A labelled entry, with a way to leave it unset where it is optional.
function row(label, e, optional, on) {
  const wrap = optional ? el('fieldset', { class: 'bare', disabled: !on }, e.el) : e.el
  const use = optional && el('input', { type: 'checkbox', checked: on, title: 'Set a value', onchange: (ev) => (wrap.disabled = !ev.target.checked) })
  return { el: el('label', { class: 'row' }, el('span', {}, label), use || null, wrap), get: () => (!optional || use.checked ? e.get() : undefined) }
}

const FORMATS = { email: 'email', uri: 'url', date: 'date', time: 'time', password: 'password' }

// An entry that takes the values of a type, and returns them as JSON (undefined where unset).
function entry(s, init, required = true) {
  const u = shape(model, s)
  const k = kind(u)
  const field = (node, get) => ({ el: node, get })
  switch (k) {
    case 'unit': return field(el('span'), () => null)
    case 'bool': {
      const i = el('input', { type: 'checkbox', checked: !!init })
      return field(i, () => i.checked)
    }
    case 'enum': {
      const sel = el('select', {}, u.enum.map((v) => el('option', { value: v, selected: v === init }, words(v))))
      return field(sel, () => sel.value)
    }
    case 'number': {
      const i = el('input', { type: 'number', step: u.type === 'integer' ? 1 : 'any', min: u.minimum, max: u.maximum, value: init ?? '', required })
      return field(i, () => (i.value === '' ? undefined : Number(i.value)))
    }
    case 'text': case 'bytes': {
      const i = el('input', { type: FORMATS[u.format] ?? 'text', minLength: u.minLength, maxLength: u.maxLength, pattern: u.pattern, value: init ?? '', required: required && u.minLength > 0 })
      return field(i, () => (i.value === '' && !required ? undefined : i.value))
    }
    case 'struct': {
      const rows = members(model, u).map(([name, , c]) => [name, row(title(c, name), entry(c, init?.[name], u.required.includes(name)), !u.required.includes(name), init?.[name] !== undefined)])
      return field(el('fieldset', {}, rows.map((r) => r[1].el)), () => Object.fromEntries(rows.map(([n, r]) => [n, r.get()]).filter((x) => x[1] !== undefined)))
    }
    case 'union': {
      const ms = members(model, u)
      const sel = el('select', {}, ms.map(([n, , c]) => el('option', { value: n, selected: n in (init ?? {}) }, title(c, n))))
      const holder = el('div')
      let sub
      const pick = () => {
        sub = entry(ms.find((x) => x[0] === sel.value)[2], init?.[sel.value])
        holder.replaceChildren(sub.el)
      }
      sel.addEventListener('change', () => { init = undefined; pick() })
      pick()
      return field(el('div', {}, sel, holder), () => ({ [sel.value]: sub.get() }))
    }
    case 'list': {
      const m = many(init ?? [], (v) => entry(u.items, v), u.maxItems)
      return field(m.el, m.get)
    }
    case 'map': {
      const pair = !!u.items
      const [ks, vs] = pair ? u.items.prefixItems : [{ type: 'string' }, u.additionalProperties]
      const m = many(pair ? init ?? [] : Object.entries(init ?? {}), ([a, b] = []) => {
        const x = entry(ks, a)
        const y = entry(vs, b)
        return field(el('span', {}, x.el, y.el), () => [x.get(), y.get()])
      }, u.maxItems)
      return field(m.el, () => (pair ? m.get() : Object.fromEntries(m.get())))
    }
  }
  const t = el('textarea', { value: init === undefined ? '' : JSON.stringify(init), placeholder: 'JSON' })
  return field(t, () => (t.value.trim() ? JSON.parse(t.value) : undefined))
}

// Items to add and remove.
function many(inits, make, max = Infinity) {
  const box = el('div')
  const rows = []
  const add = (v) => {
    const r = make(v)
    const w = el('div', { class: 'item' }, r.el, el('button', { type: 'button', onclick: () => { rows.splice(rows.indexOf(r), 1); w.remove() } }, 'Remove'))
    rows.push(r)
    box.append(w)
  }
  inits.forEach(add)
  return { el: el('div', {}, box, el('button', { type: 'button', onclick: () => rows.length < max && add() }, 'Add')), get: () => rows.map((r) => r.get()) }
}
