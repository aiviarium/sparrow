import { test } from 'node:test'
import assert from 'node:assert/strict'
import http from 'node:http'
import { once } from 'node:events'
import { needsStreamProxy, streamFetch, streamsFor } from '../streams.js'

test('live reads share a window and release their upstream requests on cancellation or disconnect', { timeout: 5000 }, async t => {
  let count = 0
  const ended = Promise.withResolvers()
  const hub = http.createServer((req, res) => {
    req.resume()
    if (req.headers.authorization !== 'Bearer example') return res.writeHead(401).end('Sign in')
    res.write('{"entry":1}\n')
    res.on('close', () => { if (++count === 8) ended.resolve() })
  })
  hub.listen(0, '127.0.0.1')
  await once(hub, 'listening')
  t.after(() => { hub.closeAllConnections(); hub.close() })
  const server = streamsFor('http://127.0.0.1:' + hub.address().port)
  const call = streamFetch({ ...server, cancel: async id => server.cancel(id) })
  const route = '/sparrow/call/example/watch'
  const headers = { 'Content-Type': 'application/json', Authorization: 'Bearer example' }
  const abort = new AbortController()
  for (let i = 0; i < 8; i++) {
    const response = await call(route, { headers, body: '{}', signal: i % 2 ? abort.signal : undefined })
    const reader = response.body.getReader()
    assert.equal(new TextDecoder().decode((await reader.read()).value), '{"entry":1}\n')
    if (i === 0) await reader.cancel()
  }
  const failed = await call(route, { headers: { ...headers, Authorization: 'Bearer expired' }, body: '{}' })
  assert.equal(failed.status, 401)
  assert.equal(await failed.text(), 'Sign in')
  await assert.rejects(call('/sparrow/call/../../other', { headers }), /Invalid hub route/)
  abort.abort()
  server.dispose()
  await ended.promise
})

test('both builds use the same multiplexed hub connection', () => {
  for (const protocol of ['h2', 'h3', 'http/1.1', undefined]) {
    assert.equal(needsStreamProxy('browser', protocol), false)
    assert.equal(needsStreamProxy('workspace', protocol), !['h2', 'h3'].includes(protocol))
  }
})
