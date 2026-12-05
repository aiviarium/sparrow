package web

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// An issuer whose JWKS holds an ML-DSA-65 key (kty AKP, RFC 9964) beside an
// Ed25519 one: tokens signed with ML-DSA-65 verify; with algorithms held to
// ML-DSA-65 an EdDSA token of the same issuer is refused; and keys of a
// kty or algorithm the hub doesn't know are ignored.
func TestOIDCMLDSA(t *testing.T) {
	ml, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	ml44, _ := mldsa.GenerateKey(mldsa.MLDSA44())
	edPub, edPriv, _ := ed25519.GenerateKey(rand.Reader)
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/.well-known/openid-configuration":
			_ = json.NewEncoder(w).Encode(map[string]any{"issuer": srv.URL, "jwks_uri": srv.URL + "/jwks"})
		case "/jwks":
			b64u := base64.RawURLEncoding.EncodeToString
			_ = json.NewEncoder(w).Encode(map[string]any{"keys": []map[string]any{
				{"kty": "AKP", "alg": "ML-DSA-65", "use": "sig", "kid": "ml-1", "pub": b64u(ml.PublicKey().Bytes())},
				// The key of another parameter set under a kid the
				// tokens below claim as ML-DSA-65.
				{"kty": "AKP", "alg": "ML-DSA-44", "use": "sig", "kid": "ml-44", "pub": b64u(ml44.PublicKey().Bytes())},
				{"kty": "OKP", "crv": "Ed25519", "use": "sig", "kid": "ed-1", "x": b64u(edPub)},
				{"kty": "AKP", "alg": "SLH-DSA-SHA2-128s", "kid": "slh", "pub": "AAAA"},
				{"kty": "oct", "kid": "sym", "k": "AAAA"},
			}})
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	claims := map[string]any{"iss": srv.URL, "sub": "u1", "aud": "hub-client", "exp": time.Now().Add(time.Hour).Unix()}
	signML := func(k *mldsa.PrivateKey) func([]byte) []byte {
		return func(in []byte) []byte {
			s, err := k.Sign(nil, in, nil)
			if err != nil {
				t.Fatal(err)
			}
			return s
		}
	}
	mlTok := makeJWT(t, "ML-DSA-65", "ml-1", claims, signML(ml))
	edTok := makeJWT(t, "EdDSA", "ed-1", claims, func(in []byte) []byte { return ed25519.Sign(edPriv, in) })
	wrongSet := makeJWT(t, "ML-DSA-65", "ml-44", claims, signML(ml44))
	ctxTok := makeJWT(t, "ML-DSA-65", "ml-1", claims, func(in []byte) []byte {
		s, _ := ml.Sign(nil, in, &mldsa.Options{Context: "not JOSE"})
		return s
	})

	all, err := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: srv.URL, ClientID: "hub-client"})
	if err != nil {
		t.Fatal(err)
	}
	if l, err := authToken(all, mlTok); err != nil || l.Principal != "user:u1@login.example.com" {
		t.Fatalf("an ML-DSA-65 token: %+v %v", l, err)
	}
	if _, err := authToken(all, edTok); err != nil {
		t.Fatalf("an EdDSA token with the default algorithms: %v", err)
	}
	if _, err := authToken(all, wrongSet); err == nil {
		t.Fatal("accepted an ML-DSA-65 token checked against an ML-DSA-44 key")
	}
	if _, err := authToken(all, ctxTok); err == nil {
		t.Fatal("accepted an ML-DSA signature made with a context")
	}

	held, err := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: srv.URL, ClientID: "hub-client", AllowedAlgs: []string{"ML-DSA-65"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := authToken(held, mlTok); err != nil {
		t.Fatalf("an ML-DSA-65 token held to ML-DSA-65: %v", err)
	}
	if _, err := authToken(held, edTok); err == nil {
		t.Fatalf("an EdDSA token on an issuer held to ML-DSA-65: %v", err)
	}
	if _, err := NewOIDCAuthenticator(OIDCOptions{IssuerID: "login.example.com", Issuer: srv.URL, AllowedAlgs: []string{"ML-DSA-99"}}); err == nil {
		t.Fatal("took an unknown algorithm")
	}
}
