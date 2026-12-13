// One section, shared by hosts that draw a navigation tree. Opening the view
// never runs a command. The only other calls are its filtered reads
// (sparrow.views.navigation.areas).
import { opens, section, sectionActions, sectionCommands } from './nav.js'
import { emptyFilters, lostAccess, openBody, patchView, viewsRoute } from './view.js'

/** Follow a section until its place closes. A page replacement retires its
 * commands and reads together, without restarting the view stream. */
export function watchSection({ model, nav, node, held, call, signal, entries }, emit) {
  const life = new AbortController()
  let reads
  let view
  let plan
  let shown
  let ended
  const to = opens(model, nav, node, { held })

  const dispose = () => {
    signal?.removeEventListener('abort', dispose)
    life.abort()
    reads?.abort()
  }
  const publish = ({ error, ...next }) => {
    if (life.signal.aborted) return
    const generation = reads
    const current = () => !life.signal.aborted && !generation?.signal.aborted && shown === snapshot
    const snapshot = { facet: to.facet, actions: [], entries: [], ...next, error: error ?? ended, current }
    shown = snapshot
    emit(snapshot)
  }
  const fail = (error) => {
    if (life.signal.aborted) return
    reads?.abort()
    reads = undefined
    plan = undefined
    publish({ error })
  }

  function reload({ snapshotsOnly = false } = {}) {
    if (snapshotsOnly && plan?.collection?.stream) return
    if (life.signal.aborted || !plan) return
    reads?.abort()
    reads = new AbortController()
    const { signal } = reads
    const { page, collection, actions, reads: conditions } = plan
    let list = []
    // A command condition can finish before the list. Never let it publish
    // a temporary empty result, especially on the refresh after a create.
    let ready = !collection || emptyFilters(collection).length > 0
    let more
    let error
    const extra = conditions.map(() => [])
    const draw = () => {
      if (!ready || signal.aborted) return
      const commands = sectionCommands(model, nav, node, held, [...actions, ...extra.flat()])
      publish({ page, collection, actions: commands, entries: list, more, error })
    }
    const load = async (token) => {
      if (signal.aborted) return
      more = undefined
      try {
        const result = await entries(collection, signal, {
          ask: { token }, start: list,
          each(rows) { list = rows; ready = true; draw() },
        })
        if (signal.aborted) return
        list = result.entries
        if (result.more !== undefined) {
          const next = () => more === next && load(result.more)
          more = next
        }
      } catch (e) {
        if (signal.aborted) return
        if (lostAccess(e.problem ?? e)) return fail(e)
        error = e
      }
      ready = true
      draw()
    }
    if (ready) draw()
    else {
      // An empty live stream may stay silent. Leave creation available.
      if (collection.stream && !shown) {
        ready = true
        if (actions.length) draw()
      }
      if (!signal.aborted) void load()
    }

    conditions.forEach(async (show, i) => {
      if (signal.aborted) return
      try {
        const result = await call(show.me, show.input, signal, true)
        if (!signal.aborted) extra[i] = sectionActions(model, show, result)
      } catch (e) {
        // A missing conditional command does not invalidate the other reads.
        if (signal.aborted || lostAccess(e.problem ?? e)) return
        error = e
      }
      draw()
    })
  }

  function replace(next, sets) {
    view = next
    plan = section(model, node, held, view, plan?.page.state, sets)
    if (!plan) return fail(new Error('The section no longer resolves.'))
    reload()
  }

  async function start() {
    if (to.view) return replace(to.view)
    if (!to.link || to.link.url) return fail(new Error(to.note ?? 'This place has no view.'))
    const route = viewsRoute(model, to.facet)
    if (!route.me) return fail(new Error('The hub has no views facet.'))
    const updates = await call(route.me, openBody(route, to.link.view, to.link.input), life.signal, true)
    for await (const update of updates) {
      if (life.signal.aborted) return
      if (update.patch && view) {
        const patched = patchView(view, update.patch)
        replace(patched.view, patched.sets)
      } else if (update.view && (!plan || JSON.stringify(update.view) !== JSON.stringify(view))) replace(update.view)
    }
    if (!view) return fail(new Error('The hub sent no view.'))
    if (life.signal.aborted || !plan) return
    // Keep the last list and in-flight reads. A later result must still
    // offer a reconnect until the person asks to open the view again.
    ended = new Error('Live updates ended.')
    if (shown?.current()) publish(shown)
  }
  if (signal?.aborted) dispose()
  else {
    signal?.addEventListener('abort', dispose, { once: true })
    void start().catch(fail)
  }
  return { dispose, reload }
}
