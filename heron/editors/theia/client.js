import { WebSocketConnectionProvider } from '@theia/core/lib/browser/messaging'
import { needsStreamProxy, streamFetch, streamPath } from './streams.js'
import { forwardedTransport } from './transport.js'
import { createVirtualWorkspace } from './virtual.js'
// Native Theia workbench, fed exclusively by the hub's filtered navigation
// (sparrow.heron.tools.theia.sidebar, sparrow.heron.tools.theia.workbench).
import { BaseWidget } from '@theia/core/lib/browser/widgets'
import { createContainer, shell, container } from './workbench.js'
import { picker } from './picker.js'
import { Part } from './part.js'
import { installTabMenu } from './tab-menu.js'
import { scopedDestinations, href, tabKey, target, projectAreas, scopedAreas } from './targets.js'
import { connect, nav, model } from '../../../go/cmd/sparrow/shell/session.js'
import { areas, heldUnder, opens, projects, titleOf } from '../../../go/cmd/sparrow/shell/nav.js'
import { watchSection } from '../../../go/cmd/sparrow/shell/sections.js'
import { listed } from '../../../go/cmd/sparrow/shell/view.js'
import { closeOverlays, confirm, el, env, icon, menu, mod, put, toast } from '../../../go/cmd/sparrow/shell/dom.js'
import { Page } from '../../../go/cmd/sparrow/shell/draw.js'

const gate = document.getElementById('gate')
env.overlayRoot = document.body.appendChild(el('div', { class: 'hub-overlays' }, gate))
const files = createVirtualWorkspace(container, env)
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
const switcher = button('Switch project', 'layers')
switcher.className = 'hub-picker'
const find = button('Go to…', 'search')
find.className = 'hub-find'
find.append(el('kbd', {}, mod + ' K'))
const tools = button('API explorer', 'braces')
const account = button('Hub and account', 'user-round')
const hub = el('strong')
const accountMenu = menu(account, [{ label: 'Sign out', icon: 'log-out', run: () => env.signOut() }])
accountMenu.list.classList.add('hub-account')
accountMenu.list.prepend(el('div', { role: 'presentation' }, icon('server'), hub))
const bar = el('header', { class: 'hub-bar' }, switcher, find, el('div', { class: 'hub-tools' }, tools, account))
const login = button('Connect to hub', 'log-in', () => {
  gate.hidden = false
  document.getElementById('token').focus()
})
login.hidden = true
const dismiss = button('Return to editor', 'arrow-left', () => { gate.hidden = true })
dismiss.className = 'btn'
gate.querySelector('.gate-card').append(dismiss)
gate.hidden = true
gate.addEventListener('keydown', event => { if (event.key === 'Escape') dismiss.click() })
const mode = document.body.dataset.mode
const badge = el('span', { class: 'hub-mode' }, icon(mode === 'workspace' ? 'terminal' : 'globe'), mode === 'workspace' ? 'Workspace' : 'Browser')
bar.append(login, badge)
const toolbar = new BaseWidget()
toolbar.addClass('hub-toolbar')
toolbar.node.append(bar)
shell.topPanel.addWidget(toolbar)
const scopes = picker(switcher, 'hub-scopes', 'Switch project', scopeItems, 'left')
const places = picker(find, 'hub-places', 'Search places and tabs', destinations, 'center')
const apis = picker(tools, 'hub-apis', 'Search APIs', () => listed(model).map(f => ({
  id: f.name, label: f.title, detail: f.name !== f.title ? f.name : undefined, icon: f.icon ?? 'braces', keywords: [f.name],
  run: () => editor({ api: f.name }, f.title, f.icon),
})), 'right')
document.addEventListener('keydown', event => {
  if (event.target.closest('.monaco-editor,.xterm') || !model || event.key.toLowerCase() !== 'k' || !(event.metaKey || event.ctrlKey) || event.altKey || event.shiftKey ||
    document.querySelector('dialog[open]')) return
  event.preventDefault()
  find.click()
})

