// Entries: the controls a form's fields and a view's `input` elements are asked with, each taking the values of its type and giving them back
// as JSON (sparrow.views.rendering.forms). They read the schema through env.model and the things a choice offers through env.entries.
import { choicesOf, controlOf, emptyIsAbsent, fromBase64, fromHex, itemsOf, kind, lookupIn, lookupOf, members, shape, title, toBase64, toHex, valueTitle } from './view.js'
import { el, env, icon, put } from './dom.js'

let uid = 0
const m = () => env.model
const helpOf = (s) => s.description ?? shape(m(), s).description

// An entry: its element, `get` for the value (undefined where unset, throwing where what is entered isn't one), `set` to show a value, and its main control.
const field = (node, get, control, set) => ({ el: node, get, control, set })

/**
 * A labelled entry, with its help, a mark where it is required and a hint where it is optional (form_optional). An optional entry that
 * has an empty state of its own is unset when it is empty; one that has none, a bool, a struct, a union, a list or a map, has a box
 * beside its label that sets it. `on` is whether such an entry starts set, `star` whether to mark a required entry, `hint` whether
 * to say that an entry is optional. A row without a label draws none.
 */
export function row(label, help, e, required, { on = true, star = required, hint = true } = {}) {
  const id = 'e' + ++uid
  if (e.control) e.control.id = id
  const toggled = !required && !e.blank
  // A toggled entry is set where it holds a value: a person touching it sets it, the box beside its label takes it back.
  const wrap = toggled ? el('div', { class: 'bare' + (on ? '' : ' unset') }, e.el) : e.el
  const use = toggled && el('input', { type: 'checkbox', checked: on, 'aria-label': 'Include ' + label, title: 'Include ' + label, onchange: (ev) => wrap.classList.toggle('unset', !ev.target.checked) })
  if (use) for (const ev of ['input', 'change']) wrap.addEventListener(ev, () => { use.checked = true; wrap.classList.remove('unset') })
  const text = label !== undefined && el(e.control ? 'label' : 'span', { class: 'label', ...(e.control && { for: id }) }, label,
    star && el('b', { class: 'req', title: 'Required' }, '*'), !required && e.blank && hint && el('span', { class: 'opt' }, 'optional'))
  return {
    el: el('div', { class: 'row' }, (use || text) && el('div', { class: 'head' }, use, text), wrap, help && el('small', { class: 'help' }, help)),
    get: () => (toggled && !use.checked ? undefined : e.get()),
    set: (v) => e.set?.(v),
    hasSet: !!e.set,
  }
}

const TYPES = { email: 'email', uri: 'url' }
const HINTS = { time: '12:30:00Z', 'date-time': '2026-01-31T12:30:00Z' }

/**
 * An entry that takes the values of a type. `how` is the form's entry: its control, the options and choices it offers, its placeholder,
 * and the facet `f` whose keys an entry inside it may offer (key_options).
 */
export function entry(s, init, required = true, how = {}) {
  const e = build(s, init, required, how)
  e.blank = !e.fixed && emptyIsAbsent(m(), s) // a slider always holds a value
  return e
}

