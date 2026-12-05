package compat

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// SchemaVersion is the number of the release manifest format.
const SchemaVersion = 1

// Manifest is the release.json of one release of one component: its
// identity, the contracts it provides (each at one exact version) and the
// contracts it requires (each as a caret range).
type Manifest struct {
	Schema    uint64            `json:"schema"`
	Component string            `json:"component"`
	Version   string            `json:"version"`
	Commit    string            `json:"commit,omitempty"`
	Provides  map[string]string `json:"provides"`
	Requires  map[string]string `json:"requires"`
}

// ManifestError says which field of a manifest is missing or malformed.
type ManifestError struct {
	Field  string // "" for the document as a whole
	Reason string
}

func (e *ManifestError) Error() string {
	if e.Field == "" {
		return "release manifest: " + e.Reason
	}
	return "release manifest: field " + e.Field + ": " + e.Reason
}

func bad(field, reason string) error { return &ManifestError{Field: field, Reason: reason} }

func isComponentName(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
			return false
		}
	}
	return true
}

func isCommit(s string) bool {
	if len(s) != 40 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f') {
			return false
		}
	}
	return true
}

// Validate checks the manifest against the format: a known schema, a
// component name of lower case letters, digits and hyphens, a semver
// version, a commit of 40 lower case hexadecimal digits, provides values of
// exactly three numbers and requires values of the form ^X.Y.Z. It returns a
// *ManifestError naming the first field that fails, schema first.
func (m *Manifest) Validate() error {
	if m.Schema != SchemaVersion {
		return bad("schema", fmt.Sprintf("unknown schema %d", m.Schema))
	}
	if !isComponentName(m.Component) {
		return bad("component", "not lower case letters, digits and hyphens")
	}
	if _, err := ParseVersion(m.Version); err != nil || strings.HasPrefix(m.Version, "v") {
		return bad("version", "not a semver version without a leading v")
	}
	if !isCommit(m.Commit) {
		return bad("commit", "not 40 lower case hexadecimal digits")
	}
	if m.Provides == nil {
		return bad("provides", "missing")
	}
	if m.Requires == nil {
		return bad("requires", "missing")
	}
	for _, n := range sortedKeys(m.Provides) {
		if n == "" {
			return bad("provides", "empty contract name")
		}
		if _, err := ParseExact(m.Provides[n]); err != nil {
			return bad("provides."+n, "not a version of three numbers")
		}
	}
	for _, n := range sortedKeys(m.Requires) {
		if n == "" {
			return bad("requires", "empty contract name")
		}
		if _, err := ParseRange(m.Requires[n]); err != nil {
			return bad("requires."+n, "not a caret range ^X.Y.Z")
		}
	}
	return nil
}

func sortedKeys(m map[string]string) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// ParseManifest reads a release.json and validates it. An unknown field is
// ignored, and an unknown schema, a missing field or a malformed value is a
// *ManifestError naming the field.
func ParseManifest(data []byte) (*Manifest, error) {
	var top map[string]json.RawMessage
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&top); err != nil || top == nil {
		return nil, bad("", "not a JSON object")
	}
	if dec.More() {
		return nil, bad("", "not a JSON object")
	}
	raw, ok := top["schema"]
	if !ok {
		return nil, bad("schema", "missing")
	}
	var schema uint64
	if err := json.Unmarshal(raw, &schema); err != nil {
		return nil, bad("schema", "not a number")
	}
	if schema != SchemaVersion {
		return nil, bad("schema", fmt.Sprintf("unknown schema %d", schema))
	}
	m := &Manifest{Schema: schema}
	for _, f := range []struct {
		name string
		dst  *string
	}{{"component", &m.Component}, {"version", &m.Version}, {"commit", &m.Commit}} {
		raw, ok := top[f.name]
		if !ok {
			return nil, bad(f.name, "missing")
		}
		if err := json.Unmarshal(raw, f.dst); err != nil {
			return nil, bad(f.name, "not a string")
		}
	}
	for _, f := range []struct {
		name string
		dst  *map[string]string
	}{{"provides", &m.Provides}, {"requires", &m.Requires}} {
		raw, ok := top[f.name]
		if !ok {
			return nil, bad(f.name, "missing")
		}
		var vals map[string]json.RawMessage
		if err := json.Unmarshal(raw, &vals); err != nil || vals == nil {
			return nil, bad(f.name, "not an object")
		}
		out := make(map[string]string, len(vals))
		keys := make([]string, 0, len(vals))
		for k := range vals {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			var s string
			if err := json.Unmarshal(vals[k], &s); err != nil {
				return nil, bad(f.name+"."+k, "not a string")
			}
			out[k] = s
		}
		*f.dst = out
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return m, nil
}
