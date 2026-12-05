// Package names checks the ASCII name grammars of Sparrow: facet names,
// node IDs and module ids (sparrow.schema.ids, sparrow.web.modules and sparrow.hub.node_links), imported facet names
// (sparrow.hub.federation) and principals (sparrow.hub.authorization).
package names

import "strings"

// IsNodeID reports whether s matches [a-z0-9-]+(\.[a-z0-9-]+)*, the grammar
// of node IDs, facet names and module ids.
func IsNodeID(s string) bool {
	if s == "" {
		return false
	}
	for _, label := range strings.Split(s, ".") {
		if label == "" {
			return false
		}
		for i := 0; i < len(label); i++ {
			c := label[i]
			if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '-') {
				return false
			}
		}
	}
	return true
}

// IsModuleID reports whether s follows the module id grammar (the same as
// node IDs).
func IsModuleID(s string) bool { return IsNodeID(s) }

// SplitPeer splits an imported facet name "<peer-id>/<name>" into its peer
// ID and local name. A name without "/" returns peer "".
func SplitPeer(name string) (peer, local string) {
	if i := strings.IndexByte(name, '/'); i >= 0 {
		return name[:i], name[i+1:]
	}
	return "", name
}

// IsFacetName reports whether s is a valid facet name: the node-ID grammar,
// optionally prefixed with "<peer-id>/" by an importing hub (sparrow.hub.federation).
func IsFacetName(s string) bool {
	peer, local := SplitPeer(s)
	if strings.Contains(s, "/") && !IsNodeID(peer) {
		return false
	}
	return IsNodeID(local)
}

// Imported returns the name an importing hub lists a peer's facet under.
func Imported(peerID, name string) string { return peerID + "/" + name }

// OwnedBy reports whether a node may publish a facet with this name: the
// name equals the node ID or starts with the node ID and a dot (sparrow.hub.node_links).
func OwnedBy(nodeID, facetName string) bool {
	return facetName == nodeID || strings.HasPrefix(facetName, nodeID+".")
}

// ModuleInFacet reports whether a facet may ship a module with this id in
// its web.modules annotation (sparrow.web.modules): the id follows the module grammar and
// equals the facet's name or starts with it and a dot, ignoring any
// "<peer-id>/" prefix a hub added.
func ModuleInFacet(facetName, moduleID string) bool {
	_, local := SplitPeer(facetName)
	if !IsModuleID(moduleID) {
		return false
	}
	return moduleID == local || strings.HasPrefix(moduleID, local+".")
}

// IsASCII reports whether s holds only ASCII characters, as names of types,
// services, methods, fields, variants and sigils must (sparrow.schema.ids).
func IsASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// Principal kinds (sparrow.hub.authorization).
var principalKinds = map[string]bool{"user": true, "group": true, "node": true, "key": true, "anon": true}

// IsPrincipal reports whether s is a valid principal: "kind:id" with kind
// user, group, node, key or anon and id of ASCII letters, digits and . _ - @ %,
// holding @ at most once and following every % with two uppercase hex
// digits; or a peer principal "peer:<hub-id>/" followed by a non-peer
// principal.
func IsPrincipal(s string) bool {
	if rest, ok := strings.CutPrefix(s, "peer:"); ok {
		hub, inner, found := strings.Cut(rest, "/")
		return found && IsNodeID(hub) && isLocalPrincipal(inner)
	}
	return isLocalPrincipal(s)
}

func isUpperHex(c byte) bool { return c >= '0' && c <= '9' || c >= 'A' && c <= 'F' }

func isLocalPrincipal(s string) bool {
	kind, id, ok := strings.Cut(s, ":")
	if !ok || !principalKinds[kind] || id == "" {
		return false
	}
	ats := 0
	for i := 0; i < len(id); i++ {
		c := id[i]
		switch {
		case c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '.' || c == '_' || c == '-':
		case c == '@':
			if ats++; ats > 1 {
				return false
			}
		case c == '%':
			if i+2 >= len(id) || !isUpperHex(id[i+1]) || !isUpperHex(id[i+2]) {
				return false
			}
			i += 2
		default:
			return false
		}
	}
	return true
}

// EncodeName writes each byte of s outside A-Z, a-z, 0-9, . _ - as % and two
// uppercase hex digits, so a subject or group name can be part of a principal.
func EncodeName(s string) string {
	const hex = "0123456789ABCDEF"
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '.' || c == '_' || c == '-' {
			b.WriteByte(c)
			continue
		}
		b.WriteByte('%')
		b.WriteByte(hex[c>>4])
		b.WriteByte(hex[c&15])
	}
	return b.String()
}

