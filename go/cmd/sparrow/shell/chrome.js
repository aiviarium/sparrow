// The shell around a view: the sidebar of the hub's navigation, the trail of where a person is, the page of the hub's facets and the command
// palette (sparrow.views.navigation). The places and what they open come from nav.js; this draws them.
import { badgeCall, badgeOf, children, formatLocation, grouped, heldUnder, kindOfNode, nodeKey, place, rank, scope, siblingPlaces, titleOf } from './nav.js'
import { listed, lostAccess } from './view.js'
import { $, chip, count, el, env, icon, menu, modal, mod, note, put, tile } from './dom.js'
import { runCommand } from './draw.js'

/** A place as a location holds it. */
export const placeOf = (p) => ({ facet: p.facet, node: p.node.id ?? p.node, ...(p.key === undefined ? {} : { key: p.key }) })
export const hrefOfPlaces = (places) => '#' + formatLocation({ places })

const mark = (node) => icon(node.icon, { or: titleOf(env.model, node) })
export const titleKey = (c) => `${c.facet}:${c.node.id ?? c.node}@${JSON.stringify(c.key)}`

/** The title of a place of the chain: a node's, a thing's by its entry's title where it was seen. */
export const titleOfPlace = (c) => (c.thing ? env.titles.get(titleKey(c)) ?? String(typeof c.key === 'string' ? c.key : JSON.stringify(c.key)) : titleOf(env.model, c.node))

// -- Badges (node_badges): the number or the state beside a node, made while it is shown.

const badges = new Map()
export function clearNavigation() {
  badges.clear()
  env.titles.clear()
  env.opened = []
  env.chain = []
}
export function fillBadge(box, node, held) {
  const call = badgeCall(env.model, node, held)
  if (!call || call.error) return
  const k = JSON.stringify([node.facet, node.id, held?.value])
  const draw = (r) => {
    const b = badgeOf(env.model, call, r)
    put(box, b && chip(b))
    box.classList.toggle('has', !!b)
  }
  if (badges.has(k)) draw(badges.get(k))
  const signal = env.signal
  env.call(call.me, call.input, signal).then((r) => {
    if (!signal.aborted && box.isConnected) { badges.set(k, r); draw(r) }
  }, (e) => {
    if (!signal.aborted && box.isConnected && lostAccess(e.problem)) {
      badges.delete(k)
      put(box)
      box.classList.remove('has')
    }
  })
}

// -- The sidebar.

/** The sidebar: the places of the workspace a person is in, or the root's, grouped, with those nested under the one they are in. */
export function drawSide() {
  const m = env.model
  const { nav, chain } = env
  const side = $('places')
  if (!nav) return put(side)
  const sc = scope(m, nav, chain)
  const root = sc.at < 0
  const prefix = chain.slice(0, sc.at + 1).map(placeOf)
  const held = root ? undefined : heldUnder(m, chain[sc.at])
  const sets = place(sc.nodes, root)
  const last = chain.at(-1)

  const item = (n, parents = prefix) => {
    const places = [...parents, { facet: n.facet, node: n.id }]
    const at = chain.findIndex((c) => c.node === n && !c.thing)
    const here = at >= 0 && at >= sc.at + 1
    const current = here && at === chain.length - 1 && !last.thing
    const kids = here ? children(m, nav, n) : []
    const badge = el('span', { class: 'nav-badge' })
    if (n.badge) fillBadge(badge, n, held)
    return el('li', { class: 'nav-item' + (here ? ' in' : '') },
      el('a', { href: hrefOfPlaces(places), 'aria-current': current ? 'page' : here ? 'true' : undefined, title: n.summary ?? undefined }, mark(n), el('span', { class: 'name' }, titleOf(m, n)), badge),
      kids.length > 0 && el('ul', { class: 'nav-list nested' }, kids.map((x) => item(x, places))))
  }
  const section = (nodes, heading) => nodes.length > 0 && grouped(nodes).map((g) => el('section', { class: 'nav-group' }, (g.group ?? heading) && el('h2', {}, g.group ?? heading), el('ul', { class: 'nav-list' }, g.nodes.map((n) => item(n)))))

  const head = !root && workspaceHead(chain[sc.at], sc.at, prefix)
  put(side,
    head,
    sets.home && el('ul', { class: 'nav-list home' }, item(sets.home)),
    section(sets.main),
    sets.aside.length > 0 && el('div', { class: 'aside' }, section(sets.aside, root ? 'System' : 'Manage')),
    !sets.main.length && !sets.aside.length && !sets.home && note('Nothing here yet.'))
}

