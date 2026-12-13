// A view drawn: the page, its elements as parts that stay as long as the elements they draw do, and the commands, forms and dialogs
// that make calls (sparrow.views.rendering). view.js plans what to draw; this puts it in the DOM.
//
// A part is {el, update(node), dispose(), keep()}: `update` is told the node of the next plan where its `slot` and `sig` are the same (a state
// change reaches it so), `keep` gives what a part of the same slot starts from where it is drawn again (what was entered, folded or scrolled).
import {
  ViewReads, applyWrites, beginForm, carryState, checkForm, explorer, formInput, initialState, lostAccess, navigationRoute, onReopen, openBody, patchView, planView, plainText, problem, reopening, thenLink, viewsRoute, writeState,
} from './view.js'
import { confirm, el, env, failed, focusFirst, icon, menu, modal, note, put, sheet, skeleton, toast, toneIcon } from './dom.js'
import { parameterField } from './parameters.js'
import { entry, row } from './forms.js'
import { body, failure, save } from './values.js'
import { DATA, blocksFor } from './data.js'
import { embedPart } from './embed.js'

const safely = (what, fn) => {
  try {
    return fn()
  } catch (e) {
    return { el: failed(`${what} can't be drawn: ${e.message}`) }
  }
}

// -- Parts, reconciled.

/** Nodes into a parent that holds nothing else: a part stays where the next plan has a node of its slot and sig, is told the node where it is the same, and is drawn again where it isn't. */
export function mount(parent, nodes, cx, scope = '', how = {}) {
  const was = new Map((parent._parts ?? []).map((p) => [p.slot, p]))
  const next = []
  for (const n of nodes) {
    let p = was.get(n.slot)
    was.delete(n.slot)
    if (p && p.sig === n.sig && p.how === how.command) p.part.update?.(n)
    else {
      if (p) retire(p, cx)
      p = build(n, cx, scope + '/' + n.slot, how)
    }
    next.push(p)
  }
  for (const p of was.values()) retire(p, cx)
  next.forEach((p, i) => {
    if (parent.childNodes[i] !== p.part.el) parent.insertBefore(p.part.el, parent.childNodes[i] ?? null)
  })
  while (parent.childNodes.length > next.length) parent.lastChild.remove()
  parent._parts = next
  return parent
}

function build(n, cx, key, how) {
  const life = new AbortController()
  const kids = new Set() // the parts of the elements this one holds
  const p = { slot: n.slot, sig: n.sig, how: how.command, life, key, kids, into: how.into ?? cx.live }
  p.part = safely('This', () => partFor(n)(n, cx, { life, key, kids, memo: cx.memo.get(key), command: how.command, compact: how.compact }))
  p.into.add(p)
  return p
}

function retire(p, cx) {
  const kept = p.part.keep?.()
  if (kept !== undefined) cx.memo.set(p.key, kept)
  release(p.kids, cx)
  p.part.dispose?.()
  p.life.abort()
  p.into.delete(p)
  p.part.el.remove()
}

/** The parts of a set, retired: their calls stop, what they opened is closed. */
export function release(set, cx) {
  for (const p of [...set]) retire(p, cx)
}

const partFor = (n) => PARTS[n.t] ?? DATA[n.t] ?? (() => ({ el: note(`The shell doesn't draw a ${n.t}.`) }))

// A part with children: the elements it holds, kept as parts too.
function holder(box, n, cx, ctx, children = (x) => x.body) {
  const inner = el('div', { class: 'flow' })
  box.append(inner)
  const fill = (x) => mount(inner, children(x), cx, ctx.key, { into: ctx.kids })
  fill(n)
  return { inner, update: fill }
}

// -- Commands.

const KINDS = { info: 'Note', positive: 'Success', caution: 'Warning', critical: 'Error' } // a tone is said in words, never by its colour alone

/** The commands of a place, in a row: those of `menu` in a menu of more, the others as buttons; `compact` makes them icon buttons. */
export function commandBar(parent, nodes, cx, ctx, compact = false) {
  nodes = nodes.map((n, i) => (n.slot ? n : { ...n, slot: 'x' + i, sig: JSON.stringify([n.t, n.label, n.enabled]) })) // a node the plan didn't make has no slot
  const more = nodes.filter((n) => n.menu)
  const shown = nodes.filter((n) => !n.menu)
  const items = more.length ? [{ t: 'more', slot: 'more', sig: JSON.stringify(more.map((n) => [n.slot, n.sig, n.enabled])), items: more }] : []
  return mount(parent, [...shown, ...items], cx, ctx.key + '/cmds', { command: true, compact, into: ctx.kids })
}

// A command as a menu item.
const itemOf = (n, cx, ctx) => ({
  label: n.label ?? n.title ?? 'Command', icon: n.icon, danger: n.emphasis === 'danger', disabled: n.enabled === false,
  run: () => runCommand(n, cx, ctx.life.signal),
})

export function runCommand(n, cx, signal = cx.signal) {
  if (signal.aborted) return
  switch (n.t) {
    case 'action': return doAction(n, cx, signal)
    case 'form': return presentForm(n, cx, signal)
    case 'link': return openLink(n, cx)
  }
}