function destinations() {
  const entries = []
  const editors = [...tabs.values()].map(tab => ({
    id: tab.id, scopeId: tab.scopeId, label: tab.title.label, detail: 'Tab · ' + tab.scope, keywords: [tab.scope],
    icon: 'panel-right', run: () => { if (!tab.isDisposed) void shell.activateWidget(tab.id) },
  }))
  for (const { widget, parts } of side.values()) {
    for (const part of parts) {
      if (!part.place.open && !part.place.collection && !part.direct) continue
      entries.push({ id: part.id, label: part.title.label, detail: widget.title.label, icon: part.place.icon,
        keywords: [...(part.place.keywords ?? []), widget.title.label], run: part.open })
    }
  }
  return scopedDestinations(selected?.id, editors, entries)
}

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
  if (t.api) {
    title = model.facets[facet].title + ' API'
    symbol = 'braces'
  }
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
  tab.scopeId = selected?.id
  tab.scope = selected?.entry?.title ?? 'All resources'
  tab.title.caption = [tab.scope, tab.title.label].filter(Boolean).join(' / ')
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
  if (t.api) page.explore()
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
function scopeItems() {
  const options = [{ id: '', label: 'All resources', icon: 'layers', current: !selected, run: () => select() }]
  for (const { node, snapshot } of catalogs.values()) {
    for (const entry of snapshot.entries) {
      if (entry.id == null) continue
      const id = projectId(node, entry)
      options.push({ id, label: entry.title, icon: node.icon ?? 'folder', current: id === selected?.id,
        run: () => { if (snapshot.current()) select(node, entry) } })
    }
    if (snapshot.more) options.push({ id: node.key, label: 'Load more…', icon: 'chevron-down', more: true, run: () => snapshot.more() })
  }
  return options
}

function choices() {
  files.select(selected)
  const title = selected ? selected.entry?.title ?? 'Choose a project…' : 'All resources'
  const name = selected?.node.icon ?? (selected ? 'folder' : 'layers')
  if (switcher.dataset.name !== name || switcher.querySelector('span').textContent !== title) {
    put(switcher, icon(name) ?? icon('folder'), el('span', {}, title), icon('chevron-down'))
    switcher.dataset.name = name
    switcher.title = title + ' · Switch project'
    switcher.setAttribute('aria-label', 'Switch project, ' + title)
  }
  scopes.refresh()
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
  for (const p of [scopes, places, apis]) p.close()
  if (accountMenu.list.matches(':popover-open')) accountMenu.list.hidePopover()
  hub.textContent = ''
  document.title = 'Sparrow · Theia'
  if (!keepScope) {
    previous.clear()
    files.reset()
  }
  selected = keepScope && selected ? { id: selected.id, node: selected.node } : undefined
  choices()
}

function mount() {
  gate.hidden = true
  hub.textContent = model.title
  document.title = model.title + ' · Theia'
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
        } else if (entry) {
          selected.entry = entry
        } else if (!snapshot.more && selected.held) {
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
  void layout(!location.hash && !shell.mainAreaTabBars.some(b => b.titles.length))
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
  stream: needsStreamProxy(mode, performance.getEntriesByType('navigation')[0]?.nextHopProtocol) ? streamFetch(WebSocketConnectionProvider.createProxy(container, streamPath)) : undefined,
  transport: mode === 'workspace' ? connect => forwardedTransport(location.origin, connect) : undefined,
  beforeSignOut() {
    if (!files.hasChanges() && ![...tabs.values()].some(tab => tabMenu.dirty(tab))) return true
    return confirm('Discard unsaved project files and form changes?', 'Discard and sign out', true)
  },
  hubAvailable(available) { login.hidden = !available },
  route, reset, invalidated() { reset(true) },
  refresh() {
    for (const { parts } of side.values()) for (const p of parts) p.title.label = titleOf(model, p.place)
  },
})
