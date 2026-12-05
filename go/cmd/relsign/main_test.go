package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func call(t *testing.T, env map[string]string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	code := run(args, func(k string) string { return env[k] }, &out, &errb)
	return code, out.String(), errb.String()
}

// keygen, then sign and verify a SHA256SUMS with the key it made, trusted
// through -keys.
func TestKeygenSignVerify(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	keyFile := filepath.Join(dir, "release.key")
	code, out, errs := call(t, nil, "keygen", keyFile)
	if code != 0 {
		t.Fatalf("keygen: %d %s", code, errs)
	}
	priv, err := os.ReadFile(keyFile)
	if err != nil {
		t.Fatal(err)
	}
	if fi, _ := os.Stat(keyFile); fi.Mode().Perm() != 0o600 {
		t.Fatalf("key file mode %v", fi.Mode().Perm())
	}
	seed := strings.Fields(string(priv))[1]
	if strings.Contains(out, seed) || strings.Contains(errs, seed) {
		t.Fatal("keygen printed the private key")
	}
	if !strings.HasPrefix(out, "mldsa65-ed25519 ") || !strings.Contains(errs, "fingerprint ") || !strings.Contains(errs, KeyEnv) {
		t.Fatalf("keygen printed %q, %q", out, errs)
	}
	if code, _, _ := call(t, nil, "keygen", keyFile); code == 0 {
		t.Fatal("keygen replaced an existing key file")
	}

	keys := filepath.Join(dir, "keys.txt")
	if err := os.WriteFile(keys, []byte("# test only\n"+out), 0o644); err != nil {
		t.Fatal(err)
	}
	sums := filepath.Join(dir, "SHA256SUMS")
	if err := os.WriteFile(sums, []byte("0123abcd  sparrow-linux-amd64\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{KeyEnv: string(priv)}

	if code, _, errs := call(t, nil, "sign", "-keys", keys, sums); code == 0 || !strings.Contains(errs, KeyEnv) {
		t.Fatalf("sign with no key: %d %s", code, errs)
	}
	// The built-in list doesn't hold this key, so sign refuses it.
	if code, _, errs := call(t, env, "sign", sums); code == 0 || !strings.Contains(errs, "not a trusted release key") {
		t.Fatalf("sign with an untrusted key: %d %s", code, errs)
	}
	if code, _, errs := call(t, env, "sign", "-keys", keys, sums); code != 0 {
		t.Fatalf("sign: %d %s", code, errs)
	}
	if code, out, errs := call(t, nil, "verify", "-keys", keys, sums); code != 0 || !strings.Contains(out, "is signed by") {
		t.Fatalf("verify: %d %s %s", code, out, errs)
	}

	// A changed SHA256SUMS fails; a missing signature warns.
	if err := os.WriteFile(sums, []byte("4567ef01  sparrow-linux-amd64\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := call(t, nil, "verify", "-keys", keys, sums); code != 1 || !strings.Contains(errs, "bad release signature") {
		t.Fatalf("verify a changed file: %d %s", code, errs)
	}
	if err := os.Remove(sums + ".sig"); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := call(t, nil, "verify", "-keys", keys, sums); code != 0 || !strings.Contains(errs, "warning") {
		t.Fatalf("verify with no signature: %d %s", code, errs)
	}
}

func TestBadPrivateKey(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	sums := filepath.Join(dir, "SHA256SUMS")
	if err := os.WriteFile(sums, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{"ed25519 00", "mldsa65-ed25519 zz", "mldsa65-ed25519 0011"} {
		code, out, errs := call(t, map[string]string{KeyEnv: v}, "sign", sums)
		if code == 0 || strings.Contains(out+errs, v) {
			t.Errorf("%q: %d %s", v, code, errs)
		}
	}
	if code, _, _ := call(t, nil, "frob"); code != 2 {
		t.Fatal("an unknown subcommand")
	}
}
