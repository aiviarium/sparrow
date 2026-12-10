package agents_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
)

// projected runs the projection of a case's tree.
func projected(t *testing.T, files map[string]string, in agents.Input) *agents.Output {
	t.Helper()
	tr, res, _ := tree(t, files)
	in.Tree, in.Checker = tr, res.Checker
	if in.Entry == "" {
		in.Entry = "index.heron"
	}
	out, err := agents.Project(in)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func paths(out *agents.Output) []string {
	var ps []string
	for _, f := range out.Files {
		ps = append(ps, f.Path)
	}
	return ps
}

func written(t *testing.T, out *agents.Output, path string) string {
	t.Helper()
	for _, f := range out.Files {
		if f.Path == path {
			return string(f.Content)
		}
	}
	t.Fatalf("%s isn't written; got %v", path, paths(out))
	return ""
}

// same fails unless two projections hold the same files and warnings, byte
// for byte, in the same order.
func same(t *testing.T, what string, a, b *agents.Output) {
	t.Helper()
	if !reflect.DeepEqual(a.Warnings, b.Warnings) {
		t.Errorf("%s: warnings differ:\n%v\n%v", what, a.Warnings, b.Warnings)
	}
	if !reflect.DeepEqual(paths(a), paths(b)) {
		t.Errorf("%s: paths differ:\n%v\n%v", what, paths(a), paths(b))
		return
	}
	for i := range a.Files {
		if string(a.Files[i].Content) != string(b.Files[i].Content) {
			t.Errorf("%s: %s differs:\n%s\n---\n%s", what, a.Files[i].Path, a.Files[i].Content, b.Files[i].Content)
		}
	}
}

// noContext is a projection without the files of the agent export.
func noContext(out *agents.Output) *agents.Output {
	res := &agents.Output{Warnings: out.Warnings}
	for _, f := range out.Files {
		if !strings.HasPrefix(f.Path, agents.ContextDir+"/") {
			res.Files = append(res.Files, f)
		}
	}
	return res
}

// permutations are every ordering of the items.
func permutations(items []string) [][]string {
	if len(items) <= 1 {
		return [][]string{append([]string(nil), items...)}
	}
	var out [][]string
	for i := range items {
		rest := append(append([]string(nil), items[:i]...), items[i+1:]...)
		for _, p := range permutations(rest) {
			out = append(out, append([]string{items[i]}, p...))
		}
	}
	return out
}

// The projection of one input is the same again, whatever order a list in
// the input is written in: the packs, a project's implements, and the
// entries of its paths.
func TestProjectionIsDeterministic(t *testing.T) {
	taken := func(p string) bool { return p == "ops/AGENTS.md" }
	base := agents.Input{Packs: []string{"payments", "audit", "refunds"}, Taken: taken}
	want := projected(t, specFirst.files, base)
	for i := 0; i < 5; i++ {
		same(t, fmt.Sprintf("run %d", i), want, projected(t, specFirst.files, base))
	}
	for _, packs := range permutations([]string{"payments", "audit", "refunds", "audit"}) {
		in := base
		in.Packs = packs
		same(t, fmt.Sprint("packs ", packs), want, projected(t, specFirst.files, in))
	}
	swapped := map[string]string{"index.heron": specFirst.files["index.heron"]}
	for _, s := range [][2]string{
		{"implements = [payments, shared]", "implements = [shared, payments]"},
		{"implements = [shared, refunds]", "implements = [refunds, shared]"},
	} {
		if !strings.Contains(swapped["index.heron"], s[0]) {
			t.Fatalf("the case no longer holds %q", s[0])
		}
		swapped["index.heron"] = strings.Replace(swapped["index.heron"], s[0], s[1], 1)
	}
	// The agent export writes the tree as it is written, so it alone differs.
	same(t, "implements shuffled", noContext(want), noContext(projected(t, swapped, base)))
}

// The same holds for a tree that splits its spec into a package.
func TestProjectionIsDeterministicSplit(t *testing.T) {
	want := projected(t, splitTree.files, agents.Input{Level: "max"})
	for i := 0; i < 3; i++ {
		same(t, "split", want, projected(t, splitTree.files, agents.Input{Level: "max"}))
	}
}

// The projection reads the repository only through Taken, and writes nothing.
func TestProjectionAsksOnlyTaken(t *testing.T) {
	var asked []string
	in := agents.Input{Taken: func(p string) bool { asked = append(asked, p); return false }}
	projected(t, specFirst.files, in)
	if len(asked) == 0 {
		t.Fatal("the projection never asked whether a path is taken")
	}
	for _, p := range asked {
		if strings.HasPrefix(p, "/") || strings.Contains(p, "\\") {
			t.Errorf("Taken was asked about %q, not a slash path from the repository root", p)
		}
	}
}

// manyRules is a tree of n critical rules that no project implements.
func manyRules(n int) map[string]string {
	var b strings.Builder
	b.WriteString("import(\"std/doc@2\", \"std/impl@1\", \"std/spec@3\")\n\n| A busy shop.\n\n")
	for i := 0; i < n; i++ {
		fmt.Fprintf(&b, "r%02d: rule<critical> {\n  must {{ keep invariant %02d }}\n}\n\n", i, i)
	}
	b.WriteString("project(\".\") {}\n")
	return map[string]string{"index.heron": b.String()}
}

// The root rules keep to the level's length, drop rules from the end of
// their priority order and end by counting what they dropped.
func TestRootRulesBudget(t *testing.T) {
	for _, tc := range []struct {
		level string
		lines int
	}{{"minimal", 40}, {"standard", 80}, {"strict", 160}} {
		out := projected(t, manyRules(200), agents.Input{Level: tc.level})
		text := written(t, out, agents.RootRulesPath)
		if n := strings.Count(text, "\n"); n > tc.lines {
			t.Errorf("%s: %d lines, over %d", tc.level, n, tc.lines)
		}
		last := strings.TrimSpace(text[strings.LastIndex(strings.TrimSpace(text), "\n"):])
		if !strings.HasSuffix(last, " more rules apply; find them with heron query or the heron MCP tools.") {
			t.Errorf("%s: it ends with %q", tc.level, last)
		}
		kept := strings.Count(text, "keep invariant")
		var dropped int
		fmt.Sscanf(last, "%d more rules", &dropped)
		if kept+dropped != 200 {
			t.Errorf("%s: kept %d and dropped %d, not 200", tc.level, kept, dropped)
		}
		if !strings.Contains(text, "keep invariant 00") {
			t.Errorf("%s: the first rule of the order was dropped", tc.level)
		}
	}
	// At max there is no limit.
	text := written(t, projected(t, manyRules(200), agents.Input{Level: "max"}), agents.RootRulesPath)
	if strings.Count(text, "keep invariant") != 200 || strings.Contains(text, "more rules apply") {
		t.Error("max cut the root rules")
	}
	// A tree with few rules writes them all.
	text = written(t, projected(t, manyRules(3), agents.Input{Level: "minimal"}), agents.RootRulesPath)
	if strings.Contains(text, "more rules apply") {
		t.Error("a short file counts rules it kept")
	}
}

// Folder rules keep to the same length.
func TestFolderRulesBudget(t *testing.T) {
	var b strings.Builder
	b.WriteString("import(\"std/doc@2\", \"std/impl@1\", \"std/spec@3\")\n\n")
	b.WriteString("big: feature {\n  | A big feature.\n\n")
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&b, "  r%02d: rule<high> {\n    must {{ keep invariant %02d }}\n  }\n\n", i, i)
	}
	b.WriteString("}\n\napp: project(\"./app\") {\n  implements = [big]\n}\n")
	out := projected(t, map[string]string{"index.heron": b.String()}, agents.Input{Level: "minimal"})
	text := written(t, out, "app/AGENTS.md")
	if n := strings.Count(text, "\n"); n > 40 {
		t.Errorf("%d lines, over 40", n)
	}
	if !strings.Contains(text, "more rules apply; find them with heron query or the heron MCP tools.") {
		t.Errorf("it doesn't count what it dropped:\n%s", text)
	}
	if !strings.Contains(text, "keep invariant 00") || strings.Contains(text, "keep invariant 99") {
		t.Error("it didn't drop from the end")
	}
}

