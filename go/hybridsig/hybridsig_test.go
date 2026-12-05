package hybridsig

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"os"
	"testing"
)

// lampsVectors is the MLDSA65-Ed25519-SHA512 case of the vectors published
// with RFC 10073 (testdata/lamps-mldsa65-ed25519.json, from the working
// group's repository; its source and revision are in the file).
type lampsVectors struct {
	M     []byte `json:"m"`
	Ctx   []byte `json:"ctx"`
	Tests []struct {
		TcID         string `json:"tcId"`
		PK           []byte `json:"pk"`
		SK           []byte `json:"sk"`
		S            []byte `json:"s"`
		SWithContext []byte `json:"sWithContext"`
	} `json:"tests"`
}

func loadLAMPS(t *testing.T) lampsVectors {
	t.Helper()
	b, err := os.ReadFile("testdata/lamps-mldsa65-ed25519.json")
	if err != nil {
		t.Fatal(err)
	}
	var v lampsVectors
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	if len(v.Tests) != 1 || v.Tests[0].TcID != "id-MLDSA65-Ed25519-SHA512" {
		t.Fatalf("unexpected vectors %+v", v.Tests)
	}
	return v
}

func TestLAMPSVectors(t *testing.T) {
	v := loadLAMPS(t)
	tc := v.Tests[0]
	k, err := NewPrivateKey(tc.SK)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(k.PublicKey().Bytes(), tc.PK) {
		t.Fatal("the public key derived from the vector's seed differs from its public key")
	}
	if !bytes.Equal(k.Seed(), tc.SK) {
		t.Fatal("Seed does not give back the vector's seed")
	}
	pub, err := ParsePublicKey(tc.PK)
	if err != nil {
		t.Fatal(err)
	}
	if !Verify(pub, v.M, tc.S, "") {
		t.Error("the vector's signature without a context does not verify")
	}
	if !Verify(pub, v.M, tc.SWithContext, string(v.Ctx)) {
		t.Error("the vector's signature with a context does not verify")
	}
	if Verify(pub, v.M, tc.SWithContext, "") || Verify(pub, v.M, tc.S, string(v.Ctx)) {
		t.Error("a signature verified in the wrong context")
	}
	// Ed25519 is deterministic, so our Ed25519 half equals theirs.
	ours, err := k.Sign(v.M, string(v.Ctx))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(ours[SignatureSize-64:], tc.SWithContext[SignatureSize-64:]) {
		t.Error("the Ed25519 half differs from the vector's")
	}
}

// testSeed is a TEST-ONLY seed: 0x00..0x3f.
func testSeed() []byte {
	s := make([]byte, SeedSize)
	for i := range s {
		s[i] = byte(i)
	}
	return s
}

// TestDeterministic pins SignDeterministic for a fixed seed, message and
// context, the way Sparrow's test vectors use it.
func TestDeterministic(t *testing.T) {
	k, err := NewPrivateKey(testSeed())
	if err != nil {
		t.Fatal(err)
	}
	a, err := k.SignDeterministic([]byte("hello"), "sparrow-test")
	if err != nil {
		t.Fatal(err)
	}
	b, _ := k.SignDeterministic([]byte("hello"), "sparrow-test")
	if !bytes.Equal(a, b) {
		t.Fatal("SignDeterministic gave two signatures")
	}
	if !Verify(k.PublicKey(), []byte("hello"), a, "sparrow-test") {
		t.Fatal("the deterministic signature does not verify")
	}
	pk := sha256.Sum256(k.PublicKey().Bytes())
	sig := sha256.Sum256(a)
	const wantPK, wantSig = "f5c64072749870718394df9a06a384e58e3adf6e6ae897fb1cc5da9c4d3867a0", "033d947c72c31b69bc51ac07673abac0f031c9249766d79f88595eb69120a56d"
	if got := hex.EncodeToString(pk[:]); got != wantPK {
		t.Errorf("SHA-256 of the public key %s, want %s", got, wantPK)
	}
	if got := hex.EncodeToString(sig[:]); got != wantSig {
		t.Errorf("SHA-256 of the signature %s, want %s", got, wantSig)
	}
}