function switches(c, prefix) {
  const before = prefix.slice(0, -1)
  return siblingPlaces(env.model, c, c.thing ? env.siblings(c) : undefined)
    .map(({ label, icon, place }) => ({ label, icon, href: hrefOfPlaces([...before, place]) }))
}

// The same target in the sidebar and the trail. Keep the current workspace a link, too.
function workspaceSwitch(c, prefix) {
  const title = titleOfPlace(c)
  const href = hrefOfPlaces(prefix)
  const name = [el('span', { class: 'ws-mark' }, c.thing ? tile(title) : mark(c.node)), el('span', { class: 'ws-title' }, title)]
  const others = switches(c, prefix)
  if (!others.length) return el('a', { class: 'ws-switch', href, title }, name)
  const label = 'Switch workspace from ' + title
  const sw = el('button', { type: 'button', class: 'ws-switch', 'aria-label': label, title: label }, name, icon('chevrons-up-down'))
  menu(sw, [{ label: title, icon: 'check', href, current: true }, { divider: true }, ...others], { align: 'start' })
  return sw
}

function workspaceHead(c, at, prefix) {
  const above = at > 0 ? hrefOfPlaces(prefix.slice(0, -1)) : '#/'
  return el('div', { class: 'workspace' }, el('a', { class: 'back', href: above, 'aria-label': 'Up to ' + (at > 0 ? titleOfPlace(env.chain[at - 1]) : 'the hub') }, icon('arrow-left')), workspaceSwitch(c, prefix))
}

// -- The trail.

/** Where a person is, as the titles of its places, each a way back to it; the page's own title is the last. */
export function drawCrumbs(pageTitle) {
  const { chain } = env
  const crumbs = [{ text: env.model.title ?? 'Sparrow hub', href: '#/' }]
  chain.forEach((c, i) => crumbs.push({ text: titleOfPlace(c), href: hrefOfPlaces(chain.slice(0, i + 1).map(placeOf)), c, i }))
  if (pageTitle && (env.loc.view || env.loc.api !== undefined) && pageTitle !== crumbs.at(-1).text) crumbs.push({ text: pageTitle })
  // Only add a separate trail when there are ancestors outside the sidebar.
  const workspace = env.nav ? scope(env.model, env.nav, chain).at : -1
  const covered = workspace <= 0 && !env.loc.view && env.loc.api === undefined && !env.loc.bad &&
    chain.every((c, i) => !c.thing || i === workspace)
  $('top').classList.toggle('in-sidebar', covered)
  const mobile = workspace >= 0 ? workspace + 1 : Math.max(0, crumbs.length - 2)
  const list = el('ol', {}, crumbs.map((c, i) => {
    const last = i === crumbs.length - 1
    const attrs = { class: i === mobile ? 'on-small' : '' }
    const prefix = chain.slice(0, i).map(placeOf)
    if (c.c && c.i === workspace) return el('li', attrs, workspaceSwitch(c.c, prefix))
    const sibs = c.c ? switches(c.c, prefix) : []
    const sw = sibs.length > 0 && el('button', { type: 'button', class: 'btn emph-quiet icon-only small', 'aria-label': 'Switch from ' + c.text, title: 'Switch' }, icon('chevron-down'))
    if (sw) menu(sw, sibs, { align: 'start' })
    return el('li', attrs, c.href && !last ? el('a', { href: c.href }, c.text) : el('span', { 'aria-current': last ? 'page' : undefined }, c.text), sw)
  }))
  put($('crumbs'), list)
}

