package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"strings"
)

// sparrow.web.modules: module entries, file hashes and module ids against facet names.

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

func fileHash(b []byte) []byte { return h33(b) }

func b64url(b []byte) string { return base64.RawURLEncoding.EncodeToString(b) }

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

type webModule struct {
	name, desc, id, version string
	deps                    []any
	extra                   map[string]any
}

var webModules = []webModule{
	{"module/acme-charts", "Module 'acme.charts.ui' of facet acme.charts, with a dependency, an asset and load.", "acme.charts.ui", "1.4.2", list("acme.core.boot"),
		map[string]any{"assets": []any{map[string]any{"path": "charts.css", "hash": fileHash(cssAsset)}}, "load": "lazy"}},
	{"module/acme-core", "Module 'acme.core.boot' with no dependencies, loaded eagerly.", "acme.core.boot", "3.1.0", nil, map[string]any{"load": "eager"}},
}

// entry is the module's web-module entry (sparrow.web.modules).
func (m webModule) entry() map[string]any {
	h := fileHash([]byte(moduleFile(m.id, m.version)))
	e := map[string]any{
		"id": m.id, "version": m.version, "hash": h, "url": "/sparrow/mods/" + b64url(h) + ".js",
		"deps": list(m.deps...), "hostApi": "^3.1",
	}
	for k, v := range m.extra {
		e[k] = v
	}
	return e
}

func webVectors() O {
	var vs []any
	for _, m := range webModules {
		file := moduleFile(m.id, m.version)
		vs = append(vs, o(
			"name", m.name, "description", m.desc, "spec", "web.modules", "type", "module",
			"file_utf8", file, "file_hash", hx(fileHash([]byte(file))),
			"entry", tj(m.entry()), "entry_cbor", hx(enc(m.entry())),
		))
	}
	vs = append(vs, o(
		"name", "file-hash/charts-css", "description", "Asset file hash in schema-hash format: 0x01 || SHA-256(file bytes).",
		"spec", "web.modules", "type", "file_hash", "file_utf8", string(cssAsset), "hash", hx(fileHash(cssAsset)),
	))

	// Module ids against facet names (sparrow.web.modules).
	scope := []struct {
		facet, id, desc string
	}{
		{"acme.charts", "acme.charts.ui", "Starts with the facet name and a dot."},
		{"acme.charts", "acme.charts.ui.extra", "Deeper ids are fine."},
		{"acme.charts", "acme.charts", "Equal to the facet name: allowed (sparrow.web.modules)."},
		{"acme.charts", "acme.chartsx.ui", "Shares a string prefix but not the facet name followed by a dot."},
		{"acme.charts", "acme.notes.ui", "Another facet's name: a facet cannot ship modules under another facet's name."},
		{"acme.charts", "acme.charts.Ui", "Upper case: module ids follow the ASCII facet-name grammar."},
		{"acme.charts", "acme.charts.café", "Non-ASCII: module ids follow the ASCII facet-name grammar."},
		{"hub-b/acme.charts", "acme.charts.ui", "Imported facet: the '<peer-id>/' prefix a hub added is ignored."},
		{"hub-b/acme.charts", "acme.charts", "Imported facet, id equal to the unprefixed name."},
		{"hub-b/acme.charts", "hub-b/acme.charts.ui", "Module ids never carry the prefix ('/' is outside the grammar)."},
		{"sparrow.web", "sparrow.web.core", "Facet 1 may ship modules named after it."},
	}
	for _, s := range scope {
		vs = append(vs, o(
			"name", "module-scope/"+strings.ReplaceAll(s.facet, "/", "_")+"/"+s.id, "description", s.desc,
			"spec", "web.modules, hub.federation", "type", "module_scope",
			"facet_name", s.facet, "module_id", s.id, "expected_valid", moduleInFacet(s.facet, s.id),
		))
	}
	facetAnn := map[string]any{"web.modules": []any{}, "web.apply": "hot", "web.title": "Hijacked", "doc": "A facet's annotations."}
	vs = append(vs, o(
		"name", "module-scope/facet-web-keys", "description", "A facet's own annotations may carry only web.modules; a client ignores any other web.* key in a facet, and reads web.apply and client configuration from top-level schema annotations only (sparrow.web.modules). Non-web keys are untouched.",
		"spec", "web.modules", "type", "facet_web_keys",
		"facet_annotations", tj(facetAnn), "honoured_web_keys", []any{"web.modules"}, "ignored_web_keys", []any{"web.apply", "web.title"},
	))
	return o("area", "web", "vectors", vs)
}
