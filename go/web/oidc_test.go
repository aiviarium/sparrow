package web

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

func makeJWT(t *testing.T, alg, kid string, claims map[string]any, signFn func([]byte) []byte) string {
	t.Helper()
	hdr, _ := json.Marshal(map[string]any{"alg": alg, "typ": "JWT", "kid": kid})
	pay, _ := json.Marshal(claims)
	in := base64.RawURLEncoding.EncodeToString(hdr) + "." + base64.RawURLEncoding.EncodeToString(pay)
	sig := signFn([]byte(in))
	return in + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func TestOIDCAuthenticatorEdDSAECDSARSAZitadelAndIntrospection(t *testing.T) {
	edPub, edPriv, _ := ed25519.GenerateKey(rand.Reader)
	ecPriv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	rsaPriv, _ := rsa.GenerateKey(rand.Reader, 2048)

	var mu sync.Mutex
	jwksKeys := []map[string]any{
		{
			"kty": "OKP", "crv": "Ed25519", "use": "sig", "kid": "ed-1",
			"x": base64.RawURLEncoding.EncodeToString(edPub),
		},
		{
			"kty": "EC", "crv": "P-256", "use": "sig", "kid": "ec-1",
			"x": base64.RawURLEncoding.EncodeToString(ecPriv.X.FillBytes(make([]byte, 32))),
			"y": base64.RawURLEncoding.EncodeToString(ecPriv.Y.FillBytes(make([]byte, 32))),
		},
		{
			"kty": "RSA", "use": "sig", "kid": "rsa-1",
			"n": base64.RawURLEncoding.EncodeToString(rsaPriv.N.Bytes()),
			"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(rsaPriv.E)).Bytes()),
		},
	}

	var idp *httptest.Server
	idp = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"issuer":   idp.URL,
				"jwks_uri": idp.URL + "/jwks",
			})
		case "/jwks":
			mu.Lock()
			ks := append([]map[string]any(nil), jwksKeys...)
			mu.Unlock()
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": ks})
		case "/introspect":
			_ = r.ParseForm()
			if r.FormValue("token") == "opaque-good" {
				_ = json.NewEncoder(w).Encode(map[string]any{
					"active": true,
					"iss":    idp.URL,
					"aud":    "sparrow-app",
					"sub":    "carol",
					"exp":    time.Now().Add(time.Hour).Unix(),
					"groups": []string{"ops"},
				})
				return
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"active": false})
		default:
			http.NotFound(w, r)
		}
	}))
	defer idp.Close()

	auth, err := NewOIDCAuthenticator(OIDCOptions{
		IssuerID:         "login.example.com",
		Issuer:           idp.URL,
		ClientID:         "sparrow-app",
		IntrospectionURL: idp.URL + "/introspect",
	})
	if err != nil {
		t.Fatal(err)
	}

	baseClaims := func(sub string) map[string]any {
		return map[string]any{
			"iss":    idp.URL,
			"aud":    "sparrow-app",
			"sub":    sub,
			"exp":    time.Now().Add(time.Hour).Unix(),
			"groups": []string{"eng"},
			"urn:zitadel:iam:org:project:roles": map[string]any{
				"admin": map[string]any{"org1": "example.com"},
				"dev":   map[string]any{"org1": "example.com"},
			},
		}
	}

	callAuth := func(tok string) (*Login, error) {
		req := httptest.NewRequest(http.MethodPost, ConnectPath, nil)
		req.Header.Set("Authorization", "Bearer "+tok)
		return auth.Authenticate(req)
	}

	// 1. EdDSA (default preferred) + Zitadel role extraction
	edTok := makeJWT(t, "EdDSA", "ed-1", baseClaims("alice"), func(in []byte) []byte {
		return ed25519.Sign(edPriv, in)
	})
	login, err := callAuth(edTok)
	if err != nil {
		t.Fatalf("EdDSA failed: %v", err)
	}
	if login.Principal != "user:alice@login.example.com" {
		t.Fatalf("principal = %q", login.Principal)
	}
	if !slices.Equal(login.Groups, []string{"group:admin@login.example.com", "group:dev@login.example.com", "group:eng@login.example.com"}) {
		t.Fatalf("groups = %v", login.Groups)
	}

	// 2. ES256 (ECDSA P-256)
	ecTok := makeJWT(t, "ES256", "ec-1", baseClaims("bob"), func(in []byte) []byte {
		h := sha256.Sum256(in)
		r, s, _ := ecdsa.Sign(rand.Reader, ecPriv, h[:])
		out := make([]byte, 64)
		r.FillBytes(out[:32])
		s.FillBytes(out[32:])
		return out
	})
	if l, err := callAuth(ecTok); err != nil || l.Principal != "user:bob@login.example.com" {
		t.Fatalf("ES256 failed: %v %v", l, err)
	}

	// 3. RS256 compatibility for external IdPs
	rsaTok := makeJWT(t, "RS256", "rsa-1", baseClaims("dave"), func(in []byte) []byte {
		h := sha256.Sum256(in)
		sig, _ := rsa.SignPKCS1v15(rand.Reader, rsaPriv, crypto.SHA256, h[:])
		return sig
	})
	if l, err := callAuth(rsaTok); err != nil || l.Principal != "user:dave@login.example.com" {
		t.Fatalf("RS256 compat failed: %v %v", l, err)
	}

	// 4. Reject alg:none, HS256, expired, wrong audience
	noneTok := makeJWT(t, "none", "ed-1", baseClaims("evil"), func([]byte) []byte { return nil })
	if _, err := callAuth(noneTok); err == nil {
		t.Fatal("accepted alg:none")
	}
	hsTok := makeJWT(t, "HS256", "ed-1", baseClaims("evil"), func([]byte) []byte { return []byte("sig") })
	if _, err := callAuth(hsTok); err == nil {
		t.Fatal("accepted HS256")
	}
	expClaims := baseClaims("alice")
	expClaims["exp"] = time.Now().Add(-time.Hour).Unix()
	expTok := makeJWT(t, "EdDSA", "ed-1", expClaims, func(in []byte) []byte { return ed25519.Sign(edPriv, in) })
	if _, err := callAuth(expTok); err == nil {
		t.Fatal("accepted expired token")
	}
	badAud := baseClaims("alice")
	badAud["aud"] = "other-app"
	audTok := makeJWT(t, "EdDSA", "ed-1", badAud, func(in []byte) []byte { return ed25519.Sign(edPriv, in) })
	if _, err := callAuth(audTok); err == nil {
		t.Fatal("accepted wrong audience")
	}

	// 5. Opaque token via RFC 7662 introspection
	if l, err := callAuth("opaque-good"); err != nil || l.Principal != "user:carol@login.example.com" || !slices.Equal(l.Groups, []string{"group:ops@login.example.com"}) {
		t.Fatalf("opaque introspection failed: %+v %v", l, err)
	}
	if _, err := callAuth("opaque-bad"); err == nil {
		t.Fatal("accepted inactive opaque token")
	}
}

