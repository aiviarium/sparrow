package check

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/resolve"
)

func profileTree(t *testing.T, src string) *Result {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "index.spar")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	id, err := resolve.Canonical(p)
	if err != nil {
		t.Fatal(err)
	}
	return NewSession().Check(id)
}

// A node or group under @profile(name) is read only in that profile, and
// groups are flattened into the surrounding scope when they are kept.
func TestProfilesKeepAndDrop(t *testing.T) {
	src := `import("std/env@1")

kept: note {{ Kept in every profile. }}

@profile(staging) staging_only: note {{ Only in staging. }}

@profile(staging) .{
  grouped: note {{ Only in staging, through a group. }}
}
`
	for profile, want := range map[string][]string{
		"":        {"kept"},
		"default": {"kept"},
		"staging": {"kept", "staging_only", "grouped"},
	} {
		t.Run(profile, func(t *testing.T) {
			dir := t.TempDir()
			p := filepath.Join(dir, "index.spar")
			if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
				t.Fatal(err)
			}
			id, err := resolve.Canonical(p)
			if err != nil {
				t.Fatal(err)
			}
			s := NewSession()
			s.Resolver.Profile = profile
			res := s.Check(id)
			if res.Diags.HasErrors() {
				t.Fatalf("%v", res.Diags)
			}
			for _, name := range []string{"kept", "staging_only", "grouped"} {
				got := res.Tree.Find(name) != nil
				wanted := false
				for _, w := range want {
					if w == name {
						wanted = true
					}
				}
				if got != wanted {
					t.Errorf("%s: present %v, want %v", name, got, wanted)
				}
			}
		})
	}
}

// env.profile is set by the checker, so a tree that amends it is reported.
func TestProfileSetByChecker(t *testing.T) {
	res := profileTree(t, `import("std/env@1")

env.profile = "staging"
`)
	if !res.Diags.HasErrors() {
		t.Fatal("amending env.profile checked clean")
	}
	found := false
	for _, d := range res.Diags {
		if strings.Contains(d.Message, "set by the checker") {
			found = true
		}
	}
	if !found {
		t.Fatalf("no set-by-checker diagnostic: %v", res.Diags)
	}
}
