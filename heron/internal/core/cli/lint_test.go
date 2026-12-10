package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/cli"
	"github.com/aiviarium/sparrow/heron/internal/core/lint"
)

func repo(t *testing.T, files map[string]string) string {
	dir := t.TempDir()
	for n, s := range files {
		p := filepath.Join(dir, n)
		os.MkdirAll(filepath.Dir(p), 0o755)
		os.WriteFile(p, []byte(s), 0o644)
	}
	return dir
}

// TestSampleLint proves that a lint registered from
// outside the unit runs through `heron lint` like the core ones.
func TestSampleLint(t *testing.T) {
	r := registry.New()
	cli.Register(r)
	r.MustAddLint(registry.Lint{Name: "sample-no-todo", Summary: "flags nodes named todo", Run: func(in any) {
		li := in.(*lint.Input)
		li.Tree.Walk(func(n *resolve.Node) {
			if n.Name == "todo" {
				li.Report(n, n.Decl, diag.Warning, "a node named todo")
			}
		})
	}})
	dir := repo(t, map[string]string{
		"index.heron": "todo: section\n@lint(allow = [\"sample-no-todo\"])\nx: section {\n  todo: section\n}\n",
	})
	e, out, _ := env(dir)
	if code := langcli.Main(r, []string{"lint"}, e); code != 1 {
		t.Fatalf("code %d: %s", code, out)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 1 || !strings.Contains(lines[0], "index.heron:1:1: warning: a node named todo [sample-no-todo]") {
		t.Errorf("out %q", out)
	}
	e, out, _ = env(dir)
	if code := langcli.Main(r, []string{"lint", "--json"}, e); code != 1 || !strings.Contains(out.String(), `"code": "sample-no-todo"`) {
		t.Errorf("json: %d %s", code, out)
	}
}
