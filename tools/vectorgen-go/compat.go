package main

import (
	"fmt"
	"strings"

	"github.com/fxamacker/cbor/v2"
)

// compat.json: the release manifest, the check, its messages and the
// finding of facets by name and range (specs: sparrow/spec/compat.heron).
// The tables are the canonical cases of the spec, transcribed here; the
// extra cases are marked as such.

// strMap is an ordered JSON object of strings, from key/value pairs.
func strMap(kvs ...string) O {
	out := O{}
	for i := 0; i < len(kvs); i += 2 {
		out = append(out, kv{kvs[i], kvs[i+1]})
	}
	return out
}

// prob is a problem as a vector states it.
func prob(contract, have, want, kind string) O {
	sev := "error"
	if kind == "older-minor" {
		sev = "warning"
	}
	return o("contract", contract, "have", have, "want", want, "kind", kind, "severity", sev)
}

func problems(ps ...O) []any {
	out := []any{}
	for _, p := range ps {
		out = append(out, p)
	}
	return out
}

const gizmoCommit = "4f1c9ab04f1c9ab04f1c9ab04f1c9ab04f1c9ab0"

func manifestJSON(fields ...string) string {
	return "{" + strings.Join(fields, ",") + "}"
}

func compatManifestVectors() []any {
	const sp = "compat.manifest"
	ok := func(name, desc, input string, expect O) any {
		return o("name", "compat/manifest/"+name, "description", desc, "spec", sp, "type", "manifest",
			"input", input, "expected_valid", true, "manifest", expect)
	}
	badm := func(name, desc, input, field string) any {
		return o("name", "compat/manifest/"+name, "description", desc, "spec", sp, "type", "manifest",
			"input", input, "expected_valid", false, "error_field", field)
	}
	f := func(k, v string) string { return fmt.Sprintf("%q:%s", k, v) }
	schema, comp, ver := f("schema", "1"), f("component", `"gizmo"`), f("version", `"0.4.0"`)
	commit := f("commit", `"`+gizmoCommit+`"`)
	prov := f("provides", `{"sparrow.host-api":"3.2.0"}`)
	req := f("requires", `{"acme.hosts":"^1.4.0","sparrow.protocol":"^2.0.0"}`)
	full := func(over map[string]string, drop ...string) string {
		fs := []string{}
		for _, p := range [][2]string{{"schema", schema}, {"component", comp}, {"version", ver}, {"commit", commit}, {"provides", prov}, {"requires", req}} {
			skip := false
			for _, d := range drop {
				skip = skip || d == p[0]
			}
			if skip {
				continue
			}
			if v, ok := over[p[0]]; ok {
				fs = append(fs, v)
			} else {
				fs = append(fs, p[1])
			}
		}
		return manifestJSON(fs...)
	}
	good := o("schema", 1, "component", "gizmo", "version", "0.4.0", "commit", gizmoCommit,
		"provides", strMap("sparrow.host-api", "3.2.0"),
		"requires", strMap("acme.hosts", "^1.4.0", "sparrow.protocol", "^2.0.0"))
	return []any{
		ok("valid", "The manifest of the spec's example.", full(nil), good),
		ok("valid-empty-maps", "provides and requires may be empty.", full(map[string]string{"provides": f("provides", "{}"), "requires": f("requires", "{}")}),
			o("schema", 1, "component", "gizmo", "version", "0.4.0", "commit", gizmoCommit, "provides", O{}, "requires", O{})),
		ok("valid-unknown-field", "A field the reader does not know is ignored.", full(map[string]string{"version": ver + "," + f("homepage", `"https://example.test"`)}), good),
		ok("valid-prerelease-version", "The version of the release may carry a pre-release part (a release candidate).",
			full(map[string]string{"version": f("version", `"1.0.0-rc.1"`)}),
			o("schema", 1, "component", "gizmo", "version", "1.0.0-rc.1", "commit", gizmoCommit,
				"provides", strMap("sparrow.host-api", "3.2.0"), "requires", strMap("acme.hosts", "^1.4.0", "sparrow.protocol", "^2.0.0"))),
		badm("unknown-schema", "An unknown schema is invalid, whatever else the manifest says.", full(map[string]string{"schema": f("schema", "2")}), "schema"),
		badm("schema-not-a-number", "A schema that is not a number is invalid.", full(map[string]string{"schema": f("schema", `"1"`)}), "schema"),
		badm("missing-schema", "A missing schema.", full(nil, "schema"), "schema"),
		badm("missing-component", "A missing component.", full(nil, "component"), "component"),
		badm("missing-version", "A missing version.", full(nil, "version"), "version"),
		badm("missing-commit", "A missing commit.", full(nil, "commit"), "commit"),
		badm("missing-provides", "A missing provides is invalid, even though it may be empty.", full(nil, "provides"), "provides"),
		badm("missing-requires", "A missing requires.", full(nil, "requires"), "requires"),
		badm("component-upper-case", "A component name is lower case.", full(map[string]string{"component": f("component", `"Gizmo"`)}), "component"),
		badm("component-empty", "A component name is not empty.", full(map[string]string{"component": f("component", `""`)}), "component"),
		badm("component-not-a-string", "A component that is not a string.", full(map[string]string{"component": f("component", "7")}), "component"),
		badm("version-leading-v", "The version has no leading v.", full(map[string]string{"version": f("version", `"v0.4.0"`)}), "version"),
		badm("version-two-numbers", "The version has three numbers.", full(map[string]string{"version": f("version", `"0.4"`)}), "version"),
		badm("commit-short", "A commit has 40 digits.", full(map[string]string{"commit": f("commit", `"4f1c9ab"`)}), "commit"),
		badm("commit-upper-case", "A commit is lower case.", full(map[string]string{"commit": f("commit", `"`+strings.ToUpper(gizmoCommit)+`"`)}), "commit"),
		badm("provides-range", "A provides value is one exact version, not a range.", full(map[string]string{"provides": f("provides", `{"sparrow.host-api":"^3.2.0"}`)}), "provides.sparrow.host-api"),
		badm("provides-prerelease", "A provides value has no pre-release part.", full(map[string]string{"provides": f("provides", `{"acme.hosts":"1.4.0-rc.1"}`)}), "provides.acme.hosts"),
		badm("provides-two-numbers", "A provides value has three numbers.", full(map[string]string{"provides": f("provides", `{"acme.hosts":"1.4"}`)}), "provides.acme.hosts"),
		badm("provides-not-a-string", "A provides value that is a number.", full(map[string]string{"provides": f("provides", `{"acme.hosts":1}`)}), "provides.acme.hosts"),
		badm("provides-not-an-object", "provides that is a list.", full(map[string]string{"provides": f("provides", `["acme.hosts"]`)}), "provides"),
		badm("requires-exact", "A requires value is a caret range, not an exact version.", full(map[string]string{"requires": f("requires", `{"acme.hosts":"1.4.0"}`)}), "requires.acme.hosts"),
		badm("requires-tilde", "A requires value is a caret range, not a tilde range.", full(map[string]string{"requires": f("requires", `{"acme.hosts":"~1.4.0"}`)}), "requires.acme.hosts"),
		badm("requires-two-numbers", "A requires value has three numbers.", full(map[string]string{"requires": f("requires", `{"acme.hosts":"^1.4"}`)}), "requires.acme.hosts"),
		badm("requires-prerelease", "A requires value has no pre-release part.", full(map[string]string{"requires": f("requires", `{"acme.hosts":"^1.4.0-rc.1"}`)}), "requires.acme.hosts"),
		badm("requires-first-bad-by-name", "The first malformed value by the byte order of the contract names is named.",
			full(map[string]string{"requires": f("requires", `{"acme.hosts":"x","acme.agents":"y"}`)}), "requires.acme.agents"),
		badm("not-an-object", "A document that is not an object.", `[1]`, ""),
		badm("not-json", "A document that is not JSON.", `{"schema":`, ""),
	}
}

