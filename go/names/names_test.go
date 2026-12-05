package names

import "testing"

func TestGrammars(t *testing.T) {
	ids := map[string]bool{"acme": true, "acme.charts": true, "my-node.v2": true, "a-.-b": true, "0": true,
		"": false, "Acme": false, "acme..charts": false, ".acme": false, "acme.": false, "acme_charts": false,
		"acme/charts": false, "café": false, "a b": false}
	for s, want := range ids {
		if IsNodeID(s) != want || IsModuleID(s) != want {
			t.Errorf("IsNodeID(%q) != %v", s, want)
		}
	}
	facets := map[string]bool{"acme.notes": true, "hub-b/acme.notes": true, "Hub/acme": false, "/acme": false,
		"hub-b/": false, "a/b/c": false, "acme.café": false}
	for s, want := range facets {
		if IsFacetName(s) != want {
			t.Errorf("IsFacetName(%q) != %v", s, want)
		}
	}
	if !OwnedBy("acme.charts", "acme.charts.admin") || OwnedBy("acme.charts", "acme.chartsx") || OwnedBy("acme.charts", "acme") {
		t.Error("OwnedBy")
	}
	if !ModuleInFacet("hub-b/acme.charts", "acme.charts.ui") || ModuleInFacet("acme.charts", "hub-b/acme.charts.ui") ||
		ModuleInFacet("acme.charts", "acme.chartsx") || !ModuleInFacet("acme.charts", "acme.charts") {
		t.Error("ModuleInFacet")
	}
	if !IsASCII("PanelConfig") || IsASCII("Grüße") {
		t.Error("IsASCII")
	}
	if Imported("hub-b", "acme.notes") != "hub-b/acme.notes" {
		t.Error("Imported")
	}
}

func TestPrincipals(t *testing.T) {
	ps := map[string]bool{"user:alice": true, "group:admins": true, "node:acme.charts": true,
		"user:alice@example.com": true, "user:a_b-c.D": true, "peer:hub-b/user:alice": true,
		"peer:hub-b/peer:hub-c/user:x": false, "admin:root": false, "user:": false, "user:a b": false,
		"peer:hub-b/": false, "user:auth0%7C5f3c@login.example.com": true, "user:a%2@x": false,
		"user:a%2f@x": false, "user:a@b@x": false, "user:50%": false, "key:0a": true, "anon:public": true, "user:a%": false, "peer:Hub/user:a": false, "peer:user:alice": false, "user:jürgen": false, "alice": false}
	for s, want := range ps {
		if IsPrincipal(s) != want {
			t.Errorf("IsPrincipal(%q) != %v", s, want)
		}
	}
	if p, ok := PeerPrincipal("hub-b", "user:bob"); !ok || p != "peer:hub-b/user:bob" {
		t.Error("PeerPrincipal")
	}
	if _, ok := PeerPrincipal("hub-b", "peer:hub-c/user:x"); ok {
		t.Error("nested peer principal accepted")
	}
	if _, ok := PeerPrincipal("Hub", "user:bob"); ok {
		t.Error("bad hub id accepted")
	}
	if NodePrincipal("x") != "node:x" {
		t.Error("NodePrincipal")
	}
}

func TestSubjectEncoding(t *testing.T) {
	cases := [][3]string{{"248289761001", "", "248289761001"}, {"auth0|5f3c", "", "auth0%7C5f3c"},
		{"ada@example.com", "", "ada%40example.com"}, {"50%", "", "50%25"}, {"jürgen", "", "j%C3%BCrgen"},
		{"ops team", "", "ops%20team"}, {"a.b_c-D", "", "a.b_c-D"}}
	for _, c := range cases {
		if got := EncodeName(c[0]); got != c[2] {
			t.Errorf("EncodeName(%q) = %q", c[0], got)
		}
		p := PersonPrincipal("login.example.com", c[0])
		if p != "user:"+c[2]+"@login.example.com" || !IsPrincipal(p) {
			t.Errorf("PersonPrincipal(%q) = %q", c[0], p)
		}
		if iss, ok := IssuerOf(p); !ok || iss != "login.example.com" {
			t.Errorf("IssuerOf(%q) = %q, %v", p, iss, ok)
		}
	}
	if g := IssuerGroup("login.example.com", "ops team"); g != "group:ops%20team@login.example.com" {
		t.Error("IssuerGroup", g)
	}
	for _, p := range []string{"user:ada", "key:ab", "node:x@y", "anon:public", "user:a@B", "user:a@", "peer:h/user:a@b.c", "user:a@b@c"} {
		if iss, ok := IssuerOf(p); ok {
			t.Errorf("IssuerOf(%q) = %q", p, iss)
		}
	}
}

