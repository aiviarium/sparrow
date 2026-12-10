package cli_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/cli"
)

const planSrc = `import("std/files@1")

@paths("api/**")
api_test: task do {
  log("api_test")
}

@paths("web/*.ts")
web_test: task do {
  log("web_test")
}

@paths("fuzz/**")
@tier("nightly")
fuzz: task do {
  log("fuzz")
}

@needs(api_test)
e2e: task do {
  log("e2e")
}

untracked: task do {
  log("untracked")
}
`

func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.invalid", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.invalid")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func heronPlan(t *testing.T, dir string, args ...string) (int, string, string) {
	t.Helper()
	r := registry.New()
	cli.Register(r)
	e, out, errb := env(dir)
	code := langcli.Main(r, append([]string{"plan"}, args...), e)
	return code, out.String(), errb.String()
}

// heron plan selects the tasks whose @paths match a changed file, those
// that need them, and only the given tier's.
func TestPlan(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": planSrc, "api/a.go": "a", "web/x.ts": "x", "fuzz/f": "f"})
	git(t, dir, "init", "-q")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "one")
	os.WriteFile(filepath.Join(dir, "api", "a.go"), []byte("b"), 0o644)
	os.MkdirAll(filepath.Join(dir, "fuzz", "deep"), 0o755)
	os.WriteFile(filepath.Join(dir, "fuzz", "deep", "g"), []byte("g"), 0o644)
	os.WriteFile(filepath.Join(dir, "web", "nested.ts"), []byte("n"), 0o644)
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "two")

	code, out, errs := heronPlan(t, dir, "--base", "HEAD~1", "--explain")
	if code != 0 {
		t.Fatalf("code %d, err %q", code, errs)
	}
	want := "api_test  api/a.go\ne2e  needs api_test\nfuzz  fuzz/deep/g\nweb_test  web/nested.ts\n"
	if out != want {
		t.Errorf("plan:\n%s\nwant:\n%s", out, want)
	}
	if _, out, _ = heronPlan(t, dir, "--base", "HEAD~1", "--tier", "push"); out != "api_test\ne2e\nweb_test\n" {
		t.Errorf("--tier push: %q", out)
	}
	if _, out, _ = heronPlan(t, dir, "--all"); out != "api_test\ne2e\nfuzz\nweb_test\n" {
		t.Errorf("--all: %q", out)
	}
	if code, _, errs = heronPlan(t, dir); code != 2 || !strings.Contains(errs, "--base") {
		t.Errorf("no --base: %d %q", code, errs)
	}

	// heron run --affected runs them as one run.
	code, _, errs = runHeron(t, dir, "", false, "--affected", "HEAD~1", "--tier", "push")
	if code != 0 {
		t.Fatalf("run --affected: %d %q", code, errs)
	}
	for _, l := range []string{"api_test", "e2e", "web_test"} {
		if !strings.Contains(errs, l+"\n") {
			t.Errorf("run --affected didn't run %s: %q", l, errs)
		}
	}
	if strings.Contains(errs, "fuzz") || strings.Contains(errs, "untracked") {
		t.Errorf("run --affected ran too much: %q", errs)
	}
}

// heron plan reads the change since the merge base, leaves out the files
// ci.plan.ignore names, selects everything for a file ci.plan.everything
// names, and everything for a base that names no commit.
func TestPlanTreeSettings(t *testing.T) {
	src := `import("std/files@1", "std/ci@1")

@paths("api/**")
api_test: task do {
  log("api_test")
}

@paths("web/**")
web_test: task do {
  log("web_test")
}

ci.plan.everything = ["tools.lock"]
ci.plan.ignore = ["**/*.md"]
`
	dir := repo(t, map[string]string{"index.heron": src, "api/a.go": "a", "web/x.ts": "x", "tools.lock": "1"})
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	git(t, dir, "init", "-q", "-b", "main")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "one")
	git(t, dir, "checkout", "-qb", "work")
	write("api/a.go", "b")
	write("api/NOTES.md", "prose")
	git(t, dir, "add", ".")
	git(t, dir, "commit", "-qm", "work")
	// main moves on after the branch was made: its change isn't the branch's.
	git(t, dir, "checkout", "-q", "main")
	write("web/x.ts", "y")
	git(t, dir, "commit", "-qam", "main")
	git(t, dir, "checkout", "-q", "work")

	if _, out, errs := heronPlan(t, dir, "--base", "main", "--explain"); out != "api_test  api/a.go\n" {
		t.Errorf("since the merge base: %q %q", out, errs)
	}
	write("api/a.go", "a")
	git(t, dir, "commit", "-qam", "back")
	if _, out, errs := heronPlan(t, dir, "--base", "main"); out != "" {
		t.Errorf("only prose changed: %q %q", out, errs)
	}
	write("tools.lock", "2")
	git(t, dir, "commit", "-qam", "tools")
	if _, out, errs := heronPlan(t, dir, "--base", "main"); out != "api_test\nweb_test\n" {
		t.Errorf("ci.plan.everything: %q %q", out, errs)
	}
	code, out, errs := heronPlan(t, dir, "--base", "0123456789abcdef0123456789abcdef01234567")
	if code != 0 || out != "api_test\nweb_test\n" || !strings.Contains(errs, "names no commit") {
		t.Errorf("an unknown base: %d %q %q", code, out, errs)
	}
}
