package workflows_test

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/check"
	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/gen"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/cli"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

var updateGoldens = flag.Bool("update", false, "update the golden files")

func write(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func checked(t *testing.T, dir string, pkgDirs ...string) *check.Result {
	t.Helper()
	id, err := resolve.Canonical(filepath.Join(dir, "index.heron"))
	if err != nil {
		t.Fatal(err)
	}
	s := check.NewSession()
	if len(pkgDirs) > 0 {
		s.Resolver.PackageDirs = pkgDirs
	}
	res := s.Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("tree: %v", res.Diags)
	}
	return res
}

// runTarget runs `heron generate workflows` in dir, as the command does.
func runTarget(t *testing.T, dir string, out *strings.Builder, pkgDirs ...string) (*gen.Result, error) {
	t.Helper()
	res := checked(t, dir, pkgDirs...)
	r := registry.New()
	workflows.Register(r)
	return gen.Run(context.Background(), r, &gen.Input{Tree: res.Tree, Checker: res.Checker, Dir: dir, Stdout: out}, []string{"workflows"})
}

const planTree = `import("std/doc@2", "std/agents@2", "std/schema@1")

demo: package(version = "1.2")

checks: task do {
  log("checking")
}

review_code: skill {
  | Review a change.
  when_reviewing: trigger {{ reviewing a change }}
}

review_then_fix: workflow {
  | Review a change and fix what it finds.

  change_ready: trigger {{ a change is ready }}

  reviewer: role(review_code) {
    | Read the change.
  }

  fixer: role(review_code) {
    | Fix it.
  }

  plan: step(role = reviewer, out = ["plan"]) {
    | Plan the review.
  }

  review: step(role = reviewer, in = ["plan"], out = ["findings"]) {
    | Review it.

    checks: verify(checks) {{ the checks pass }}
  }

  test: step(role = fixer, after = [], out = ["report"], worktree = true) {
    | Test in parallel.
  }

  approve: gate(after = [review, test]) {
    | Approve the findings.
  }

  fix: step(role = fixer, after = [approve], in = ["findings"]) {
    | Fix it.
  }
}
`

// The plan has the design's keys, orders steps after what they wait on,
// and keeps a gate, a parallel step and a worktree step.
func TestPlanGolden(t *testing.T) {
	dir := write(t, map[string]string{"index.heron": planTree})
	res := checked(t, dir)
	all := workflows.Workflows(res.Tree, res.Checker)
	if len(all) != 1 {
		t.Fatalf("workflows: %d", len(all))
	}
	got, err := workflows.MarshalPlan(workflows.Build(all[0], res.Checker))
	if err != nil {
		t.Fatal(err)
	}
	golden := filepath.Join("testdata", "plan", "review-then-fix.json")
	if *updateGoldens {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, got, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Errorf("plan differs:\n%s\nwant:\n%s", got, want)
	}
}

// A tree without a workflow writes nothing and says so.
func TestWorkflowsNone(t *testing.T) {
	dir := write(t, map[string]string{"index.heron": "import(\"std/doc@2\", \"std/spec@3\")\n\narea: feature {\n  | An area.\n}\n"})
	var out strings.Builder
	res, err := runTarget(t, dir, &out)
	if err != nil || len(res.Written) != 0 || !strings.Contains(out.String(), "no workflows in the tree") {
		t.Errorf("none: %v %v %q", res, err, out.String())
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents")); err == nil {
		t.Error("it wrote a folder")
	}
}

