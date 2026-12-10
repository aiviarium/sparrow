package agents_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/check"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/types"
	"github.com/aiviarium/sparrow/heron/internal/core/lint"
	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

const example = "../../../examples/skills/index.heron"

func checked(t *testing.T, entry string) (*resolve.Tree, *check.Result) {
	t.Helper()
	id, err := resolve.Canonical(entry)
	if err != nil {
		t.Fatal(err)
	}
	res := check.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("%s doesn't check: %v", entry, res.Diags)
	}
	return res.Tree, res
}

func exampleScope(t *testing.T, name string) agents.Scope {
	t.Helper()
	tree, res := checked(t, example)
	scope, ok := agents.ScopeOf(tree, res.Checker, name)
	if !ok {
		t.Fatalf("no skill %s", name)
	}
	return scope
}

// skillItems are the skill folders written at a level.
func skillItems(t *testing.T, tree *resolve.Tree, res *check.Result, level string) []agents.Item {
	t.Helper()
	items, _, err := agents.Skills(agents.Input{Tree: tree, Checker: res.Checker, Level: level})
	if err != nil {
		t.Fatal(err)
	}
	return items
}

// skillText is one file of a skill at a level, "" for none.
func skillText(t *testing.T, tree *resolve.Tree, res *check.Result, level, name, rel string) string {
	t.Helper()
	for _, it := range skillItems(t, tree, res, level) {
		if it.Name == name {
			return file(it.Files, rel)
		}
	}
	return ""
}

func file(files []agents.File, path string) string {
	for _, f := range files {
		if f.Path == path {
			return string(f.Content)
		}
	}
	return ""
}

// Collect holds a skill's own rules, the rules inside a referenced
// feature (a nested feature's included), a rule that references the part,
// the goals reached through rules, and each node once.
func TestCollectExample(t *testing.T) {
	scope := exampleScope(t, "change-interface")
	var ids []string
	seen := map[string]bool{}
	for _, n := range scope.Nodes {
		id := docs.StableID(n)
		if seen[id] {
			t.Errorf("%s is collected twice", id)
		}
		seen[id] = true
		ids = append(ids, id)
	}
	for _, want := range []string{
		"catalog.add_record", "catalog.keep_copy", "catalog.stale_record",
		"catalog.reviews.review_allowed",
		"library.late_fee",
		"library.members_served",
	} {
		if !seen[want] {
			t.Errorf("%s isn't collected: %v", want, ids)
		}
	}
	if seen["library.no_dog_ears"] {
		t.Errorf("a rule of a feature that isn't referenced is collected: %v", ids)
	}
	if seen["library.quick_returns"] {
		t.Errorf("a quality no rule references is collected: %v", ids)
	}
	// References stand by priority, then tree order, whatever order the
	// skill names them in.
	var refs []string
	for _, r := range scope.Refs {
		refs = append(refs, docs.StableID(r))
	}
	if strings.Join(refs, " ") != "library.desk catalog" {
		t.Errorf("references %v", refs)
	}
}

// A check task's direct references map rules to it, a reference to a
// feature checks it as a whole, and a task's run path is its path from the
// root project when it stands there, else from the root.
func TestChecksAndRunPaths(t *testing.T) {
	tree, res := checked(t, writeTree(t, `import("std/doc@2", "std/agents@2", "std/impl@1", "std/spec@3")

area: feature {
  | An area.

  one: rule {
    must {{ hold }}
  }
}

repo: project(".") {
  inner: task<check>(area.one) do {
    log("in")
  }
}

svc: project("./svc") {
  implements = [area]

  whole: task<check>(area) do {
    log("whole")
  }

  outer: task<check>(area.one) do {
    log("out")
  }
}
`))
	one := tree.Find("area.one")
	checks := project.Checks(tree, res.Checker)
	if len(checks[one]) != 2 {
		t.Errorf("area.one is checked by %d tasks, want 2", len(checks[one]))
	}
	if len(checks[tree.Find("area")]) != 0 {
		t.Error("a check of a feature marks it as a rule")
	}
	for path, want := range map[string]string{"repo.inner": "inner", "svc.outer": "svc.outer"} {
		if got := project.RunPath(tree, res.Checker, tree.Find(path)); got != want {
			t.Errorf("%s runs as %q, want %q", path, got, want)
		}
	}
}

