// The page: signs in, lists the hub's facets, opens a facet's view or its
// explorer and draws what view.js plans. Where it is lives in the address's
// fragment, so a link, a reload and back and forward all work. It talks to
// the hub through the hosted HTTP bridge alone.
import { authorize, codeGrant, endSession, endpoints, refreshGrant, returned } from './signin.js'
import { checkForm, describe, explorer, follow, formInput, groups, hashOf, keyed, kind, members, openBody, plan, present, problem, reloadable, request, routeOf, shape, thenLink, title, valueTitle, viewsRoute, words } from './view.js'

const kids = (list) => list.flat().filter((x) => x != null && x !== false) // `a && b` leaves out what isn't there
const el = (tag, attrs = {}, ...rest) => {
  const e = document.createElement(tag)
  for (const [k, v] of Object.entries(attrs)) {
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v)
    else if (v !== undefined) k in e ? (e[k] = v) : e.setAttribute(k, v)
  }
  e.append(...kids(rest))
  return e
}
const put = (parent, ...rest) => parent.replaceChildren(...kids(rest))
const $ = (id) => document.getElementById(id)
const note = (text, cls = '') => el('p', { class: ('note ' + cls).trim() }, text)
const failed = (text) => el('p', { class: 'error', role: 'alert' }, text)
const live = () => el('span', { class: 'live' }, 'Live')
// A facet's mark: a tile of the first letter of its icon's name, or of its title, in a colour the icon's name gives. The name is on it as data-icon, for a style that draws icons.
const icon = (f) => {
  const name = f.icon ?? f.title
  const hue = [...name].reduce((h, ch) => (h * 31 + ch.codePointAt(0)) % 360, 0)
  return el('span', { class: 'icon', 'data-icon': f.icon, title: f.icon, 'aria-hidden': 'true', style: `--hue:${hue}` }, [...name][0].toUpperCase())
}
const version = (f) => f.version && el('small', { class: 'ver' }, 'v' + f.version)
const main = $('view')
let token = ''
let model = null
let ctx = null // the open page: its facet, what aborts it, its forms and its shows

class Problem extends Error {
  constructor(p) {
    super(p.detail ?? p.code)
    this.problem = p
  }
}

// -- Calls over the bridge.

async function post(path, body, signal) {
  const res = await authorized(() => fetch(path, { method: 'POST', headers: { Authorization: 'Bearer ' + token, 'Content-Type': 'application/json' }, body, signal }))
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
  const res = await authorized(() => fetch('/sparrow/openapi.json', { headers: { Authorization: 'Bearer ' + token } }))
  if (!res.ok) throw new Problem({ code: res.status === 401 ? 'unauthenticated' : 'error', detail: res.statusText })
  model = describe(await res.json())
}

// -- Signing in and out.

// What lives as long as the tab does, so a reload stays signed in: the
// token, and after a sign-in with the issuer its refresh and ID tokens.
function kept(key, v) {
  try {
    if (v === undefined) return JSON.parse(sessionStorage.getItem(key))
    v == null ? sessionStorage.removeItem(key) : sessionStorage.setItem(key, JSON.stringify(v))
  } catch { /* no storage: sign in again after a reload */ }
  return null
}

// The hub's issuer, as /sparrow/auth names it, and its endpoints once read.
let issuer = null
let ep = null
const here = () => location.origin + location.pathname

async function issuerEndpoints() {
  ep ??= endpoints(issuer, await (await fetch(issuer.issuer.replace(/\/$/, '') + '/.well-known/openid-configuration')).json())
  return ep
}

// A sign-in with the issuer leaves for its page, keeping what the return needs.
async function signInWithIssuer() {
  try {
    const { url, pending } = await authorize(issuer, await issuerEndpoints(), here(), location.hash)
    kept('pending', pending)
    location.assign(url)
  } catch (e) {
    main.replaceChildren(failed(`The issuer ${issuer.issuer} can't be reached: ${e.message}`))
  }
}

