package types

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/resolve"
)

// check resolves and checks one file and returns its messages.
func check(t *testing.T, src string) []string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "index.spar")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	id, _ := resolve.Canonical(p)
	tr := resolve.New(resolve.NewLoader()).Resolve(id)
	_, ds := Check(tr)
	var out []string
	for _, d := range append(append(diag.List{}, tr.Diags...), ds...) {
		out = append(out, d.Code+": "+d.Message)
	}
	return out
}

func TestCleanFile(t *testing.T) {
	got := check(t, `import("std/doc@2", "std/types@3")

Refund: type {
  id: String
  amount: Money
  window: Duration = "30d"
}

Status: enum {
  OPEN: Self
  DONE: Self
}

let limit = Duration(days = 30)

overview: section {
  | See the [refund](#Refund) and $limit.
  |
  | <tip>Tags are kinds in scope.</tip>
}
`)
	if len(got) > 0 {
		t.Fatalf("unexpected: %v", got)
	}
}

func TestErrors(t *testing.T) {
	cases := []struct{ src, want string }{
		{"import(\"std/types@3\")\nR: type {\n  id: String\n}\nr: R = R(idd = \"x\")\n", "R has no member idd; did you mean id?"},
		{"import(\"std/types@3\")\nR: type {\n  d: Duration = \"thirty days\"\n}\n", "is not a duration"},
		{"import(\"std/types@3\")\nR: type {\n  m: Money = \"40 euros\"\n}\n", "is not an amount of money"},
		{"import(\"std/types@3\")\nR: type {\n  t: Timestamp = \"2026-02-30\"\n}\n", "is not a timestamp"},
		{"import(\"std/types@3\")\nR: type {\n  d: Duration = 30\n}\n", "expected Duration, got a number"},
		{"import(\"std/types@3\")\nR: type {\n  n: Int = \"x\"\n}\n", "expected Int, got a string"},
		{"import(\"std/doc@2\")\nx: section<lage>\n", "unknown flag lage"},
		{"import(\"std/doc@2\")\nx: sektion\n", "unknown kind or type sektion; did you mean section?"},
		{"import(\"std/doc@2\")\nx: abbr(titel = \"x\")\n", "kind abbr takes no argument titel; did you mean title?"},
		{"import(\"std/json@1\", \"std/types@3\", \"std/apis@3\")\nf: format(json.codec, R) {\n  json.keys(\"snake\")\n}\nR: type {}\n", `"snake" is not a value of Case`},
		{"import(\"std/doc@2\")\nx: abbr\n", "kind abbr needs the argument title"},
		{"import(\"std/doc@2\")\n@displey(\"X\")\nx: section\n", "unknown annotation @displey"},
		{"import(\"std/doc@2\")\nx: section {\n  | A [link](#nowhere).\n}\n", "the link to #nowhere doesn't resolve"},
		{"import(\"std/doc@2\")\nx: section {\n  | <warnin>x</warnin>\n}\n", "unknown tag <warnin>"},
		{"import(\"std/doc@2\")\nx: section\nx {\n  nope {\n    a = 1\n  }\n}\n", "x.nope doesn't exist"},
		{"t: task do {\n  log(missing)\n}\n", "unknown name missing"},
		{"t: task do {\n  let a = 1\n  log(\"$a $b\")\n}\n", "unknown name b"},
		{"a = later\nlet later = 1\n", "unknown name later"},
		{"import(\"std/doc@2\")\nx: section {\n  | See [the issue](https://example.com/issues/$nope).\n}\n", "unknown name nope"},
		{"import(\"std/doc@2\")\nx: section {\n  | <code lnag=\"go\">x</code>\n}\n", "<code> takes no attribute lnag; did you mean lang?"},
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

// The standard packages check clean as packages, each at the major its
// package node declares.
func TestStdPackagesCheckClean(t *testing.T) {
	r := resolve.New(resolve.NewLoader())
	ents, err := fs.ReadDir(resolve.StdFS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range ents {
		if !e.IsDir() {
			continue
		}
		major := "1"
		if src, err := fs.ReadFile(resolve.StdFS(), e.Name()+"/package.spar"); err == nil {
			if m := versionMajor.FindSubmatch(src); m != nil {
				major = string(m[1])
			}
		}
		p, ds := r.Package("std/" + e.Name() + "@" + major)
		if p == nil {
			t.Errorf("std/%s: %v", e.Name(), ds)
			continue
		}
		_, cds := Check(p.Tree)
		for _, d := range append(append(ds, p.Tree.Diags...), cds...) {
			t.Errorf("std/%s: %s", e.Name(), d.Message)
		}
	}
}

// versionMajor reads the major of a package node's version, as "2" for
// `package(version = "2.0")`.
var versionMajor = regexp.MustCompile(`package\(version = "(\d+)\.`)

func TestBodyAccepts(t *testing.T) {
	cases := []struct{ src, want string }{
		{"import(\"std/doc@2\")\nx: divider {{ text }}\n", "divider takes no prose"},
		{"import(\"std/doc@2\")\nx: section do {\n  log(\"x\")\n}\n", "section takes no do block"},
		{"import(\"std/doc@2\")\nx: list {\n  note {{ x }}\n}\n", "list doesn't accept note; it accepts item"},
		{"import(\"std/doc@2\")\nx: figure {\n  caption {{ a }}\n  caption {{ b }}\n}\n", "figure accepts at most 1 caption"},
	}
	for _, c := range cases {
		got := check(t, c.src)
		found := false
		for _, g := range got {
			found = found || strings.Contains(g, c.want)
		}
		if !found {
			t.Errorf("%q: want %q, got %v", c.src, c.want, got)
		}
	}
}

// An element that declares a node inside an element of the text that
// declares none stands in that element's body, which decides what it
// accepts where its kind takes child kinds; an element is prose only where
// its content holds text.
func TestNestedElementAccepts(t *testing.T) {
	base := "import(\"std/schema@1\")\n" +
		"screen: kind {\n  accept(prose)\n  accept(kind = pages)\n  accept(kind = blob)\n}\n" +
		"pages: kind {\n  accept(kind = page, max = 1)\n}\n" +
		"page: kind {\n  accept(kind = blob)\n}\n" +
		"blob: kind\n" +
		"shade: kind {\n  accept(prose)\n}\n"
	cases := []struct{ src, want string }{
		// The anonymous <pages> accepts the page; the self-closing and
		// blank-lined members of a page are no prose.
		{"s: screen {{\n  Intro.\n  <pages>\n    <page id=\"one\">\n      <blob />\n      <blob/>\n\n    </page>\n  </pages>\n}}\n", ""},
		// Counted per element around them.
		{"s: screen {{\n  <pages><page id=\"one\"></page></pages>\n  <pages><page id=\"two\"></page></pages>\n}}\n", ""},
		{"s: screen {{\n  <pages><page id=\"one\"></page><page id=\"two\"></page></pages>\n}}\n", "pages accepts at most 1 page"},
		{"s: screen {{\n  <pages><blob id=\"b\" /></pages>\n}}\n", "pages doesn't accept blob; it accepts page"},
		// Directly in the text, the node's kind decides.
		{"s: screen {{\n  <page id=\"one\"></page>\n}}\n", "screen doesn't accept page"},
		// An element that only formats its content leaves it to the node.
		{"s: screen {{\n  <shade><blob id=\"b\" /></shade>\n}}\n", ""},
		{"s: screen {{\n  <shade><page id=\"one\"></page></shade>\n}}\n", "screen doesn't accept page"},
		// Text, an insert or an element in place is still prose.
		{"s: screen {{\n  <pages>\n    <page id=\"one\">\n      Words.\n    </page>\n  </pages>\n}}\n", "page takes no prose"},
		{"s: screen {{\n  <pages><page id=\"one\"><shade>x</shade></page></pages>\n}}\n", "page takes no prose"},
		{"s: screen {{\n  <blob id=\"b\">x</blob>\n}}\n", "blob takes no prose"},
	}
	for _, c := range cases {
		got := strings.Join(check(t, base+c.src), "\n")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%q: want %q, got %q", c.src, c.want, got)
		}
	}
}

// A call takes the first <overload> whose parameters accept its arguments.
func TestOverloads(t *testing.T) {
	base := "import(\"std/schema@1\", \"std/doc@2\")\noverview: section\n" +
		"badge<overload>(label: String): kind(in = [doc.block])\n" +
		"badge<overload>(target: Ref(Any)): kind(in = [doc.block])\n"
	for _, src := range []string{
		"a: badge(\"beta\")\n",
		"a: badge(label = \"beta\")\n",
		"a: badge(target = overview)\n",
		"a: badge(overview)\n",
		"s: section {\n  badge(overview)\n  badge(\"beta\")\n}\n",
	} {
		if got := check(t, base+src); len(got) > 0 {
			t.Errorf("%q: unexpected %v", src, got)
		}
	}
	got := check(t, base+"a: badge(href = \"x\")\n")
	if len(got) == 0 || !strings.Contains(strings.Join(got, "\n"), "takes no argument href") {
		t.Errorf("no overload fits: got %v", got)
	}
	got = check(t, "import(\"std/schema@1\")\n"+
		"w<overload>(n: Int): kind\n"+
		"w<overload>(s: String): kind\n"+
		"a: w(1)\nb: w(\"x\")\nc: w(s = \"x\")\nd: w(n = 1)\n")
	if len(got) > 0 {
		t.Errorf("local overloads: unexpected %v", got)
	}
	got = check(t, "import(\"std/schema@1\")\n"+
		"w<overload>(n: Int): kind\n"+
		"w<overload>(s: String): kind\n"+
		"a: w(true)\n")
	if len(got) != 1 {
		t.Errorf("no overload fits: want one error, got %v", got)
	}
}

// Members of a generic type are read through its arguments, and Patch(T)
// makes every member of T optional.
func TestGenericsAndPatch(t *testing.T) {
	base := "import(\"std/types@3\")\n" +
		"Refund: type {\n  id: String\n  amount: Int\n}\n" +
		"Page(T: Any): type {\n  items: List(T)\n  first: T\n  cursor?: String\n}\n"
	cases := []struct{ src, want string }{
		{"p: Page(Refund) = { items = [{ id = \"a\", amount = 1 }], first = { id = \"b\", amount = 2 } }\n", ""},
		{"p: Page(Refund) = { first = { id = \"b\", amont = 2 } }\n", "Refund has no member amont; did you mean amount?"},
		{"p: Page(Refund) = { items = [{ id = \"a\", amount = \"x\" }] }\n", "expected Int, got a string"},
		{"p: Page(Int) = { items = [1, \"x\"] }\n", "expected Int, got a string"},
		{"p: Patch(Refund) = { amount = 3 }\n", ""},
		{"p: Patch(Refund) = { id = null }\n", ""},
		{"p: Patch(Refund) = { amount = \"x\" }\n", "expected Int, got a string"},
		{"p: Patch(Refund) = { amout = 3 }\n", "Refund has no member amout"},
		{"p: Patch(Refund) = 3\n", "expected Patch, got a number"},
	}
	for _, c := range cases {
		got := strings.Join(check(t, base+c.src), "\n")
		if c.want == "" && got != "" || !strings.Contains(got, c.want) {
			t.Errorf("%q: want %q, got %q", c.src, c.want, got)
		}
	}
}

// A service holds calls and notifications; a call takes prose, its params
// and named examples; an example sets the call's params and states one
// outcome.
func TestServicesAndCalls(t *testing.T) {
	base := "import(\"std/types@3\")\nThing: type { id: String }\nGone: error(404) { title = \"gone\" }\n"
	valid := base + `
@throws(Gone)
store: service {
  | Things.

  get(id: String): call(Thing) =| Returns one thing.
  put(thing: Thing): call(returns = Thing) {
    | Stores a thing.

    stored: example {
      thing = Thing(id = "a")
      returns = Thing(id = "a")
    }
    missing: example {
      thing = Thing(id = "b")
      throws = Gone
    }
    told: example {{ Storing a thing twice keeps one. }}
  }
  tell(thing: Thing): notification
}
`
	if got := check(t, valid); len(got) > 0 {
		t.Errorf("a valid service: %v", got)
	}
	for src, want := range map[string]string{
		"store: service {\n  put(thing: Thing): call(Thing) {\n    e: example {\n      thing = 1\n    }\n  }\n}\n":                      "expected Thing, got a number",
		"store: service {\n  t: type { a: Int }\n}\n":                                                                                   "service doesn't accept type",
		"store: service {\n  put(thing: Thing): call(Thing) {\n    e: example {\n      other = 1\n    }\n  }\n}\n":                      "store.put.e (a example) has no field other",
		"store: service {\n  put(thing: Thing): call(Thing) {\n    e: example {\n      returns = 1\n      returns = 2\n    }\n  }\n}\n": "store.put.e.returns is set twice in one body",
	} {
		got := check(t, base+src)
		found := false
		for _, g := range got {
			found = found || strings.Contains(g, want)
		}
		if !found {
			t.Errorf("%q: want %q, got %v", src, want, got)
		}
	}
}

// A kind's or an annotation's required parameters come first: one after an
// optional or a variadic parameter is reported.
func TestRequiredParamsFirst(t *testing.T) {
	got := check(t, `import("std/schema@1")

x: package(version = "1.0") {
  late(level?: String, actor: Int): kind
  after(items<variadic>: Int, code: Int): annotation
  ok(actor: Int, level?: String, items<variadic>?: Int): kind
}
`)
	want := []string{
		"param-order: required parameter actor follows level; declare required parameters first",
		"param-order: required parameter code follows items; declare required parameters first",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}
