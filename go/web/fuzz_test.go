package web

import (
	"bytes"
	"crypto/ed25519"
	"crypto/hmac"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/names"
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
