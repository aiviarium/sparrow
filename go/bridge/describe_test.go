package bridge

import (
	"testing"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// The examples of sparrow.views.descriptions.name_in_words_cases.
func TestNameInWords(t *testing.T) {
	for name, want := range map[string]string{
		"getParcel": "Get parcel", "weight_grams": "Weight grams", "IN_TRANSIT": "In transit",
		"HTTPServer": "Http server", "v2Beta": "V2 beta", "acme.parcels": "Acme parcels", "": "",
	} {
		if got := NameInWords(name); got != want {
			t.Errorf("NameInWords(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestTitleAndExamples(t *testing.T) {
	a := schema.Annotations{
		"sparrow.title":    mustEncode(t, "Track a parcel"),
		"sparrow.examples": mustEncode(t, []any{map[string]any{"name": "found", "input": `{"id": "p_1"}`}, "not a map", map[string]any{"input": 5}}),
	}
	if got := Title(a, "getParcel"); got != "Track a parcel" {
		t.Errorf("title %q", got)
	}
	if got := Title(schema.Annotations{"sparrow.title": mustEncode(t, 7)}, "getParcel"); got != "Get parcel" {
		t.Errorf("a title that isn't text: %q", got)
	}
	if got := Examples(a); len(got) != 1 || got[0] != (Example{Name: "found", Input: `{"id": "p_1"}`}) {
		t.Errorf("examples %+v: only the well-formed one is read", got)
	}
}

func mustEncode(t *testing.T, v any) []byte {
	t.Helper()
	b, err := cbor.Encode(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