// Tokens from the issuer's token endpoint: it returns the access token and
// keeps the refresh and ID tokens.
async function grant(form) {
  const res = await fetch((await issuerEndpoints()).token_endpoint, { method: 'POST', headers: { 'Content-Type': 'application/x-www-form-urlencoded' }, body: form })
  const t = await res.json().catch(() => ({}))
  if (!res.ok || !t.access_token) throw new Error(t.error_description || t.error || res.statusText)
  const s = kept('session') ?? {}
  kept('session', { refresh: t.refresh_token ?? s.refresh, idToken: t.id_token ?? s.idToken })
  return t.access_token
}

// A request the hub refuses for its token goes again with a new one. The
// refresh token is used once, so one renewal serves every refused request.
let renewing = null
async function authorized(send) {
  const used = token
  const res = await send()
  if (res.status !== 401) return res
  return token !== used || (await renew()) ? send() : res
}
function renew() {
  const refresh = kept('session')?.refresh
  if (!refresh || !issuer) return Promise.resolve(false)
  renewing ??= grant(refreshGrant(issuer, refresh))
    .then((t) => { token = t; kept('token', t); return true }, () => { forget('Your sign-in ended. Sign in again.'); return false })
    .finally(() => { renewing = null })
  return renewing
}

async function signIn(t) {
  token = t
  try {
    await load()
  } catch (e) {
    forget()
    main.replaceChildren(failed(e.problem?.code === 'unauthenticated' ? "The hub didn't accept the token." : `The hub can't be used: ${e.message}`))
    return
  }
  kept('token', token) // the one the hub took, which a renewal may have replaced
  document.documentElement.dataset.signed = 'in'
  $('hub').textContent = model.title ?? 'Sparrow hub'
  render()
}

// Signing out forgets the tokens. After a sign-in with the issuer it ends the
// issuer's session too, which sends the person back here.
async function signOut() {
  const s = kept('session')
  forget("Signed out. Sign in to list the hub's facets.")
  const end = s && issuer && endSession(issuer, await issuerEndpoints().catch(() => ({})), s.idToken, here())
  if (end) location.assign(end)
}

function forget(why) {
  ctx?.abort.abort()
  ctx = model = null
  token = ''
  kept('token', null)
  kept('session', null)
  document.documentElement.dataset.signed = 'out'
  if (why) main.replaceChildren(note(why))
}

// A token in the address's fragment signs in, and goes from the address and the history.
function takeToken() {
  const hash = location.hash.slice(1)
  const found = /(^|&)token=([^&]*)/.exec(hash)
  if (!found) return ''
  const rest = hash.replace(found[0], '').replace(/^&/, '')
  history.replaceState(null, '', location.pathname + location.search + (rest ? '#' + rest : ''))
  return decodeURIComponent(found[2])
}

$('login').addEventListener('submit', (e) => {
  e.preventDefault()
  signIn($('token').value.trim())
  $('token').value = ''
})
$('signout').addEventListener('click', signOut)
$('oidc').addEventListener('click', signInWithIssuer)
$('filter').addEventListener('input', () => model && drawNav(routeOf(location.hash)))
addEventListener('hashchange', () => {
  const t = takeToken()
  if (t) signIn(t)
  else if (model) render()
})

// The page starts: it offers the issuer's sign-in when the hub names one,
// finishes a sign-in the issuer sends back, or signs in with a token.
async function begin() {
  issuer = (await fetch('/sparrow/auth').then((r) => (r.ok ? r.json() : null)).catch(() => null))?.oidc ?? null
  if (issuer) Object.assign($('oidc'), { textContent: `Sign in with ${issuer.id}`, hidden: false })
  const pending = kept('pending')
  const back = returned(location.search, pending)
  if (back) {
    kept('pending', null)
    history.replaceState(null, '', location.pathname + (pending?.place ?? ''))
    if (back.error) return main.replaceChildren(failed(back.error))
    try {
      return signIn(await grant(codeGrant(issuer, here(), back.code, pending.verifier)))
    } catch (e) {
      return main.replaceChildren(failed(`The issuer gave no token: ${e.message}`))
    }
  }
  const t = takeToken() || kept('token')
  if (t) signIn(t)
}
begin()