func TestRoundTripAndTampering(t *testing.T) {
	k, err := GenerateKey()
	if err != nil {
		t.Fatal(err)
	}
	msg := []byte("SHA256SUMS of a made-up release")
	sig, err := k.Sign(msg, "ctx")
	if err != nil {
		t.Fatal(err)
	}
	if len(sig) != SignatureSize || len(k.PublicKey().Bytes()) != PublicKeySize || len(k.Seed()) != SeedSize {
		t.Fatalf("sizes %d %d %d", len(sig), len(k.PublicKey().Bytes()), len(k.Seed()))
	}
	pub := k.PublicKey()
	if !Verify(pub, msg, sig, "ctx") {
		t.Fatal("a fresh signature does not verify")
	}
	again, _ := k.Sign(msg, "ctx")
	if bytes.Equal(sig, again) {
		t.Error("Sign is not hedged: two signatures are equal")
	}
	k2, _ := NewPrivateKey(k.Seed())
	if !k2.PublicKey().Equal(pub) {
		t.Error("the seed does not give back the key")
	}

	mutate := func(i int) []byte {
		s := append([]byte(nil), sig...)
		s[i] ^= 0x01
		return s
	}
	swapped := append(append([]byte(nil), sig[SignatureSize-64:]...), sig[:SignatureSize-64]...)
	other, _ := GenerateKey()
	otherSig, _ := other.Sign(msg, "ctx")
	// The ML-DSA half of one key with the Ed25519 half of another.
	mixed := append(append([]byte(nil), sig[:SignatureSize-64]...), otherSig[SignatureSize-64:]...)
	for name, c := range map[string]struct {
		msg []byte
		sig []byte
		ctx string
	}{
		"ML-DSA half tampered":  {msg, mutate(10), "ctx"},
		"Ed25519 half tampered": {msg, mutate(SignatureSize - 10), "ctx"},
		"halves swapped":        {msg, swapped, "ctx"},
		"halves of two keys":    {msg, mixed, "ctx"},
		"other message":         {[]byte("other"), sig, "ctx"},
		"other context":         {msg, sig, "ctx2"},
		"empty context":         {msg, sig, ""},
		"short":                 {msg, sig[:SignatureSize-1], "ctx"},
		"long":                  {msg, append(append([]byte(nil), sig...), 0), "ctx"},
		"empty":                 {msg, nil, "ctx"},
	} {
		if Verify(pub, c.msg, c.sig, c.ctx) {
			t.Errorf("%s: verified", name)
		}
	}
	if Verify(nil, msg, sig, "ctx") {
		t.Error("a nil key verified")
	}
	long := string(bytes.Repeat([]byte("x"), 256))
	if _, err := k.Sign(msg, long); err == nil {
		t.Error("a 256-byte context was accepted")
	}
}

func TestParsing(t *testing.T) {
	for _, n := range []int{0, 32, PublicKeySize - 1, PublicKeySize + 1} {
		if _, err := ParsePublicKey(make([]byte, n)); err == nil {
			t.Errorf("a %d-byte public key parsed", n)
		}
	}
	for _, n := range []int{0, 32, SeedSize - 1, SeedSize + 1} {
		if _, err := NewPrivateKey(make([]byte, n)); err == nil {
			t.Errorf("a %d-byte seed was accepted", n)
		}
	}
}

func FuzzVerify(f *testing.F) {
	k, err := NewPrivateKey(testSeed())
	if err != nil {
		f.Fatal(err)
	}
	sig, _ := k.SignDeterministic([]byte("m"), "c")
	f.Add(k.PublicKey().Bytes(), []byte("m"), sig, "c")
	f.Add(k.PublicKey().Bytes()[:32], []byte{}, sig[:64], "")
	f.Fuzz(func(t *testing.T, pk, msg, sig []byte, ctx string) {
		p, err := ParsePublicKey(pk)
		if err != nil {
			return
		}
		if !bytes.Equal(p.Bytes(), pk) {
			t.Fatal("Bytes does not give back the parsed key")
		}
		if Verify(p, msg, sig, ctx) && !bytes.Equal(pk, k.PublicKey().Bytes()) {
			t.Fatalf("a signature verified under a key nobody holds: %s", base64.StdEncoding.EncodeToString(pk[:16]))
		}
	})
}
