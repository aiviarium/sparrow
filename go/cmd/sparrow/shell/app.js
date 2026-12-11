// The page: signs in, lists the hub's facets, opens a facet's view or its
// explorer and draws what view.js plans. Where it is lives in the address's
// fragment, so a link, a reload and back and forward all work. It talks to
// the hub through the hosted HTTP bridge, and over the person's own Sparrow
// session for the calls of code a view brings that the bridge can't carry.
import { authorize, codeGrant, endSession, endpoints, refreshGrant, returned } from './signin.js'
import { approval, bridge, matches, question } from './code.js'
import { along, amount, checkForm, choicesOf, contentOf, controlOf, describe, downloaded, emptyFilters, entriesOf, explorer, fileName, follow, formInput, fromBase64, fromHex, groups, hashOf, inputOf, keep, keyed, kind, lanes, itemsOf, listed, lookupIn, lookupOf, markdown, members, methodNamed, metricOf, nest, nextToken, onReopen, openBody, planView, present, problem, recordOf, reloadable, renewing, reopening, request, routeOf, safeUrl, shape, startValues, thenLink, title, toBase64, toHex, valueTitle, viewsRoute, when, words } from './view.js'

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
const add = (parent, ...rest) => parent.append(...kids(rest))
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
// A value as a badge: its text always shows, the tone only adds to it. A timestamp: relative or local, with the full time as its title.
const chip = (b) => el('span', { class: 'badge tone-' + b.tone, 'data-icon': b.icon }, b.text)
const stamp = (v) => {
  const w = when(v)
  return el('time', { datetime: v, title: w.full }, w.text)
}
const main = $('view')
let token = ''
let model = null
let ctx = null // the open page: its facet, what aborts it, its forms and its shows
let uid = 0

class Problem extends Error {
  constructor(p) {
    super(p.detail ?? p.code)
    this.problem = p
  }
}

// -- Calls over the bridge.

