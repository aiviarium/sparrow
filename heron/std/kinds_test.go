package std_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/ast"
	langcheck "github.com/aiviarium/sparrow/go/lang/check"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	"github.com/aiviarium/sparrow/go/lang/syntax"
	"github.com/aiviarium/sparrow/go/lang/types"
	"github.com/aiviarium/sparrow/go/schema"
	_ "github.com/aiviarium/sparrow/heron/std"
)

// These tests check trees against the core's checker and Heron's standard
// packages, which the core's own tests never see: the specification and the
// site kinds, and what stands beside them.

func checkDir(t *testing.T, files map[string]string) (*types.Checker, diag.List) {
	t.Helper()
	dir := t.TempDir()
	for name, src := range files {
		p := filepath.Join(dir, name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	id, _ := resolve.Canonical(filepath.Join(dir, "index.spar"))
	tr := resolve.New(resolve.NewLoader()).Resolve(id)
	c, ds := types.Check(tr)
	return c, append(append(diag.List{}, tr.Diags...), ds...)
}

func msgs(ds diag.List) []string {
	var out []string
	for _, d := range ds {
		out = append(out, d.Code+": "+d.Message)
	}
	return out
}

func check(t *testing.T, src string) []string {
	t.Helper()
	_, ds := checkDir(t, map[string]string{"index.spar": src})
	return msgs(ds)
}

func wantMessages(t *testing.T, got []string, want ...string) {
	t.Helper()
	for _, w := range want {
		found := false
		for _, g := range got {
			found = found || strings.Contains(g, w)
		}
		if !found {
			t.Errorf("no %q in\n%s", w, strings.Join(got, "\n"))
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d diagnostics, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
}

// Every standard package, the core's and Heron's, checks clean as a
// package, each at the major its package node declares.
func TestStdPackagesCheckClean(t *testing.T) {
	r := resolve.New(resolve.NewLoader())
	for _, imp := range resolve.StdImports() {
		p, ds := r.Package(imp)
		if p == nil {
			t.Errorf("%s: %v", imp, ds)
			continue
		}
		_, cds := types.Check(p.Tree)
		for _, d := range append(append(ds, p.Tree.Diags...), cds...) {
			t.Errorf("%s: %s", imp, d.Message)
		}
	}
}

// A tree with a rule, a use case and the std/impl project checks clean.
func TestCleanSpecFile(t *testing.T) {
	got := check(t, `import("std/spec@3")

late: rule {
  if {{ it arrives late }}
  must {{ reject it }}
  example {{ day 31: rejected }}
}
`)
	if len(got) > 0 {
		t.Fatalf("unexpected: %v", got)
	}
}

func TestErrors(t *testing.T) {
	cases := []struct{ src, want string }{
		{"import(\"std/impl@1\")\np: project(path = \".\") {\n  implemnts = []\n}\n", "has no field implemnts; did you mean implements?"},
		{"import(\"std/impl@1\")\np: project(path = \".\")\np {\n  source {\n    urll = \"x\"\n  }\n}\n", "has no field urll"},
		{"import(\"std/site@2\")\nx: section {\n  | <toc depth={true} />\n}\n", "expected Int"},
		{"import(\"std/site@2\")\nx: section {\n  | <toc depth={\"two\"} />\n}\n", "expected Int, got a string"},
	}
	for _, c := range cases {
		got := check(t, c.src)
		found := false
		for _, g := range got {
			if strings.Contains(g, c.want) {
				found = true
			}
		}
		if !found {
			t.Errorf("%q: want %q, got %v", c.src, c.want, got)
		}
	}
}

// The rule's body takes one strength, at most one when and if, an instead
// only under a negative strength, and any number of examples.
func TestRuleBodies(t *testing.T) {
	cases := []struct{ src, want string }{
		{"r: rule {\n  must {{ a }}\n  must_not {{ b }}\n}\n", "rule accepts at most 1 strength node"},
		{"r: rule {\n  must {{ a }}\n  when {{ b }}\n  when {{ c }}\n}\n", "rule accepts at most 1 when"},
		{"r: rule {\n  must_not {{ a }}\n  if {{ b }}\n  if {{ c }}\n}\n", "rule accepts at most 1 if"},
		{"r: rule {\n  must {{ a }}\n  instead {{ b }}\n}\n", "instead stands only under a negative strength, and must is positive"},
		{"r: rule {\n  when {{ a }}\n  instead {{ b }}\n}\n", "instead stands only under a negative strength, must_not or should_not"},
	}
	const head = "import(\"std/spec@3\")\n"
	// Examples repeat, and instead under a negative strength is fine.
	if got := check(t, head+"r: rule {\n  should_not {{ a }}\n  instead {{ b }}\n  example {{ c }}\n  example {{ d }}\n}\n"); len(got) > 0 {
		t.Errorf("a valid rule: %v", got)
	}
	for _, c := range cases {
		got := check(t, head+c.src)
		found := false
		for _, g := range got {
			found = found || strings.Contains(g, c.want)
		}
		if !found {
			t.Errorf("%q: want %q, got %v", c.src, c.want, got)
		}
	}
}

// The kinds of std/spec and std/impl check their bodies,
// their fields and the variants a lifecycle names.
func TestSpecKinds(t *testing.T) {
	base := "import(\"std/spec@3\", \"std/impl@1\")\nStatus: enum {\n  OPEN: Self\n  SHUT: Self\n}\n"
	for src, want := range map[string]string{
		"life: states(Status) {\n  t: transition(Status.OPEN, Status.GONE)\n}\n":                          "Status has no member GONE",
		"life: states(Status) {\n  t: transition(Status.OPEN, Status.SHUT) {\n    must {{ x }}\n  }\n}\n": "transition doesn't accept must",
		"d: decision<accepted> {\n  choice =| x\n}\n":                                                     "unknown kind or type decision",
		"q: rule {\n  must {{ a }}\n  should {{ b }}\n}\n":                                                "rule accepts at most 1 strength node",
		"c: scenario {\n  when {{ a }}\n  when {{ b }}\n}\n":                                              "scenario accepts at most 1 when",
		"a: actor<robot> {{ x }}\n":                                                                       "unknown flag robot",
		"s: persona(nobody) {\n  goals =| w\n}\n":                                                         "unknown name nobody",
		"p: project(path = \".\") {\n  depends_on = [nobody]\n}\n":                                        "unknown name nobody",
		"p: project(path = \".\") {\n  owner = \"x\"\n}\n":                                                "p (a project) has no field owner",
		"p: project(path = \".\") {\n  t: task do {\n    log(\"x\")\n  }\n}\n":                            "",
		"r: rule {{ The system must keep a status. }}\n":                                                  "",
		"g: part {\n  r: rule {\n    must {{ x }}\n  }\n}\n":                                              "",
	} {
		got := check(t, base+src)
		found := want == "" && len(got) == 0
		for _, g := range got {
			found = found || want != "" && strings.Contains(g, want)
		}
		if !found {
			t.Errorf("%q: want %q, got %v", src, want, got)
		}
	}
}

// A call and a notification are touchable: their references may name the
// spec's rules, use cases and parts, which std/types knows only as a
// category, and an example illustrates a scenario.
func TestCallsReferenceSpec(t *testing.T) {
	got := check(t, `import("std/spec@3")

refunds: part {{ The refund desk. }}

late: rule(refunds) {
  must {{ reject it }}
}

happy: scenario(late) {
  given {{ a refund }}
  when {{ it arrives late }}
  then {{ it is rejected }}
}

desk: service(late) {
  reject(id: String): call(late) {
    refused: example(happy) {
      id = "a"
    }
  }
}
`)
	if len(got) > 0 {
		t.Fatalf("unexpected: %v", got)
	}
}

// A kind element's name resolves to a kind, by suffix too; its quoted
// attributes are literals of their parameters' types and braced ones
// expressions; a kind with a heading or a term needs an id; a kind whose
// body is code has no element form; a missing attribute, an unknown one
// and a quoted reference that names nothing are reported; and an
// unquoted value is a syntax error that keeps the element.
func TestElementsCheck(t *testing.T) {
	_, ds := checkDir(t, map[string]string{"index.spar": `import("std/spec@3", "std/site@2")

people: section {
  desk: actor<system> {{ The console. }}
}

ok: section {
  | <rule id="late" refs="desk"><must>refuse it</must></rule>
  | <toc depth="2" /> <toc depth={1 + 1} /> <ref to="desk"/> <ref to="desk">the desk</ref> <tip>A tip.</tip>
}

bad: section {
  | <howto id="h">
  |   <step>No id.</step>
  | </howto>
  |
  | <term>Unnamed.</term> <toc depth="two" /> <toc depth=2 /> <ref to="nobody"/> <ref/> <toc colour="red" />
}
`})
	got := msgs(ds)
	want := []string{
		"syntax: the value of depth needs quotes or braces",
		"unnamed: <step> declares a node and needs an id",
		"unnamed: <term> declares a node and needs an id",
		"type: expected Int, got a string",
		"unresolved: [nobody] names no node",
		"missing-argument: <ref> needs the attribute to",
		"unknown-argument: <toc> takes no attribute colour",
	}
	for _, w := range want {
		found := false
		for _, g := range got {
			if strings.HasPrefix(g, w) {
				found = true
			}
		}
		if !found {
			t.Errorf("no %q in\n%s", w, strings.Join(got, "\n"))
		}
	}
	for _, g := range got {
		if strings.Contains(g, "late") || strings.Contains(g, "kind") && strings.Contains(g, "TIP") {
			t.Errorf("a clean element reported: %s", g)
		}
	}
	if len(got) != len(want) {
		t.Errorf("got %d diagnostics, want %d:\n%s", len(got), len(want), strings.Join(got, "\n"))
	}
}

// A variadic parameter's attribute gives its arguments in order, before
// the named ones: `refs="ok.g"` is `feature(ok.g)` and
// `refs={[ok.g, ok.h]}` is `feature(ok.g, ok.h)`. An `@name` attribute
// is the annotation, as `@display="Three"` is `@display("Three")`, and
// `refs="desk"` reaches desk as a link would.
func TestElementVariadicAttribute(t *testing.T) {
	c, ds := checkDir(t, map[string]string{"index.spar": `import("std/spec@3")

people: section {
  desk: actor<system> {{ The console. }}
}

ok: section {
  g: goal {{ A goal. }}

  h: goal {{ Another goal. }}

  | <feature id="one" refs="ok.g">The first capability.</feature>
  |
  | <feature id="two" refs={[ok.g, ok.h]}>The second capability.</feature>
  |
  | <rule id="three" refs="desk" @display="Three"><must>refuse it</must></rule>
}
`})
	if len(ds) != 0 {
		t.Fatalf("diagnostics: %v", ds)
	}
	for name, want := range map[string]string{"one": "x(ok.g)", "two": "x(ok.g, ok.h)", "three": "x(people.desk)"} {
		var got string
		for _, n := range c.Tree.Root.Child("ok").Children {
			if n.Name == name {
				got = "x" + n.ElementArgs.N.Text()
			}
		}
		if got != want {
			t.Errorf("%s: args %q, want %q", name, got, want)
		}
	}
	var anns []string
	for _, n := range c.Tree.Root.Child("ok").Children {
		if n.Name == "three" {
			for _, a := range n.Annotations {
				anns = append(anns, a.N.Text())
			}
		}
	}
	if got := strings.Join(anns, " "); got != `@display("Three")` {
		t.Errorf("three: annotations %q", got)
	}
}

// A flag whose `on` names a kind resolves only on it: elsewhere each is
// unknown, with where it attaches.
func TestFlagsOnKinds(t *testing.T) {
	got := check(t, `import("std/spec@3", "std/impl@1")

y: feature<security>
z: section<security>
r: rule<external> {
  must {{ x }}
}
`)
	wantMessages(t, got,
		"unresolved: unknown flag security for section; <security> attaches to feature",
		"unresolved: unknown flag external for rule; <external> attaches to project",
	)
}

// The flags of a group are alternatives: a node that carries two of one
// group is an error, wherever they're written.
func TestFlagGroups(t *testing.T) {
	got := check(t, `import("std/spec@3", "std/site@2")

who: actor<person, system> {{ Both. }}
one<person>: actor<agent> {{ On the name and the kind. }}
fine: actor<system> {{ One. }}
site {
  area<tab, menu>(fine)
}
`)
	wantMessages(t, got,
		"flag-group: <person> and <system> are both in the group role; a node carries one of them",
		"flag-group: <person> and <agent> are both in the group role; a node carries one of them",
		"flag-group: <tab> and <menu> are both in the group placement; a node carries one of them",
	)
}

// An unqualified annotation the core declares is the core's, even where an
// imported package declares one of that name, which is written qualified.
func TestCoreAnnotationsWin(t *testing.T) {
	c, ds := checkDir(t, map[string]string{
		"index.spar": `import("std/spec@3", "./shell.spar")

@exit(3)
E: error(500) {
  title = "x"
}

@shell.exit(4)
F: error(500) {
  title = "y"
}
`,
		"shell.spar": "import(\"std/schema@1\")\nshell: package(version = \"1.0\") {\n  exit(code: Int): annotation(on = [types.error])\n}\n",
	})
	if len(ds) > 0 {
		t.Fatalf("%v", ds)
	}
	for name, want := range map[string]resolve.FileID{"E": resolve.StdEntry("spec"), "F": ""} {
		n := c.Tree.Find(name)
		d := c.Refs[ast.Annotation{N: n.Annotations[0].N}.Path().N]
		if d == nil || want != "" && d.Decl.File.ID != want || want == "" && d.Decl.File.ID.IsStd() {
			t.Errorf("%s's @exit resolved to %v", name, d)
		}
	}
}

// A name that means kinds of two packages resolves to the one the
// enclosing body accepts: `if {{ … }}` in a rule is std/spec's condition,
// `<if test={…}>` in a section is std/site's, and a declared `if` in each
// follows its body the same way.
func TestKindsByBody(t *testing.T) {
	c, ds := checkDir(t, map[string]string{
		"index.spar": `import("std/spec@3", "std/site@2")

r: rule {
  if {{ An unwanted situation. }}
  must {{ Hold. }}
}

s: rule {
  unwanted: if {{ Also a condition. }}
  must {{ Hold. }}
}

include("./guide.spar.md")
`,
		"guide.spar.md": "# Guide {#guide}\n\n<if test={true}>Shown.</if>\n\n```sparrow\nshown: if(test = true) {{ A logic tag. }}\n```\n",
	})
	if got := msgs(ds); len(got) != 0 {
		t.Fatalf("the bodies pick their kinds: %v", got)
	}
	anon := false
	for _, ch := range c.Tree.Find("r").Children {
		if d := c.Meta(ch); ch.Shape == resolve.ShapeAnon && types.IsStd(d, "spec", "spec.if") {
			anon = true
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
	if !anon {
		t.Errorf("`if {{ … }}` in a rule is std/spec's condition")
	}
	if d := c.Meta(c.Tree.Find("s.unwanted")); d == nil || !types.IsStd(d, "spec", "spec.if") {
		t.Errorf("a declared if in a rule is std/spec's, got %v", d)
	}
	if !types.IsStd(elemRef, "site", "site.if") {
		t.Errorf("<if test={…}> in a section is std/site's, got %v", elemRef)
	}
	if d := c.Meta(c.Tree.Find("guide.shown")); d == nil || !types.IsStd(d, "site", "site.if") {
		t.Errorf("a declared if in a section is std/site's, got %v", d)
	}
}

// std/site's tabs, conditions and repetition extend std/reactive's and
// keep their names, and a for's `as` names the item inside it alone.
func TestSiteSharesReactive(t *testing.T) {
	c, ds := checkDir(t, map[string]string{"index.spar": `import("std/site@2")

guide: section {
  | <for each={[1, 2]} as="n">Item $n.</for>
  | <if test={true}>Shown.<else>Hidden.</else></if>
  | <tabs>
  |   <tab title="Go">Plain.</tab>
  | </tabs>
}

after: section {
  | Not $n.
}
`})
	wantMessages(t, msgs(ds), "unknown name n")
	var site *resolve.Node
	for _, p := range c.Tree.Imports {
		if p.Name == "std/site" {
			site = p.Node
		}
	}
	if site == nil {
		t.Fatal("std/site isn't imported")
	}
	for _, name := range []string{"if", "else", "for", "tabs", "tab"} {
		k := site.Child(name)
		if x := c.Extends(k); !types.IsStd(x, "reactive", "reactive."+name) {
			t.Errorf("site.%s extends %v, want reactive.%s", name, x, name)
		}
	}
}

// A flag of the prelude sits beside a kind of the same name, and each
// resolves where it's written: std/core's <command> beside std/spec's
// command kind.
func TestFlagBesideKind(t *testing.T) {
	got := check(t, `import("std/spec@3")

serve<command>: task do {
  log("started")
}

checkout: command("heron checkout") {
  | Checks a tree out.
}
`)
	if len(got) != 0 {
		t.Errorf("unexpected: %v", got)
	}
}

// A name that std/site declares as a kind and as a flag or an annotation, as
// `tab` and `lens` are, is each of them where it's written.
func TestSiteNamesTwice(t *testing.T) {
	got := check(t, `import("std/site@2")

guide: section {
  | <tabs>
  |   <tab title="Go">Plain.</tab>
  | </tabs>
}

@lens(user, mine)
page: section {{ Read by users. }}

mine: lens {
  title = "Mine"
}

site {
  area<tab>(guide)
  area<menu>(page)
}
`)
	if len(got) > 0 {
		t.Errorf("unexpected: %v", got)
	}
}

// A member flagged <deprecated> (std/spec) is a field with flag 0x2, the
// drift table's deprecated row.
func TestSparrowDeprecatedField(t *testing.T) {
	dir := t.TempDir()
	src := "import(\"std/sparrow@3\", \"std/spec@3\")\n" + `
shop: service {
  get(id: String): call(Item)
}

Item: type {
  name: String
  label<deprecated>?: String
}

f: sparrow.facet("acme.shop") {
  service(shop) {
    get = method()
  }
}
`
	if err := os.WriteFile(filepath.Join(dir, "index.spar"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	id, _ := resolve.Canonical(filepath.Join(dir, "index.spar"))
	res := langcheck.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("%v", res.Diags)
	}
	m := rpc.Build(res.Tree, res.Checker)
	if len(m.Facets) != 1 || m.Facets[0].Def == nil {
		t.Fatalf("not built: %v", m.Diags)
	}
	f := m.Facets[0]
	var item *rpc.SparrowType
	for _, x := range f.Types {
		if x.Name == "Item" {
			item = x
		}
	}
	if item == nil || len(item.Fields) != 2 || item.Fields[0].Deprecated || !item.Fields[1].Deprecated {
		t.Fatalf("only label is deprecated: %+v", item)
	}
	d := f.Def.Type(item.ID)
	if d.Fields[0].Flags&schema.FieldDeprecated != 0 || d.Fields[1].Flags&schema.FieldDeprecated == 0 {
		t.Errorf("flags: %d, %d", d.Fields[0].Flags, d.Fields[1].Flags)
	}
}
