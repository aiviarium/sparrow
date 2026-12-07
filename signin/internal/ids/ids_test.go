package ids

import "testing"

// A subject that is an id's lowercase hex is that id. Any other subject
// maps to the same id every time, and no two of these differ in name only
// by their case.
func TestOfSubject(t *testing.T) {
	id := New()
	if got := OfSubject(Hex(id)); got != id {
		t.Fatalf("the id's own subject: %x, want %x", got, id)
	}
	for _, s := range []string{"281474976710656", "auth0|a/b c", "00112233445566778899AABBCCDDEEFF", "x"} {
		a := OfSubject(s)
		if a != OfSubject(s) || Hex(a) == s {
			t.Fatalf("the subject %q: %x", s, a)
		}
		if a[6]>>4 != 8 || a[8]>>6 != 2 {
			t.Fatalf("the subject %q is not a version 8 UUID: %x", s, a)
		}
	}
	if OfSubject("00112233445566778899AABBCCDDEEFF") == OfSubject("00112233445566778899aabbccddeeff") {
		t.Fatal("two subjects that differ in case are one account")
	}
}
