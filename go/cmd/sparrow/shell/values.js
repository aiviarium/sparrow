// Values drawn by their type, content by its media type, and what went wrong (sparrow.views.descriptions, rendering.calls). Pure drawing: no calls are made here.
import { amount, fromBase64, markdown, problem, safeUrl } from './view.js'
import { chip, el, env, icon, note, stamp, toast } from './dom.js'
import { mount } from './draw.js'

export async function copy(text) {
  try {
    await navigator.clipboard.writeText(text)
    toast('Copied', { ms: 1800 })
  } catch {
    toast("Copying isn't allowed here", { tone: 'caution' })
  }
}

// Keep the full value out of the row's layout, even before its details
// open. The preview and the copy command both refer to the original value.
function expandedValue(text, size) {
  const preview = text.slice(0, 12) + '…' + text.slice(-8)
  return el('div', { class: 'long-value' },
    el('details', {}, el('summary', {}, el('code', {}, preview), size !== undefined && el('small', { class: 'sub' }, amount('By', size))),
      el('pre', { tabindex: 0 }, text)),
    el('button', { type: 'button', class: 'quiet small icon-only', title: 'Copy full value', 'aria-label': 'Copy full value', onclick: () => copy(text) }, icon('copy')))
}

/** A value drawn by its type, as `draw` of view.js read it. */
export function tree(t) {
  const none = (what) => el('span', { class: 'note' }, what)
  switch (t.k) {
    case 'text':
      if (t.v?.length > 64 && /^(?:0x)?[0-9a-f]+$/i.test(t.v)) return expandedValue(t.v)
      return t.tone ? chip({ text: t.v, tone: t.tone }) : el('span', {}, t.v)
    case 'time': return stamp(t.v)
    case 'content': return body(t.c)
    case 'fields': return t.f.length ? el('dl', {}, t.f.flatMap(([k, v]) => [el('dt', {}, k), el('dd', {}, tree(v))])) : null
    case 'list': return t.items.length ? el('ul', { class: 'plain' }, t.items.map((x) => el('li', {}, tree(x)))) : none('No items')
    case 'table': return t.rows.length ? table(t.head, t.rows.map((cells) => ({ cells }))) : none('No items')
    case 'map': return t.entries.length ? el('dl', {}, t.entries.flatMap(([k, v]) => [el('dt', {}, tree(k)), el('dd', {}, tree(v))])) : none('No entries')
    case 'variant': return el('span', { class: 'variant' }, t.tone ? chip({ text: t.title, tone: t.tone }) : el('b', {}, t.title), tree(t.v))
    case 'ref': return el('a', { href: env.href({ facet: t.to.facet, view: t.to.view, input: t.to.input }), class: 'ref' }, t.v)
    case 'bytes':
      if (t.v.length > 64) return expandedValue(t.v, t.size)
      return el('span', { class: 'bytes' }, el(t.v.includes('\n') ? 'pre' : 'code', {}, t.v), ' ', el('small', { class: 'sub' }, amount('By', t.size)), ' ',
        el('button', { type: 'button', class: 'quiet small', onclick: () => copy(t.v) }, icon('copy'), 'Copy'))
  }
  return null
}

// -- Content by media type (sparrow.views.descriptions.media_types).

/** A body: CommonMark as its blocks, HTML with its scripts, styles, frames and forms removed, text with its lines, an image, and any other as its size and a way to save it. */
export function body(b) {
  switch (b.kind) {
    case 'markdown': return el('div', { class: 'content md' }, b.text ? markdown(b.text).map(block) : null)
    case 'html': return el('div', { class: 'content html' }, clean(b.text))
    case 'text': return el('pre', { class: 'content' }, b.text)
    case 'image': return el('img', { class: 'content', src: b.src, alt: 'Image', loading: 'lazy' })
  }
  return el('p', { class: 'content' }, `${b.type}, ${amount('By', b.size)} `, el('button', { type: 'button', onclick: () => save(b) }, icon('download'), 'Save'))
}

/** Bytes offered to save, as the file a download is. */
export function save(b, name = 'content') {
  const data = b.bytes ? (typeof b.data === 'string' ? fromBase64(b.data) : b.data) : b.data
  const a = el('a', { href: URL.createObjectURL(new Blob([data], { type: b.type })), download: name })
  a.click()
  URL.revokeObjectURL(a.href)
}

const inline = (cs) => cs.map((x) => {
  switch (x.t) {
    case 'text': return x.text
    case 'em': case 'strong': case 'del': return el(x.t, {}, inline(x.c))
    case 'code': return el('code', {}, x.text)
    case 'br': return el('br')
    case 'a': return el('a', { href: x.href, title: x.title, target: '_blank', rel: 'noopener noreferrer' }, inline(x.c)) // links open outside the shell
    case 'img': return el('img', { src: x.src, alt: x.alt, title: x.title, loading: 'lazy' })
  }
  return null
})

