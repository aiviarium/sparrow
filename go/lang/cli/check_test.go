package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/cli"
	_ "github.com/aiviarium/sparrow/go/lang/internal/stdtest"
	"github.com/aiviarium/sparrow/go/lang/registry"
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

func TestCheckCommand(t *testing.T) {
	r := registry.New()
	cli.Register(r)
	dir := repo(t, map[string]string{
		"index.heron": "import(\"std/doc@1\")\nx: sektion\n",
	})
	e, out, _ := env(dir)
	if code := cli.Main(r, []string{"check"}, e); code != 1 {
		t.Fatalf("code %d, out %s", code, out)
	}
	if !strings.Contains(out.String(), "index.heron:2:4: error: unknown kind or type sektion; did you mean section? [unresolved]") {
		t.Errorf("out %q", out)
	}
	os.WriteFile(filepath.Join(dir, "index.heron"), []byte("import(\"std/doc@1\")\nx: section {\n  title_ok = 1\n}\n"), 0o644)
	e, out, _ = env(dir)
	if code := cli.Main(r, []string{"check", "--json", "index.heron"}, e); code != 1 {
		t.Fatalf("json: code %d", code)
	}
	var docs []struct {
		Entry       string
		Diagnostics []struct {
			Code string
			Line int
		}
		Tree struct {
			Children []struct {
				Name, Kind string
			}
		}
	}
	if err := json.Unmarshal(out.Bytes(), &docs); err != nil {
		t.Fatalf("%v: %s", err, out)
	}
	if len(docs) != 1 || docs[0].Entry != "index.heron" || len(docs[0].Diagnostics) != 1 || docs[0].Diagnostics[0].Code != "unknown-field" || docs[0].Diagnostics[0].Line != 3 {
		t.Errorf("json: %s", out)
	}
	if len(docs[0].Tree.Children) != 1 || docs[0].Tree.Children[0].Kind != "doc.section" {
		t.Errorf("json tree: %s", out)
	}
}