// Only drop the visible label if the renderer actually has the icon.
function commandFace(n, ctx, label) {
  const glyph = icon(n.icon)
  const small = glyph && (ctx.compact || n.emphasis === 'quiet')
  const attrs = { class: `btn emph-${n.emphasis ?? 'secondary'}${small ? ' compact icon-only' : ''}`, ...(small && { 'aria-label': label, title: label }) }
  return { attrs, content: [glyph, !small && el('span', {}, label)], small }
}

function button(n, cx, ctx, label, on) {
  const { attrs, content } = commandFace(n, ctx, label)
  return el('button', { type: 'button', ...attrs, disabled: n.enabled === false, onclick: on }, ...content)
}

function morePart(n, cx, ctx) {
  const b = el('button', { type: 'button', class: 'btn emph-quiet icon-only', 'aria-label': 'More commands', title: 'More' }, icon('ellipsis'))
  const m = menu(b, n.items.map((x) => itemOf(x, cx, ctx)))
  return { el: b, dispose: () => m.dispose() }
}

function menuPart(n, cx, ctx) {
  const { attrs, content, small } = commandFace(n, ctx, n.label)
  const b = el('button', { type: 'button', ...attrs }, ...content, !small && icon('chevron-down'))
  const m = menu(b, n.items.map((x) => itemOf(x, cx, ctx)), { align: ctx.command ? 'end' : 'start' })
  return { el: b, dispose: () => m.dispose() }
}

// -- Making a call: what an action and a form do once chosen.

const DONE = { create: 'Created', update: 'Saved', delete: 'Deleted', run: 'Done', read: 'Done' }

const failureText = (n, e) => {
  const p = e.problem && problem(env.model, n.f, e.problem)
  return `${n.label} failed: ${p ? p.detail || p.title : e.message}`
}

/**
 * What follows a call that succeeded (rendering.calls, sparrow.views.reactive.dependencies): its writes together, the view it
 * opens, a way to undo it, and the reads it names made again, or the calls of the view where it names none.
 */
function succeeded(n, cx, result, { say = true } = {}) {
  const at = { ...n.at, item: n.me ? { schema: n.me.output, value: result } : n.at.item }
  if (!cx.apply(n.write, at)) return
  const done = n.then ? thenLink(env.model, n, result) : undefined
  if (done?.t === 'link') openLink(done, cx, undefined, true)
  else if (done) toast(done.text, { tone: 'caution' })
  const undos = (n.each ?? [n]).map((x) => x.undo).filter(Boolean)
  const caller = env.signal
  const undo = undos.length ? async () => {
    if (caller.aborted) return
    for (const u of undos) await env.call(u.me, u.input, caller)
    cx.afterCall(n.refresh)
  } : undefined
  if (say && !done) toast(DONE[n.me?.effect] ?? 'Done', { tone: 'positive', undo })
  cx.afterCall(n.refresh)
}

/** A command that failed writes what it says it writes on failure, and only then (sparrow.views.reactive.dependencies); what was entered stays. */
function failedWrites(n, cx) {
  if (n.failure?.length && !cx.signal.aborted) cx.apply(n.failure, n.at)
}

function partial(completed, n) {
  return `${completed} of ${n.each.length} calls succeeded. Submitting the selection again repeats them.`
}

async function doAction(n, cx, signal) {
  if (n.confirm && !(await confirm(n.confirm, n.label, n.emphasis === 'danger'))) return
  if (signal.aborted) return
  let completed = 0
  try {
    if (!n.me) return cx.apply(n.write, n.at) // a button that only switches what's shown makes no call
    let result
    for (const x of n.each ?? [n]) { // a bulk command calls once for each thing chosen, in the order they stand, as one press
      result = await env.call(x.me, formInput(env.model, x, {}), signal)
      if (x.me.outStream) for await (const y of result) void y
      if (n.each) completed++
      if (signal.aborted) return
    }
    if (n.me.download && result.bytes) save({ type: result.type, bytes: true, data: result.bytes }, n.label)
    succeeded(n, cx, n.me.download ? undefined : result)
  } catch (e) {
    if (e.name === 'AbortError' || signal.aborted) return
    failedWrites(n, cx)
    toast((completed ? partial(completed, n) + ' ' : '') + failureText(n, e), { tone: 'critical', ms: 9000 })
  }
}

function actionPart(n, cx, ctx) {
  const b = button(n, cx, ctx, n.label, () => doAction(n, cx, ctx.life.signal))
  return { el: b, update: (x) => { b.disabled = x.enabled === false; n = x } }
}

// -- Forms.

// The entries asked of a form, by step.
const entriesOf = (n, step) => (n.steps ? n.steps[step].entries : n.entries)

/**
 * A form's entries and its buttons, to draw where it stands or in a dialog, a sheet or a page: with its steps one at a time, its `load`
 * for the values it starts from, its output while the call runs and its error beside the entries where it fails. `done` is told once
 * the call succeeds.
 */