// A skill in an implementation tree reaches the spec it imports: a check
// task there enforces an imported rule, which minimal guidance leaves out.
func TestSplitTreeCheckEnforces(t *testing.T) {
	tree, res := checked(t, writeSplit(t, `import("std/spec@3")

area: feature {
  | An area.

  r: rule {
    must {{ hold }}
  }
}
`, `import("std/doc@2", "std/agents@2", "./spec/")

c: task<check>(area.r) do {
  log("checking")
}

s: skill(area) {
  | Do the thing.
  when_it: trigger {{ doing it }}
  done: verify(c) {{ it holds }}
}
`))
	max := allFiles(t, tree, res, "s", "max")
	if !strings.Contains(max, "Enforced by: `heron run c`") {
		t.Errorf("max doesn't list the check: %s", max)
	}
	minimal := skillFile(t, tree, res, "s", "minimal", "s/SKILL.md")
	if minimal == "" {
		t.Fatal("no minimal skill")
	}
	if strings.Contains(minimal, "area.r") || strings.Contains(minimal, "Enforced by") {
		t.Errorf("minimal lists the checked rule: %s", minimal)
	}
}

// A check task in an imported tree marks nothing: check tasks point up from
// the tree that declares them, never down from one it imports.
func TestChecksPointUp(t *testing.T) {
	tree, res := checked(t, writeSplit(t, `import("std/spec@3")

area: feature {
  | An area.

  r: rule {
    must {{ hold }}
  }
}

foreign: task<check>(area.r) do {
  log("foreign")
}
`, `import("std/doc@2", "std/agents@2", "./spec/")

s: skill(area) {
  | Do the thing.
  when_it: trigger {{ doing it }}
}
`))
	scope, ok := agents.ScopeOf(tree, res.Checker, "s")
	if !ok {
		t.Fatal("no skill s")
	}
	var rule *resolve.Node
	for _, x := range scope.Nodes {
		if docs.StableID(x) == "area.r" {
			rule = x
		}
	}
	if rule == nil {
		t.Fatalf("area.r isn't collected: %d nodes", len(scope.Nodes))
	}
	if tasks := scope.Checks[rule]; len(tasks) != 0 {
		t.Errorf("area.r is marked checked by %d task(s) of an imported tree", len(tasks))
	}
}

// A verify gate names its tasks positionally or as `tasks =`, and both
// render the same heron run command.
func TestVerifyNamedTasks(t *testing.T) {
	tree, res := checked(t, writeTree(t, `import("std/doc@2", "std/agents@2")

t: task do {
  log("x")
}

pos: skill {
  | Positional.
  when_it: trigger {{ doing it }}
  gate: verify(t) {{ it holds }}
}

named: skill {
  | Named.
  when_it: trigger {{ doing it }}
  gate: verify(tasks = t) {{ it holds }}
}
`))
	items := skillItems(t, tree, res, "standard")
	for _, name := range []string{"pos", "named"} {
		got := ""
		for _, it := range items {
			if it.Name == name {
				got = file(it.Files, name+"/SKILL.md")
			}
		}
		if !strings.Contains(got, "- `heron run t`: it holds") {
			t.Errorf("%s gate: %s", name, got)
		}
	}
}