// zitadelIdP serves discovery and an Ed25519 JWKS, and signs tokens.
type zitadelIdP struct {
	srv  *httptest.Server
	priv ed25519.PrivateKey
}

func newZitadelIdP(t *testing.T) *zitadelIdP {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	z := &zitadelIdP{priv: priv}
	z.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{"issuer": z.srv.URL, "jwks_uri": z.srv.URL + "/jwks"})
		case "/jwks":
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{
				"kty": "OKP", "crv": "Ed25519", "use": "sig", "kid": "k1", "x": base64.RawURLEncoding.EncodeToString(pub)}}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(z.srv.Close)
	return z
}

func (z *zitadelIdP) sign(t *testing.T, claims map[string]any) string {
	base := map[string]any{"iss": z.srv.URL, "sub": "u1", "exp": time.Now().Add(time.Hour).Unix()}
	for k, v := range claims {
		base[k] = v
	}
	return makeJWT(t, "EdDSA", "k1", base, func(in []byte) []byte { return ed25519.Sign(z.priv, in) })
}

func authToken(a *OIDCAuthenticator, tok string) (*Login, error) {
	req := httptest.NewRequest(http.MethodPost, ConnectPath, nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	return a.Authenticate(req)
}

// What real Zitadel v4 sends (spike 6 of the Rookery plan): the claim
// without a project ID holds the roles in the project of the client the
// token was issued to, also when that client asked for another project
// as audience. With a project audience only that project's claim counts.
func TestOIDCZitadelRolesOfTheAudienceProject(t *testing.T) {
	z := newZitadelIdP(t)
	roles := func(names ...string) map[string]any {
		m := map[string]any{}
		for _, n := range names {
			m[n] = map[string]any{"org1": "example.com"}
		}
		return m
	}
	// bob signed in through an application of project "other" and asked
	// for project "hub" as audience: ops is his role in "other" only.
	cross := z.sign(t, map[string]any{
		"aud":                               []any{"other-client", "other", "hub"},
		"urn:zitadel:iam:org:project:roles": roles("ops"),
		"urn:zitadel:iam:org:project:other:roles": roles("ops"),
	})
	own := z.sign(t, map[string]any{
		"aud":                                   []any{"hub-client", "hub"},
		"urn:zitadel:iam:org:project:roles":     roles("member"),
		"urn:zitadel:iam:org:project:hub:roles": roles("member"),
	})
	a, err := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: z.srv.URL, ClientID: "hub-client", Audience: "hub"})
	if err != nil {
		t.Fatal(err)
	}
	if l, err := authToken(a, cross); err != nil || len(l.Groups) != 0 {
		t.Fatalf("cross-project token: %+v %v, want accepted with no groups", l, err)
	}
	if l, err := authToken(a, own); err != nil || !slices.Equal(l.Groups, []string{"group:member@login.example.com"}) {
		t.Fatalf("own token: %+v %v", l, err)
	}
	// An explicit project ID wins over the audience.
	b, _ := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: z.srv.URL, Audience: "hub", ZitadelProjectID: "other"})
	if l, err := authToken(b, cross); err != nil || !slices.Equal(l.Groups, []string{"group:ops@login.example.com"}) {
		t.Fatalf("ZitadelProjectID: %+v %v", l, err)
	}
	// With the client as audience the claim without a project ID is the
	// client's own project, and it is read.
	c, _ := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: z.srv.URL, ClientID: "hub-client"})
	if l, err := authToken(c, own); err != nil || !slices.Equal(l.Groups, []string{"group:member@login.example.com"}) {
		t.Fatalf("client audience: %+v %v", l, err)
	}
	if _, err := authToken(c, cross); err == nil {
		t.Fatal("client audience accepted another client's token")
	}
}

