// What the shell's modules share: building elements, icons, badges, times, toasts, dialogs and menus. No framework: plain DOM.
import { ICONS, iconFor as known } from './icons.js'
import { when } from './view.js'

const kids = (list) => list.flat().filter((x) => x != null && x !== false) // `a && b` leaves out what isn't there

/** An element with its attributes (`on...` adds a listener, a name the element has as a property sets it) and children. */
export const el = (tag, attrs = {}, ...rest) => {
  const e = document.createElement(tag)
  for (const [k, v] of Object.entries(attrs)) {
    if (k.startsWith('on')) e.addEventListener(k.slice(2), v)
    else if (v !== undefined && v !== false) k in e && k !== 'list' && k !== 'form' ? (e[k] = v) : e.setAttribute(k, v === true ? '' : v)
  }
  e.append(...kids(rest))
  return e
}
export const put = (parent, ...rest) => parent.replaceChildren(...kids(rest))
export const add = (parent, ...rest) => parent.append(...kids(rest))
export const $ = (id) => document.getElementById(id)
export const note = (text, cls = '') => el('p', { class: ('note ' + cls).trim() }, text)
export const failed = (text) => el('p', { class: 'error', role: 'alert' }, text)

/** What the page's parts reach each other by: set by app.js (the model, the calls, going to a place). */
export const env = { model: null, call: null, go: null, follow: null, token: () => '' }

// An embedded renderer can keep top-layer elements inside its style scope.
export const overlayRoot = () => env.overlayRoot ?? document.body

// -- Icons.

const NS = 'http://www.w3.org/2000/svg'
const hue = (s) => [...s].reduce((h, ch) => (h * 31 + ch.codePointAt(0)) % 360, 0)

/** A tile of the first letter of a text, in a colour the text gives: the mark of what has no icon. */
export const tile = (text) => {
  const s = String(text ?? '?').trim() || '?'
  return el('span', { class: 'icon tile', 'aria-hidden': 'true', style: `--hue:${hue(s)}` }, [...s][0].toUpperCase())
}

/** A Lucide icon by its name, none for a name with none and no `or` text to make a tile of; `label` says it for a person who can't see it. */
export function icon(name, { label, or } = {}) {
  const k = known(name)
  if (!k) return or === undefined ? undefined : tile(or)
  const s = document.createElementNS(NS, 'svg')
  for (const [a, v] of Object.entries({ viewBox: '0 0 24 24', fill: 'none', stroke: 'currentColor', 'stroke-width': 2, 'stroke-linecap': 'round', 'stroke-linejoin': 'round', class: 'icon', 'data-icon': k })) s.setAttribute(a, v)
  if (label) Object.entries({ role: 'img', 'aria-label': label }).forEach(([a, v]) => s.setAttribute(a, v))
  else s.setAttribute('aria-hidden', 'true')
  s.innerHTML = ICONS[k] // our own markup, written above
  return s
}

// -- Values.

/** A value as a badge: its text always shows, the tone only adds to it. */
export const chip = (b) => el('span', { class: 'badge tone-' + (b.tone ?? 'neutral') }, icon(b.icon), b.text)

/** A timestamp: relative or local, with the full time as its title. */
export function stamp(v) {
  const w = when(v)
  const far = w.text === w.full && !Number.isNaN(Date.parse(v)) // older or further than a week: the date, the time in the title
  return el('time', { datetime: v, title: w.full }, far ? new Date(v).toLocaleString(undefined, { dateStyle: 'medium', timeStyle: 'short' }) : w.text)
}

/** Text as a count of things, `3 notes`. */
export const count = (n, one, many = one + 's') => `${n} ${n === 1 ? one : many}`

// -- Loading, in the shape of what comes.

/** A placeholder in the shape of what is coming: lines of text, rows, cards or a metric. */
export function skeleton(shape = 'lines', n = 3) {
  const bar = (w) => el('span', { class: 'bar', style: `width:${w}%` })
  const out = {
    lines: () => Array.from({ length: n }, (_, i) => el('div', { class: 'sk-line' }, bar([92, 76, 84, 60][i % 4]))),
    rows: () => Array.from({ length: n }, () => el('div', { class: 'sk-row' }, el('span', { class: 'bar dot' }), el('span', { class: 'sk-stack' }, bar(48), bar(78)), bar(12))),
    cards: () => el('div', { class: 'sk-cards' }, Array.from({ length: n }, () => el('div', { class: 'sk-card' }, bar(50), bar(86), bar(70)))),
    metric: () => el('div', { class: 'sk-metric' }, bar(40), el('span', { class: 'bar big' })),
  }[shape]()
  return el('div', { class: 'skeleton sk-' + shape, 'aria-hidden': 'true' }, out)
}