function formView(n, cx, { life, memo, done, cancel, mode, key }) {
  const resultParts = { key: (key ?? 'form') + '/result', kids: new Set() }
  life.signal.addEventListener('abort', () => release(resultParts.kids, cx))
  let step = memo?.step ?? 0
  const rows = new Map()
  const kept = memo?.values ?? {}
  let loaded = !n.load
  let edit
  const fields = el('div', { class: 'fields' })
  const out = el('div', { class: 'out', 'aria-live': 'polite' })
  const submit = el('button', { type: 'submit', class: 'btn emph-primary' })
  const back = el('button', { type: 'button', class: 'btn emph-secondary', onclick: () => go(step - 1) }, 'Back')
  const cancelButton = cancel && el('button', { type: 'button', class: 'btn emph-secondary', onclick: cancel }, 'Cancel')
  const progress = n.steps && el('ol', { class: 'steps', 'aria-label': 'Steps' })
  const all = n.steps ? n.steps.flatMap((s) => s.entries) : n.entries

  const read = (some) => Object.fromEntries((some ?? all).filter((e) => rows.has(e.name)).map((e) => [e.name, rows.get(e.name).get()]))
  const readSafe = () => { try { return read() } catch { return {} } }

  const buildRows = () => {
    for (const e of [...all].sort((a, b) => Number(!!a.parameters) - Number(!!b.parameters))) {
      const was = e.name in kept ? kept[e.name] : e.stateValue ?? (edit ?? n).start?.[e.name]
      const make = (schema, start) => entry(schema ?? e.schema, start, e.required, { ...e, f: n.f })
      const input = e.parameters ? parameterField(e.parameters, rows.get(e.parameters.selector), was, make) : make(e.schema, was)
      const r = row(e.label, e.help, input, e.required, { on: was !== undefined })
      if (e.state !== undefined) {
        let t
        const write = () => { clearTimeout(t); r.typing = false; try { cx.set(e.state, r.get()) } catch { /* what is entered isn't a value yet */ } }
        r.el.addEventListener('change', write)
        r.el.addEventListener('input', () => { clearTimeout(t); r.typing = true; t = setTimeout(write, 200) })
      }
      rows.set(e.name, r)
    }
  }

  const show = () => {
    const last = !n.steps || step === n.steps.length - 1
    fields.replaceChildren(...entriesOf(n, step).map((e) => rows.get(e.name)?.el))
    if (n.steps) {
      const s = n.steps[step]
      fields.prepend(el('div', { class: 'step-head' }, el('h3', {}, s.title ?? `Step ${step + 1}`), s.summary && el('p', { class: 'sub' }, s.summary)))
      put(progress, n.steps.map((s, i) => el('li', { 'aria-current': i === step ? 'step' : undefined, class: i < step ? 'done' : '' }, el('span', { class: 'n' }, i < step ? icon('check') : String(i + 1)), el('span', { class: 'what' }, s.title ?? `Step ${i + 1}`))))
    }
    put(submit, icon(last ? n.icon : 'arrow-right'), last ? n.submit ?? n.label : 'Next')
    submit.classList.toggle('emph-danger', last && n.emphasis === 'danger')
    submit.classList.toggle('emph-primary', !(last && n.emphasis === 'danger'))
    back.hidden = step === 0
    if (mode !== 'inline') fields.querySelector('input:not([type=hidden]), textarea, select')?.focus({ preventScroll: true }) // a form drawn where it stands takes no focus from the page
  }
  const go = (to) => { Object.assign(kept, readSafe()); step = to; show() }

  const single = mode === 'inline' && n.prompt && n.entries[0]
  const help = single && single.help && el('details', { class: 'prompt-help' },
    el('summary', { 'aria-label': single.label + ' help', title: single.label + ' help' }, icon('info')), el('small', {}, single.help))
  const box = el('form', { novalidate: true, class: `form ${mode ?? ''}${single ? ' prompt' : ''}`, 'aria-label': n.label },
    n.summary && mode !== 'inline' && el('p', { class: 'summary' }, n.summary), progress, fields, out,
    el('div', { class: 'buttons' }, help, cancelButton, back, submit))
  const lock = (on) => { submit.disabled = on || !loaded || n.enabled === false; back.disabled = on; box.toggleAttribute('aria-busy', on) }

  const start = () => {
    buildRows()
    show()
    lock(false)
  }
  const load = () => {
    put(fields, skeleton('lines', 3))
    lock(true)
    env.call(n.load.me, n.load.input, life.signal).then((r) => {
      loaded = true
      edit = beginForm(env.model, n, { schema: n.load.me.output, value: r })
      start()
    }, (e) => {
      if (e.name === 'AbortError') return
      lock(false)
      put(fields, failure(n.f, e, load))
    })
  }
  if (n.load) load()
  else start()

  box.addEventListener('submit', async (ev) => {
    ev.preventDefault()
    if (submit.disabled) return
    release(resultParts.kids, cx)
    out.replaceChildren()
    let entered
    try {
      entered = read(n.steps ? entriesOf(n, step) : undefined)
    } catch (e) {
      return out.append(failed(e.message))
    }
    const bad = checkForm(env.model, n, { ...kept, ...entered }, n.steps ? step : undefined)
    if (bad.length) return out.append(el('ul', { class: 'error', role: 'alert' }, bad.map((b) => el('li', {}, [...b.at, b.msg].join(' ')))))
    if (n.steps && step < n.steps.length - 1) return go(step + 1)
    const all = { ...kept, ...entered }
    if (n.confirm && !(await confirm(n.confirm, n.label, n.emphasis === 'danger'))) return
    if (life.signal.aborted) return
    lock(true)
    let completed = 0
    try {
      let result
      for (const x of n.each ?? [edit ?? n]) {
        result = await env.call(x.me, formInput(env.model, x, all), life.signal)
        if (n.each) completed++
        if (life.signal.aborted) return
      }
      if (n.me.outStream) {
        const list = el('div', { class: 'stream' })
        out.append(list)
        await blocksFor.stream(list, result, n, n.me.output, n.result, cx, resultParts)
      } else if (n.me.download) {
        save({ type: result.type, bytes: true, data: result.bytes }, n.label)
        if (result.rest !== undefined) blocksFor.value(out, n, n.me.output, result.rest, cx, resultParts)
      } else if (n.result && !n.then) {
        blocksFor.value(out, n, n.me.output, result, cx, resultParts)
      }
      lock(false)
      if (mode === 'inline' && n.clearOnCreate) {
        const name = n.entries[0].name
        const row = rows.get(name)
        if (row?.get() === entered[name]) row.set('')
      }
      succeeded(n, cx, n.me.download ? result.rest : result, { say: !n.result || !!n.then })
      if (mode !== 'inline' && !(n.result && !n.then)) done?.()
      else if (mode !== 'inline') cancelButton?.replaceChildren('Close')
    } catch (e) {
      lock(false)
      if (e.name === 'AbortError' || life.signal.aborted) return
      put(out, completed > 0 && note(partial(completed, n)), failure(n.f, e))
      failedWrites(n, cx)
    }
  })

  return {
    el: box,
    keep: () => ({ values: { ...kept, ...readSafe() }, step }),
    update: (x) => {
      n = x
      for (const e of n.entries) { // an entry bound to the state shows what it holds, whoever wrote it
        const r = rows.get(e.name)
        if (!r || e.state === undefined || !r.hasSet || r.typing) continue // what is being typed isn't written yet, and stays
        let now
        try { now = r.get() } catch { continue }
        if (JSON.stringify(now) !== JSON.stringify(e.stateValue) && e.stateValue !== undefined) r.set(e.stateValue)
      }
    },
  }
}