func TestOIDCRefusesIDTokens(t *testing.T) {
	z := newZitadelIdP(t)
	a, _ := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: z.srv.URL, ClientID: "app"})
	if _, err := authToken(a, z.sign(t, map[string]any{"aud": "app", "jti": "x"})); err != nil {
		t.Fatalf("access token refused: %v", err)
	}
	for _, c := range []string{"nonce", "at_hash", "c_hash"} {
		if _, err := authToken(a, z.sign(t, map[string]any{"aud": "app", "azp": "app", c: "v"})); err == nil {
			t.Fatalf("accepted an ID token (claim %s)", c)
		}
	}
}

func TestOIDCLoginSessionSurvivesRefresh(t *testing.T) {
	z := newZitadelIdP(t)
	a, _ := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: z.srv.URL, ClientID: "app"})
	session := func(claims map[string]any) string {
		claims["aud"] = "app"
		l, err := authToken(a, z.sign(t, claims))
		if err != nil {
			t.Fatal(err)
		}
		return l.Session
	}
	// Zitadel: the token ID changes with the refresh, its session part does not.
	s1 := session(map[string]any{"jti": "V2_401682067567480835-at_401682067567546371"})
	s2 := session(map[string]any{"jti": "V2_401682067567480835-at_401682076862058499"})
	if s1 != "V2_401682067567480835" || s1 != s2 {
		t.Fatalf("sessions %q and %q", s1, s2)
	}
	if s := session(map[string]any{"sid": "s-1", "jti": "V2_9-at_1"}); s != "s-1" {
		t.Fatalf("sid not preferred: %q", s)
	}
	for _, jti := range []string{"plain", "V2_-at_1", "V2_x"} {
		if s := session(map[string]any{"jti": jti}); s != jti {
			t.Fatalf("jti %q gave session %q", jti, s)
		}
	}
	if s := session(map[string]any{}); !strings.HasPrefix(s, "oidc-") {
		t.Fatalf("no jti: %q", s)
	}
}

