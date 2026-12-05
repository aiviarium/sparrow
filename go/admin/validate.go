package admin

import (
	"encoding/hex"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/adminiface"
	"github.com/aiviarium/sparrow/go/names"
)

// ErrUnsupported is returned by the ValidateEnv extension hook for an
// extension key the hub does not support.
var ErrUnsupported = errors.New("not supported by this hub")

// ValidateEnv supplies what document validation needs from the hub and the
// stores. Nil hooks mean "nothing exists" and "nothing is supported".
type ValidateEnv struct {
	SecretExists func(name string) bool
	// SecretValue returns a stored secret's value, to check that the
	// secrets links name have pairwise distinct values; nil skips that.
	SecretValue func(name string) ([]byte, bool)
	// CredentialSource reports whether the hub's static configuration has a
	// credential source of that name, for login mounts. Nil means it has
	// none, so every login mount is invalid.
	CredentialSource func(name string) bool
	// MountsRefused, when not empty, makes every mount link a problem at
	// ["nodes", id, "link", "mount"] with this message: a hub that does not
	// mount yet.
	MountsRefused string
	// Extension checks one extension: node is "" for the document's own
	// extensions. It returns ErrUnsupported for an unknown key, or another
	// error for invalid contents.
	Extension func(node, key string, value []byte) error
	// Slice is nil for the hub document and describes the slice for a slice
	// document, which is validated against the slice's scope.
	Slice *SliceEnv
	// SliceDocs returns, for the hub document, a slice's applied document
	// and, while a commit of the slice is pending, its rollback target. Nil
	// means no slice has content.
	SliceDocs func(id string) []*Config
	// ForeignSecretValues returns the values of the secrets that links name
	// in every other document, applied documents and rollback targets
	// alike. A secret of the document being validated with one of these
	// values is a problem (hub-admin slices, distinct_across_slices).
	ForeignSecretValues func() [][]byte
}

// SliceEnv describes the slice a slice document belongs to.
type SliceEnv struct {
	ID string
	// Scopes holds the slice's scope in the applied hub document and, while
	// a commit of that document is pending, in its rollback target. A node
	// or grant target must lie in every one of them.
	Scopes [][]string
}

// inScopes reports whether f holds for every scope.
func (e *SliceEnv) inAll(f func(scope []string) bool) bool {
	if len(e.Scopes) == 0 {
		return false
	}
	for _, sc := range e.Scopes {
		if !f(sc) {
			return false
		}
	}
	return true
}

// IsReservedNodeID reports whether a node ID is reserved for the hub
// (sparrow and sparrow.*, Hub Profile 10.2).
func IsReservedNodeID(id string) bool { return id == "sparrow" || strings.HasPrefix(id, "sparrow.") }

// ValidSecretName reports whether a secret name follows the node-ID grammar
// (section 2.1).
func ValidSecretName(name string) bool { return names.IsNodeID(name) }

// linkSecret is one secret a link names, and where.
type linkSecret struct {
	node, name string
	path       []string
	seed       bool // holds the 32-byte seed of a key mount
}