// A form where it stands, or the button that opens it where it is presented.
function formPart(n, cx, ctx) {
  if (ctx.command || n.present !== 'inline') {
    const b = button(n, cx, ctx, n.label, () => presentForm(n, cx, ctx.life.signal))
    return { el: b, update: (x) => { b.disabled = x.enabled === false; n = x } }
  }
  const f = formView(n, cx, { ...ctx, mode: 'inline' })
  if (n.prompt) return f
  return { ...f, el: el('section', { class: 'form-card' }, n.label && n.label !== cx.plan?.title && n.entries.length > 0 && el('h2', {}, icon(n.icon), n.label), f.el) }
}

function presentForm(n, cx, signal) {
  if (n.enabled === false || signal.aborted) return
  const life = new AbortController()
  const inside = (close) => {
    const done = () => { life.abort(); close() }
    signal.addEventListener('abort', done, { signal: life.signal })
    const f = formView(n, cx, { life, done, cancel: done, mode: n.present === 'page' ? 'page' : 'dialog' })
    return el('div', { class: 'presented' }, el('header', {}, el('h2', {}, icon(n.icon), n.label), el('button', { type: 'button', class: 'btn emph-quiet icon-only', 'aria-label': 'Close', onclick: done }, icon('x'))), f.el)
  }
  if (n.present === 'page') return cx.takeover(inside, life)
  const m = (n.present === 'sheet' ? sheet : modal)(el('div'), { label: n.label })
  m.panel.replaceChildren(inside(() => m.close('done')))
  focusFirst(m.panel)
  m.closed.then(() => life.abort())
}

// -- Links.

/** A link followed: in place of the view or as the page, in a dialog or in a sheet, as the link says. */
export function openLink(n, cx, from, refresh = false) {
  if (n.url) return window.open(n.url, '_blank', 'noopener,noreferrer')
  if (n.present === 'dialog' || n.present === 'sheet') {
    const facet = n.facet ?? cx.facet
    const page = new Page({ facet, parent: cx })
    const m = (n.present === 'sheet' ? sheet : modal)(page.el, { label: n.label, wide: true })
    page.open({ facet, view: n.view, input: n.input, label: n.label })
    m.closed.then(() => page.dispose())
    return
  }
  env.go(env.href(n, from, cx.facet), from, refresh)
}

function linkPart(n, cx, ctx) {
  const inline = n.present === 'inline' && !ctx.command
  if (inline) {
    const p = new Page({ facet: n.facet ?? cx.facet, parent: cx, inline: true })
    // Inline links contribute their body and commands without another page heading (link_presented).
    p.head.replaceChildren(p.cmds)
    p.open({ facet: n.facet ?? cx.facet, view: n.view, input: n.input })
    // Let a containing display check that the link still exists before
    // reloading the inline view. A sheet has its own independent lifetime.
    const reload = () => p.reload()
    cx.reloaders.set(reload, { n, box: p.el })
    return { el: p.el, dispose: () => { cx.reloaders.delete(reload); p.dispose() } }
  }
  const { attrs, content } = commandFace(n, ctx, n.label)
  const a = el('a', { ...attrs, href: n.url ?? env.href(n, undefined, cx.facet),
    target: n.url ? '_blank' : undefined, rel: n.url ? 'noopener noreferrer' : undefined,
    onclick: (ev) => { if (n.present === 'dialog' || n.present === 'sheet') { ev.preventDefault(); openLink(n, cx) } } }, ...content)
  return { el: a }
}

