package web

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"math"
	"path"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/names"
	"github.com/aiviarium/sparrow/go/schema"
)

// Annotation keys of the Web Profile (sparrow.web.modules).
const (
	AnnModules = "web.modules" // a facet's own client modules
	AnnApply   = "web.apply"   // top level: "hot", "reload" or "prompt"
)

// FileHash is the hash of a module or asset file in schema-hash format:
// 0x01 || SHA-256 (sparrow.web.modules).
func FileHash(data []byte) []byte {
	s := sha256.Sum256(data)
	return append([]byte{0x01}, s[:]...)
}

// Asset is one entry of a web-module's assets.
type Asset struct {
	Path string
	Hash []byte
}

// Entry is a web-module entry (sparrow.web.modules).
type Entry struct {
	// Facet is the name of the facet that ships it, as listed.
	Facet   string
	ID      string
	Version string
	// Hash of the module file.
	Hash    []byte
	URL     string
	Deps    []string
	HostAPI string
	Assets  []Asset
	Load    string // "eager" (default) or "lazy"
}

// DecodeEntry decodes and checks one web-module map: required fields with
// their types, a semver version, a hash in schema-hash format, deps that
// are module ids, a hostApi semver range, assets and load. Other keys are
// skipped.
func DecodeEntry(raw []byte) (*Entry, error) {
	if err := cbor.Validate(raw, cbor.Options{}); err != nil {
		return nil, err
	}
	d := cbor.NewDecoder(raw)
	n, err := d.MapHead()
	if err != nil {
		return nil, errors.New("web: a web-module entry is a map")
	}
	e := &Entry{Load: "eager"}
	seen := map[string]bool{}
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return nil, errors.New("web: web-module keys are text")
		}
		seen[k] = true
		switch k {
		case "id":
			e.ID, err = d.Text()
		case "version":
			e.Version, err = d.Text()
		case "hash":
			e.Hash, err = d.Bytes()
		case "url":
			e.URL, err = d.Text()
		case "hostApi":
			e.HostAPI, err = d.Text()
		case "deps":
			var m int
			if m, err = d.ArrayHead(); err == nil {
				e.Deps = []string{}
				for j := 0; j < m && err == nil; j++ {
					var s string
					if s, err = d.Text(); err == nil && !names.IsModuleID(s) {
						err = errors.New("not a module id")
					}
					e.Deps = append(e.Deps, s)
				}
			}
			if err != nil {
				return nil, fmt.Errorf("web: module %s: deps must be a list of module ids", e.ID)
			}
		case "assets":
			var m int
			if m, err = d.ArrayHead(); err != nil {
				return nil, fmt.Errorf("web: module %s: assets must be a list", e.ID)
			}
			for j := 0; j < m; j++ {
				a, err := decodeAsset(d)
				if err != nil {
					return nil, fmt.Errorf("web: module %s: asset %d: %v", e.ID, j, err)
				}
				e.Assets = append(e.Assets, a)
			}
		case "load":
			e.Load, err = d.Text()
			if err == nil && e.Load != "eager" && e.Load != "lazy" {
				return nil, fmt.Errorf("web: module %s: load must be \"eager\" or \"lazy\"", e.ID)
			}
		default:
			err = d.Skip()
		}
		if err != nil {
			return nil, fmt.Errorf("web: module %s: %s: %v", e.ID, k, err)
		}
	}
	for _, k := range []string{"id", "version", "hash", "url", "deps", "hostApi"} {
		if !seen[k] {
			return nil, fmt.Errorf("web: module %s: %s is missing", e.ID, k)
		}
	}
	if !names.IsModuleID(e.ID) {
		return nil, fmt.Errorf("web: module id %q does not follow the module-id grammar", e.ID)
	}
	if _, err := ParseVersion(e.Version); err != nil {
		return nil, fmt.Errorf("web: module %s: %v", e.ID, err)
	}
	if len(e.Hash) != 33 || e.Hash[0] != 0x01 {
		return nil, fmt.Errorf("web: module %s: hash must be 0x01 || SHA-256", e.ID)
	}
	if _, err := ParseRange(e.HostAPI); err != nil {
		return nil, fmt.Errorf("web: module %s: hostApi: %v", e.ID, err)
	}
	return e, nil
}

