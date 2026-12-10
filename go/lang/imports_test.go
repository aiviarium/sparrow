package lang_test

import (
	"os/exec"
	"strings"
	"testing"
)

// The dependency runs one way: Heron builds on Sparrow's Go module, and
// nothing in this module imports Heron's, not even in a test.
func TestNothingImportsHeron(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-test", "-f", "{{.ImportPath}}", "github.com/aiviarium/sparrow/go/...").Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range strings.Fields(string(out)) {
		if p == "github.com/aiviarium/sparrow/heron" || strings.HasPrefix(p, "github.com/aiviarium/sparrow/heron/") {
			t.Errorf("a package of this module imports %s", p)
		}
	}
}