// -- Elements.

// Text made of parts is Markdown: a body draws it so, other roles its text alone.
const text = (n) => {
  if (n.markdown && n.role === 'body') return { el: body({ kind: 'markdown', text: n.text }) }
  const s = n.markdown ? plainText(n.text) : n.text
  return { el: { heading: () => el('h2', { class: 'text-heading' }, s), subheading: () => el('h3', { class: 'text-subheading' }, s), caption: () => el('p', { class: 'caption' }, s),
    quote: () => el('blockquote', {}, s) }[n.role]?.() ?? el('p', {}, s) }
}

function noticePart(n, cx, ctx) {
  const bar = el('div', { class: 'acts' })
  const box = el('div', { class: 'notice tone-' + n.tone, role: n.tone === 'critical' ? 'alert' : 'status' }, toneIcon(n.tone),
    el('div', { class: 'say' }, KINDS[n.tone] && el('span', { class: 'sr' }, KINDS[n.tone] + ': '), n.title && el('b', {}, n.title), n.text && el('p', {}, n.text)), bar)
  const fill = (x) => commandBar(bar, x.actions, cx, ctx)
  fill(n)
  return { el: box, update: fill }
}

function sectionPart(n, cx, ctx) {
  const head = (x) => [x.title && el('h2', {}, icon(x.icon), x.title), x.summary && el('p', { class: 'sub' }, x.summary)]
  const bar = el('div', { class: 'acts' })
  const titles = el('div', { class: 'titles' })
  const header = el('header', {}, titles, bar)
  const sec = n.collapsed ? el('details', { class: 'section emph-' + (n.emphasis ?? 'secondary'), open: ctx.memo?.open }) : el('section', { class: 'section emph-' + (n.emphasis ?? 'secondary') })
  const h = n.collapsed ? el('summary', {}, titles, bar) : header
  sec.append(h)
  const fillHead = (x) => { put(titles, head(x)); commandBar(bar, x.actions, cx, ctx, true) }
  fillHead(n)
  const inner = holder(sec, n, cx, ctx)
  return { el: sec, update: (x) => { fillHead(x); inner.update(x) }, keep: () => (n.collapsed ? { open: sec.open } : undefined) }
}

function cardPart(n, cx, ctx) {
  const bar = el('div', { class: 'acts' })
  const titles = el('div', { class: 'titles' })
  const led = !!n.body[0]?.lead // headed by its record, which draws the card's icon, link and commands with its own title (card_head)
  const card = el('article', { class: 'card emph-' + (n.emphasis ?? 'secondary') + (n.open ? ' opens' : '') + (led ? ' led' : '') }, !led && el('header', {}, icon(n.icon), titles, bar))
  const fillHead = (x) => {
    const t = x.open?.t === 'link' ? el('a', { href: env.href(x.open, undefined, cx.facet), onclick: (ev) => { if (x.open.present === 'dialog' || x.open.present === 'sheet') { ev.preventDefault(); openLink(x.open, cx) } } }, x.title) : x.title
    put(titles, x.title && el('h3', {}, t), x.summary && el('p', { class: 'sub' }, x.summary))
    commandBar(bar, x.actions, cx, ctx, true)
  }
  if (!led) fillHead(n)
  const inner = holder(card, n, cx, ctx)
  return { el: card, update: (x) => { if (!led) fillHead(x); inner.update(x) } }
}

function stackPart(n, cx, ctx) {
  const box = el('div', {})
  const style = (x) => {
    box.className = `stack ${x.axis} ${x.wrap ? 'wrap' : ''} density-${x.density} align-${x.align ?? 'start'} justify-${x.justify ?? 'start'}`
  }
  style(n)
  const fill = (x) => mount(box, x.body, cx, ctx.key, { into: ctx.kids })
  fill(n)
  return { el: box, update: (x) => { style(x); fill(x) } }
}

function gridPart(n, cx, ctx) {
  const box = el('div', {})
  const style = (x) => {
    box.className = `grid density-${x.density} tile-${x.tile}`
    box.style.setProperty('--cols', x.columns ?? '')
  }
  style(n)
  const fill = (x) => mount(box, x.body, cx, ctx.key, { into: ctx.kids })
  fill(n)
  return { el: box, update: (x) => { style(x); fill(x) } }
}

function splitPart(n, cx, ctx) {
  const box = el('div', { class: 'split' })
  const fill = (x) => mount(box, x.panes, cx, ctx.key, { into: ctx.kids })
  fill(n)
  return { el: box, update: fill }
}

function panePart(n, cx, ctx) {
  const box = el('section', { class: 'pane width-' + (n.width ?? 'fill'), 'aria-label': n.title })
  const inner = holder(box, n, cx, ctx)
  return { el: box, update: inner.update }
}

