package keyauth

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestVerify(t *testing.T) {
	k, err := LoadOrCreate(filepath.Join(t.TempDir(), "key"))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	aud := Audience("wss://Hub.example.com:7443/sparrow/ws")
	if aud != "https://hub.example.com:7443" {
		t.Fatalf("audience %q", aud)
	}
	a := k.Auth(aud, now)
	c, err := Verify(a, []string{aud}, now)
	if err != nil {
		t.Fatal(err)
	}
	if Principal(c.Fingerprint) != k.Principal() {
		t.Fatal("wrong principal")
	}
	if _, err := Verify(a, []string{"https://other"}, now); err == nil {
		t.Fatal("accepted for another audience")
	}
	if _, err := Verify(a, nil, now.Add(3*time.Minute)); err == nil {
		t.Fatal("accepted a stale credential")
	}
	var r Replays
	if !r.Use(c, now) || r.Use(c, now) {
		t.Fatal("replay cache")
	}
	c2, _ := Verify(k.Auth(aud, now), nil, now)
	if !r.Use(c2, now) {
		t.Fatal("a second credential in the same second was refused")
	}
	a.Credentials[len(a.Credentials)-1] ^= 1
	if _, err := Verify(a, nil, now); err == nil {
		t.Fatal("accepted a bad signature")
	}
}

func TestHybrid(t *testing.T) {
	k, err := GenerateType(MLDSA65Ed25519)
	if err != nil {
		t.Fatal(err)
	}
	if k.Type() != MLDSA65Ed25519 || len(k.PublicBytes()) != 1984 || len(k.Seed()) != 64 {
		t.Fatalf("type %s, public key %d bytes, seed %d", k.Type(), len(k.PublicBytes()), len(k.Seed()))
	}
	now := time.Now()
	aud := "https://hub.example.com:7443"
	a := k.Auth(aud, now)
	c, err := Verify(a, []string{aud}, now)
	if err != nil {
		t.Fatal(err)
	}
	if c.Type != MLDSA65Ed25519 || Principal(c.Fingerprint) != k.Principal() || c.Fingerprint != Fingerprint(k.PublicBytes()) {
		t.Fatalf("claims %+v", c)
	}
	var r Replays
	if !r.Use(c, now) || r.Use(c, now) {
		t.Fatal("a composite credential could be replayed")
	}
	if _, err := Verify(a, []string{"https://other.example.com"}, now); err == nil {
		t.Fatal("accepted for another audience")
	}
	if _, err := Verify(a, nil, now.Add(3*time.Minute)); err == nil {
		t.Fatal("accepted a stale credential")
	}
	// The ML-DSA half sits first in the signature, the Ed25519 half last.
	for name, at := range map[string]int{"ML-DSA half": len(a.Credentials) - 3000, "Ed25519 half": len(a.Credentials) - 1} {
		bad := *a
		bad.Credentials = append([]byte(nil), a.Credentials...)
		bad.Credentials[at] ^= 1
		if _, err := Verify(&bad, nil, now); err == nil {
			t.Errorf("accepted with the %s tampered", name)
		}
	}
	// The same seed gives the same key.
	k2, err := FromSeed(k.Seed())
	if err != nil || k2.Principal() != k.Principal() {
		t.Fatalf("FromSeed: %v", err)
	}
}

func TestUnknownKeyType(t *testing.T) {
	k, _ := GenerateType(MLDSA65Ed25519)
	a := k.Auth("https://hub.example.com", time.Now())
	// The type is the first element: replace "mldsa65-ed25519" with
	// another name of the same length.
	i := bytes.Index(a.Credentials, []byte(MLDSA65Ed25519))
	copy(a.Credentials[i:], "mldsa87-ed25519")
	if _, err := Verify(a, nil, time.Now()); !errors.Is(err, ErrUnknownKeyType) {
		t.Fatalf("an unknown key type: %v", err)
	}
	if _, err := GenerateType("rsa"); err == nil {
		t.Fatal("made a key of an unknown type")
	}
}

func TestKeyFiles(t *testing.T) {
	dir := t.TempDir()
	for _, typ := range []KeyType{Ed25519, MLDSA65Ed25519} {
		k, err := GenerateType(typ)
		if err != nil {
			t.Fatal(err)
		}
		p := filepath.Join(dir, string(typ))
		if err := k.Save(p); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(p)
		want := 65
		if typ == MLDSA65Ed25519 {
			want = len("mldsa65-ed25519 ") + 129
		}
		if len(b) != want {
			t.Errorf("%s: a key file of %d bytes, want %d: %q", typ, len(b), want, b)
		}
		l, err := Load(p)
		if err != nil || l.Type() != typ || l.Principal() != k.Principal() {
			t.Fatalf("%s: loaded %v %v", typ, l, err)
		}
	}
	// LoadOrCreate makes a hybrid key where there is no file, and keeps an existing Ed25519 file as it is.
	if c, err := LoadOrCreate(filepath.Join(dir, "created")); err != nil || c.Type() != MLDSA65Ed25519 {
		t.Fatalf("LoadOrCreate of a missing file: %v %v", c, err)
	}
	if g, err := Generate(); err != nil || g.Type() != MLDSA65Ed25519 {
		t.Fatalf("Generate: %v %v", g, err)
	}
	l, err := LoadOrCreate(filepath.Join(dir, string(Ed25519)))
	if err != nil || l.Type() != Ed25519 {
		t.Fatalf("LoadOrCreate: %v %v", l, err)
	}
	for name, body := range map[string]string{
		"short":          "abcd\n",
		"unknown prefix": "mldsa87-ed25519 " + strings.Repeat("00", 64) + "\n",
		"wrong length":   "mldsa65-ed25519 " + strings.Repeat("00", 32) + "\n",
	} {
		p := filepath.Join(dir, "bad")
		_ = os.WriteFile(p, []byte(body), 0o600)
		if _, err := Load(p); err == nil || !strings.Contains(err.Error(), "mldsa65-ed25519") {
			t.Errorf("%s: %v", name, err)
		}
		// A file that can't be read is never replaced.
		if _, err := LoadOrCreate(p); err == nil {
			t.Errorf("%s: LoadOrCreate replaced it", name)
		}
	}
}
