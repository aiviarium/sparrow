package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
)

// The key credential (hub.identity, sparrow_key_credential). The key is
// TEST-ONLY, its seed 32 x 0x20.

const (
	kcAudience = "https://hub.example.com:7443"
	kcSignedAt = 1795737600 // the time of the verification context above: 2026-11-27T00:00:00Z
)

type keyCredentialResult struct {
	vector      O
	fingerprint string
}

func keyCredentialVector() keyCredentialResult {
	k := mkKey("TEST-ONLY key credential key (seed 32 x 0x20)", 0x20)
	nonce := unhex("000102030405060708090a0b0c0d0e0f")
	sum := sha256.Sum256(k.pub)
	fp := hex.EncodeToString(sum[:])
	signed := func(aud string, at uint64, nonce []byte, pub []byte) []byte {
		m := []byte("sparrow-key-v1")
		m = append(m, 0)
		m = append(m, aud...)
		m = append(m, 0)
		m = binary.BigEndian.AppendUint64(m, at)
		m = append(m, nonce...)
		return append(m, pub...)
	}
	msg := signed(kcAudience, kcSignedAt, nonce, k.pub)
	sig := ed25519.Sign(k.priv, msg)
	cred := func(aud string, sig []byte) []byte {
		return enc([]any{[]byte(k.pub), uint64(kcSignedAt), aud, nonce, sig})
	}
	good := cred(kcAudience, sig)
	flipped := bytes.Clone(sig)
	flipped[0] ^= 1
	checks := []any{
		o("name", "valid", "credential", hx(good), "audience", kcAudience, "now", kcSignedAt, "accepted", true),
		o("name", "the edge of the window", "credential", hx(good), "audience", kcAudience, "now", kcSignedAt+120, "accepted", true),
		o("name", "signed too long ago", "credential", hx(good), "audience", kcAudience, "now", kcSignedAt+121, "accepted", false),
		o("name", "signed in the future", "credential", hx(good), "audience", kcAudience, "now", kcSignedAt-121, "accepted", false),
		o("name", "another hub's audience", "credential", hx(good), "audience", "https://other.example.com:7443", "now", kcSignedAt, "accepted", false),
		o("name", "bad signature", "credential", hx(cred(kcAudience, flipped)), "audience", kcAudience, "now", kcSignedAt, "accepted", false),
		o("name", "signed for another audience", "credential", hx(cred("https://other.example.com:7443", sig)), "audience", kcAudience, "now", kcSignedAt, "accepted", false),
	}
	v := o("name", "hub/key-credential",
		"description", "The credential of the key scheme, presented as [\"key\", credential] in Hello and AuthRefresh (hub.identity.key_credential): a CBOR array of the public key, the signing time in Unix seconds, the audience, a 16-byte nonce and the Ed25519 signature over signed_bytes. The principal is key:<fingerprint>, the fingerprint the lowercase hex SHA-256 of the raw public key. A hub accepts it when the signature verifies, the audience names it and the signing time is within 120 s of its clock (a repeated signature is also refused, which needs state and is not a vector). TEST ONLY: the seed.",
		"spec", "hub.authorization", "type", "key_credential",
		"seed", hx(k.seed), "public_key", hx(k.pub), "fingerprint", fp, "principal", "key:"+fp,
		"signed_at", kcSignedAt, "audience", kcAudience, "nonce", hx(nonce),
		"signed_bytes", hx(msg), "signature", hx(sig), "credential_cbor", hx(good),
		"checks", checks)
	return keyCredentialResult{v, fp}
}
