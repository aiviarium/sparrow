package conformance

import (
	"bytes"
	"encoding/json"
	"sort"
	"testing"

	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/web"
)

func TestWebVectors(t *testing.T) {
	each(t, "web.json", func(t *testing.T, v vectors.Vector) {
		eb := v.Hex("entry_cbor")
		if !bytes.Equal(eb, v.CBOR("entry")) {
			t.Fatal("entry_cbor differs")
		}
		e, err := web.DecodeEntry(eb)
		if err != nil {
			t.Fatal(err)
		}
		file := []byte(v.String("file_utf8"))
		if !bytes.Equal(web.FileHash(file), v.Hex("file_hash")) || !bytes.Equal(e.Hash, v.Hex("file_hash")) {
			t.Fatal("file hash")
		}
	}, "module")

	each(t, "web.json", func(t *testing.T, v vectors.Vector) {
		if !bytes.Equal(web.FileHash([]byte(v.String("file_utf8"))), v.Hex("hash")) {
			t.Fatal("file hash")
		}
	}, "file_hash")

	each(t, "web.json", func(t *testing.T, v vectors.Vector) {
		if got := names.ModuleInFacet(v.String("facet_name"), v.String("module_id")); got != v.Bool("expected_valid") {
			t.Fatalf("ModuleInFacet = %v", got)
		}
	}, "module_scope")

	each(t, "web.json", func(t *testing.T, v vectors.Vector) {
		var ann map[string]json.RawMessage
		v.Into("facet_annotations", &ann)
		var keys []string
		for k := range ann {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		h, ig := web.FacetWebKeys(keys)
		var wantH, wantI []string
		v.Into("honoured_web_keys", &wantH)
		v.Into("ignored_web_keys", &wantI)
		sort.Strings(wantH)
		sort.Strings(wantI)
		if !equalStrings(h, wantH) || !equalStrings(ig, wantI) {
			t.Fatalf("honoured %v ignored %v", h, ig)
		}
	}, "facet_web_keys")
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
