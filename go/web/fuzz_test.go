package web

import (
	"bytes"
	"crypto/ed25519"
	"crypto/hmac"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/internal/fuzzseed"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
)

var fuzzKey = ed25519.NewKeyFromSeed(bytes.Repeat([]byte{7}, 32))

// FuzzTicket feeds tickets to Parse: arbitrary strings, and tickets with
// arbitrary header and claims JSON signed with the edge's key (so the
// claim checks are reached). Whatever is accepted meets every rule of sparrow.web.tickets.
func FuzzTicket(f *testing.F) {
	now := time.Unix(1_800_000_000, 0)
	tk := &Tickets{Secret: TicketSecret(fuzzKey.Seed()), Audience: "edge-1", Now: func() time.Time { return now }}
	good, _, err := tk.Issue(&Login{Principal: "user:alice", Session: "s", Expires: now.Add(time.Hour)})
	if err != nil {
		f.Fatal(err)
	}
	parts := strings.Split(good, ".")
	hb, _ := b64.DecodeString(parts[0])
	pb, _ := b64.DecodeString(parts[1])
	f.Add(good, hb, pb)
	f.Add("a.b.c", []byte(`{"alg":"none"}`), []byte(`{}`))
	f.Add("", []byte(`{"alg":"HS256"}`), []byte(`{"sub":"user:a","sid":"s","aud":"edge-1","iat":1800000000,"exp":1800000030,"jti":"j","sexp":1800003600}`))
	f.Add("", []byte(`{"alg":"HS256"}`), []byte(`{"sub":"user:a","sid":"s","aud":"edge-1","iat":-9223372036854775808,"exp":9223372036854775807,"jti":"j","sexp":9223372036854775807}`))
	f.Add("", []byte(`{"alg":"EdDSA"}`), []byte(`{"sub":"user:a","sid":"s","aud":"edge-1","iat":1800000000,"exp":1800000030,"jti":"j","sexp":1800003600}`))
	f.Fuzz(func(t *testing.T, raw string, header, claims []byte) {
		if c, err := tk.Parse(raw); err == nil && raw != good {
			// only tickets signed with the key pass; the fuzzer cannot
			// forge one, so anything else accepted is a bug
			checkClaims(t, c, now)
			in := raw[:strings.LastIndexByte(raw, '.')]
			sig, _ := b64.DecodeString(raw[strings.LastIndexByte(raw, '.')+1:])
			if !hmac.Equal(tk.mac(in), sig) {
				t.Fatal("accepted a ticket without a valid signature")
			}
		}
		in := b64.EncodeToString(header) + "." + b64.EncodeToString(claims)
		signed := in + "." + b64.EncodeToString(tk.mac(in))
		c, err := tk.Parse(signed)
		if err != nil {
			return
		}
		var h jwtHeader
		if json.Unmarshal(header, &h) != nil || h.Alg != "HS256" {
			t.Fatal("accepted a header that is not HS256")
		}
		checkClaims(t, c, now)
	})
}

func checkClaims(t *testing.T, c *Claims, now time.Time) {
	t.Helper()
	n := now.Unix()
	switch {
	case c.Audience != "edge-1":
		t.Fatalf("accepted aud %q", c.Audience)
	case c.Expires <= n:
		t.Fatal("accepted an expired ticket")
	case c.IssuedAt == 0:
		t.Fatal("accepted a ticket without iat")
	case c.IssuedAt > c.Expires || c.Expires > c.IssuedAt+60 || c.IssuedAt+60 < c.IssuedAt:
		t.Fatalf("accepted exp %d not within 60 s of iat %d", c.Expires, c.IssuedAt)
	case c.SessionExpires <= n:
		t.Fatal("accepted a ticket whose login session ended")
	case !names.IsPrincipal(c.Subject) || c.LoginSession == "" || c.ID == "":
		t.Fatalf("accepted claims %+v", c)
	}
}

// FuzzManifest decodes manifests: an accepted manifest is in Core
// Deterministic Encoding, every hash is in the hash format and every kind
// follows the grammar of kinds.
func FuzzManifest(f *testing.F) {
	f.Add(EncodeManifest(&Manifest{Assets: []AssetEntry{}}))
	f.Add(EncodeManifest(&Manifest{Assets: []AssetEntry{
		moduleAsset("acme.charts.ui", "1.4.2", "^3.1", []byte("// module")),
	}}))
	for _, b := range fuzzseed.Hex("assets.json") {
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		m, err := DecodeManifest(b)
		if err != nil {
			return
		}
		if !cbor.IsCanonical(b, cbor.Options{NoFloats: true}) {
			t.Fatal("accepted a manifest that is not in Core Deterministic Encoding")
		}
		for i := range m.Assets {
			e := &m.Assets[i]
			if !isAssetHash(e.Hash) || !names.IsNodeID(e.Kind) {
				t.Fatalf("entry checks: %+v", e)
			}
		}
		// Re-encoding is deterministic, itself a valid manifest, and
		// idempotent (unknown keys the format does not name are dropped
		// once and stay dropped).
		out := EncodeManifest(m)
		if !cbor.IsCanonical(out, cbor.Options{NoFloats: true}) {
			t.Fatal("the manifest encoder is not deterministic")
		}
		m2, err := DecodeManifest(out)
		if err != nil {
			t.Fatalf("a re-encoded manifest is not valid: %v", err)
		}
		if !bytes.Equal(EncodeManifest(m2), out) {
			t.Fatal("re-encoding is not idempotent")
		}
	})
}

// FuzzTopLevel parses ref.web annotation maps and accepts the modules of a
// schema carrying them: no panics.
func FuzzTopLevel(f *testing.F) {
	m := cbor.AppendMapHead(nil, 1)
	m = cbor.AppendRaw(cbor.AppendText(m, AnnApply), cbor.AppendText(nil, "hot"))
	f.Add(m)
	for _, b := range fuzzseed.Hex("assets.json") {
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		anns, err := ParseTopLevel(b)
		if err != nil {
			return
		}
		sc := &schema.Schema{Format: schema.Format, Name: "t", Version: "1", Annotations: anns}
		_, _ = Accept(sc.Canonical(), map[string]*Manifest{}, "3.1.0")
	})
}

// FuzzRange parses hostApi ranges: a range made of one full version with
// any operator that includes equality contains that version, and Contains
// never panics.
func FuzzRange(f *testing.F) {
	for _, s := range []string{"^3.1", "^0.2.3", "~3.1", ">=3.0.0 <4", "3.x || 5", "*", "3.2.0-rc.1", "<=1", ">2.1", "=1.2.3"} {
		f.Add(s, "3.1.0")
	}
	f.Add("^18446744073709551615.0.0", "18446744073709551615.0.0")
	f.Add("~1.18446744073709551615", "1.18446744073709551615.0")
	f.Fuzz(func(t *testing.T, r, v string) {
		rg, err := ParseRange(r)
		if err != nil {
			return
		}
		_ = rg.Contains(v)
		ver, err := ParseVersion(v)
		if err != nil {
			return
		}
		if len(ver.Pre) > 0 || ver.Build != "" {
			return
		}
		for _, op := range []string{"", "=", ">=", "<=", "^", "~"} {
			q, err := ParseRange(op + v)
			if err != nil {
				t.Fatalf("%q does not parse: %v", op+v, err)
			}
			if !q.Contains(v) {
				t.Fatalf("%q does not contain %q", op+v, v)
			}
		}
	})
}
