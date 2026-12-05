package compat

import (
	"testing"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

func TestParseRange(t *testing.T) {
	for _, s := range []string{"^1.4.0", "^0.3.0", "^0.0.0"} {
		if _, err := ParseRange(s); err != nil {
			t.Errorf("%s: %v", s, err)
		}
	}
	for _, s := range []string{"1.4.0", "~1.4.0", "^1.4", "^1.4.0-rc.1", "^01.4.0", "^1.4.0 ", ">=1.4.0", "^", "", "^1.4.0.0", "^1.1234567890123456.0"} {
		if _, err := ParseRange(s); err == nil {
			t.Errorf("%q accepted", s)
		}
	}
	r, _ := ParseRange("^0.3.0")
	for v, want := range map[string]bool{"0.3.0": true, "0.4.0": true, "0.2.9": false, "1.0.0": false, "0.3.0-rc.1": false} {
		x, _ := ParseVersion(v)
		if r.Contains(x) != want {
			t.Errorf("^0.3.0 contains %s: %v", v, !want)
		}
	}
}

func TestCompare(t *testing.T) {
	order := []string{"1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2", "1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.1.0", "2.0.0"}
	for i, a := range order {
		for j, b := range order {
			va, err1 := ParseVersion(a)
			vb, err2 := ParseVersion(b)
			if err1 != nil || err2 != nil {
				t.Fatal(a, b)
			}
			want := 0
			if i < j {
				want = -1
			} else if i > j {
				want = 1
			}
			if got := Compare(va, vb); got != want {
				t.Errorf("Compare(%s, %s) = %d, want %d", a, b, got, want)
			}
		}
	}
	a, _ := ParseVersion("1.0.0+build.1")
	b, _ := ParseVersion("1.0.0+build.2")
	if Compare(a, b) != 0 {
		t.Error("build part counts")
	}
}

func TestProvidesFromSchemaSkipsMalformed(t *testing.T) {
	// {h1: ["acme.a", "1.0.0"], h2: ["acme.b"], h3: ["acme.c", "x"], h4: 7}
	b := cbor.AppendMapHead(nil, 4)
	for i, e := range []any{[]string{"acme.a", "1.0.0"}, []string{"acme.b"}, []string{"acme.c", "x"}, 7} {
		b = cbor.AppendBytes(b, []byte{byte(i + 1)})
		switch x := e.(type) {
		case []string:
			b = cbor.AppendArrayHead(b, len(x))
			for _, s := range x {
				b = cbor.AppendText(b, s)
			}
		default:
			b = cbor.AppendUint(b, 7)
		}
	}
	s := &schema.Schema{Annotations: schema.Annotations{InterfacesAnnotation: b}}
	got := ProvidesFromSchema(s)
	if len(got) != 1 || got["acme.a"] != "1.0.0" {
		t.Fatalf("provides = %v", got)
	}
	if len(ProvidesFromSchema(nil)) != 0 || len(ProvidesFromSchema(&schema.Schema{})) != 0 {
		t.Fatal("no annotation, no provides")
	}
}

func TestFacetsImplementingErrors(t *testing.T) {
	if _, err := FacetsImplementing(nil, "acme.a", "1.4.0", nil); err == nil {
		t.Fatal("a malformed range was accepted")
	}
	res, err := FacetsImplementing(nil, "acme.a", "^1.4.0", nil)
	if err != nil || len(res.Matches) != 0 || len(res.Problems) != 1 || res.Problems[0].Kind != Missing {
		t.Fatalf("nil schema: %+v %v", res, err)
	}
}

func TestMessageUnknownKind(t *testing.T) {
	if Message(Self{"gizmo", "1.0.0"}, Problem{Kind: "x"}, "") != "" {
		t.Fatal("a message for an unknown kind")
	}
}
