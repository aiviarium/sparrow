package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"strings"
)

// sparrow.assets: manifests, their hashes and the assets a client uses
// (assets.cases), plus the module ids against facet names (web.modules.module_ids).

// testKey is a TEST-ONLY Ed25519 key whose seed is a trivial byte pattern.
type testKey struct {
	label string
	seed  []byte
	priv  ed25519.PrivateKey
	pub   ed25519.PublicKey
}

func mkKey(label string, b byte) *testKey {
	seed := bytes.Repeat([]byte{b}, 32)
	priv := ed25519.NewKeyFromSeed(seed)
	return &testKey{label, seed, priv, priv.Public().(ed25519.PublicKey)}
}

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

func assetHashOf(b []byte) []byte { return h33(b) }

func moduleInFacet(facetName, moduleID string) bool {
	if i := strings.Index(facetName, "/"); i >= 0 {
		facetName = facetName[i+1:]
	}
	if !nodeIDRe.MatchString(moduleID) {
		return false
	}
	return moduleID == facetName || strings.HasPrefix(moduleID, facetName+".")
}

var cssAsset = []byte(".acme-chart { display: block; }\n")

func moduleFile(id, version string) string {
	return "// " + id + "@" + version + " (test fixture)\nexport default function register(host) {\n  return { id: '" + id + "' };\n}\n"
}

// chartsModuleBytes is the bytes of the module acme.charts ships.
var chartsModuleBytes = []byte(moduleFile("acme.charts", "1.4.2"))

// chartsManifest is the manifest of facet acme.charts in the canonical
// cases (assets.cases): its web module, named after the facet, and the css
// file the module's files name. This is also the manifest the schema
// vectors' facet acme.charts names in sparrow.assets.
func chartsManifest() map[string]any {
	mod := chartsModuleBytes
	css := cssAsset
	return map[string]any{"assets": []any{
		map[string]any{
			"hash": assetHashOf(mod), "kind": "web.module", "mediaType": "text/javascript",
			"size": len(mod), "name": "acme.charts",
			"meta": map[string]any{
				"version": "1.4.2", "deps": []any{}, "hostApi": "^3.1", "load": "lazy",
				"files": map[string]any{"charts.css": assetHashOf(css)},
			},
		},
		map[string]any{"hash": assetHashOf(css), "kind": "web.file", "mediaType": "text/css",
			"size": len(css), "name": "charts.css"},
	}}
}

// chartsManifestBytes is the manifest of facet acme.charts, encoded.
var chartsManifestBytes = enc(chartsManifest())

// moduleEntry returns a web.module entry named id for a module file with
// the given hostApi range.
func moduleEntry(id, hostAPI string, file []byte) map[string]any {
	return map[string]any{
		"hash": assetHashOf(file), "kind": "web.module", "mediaType": "text/javascript",
		"size": len(file), "name": id,
		"meta": map[string]any{"version": "1.4.2", "deps": []any{}, "hostApi": hostAPI},
	}
}

// manifestOverLimit builds a manifest of exactly want bytes, over the 1 MiB
// limit (assets.manifests.manifest_size): the entry list is empty and a key
// the format does not name holds the padding.
func manifestOverLimit(want int) []byte {
	for n := want; ; n-- {
		m := map[string]any{"assets": []any{}, "extra": strings.Repeat("x", n)}
		b := enc(m)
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
		cat(enc("kind"), enc("web.file")),
		cat(enc("hash"), enc(assetHashOf(cssAsset))),
		cat(enc("mediaType"), enc("text/css")),
		cat(enc("size"), enc(len(cssAsset))))
	return cat([]byte{0xa1}, cat(enc("assets"), cat([]byte{0x81}, entry)))
}

// sizeAsTextManifest builds a manifest whose entry's size is a text string.
func sizeAsTextManifest() []byte {
	entry := cat([]byte{0xa4},
		cat(enc("hash"), enc(assetHashOf(cssAsset))),
		cat(enc("kind"), enc("web.file")),
		cat(enc("size"), enc(fmt.Sprintf("%d", len(cssAsset)))),
		cat(enc("mediaType"), enc("text/css")))
	return cat([]byte{0xa1}, cat(enc("assets"), cat([]byte{0x81}, entry)))
}

