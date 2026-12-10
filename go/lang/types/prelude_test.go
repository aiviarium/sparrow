package types

import (
	"testing"

	"github.com/aiviarium/sparrow/go/lang/diag"
)

func msgs(ds diag.List) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Code+": "+d.Message)
	}
	return out
}

// A kind of a prelude package beats the same name of an opt-in standard
// package in a kind slot: std/types' service is the baseline, and
// std/proto's binding kind of that name is written qualified.
func TestPreludeKindBeatsOptIn(t *testing.T) {
	c, ds := checkDir(t, map[string]string{"index.heron": `import("std/proto@3")

notes: service {
  | Serves notes.
}

bound: proto.service(notes, "acme.notes.v1") {
}
`})
	if got := msgs(ds); len(got) != 0 {
		t.Fatalf("the prelude's service wins: %v", got)
	}
	if d := c.Meta(c.Tree.Find("notes")); d == nil || !IsStd(d, "types", "types.service") {
		t.Errorf("notes is std/types' service, got %v", d)
	}
	if d := c.Meta(c.Tree.Find("bound")); d == nil || !IsStd(d, "proto", "proto.service") {
		t.Errorf("bound is std/proto's service, qualified, got %v", d)
	}
}

// A kind the tree declares itself keeps its name in a kind slot: the
// prelude's kinds of that name never replace it, and it is not ambiguous
// with them.
func TestLocalKindKeepsItsName(t *testing.T) {
	c, ds := checkDir(t, map[string]string{
		"index.heron": `import("std/schema@1")

if: kind(in = [block]) {
  accept(prose)
}

x: if {{ A condition. }}
`,
	})
	if got := msgs(ds); len(got) != 0 {
		t.Fatalf("a local kind is not ambiguous with the prelude's: %v", got)
	}
	if d := c.Meta(c.Tree.Find("x")); d != c.Tree.Find("if") {
		t.Errorf("x is the tree's own if, got %v", d)
	}
}
