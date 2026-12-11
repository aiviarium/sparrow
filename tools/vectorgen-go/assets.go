package main

import (
	"fmt"
	"strings"
)

// sparrow.assets: manifests, their hashes and the assets a client uses
// (assets.cases), the facet's reference (assets.reference) and a facet that
// brings its views as view assets (views.serving.view_assets).

// Two views of the facet acme.notes, as the values they encode to, and the
// bytes of two files of another kind.
var (
	notesMainTree   = view(`{"body": [{"text": {"text": "Notes"}}, {"link": {"view": "detail"}}]}`)
	notesDetailTree = view(`{"body": [{"text": {"text": "A note"}}, {"show": {"call": {"method": 0}}}]}`)
	notesMainView   = enc(notesMainTree)
	notesDetailView = enc(notesDetailTree)
	notesOtherView  = enc(view(`{"body": [{"text": {"text": "A note, again"}}]}`))
	logoAsset       = []byte("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"16\" height=\"16\"/>\n")
)

const (
	viewKind      = "sparrow.view"
	viewMediaType = "application/cbor"
)

// entry is a manifest entry; name is left out where empty.
func entry(kind, mediaType string, b []byte, name string) map[string]any {
	e := map[string]any{"hash": h33(b), "kind": kind, "mediaType": mediaType, "size": len(b)}
	if name != "" {
		e["name"] = name
	}
	return e
}

func viewEntry(name string, b []byte) map[string]any { return entry(viewKind, viewMediaType, b, name) }

func manifestOf(entries ...any) map[string]any {
	if entries == nil {
		entries = []any{}
	}
	return map[string]any{"assets": entries}
}

// manifestOverLimit builds a manifest of exactly want bytes, over the 1 MiB
// limit (assets.manifests.manifest_size): the entry list is empty and a key
// the format does not name holds the padding.
func manifestOverLimit(want int) []byte {
	for n := want; ; n-- {
		b := enc(map[string]any{"assets": []any{}, "extra": strings.Repeat("x", n)})
		if len(b) == want {
			return b
		}
		if len(b) < want {
			panic("manifestOverLimit: cannot reach the target size")
		}
	}
}

// nonCanonicalManifest builds a manifest whose entry keys are out of the
// canonical order: "kind" is written before "hash".
func nonCanonicalManifest() []byte {
	entry := cat([]byte{0xa4}, // map(4)
		cat(enc("kind"), enc("acme.icons")),
		cat(enc("hash"), enc(h33(logoAsset))),
		cat(enc("mediaType"), enc("image/svg+xml")),
		cat(enc("size"), enc(len(logoAsset))))
	return cat([]byte{0xa1}, cat(enc("assets"), cat([]byte{0x81}, entry)))
}

// sizeAsTextManifest builds a manifest whose entry's size is a text string.
func sizeAsTextManifest() []byte {
	entry := cat([]byte{0xa4},
		cat(enc("hash"), enc(h33(logoAsset))),
		cat(enc("kind"), enc("acme.icons")),
		cat(enc("size"), enc(fmt.Sprintf("%d", len(logoAsset)))),
		cat(enc("mediaType"), enc("image/svg+xml")))
	return cat([]byte{0xa1}, cat(enc("assets"), cat([]byte{0x81}, entry)))
}

// use is a view a client that knows the kind sparrow.view uses.
type use struct {
	name string
	b    []byte
}