func compatCheckVectors() []any {
	const sp = "compat.check.cases"
	var vs []any
	add := func(name string, req, prov O, ps ...O) {
		vs = append(vs, o("name", "compat/check/"+name, "description", "The component gizmo requires "+fmt.Sprint(len(req))+" contract(s); see the spec's table.", "spec", sp, "type", "check",
			"requires", req, "provides", prov, "problems", problems(ps...)))
	}
	r14 := strMap("acme.hosts", "^1.4.0")
	add("same-version", r14, strMap("acme.hosts", "1.4.0"))
	add("newer-patch", r14, strMap("acme.hosts", "1.4.7"))
	add("newer-minor", r14, strMap("acme.hosts", "1.5.0"))
	add("older-minor", r14, strMap("acme.hosts", "1.3.9"), prob("acme.hosts", "1.3.9", "^1.4.0", "older-minor"))
	add("older-patch", strMap("acme.hosts", "^1.4.2"), strMap("acme.hosts", "1.4.1"), prob("acme.hosts", "1.4.1", "^1.4.2", "older-minor"))
	add("newer-major", r14, strMap("acme.hosts", "2.0.0"), prob("acme.hosts", "2.0.0", "^1.4.0", "newer-major"))
	add("older-major", r14, strMap("acme.hosts", "0.9.0"), prob("acme.hosts", "0.9.0", "^1.4.0", "older-major"))
	add("missing-nothing", r14, O{}, prob("acme.hosts", "", "^1.4.0", "missing"))
	add("missing-other-name", r14, strMap("acme.other", "1.4.0"), prob("acme.hosts", "", "^1.4.0", "missing"))
	r03 := strMap("acme.hosts", "^0.3.0")
	add("zero-major-newer-minor", r03, strMap("acme.hosts", "0.4.0"))
	add("zero-major-older-minor", r03, strMap("acme.hosts", "0.2.0"), prob("acme.hosts", "0.2.0", "^0.3.0", "older-minor"))
	add("zero-major-newer-major", r03, strMap("acme.hosts", "1.0.0"), prob("acme.hosts", "1.0.0", "^0.3.0", "newer-major"))
	add("requires-nothing", O{}, strMap("acme.hosts", "1.4.0"))
	two := strMap("acme.hosts", "^1.4.0", "acme.agents", "^2.0.0")
	add("two-fine", two, strMap("acme.hosts", "1.4.0", "acme.agents", "2.1.0", "acme.extra", "3.0.0"))
	add("two-ordered-by-name", two, strMap("acme.hosts", "1.3.0", "acme.agents", "3.0.0"),
		prob("acme.agents", "3.0.0", "^2.0.0", "newer-major"), prob("acme.hosts", "1.3.0", "^1.4.0", "older-minor"))
	add("two-missing-ordered-by-name", two, O{},
		prob("acme.agents", "", "^2.0.0", "missing"), prob("acme.hosts", "", "^1.4.0", "missing"))
	// Extra cases, beyond the spec's tables.
	add("extra-prerelease-below-minimum", r14, strMap("acme.hosts", "1.4.0-rc.1"), prob("acme.hosts", "1.4.0-rc.1", "^1.4.0", "older-minor"))
	add("extra-prerelease-above-minimum", r14, strMap("acme.hosts", "1.5.0-rc.1"))
	add("extra-prerelease-newer-major", r14, strMap("acme.hosts", "2.0.0-rc.1"), prob("acme.hosts", "2.0.0-rc.1", "^1.4.0", "newer-major"))
	add("extra-byte-order", strMap("b.x", "^1.0.0", "B.x", "^1.0.0", "a.x", "^1.0.0", "a-x", "^1.0.0", "a.y", "^1.0.0"), O{},
		prob("B.x", "", "^1.0.0", "missing"), prob("a-x", "", "^1.0.0", "missing"), prob("a.x", "", "^1.0.0", "missing"),
		prob("a.y", "", "^1.0.0", "missing"), prob("b.x", "", "^1.0.0", "missing"))
	add("extra-large-numbers", strMap("acme.hosts", "^1.4.0"), strMap("acme.hosts", "1.12345678901.0"))
	return vs
}