// features are implicit skills' sources: a feature a project implements, and a
// critical one.
const featuresSrc = `import("std/doc@2", "std/impl@1", "std/agents@2", "std/spec@3")

payments: feature {
  | Customers pay.

  pay_once: rule { must {{ charge once }} }
}

core: feature<critical> {
  | The core of the shop.

  money_moves: rule { must {{ record money }} }
}

quiet: feature {
  | Nobody implements this, and it isn't important.

  hush: rule { must {{ stay quiet }} }
}

pay_svc: project("./pay") {
  implements = [payments]
}
`

func skillDirs(out *agents.Output) []string {
	seen := map[string]bool{}
	var dirs []string
	for _, f := range out.Files {
		rest, ok := strings.CutPrefix(f.Path, ".agents/skills/")
		if !ok {
			continue
		}
		dir := rest[:strings.Index(rest, "/")]
		if !seen[dir] {
			seen[dir] = true
			dirs = append(dirs, dir)
		}
	}
	return dirs
}

// A feature a project implements directly, and a critical or high feature,
// get an implicit skill. Other features, and the features inside them, don't.
func TestImplicitSkills(t *testing.T) {
	out := projected(t, map[string]string{"index.heron": featuresSrc}, agents.Input{})
	if got, want := skillDirs(out), []string{"core", "payments"}; !reflect.DeepEqual(got, want) {
		t.Errorf("skills %v, want %v", got, want)
	}
	// A tree without a spec writes no implicit skill, and no spec line.
	out = projected(t, map[string]string{"index.heron": `import("std/impl@1")

| Just tools.

project(".") {}
`}, agents.Input{})
	if got := skillDirs(out); len(got) != 0 {
		t.Errorf("skills %v in a tree without a spec", got)
	}
	if strings.Contains(written(t, out, agents.RootRulesPath), "source of truth") {
		t.Error("a tree without a spec has a spec line")
	}
}

