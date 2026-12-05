package compat

import "strings"

// Self is the checking component: its name and version.
type Self struct {
	Name    string
	Version string
}

func capitalise(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}

func (s Self) me() string     { return capitalise(s.Name) + " " + s.Version }
func (s Self) meName() string { return capitalise(s.Name) }

// providerOf names the component that provides a contract: the provider
// the manifest names, capitalised, and otherwise the first segment of the
// contract's name, capitalised, except that sparrow gives "The hub".
func providerOf(contract, provider string) string {
	if provider != "" {
		return capitalise(provider)
	}
	seg, _, _ := strings.Cut(contract, ".")
	if seg == "sparrow" {
		return "The hub"
	}
	return capitalise(seg)
}

// afterVerb is the provider where it follows "Upgrade": "The hub" is written
// "the hub".
func afterVerb(p string) string {
	if p == "The hub" {
		return "the hub"
	}
	return p
}

// Message words a problem as one sentence with one action. provider is the
// name of the component that provides the contract when a manifest says so,
// and empty otherwise. It is the one function that builds these messages. A
// problem of an unknown kind has no message: it returns "".
func Message(self Self, p Problem, provider string) string {
	prov := providerOf(p.Contract, provider)
	me := self.me()
	switch p.Kind {
	case NewerMajor:
		return prov + " serves " + p.Contract + " " + p.Have + ", and " + me + " needs " + p.Want + ". Update " + self.meName() + "."
	case OlderMajor:
		return prov + " serves " + p.Contract + " " + p.Have + ", and " + me + " needs " + p.Want + ". Upgrade " + afterVerb(prov) + "."
	case OlderMinor:
		return prov + " serves " + p.Contract + " " + p.Have + ", older than the " + strings.TrimPrefix(p.Want, "^") +
			" " + me + " is built for, so some actions are unavailable. Upgrade " + afterVerb(prov) + "."
	case Missing:
		return prov + " serves no " + p.Contract + ", and " + me + " needs " + p.Want + "."
	}
	return ""
}

// ProtocolMessage words a GoAway(unsupported_version) at Hello for a person:
// versions is the field of the GoAway and offered what the client offered.
// The action is to upgrade the hub when its highest version is below the
// lowest the client offered, and to update the client otherwise.
func ProtocolMessage(self Self, versions, offered []uint64) string {
	server, client, lowest := maxOf(versions), maxOf(offered), minOf(offered)
	action := "Update " + self.meName()
	if server < lowest {
		action = "Upgrade the hub"
	}
	return "The hub speaks Sparrow protocol " + itoa(server) + ", and " + self.me() + " speaks " + itoa(client) + ". " + action + "."
}

// HostAPIMessage words a 426 of /connect: min is the minimum host API the
// hub is configured with and have the client's own.
func HostAPIMessage(self Self, min, have string) string {
	return "The hub needs host API " + min + ", and " + self.me() + " has " + have + ". Update " + self.meName() + "."
}

func maxOf(xs []uint64) uint64 {
	var m uint64
	for _, x := range xs {
		if x > m {
			m = x
		}
	}
	return m
}

func minOf(xs []uint64) uint64 {
	if len(xs) == 0 {
		return 0
	}
	m := xs[0]
	for _, x := range xs[1:] {
		if x < m {
			m = x
		}
	}
	return m
}
