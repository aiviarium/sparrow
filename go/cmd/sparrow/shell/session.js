// The shell and browser workbenches use one hub connection, gate and live navigation.
import { authorize, codeGrant, endSession, endpoints, refreshGrant, returned } from './signin.js'
import { describe, downloaded, listed, lostAccess, navigationRoute, openBody, renewing, reopening, request, viewsRoute } from './view.js'
import { index, viewKey } from './nav.js'
import { $, closeOverlays, env, failed, note, put } from './dom.js'
import { entriesFrom } from './data.js'

let host
export let model = null
export let nav = null
let token = ''
let navAbort = null
let navReady = null

class Problem extends Error {
  constructor(p) {
    super(p.detail ?? p.code)
    this.problem = p
  }
}

// -- Calls over the bridge.

async function post(path, body, signal, type = 'application/json', send = fetch) {
  const res = await authorized(() => send(path, { method: 'POST', headers: { Authorization: 'Bearer ' + token, 'Content-Type': type }, body, signal }))
  if (!res.ok) {
    const problem = await res.json().catch(() => ({ code: res.status === 401 ? 'unauthenticated' : 'error', detail: res.statusText }))
    throw new Problem({ ...problem, status: res.status })
  }
  return res
}

async function* lines(res) {
  const dec = new TextDecoder()
  const r = res.body.getReader()
  try {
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
  } finally {
    // A one-shot lookup can leave a stream as soon as its answer arrives.
    await r.cancel().catch(() => {})
  }
}
const item = (x) => {
  if (x?.error) throw new Problem(x.error)
  return x
}

// A call: the result, for a stream an iterator of its items, and for a download its bytes and their type. The stream of a call that a view keeps running (`reopen`: its own, and those of its elements) opens again where it fails for a reason that passes (sparrow.views.rendering.calls.reopen); that of a person's form or action doesn't, for it would make the call again.
async function call(me, input, signal, reopen = false) {
  let used // the token the call was made with, which a stream the hub ends for its expiry names to renew
  const open = async () => {
    const q = request(model, me, typeof reopen === 'function' ? reopen() : input)
    used = token || undefined
    return post(q.path, q.body, signal, q.type, me.outStream ? host.stream : undefined)
  }
  if (me.outStream) {
    const again = renewing(() => used, async (was) => token !== was || (await renew())) // one renewal serves every call refused
    return reopen ? reopening(async () => lines(await open()), { signal, again }) : lines(await open())
  }
  const res = await open()
  if (me.download) return downloaded(me, res.status, res.headers.get('Content-Type'), res.headers.get('Sparrow-Output'), new Uint8Array(await res.arrayBuffer()))
  const text = await res.text()
  return text ? JSON.parse(text) : null
}

async function load(signal) {
  const res = await authorized(() => fetch('/sparrow/openapi.json', { signal, headers: { Authorization: 'Bearer ' + token } }))
  if (!res.ok) throw new Problem({ status: res.status, code: res.status === 401 ? 'unauthenticated' : 'error', detail: res.statusText })
  const doc = await res.json()
  signal?.throwIfAborted()
  env.model = model = describe(doc)
  mains.clear()
}