// -- The facets and where we are.

const go = (route) => (hashOf(route) === location.hash ? render() : (location.hash = hashOf(route)))

function render() {
  const r = routeOf(location.hash)
  drawNav(r)
  if (r.facet) return openFacet(r)
  ctx?.abort.abort()
  ctx = null
  main.replaceChildren(el('h1', {}, model.title ?? 'Sparrow hub'), note(`${Object.keys(model.facets).length} facets. Choose one from the list.`))
}

function drawNav(r) {
  const shown = groups(model, $('filter').value)
  put($('facets'),
    shown.map((g) =>
      el('section', {}, g.prefix && el('h2', {}, g.prefix), el('ul', {}, g.names.map((name) => {
        const f = model.facets[name]
        return el('li', {}, el('a', { href: hashOf({ facet: name }), title: name, 'aria-current': name === r.facet ? 'page' : undefined },
          icon(f), el('span', { class: 'name' }, f.title === name && g.prefix ? name.slice(g.prefix.length + 1) : f.title), version(f)))
      })))),
    !shown.length && note('No facet matches.'))
}

// The page of a facet: where it is, its description, its views by name and its API, then the view or the explorer.
function openFacet(r) {
  ctx?.abort.abort()
  const f = model.facets[r.facet]
  if (!f) return main.replaceChildren(el('p', { class: 'error', role: 'alert' }, `The hub has no facet ${r.facet}.`))
  const c = (ctx = { listed: r.facet, abort: new AbortController(), forms: [], shows: [], fold: r.api, h1: el('h1'), body: el('div') })
  const tab = (label, route, on) => el('a', { href: hashOf(route), 'aria-current': on ? 'page' : undefined }, label)
  const here = r.api ? 'API' : r.view && words(r.view)
  put(main,
    el('nav', { class: 'crumbs', 'aria-label': 'Breadcrumb' }, tab('Facets', {}), ' / ', here ? [tab(r.facet, { facet: r.facet }), ' / ', here] : r.facet),
    c.h1,
    !r.view && f.description && el('p', { class: 'doc' }, f.description),
    el('nav', { class: 'tabs' }, tab('Main view', { facet: r.facet }, !r.api && !r.view),
      (f.views ?? []).map((v) => tab(words(v), { facet: r.facet, view: v }, !r.api && r.view === v)), tab('API', { facet: r.facet, api: true }, r.api)),
    c.body,
  )
  heading(c, f.title)
  if (r.api) return paint(c, explorer(model, f))
  const t = r.input && f.types[r.input.type]
  return openView(c, r.view, t && { type: r.input.type, schema: t.schema, value: r.input.value })
}

// The page's heading: the facet's mark, the view's title and the facet's version.
const heading = (c, text) => put(c.h1, icon(model.facets[c.listed]), el('span', {}, text), version(model.facets[c.listed]))

// -- Opening a view (sparrow.views.serving.which_facet, rendering.changes).

async function openView(c, name, input) {
  c.body.replaceChildren(note('Opening...', 'busy'))
  let route = viewsRoute(model, c.listed)
  let said
  for (;;) {
    let first = true
    try {
      if (!route.me) throw new Problem({ code: 'unimplemented', detail: 'the hub has no views facet' })
      for await (const v of await call(route.me, openBody(route, name, input), c.abort.signal)) {
        if (c !== ctx) return
        if (!first) {
          await load() // the new view reads the schema as it is now
          drawNav(routeOf(location.hash))
        }
        paint(c, v, input, said)
        first = false
      }
      if (c === ctx) c.body.append(note('The view ended.'), el('button', { onclick: () => openView(c, name, input) }, 'Open it again'))
      return
    } catch (e) {
      if (c !== ctx || e.name === 'AbortError') return
      if (route.fallback && ['permission_denied', 'not_found', 'unimplemented'].includes(e.problem?.code)) {
        route = route.fallback
        said = "The facet's own views aren't available; this is the hub's view of it."
        continue
      }
      c.body.replaceChildren(failure(model.facets[c.listed], e))
      return
    }
  }
}

