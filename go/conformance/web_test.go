package conformance

import (
	"bytes"
	"encoding/json"
	"sort"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/web"
)

func TestAssetsVectors(t *testing.T) {
	each(t, "assets.json", func(t *testing.T, v vectors.Vector) {
		b := v.Hex("manifest_cbor")
		if int64(len(b)) != v.Int("manifest_length") {
			t.Fatalf("manifest_length %d, want %d", len(b), v.Int("manifest_length"))
		}
		if !bytes.Equal(web.AssetHash(b), v.Hex("manifest_hash")) {
			t.Fatal("manifest hash")
		}
		if got, want := web.AssetURL(v.Hex("manifest_hash")), v.String("asset_url"); got != want {
			t.Fatalf("asset url %q, want %q", got, want)
		}
		m, err := web.DecodeManifest(b)
		if v.Bool("valid") {
			if err != nil {
				t.Fatalf("a valid manifest rejected: %v", err)
			}
		} else if err == nil {
			t.Fatal("an invalid manifest accepted")
		}
		if !v.Bool("valid") {
			return
		}
		// The modules the client uses, and the ones it skips.
		mods, rejected := web.ModulesOf(v.String("facet_name"), m)
		var uses, skipped []string
		for _, mod := range mods {
			uses = append(uses, mod.ID)
		}
		for _, r := range rejected {
			skipped = append(skipped, r.ID)
		}
		sort.Strings(uses)
		sort.Strings(skipped)
		var wantUses, wantSkipped []string
		v.Into("client_uses", &wantUses)
		v.Into("skipped_modules", &wantSkipped)
		sort.Strings(wantUses)
		sort.Strings(wantSkipped)
		if strings.Join(uses, ",") != strings.Join(wantUses, ",") {
			t.Fatalf("the client uses %v, want %v", uses, wantUses)
		}
		if strings.Join(skipped, ",") != strings.Join(wantSkipped, ",") {
			t.Fatalf("the client skips %v, want %v", skipped, wantSkipped)
		}
	}, "manifest_case")

	each(t, "assets.json", func(t *testing.T, v vectors.Vector) {
		f := &schema.Facet{ID: 16, Name: "acme.charts", Annotations: schema.Annotations{web.AnnAssets: v.Hex("annotation_cbor")}}
		h, ok, err := web.ManifestHash(f)
		if err != nil {
			if v.Bool("expected_ok") {
				t.Fatalf("a well-formed reference refused: %v", err)
			}
			return
		}
		if !v.Bool("expected_ok") {
			t.Fatal("a malformed reference accepted")
		}
		if !ok || !bytes.Equal(h, v.Hex("hash")) {
			t.Fatalf("manifest hash %x, want %x", h, v.Hex("hash"))
		}
	}, "asset_reference")

	each(t, "assets.json", func(t *testing.T, v vectors.Vector) {
		if got := names.ModuleInFacet(v.String("facet_name"), v.String("module_id")); got != v.Bool("expected_valid") {
			t.Fatalf("ModuleInFacet = %v", got)
		}
	}, "module_scope")

	each(t, "assets.json", func(t *testing.T, v vectors.Vector) {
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
