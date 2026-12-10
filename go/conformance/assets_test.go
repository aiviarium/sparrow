package conformance

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// assets.cases: manifests, their hashes, and the view assets a client uses.
func TestAssetManifests(t *testing.T) {
	each(t, "assets.json", func(t *testing.T, v vectors.Vector) {
		b := v.Hex("manifest_cbor")
		if int64(len(b)) != v.Int("manifest_length") {
			t.Fatalf("manifest_length %d, want %d", len(b), v.Int("manifest_length"))
		}
		if !bytes.Equal(assets.Hash(b), v.Hex("manifest_hash")) {
			t.Fatal("manifest hash")
		}
		if got, want := assets.URL(v.Hex("manifest_hash")), v.String("asset_url"); got != want {
			t.Fatalf("asset url %q, want %q", got, want)
		}
		m, err := assets.Decode(b)
		if !v.Bool("valid") {
			if err == nil {
				t.Fatal("an invalid manifest accepted")
			}
			return
		}
		if err != nil {
			t.Fatalf("a valid manifest rejected: %v", err)
		}
		if v.Has("manifest") && !bytes.Equal(v.CBOR("manifest"), b) {
			t.Fatal("manifest and manifest_cbor differ")
		}

		// The views the client uses: the first usable entry of each name.
		var want []struct{ Name, Hash string }
		v.Into("client_uses", &want)
		used := viewsiface.AssetViews(m)
		if len(used) != len(want) {
			t.Fatalf("the client uses %d views, want %d", len(used), len(want))
		}
		for _, w := range want {
			e, ok := used[w.Name]
			if !ok || !bytes.Equal(e.Hash, vectors.MustHex(w.Hash)) {
				t.Fatalf("view %q: got %x, want %s", w.Name, e.Hash, w.Hash)
			}
		}
	}, "manifest_case")
}

// assets.reference: the facet's sparrow.assets annotation.
func TestAssetReferences(t *testing.T) {
	each(t, "assets.json", func(t *testing.T, v vectors.Vector) {
		f := &schema.Facet{ID: 16, Name: "acme.notes", Annotations: schema.Annotations{assets.Annotation: v.Hex("annotation_cbor")}}
		h, ok, err := assets.ManifestHash(f)
		if !v.Bool("expected_ok") {
			if err == nil {
				t.Fatal("a malformed reference accepted")
			}
			if assets.CheckFacet(f) == nil {
				t.Fatal("the hub accepts a facet with a malformed reference")
			}
			return
		}
		if err != nil || !ok || !bytes.Equal(h, v.Hex("hash")) {
			t.Fatalf("manifest hash %x ok %v err %v, want %x", h, ok, err, v.Hex("hash"))
		}
	}, "asset_reference")
}

// views.serving.view_assets: a facet whose views are assets.
func TestViewAssetFacet(t *testing.T) {
	each(t, "assets.json", func(t *testing.T, v vectors.Vector) {
		var views []struct {
			Name string          `json:"view_name"`
			CBOR string          `json:"view_cbor"`
			Hash string          `json:"hash"`
			URL  string          `json:"asset_url"`
			JSON json.RawMessage `json:"view"`
		}
		v.Into("views", &views)
		var m assets.Manifest
		codec, err := value.New(viewsiface.Facet(22))
		if err != nil {
			t.Fatal(err)
		}
		for _, w := range views {
			b := vectors.MustHex(w.CBOR)
			if _, err := viewsiface.Decode(b); err != nil {
				t.Fatalf("view %q is not a View: %v", w.Name, err)
			}
			if !bytes.Equal(assets.Hash(b), vectors.MustHex(w.Hash)) || assets.URL(assets.Hash(b)) != w.URL {
				t.Fatalf("view %q: hash or url", w.Name)
			}
			decoded, err := codec.Decode(schema.Named(viewsiface.TypeView), b)
			if err != nil {
				t.Fatal(err)
			}
			sameJSON(t, value.ToJSON(viewsiface.Facet(22), schema.Named(viewsiface.TypeView), decoded), w.JSON)
			m.Assets = append(m.Assets, viewsiface.AssetEntry(w.Name, b))
		}
		mb := assets.Encode(&m)
		if !bytes.Equal(mb, v.Hex("manifest_cbor")) || !bytes.Equal(assets.Hash(mb), v.Hex("manifest_hash")) {
			t.Fatalf("manifest %x\nwant %x", mb, v.Hex("manifest_cbor"))
		}
		ann := v.Hex("annotation_cbor")
		f := &schema.Facet{ID: 16, Name: v.String("facet_name"), Annotations: schema.Annotations{assets.Annotation: ann}}
		if h, ok, err := assets.ManifestHash(f); err != nil || !ok || !bytes.Equal(h, assets.Hash(mb)) {
			t.Fatalf("the annotation names %x (ok %v, err %v), want %x", h, ok, err, assets.Hash(mb))
		}
		var names []string
		for _, w := range views {
			names = append(names, w.Name)
		}
		if got := slices.Sorted(maps.Keys(viewsiface.AssetViews(&m))); !slices.Equal(got, slices.Sorted(slices.Values(names))) {
			t.Fatalf("the client uses %v, want %v", got, names)
		}
	}, "view_asset_facet")
}