// assetCases are the canonical cases of assets.cases. The facet is acme.notes,
// or office/acme.notes where a mount lists it, and the client knows the kind
// sparrow.view.
var assetCases = []struct {
	name, desc, facet string
	manifest          map[string]any // nil when raw holds the bytes
	raw               []byte         // hand-built manifest bytes
	valid             bool
	uses              []use
}{
	{"assets/case/empty-manifest", `{"assets": []}: a valid manifest with no entries.`, "acme.notes",
		manifestOf(), nil, true, nil},
	{"assets/case/views", "A sparrow.view entry with no name, the main view, and one named detail: the client uses both views.", "acme.notes",
		manifestOf(viewEntry("", notesMainView), viewEntry("detail", notesDetailView)), nil, true,
		[]use{{"", notesMainView}, {"detail", notesDetailView}}},
	{"assets/case/views-mounted", "The same manifest on office/acme.notes, a facet a mount lists: the client uses both views.", "office/acme.notes",
		manifestOf(viewEntry("", notesMainView), viewEntry("detail", notesDetailView)), nil, true,
		[]use{{"", notesMainView}, {"detail", notesDetailView}}},
	{"assets/case/unknown-kind", "An entry of kind acme.icons, which the client does not know: a valid manifest, and the client ignores the entry (assets.manifests.unknown_kinds).", "acme.notes",
		manifestOf(func() map[string]any {
			e := entry("acme.icons", "image/svg+xml", logoAsset, "logo")
			e["meta"] = map[string]any{"width": 16}
			return e
		}()), nil, true, nil},
	{"assets/case/unknown-entry-key", "The detail view with the unknown key acme: the entry is still used (assets.manifests.unknown_keys).", "acme.notes",
		manifestOf(func() map[string]any { e := viewEntry("detail", notesDetailView); e["acme"] = 1; return e }()), nil, true,
		[]use{{"detail", notesDetailView}}},
	{"assets/case/view-name-grammar", "A sparrow.view entry named Detail, outside the grammar of view names: a valid manifest, and the client does not use the entry (views.serving.view_assets.unusable_entry).", "acme.notes",
		manifestOf(viewEntry("Detail", notesDetailView)), nil, true, nil},
	{"assets/case/view-media-type", "A sparrow.view entry whose media type is text/plain, not application/cbor: a valid manifest, and the client does not use the entry.", "acme.notes",
		manifestOf(entry(viewKind, "text/plain", notesDetailView, "detail")), nil, true, nil},
	{"assets/case/view-over-1-mib", "A sparrow.view entry whose size is 1 MiB and one byte: a valid manifest, and the client does not use the entry.", "acme.notes",
		manifestOf(func() map[string]any { e := viewEntry("detail", notesDetailView); e["size"] = 1<<20 + 1; return e }()), nil, true, nil},
	{"assets/case/view-first-of-name", "Two sparrow.view entries named detail: the client uses the first (views.serving.view_assets.one_namespace).", "acme.notes",
		manifestOf(viewEntry("detail", notesDetailView), viewEntry("detail", notesOtherView)), nil, true,
		[]use{{"detail", notesDetailView}}},
	{"assets/case/hash-32-bytes", "An entry whose hash has 32 bytes, not the hash format: not a valid manifest (assets.valid_manifest).", "acme.notes",
		manifestOf(map[string]any{"hash": logoAsset[:32], "kind": "acme.icons", "mediaType": "image/svg+xml", "size": len(logoAsset)}), nil, false, nil},
	{"assets/case/kind-uppercase", "An entry of kind Acme.Icons, outside the grammar of kinds: not a valid manifest.", "acme.notes",
		manifestOf(entry("Acme.Icons", "image/svg+xml", logoAsset, "")), nil, false, nil},
	{"assets/case/over-1-mib", "A manifest of 1 MiB and one byte: over the limit, not a valid manifest (assets.manifests.manifest_size).", "acme.notes",
		nil, manifestOverLimit(1<<20 + 1), false, nil},
	{"assets/case/not-canonical", "A manifest not in Core Deterministic Encoding (the entry's keys out of order): not a valid manifest (assets.valid_manifest).", "acme.notes",
		nil, nonCanonicalManifest(), false, nil},
	{"assets/case/size-as-text", "An entry whose size is a text string: not a valid manifest.", "acme.notes",
		nil, sizeAsTextManifest(), false, nil},
	{"assets/case/meta-not-a-map", "An entry whose meta is not a map: not a valid manifest (assets.valid_manifest).", "acme.notes",
		manifestOf(func() map[string]any {
			e := entry("acme.icons", "image/svg+xml", logoAsset, "")
			e["meta"] = 5
			return e
		}()), nil, false, nil},
}