function tabsPart(n, cx, ctx) {
  const id = 't' + Math.random().toString(36).slice(2, 8)
  let cur = ctx.memo?.at ?? 0
  const list = el('div', { role: 'tablist' })
  const panels = el('div', { class: 'panels' })
  let tabs = []
  const pick = (i, focus) => {
    if (!tabs[i]) return
    cur = i
    tabs.forEach((x, j) => {
      x.tab.setAttribute('aria-selected', String(j === i))
      x.tab.tabIndex = j === i ? 0 : -1
      x.panel.hidden = j !== i
    })
    const x = tabs[i]
    if (!x.mounted) { x.mounted = true; mount(x.panel, n.tabs[i].body, cx, ctx.key + '/' + i, { into: ctx.kids }) }
    if (focus) x.tab.focus()
  }
  const choose = (i, focus) => {
    pick(i, focus)
    if (n.state && n.tabs[i].id !== undefined) cx.set(n.state.name, n.tabs[i].id)
  }
  const keys = (ev, i) => {
    const to = { ArrowRight: (i + 1) % tabs.length, ArrowLeft: (i + tabs.length - 1) % tabs.length, Home: 0, End: tabs.length - 1 }[ev.key]
    if (to === undefined) return
    ev.preventDefault()
    choose(to, true)
  }
  const make = () => {
    tabs = n.tabs.map((t, i) => ({
      mounted: false,
      tab: el('button', { type: 'button', role: 'tab', id: `${id}-${i}`, 'aria-controls': `${id}-p${i}`, onclick: () => choose(i), onkeydown: (ev) => keys(ev, i) }, icon(t.icon), t.title ?? `Tab ${i + 1}`),
      panel: el('div', { role: 'tabpanel', id: `${id}-p${i}`, 'aria-labelledby': `${id}-${i}`, tabindex: 0, hidden: true }),
    }))
    list.replaceChildren(...tabs.map((x) => x.tab))
    panels.replaceChildren(...tabs.map((x) => x.panel))
  }
  const follow = () => {
    const at = n.state ? n.tabs.findIndex((t) => t.id === n.state.value) : -1
    pick(at >= 0 ? at : Math.min(cur, n.tabs.length - 1))
  }
  make()
  follow()
  return {
    el: el('div', { class: 'tabset' }, list, panels),
    update: (x) => {
      n = x
      follow()
      tabs.forEach((t, i) => t.mounted && mount(t.panel, n.tabs[i].body, cx, ctx.key + '/' + i, { into: ctx.kids }))
    },
    keep: () => ({ at: cur }),
  }
}

function dividerPart(n) {
  return { el: n.label ? el('div', { class: 'divider labelled', role: 'separator' }, el('span', {}, n.label)) : el('hr', { class: 'divider' }) }
}

const iconPart = (n) => ({ el: el('span', { class: 'icon-el tone-' + (n.tone ?? 'neutral') }, icon(n.name, { label: n.label, or: n.name })) })

function mediaPart(n) {
  if (!n.url) return { el: el('p', { class: 'note' }, n.alt) }
  const tag = { image: 'img', video: 'video', audio: 'audio' }[n.kind]
  const m = el(tag, { class: 'media size-' + n.size, src: n.url, alt: n.kind === 'image' ? n.alt : undefined, 'aria-label': n.kind === 'image' ? undefined : n.alt, controls: n.kind !== 'image', loading: n.kind === 'image' ? 'lazy' : undefined, preload: n.kind === 'image' ? undefined : 'metadata' })
  return { el: m }
}

function inputPart(n, cx) {
  const schema = n.min !== undefined || n.max !== undefined || n.step !== undefined ? { ...n.schema, minimum: n.min, maximum: n.max, ...(n.step === undefined ? {} : { multipleOf: n.step }) } : n.schema
  const e = entry(schema, n.value, true, { f: n.f, control: n.control, options: n.options, choices: n.choices, placeholder: n.placeholder })
  const r = row(n.label, n.help, e, true, { star: false }) // it holds a value always, and asks for none
  if (n.label === undefined) e.control?.setAttribute('aria-label', n.placeholder)
  let t
  let typing = false // what is being typed isn't written yet, and a plan drawn meanwhile leaves it be
  const write = () => { clearTimeout(t); typing = false; try { cx.set(n.name, e.get()) } catch { /* not a value yet */ } }
  r.el.addEventListener('change', write)
  r.el.addEventListener('input', () => { clearTimeout(t); typing = true; t = setTimeout(write, 200) })
  return {
    el: el('div', { class: 'input-el' }, r.el),
    update: (x) => {
      n = x
      if (typing) return
      let now
      try { now = e.get() } catch { return }
      if (e.set && JSON.stringify(now) !== JSON.stringify(x.value) && x.value !== undefined) e.set(x.value)
    },
  }
}

const PARTS = {
  note: (n) => ({ el: note(n.text) }),
  text,
  notice: noticePart,
  section: sectionPart,
  card: cardPart,
  stack: stackPart,
  grid: gridPart,
  split: splitPart,
  pane: panePart,
  tabs: tabsPart,
  divider: dividerPart,
  icon: iconPart,
  media: mediaPart,
  input: inputPart,
  link: linkPart,
  menu: menuPart,
  more: morePart,
  action: actionPart,
  form: (n, cx, ctx) => formPart(n, cx, ctx),
  embed: (n, cx, ctx) => embedPart(n, cx, ctx),
}

// -- The page.

// Let fast first reads settle together. Reveal slow ones with their usual
// placeholders. Never hide an existing page on refresh or reconnect.
function firstPaint(body) {
  const reveal = () => {
    observer.disconnect()
    clearTimeout(deadline)
    body.style.removeProperty('visibility')
  }
  const observer = new MutationObserver(() => {
    if (!body.querySelector('.skeleton')) reveal()
  })
  const deadline = setTimeout(reveal, 120)
  body.style.visibility = 'hidden'
  observer.observe(body, { childList: true, subtree: true })
}

