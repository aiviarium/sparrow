package agentsetup

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/cli"
)

func runCheckCommand(t *testing.T, r *registry.Registry, dir string) (int, string, string) {
	t.Helper()
	var out, errb strings.Builder
	code := langcli.Main(r, []string{"check", "."}, &registry.Env{Dir: dir, Stdout: &out, Stderr: &errb})
	return code, out.String(), errb.String()
}

func TestCheckReportsGeneratedEdited(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	data, err := os.ReadFile(filepath.Join(dir, AgentsFile))
	if err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(string(data), "run heron agents to write them", "run heron agents now", 1)
	if !strings.Contains(edited, "run heron agents now") {
		t.Fatalf("the test didn't edit the block:\n%s", data)
	}
	if err := os.WriteFile(filepath.Join(dir, AgentsFile), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errb := runCheckCommand(t, r, dir)
	if code != 1 || !strings.Contains(out, "[generated-edited]") || !strings.Contains(out, "run heron agents") {
		t.Fatalf("exit %d, out %q, err %q", code, out, errb)
	}
}

// A stale output is a warning, so the check still exits 0.
func TestCheckReportsGeneratedStale(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	src := strings.Replace(planTree, "Add a book to the library.", "Add a book to the library for members.", 1)
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errb := runCheckCommand(t, r, dir)
	if code != 0 || !strings.Contains(out, "[generated-stale]") || !strings.Contains(out, "run heron agents") {
		t.Fatalf("exit %d, out %q, err %q", code, out, errb)
	}
}

// A generated file edited by hand is stale, never edited.
func TestCheckEditedGeneratedIsStale(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	file := filepath.Join(dir, ".agents/AGENTS.md")
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, append(data, []byte("\nby hand\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runCheckCommand(t, r, dir)
	if code != 0 || !strings.Contains(out, "[generated-stale]") || strings.Contains(out, "[generated-edited]") {
		t.Fatalf("exit %d, out %q", code, out)
	}
}

// The staleness check is a command-line hook: a registry that doesn't
// install agentsetup, as the language server's session does not, reports
// none of it.
func TestStalenessIsCLIOnly(t *testing.T) {
	dir := scratch(t, planTree)
	if code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	src := strings.Replace(planTree, "Add a book to the library.", "Add a book to the library for members.", 1)
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	r := registry.New()
	cli.Register(r)
	code, out, errb := runCheckCommand(t, r, dir)
	if code != 0 || strings.Contains(out, "generated-") {
		t.Fatalf("exit %d, out %q, err %q", code, out, errb)
	}
}
