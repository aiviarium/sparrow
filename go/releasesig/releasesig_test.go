package releasesig

import (
	"bytes"
	"encoding/base64"
	"errors"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/hybridsig"
)

// Made-up seeds, test only.
func key(t *testing.T, b byte) *hybridsig.PrivateKey {
	t.Helper()
	k, err := hybridsig.NewPrivateKey(bytes.Repeat([]byte{b}, hybridsig.SeedSize))
	if err != nil {
		t.Fatal(err)
	}
	return k
}

var sums = []byte("0123abcd  sparrow-linux-amd64\n4567ef01  release.json\n")

func TestSignCheck(t *testing.T) {
	t.Parallel()
	cur, next, other := key(t, 0x31), key(t, 0x32), key(t, 0x33)
	trusted := []*hybridsig.PublicKey{cur.PublicKey(), next.PublicKey()}

	sig, err := Sign(cur, sums)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(sig, []byte("mldsa65-ed25519 ")) || !bytes.HasSuffix(sig, []byte("\n")) || bytes.Count(sig, []byte("\n")) != 1 {
		t.Fatalf("signature file %q", sig)
	}
	st, err := Check(sums, sig, trusted)
	if err != nil || !st.Signed || st.Fingerprint != Fingerprint(cur.PublicKey()) || st.Warning != "" {
		t.Fatalf("current key: %+v, %v", st, err)
	}

	// The next key verifies too, so a rotation needs no new verifier.
	sig2, _ := Sign(next, sums)
	if st, err := Check(sums, sig2, trusted); err != nil || st.Fingerprint != Fingerprint(next.PublicKey()) {
		t.Fatalf("next key: %+v, %v", st, err)
	}

	bad := func(name string, sums, sig []byte) {
		t.Helper()
		if st, err := Check(sums, sig, trusted); !errors.Is(err, ErrBadSignature) || st.Signed {
			t.Errorf("%s: %+v, %v", name, st, err)
		}
	}
	tampered := append(bytes.Clone(sums), "89ab  extra\n"...)
	bad("tampered sums", tampered, sig)
	sig3, _ := Sign(other, sums)
	bad("untrusted key", sums, sig3)
	// A signature over the same bytes with another context (such as a
	// plugin digest's) doesn't count.
	raw, _ := cur.Sign(sums, "rookery plugin digest")
	bad("other context", sums, []byte("mldsa65-ed25519 "+base64.StdEncoding.EncodeToString(raw)+"\n"))
	bad("empty", sums, []byte{})
	bad("no type", sums, sig[len("mldsa65-ed25519 "):])
	bad("other type", sums, append([]byte("ed25519 "), sig[len("mldsa65-ed25519 "):]...))
	bad("two lines", sums, append(bytes.Clone(sig), sig...))
	bad("not base64", sums, []byte("mldsa65-ed25519 !!!\n"))
	bad("short", sums, []byte("mldsa65-ed25519 "+base64.StdEncoding.EncodeToString(make([]byte, 64))+"\n"))
}

// A release with no signature, and a verifier with no keys, warn and go on.
func TestCheckWarns(t *testing.T) {
	t.Parallel()
	k := key(t, 0x31)
	sig, _ := Sign(k, sums)
	for name, c := range map[string]struct {
		sig  []byte
		keys []*hybridsig.PublicKey
	}{
		"no signature": {nil, []*hybridsig.PublicKey{k.PublicKey()}},
		"no keys":      {sig, nil},
	} {
		st, err := Check(sums, c.sig, c.keys)
		if err != nil || st.Signed || st.Warning == "" {
			t.Errorf("%s: %+v, %v", name, st, err)
		}
	}
}

func TestKeys(t *testing.T) {
	t.Parallel()
	_ = Keys() // the built-in list parses
	a, b := key(t, 0x31).PublicKey(), key(t, 0x32).PublicKey()
	list := "# current\n" + KeyText(a) + "\n\n  " + KeyText(b) + "  \n"
	keys, err := ParseKeys([]byte(list))
	if err != nil || len(keys) != 2 || !keys[0].Equal(a) || !keys[1].Equal(b) {
		t.Fatalf("%d keys, %v", len(keys), err)
	}
	for _, s := range []string{
		"ed25519 " + base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"mldsa65-ed25519 " + base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"mldsa65-ed25519 not-base64",
	} {
		if _, err := ParseKeys([]byte(s)); err == nil || !strings.Contains(err.Error(), "line 1") {
			t.Errorf("%.30q: %v", s, err)
		}
	}
	if fp := Fingerprint(a); len(fp) != 64 || strings.ToLower(fp) != fp {
		t.Fatalf("fingerprint %q", fp)
	}
}