func decodeAsset(d *cbor.Decoder) (Asset, error) {
	var a Asset
	n, err := d.MapHead()
	if err != nil {
		return a, errors.New("want {path, hash}")
	}
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return a, err
		}
		switch k {
		case "path":
			a.Path, err = d.Text()
		case "hash":
			a.Hash, err = d.Bytes()
		default:
			err = d.Skip()
		}
		if err != nil {
			return a, err
		}
	}
	if a.Path == "" || len(a.Hash) != 33 || a.Hash[0] != 0x01 {
		return a, errors.New("an asset has a path and a hash in schema-hash format")
	}
	return a, nil
}

// FacetEntries decodes a facet's web.modules annotation. Every module id
// must equal the facet's name or start with it and a dot, ignoring a
// <peer-id>/ prefix (sparrow.web.modules).
func FacetEntries(f *schema.Facet) ([]*Entry, error) {
	raw, ok := f.Annotations[AnnModules]
	if !ok {
		return nil, nil
	}
	d := cbor.NewDecoder(raw)
	n, err := d.ArrayHead()
	if err != nil {
		return nil, fmt.Errorf("web: facet %s: web.modules must be a list of web-module entries", f.Name)
	}
	out := make([]*Entry, 0, n)
	for i := 0; i < n; i++ {
		r, err := d.Raw()
		if err != nil {
			return nil, err
		}
		e, err := DecodeEntry(r)
		if err != nil {
			return nil, fmt.Errorf("web: facet %s: module %d: %v", f.Name, i, err)
		}
		if !names.ModuleInFacet(f.Name, e.ID) {
			return nil, fmt.Errorf("web: facet %s may not ship module %q (sparrow.web.modules)", f.Name, e.ID)
		}
		e.Facet = f.Name
		out = append(out, e)
	}
	return out, nil
}

// CheckFacet is the hub's check of a node's facet (sparrow.web.modules): a web.modules
// annotation, if present, is a list of well-formed web-module entries in
// the facet's scope.
func CheckFacet(f *schema.Facet) error {
	_, err := FacetEntries(f)
	return err
}

// Rejection is a module a client does not load, with the reason it sends
// in moduleRejected (sparrow.web.modules).
type Rejection struct {
	Facet, ID, Version, Reason string
}

// SchemaEntries gathers the modules of every facet of a schema (sparrow.web.modules).
// A facet whose web.modules is malformed or out of scope contributes
// nothing and is reported.
func SchemaEntries(sc *schema.Schema) ([]*Entry, []Rejection) {
	var out []*Entry
	var rej []Rejection
	for i := range sc.Facets {
		es, err := FacetEntries(&sc.Facets[i])
		if err != nil {
			rej = append(rej, Rejection{Facet: sc.Facets[i].Name, Reason: "invalid_modules: " + err.Error()})
			continue
		}
		out = append(out, es...)
	}
	return out, rej
}

// FileRef is a file a schema's modules reference: a module or an asset.
type FileRef struct {
	Hash  []byte
	Ext   string // the extension of its URL or path, without the dot
	Entry *Entry
}

// Files returns every module and asset file of the entries, by hash.
func Files(es []*Entry) []FileRef {
	var out []FileRef
	for _, e := range es {
		ext := strings.TrimPrefix(path.Ext(e.URL), ".")
		if ext == "" {
			ext = "js"
		}
		out = append(out, FileRef{Hash: e.Hash, Ext: ext, Entry: e})
		for _, a := range e.Assets {
			out = append(out, FileRef{Hash: a.Hash, Ext: strings.TrimPrefix(path.Ext(a.Path), "."), Entry: e})
		}
	}
	return out
}