// PersonPrincipal returns the principal of the person a trusted issuer
// names subject: "user:<encoded subject>@<issuer ID>".
func PersonPrincipal(issuerID, subject string) string {
	return "user:" + EncodeName(subject) + "@" + issuerID
}

// IssuerGroup returns the principal of the group a trusted issuer names
// name: "group:<encoded name>@<issuer ID>".
func IssuerGroup(issuerID, name string) string {
	return "group:" + EncodeName(name) + "@" + issuerID
}

// IssuerOf returns the issuer ID of a user or group principal whose id holds
// exactly one "@" followed by a node ID.
func IssuerOf(p string) (string, bool) {
	kind, id, ok := strings.Cut(p, ":")
	if !ok || (kind != "user" && kind != "group") || !isLocalPrincipal(p) {
		return "", false
	}
	_, issuer, found := strings.Cut(id, "@")
	if !found || !IsNodeID(issuer) {
		return "", false
	}
	return issuer, true
}

// IsTarget reports whether t is a grant target: "*", N, "N.*", "P/*", "P/N"
// or "P/N.*", where N and P follow the node-ID grammar.
func IsTarget(t string) bool {
	if t == "*" {
		return true
	}
	if i := strings.IndexByte(t, '/'); i >= 0 {
		if !IsNodeID(t[:i]) {
			return false
		}
		t = t[i+1:]
		if t == "*" {
			return true
		}
	}
	return IsNodeID(strings.TrimSuffix(t, ".*"))
}

// underName reports whether name is n or lies under it ("n.…").
func underName(name, n string) bool {
	return name == n || strings.HasPrefix(name, n+".")
}

// TargetMatches reports whether grant target t matches a listed facet name:
// "*" matches everything, "N.*" matches N and N.…, and a target without
// "P/" matches only local names. An invalid target matches nothing.
func TargetMatches(target, listedName string) bool {
	if !IsTarget(target) {
		return false
	}
	if target == "*" {
		return true
	}
	if strings.Contains(target, "/") != strings.Contains(listedName, "/") {
		return false
	}
	tp, tn := SplitPeer(target)
	lp, ln := SplitPeer(listedName)
	if tp != lp {
		return false
	}
	if tn == "*" {
		return true
	}
	if n, ok := strings.CutSuffix(tn, ".*"); ok {
		return underName(ln, n)
	}
	return ln == tn
}

// IsScopePattern reports whether p is a slice scope pattern "N.*" where N is
// neither "sparrow" nor under it.
func IsScopePattern(p string) bool {
	n, ok := strings.CutSuffix(p, ".*")
	return ok && IsNodeID(n) && !underName(n, "sparrow")
}

func patternCovers(scope []string, name string) bool {
	for _, p := range scope {
		if n, ok := strings.CutSuffix(p, ".*"); ok && underName(name, n) {
			return true
		}
	}
	return false
}

// InScope reports whether a node ID, facet name or "P/…" name lies in the
// scope; for the last form it tests P.
func InScope(scope []string, name string) bool {
	if i := strings.IndexByte(name, '/'); i >= 0 {
		name = name[:i]
	}
	return patternCovers(scope, name)
}

// TargetInScope reports whether grant target t lies in the scope: never "*";
// for "P/…" it tests P, for N and "N.*" it tests N.
func TargetInScope(scope []string, target string) bool {
	if target == "*" || !IsTarget(target) {
		return false
	}
	if i := strings.IndexByte(target, '/'); i >= 0 {
		return patternCovers(scope, target[:i])
	}
	return patternCovers(scope, strings.TrimSuffix(target, ".*"))
}

// ScopesOverlap reports whether two scope patterns (or names) are equal or
// one lies under the other.
func ScopesOverlap(a, b string) bool {
	a, b = strings.TrimSuffix(a, ".*"), strings.TrimSuffix(b, ".*")
	return underName(a, b) || underName(b, a)
}

// PeerPrincipal returns the principal a receiving hub checks for a call
// from peer hub peerID naming principal p (sparrow.hub.federation). It refuses a principal
// that already starts with "peer:" or is invalid.
func PeerPrincipal(peerID, p string) (string, bool) {
	if strings.HasPrefix(p, "peer:") || !isLocalPrincipal(p) || !IsNodeID(peerID) {
		return "", false
	}
	return "peer:" + peerID + "/" + p, true
}

// NodePrincipal returns "node:<id>".
func NodePrincipal(nodeID string) string { return "node:" + nodeID }