// A view of a facet, as it is first served, once for each schema: the main view, where an entry finds the things it offers (key_options), and the views that name the nodes.
const mains = new Map()
const mainView = (facet) => servedView(facet, '')
function servedView(facet, name) {
  const k = facet + '\0' + name
  if (!mains.has(k)) {
    mains.set(k, (async () => {
      let route = viewsRoute(model, facet)
      for (;;) {
        const ac = new AbortController()
        try {
          for await (const u of await call(route.me, openBody(route, name, undefined), ac.signal, true)) return u.view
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
  return mains.get(k)
}

// The asset's bytes, as the hub lists them (using assets).
async function fetchAsset(e) {
  const { matches } = await import('./code.js')
  const res = await authorized(() => fetch('/sparrow/assets/' + e.hash, { headers: { Authorization: 'Bearer ' + token } }))
  if (!res.ok) throw new Error(res.statusText || `the hub answered ${res.status}`)
  const bytes = new Uint8Array(await res.arrayBuffer())
  if (!(await matches(e, bytes))) throw new Error('its bytes are not the ones listed')
  return new TextDecoder().decode(bytes)
}

// -- Signing in and out.

// What lives as long as the tab does, so a reload stays signed in: the
// token, and after a sign-in with the issuer its refresh and ID tokens.
export function kept(key, v) {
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

// What the gate says: where the person signs in, and what went wrong.
const say = (text, bad = true) => put($('gate-msg'), text && (bad ? failed(text) : note(text)))

// A sign-in with the issuer leaves for its page, keeping what the return needs.
async function signInWithIssuer() {
  try {
    const { url, pending } = await authorize(issuer, await issuerEndpoints(), here(), location.hash)
    kept('pending', pending)
    location.assign(url)
  } catch (e) {
    say(`The issuer ${issuer.issuer} can't be reached: ${e.message}`)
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
  native ??= import('./native.js').then(({ createHubConnection, openChannel, connectBrowserTransport }) => {
    const hub = createHubConnection({
      baseUrl: location.origin,
      connectTransport: host.transport?.(connectBrowserTransport),
      fetch: (url, init) => authorized(() => fetch(url, { ...init, headers: { ...init?.headers, Authorization: 'Bearer ' + token } })),
    })
    void hub.start()
    return { hub, openChannel }
  })
  return native
}

async function signIn(t) {
  if (token) {
    if (host.beforeSignOut && !await host.beforeSignOut()) return
    forget()
  }
  token = t
  try {
    await load()
  } catch (e) {
    forget()
    say(e.problem?.code === 'unauthenticated' ? "The hub didn't accept the token." : `The hub can't be used: ${e.message}`)
    return
  }
  kept('token', token) // the one the hub took, which a renewal may have replaced
  document.documentElement.dataset.signed = 'pending'
  host.signedIn?.(model)
  say('')
  env.opened = kept('opened:' + location.origin) ?? []
  startNav()
  const current = navAbort
  await navReady
  if (current.signal.aborted) return
  host.route()
  document.documentElement.dataset.signed = 'in'
}

// Signing out forgets the tokens. After a sign-in with the issuer it ends the
// issuer's session too, which sends the person back here.
async function signOut() {
  if (host.beforeSignOut && !await host.beforeSignOut()) return
  const s = kept('session')
  forget('Signed out. Sign in to use the hub.', false)
  const end = s && issuer && endSession(issuer, await issuerEndpoints().catch(() => ({})), s.idToken, here())
  if (end) location.assign(end)
}

function forget(why, bad = true) {
  host.reset()
  kept('opened:' + location.origin, null)
  navAbort?.abort()
  nav = env.nav = null
  model = env.model = null
  token = ''
  native?.then(({ hub }) => hub.stop())
  native = null
  kept('token', null)
  kept('session', null)
  closeOverlays()
  document.documentElement.dataset.signed = 'out'
  if (why) say(why, bad)
}

// A token in the address's fragment signs in, and goes from the address and the history.
function takeToken() {
  const hash = location.hash.slice(1)
  const found = /(^|&|\?)token=([^&]*)/.exec(hash)
  if (!found) return ''
  const rest = hash.replace(found[0], '').replace(/^[&?]/, '')
  history.replaceState(null, '', location.pathname + location.search + (rest ? '#' + rest : ''))
  return decodeURIComponent(found[2])
}

function listen() {
  $('login').addEventListener('submit', (e) => {
    e.preventDefault()
    signIn($('token').value.trim())
    $('token').value = ''
  })
  $('signout')?.addEventListener('click', signOut)
  $('oidc').addEventListener('click', signInWithIssuer)
  addEventListener('hashchange', () => {
    const t = takeToken()
    if (t) signIn(t)
    else if (model) host.route()
  })
}

// The page starts: it offers the issuer's sign-in when the hub names one,
// finishes a sign-in the issuer sends back, or signs in with a token.
async function begin() {
  const auth = await fetch('/sparrow/auth').then((r) => (r.ok ? r.json() : null)).catch(() => null)
  host.hubAvailable?.(auth !== null)
  issuer = auth?.oidc ?? null
  if (issuer) Object.assign($('oidc'), { textContent: `Sign in with ${issuer.id}`, hidden: false })
  const pending = kept('pending')
  const back = returned(location.search, pending)
  if (back) {
    kept('pending', null)
    history.replaceState(null, '', location.pathname + (pending?.place ?? ''))
    if (back.error) return say(back.error)
    try {
      return signIn(await grant(codeGrant(issuer, here(), back.code, pending.verifier)))
    } catch (e) {
      return say(`The issuer gave no token: ${e.message}`)
    }
  }
  const t = takeToken() || kept('token')
  if (t) return signIn(t)
}

// -- The hub's navigation (sparrow.views.navigation.open_navigation): kept open, and the latest drawn.

function startNav() {
  navAbort?.abort()
  const ac = (navAbort = new AbortController())
  let ready
  navReady = new Promise((r) => (ready = r))
  let previous
  const set = (nodes) => {
    const sig = JSON.stringify([nodes, model])
    if (previous === sig) return
    if (previous) {
      host.invalidated()
      kept('opened:' + location.origin, null)
    }
    const changed = !!previous
    previous = sig
    nav = env.nav = index(nodes.filter((n) => model?.facets[n.facet])) // a node whose facet isn't here doesn't resolve
    nameNodes(nav.all)
    ready()
    if (changed) host.route()
  }
  ;(async () => {
    try {
      const me = navigationRoute(model)
      if (!me) return
      for await (const u of await call(me, {}, ac.signal, true)) {
        if (ac.signal.aborted) return
        if (nav) await load(ac.signal)
        set(u.nodes ?? [])
      }
    } catch (e) {
      if (!ac.signal.aborted) {
        if (lostAccess(e.problem)) set([])
        console.warn('Navigation unavailable', e.message)
      }
    } finally {
      // Even an empty stream must let the first page open.
      if (!ac.signal.aborted && !nav) set(listed(model).map((f) => ({ id: 'main', facet: f.name, kind: 'page', title: f.title, icon: f.icon, open: {} })))
      ready()
    }
  })()
}

// A node that names no title is titled by the view it opens (node_titles): read once, and drawn again where it gives one.
function nameNodes(nodes) {
  const m = model
  m.viewTitles ??= new Map()
  for (const n of nodes) {
    const k = viewKey(n)
    if (n.title || !k || m.viewTitles.has(k)) continue
    m.viewTitles.set(k, undefined) // asked
    servedView(n.open.facet ?? n.facet, n.open.view ?? '').then((v) => {
      if (!v?.title || model !== m) return
      m.viewTitles.set(k, v.title)
      host.refresh()
    })
  }
}


export function connect(adapter) {
  host = adapter
  Object.assign(env, {
    call, mainView, fetchAsset, channel: connection, reloadModel: load,
    entries: entriesFrom, signOut, titles: new Map(), opened: [], chain: [], loc: {},
  })
  Object.defineProperty(env, 'signal', { get: () => navAbort?.signal })
  listen()
  return begin().finally(() => {
    const state = document.documentElement.dataset
    if (state.signed === 'pending') state.signed = 'out'
  })
}
