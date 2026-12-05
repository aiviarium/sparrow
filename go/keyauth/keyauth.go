// Package keyauth signs a program in to a hub with a key: the "key" auth
// scheme (sparrow.hub.identity). The program presents its public key and a
// signature over the time and the hub's identity (its audience), and the
// hub names it key:<fingerprint>. Keys are made on first start and kept in
// a private file, so a program's identity survives restarts and never
// travels.
//
// A key is of one of two types. An Ed25519 key presents the credential
// [public key: bytes, signed at: int (Unix seconds), audience: text, nonce:
// bytes (16), signature: bytes], whose signature covers "sparrow-key-v1"
// 0x00 audience 0x00 signed-at (8 bytes, big endian) nonce public key. An
// mldsa65-ed25519 key, the composite of package hybridsig, presents
// [key type: text, public key, signed at, audience, nonce, signature],
// whose composite signature covers audience 0x00 signed-at nonce public key
// in the context "sparrow-key-v2". A hub accepts either within Window of
// its own clock and refuses a signature it has already seen in that time.
package keyauth

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hybridsig"
	"github.com/aiviarium/sparrow/go/wire"
)

// Scheme is the auth scheme's name in Hello and AuthRefresh.
const Scheme = "key"

// Window is how far a credential's time may be from the hub's.
const Window = 2 * time.Minute

const (
	domainV1  = "sparrow-key-v1"
	contextV2 = "sparrow-key-v2"
)

// KeyType names the type of a key.
type KeyType string

// The key types.
const (
	// Ed25519 is the classical key type.
	Ed25519 KeyType = "ed25519"
	// MLDSA65Ed25519 is the post-quantum composite of package hybridsig
	// (sparrow.security.composite).
	MLDSA65Ed25519 KeyType = hybridsig.Name
)

// ParseKeyType returns the key type of a name.
func ParseKeyType(s string) (KeyType, error) {
	switch KeyType(s) {
	case Ed25519, MLDSA65Ed25519:
		return KeyType(s), nil
	}
	return "", fmt.Errorf("keyauth: unknown key type %q (want %s or %s)", s, Ed25519, MLDSA65Ed25519)
}

// Key is a program's signing key.
type Key struct {
	ed ed25519.PrivateKey    // an Ed25519 key
	hy *hybridsig.PrivateKey // an mldsa65-ed25519 key
}

// Generate makes a new key of the default type, mldsa65-ed25519. Hubs of
// Sparrow v0.2.0 and later accept it; a key for an older hub is made with
// GenerateType(Ed25519).
func Generate() (*Key, error) { return GenerateType(MLDSA65Ed25519) }

// GenerateType makes a new key of type t.
func GenerateType(t KeyType) (*Key, error) {
	switch t {
	case Ed25519:
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, err
		}
		return &Key{ed: priv}, nil
	case MLDSA65Ed25519:
		hy, err := hybridsig.GenerateKey()
		if err != nil {
			return nil, err
		}
		return &Key{hy: hy}, nil
	}
	_, err := ParseKeyType(string(t))
	return nil, err
}

// FromSeed returns the key of a seed: 32 bytes for an Ed25519 key, 64 for
// an mldsa65-ed25519 key (the ML-DSA seed, then the Ed25519 seed).
func FromSeed(seed []byte) (*Key, error) {
	switch len(seed) {
	case ed25519.SeedSize:
		return &Key{ed: ed25519.NewKeyFromSeed(seed)}, nil
	case hybridsig.SeedSize:
		hy, err := hybridsig.NewPrivateKey(seed)
		if err != nil {
			return nil, err
		}
		return &Key{hy: hy}, nil
	}
	return nil, fmt.Errorf("keyauth: a seed is %d bytes (Ed25519) or %d (%s), not %d", ed25519.SeedSize, hybridsig.SeedSize, MLDSA65Ed25519, len(seed))
}

// Load reads a key file: one line, the Ed25519 seed in hex, or
// "mldsa65-ed25519 " and the composite seed in hex.
func Load(path string) (*Key, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	line := strings.TrimSpace(string(b))
	want := 2 * ed25519.SeedSize
	if rest, ok := strings.CutPrefix(line, string(MLDSA65Ed25519)+" "); ok {
		line, want = strings.TrimSpace(rest), 2*hybridsig.SeedSize
	}
	seed, err := hex.DecodeString(line)
	if err != nil || len(line) != want {
		return nil, fmt.Errorf("keyauth: %s holds no key: want one line of %d hex digits (an Ed25519 seed), or %q and %d hex digits", path, 2*ed25519.SeedSize, string(MLDSA65Ed25519)+" ", 2*hybridsig.SeedSize)
	}
	return FromSeed(seed)
}

