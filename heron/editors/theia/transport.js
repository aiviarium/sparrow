// The workspace can reach the hub even when the browser cannot. Tickets
// refresh against the hub's advertised endpoint, not the tunnel's address.
export function forwardedTransport(origin, connect) {
  const local = new URL('/sparrow/ws', origin)
  local.protocol = local.protocol === 'https:' ? 'wss:' : 'ws:'
  return async ({ websocket }, options) => {
    if (!websocket) throw new Error('The hub needs a WebSocket listener for a workspace connection.')
    const result = await connect({ websocket: local.href }, options)
    return { ...result, endpoint: websocket }
  }
}
