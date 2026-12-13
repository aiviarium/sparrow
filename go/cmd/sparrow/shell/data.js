// The elements that show what a call answers: a value, a number, a body, a record and a collection of things, each loading in its own
// shape, empty in words and failing in its place with a way to try again (sparrow.views.rendering.collections, rendering.calls).
import {
  along, bulkOf, choose, contentOf, eachOf, emptyFilters, entriesOf, follow, groupCommands, groupEntries, inputOf, isChosen, keep, keyed, lanes, lostAccess, metricOf, nest, nextToken, onReopen, present,
  progressOf, progressRead, progressUpdates, recordOf, reloadable, searchEntries, sortEntries, sortWay, thingsOf,
} from './view.js'
import { add, chip, count, el, env, icon, note, put, skeleton, stamp, tile } from './dom.js'
import { entry, row } from './forms.js'
import { blocks, body, failure, copy, tree } from './values.js'
import { commandBar, mount, openLink, release } from './draw.js'

const live = () => el('span', { class: 'live' }, 'Live')

// A part whose value comes from a call (or the item at hand). `one` draws a result into a box, `many` the items of a stream (the latest wins by default). The call is made again when a form of the view succeeds.
function sourced(n, cx, ctx, cls, shape, one, many = async (box, items) => { for await (const x of items) { const next = el('div'); one(next, x); box.replaceChildren(...next.childNodes) } }) {
  const box = el('div', { class: 'box' })
  const status = el('div', { class: 'status', 'aria-live': 'polite' })
  let gen = 0
  let shown
  const run = async () => {
    const mine = ++gen
    if (!box.hasChildNodes()) status.replaceChildren(skeleton(shape))
    try {
      const out = n.me ? await env.call(n.me, n.input, ctx.life.signal, true) : n.value
      if (mine !== gen || ctx.life.signal.aborted) return
      // When the same result still offers its children, keep their drafts
      // and refresh their reads in place instead of opening the links again.
      const key = n.t === 'show' && !n.me?.outStream && n.display?.each?.length ? JSON.stringify(out) : undefined
      if (key !== undefined && key === shown) {
        cx.reload((child) => child.box !== box && box.contains(child.box))
        return status.replaceChildren()
      }
      release(ctx.kids, cx)
      if (!n.me?.outStream) {
        const next = el('div')
        one(next, out)
        box.replaceChildren(...next.childNodes)
        shown = key
        return status.replaceChildren()
      }
      box.replaceChildren()
      status.replaceChildren(live())
      await many(box, out)
      if (mine === gen) status.replaceChildren(note('The stream ended.'))
    } catch (e) {
      if (mine !== gen || ctx.life.signal.aborted || e.name === 'AbortError') return
      if (lostAccess(e.problem)) {
        shown = undefined
        release(ctx.kids, cx)
        put(box)
      }
      status.replaceChildren(failure(n.f, e, run))
    }
  }
  if (reloadable(n)) {
    cx.reloaders.set(run, { n, box })
    ctx.life.signal.addEventListener('abort', () => cx.reloaders.delete(run))
  }
  run()
  return { el: el('div', { class: cls }, status, box) }
}

/** What a display makes of one result, or of the items of a stream, drawn into a box. */
export const blocksFor = {
  value: (box, n, schema, out, cx, ctx) => blocks(box, present(env.model, n.f, schema, out, n.result, n.at), cx, ctx),
  stream: (box, items, n, schema, display, cx, ctx) =>
    follow(box, items, display, (x) => keyed(env.model, schema, x, display), () => el('div'),
      (into, x, key) => blocks(into, present(env.model, n.f, schema, x, display, n.at), cx, { kids: ctx.kids, key: ctx.key + '/' + (key ?? into.childElementCount) }),
      () => note('Nothing to show.'), (old) => release([...ctx.kids].filter((p) => old.contains(p.part.el)), cx)),
}

