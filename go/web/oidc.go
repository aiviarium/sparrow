package web

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/mldsa"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/names"
)

// AuthDiscovery is returned by GET /sparrow/auth so clients (browser or
// desktop) can discover how to authenticate against a hub given only its URL.
type AuthDiscovery struct {
	Modes []string `json:"modes"`
	// OIDC is the first of Issuers, for clients that know one issuer only.
	OIDC *OIDCDiscoveryInfo `json:"oidc,omitempty"`
	// Issuers are the identity providers the hub trusts, each with the
	// issuer ID its people's principals carry.
	Issuers []OIDCDiscoveryInfo `json:"issuers,omitempty"`
	// Modules says who signs this hub's web modules, so a client whose
	// trusted keys are configurable (the desktop app) can offer to trust them
	// for this hub's modules.
	Modules *ModulePublisher `json:"modules,omitempty"`
}

// ModulePublisher is the publisher of a hub's web modules: a name to show and
// the root keys (hex Ed25519 public keys) the hub vouches for.
type ModulePublisher struct {
	Publisher string   `json:"publisher,omitempty"`
	Keys      []string `json:"keys"`
}

// OIDCDiscoveryInfo describes the public OIDC parameters a client needs to
// run an Authorization Code + PKCE flow.
type OIDCDiscoveryInfo struct {
	// ID is the issuer ID: the name the hub gives the issuer, and the
	// suffix of its people's principals.
	ID       string   `json:"id,omitempty"`
	Issuer   string   `json:"issuer"`
	ClientID string   `json:"clientId"`
	Scopes   []string `json:"scopes,omitempty"`
}

// OIDCOptions configure OIDCAuthenticator.
type OIDCOptions struct {
	// Issuer is the OIDC issuer URL (e.g. "https://auth.example.com").
	Issuer string
	// ClientID is the OAuth2/OIDC client ID (used for aud/azp validation and
	// advertised in GET /sparrow/auth).
	ClientID string
	// Audience is an optional expected "aud" value (defaults to ClientID).
	Audience string
	// Scopes are advertised in GET /sparrow/auth (default: openid profile email offline_access).
	Scopes []string
	// IssuerID is the name the hub gives this issuer, in the node-ID
	// grammar; the host name of Issuer is recommended. Required. A person
	// the issuer authenticates is user:<subject>@<IssuerID> and each of
	// their groups group:<name>@<IssuerID>, with the subject and the name
	// encoded (names.PersonPrincipal, names.IssuerGroup).
	IssuerID string
	// GroupsClaim is the JWT claim containing a list of groups (default "groups").
	GroupsClaim string
	// DisableZitadelRoles disables reading Zitadel's role claims (below)
	// as groups.
	DisableZitadelRoles bool
	// ZitadelProjectID is the Zitadel project whose roles become groups:
	// the keys of the claim "urn:zitadel:iam:org:project:<id>:roles".
	// It defaults to Audience, which for Zitadel is the project's ID (the
	// audience of service accounts' tokens too). When neither is set, the
	// claim "urn:zitadel:iam:org:project:roles" is read instead; it holds
	// the roles in the project of the client the token was issued to,
	// which is the hub's project only because the audience is then
	// ClientID. With a project audience that claim would let an
	// application of another project, which may ask for this project as
	// audience, bring its own project's roles.
	ZitadelProjectID string
	// AllowedAlgs restricts accepted JWT signing algorithms. Defaults to all
	// that are supported: "EdDSA", "ES256", "ES384", "RS256", and ML-DSA
	// ("ML-DSA-44", "ML-DSA-65", "ML-DSA-87", RFC 9964). "none" and "HS*"
	// are always rejected. An issuer that signs with ML-DSA is held to it
	// with ["ML-DSA-65"], so a forged classical signature gains nothing
	// (sparrow.hub.identity.issuer_algorithms).
	AllowedAlgs []string
	// Optional RFC 7662 token introspection endpoint for opaque access tokens.
	IntrospectionURL          string
	IntrospectionClientID     string
	IntrospectionClientSecret string
	// ClockSkew is the allowed clock skew for exp/nbf (default 30s).
	ClockSkew time.Duration
	// HTTPClient is used for discovery, JWKS, and introspection requests.
	HTTPClient *http.Client
	// RootCAs, when HTTPClient is nil, are the certificate authorities the
	// issuer's TLS certificate is checked against instead of the system's,
	// such as an issuer's own self-signed certificate.
	RootCAs *x509.CertPool
	Now     func() time.Time
}

