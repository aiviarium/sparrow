package web

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Version is a parsed semver 2.0 version.
type Version struct {
	Major, Minor, Patch uint64
	Pre                 []string // pre-release identifiers
	Build               string   // ignored for precedence
}

// ParseVersion parses a semver 2.0 version (no leading "v").
func ParseVersion(s string) (Version, error) {
	var v Version
	rest := s
	if i := strings.IndexByte(rest, '+'); i >= 0 {
		v.Build = rest[i+1:]
		rest = rest[:i]
		if !validIdents(v.Build, false) {
			return v, fmt.Errorf("web: bad build metadata in %q", s)
		}
	}
	if i := strings.IndexByte(rest, '-'); i >= 0 {
		pre := rest[i+1:]
		rest = rest[:i]
		if !validIdents(pre, true) {
			return v, fmt.Errorf("web: bad pre-release in %q", s)
		}
		v.Pre = strings.Split(pre, ".")
	}
	parts := strings.Split(rest, ".")
	if len(parts) != 3 {
		return v, fmt.Errorf("web: %q is not MAJOR.MINOR.PATCH", s)
	}
	nums := []*uint64{&v.Major, &v.Minor, &v.Patch}
	for i, p := range parts {
		if !isNumeric(p) || (len(p) > 1 && p[0] == '0') {
			return v, fmt.Errorf("web: bad version number %q in %q", p, s)
		}
		n, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return v, fmt.Errorf("web: %q: %v", s, err)
		}
		*nums[i] = n
	}
	return v, nil
}

func isNumeric(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func validIdents(s string, pre bool) bool {
	for _, id := range strings.Split(s, ".") {
		if id == "" {
			return false
		}
		for i := 0; i < len(id); i++ {
			c := id[i]
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '-') {
				return false
			}
		}
		if pre && isNumeric(id) && len(id) > 1 && id[0] == '0' {
			return false
		}
	}
	return true
}

func cmpU(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// Compare returns -1, 0 or 1 by semver precedence: numbers compared
// numerically, a pre-release lower than its release, pre-release
// identifiers compared one by one (numeric ones numerically and lower than
// alphanumeric ones, which compare in ASCII order; a shorter list is lower
// when all else is equal). Build metadata is ignored.
func (v Version) Compare(o Version) int {
	if c := cmpU(v.Major, o.Major); c != 0 {
		return c
	}
	if c := cmpU(v.Minor, o.Minor); c != 0 {
		return c
	}
	if c := cmpU(v.Patch, o.Patch); c != 0 {
		return c
	}
	switch {
	case len(v.Pre) == 0 && len(o.Pre) == 0:
		return 0
	case len(v.Pre) == 0:
		return 1
	case len(o.Pre) == 0:
		return -1
	}
	for i := 0; i < len(v.Pre) && i < len(o.Pre); i++ {
		a, b := v.Pre[i], o.Pre[i]
		an, bn := isNumeric(a), isNumeric(b)
		switch {
		case an && bn:
			// Numeric identifiers have no leading zeros and no size limit
			// (semver 2.0 item 11): the longer one is larger, and equal
			// lengths compare digit by digit.
			if c := cmpU(uint64(len(a)), uint64(len(b))); c != 0 {
				return c
			}
			if c := strings.Compare(a, b); c != 0 {
				return c
			}
		case an:
			return -1
		case bn:
			return 1
		default:
			if c := strings.Compare(a, b); c != 0 {
				return c
			}
		}
	}
	return cmpU(uint64(len(v.Pre)), uint64(len(o.Pre)))
}

// FacetWebKeys splits the web.* keys of a facet's own annotations into the
// ones a client honours and the ones it ignores. A facet carries no web.*
// annotation (sparrow.web.modules.no_facet_web_annotations), so none is
// honoured: a client ignores every web.* key in a facet, and reads web.apply
// and client configuration from top-level schema annotations only
// (sparrow.web.modules.other_web_keys). Non-web keys are not returned.
func FacetWebKeys(keys []string) (honoured, ignored []string) {
	for _, k := range keys {
		if strings.HasPrefix(k, "web.") {
			ignored = append(ignored, k)
		}
	}
	return nil, ignored
}

// ---------------------------------------------------------------------------
// Semver ranges (the hostApi field of a web module, sparrow.web.modules)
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
		return nil, fmt.Errorf("web: empty range")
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
			return nil, fmt.Errorf("web: empty alternative in %q", s)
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
		return v, 0, fmt.Errorf("web: bad version %q", s)
	}
	nums := []*uint64{&v.Major, &v.Minor, &v.Patch}
	given := 0
	for i, p := range parts {
		if p == "x" || p == "X" || p == "*" {
			break
		}
		n, err := strconv.ParseUint(p, 10, 64)
		if err != nil {
			return v, 0, fmt.Errorf("web: bad version %q", s)
		}
		*nums[i] = n
		given++
	}
	if hasPre {
		if given != 3 {
			return v, 0, fmt.Errorf("web: bad version %q", s)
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
	return nil, fmt.Errorf("web: bad comparator %q", f)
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