// Render at each level holds the rows of the level table, and its
// escalation file names the next level.
func TestRenderLevels(t *testing.T) {
	tree, res := checked(t, example)
	for _, tc := range []struct {
		level   agents.Level
		want    []string
		wantNot []string
		stuck   string
	}{
		{agents.Minimal,
			[]string{"Change the catalogue interface", "`catalog.add_record`", "references/standard.md"},
			[]string{"`library.late_fee`", "`catalog.stale_record`", "Rationale:", "Example:", "## Procedure", "## Gates", "## Done when"},
			"references/standard.md"},
		{agents.Standard,
			[]string{"`catalog.add_record`", "`catalog.keep_copy`", "`library.late_fee`", "## Done when", "references/strict.md"},
			[]string{"`catalog.stale_record`", "Rationale:", "Example:", "## Procedure", "## Gates"},
			"references/strict.md"},
		{agents.Strict,
			[]string{"## Procedure", "## Gates", "Rationale:", "references/max.md"},
			[]string{"Example:", "`catalog.stale_record`"},
			"references/max.md"},
		{agents.Max,
			[]string{"## Gates", "Rationale:", "Example:", "`catalog.stale_record`"},
			nil,
			""},
	} {
		text := skillText(t, tree, res, tc.level.String(), "change-interface", "change-interface/SKILL.md")
		for _, w := range tc.want {
			if !strings.Contains(text, w) {
				t.Errorf("%s: no %q in\n%s", tc.level, w, text)
			}
		}
		for _, w := range tc.wantNot {
			if strings.Contains(text, w) {
				t.Errorf("%s: %q in\n%s", tc.level, w, text)
			}
		}
		if tc.stuck == "" {
			if strings.Contains(text, "Stuck, or this task failed before") {
				t.Errorf("%s has an escalation line: %s", tc.level, text)
			}
		} else if !strings.Contains(text, "Stuck, or this task failed before: read "+tc.stuck+".") {
			t.Errorf("%s doesn't name %s: %s", tc.level, tc.stuck, text)
		}
	}
}

// The terms section holds each term the skill links anywhere it renders:
// its purpose and references, not only its rules.
func TestTermsFromPurposeAndReferences(t *testing.T) {
	tree, res := checked(t, writeTree(t, `import("std/doc@2", "std/agents@2", "std/spec@3")

purpose_term: term {{ The term the purpose links. }}

ref_term: term {{ The term the reference links. }}

area: feature {
  | An area that mentions [the reference term](#ref_term).

  r: rule {
    must {{ hold }}
  }
}

one: skill(area) {
  | Read [the purpose term](#purpose_term) before starting.

  when_it: trigger {{ doing it }}
}
`))
	text := skillText(t, tree, res, "standard", "one", "one/SKILL.md")
	for _, id := range []string{"purpose_term", "ref_term"} {
		if !strings.Contains(text, id) {
			t.Errorf("%s isn't in the terms:\n%s", id, text)
		}
	}
}

// An escalation file holds only what its level adds, and the checked rule
// stays out below max and is listed with its check at max.
func TestEscalationFiles(t *testing.T) {
	tree, res := checked(t, example)
	var files []agents.File
	for _, it := range skillItems(t, tree, res, "minimal") {
		if it.Name == "add-library-book" {
			files = it.Files
		}
	}
	standard := file(files, "add-library-book/references/standard.md")
	if !strings.Contains(standard, "library.late_fee") || strings.Contains(standard, "library.record_isbn") {
		t.Errorf("standard.md: %s", standard)
	}
	strict := file(files, "add-library-book/references/strict.md")
	if !strings.Contains(strict, "Rationale:") || strings.Contains(strict, "library.no_dog_ears") {
		t.Errorf("strict.md: %s", strict)
	}
	max := file(files, "add-library-book/references/max.md")
	if !strings.Contains(max, "library.no_dog_ears") || !strings.Contains(max, "Example:") || !strings.Contains(max, "Enforced by: `heron run library_svc.record_isbn_checked`") {
		t.Errorf("max.md: %s", max)
	}
	if strings.Contains(max, "must: If a book is returned") {
		t.Errorf("max.md repeats a rule the lower level had: %s", max)
	}
	// The context pack of the referenced feature is written at every level.
	if !strings.Contains(file(files, "add-library-book/references/library.md"), "# Context pack: Library") {
		t.Error("no context pack of the referenced feature")
	}
}

