// The page: signs in, draws the hub's navigation, opens a place's view or a facet's explorer and draws what view.js plans. Where a person is lives in the
// address's fragment as the location's text (sparrow.views.navigation.location_text), so a link, a reload and back and forward all work. It talks to the hub
// through the hosted HTTP bridge, and over the person's own Sparrow session for the calls of code a view brings that the bridge can't carry.
import { connect, kept, model, nav } from './session.js'
import { explorer } from './view.js'
import { collectionOf, formatLocation, isThingLink, opens, parseLocation, walk } from './nav.js'
import { $, closeOverlays, el, env, failed, icon, mod, note, put } from './dom.js'
import { Page } from './draw.js'
import { entriesFrom } from './data.js'
import { clearNavigation, drawCrumbs, drawHome, drawSide, hrefOfPlaces, openPalette, placeOf, titleKey, titleOfPlace } from './chrome.js'

const main = $('view')
let page = null
let shown = ''

// The chain of places the address holds, and what stands around it, drawn again; things whose titles aren't known yet are looked up, so places show names, not keys.
function refresh() {
  env.chain = nav ? walk(model, nav, env.loc?.places ?? []) : []
  drawSide()
  drawCrumbs(page?.plan?.title)
  for (const c of env.chain.slice(0, -1)) { // the last place's thing is fetched by route
    if (!c.thing || env.titles.has(titleKey(c))) continue
    env.titles.set(titleKey(c), titleOfPlace(c)) // the key, meanwhile: one lookup at a time
    thingFor(c).then((e) => { env.titles.set(titleKey(c), e.title); if (env.chain.some((x) => titleKey(x) === titleKey(c))) { drawSide(); drawCrumbs(page?.plan?.title) } }).catch(() => {})
  }
}

// -- Where we are.

const decode = (v) => (v === undefined ? undefined : v && typeof v === 'object' && !Array.isArray(v) && typeof v.type === 'number' && 'value' in v && Object.keys(v).length === 2 ? { type: v.type, value: v.value } : { value: v })

// The address of a link: the chain of places a person is in, then the view, or, for a link a collection's things open, that thing as the place.
function hrefFor(link, from) {
  if (link.url) return link.url
  const facet = link.facet ?? page?.facet ?? env.chain.at(-1)?.facet
  const places = env.chain.map(placeOf)
  const last = env.chain.at(-1)
  if (from?.key !== undefined && last && !last.thing && isThingLink(last.node, link)) return hrefOfPlaces([...places.slice(0, -1), { ...placeOf(last), key: from.key }])
  const input = link.input === undefined ? undefined : link.input.type !== undefined ? { type: link.input.type, value: link.input.value } : link.input.value
  return '#' + formatLocation({ places, view: { facet, name: link.view ?? '', input } })
}

const go = (href) => (href === location.hash ? route() : (location.hash = href))

// Separate the same lister in different workspaces. Keep only the latest list.
const things = new Map()
const listKey = (n) => JSON.stringify([n.f.name, n.me?.id, n.input, n.path])
const siblings = (c) => {
  const n = collectionOf(model, c.node, c.held)
  return n?.t === 'collection' ? things.get(listKey(n)) ?? [] : []
}

// A thing of a collection node, whole: as it was seen in its list, else from the list.
async function thingFor(c, signal = env.signal) {
  const source = nav
  const col = collectionOf(model, c.node, c.held)
  if (col?.t !== 'collection') throw new Error(col?.text ?? "the node's collection doesn't resolve")
  const want = JSON.stringify(c.key)
  const key = listKey(col)
  const hit = things.get(key)?.find((e) => e.key === want)
  if (hit) return hit
  const tokens = new Set()
  let entries = []
  let token
  do {
    const r = await entriesFrom(col, signal, { ask: { token }, start: entries, until: (es) => es.some((e) => e.key === want) })
    signal.throwIfAborted()
    if (source !== nav) throw new DOMException('The place changed.', 'AbortError')
    entries = r.entries
    things.set(key, entries)
    const found = entries.find((e) => e.key === want)
    if (found) return found
    token = r.more
    if (tokens.has(token)) throw new Error('the list repeated its page token')
    tokens.add(token)
  } while (token !== undefined)
  throw new Error("this thing isn't in the list any more")
}

const remember = (c, e) => {
  env.titles.set(titleKey(c), e.title)
  const places = env.chain.map(placeOf)
  const where = env.chain.slice(0, -1).map(titleOfPlace).join(' › ')
  const rest = env.opened.filter((o) => JSON.stringify(o.places) !== JSON.stringify(places))
  env.opened = [{ title: e.title, where, facet: model.facets[c.facet]?.title, places }, ...rest].slice(0, 30)
  kept('opened:' + location.origin, env.opened)
}