const showPart = (n, cx, ctx) =>
  sourced(n, cx, ctx, 'show', 'lines', (box, out) => blocks(box, present(env.model, n.f, n.schema, out, n.display, n.at), cx, ctx), (box, items) => blocksFor.stream(box, items, n, n.schema, n.display, cx, ctx))

const metricPart = (n, cx, ctx) =>
  sourced(n, cx, ctx, 'metric', 'metric', (box, out) => {
    const v = metricOf(env.model, n, out)
    box.append(v ? el('div', { class: 'stat' }, el('span', { class: 'label' }, v.label), el('strong', { class: 'value' + (v.tone ? ' tone-' + v.tone : ''), title: v.tone }, v.text),
      v.share !== undefined && el('meter', { min: 0, max: 1, value: v.share, 'aria-label': v.label })) : note('No ' + n.label.toLowerCase() + '.'))
  })

function contentPart(n, cx, ctx) {
  const draw = (box, b) => {
    release(ctx.kids, cx)
    if (!b) return box.append(note('Nothing to show.'))
    const bar = el('div', { class: 'acts' })
    box.append(body(b), bar)
    commandBar(bar, b.actions, cx, { key: ctx.key + '/c', kids: ctx.kids })
  }
  return sourced(n, cx, ctx, 'content-box', 'lines', (box, out) => draw(box, contentOf(env.model, n, out)), async (box, items) => {
    let text = ''
    onReopen(items, () => (text = ''))
    for await (const x of items) {
      const b = contentOf(env.model, n, x)
      const more = b && 'text' in b
      if (more) text += b.text
      const next = el('div')
      draw(next, more ? { ...b, text } : b)
      box.replaceChildren(...next.childNodes)
    }
  })
}

// -- A record: its heading, its numbers, its fields in groups, each by what it is for, and its commands.

function recordPart(n, cx, ctx) {
  const value = (f) => {
    switch (f.kind) {
      case 'url': return el('a', { href: f.href, target: '_blank', rel: 'noopener noreferrer' }, f.value)
      case 'image': return el('img', { class: 'thumb', src: f.src, alt: f.label, loading: 'lazy' })
      case 'id': return el('span', { class: 'idv' }, el('code', {}, f.text), el('button', { type: 'button', class: 'quiet small icon-only', 'aria-label': 'Copy', onclick: () => copy(f.text) }, icon('copy')))
      case 'ref': return el('a', { href: env.href(f.link, undefined, cx.facet) }, f.text)
      case 'badge': return chip(f.badge)
      default: return tree(f.tree)
    }
  }
  const fields = (fs, kids, key) => {
    const out = []
    let dl
    fs.forEach((f, i) => {
      if (f.node) {
        dl = null
        const box = el('div')
        mount(box, [{ ...f.node, slot: 'f' + i, sig: JSON.stringify(f.path) }], cx, key, { into: kids })
        out.push(el('section', { class: 'wide' }, el('h3', {}, f.label), box))
      } else {
        if (!dl) out.push((dl = el('dl', { class: 'fields' })))
        dl.append(el('dt', {}, f.label), el('dd', {}, value(f)))
      }
    })
    return out
  }
  return sourced(n, cx, ctx, 'record', 'lines', (box, out) => {
    const r = recordOf(env.model, n, out)
    if (!r) return box.append(note('Nothing to show.'))
    const h = r.heading
    const bar = el('div', { class: 'acts' })
    commandBar(bar, r.actions, cx, { key: ctx.key + '/r', kids: ctx.kids })
    // Where it heads a card, it draws the card's icon, link and commands too (card_head).
    const lead = r.lead
    const leadBar = lead && el('div', { class: 'acts' })
    if (lead) commandBar(leadBar, lead.actions, cx, { key: ctx.key + '/lead', kids: ctx.kids }, true)
    const to = lead?.open?.t === 'link' && lead.open
    const name = to ? el('a', { href: env.href(to, undefined, cx.facet), onclick: (ev) => { if (to.present === 'dialog' || to.present === 'sheet') { ev.preventDefault(); openLink(to, cx) } } }, h.title ?? '') : h.title ?? ''
    add(box,
      el('div', { class: 'heading' }, h.image ? el('img', { class: 'thumb', src: h.image, alt: '', loading: 'lazy' }) : lead?.icon && el('span', { class: 'lead-icon' }, icon(lead.icon)),
        el('div', { class: 'who' }, el('h2', {}, name), h.subtitle && el('p', { class: 'sub' }, h.subtitle),
          el('div', { class: 'meta' }, h.status && chip(h.status), (h.badges ?? []).map(chip), h.person && el('span', {}, h.person), h.time && stamp(h.time))), leadBar, bar),
      r.tiles.length > 0 && el('div', { class: 'tiles' }, r.tiles.map((t) => el('div', { class: 'stat' }, el('span', { class: 'label' }, t.label), el('strong', { class: 'value' + (t.tone ? ' tone-' + t.tone : '') }, t.text)))),
      ...r.groups.map((g, i) => el('section', { class: 'group' }, g.title && el('h3', { class: 'group-title' }, g.title), fields(g.fields, ctx.kids, ctx.key + '/g' + i))))
  })
}

