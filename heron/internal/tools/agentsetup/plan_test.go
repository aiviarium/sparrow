package agentsetup

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var updateGoldens = flag.Bool("update", false, "update the golden files")

const planTree = `import("std/doc@2", "std/agents@2", "std/spec@3")

library: feature {
  | Lend books to members.

  borrow: rule<high> {
    must {{ lend a book to a member }}
  }
}

add_book: skill(library) {
  | Add a book to the library.

  new_title: trigger {{ adding a book }}
}
`

func scratch(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

// The plan of each target is its golden: every change, its content, sorted.
func TestPlanForEachAgent(t *testing.T) {
	dir := scratch(t, planTree)
	input, _, diags, err := loadTree(dir, ".", "")
	if err != nil {
		t.Fatal(err)
	}
	if diags.HasErrors() {
		t.Fatalf("tree: %v", diags)
	}
	for _, target := range Targets {
		t.Run(target.Name, func(t *testing.T) {
			in := *input
			in.Agents = []string{target.Name}
			changes, err := Plan(in)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]string{}
			for _, c := range changes {
				got[c.Path] = string(c.New)
			}
			golden := filepath.Join("testdata", "plan", target.Name)
			if *updateGoldens {
				if err := os.RemoveAll(golden); err != nil {
					t.Fatal(err)
				}
				for p, content := range got {
					full := filepath.Join(golden, filepath.FromSlash(p))
					if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
						t.Fatal(err)
					}
					if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
						t.Fatal(err)
					}
				}
			}
			want := map[string]string{}
			err = filepath.WalkDir(golden, func(p string, d os.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				rel, err := filepath.Rel(golden, p)
				if err != nil {
					return err
				}
				data, err := os.ReadFile(p)
				if err != nil {
					return err
				}
				want[filepath.ToSlash(rel)] = string(data)
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			for p, content := range want {
				if got[p] != content {
					t.Errorf("%s differs:\n got %q\nwant %q", p, got[p], content)
				}
			}
			for p := range got {
				if _, ok := want[p]; !ok {
					t.Errorf("unexpected change %s", p)
				}
			}
		})
	}
}

// Each target writes its own files, and the root rules and manifest are
// shared by all of them.
func TestPlanAgentFiles(t *testing.T) {
	dir := scratch(t, planTree)
	input, _, _, err := loadTree(dir, ".", "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string][]string{
		"claude":   {AgentsFile, "CLAUDE.md", ".mcp.json", ".claude/skills"},
		"codex":    {AgentsFile, ".codex/config.toml"},
		"cursor":   {AgentsFile, ".cursor/mcp.json", ".cursor/rules/heron-add-book.mdc"},
		"opencode": {AgentsFile, "opencode.json"},
	}
	for agent, files := range want {
		in := *input
		in.Agents = []string{agent}
		changes, err := Plan(in)
		if err != nil {
			t.Fatal(err)
		}
		have := map[string]bool{}
		for _, c := range changes {
			have[c.Path] = true
		}
		for _, file := range files {
			if !have[file] {
				t.Errorf("%s: no change for %s", agent, file)
			}
		}
		for _, shared := range []string{".agents/AGENTS.md", ManifestPath, ".gitignore"} {
			if !have[shared] {
				t.Errorf("%s: no change for %s", agent, shared)
			}
		}
	}
}

// A platform without symlinks gets copies of the skill folders instead.
func TestCopyLinks(t *testing.T) {
	dir := scratch(t, planTree)
	input, _, _, err := loadTree(dir, ".", "")
	if err != nil {
		t.Fatal(err)
	}
	input.Agents = []string{"claude"}
	input.CopyLinks = true
	changes, err := Plan(*input)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		if err := apply(dir, c); err != nil {
			t.Fatal(err)
		}
	}
	for _, want := range []string{".claude/skills/add-book/SKILL.md", ".claude/skills/add-book/references/max.md"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(want))); err != nil {
			t.Errorf("%s wasn't copied: %v", want, err)
		}
	}
	if changes, err := Plan(*input); err != nil || len(changes) != 0 {
		t.Errorf("the copy isn't idempotent: %d changes, %v", len(changes), err)
	}
}

// A plan applied in full leaves nothing to do: the second plan is empty.
func TestPlanUpToDateAfterApply(t *testing.T) {
	dir := scratch(t, planTree)
	input, _, _, err := loadTree(dir, ".", "")
	if err != nil {
		t.Fatal(err)
	}
	input.Agents = []string{"claude", "codex"}
	input.Level = "strict"
	changes, err := Plan(*input)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		if err := apply(dir, c); err != nil {
			t.Fatal(err)
		}
	}
	changes, err = Plan(*input)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 0 {
		paths := []string{}
		for _, c := range changes {
			paths = append(paths, c.Path)
		}
		t.Errorf("second plan: %v", paths)
	}
}