// OIDCAuthenticator verifies OIDC Bearer tokens (JWT via Discovery/JWKS, plus
// optional RFC 7662 opaque token introspection) using only Go's standard library.
type OIDCAuthenticator struct {
	o           OIDCOptions
	allowedAlgs map[string]bool
	client      *http.Client
	now         func() time.Time

	mu          sync.RWMutex
	jwksURL     string
	keys        map[string]crypto.PublicKey // kid -> pubkey
	allKeys     []crypto.PublicKey          // fallback when JWT has no kid
	lastRefresh time.Time
}

// NewOIDCAuthenticator creates an OIDCAuthenticator.
func NewOIDCAuthenticator(o OIDCOptions) (*OIDCAuthenticator, error) {
	o.Issuer = strings.TrimRight(strings.TrimSpace(o.Issuer), "/")
	if o.Issuer == "" {
		return nil, errors.New("web/oidc: Issuer is required")
	}
	if !names.IsNodeID(o.IssuerID) {
		return nil, fmt.Errorf("web/oidc: IssuerID %q is not a valid issuer ID", o.IssuerID)
	}
	if o.GroupsClaim == "" {
		o.GroupsClaim = "groups"
	}
	if o.ClockSkew <= 0 {
		o.ClockSkew = 30 * time.Second
	}
	if o.ZitadelProjectID == "" {
		o.ZitadelProjectID = o.Audience
	}
	if len(o.Scopes) == 0 {
		o.Scopes = []string{"openid", "profile", "email", "offline_access"}
	}
	algs := o.AllowedAlgs
	if len(algs) == 0 {
		algs = []string{"EdDSA", "ES256", "ES384", "RS256", "ML-DSA-44", "ML-DSA-65", "ML-DSA-87"}
	}
	allowed := map[string]bool{}
	for _, a := range algs {
		switch a {
		case "EdDSA", "ES256", "ES384", "RS256", "ML-DSA-44", "ML-DSA-65", "ML-DSA-87":
			allowed[a] = true
		default:
			return nil, fmt.Errorf("web/oidc: unsupported or disallowed alg %q", a)
		}
	}
	hc := o.HTTPClient
	if hc == nil {
		hc = &http.Client{Timeout: 10 * time.Second}
		if o.RootCAs != nil {
			tr := http.DefaultTransport.(*http.Transport).Clone()
			tr.TLSClientConfig = &tls.Config{RootCAs: o.RootCAs, MinVersion: tls.VersionTLS12}
			hc.Transport = tr
		}
	}
	now := o.Now
	if now == nil {
		now = time.Now
	}
	return &OIDCAuthenticator{
		o:           o,
		allowedAlgs: allowed,
		client:      hc,
		now:         now,
		keys:        map[string]crypto.PublicKey{},
	}, nil
}

// DiscoveryInfo returns the public OIDC info for GET /sparrow/auth.
func (a *OIDCAuthenticator) DiscoveryInfo() *OIDCDiscoveryInfo {
	return &OIDCDiscoveryInfo{
		ID:       a.o.IssuerID,
		Issuer:   a.o.Issuer,
		ClientID: a.o.ClientID,
		Scopes:   append([]string(nil), a.o.Scopes...),
	}
}

