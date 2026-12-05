package web

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// An issuer with a self-signed certificate: its JWKS is fetched when its
// certificate is among RootCAs, and refused with the system's roots.
func TestOIDCRootCAs(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	var srv *httptest.Server
	srv = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{"issuer": srv.URL, "jwks_uri": srv.URL + "/jwks"})
		case "/jwks":
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{{
				"kty": "OKP", "crv": "Ed25519", "use": "sig", "kid": "k1", "x": base64.RawURLEncoding.EncodeToString(pub)}}})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	tok := makeJWT(t, "EdDSA", "k1", map[string]any{"iss": srv.URL, "sub": "ada", "aud": "magpie-client",
		"exp": time.Now().Add(time.Hour).Unix()}, func(in []byte) []byte { return ed25519.Sign(priv, in) })

	roots := x509.NewCertPool()
	roots.AddCert(srv.Certificate())
	a, err := NewOIDCAuthenticator(OIDCOptions{Issuer: srv.URL, IssuerID: "login.example.test", ClientID: "magpie-client", RootCAs: roots})
	if err != nil {
		t.Fatal(err)
	}
	l, err := authToken(a, tok)
	if err != nil {
		t.Fatalf("with the issuer's certificate: %v", err)
	}
	if l.Principal != "user:ada@login.example.test" {
		t.Fatalf("principal %q", l.Principal)
	}

	b, err := NewOIDCAuthenticator(OIDCOptions{Issuer: srv.URL, IssuerID: "login.example.test", ClientID: "magpie-client"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := authToken(b, tok); err == nil {
		t.Fatal("the system's roots accepted a self-signed issuer")
	}
}
