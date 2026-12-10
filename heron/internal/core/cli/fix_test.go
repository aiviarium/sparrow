package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/registry"
)

// `heron lint -fix` applies a diagnostic's first fix that isn't a
// suggestion, and leaves a diagnostic whose fixes are all suggestions, such
// as a spelling correction, for the editor.
func TestFixSkipsSuggestions(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.heron")
	if err := os.WriteFile(f, []byte("| the subtree's utilize\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	ds := diag.List{
		{File: f, Start: 6, End: 15, Code: "Vale.Vale.Spelling", Fixes: []diag.Fix{
			{Title: "Replace with sub tree's", Edits: []diag.Edit{{File: f, Start: 6, End: 15, New: "sub tree's"}}, Suggestion: true},
		}},
		{File: f, Start: 16, End: 23, Code: "Vale.Team.Simple", Fixes: []diag.Fix{
			{Title: "Replace with a guess", Edits: []diag.Edit{{File: f, Start: 16, End: 23, New: "guess"}}, Suggestion: true},
			{Title: "Replace with use", Edits: []diag.Edit{{File: f, Start: 16, End: 23, New: "use"}}},
		}},
	}
	rest, n, err := applyFixes(ds)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(f)
	if n != 1 || len(rest) != 1 || rest[0].Code != "Vale.Vale.Spelling" || string(b) != "| the subtree's use\n" {
		t.Fatalf("applied %d, left %v, file %q", n, rest, b)
	}
}

// TestFixSkipsOverlaps: of two fixes whose edits overlap, or start at one
// offset, the first is applied and the second's finding is left.
func TestFixSkipsOverlaps(t *testing.T) {
	f := filepath.Join(t.TempDir(), "a.heron")
	if err := os.WriteFile(f, []byte("| one two three\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	fix := func(s, e int, new string) []diag.Fix {
		return []diag.Fix{{Title: new, Edits: []diag.Edit{{File: f, Start: s, End: e, New: new}}}}
	}
	ds := diag.List{
		{File: f, Start: 2, End: 9, Code: "a", Fixes: fix(2, 9, "1 2")},
		{File: f, Start: 6, End: 15, Code: "b", Fixes: fix(6, 15, "x")},
		{File: f, Start: 2, End: 2, Code: "c", Fixes: fix(2, 2, "zero ")},
		{File: f, Start: 10, End: 15, Code: "d", Fixes: fix(10, 15, "3")},
	}
	rest, n, err := applyFixes(ds)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(f)
	if n != 2 || len(rest) != 2 || rest[0].Code != "b" || rest[1].Code != "c" || string(b) != "| 1 2 3\n" {
		t.Fatalf("applied %d, left %v, file %q", n, rest, b)
	}
}

// `heron fix` rewrites the deprecated `import = […]` and `include = […]`
// of a tree's files into calls, and the tree then checks clean.
func TestFixCommandRewritesDirectives(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.heron", "import = [\"std/lint@1\"]\n\ninclude = [\n  \"./a.heron\",\n]\n")
	write("a.heron", "include = [\"./b.heron\"]\n")
	write("b.heron", "intro: section {{ Hello. }}\n")
	r := registry.New()
	Register(r)
	var out, errb strings.Builder
	env := &registry.Env{Dir: dir, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
	if code := langcli.Main(r, []string{"fix"}, env); code != 0 {
		t.Fatalf("heron fix: exit %d\n%s%s", code, out.String(), errb.String())
	}
	if !strings.Contains(errb.String(), "applied 3 fixes") {
		t.Errorf("stderr %q", errb.String())
	}
	for name, want := range map[string]string{
		"index.heron": "import(\"std/lint@1\")\n\ninclude(\n  \"./a.heron\",\n)\n",
		"a.heron":     "include(\"./b.heron\")\n",
	} {
		b, _ := os.ReadFile(filepath.Join(dir, name))
		if string(b) != want {
			t.Errorf("%s:\n%s\nwant:\n%s", name, b, want)
		}
	}
	out.Reset()
	if code := langcli.Main(r, []string{"check"}, env); code != 0 || out.Len() > 0 {
		t.Errorf("heron check after the fix: exit %d\n%s", code, out.String())
	}
}

// `heron fix` moves a tree written for the earlier standard packages to the
// ones the binary contains: it rewrites the imports' majors, drops those the
// prelude makes now, imports std/spec and std/site where the tree writes their
// names, and writes the names that moved as they stand now.
func TestFixCommandMovesTreeToCurrentPackages(t *testing.T) {
	dir := t.TempDir()
	write := func(name, src string) {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("index.heron", `import("std/doc@1", "std/lint@1", "std/site@2", "std/types@2")

include("./rules.heron")

guide: section {
  | <toc depth="2" />
}

late: rule {
  must {{ reject it }}
  e: example {{ day 31 }}
}

pages: site.tabs {
  one: site.tab("One")
}
`)
	write("rules.heron", "early: rule {\n  must {{ accept it }}\n}\n")
	r := registry.New()
	Register(r)
	var out, errb strings.Builder
	env := &registry.Env{Dir: dir, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
	if code := langcli.Main(r, []string{"fix"}, env); code != 0 {
		t.Fatalf("heron fix: exit %d\n%s%s", code, out.String(), errb.String())
	}
	b, _ := os.ReadFile(filepath.Join(dir, "index.heron"))
	for _, want := range []string{`import("std/lint@1", "std/site@2", "std/spec@3")`, "e: example {{ day 31 }}", "pages: site.tabs {", `one: site.tab("One")`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("index.heron lacks %q:\n%s", want, b)
		}
	}
	out.Reset()
	if code := langcli.Main(r, []string{"check"}, env); code != 0 || out.Len() > 0 {
		t.Errorf("heron check after the fix: exit %d\n%s", code, out.String())
	}
}

// `heron fix` moves bindings to the 3.0 packages of std/http, std/jsonrpc
// and std/proto and keeps what they bound: one that listed calls gains
// `only`, `all_calls` goes since every binding binds all by default now, one
// that listed none stays, and a facet's `gateway(…)` statement goes. The
// tree then checks clean.
func TestFixCommandMovesBindings(t *testing.T) {
	dir := t.TempDir()
	src := `import("std/schema@1", "std/types@3", "std/http@2", "std/proto@2", "std/jsonrpc@2", "std/sparrow@2")

x: service {
  a(): call
  b(): call
}

x_http: http.binding(x) {
  a = get("/a")
}

x_grpc: proto.service<all_calls>(x, "a.v1") {}

x_rpc: jsonrpc.binding(x) {}

x_sparrow: sparrow.facet("acme.x") {
  gateway("/sparrow/call")

  service(x) {
    a = method()
    b = method()
  }
}
`
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := registry.New()
	Register(r)
	var out, errb strings.Builder
	env := &registry.Env{Dir: dir, Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errb}
	if code := langcli.Main(r, []string{"fix"}, env); code != 0 {
		t.Fatalf("heron fix: exit %d\n%s%s", code, out.String(), errb.String())
	}
	b, _ := os.ReadFile(filepath.Join(dir, "index.heron"))
	for _, want := range []string{
		`"std/http@3", "std/proto@3", "std/jsonrpc@3", "std/sparrow@3"`,
		"x_http: http.binding<only>(x) {",
		`x_grpc: proto.service(x, "a.v1") {}`,
		"x_rpc: jsonrpc.binding(x) {}",
	} {
		if !strings.Contains(string(b), want) {
			t.Errorf("index.heron lacks %q:\n%s", want, b)
		}
	}
	if strings.Contains(string(b), "gateway") || strings.Contains(string(b), "all_calls") {
		t.Errorf("index.heron keeps what is gone:\n%s", b)
	}
	out.Reset()
	if code := langcli.Main(r, []string{"check"}, env); code != 0 || out.Len() > 0 {
		t.Errorf("heron check after the fix: exit %d\n%s", code, out.String())
	}
}