// Of two conflicting rules, generation keeps the higher priority one; at
// equal priority it keeps both and warns.
func TestConflicts(t *testing.T) {
	scope := exampleScope(t, "change-interface")
	tree0, res0 := checked(t, example)
	text := skillText(t, tree0, res0, "strict", "change-interface", "change-interface/SKILL.md")
	if !strings.Contains(text, "catalog.keep_copy") || strings.Contains(text, "catalog.drop_copy") {
		t.Errorf("the conflict kept the wrong rule: %s", text)
	}
	if w := agents.ConflictWarnings(scope); len(w) != 0 {
		t.Errorf("an unequal conflict warns: %v", w)
	}
	tree, res := checked(t, writeTree(t, `import("std/doc@2", "std/agents@2", "std/spec@3")

area: feature {
  | An area.

  a: rule {
    must {{ keep one copy }}
  }

  b: rule {
    must_not {{ keep one copy }}
  }
}

one: skill(area) {
  | Do it.
  when_it: trigger {{ doing it }}
}
`))
	one, _ := agents.ScopeOf(tree, res.Checker, "one")
	warnings := agents.ConflictWarnings(one)
	if len(warnings) != 1 || !strings.Contains(warnings[0], "area.a") || !strings.Contains(warnings[0], "area.b") {
		t.Errorf("equal conflicts warn %v", warnings)
	}
}

// The skill's own level is used above the tree's.
func TestEffectiveLevel(t *testing.T) {
	tree, res := checked(t, example)
	if l, err := agents.EffectiveLevel(tree, res.Checker, skillNode(tree, res.Checker, "change-interface"), ""); err != nil || l != agents.Strict {
		t.Errorf("change-interface is %v (%v)", l, err)
	}
	if l, err := agents.EffectiveLevel(tree, res.Checker, skillNode(tree, res.Checker, "add-library-book"), ""); err != nil || l != agents.Standard {
		t.Errorf("add-library-book is %v (%v)", l, err)
	}
	if l, err := agents.EffectiveLevel(tree, res.Checker, skillNode(tree, res.Checker, "add-library-book"), "max"); err != nil || l != agents.Max {
		t.Errorf("--level max is %v (%v)", l, err)
	}
}

// The description is the purpose's first paragraph then the triggers, and a
// long one warns, while one over the Agent Skills limit fails naming the
// skill.
func TestDescriptionLimits(t *testing.T) {
	long := strings.Repeat("a", 490)
	src := `import("std/doc@2", "std/agents@2")

one: skill {
  | ` + long + `

    | and a second paragraph stays out.

  first: trigger {{ doing the first thing }}
  second: trigger {{ doing the second thing }}
}
`
	p := writeTree(t, src)
	tree, res := checked(t, p)
	items, warnings, err := agents.Skills(agents.Input{Tree: tree, Checker: res.Checker})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || len(warnings) != 1 {
		t.Fatalf("items: %+v, warnings: %v", items, warnings)
	}
	if !strings.Contains(warnings[0].Message, "one") || !strings.Contains(warnings[0].Message, "500") || warnings[0].Code != agents.CodeDescription {
		t.Errorf("warning: %+v", warnings[0])
	}
	text := file(items[0].Files, "one/SKILL.md")
	want := "description: \"" + long + " Use when doing the first thing; doing the second thing.\""
	descLine := ""
	for _, line := range strings.Split(text, "\n") {
		if strings.HasPrefix(line, "description: ") {
			descLine = line
			break
		}
	}
	if descLine != want {
		t.Errorf("description %q, want %q", descLine, want)
	}
	if strings.Contains(descLine, "second paragraph") {
		t.Errorf("the description holds a later paragraph: %s", descLine)
	}

	// Over the limit, generation exits 1 naming the skill. The check
	// already reports it, so its tree is used despite the diagnostics.
	tooLong := strings.Repeat("b", 1030)
	p = writeTree(t, `import("std/doc@2", "std/agents@2")

over: skill {
  | `+tooLong+`
  when_it: trigger {{ doing it }}
}
`)
	id, err := resolve.Canonical(p)
	if err != nil {
		t.Fatal(err)
	}
	res = check.NewSession().Check(id)
	_, _, err = agents.Skills(agents.Input{Tree: res.Tree, Checker: res.Checker})
	if err == nil || !strings.Contains(err.Error(), "over") || !strings.Contains(err.Error(), "1024") {
		t.Errorf("over the limit: %v", err)
	}
}

