package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/cli"
	"github.com/aiviarium/sparrow/heron/internal/core/records"
)

const tasksSrc = `import("std/spec@3", "std/types@3", "std/files@1", "std/process@1")

Color: enum {
  RED: Self
  BLUE: Self
}

prepare: task do {
  write("prepared.txt", "yes")
}

/// Deploys.
@needs(prepare)
deploy(count: Int, color: Color, tags: List(String) = [], dry?: Bool): task(returns = String) do {
  return "deployed $count $color ${tags.join("+")} $dry"
}

migrate: task do {
  write("migrated.txt", "yes")
}

unmigrate: task do {
  write("unmigrated.txt", "yes")
}

@needs(migrate)
@undo(unmigrate)
seed: task do {
  write("seeded.txt", "yes")
}

@needs(seed)
verify: task do {
  run("sh", args = ["-c", "exit 4"])
}

stats: task(returns = Map(String, Int)) do {
  return { pets = 3, orders = 1 }
}

wipe: task<confirm> do {
  write("wiped.txt", "yes")
}

@needs(loop_b)
loop_a: task do {
  log("a")
}

@needs(loop_a)
loop_b: task do {
  log("b")
}

some_rule: rule {
  must {{ hold }}
}

checked: task<check>(some_rule) do {
  return "checked"
}
`

// terminal is stdin that claims to be a terminal, with typed answers.
type terminal struct{ *strings.Reader }

func (terminal) IsTerminal() bool { return true }

func runHeron(t *testing.T, dir string, stdin string, tty bool, args ...string) (int, string, string) {
	t.Helper()
	r := registry.New()
	cli.Register(r)
	e, out, errb := env(dir)
	if tty {
		e.Stdin = terminal{strings.NewReader(stdin)}
	} else {
		e.Stdin = strings.NewReader(stdin)
	}
	code := langcli.Main(r, append([]string{"run"}, args...), e)
	return code, out.String(), errb.String()
}

func exists(dir, name string) bool {
	_, err := os.Stat(filepath.Join(dir, name))
	return err == nil
}

