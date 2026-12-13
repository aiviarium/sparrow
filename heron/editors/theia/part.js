import { headerActions } from './targets.js'
import { iconFor } from '../../../go/cmd/sparrow/shell/icons.js'
import { sectionUpdates } from './updates.js'
import { BaseWidget } from '@theia/core/lib/browser/widgets'
import { nav, model } from '../../../go/cmd/sparrow/shell/session.js'
import { children, directPage, heldUnder, kindOfNode, opens, sectionEntry, titleOf } from '../../../go/cmd/sparrow/shell/nav.js'
import { el, menu, put } from '../../../go/cmd/sparrow/shell/dom.js'
import { Page, runCommand } from '../../../go/cmd/sparrow/shell/draw.js'

let serial = 0

// The native section owns its tree. Its descendants own their subscriptions
// only while expanded (sparrow.heron.tools.theia.sidebar).
export class Part extends BaseWidget {
  constructor(node, held, host) {
    super()
    this.id = 'hub-section-' + ++serial
    this.place = node
    this.title.label = titleOf(model, node)
    this.title.caption = this.title.label
    this.addClass('hub-section')
    this.node.tabIndex = -1
    this.node.setAttribute('aria-label', this.title.label)
    this.direct = directPage(model, nav, node)
    this.actions = toolbar()
    this.open = () => { if (!this.isDisposed) host.open(node, held) }
    this.row = host.button(this.title.label, node.icon, this.open)
    this.row.className = 'hub-item'
    this.tree = new Branch(node, held, host, this.node, this.actions)
    this.tree.onList = (collection, error) => error && !collection ? this.direct : this.setDirect(directPage(model, nav, node, collection))
    this.title.changed.connect(() => {
      this.node.setAttribute('aria-label', this.title.label)
      if (this.launch) {
        this.launch.title = 'Open ' + this.title.label
        this.launch.setAttribute('aria-label', this.launch.title)
      }
      this.row.title = this.title.label
      this.row.setAttribute('aria-label', this.title.label)
      this.row.querySelector('span').textContent = this.title.label
    })
    this.disposed.connect(() => this.tree.stop())
  }

  attachHeader(section) {
    this.section = section
    this.heading = toolbar()
    this.heading.append(this.actions)
    if (this.place.open || this.place.collection) {
      this.launch = this.tree.host.button('Open ' + this.title.label, 'arrow-up-right', this.open)
      this.heading.append(this.launch)
    }
    section.headerElement.append(this.heading)
    this.setDirect(this.direct)
  }

  setDirect(direct) {
    if (!this.section) return
    this.direct = direct
    const changed = this.section.hasClass('hub-direct') !== direct
    this.section.node.classList.toggle('hub-direct', direct)
    if (direct) {
      if (this.row.parentNode !== this.node) put(this.node, this.row, this.actions)
    } else if (this.actions.parentNode !== this.heading) this.heading.prepend(this.actions)
    if (changed) this.section.parent?.fit()
    return direct
  }

  onActivateRequest(msg) {
    super.onActivateRequest(msg)
    if (!this.node.contains(document.activeElement)) (this.node.querySelector('button') ?? this.node).focus({ preventScroll: true })
  }
  onAfterShow(msg) { super.onAfterShow(msg); this.tree.start() }
  onAfterAttach(msg) { super.onAfterAttach(msg); if (this.isVisible) this.tree.start() }
  // A hidden area still owns its expanded sections. Only an explicit
  // fold or disposal ends their reads.
  fold() { this.tree.stop(); this.node.replaceChildren() }
  draw(snapshot) { this.tree.draw(snapshot) }
  reload(options) { this.tree.reload(options) }
}

// A command writes the same state as on the page. A tree follows that
// selection without mounting a second copy of the page behind the sidebar.
class CommandPage extends Page {
  draw() { this.changed() }
}

