// Native Theia workbench, fed exclusively by the hub's filtered navigation
// (sparrow.heron.tools.theia.sidebar, sparrow.heron.tools.theia.workbench).
import { BaseWidget } from '@theia/core/lib/browser/widgets'
import { createContainer, shell } from './workbench.js'
import { Part } from './part.js'
import { installTabMenu } from './tab-menu.js'
import { href, tabKey, target, projectAreas, scopedAreas } from './targets.js'
import { connect, nav, model } from '../../../go/cmd/sparrow/shell/session.js'
import { areas, heldUnder, opens, projects, titleOf } from '../../../go/cmd/sparrow/shell/nav.js'
import { watchSection } from '../../../go/cmd/sparrow/shell/sections.js'
import { explorer, listed } from '../../../go/cmd/sparrow/shell/view.js'
import { closeOverlays, el, env, icon, menu, toast } from '../../../go/cmd/sparrow/shell/dom.js'
import { Page } from '../../../go/cmd/sparrow/shell/draw.js'

const glyphs = new Map()
const icons = document.head.appendChild(el('style'))
// Only known icons from the shell's local set become CSS, never publisher markup.
function glyph(name) {
  const svg = icon(name) ?? icon('folder')
  const key = svg.dataset.icon
  if (!glyphs.has(key)) {
    const cls = 'hub-icon-' + glyphs.size
    const uri = encodeURIComponent(new XMLSerializer().serializeToString(svg))
    icons.sheet.insertRule('.' + cls + '::before { content:""; display:block; width:1em; height:1em; background:currentColor; mask:url("data:image/svg+xml,' + uri + '") center / contain no-repeat }')
    glyphs.set(key, cls)
  }
  return 'hub-icon ' + glyphs.get(key)
}

const tabs = new Map()
const tabMenu = installTabMenu(shell)
const side = new Map()
const catalogs = new Map()
let selected
let previous = new Set()
let generation = 0
let serial = 0
const button = (label, name, click) => el('button', { type: 'button', title: label, 'aria-label': label, onclick: click }, icon(name), el('span', {}, label))
const switcher = el('select', { 'aria-label': 'Switch project', title: 'Switch project' })
const tools = button('API explorer', 'braces')
const bar = el('header', { class: 'hub-bar' }, el('div', { class: 'hub-picker' }, icon('folder-kanban'), switcher, icon('chevron-down')), el('span', { class: 'hub-title' }), tools, button('Sign out', 'log-out', () => env.signOut()))
const toolbar = new BaseWidget()
toolbar.addClass('hub-toolbar')
toolbar.node.append(bar)
shell.topPanel.addWidget(toolbar)
let apiMenu

const narrow = matchMedia('(max-width: 640px)')
function fitEditor() {
  if (narrow.matches) void shell.collapsePanel('left')
}
narrow.addEventListener('change', fitEditor)

class Editor extends BaseWidget {
  onCloseRequest(msg) { tabMenu.requestClose(this, () => super.onCloseRequest(msg)) }

  onActivateRequest(msg) {
    super.onActivateRequest(msg)
    fitEditor()
    if (!this.node.contains(document.activeElement)) this.node.focus({ preventScroll: true })
  }
}

function editor(t, title, symbol, refresh = false) {
  if (!model || !t) return
  const facet = t.api ?? t.facet
  if (!model.facets[facet]) return toast('This place is unavailable.', { tone: 'caution' })
  const key = tabKey(selected?.id, t)
  const old = tabs.get(key)
  if (old) {
    if (refresh && !tabMenu.dirty(old)) old.page.reload()
    return shell.activateWidget(old.id)
  }
  const tab = new Editor()
  tabs.set(key, tab)
  tab.id = 'hub-tab-' + ++serial
  tab.title.label = title ?? model.facets[facet].title
  tab.title.caption = [selected?.entry?.title, tab.title.label].filter(Boolean).join(' / ')
  tab.title.closable = true
  tab.title.iconClass = glyph(symbol ?? model.facets[facet].icon)
  tab.addClass('hub-page')
  tab.node.tabIndex = -1
  const page = new Page({ facet, onhead(p) {
    // A named entry has its own heading in the body. Preserve any commands.
    page.head.hidden = !!page.taken || (!!t.entry && !p.summary && !p.actions?.length)
    if (!title && p.title) tab.title.label = p.title
    if (p.icon && !symbol) tab.title.iconClass = glyph(p.icon)
  } })
  tab.page = page
  tab.node.append(page.el)
  tabMenu.track(tab, t, page)
  tab.disposed.connect(() => { page.dispose(); tabs.delete(key) })
  if (t.api) page.show(explorer(model, model.facets[t.api]))
  else if (t.built) page.show(t.built, t)
  else void page.open({ ...t, label: title })
  void shell.addWidget(tab, { area: 'main' }).then(() => !tab.isDisposed && shell.activateWidget(tab.id))
}

function open(node, held, state, title) {
  const to = opens(model, nav, node, { held })
  if (to.note) return toast(to.note, { tone: 'caution' })
  if (to.link?.url) return window.open(to.link.url, '_blank', 'noopener,noreferrer')
  editor({ facet: to.facet, ...to.link, built: to.view, place: to.view && node.key, item: to.item, address: state, entry: !!title }, title ?? titleOf(model, node), node.icon)
}