func TestTargets(t *testing.T) {
	for _, s := range []string{"*", "acme", "acme.*", "office/*", "office/acme", "office/acme.*", "a-b.c"} {
		if !IsTarget(s) {
			t.Errorf("IsTarget(%q)", s)
		}
	}
	for _, s := range []string{"acme*", "*.notes", "acme.*.x", "Acme", "office/", "a/b/c", "", "*/x", "*.*", "/x", "acme.", ".*"} {
		if IsTarget(s) {
			t.Errorf("IsTarget(%q)", s)
		}
	}
	m := []struct {
		target, name string
		want         bool
	}{
		{"*", "acme.notes", true}, {"*", "office/acme.notes", true},
		{"acme.notes", "acme.notes", true}, {"acme.notes", "acme.notes.v2", false},
		{"acme.*", "acme", true}, {"acme.*", "acme.notes", true}, {"acme.*", "acme-x.notes", false},
		{"acme.*", "acmes", false}, {"acme.*", "office/acme.notes", false},
		{"office/*", "office/acme.notes", true}, {"office/*", "acme.notes", false},
		{"office/acme.*", "office/acme.notes", true}, {"office/acme.*", "office/acme", true},
		{"office/acme", "other/acme", false}, {"acme", "office/acme", false}, {"acme*", "acme", false},
	}
	for _, c := range m {
		if TargetMatches(c.target, c.name) != c.want {
			t.Errorf("TargetMatches(%q, %q) != %v", c.target, c.name, c.want)
		}
	}
}

func TestScopes(t *testing.T) {
	for p, want := range map[string]bool{"rookery.*": true, "host.*": true, "sparrow.*": false, "sparrow.hub.*": false,
		"sparrowx.*": true, "rookery": false, "*": false, "a.*.*": false, ".*": false, "Rookery.*": false} {
		if IsScopePattern(p) != want {
			t.Errorf("IsScopePattern(%q) != %v", p, want)
		}
	}
	scope := []string{"rookery.*", "host.*"}
	for name, want := range map[string]bool{"rookery": true, "rookery.hub": true, "host.ab": true, "hostx": false,
		"magpie": false, "host/x": true, "other/rookery": false, "rookery/x": true} {
		if InScope(scope, name) != want {
			t.Errorf("InScope(%q) != %v", name, want)
		}
	}
	for tg, want := range map[string]bool{"*": false, "rookery.*": true, "rookery": true, "host.ab.*": true,
		"host/*": true, "x/y": false, "magpie.*": false, "acme*": false} {
		if TargetInScope(scope, tg) != want {
			t.Errorf("TargetInScope(%q) != %v", tg, want)
		}
	}
	if TargetInScope([]string{"acme.x.*"}, "acme.*") {
		t.Error("a wider target is not in a narrower scope")
	}
	for _, c := range []struct {
		a, b string
		want bool
	}{{"a.*", "a.*", true}, {"a.*", "a.b.*", true}, {"a.b.*", "a.*", true}, {"a.*", "ab.*", false}, {"a.b", "a.*", true}} {
		if ScopesOverlap(c.a, c.b) != c.want {
			t.Errorf("ScopesOverlap(%q, %q) != %v", c.a, c.b, c.want)
		}
	}
}
