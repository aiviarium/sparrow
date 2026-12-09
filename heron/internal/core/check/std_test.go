package check_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/core/check"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/std"
)

// versionMajorRE reads the major of a package node's version, as "2" for
// `package(version = "2.0")`.
var versionMajorRE = regexp.MustCompile(`package\(version = "(\d+)\.`)

// Every standard package is read and checked like any other: a tree that
// imports all of them, each at the major its package node declares,
// resolves with no diagnostics, and each package's own declarations
// type-check clean.
func TestEveryStdPackageChecks(t *testing.T) {
	dirs, err := fs.ReadDir(std.FS, ".")
	if err != nil {
		t.Fatal(err)
	}
	major := func(dir string) string {
		src, err := fs.ReadFile(std.FS, dir+"/package.heron")
		if err != nil {
			return "1"
		}
		if m := versionMajorRE.FindSubmatch(src); m != nil {
			return string(m[1])
		}
		return "1"
	}
	var imports []string
	for _, d := range dirs {
		if d.IsDir() {
			imports = append(imports, `"std/`+d.Name()+`@`+major(d.Name())+`"`)
		}
	}
	if len(imports) < 18 {
		t.Fatalf("only %d standard packages: %v", len(imports), imports)
	}
	p := filepath.Join(t.TempDir(), "index.heron")
	src := "import(" + strings.Join(imports, ", ") + ")\n"
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	id, _ := resolve.Canonical(p)
	res := check.NewSession().Check(id)
	for _, d := range res.Diags {
		t.Errorf("%s: %s", d.Code, d.Message)
	}
	// Each package's own declarations type-check as an entry point's do.
	for _, pkg := range res.Tree.Imports {
		c := types.New(pkg.Tree)
		for _, n := range append(append([]*resolve.Node(nil), pkg.Tree.Root.Children...), pkg.Tree.Root) {
			for _, d := range c.CheckNode(n) {
				t.Errorf("%s: %s: %s", pkg.Name, d.Code, d.Message)
			}
		}
	}
}