// FindFile looks a hash up among the files of the entries.
func FindFile(es []*Entry, hash []byte) (FileRef, bool) {
	for _, f := range Files(es) {
		if bytes.Equal(f.Hash, hash) {
			return f, true
		}
	}
	return FileRef{}, false
}

// ---------------------------------------------------------------------------
// The hub's Web Profile configuration
// ---------------------------------------------------------------------------

// ParseTopLevel checks the value of the reference hub's document extension
// ref.web: a CBOR map from top-level schema annotation keys, each starting
// with "web.", to their values (sparrow.web.modules). web.apply is one of
// "hot", "reload" and "prompt"; other web.* keys are client configuration
// and any valid CBOR.
func ParseTopLevel(b []byte) (schema.Annotations, error) {
	if err := cbor.Validate(b, cbor.Options{}); err != nil {
		return nil, err
	}
	d := cbor.NewDecoder(b)
	n, err := d.MapHead()
	if err != nil {
		return nil, errors.New("ref.web is a map of web.* annotations")
	}
	out := schema.Annotations{}
	for i := 0; i < n; i++ {
		k, err := d.Text()
		if err != nil {
			return nil, errors.New("ref.web keys are text")
		}
		raw, err := d.Raw()
		if err != nil {
			return nil, err
		}
		if !strings.HasPrefix(k, "web.") || k == AnnModules {
			return nil, fmt.Errorf("ref.web: %q is not a top-level web.* annotation", k)
		}
		if k == AnnApply {
			s, err := cbor.NewDecoder(raw).Text()
			if err != nil || (s != "hot" && s != "reload" && s != "prompt") {
				return nil, errors.New(`web.apply is "hot", "reload" or "prompt"`)
			}
		}
		out[k] = raw
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// Semver ranges (the hostApi field)
// ---------------------------------------------------------------------------

// Range is a semver range as used in hostApi: comparators (=, >, >=, <,
// <=, ^, ~ and bare versions, partial ones allowed, x and * wildcards)
// joined by spaces (all must hold) and "||" (any set may hold).
type Range struct{ sets [][]comparator }

type comparator struct {
	op string
	v  Version
}

// ParseRange parses a hostApi range such as "^3.1".
func ParseRange(s string) (*Range, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, errors.New("empty range")
	}
	r := &Range{}
	for _, alt := range strings.Split(s, "||") {
		var set []comparator
		for _, f := range strings.Fields(alt) {
			cs, err := parseComparator(f)
			if err != nil {
				return nil, err
			}
			set = append(set, cs...)
		}
		if len(set) == 0 {
			return nil, fmt.Errorf("empty alternative in %q", s)
		}
		r.sets = append(r.sets, set)
	}
	return r, nil
}

// partial parses "3", "3.1", "3.1.4", "3.x", "*" into a version and the
// number of parts given.
func partial(s string) (Version, int, error) {
	var v Version
	if s == "*" || s == "x" || s == "X" {
		return v, 0, nil
	}
	core, pre, hasPre := strings.Cut(s, "-")
	parts := strings.Split(core, ".")
	if len(parts) > 3 {
		return v, 0, fmt.Errorf("bad version %q", s)
	}
	nums := []*uint64{&v.Major, &v.Minor, &v.Patch}
	given := 0
	for i, p := range parts {
		if p == "x" || p == "X" || p == "*" {
			break
		}
		n, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return v, 0, fmt.Errorf("bad version %q", s)
		}
		*nums[i] = n
		given++
	}
	if hasPre {
		if given != 3 {
			return v, 0, fmt.Errorf("bad version %q", s)
		}
		full, err := ParseVersion(core + "-" + pre)
		if err != nil {
			return v, 0, err
		}
		return full, 3, nil
	}
	return v, given, nil
}