func compatMessageVectors() []any {
	const sp = "compat.check.messages.message_cases"
	var vs []any
	msg := func(name, contract, kind, have, want, provider, want_msg string) {
		vs = append(vs, o("name", "compat/message/"+name, "description", "The message of one problem, as gizmo 0.4.0 words it.", "spec", sp, "type", "message",
			"component", "gizmo", "version", "0.4.0", "contract", contract, "kind", kind, "have", have, "want", want, "provider", provider, "message", want_msg))
	}
	msg("newer-major", "acme.hosts", "newer-major", "2.0.0", "^1.4.0", "", "Acme serves acme.hosts 2.0.0, and Gizmo 0.4.0 needs ^1.4.0. Update Gizmo.")
	msg("older-major", "acme.hosts", "older-major", "0.9.0", "^1.4.0", "", "Acme serves acme.hosts 0.9.0, and Gizmo 0.4.0 needs ^1.4.0. Upgrade Acme.")
	msg("older-minor", "acme.hosts", "older-minor", "1.3.0", "^1.4.0", "", "Acme serves acme.hosts 1.3.0, older than the 1.4.0 Gizmo 0.4.0 is built for, so some actions are unavailable. Upgrade Acme.")
	msg("missing", "acme.hosts", "missing", "", "^1.4.0", "", "Acme serves no acme.hosts, and Gizmo 0.4.0 needs ^1.4.0.")
	msg("sparrow-protocol-newer-major", "sparrow.protocol", "newer-major", "3.0.0", "^2.0.0", "", "The hub serves sparrow.protocol 3.0.0, and Gizmo 0.4.0 needs ^2.0.0. Update Gizmo.")
	msg("sparrow-host-api-older-major", "sparrow.host-api", "older-major", "2.0.0", "^3.0.0", "", "The hub serves sparrow.host-api 2.0.0, and Gizmo 0.4.0 needs ^3.0.0. Upgrade the hub.")
	// Extra cases: the hub as a provider in the other messages, and a provider the manifest names.
	msg("extra-sparrow-older-minor", "sparrow.host-api", "older-minor", "3.0.0", "^3.1.0", "", "The hub serves sparrow.host-api 3.0.0, older than the 3.1.0 Gizmo 0.4.0 is built for, so some actions are unavailable. Upgrade the hub.")
	msg("extra-sparrow-missing", "sparrow.host-api", "missing", "", "^3.1.0", "", "The hub serves no sparrow.host-api, and Gizmo 0.4.0 needs ^3.1.0.")
	msg("extra-provider-named", "acme.hosts", "older-major", "0.9.0", "^1.4.0", "relay", "Relay serves acme.hosts 0.9.0, and Gizmo 0.4.0 needs ^1.4.0. Upgrade Relay.")
	msg("extra-provider-named-sparrow", "sparrow.protocol", "older-major", "1.0.0", "^2.0.0", "sparrow", "Sparrow serves sparrow.protocol 1.0.0, and Gizmo 0.4.0 needs ^2.0.0. Upgrade Sparrow.")

	goaway := func(name string, versions, offered []int, m string) {
		vs = append(vs, o("name", "compat/message/"+name, "description", "A GoAway(unsupported_version) at Hello, worded for a person.", "spec", sp, "type", "protocol-message",
			"component", "gizmo", "version", "0.4.0", "versions", versions, "offered", offered, "message", m))
	}
	goaway("goaway-upgrade-hub", []int{1}, []int{2}, "The hub speaks Sparrow protocol 1, and Gizmo 0.4.0 speaks 2. Upgrade the hub.")
	goaway("goaway-update-client", []int{3}, []int{1, 2}, "The hub speaks Sparrow protocol 3, and Gizmo 0.4.0 speaks 2. Update Gizmo.")
	goaway("extra-goaway-hub-in-between", []int{2}, []int{1, 3}, "The hub speaks Sparrow protocol 2, and Gizmo 0.4.0 speaks 3. Update Gizmo.")
	goaway("extra-goaway-highest-of-several", []int{1, 2}, []int{3, 4}, "The hub speaks Sparrow protocol 2, and Gizmo 0.4.0 speaks 4. Upgrade the hub.")
	vs = append(vs, o("name", "compat/message/host-api-426", "description", "A 426 of /connect, worded for a person.", "spec", sp, "type", "host-api-message",
		"component", "gizmo", "version", "0.4.0", "min", "3.1.0", "have", "3.0.0", "message", "The hub needs host API 3.1.0, and Gizmo 0.4.0 has 3.0.0. Update Gizmo."))
	return vs
}

