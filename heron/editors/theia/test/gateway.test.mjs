import { test } from 'node:test'
import assert from 'node:assert/strict'
import http from 'node:http'
import { once } from 'node:events'
import { join } from 'node:path'
import { mkdtempSync, rmSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { serve } from '../gateway.mjs'
import { forwardedTransport } from '../transport.js'

async function listen(t, server, path) {
  if (path) server.listen(path)
  else server.listen(0, '127.0.0.1')
  await once(server, 'listening')
  t.after(() => server.close())
  if (!path) return 'http://127.0.0.1:' + server.address().port
}

function upgrade(url, headers) {
  return new Promise((resolve, reject) => {
    const req = http.request(url, { headers: { ...headers, Connection: 'Upgrade', Upgrade: 'websocket' } })
    req.on('upgrade', (res, socket) => { socket.destroy(); resolve(res.statusCode) })
    req.on('error', reject)
    req.end()
  })
}

test('loopback login protects files and upgrades, and keeps both cookies out of hub requests', async t => {
  const dir = mkdtempSync(join(tmpdir(), 'ide-'))
  t.after(() => rmSync(dir, { recursive: true, force: true }))
  const socketPath = join(dir, 'server')
  const backend = http.createServer((req, res) => {
    res.setHeader('Set-Cookie', 'theia-connection-token=example; HttpOnly')
    res.end(req.headers.cookie || 'editor')
  })
  await listen(t, backend, socketPath)
  const upstream = http.createServer((req, res) => {
    res.end(JSON.stringify([req.headers.origin, req.headers.cookie, req.url]))
  })
  const hub = new URL(await listen(t, upstream))
  upstream.on('upgrade', (req, socket) => {
    assert.equal(req.headers.origin, hub.origin)
    assert.equal(req.headers.cookie, undefined)
    socket.end('HTTP/1.1 101 Switching Protocols\r\nConnection: Upgrade\r\nUpgrade: websocket\r\n\r\n')
  })
  const origin = await listen(t, serve({ socketPath, hub, token: 'example' }))
  const login = (token, from = origin) => fetch(origin + '/unlock', {
    method: 'POST', headers: { Origin: from }, body: new URLSearchParams({ token }), redirect: 'manual',
  })
  assert.equal((await fetch(origin)).headers.get('X-Sparrow-IDE'), 'workspace')
  assert.equal((await fetch(origin + '/bundle.js')).status, 401)
  assert.equal((await login('wrong')).status, 401)
  assert.equal((await login('example', 'https://other.example.test')).status, 403)
  const response = await login('example')
  assert.equal(response.status, 303)
  const ticket = response.headers.get('set-cookie').split(';')[0]
  assert.ok(!ticket.includes('example'))
  const editor = await fetch(origin, { headers: { cookie: ticket } })
  assert.equal(await editor.text(), 'editor')
  const cookie = ticket + '; ' + editor.headers.get('set-cookie').split(';')[0]
  assert.equal(await (await fetch(origin, { headers: { cookie } })).text(), 'theia-connection-token=example')
  const path = '/sparrow/call/example/write?input=abc'
  const result = await fetch(origin + path, { method: 'POST', headers: { origin, cookie } })
  assert.deepEqual(await result.json(), [hub.origin, null, path])
  const ws = origin + '/sparrow/ws'
  await assert.rejects(upgrade(ws, { origin }))
  await assert.rejects(upgrade(ws, { cookie, origin: 'https://other.example.test' }))
  assert.equal(await upgrade(ws, { cookie, origin }), 101)
})

test('native channels use the forward while ticket refresh names the advertised endpoint', async () => {
  const transport = forwardedTransport('http://127.0.0.1:3100', async (endpoints, options) => {
    assert.deepEqual(endpoints, { websocket: 'ws://127.0.0.1:3100/sparrow/ws' })
    assert.equal(options.timeout, 5)
    return { binding: 'websocket', endpoint: endpoints.websocket }
  })
  const websocket = 'wss://hub.example.test/sparrow/ws'
  const connected = await transport({ websocket, webtransport: 'https://hub.example.test/sparrow/wt' }, { timeout: 5 })
  assert.equal(connected.endpoint, websocket)
  await assert.rejects(transport({}), /WebSocket/)
})