// notesManifest is the manifest of the facet acme.notes that brings its two
// views as view assets.
func notesManifest() map[string]any {
	return manifestOf(viewEntry("", notesMainView), viewEntry("detail", notesDetailView))
}

func assetVectors() O {
	var vs []any
	for _, c := range assetCases {
		b := c.raw
		var tree any
		if c.manifest != nil {
			b = enc(c.manifest)
			tree = tj(c.manifest)
		}
		uses := []any{}
		for _, u := range c.uses {
			uses = append(uses, o("name", u.name, "hash", hx(h33(u.b))))
		}
		row := o(
			"name", c.name, "description", c.desc, "spec", "assets.cases, views.serving.view_assets", "type", "manifest_case",
			"facet_name", c.facet, "valid", c.valid, "client_uses", uses,
			"manifest_cbor", hx(b), "manifest_length", len(b), "manifest_hash", hx(h33(b)),
			"asset_url", "/sparrow/assets/"+b64url(h33(b)),
		)
		if tree != nil {
			row = append(row, kv{"manifest", tree}, kv{"manifest_diag", diag(b)})
		} else if len(b) < 4096 {
			row = append(row, kv{"manifest_diag", diag(b)})
		}
		vs = append(vs, row)
	}

	// The facet's reference (assets.reference): a byte string holding the
	// manifest's hash, and the malformed forms a hub refuses the facet for.
	manifestHash := h33(enc(notesManifest()))
	vs = append(vs, o(
		"name", "assets/reference/manifest-hash", "description", "A facet's sparrow.assets annotation: a byte string holding the hash of its manifest (assets.reference.manifest_reference).",
		"spec", "assets.reference", "type", "asset_reference",
		"annotation_cbor", hx(enc(manifestHash)), "annotation_diag", diag(enc(manifestHash)),
		"hash", hx(manifestHash), "expected_ok", true,
	))
	for _, bad := range []struct {
		name, desc string
		value      any
	}{
		{"assets/reference/text", "The hash as a text string: not a byte string.", "hash"},
		{"assets/reference/short-hash", "A byte string of 32 bytes: not the hash format.", logoAsset[:32]},
		{"assets/reference/wrong-alg", "A byte string of 33 bytes starting 0x02: not the hash format.", append([]byte{0x02}, logoAsset[:32]...)},
	} {
		vs = append(vs, o(
			"name", bad.name, "description", bad.desc+" A hub refuses the facet (assets.reference.malformed_reference).",
			"spec", "assets.reference", "type", "asset_reference",
			"annotation_cbor", hx(enc(bad.value)), "annotation_diag", diag(enc(bad.value)),
			"expected_ok", false,
		))
	}

	// A facet that brings its views as view assets: the bytes of each view,
	// the manifest that lists them and the annotation that names it.
	var files []any
	for _, v := range []struct {
		name string
		tree []any
	}{{"", notesMainTree}, {"detail", notesDetailTree}} {
		b := enc(v.tree)
		files = append(files, o("view_name", v.name, "view_cbor", hx(b), "view_diag", diag(b), "view", viewJSON(v.tree),
			"hash", hx(h33(b)), "asset_url", "/sparrow/assets/"+b64url(h33(b))))
	}
	mb := enc(notesManifest())
	vs = append(vs, o(
		"name", "assets/view-assets/facet", "description", "The facet acme.notes brings its main view and a view named detail as view assets: each file's bytes are one View, its entry in the manifest gives the hash, kind sparrow.view, media type application/cbor, size and name (none for the main view), and the facet's sparrow.assets annotation names the manifest by its hash.",
		"spec", "views.serving.view_assets", "type", "view_asset_facet", "facet_name", "acme.notes",
		"views", files, "manifest_cbor", hx(mb), "manifest_hash", hx(h33(mb)), "manifest_diag", diag(mb),
		"annotation_cbor", hx(enc(h33(mb))),
	))
	return o("area", "assets", "vectors", vs)
}
