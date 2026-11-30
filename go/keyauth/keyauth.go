// Package keyauth signs a program in to a hub with an Ed25519 key: the
// "key" auth scheme. The program presents its public key and a signature
// over the time and the hub's identity (its audience), and the hub names it
// key:<fingerprint>. Keys are made on first start and kept in a private
// file, so a program's identity survives restarts and never travels.
//
// The credential is [public key: bytes, signed at: int (Unix seconds),
// audience: text, nonce: bytes (16), signature: bytes]. The signature
// covers "sparrow-key-v1" 0x00 audience 0x00 signed-at (8 bytes, big
// endian) nonce public key. A hub accepts it within Window of its own clock and refuses a
// signature it has already seen in that time.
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
	"github.com/aiviarium/sparrow/go/wire"
)

// Scheme is the auth scheme's name in Hello and AuthRefresh.
const Scheme = "key"

// Window is how far a credential's time may be from the hub's.
const Window = 2 * time.Minute

const domain = "sparrow-key-v1"

// Key is a program's signing key.
type Key struct {
	priv ed25519.PrivateKey
}

// Generate makes a new key.
func Generate() (*Key, error) {
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, err
	}
	return &Key{priv: priv}, nil
}

// FromSeed returns the key of a 32-byte seed.
func FromSeed(seed []byte) (*Key, error) {
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("keyauth: a seed is %d bytes", ed25519.SeedSize)
	}
	return &Key{priv: ed25519.NewKeyFromSeed(seed)}, nil
}

// Load reads a key file: the seed in hex.
func Load(path string) (*Key, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	seed, err := hex.DecodeString(strings.TrimSpace(string(b)))
	if err != nil {
		return nil, fmt.Errorf("keyauth: %s holds no hex seed: %w", path, err)
	}
	return FromSeed(seed)
}

// Save writes the key to a file of the user's own (mode 0600).
func (k *Key) Save(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(hex.EncodeToString(k.priv.Seed())+"\n"), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// LoadOrCreate reads the key at path, or makes and saves one there.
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

// Public returns the public key.
func (k *Key) Public() ed25519.PublicKey { return k.priv.Public().(ed25519.PublicKey) }

// Fingerprint returns the public key's fingerprint.
func (k *Key) Fingerprint() string { return Fingerprint(k.Public()) }

// Principal returns key:<fingerprint>.
func (k *Key) Principal() string { return Principal(k.Fingerprint()) }

// Fingerprint is the SHA-256 of a public key, in lowercase hex.
func Fingerprint(pub ed25519.PublicKey) string {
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

func message(aud string, at int64, nonce []byte, pub ed25519.PublicKey) []byte {
	m := make([]byte, 0, len(domain)+len(aud)+2+8+len(nonce)+len(pub))
	m = append(m, domain...)
	m = append(m, 0)
	m = append(m, aud...)
	m = append(m, 0)
	m = binary.BigEndian.AppendUint64(m, uint64(at))
	m = append(m, nonce...)
	return append(m, pub...)
}

// Auth returns the credential for a hub with this audience, signed now.
func (k *Key) Auth(audience string, now time.Time) *wire.Auth {
	at := now.Unix()
	pub := k.Public()
	nonce := make([]byte, NonceSize)
	_, _ = rand.Read(nonce)
	sig := ed25519.Sign(k.priv, message(audience, at, nonce, pub))
	b := cbor.AppendArrayHead(nil, 5)
	b = cbor.AppendBytes(b, pub)
	b = cbor.AppendInt(b, at)
	b = cbor.AppendText(b, audience)
	b = cbor.AppendBytes(b, nonce)
	b = cbor.AppendBytes(b, sig)
	return &wire.Auth{Scheme: Scheme, Credentials: b}
}

// Claims are what a verified credential says.
type Claims struct {
	Public      ed25519.PublicKey
	Fingerprint string
	At          time.Time
	Audience    string
	signature   string
}

// Verify checks a credential's signature and time. audiences lists the
// identities this hub answers to; an empty list accepts any (a signature
// could then be replayed to another hub within Window).
func Verify(a *wire.Auth, audiences []string, now time.Time) (*Claims, error) {
	if a == nil || a.Scheme != Scheme {
		return nil, errors.New("keyauth: not a key credential")
	}
	d := cbor.NewDecoder(a.Credentials)
	n, err := d.ArrayHead()
	if err != nil || n != 5 {
		return nil, errors.New("keyauth: a key credential is [public key, signed at, audience, nonce, signature]")
	}
	pub, err := d.Bytes()
	if err != nil || len(pub) != ed25519.PublicKeySize {
		return nil, errors.New("keyauth: the public key is 32 bytes")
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
	t := time.Unix(at, 0)
	if t.Before(now.Add(-Window)) || t.After(now.Add(Window)) {
		return nil, fmt.Errorf("keyauth: the credential was signed at %s, more than %v from the hub's clock", t.UTC().Format(time.RFC3339), Window)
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
	if !ed25519.Verify(pub, message(aud, at, nonce, pub), sig) {
		return nil, errors.New("keyauth: bad signature")
	}
	return &Claims{Public: pub, Fingerprint: Fingerprint(pub), At: t, Audience: aud, signature: string(sig)}, nil
}

// Replays remembers signatures for twice Window, so each is accepted once.
type Replays struct {
	mu   sync.Mutex
	seen map[string]time.Time
}

// Use records a verified credential's signature and reports whether it was
// new.
func (r *Replays) Use(c *Claims, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.seen == nil {
		r.seen = map[string]time.Time{}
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