// -- Collections.

/** The entries of a collection: from its call (a stream's as they come, to `each`) or from the item at hand; `more` is the token of the next page. `start` holds those of the pages before. */
export async function entriesFrom(n, signal, { ask, start = [], each, until, progress } = {}) {
  if (!n.me) return { entries: entriesOf(env.model, n) }
  let entries = start
  const resume = () => inputOf(env.model, n, { ...ask, after: entries.at(-1)?.id })
  const out = await env.call(n.me, inputOf(env.model, n, ask), signal, n.follow ? resume : true)
  if (!n.me.outStream) return { entries: keep(env.model, n, start, out), more: nextToken(env.model, n, out) }
  onReopen(out, () => { if (!n.key) entries = start }) // a stream that opens again says what there is anew
  for await (const x of out) {
    if (progress && (progressOf(env.model, n, x) || !thingsOf(env.model, n, x).length)) progress.report()
    entries = keep(env.model, n, entries, x)
    each?.(entries)
    if (until?.(entries)) break
  }
  return { entries }
}

const same = (a, b) => JSON.stringify(a) === JSON.stringify(b)

// Arrow keys move through the entries of a list.
function arrows(box) {
  box.addEventListener('keydown', (ev) => {
    if (ev.key !== 'ArrowDown' && ev.key !== 'ArrowUp') return
    const stops = [...box.querySelectorAll('[data-stop]')]
    const at = stops.indexOf(document.activeElement)
    if (at < 0) return
    const to = stops[at + (ev.key === 'ArrowDown' ? 1 : -1)]
    if (to) { ev.preventDefault(); to.focus() }
  })
}

const SHOWN = 120