// annotationCBOR is the sparrow.interfaces annotation: interface hash to
// [name, version].
func annotationCBOR(entries [][]any) []byte {
	m := map[cbor.ByteString][]string{}
	for _, e := range entries {
		m[cbor.ByteString(e[0].([]byte))] = []string{e[1].(string), e[2].(string)}
	}
	return enc(m)
}

func annotationJSON(entries [][]any) []any {
	out := []any{}
	for _, e := range entries {
		out = append(out, []any{hx(e[0].([]byte)), e[1], e[2]})
	}
	return out
}

// agentsDoc is a made-up interface document by name and version; the
// version changes its hash.
func agentsDoc(name, version string) []byte {
	return ifaceHash(ifaceDoc(name, version, nil, list(service(0, "Agents", list(method(0, "list", tUnit, tBytes, nil, 0, nil)), nil)), nil))
}

func compatProvidesVectors() []any {
	const sp = "compat.check.provides_from_schema"
	var vs []any
	add := func(name, desc string, provides O, entries ...[3]string) {
		var es [][]any
		for i, e := range entries {
			es = append(es, []any{agentsDoc(e[0], e[1]+"#"+fmt.Sprint(i)), e[0], e[1]})
		}
		vs = append(vs, o("name", "compat/provides/"+name, "description", desc, "spec", sp, "type", "provides",
			"entries", annotationJSON(es), "annotation_cbor", hx(annotationCBOR(es)), "provides", provides))
	}
	add("one-each", "Each name with its version.", strMap("acme.agents", "1.4.0", "acme.hosts", "1.0.0"),
		[3]string{"acme.agents", "1.4.0"}, [3]string{"acme.hosts", "1.0.0"})
	add("highest-of-several", "The highest version of a name, whatever the order.", strMap("acme.agents", "1.5.0"),
		[3]string{"acme.agents", "1.4.0"}, [3]string{"acme.agents", "1.5.0"}, [3]string{"acme.agents", "1.3.0"})
	add("highest-across-majors", "The highest version of a name across majors.", strMap("acme.agents", "2.0.0"),
		[3]string{"acme.agents", "1.5.0"}, [3]string{"acme.agents", "2.0.0"}, [3]string{"acme.agents", "0.9.0"})
	add("numeric-not-lexical", "Versions compare as numbers: 1.10.0 is above 1.9.0.", strMap("acme.agents", "1.10.0"),
		[3]string{"acme.agents", "1.9.0"}, [3]string{"acme.agents", "1.10.0"})
	add("prerelease-precedence", "A release is above its pre-releases, and pre-releases compare by their identifiers.", strMap("acme.agents", "1.5.0", "acme.hosts", "1.0.0-rc.10"),
		[3]string{"acme.agents", "1.5.0-rc.2"}, [3]string{"acme.agents", "1.5.0"}, [3]string{"acme.agents", "1.5.0-rc.11"},
		[3]string{"acme.hosts", "1.0.0-rc.9"}, [3]string{"acme.hosts", "1.0.0-rc.10"}, [3]string{"acme.hosts", "1.0.0-beta.99"})
	add("none", "No entry gives no contract.", O{})
	return vs
}