function build(s, init, required, how) {
  const u = shape(m(), s)
  if (how.choices?.length) return choices(how.choices, init, how.control, required, how.blank)
  if (how.options?.t === 'collection') return choice(how.options, init, kind(u) === 'list')
  const look = how.lookup ?? (how.f && lookupOf(m(), how.f, s))
  if (look) return lookup(u, look, init, required)
  const inner = { f: how.f }
  switch (kind(u)) {
    case 'unit': return field(el('span'), () => null)
    case 'bool': {
      const toggle = (how.control ?? controlOf(m(), s)) === 'toggle'
      const i = el('input', { type: 'checkbox', checked: !!init, role: toggle ? 'switch' : undefined, class: toggle ? 'switch' : undefined })
      return field(i, () => i.checked, i, (v) => { i.checked = !!v })
    }
    case 'enum': {
      const opts = u.enum.map((v) => ({ value: v, label: valueTitle(u, v) }))
      return choices(opts, init, how.control, required, how.blank)
    }
    case 'number': {
      const slider = (how.control ?? controlOf(m(), s)) === 'slider' && u.minimum !== undefined && u.maximum !== undefined
      const i = el('input', { type: slider ? 'range' : 'number', step: u.type === 'integer' ? 1 : 'any', min: u.minimum, max: u.maximum, value: init ?? '', placeholder: how.placeholder })
      if (slider) {
        const out = el('output', {}, String(init ?? u.minimum))
        i.addEventListener('input', () => (out.textContent = i.value))
        return { ...field(el('span', { class: 'slider' }, i, out), () => (i.value === '' ? undefined : Number(i.value)), i, (v) => { i.value = v ?? ''; out.textContent = i.value }), fixed: true }
      }
      return field(i, () => (i.value === '' ? undefined : Number(i.value)), i, (v) => { i.value = v ?? '' })
    }
    case 'text': return text(u, how.control ?? controlOf(m(), s), init, required, how.placeholder)
    case 'bytes': return bytes(u, how.control ?? controlOf(m(), s), init, required)
    case 'struct': {
      const rows = members(m(), u).map(([name, , c]) => [name, row(title(c, name), helpOf(c), entry(c, init?.[name], u.required.includes(name), inner), u.required.includes(name), { on: init?.[name] !== undefined })])
      return field(el('fieldset', { class: 'group' }, rows.map((r) => r[1].el)), () => Object.fromEntries(rows.map(([n, r]) => [n, r.get()]).filter((x) => x[1] !== undefined)))
    }
    case 'union': {
      const ms = members(m(), u)
      const sel = el('select', { 'aria-label': 'Variant' }, ms.map(([n, , c]) => el('option', { value: n, selected: n in (init ?? {}) }, title(c, n))))
      const holder = el('div')
      let sub
      const pick = () => {
        const [, , c] = ms.find((x) => x[0] === sel.value)
        sub = entry(c, init?.[sel.value], true, inner)
        put(holder, helpOf(c) && el('small', { class: 'help' }, helpOf(c)), sub.el)
      }
      sel.addEventListener('change', () => { init = undefined; pick() })
      pick()
      return field(el('div', { class: 'union' }, sel, holder), () => ({ [sel.value]: sub.get() }))
    }
    case 'list': {
      const many = items(init ?? [], (v) => entry(itemsOf(m(), s), v, true, inner), u.maxItems)
      return field(many.el, many.get)
    }
    case 'map': {
      const pair = !!u.items
      const [ks, vs] = pair ? u.items.prefixItems : [{ type: 'string' }, u.additionalProperties]
      const many = items(pair ? init ?? [] : Object.entries(init ?? {}), ([a, b] = []) => {
        const x = entry(ks, a, true, inner)
        const y = entry(vs, b, true, inner)
        return field(el('span', { class: 'pair' }, x.el, y.el), () => [x.get(), y.get()])
      }, u.maxItems)
      return field(many.el, () => (pair ? many.get() : Object.fromEntries(many.get())))
    }
  }
  const t = el('textarea', { value: init === undefined ? '' : JSON.stringify(init), placeholder: 'JSON' })
  return field(t, () => {
    try {
      return t.value.trim() ? JSON.parse(t.value) : undefined
    } catch {
      throw new Error('The JSON entered is not valid.')
    }
  }, t)
}

// A choice among values: a few as a segmented control, more as a list to pick from. `init` is a value of the type.
function choices(opts, init, control, required, blank = 'None') {
  const same = (a, b) => JSON.stringify(a) === JSON.stringify(b)
  if (init === undefined && required && opts.length) init = opts[0].value // a required choice starts on its first value
  if (opts.length <= 4 && control !== 'choice') {
    if (!required) opts = [{ value: undefined, label: blank }, ...opts] // an optional choice can be put back to none
    const name = 'c' + ++uid
    const radios = opts.map((o, i) => el('label', { class: 'seg' }, el('input', { type: 'radio', name, value: String(i), checked: same(o.value, init) }), el('span', {}, icon(o.icon), o.label ?? String(o.value))))
    const group = el('div', { class: 'segmented', role: 'radiogroup' }, radios)
    const get = () => { const r = group.querySelector('input:checked'); return r ? opts[Number(r.value)].value : undefined }
    return field(group, get, group.querySelector('input') ?? undefined, (v) => { const i = opts.findIndex((o) => same(o.value, v)); const r = group.querySelectorAll('input')[i]; if (r) r.checked = true })
  }
  const sel = el('select', {}, el('option', { value: '' }, required ? 'Choose...' : blank), opts.map((o, i) => el('option', { value: String(i), selected: same(o.value, init) }, o.label ?? String(o.value))))
  return field(sel, () => (sel.value === '' ? undefined : opts[Number(sel.value)].value), sel, (v) => { const i = opts.findIndex((o) => same(o.value, v)); sel.value = i < 0 ? '' : String(i) })
}

