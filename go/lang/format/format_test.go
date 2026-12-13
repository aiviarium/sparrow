package format_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/fixtures"
	"github.com/aiviarium/sparrow/go/lang/format"
)

func sparrowFixtures(t *testing.T) []fixtures.Block {
	bs, err := fixtures.Load(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	var out []fixtures.Block
	for _, b := range bs {
		if b.IsSparrow() {
			out = append(out, b)
		}
	}
	return out
}

// TestFixturesFormatToThemselves: the design's examples are already in
// canonical form.
func TestFixturesFormatToThemselves(t *testing.T) {
	n := 0
	bs := sparrowFixtures(t)
	for _, b := range bs {
		got := format.Source(b.Name(), b.Content)
		if got != b.Content {
			t.Errorf("%s does not format to itself:\n%s", b.File, diff(b.Content, got))
			continue
		}
		n++
	}
	t.Logf("%d/%d fixtures format to themselves", n, len(bs))
}

// TestIdempotent: formatting a formatted file changes nothing, also for
// files whose layout was scrambled first.
func TestIdempotent(t *testing.T) {
	for _, b := range sparrowFixtures(t) {
		for _, src := range []string{b.Content, scramble(b.Content)} {
			once := format.Source(b.Name(), src)
			twice := format.Source(b.Name(), once)
			if once != twice {
				t.Errorf("%s: not idempotent:\n%s", b.File, diff(once, twice))
			}
		}
	}
}

// scramble changes every line's indentation and adds trailing spaces,
// which formatting must undo or at least settle.
func scramble(src string) string {
	lines := strings.Split(src, "\n")
	for i, l := range lines {
		lines[i] = strings.Repeat(" ", i%5) + strings.TrimLeft(l, " ") + strings.Repeat(" ", i%2)
	}
	return strings.Join(lines, "\n")
}

func TestLayout(t *testing.T) {
	cases := []struct{ in, want string }{
		{"a: b {\nc = 1   \n\n\n   d = 2\n}", "a: b {\n  c = 1\n\n  d = 2\n}\n"},
		{"x = f(\n1,\n    2,\n)\n", "x = f(\n  1,\n  2,\n)\n"},
		{"x =\n| one\n    | two\ny = 1", "x =\n  | one\n  | two\ny = 1\n"},
		{"s: section {{\n      Text\n        indented\n  }}", "s: section {{\n  Text\n    indented\n}}\n"},
		{"t: task do {\nif a {\nb()\n} else {\nc()\n}\n}", "t: task do {\n  if a {\n    b()\n  } else {\n    c()\n  }\n}\n"},
		{"\n\n/// Doc\n  a: b\n\n\n", "/// Doc\na: b\n"},
	}
	for _, c := range cases {
		if got := format.Source("t.spar", c.in); got != c.want {
			t.Errorf("%q\n got %q\nwant %q", c.in, got, c.want)
		}
	}
}

// Elements in {{ }} prose keep their indentation relative to the block:
// nesting, attributes on lines of their own and closing tags, while the
// block as a whole is shifted, and a braced expression spanning lines is
// laid out as code (sparrow.language.markup.tags.indentation_kept).
func TestElementIndentation(t *testing.T) {
	nested := "v: view {{\n" +
		"  <state id=\"n\" type={Int} />\n" +
		"\n" +
		"  <split>\n" +
		"    <pane id=\"a\">\n" +
		"      <button\n" +
		"        set={n}\n" +
		"        value={n + 1}\n" +
		"      >Add</button>\n" +
		"      <for each={rows} as=\"row\" key=\"id\">\n" +
		"        **$row.name** · $row.count\n" +
		"      </for>\n" +
		"    </pane>\n" +
		"  </split>\n" +
		"}}\n"
	flat := "n: note {{\n  <details>\n  Text\n\n  - a\n    - b\n  </details>\n}}\n"
	cases := []struct{ in, want string }{
		{nested, nested},
		{flat, flat},
		{
			"v: view {{\n      <split>\n        <pane />\n      </split>\n  }}",
			"v: view {{\n  <split>\n    <pane />\n  </split>\n}}\n",
		},
		{
			"a: b {\nv: view {{\n<if test={x}>\n  <warning>W</warning>\n</if>\n}}\n}",
			"a: b {\n  v: view {{\n    <if test={x}>\n      <warning>W</warning>\n    </if>\n  }}\n}\n",
		},
		{
			"v: view {{\n  <record\n    of={f(\n  a = 1,\n)}\n  />\n}}\n",
			"v: view {{\n  <record\n    of={f(\n      a = 1,\n    )}\n  />\n}}\n",
		},
	}
	for _, c := range cases {
		got := format.Source("t.spar", c.in)
		if got != c.want {
			t.Errorf("%q:\n%s", c.in, diff(c.want, got))
		}
		if again := format.Source("t.spar", got); again != got {
			t.Errorf("%q: not idempotent:\n%s", c.in, diff(got, again))
		}
	}
}

func diff(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	var sb strings.Builder
	for i := 0; i < len(al) || i < len(bl); i++ {
		var x, y string
		if i < len(al) {
			x = al[i]
		}
		if i < len(bl) {
			y = bl[i]
		}
		if x != y {
			fmt.Fprintf(&sb, "  line %d:\n    - %q\n    + %q\n", i+1, x, y)
		}
	}
	return sb.String()
}

// The formatter keeps every link as written: a short link isn't expanded
// and a node link isn't shortened.
func TestLinksKept(t *testing.T) {
	src := "a: section {\n  | See [b], [`a.b`] and [the b](#a.b).\n\n  b: section {}\n}\n"
	if got := format.Source("t.spar", src); got != src {
		t.Errorf("links changed:\n%s", diff(src, got))
	}
}

// The formatter keeps each node in the form it was written in: a Markdown
// form stays Markdown and an element stays an element, in a prose file
// and in `|` lines alike.
func TestElementFormsKept(t *testing.T) {
	for _, name := range []string{"index.spar", "guide.spar.md"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "heron", "internal", "tools", "docs", "testdata", "elements", name))
		if err != nil {
			t.Fatal(err)
		}
		if got := format.Source(name, string(b)); got != string(b) {
			t.Errorf("%s changed:\n%s", name, diff(string(b), got))
		}
	}
}