// The example commits only the managed entries: planning it changes no
// committed file, only the generated ones it leaves out of git.
func TestExampleSkillsCommitted(t *testing.T) {
	dir := "../../../examples/skills"
	in, _, diags, err := loadTree(dir, ".", "")
	if err != nil {
		t.Fatal(err)
	}
	if diags.HasErrors() {
		t.Fatalf("the example doesn't check: %v", diags)
	}
	in.Agents = []string{"claude", "codex"}
	changes, err := Plan(*in)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range changes {
		if c.Managed() {
			t.Errorf("%s is committed and stale; regenerate it with heron agents", c.Path)
		}
	}
}

// The bootstrap block names the entry point with a spec tree, and has no
// spec line without one.
func TestBootstrapSpecLine(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want bool
	}{
		{"spec", planTree, true},
		{"no spec", `import("std/impl@1")

project(".") {
  build: task<command> do {
    log("x")
  }
}
`, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := scratch(t, tc.src)
			input, _, diags, err := loadTree(dir, ".", "")
			if err != nil {
				t.Fatal(err)
			}
			if diags.HasErrors() {
				t.Fatalf("tree: %v", diags)
			}
			input.Agents = []string{"codex"}
			changes, err := Plan(*input)
			if err != nil {
				t.Fatal(err)
			}
			var agentsFile string
			for _, c := range changes {
				if c.Path == AgentsFile {
					agentsFile = string(c.New)
				}
			}
			if got := strings.Contains(agentsFile, "The spec is the source of truth:"); got != tc.want {
				t.Errorf("spec line %v, want %v in:\n%s", got, tc.want, agentsFile)
			}
			if !strings.Contains(agentsFile, "run heron agents") {
				t.Errorf("no bootstrap line:\n%s", agentsFile)
			}
		})
	}
}

// Every command task is in the root rules, however many are flagged: no
// budget drops one.
func TestRootRulesListEveryCommand(t *testing.T) {
	var src strings.Builder
	src.WriteString("import(\"std/doc@2\", \"std/impl@1\")\n\nproject(\".\") {\n")
	for i := 0; i < 12; i++ {
		fmt.Fprintf(&src, "  c%02d: task<command> do {\n    log(\"x\")\n  }\n\n", i)
	}
	src.WriteString("}\n")
	dir := scratch(t, src.String())
	input, _, diags, err := loadTree(dir, ".", "")
	if err != nil {
		t.Fatal(err)
	}
	if diags.HasErrors() {
		t.Fatalf("tree: %v", diags)
	}
	input.Agents = []string{"codex"}
	changes, err := Plan(*input)
	if err != nil {
		t.Fatal(err)
	}
	var root string
	for _, c := range changes {
		if c.Path == ".agents/AGENTS.md" {
			root = string(c.New)
		}
	}
	if root == "" {
		t.Fatal("no root rules change")
	}
	for i := 0; i < 12; i++ {
		if !strings.Contains(root, fmt.Sprintf("heron run c%02d", i)) {
			t.Errorf("c%02d isn't listed:\n%s", i, root)
		}
	}
}

func TestManifestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	m := &Manifest{Heron: "1.2.3", Agents: []string{"claude", "codex"}, Level: "strict",
		Packs: []string{"payments.refunds"},
		Files: map[string]FileEntry{
			"AGENTS.md":                 {Kind: KindManaged, Hash: "sha256:00"},
			".mcp.json":                 {Kind: KindManaged, Hash: "sha256:01"},
			".agents/skills/x/SKILL.md": {Kind: KindGenerated, Hash: "sha256:02"},
		}}
	data, err := m.Marshal()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".agents", "heron.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}
	got, ok, err := ReadManifest(dir)
	if err != nil || !ok {
		t.Fatalf("read: %v %v", ok, err)
	}
	if got.Heron != m.Heron || got.Level != m.Level || strings.Join(got.Agents, ",") != "claude,codex" ||
		strings.Join(got.Packs, ",") != "payments.refunds" ||
		got.Files["AGENTS.md"] != m.Files["AGENTS.md"] || got.Files[".agents/skills/x/SKILL.md"] != m.Files[".agents/skills/x/SKILL.md"] {
		t.Errorf("got %+v", got)
	}
}

// An old manifest's files were hashes alone; they read as managed entries.
func TestManifestReadsOldForm(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := `{
  "heron": "0.7.0",
  "agents": ["claude"],
  "level": "",
  "files": {
    "AGENTS.md": "sha256:aa"
  },
  "copies": [".claude/skills"]
}
`
	if err := os.WriteFile(filepath.Join(dir, ".agents", "heron.json"), []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	m, ok, err := ReadManifest(dir)
	if err != nil || !ok {
		t.Fatalf("read: %v %v", ok, err)
	}
	if e := m.Files["AGENTS.md"]; e.Kind != KindManaged || e.Hash != "sha256:aa" {
		t.Errorf("files: %+v", m.Files)
	}
	if strings.Join(m.Copies, ",") != ".claude/skills" {
		t.Errorf("copies: %v", m.Copies)
	}
}