// The header itself folds the section. A command in it must never fold it.
function toolbar() {
  const stop = event => event.stopPropagation()
  return el('div', { class: 'hub-commands', onclick: stop, onkeydown: stop })
}

class Branch {
  constructor(place, held, host, node = el('div', { class: 'hub-nested' }), tools) {
    this.tools = tools
    this.place = place
    this.held = held
    this.host = host
    this.node = node
    this.expanded = new Set()
    this.branches = new Map()
    this.menus = []
  }

  start() {
    if (this.context) return
    const node = this.place
    this.context = new CommandPage({
      facet: opens(model, nav, node, { held: this.held }).facet,
      onstate: state => { this.pending = state },
    })
    const catalog = this.host.catalogs.get(node.key)
    if (catalog) this.draw(catalog.snapshot)
    else if (!node.open && !node.collection) this.draw({ current: () => true, entries: [], actions: [] })
    else this.feed = sectionUpdates(emit => this.host.feed(node, this.held, emit), snapshot => this.draw(snapshot))
  }

  reload(options) {
    this.feed?.reload(options)
    for (const child of this.branches.values()) child.reload(options)
  }

  stop() {
    this.feed?.dispose()
    this.feed = undefined
    this.context?.dispose()
    this.context = this.pending = undefined
    for (const child of this.branches.values()) child.stop()
    this.branches.clear()
    this.clearMenus()
    this.tools?.replaceChildren()
  }

  clearMenus() {
    for (const menu of this.menus) menu.dispose()
    this.menus = []
  }

