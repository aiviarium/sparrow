// Package hybridsig implements the composite signature MLDSA65-Ed25519-SHA512
// of RFC 10073 (Composite ML-DSA): an ML-DSA-65 and an Ed25519 signature over
// one message representative, valid only when both verify. It is Sparrow's
// one post-quantum signature (sparrow.security.composite), used for program
// keys, plugin signatures and release signatures.
//
// For a message M and an application context ctx of at most 255 bytes, both
// halves sign
//
//	M' = Prefix ‖ Label ‖ len(ctx) ‖ ctx ‖ SHA-512(M)
//
// where Prefix is "CompositeAlgorithmSignatures2025", Label is
// "COMPSIG-MLDSA65-Ed25519-SHA512" and len(ctx) one byte; ML-DSA-65 signs with
// Label as its own context. The encodings are the RFC's raw ones: a public key
// is the ML-DSA-65 key followed by the Ed25519 key (1984 bytes), a signature
// the ML-DSA-65 signature followed by the Ed25519 one (3373 bytes), and a
// private key the 32-byte ML-DSA seed followed by the 32-byte Ed25519 seed.
package hybridsig

import (
	"crypto/ed25519"
	"crypto/mldsa"
	"crypto/sha512"
	"crypto/subtle"
	"errors"
	"fmt"
)

// Name is the key type's name in Sparrow's key files, credentials and key
// texts.
const Name = "mldsa65-ed25519"

const (
	// PublicKeySize is the size of an encoded public key.
	PublicKeySize = mldsa.MLDSA65PublicKeySize + ed25519.PublicKeySize
	// SignatureSize is the size of a signature.
	SignatureSize = mldsa.MLDSA65SignatureSize + ed25519.SignatureSize
	// SeedSize is the size of a private key: the ML-DSA seed, then the
	// Ed25519 seed.
	SeedSize = mldsa.PrivateKeySize + ed25519.SeedSize
)

const (
	prefix = "CompositeAlgorithmSignatures2025"
	label  = "COMPSIG-MLDSA65-Ed25519-SHA512"
)

// ErrUnavailable is returned when this build's cryptographic module has no
// ML-DSA, as with the FIPS 140-3 Go Cryptographic Module v1.0.0.
var ErrUnavailable = errors.New("hybridsig: ML-DSA unavailable in this build")

// PrivateKey is a composite private key.
type PrivateKey struct {
	mldsa *mldsa.PrivateKey
	ed    ed25519.PrivateKey
	pub   *PublicKey
}

// PublicKey is a composite public key.
type PublicKey struct {
	mldsa *mldsa.PublicKey
	ed    ed25519.PublicKey
	enc   []byte
}

// GenerateKey makes a new random key.
func GenerateKey() (*PrivateKey, error) {
	m, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		return nil, unavailable(err)
	}
	_, ed, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, err
	}
	return newKey(m, ed), nil
}

// NewPrivateKey decodes a private key from its SeedSize-byte seed: the ML-DSA
// seed, then the Ed25519 seed.
func NewPrivateKey(seed []byte) (*PrivateKey, error) {
	if len(seed) != SeedSize {
		return nil, fmt.Errorf("hybridsig: a seed is %d bytes, not %d", SeedSize, len(seed))
	}
	m, err := mldsa.NewPrivateKey(mldsa.MLDSA65(), seed[:mldsa.PrivateKeySize])
	if err != nil {
		return nil, unavailable(err)
	}
	return newKey(m, ed25519.NewKeyFromSeed(seed[mldsa.PrivateKeySize:])), nil
}

func newKey(m *mldsa.PrivateKey, ed ed25519.PrivateKey) *PrivateKey {
	mp := m.PublicKey()
	ep := ed.Public().(ed25519.PublicKey)
	enc := make([]byte, 0, PublicKeySize)
	enc = append(append(enc, mp.Bytes()...), ep...)
	return &PrivateKey{mldsa: m, ed: ed, pub: &PublicKey{mldsa: mp, ed: ep, enc: enc}}
}