// -- Notices and toasts.

const TONES = { info: 'info', positive: 'circle-check', caution: 'triangle-alert', critical: 'circle-alert', neutral: 'info' }
export const toneIcon = (tone) => icon(TONES[tone])

let lastSuccess

/** A message that goes by itself, with a way to undo what it says: it stays while it is hovered or has focus, and longer with an undo. Returns what dismisses it. */
export function toast(text, { tone = 'info', undo, ms = undo ? 9000 : 5000 } = {}) {
  const box = $('toasts') ?? overlayRoot().appendChild(el('div', { id: 'toasts', 'aria-live': 'polite' }))
  let timer
  const t = el('div', { class: 'toast tone-' + tone, role: tone === 'critical' ? 'alert' : 'status' }, toneIcon(tone), el('span', { class: 'say' }, text))
  const dismiss = () => {
    if (lastSuccess?.el === t) lastSuccess = undefined
    clearTimeout(timer)
    t.classList.add('leaving')
    setTimeout(() => t.remove(), 160)
  }
  if (tone === 'positive' && !undo) {
    if (lastSuccess && !lastSuccess.el.matches(':hover, :focus-within')) lastSuccess.dismiss()
    lastSuccess = { el: t, dismiss }
  }
  const arm = () => { clearTimeout(timer); timer = setTimeout(dismiss, ms) }
  if (undo) {
    t.append(el('button', { type: 'button', class: 'quiet', onclick: async (ev) => {
      ev.target.disabled = true
      try { await undo(); dismiss() } catch (e) { ev.target.disabled = false; toast(e.message, { tone: 'critical' }) }
    } }, 'Undo'))
  }
  t.append(el('button', { type: 'button', class: 'quiet icon-only', 'aria-label': 'Dismiss', onclick: dismiss }, icon('x')))
  for (const ev of ['mouseenter', 'focusin']) t.addEventListener(ev, () => clearTimeout(timer))
  for (const ev of ['mouseleave', 'focusout']) t.addEventListener(ev, arm)
  box.append(t)
  arm()
  return dismiss
}

// -- Dialogs and sheets: a modal `<dialog>` holds focus and closes on Escape by itself.

/**
 * Content in a dialog (in the middle) or a sheet (at the side), over the page. `close(value)` closes it, `closed` is the value it closed with
 * ('' where it was dismissed). Clicking the scrim dismisses it.
 */
export function modal(content, { kind = 'dialog', label, wide } = {}) {
  const d = el('dialog', { class: `modal ${kind}${wide ? ' wide' : ''}`, 'aria-label': label })
  d.append(el('div', { class: 'panel' }, content))
  overlayRoot().append(d)
  const closed = new Promise((done) => d.addEventListener('close', () => { d.remove(); done(d.returnValue) }, { once: true }))
  d.addEventListener('click', (ev) => { if (ev.target === d) d.close('') })
  d.showModal()
  return { dlg: d, panel: d.firstChild, close: (v = '') => d.close(v), closed }
}

/** The first entry of a form or the first control of a panel, focused: a dialog is shown before its content is in, so the browser has nothing to focus then. */
export const focusFirst = (root) => (root.querySelector('input:not([type=hidden]):not([disabled]), textarea, select') ?? root.querySelector('button.emph-primary'))?.focus({ preventScroll: true })

/** Content in a panel beside the page, where there is room for one that doesn't cover it, else as a modal sheet at the side. Escape closes it. */
export function sheet(content, { label } = {}) {
  const dock = $('dock')
  if (!dock || !matchMedia('(min-width: 1000px)').matches) return modal(content, { kind: 'sheet', label })
  dock.querySelectorAll('.sheet').forEach((x) => x._close())
  const panel = el('div', { class: 'panel' }, content)
  const box = el('aside', { class: 'sheet', 'aria-label': label }, panel)
  let done
  const closed = new Promise((r) => (done = r))
  const close = (v = '') => { box.remove(); dock.classList.toggle('open', dock.children.length > 0); done(v) }
  box._close = close
  box.addEventListener('keydown', (ev) => { if (ev.key === 'Escape') { ev.stopPropagation(); close() } })
  dock.append(box)
  dock.classList.add('open')
  box.querySelector('input:not([type=hidden]), textarea, select, button')?.focus({ preventScroll: true })
  return { dlg: box, panel, close, closed }
}

/** Closes the dialogs and the sheets that are open, as going to another place does. */
export function closeOverlays() {
  document.querySelectorAll('dialog.modal[open]').forEach((d) => d.close(''))
  document.querySelectorAll('#dock .sheet').forEach((x) => x._close())
}

