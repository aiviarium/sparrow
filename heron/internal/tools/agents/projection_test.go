package agents_test

import (
	"flag"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/core/check"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
)

// tree writes a case's files into a folder, with the entry as index.heron,
// and checks it.
func tree(t *testing.T, files map[string]string) (*resolve.Tree, *check.Result, string) {
	t.Helper()
	dir := t.TempDir()
	for name, src := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	id, err := resolve.Canonical(filepath.Join(dir, "index.heron"))
	if err != nil {
		t.Fatal(err)
	}
	res := check.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("the case doesn't check: %v", res.Diags)
	}
	return res.Tree, res, dir
}

// projectCase is one golden case: a tree, and the runs written under
// testdata/projection/<name>/<run>/.
type projectCase struct {
	name  string
	files map[string]string
	runs  []projectRun
}

type projectRun struct {
	name  string
	input agents.Input
	// leave names path prefixes the golden doesn't hold.
	leave []string
}

// A golden case writes every file of each run, and its warnings.
func goldenProjection(t *testing.T, c projectCase) {
	t.Helper()
	tr, res, _ := tree(t, c.files)
	for _, run := range c.runs {
		in := run.input
		in.Tree, in.Checker = tr, res.Checker
		out, err := agents.Project(in)
		if err != nil {
			t.Fatalf("%s/%s: %v", c.name, run.name, err)
		}
		root := filepath.Join("testdata", "projection", c.name, run.name)
		got := map[string]string{}
	files:
		for _, f := range out.Files {
			for _, prefix := range run.leave {
				if strings.HasPrefix(f.Path, prefix) {
					continue files
				}
			}
			got[f.Path] = string(f.Content)
		}
		var warns []string
		for _, w := range out.Warnings {
			warns = append(warns, w.Code+": "+w.Message)
		}
		got["WARNINGS.txt"] = strings.Join(warns, "\n")
		if len(warns) > 0 {
			got["WARNINGS.txt"] += "\n"
		}
		if len(warns) == 0 {
			delete(got, "WARNINGS.txt")
		}
		if *updateGoldens {
			os.RemoveAll(root)
			for p, content := range got {
				full := filepath.Join(root, filepath.FromSlash(p))
				if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			continue
		}
		want := map[string]string{}
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			b, _ := os.ReadFile(p)
			want[filepath.ToSlash(rel)] = string(b)
			return nil
		})
		var paths []string
		for p := range got {
			paths = append(paths, p)
		}
		for p := range want {
			if _, ok := got[p]; !ok {
				paths = append(paths, p)
			}
		}
		sort.Strings(paths)
		for _, p := range paths {
			g, gok := got[p]
			w, wok := want[p]
			switch {
			case !wok:
				t.Errorf("%s/%s: %s is written but has no golden", c.name, run.name, p)
			case !gok:
				t.Errorf("%s/%s: %s is golden but isn't written", c.name, run.name, p)
			case g != w:
				t.Errorf("%s/%s: %s differs:\n%s\nwant:\n%s", c.name, run.name, p, g, w)
			}
		}
	}
}

var updateGoldens = flag.Bool("update", false, "update the golden files")
