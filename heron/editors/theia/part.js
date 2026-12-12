import { sectionUpdates } from './updates.js'
import { BaseWidget } from '@theia/core/lib/browser/widgets'
import { nav, model } from '../../../go/cmd/sparrow/shell/session.js'
import { children, heldUnder, kindOfNode, opens, sectionEntry, titleOf } from '../../../go/cmd/sparrow/shell/nav.js'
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
    this.tree = new Branch(node, held, host, this.node)
    this.disposed.connect(() => this.tree.stop())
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

class Branch {
  constructor(place, held, host, node = el('div', { class: 'hub-nested' })) {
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
    const focus = this.node.contains(document.activeElement) ? document.activeElement?.dataset.key : undefined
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
    if (node.open && (!collection || error || !entries.length && !actions.length)) commands.push(link('Open ' + titleOf(model, node), node.icon, () => open(node, held), 'page'))
    for (const a of actions) {
      commands.push(link(a.label, a.icon ?? 'plus', () => activate(a), 'action:' + a.slot))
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
    const leaf = n => !n.collection && !n.entries && !children(model, nav, n).length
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
      const row = child(n, held)
      if (collection && leaf(n)) commands.push(row)
      else rows.push(row)
    }
    const buttons = items => el('div', { class: 'hub-commands', role: 'group', 'aria-label': 'Actions' }, items)
    if (commands.length) rows.unshift(buttons(commands))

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
        for (const el of this.node.querySelectorAll('[aria-current]')) el.removeAttribute('aria-current')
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
    if (more) rows.push(buttons(link('Load more…', 'ellipsis', more, 'more')))
    if (error) {
      const retry = link('Retry', 'refresh-cw', () => { this.stop(); this.start() }, 'retry')
      retry.title = error.message
      rows.push(buttons(retry))
    }
    put(this.node, rows)
    if (focus) Array.from(this.node.querySelectorAll('[data-key]')).find(r => r.dataset.key === focus)?.focus({ preventScroll: true })
    if (this.pending && !error) {
      const state = this.pending
      this.pending = undefined
      const chosen = collection?.select && entries.find(e => e.id === state[collection.select.state])
      if (chosen) follow(chosen)
      else open(node, held, state)
    }
  }
}
