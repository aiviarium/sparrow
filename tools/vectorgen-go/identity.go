package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
)

// The key credential (hub.identity, sparrow_key_credential). The key is
// TEST-ONLY, its seed 32 x 0x20.

const (
	kcAudience = "https://hub.example.com:7443"
	kcSignedAt = 1795737600 // the time of the verification context above: 2026-11-27T00:00:00Z
)

// testKey is a TEST-ONLY Ed25519 key whose seed is a trivial byte pattern.
type testKey struct {
	label string
	seed  []byte
	priv  ed25519.PrivateKey
	pub   ed25519.PublicKey
}

func mkKey(label string, b byte) *testKey {
	seed := bytes.Repeat([]byte{b}, 32)
	priv := ed25519.NewKeyFromSeed(seed)
	return &testKey{label, seed, priv, priv.Public().(ed25519.PublicKey)}
}

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

type keyCredentialResult struct {
	vector      O
	fingerprint string
	credential  []byte // the valid credential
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
	return keyCredentialResult{v, fp, good}
}

// The key credential of an mldsa65-ed25519 key (hub.identity.key_signature_v2,
// sparrow_key_credential_v2), signed with the composite of
// security.composite: MLDSA65-Ed25519-SHA512 of RFC 10073, built here from the
// standard library alone so the vector doesn't rest on package hybridsig. The
// key is TEST-ONLY, its seed 64 x 0x21; the ML-DSA half is deterministic.

const (
	compositePrefix = "CompositeAlgorithmSignatures2025"
	compositeLabel  = "COMPSIG-MLDSA65-Ed25519-SHA512"
	kcV2Context     = "sparrow-key-v2"
)

// compositeRepresentative is M' of RFC 10073 for a message and a context.
func compositeRepresentative(msg []byte, ctx string) []byte {
	ph := sha512.Sum512(msg)
	m := []byte(compositePrefix + compositeLabel)
	m = append(m, byte(len(ctx)))
	m = append(m, ctx...)
	return append(m, ph[:]...)
}

func keyCredentialV2Vector(v1 []byte) O {
	seed := bytes.Repeat([]byte{0x21}, 64)
	ml, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed[:32])
	if err != nil {
		panic(err)
	}
	ed := ed25519.NewKeyFromSeed(seed[32:])
	pub := append(ml.PublicKey().Bytes(), ed.Public().(ed25519.PublicKey)...)
	sum := sha256.Sum256(pub)
	fp := hex.EncodeToString(sum[:])
	nonce := unhex("101112131415161718191a1b1c1d1e1f")
	signed := func(aud string, at uint64) []byte {
		m := []byte(aud)
		m = append(m, 0)
		m = binary.BigEndian.AppendUint64(m, at)
		m = append(m, nonce...)
		return append(m, pub...)
	}
	sign := func(msg []byte) []byte {
		rep := compositeRepresentative(msg, kcV2Context)
		ms, err := ml.SignDeterministic(rep, &mldsa.Options{Context: compositeLabel})
		if err != nil {
			panic(err)
		}
		return append(ms, ed25519.Sign(ed, rep)...)
	}
	msg := signed(kcAudience, kcSignedAt)
	sig := sign(msg)
	cred := func(typ, aud string, sig []byte) []byte {
		return enc([]any{typ, []byte(pub), uint64(kcSignedAt), aud, nonce, sig})
	}
	good := cred("mldsa65-ed25519", kcAudience, sig)
	flip := func(i int) []byte {
		s := bytes.Clone(sig)
		s[i] ^= 1
		return s
	}
	swapped := append(bytes.Clone(sig[3309:]), sig[:3309]...)
	check := func(name string, c []byte, now uint64, accepted bool, extra ...any) O {
		kv := append([]any{"name", name, "credential", hx(c), "audience", kcAudience, "now", now}, extra...)
		return o(append(kv, "accepted", accepted)...)
	}
	checks := []any{
		check("valid", good, kcSignedAt, true),
		check("the edge of the window", good, kcSignedAt+120, true),
		check("signed too long ago", good, kcSignedAt+121, false),
		check("the ML-DSA-65 half tampered", cred("mldsa65-ed25519", kcAudience, flip(100)), kcSignedAt, false),
		check("the Ed25519 half tampered", cred("mldsa65-ed25519", kcAudience, flip(3309+10)), kcSignedAt, false),
		check("the halves swapped", cred("mldsa65-ed25519", kcAudience, swapped), kcSignedAt, false),
		check("signed for another audience", cred("mldsa65-ed25519", "https://other.example.com:7443", sig), kcSignedAt, false),
		check("an unknown key type", cred("mldsa87-ed25519", kcAudience, sig), kcSignedAt, false),
		check("valid on a hub that refuses classical keys", good, kcSignedAt, true, "classical_keys", "refuse"),
		check("an Ed25519 credential on a hub that refuses classical keys", v1, kcSignedAt, false, "classical_keys", "refuse"),
		check("an Ed25519 credential on a hub that accepts classical keys", v1, kcSignedAt, true, "classical_keys", "accept"),
	}
	return o("name", "hub/key-credential-v2",
		"description", "The credential of the key scheme for an mldsa65-ed25519 key (hub.identity.key_signature_v2, format sparrow_key_credential_v2): a CBOR array of the key type, the 1984-byte public key (ML-DSA-65, then Ed25519), the signing time, the audience, a 16-byte nonce and a 3373-byte composite signature (security.composite: MLDSA65-Ed25519-SHA512 of RFC 10073) over signed_bytes with the context sparrow-key-v2. Both halves sign message_representative, M' = prefix, label, len(context), context, SHA-512(signed_bytes); the ML-DSA-65 half with the label as its own context, and deterministically here. The principal is key:<lowercase hex SHA-256 of the raw public key>. A hub accepts it as the Ed25519 credential, and refuses an unknown key type; with classical_keys refuse (default accept) it refuses Ed25519 credentials. TEST ONLY: the seed is the ML-DSA seed, then the Ed25519 seed.",
		"spec", "hub.identity", "type", "key_credential_v2",
		"seed", hx(seed), "key_type", "mldsa65-ed25519", "public_key", hx(pub), "fingerprint", fp, "principal", "key:"+fp,
		"signed_at", kcSignedAt, "audience", kcAudience, "nonce", hx(nonce), "context", kcV2Context,
		"signed_bytes", hx(msg), "message_representative", hx(compositeRepresentative(msg, kcV2Context)),
		"signature", hx(sig), "credential_cbor", hx(good),
		"checks", checks)
}