// Text by its control: a line, lines, Markdown, code, a secret, a date, a time of day or a moment (which is asked in the person's zone and sent as UTC).
function text(u, control, init, required, placeholder) {
  const unset = (v) => (v === '' && !required ? undefined : v)
  const lens = { minLength: u.minLength, maxLength: u.maxLength }
  if (['multiline', 'markdown', 'code'].includes(control)) {
    const t = el('textarea', { ...lens, rows: control === 'multiline' ? 4 : 8, class: control, spellcheck: control !== 'code', placeholder: placeholder ?? (control === 'markdown' ? 'Markdown' : undefined), value: init ?? '' })
    return field(t, () => unset(t.value), t, (v) => { t.value = v ?? '' })
  }
  if (control === 'date') {
    const i = el('input', { type: 'date', value: init ?? '' })
    return field(i, () => unset(i.value), i, (v) => { i.value = v ?? '' })
  }
  if (control === 'time') {
    const zone = /(z|[+-]\d\d:\d\d)$/i.exec(init ?? '')?.[0] ?? 'Z'
    const i = el('input', { type: 'time', step: 1, title: 'Time zone ' + zone, value: init?.slice(0, 8) ?? '' })
    return field(i, () => (i.value ? (i.value.length === 5 ? i.value + ':00' : i.value) + zone : unset('')), i)
  }
  if (control === 'date_time') {
    const d = new Date(init ?? NaN)
    const i = el('input', { type: 'datetime-local', step: 1, value: Number.isNaN(+d) ? '' : new Date(d - d.getTimezoneOffset() * 6e4).toISOString().slice(0, 19) })
    return field(i, () => (i.value ? new Date(i.value).toISOString() : unset('')), i)
  }
  const secret = control === 'secret'
  const i = el('input', { ...lens, type: secret ? 'password' : TYPES[u.format] ?? 'text', autocomplete: secret ? 'new-password' : 'off', placeholder: placeholder ?? HINTS[u.format], value: secret ? '' : init ?? '' })
  return field(i, () => unset(i.value), i, (v) => { i.value = v ?? '' })
}

// A file: its bytes as base64, read when it is chosen; one that is set stays unless another is chosen.
function file(init) {
  let data = init
  let reading = false
  const i = el('input', { type: 'file' })
  i.addEventListener('change', () => {
    const f = i.files[0]
    data = f ? undefined : init
    if (!f) return
    reading = true
    const r = new FileReader()
    r.onloadend = () => { reading = false; data = r.result?.slice(r.result.indexOf(',') + 1) }
    r.readAsDataURL(f)
  })
  return field(el('span', {}, i, init !== undefined && el('small', { class: 'help' }, 'One is set. Choose another to replace it.')), () => {
    if (reading) throw new Error('The file is still being read.')
    return data
  }, i)
}