function paint(c, v, input, said) {
  const kept = c.forms.map((x) => ({ id: x.id, values: x.read(), taken: false }))
  c.forms = []
  c.shows = []
  heading(c, v.title ?? model.facets[c.listed].title)
  put(c.body, said && note(said))
  if (input?.type !== v.input) {
    c.body.append(note(v.input === undefined ? 'The view takes no input, and the link built one.' : 'The view takes an input, and the link built none or another.'))
    return
  }
  mount(plan(model, model.facets[c.listed], v.body, input ? { input } : {}), c.body, c, kept)
}

function mount(nodes, parent, c, kept) {
  for (const n of nodes) parent.append(node(n, c, kept))
  return parent
}

function node(n, c, kept) {
  switch (n.t) {
    case 'text': return el('p', {}, n.text)
    case 'note': return note(n.text)
    case 'group': {
      if (!c.fold) return mount(n.body, el('section', {}, n.title && el('h2', {}, n.title)), c, kept)
      const g = el('details', {}, el('summary', {}, n.title)) // drawn, and its calls made, when it is opened
      g.addEventListener('toggle', () => mount(n.body, g, c, kept), { once: true })
      return g
    }
    case 'link': return el('p', {}, el('a', { href: hashOf({ facet: c.listed, view: n.view, input: n.input }) }, n.label))
    case 'show': return showNode(n, c, kept)
    default: return formNode(n, c, kept)
  }
}

// -- Values and errors.

function tree(t) {
  const empty = (what) => el('span', { class: 'note' }, what)
  switch (t.k) {
    case 'text': return el('span', {}, t.v)
    case 'fields': return el('dl', {}, t.f.flatMap(([k, v]) => [el('dt', {}, k), el('dd', {}, tree(v))]))
    case 'list': return t.items.length ? el('ul', {}, t.items.map((x) => el('li', {}, tree(x)))) : empty('No items')
    case 'table': return t.rows.length ? table(t.head, t.rows.map((cells) => ({ cells }))) : empty('No items')
    case 'map': return t.entries.length ? el('dl', {}, t.entries.flatMap(([k, v]) => [el('dt', {}, tree(k)), el('dd', {}, tree(v))])) : empty('No entries')
    case 'variant': return el('span', { class: 'variant' }, el('b', {}, t.title), tree(t.v))
  }
  return null
}

// A table: a row of cells (trees) for each item, and where an item has actions (nodes) a last column for them.
function table(head, rows, c, kept) {
  const acts = rows.some((r) => r.each?.length)
  return el('table', {},
    el('thead', {}, el('tr', {}, head.map((h) => el('th', { scope: 'col' }, h)), acts && el('th', { scope: 'col' }, 'Actions'))),
    el('tbody', {}, rows.map((r) => el('tr', {}, r.cells.map((x) => el('td', {}, tree(x))), acts && el('td', { class: 'acts' }, (r.each ?? []).map((n) => node(n, c, kept)))))))
}

// What a display makes of a value, drawn into a box.
function blocks(box, p, c, kept) {
  if (!p.blocks.length) return box.append(note(p.list ? 'No items.' : 'Nothing to show.'))
  if (p.head) return box.append(table(p.head, p.blocks, c, kept))
  for (const b of p.blocks) {
    const it = el('div', { class: 'item' }, tree(b.tree))
    mount(b.each, it, c, kept)
    box.append(it)
  }
}

function failure(f, e) {
  if (!e.problem) return el('p', { class: 'error', role: 'alert' }, e.message)
  const p = problem(model, f, e.problem)
  return el('div', { class: 'error', role: 'alert' },
    el('p', {}, el('b', {}, p.title), ' ', el('code', {}, [p.status, p.code].filter(Boolean).join(' '))),
    p.detail && el('p', {}, p.detail),
    p.details && el('div', {}, el('b', {}, p.details.title), tree(p.details.tree)))
}

// -- Shows.

// The items of a stream drawn into a box as they arrive.
const stream = (box, items, n, schema, display, c, kept) =>
  follow(box, items, display, (x) => keyed(model, schema, x, display), () => el('div'),
    (into, x) => blocks(into, present(model, n.f, schema, x, display, n.at), c, kept), () => note('Nothing to show.'))