func compatFacetVectors() []any {
	const sp = "compat.facets.cases"
	const want = "^1.4.0"
	type fc struct {
		id   int
		name string
		ver  string
		note string // "" annotated, "bare" not annotated
	}
	var vs []any
	add := func(name, desc string, known []fc, facets []fc, matches []int, ps ...O) {
		kn := []any{}
		for _, k := range known {
			kn = append(kn, o("hash", hx(agentsDoc(k.name, k.ver)), "name", k.name, "version", k.ver))
		}
		fs := []any{}
		var entries [][]any
		seen := map[string]bool{}
		for _, f := range facets {
			h := agentsDoc(f.name, f.ver)
			fs = append(fs, o("id", f.id, "implements", hx(h)))
			if f.note != "bare" && !seen[hx(h)] {
				seen[hx(h)] = true
				entries = append(entries, []any{h, f.name, f.ver})
			}
		}
		v := o("name", "compat/facets/"+name, "description", desc, "spec", sp, "type", "facets",
			"wants", "acme.agents", "range", want, "known", kn, "facets", fs)
		if len(entries) > 0 {
			v = append(v, kv{"annotation", annotationJSON(entries)}, kv{"annotation_cbor", hx(annotationCBOR(entries))})
		}
		ms := []any{}
		for _, m := range matches {
			ms = append(ms, m)
		}
		v = append(v, kv{"matches", ms}, kv{"problems", problems(ps...)})
		vs = append(vs, v)
	}
	known := []fc{{0, "acme.agents", "1.4.0", ""}}
	ag := func(id int, ver string) fc { return fc{id, "acme.agents", ver, ""} }
	p := func(have, kind string) O { return prob("acme.agents", have, want, kind) }
	add("known", "The facet implements the document the client ships.", known, []fc{ag(16, "1.4.0")}, []int{16})
	add("one-minor-newer", "One minor newer, an unknown hash that the hub annotated: matched by the hub's [name, version].", known, []fc{ag(16, "1.5.0")}, []int{16})
	add("one-minor-older", "One minor older: matched, with the older-minor warning.", known, []fc{ag(16, "1.3.0")}, []int{16}, p("1.3.0", "older-minor"))
	add("one-major-newer", "One major away: not matched, reported as newer-major.", known, []fc{ag(16, "2.0.0")}, nil, p("2.0.0", "newer-major"))
	add("one-major-older", "An older major: not matched, reported as older-major.", known, []fc{ag(16, "0.9.0")}, nil, p("0.9.0", "older-major"))
	add("unannotated-hash", "A hash that is nobody's known document and has no annotation entry has no name: missing.", known, []fc{{16, "acme.agents", "1.5.0", "bare"}}, nil, p("", "missing"))
	add("other-interface", "A facet of another interface.", known, []fc{{16, "acme.other", "1.4.0", ""}}, nil, p("", "missing"))
	add("no-facets", "A schema with no facet.", known, nil, nil, p("", "missing"))
	add("two-meeting", "Two candidates in the range: both match, in facet ID order.", known, []fc{ag(16, "1.4.0"), ag(17, "1.5.0")}, []int{16, 17})
	add("older-beside-meeting", "A lower candidate beside one that meets the minimum is no problem.", known, []fc{ag(16, "1.3.0"), ag(17, "1.5.0")}, []int{16, 17})
	add("meeting-and-newer-major", "A usable facet and one of a newer major: the other major is still reported.", known, []fc{ag(16, "1.4.0"), ag(17, "2.0.0")}, []int{16}, p("2.0.0", "newer-major"))
	add("older-and-newer-major", "Every candidate of the major is below the minimum, and another of a newer major.", known, []fc{ag(16, "1.3.0"), ag(17, "2.0.0")}, []int{16}, p("1.3.0", "older-minor"), p("2.0.0", "newer-major"))
	// Extra cases, beyond the spec's table.
	add("extra-all-below-highest-reported", "Every candidate below the minimum: one older-minor problem, for the highest of them.", known, []fc{ag(16, "1.2.0"), ag(17, "1.3.0"), ag(18, "1.1.0")}, []int{16, 17, 18}, p("1.3.0", "older-minor"))
	add("extra-matches-by-facet-id", "The matches are ordered by facet ID, not by version.", known, []fc{ag(16, "1.6.0"), ag(17, "1.4.0"), ag(18, "1.5.0")}, []int{16, 17, 18})
	add("extra-other-majors-by-facet-id", "Other majors are reported once for each version, in the order of the lowest facet ID that has the version.", known,
		[]fc{ag(16, "3.0.0"), ag(17, "0.9.0"), ag(18, "3.0.0"), ag(19, "2.0.0")}, nil, p("3.0.0", "newer-major"), p("0.9.0", "older-major"), p("2.0.0", "newer-major"))
	add("extra-known-first", "A hash that the client knows is taken as its known document, though the hub's annotation names it otherwise.",
		known, []fc{{16, "acme.agents", "1.4.0", "bare"}}, []int{16}) // refined below
	// The last case needs an annotation that disagrees with the known document.
	last := vs[len(vs)-1].(O)
	vs = vs[:len(vs)-1]
	h := agentsDoc("acme.agents", "1.4.0")
	ents := [][]any{{h, "acme.other", "1.4.0"}}
	for i := range last {
		if last[i].k == "facets" {
			last[i].v = []any{o("id", 16, "implements", hx(h))}
		}
	}
	last = append(last[:len(last)-2], kv{"annotation", annotationJSON(ents)}, kv{"annotation_cbor", hx(annotationCBOR(ents))}, kv{"matches", []any{16}}, kv{"problems", problems()})
	vs = append(vs, last)
	add("extra-known-other-name", "A hash that the client knows under another name is not a candidate, whatever the annotation says.",
		[]fc{{0, "acme.other", "1.4.0", ""}}, []fc{{16, "acme.other", "1.4.0", ""}}, nil, p("", "missing"))
	return vs
}

func compatVectors() O {
	vs := compatManifestVectors()
	vs = append(vs, compatCheckVectors()...)
	vs = append(vs, compatMessageVectors()...)
	vs = append(vs, compatProvidesVectors()...)
	vs = append(vs, compatFacetVectors()...)
	return o("area", "compat", "vectors", vs)
}