// Text returns the key file's line, without the newline.
func (k *Key) Text() string {
	if k.hy != nil {
		return string(MLDSA65Ed25519) + " " + hex.EncodeToString(k.hy.Seed())
	}
	return hex.EncodeToString(k.ed.Seed())
}

// Save writes the key to a file of the user's own (mode 0600).
func (k *Key) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(k.Text()+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadOrCreate reads the key at path, or makes one of the default type and
// saves it there. A file that exists but can't be read is an error, never
// replaced.
func LoadOrCreate(path string) (*Key, error) {
	k, err := Load(path)
	if err == nil {
		return k, nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if k, err = Generate(); err != nil {
		return nil, err
	}
	return k, k.Save(path)
}

// Type returns the key's type.
func (k *Key) Type() KeyType {
	if k.hy != nil {
		return MLDSA65Ed25519
	}
	return Ed25519
}

// PublicBytes returns the raw public key of the key's type: 32 bytes for
// Ed25519, 1984 for mldsa65-ed25519.
func (k *Key) PublicBytes() []byte {
	if k.hy != nil {
		return k.hy.PublicKey().Bytes()
	}
	return append([]byte(nil), k.ed.Public().(ed25519.PublicKey)...)
}

// Seed returns the key's seed, as FromSeed takes it.
func (k *Key) Seed() []byte {
	if k.hy != nil {
		return k.hy.Seed()
	}
	return k.ed.Seed()
}

// Fingerprint returns the public key's fingerprint.
func (k *Key) Fingerprint() string { return Fingerprint(k.PublicBytes()) }

// Principal returns key:<fingerprint>.
func (k *Key) Principal() string { return Principal(k.Fingerprint()) }

// Fingerprint is the SHA-256 of a raw public key, in lowercase hex. Keys of
// two types never share one, since their raw keys differ in length.
func Fingerprint(pub []byte) string {
	sum := sha256.Sum256(pub)
	return hex.EncodeToString(sum[:])
}

// Principal returns the principal of a fingerprint.
func Principal(fingerprint string) string { return "key:" + fingerprint }

// FingerprintOf returns the fingerprint of a key principal, or "".
func FingerprintOf(principal string) string {
	fp, ok := strings.CutPrefix(principal, "key:")
	if !ok {
		return ""
	}
	return fp
}

// Audience is the audience a client uses for a hub endpoint: its origin
// (scheme, host and port), such as "https://hub.example.com:7443". A
// ws:// or wss:// URL counts as http:// or https://.
func Audience(endpoint string) string {
	u, err := url.Parse(endpoint)
	if err != nil || u.Host == "" {
		return endpoint
	}
	scheme := u.Scheme
	switch scheme {
	case "ws":
		scheme = "http"
	case "wss":
		scheme = "https"
	}
	return scheme + "://" + strings.ToLower(u.Host)
}

// NonceSize is the length of a credential's nonce.
const NonceSize = 16

// message returns the bytes a credential signs: for Ed25519 with the
// domain string in front, for a composite key without, since the domain
// is the composite's context.
func message(t KeyType, aud string, at int64, nonce, pub []byte) []byte {
	m := make([]byte, 0, len(domainV1)+len(aud)+2+8+len(nonce)+len(pub))
	if t == Ed25519 {
		m = append(m, domainV1...)
		m = append(m, 0)
	}
	m = append(m, aud...)
	m = append(m, 0)
	m = binary.BigEndian.AppendUint64(m, uint64(at))
	m = append(m, nonce...)
	return append(m, pub...)
}

// Auth returns the credential for a hub with this audience, signed now.
func (k *Key) Auth(audience string, now time.Time) *wire.Auth {
	nonce := make([]byte, NonceSize)
	_, _ = rand.Read(nonce)
	return k.auth(audience, now.Unix(), nonce, false)
}

// AuthDeterministic returns the credential Auth would, with a given nonce
// and, for a composite key, deterministic ML-DSA. It is meant for test
// vectors.
func (k *Key) AuthDeterministic(audience string, at time.Time, nonce []byte) *wire.Auth {
	return k.auth(audience, at.Unix(), nonce, true)
}

func (k *Key) auth(audience string, at int64, nonce []byte, deterministic bool) *wire.Auth {
	pub := k.PublicBytes()
	msg := message(k.Type(), audience, at, nonce, pub)
	var b []byte
	if k.hy != nil {
		sign := k.hy.Sign
		if deterministic {
			sign = k.hy.SignDeterministic
		}
		// It fails only in a build without ML-DSA, where the key could not
		// have been made.
		sig, _ := sign(msg, contextV2)
		b = cbor.AppendArrayHead(nil, 6)
		b = cbor.AppendText(b, string(MLDSA65Ed25519))
		b = cbor.AppendBytes(b, pub)
		b = cbor.AppendInt(b, at)
		b = cbor.AppendText(b, audience)
		b = cbor.AppendBytes(b, nonce)
		b = cbor.AppendBytes(b, sig)
	} else {
		b = cbor.AppendArrayHead(nil, 5)
		b = cbor.AppendBytes(b, pub)
		b = cbor.AppendInt(b, at)
		b = cbor.AppendText(b, audience)
		b = cbor.AppendBytes(b, nonce)
		b = cbor.AppendBytes(b, ed25519.Sign(k.ed, msg))
	}
	return &wire.Auth{Scheme: Scheme, Credentials: b}
}

// Claims are what a verified credential says.
type Claims struct {
	Type        KeyType
	Public      []byte
	Fingerprint string
	At          time.Time
	Audience    string
	signature   [sha256.Size]byte
}

// ErrUnknownKeyType is returned by Verify for a credential of a key type
// this package doesn't know.
var ErrUnknownKeyType = errors.New("keyauth: unknown key type")

// Verify checks a credential's signature and time. audiences lists the
// identities this hub answers to; an empty list accepts any (a signature
// could then be replayed to another hub within Window).
func Verify(a *wire.Auth, audiences []string, now time.Time) (*Claims, error) {
	if a == nil || a.Scheme != Scheme {
		return nil, errors.New("keyauth: not a key credential")
	}
	d := cbor.NewDecoder(a.Credentials)
	n, err := d.ArrayHead()
	if err != nil || (n != 5 && n != 6) {
		return nil, errors.New("keyauth: a key credential is [public key, signed at, audience, nonce, signature], or [key type, public key, signed at, audience, nonce, signature]")
	}
	t := Ed25519
	if n == 6 {
		name, err := d.Text()
		if err != nil {
			return nil, errors.New("keyauth: the key type is text")
		}
		if KeyType(name) != MLDSA65Ed25519 {
			return nil, fmt.Errorf("%w %q", ErrUnknownKeyType, name)
		}
		t = MLDSA65Ed25519
	}
	pub, err := d.Bytes()
	wantPub := ed25519.PublicKeySize
	if t == MLDSA65Ed25519 {
		wantPub = hybridsig.PublicKeySize
	}
	if err != nil || len(pub) != wantPub {
		return nil, fmt.Errorf("keyauth: the public key of an %s key is %d bytes", t, wantPub)
	}
	at, err := d.Int()
	if err != nil {
		return nil, errors.New("keyauth: the signing time is an integer")
	}
	aud, err := d.Text()
	if err != nil {
		return nil, errors.New("keyauth: the audience is text")
	}
	nonce, err := d.Bytes()
	if err != nil || len(nonce) != NonceSize {
		return nil, fmt.Errorf("keyauth: the nonce is %d bytes", NonceSize)
	}
	sig, err := d.Bytes()
	if err != nil {
		return nil, errors.New("keyauth: the signature is bytes")
	}
	ts := time.Unix(at, 0)
	if ts.Before(now.Add(-Window)) || ts.After(now.Add(Window)) {
		return nil, fmt.Errorf("keyauth: the credential was signed at %s, more than %v from the hub's clock", ts.UTC().Format(time.RFC3339), Window)
	}
	if len(audiences) > 0 {
		ok := false
		for _, x := range audiences {
			if strings.EqualFold(x, aud) {
				ok = true
				break
			}
		}
		if !ok {
			return nil, fmt.Errorf("keyauth: the credential is for %q, not this hub", aud)
		}
	}
	msg := message(t, aud, at, nonce, pub)
	switch t {
	case Ed25519:
		if !ed25519.Verify(pub, msg, sig) {
			return nil, errors.New("keyauth: bad signature")
		}
	case MLDSA65Ed25519:
		p, err := hybridsig.ParsePublicKey(pub)
		if err != nil || !hybridsig.Verify(p, msg, sig, contextV2) {
			return nil, errors.New("keyauth: bad signature")
		}
	}
	return &Claims{Type: t, Public: pub, Fingerprint: Fingerprint(pub), At: ts, Audience: aud, signature: sha256.Sum256(sig)}, nil
}

// Replays remembers signatures for twice Window, so each is accepted once.
// It keeps their SHA-256, since a composite signature is 3373 bytes.
type Replays struct {
	mu   sync.Mutex
	seen map[[sha256.Size]byte]time.Time
}

// Use records a verified credential's signature and reports whether it was
// new.
func (r *Replays) Use(c *Claims, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen == nil {
		r.seen = map[[sha256.Size]byte]time.Time{}
	}
	if len(r.seen) > 4096 {
		for s, t := range r.seen {
			if now.Sub(t) > 2*Window {
				delete(r.seen, s)
			}
		}
	}
	if _, ok := r.seen[c.signature]; ok {
		return false
	}
	r.seen[c.signature] = now
	return true
}