// bump returns the lowest version above every version that keeps the
// parts before part: 3.1 bumped at part 1 is 3.2.0. ok is false when that
// part is already the largest number, and no version is above them.
func bump(v Version, part int) (_ Version, ok bool) {
	switch part {
	case 0:
		return Version{Major: v.Major + 1}, v.Major != math.MaxUint64
	case 1:
		return Version{Major: v.Major, Minor: v.Minor + 1}, v.Minor != math.MaxUint64
	}
	return Version{Major: v.Major, Minor: v.Minor, Patch: v.Patch + 1}, v.Patch != math.MaxUint64
}

func parseComparator(f string) ([]comparator, error) {
	op := ""
	for _, p := range []string{">=", "<=", ">", "<", "=", "^", "~"} {
		if strings.HasPrefix(f, p) {
			op, f = p, f[len(p):]
			break
		}
	}
	v, given, err := partial(f)
	if err != nil {
		return nil, err
	}
	lower := func(v Version) comparator { return comparator{">=", v} }
	// between is v up to (not including) v bumped at part: no upper bound
	// when the bump overflows.
	between := func(v Version, part int) []comparator {
		if u, ok := bump(v, part); ok {
			return []comparator{lower(v), {"<", u}}
		}
		return []comparator{lower(v)}
	}
	switch op {
	case "", "=":
		if given == 0 {
			return []comparator{{">=", Version{}}}, nil
		}
		if given == 3 {
			return []comparator{{"=", v}}, nil
		}
		return between(v, given-1), nil
	case "^":
		if given == 0 {
			return []comparator{{">=", Version{}}}, nil
		}
		// The first non-zero part given is fixed.
		switch {
		case v.Major > 0 || given == 1:
			return between(v, 0), nil
		case v.Minor > 0 || given == 2:
			return between(v, 1), nil
		}
		return between(v, 2), nil
	case "~":
		if given == 0 {
			return []comparator{{">=", Version{}}}, nil
		}
		if given == 1 {
			return between(v, 0), nil
		}
		return between(v, 1), nil
	case ">=", "<":
		return []comparator{{op, v}}, nil
	case ">":
		if given < 3 && given > 0 {
			if u, ok := bump(v, given-1); ok {
				return []comparator{{">=", u}}, nil
			}
			max := Version{Major: math.MaxUint64, Minor: math.MaxUint64, Patch: math.MaxUint64}
			return []comparator{{">", max}}, nil // nothing is above
		}
		return []comparator{{">", v}}, nil
	case "<=":
		if given < 3 && given > 0 {
			if u, ok := bump(v, given-1); ok {
				return []comparator{{"<", u}}, nil
			}
			return []comparator{{">=", Version{}}}, nil // everything is below
		}
		return []comparator{{"<=", v}}, nil
	}
	return nil, fmt.Errorf("bad comparator %q", f)
}

// Contains reports whether a version satisfies the range. A pre-release
// version only satisfies comparators that name a pre-release of the same
// MAJOR.MINOR.PATCH, as in common semver range semantics.
func (r *Range) Contains(version string) bool {
	v, err := ParseVersion(version)
	if err != nil {
		return false
	}
	for _, set := range r.sets {
		ok := true
		preAllowed := len(v.Pre) == 0
		for _, c := range set {
			k := v.Compare(c.v)
			switch c.op {
			case "=":
				ok = ok && k == 0
			case ">":
				ok = ok && k > 0
			case ">=":
				ok = ok && k >= 0
			case "<":
				ok = ok && k < 0
			case "<=":
				ok = ok && k <= 0
			}
			if len(c.v.Pre) > 0 && c.v.Major == v.Major && c.v.Minor == v.Minor && c.v.Patch == v.Patch {
				preAllowed = true
			}
		}
		if ok && preAllowed {
			return true
		}
	}
	return false
}