function showNode(n, c, kept) {
  const list = el('div')
  const status = el('div', { class: 'status' })
  const run = async () => {
    if (!list.hasChildNodes()) status.replaceChildren(note('Loading...', 'busy'))
    try {
      const out = n.me ? await call(n.me, n.input, c.abort.signal) : n.value
      if (!n.me?.outStream) {
        const next = el('div')
        blocks(next, present(model, n.f, n.schema, out, n.display, n.at), c, kept)
        list.replaceChildren(...next.childNodes)
        return status.replaceChildren()
      }
      list.replaceChildren()
      status.replaceChildren(live())
      await stream(list, out, n, n.schema, n.display, c, kept)
      status.replaceChildren(note('The stream ended.'))
    } catch (e) {
      if (e.name !== 'AbortError') status.replaceChildren(failure(n.f, e))
    }
  }
  if (reloadable(n)) c.shows.push(run)
  run()
  return el('div', { class: 'show' }, status, list)
}

// -- Forms and actions (sparrow.views.rendering.calls).

// A confirmation, in a dialog: whether the person agreed.
function ask(question, label) {
  const d = $('ask')
  d.querySelector('p').textContent = question
  d.querySelector('[value=ok]').textContent = label
  d.returnValue = ''
  return new Promise((done) => {
    d.addEventListener('close', () => done(d.returnValue === 'ok'), { once: true })
    d.showModal()
  })
}

function formNode(n, c, kept) {
  const old = kept.find((x) => x.id === n.me.id && !x.taken)
  if (old) old.taken = true
  const rows = n.entries.map((e) => {
    const was = old?.values[e.name]
    return { name: e.name, row: row(e.name ? title(e.schema, e.name) : n.me.title, helpOf(e.schema), entry(e.schema, was, e.required), e.required, was !== undefined) }
  })
  const read = () => Object.fromEntries(rows.map((r) => [r.name, r.row.get()]))
  if (n.t === 'form') c.forms.push({ id: n.me.id, read })
  const out = el('div', { class: 'out', 'aria-live': 'polite' })
  const button = el('button', { type: 'submit' }, n.label)
  const box = el('form', { novalidate: true, class: n.t }, rows.map((r) => r.row.el), button, out)
  box.addEventListener('submit', async (ev) => {
    ev.preventDefault()
    const status = el('div', { class: 'status' }) // the stream's mark, or what went wrong
    out.replaceChildren(status)
    let entered
    try {
      entered = read()
    } catch (e) {
      return out.append(el('p', { class: 'error', role: 'alert' }, e.message))
    }
    const bad = checkForm(model, n, entered)
    if (bad.length) return out.append(el('ul', { class: 'error', role: 'alert' }, bad.map((b) => el('li', {}, [...b.at, b.msg].join(' ')))))
    if (n.confirm && !(await ask(n.confirm, n.label))) return
    button.disabled = true // one call for each press
    box.setAttribute('aria-busy', 'true')
    try {
      const result = await call(n.me, formInput(model, n, entered), c.abort.signal)
      if (n.me.outStream) {
        const list = el('div')
        out.append(list)
        status.replaceChildren(live())
        await stream(list, result, n, n.me.output, n.result, c, kept)
        status.replaceChildren(note('The stream ended.'))
      } else if (n.then) {
        const l = thenLink(model, n, result)
        return l.t === 'link' ? go({ facet: c.listed, view: l.view, input: l.input }) : out.append(note(l.text))
      } else if (kind(shape(model, n.me.output)) === 'unit') {
        out.append(el('p', { class: 'ok' }, 'Done.'))
      } else {
        blocks(out, present(model, n.f, n.me.output, result, n.result, n.at), c, kept)
      }
      await Promise.all(c.shows.map((run) => run())) // what the call changed
    } catch (e) {
      if (e.name !== 'AbortError') status.replaceChildren(failure(n.f, e))
    } finally {
      button.disabled = false
      box.removeAttribute('aria-busy')
    }
  })
  return box
}