  draw(snapshot) {
    if (!this.context || !snapshot?.current?.()) return
    const { button, catalogs, editor, open, select } = this.host
    const { place: node, held, context: cx } = this
    const { collection, entries, actions, more, error } = snapshot
    const current = () => this.context === cx && snapshot.current()
    const activate = (n) => {
      if (!current()) return
      if (n.t === 'link' && !n.url && (!n.present || n.present === 'page')) return editor({ facet: snapshot.facet, ...n }, n.label, n.icon)
      cx.state = snapshot.page?.state
      runCommand(n.t === 'form' && n.present === 'page' ? { ...n, present: 'dialog' } : n, cx)
    }
    const focus = this.node.contains(document.activeElement) || this.tools?.contains(document.activeElement) ? document.activeElement.dataset.key : undefined
    const rows = []
    const commands = []
    const link = (label, name, run, key) => {
      const row = button(label, name, () => { if (current()) run() })
      row.dataset.key = key
      row.className = 'hub-item'
      if (this.picked === key) row.setAttribute('aria-current', 'true')
      return row
    }
    this.clearMenus()
    const nested = children(model, nav, node)
    if (!this.tools && node.open) commands.push({ label: 'Open ' + titleOf(model, node), icon: 'arrow-up-right', run: () => open(node, held) })
    for (const a of actions) {
      commands.push({ label: a.label, icon: iconFor(a.icon), menu: a.menu, danger: a.emphasis === 'danger', run: () => activate(a) })
    }

    // Only the visible branches of this exact place survive a refresh.
    const next = new Map()
    const toggle = key => {
      if (!current()) return
      if (!this.expanded.delete(key)) this.expanded.add(key)
      this.draw(snapshot)
    }
    const folder = (key, label, row, contents) => {
      const expanded = this.expanded.has(key)
      const arrow = button((expanded ? 'Collapse ' : 'Expand ') + label, 'chevron-right', () => toggle(key))
      arrow.dataset.key = 'toggle:' + key
      arrow.className = 'hub-toggle'
      arrow.setAttribute('aria-expanded', String(expanded))
      return el('div', {}, el('div', { class: 'hub-entry' }, arrow, row), expanded && contents())
    }
    const leaf = n => directPage(model, nav, n)
    const child = (n, item) => {
      const title = titleOf(model, n)
      const key = JSON.stringify([n.key, item?.value])
      if (leaf(n)) return link(title, n.icon, () => open(n, item), key)
      return folder(key, title, link(title, n.icon, () => toggle(key), key), () => {
        const branch = this.branches.get(key) ?? new Branch(n, item, this.host)
        next.set(key, branch)
        branch.start()
        return branch.node
      })
    }
    // A direct leaf can be the sole route to a page command after the
    // planner merges duplicate links. Keep it with the other buttons.
    for (const n of nested) {
      if (collection && leaf(n)) commands.push({ label: titleOf(model, n), icon: iconFor(n.icon), run: () => open(n, held) })
      else rows.push(child(n, held))
    }

    const follow = (e) => {
      const to = sectionEntry(collection, entries, e)
      if (!to) return
      if (catalogs.has(node.key)) return select(node, e)
      this.picked = e.key
      if (to.link?.url) return window.open(to.link.url, '_blank', 'noopener,noreferrer')
      if (to.link) return editor({ facet: snapshot.facet, ...to.link, entry: true }, to.title, node.icon)
      open(node, held, to.state, to.title)
    }
    const kids = children(model, nav, node, true)
    for (const e of entries) {
      if (e.id == null) continue
      const row = link(e.title, node.icon, () => {
        for (const item of this.node.querySelectorAll('[aria-current]')) item.removeAttribute('aria-current')
        row.setAttribute('aria-current', 'true')
        follow(e)
      }, e.key)
      const meta = [e.status?.text, ...(e.badges ?? []).map(b => b.text)].filter(Boolean)
      if (meta.length) row.append(el('small', {}, meta.join(' · ')))
      row.title = [e.title, e.subtitle, e.summary, ...meta].filter(Boolean).join('\n')
      let entry = row
      const available = e.actions.filter(a => a.t === 'link' || a.enabled)
      if (available.length) {
        const more = button('Actions for ' + e.title, 'ellipsis')
        more.className = 'hub-more'
        this.menus.push(menu(more, available.map(a => ({ label: a.label, icon: a.icon, run: () => activate(a) }))))
        entry = el('div', { class: 'hub-entry' }, row, more)
      }
      if (kids.length && kindOfNode(model, node) && !catalogs.has(node.key)) {
        const item = heldUnder(model, { node, thing: true, key: e.id })
        entry = folder(e.key, e.title, entry, () => el('div', { class: 'hub-nested' }, kids.map(n => child(n, item))))
      }
      rows.push(entry)
    }
    for (const [key, branch] of this.branches) if (!next.has(key)) branch.stop()
    this.branches = next
    if (more) rows.push(link('Load more…', 'ellipsis', more, 'more'))
    if (error) commands.unshift({
      label: 'Retry ' + titleOf(model, node) + (error.message ? ' — ' + error.message : ''),
      icon: 'refresh-cw', run: () => { this.stop(); this.start() },
    })
    const tools = this.tools ?? toolbar()
    const grouped = headerActions(commands)
    const buttons = grouped.buttons.map(a => link(a.label, a.icon, a.run, 'action:' + a.label))
    if (grouped.menu.length) {
      const trigger = button('More actions for ' + titleOf(model, node), 'ellipsis')
      trigger.dataset.key = 'menu'
      this.menus.push(menu(trigger, grouped.menu.map(a => ({ ...a, run: () => { if (current()) a.run() } }))))
      buttons.push(trigger)
    }
    put(tools, buttons)
    const direct = this.onList?.(collection, error)
    if (!this.tools && commands.length) rows.unshift(tools)
    if (!direct) put(this.node, rows)
    if (focus) [...tools.querySelectorAll('[data-key]'), ...this.node.querySelectorAll('[data-key]')].find(r => r.dataset.key === focus)?.focus({ preventScroll: true })
    if (this.pending && !error) {
      const state = this.pending
      this.pending = undefined
      const chosen = collection?.select && entries.find(e => e.id === state[collection.select.state])
      if (chosen) follow(chosen)
      else open(node, held, state)
    }
  }
}