func writeTree(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	p := filepath.Join(dir, "index.heron")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// writeSplit writes a spec package and an implementation tree importing it,
// and returns the implementation's entry point.
func writeSplit(t *testing.T, spec, impl string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "spec"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "spec", "index.heron"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "index.heron")
	if err := os.WriteFile(p, []byte(impl), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// skillFile is one generated file of a skill at a level.
func skillFile(t *testing.T, tree *resolve.Tree, res *check.Result, name, level, path string) string {
	t.Helper()
	items := skillItems(t, tree, res, level)
	for _, it := range items {
		if it.Name == name {
			return file(it.Files, path)
		}
	}
	return ""
}

// allFiles joins every generated file of a skill.
func allFiles(t *testing.T, tree *resolve.Tree, res *check.Result, name, level string) string {
	t.Helper()
	items := skillItems(t, tree, res, level)
	var b strings.Builder
	for _, it := range items {
		if it.Name != name {
			continue
		}
		for _, f := range it.Files {
			b.WriteString(string(f.Content))
		}
	}
	return b.String()
}

// runTree is a tree with a workflow, its roles, a gate and a worktree step.
const runTree = `import("std/doc@2", "std/agents@2")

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

  fixer: role {
    | Fix it.
  }

  review: step(role = reviewer, out = ["findings"]) {
    | Review it.

    checks: verify(checks) {{ the checks pass }}
  }

  approve: gate(after = [review]) {
    | Approve the findings.
  }

  fix: step(role = fixer, after = [approve], in = ["findings"], worktree = true) {
    | Fix it.
  }
}
`

// The run skill of a workflow has its frontmatter, header, roles and steps,
// and ends with the report line.
func TestRunSkillGolden(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "run")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "index.heron")
	if err := os.WriteFile(p, []byte(runTree), 0o644); err != nil {
		t.Fatal(err)
	}
	id, err := resolve.Canonical(p)
	if err != nil {
		t.Fatal(err)
	}
	res := check.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("tree: %v", res.Diags)
	}
	items := skillItems(t, res.Tree, res, "")
	got := ""
	for _, it := range items {
		if it.Name == "run-review-then-fix" {
			got = file(it.Files, "run-review-then-fix/SKILL.md")
		}
	}
	if got == "" {
		t.Fatalf("no run skill in %d items", len(items))
	}
	golden := filepath.Join("testdata", "run", "review-then-fix.md")
	if *updateGoldens {
		if err := os.MkdirAll(filepath.Dir(golden), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(golden)
	if err != nil {
		t.Fatal(err)
	}
	if got != string(want) {
		t.Errorf("run skill differs:\n%s\nwant:\n%s", got, want)
	}
}

// A package skills.from names brings its skills, with the header naming it,
// and a name clash with the tree's own skill names both.
func TestSkillsFromPackages(t *testing.T) {
	dir := t.TempDir()
	pkg := filepath.Join(dir, "pkgs", "team", "review")
	if err := os.MkdirAll(pkg, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkg, "package.heron"), []byte(`import("std/doc@2", "std/agents@2", "std/schema@1")

review: package(version = "1.2") {
  team_skill: skill {
    | Do the team's task.
    when_it: trigger {{ doing the team's task }}
  }
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	src := `import("std/doc@2", "std/agents@2", "team/review@1")

skills.{
  from = ["team/review@1"]
}

local: skill {
  | Do a local task.
  when_it: trigger {{ doing a local task }}
}
`
	p := filepath.Join(dir, "index.heron")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	id, err := resolve.Canonical(p)
	if err != nil {
		t.Fatal(err)
	}
	s := check.NewSession()
	s.Resolver.PackageDirs = []string{filepath.Join(dir, "pkgs")}
	res := s.Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("tree: %v", res.Diags)
	}
	items := skillItems(t, res.Tree, res, "")
	var names []string
	for _, it := range items {
		names = append(names, it.Name)
	}
	if strings.Join(names, " ") != "local team-skill" {
		t.Fatalf("items: %v", names)
	}
	from := file(items[1].Files, "team-skill/SKILL.md")
	if !strings.Contains(from, "from review@1.2") {
		t.Errorf("the package's header: %s", from)
	}

	// The tree's own skill takes the package's name.
	if err := os.WriteFile(p, []byte(`import("std/doc@2", "std/agents@2", "team/review@1")

skills.{
  from = ["team/review@1"]
}

team_skill: skill {
  | Do a local task.
  when_it: trigger {{ doing a local task }}
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	res = s.Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("clash tree: %v", res.Diags)
	}
	_, _, err = agents.Skills(agents.Input{Tree: res.Tree, Checker: res.Checker})
	if err == nil || !strings.Contains(err.Error(), "both become team-skill") {
		t.Errorf("clash: %v", err)
	}
}

// The two skill lints: a rule in a skill's own body that restates a check,
// and two rules of one scope that generation drops one of.
func TestSkillLints(t *testing.T) {
	dir := t.TempDir()
	src := `import("std/doc@2", "std/agents@2", "std/spec@3")

area: feature {
  | An area.

  a: rule<high> {
    must {{ keep one copy }}
  }

  b: rule {
    must_not {{ keep one copy }}
  }
}

one: skill(area) {
  | Do it.
  when_it: trigger {{ doing it }}

  own: rule {
    must {{ check it }}
  }
}

own_check: task<check>(one.own) do {
  log("checked")
}
`
	p := filepath.Join(dir, "index.heron")
	if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	id, err := resolve.Canonical(p)
	if err != nil {
		t.Fatal(err)
	}
	r := registry.New()
	agents.Register(r)
	res := check.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("tree: %v", res.Diags)
	}
	var got []string
	for _, d := range lint.Run(r, res) {
		got = append(got, d.Code+": "+d.Message)
	}
	want := []string{
		"skill-conflict: rules area.a and area.b conflict in skill one; area.b is left out of the generated skill",
		"skill-restates-check: rule one.own is checked by own_check; the check already holds it, drop the rule from the skill",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("got %q, want %q", got[i], want[i])
		}
	}
}