// assetCases are the canonical cases of assets.cases. The facet is
// acme.charts, or office/acme.charts where a mount lists it, and the client
// knows the kinds web.module and web.file.
var assetCases = []struct {
	name, desc, facet string
	manifest          map[string]any // nil when raw holds the bytes
	raw              []byte          // hand-built manifest bytes
	valid            bool
	uses             []any
	skipped          []any
}{
	{"assets/case/empty-manifest", `{"assets": []}: a valid manifest with no entries.`, "acme.charts",
		map[string]any{"assets": []any{}}, nil, true, nil, nil},
	{"assets/case/web-module", "A web.module entry named acme.charts, with the css file its files name: the client uses the module.", "acme.charts",
		chartsManifest(), nil, true, []any{"acme.charts"}, nil},
	{"assets/case/web-module-mounted", "The same manifest on office/acme.charts, a facet a mount lists: the mount's '<link-id>/' prefix is ignored, and the client uses the module.", "office/acme.charts",
		chartsManifest(), nil, true, []any{"acme.charts"}, nil},
	{"assets/case/module-out-of-scope", "A web.module entry named other.charts in the manifest of acme.charts: a valid manifest, but the client skips the module (web.modules.module_ids).", "acme.charts",
		map[string]any{"assets": []any{moduleEntry("other.charts", "^3.1", chartsModuleBytes)}}, nil, true, nil, []any{"other.charts"}},
	{"assets/case/unknown-kind", "An entry of kind acme.icons, which the client does not know: a valid manifest, and the client ignores the entry (assets.manifests.unknown_kinds).", "acme.charts",
		map[string]any{"assets": []any{map[string]any{
			"hash": assetHashOf(cssAsset), "kind": "acme.icons", "mediaType": "image/svg+xml",
			"size": len(cssAsset), "name": "icon.svg",
		}}}, nil, true, nil, nil},
	{"assets/case/unknown-entry-key", "The acme.charts module with the unknown key acme: the entry is still used (assets.manifests.unknown_keys).", "acme.charts",
		map[string]any{"assets": []any{func() map[string]any {
			e := chartsManifest()["assets"].([]any)[0].(map[string]any)
			c := map[string]any{}
			for k, v := range e {
				c[k] = v
			}
			c["acme"] = 1
			return c
		}(), chartsManifest()["assets"].([]any)[1]}}, nil, true, []any{"acme.charts"}, nil},
	{"assets/case/hash-32-bytes", "An entry whose hash has 32 bytes, not the hash format: not a valid manifest (assets.valid_manifest).", "acme.charts",
		map[string]any{"assets": []any{map[string]any{
			"hash": cssAsset[:32], "kind": "web.file", "mediaType": "text/css", "size": len(cssAsset), "name": "charts.css",
		}}}, nil, false, nil, nil},
	{"assets/case/kind-uppercase", "An entry of kind Acme.Icons, outside the grammar of kinds: not a valid manifest.", "acme.charts",
		map[string]any{"assets": []any{map[string]any{
			"hash": assetHashOf(cssAsset), "kind": "Acme.Icons", "mediaType": "image/svg+xml", "size": len(cssAsset),
		}}}, nil, false, nil, nil},
	{"assets/case/over-1-mib", "A manifest of 1 MiB and one byte: over the limit, not a valid manifest (assets.manifests.manifest_size).", "acme.charts",
		nil, manifestOverLimit(1<<20 + 1), false, nil, nil},
	{"assets/case/not-canonical", "A manifest not in Core Deterministic Encoding (the entry's keys out of order): not a valid manifest (assets.valid_manifest).", "acme.charts",
		nil, nonCanonicalManifest(), false, nil, nil},
	{"assets/case/size-as-text", "An entry whose size is a text string: not a valid manifest.", "acme.charts",
		nil, sizeAsTextManifest(), false, nil, nil},
	{"assets/case/meta-not-a-map", "An entry whose meta is not a map: not a valid manifest (assets.valid_manifest).", "acme.charts",
		map[string]any{"assets": []any{map[string]any{
			"hash": assetHashOf(cssAsset), "kind": "acme.css", "mediaType": "text/css", "size": len(cssAsset), "meta": 5,
		}}}, nil, false, nil, nil},
}