// Authenticate implements Authenticator.
func (a *OIDCAuthenticator) Authenticate(r *http.Request) (*Login, error) {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || tok == "" {
		return nil, ErrNoLogin
	}
	// If it looks like a 3-part JWS, verify locally via JWKS.
	if strings.Count(tok, ".") == 2 {
		login, err := a.verifyJWT(tok)
		if err == nil {
			return login, nil
		}
		if a.o.IntrospectionURL == "" {
			return nil, ErrNoLogin
		}
	}
	// Opaque token (or fallback): RFC 7662 introspection if configured.
	if a.o.IntrospectionURL != "" {
		return a.introspect(tok)
	}
	return nil, ErrNoLogin
}

func (a *OIDCAuthenticator) verifyJWT(tok string) (*Login, error) {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return nil, errors.New("malformed jwt")
	}
	hdrBytes, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, err
	}
	var hdr struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	if err := json.Unmarshal(hdrBytes, &hdr); err != nil {
		return nil, err
	}
	if !a.allowedAlgs[hdr.Alg] {
		return nil, fmt.Errorf("disallowed alg %q", hdr.Alg)
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, err
	}
	signingInput := []byte(parts[0] + "." + parts[1])

	keys, err := a.keysForKid(hdr.Kid)
	if err != nil || len(keys) == 0 {
		return nil, errors.New("no matching jwk")
	}
	verified := false
	for _, k := range keys {
		if verifySignature(hdr.Alg, k, signingInput, sig) {
			verified = true
			break
		}
	}
	if !verified {
		return nil, errors.New("invalid signature")
	}

	payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, err
	}
	var claims map[string]any
	if err := json.Unmarshal(payloadBytes, &claims); err != nil {
		return nil, err
	}
	// An ID token is signed by the same keys and may carry the same aud as
	// an access token (Zitadel's both have typ "JWT"), but it is a
	// statement to the client, not a credential for the hub. These claims
	// exist only in ID tokens (OIDC Core 2, 3.1.3.6, 3.3.2.11).
	for _, c := range []string{"nonce", "at_hash", "c_hash"} {
		if _, ok := claims[c]; ok {
			return nil, errors.New("an ID token is not an access token")
		}
	}
	return a.loginFromClaims(claims, tok)
}

func (a *OIDCAuthenticator) loginFromClaims(claims map[string]any, rawTok string) (*Login, error) {
	now := a.now()
	if iss, _ := claims["iss"].(string); iss != "" {
		if strings.TrimRight(iss, "/") != a.o.Issuer {
			return nil, errors.New("issuer mismatch")
		}
	} else if a.o.IntrospectionURL == "" {
		return nil, errors.New("missing iss")
	}

	wantAud := a.o.Audience
	if wantAud == "" {
		wantAud = a.o.ClientID
	}
	if wantAud != "" && !matchAudience(claims, wantAud) {
		return nil, errors.New("audience mismatch")
	}

	expFloat, ok := claims["exp"].(float64)
	if !ok {
		return nil, errors.New("missing exp")
	}
	exp := time.Unix(int64(expFloat), 0)
	if now.After(exp.Add(a.o.ClockSkew)) {
		return nil, errors.New("token expired")
	}
	if nbfFloat, ok := claims["nbf"].(float64); ok {
		nbf := time.Unix(int64(nbfFloat), 0)
		if now.Add(a.o.ClockSkew).Before(nbf) {
			return nil, errors.New("token not yet valid")
		}
	}

	sub, _ := claims["sub"].(string)
	if sub == "" {
		return nil, errors.New("missing sub claim")
	}
	principal := names.PersonPrincipal(a.o.IssuerID, sub)

	groupSet := map[string]bool{}
	if gArr, ok := claims[a.o.GroupsClaim].([]any); ok {
		for _, item := range gArr {
			if s, ok := item.(string); ok && s != "" {
				groupSet[names.IssuerGroup(a.o.IssuerID, s)] = true
			}
		}
	}
	if !a.o.DisableZitadelRoles {
		rolesClaim := "urn:zitadel:iam:org:project:roles"
		if a.o.ZitadelProjectID != "" {
			rolesClaim = "urn:zitadel:iam:org:project:" + a.o.ZitadelProjectID + ":roles"
		}
		if roles, ok := claims[rolesClaim].(map[string]any); ok {
			for role := range roles {
				if role != "" {
					groupSet[names.IssuerGroup(a.o.IssuerID, role)] = true
				}
			}
		}
	}
	groups := make([]string, 0, len(groupSet))
	for g := range groupSet {
		groups = append(groups, g)
	}
	sort.Strings(groups)

	return &Login{
		Principal: principal,
		Groups:    groups,
		Session:   loginSession(claims, rawTok),
		Expires:   exp.Truncate(time.Second),
	}, nil
}