function block(b) {
  switch (b.t) {
    case 'p': return el('p', {}, inline(b.c))
    case 'h': return el('h' + Math.min(b.level + 2, 6), {}, inline(b.c)) // below the page's own headings
    case 'ul': case 'ol': return el(b.t, { start: b.t === 'ol' ? b.start : undefined, class: b.tight ? 'tight' : undefined }, b.items.map((it) => el('li', {}, it.map(block))))
    case 'quote': return el('blockquote', {}, b.c.map(block))
    case 'code': return el('div', { class: 'code' }, el('button', { type: 'button', class: 'quiet small copy', 'aria-label': 'Copy the code', onclick: () => copy(b.text) }, icon('copy')), el('pre', {}, el('code', { 'data-lang': b.lang }, b.text)))
    case 'hr': return el('hr')
  }
  return null
}

// HTML kept by an allowlist: these elements stay, the rest leave their text behind, and the ones that act or load are dropped whole. Only the attributes below stay, links and images only if safe.
const KEEP = new Set('a abbr b blockquote br caption code dd del details div dl dt em figcaption figure h1 h2 h3 h4 h5 h6 hr i img ins kbd li mark ol p pre s small span strong sub summary sup table tbody td tfoot th thead time tr u ul'.split(' '))
const DROP = new Set('applet audio base canvas embed form frame frameset head iframe input link math meta noscript object script select style svg template textarea title video button'.split(' '))
function clean(html) {
  const out = document.createDocumentFragment()
  const walk = (from, to) => {
    for (const n of from.childNodes) {
      if (n.nodeType === Node.TEXT_NODE) to.append(n.data)
      else if (n.nodeType === Node.ELEMENT_NODE && !DROP.has(n.localName)) {
        if (!KEEP.has(n.localName)) {
          walk(n, to)
          continue
        }
        const attr = (k) => n.getAttribute(k) ?? undefined
        const a = { title: attr('title') }
        if (n.localName === 'a') Object.assign(a, { href: safeUrl(attr('href') ?? ''), target: '_blank', rel: 'noopener noreferrer' })
        if (n.localName === 'img') Object.assign(a, { src: safeUrl(attr('src') ?? '', true), alt: attr('alt') ?? '' })
        if (n.localName === 'td' || n.localName === 'th') Object.assign(a, { colspan: attr('colspan'), rowspan: attr('rowspan') })
        if (n.localName === 'img' && !a.src) continue
        const e = el(n.localName, a)
        walk(n, e)
        to.append(e)
      }
    }
  }
  walk(new DOMParser().parseFromString(html, 'text/html').body, out)
  return out
}

/** A table: a row of cells (trees) for each item, and where an item has actions (nodes) a last column for them. */
export function table(head, rows, cx, ctx) {
  const acts = rows.some((r) => r.each?.length)
  const labels = acts ? [...head, 'Actions'] : head
  const cell = (label, value, missing = false) => el('td', { class: missing ? 'missing' : undefined }, el('span', { class: 'cell-label' }, label), value)
  const row = (r, i) => el('tr', {},
    r.cells.map((x, j) => cell(head[j], tree(x), x.k === 'none')),
    acts && cell('Actions', mount(el('div', { class: 'acts' }), r.each ?? [], cx, ctx.key + '/cell/' + i, { into: ctx.kids })))
  return el('div', { class: 'table-wrap value-table' }, el('table', { class: labels.length > 6 ? 'data many-columns' : 'data' },
    el('thead', {}, el('tr', {}, labels.map(h => el('th', { scope: 'col' }, h)))),
    el('tbody', {}, rows.map(row))))
}

/** What a display makes of a value, drawn into a box. */
export function blocks(box, p, cx, ctx) {
  if (!p.blocks.length) return box.append(note(p.list ? 'No items.' : 'Nothing to show.'))
  if (p.head) return box.append(table(p.head, p.blocks, cx, ctx))
  for (const [i, b] of p.blocks.entries()) {
    const it = el('div', { class: 'item' }, tree(b.tree))
    if (b.each.length) it.append(mount(el('div', { class: 'each' }), b.each, cx, ctx.key + '/item/' + i, { into: ctx.kids }))
    box.append(it)
  }
}

/** What a failed call says, in place, with a way to try again. */
export function failure(f, e, retry) {
  const again = retry && el('button', { type: 'button', class: 'btn emph-secondary small', onclick: retry }, icon('refresh-cw'), 'Try again')
  if (!e.problem) return el('div', { class: 'error', role: 'alert' }, icon('circle-alert'), el('div', { class: 'what' }, el('p', {}, e.message)), again)
  const p = problem(env.model, f, e.problem)
  return el('div', { class: 'error', role: 'alert' }, icon('circle-alert'),
    el('div', { class: 'what' },
      el('p', {}, el('b', {}, p.title), ' ', el('code', {}, [p.status, p.code].filter(Boolean).join(' '))),
      p.detail && el('p', {}, p.detail),
      p.details && el('div', {}, el('b', {}, p.details.title), tree(p.details.tree))),
    again)
}