func assetVectors() O {
	var vs []any
	for _, c := range assetCases {
		b := c.raw
		tree := any(nil)
		if c.manifest != nil {
			b = enc(c.manifest)
			tree = tj(c.manifest)
		}
		uses := c.uses
		if uses == nil {
			uses = []any{}
		}
		skipped := c.skipped
		if skipped == nil {
			skipped = []any{}
		}
		row := o(
			"name", c.name, "description", c.desc, "spec", "assets.cases, web.modules", "type", "manifest_case",
			"facet_name", c.facet, "valid", c.valid, "client_uses", uses, "skipped_modules", skipped,
			"manifest_cbor", hx(b), "manifest_length", len(b), "manifest_hash", hx(h33(b)),
			"asset_url", "/sparrow/assets/" + b64url(h33(b)),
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
	vs = append(vs, o(
		"name", "assets/reference/manifest-hash", "description", "A facet's sparrow.assets annotation: a byte string holding the hash of its manifest (assets.reference.manifest_reference).",
		"spec", "assets.reference", "type", "asset_reference",
		"annotation_cbor", hx(enc(chartsManifestHash())), "annotation_diag", diag(enc(chartsManifestHash())),
		"hash", hx(chartsManifestHash()), "expected_ok", true,
	))
	for _, bad := range []struct {
		name, desc string
		value      any
	}{
		{"assets/reference/text", "The hash as a text string: not a byte string.", "hash"},
		{"assets/reference/short-hash", "A byte string of 32 bytes: not the hash format.", cssAsset[:32]},
		{"assets/reference/wrong-alg", "A byte string of 33 bytes starting 0x02: not the hash format.", append([]byte{0x02}, cssAsset[:32]...)},
	} {
		vs = append(vs, o(
			"name", bad.name, "description", bad.desc + " A hub refuses the facet (assets.reference.malformed_reference).",
			"spec", "assets.reference", "type", "asset_reference",
			"annotation_cbor", hx(enc(bad.value)), "annotation_diag", diag(enc(bad.value)),
			"expected_ok", false,
		))
	}

	// Module ids against facet names (web.modules.module_ids).
	scope := []struct {
		facet, id, desc string
	}{
		{"acme.charts", "acme.charts.ui", "Starts with the facet name and a dot."},
		{"acme.charts", "acme.charts.ui.extra", "Deeper ids are fine."},
		{"acme.charts", "acme.charts", "Equal to the facet name: allowed (web.modules.module_ids)."},
		{"acme.charts", "acme.chartsx.ui", "Shares a string prefix but not the facet name followed by a dot."},
		{"acme.charts", "acme.notes.ui", "Another facet's name: a facet cannot ship modules under another facet's name."},
		{"acme.charts", "acme.charts.Ui", "Upper case: module ids follow the ASCII facet-name grammar."},
		{"acme.charts", "acme.charts.café", "Non-ASCII: module ids follow the ASCII facet-name grammar."},
		{"office/acme.charts", "acme.charts.ui", "Mounted facet: the '<link-id>/' prefix a hub added is ignored."},
		{"office/acme.charts", "acme.charts", "Mounted facet, id equal to the unprefixed name."},
		{"office/acme.charts", "office/acme.charts.ui", "Module ids never carry the prefix ('/' is outside the grammar)."},
	}
	for _, s := range scope {
		vs = append(vs, o(
			"name", "module-scope/"+strings.ReplaceAll(s.facet, "/", "_")+"/"+s.id, "description", s.desc,
			"spec", "web.modules.module_ids, hub.mounts", "type", "module_scope",
			"facet_name", s.facet, "module_id", s.id, "expected_valid", moduleInFacet(s.facet, s.id),
		))
	}
	facetAnn := map[string]any{"sparrow.assets": chartsManifestHash(), "web.apply": "Hijacked", "web.title": "Hijacked", "doc": "A facet's annotations."}
	vs = append(vs, o(
		"name", "module-scope/facet-web-keys", "description", "A facet's own annotations carry no web.* key a client honours: it ignores every web.* key in a facet (web.modules.no_facet_web_annotations, web.modules.other_web_keys), and reads web.apply and client configuration from top-level schema annotations only. Non-web keys are untouched.",
		"spec", "web.modules", "type", "facet_web_keys",
		"facet_annotations", tj(facetAnn), "honoured_web_keys", []any{}, "ignored_web_keys", []any{"web.apply", "web.title"},
	))
	return o("area", "assets", "vectors", vs)
}

// chartsManifestHash is the hash of the charts facet's manifest, what its
// sparrow.assets annotation names.
func chartsManifestHash() []byte { return h33(chartsManifestBytes) }