// Validate checks a document against every rule of section 3 and returns
// the problems found, in a stable order; none means valid.
func Validate(c *Config, env ValidateEnv) []Problem {
	var ps []Problem
	add := func(msg string, path ...string) {
		ps = append(ps, Problem{Path: append([]string{}, path...), Message: msg})
	}
	var named []linkSecret
	for _, id := range c.NodeIDs() {
		n := c.Nodes[id]
		np := []string{"nodes", id}
		if !names.IsNodeID(id) {
			add("node ID does not follow the grammar [a-z0-9-]+(.[a-z0-9-]+)*", np...)
		} else if IsReservedNodeID(id) {
			add("node IDs sparrow and sparrow.* are reserved for the hub", np...)
		}
		lp := append(np, "link")
		switch l := n.Link; {
		case l.Dial != nil:
			p := append(lp, "dial")
			u, err := url.Parse(l.Dial.URL)
			if err != nil || (u.Scheme != "https" && u.Scheme != "wss") || u.Host == "" {
				add("url must be an https (WebTransport) or wss (WebSocket) URL", append(p, "url")...)
			}
			if len(l.Dial.Pin) != 32 {
				add(fmt.Sprintf("pin must be the 32-byte SHA-256 of the node's SubjectPublicKeyInfo, not %d bytes", len(l.Dial.Pin)), append(p, "pin")...)
			}
			named = append(named, linkSecret{id, l.Dial.Credential, append(p, "credential"), false})
		case l.Credential != nil:
			named = append(named, linkSecret{id, *l.Credential, append(lp, "credential"), false})
		case l.Mount != nil:
			if n.IsPeer() {
				add("a mount is never a peer link", append(np, "peer")...)
			}
			mp := append(lp, "mount")
			if env.MountsRefused != "" {
				add(env.MountsRefused, mp...)
			}
			switch m := l.Mount; {
			case m.Key != nil:
				p := append(mp, "key")
				if !validSessionURL(m.Key.URL) {
					add("url must be an https (WebTransport) or wss (WebSocket) URL", append(p, "url")...)
				}
				validatePin(m.Key.Pin, p, add)
				named = append(named, linkSecret{id, m.Key.Secret, append(p, "secret"), true})
			case m.Login != nil:
				p := append(mp, "login")
				if !validOrigin(m.Login.Origin) {
					add("origin must be an https URL with no path, query or fragment", append(p, "origin")...)
				}
				if env.CredentialSource == nil || !env.CredentialSource(m.Login.Source) {
					add(fmt.Sprintf("credential source %q is not available", m.Login.Source), append(p, "source")...)
				}
				validatePin(m.Login.Pin, p, add)
			default:
				add(fmt.Sprintf("unknown mount variant %d", m.UnknownTag), mp...)
			}
		default:
			add(fmt.Sprintf("unknown link variant %d", l.UnknownTag), lp...)
		}
		for _, k := range sortedKeys(n.Extensions) {
			checkExtension(env, id, k, n.Extensions[k], append(np, "extensions", k), add)
		}
		if env.Slice != nil && !env.Slice.inAll(func(sc []string) bool { return names.InScope(sc, id) }) {
			add(fmt.Sprintf("node %q lies outside the scope of slice %q", id, env.Slice.ID), np...)
		}
	}
	// Every secret a link names exists, is named once in the document, and
	// has a value no other such secret has: no credential presented to one
	// party can be replayed to another (section 3).
	first := map[string]string{}  // secret name -> first node naming it
	values := map[string]string{} // secret value -> first secret with it
	foreign := map[string]bool{}  // values of the secrets other documents name
	if env.ForeignSecretValues != nil {
		for _, v := range env.ForeignSecretValues() {
			foreign[string(v)] = true
		}
	}
	for _, ls := range named {
		if env.SecretExists == nil || !env.SecretExists(ls.name) {
			add(fmt.Sprintf("secret %q is not stored", ls.name), ls.path...)
			continue
		}
		if other, dup := first[ls.name]; dup {
			add(fmt.Sprintf("secret %q is already named by the link of node %q", ls.name, other), ls.path...)
			continue
		}
		first[ls.name] = ls.node
		if env.SecretValue == nil {
			continue
		}
		if v, ok := env.SecretValue(ls.name); ok {
			if ls.seed && len(v) != 32 {
				add(fmt.Sprintf("secret %q holds %d bytes, and a key mount's seed has 32", ls.name, len(v)), ls.path...)
				continue
			}
			if foreign[string(v)] {
				add(fmt.Sprintf("secret %q has the same value as a secret another document names", ls.name), ls.path...)
			} else if other, dup := values[string(v)]; dup {
				add(fmt.Sprintf("secret %q has the same value as secret %q", ls.name, other), ls.path...)
			} else {
				values[string(v)] = ls.name
			}
		}
	}
	validateGrants(c, env.Slice, add)
	if env.Slice != nil {
		if len(c.Slices) > 0 {
			add("a slice document defines no slices", "slices")
		}
	} else {
		validateSlices(c, env, add)
	}
	adminHash := string(adminiface.InterfaceHash())
	if env.Slice != nil {
		if len(c.Defaults) > 0 {
			add("a slice document holds no defaults", "defaults")
		}
		if len(c.Extensions) > 0 {
			add("a slice document holds no extensions", "extensions")
		}
		return ps
	}
	for _, k := range sortedKeys(c.Defaults) {
		p := []string{"defaults", hex.EncodeToString([]byte(k))}
		if k == adminHash {
			add("sparrow.hub.admin is the default for its own interface, and no entry may change that", p...)
		}
		if len(k) != 33 {
			add(fmt.Sprintf("an interface hash has 33 bytes, not %d", len(k)), p...)
		}
		if !names.IsFacetName(c.Defaults[k]) {
			add(fmt.Sprintf("%q is not a facet name", c.Defaults[k]), p...)
		}
	}
	for _, k := range sortedKeys(c.Extensions) {
		checkExtension(env, "", k, c.Extensions[k], []string{"extensions", k}, add)
	}
	return ps
}

func validateGrants(c *Config, sl *SliceEnv, add func(string, ...string)) {
	for i, g := range c.Grants {
		p := []string{"grants", strconv.Itoa(i)}
		if g.Principal != "*" && !names.IsPrincipal(g.Principal) {
			add(fmt.Sprintf("%q is not a principal or *", g.Principal), append(p, "principal")...)
		}
		if !names.IsTarget(g.Target) {
			add(fmt.Sprintf("%q is not a grant target", g.Target), append(p, "target")...)
		} else if sl != nil && !sl.inAll(func(sc []string) bool { return names.TargetInScope(sc, g.Target) }) {
			add(fmt.Sprintf("the target %q is not a facet in the scope of slice %q", g.Target, sl.ID), append(p, "target")...)
		}
	}
}