// Bytes, asked as a file, as hexadecimal digits or as text, sent as their UTF-8; a person may choose a file for any of them (bytes_controls).
function bytes(u, control, init, required) {
  const holder = el('span', { class: 'bytes-entry' })
  let cur
  const decode = (b64) => new TextDecoder().decode(fromBase64(b64))
  const pick = (how) => {
    if (how === 'file') cur = file(init)
    else if (how === 'hex') {
      const i = el('input', { type: 'text', class: 'hex', spellcheck: false, placeholder: 'Hexadecimal digits', value: init === undefined ? '' : toHex(fromBase64(init)) })
      cur = field(i, () => {
        if (!i.value.trim()) return required ? '' : undefined
        const b = fromHex(i.value)
        if (!b) throw new Error('Enter hexadecimal digits, two for each byte.')
        return toBase64(b)
      }, i)
    } else {
      const t = text({}, how, init === undefined ? undefined : decode(init), required)
      cur = field(t.el, () => {
        const v = t.get()
        return v === undefined ? undefined : toBase64(new TextEncoder().encode(v))
      }, t.control)
    }
    put(holder, cur.el, how !== 'file' && el('button', { type: 'button', class: 'link', onclick: () => pick('file') }, 'Use a file'))
  }
  pick(control ?? 'file')
  return field(holder, () => cur.get(), holder.querySelector('input, textarea') ?? undefined)
}

// A key, typed, or picked among the things of the facet that keeps them, which are read when the person turns to the entry and, where their collection has a search, again as the person types (key_options).
function lookup(u, how, init, required) {
  const id = 'k' + ++uid
  const list = el('datalist', { id })
  const number = kind(u) === 'number'
  const i = el('input', { type: number ? 'number' : 'text', autocomplete: 'off', value: init ?? '' })
  i.setAttribute('list', id)
  let found
  let timer
  const load = async (query) => {
    found ??= Promise.all(how.targets.map((t) => env.mainView(t.facet).then((v) => lookupIn(m(), t, v))))
    const cs = await found
    const each = await Promise.all(cs.map(async (c, k) => (c ? choicesOf((await env.entries(c, undefined, { ask: { query } })).entries, how.targets[k]) : [])))
    list.replaceChildren(...each.flat().map((x) => el('option', { value: String(x.value) }, x.title)))
  }
  let first
  i.addEventListener('focus', () => { first ??= load().catch(() => {}) })
  i.addEventListener('input', () => {
    clearTimeout(timer)
    timer = setTimeout(async () => { if ((await found)?.some((c) => c?.query)) load(i.value.trim()).catch(() => {}) }, 250)
  })
  return field(el('span', {}, i, list), () => (i.value === '' ? (required && !number ? '' : undefined) : number ? Number(i.value) : i.value), i)
}

// One of the things of a collection, by its title; the entry takes the thing's key. For a list, several, whose keys it takes in the order the things came (form_options).
function choice(n, init, several = false) {
  const none = (t) => el('option', { value: '' }, t)
  const sel = el('select', { multiple: several }, several ? [] : none('Loading...'))
  const want = new Set((several ? init ?? [] : init === undefined ? [] : [init]).map((x) => JSON.stringify(x)))
  env.entries(n).then(({ entries }) => {
    sel.replaceChildren(...(several ? [] : [none('Choose...')]), ...entries.filter((e) => e.key !== undefined).map((e) => el('option', { value: e.key, selected: want.has(e.key) }, e.title)))
  }, (e) => { if (e.name !== 'AbortError') sel.replaceChildren(none("The options can't be loaded: " + (e.problem?.detail ?? e.message))) })
  if (several) return field(sel, () => [...sel.selectedOptions].map((o) => JSON.parse(o.value)), sel)
  return field(sel, () => (sel.value === '' ? undefined : JSON.parse(sel.value)), sel, (v) => { sel.value = v === undefined ? '' : JSON.stringify(v) })
}

// Items to add and remove.
function items(inits, make, max = Infinity) {
  const box = el('div', { class: 'items' })
  const rows = []
  const addOne = (v) => {
    const r = make(v)
    const w = el('div', { class: 'item' }, r.el, el('button', { type: 'button', class: 'quiet icon-only', 'aria-label': 'Remove', onclick: () => { rows.splice(rows.indexOf(r), 1); w.remove() } }, icon('x')))
    rows.push(r)
    box.append(w)
  }
  inits.forEach(addOne)
  return { el: el('div', {}, box, el('button', { type: 'button', class: 'quiet', onclick: () => rows.length < max && addOne() }, icon('plus'), 'Add')), get: () => rows.map((r) => r.get()) }
}