/** A question in a dialog: whether the person agreed. A danger one starts on Cancel. */
export function confirm(question, label, danger) {
  const ok = el('button', { type: 'button', class: danger ? 'danger' : 'primary', onclick: () => m.close('ok') }, label)
  const no = el('button', { type: 'button', onclick: () => m.close('') }, 'Cancel')
  const m = modal([el('p', { class: 'ask' }, question), el('div', { class: 'buttons' }, no, ok)], { label: question })
  ;(danger ? no : ok).focus()
  return m.closed.then((v) => v === 'ok')
}

/** Whether to run code a facet brings, asked in a dialog: `no`, `always` or `run` (once, and for this code from now on). Starts on `no`. */
export function confirmCode(question) {
  const choose = (v) => () => m.close(v)
  const no = el('button', { type: 'button', class: 'btn emph-secondary', onclick: choose('no') }, "Don't run")
  const m = modal([el('p', { class: 'ask' }, el('b', {}, 'Run code from a facet?'), el('br'), question), el('div', { class: 'buttons' }, no,
    el('button', { type: 'button', class: 'btn emph-secondary', onclick: choose('always') }, 'Always'),
    el('button', { type: 'button', class: 'btn emph-primary', onclick: choose('run') }, 'Run'))], { label: 'Run code from a facet?' })
  no.focus()
  return m.closed.then((v) => v || 'no')
}

// -- Menus.

/** A menu of commands and links under a button. It closes on a choice, outside it and on Escape. Arrow keys move through it. */
export function menu(trigger, items, { align = 'end' } = {}) {
  const list = el('div', { class: 'menu', role: 'menu', popover: 'auto' })
  const entry = (it) => {
    if (it.divider) return el('hr', { role: 'separator' })
    if (it.href) return el('a', { href: it.href, role: 'menuitem', 'aria-current': it.current ? 'true' : undefined, onclick: () => list.hidePopover() }, icon(it.icon), it.label)
    return el('button', { type: 'button', role: 'menuitem', class: it.danger ? 'danger' : '', disabled: it.disabled, onclick: () => { list.hidePopover(); it.run() } }, icon(it.icon), it.label)
  }
  const enabled = () => [...list.children].filter((x) => x.getAttribute('role') === 'menuitem' && !x.disabled)
  list.addEventListener('keydown', (ev) => {
    if (ev.key === ' ' && ev.target.tagName === 'A') { ev.preventDefault(); ev.target.click(); return }
    const b = enabled()
    const at = b.indexOf(document.activeElement)
    const to = { ArrowDown: b[(at + 1) % b.length], ArrowUp: b[(at + b.length - 1) % b.length], Home: b[0], End: b.at(-1) }[ev.key]
    if (to) { ev.preventDefault(); to.focus() }
  })
  const position = () => {
    const r = trigger.getBoundingClientRect()
    list.style.setProperty('--trigger-width', r.width + 'px')
    const left = align === 'end' ? r.right - list.offsetWidth : r.left
    list.style.left = Math.max(8, Math.min(left, innerWidth - list.offsetWidth - 8)) + 'px'
    const below = innerHeight - r.bottom
    const up = below < list.scrollHeight + 12 && below < r.top
    list.style.maxHeight = Math.max(0, (up ? r.top : below) - 12) + 'px'
    list.style.top = (up ? r.top - list.offsetHeight - 4 : r.bottom + 4) + 'px'
    enabled()[0]?.focus()
  }
  // Choices can arrive after this menu opens.
  const replace = (next) => {
    list.replaceChildren(...next.map(entry))
    if (list.matches(':popover-open')) position()
  }
  replace(items)
  list.addEventListener('toggle', (ev) => {
    trigger.setAttribute('aria-expanded', String(ev.newState === 'open'))
    if (ev.newState === 'open') position()
    // A click or shortcut may already have moved focus to a new picker.
    else if (document.activeElement === document.body || list.contains(document.activeElement)) trigger.focus({ preventScroll: true })
  })
  trigger.setAttribute('aria-haspopup', 'menu')
  trigger.setAttribute('aria-expanded', 'false')
  // The browser must know which button owns the popover. Otherwise a second
  // press dismisses it on pointer down and reopens it on click.
  trigger.popoverTargetElement = list
  trigger.addEventListener('click', () => {
    if (!list.isConnected) (trigger.closest('dialog') ?? overlayRoot()).append(list)
  })
  list.addEventListener('toggle', (ev) => { if (ev.newState === 'closed') list.remove() })
  return { list, replace, dispose: () => list.remove() }
}

/** The name of a key as a person reads it, with the platform's modifier. */
export const mod = /Mac|iPhone|iPad/.test(navigator.platform) ? '⌘' : 'Ctrl'
