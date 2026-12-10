// The shell's sign-in with the hub's issuer as messages: the addresses and
// forms it sends, and what it makes of the issuer's answers
// (sparrow.reference_server.shell_sign_in).
import assert from 'node:assert/strict'
import { test } from 'node:test'
import { authorize, challenge, codeGrant, endSession, endpoints, refreshGrant, returned } from '../signin.js'

const oidc = { id: 'login.example.test', issuer: 'https://login.example.test', clientId: 'shell-client', scopes: ['openid', 'offline_access'] }
const ep = { issuer: oidc.issuer, authorization_endpoint: 'https://login.example.test/authorize', token_endpoint: 'https://login.example.test/oauth/token', end_session_endpoint: 'https://login.example.test/end_session' }
const shell = 'https://hub.example.test/'

test('the challenge is the S256 one RFC 7636 gives for its verifier', async () => {
  assert.equal(await challenge('dBjftJeZ4CVP-mB92K27uhbUJU1p1r_wW1gFWFOEjXk'), 'E9Melhoa2OwvFrEMTJguCHaoeK1t8URWbuGJSstw-cM')
})

test('a discovery document of another issuer is refused', () => {
  assert.equal(endpoints(oidc, ep), ep)
  assert.throws(() => endpoints(oidc, { ...ep, issuer: 'https://other.example.test' }), /another issuer/)
})

test('a sign-in asks for a code with PKCE and comes back to the shell', async () => {
  const draws = ['the-verifier', 'the-state']
  const { url, pending } = await authorize(oidc, ep, shell, '#facet=acme.parcels', () => draws.shift())
  assert.deepEqual(pending, { verifier: 'the-verifier', state: 'the-state', place: '#facet=acme.parcels' })
  const u = new URL(url)
  assert.equal(u.origin + u.pathname, ep.authorization_endpoint)
  assert.deepEqual(Object.fromEntries(u.searchParams), {
    response_type: 'code', client_id: 'shell-client', redirect_uri: shell, scope: 'openid offline_access',
    state: 'the-state', code_challenge: await challenge('the-verifier'), code_challenge_method: 'S256',
  })
})

test('the return trades a code only for the state the sign-in sent', () => {
  const pending = { verifier: 'v', state: 's1', place: '' }
  assert.equal(returned('', pending), null)
  assert.equal(returned('?other=1', pending), null)
  assert.deepEqual(returned('?code=c1&state=s1', pending), { code: 'c1' })
  assert.match(returned('?code=c1&state=s2', pending).error, /didn't start on this page/)
  assert.match(returned('?code=c1&state=s1', null).error, /didn't start on this page/)
  assert.deepEqual(returned('?error=access_denied&error_description=No+account&state=s1', pending), { error: 'The issuer refused the sign-in: No account' })
})

test('the token forms carry the client, the redirect and the verifier', () => {
  assert.deepEqual(Object.fromEntries(codeGrant(oidc, shell, 'c1', 'v')), { grant_type: 'authorization_code', client_id: 'shell-client', redirect_uri: shell, code: 'c1', code_verifier: 'v' })
  assert.deepEqual(Object.fromEntries(refreshGrant(oidc, 'r1')), { grant_type: 'refresh_token', client_id: 'shell-client', refresh_token: 'r1' })
})

test('signing out ends the issuer session and returns to the shell', () => {
  const u = new URL(endSession(oidc, ep, 'id-token', shell))
  assert.equal(u.origin + u.pathname, ep.end_session_endpoint)
  assert.deepEqual(Object.fromEntries(u.searchParams), { client_id: 'shell-client', post_logout_redirect_uri: shell, id_token_hint: 'id-token' })
  assert.equal(endSession(oidc, { ...ep, end_session_endpoint: undefined }, 'id-token', shell), null)
})
