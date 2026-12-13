// The same keyboard and filtering behaviour for every toolbar picker
// (sparrow.heron.tools.theia.toolbar).
import { el, icon, overlayRoot, put } from '../../../go/cmd/sparrow/shell/dom.js'
import { pickerRows } from './targets.js'

export function picker(trigger, id, label, items, align) {
  const list = el('div', { id, role: 'listbox', 'aria-label': label })
  const input = el('input', { type: 'text', role: 'combobox', 'aria-label': label, placeholder: label,
    'aria-controls': id, 'aria-expanded': 'true', 'aria-autocomplete': 'list', autocomplete: 'off', spellcheck: false, autofocus: true })
  const popup = el('div', { class: 'hub-popover', popover: 'auto' },
    el('div', { class: 'hub-filter' }, icon('search'), input, el('kbd', {}, 'Esc')), list)
  overlayRoot().append(popup)
  trigger.popoverTargetElement = popup
  trigger.setAttribute('aria-haspopup', 'listbox')
  trigger.setAttribute('aria-expanded', 'false')
  const visible = () => popup.matches(':popover-open')
  let rows = []
  let active = -1
  const mark = index => {
    list.children[active]?.removeAttribute('aria-selected')
    active = index
    const option = list.children[active]
    if (!option) { input.removeAttribute('aria-activedescendant'); return }
    input.setAttribute('aria-activedescendant', option.id)
    option.setAttribute('aria-selected', 'true')
    option.scrollIntoView({ block: 'nearest' })
  }
  const choose = index => {
    const row = rows[index]
    if (!row) return
    if (!row.more) popup.hidePopover()
    row.run()
  }
  const draw = keep => {
    const result = pickerRows(items(), input.value, keep ? rows[active]?.id : undefined)
    rows = result.rows
    put(list, rows.length ? rows.map((row, i) => el('div', { role: 'option', id: id + '-' + i,
      'aria-current': row.current ? 'true' : undefined,
      onmousedown: ev => ev.preventDefault(), onclick: () => choose(i) },
    icon(row.icon) ?? icon('folder'), el('span', {}, row.label),
    row.detail && el('small', {}, row.detail), row.current && icon('check'))) :
      el('div', { class: 'hub-no-matches' }, 'No matches'))
    mark(result.index)
  }
  function position() {
    const rect = trigger.getBoundingClientRect()
    const width = popup.offsetWidth
    const left = align === 'center' ? (innerWidth - width) / 2 : align === 'right' ? rect.right - width : rect.left
    popup.style.left = Math.max(8, Math.min(innerWidth - width - 8, left)) + 'px'
    popup.style.top = rect.bottom + 5 + 'px'
  }
  input.addEventListener('input', () => draw(false))
  input.addEventListener('keydown', ev => {
    if (ev.isComposing) return
    if (ev.key === 'Tab') { popup.hidePopover(); return }
    if (ev.key === 'Enter') { ev.preventDefault(); choose(active); return }
    if (ev.key === 'ArrowUp' || ev.key === 'ArrowDown') {
      ev.preventDefault()
      if (rows.length) mark((active + (ev.key === 'ArrowDown' ? 1 : -1) + rows.length) % rows.length)
    }
  })
  popup.addEventListener('beforetoggle', ev => {
    const open = ev.newState === 'open'
    trigger.setAttribute('aria-expanded', String(open))
    if (open) {
      popup.style.visibility = 'hidden'
      input.value = ''
      draw(false)
      window.addEventListener('resize', position)
      requestAnimationFrame(() => {
        if (!visible()) return
        position()
        popup.style.removeProperty('visibility')
        mark(active)
        input.focus({ preventScroll: true })
      })
    } else {
      window.removeEventListener('resize', position)
      rows = []
      put(list)
    }
  })
  return { close: () => { if (visible()) popup.hidePopover() }, refresh: () => { if (visible()) draw(true) } }
}