/**
 * A view open on a page: its head, its commands and its elements, its state, and the stream of the hub's `open` that keeps it up to date
 * (rendering.changes). It is the context its parts draw in: `set` and `apply` write the state, `reload` makes the calls of the view
 * again, `takeover` shows something in place of the view.
 */
export class Page {
  constructor({ facet, parent, inline, onhead, onstate } = {}) {
    const embedded = !!parent
    this.parent = parent
    this.inline = inline
    this.facet = facet
    this.embedded = embedded
    this.onhead = onhead
    this.onstate = onstate
    this.abort = new AbortController()
    this.signal = this.abort.signal
    this.live = new Set()
    this.reloaders = new Map()
    this.memo = new Map()
    this.state = undefined
    this.title = el(embedded ? 'h2' : 'h1')
    this.cmds = el('div', { class: 'cmds', role: 'group', 'aria-label': 'Commands' })
    this.summary = el('p', { class: 'summary' })
    this.head = el('header', { class: 'page-head' }, el('div', { class: 'title-row' }, this.title, this.cmds), this.summary)
    this.body = el('div', { class: 'page-body flow' })
    this.el = el('div', { class: 'page' + (embedded ? ' embedded' : '') }, this.head, this.body)
  }

  get f() { return env.model.facets[this.facet] }

  /** Opens a view of the hub: the name, the input it takes and the facet whose view it is, or a view that is given whole. */
  async open({ facet = this.facet, view = '', input, address, label, item } = {}) {
    this.facet = facet
    this.input = input
    this.item = item
    this.address = address
    this.opened = { facet, view, input }
    this.memo.clear()
    this.state = undefined
    this.forgetReads()
    if (!this.body.hasChildNodes()) firstPaint(this.body)
    put(this.body, skeleton('lines', 4))
    this.heading({ title: label ?? '', summary: undefined, actions: [] })
    let route = viewsRoute(env.model, facet)
    let said
    for (;;) {
      let first = true
      try {
        if (!route.me) throw Object.assign(new Error('the hub has no views facet'), { problem: { code: 'unimplemented', detail: 'the hub has no views facet' } })
        const items = await env.call(route.me, openBody(route, view, input), this.signal, true)
        let drawn
        let again = false
        onReopen(items, () => { again = true })
        for await (const u of items) {
          if (this.signal.aborted) return
          if (u.patch) { this.patch(u.patch); drawn = JSON.stringify([this.view, this.f]); continue }
          if (!u.view) continue
          if (!first && again) { again = false; await env.reloadModel(this.signal) } // the new view reads the schema as it is now
          const now = JSON.stringify([u.view, this.f])
          if (now === drawn && !again) continue
          drawn = now
          first = false
          this.said = said
          this.show(u.view)
        }
        if (!this.signal.aborted && first) this.fail(new Error('The hub sent no view.'))
        else if (!this.signal.aborted) this.body.append(el('div', { class: 'view-ended', role: 'status' }, icon('info'), note('Live updates ended.'), el('button', { type: 'button', class: 'btn emph-secondary', onclick: () => this.open({ facet, view, input, address, label, item }) }, 'Reconnect')))
        return
      } catch (e) {
        if (this.signal.aborted || e.name === 'AbortError') return
        if (lostAccess(e.problem)) this.retire()
        if (first && route.fallback && ['permission_denied', 'not_found', 'unimplemented'].includes(e.problem?.code)) {
          route = route.fallback
          said = "The facet's own views aren't available; this is the hub's view of it."
          continue
        }
        return this.fail(e, () => this.open({ facet, view, input, address, label, item }))
      }
    }
  }

  // The explorer is a regular view. Filter its mounted sections in place so
  // drafts, results and the disclosure state survive a change of search.
  explore(address) {
    const view = explorer(env.model, this.f)
    this.show(view, { address })
    if (this.fatal) return
    this.el.classList.add('explorer')
    const search = el('input', { type: 'search', placeholder: 'Filter methods', 'aria-label': 'Filter methods', 'data-filter': true })
    const count = el('small', { role: 'status' })
    const labels = view.body.map(({ section: s }) => [s.title, s.summary, s.body[0].text?.text].join(' ').toLowerCase())
    const filter = () => {
      const q = search.value.trim().toLowerCase()
      let matches = 0
      for (const [i, section] of Array.from(this.body.children).entries()) {
        section.hidden = !labels[i].includes(q)
        if (!section.hidden) matches++
      }
      count.textContent = matches ? matches + (matches === 1 ? ' method' : ' methods') : 'No matches'
    }
    search.addEventListener('input', filter)
    this.head.append(el('div', { class: 'method-tools' }, search, count))
    filter()
  }

  /** A view as the person sees it now, from a whole view the facet or the shell built. */
  show(view, { input, item, address } = {}) {
    if (input !== undefined) this.input = input
    if (item !== undefined) this.item = item
    if (address !== undefined) this.address = address
    const m = env.model
    const init = initialState(m, this.f, view, this.input)
    if (init.error) return this.fail(new Error(`The view's state doesn't resolve: ${init.error}`))
    const old = this.state ?? this.fromAddress(init.state)
    this.view = view
    this.state = carryState(m, old, init.state)
    this.draw()
  }