func TestOIDCNeedsIssuerID(t *testing.T) {
	for _, id := range []string{"", "Login Example", "a/b"} {
		if _, err := NewOIDCAuthenticator(OIDCOptions{Issuer: "https://login.example.com", IssuerID: id}); err == nil {
			t.Errorf("issuer ID %q accepted", id)
		}
	}
}

func TestOIDCEncodesSubjectsAndGroups(t *testing.T) {
	z := newZitadelIdP(t)
	a, _ := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: z.srv.URL, ClientID: "app"})
	l, err := authToken(a, z.sign(t, map[string]any{"aud": "app", "sub": "auth0|5f3c", "groups": []string{"ops team"}}))
	if err != nil {
		t.Fatal(err)
	}
	if l.Principal != "user:auth0%7C5f3c@login.example.com" || !slices.Equal(l.Groups, []string{"group:ops%20team@login.example.com"}) {
		t.Fatalf("%+v", l)
	}
}

// TestIssuersRoutesByIssuer: two issuers whose people and groups share
// names stay apart, and a token of an issuer that is not trusted fails.
func TestIssuersRoutesByIssuer(t *testing.T) {
	za, zb, zc := newZitadelIdP(t), newZitadelIdP(t), newZitadelIdP(t)
	a, _ := NewOIDCAuthenticator(OIDCOptions{IssuerID: "a.example.com", Issuer: za.srv.URL, ClientID: "app"})
	b, _ := NewOIDCAuthenticator(OIDCOptions{IssuerID: "b.example.com", Issuer: zb.srv.URL, ClientID: "app"})
	auth := Issuers([]*OIDCAuthenticator{a, b})
	login := func(z *zitadelIdP, claims map[string]any) (*Login, error) {
		claims["aud"] = "app"
		req := httptest.NewRequest(http.MethodPost, ConnectPath, nil)
		req.Header.Set("Authorization", "Bearer "+z.sign(t, claims))
		return auth.Authenticate(req)
	}
	claims := func() map[string]any { return map[string]any{"sub": "u1", "groups": []string{"ops"}} }
	la, err := login(za, claims())
	if err != nil || la.Principal != "user:u1@a.example.com" || !slices.Equal(la.Groups, []string{"group:ops@a.example.com"}) {
		t.Fatalf("a: %+v %v", la, err)
	}
	lb, err := login(zb, claims())
	if err != nil || lb.Principal != "user:u1@b.example.com" || !slices.Equal(lb.Groups, []string{"group:ops@b.example.com"}) {
		t.Fatalf("b: %+v %v", lb, err)
	}
	if _, err := login(zc, claims()); err == nil {
		t.Fatal("accepted a token of an issuer that is not trusted")
	}
	// A token a's keys signed, naming b as issuer, is b's to check, and fails there.
	forged := claims()
	forged["iss"] = zb.srv.URL
	if _, err := login(za, forged); err == nil {
		t.Fatal("accepted a token signed by one issuer that names another")
	}
	req := httptest.NewRequest(http.MethodPost, ConnectPath, nil)
	if _, err := auth.Authenticate(req); err == nil {
		t.Fatal("accepted a request without a token")
	}
}