let routing = 0
const routeKey = (loc) => JSON.stringify([loc.places, env.chain.length, loc.view, loc.state, loc.api, loc.bad])

async function route() {
  if (!model) return
  const loc = (env.loc = parseLocation(location.hash.replace(/^#/, '') || '/'))
  env.chain = nav ? walk(model, nav, loc.places) : []
  closeOverlays()
  const key = routeKey(loc)
  refresh()
  if (key === shown) return drawCrumbs(page?.plan?.title)
  const mine = ++routing
  shown = key
  page?.dispose()
  page = null
  const missing = loc.bad ?? (env.chain.length < loc.places.length ? `There is no place ${loc.places[env.chain.length].facet}:${loc.places[env.chain.length].node}.` : undefined)
  drawCrumbs()
  if (missing) return put(main, el('div', { class: 'empty page-empty' }, icon('compass'), el('h1', {}, 'Not found'), el('p', {}, missing), el('a', { class: 'btn emph-primary', href: '#/' }, 'Go to the hub')))
  const start = (facet) => {
    page = new Page({ facet, onhead: (p) => { document.title = `${p.title || model.title || 'Sparrow'} · ${model.title ?? 'Sparrow hub'}`; drawCrumbs(p.title) }, onstate: keep })
    put(main, page.el)
    return page
  }
  if (loc.api !== undefined) {
    const f = model.facets[loc.api]
    if (!f) return put(main, failed(`The hub has no facet ${loc.api}.`))
    return start(f.name).show(explorer(model, f), { address: loc.state })
  }
  if (loc.view && !model.facets[loc.view.facet]) return put(main, failed(`The hub has no facet ${loc.view.facet}.`))
  if (loc.view) return start(loc.view.facet).open({ facet: loc.view.facet, view: loc.view.name, input: decode(loc.view.input), address: loc.state })
  const last = env.chain.at(-1)
  if (!last) {
    document.title = model.title ?? 'Sparrow hub'
    return drawHome(main)
  }
  const p = start(last.facet)
  p.heading({ title: titleOfPlace(last), actions: [] })
  let thing
  if (last.thing) {
    try {
      const e = await thingFor(last, p.signal)
      if (mine !== routing) return
      thing = e.thing.value
      remember(last, e)
      drawCrumbs()
      drawSide()
    } catch (e) {
      if (mine === routing) put(p.body, failed(`This can't be opened: ${e.message}`))
      return
    }
  }
  const o = opens(model, nav, last.node, { thing, held: last.held })
  if (o.note) return put(p.body, note(o.note))
  if (o.link) return p.open({ facet: o.facet, view: o.link.view, input: o.link.input, label: titleOfPlace(last), address: loc.state })
  p.facet = o.facet
  p.show(o.view, { item: o.item, address: loc.state })
}

// The values of the view's state in the address, kept as the person changes them (state_address).
function keep(state) {
  env.loc.state = state
  shown = routeKey(env.loc)
  const text = '#' + formatLocation({ places: env.chain.map(placeOf), view: env.loc.view, state, api: env.loc.api })
  if (text !== location.hash) history.replaceState(null, '', location.pathname + location.search + text)
}

// -- Keys and the small screen.

addEventListener('keydown', (ev) => {
  if (!model) return
  const typing = /^(INPUT|TEXTAREA|SELECT)$/.test(document.activeElement?.tagName) || document.activeElement?.isContentEditable
  if ((ev.key === 'k' || ev.key === 'K') && (ev.ctrlKey || ev.metaKey)) { ev.preventDefault(); openPalette() }
  else if (ev.key === '/' && !typing && !ev.ctrlKey && !ev.metaKey && !document.querySelector('dialog[open]')) { ev.preventDefault(); openPalette() }
})
$('go-mobile').append(icon('search'))
$('go-mobile').addEventListener('click', openPalette)
$('search').title = 'Go to places and commands (' + mod + ' K)'
$('search').addEventListener('click', openPalette)
$('search').querySelector('kbd').textContent = mod + ' K'
const menu = (open) => {
  document.documentElement.classList.toggle('menu-open', open)
  $('menu').setAttribute('aria-expanded', String(open))
}
$('menu').addEventListener('click', () => menu(!document.documentElement.classList.contains('menu-open')))
$('scrim').addEventListener('click', () => menu(false))
addEventListener('hashchange', () => menu(false))

// -- What the pages of the shell reach each other by.

Object.assign(env, { go, href: hrefFor, siblings, seen: (n, entries) => things.set(listKey(n), entries) })

function invalidated() {
  things.clear()
  clearNavigation()
  shown = ''
}
connect({
  route, refresh, invalidated,
  signedIn(m) { $('hub').textContent = m.title ?? 'Sparrow hub' },
  reset() {
    page?.dispose()
    page = null
    routing++
    invalidated()
    main.replaceChildren()
    put($('places'))
    put($('crumbs'))
  },
})