function collectionPart(n, cx, ctx) {
  let es = []
  let token
  let query = ''
  let gen = 0
  let timer
  let frame = false
  let loaded = false
  let limit = SHOWN
  let local = ctx.memo?.local ?? ''
  let sort = ctx.memo && 'sort' in ctx.memo ? ctx.memo.sort : n.sorts.length ? 0 : undefined // the first of its sorts, until another is chosen
  let reverse = ctx.memo?.reverse ?? false
  const chosen = new Set(ctx.memo?.chosen ?? []) // the keys chosen where no state keeps them, for the commands on several
  const rows = new Set() // the parts of the entries drawn now
  const bulkKids = new Set()

  const root = el('div', { class: `collection layout-${n.layout} density-${n.density}` })
  const tools = el('div', { class: 'tools' })
  const bulkBar = el('div', { class: 'bulk', role: 'region', 'aria-label': 'Chosen', hidden: true })
  const status = el('div', { class: 'status', 'aria-live': 'polite' })
  const list = el('div', { class: 'list-box' })
  const more = el('button', { type: 'button', class: 'btn emph-secondary more', hidden: true, onclick: () => run(token) }, 'More')
  const showMore = el('button', { type: 'button', class: 'btn emph-secondary more', hidden: true, onclick: () => { limit += SHOWN; draw() } })
  arrows(list)

  const selectable = () => !!n.select?.many || n.bulk.length > 0
  const isIn = (e) => (n.select ? isChosen(n, e, n.select.value) : chosen.has(e.key))
  const view = () => {
    let out = es
    if (!n.query && local) out = searchEntries(out, local)
    return sortEntries(env.model, n, out, sort, reverse)
  }
  const choosing = (all, now) => {
    if (n.select) cx.set(n.select.state, choose(n, all, now))
    else {
      chosen.clear()
      for (const e of now) chosen.add(e.key)
      draw()
    }
  }
  const toggle = (e, on, all) => choosing(all, all.filter((x) => (x === e ? on : isIn(x))))
  const pick = (e, all) => {
    if (!n.select || e.key === undefined) return
    if (n.select.many) toggle(e, !isIn(e), all)
    else choosing(all, [e])
  }

  // The title of an entry: where it is chosen, a button; where it opens a view, a link.
  const titleChooses = e => n.select && e.key !== undefined && (!n.select.many || e.open?.t !== 'link' || n.layout === 'log')
  const titled = (e, all, label = e.title) => {
    const open = e.open?.t === 'link' ? e.open : undefined
    const from = { key: e.id, title: e.title }
    if (titleChooses(e)) {
      return el('button', { type: 'button', class: 'title', 'data-stop': '', 'aria-pressed': n.select.many ? String(isIn(e)) : undefined, 'aria-current': !n.select.many && isIn(e) ? 'true' : undefined, onclick: () => pick(e, all) }, e.title)
    }
    if (open) return el('a', { class: 'title', 'data-stop': '', href: env.href(open, from, cx.facet), onclick(ev) {
      if (ev.ctrlKey || ev.metaKey || ev.shiftKey || ev.altKey || open.url) return
      ev.preventDefault()
      openLink(open, cx, from)
    } }, label)
    return el('span', { class: 'title' }, label)
  }

  const acts = (e, k) => {
    const bar = el('div', { class: 'acts' })
    commandBar(bar, e.actions, cx, { key: ctx.key + '/e/' + k, kids: rows }, true)
    const open = titleChooses(e) && e.open?.t === 'link' && el('a', { class: 'btn emph-quiet compact icon-only', href: env.href(e.open, { key: e.id }, cx.facet), title: 'Open ' + e.title, 'aria-label': 'Open ' + e.title }, icon('arrow-up-right'))
    return open || e.actions.length ? el('div', { class: 'row-acts' }, open, bar) : null
  }

  const check = (e, all) => selectable() && e.key !== undefined && el('input', { type: 'checkbox', class: 'pick', 'aria-label': 'Choose ' + e.title, checked: isIn(e), onchange: (ev) => toggle(e, ev.target.checked, all) })

  const mark = (e) => {
    if (e.image) return el('img', { class: 'thumb', src: e.image, alt: '', loading: 'lazy' })
    if (n.layout === 'grid' || n.layout === 'board') return null
    return e.person ? tile(e.person) : null
  }

  const one = (e, all, k, { time = true } = {}) => {
    const each = n.each ? eachOf(env.model, n, e) : undefined
    const cls = 'entry' + (isIn(e) ? ' chosen' : '') + (n.select && !n.select.many && n.density === 'compact' && n.layout === 'list' ? ' choice' : '')
    // A log is lines: the time, who, and what happened (collection_layouts).
    if (n.layout === 'log' && !each?.length) return el('div', { class: cls }, e.time && el('span', { class: 'when' }, stamp(e.time)), e.person && el('span', { class: 'who' }, e.person), titled(e, all), e.status && chip(e.status))
    if (each?.length) {
      const inner = el('div', { class: 'each' })
      mount(inner, each, cx, ctx.key + '/each/' + k, { into: rows })
      return el('div', { class: cls, onclick: (ev) => { if (!ev.target.closest('a,button,input,select,textarea,summary')) pick(e, all) } }, check(e, all), inner)
    }
    if (e.body) return el('div', { class: cls + ' story' }, check(e, all), e.image && mark(e),
      el('div', { class: 'main' },
        el('div', { class: 'line' }, titled(e, all, e.person || (e.time ? stamp(e.time) : 'Open')), e.person && e.time && stamp(e.time), e.status && chip(e.status), (e.badges ?? []).map(chip)),
        e.subtitle && el('span', { class: 'sub' }, e.subtitle), body(e.body), e.summary && el('p', { class: 'summary' }, e.summary),
        e.open?.t === 'note' && note(e.open.text)), acts(e, k))
    return el('div', { class: cls },
      check(e, all), mark(e),
      el('div', { class: 'main' },
        el('div', { class: 'line' }, titled(e, all), e.status && chip(e.status), (e.badges ?? []).map(chip), e.subtitle && el('span', { class: 'sub' }, e.subtitle)),
        e.summary && el('p', { class: 'summary' }, e.summary),
        (e.person || (time && e.time)) && el('div', { class: 'meta' }, e.person && el('span', {}, e.person), e.person && time && e.time && el('span', { 'aria-hidden': 'true' }, '·'), time && e.time && stamp(e.time)),
        e.open?.t === 'note' && note(e.open.text)),
      acts(e, k))
  }

  // The entries in the layout of the collection; one without columns can't be a table, and a layout it doesn't know is a list.
  const layout = (es2, all) => {
    const idx = (e) => all.indexOf(e)
    if (n.layout === 'table' && n.columns.length) return table(es2, all)
    switch (n.layout) {
      case 'tree': {
        const branch = (nodes) => el('ul', { class: 'entries tree' }, nodes.map((x) => el('li', {}, x.children.length ? el('details', { open: true }, el('summary', {}, one(x.entry, all, idx(x.entry))), branch(x.children)) : one(x.entry, all, idx(x.entry)))))
        return branch(nest(es2))
      }
      case 'timeline': return el('ol', { class: 'entries timeline' + (es2.every((e) => e.body) ? ' stories' : '') }, along(es2).map((e) => el('li', {}, !e.body && el('div', { class: 'when' }, e.time ? stamp(e.time) : el('span', { class: 'note' }, 'No time')), one(e, all, idx(e), { time: false }))))
      case 'board': return el('div', { class: 'board' }, lanes(n, es2).map((l) => el('section', { class: 'lane', 'aria-label': l.text ?? 'Other' },
        el('h3', {}, l.text ? chip(l) : 'Other', el('span', { class: 'count' }, String(l.entries.length))),
        el('ul', {}, l.entries.map((e) => el('li', { class: 'card' }, one({ ...e, status: e.status?.text === e.group?.text ? undefined : e.status }, all, idx(e))))))))
      case 'log': return el('ol', { class: 'entries log' }, es2.map((e) => el('li', {}, one(e, all, idx(e)))))
    }
    return el('ul', { class: 'entries ' + (n.layout === 'grid' ? 'grid' : 'list') }, es2.map((e) => el('li', {}, one(e, all, idx(e)))))
  }

  const cell = (x) => x.k === 'table' && x.rows.length
    ? el('details', { class: 'nested' }, el('summary', {}, x.rows.length === 1 ? '1 row' : x.rows.length + ' rows'), tree(x))
    : tree(x)

  // A table, its columns sorted by the sorts the collection offers.
  const table = (es2, all) => {
    const idx = (e) => all.indexOf(e)
    const hasActs = es2.some((e) => e.actions.length || (titleChooses(e) && e.open?.t === 'link'))
    const sorted = (i) => sort !== undefined && same(n.sorts[sort]?.path, n.columns[i].path)
    const sortAt = (i) => n.sorts.findIndex((s) => same(s.path, n.columns[i].path))
    const th = (c, i) => {
      const at = sortAt(i)
      const dir = sorted(i) ? sortWay(n, sort, reverse) : 'none'
      const click = () => {
        if (!sorted(i)) { sort = at; reverse = false } else if (!reverse) reverse = true; else { sort = undefined; reverse = false }
        draw()
      }
      return el('th', { scope: 'col', 'aria-sort': at >= 0 ? dir : undefined }, at >= 0 ? el('button', { type: 'button', class: 'sort', onclick: click }, c.title, icon(dir === 'none' ? 'chevrons-up-down' : dir === 'ascending' ? 'arrow-up' : 'arrow-down')) : c.title)
    }
    return el('div', { class: 'table-wrap value-table collection-table' }, el('table', { class: 'data' },
      el('thead', {}, el('tr', {}, selectable() && el('th', { scope: 'col', class: 'pick' }, el('span', { class: 'sr' }, 'Choose')), n.columns.map(th), hasActs && el('th', { scope: 'col' }, el('span', { class: 'sr' }, 'Actions')))),
      el('tbody', {}, es2.map((e) => el('tr', { class: isIn(e) ? 'chosen' : '', 'aria-selected': selectable() || n.select ? String(isIn(e)) : undefined },
        selectable() && el('td', { class: 'pick' }, check(e, all)),
        e.cells.map((x, i) => el('td', { class: i && x.k === 'none' ? 'missing' : undefined },
          el('span', { class: 'cell-label' }, n.columns[i].title),
          i ? cell(x) : el('div', { class: 'first' }, e.image && el('img', { class: 'thumb', src: e.image, alt: '', loading: 'lazy' }), titledCell(e, x, all))) ),
        hasActs && el('td', { class: 'row-acts-cell' }, acts(e, idx(e))))))))
  }
  // The first cell of a table row is its title, which chooses or opens as the entry's does.
  const titledCell = (e, x, all) => (n.select || e.open?.t === 'link' ? titled(e, all) : tree(x))

  const empty = () => {
    const bar = el('div', { class: 'acts' })
    if (n.add && n.add.t !== 'note') commandBar(bar, [n.add], cx, { key: ctx.key + '/empty', kids: rows })
    return el('div', { class: 'empty' }, icon('inbox'), el('p', {}, n.empty ?? 'Nothing here yet.'), bar)
  }

  const drawBulk = (all) => {
    const picked = selectable() ? all.filter(isIn) : [] // a single choice is no bulk
    bulkBar.hidden = picked.length === 0
    if (!picked.length) return release(bulkKids, cx)
    const bar = el('div', { class: 'acts' })
    commandBar(bar, bulkOf(env.model, n, picked), cx, { key: ctx.key + '/bulk', kids: bulkKids })
    put(bulkBar, el('span', { class: 'count' }, count(picked.length, 'chosen', 'chosen')), bar, el('button', { type: 'button', class: 'btn emph-quiet', onclick: () => choosing(all, []) }, 'Clear'))
  }

  function draw() {
    release(rows, cx)
    const log = n.layout === 'log' && list.scrollHeight - list.scrollTop - list.clientHeight < 40 // a log follows its end where it is read
    const all = view()
    const shown = n.layout === 'log' ? all.slice(-1000) : all.slice(0, limit)
    drawBulk(all)
    if (!all.length && loaded) put(list, es.length && local ? el('div', { class: 'empty' }, icon('search'), el('p', {}, `No match for “${local}”.`), el('button', { type: 'button', class: 'btn emph-secondary', onclick: () => { local = ''; searchBox.value = ''; draw() } }, 'Clear the search')) : empty())
    else if (n.group && n.layout !== 'board') {
      put(list, groupEntries(n, shown).map((g) => {
        const bar = el('div', { class: 'acts' })
        if (g.value !== undefined && n.groupActions.length) commandBar(bar, groupCommands(env.model, n, g.value), cx, { key: ctx.key + '/g/' + JSON.stringify(g.value), kids: rows }, true)
        return el('section', { class: 'group' }, el('header', {}, el('h3', {}, g.text ? chip(g) : 'Other', el('span', { class: 'count' }, String(g.entries.length))), bar), layout(g.entries, all))
      }))
    } else put(list, layout(shown, all))
    showMore.hidden = n.layout === 'log' || all.length <= limit
    showMore.textContent = `Show ${Math.min(SHOWN, all.length - limit)} more of ${all.length}`
    more.hidden = token === undefined
    if (log) list.scrollTop = list.scrollHeight
    sortBox.hidden = !(n.sorts.length > 1 && n.layout !== 'table')
    sortSelect.value = String(sort ?? 0)
    way = sortWay(n, sort ?? 0, reverse)
    put(turn, icon(way === 'descending' ? 'arrow-down-wide-narrow' : 'arrow-up-narrow-wide'))
    const turned = `${way === 'descending' ? 'Greatest' : 'Least'} first, turn about`
    turn.title = turned
    turn.setAttribute('aria-label', turned)
  }

  // The values of its filters stay while the page is open (filters_kept).
  const filterKey = JSON.stringify([n.me?.id, n.path, n.filters.map((e) => e.name)])
  const was = (cx.filtered ??= new Map()).get(filterKey) ?? {}
  const frows = n.filters.map((e) => {
    const x = entry(e.schema, was[e.name], e.required, { ...e, f: n.f, blank: 'Any' })
    const r = row(e.label, e.help, x, e.required, { on: was[e.name] !== undefined, hint: false })
    // A filter that isn't required narrows where it holds a value, and none when it's emptied: no box to tick.
    const box = r.el.querySelector('.head > input[type=checkbox]')
    if (box) {
      box.hidden = true
      const sync = () => { let v; try { v = x.get() } catch { /* not a value yet */ } box.checked = v !== undefined && v !== ''; r.el.querySelector('.bare').classList.toggle('unset', !box.checked) }
      for (const t of ['input', 'change']) r.el.addEventListener(t, sync)
    }
    return [e, r]
  })
  const readFilters = () => Object.fromEntries(frows.map(([e, r]) => [e.name, r.get()]))

  let request
  const run = async (next) => {
    request?.abort()
    request = new AbortController()
    const signal = AbortSignal.any([ctx.life.signal, request.signal])
    const mine = ++gen
    let filters
    try {
      filters = readFilters()
    } catch (e) {
      return status.replaceChildren(el('p', { class: 'error', role: 'alert' }, e.message))
    }
    cx.filtered.set(filterKey, filters)
    const unset = emptyFilters(n, filters)
    if (unset.length) {
      es = []
      token = undefined
      loaded = false
      put(list)
      more.hidden = true
      return status.replaceChildren(note('Set ' + unset.map((e) => e.label).join(', ') + ' to list.'))
    }
    more.disabled = true
    if (n.stream) status.replaceChildren(live())
    else if (!loaded) status.replaceChildren(skeleton(n.layout === 'grid' || n.layout === 'board' ? 'cards' : 'rows', 4))
    const progress = n.follow && progressUpdates(() => { if (!signal.aborted) cx.reload(({ n, box }) => !box.contains(root) && progressRead(n)) })
    if (progress) signal.addEventListener('abort', progress.stop, { once: true })
    try {
      const r = await entriesFrom(n, signal, {
        progress,
        ask: { query, token: next, filters }, start: next !== undefined ? es : [],
        each: (x) => {
          if (mine !== gen) return
          es = x
          env.seen?.(n, es)
          loaded = true
          if (!frame) requestAnimationFrame(() => { frame = false; if (!ctx.life.signal.aborted) draw() }) // a stream draws once for the items that come together
          frame = true
        },
      })
      if (mine !== gen) return
      es = r.entries
      token = r.more
      loaded = true
      env.seen?.(n, es)
      draw()
      put(status, n.stream && note('The stream ended.'))
      if (progress && !signal.aborted) env.followEnded?.()
    } catch (e) {
      if (mine !== gen || signal.aborted || e.name === 'AbortError') return
      if (lostAccess(e.problem)) {
        es = []
        chosen.clear()
        next = token = undefined
        loaded = false
        env.seen?.(n, es)
        draw()
      }
      status.replaceChildren(failure(n.f, e, () => run(next)))
    } finally {
      if (progress && !signal.aborted) progress.finish()
      if (mine === gen) more.disabled = false
    }
  }

  // Search narrows the entries here, or asks the call where it takes a query; sort orders them.
  const searchBox = el('input', { type: 'search', class: 'search', placeholder: n.hint ?? (n.query ? 'Search' : 'Filter'), 'aria-label': n.hint ?? (n.query ? 'Search' : 'Filter'), autocomplete: 'off', value: local,
    oninput: (ev) => {
      clearTimeout(timer)
      if (n.query && n.me) timer = setTimeout(() => { query = ev.target.value.trim(); run() }, 250)
      else { local = ev.target.value.trim(); limit = SHOWN; draw() }
    } })
  // The sorts name what the entries are ordered by, and the direction turns about (collection_sort).
  let way
  const sortSelect = el('select', { onchange: (ev) => { sort = Number(ev.target.value); reverse = false; draw() } }, n.sorts.map((s, i) => el('option', { value: String(i) }, s.label)))
  const turn = el('button', { type: 'button', class: 'btn emph-quiet icon-only', onclick: () => { reverse = !reverse; draw() } })
  const sortBox = el('div', { class: 'sorter', role: 'group', 'aria-label': 'Sort', hidden: true }, el('label', {}, el('span', {}, 'Sort by'), sortSelect), turn)
  const acting = el('div', { class: 'acts' })
  const fillTools = () => {
    commandBar(acting, [...n.commands, ...(n.add && n.add.t !== 'note' ? [n.add] : [])], cx, { key: ctx.key + '/tools', kids: ctx.kids })
  }

  // The required filters are a form at its head, which lists when it is sent; the others list as they change (collection_filters).
  const heads = frows.filter(([e]) => e.head)
  const headForm = heads.length > 0 && el('form', { class: 'filters head', 'aria-label': 'List', onsubmit: (ev) => { ev.preventDefault(); run() } },
    heads.map(([, r]) => r.el), el('button', { type: 'submit', class: 'btn emph-primary' }, 'List'))
  const liveRows = frows.filter(([e]) => !e.head)
  const filters = liveRows.length > 0 && el('div', { class: 'filters' }, liveRows.map(([, r]) => r.el))
  if (filters) for (const type of ['input', 'change']) filters.addEventListener(type, () => { clearTimeout(timer); timer = setTimeout(() => run(), 250) })

  const searching = n.search || (n.query && n.me) // collection_search
  tools.append(el('div', { class: 'find' }, searching && el('span', { class: 'search-box' }, icon('search'), searchBox), sortBox), acting)
  fillTools()
  const output = n.layout === 'log' ? [el('div', { class: 'log-output' }, status, list)] : [status, list]
  add(root, headForm, filters, el('div', { class: 'tools-wrap' }, tools), bulkBar, ...output, showMore, more)
  if (reloadable(n)) {
    const again = () => run()
    cx.reloaders.set(again, { n, box: root })
    ctx.life.signal.addEventListener('abort', () => cx.reloaders.delete(again))
  }
  run()
  return {
    el: root,
    update: (x) => { n = x; fillTools(); draw() },
    keep: () => ({ local, sort, reverse, chosen: [...chosen] }),
    dispose: () => { release(rows, cx); release(bulkKids, cx); clearTimeout(timer); gen++ },
  }
}

export const DATA = { show: showPart, metric: metricPart, content: contentPart, record: recordPart, collection: collectionPart }
