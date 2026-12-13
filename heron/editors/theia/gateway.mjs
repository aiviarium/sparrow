import http from 'node:http'
import { randomBytes, timingSafeEqual } from 'node:crypto'
import proxy from 'http-proxy'

const login = `<!doctype html><link rel="icon" href="data:,"><meta charset="utf-8"><meta name="viewport" content="width=device-width">
<title>Heron Workspace</title>
<style>
:root{color-scheme:light dark;font:14px system-ui}
body{margin:0;display:grid;min-height:100dvh;place-items:center;background:light-dark(#f6f6f8,#171718)}
form{display:grid;gap:14px;width:min(78vw,320px);padding:30px;background:light-dark(white,#242426);border-radius:16px}
h1{font-size:21px;margin:0 0 6px}
input,button{padding:10px;font:inherit;border:1px solid #8886;border-radius:8px;min-width:0}
button{cursor:pointer;background:#c3abff;color:#211830;border:none;font-weight:600}
</style>
<form method="post" action="/unlock"><h1>Heron Workspace</h1>
<label for="token">Workspace token</label>
<input id="token" name="token" type="password" autocomplete="current-password" required autofocus>
<button>Open workspace</button></form>`

function local(req, upgrade = false) {
  const { host, origin } = req.headers
  return /^(127\.0\.0\.1|localhost)(:\d+)?$/.test(host) &&
    ((!upgrade && !origin && req.method === 'GET') || origin === 'http://' + host)
}

export function serve({ socketPath, token, hub }) {
  const backend = proxy.createProxyServer({ target: { socketPath, protocol: 'http:' } })
  const upstream = hub && proxy.createProxyServer({ target: hub.origin, changeOrigin: true })
  const ticket = randomBytes(32).toString('hex')
  const cookie = req => 'heron-' + req.headers.host.split(':').at(-1) + '=' + ticket
  const allowed = req => req.headers.cookie?.split(/;\s*/).includes(cookie(req))
  // Theia sets its own connection cookie for Socket.IO. Keep it separate
  // per forwarded port, and never send either cookie to the hub.
  const key = req => 'theia-' + req.headers.host.split(':').at(-1)
  backend.on('proxyRes', (response, req) => {
    const cookies = response.headers['set-cookie']
    if (cookies) response.headers['set-cookie'] = cookies.map(value =>
      value.replace(/^theia-connection-token=/, key(req) + '='))
  })
  function destination(req) {
    const value = req.headers.cookie.split(/;\s*/).find(c => c.startsWith(key(req) + '='))
    delete req.headers.cookie
    if (req.url.startsWith('/sparrow/')) {
      if (hub && req.headers.origin) req.headers.origin = hub.origin
      return upstream
    }
    if (value) req.headers.cookie = 'theia-connection-token=' + value.slice(key(req).length + 1)
    return backend
  }
  function failed(err, req, res) {
    if (res.headersSent || !res.writeHead) res.destroy()
    else res.writeHead(502).end()
  }
  const server = http.createServer(async (req, res) => {
    res.setHeader('X-Sparrow-IDE', 'workspace')
    res.setHeader('X-Frame-Options', 'SAMEORIGIN')
    res.setHeader('Cache-Control', 'no-store')
    if (!local(req) || !req.url.startsWith('/') || req.url.startsWith('//')) return res.writeHead(403).end()
    if (req.url === '/unlock' && req.method === 'POST') {
      let body = ''
      try {
        for await (const chunk of req) {
          body += chunk
          if (body.length > 1024) return res.writeHead(413).end()
        }
      } catch { return res.destroy() }
      const value = Buffer.from(new URLSearchParams(body).get('token') || '')
      if (value.length === token.length && timingSafeEqual(value, Buffer.from(token))) {
        return res.writeHead(303, { Location: '/', 'Set-Cookie': cookie(req) + '; HttpOnly; SameSite=Lax; Path=/' }).end()
      }
      return res.writeHead(401, { 'Content-Type': 'text/html' }).end(login.replace('<input', '<strong>Invalid token</strong><input'))
    }
    if (!allowed(req)) {
      if (req.method === 'GET' && req.url.split('?')[0] === '/') return res.writeHead(200, { 'Content-Type': 'text/html' }).end(login)
      return res.writeHead(401).end()
    }
    const target = destination(req)
    if (!target && req.url === '/sparrow/auth') return res.writeHead(200, { 'Content-Type': 'application/json' }).end('null')
    if (!target) return res.writeHead(404).end()
    target.web(req, res, failed)
  })
  server.on('upgrade', (req, socket, head) => {
    if (!local(req, true) || !allowed(req)) return socket.destroy()
    const target = destination(req)
    if (!target) return socket.destroy()
    target.ws(req, socket, head, failed)
  })
  return server
}
