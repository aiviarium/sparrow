package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/keyauth"
)

func TestKeyCommands(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	p := filepath.Join(dir, "program.key")
	var out bytes.Buffer
	// A key new without a type is hybrid; upgrade is for the Ed25519 files that exist.
	if err := runKey([]string{"new", p}, &out); err != nil || !strings.HasPrefix(out.String(), "mldsa65-ed25519 key in ") {
		t.Fatalf("key new: %q %v", out.String(), err)
	}
	if err := os.Remove(p); err != nil {
		t.Fatal(err)
	}
	if err := runKey([]string{"new", "--type", "ed25519", p}, &out); err != nil {
		t.Fatal(err)
	}
	old, err := keyauth.Load(p)
	if err != nil || old.Type() != keyauth.Ed25519 {
		t.Fatalf("key new made %v %v", old, err)
	}
	if err := runKey([]string{"new", p}, &out); err == nil {
		t.Fatal("key new wrote over a key")
	}
	out.Reset()
	if err := runKey([]string{"show", p}, &out); err != nil || out.String() != "type ed25519\nprincipal "+old.Principal()+"\n" {
		t.Fatalf("key show: %q %v", out.String(), err)
	}

	out.Reset()
	if err := runKey([]string{"upgrade", p}, &out); err != nil {
		t.Fatal(err)
	}
	k, err := keyauth.Load(p)
	if err != nil || k.Type() != keyauth.MLDSA65Ed25519 {
		t.Fatalf("after upgrade: %v %v", k, err)
	}
	kept, err := keyauth.Load(p + ".ed25519")
	if err != nil || kept.Principal() != old.Principal() {
		t.Fatalf("the old key was not kept: %v %v", kept, err)
	}
	for _, want := range []string{"old principal " + old.Principal(), "new principal " + k.Principal(), "Grant the new principal"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("upgrade output lacks %q:\n%s", want, out.String())
		}
	}
	if err := runKey([]string{"upgrade", p}, &out); err == nil || !strings.Contains(err.Error(), "already mldsa65-ed25519") {
		t.Fatalf("a second upgrade: %v", err)
	}
	if b, _ := os.ReadFile(p); !strings.HasPrefix(string(b), "mldsa65-ed25519 ") {
		t.Fatalf("the key file: %q", b)
	}

	h := filepath.Join(dir, "hybrid.key")
	out.Reset()
	if err := runKey([]string{"new", h}, &out); err != nil || !strings.HasPrefix(out.String(), "mldsa65-ed25519 key in ") {
		t.Fatalf("key new --type: %q %v", out.String(), err)
	}
	if err := runKey([]string{"new", "--type", "rsa", filepath.Join(dir, "rsa.key")}, &out); err == nil {
		t.Fatal("key new made an rsa key")
	}
}

func TestExplainKeyRefusal(t *testing.T) {
	t.Parallel()
	old := errors.New("unauthenticated: keyauth: a key credential is [public key, signed at, audience, nonce, signature]")
	hy, _ := keyauth.GenerateType(keyauth.MLDSA65Ed25519)
	if err := explainKeyRefusal(hy, old); !strings.Contains(err.Error(), "sparrow key new --type ed25519") || !errors.Is(err, old) {
		t.Fatalf("composite key on an old hub: %v", err)
	}
	ed, _ := keyauth.GenerateType(keyauth.Ed25519)
	if err := explainKeyRefusal(ed, old); err != old {
		t.Fatalf("an Ed25519 key's error changed: %v", err)
	}
}