// -- The hub's own page: the places of the root and every facet's API.

export function drawHome(box) {
  const { nav, model: m } = env
  const sets = nav ? place(nav.roots, true) : { main: [], aside: [] }
  const card = (n) => el('a', { class: 'tile-card', href: hrefOfPlaces([{ facet: n.facet, node: n.id }]) },
    el('span', { class: 'mark' }, mark(n)), el('span', { class: 'what' }, el('b', {}, titleOf(m, n)), n.summary && el('small', {}, n.summary)))
  const block = (nodes, heading) => nodes.length > 0 && grouped(nodes).map((g) => el('section', {}, el('h2', {}, g.group ?? heading), el('div', { class: 'tiles-grid' }, g.nodes.map(card))))
  put(box, el('div', { class: 'page' },
    el('header', { class: 'page-head' }, el('div', { class: 'title-row' }, el('h1', {}, m.title ?? 'Sparrow hub')), el('p', { class: 'summary' }, `${count(listed(m).length, 'facet')} on this hub. Choose a place, or press ${mod} K to search.`)),
    el('div', { class: 'page-body flow width-wide' },
      block(sets.main, 'Places'), block(sets.aside, 'System'),
      el('section', {}, el('h2', {}, 'API'), el('p', { class: 'sub' }, 'Every facet can be called from the CLI and the bridges; these pages list its calls.'),
        el('div', { class: 'chips' }, listed(m).map((f) => el('a', { class: 'chip-link', href: '#/?api=' + encodeURIComponent(f.name), title: f.name }, icon(f.icon), f.title)))))))
}

// -- The command palette (palette).

// Everything a person can go to now.
function entries() {
  const { nav, chain, model: m } = env
  const out = []
  const placesOf = (node) => {
    const up = []
    let n = node
    while (n) {
      up.unshift({ facet: n.facet, node: n.id })
      if (n.for) {
        const want = nodeKey(n.for.facet ?? n.facet, n.for.kind)
        const i = chain.findIndex((c) => c.thing && nodeKey(c.node.facet, kindOfNode(m, c.node) ?? '') === want)
        return i < 0 ? undefined : [...chain.slice(0, i + 1).map(placeOf), ...up]
      }
      n = n.in ? nav.byKey.get(nodeKey(n.in.facet ?? n.facet, n.in.node)) : undefined
    }
    return up
  }
  for (const n of nav?.all ?? []) {
    const places = placesOf(n)
    if (!places) continue
    const f = m.facets[n.facet]
    out.push({ group: 'Places', label: titleOf(m, n), detail: n.summary ?? (n.in ? titleOf(m, nav.byKey.get(nodeKey(n.in.facet ?? n.facet, n.in.node)) ?? n) : undefined), icon: n.icon, keywords: n.keywords, facetTitle: f?.title, run: () => env.go(hrefOfPlaces(places)) })
  }
  for (const t of env.opened) out.push({ group: 'Opened', label: t.title, detail: t.where, icon: 'history', facetTitle: t.facet, run: () => env.go(hrefOfPlaces(t.places)) })
  for (const f of listed(m)) out.push({ group: 'API', label: `${f.title} API`, detail: f.name, icon: 'braces', keywords: ['api', 'explorer', 'calls', f.name], run: () => env.go('#/?api=' + encodeURIComponent(f.name)) })
  for (const n of env.page?.plan?.actions ?? []) if (['action', 'form', 'link'].includes(n.t) && n.enabled !== false) out.push({ group: 'This page', label: n.label, icon: n.icon, keywords: ['command'], run: () => runCommand(n, env.page) })
  out.push({ group: 'Hub', label: 'Home', icon: 'house', keywords: ['hub', 'start', 'overview'], run: () => env.go('#/') })
  out.push({ group: 'Hub', label: 'Sign out', icon: 'log-out', keywords: ['logout', 'leave'], run: () => env.signOut() })
  return out
}

