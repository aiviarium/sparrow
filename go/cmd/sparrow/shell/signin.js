// Signing in with the hub's issuer as messages: the authorization code flow
// with PKCE (RFC 7636) that a web client of an OpenID Connect provider runs
// (sparrow.reference_server.shell_sign_in). The page sends them; nothing here
// touches the network or the page.

const b64url = (bytes) => btoa(String.fromCharCode(...new Uint8Array(bytes))).replace(/\+/g, '-').replace(/\//g, '_').replace(/=+$/, '')

// A verifier or a state: 32 random bytes.
export const random = () => b64url(crypto.getRandomValues(new Uint8Array(32)))

// The S256 challenge of a verifier.
export const challenge = async (verifier) => b64url(await crypto.subtle.digest('SHA-256', new TextEncoder().encode(verifier)))

// The endpoints of the issuer `oidc` names, from its discovery document, or
// an error when the document is another issuer's.
export function endpoints(oidc, doc) {
  if (doc?.issuer !== oidc.issuer) throw new Error(`The discovery document of ${oidc.issuer} names another issuer.`)
  return doc
}

// The address that starts a sign-in, and what the page keeps until the
// issuer sends the person back: the verifier, the state and the place.
export async function authorize(oidc, ep, redirect, place, rand = random) {
  const pending = { verifier: rand(), state: rand(), place }
  const q = new URLSearchParams({
    response_type: 'code', client_id: oidc.clientId, redirect_uri: redirect, scope: (oidc.scopes ?? ['openid']).join(' '),
    state: pending.state, code_challenge: await challenge(pending.verifier), code_challenge_method: 'S256',
  })
  return { url: ep.authorization_endpoint + '?' + q, pending }
}

// What an address's query brings back from the issuer: a code to trade, an
// error to say, or null when it brings nothing.
export function returned(search, pending) {
  const q = new URLSearchParams(search)
  if (!q.has('code') && !q.has('error')) return null
  if (!pending || q.get('state') !== pending.state) return { error: "The sign-in didn't start on this page. Sign in again." }
  if (q.has('error')) return { error: `The issuer refused the sign-in: ${q.get('error_description') || q.get('error')}` }
  return { code: q.get('code') }
}

// The token endpoint's forms: a code for tokens, and a refresh token for new ones.
export const codeGrant = (oidc, redirect, code, verifier) =>
  new URLSearchParams({ grant_type: 'authorization_code', client_id: oidc.clientId, redirect_uri: redirect, code, code_verifier: verifier })
export const refreshGrant = (oidc, refresh) => new URLSearchParams({ grant_type: 'refresh_token', client_id: oidc.clientId, refresh_token: refresh })

// The address that ends the issuer's session and returns to the page, or
// null for an issuer without one.
export function endSession(oidc, ep, idToken, redirect) {
  if (!ep.end_session_endpoint) return null
  const q = new URLSearchParams({ client_id: oidc.clientId, post_logout_redirect_uri: redirect })
  if (idToken) q.set('id_token_hint', idToken)
  return ep.end_session_endpoint + '?' + q
}
