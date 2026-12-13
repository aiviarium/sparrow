// The field journal example in the browser: its views as `heron generate`
// writes them, drawn by the shell's renderer, with the journal's methods
// answered in this page from made-up readings. Nothing leaves the page.
import { CORE, RENDERS, describe, resolveView } from './shell/view.js'
import { env } from './shell/dom.js'
import { Page } from './shell/draw.js'

const FACET = 'example.journal'

const readings = [
  { id: 'r1', name: 'Andromeda Galaxy', count: 1, notes: 'A faint oval smudge, brightest at the core. Seen best with averted vision.' },
  { id: 'r2', name: 'Pleiades', count: 9, notes: 'Nine stars counted by eye, more at low power. Steady seeing with the moon below the horizon.' },
  { id: 'r3', name: 'Perseid meteors', count: 23, notes: 'Counted over one hour from the north field, most before midnight.' },
]

const problem = (code, status, detail) => Object.assign(new Error(detail), { problem: { code, status, detail } })
const reading = (id) => readings.find((r) => r.id === id) ?? Promise.reject(problem('not_found', 404, `There is no reading ${id}.`))

// The journal's methods, by name without case or separators.
const METHODS = {
  listreadings: () => readings,
  getreading: ({ id }) => reading(id),
  addreading: ({ name, count, notes = '' }) => {
    if (!name?.trim()) throw problem('invalid_argument', 400, 'A reading needs a name.')
    const r = { id: 'r' + (readings.length + 1), name: name.trim(), count, notes }
    readings.push(r)
    return r
  },
}

const [doc, views] = await Promise.all(['openapi.json', 'views.json'].map(async (u) => {
  const res = await fetch(u)
  if (!res.ok) throw new Error(`${u}: ${res.status}`)
  return res.json()
}))

// The view and input a hash names. A hash that doesn't parse throws, and the page says so.
const where = (hash) => {
  const [, name = '', input] = /^#\/([^?]*)(?:\?input=(.*))?$/.exec(hash) ?? []
  return { name: decodeURIComponent(name), input: input === undefined ? undefined : { value: JSON.parse(decodeURIComponent(input)) } }
}
const href = (link) => '#/' + encodeURIComponent(link.view ?? '') + (link.input ? '?input=' + encodeURIComponent(JSON.stringify(link.input.value)) : '')

Object.assign(env, {
  model: describe(doc),
  signal: new AbortController().signal,
  async call(me, input, signal) {
    signal?.throwIfAborted()
    const run = METHODS[me.name.split(/[./]/).pop().replace(/_/g, '').toLowerCase()]
    if (!run) throw problem('unimplemented', 501, `This example doesn't answer ${me.name}.`)
    return structuredClone(await run(input ?? {}))
  },
  href,
  go: (to) => (to === location.hash ? route() : (location.hash = to)),
})

// The element variants each mode draws: core alone, core and sections, or all the renderer draws.
const SUPPORTS = { core: new Set(CORE), section: new Set([...CORE, 'section']), all: RENDERS }

const main = document.getElementById('view')
let page, view

const supports = () => SUPPORTS[document.querySelector('input[name=elements]:checked')?.value] ?? RENDERS

function route() {
  page?.dispose()
  page = new Page({ facet: FACET })
  main.replaceChildren(page.el)
  let at
  try {
    at = where(location.hash)
  } catch {
    view = undefined
    return page.fail(new Error("The address doesn't name a view this example has."))
  }
  view = Object.hasOwn(views, at.name) ? views[at.name] : undefined
  if (!view) return page.fail(new Error(`The example has no view ${at.name}.`))
  page.show(resolveView(view, supports()), { input: at.input })
  document.title = `${view.title ?? 'Field journal'} · Sparrow example`
}

// Another mode draws the same view again in the same page, which keeps its state.
const redraw = () => (view && !page.fatal ? page.show(resolveView(view, supports())) : route())

addEventListener('hashchange', route)
for (const r of document.querySelectorAll('input[name=elements]')) r.addEventListener('change', redraw)
document.querySelector('.skip')?.addEventListener('click', (e) => {
  e.preventDefault()
  main.focus()
})
route()