const helpOf = (s) => s.description ?? shape(model, s).description
let uid = 0

// A labelled entry, with its help, a mark where it is required, and a way to leave it unset where it is optional.
function row(label, help, e, required, on) {
  const id = 'e' + ++uid
  if (e.control) e.control.id = id
  const wrap = required ? e.el : el('fieldset', { class: 'bare', disabled: !on }, e.el)
  const use = !required && el('input', { type: 'checkbox', checked: on, 'aria-label': 'Set ' + label, onchange: (ev) => (wrap.disabled = !ev.target.checked) })
  const text = el(e.control ? 'label' : 'span', { class: 'label', ...(e.control && { for: id }) }, label, required && el('b', { class: 'req', title: 'Required' }, '*'))
  return { el: el('div', { class: 'row' }, el('div', { class: 'head' }, use, text), help && el('small', { class: 'help' }, help), wrap), get: () => (required || use.checked ? e.get() : undefined) }
}

const TYPES = { email: 'email', uri: 'url', date: 'date', password: 'password' }
const HINTS = { time: '12:30:00Z', 'date-time': '2026-01-31T12:30:00Z' }

// An entry that takes the values of a type, and returns them as JSON (undefined where unset).
function entry(s, init, required = true) {
  const u = shape(model, s)
  const field = (node, get, control) => ({ el: node, get, control })
  switch (kind(u)) {
    case 'unit': return field(el('span'), () => null)
    case 'bool': {
      const i = el('input', { type: 'checkbox', checked: !!init })
      return field(i, () => i.checked, i)
    }
    case 'enum': {
      const sel = el('select', {}, u.enum.map((v) => el('option', { value: v, selected: v === init }, valueTitle(u, v))))
      return field(sel, () => sel.value, sel)
    }
    case 'number': {
      const i = el('input', { type: 'number', step: u.type === 'integer' ? 1 : 'any', min: u.minimum, max: u.maximum, value: init ?? '' })
      return field(i, () => (i.value === '' ? undefined : Number(i.value)), i)
    }
    case 'text': case 'bytes': {
      const i = el('input', { type: TYPES[u.format] ?? 'text', minLength: u.minLength, maxLength: u.maxLength, placeholder: HINTS[u.format] ?? (kind(u) === 'bytes' ? 'base64' : undefined), value: init ?? '' })
      return field(i, () => (i.value === '' && !required ? undefined : i.value), i)
    }
    case 'struct': {
      const rows = members(model, u).map(([name, , c]) => [name, row(title(c, name), helpOf(c), entry(c, init?.[name], u.required.includes(name)), u.required.includes(name), init?.[name] !== undefined)])
      return field(el('fieldset', {}, rows.map((r) => r[1].el)), () => Object.fromEntries(rows.map(([n, r]) => [n, r.get()]).filter((x) => x[1] !== undefined)))
    }
    case 'union': {
      const ms = members(model, u)
      const sel = el('select', { 'aria-label': 'Variant' }, ms.map(([n, , c]) => el('option', { value: n, selected: n in (init ?? {}) }, title(c, n))))
      const holder = el('div')
      let sub
      const pick = () => {
        const [, , c] = ms.find((x) => x[0] === sel.value)
        sub = entry(c, init?.[sel.value])
        put(holder, helpOf(c) && el('small', { class: 'help' }, helpOf(c)), sub.el)
      }
      sel.addEventListener('change', () => { init = undefined; pick() })
      pick()
      return field(el('div', { class: 'union' }, sel, holder), () => ({ [sel.value]: sub.get() }))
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
        return field(el('span', { class: 'pair' }, x.el, y.el), () => [x.get(), y.get()])
      }, u.maxItems)
      return field(m.el, () => (pair ? m.get() : Object.fromEntries(m.get())))
    }
  }
  const t = el('textarea', { value: init === undefined ? '' : JSON.stringify(init), placeholder: 'JSON' })
  return field(t, () => {
    try {
      return t.value.trim() ? JSON.parse(t.value) : undefined
    } catch {
      throw new Error('The JSON entered is not valid.')
    }
  }, t)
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
