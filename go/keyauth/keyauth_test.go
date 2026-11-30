package keyauth

import (
	"path/filepath"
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