/** The palette: a list that narrows as a person types and that the keyboard alone moves through. */
export function openPalette() {
  if (document.querySelector('dialog.palette[open]')) return
  const all = entries()
  const input = el('input', { type: 'text', role: 'combobox', 'aria-expanded': 'true', 'aria-controls': 'pal-list', 'aria-autocomplete': 'list', placeholder: 'Search places, things and commands', autocomplete: 'off', spellcheck: false, 'aria-label': 'Search' })
  const list = el('ul', { id: 'pal-list', role: 'listbox', 'aria-label': 'Results' })
  const status = el('p', { class: 'sr', 'aria-live': 'polite' })
  let shown = []
  let at = 0
  const label = (e) => {
    if (!e.marks?.length) return e.label
    const out = []
    let from = 0
    for (const [a, b] of [...e.marks].sort((x, y) => x[0] - y[0])) {
      if (a < from) continue
      out.push(e.label.slice(from, a), el('mark', {}, e.label.slice(a, b)))
      from = b
    }
    out.push(e.label.slice(from))
    return out
  }
  const draw = () => {
    const q = input.value
    shown = (q.trim() ? rank(all, q) : all.filter((e) => e.group !== 'API')).slice(0, 40)
    at = Math.min(at, Math.max(shown.length - 1, 0))
    let group
    put(list, shown.length ? shown.flatMap((e, i) => {
      const li = el('li', { role: 'option', id: 'pal-' + i, 'aria-selected': String(i === at), onclick: () => choose(i), onmousemove: () => { if (at !== i) { at = i; mark() } } },
        icon(e.icon, { or: e.label }), el('span', { class: 'what' }, el('span', { class: 'label' }, label(e)), e.detail && el('small', {}, e.detail)), el('kbd', {}, e.group))
      const head = e.group !== group ? el('li', { class: 'group', role: 'presentation' }, e.group) : null
      group = e.group
      return [head, li]
    }) : [el('li', { class: 'none', role: 'presentation' }, 'Nothing matches.')])
    input.setAttribute('aria-activedescendant', shown.length ? 'pal-' + at : '')
    status.textContent = shown.length ? `${count(shown.length, 'result')}` : 'No results'
  }
  const mark = () => {
    list.querySelectorAll('[role=option]').forEach((li, i) => li.setAttribute('aria-selected', String(i === at)))
    input.setAttribute('aria-activedescendant', 'pal-' + at)
    list.querySelector(`#pal-${at}`)?.scrollIntoView({ block: 'nearest' })
  }
  const choose = (i) => { const e = shown[i]; if (!e) return; m.close(); e.run() }
  input.addEventListener('input', () => { at = 0; draw() })
  input.addEventListener('keydown', (ev) => {
    if (ev.key === 'ArrowDown') { ev.preventDefault(); at = (at + 1) % Math.max(shown.length, 1); mark() }
    else if (ev.key === 'ArrowUp') { ev.preventDefault(); at = (at + shown.length - 1) % Math.max(shown.length, 1); mark() }
    else if (ev.key === 'Enter') { ev.preventDefault(); choose(at) }
    else if (ev.key === 'Home' && ev.ctrlKey) { at = 0; mark() }
  })
  const m = modal(el('div', {}, el('div', { class: 'pal-input' }, icon('search'), input, el('kbd', {}, 'Esc')), list, status,
    el('footer', { class: 'pal-foot' }, el('span', {}, el('kbd', {}, '↑'), el('kbd', {}, '↓'), ' move'), el('span', {}, el('kbd', {}, '↵'), ' open'), el('span', {}, el('kbd', {}, 'Esc'), ' close'))), { label: 'Search', kind: 'palette' })
  m.dlg.classList.add('palette')
  draw()
  input.focus()
}