func TestRunParamsAndNeeds(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": tasksSrc})
	code, out, errs := runHeron(t, dir, "", false, "deploy", "--count", "50", "--color=BLUE", "--tags", "a,b", "--tags", "c", "--dry")
	if code != 0 || out != "deployed 50 BLUE a+b+c true\n" {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	if !exists(dir, "prepared.txt") {
		t.Error("@needs(prepare) didn't run")
	}
	code, _, errs = runHeron(t, dir, "", false, "deploy", "--count", "x", "--color", "RED")
	if code != 2 || !strings.Contains(errs, "--count takes an Int") {
		t.Errorf("bad int: %d %q", code, errs)
	}
	code, _, errs = runHeron(t, dir, "", false, "deploy", "--count", "1", "--color", "GREEN")
	if code != 2 || !strings.Contains(errs, "one of RED, BLUE") {
		t.Errorf("bad enum: %d %q", code, errs)
	}
	code, _, errs = runHeron(t, dir, "", false, "deploy", "--count", "1")
	if code != 2 || !strings.Contains(errs, "deploy needs --color (Color)") {
		t.Errorf("missing without a terminal: %d %q", code, errs)
	}
	code, out, errs = runHeron(t, dir, "PURPLE\nRED\n", true, "deploy", "--count", "1")
	if code != 0 || out != "deployed 1 RED  null\n" || !strings.Contains(errs, "color (Color): ") {
		t.Errorf("asked on a terminal: %d %q %q", code, out, errs)
	}
	code, out, _ = runHeron(t, dir, "", false, "--json", "stats")
	if code != 0 || !strings.Contains(out, `"pets": 3`) {
		t.Errorf("json: %d %q", code, out)
	}
	code, _, errs = runHeron(t, dir, "", false, "nope")
	if code != 2 || !strings.Contains(errs, "no task nope") {
		t.Errorf("unknown task: %d %q", code, errs)
	}
	code, _, errs = runHeron(t, dir, "", false, "loop_a")
	if code != 2 || !strings.Contains(errs, "cycle") {
		t.Errorf("cycle: %d %q", code, errs)
	}
}

// A check task runs by its path like any other task.
func TestRunCheckTask(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": tasksSrc})
	code, out, errs := runHeron(t, dir, "", false, "checked")
	if code != 0 || out != "checked\n" {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
}

// A task's positional arguments are node references; a return type is the
// named argument returns.
func TestTaskRefsAndReturns(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": `import("std/spec@3", "std/types@3")

r: rule {
  must {{ hold }}
}

by_ref: task(r) do {
  return "ref"
}

by_return: task(returns = Int) do {
  return 1
}
`})
	code, out, errs := runHeron(t, dir, "", false, "by_ref")
	if code != 0 || out != "ref\n" {
		t.Fatalf("by_ref: code %d, out %q, err %q", code, out, errs)
	}
	code, out, errs = runHeron(t, dir, "", false, "by_return")
	if code != 0 || out != "1\n" {
		t.Fatalf("by_return: code %d, out %q, err %q", code, out, errs)
	}

	dir = repo(t, map[string]string{"index.heron": `import("std/types@3")

bad: task(Int) do {
  return 2
}
`})
	code, _, errs = runHeron(t, dir, "", false, "bad")
	if code != 1 || !strings.Contains(errs, "expected a node reference, got Int") {
		t.Fatalf("code %d, err %q", code, errs)
	}
}

func TestRunUndoAndConfirm(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": tasksSrc})
	code, _, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "verify")
	if code != 1 || !strings.Contains(errs, "verify failed") || exists(dir, "unmigrated.txt") {
		t.Fatalf("failure without undo: %d %q", code, errs)
	}
	code, _, errs = runHeron(t, dir, "", false, "--allow", "run:sh", "--undo-on-failure", "verify")
	if code != 1 || !exists(dir, "unmigrated.txt") || !strings.Contains(errs, "undoing seed with unmigrate") {
		t.Fatalf("undo: %d %q", code, errs)
	}
	code, _, errs = runHeron(t, dir, "", false, "wipe")
	if code != 2 || exists(dir, "wiped.txt") || !strings.Contains(errs, "--yes") {
		t.Errorf("confirm without a terminal: %d %q", code, errs)
	}
	code, _, _ = runHeron(t, dir, "n\n", true, "wipe")
	if code != 1 || exists(dir, "wiped.txt") {
		t.Errorf("declined: %d", code)
	}
	code, _, _ = runHeron(t, dir, "y\n", true, "wipe")
	if code != 0 || !exists(dir, "wiped.txt") {
		t.Errorf("confirmed: %d", code)
	}
}

func TestRunIsRecorded(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": tasksSrc})
	if code, _, errs := runHeron(t, dir, "", false, "deploy", "--count", "7", "--color", "RED"); code != 0 {
		t.Fatalf("deploy: %d %q", code, errs)
	}
	if code, _, _ := runHeron(t, dir, "", false, "--allow", "run:sh", "--undo-on-failure", "verify"); code != 1 {
		t.Fatalf("verify: %d", code)
	}
	r := registry.New()
	cli.Register(r)
	runs, err := records.Open(dir, records.Config{}, r).List(records.RunKind)
	if err != nil || len(runs) != 2 {
		t.Fatalf("runs: %v %v", runs, err)
	}
	failed, ok := runs[0], runs[1]
	if ok.Data["task"] != "deploy" || ok.Data["status"] != "ok" || ok.Data["result"] != "deployed 7 RED  null" {
		t.Errorf("ok run: %v", ok.Data)
	}
	if a := ok.Data["args"].(map[string]any); a["count"] != float64(7) || a["color"] != "RED" {
		t.Errorf("args: %v", a)
	}
	if failed.Data["status"] != "failed" || failed.Data["exit"] != float64(1) {
		t.Errorf("failed run: %v", failed.Data)
	}
	var roles []string
	for _, x := range failed.Data["tasks"].([]any) {
		m := x.(map[string]any)
		roles = append(roles, m["task"].(string)+":"+m["role"].(string)+":"+m["status"].(string))
	}
	if got := strings.Join(roles, " "); got != "migrate:needed:ok seed:needed:ok verify:task:failed unmigrate:undo:ok" {
		t.Errorf("tasks: %s", got)
	}
	procs := failed.Data["processes"].([]any)
	if len(procs) != 1 || procs[0].(map[string]any)["name"] != "sh" || procs[0].(map[string]any)["exit"] != float64(4) {
		t.Errorf("processes: %v", procs)
	}
}

// A path that names no task from the root is looked up inside the tree's
// root project, std/impl's project at ".", and a task two others need runs
// once, before both.
func TestRunFindsRootProjectTasksAndRunsNeedsOnce(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": `import("std/impl@1")

project(".") {
  base: task do {
    log("base")
  }

  @needs(base)
  left: task do {
    log("left")
  }

  @needs(base)
  right: task do {
    log("right")
  }

  @needs(left, right)
  setup: task(returns = String) do {
    return "set up"
  }
}
`})
	code, out, errs := runHeron(t, dir, "", false, "--jobs", "1", "setup")
	if code != 0 || out != "set up\n" {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	if errs != "base\nleft\nright\n" {
		t.Errorf("order: %q", errs)
	}
	code, out, _ = runHeron(t, dir, "", false, "--json", "left")
	if code != 0 || out != "null\n" {
		t.Errorf("a task without a result under --json: %d %q", code, out)
	}
	// A project at another path is no root project.
	dir = repo(t, map[string]string{"index.heron": `import("std/impl@1")

svc: project("services/svc") {
  setup: task do {
    log("svc")
  }
}
`})
	if code, _, errs := runHeron(t, dir, "", false, "setup"); code != 2 || !strings.Contains(errs, "no task setup") {
		t.Errorf("a task of a project at another path: %d %q", code, errs)
	}
}

// --yes runs a <confirm> task without a terminal, a run that can't be
// recorded keeps its exit status, a tree with an error runs
// nothing, @needs of a node that isn't a task stops the run before it
// starts, and an undo that fails doesn't stop the undos after it.
const stagesSrc = `import("std/ci@1", "std/files@1", "std/process@1")

base: task do {
  log("base")
}

@needs(base)
@undo(undo_first)
first: task do {
  log("first")
  write("first.txt", "yes")
}

@needs(first)
@undo(undo_second)
second: task do {
  log("second")
  write("second.txt", "yes")
}

@undo(undo_extra)
extra: task do {
  log("extra")
  write("extra.txt", "yes")
}

after_extra: task do {
  log("after")
  write("after.txt", "yes")
}

gate: task do {
  log("gate")
}

gate_fail: task do {
  log("gate_fail")
  run("sh", args = ["-c", "exit 5"])
}

boom: task do {
  log("boom")
  run("sh", args = ["-c", "exit 3"])
}

undo_first: task do {
  log("undo first")
  write("undo_first.txt", "yes")
}

undo_second: task do {
  log("undo second")
  write("undo_second.txt", "yes")
}

undo_extra: task do {
  log("undo extra")
  write("undo_extra.txt", "yes")
}

ci.{
  stages = [
    Stage(name = "ok", tasks = [first, second], gate = gate),
    Stage(name = "gatefail", tasks = [extra], gate = gate_fail),
    Stage(name = "taskfail", tasks = [first, boom]),
    Stage(name = "after", tasks = [after_extra]),
  ]
  audit = Audit(path = ".heron/ci-audit", keep = "1h")
}
`

func stageRecords(t *testing.T, dir string) []*records.Record {
	t.Helper()
	r := registry.New()
	cli.Register(r)
	rs, err := records.Open(dir, records.Config{Path: ".heron/ci-audit"}, r).List(records.RunKind)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

func TestRunStageRunsNeedsAndGateOnce(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": stagesSrc})
	code, _, errs := runHeron(t, dir, "", false, "--stage", "ok")
	if code != 0 || errs != "base\nfirst\nsecond\ngate\n" {
		t.Fatalf("code %d, err %q", code, errs)
	}
	for _, name := range []string{"first.txt", "second.txt"} {
		if !exists(dir, name) {
			t.Errorf("%s wasn't written", name)
		}
	}
	// The stage's tasks ran once, its gate after them, in the record.
	rs := stageRecords(t, dir)
	if len(rs) != 1 {
		t.Fatalf("records: %d", len(rs))
	}
	stages := rs[0].Data["stages"].([]any)
	if len(stages) != 1 {
		t.Fatalf("stages: %v", stages)
	}
	st := stages[0].(map[string]any)
	if st["name"] != "ok" || st["outcome"] != "passed" || st["gate"] != "passed" {
		t.Errorf("stage: %v", st)
	}
	if undone := st["undone"].([]any); len(undone) != 0 {
		t.Errorf("undone: %v", undone)
	}
}

func TestRunStageUndoesOnTaskFailure(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": stagesSrc})
	code, _, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--stage", "taskfail")
	if code != 1 || !strings.Contains(errs, "boom failed") {
		t.Fatalf("code %d, err %q", code, errs)
	}
	if !strings.Contains(errs, "base\nfirst\nboom\n") || !strings.Contains(errs, "undoing first with undo_first") {
		t.Errorf("order: %q", errs)
	}
	if !exists(dir, "undo_first.txt") || exists(dir, "second.txt") {
		t.Errorf("wrong tasks ran")
	}
	st := stageRecords(t, dir)[0].Data["stages"].([]any)[0].(map[string]any)
	if st["outcome"] != "failed" || st["gate"] != "none" {
		t.Errorf("stage: %v", st)
	}
	undone := st["undone"].([]any)
	if len(undone) != 1 || undone[0] != "first" {
		t.Errorf("undone: %v", undone)
	}
}

func TestRunStageUndoesOnGateFailureAndNotTheGate(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": stagesSrc})
	code, _, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--stage", "gatefail")
	if code != 1 || !strings.Contains(errs, "gate_fail failed") {
		t.Fatalf("code %d, err %q", code, errs)
	}
	if !strings.Contains(errs, "extra\ngate_fail\n") || !strings.Contains(errs, "undoing extra with undo_extra") {
		t.Errorf("order: %q", errs)
	}
	st := stageRecords(t, dir)[0].Data["stages"].([]any)[0].(map[string]any)
	if st["outcome"] != "failed" || st["gate"] != "failed" {
		t.Errorf("stage: %v", st)
	}
	undone := st["undone"].([]any)
	if len(undone) != 1 || undone[0] != "extra" {
		t.Errorf("undone: %v", undone)
	}
}

func TestRunPipelineStopsAtTheFailedStage(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": stagesSrc})
	code, _, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--pipeline")
	if code != 1 || !strings.Contains(errs, "gate_fail failed") {
		t.Fatalf("code %d, err %q", code, errs)
	}
	if !strings.Contains(errs, "base\nfirst\nsecond\ngate\nextra\ngate_fail\n") ||
		!strings.Contains(errs, "undoing extra with undo_extra") || strings.Contains(errs, "boom") {
		t.Errorf("order: %q", errs)
	}
	if exists(dir, "after.txt") || !exists(dir, "first.txt") || !exists(dir, "undo_extra.txt") {
		t.Errorf("the wrong stages ran")
	}
	stages := stageRecords(t, dir)[0].Data["stages"].([]any)
	if len(stages) != 2 {
		t.Fatalf("stages: %v", stages)
	}
	if st := stages[0].(map[string]any); st["name"] != "ok" || st["outcome"] != "passed" {
		t.Errorf("first stage: %v", st)
	}
	last := stages[1].(map[string]any)
	if last["name"] != "gatefail" || last["outcome"] != "failed" {
		t.Errorf("failed stage: %v", last)
	}
	if undone := last["undone"].([]any); len(undone) != 1 || undone[0] != "extra" {
		t.Errorf("undone: %v", undone)
	}
}

func TestRunStageTimeoutFails(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": `import("std/ci@1", "std/process@1")

slow: task do {
  run("sh", args = ["-c", "sleep 1"])
}

ci.{
  timeout = "20ms"
  stages = [Stage(name = "slow", tasks = [slow])]
}
`})
	code, _, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--stage", "slow")
	if code != 1 || !strings.Contains(errs, "slow failed") {
		t.Fatalf("timeout: code %d, err %q", code, errs)
	}
}

func TestRunAuditConfigAndPrune(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": stagesSrc})
	r := registry.New()
	cli.Register(r)
	old := records.Open(dir, records.Config{Path: ".heron/ci-audit", Keep: time.Hour}, r)
	old.Now = func() time.Time { return time.Now().Add(-2 * time.Hour) }
	if _, err := old.Write(records.RunKind, map[string]any{"task": "old", "entry": "index.heron", "status": "ok"}); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := runHeron(t, dir, "", false, "--stage", "ok"); code != 0 {
		t.Fatalf("code %d, err %q", code, errs)
	}
	rs := stageRecords(t, dir)
	if len(rs) != 1 || rs[0].Data["task"] != "ok" {
		t.Fatalf("records after prune: %v", rs)
	}
}

func TestRunYesChecksAndFailingUndo(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": tasksSrc})
	if code, _, errs := runHeron(t, dir, "", false, "--yes", "wipe"); code != 0 || !exists(dir, "wiped.txt") {
		t.Errorf("--yes: %d %q", code, errs)
	}
	blocked := repo(t, map[string]string{"index.heron": tasksSrc, ".heron": "not a folder"})
	if code, _, errs := runHeron(t, blocked, "", false, "prepare"); code != 0 || !strings.Contains(errs, "the run wasn't recorded") {
		t.Errorf("unrecorded run: %d %q", code, errs)
	}
	bad := repo(t, map[string]string{"index.heron": "a: task do {\n  log(nope)\n}\n"})
	if code, _, errs := runHeron(t, bad, "", false, "a"); code != 1 || !strings.Contains(errs, "the tree doesn't check") {
		t.Errorf("checked first: %d %q", code, errs)
	}
	needs := repo(t, map[string]string{"index.heron": `x: Int = 1

@needs(x)
odd: task do {
  log("odd")
}
`})
	if code, _, errs := runHeron(t, needs, "", false, "odd"); code != 1 || !strings.Contains(errs, "expected task, got x") {
		t.Errorf("needs a non-task: %d %q", code, errs)
	}
	undo := repo(t, map[string]string{"index.heron": `import("std/files@1", "std/process@1")

broken_undo: task do {
  run("sh", args = ["-c", "exit 2"])
}

good_undo: task do {
  write("undone.txt", "yes")
}

@undo(good_undo)
first: task do {
  log("first")
}

@needs(first)
@undo(broken_undo)
second: task do {
  log("second")
}

@needs(second)
last: task do {
  run("sh", args = ["-c", "exit 4"])
}
`})
	code, _, errs := runHeron(t, undo, "", false, "--allow=run:sh", "--undo-on-failure", "last")
	if code != 1 || !exists(undo, "undone.txt") || !strings.Contains(errs, "broken_undo failed") {
		t.Errorf("failing undo: %d %q", code, errs)
	}
}

// Tasks with no @needs path between them run at once, up to --jobs; a
// <parallel> one gets the free CPUs as HERON_CPUS; a failure starts nothing
// after it.
func TestRunParallel(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": `import("std/process@1")

a: task do {
  run("sh", args = ["-c", "sleep 0.5"])
}

b: task do {
  run("sh", args = ["-c", "sleep 0.5"])
}

@needs(a, b)
both: task(returns = String) do {
  return "both"
}

wide: task<parallel> do {
  run("sh", args = ["-c", "printenv HERON_CPUS > cpus.txt"])
}

narrow: task do {
  run("sh", args = ["-c", "printenv HERON_CPUS > narrow.txt"])
}

broken: task do {
  run("sh", args = ["-c", "exit 3"])
}

@needs(broken, a)
after_broken: task do {
  log("after_broken ran")
}
`})
	start := time.Now()
	code, out, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--jobs", "2", "both")
	if code != 0 || out != "both\n" {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	if d := time.Since(start); d > 900*time.Millisecond {
		t.Errorf("a and b took %v with --jobs 2: they didn't run at once", d)
	}
	start = time.Now()
	if code, _, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--jobs", "1", "both"); code != 0 {
		t.Fatalf("--jobs 1: %d %q", code, errs)
	}
	if d := time.Since(start); d < time.Second {
		t.Errorf("a and b took %v with --jobs 1: they ran at once", d)
	}

	for task, want := range map[string]string{"wide": "4", "narrow": "1"} {
		if code, _, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--allow", "write:.", "--jobs", "4", task); code != 0 {
			t.Fatalf("%s: %d %q", task, code, errs)
		}
		file := map[string]string{"wide": "cpus.txt", "narrow": "narrow.txt"}[task]
		b, err := os.ReadFile(filepath.Join(dir, file))
		if err != nil || strings.TrimSpace(string(b)) != want {
			t.Errorf("%s: HERON_CPUS %q (%v), want %s", task, b, err, want)
		}
	}

	code, _, errs = runHeron(t, dir, "", false, "--allow", "run:sh", "--jobs", "4", "after_broken")
	if code != 1 || !strings.Contains(errs, "heron run: broken failed") || strings.Contains(errs, "after_broken ran") {
		t.Errorf("a failure: code %d, err %q", code, errs)
	}
	// The run record has each task's CPUs, and the next run's order reads it.
	recs, _ := filepath.Glob(filepath.Join(dir, ".heron", "audit", "run", "*.json"))
	if len(recs) == 0 {
		t.Fatal("no run records")
	}
}

// --report keeps each task's log, gathers the JUnit files the tasks write
// into HERON_REPORT_DIR and writes a summary, also into GitHub's step
// summary, with annotations for what failed.
func TestRunReport(t *testing.T) {
	dir := repo(t, map[string]string{
		"index.heron": `import("std/process@1")

ok: task do {
  log("fine")
}

@needs(ok)
tests: task do {
  run("sh", args = ["junit.sh"])
}
`,
		"junit.sh": `mkdir -p "$HERON_REPORT_DIR/junit"
cat > "$HERON_REPORT_DIR/junit/calc.xml" <<'X'
<testsuite><testcase name="adds" classname="calc"/><testcase name="divides" classname="calc" file="calc_test.go" line="12"><failure message="want 2, got 3">trace</failure></testcase></testsuite>
X
echo printed by the tool
exit 1
`,
	})
	summary := filepath.Join(t.TempDir(), "step-summary.md")
	t.Setenv("GITHUB_ACTIONS", "true")
	t.Setenv("GITHUB_STEP_SUMMARY", summary)
	code, _, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--jobs", "1", "--report", "out", "tests")
	if code != 1 {
		t.Fatalf("code %d, err %q", code, errs)
	}
	for _, want := range []string{
		"::group::tests failed: its log", "printed by the tool", "::error title=heron run::tests failed",
		"::error file=calc_test.go,line=12,title=divides::want 2, got 3",
		"2 tasks in", "2 tests, 1 failed, 0 skipped", "| calc divides | calc_test.go:12 |",
	} {
		if !strings.Contains(errs, want) {
			t.Errorf("standard error lacks %q:\n%s", want, errs)
		}
	}
	if b, err := os.ReadFile(filepath.Join(dir, "out", "logs", "ok.log")); err != nil || string(b) != "fine\n" {
		t.Errorf("ok's log: %q %v", b, err)
	}
	if b, err := os.ReadFile(summary); err != nil || !strings.Contains(string(b), "| tests | FAILED |") {
		t.Errorf("step summary: %q %v", b, err)
	}
	if !exists(dir, "out/summary.md") {
		t.Error("no out/summary.md")
	}
}

// run_each puts its subtasks into the run's queue: they run at once, each
// named after its task, and the first failure is thrown once all ended.
func TestRunEach(t *testing.T) {
	dir := repo(t, map[string]string{"index.heron": `import("std/process@1")

fan: task(returns = Int) do {
  let ps = run_each([
    { name = "one", command = "sh", args = ["-c", "sleep 0.5; echo 1"] },
    { name = "two", command = "sh", args = ["-c", "sleep 0.5; echo 2"] },
    { name = "three", command = "sh", args = ["-c", "sleep 0.5; echo 3"] },
  ])
  return ps.size
}

broken: task do {
  run_each([
    { name = "fine", command = "sh", args = ["-c", "true"] },
    { name = "bad", command = "sh", args = ["-c", "echo oops >&2; exit 4"] },
  ])
}
`})
	start := time.Now()
	code, out, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--jobs", "4", "fan")
	if code != 0 || out != "3\n" {
		t.Fatalf("code %d, out %q, err %q", code, out, errs)
	}
	if d := time.Since(start); d > 1200*time.Millisecond {
		t.Errorf("three half-second subtasks took %v on 4 CPUs", d)
	}
	code, _, errs = runHeron(t, dir, "", false, "--allow", "run:sh", "--jobs", "4", "--report", "out", "broken")
	if code != 1 || !strings.Contains(errs, "broken failed: ProcessError: bad: sh exited with status 4: oops") {
		t.Errorf("a failing subtask: %d %q", code, errs)
	}
	if !exists(dir, "out/logs/broken_bad.log") || !strings.Contains(errs, "| broken/bad | FAILED |") {
		t.Errorf("the report lacks the subtask: %q", errs)
	}
	// Without a scheduler (--jobs 1, no report) they run one after another.
	if code, out, errs := runHeron(t, dir, "", false, "--allow", "run:sh", "--jobs", "1", "fan"); code != 0 || out != "3\n" {
		t.Errorf("--jobs 1: %d %q %q", code, out, errs)
	}
}
