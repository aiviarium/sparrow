package syntax_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/fixtures"
	"github.com/aiviarium/sparrow/go/lang/syntax"
)

func loadFixtures(t testing.TB) []fixtures.Block {
	t.Helper()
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

func fileName(b fixtures.Block) string { return b.Name() }

func diagString(src string, ds []syntax.Diagnostic) string {
	var sb strings.Builder
	for _, d := range ds {
		l, c := syntax.LineCol(src, d.Start)
		fmt.Fprintf(&sb, "  %d:%d: %s\n", l, c, d.Message)
	}
	return sb.String()
}

// TestFixturesParse: every Sparrow fixture parses losslessly, and fixtures in
// sparrow, sparrow-md, sparrow-macro and sparrow-fragment mode parse without errors.
func TestFixturesParse(t *testing.T) {
	clean := 0
	bs := loadFixtures(t)
	for _, b := range bs {
		tr := syntax.Parse(fileName(b), b.Content)
		if got := tr.Root.Text(); got != b.Content {
			t.Errorf("%s: not lossless", b.File)
			continue
		}
		if b.Mode == fixtures.ModeSparrow || b.Mode == fixtures.ModeProse || b.Mode == fixtures.ModeMacro || b.Mode == fixtures.ModeFragment {
			if len(tr.Diags) > 0 {
				t.Errorf("%s: %d errors:\n%s", b.File, len(tr.Diags), diagString(b.Content, tr.Diags))
				continue
			}
		}
		clean++
	}
	t.Logf("%d/%d Sparrow fixtures parse", clean, len(bs))
}
