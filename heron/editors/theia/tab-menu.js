// Context actions for the main editor groups (sparrow.heron.tools.theia.editor_tabs).
import { confirm, el, menu, overlayRoot, toast } from '../../../go/cmd/sparrow/shell/dom.js'
import { formatLocation, parseLocation } from '../../../go/cmd/sparrow/shell/nav.js'
import { href } from './targets.js'

// An editor built locally may have no route. Copy the original view input
// and address, never the active tab's fragment or the contents of a form.
export function tabLink(t, base) {
  if (!t || t.built || t.url || (!t.api && !t.facet)) return
  const path = t.api ? { api: t.api } : parseLocation(href(t))
  if (path.bad || (!path.api && !path.view)) return
  const link = new URL(base)
  link.username = link.password = link.search = ''
  link.hash = formatLocation({ ...path, state: t.address })
  return link.href
}

export function closeTargets(group, tab, action) {
  const at = group.indexOf(tab)
  if (at < 0) return []
  if (action === 'others') return group.filter(t => t !== tab)
  if (action === 'right') return group.slice(at + 1)
  if (action === 'all') return group
  return [tab]
}

// Remember edits to live forms only. Filters and ordinary search fields
// outside a form do not block closing. A cleared composer is clean again.
function drafts(root, signal) {
  const edits = new WeakMap()
  const value = input => input.type === 'checkbox' || input.type === 'radio' ? input.checked : input.value
  const remember = ({ target: input, type }) => {
    const form = input.form
    if (input.hasAttribute?.('data-filter') || !form?.matches('form.form') || !input.matches('input,textarea,select')) return
    if (!edits.has(form)) edits.set(form, new Map())
    const fields = edits.get(form)
    if (!fields.has(input)) fields.set(input, {
      before: type === 'input' || type === 'change' ? input.defaultValue : value(input),
      changed: false,
    })
    if (type === 'input' || type === 'change') fields.get(input).changed = true
  }
  for (const event of ['focusin', 'pointerdown', 'beforeinput', 'input', 'change']) {
    root.addEventListener(event, remember, { capture: true, signal })
  }
  return () => Array.from(root.querySelectorAll('form.form')).some(form => {
    for (const [input, edit] of edits.get(form) ?? []) if (edit.changed && value(input) !== edit.before) return true
    return false
  })
}

async function copy(link) {
  try {
    await navigator.clipboard.writeText(link)
    toast('Link copied', { tone: 'positive' })
  } catch {
    // Browsers on plain HTTP may not provide the Clipboard API.
    window.prompt('Copy Link', link)
  }
}

export function installTabMenu(shell) {
  const tracked = new WeakMap()
  const approved = new WeakSet()
  let popup

  async function close(group) {
    const edited = group.filter(tab => tracked.get(tab)?.dirty())
    if (edited.length) {
      const where = edited.length === 1 ? '“' + edited[0].title.label + '”' : edited.length + ' tabs'
      if (!await confirm('Discard changes in ' + where + '?', 'Discard', true)) return
    }
    for (const tab of group) {
      if (!tracked.has(tab)) continue
      approved.add(tab)
      try { tab.close() } finally { approved.delete(tab) }
    }
  }

  function show(event, keyboard) {
    const bar = shell.mainAreaTabBars.find(b => b.contentNode.contains(event.target) ||
      (keyboard && b.currentTitle?.owner.node.contains(event.target)))
    if (!bar) return
    const node = event.target.closest('.lm-TabBar-tab')
    const index = node ? Array.from(bar.contentNode.getElementsByClassName('lm-TabBar-tab')).indexOf(node) : -1
    const tab = (index >= 0 ? bar.titles[index] : keyboard && bar.currentTitle)?.owner
    const data = tracked.get(tab)
    if (!data) return
    event.preventDefault()
    event.stopPropagation()
    popup?.dispose()
    const group = bar.titles.map(title => title.owner).filter(t => tracked.has(t))
    const items = [['Close', 'one'], ['Close Others', 'others'], ['Close to the Right', 'right'], ['Close All', 'all']].map(([label, action]) => {
      const tabs = closeTargets(group, tab, action)
      return { label, disabled: !tabs.length, run: () => tracked.has(tab) && close(tabs) }
    })
    const link = tabLink(data.target, location.href)
    if (link) items.push({ divider: true }, { label: 'Copy Link', icon: 'link', run: () => tracked.has(tab) && copy(link) })

    // Anchor the shared menu at the pointer or at the focused editor's tab.
    const focused = document.activeElement
    const rect = (node ?? bar.contentNode.getElementsByClassName('lm-TabBar-tab')[bar.currentIndex] ?? bar.contentNode).getBoundingClientRect()
    const x = keyboard ? rect.left : event.clientX
    const y = keyboard ? rect.bottom : event.clientY
    const anchor = el('button', { type: 'button', disabled: true, 'aria-hidden': 'true',
      style: 'position:fixed;visibility:hidden;width:0;height:0;padding:0;border:none;left:' + x + 'px;top:' + y + 'px' })
    const { list } = menu(anchor, items, { align: 'start' })
    list.setAttribute('aria-label', tab.title.label)
    const dispose = () => {
      list.remove()
      anchor.remove()
      if (popup?.list === list) popup = undefined
    }
    popup = { list, tab, dispose }
    list.addEventListener('toggle', ev => {
      if (ev.newState !== 'closed') return
      dispose()
      // The positioning anchor cannot take focus. Preserve a new target
      // (including a confirmation dialog) when the action has one.
      if (document.activeElement === document.body && focused?.isConnected) focused.focus({ preventScroll: true })
    })
    overlayRoot().append(anchor, list)
    list.showPopover()
  }

  shell.mainPanel.node.addEventListener('contextmenu', event => show(event, false), true)
  shell.mainPanel.node.addEventListener('keydown', event => {
    if (event.key !== 'ContextMenu' && !(event.key === 'F10' && event.shiftKey)) return
    if (event.target.closest('input,textarea,select,[contenteditable=true]')) return
    show(event, true)
  }, true)

  return {
    track(tab, target, page) {
      tab.node.setAttribute('aria-keyshortcuts', 'Shift+F10')
      tracked.set(tab, { target, dirty: drafts(page.el, page.signal) })
      tab.disposed.connect(() => {
        if (popup?.tab === tab) popup.dispose()
        tracked.delete(tab)
      })
    },
    dirty(tab) { return tracked.get(tab)?.dirty() },
    requestClose(tab, accept) {
      if (approved.has(tab) || !tracked.get(tab)?.dirty()) accept()
      else void close([tab])
    },
  }
}