func unavailable(err error) error {
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}

// Seed returns the key's SeedSize-byte seed.
func (k *PrivateKey) Seed() []byte {
	out := make([]byte, 0, SeedSize)
	return append(append(out, k.mldsa.Bytes()...), k.ed.Seed()...)
}

// PublicKey returns the key's public half.
func (k *PrivateKey) PublicKey() *PublicKey { return k.pub }

// Sign signs msg in the application context ctx (at most 255 bytes) with
// hedged ML-DSA, so two signatures of one message differ.
func (k *PrivateKey) Sign(msg []byte, ctx string) ([]byte, error) {
	return k.sign(msg, ctx, false)
}

// SignDeterministic signs as Sign does with deterministic ML-DSA, so the same
// key, message and context always give the same signature. It is meant for
// test vectors.
func (k *PrivateKey) SignDeterministic(msg []byte, ctx string) ([]byte, error) {
	return k.sign(msg, ctx, true)
}

func (k *PrivateKey) sign(msg []byte, ctx string, deterministic bool) ([]byte, error) {
	rep, err := representative(msg, ctx)
	if err != nil {
		return nil, err
	}
	opts := &mldsa.Options{Context: label}
	var ms []byte
	if deterministic {
		ms, err = k.mldsa.SignDeterministic(rep, opts)
	} else {
		ms, err = k.mldsa.Sign(nil, rep, opts)
	}
	if err != nil {
		return nil, unavailable(err)
	}
	out := make([]byte, 0, SignatureSize)
	return append(append(out, ms...), ed25519.Sign(k.ed, rep)...), nil
}

// ParsePublicKey decodes a PublicKeySize-byte public key.
func ParsePublicKey(b []byte) (*PublicKey, error) {
	if len(b) != PublicKeySize {
		return nil, fmt.Errorf("hybridsig: a public key is %d bytes, not %d", PublicKeySize, len(b))
	}
	m, err := mldsa.NewPublicKey(mldsa.MLDSA65(), b[:mldsa.MLDSA65PublicKeySize])
	if err != nil {
		return nil, fmt.Errorf("hybridsig: the ML-DSA-65 public key: %w", err)
	}
	enc := append([]byte(nil), b...)
	return &PublicKey{mldsa: m, ed: ed25519.PublicKey(enc[mldsa.MLDSA65PublicKeySize:]), enc: enc}, nil
}

// Bytes returns the public key's encoding.
func (p *PublicKey) Bytes() []byte { return append([]byte(nil), p.enc...) }

// Equal reports whether p and q are the same key.
func (p *PublicKey) Equal(q *PublicKey) bool {
	return q != nil && subtle.ConstantTimeCompare(p.enc, q.enc) == 1
}

// Verify reports whether sig is a valid signature of msg by p in the
// application context ctx. Both halves must verify.
func Verify(p *PublicKey, msg, sig []byte, ctx string) bool {
	if p == nil || len(sig) != SignatureSize {
		return false
	}
	rep, err := representative(msg, ctx)
	if err != nil {
		return false
	}
	// Both halves are checked, whatever the first gives, so the time
	// taken says nothing about which one failed.
	okM := mldsa.Verify(p.mldsa, rep, sig[:mldsa.MLDSA65SignatureSize], &mldsa.Options{Context: label}) == nil
	okE := ed25519.Verify(p.ed, rep, sig[mldsa.MLDSA65SignatureSize:])
	return okM && okE
}

// representative returns M' for msg and ctx.
func representative(msg []byte, ctx string) ([]byte, error) {
	if len(ctx) > 255 {
		return nil, errors.New("hybridsig: a context is at most 255 bytes")
	}
	ph := sha512.Sum512(msg)
	rep := make([]byte, 0, len(prefix)+len(label)+1+len(ctx)+len(ph))
	rep = append(rep, prefix...)
	rep = append(rep, label...)
	rep = append(rep, byte(len(ctx)))
	rep = append(rep, ctx...)
	return append(rep, ph[:]...), nil
}