// validateSlices checks the slice definitions of the hub document and what
// lies in their scopes.
func validateSlices(c *Config, env ValidateEnv, add func(string, ...string)) {
	ids := sortedKeys(c.Slices)
	for i, id := range ids {
		sl := c.Slices[id]
		var scope []string
		if sl != nil {
			scope = sl.Scope
		}
		p := []string{"slices", id}
		if !names.IsNodeID(id) {
			add("slice ID does not follow the grammar [a-z0-9-]+(.[a-z0-9-]+)*", p...)
		}
		if len(scope) == 0 {
			add("scope must hold at least one pattern", append(p, "scope")...)
		}
		for j, pat := range scope {
			if !names.IsScopePattern(pat) {
				add(fmt.Sprintf("%q is not a pattern <name>.* of a name other than sparrow and sparrow.*", pat), append(p, "scope", strconv.Itoa(j))...)
				continue
			}
			// Report an overlap at the slice whose ID sorts later.
		overlap:
			for _, other := range ids[:i] {
				if o := c.Slices[other]; o != nil {
					for _, op := range o.Scope {
						if names.IsScopePattern(op) && names.ScopesOverlap(pat, op) {
							add(fmt.Sprintf("%q overlaps %q of slice %q", pat, op, other), append(p, "scope", strconv.Itoa(j))...)
							break overlap
						}
					}
				}
			}
		}
		if env.SliceDocs == nil {
			continue
		}
		reported := map[string]bool{}
		report := func(msg string) {
			if !reported[msg] {
				reported[msg] = true
				add(msg, append(p, "scope")...)
			}
		}
		for _, d := range env.SliceDocs(id) {
			if d == nil {
				continue
			}
			for _, n := range d.NodeIDs() {
				if !names.InScope(scope, n) {
					report(fmt.Sprintf("the scope no longer holds node %q of the slice", n))
				}
			}
			for _, g := range d.Grants {
				if !names.TargetInScope(scope, g.Target) {
					report(fmt.Sprintf("the scope no longer holds the grant target %q of the slice", g.Target))
				}
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	for _, n := range c.NodeIDs() {
		for _, id := range ids {
			if sl := c.Slices[id]; sl != nil && names.InScope(validScopes(sl.Scope), n) {
				add(fmt.Sprintf("node %q lies in the scope of slice %q", n, id), "nodes", n)
				break
			}
		}
	}
}

// validScopes keeps the scope patterns that are valid.
func validScopes(scope []string) []string {
	var out []string
	for _, p := range scope {
		if names.IsScopePattern(p) {
			out = append(out, p)
		}
	}
	return out
}

// validSessionURL reports whether u is an https or wss URL with a host.
func validSessionURL(u string) bool {
	p, err := url.Parse(u)
	return err == nil && (p.Scheme == "https" || p.Scheme == "wss") && p.Host != ""
}

// validOrigin reports whether o is https://host[:port], with an empty path
// or "/", and no query or fragment.
func validOrigin(o string) bool {
	p, err := url.Parse(o)
	if err != nil || p.Scheme != "https" || p.Host == "" || p.User != nil {
		return false
	}
	return (p.Path == "" || p.Path == "/") && p.RawQuery == "" && !p.ForceQuery && p.Fragment == "" && !strings.Contains(o, "#")
}

func validatePin(pin []byte, path []string, add func(string, ...string)) {
	if pin != nil && len(pin) != 32 {
		add(fmt.Sprintf("pin must be the 32-byte SHA-256 of the upstream's SubjectPublicKeyInfo, not %d bytes", len(pin)), append(path, "pin")...)
	}
}

func checkExtension(env ValidateEnv, node, key string, v []byte, path []string, add func(string, ...string)) {
	var err error = ErrUnsupported
	if env.Extension != nil {
		err = env.Extension(node, key, v)
	}
	switch {
	case errors.Is(err, ErrUnsupported):
		add(fmt.Sprintf("extension %q is not supported by this hub", key), path...)
	case err != nil:
		add(err.Error(), path...)
	}
}

func sortedKeys[V any](m map[string]V) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// References lists the secrets a document's links name.
func References(c *Config) map[string]bool {
	secrets := map[string]bool{}
	if c == nil {
		return secrets
	}
	for _, n := range c.Nodes {
		if n.Link.Dial != nil {
			secrets[n.Link.Dial.Credential] = true
		}
		if n.Link.Credential != nil {
			secrets[*n.Link.Credential] = true
		}
		if m := n.Link.Mount; m != nil && m.Key != nil {
			secrets[m.Key.Secret] = true
		}
	}
	return secrets
}
