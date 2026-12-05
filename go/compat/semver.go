// Package compat is the release compatibility check (specs:
// sparrow/spec/compat.heron): the release manifest, the check of what a
// component requires against what a peer provides, the one function that
// words a problem, and the finding of the facets of a schema that implement
// an interface by its name and a range.
//
// It reads no network and no clock.
package compat

import (
	"errors"
	"strings"
)

// maxDigits bounds a version number so that every language reads the same
// value (a JavaScript number holds 15 digits exactly).
const maxDigits = 15

// Version is a parsed semver version. Pre is the pre-release part, and the
// build part is dropped, as precedence ignores it.
type Version struct {
	Major, Minor, Patch uint64
	Pre                 string
}

func isDigits(s string) bool {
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

func parseNumber(s string) (uint64, bool) {
	if !isDigits(s) || len(s) > maxDigits || (len(s) > 1 && s[0] == '0') {
		return 0, false
	}
	var n uint64
	for i := 0; i < len(s); i++ {
		n = n*10 + uint64(s[i]-'0')
	}
	return n, true
}

func isIdent(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c == '-') {
			return false
		}
	}
	return true
}

func parseCore(s string) (Version, bool) {
	p := strings.Split(s, ".")
	if len(p) != 3 {
		return Version{}, false
	}
	var v Version
	var ok1, ok2, ok3 bool
	v.Major, ok1 = parseNumber(p[0])
	v.Minor, ok2 = parseNumber(p[1])
	v.Patch, ok3 = parseNumber(p[2])
	return v, ok1 && ok2 && ok3
}

// ParseVersion reads a semver version: three numbers, then an optional
// pre-release part after "-" and an optional build part after "+". The
// numbers have no leading zeros and at most 15 digits.
func ParseVersion(s string) (Version, error) {
	core, build, hasBuild := strings.Cut(s, "+")
	if hasBuild {
		for _, id := range strings.Split(build, ".") {
			if !isIdent(id) {
				return Version{}, errors.New("malformed version " + quote(s))
			}
		}
	}
	core, pre, hasPre := strings.Cut(core, "-")
	v, ok := parseCore(core)
	if !ok {
		return Version{}, errors.New("malformed version " + quote(s))
	}
	if hasPre {
		for _, id := range strings.Split(pre, ".") {
			if !isIdent(id) || (isDigits(id) && len(id) > 1 && id[0] == '0') {
				return Version{}, errors.New("malformed version " + quote(s))
			}
		}
		v.Pre = pre
	}
	return v, nil
}

// ParseExact reads a version of exactly three numbers, with no pre-release
// or build part, as a `provides` value is written.
func ParseExact(s string) (Version, error) {
	v, ok := parseCore(s)
	if !ok {
		return Version{}, errors.New("not a version of three numbers: " + quote(s))
	}
	return v, nil
}

func (v Version) String() string {
	s := itoa(v.Major) + "." + itoa(v.Minor) + "." + itoa(v.Patch)
	if v.Pre != "" {
		s += "-" + v.Pre
	}
	return s
}

func itoa(n uint64) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func quote(s string) string { return `"` + s + `"` }

func cmpNum(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

// Compare orders two versions by semver precedence: -1, 0 or 1.
func Compare(a, b Version) int {
	if c := cmpNum(a.Major, b.Major); c != 0 {
		return c
	}
	if c := cmpNum(a.Minor, b.Minor); c != 0 {
		return c
	}
	if c := cmpNum(a.Patch, b.Patch); c != 0 {
		return c
	}
	switch {
	case a.Pre == b.Pre:
		return 0
	case a.Pre == "":
		return 1
	case b.Pre == "":
		return -1
	}
	x, y := strings.Split(a.Pre, "."), strings.Split(b.Pre, ".")
	for i := 0; i < len(x) && i < len(y); i++ {
		if c := cmpIdent(x[i], y[i]); c != 0 {
			return c
		}
	}
	return cmpNum(uint64(len(x)), uint64(len(y)))
}

func cmpIdent(a, b string) int {
	an, bn := isDigits(a), isDigits(b)
	switch {
	case an && bn:
		if len(a) != len(b) {
			return cmpNum(uint64(len(a)), uint64(len(b)))
		}
		return strings.Compare(a, b)
	case an:
		return -1
	case bn:
		return 1
	}
	return strings.Compare(a, b)
}

// Range is a caret range ^X.Y.Z: every version with the major version X
// that is at least X.Y.Z. The major version is the first number even when it
// is 0, so ^0.3.0 accepts 0.4.0 and rejects 1.0.0.
type Range struct {
	Min Version
}

// ParseRange reads a caret range of exactly three numbers, such as ^1.4.0.
func ParseRange(s string) (Range, error) {
	rest, ok := strings.CutPrefix(s, "^")
	if !ok {
		return Range{}, errors.New("not a caret range ^X.Y.Z: " + quote(s))
	}
	v, err := ParseExact(rest)
	if err != nil {
		return Range{}, errors.New("not a caret range ^X.Y.Z: " + quote(s))
	}
	return Range{Min: v}, nil
}

func (r Range) String() string { return "^" + r.Min.String() }

// Major is the range's major version.
func (r Range) Major() uint64 { return r.Min.Major }

// Contains reports whether v has the range's major version and is at least
// its minimum.
func (r Range) Contains(v Version) bool {
	return v.Major == r.Min.Major && Compare(v, r.Min) >= 0
}
