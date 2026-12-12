// A live collection can send its initial records individually. Only the
// latest valid snapshot in a frame needs to build buttons and menus.
export function sectionUpdates(subscribe, draw, frames = window) {
  let frame
  let latest
  const feed = subscribe(snapshot => {
    latest = snapshot
    frame ??= frames.requestAnimationFrame(() => {
      frame = undefined
      const next = latest
      latest = undefined
      if (next.current()) draw(next)
    })
  })
  return {
    reload: feed.reload,
    dispose() {
      if (frame !== undefined) frames.cancelAnimationFrame(frame)
      feed.dispose()
    },
  }
}