async function post(path, body, signal, type = 'application/json') {
  const res = await authorized(() => fetch(path, { method: 'POST', headers: { Authorization: 'Bearer ' + token, 'Content-Type': type }, body, signal }))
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

// A call: the result, for a stream an iterator of its items, and for a download its bytes and their type. The stream of a call that a view keeps running (`reopen`: its own, and those of its elements) opens again where it fails for a reason that passes (sparrow.views.rendering.calls.reopen); that of a person's form or action doesn't, for it would make the call again.
async function call(me, input, signal, reopen = false) {
  const q = request(model, me, input)
  let used // the token the call was made with, which a stream the hub ends for its expiry names to renew
  const open = async () => ((used = token || undefined), post(q.path, q.body, signal, q.type))
  if (me.outStream) {
    const again = renewing(() => used, async (was) => token !== was || (await renew())) // one renewal serves every call refused
    return reopen ? reopening(async () => lines(await open()), { signal, again }) : lines(await open())
  }
  const res = await open()
  if (me.download) return downloaded(me, res.status, res.headers.get('Content-Type'), res.headers.get('Sparrow-Output'), new Uint8Array(await res.arrayBuffer()))
  const text = await res.text()
  return text ? JSON.parse(text) : null
}

async function load() {
  const res = await authorized(() => fetch('/sparrow/openapi.json', { headers: { Authorization: 'Bearer ' + token } }))
  if (!res.ok) throw new Problem({ code: res.status === 401 ? 'unauthenticated' : 'error', detail: res.statusText })
  model = describe(await res.json())
  mains.clear()
}

// The main view of a facet, as it is first served, once for each schema: where an entry finds the things it offers (key_options).
const mains = new Map()
function mainView(facet) {
  if (!mains.has(facet)) {
    mains.set(facet, (async () => {
      let route = viewsRoute(model, facet)
      for (;;) {
        const ac = new AbortController()
        try {
          for await (const v of await call(route.me, openBody(route, '', undefined), ac.signal, true)) return v
          return undefined
        } catch (e) {
          if (!route.fallback) throw e
          route = route.fallback
        } finally {
          ac.abort()
        }
      }
    })().catch(() => undefined))
  }
  return mains.get(facet)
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
let renewal = null
async function authorized(send) {
  const used = token
  const res = await send()
  if (res.status !== 401) return res
  return token !== used || (await renew()) ? send() : res
}
function renew() {
  const refresh = kept('session')?.refresh
  if (!refresh || !issuer) return Promise.resolve(false)
  renewal ??= grant(refreshGrant(issuer, refresh))
    .then((t) => { token = t; kept('token', t); return true }, () => { forget('Your sign-in ended. Sign in again.'); return false })
    .finally(() => { renewal = null })
  return renewal
}

// The person's own Sparrow session, for the calls of code that the HTTP bridge
// can't carry (sparrow.views.code.channel_session): its module is loaded and
// the session connected when the first is made, as the Web Profile connects
// one, with the token the shell holds and each new one a renewal brings. It
// ends with the sign-in.
let native = null
function connection() {
  native ??= import('./native.js').then(({ createHubConnection, openChannel }) => {
    const hub = createHubConnection({
      baseUrl: location.origin,
      fetch: (url, init) => authorized(() => fetch(url, { ...init, headers: { ...init?.headers, Authorization: 'Bearer ' + token } })),
    })
    void hub.start()
    return { hub, openChannel }
  })
  return native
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
  native?.then(({ hub }) => hub.stop())
  native = null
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
  main.replaceChildren(el('h1', {}, model.title ?? 'Sparrow hub'), note(`${listed(model).length} facets. Choose one from the list.`))
}

function drawNav(r) {
  const shown = groups(model, $('filter').value)
  put($('facets'),
    shown.map((g) =>
      el('section', { class: g.iface ? 'iface' : undefined }, g.iface ? el('h2', { title: g.iface }, g.title, ' ', el('small', {}, String(g.count))) : g.prefix && el('h2', {}, g.prefix), el('ul', {}, g.names.map((name) => {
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
  const c = (ctx = { listed: r.facet, abort: new AbortController(), forms: [], shows: [], closers: [], fold: r.api, h1: el('h1'), acts: el('div', { class: 'acts', role: 'group', 'aria-label': 'Actions' }), doc: el('div'), body: el('div') })
  c.abort.signal.addEventListener('abort', () => closeEmbeds(c))
  const tab = (label, route, on) => el('a', { href: hashOf(route), 'aria-current': on ? 'page' : undefined }, label)
  const here = r.api ? 'API' : r.view && words(r.view)
  put(main,
    el('nav', { class: 'crumbs', 'aria-label': 'Breadcrumb' }, tab('Facets', {}), ' / ', here ? [tab(r.facet, { facet: r.facet }), ' / ', here] : r.facet),
    el('div', { class: 'bar' }, c.h1, c.acts),
    c.doc,
    !r.view && f.description && el('p', { class: 'doc' }, f.description),
    el('nav', { class: 'tabs' }, tab('Main view', { facet: r.facet }, !r.api && !r.view),
      (f.views ?? []).map((v) => tab(words(v), { facet: r.facet, view: v }, !r.api && r.view === v)), tab('API', { facet: r.facet, api: true }, r.api)),
    c.body,
  )
  heading(c, f.title)
  if (r.api) return paint(c, explorer(model, f))
  const t = r.input && f.types[r.input.type]
  return openView(c, r.view, r.input?.type === undefined ? r.input : t && { type: r.input.type, schema: t.schema, value: r.input.value })
}

// The page's heading: the facet's mark, the view's title and the facet's version.
const heading = (c, text) => put(c.h1, icon(model.facets[c.listed]), el('span', {}, text), version(model.facets[c.listed]))

// -- Opening a view (sparrow.views.serving.which_facet, rendering.changes).

async function openView(c, name, input) {
  c.view = name
  c.body.replaceChildren(note('Opening...', 'busy'))
  let route = viewsRoute(model, c.listed)
  let said
  for (;;) {
    let drawn
    try {
      if (!route.me) throw new Problem({ code: 'unimplemented', detail: 'the hub has no views facet' })
      for await (const v of await call(route.me, openBody(route, name, input), c.abort.signal, true)) {
        if (c !== ctx) return
        if (drawn !== undefined) {
          await load() // the new view reads the schema as it is now
          drawNav(routeOf(location.hash))
        }
        const now = JSON.stringify([v, model])
        if (now === drawn) continue // a stream that opened again says the view it had: drawn again, it would start over
        drawn = now
        paint(c, v, input, said)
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
      c.body.replaceChildren(failure(model.facets[c.listed], e, () => openView(c, name, input)))
      return
    }
  }
}

function paint(c, v, input, said) {
  const kept = c.forms.map((x) => ({ id: x.id, values: x.read(), taken: false }))
  c.forms = []
  c.shows = []
  closeEmbeds(c)
  const p = planView(model, model.facets[c.listed], v, input)
  c.fills = p.body.length === 1 && p.body[0].t === 'embed' // a view of one embed is the facet's own editor (sparrow.views.code.embed_size)
  c.body.classList.toggle('fills', c.fills)
  heading(c, p.title)
  put(c.doc, p.summary && el('p', { class: 'doc' }, p.summary))
  put(c.acts, p.actions.map((n) => command(n, c, kept)))
  put(c.body, said && note(said))
  mount(p.body, c.body, c, kept)
}

// Nodes into a parent; metrics that follow one another make one row.
function mount(nodes, parent, c, kept) {
  let row
  for (const n of nodes) {
    if (n.t !== 'metric') {
      row = null
      parent.append(node(n, c, kept))
      continue
    }
    if (!row) parent.append((row = el('div', { class: 'metrics', role: 'group', 'aria-label': 'Metrics' })))
    row.append(node(n, c, kept))
  }
  return parent
}

// A node drawn; one that can't be stays a note in its place, so the rest of the view stands (call_errors).
function node(n, c, kept) {
  try {
    return drawNode(n, c, kept)
  } catch (e) {
    return failed(`This can't be drawn: ${e.message}`)
  }
}

// Where a link leads: a view of its facet, or of the view's own.
const href = (l, c) => hashOf({ facet: l.facet ?? c.listed, view: l.view, input: l.input })

function drawNode(n, c, kept) {
  switch (n.t) {
    case 'text': return el('p', {}, n.text)
    case 'note': return note(n.text)
    case 'notice': return noticeNode(n)
    case 'section': {
      if (!n.collapsed && !c.fold) return mount(n.body, el('section', { 'data-icon': n.icon }, n.title && el('h2', {}, n.title), n.summary && el('p', { class: 'doc' }, n.summary)), c, kept)
      const g = el('details', { 'data-icon': n.icon }, el('summary', {}, n.title ?? 'Details', n.summary && el('small', { class: 'sub' }, n.summary))) // drawn, and its calls made, when it is opened
      g.addEventListener('toggle', () => mount(n.body, g, c, kept), { once: true })
      return g
    }
    case 'tabs': return tabsNode(n, c, kept)
    case 'link': return el('p', { class: 'link' }, el('a', { href: href(n, c), 'data-icon': n.icon }, n.label))
    case 'show': return showNode(n, c, kept)
    case 'form': case 'action': return formNode(n, c, kept)
    case 'collection': return collectionNode(n, c, kept)
    case 'record': return recordNode(n, c, kept)
    case 'content': return contentNode(n, c, kept)
    case 'metric': return metricNode(n, c, kept)
    case 'embed': return embedNode(n, c, kept)
  }
  return note(`The shell doesn't draw a ${n.t}.`)
}

// A command of an entry, a record or the view: a button or a link as it is, a form opened where it stands.
function command(n, c, kept) {
  if (n.t !== 'form' || !n.entries.length) return node(n, c, kept)
  const d = el('details', { class: 'command' }, el('summary', {}, n.label))
  d.addEventListener('toggle', () => d.append(formNode(n, c, kept)), { once: true })
  return d
}
const commandRow = (nodes, c, kept) => nodes.length > 0 && el('div', { class: 'acts' }, nodes.map((n) => command(n, c, kept)))

const NAMES = { info: 'Note', positive: 'Success', caution: 'Warning', critical: 'Error' } // a tone is said in words, never by its colour alone
function noticeNode(n) {
  return el('div', { class: 'notice tone-' + n.tone, role: n.tone === 'critical' ? 'alert' : 'status' },
    el('p', {}, NAMES[n.tone] && el('span', { class: 'kind' }, NAMES[n.tone]), n.title && el('b', {}, n.title)), n.text && el('p', {}, n.text))
}

// Tabs that follow the pattern: arrows, Home and End move between them, and a panel is drawn when it is first shown.
function tabsNode(n, c, kept) {
  const id = 't' + ++uid
  const tabs = n.tabs.map((t, i) => ({
    t, mounted: false,
    tab: el('button', { type: 'button', role: 'tab', id: `${id}-${i}`, 'aria-controls': `${id}-p${i}`, onclick: () => pick(i), onkeydown: (ev) => keys(ev, i) }, t.title ?? `Tab ${i + 1}`),
    panel: el('div', { role: 'tabpanel', id: `${id}-p${i}`, 'aria-labelledby': `${id}-${i}`, tabindex: 0, hidden: true }),
  }))
  const pick = (i, focus) => {
    tabs.forEach((x, j) => {
      x.tab.setAttribute('aria-selected', String(j === i))
      x.tab.tabIndex = j === i ? 0 : -1
      x.panel.hidden = j !== i
    })
    const x = tabs[i]
    if (!x.mounted) {
      x.mounted = true
      put(x.panel, x.t.summary && el('p', { class: 'doc' }, x.t.summary))
      mount(x.t.body, x.panel, c, kept)
    }
    if (focus) x.tab.focus()
  }
  const keys = (ev, i) => {
    const to = { ArrowRight: (i + 1) % tabs.length, ArrowLeft: (i + tabs.length - 1) % tabs.length, Home: 0, End: tabs.length - 1 }[ev.key]
    if (to === undefined) return
    ev.preventDefault()
    pick(to, true)
  }
  pick(0)
  return el('div', { class: 'tabset' }, el('div', { role: 'tablist' }, tabs.map((x) => x.tab)), tabs.map((x) => x.panel))
}

// -- Values and errors.

function tree(t) {
  const empty = (what) => el('span', { class: 'note' }, what)
  switch (t.k) {
    case 'text': return t.tone ? chip({ text: t.v, tone: t.tone }) : el('span', {}, t.v)
    case 'time': return stamp(t.v)
    case 'content': return body(t.c)
    case 'fields': return el('dl', {}, t.f.flatMap(([k, v]) => [el('dt', {}, k), el('dd', {}, tree(v))]))
    case 'list': return t.items.length ? el('ul', {}, t.items.map((x) => el('li', {}, tree(x)))) : empty('No items')
    case 'table': return t.rows.length ? table(t.head, t.rows.map((cells) => ({ cells }))) : empty('No items')
    case 'map': return t.entries.length ? el('dl', {}, t.entries.flatMap(([k, v]) => [el('dt', {}, tree(k)), el('dd', {}, tree(v))])) : empty('No entries')
    case 'variant': return el('span', { class: 'variant' }, t.tone ? chip({ text: t.title, tone: t.tone }) : el('b', {}, t.title), tree(t.v))
    case 'ref': return el('a', { href: hashOf(t.to), class: 'ref' }, t.v)
    case 'bytes': return el('span', { class: 'bytes' }, el(t.v.includes('\n') ? 'pre' : 'code', {}, t.v), ' ', el('small', { class: 'sub' }, amount('By', t.size)), ' ',
      el('button', { type: 'button', class: 'copy', onclick: () => navigator.clipboard?.writeText(t.v) }, 'Copy'))
  }
  return null
}

// -- Content by media type (sparrow.views.descriptions.media_types).

// A body: CommonMark as its blocks, HTML with its scripts, styles, frames and forms removed, text with its lines, an image, and any other as its size and a way to save it.
function body(b) {
  switch (b.kind) {
    case 'markdown': return el('div', { class: 'content md' }, b.text ? markdown(b.text).map(block) : null)
    case 'html': return el('div', { class: 'content html' }, clean(b.text))
    case 'text': return el('pre', { class: 'content' }, b.text)
    case 'image': return el('img', { class: 'content', src: b.src, alt: 'Image', loading: 'lazy' })
  }
  return el('p', { class: 'content' }, `${b.type}, ${amount('By', b.size)} `, el('button', { type: 'button', onclick: () => save(b) }, 'Save'))
}

function save(b, name = 'content') {
  const data = b.bytes ? (typeof b.data === 'string' ? fromBase64(b.data) : b.data) : b.data
  const a = el('a', { href: URL.createObjectURL(new Blob([data], { type: b.type })), download: name })
  a.click()
  URL.revokeObjectURL(a.href)
}

const inline = (cs) => cs.map((x) => {
  switch (x.t) {
    case 'text': return x.text
    case 'em': case 'strong': case 'del': return el(x.t, {}, inline(x.c))
    case 'code': return el('code', {}, x.text)
    case 'br': return el('br')
    case 'a': return el('a', { href: x.href, title: x.title, target: '_blank', rel: 'noopener noreferrer' }, inline(x.c)) // links open outside the shell
    case 'img': return el('img', { src: x.src, alt: x.alt, title: x.title, loading: 'lazy' })
  }
  return null
})

function block(b) {
  switch (b.t) {
    case 'p': return el('p', {}, inline(b.c))
    case 'h': return el('h' + Math.min(b.level + 2, 6), {}, inline(b.c)) // below the page's own headings
    case 'ul': case 'ol': return el(b.t, { start: b.t === 'ol' ? b.start : undefined, class: b.tight ? 'tight' : undefined }, b.items.map((it) => el('li', {}, it.map(block))))
    case 'quote': return el('blockquote', {}, b.c.map(block))
    case 'code': return el('pre', {}, el('code', { 'data-lang': b.lang }, b.text))
    case 'hr': return el('hr')
  }
  return null
}

// HTML kept by an allowlist: these elements stay, the rest leave their text behind, and the ones that act or load are dropped whole. Only the attributes below stay, links and images only if safe.
const KEEP = new Set('a abbr b blockquote br caption code dd del details div dl dt em figcaption figure h1 h2 h3 h4 h5 h6 hr i img ins kbd li mark ol p pre s small span strong sub summary sup table tbody td tfoot th thead time tr u ul'.split(' '))
const DROP = new Set('applet audio base canvas embed form frame frameset head iframe input link math meta noscript object script select style svg template textarea title video button'.split(' '))
function clean(html) {
  const out = document.createDocumentFragment()
  const walk = (from, to) => {
    for (const n of from.childNodes) {
      if (n.nodeType === Node.TEXT_NODE) to.append(n.data)
      else if (n.nodeType === Node.ELEMENT_NODE && !DROP.has(n.localName)) {
        if (!KEEP.has(n.localName)) {
          walk(n, to)
          continue
        }
        const attr = (k) => n.getAttribute(k) ?? undefined
        const a = { title: attr('title') }
        if (n.localName === 'a') Object.assign(a, { href: safeUrl(attr('href') ?? ''), target: '_blank', rel: 'noopener noreferrer' })
        if (n.localName === 'img') Object.assign(a, { src: safeUrl(attr('src') ?? '', true), alt: attr('alt') ?? '' })
        if (n.localName === 'td' || n.localName === 'th') Object.assign(a, { colspan: attr('colspan'), rowspan: attr('rowspan') })
        if (n.localName === 'img' && !a.src) continue
        const e = el(n.localName, a)
        walk(n, e)
        to.append(e)
      }
    }
  }
  walk(new DOMParser().parseFromString(html, 'text/html').body, out)
  return out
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

function failure(f, e, retry) {
  const again = retry && el('button', { type: 'button', onclick: retry }, 'Try again')
  if (!e.problem) return el('div', { class: 'error', role: 'alert' }, el('p', {}, e.message), again)
  const p = problem(model, f, e.problem)
  return el('div', { class: 'error', role: 'alert' },
    el('p', {}, el('b', {}, p.title), ' ', el('code', {}, [p.status, p.code].filter(Boolean).join(' '))),
    p.detail && el('p', {}, p.detail),
    p.details && el('div', {}, el('b', {}, p.details.title), tree(p.details.tree)),
    again)
}

// -- What a call answers.

// A node that shows what its call answers, or its item at hand: `one` draws a result into a box, `many` the items of a stream (the latest wins, by default). The call is made again when a form of the view succeeds.
function sourced(n, c, cls, one, many = async (box, items) => { for await (const x of items) { const next = el('div'); one(next, x); box.replaceChildren(...next.childNodes) } }) {
  const box = el('div')
  const status = el('div', { class: 'status' })
  const run = async () => {
    if (!box.hasChildNodes()) status.replaceChildren(note('Loading...', 'busy'))
    try {
      const out = n.me ? await call(n.me, n.input, c.abort.signal, true) : n.value
      if (!n.me?.outStream) {
        const next = el('div')
        one(next, out)
        box.replaceChildren(...next.childNodes)
        return status.replaceChildren()
      }
      box.replaceChildren()
      status.replaceChildren(live())
      await many(box, out)
      status.replaceChildren(note('The stream ended.'))
    } catch (e) {
      if (e.name !== 'AbortError') status.replaceChildren(failure(n.f, e, run))
    }
  }
  if (reloadable(n)) c.shows.push(run)
  run()
  return el('div', { class: cls }, status, box)
}

// The items of a stream drawn into a box as they arrive.
const stream = (box, items, n, schema, display, c, kept) =>
  follow(box, items, display, (x) => keyed(model, schema, x, display), () => el('div'),
    (into, x) => blocks(into, present(model, n.f, schema, x, display, n.at), c, kept), () => note('Nothing to show.'))

const showNode = (n, c, kept) =>
  sourced(n, c, 'show', (box, out) => blocks(box, present(model, n.f, n.schema, out, n.display, n.at), c, kept), (box, items) => stream(box, items, n, n.schema, n.display, c, kept))

const metricNode = (n, c) =>
  sourced(n, c, 'metric-box', (box, out) => {
    const v = metricOf(model, n, out)
    box.append(v ? el('div', { class: 'metric' }, el('span', { class: 'label' }, v.label), el('strong', { class: v.tone && 'tone-' + v.tone, title: v.tone }, v.text),
      v.share !== undefined && el('meter', { min: 0, max: 1, value: v.share, 'aria-label': v.label })) : note('No ' + n.label.toLowerCase() + '.'))
  })

// A content: its body by media type, and its commands. The items of a stream add to the text.
function contentNode(n, c, kept) {
  const draw = (box, b) => add(box, b ? [body(b), commandRow(b.actions, c, kept)] : note('Nothing to show.'))
  return sourced(n, c, 'content-box', (box, out) => draw(box, contentOf(model, n, out)), async (box, items) => {
    let text = ''
    onReopen(items, () => (text = ''))
    for await (const x of items) {
      const b = contentOf(model, n, x)
      const more = b && 'text' in b
      if (more) text += b.text
      const next = el('div')
      draw(next, more ? { ...b, text } : b)
      box.replaceChildren(...next.childNodes)
    }
  })
}

// A record: its heading, its fields in groups, each by what it is for, and its commands.
function recordNode(n, c, kept) {
  const value = (f) => {
    switch (f.kind) {
      case 'url': return el('a', { href: f.href, target: '_blank', rel: 'noopener noreferrer' }, f.value)
      case 'image': return el('img', { class: 'thumb', src: f.src, alt: f.label, loading: 'lazy' })
      case 'id': return el('code', {}, f.text)
      case 'ref': return el('a', { href: href(f.link, c) }, f.text)
      case 'badge': return chip(f.badge)
      default: return tree(f.tree)
    }
  }
  const fields = (fs) => {
    const out = []
    let dl
    for (const f of fs) {
      if (f.node) {
        dl = null
        out.push(el('section', { class: 'wide' }, el('h4', {}, f.label), node(f.node, c, kept)))
      } else {
        if (!dl) out.push((dl = el('dl')))
        dl.append(el('dt', {}, f.label), el('dd', {}, value(f)))
      }
    }
    return out
  }
  return sourced(n, c, 'record', (box, out) => {
    const r = recordOf(model, n, out)
    if (!r) return box.append(note('Nothing to show.'))
    const h = r.heading
    add(box,
      el('div', { class: 'heading' }, h.image && el('img', { class: 'thumb', src: h.image, alt: '', loading: 'lazy' }),
        el('div', {}, el('h2', {}, h.title ?? ''), h.subtitle && el('p', { class: 'sub' }, h.subtitle),
          el('div', { class: 'meta' }, h.status && chip(h.status), (h.badges ?? []).map(chip), h.person && el('span', {}, h.person), h.time && stamp(h.time)))),
      ...r.groups.map((g) => el('section', {}, g.title && el('h3', { class: 'group' }, g.title), fields(g.fields))),
      commandRow(r.actions, c, kept))
  })
}

// -- Collections.

// The entries of a collection: from its call (a stream's as they come, to `each`) or from the item at hand; `more` is the token of the next page. `start` holds those of the pages before.
async function entriesFrom(n, signal, { ask, start = [], each } = {}) {
  if (!n.me) return { entries: entriesOf(model, n) }
  const out = await call(n.me, inputOf(model, n, ask), signal, true)
  if (!n.me.outStream) return { entries: keep(model, n, start, out), more: nextToken(model, n, out) }
  let entries = start
  onReopen(out, () => { if (!n.key) entries = start }) // a stream that opens again says what there is anew
  for await (const x of out) each?.((entries = keep(model, n, entries, x)))
  return { entries }
}

// An entry: its image, its title (a link where it opens a view), its badges, subtitle, summary, time and person, and its commands.
function entryNode(e, n, c, kept, time = true) {
  const open = e.open?.t === 'link' && href(e.open, c)
  const title = el('span', { class: 'title' }, e.title)
  return el('div', { class: 'entry' },
    e.image && el('img', { class: 'thumb', src: e.image, alt: '', loading: 'lazy' }),
    el('div', { class: 'main' },
      el('div', { class: 'line' }, open ? el('a', { href: open }, title) : title, e.status && chip(e.status), (e.badges ?? []).map(chip), e.subtitle && el('span', { class: 'sub' }, e.subtitle)),
      e.summary && el('p', { class: 'summary' }, e.summary),
      (e.person || (time && e.time)) && el('div', { class: 'meta' }, e.person && el('span', {}, e.person), time && e.time && stamp(e.time)),
      e.open?.t === 'note' && note(e.open.text)),
    commandRow(e.actions, c, kept))
}

// The entries in the layout of the collection; one without columns can't be a table, and a layout it doesn't know is a list.
function layout(n, es, c, kept) {
  if (!es.length) return note(n.empty ?? 'Nothing here yet.')
  const one = (e, time) => entryNode(e, n, c, kept, time)
  const branch = (nodes) => el('ul', { class: 'entries tree' }, nodes.map((x) => el('li', {}, one(x.entry), x.children.length > 0 && branch(x.children))))
  if (n.layout === 'table' && n.columns.length) {
    const opens = (e, x) => (e.open?.t === 'link' ? el('a', { href: href(e.open, c) }, x) : x)
    const acts = es.some((e) => e.actions.length)
    return el('table', { class: 'entries' },
      el('thead', {}, el('tr', {}, n.columns.map((col) => el('th', { scope: 'col' }, col.title)), acts && el('th', { scope: 'col' }, 'Actions'))),
      el('tbody', {}, es.map((e) => el('tr', {}, e.cells.map((x, i) => el('td', {}, i ? tree(x) : opens(e, tree(x)))), acts && el('td', { class: 'acts' }, e.actions.map((a) => command(a, c, kept)))))))
  }
  switch (n.layout) {
    case 'tree': return branch(nest(es))
    case 'timeline': return el('ol', { class: 'entries timeline' }, along(es).map((e) => el('li', {}, e.time ? stamp(e.time) : el('span', { class: 'note' }, 'No time'), one(e, false))))
    case 'board': return el('div', { class: 'board' }, lanes(n, es).map((l) => el('section', { class: 'lane', 'aria-label': l.text ?? 'Other' }, el('h3', {}, l.text ? chip(l) : 'Other'), el('ul', {}, l.entries.map((e) => el('li', { class: 'card' }, one({ ...e, status: e.status?.text === e.group?.text ? undefined : e.status })))))))
    case 'log': return el('ol', { class: 'entries log' }, es.map((e) => el('li', {}, one(e))))
  }
  return el('ul', { class: 'entries ' + (n.layout === 'grid' ? 'grid' : 'list') }, es.map((e) => el('li', {}, one(e))))
}

// A collection: its entries in its layout, a search box, its filters (it makes no call while a required one is empty), a way to add one and to get more of them.
function collectionNode(n, c, kept) {
  let es = []
  let token
  let query = ''
  let gen = 0
  let timer
  let frame = false
  const list = el('div', { class: 'list-box' })
  const status = el('div', { class: 'status', 'aria-live': 'polite' })
  const more = el('button', { type: 'button', class: 'more', hidden: true, onclick: () => run(token) }, 'More')
  const draw = () => {
    const log = n.layout === 'log' && list.scrollHeight - list.scrollTop - list.clientHeight < 40 // a log follows its end where it is read
    put(list, layout(n, es, c, kept))
    more.hidden = token === undefined
    if (log) list.scrollTop = list.scrollHeight
  }
  // The values of its filters stay while the facet's page is open (filters_kept).
  const keptAs = JSON.stringify([n.me?.id, n.path, n.filters.map((e) => e.name)])
  const was = (c.filtered ??= new Map()).get(keptAs) ?? {}
  const rows = n.filters.map((e) => [e, row(e.label, e.help, entry(e.schema, was[e.name], e.required, { ...e, f: n.f }), e.required, was[e.name] !== undefined)])
  const read = () => Object.fromEntries(rows.map(([e, r]) => [e.name, r.get()]))
  const run = async (next) => {
    const mine = ++gen
    let filters
    try {
      filters = read()
    } catch (e) {
      return status.replaceChildren(el('p', { class: 'error', role: 'alert' }, e.message))
    }
    c.filtered.set(keptAs, filters)
    const empty = emptyFilters(n, filters)
    if (empty.length) {
      es = []
      token = undefined
      put(list)
      more.hidden = true
      return status.replaceChildren(note('Set ' + empty.map((e) => e.label).join(', ') + ' to list.'))
    }
    more.disabled = true
    if (n.stream) status.replaceChildren(live())
    else if (!list.hasChildNodes()) status.replaceChildren(note('Loading...', 'busy'))
    try {
      const r = await entriesFrom(n, c.abort.signal, {
        ask: { query, token: next, filters }, start: next !== undefined ? es : [],
        each: (x) => {
          if (mine !== gen) return
          es = x
          if (!frame) requestAnimationFrame(() => { frame = false; draw() }) // a stream draws once for the items that come together
          frame = true
        },
      })
      if (mine !== gen) return
      es = r.entries
      token = r.more
      draw()
      put(status, n.stream && note('The stream ended.'))
    } catch (e) {
      if (mine === gen && e.name !== 'AbortError') status.replaceChildren(failure(n.f, e, () => run(next)))
    } finally {
      more.disabled = false
    }
  }
  const search = n.query && n.me && el('input', { type: 'search', class: 'search', placeholder: 'Search', 'aria-label': 'Search', autocomplete: 'off',
    oninput: (ev) => { clearTimeout(timer); timer = setTimeout(() => { query = ev.target.value.trim(); run() }, 250) } })
  // The required filters are a form at its head, which lists when it is sent; the others list as they change (collection_filters).
  const heads = rows.filter(([e]) => e.head)
  const head = heads.length > 0 && el('form', { class: 'filters head', 'aria-label': 'List', onsubmit: (ev) => { ev.preventDefault(); run() } },
    heads.map(([, r]) => r.el), el('button', { type: 'submit', class: 'primary' }, 'List'))
  const live = rows.filter(([e]) => !e.head)
  const filtered = live.length > 0 && el('div', { class: 'filters' }, live.map(([, r]) => r.el))
  if (filtered) for (const type of ['input', 'change']) filtered.addEventListener(type, () => { clearTimeout(timer); timer = setTimeout(() => run(), 250) })
  if (reloadable(n)) c.shows.push(() => run())
  run()
  return el('div', { class: 'collection', 'data-layout': n.layout },
    head, filtered,
    (search || n.add) && el('div', { class: 'tools' }, search, n.add && (n.add.t === 'note' ? note(n.add.text) : command(n.add, c, kept))),
    status, list, more)
}

// -- Code assets (sparrow.views.code).

const APPROVE = 'sparrow.code.approve'
const APPROVED = 'sparrow.code.approved'
const stored = (key, or) => { try { return JSON.parse(localStorage.getItem(key)) ?? or } catch { return or } }
const closeEmbeds = (c) => c.closers.splice(0).forEach((close) => close())

// Whether to run an asset: by the setting and the hashes approved for this hub, else the person's answer (approval.ask_first, approve_setting).
let asking = Promise.resolve()
const approved = (f, e) => (asking = asking.then(async () => {
  const all = stored(APPROVED, {})
  const mine = all[location.origin] ?? []
  const how = approval(localStorage.getItem(APPROVE) ?? 'ask', mine, e)
  if (how !== 'ask') return how === 'yes'
  const d = $('approve')
  d.querySelector('p').textContent = question(f, e, location.origin)
  d.returnValue = ''
  const answer = await new Promise((done) => {
    d.addEventListener('close', () => done(d.returnValue), { once: true })
    d.showModal()
  })
  if (answer === 'always') localStorage.setItem(APPROVE, 'always')
  if (answer === 'run') localStorage.setItem(APPROVED, JSON.stringify({ ...all, [location.origin]: [...mine, e.hash] }))
  return answer === 'run' || answer === 'always'
}))

// The asset's bytes, as the hub lists them (using assets).
async function fetchAsset(e) {
  const res = await authorized(() => fetch('/sparrow/assets/' + e.hash, { headers: { Authorization: 'Bearer ' + token } }))
  if (!res.ok) throw new Error(res.statusText || `the hub answered ${res.status}`)
  const bytes = new Uint8Array(await res.arrayBuffer())
  if (!(await matches(e, bytes))) throw new Error('its bytes are not the ones listed')
  return new TextDecoder().decode(bytes)
}

const dark = matchMedia('(prefers-color-scheme: dark)')
const more = matchMedia('(prefers-contrast: more)')
function theme() {
  const s = getComputedStyle(document.documentElement)
  const v = (name) => s.getPropertyValue(name).trim()
  return {
    kind: more.matches ? 'contrast' : dark.matches ? 'dark' : 'light',
    tokens: { background: v('--bg'), foreground: v('--text'), muted: v('--muted'), accent: v('--accent'), border: v('--line'), danger: v('--error'), warning: v('--warn'), success: v('--ok'), font: s.fontFamily, mono: 'ui-monospace, monospace' },
  }
}

function toast(text, tone) {
  const t = el('div', { class: 'toast notice tone-' + (NAMES[tone] ? tone : 'info'), role: tone === 'critical' ? 'alert' : 'status' }, el('p', {}, text))
  document.body.append(t)
  setTimeout(() => t.remove(), 6000)
}

// An embed: its web asset in a frame of its own, once approved; its fallback otherwise (draw_embed, embed_fallback, embed_size).
function embedNode(n, c, kept) {
  const box = el('div', { class: 'embed' })
  const f = model.facets[c.listed]
  const fallback = (why) => put(box, why && note(why), mount(n.fallback, el('div'), c, kept))
  const state = `sparrow.code.state:${location.origin}:${c.listed}:${n.asset?.name ?? ''}`
  let closed = false
  c.closers.push(() => { closed = true })
  ;(async () => {
    if (!n.asset || !(await approved(f, n.asset))) return fallback()
    let html
    try { html = await fetchAsset(n.asset) } catch (e) { return fallback(`The code ${n.web} could not be run: ${e.message}`) }
    if (closed) return
    const frame = el('iframe', { sandbox: 'allow-scripts allow-forms allow-popups allow-modals', srcdoc: html, title: n.web })
    if (!c.fills) frame.style.height = (n.height ?? 300) + 'px'
    const host = {
      context: () => ({ host: 'web', hub: location.origin, facet: c.listed, view: c.view ?? '', input: n.input, item: n.item, theme: theme() }),
      call(facet, method, input, signal) {
        const { me, code, detail } = methodNamed(model.facets[facet ?? c.listed], method)
        if (!me) throw new Problem({ status: code === 'not_found' ? 404 : 400, code, detail })
        return call(me, input, signal) // as the person's own calls are made (calls_as_the_person)
      },
      async stream(facet, method, input, sink, signal) {
        const { hub, openChannel } = await connection()
        return openChannel(await hub.waitReady({ signal }), facet ?? c.listed, method, input, sink, signal)
      },
      open: (t) => go({ facet: t.facet ?? c.listed, view: t.view, input: t.input === undefined ? undefined : { value: t.input } }),
      notify: (t) => toast(t.text, t.tone),
      getState: () => stored(state, null),
      setState: (v) => localStorage.setItem(state, JSON.stringify(v)),
      resize: (h) => { if (!c.fills) frame.style.height = h + 'px' },
    }
    const b = bridge(host, (m) => frame.contentWindow?.postMessage(m, '*'))
    const onMessage = (ev) => ev.source === frame.contentWindow && b.receive(ev.data)
    const onTheme = () => b.event('theme', theme())
    addEventListener('message', onMessage)
    dark.addEventListener('change', onTheme)
    more.addEventListener('change', onTheme)
    c.closers.push(() => {
      removeEventListener('message', onMessage)
      dark.removeEventListener('change', onTheme)
      more.removeEventListener('change', onTheme)
      b.close()
    })
    put(box, frame)
  })()
  return box
}

// -- Forms and actions (sparrow.views.rendering.calls).

// A confirmation, in a dialog: whether the person agreed. A destructive one starts on Cancel.
function ask(question, label, destructive) {
  const d = $('ask')
  d.querySelector('p').textContent = question
  const ok = d.querySelector('[value=ok]')
  ok.textContent = label
  ok.className = destructive ? 'destructive' : ''
  d.returnValue = ''
  return new Promise((done) => {
    d.addEventListener('close', () => done(d.returnValue === 'ok'), { once: true })
    d.showModal()
    if (destructive) d.querySelector('[value=cancel]').focus()
  })
}

function formNode(n, c, kept) {
  const mine = n.t === 'form' && !n.at.item // a form of an entry or a record is drawn again at each reload, and is not carried over
  const old = mine ? kept.find((x) => x.id === n.me.id && !x.taken) : undefined
  if (old) old.taken = true
  let rows = []
  const fields = el('div', { class: 'fields' })
  const build = (start) => {
    rows = n.entries.map((e) => {
      const was = old?.values[e.name] ?? start[e.name]
      return { name: e.name, row: row(e.label, e.help, entry(e.schema, was, e.required, { ...e, f: n.f }), e.required, was !== undefined) }
    })
    fields.replaceChildren(...rows.map((r) => r.row.el))
  }
  const read = () => Object.fromEntries(rows.map((r) => [r.name, r.row.get()]))
  if (mine) c.forms.push({ id: n.me.id, read })
  const out = el('div', { class: 'out', 'aria-live': 'polite' })
  const button = el('button', { type: 'submit', class: n.intent, 'data-icon': n.icon }, n.label)
  const box = el('form', { novalidate: true, class: n.t, 'aria-label': n.label }, fields, button, out)
  if (n.load) {
    fields.append(note('Loading...', 'busy'))
    button.disabled = true // what it starts with comes first
    call(n.load.me, n.load.input, c.abort.signal).then((r) => {
      build(startValues(model, n, { schema: n.load.me.output, value: r }))
      button.disabled = false
    }, (e) => {
      if (e.name !== 'AbortError') put(fields, failure(n.f, e))
    })
  } else {
    build(n.start ?? {})
  }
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
    if (n.confirm && !(await ask(n.confirm, n.label, n.intent === 'destructive'))) return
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
      } else if (n.me.download) { // offered to save, with the rest of a struct drawn and no view opened (downloads)
        const name = fileName(n.me, result.type)
        if (result.bytes) save({ type: result.type, bytes: true, data: result.bytes }, name)
        out.append(el('p', { class: 'ok' }, result.bytes ? `Saved ${name}, ${amount('By', result.bytes.length)}.` : 'It gave no file.'))
        if (result.rest !== undefined) blocks(out, present(model, n.f, n.me.output, result.rest, n.result, n.at), c, kept)
      } else if (n.then) {
        const l = thenLink(model, n, result)
        return l.t === 'link' ? go({ facet: l.facet ?? c.listed, view: l.view, input: l.input }) : out.append(note(l.text))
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

// A labelled entry, with its help, a mark where it is required, and a way to leave it unset where it is optional.
function row(label, help, e, required, on) {
  const id = 'e' + ++uid
  if (e.control) e.control.id = id
  const wrap = required ? e.el : el('fieldset', { class: 'bare', disabled: !on }, e.el)
  const use = !required && el('input', { type: 'checkbox', checked: on, 'aria-label': 'Set ' + label, onchange: (ev) => (wrap.disabled = !ev.target.checked) })
  const text = el(e.control ? 'label' : 'span', { class: 'label', ...(e.control && { for: id }) }, label, required && el('b', { class: 'req', title: 'Required' }, '*'))
  return { el: el('div', { class: 'row' }, el('div', { class: 'head' }, use, text), help && el('small', { class: 'help' }, help), wrap), get: () => (required || use.checked ? e.get() : undefined) }
}

const TYPES = { email: 'email', uri: 'url' }
const HINTS = { time: '12:30:00Z', 'date-time': '2026-01-31T12:30:00Z' }
const field = (node, get, control) => ({ el: node, get, control })

// An entry that takes the values of a type, and returns them as JSON (undefined where unset). `how` is the form's entry: its control, the options of a choice, and the facet `f` whose keys an entry inside it may offer (key_options).
function entry(s, init, required = true, how = {}) {
  const u = shape(model, s)
  if (how.options?.t === 'collection') return choice(how.options, init, kind(u) === 'list')
  const look = how.lookup ?? (how.f && lookupOf(model, how.f, s))
  if (look) return lookup(u, look, init, required)
  const inner = { f: how.f }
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
    case 'text': return text(u, how.control ?? controlOf(model, s), init, required)
    case 'bytes': return bytes(u, how.control ?? controlOf(model, s), init, required)
    case 'struct': {
      const rows = members(model, u).map(([name, , c]) => [name, row(title(c, name), helpOf(c), entry(c, init?.[name], u.required.includes(name), inner), u.required.includes(name), init?.[name] !== undefined)])
      return field(el('fieldset', {}, rows.map((r) => r[1].el)), () => Object.fromEntries(rows.map(([n, r]) => [n, r.get()]).filter((x) => x[1] !== undefined)))
    }
    case 'union': {
      const ms = members(model, u)
      const sel = el('select', { 'aria-label': 'Variant' }, ms.map(([n, , c]) => el('option', { value: n, selected: n in (init ?? {}) }, title(c, n))))
      const holder = el('div')
      let sub
      const pick = () => {
        const [, , c] = ms.find((x) => x[0] === sel.value)
        sub = entry(c, init?.[sel.value], true, inner)
        put(holder, helpOf(c) && el('small', { class: 'help' }, helpOf(c)), sub.el)
      }
      sel.addEventListener('change', () => { init = undefined; pick() })
      pick()
      return field(el('div', { class: 'union' }, sel, holder), () => ({ [sel.value]: sub.get() }))
    }
    case 'list': {
      const m = many(init ?? [], (v) => entry(itemsOf(model, s), v, true, inner), u.maxItems)
      return field(m.el, m.get)
    }
    case 'map': {
      const pair = !!u.items
      const [ks, vs] = pair ? u.items.prefixItems : [{ type: 'string' }, u.additionalProperties]
      const m = many(pair ? init ?? [] : Object.entries(init ?? {}), ([a, b] = []) => {
        const x = entry(ks, a, true, inner)
        const y = entry(vs, b, true, inner)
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

// Text by its control: a line, lines, Markdown, code, a secret, a date, a time of day or a moment (which is asked in the person's zone and sent as UTC).
function text(u, control, init, required) {
  const unset = (v) => (v === '' && !required ? undefined : v)
  const lens = { minLength: u.minLength, maxLength: u.maxLength }
  if (['multiline', 'markdown', 'code'].includes(control)) {
    const t = el('textarea', { ...lens, rows: control === 'multiline' ? 4 : 8, class: control, spellcheck: control !== 'code', placeholder: control === 'markdown' ? 'Markdown' : undefined, value: init ?? '' })
    return field(t, () => unset(t.value), t)
  }
  if (control === 'date') {
    const i = el('input', { type: 'date', value: init ?? '' })
    return field(i, () => unset(i.value), i)
  }
  if (control === 'time') {
    const zone = /(z|[+-]\d\d:\d\d)$/i.exec(init ?? '')?.[0] ?? 'Z'
    const i = el('input', { type: 'time', step: 1, title: 'Time zone ' + zone, value: init?.slice(0, 8) ?? '' })
    return field(i, () => (i.value ? (i.value.length === 5 ? i.value + ':00' : i.value) + zone : unset('')), i)
  }
  if (control === 'date_time') {
    const d = new Date(init ?? NaN)
    const i = el('input', { type: 'datetime-local', step: 1, value: Number.isNaN(+d) ? '' : new Date(d - d.getTimezoneOffset() * 6e4).toISOString().slice(0, 19) })
    return field(i, () => (i.value ? new Date(i.value).toISOString() : unset('')), i)
  }
  const secret = control === 'secret'
  const i = el('input', { ...lens, type: secret ? 'password' : TYPES[u.format] ?? 'text', autocomplete: secret ? 'new-password' : undefined, placeholder: HINTS[u.format], value: secret ? '' : init ?? '' })
  return field(i, () => unset(i.value), i)
}

// A file: its bytes as base64, read when it is chosen; one that is set stays unless another is chosen.
function file(init) {
  let data = init
  let reading = false
  const i = el('input', { type: 'file' })
  i.addEventListener('change', () => {
    const f = i.files[0]
    data = f ? undefined : init
    if (!f) return
    reading = true
    const r = new FileReader()
    r.onloadend = () => { reading = false; data = r.result?.slice(r.result.indexOf(',') + 1) }
    r.readAsDataURL(f)
  })
  return field(el('span', {}, i, init !== undefined && el('small', { class: 'help' }, 'One is set. Choose another to replace it.')), () => {
    if (reading) throw new Error('The file is still being read.')
    return data
  }, i)
}

// Bytes, asked as a file, as hexadecimal digits or as text, sent as their UTF-8; a person may choose a file for any of them (bytes_controls).
function bytes(u, control, init, required) {
  const holder = el('span', { class: 'bytes-entry' })
  let cur
  const decode = (b64) => new TextDecoder().decode(fromBase64(b64))
  const pick = (how) => {
    if (how === 'file') cur = file(init)
    else if (how === 'hex') {
      const i = el('input', { type: 'text', class: 'hex', spellcheck: false, placeholder: 'Hexadecimal digits', value: init === undefined ? '' : toHex(fromBase64(init)) })
      cur = field(i, () => {
        if (!i.value.trim()) return required ? '' : undefined
        const b = fromHex(i.value)
        if (!b) throw new Error('Enter hexadecimal digits, two for each byte.')
        return toBase64(b)
      }, i)
    } else {
      const t = text({}, how, init === undefined ? undefined : decode(init), required)
      cur = field(t.el, () => {
        const v = t.get()
        return v === undefined ? undefined : toBase64(new TextEncoder().encode(v))
      }, t.control)
    }
    put(holder, cur.el, how !== 'file' && el('button', { type: 'button', class: 'link', onclick: () => pick('file') }, 'Use a file'))
  }
  pick(control ?? 'file')
  return field(holder, () => cur.get(), holder.querySelector('input, textarea') ?? undefined)
}

// A key, typed, or picked among the things of the facet that keeps them, which are read when the person turns to the entry and, where their collection has a search, again as the person types (key_options).
function lookup(u, how, init, required) {
  const id = 'k' + ++uid
  const list = el('datalist', { id })
  const number = kind(u) === 'number'
  const i = el('input', { type: number ? 'number' : 'text', autocomplete: 'off', value: init ?? '' })
  i.setAttribute('list', id)
  let found
  let timer
  const load = async (query) => {
    found ??= Promise.all(how.targets.map((t) => mainView(t.facet).then((v) => lookupIn(model, t, v))))
    const cs = await found
    const each = await Promise.all(cs.map(async (c, i) => (c ? choicesOf((await entriesFrom(c, ctx?.abort.signal, { ask: { query } })).entries, how.targets[i]) : [])))
    list.replaceChildren(...each.flat().map((x) => el('option', { value: String(x.value) }, x.title)))
  }
  let first
  i.addEventListener('focus', () => { first ??= load().catch(() => {}) })
  i.addEventListener('input', () => {
    clearTimeout(timer)
    timer = setTimeout(async () => { if ((await found)?.some((c) => c?.query)) load(i.value.trim()).catch(() => {}) }, 250)
  })
  return field(el('span', {}, i, list), () => (i.value === '' ? (required && !number ? '' : undefined) : number ? Number(i.value) : i.value), i)
}

// One of the things of a collection, by its title; the entry takes the thing's key. For a list, several, whose keys it takes in the order the things came (form_options).
function choice(n, init, several = false) {
  const none = (text) => el('option', { value: '' }, text)
  const sel = el('select', { multiple: several }, several ? [] : none('Loading...'))
  const want = new Set((several ? init ?? [] : init === undefined ? [] : [init]).map((x) => JSON.stringify(x)))
  entriesFrom(n, ctx?.abort.signal).then(({ entries }) => {
    sel.replaceChildren(...(several ? [] : [none('Choose...')]), ...entries.filter((e) => e.key !== undefined).map((e) => el('option', { value: e.key, selected: want.has(e.key) }, e.title)))
  }, (e) => { if (e.name !== 'AbortError') sel.replaceChildren(none("The options can't be loaded: " + (e.problem?.detail ?? e.message))) })
  if (several) return field(sel, () => [...sel.selectedOptions].map((o) => JSON.parse(o.value)), sel)
  return field(sel, () => (sel.value === '' ? undefined : JSON.parse(sel.value)), sel)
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