// The manifest removes the plan of a workflow the tree no longer has.
func TestManifestRemovesStale(t *testing.T) {
	dir := write(t, map[string]string{"index.heron": planTree + `
other: workflow {
  | Another.
  ready: trigger {{ another }}
  doer: role {
    | Does.
  }
  one: step(role = doer) {
    | One.
  }
}
`})
	if _, err := runTarget(t, dir, nil); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"review-then-fix.json", "other.json"} {
		if _, err := os.Stat(filepath.Join(dir, ".agents/workflows", name)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(planTree), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := runTarget(t, dir, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents/workflows/other.json")); err == nil {
		t.Error("the stale plan stayed")
	}
	manifest, _ := os.ReadFile(filepath.Join(dir, ".agents/workflows/.heron-workflows.json"))
	if strings.Contains(string(manifest), "other.json") {
		t.Errorf("the manifest still names it: %s", manifest)
	}
}

// A plan file that isn't in the manifest is refused.
func TestForeignFile(t *testing.T) {
	dir := write(t, map[string]string{"index.heron": planTree})
	if err := os.MkdirAll(filepath.Join(dir, ".agents/workflows"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".agents/workflows/review-then-fix.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := runTarget(t, dir, nil)
	if err == nil || !strings.Contains(err.Error(), "exists and wasn't generated; rename the workflow or move the file") {
		t.Errorf("foreign file: %v", err)
	}
}

// skills.workflows is the folder when no --out is given.
func TestTreeOut(t *testing.T) {
	dir := write(t, map[string]string{"index.heron": `import("std/doc@2", "std/agents@2")

skills.{
  workflows = "plans"
}

wf: workflow {
  | A workflow.
  ready: trigger {{ ready }}
  doer: role {
    | Does.
  }
  one: step(role = doer) {
    | One.
  }
}
`})
	if _, err := runTarget(t, dir, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "plans/wf.json")); err != nil {
		t.Errorf("plans/wf.json: %v", err)
	}
}

// A workflow from a package skills.from names is written with its package,
// and two workflows that become one name are an error naming both.
func TestFromPackages(t *testing.T) {
	dir := write(t, map[string]string{
		"pkgs/team/review/package.heron": `import("std/doc@2", "std/agents@2", "std/schema@1")

review: package(version = "1.2") {
  team_review: workflow {
    | Review from the team package.
    ready: trigger {{ reviewing }}
    doer: role {
    | Does.
  }
    one: step(role = doer) {
    | One.
  }
  }
}
`,
		"index.heron": `import("std/doc@2", "std/agents@2", "team/review@1")

skills.{
  from = ["team/review@1"]
}

local_review: workflow {
  | A local workflow.
  ready: trigger {{ ready }}
  doer: role {
    | Does.
  }
  one: step(role = doer) {
    | One.
  }
}
`,
	})
	id, err := resolve.Canonical(filepath.Join(dir, "index.heron"))
	if err != nil {
		t.Fatal(err)
	}
	s := check.NewSession()
	s.Resolver.PackageDirs = []string{filepath.Join(dir, "pkgs")}
	res := s.Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("tree: %v", res.Diags)
	}
	if _, err := runTarget(t, dir, nil, filepath.Join(dir, "pkgs")); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"local-review.json", "team-review.json"} {
		if _, err := os.Stat(filepath.Join(dir, ".agents/workflows", want)); err != nil {
			t.Errorf("%s: %v", want, err)
		}
	}
	team, _ := os.ReadFile(filepath.Join(dir, ".agents/workflows/team-review.json"))
	if !strings.Contains(string(team), `"package": "review@1.2"`) {
		t.Errorf("the package plan: %s", team)
	}

	// A clash with the tree's own workflow.
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(`import("std/doc@2", "std/agents@2", "team/review@1")

skills.{
  from = ["team/review@1"]
}

team_review: workflow {
  | A local workflow.
  ready: trigger {{ ready }}
  doer: role {
    | Does.
  }
  one: step(role = doer) {
    | One.
  }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	res = s.Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("clash tree: %v", res.Diags)
	}
	_, err = runTarget(t, dir, nil, filepath.Join(dir, "pkgs"))
	if err == nil || !strings.Contains(err.Error(), "both become team-review") {
		t.Errorf("clash: %v", err)
	}
}

// heron generate refuses the agent targets and their options: heron agents
// writes those files.
func TestGenerateRefusesAgentTargets(t *testing.T) {
	dir := write(t, map[string]string{"index.heron": planTree})
	r := registry.New()
	cli.Register(r)
	gen.Register(r)
	workflows.Register(r)
	run := func(args ...string) (int, string) {
		var out, errb strings.Builder
		code := langcli.Main(r, append([]string{"generate"}, args...), &registry.Env{Dir: dir, Stdout: &out, Stderr: &errb})
		return code, errb.String()
	}
	for _, args := range [][]string{
		{"workflows"},
		{"--out", "plans", "workflows"},
		{"--out", "plans"},
		{"--level", "strict"},
	} {
		if code, msg := run(args...); code != 2 || !strings.Contains(msg, "agent files are written by heron agents") {
			t.Errorf("%v: %d %q", args, code, msg)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "plans")); err == nil {
		t.Error("it wrote a plans folder")
	}
}