// loginSession names the login session a token belongs to. AuthRefresh
// with a ticket from a renewed token must name the same one (sparrow.session.control), so it
// has to survive the refresh grant: the "sid" claim when the provider
// sets one. Zitadel's access tokens have none, but their token ID is
// "V2_<session>-at_<token>", and the session part stays across refreshes
// (checked against Zitadel v4.20.1). Otherwise every token is a session
// of its own: its jti, or a hash of the token.
func loginSession(claims map[string]any, rawTok string) string {
	if sid, _ := claims["sid"].(string); sid != "" {
		return sid
	}
	jti, _ := claims["jti"].(string)
	if rest, ok := strings.CutPrefix(jti, "V2_"); ok {
		if sess, _, ok := strings.Cut(rest, "-at_"); ok && sess != "" {
			return "V2_" + sess
		}
	}
	if jti != "" {
		return jti
	}
	sum := sha256.Sum256([]byte(rawTok))
	return "oidc-" + hex.EncodeToString(sum[:8])
}

func matchAudience(claims map[string]any, want string) bool {
	if azp, _ := claims["azp"].(string); azp == want {
		return true
	}
	switch aud := claims["aud"].(type) {
	case string:
		return aud == want
	case []any:
		for _, v := range aud {
			if s, ok := v.(string); ok && s == want {
				return true
			}
		}
	}
	return false
}

