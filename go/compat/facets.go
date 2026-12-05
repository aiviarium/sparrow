package compat

import (
	"bytes"
	"sort"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// InterfacesAnnotation is the schema annotation by which a hub names the
// interfaces its facets implement: an interface hash mapped to [name,
// version].
const InterfacesAnnotation = "sparrow.interfaces"

// annotated is one entry of the annotation.
type annotated struct {
	hash          []byte
	name, version string
}

// interfaceEntries reads the annotation of a schema. An entry that is not
// a hash mapped to [name, version] with a version that parses is skipped.
func interfaceEntries(s *schema.Schema) []annotated {
	if s == nil {
		return nil
	}
	raw, ok := s.Annotations[InterfacesAnnotation]
	if !ok || raw.IsNull() {
		return nil
	}
	tree, err := cbor.Decode(raw, cbor.Options{})
	if err != nil {
		return nil
	}
	m, ok := tree.(cbor.Map)
	if !ok {
		return nil
	}
	var out []annotated
	for _, p := range m {
		h, ok := p.Key.([]byte)
		if !ok {
			continue
		}
		pair, ok := p.Value.([]any)
		if !ok || len(pair) != 2 {
			continue
		}
		name, ok1 := pair[0].(string)
		ver, ok2 := pair[1].(string)
		if !ok1 || !ok2 {
			continue
		}
		if _, err := ParseVersion(ver); err != nil {
			continue
		}
		out = append(out, annotated{h, name, ver})
	}
	return out
}

// ProvidesFromSchema reads what a hub provides under each interface name from
// the hub's sparrow.interfaces annotation: the highest version for each name
// by semver precedence. The caller adds sparrow.protocol from the protocol
// version the session negotiated (ProtocolVersion).
func ProvidesFromSchema(s *schema.Schema) map[string]string {
	out := map[string]string{}
	best := map[string]Version{}
	for _, e := range interfaceEntries(s) {
		v, _ := ParseVersion(e.version)
		if cur, ok := best[e.name]; !ok || Compare(v, cur) > 0 {
			best[e.name] = v
			out[e.name] = e.version
		}
	}
	return out
}

// KnownDocument is an interface document a client ships with it, from which
// it was built: its interface hash with its name and version.
type KnownDocument struct {
	Hash    []byte
	Name    string
	Version string
}

// FacetMatch is a facet found by its interface: its ID and the version of
// the interface it implements.
type FacetMatch struct {
	ID      uint64 `json:"id"`
	Version string `json:"version"`
}

// FacetResult is what FacetsImplementing finds: the facets that match, in
// ascending order of facet ID, and the problems of the check.
type FacetResult struct {
	Matches  []FacetMatch
	Problems []Problem
}

// FacetsImplementing finds the facets of a schema that implement the
// interface name in a range, given as a caret range. A facet is a candidate
// when its implements hash is that of a known document of the name, or the
// schema's sparrow.interfaces annotation gives the hash as [name, version]
// of that name, the known document first. A facet is never taken because of
// its own name.
//
// Every candidate of the range's major version matches, even below its
// minimum. When every one of them is below it, the result has the
// older-minor problem for the highest. A candidate of another major version
// is reported as newer-major or older-major, once for each version, in the
// order of the lowest facet ID that has it, after the older-minor problem.
// With no candidate the problem is missing. It returns an error when the
// range is malformed.
func FacetsImplementing(s *schema.Schema, name, rng string, known []KnownDocument) (FacetResult, error) {
	want, err := ParseRange(rng)
	if err != nil {
		return FacetResult{}, err
	}
	entries := interfaceEntries(s)
	nameOf := func(hash []byte) (string, string, bool) {
		for _, k := range known {
			if bytes.Equal(k.Hash, hash) {
				return k.Name, k.Version, true
			}
		}
		for _, e := range entries {
			if bytes.Equal(e.hash, hash) {
				return e.name, e.version, true
			}
		}
		return "", "", false
	}
	type cand struct {
		id  uint64
		ver string
		v   Version
	}
	var cands []cand
	if s != nil {
		for _, f := range s.Facets {
			if f.Implements == nil {
				continue
			}
			n, ver, ok := nameOf(f.Implements)
			if !ok || n != name {
				continue
			}
			v, err := ParseVersion(ver)
			if err != nil {
				continue
			}
			cands = append(cands, cand{f.ID, ver, v})
		}
	}
	sort.SliceStable(cands, func(i, j int) bool { return cands[i].id < cands[j].id })
	var res FacetResult
	var ok bool
	var best *cand
	var others []Problem
	seen := map[string]bool{}
	for i := range cands {
		c := &cands[i]
		if c.v.Major != want.Major() {
			if !seen[c.ver] {
				seen[c.ver] = true
				k, _ := classify(c.v, want)
				others = append(others, problem(name, c.ver, rng, k))
			}
			continue
		}
		res.Matches = append(res.Matches, FacetMatch{c.id, c.ver})
		if Compare(c.v, want.Min) >= 0 {
			ok = true
		}
		if best == nil || Compare(c.v, best.v) > 0 {
			best = c
		}
	}
	if best != nil && !ok {
		res.Problems = append(res.Problems, problem(name, best.ver, rng, OlderMinor))
	}
	res.Problems = append(res.Problems, others...)
	if len(cands) == 0 {
		res.Problems = append(res.Problems, problem(name, "", rng, Missing))
	}
	return res, nil
}