// An implicit skill's name has no `.` or `_`, no more than 64 characters,
// and gives way to a skill node of its name.
func TestImplicitSkillNames(t *testing.T) {
	outer, inner, huge := strings.Repeat("o", 30), strings.Repeat("i", 30), strings.Repeat("x", 70)
	src := fmt.Sprintf(`import("std/doc@2", "std/impl@1", "std/agents@2", "std/spec@3")

a_b: feature<high> {
  | Under one name.
}

a: feature<high> {
  | Under the same name.

  b: feature<high> {
    | A nested feature.
  }
}

%[1]s: feature<critical> {
  | Outer.

  %[2]s: feature<critical> {
    | Inner.

    deep: feature<critical> {
      | Deepest.
    }
  }
}

%[3]s: feature<critical> {
  | A name longer than any folder may have.
}

shop: feature {
  | The shop.

  pay: feature<high> {
    | A feature that a skill node of its name replaces.
  }
}

shop_pay: skill(shop.pay) {
  | The explicit skill.

  changing_pay: trigger {{ changing pay }}
}
`, outer, inner, huge)
	out := projected(t, map[string]string{"index.heron": src}, agents.Input{})
	dirs := skillDirs(out)
	for _, d := range dirs {
		if len(d) > 64 || strings.ContainsAny(d, "._") {
			t.Errorf("skill folder %q is not a valid name", d)
		}
	}
	has := func(name string) bool {
		for _, d := range dirs {
			if d == name {
				return true
			}
		}
		return false
	}
	for _, name := range []string{
		"a-b",               // a_b and a.b both want it, and the first has it
		outer + "-" + inner, // 61 characters, as it is
		inner + "-deep",     // the leading segment dropped from 66 characters
		huge[:64],           // a single segment cut at 64
		"shop-pay",
	} {
		if !has(name) {
			t.Errorf("no skill %s: %v", name, dirs)
		}
	}
	var taken int
	for _, w := range out.Warnings {
		if w.Code == agents.CodeSkillName {
			taken++
		}
	}
	for _, w := range out.Warnings {
		if w.Code == agents.CodeSkillName && !strings.Contains(w.Message, "a.b gets no skill") {
			t.Errorf("the second of the two in tree order should lose: %s", w.Message)
		}
	}
	if taken != 1 {
		t.Errorf("%d skill-name-taken warnings, want 1: %v", taken, out.Warnings)
	}
	if !strings.Contains(written(t, out, ".agents/skills/shop-pay/SKILL.md"), "The explicit skill.") {
		t.Error("the skill node didn't replace the implicit skill of its name")
	}
}

// A folder a hand-written file stands in is left alone, with a warning, and
// a skill folder or plan that isn't generated is skipped.
func TestTakenPaths(t *testing.T) {
	taken := map[string]bool{".agents/skills/payments": true, "pay/AGENTS.md": true}
	out := projected(t, map[string]string{"index.heron": featuresSrc}, agents.Input{
		Taken: func(p string) bool { return taken[p] }})
	if got, want := skillDirs(out), []string{"core"}; !reflect.DeepEqual(got, want) {
		t.Errorf("skills %v, want %v", got, want)
	}
	written(t, out, ".agents/projects/pay_svc.md")
	text := written(t, out, agents.RootRulesPath)
	if !strings.Contains(text, "Rules: .agents/projects/pay_svc.md") {
		t.Errorf("the project map doesn't point at the moved rules:\n%s", text)
	}
	var codes []string
	for _, w := range out.Warnings {
		codes = append(codes, w.Code)
	}
	want := []string{agents.CodeSkillTaken, agents.CodeFolderTaken}
	if !reflect.DeepEqual(codes, want) {
		t.Errorf("warnings %v, want %v", codes, want)
	}
	for _, f := range out.Files {
		if f.Path == "pay/AGENTS.md" || strings.HasPrefix(f.Path, ".agents/skills/payments/") {
			t.Errorf("%s is written over a hand-written one", f.Path)
		}
	}
}

// A project at "." and an external project get no folder rules, and a
// project that implements nothing gets none.
func TestFolderRulesOnlyForProjectsThatImplement(t *testing.T) {
	out := projected(t, specFirst.files, agents.Input{})
	for _, p := range paths(out) {
		if strings.HasSuffix(p, "/AGENTS.md") && !strings.HasPrefix(p, ".agents/") {
			switch p {
			case "services/payments/AGENTS.md", "services/refunds/AGENTS.md", "web/AGENTS.md", "ops/AGENTS.md":
			default:
				t.Errorf("folder rules at %s", p)
			}
		}
	}
	if len(paths(out)) == 0 {
		t.Fatal("nothing written")
	}
}