func (a *OIDCAuthenticator) introspect(tok string) (*Login, error) {
	form := url.Values{"token": {tok}}
	req, err := http.NewRequest(http.MethodPost, a.o.IntrospectionURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, ErrNoLogin
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if a.o.IntrospectionClientID != "" {
		req.SetBasicAuth(a.o.IntrospectionClientID, a.o.IntrospectionClientSecret)
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, ErrNoLogin
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, ErrNoLogin
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, ErrNoLogin
	}
	var claims map[string]any
	if err := json.Unmarshal(body, &claims); err != nil {
		return nil, ErrNoLogin
	}
	if active, _ := claims["active"].(bool); !active {
		return nil, ErrNoLogin
	}
	return a.loginFromClaims(claims, tok)
}

func (a *OIDCAuthenticator) keysForKid(kid string) ([]crypto.PublicKey, error) {
	a.mu.RLock()
	if kid != "" {
		if k, ok := a.keys[kid]; ok {
			a.mu.RUnlock()
			return []crypto.PublicKey{k}, nil
		}
	} else if len(a.allKeys) > 0 {
		out := append([]crypto.PublicKey(nil), a.allKeys...)
		a.mu.RUnlock()
		return out, nil
	}
	last := a.lastRefresh
	a.mu.RUnlock()

	if time.Since(last) < 5*time.Second && len(a.allKeys) > 0 {
		return nil, errors.New("jwks refresh cooldown")
	}
	if err := a.refreshJWKS(); err != nil {
		return nil, err
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	if kid != "" {
		if k, ok := a.keys[kid]; ok {
			return []crypto.PublicKey{k}, nil
		}
		return nil, nil
	}
	return append([]crypto.PublicKey(nil), a.allKeys...), nil
}

func (a *OIDCAuthenticator) refreshJWKS() error {
	a.mu.Lock()
	jwksURL := a.jwksURL
	a.mu.Unlock()

	if jwksURL == "" {
		discURL := a.o.Issuer + "/.well-known/openid-configuration"
		resp, err := a.client.Get(discURL)
		if err != nil {
			return err
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		_ = resp.Body.Close()
		if err != nil || resp.StatusCode != http.StatusOK {
			return fmt.Errorf("oidc discovery failed: status %d", resp.StatusCode)
		}
		var disc struct {
			JWKSURI string `json:"jwks_uri"`
		}
		if err := json.Unmarshal(body, &disc); err != nil || disc.JWKSURI == "" {
			return errors.New("oidc discovery missing jwks_uri")
		}
		jwksURL = disc.JWKSURI
	}

	resp, err := a.client.Get(jwksURL)
	if err != nil {
		return err
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	_ = resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks fetch failed: status %d", resp.StatusCode)
	}
	var set struct {
		Keys []jwkKey `json:"keys"`
	}
	if err := json.Unmarshal(body, &set); err != nil {
		return err
	}

	byKid := map[string]crypto.PublicKey{}
	var all []crypto.PublicKey
	for _, k := range set.Keys {
		if k.Use != "" && k.Use != "sig" {
			continue
		}
		pub, err := parseJWK(k)
		if err != nil {
			continue
		}
		all = append(all, pub)
		if k.Kid != "" {
			byKid[k.Kid] = pub
		}
	}

	a.mu.Lock()
	a.jwksURL = jwksURL
	a.keys = byKid
	a.allKeys = all
	a.lastRefresh = time.Now()
	a.mu.Unlock()
	return nil
}

type jwkKey struct {
	Kty string `json:"kty"`
	Kid string `json:"kid"`
	Use string `json:"use"`
	Crv string `json:"crv"`
	X   string `json:"x"`
	Y   string `json:"y"`
	N   string `json:"n"`
	E   string `json:"e"`
	// Alg and Pub are those of an AKP key (RFC 9964): the ML-DSA
	// parameter set, and the public key in base64url.
	Alg string `json:"alg"`
	Pub string `json:"pub"`
}

// mldsaParams returns the ML-DSA parameter set a JOSE algorithm names.
func mldsaParams(alg string) (mldsa.Parameters, bool) {
	switch alg {
	case "ML-DSA-44":
		return mldsa.MLDSA44(), true
	case "ML-DSA-65":
		return mldsa.MLDSA65(), true
	case "ML-DSA-87":
		return mldsa.MLDSA87(), true
	}
	return mldsa.Parameters{}, false
}

func parseJWK(k jwkKey) (crypto.PublicKey, error) {
	switch k.Kty {
	case "OKP":
		if k.Crv != "Ed25519" {
			return nil, errors.New("unsupported OKP curve")
		}
		b, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil || len(b) != ed25519.PublicKeySize {
			return nil, errors.New("bad ed25519 jwk")
		}
		return ed25519.PublicKey(b), nil
	case "EC":
		var curve elliptic.Curve
		switch k.Crv {
		case "P-256":
			curve = elliptic.P256()
		case "P-384":
			curve = elliptic.P384()
		default:
			return nil, errors.New("unsupported EC curve")
		}
		xb, err := base64.RawURLEncoding.DecodeString(k.X)
		if err != nil {
			return nil, err
		}
		yb, err := base64.RawURLEncoding.DecodeString(k.Y)
		if err != nil {
			return nil, err
		}
		return &ecdsa.PublicKey{
			Curve: curve,
			X:     new(big.Int).SetBytes(xb),
			Y:     new(big.Int).SetBytes(yb),
		}, nil
	case "AKP":
		params, ok := mldsaParams(k.Alg)
		if !ok {
			return nil, errors.New("unsupported AKP algorithm")
		}
		b, err := base64.RawURLEncoding.DecodeString(k.Pub)
		if err != nil {
			return nil, errors.New("bad AKP jwk")
		}
		return mldsa.NewPublicKey(params, b)
	case "RSA":
		nb, err := base64.RawURLEncoding.DecodeString(k.N)
		if err != nil {
			return nil, err
		}
		eb, err := base64.RawURLEncoding.DecodeString(k.E)
		if err != nil {
			return nil, err
		}
		eInt := new(big.Int).SetBytes(eb)
		if !eInt.IsInt64() {
			return nil, errors.New("bad rsa exponent")
		}
		return &rsa.PublicKey{N: new(big.Int).SetBytes(nb), E: int(eInt.Int64())}, nil
	default:
		return nil, errors.New("unsupported kty")
	}
}

func verifySignature(alg string, pub crypto.PublicKey, input, sig []byte) bool {
	switch alg {
	case "EdDSA":
		k, ok := pub.(ed25519.PublicKey)
		return ok && ed25519.Verify(k, input, sig)
	case "ES256":
		k, ok := pub.(*ecdsa.PublicKey)
		if !ok || k.Curve != elliptic.P256() || len(sig) != 64 {
			return false
		}
		h := sha256.Sum256(input)
		r := new(big.Int).SetBytes(sig[:32])
		s := new(big.Int).SetBytes(sig[32:])
		return ecdsa.Verify(k, h[:], r, s)
	case "ES384":
		k, ok := pub.(*ecdsa.PublicKey)
		if !ok || k.Curve != elliptic.P384() || len(sig) != 96 {
			return false
		}
		h := sha512.Sum384(input)
		r := new(big.Int).SetBytes(sig[:48])
		s := new(big.Int).SetBytes(sig[48:])
		return ecdsa.Verify(k, h[:], r, s)
	case "RS256":
		k, ok := pub.(*rsa.PublicKey)
		if !ok {
			return false
		}
		h := sha256.Sum256(input)
		return rsa.VerifyPKCS1v15(k, crypto.SHA256, h[:], sig) == nil
	case "ML-DSA-44", "ML-DSA-65", "ML-DSA-87":
		// JOSE signs with an empty context (RFC 9964), and the key's
		// parameter set must be the one the algorithm names.
		k, ok := pub.(*mldsa.PublicKey)
		params, _ := mldsaParams(alg)
		return ok && len(k.Bytes()) == params.PublicKeySize() && mldsa.Verify(k, input, sig, nil) == nil
	default:
		return false
	}
}

// MultiAuthenticator tries each Authenticator in order until one succeeds.
type MultiAuthenticator []Authenticator

// Authenticate implements Authenticator.
func (m MultiAuthenticator) Authenticate(r *http.Request) (*Login, error) {
	for _, a := range m {
		if a == nil {
			continue
		}
		if l, err := a.Authenticate(r); err == nil && l != nil {
			return l, nil
		}
	}
	return nil, ErrNoLogin
}

// Issuers returns an Authenticator for a hub that trusts several issuers
// (sparrow.hub.authorization). A JWT goes to the authenticator whose issuer is the
// token's unverified "iss" claim, and a token no authenticator's issuer
// matches is rejected; a token that is no JWT, or whose claims cannot be
// read, is tried with each in order, which only an introspecting one can
// accept. A person's principal carries the issuer ID of the authenticator
// that accepted them, so one issuer's people and groups never take the
// place of another's.
func Issuers(auths []*OIDCAuthenticator) Authenticator { return issuers(auths) }

type issuers []*OIDCAuthenticator

// Authenticate implements Authenticator.
func (m issuers) Authenticate(r *http.Request) (*Login, error) {
	tok, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
	if !ok || tok == "" {
		return nil, ErrNoLogin
	}
	if iss, ok := unverifiedIssuer(tok); ok {
		for _, a := range m {
			if a != nil && a.o.Issuer == iss {
				return a.Authenticate(r)
			}
		}
		return nil, ErrNoLogin
	}
	for _, a := range m {
		if a == nil {
			continue
		}
		if l, err := a.Authenticate(r); err == nil && l != nil {
			return l, nil
		}
	}
	return nil, ErrNoLogin
}

// unverifiedIssuer reads the "iss" claim of a JWT without checking it, only
// to choose whose keys to check it with.
func unverifiedIssuer(tok string) (string, bool) {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return "", false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return "", false
	}
	var claims struct {
		Iss string `json:"iss"`
	}
	if json.Unmarshal(payload, &claims) != nil || claims.Iss == "" {
		return "", false
	}
	return strings.TrimRight(claims.Iss, "/"), true
}
