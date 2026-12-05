package compat

import "sort"

// Kind is the kind of a problem.
type Kind string

// The kinds of a problem (check).
const (
	Missing    Kind = "missing"
	OlderMinor Kind = "older-minor"
	OlderMajor Kind = "older-major"
	NewerMajor Kind = "newer-major"
)

// Severity is the severity of a problem.
type Severity string

// The severities of a problem.
const (
	Warning Severity = "warning"
	Error   Severity = "error"
)

// SeverityOf is the severity of a kind: older-minor is a warning, and the
// others are errors.
func SeverityOf(k Kind) Severity {
	if k == OlderMinor {
		return Warning
	}
	return Error
}

// Problem is one entry the check returns: a contract, the version provided
// (empty when missing), the range wanted, a kind and a severity.
type Problem struct {
	Contract string   `json:"contract"`
	Have     string   `json:"have"`
	Want     string   `json:"want"`
	Kind     Kind     `json:"kind"`
	Severity Severity `json:"severity"`
}

func problem(contract, have, want string, k Kind) Problem {
	return Problem{Contract: contract, Have: have, Want: want, Kind: k, Severity: SeverityOf(k)}
}

// classify compares what a peer provides with a range.
func classify(have Version, want Range) (Kind, bool) {
	switch {
	case have.Major > want.Major():
		return NewerMajor, true
	case have.Major < want.Major():
		return OlderMajor, true
	case Compare(have, want.Min) < 0:
		return OlderMinor, true
	}
	return "", false
}

// Check compares what a component requires (contract name to caret range)
// with what a peer provides (contract name to version). It returns at most
// one problem for each required contract, in the byte order of the names,
// and none for a provided contract that is not required.
//
// The values must have been validated (ParseManifest does it): an entry of
// requires that is not a caret range is skipped, and a provided version that
// does not parse counts as not provided.
func Check(requires, provides map[string]string) []Problem {
	names := make([]string, 0, len(requires))
	for n := range requires {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []Problem
	for _, n := range names {
		want, err := ParseRange(requires[n])
		if err != nil {
			continue
		}
		hs, ok := provides[n]
		if !ok {
			out = append(out, problem(n, "", requires[n], Missing))
			continue
		}
		have, err := ParseVersion(hs)
		if err != nil {
			out = append(out, problem(n, "", requires[n], Missing))
			continue
		}
		if k, bad := classify(have, want); bad {
			out = append(out, problem(n, hs, requires[n], k))
		}
	}
	return out
}

// ProtocolVersion is the version of the contract sparrow.protocol for a
// protocol version N: N.0.0.
func ProtocolVersion(n uint64) string { return itoa(n) + ".0.0" }