const projectId = (node, entry) => JSON.stringify([node.key, entry.id])
function choices() {
  const current = selected?.id
  const options = [new Option('All resources', '')]
  for (const { node, snapshot } of catalogs.values()) {
    for (const e of snapshot.entries) if (e.id != null) options.push(new Option(e.title, projectId(node, e)))
    if (snapshot.more) options.push(new Option('Load more…', node.key))
  }
  if (current && !options.some(o => o.value === current)) {
    const pending = new Option('Choose a project…', current)
    pending.disabled = true
    options.unshift(pending)
  }
  switcher.replaceChildren(...options)
  switcher.value = current ?? ''
}

switcher.onchange = () => {
  const id = switcher.value
  if (!id) return select()
  for (const { node, snapshot } of catalogs.values()) {
    if (node.key === id) { switcher.value = selected?.id ?? ''; return snapshot.more?.() }
    const e = snapshot.entries.find(e => projectId(node, e) === id)
    if (e && snapshot.current()) return select(node, e)
  }
}

function select(node, entry) {
  const next = entry && { node, entry, id: projectId(node, entry), held: heldUnder(model, { node, thing: true, key: entry.id }) }
  if (next?.id === selected?.id) return
  closeOverlays()
  previous.clear()
  selected = next
  history.replaceState(null, '', location.pathname + location.search)
  choices()
  void layout(true)
}

function feed(node, held, emit) {
  return watchSection({ model, nav, node, held, signal: env.signal, call: env.call, entries: env.entries }, emit)
}

function clearSide() {
  generation++
  for (const { widget, parts } of side.values()) {
    for (const p of parts) p.dispose()
    widget.dispose()
  }
  side.clear()
}

async function layout(home) {
  const preferred = [...side].find(([, a]) => a.widget.isVisible)?.[0]
  clearSide()
  const mine = generation
  if (selected && !selected.held) return
  const groups = scopedAreas(areas(model, nav, selected?.node, selected?.held), previous)
  for (const key of projectAreas(groups)) previous.add(key)
  for (const area of groups) {
    if (mine !== generation) return
    const widget = createContainer({ id: 'area-' + ++serial })
    widget.setTitleOptions({ label: area.title, caption: area.title, iconClass: glyph(area.icon), closeable: false })
    const parts = area.nodes.map(node => new Part(node, area.scoped ? selected.held : undefined, { button, catalogs, editor, feed, open, select }))
    side.set(area.id, { widget, parts })
    let lists = 0
    for (const [i, part] of parts.entries()) {
      const section = widget.addSection(part, { order: i, initiallyCollapsed: !part.direct && lists++ >= 2, canHide: false })
      part.attachHeader(section)
    }
    await shell.addWidget(widget, { area: 'left', rank: side.size })
  }
  if (mine !== generation) return
  const active = side.get(preferred) ?? side.values().next().value
  if (active && !narrow.matches) void shell.revealWidget(active.widget.id)
  if (mine !== generation || !home) return
  const area = groups.find(a => a.nodes.some(n => n.purpose === 'home'))
  const n = area?.nodes.find(n => n.purpose === 'home') ?? groups[0]?.nodes[0]
  if (n) open(n, area?.scoped ? selected.held : undefined)
}

function reset(keepScope = false) {
  clearSide()
  for (const tab of tabs.values()) tab.dispose()
  for (const entry of catalogs.values()) entry.feed.dispose()
  catalogs.clear()
  apiMenu?.dispose()
  if (!keepScope) previous.clear()
  selected = keepScope && selected ? { id: selected.id, node: selected.node } : undefined
  choices()
}

function mount() {
  bar.querySelector('.hub-title').textContent = model.title
  apiMenu = menu(tools, listed(model).map(f => ({ label: f.title, icon: f.icon, run: () => editor({ api: f.name }, f.title, f.icon) })))
  for (const path of projects(model, nav)) {
    const node = path.at(-1)
    const source = { node, snapshot: { entries: [] } }
    catalogs.set(node.key, source)
    source.feed = feed(node, undefined, snapshot => {
      source.snapshot = snapshot
      if (selected?.node.key === node.key) {
        const entry = snapshot.entries.find(e => projectId(node, e) === selected.id)
        if (entry && !selected.held) {
          selected = { id: selected.id, node, entry, held: heldUnder(model, { node, thing: true, key: entry.id }) }
          void layout(true)
        } else if (!entry && !snapshot.more && selected.held) {
          clearSide()
          closeOverlays()
          selected = { id: selected.id, node }
        }
      }
      choices()
      for (const { parts } of side.values()) for (const p of parts) if (p.place === node) p.draw(snapshot)
    })
  }
  choices()
  void layout(!location.hash)
}

let activeNav
function route() {
  if (nav !== activeNav) { activeNav = nav; mount() }
  if (location.hash && (!selected || selected.held)) editor(target(location.hash))
}
Object.assign(env, {
  href,
  go(link, from, refresh) {
    if ((refresh || from?.title) && link.startsWith('#')) {
      if (location.hash !== link) history.pushState(null, '', link)
      return editor(target(link), from?.title, undefined, refresh)
    }
    if (location.hash === link) route()
    else location.hash = link
  },
  followEnded() {
    for (const { parts } of side.values()) for (const p of parts) p.reload({ snapshotsOnly: true })
  },
  afterCall() {
    for (const c of catalogs.values()) c.feed.reload()
    for (const { parts } of side.values()) for (const p of parts) p.reload()
  },
})
connect({
  route, reset, invalidated() { reset(true) },
  refresh() {
    for (const { parts } of side.values()) for (const p of parts) p.title.label = titleOf(model, p.place)
  },
})
