package types

import (
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/core/ast"
	"github.com/aiviarium/sparrow/heron/internal/core/diag"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/syntax"
)

func msgs(ds diag.List) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Code+": "+d.Message)
	}
	return out
}

// A name that means kinds of two prelude packages resolves to the one the
// enclosing body accepts: `if {{ … }}` in a rule is std/spec's condition,
// `<if test={…}>` in a section is std/doc's, and a declared `if` in each
// follows its body the same way. Nothing imports either package.
func TestPreludeKindsByBody(t *testing.T) {
	c, ds := checkDir(t, map[string]string{
		"index.heron": `
r: rule {
  if {{ An unwanted situation. }}
  must {{ Hold. }}
}

s: rule {
  unwanted: if {{ Also a condition. }}
  must {{ Hold. }}
}

include("./guide.heron.md")
`,
		"guide.heron.md": "# Guide {#guide}\n\n<if test={true}>Shown.</if>\n\n```heron\nshown: if(test = true) {{ A logic tag. }}\n```\n",
	})
	if got := msgs(ds); len(got) != 0 {
		t.Fatalf("the bodies pick their kinds: %v", got)
	}
	var anon *resolve.Node
	for _, ch := range c.Tree.Find("r").Children {
		if ch.Shape == resolve.ShapeAnon {
			if p := calleePath(ch); p != nil && resolve.PathText(p) == "if" {
				anon = ch
			}
		}
	}
	guide := c.Tree.Find("guide")
	var elemRef *resolve.Node
	for _, p := range guide.Prose {
		p.N.Walk(func(m *syntax.Node) bool {
			if m.Kind == syntax.Tag {
				if x := (ast.Tag{N: m}).Path().N; x != nil {
					elemRef = c.Refs[x]
				}
			}
			return true
		})
	}
	if anon == nil || elemRef == nil {
		t.Fatalf("no anonymous if in r or tag in guide")
	}
	if d := c.Meta(anon); d == nil || !IsStd(d, "spec", "spec.if") {
		t.Errorf("`if {{ … }}` in a rule is std/spec's condition, got %v", d)
	}
	if d := c.Meta(c.Tree.Find("s.unwanted")); d == nil || !IsStd(d, "spec", "spec.if") {
		t.Errorf("a declared if in a rule is std/spec's, got %v", d)
	}
	if !IsStd(elemRef, "doc", "doc.if") {
		t.Errorf("<if test={…}> in a section is std/doc's, got %v", elemRef)
	}
	if d := c.Meta(c.Tree.Find("guide.shown")); d == nil || !IsStd(d, "doc", "doc.if") {
		t.Errorf("a declared if in a section is std/doc's, got %v", d)
	}
}

// A kind slot that names kinds of two prelude packages is ambiguous only
// when the enclosing body accepts both or neither, and says the qualified
// form to write.
func TestPreludeKindAmbiguous(t *testing.T) {
	_, ds := checkDir(t, map[string]string{
		"kinds.heron": `import("std/schema@1")

holder: kind {
  accept(kind = spec.if)
  accept(kind = doc.if)
}
`,
		"index.heron": `import("./kinds.heron")

h: holder {
  x: if {{ Which one? }}
}

top: if {{ Which one? }}
`,
	})
	got := msgs(ds)
	want := []string{
		"ambiguous: if is a kind of more than one prelude package: write spec.if or doc.if",
		"ambiguous: if is a kind of more than one prelude package: write spec.if or doc.if",
	}
	if len(got) != len(want) {
		t.Fatalf("want %v, got %v", want, got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("want %q, got %q", want[i], got[i])
		}
	}
}

// A kind of a prelude package beats the same name of an opt-in standard
// package in a kind slot: std/types' service is the baseline, and
// std/proto's binding kind of that name is written qualified.
func TestPreludeKindBeatsOptIn(t *testing.T) {
	c, ds := checkDir(t, map[string]string{"index.heron": `import("std/proto@2")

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