  // The values the address holds, as the state's own.
  fromAddress(next) {
    const out = {}
    for (const [name, v] of Object.entries(this.address ?? {})) if (next[name]) out[name] = { ...next[name], value: v }
    this.address = undefined
    return out
  }

  patch(list) {
    if (!this.view) return
    const r = patchView(this.view, list)
    this.view = r.view
    for (const s of r.sets) if (this.state?.[s.name]) this.state = writeState(this.state, s.name, s.value)
    this.draw()
  }

  /**
   * The named reads of the view open now (sparrow.views.reactive.dependencies): one set while it stays open, shared by
   * every plan of it, which plans the view again once a read answers. Answers arrive together in one drawing.
   */
  get reads() {
    this._reads ??= new ViewReads((me, input, signal) => env.call(me, input, signal), () => {
      if (this.redraw || this.signal.aborted) return
      this.redraw = true
      queueMicrotask(() => {
        this.redraw = false
        if (!this.signal.aborted && this.view && !this.fatal) this.draw()
      })
    })
    return this._reads
  }

  forgetReads() {
    this._reads?.dispose()
    this._reads = undefined
  }

  draw() {
    this.fatal = false
    let p
    try {
      p = planView(env.model, this.f, this.view, this.input, this.state, this.item, undefined, this.signal.aborted ? undefined : this.reads)
    } catch (e) {
      return this.fail(e)
    }
    this.state = p.state ?? this.state
    this.plan = p
    this.el.classList.toggle('fills', p.fill)
    this.body.className = 'page-body flow width-' + (p.width ?? 'wide')
    this.heading(p)
    if (this.taken) return
    if (this.said && !this.body.querySelector('.said')) this.body.before(el('p', { class: 'note said' }, this.said))
    mount(this.body, p.body, this, 'body', { into: this.live })
    this.changed()
  }

  heading(p) {
    this.title.replaceChildren(...[icon(p.icon), p.title ?? ''].filter((x) => x !== undefined && x !== ''))
    put(this.summary, p.summary)
    this.summary.hidden = !p.summary
    commandBar(this.cmds, p.actions ?? [], this, { key: 'head', kids: this.live })
    this.onhead?.(p)
  }

  changed() {
    if (this.onstate && this.state) this.onstate(Object.fromEntries(Object.entries(this.state).filter(([, s]) => s.value !== undefined).map(([k, s]) => [k, s.value])))
  }

  /** A withdrawn view leaves no running calls or usable commands. */
  retire() {
    this.taken?.remove()
    this.taken = this.plan = this.view = undefined
    this.head.hidden = this.body.hidden = false
    this.forgetReads() // what was read is no longer the caller's to see
    release(this.live, this)
    this.body._parts = []
    this.cmds._parts = []
    this.memo.clear()
    this.heading({ title: this.f?.title ?? '', actions: [] })
    put(this.body)
  }

  fail(e, retry) {
    this.fatal = true
    put(this.body, failure(this.f, e, retry))
  }

  /** The state with one value written, and the page drawn again for what reads it. */
  set(name, value) {
    if (!this.state?.[name]) return
    this.state = writeState(this.state, name, value)
    this.draw()
  }

  /** The writes of an action or a form, in order, with `at` at hand. */
  apply(writes, at) {
    if (!writes?.length) return true
    const r = applyWrites(env.model, this.state ?? {}, writes, at)
    if (r.error) { toast(r.error, { tone: 'critical' }); return false }
    this.state = r.state
    this.draw()
    return true
  }

  /**
   * The calls of the view made again, where what they answer may have changed: those `include` picks, or, where it picks
   * none, all of them and the view's named reads. A read answering never comes back here, so reads don't refresh in a loop.
   */
  reload(include) {
    if (!include) this._reads?.refresh()
    const calls = [...this.reloaders].filter(([, node]) => !include || include(node))
    const displays = calls.filter(([, node]) => node.n.t === 'show').map(([, node]) => node.box)
    for (const [run, { box }] of calls) if (!displays.some((p) => p !== box && p.contains(box))) run()
  }

  /**
   * After changing a thing (sparrow.views.reactive.dependencies): the reads the command names made again, or where it names
   * none, the calls of the view; and the list or record that opened it too.
   */
  afterCall(names) {
    if (this.signal.aborted) return
    if (names?.length) this._reads?.refresh(names)
    else if (!this.inline) this.reload()
    this.parent?.afterCall()
    if (!this.parent) env.afterCall?.(this.facet)
  }

  /** Content in place of the view, with a way back, for a form presented as a page. */
  takeover(content, life) {
    const close = () => {
      life.abort()
      if (!this.taken || this.signal.aborted) return
      this.taken?.remove()
      this.taken = undefined
      this.head.hidden = this.body.hidden = false
      this.draw()
    }
    this.taken = el('div', { class: 'takeover' }, el('button', { type: 'button', class: 'btn emph-quiet', onclick: close }, icon('arrow-left'), 'Back'), content(close))
    this.head.hidden = this.body.hidden = true
    this.el.append(this.taken)
  }

  dispose() {
    this.abort.abort()
    this.forgetReads()
    release(this.live, this)
    this.reloaders.clear()
  }
}
