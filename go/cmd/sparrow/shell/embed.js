// Code a facet brings (sparrow.views.code): an embed runs its web asset in a frame of its own once the person approves it, and draws its fallback
// where it isn't approved or can't be run. The asset reaches the hub only through the calls the page makes as the person.
import { approval, bridge, matches, question } from './code.js'
import { methodNamed } from './view.js'
import { confirmCode, el, env, note, toast } from './dom.js'
import { mount } from './draw.js'

const APPROVE = 'sparrow.code.approve'
const APPROVED = 'sparrow.code.approved'
const stored = (key, or) => { try { return JSON.parse(localStorage.getItem(key)) ?? or } catch { return or } }

// Whether to run an asset: by the setting and the hashes approved for this hub, else the person's answer (approval.ask_first, approve_setting).
let asking = Promise.resolve()
const approved = (f, e) => (asking = asking.then(async () => {
  const all = stored(APPROVED, {})
  const mine = all[location.origin] ?? []
  const how = approval(localStorage.getItem(APPROVE) ?? 'ask', mine, e)
  if (how !== 'ask') return how === 'yes'
  const answer = await confirmCode(question(f, e, location.origin))
  if (answer === 'always') localStorage.setItem(APPROVE, 'always')
  if (answer === 'run') localStorage.setItem(APPROVED, JSON.stringify({ ...all, [location.origin]: [...mine, e.hash] }))
  return answer === 'run' || answer === 'always'
}))

const dark = matchMedia('(prefers-color-scheme: dark)')
const more = matchMedia('(prefers-contrast: more)')
function theme() {
  const s = getComputedStyle(document.documentElement)
  const v = (name) => s.getPropertyValue(name).trim()
  return {
    kind: more.matches ? 'contrast' : dark.matches ? 'dark' : 'light',
    tokens: { background: v('--bg'), foreground: v('--text'), muted: v('--muted'), accent: v('--accent'), border: v('--line'), danger: v('--error'), warning: v('--warn'), success: v('--ok'), font: s.fontFamily, mono: 'ui-monospace, monospace' },
  }
}

/** An embed: its web asset in a frame of its own, once approved; its fallback otherwise (draw_embed, embed_fallback, embed_size). */
export function embedPart(n, cx, ctx) {
  const box = el('div', { class: 'embed' })
  const f = env.model.facets[cx.facet]
  const fallback = (why) => {
    box.replaceChildren(...(why ? [note(why)] : []))
    const inner = el('div', { class: 'flow' })
    box.append(inner)
    mount(inner, n.fallback, cx, ctx.key, { into: ctx.kids })
  }
  const state = `sparrow.code.state:${location.origin}:${cx.facet}:${n.asset?.name ?? ''}`
  const closers = []
  let closed = false
  ;(async () => {
    if (!n.asset || !(await approved(f, n.asset))) return fallback()
    let html
    try { html = await env.fetchAsset(n.asset) } catch (e) { return fallback(`The code ${n.web} could not be run: ${e.message}`) }
    if (closed) return
    const frame = el('iframe', { sandbox: 'allow-scripts allow-forms allow-popups allow-modals', srcdoc: html, title: n.web })
    const fills = cx.plan?.fill
    if (!fills) frame.style.height = (n.height ?? 300) + 'px'
    const host = {
      context: () => ({ host: 'web', hub: location.origin, facet: cx.facet, view: cx.opened?.view ?? '', input: n.input, item: n.item, theme: theme() }),
      call(facet, method, input, signal) {
        const { me, code, detail } = methodNamed(env.model.facets[facet ?? cx.facet], method)
        if (!me) throw Object.assign(new Error(detail), { problem: { status: code === 'not_found' ? 404 : 400, code, detail } })
        return env.call(me, input, signal) // as the person's own calls are made (calls_as_the_person)
      },
      async stream(facet, method, input, sink, signal) {
        const { hub, openChannel } = await env.channel()
        return openChannel(await hub.waitReady({ signal }), facet ?? cx.facet, method, input, sink, signal)
      },
      open: (t) => env.go(env.href({ facet: t.facet ?? cx.facet, view: t.view, input: t.input === undefined ? undefined : { value: t.input } })),
      notify: (t) => toast(t.text, { tone: t.tone === 'critical' ? 'critical' : t.tone === 'caution' ? 'caution' : t.tone === 'positive' ? 'positive' : 'info' }),
      getState: () => stored(state, null),
      setState: (v) => localStorage.setItem(state, JSON.stringify(v)),
      resize: (h) => { if (!fills) frame.style.height = h + 'px' },
    }
    const b = bridge(host, (m) => frame.contentWindow?.postMessage(m, '*'))
    const onMessage = (ev) => ev.source === frame.contentWindow && b.receive(ev.data)
    const onTheme = () => b.event('theme', theme())
    addEventListener('message', onMessage)
    dark.addEventListener('change', onTheme)
    more.addEventListener('change', onTheme)
    closers.push(() => {
      removeEventListener('message', onMessage)
      dark.removeEventListener('change', onTheme)
      more.removeEventListener('change', onTheme)
      b.close()
    })
    box.replaceChildren(frame)
  })()
  return { el: box, dispose: () => { closed = true; closers.forEach((c) => c()) } }
}
