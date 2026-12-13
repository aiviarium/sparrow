// A loopback HTTP/1 listener can exhaust a browser's six connections just
// opening a few live views. Use Theia's existing per-window RPC connection
// for streaming POSTs. The same HTTP bridge still handles each request.
export const streamPath = '/services/heron/hub-streams'

export function streamsFor(hub) {
  const active = new Map()
  function cancel(id) {
    active.get(id)?.controller.abort()
    active.delete(id)
  }
  return {
    async start(id, path, headers, body) {
      if (!hub || !path.startsWith('/sparrow/call/') || active.has(id)) throw new Error('Invalid hub stream')
      const url = new URL(path, hub)
      if (url.origin !== hub || !url.pathname.startsWith('/sparrow/call/')) throw new Error('Invalid hub route')
      const controller = new AbortController()
      const stream = { controller }
      active.set(id, stream)
      try {
        const response = await fetch(url, {
          method: 'POST', redirect: 'error', body, signal: controller.signal,
          headers: { Authorization: headers.Authorization, 'Content-Type': headers['Content-Type'] },
        })
        stream.reader = response.body?.getReader()
        return response.status
      } catch (error) {
        cancel(id)
        throw error
      }
    },
    async read(id) {
      try {
        const next = await active.get(id)?.reader?.read()
        if (next && !next.done) return next.value
        active.delete(id)
        return null
      } catch (error) {
        cancel(id)
        throw error
      }
    },
    cancel,
    dispose() {
      for (const id of active.keys()) cancel(id)
    },
  }
}

export function streamFetch(server) {
  return async (path, { signal, headers, body }) => {
    signal?.throwIfAborted()
    const id = crypto.randomUUID()
    const close = () => signal?.removeEventListener('abort', abort)
    const abort = () => {
      close()
      void server.cancel(id).catch(() => {})
    }
    signal?.addEventListener('abort', abort, { once: true })
    try {
      const status = await server.start(id, path, headers, body)
      signal?.throwIfAborted()
      const bytes = new ReadableStream({
        async pull(controller) {
          try {
            const chunk = await server.read(id)
            signal?.throwIfAborted()
            if (chunk) controller.enqueue(chunk)
            else { close(); controller.close() }
          } catch (error) {
            close()
            controller.error(error)
          }
        },
        cancel: abort,
      })
      return new Response(bytes, { status })
    } catch (error) {
      close()
      signal?.throwIfAborted()
      throw error
    }
  }
}

// A multiplexed front door can serve the same origin for both builds,
// even when the workspace process has no network access of its own.
export function needsStreamProxy(mode, protocol) {
  return mode === 'workspace' && protocol !== 'h2' && protocol !== 'h3'
}
