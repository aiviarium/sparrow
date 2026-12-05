// Package releasesig signs and checks release signatures
// (sparrow.compat.signatures): SHA256SUMS.sig, one line holding
// "mldsa65-ed25519 " and the base64 of a composite signature (package
// hybridsig) over the exact bytes of a release's SHA256SUMS, with the context
// "aiviarium release SHA256SUMS".
//
// A verifier trusts only the keys built into it ([Keys]), never a key from
// the release or the server it came from. The list holds the current key and,
// while the key rotates, the next one, so a verifier built before a rotation
// keeps working after it.
package releasesig

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"github.com/aiviarium/sparrow/go/hybridsig"
)

const (
	// SumsFile is the file a release signature covers.
	SumsFile = "SHA256SUMS"
	// SigFile is the release signature's file name.
	SigFile = "SHA256SUMS.sig"
	// Context is the composite signature's context string.
	Context = "aiviarium release SHA256SUMS"
)

// ErrBadSignature is returned when a release has a signature that no trusted
// key verifies, or one that isn't of the release signature's form. The
// release's files must not be installed.
var ErrBadSignature = errors.New("releasesig: bad release signature")

//go:embed keys.txt
var keysText []byte

// Keys returns the release keys built into this module, parsed from
// keys.txt. It panics if that file is malformed, which its test rules out.
func Keys() []*hybridsig.PublicKey {
	keys, err := ParseKeys(keysText)
	if err != nil {
		panic(err)
	}
	return keys
}

// ParseKeys reads a key list: one key per line, "mldsa65-ed25519 " and the
// base64 of the raw composite public key. Blank lines and lines starting with
// "#" are skipped.
func ParseKeys(text []byte) ([]*hybridsig.PublicKey, error) {
	var keys []*hybridsig.PublicKey
	for i, line := range strings.Split(string(text), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, err := ParseKey(line)
		if err != nil {
			return nil, fmt.Errorf("releasesig: key list line %d: %w", i+1, err)
		}
		keys = append(keys, k)
	}
	return keys, nil
}

// ParseKey reads one key in the form [KeyText] writes.
func ParseKey(s string) (*hybridsig.PublicKey, error) {
	b, ok := strings.CutPrefix(strings.TrimSpace(s), hybridsig.Name+" ")
	if !ok {
		return nil, fmt.Errorf("a release key is %q and the base64 of its public key", hybridsig.Name+" ")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b))
	if err != nil {
		return nil, fmt.Errorf("a release key's public key is base64: %w", err)
	}
	return hybridsig.ParsePublicKey(raw)
}

// KeyText is the line of a key list that names k.
func KeyText(k *hybridsig.PublicKey) string {
	return hybridsig.Name + " " + base64.StdEncoding.EncodeToString(k.Bytes())
}

// Fingerprint names a release key: the lowercase hex SHA-256 of its raw
// public key.
func Fingerprint(k *hybridsig.PublicKey) string {
	sum := sha256.Sum256(k.Bytes())
	return hex.EncodeToString(sum[:])
}

// Sign returns the contents of SHA256SUMS.sig for sums, signed with k.
func Sign(k *hybridsig.PrivateKey, sums []byte) ([]byte, error) {
	sig, err := k.Sign(sums, Context)
	if err != nil {
		return nil, err
	}
	return []byte(hybridsig.Name + " " + base64.StdEncoding.EncodeToString(sig) + "\n"), nil
}

// Status is the outcome of a check that didn't fail.
type Status struct {
	// Signed reports that a trusted key verified the signature.
	Signed bool
	// Fingerprint is that key's fingerprint, when Signed.
	Fingerprint string
	// Warning says why the release goes on with its checksums alone, when
	// not Signed.
	Warning string
}

// Check checks sig, the contents of SHA256SUMS.sig or nil when the release
// has none, against sums and the trusted keys. A missing signature, or a
// verifier with no keys, gives a Status with a Warning: releases
// made before signing have none, and light hardening degrades rather than
// locking people out. A signature that no key verifies, or that is
// malformed, gives ErrBadSignature.
func Check(sums, sig []byte, keys []*hybridsig.PublicKey) (Status, error) {
	if sig == nil {
		return Status{Warning: "the release has no " + SigFile + "; only its checksums were checked"}, nil
	}
	if len(keys) == 0 {
		return Status{Warning: "this build trusts no release keys; only the release's checksums were checked"}, nil
	}
	raw, err := parseSignature(sig)
	if err != nil {
		return Status{}, fmt.Errorf("%w: %v", ErrBadSignature, err)
	}
	for _, k := range keys {
		if hybridsig.Verify(k, sums, raw, Context) {
			return Status{Signed: true, Fingerprint: Fingerprint(k)}, nil
		}
	}
	return Status{}, fmt.Errorf("%w: no trusted key signed it", ErrBadSignature)
}

func parseSignature(sig []byte) ([]byte, error) {
	line := bytes.TrimSuffix(sig, []byte("\n"))
	if bytes.ContainsAny(line, "\n\r") {
		return nil, errors.New("it is more than one line")
	}
	b, ok := bytes.CutPrefix(line, []byte(hybridsig.Name+" "))
	if !ok {
		return nil, fmt.Errorf("it doesn't start with %q", hybridsig.Name+" ")
	}
	raw, err := base64.StdEncoding.DecodeString(string(b))
	if err != nil {
		return nil, fmt.Errorf("its signature isn't base64: %v", err)
	}
	if len(raw) != hybridsig.SignatureSize {
		return nil, fmt.Errorf("its signature is %d bytes, not %d", len(raw), hybridsig.SignatureSize)
	}
	return raw, nil
}