// A skill named run_<workflow> clashes with the workflow's run skill.
func TestRunSkillClash(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "index.heron")
	if err := os.WriteFile(p, []byte(`import("std/doc@2", "std/agents@2")

run_wf: skill {
  | A skill that looks like a run skill.
  when_it: trigger {{ running it }}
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
`), 0o644); err != nil {
		t.Fatal(err)
	}
	id, err := resolve.Canonical(p)
	if err != nil {
		t.Fatal(err)
	}
	res := check.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("tree: %v", res.Diags)
	}
	_, _, err = agents.Skills(agents.Input{Tree: res.Tree, Checker: res.Checker})
	if err == nil || !strings.Contains(err.Error(), "both become run-wf") {
		t.Errorf("clash: %v", err)
	}
}

// References are laid out by priority, then tree order: a referenced
// feature, section, use case or scenario of a higher priority comes first.
func TestReferencesByPriority(t *testing.T) {
	tree, res := checked(t, writeTree(t, `import("std/agents@2", "std/spec@3")

someone: actor {{ Someone. }}

low_area: feature<low> {
  | Low.
}

high_area: feature<critical> {
  | High.
}

low_case: usecase<low>(someone) {
  | A use case.
}

one: skill(low_area, high_area, low_case) {
  | Do it.
  when_it: trigger {{ doing it }}
}
`))
	text := skillText(t, tree, res, "standard", "one", "one/SKILL.md")
	refs := text[strings.Index(text, "## References"):]
	if i, j := strings.Index(refs, "high_area"), strings.Index(refs, "low_area"); i < 0 || j < 0 || i > j {
		t.Errorf("references are not in priority order: %s", refs)
	}
}

// skillNode is the skill node of a name.
func skillNode(tree *resolve.Tree, c *types.Checker, name string) *resolve.Node {
	for _, s := range agents.All(tree, c) {
		if agents.SkillName(s.Node) == name {
			return s.Node
		}
	}
	return nil
}
