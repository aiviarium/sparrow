package agentsetup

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

func testRegistry() *registry.Registry {
	r := registry.New()
	cli.Register(r)
	Register(r)
	return r
}

func runCommand(t *testing.T, r *registry.Registry, dir string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb strings.Builder
	code := langcli.Main(r, append([]string{"agents"}, args...), &registry.Env{Dir: dir, Stdout: &out, Stderr: &errb})
	return code, out.String(), errb.String()
}

// Without a terminal or --yes, generated files are written but a change to a
// committed file is not, and the run exits 1.
func TestNoTerminalKeepsManaged(t *testing.T) {
	dir := scratch(t, planTree)
	code, _, _ := runCommand(t, testRegistry(), dir, "--agent", "codex")
	if code != 1 {
		t.Fatalf("exit %d", code)
	}
	if _, err := os.Stat(filepath.Join(dir, ".codex/config.toml")); err == nil {
		t.Error("the command wrote a committed file without a terminal or --yes")
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents/AGENTS.md")); err != nil {
		t.Errorf("the generated files weren't written: %v", err)
	}
}

func TestCheckWritesNothing(t *testing.T) {
	dir := scratch(t, planTree)
	code, out, _ := runCommand(t, testRegistry(), dir, "--agent", "codex", "--check")
	if code != 1 || !strings.Contains(out, "+++ b/AGENTS.md") {
		t.Fatalf("exit %d, diff %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(dir, AgentsFile)); err == nil {
		t.Error("--check wrote a file")
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents")); err == nil {
		t.Error("--check wrote a folder")
	}
}

func TestSecondRunUpToDate(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	code, out, errb := runCommand(t, r, dir, "--agent", "claude,codex", "--yes")
	if code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	if n := strings.Count(out, "wrote "); n != 1 || !strings.Contains(out, "generated files") {
		t.Errorf("the write line isn't printed once: %q", out)
	}
	code, out, errb = runCommand(t, r, dir, "--agent", "claude,codex")
	if code != 0 || !strings.Contains(out, "up to date") {
		t.Fatalf("second run: exit %d, out %q, err %q", code, out, errb)
	}
	if code, out, _ := runCommand(t, r, dir, "--check"); code != 0 || !strings.Contains(out, "up to date") {
		t.Fatalf("check: exit %d, out %q", code, out)
	}
}

func TestCheckAfterSpecChange(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	src := strings.Replace(planTree, "Add a book to the library.", "Add a book to the library for members.", 1)
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runCommand(t, r, dir, "--check")
	if code != 1 {
		t.Fatalf("check after a spec change: exit %d", code)
	}
	if !strings.Contains(out, ".agents/skills/add-book/SKILL.md") {
		t.Errorf("check doesn't name the generated file that would change: %q", out)
	}
}

// A skill the tree drops is removed with its folder and its manifest entries.
func TestStaleFilesRemoved(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	src := planTree[:strings.Index(planTree, "add_book: skill")]
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	// A hand-written file beside the generated ones stays.
	keep := filepath.Join(dir, ".agents/skills/mine/notes.md")
	if err := os.MkdirAll(filepath.Dir(keep), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keep, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runCommand(t, r, dir, "--yes"); code != 0 {
		t.Fatalf("second write: exit %d %s", code, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents/skills/add-book")); err == nil {
		t.Error("the stale skill folder stayed")
	}
	if _, err := os.Stat(keep); err != nil {
		t.Error("a file the manifest didn't name was removed")
	}
	manifest, _ := os.ReadFile(filepath.Join(dir, ManifestPath))
	if strings.Contains(string(manifest), "add-book") {
		t.Errorf("the manifest still names it: %s", manifest)
	}
}

// The ignore section holds the generated paths, and the other sections of the
// managed block stay as they are.
func TestIgnoreBlock(t *testing.T) {
	dir := scratch(t, planTree)
	ignore := "# heron:begin (managed by heron; edits inside are replaced)\n# from heron generate\n/.heron/\n# heron:end\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(ignore), 0o644); err != nil {
		t.Fatal(err)
	}
	// A hand-written skill stays committed: nothing of it is ignored.
	mine := filepath.Join(dir, ".agents/skills/mine/notes.md")
	if err := os.MkdirAll(filepath.Dir(mine), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mine, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "claude", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	if !strings.Contains(text, "# from heron generate\n/.heron/\n") {
		t.Errorf("the generate section changed:\n%s", text)
	}
	for _, want := range []string{
		"# from heron agents\n",
		"/.agents/AGENTS.md\n",
		"/.agents/heron.json\n",
		"/.agents/skills/add-book/\n",
		"/.claude/skills\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	if strings.Contains(text, "mine") {
		t.Errorf("a hand-written skill is in the ignore block:\n%s", text)
	}
}

// The old per-folder manifest is read once to remove its files, then deleted.
func TestOldSkillManifestMigrated(t *testing.T) {
	dir := scratch(t, planTree)
	old := filepath.Join(dir, ".agents/skills/old-skill")
	if err := os.MkdirAll(old, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(old, "SKILL.md"), []byte("old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".agents/skills/.heron-skills.json"), []byte("old-skill/SKILL.md\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	if _, err := os.Stat(old); err == nil {
		t.Error("the old skill folder stayed")
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents/skills/.heron-skills.json")); err == nil {
		t.Error("the old manifest stayed")
	}
}

// The old workflow plans' manifest is read once to remove its plans, then
// deleted.
func TestOldWorkflowManifestMigrated(t *testing.T) {
	dir := scratch(t, planTree)
	plans := filepath.Join(dir, ".agents/workflows")
	if err := os.MkdirAll(plans, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plans, "old-plan.json"), []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plans, ".heron-workflows.json"), []byte("old-plan.json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	if _, err := os.Stat(filepath.Join(plans, "old-plan.json")); err == nil {
		t.Error("the old plan stayed")
	}
	if _, err := os.Stat(filepath.Join(plans, ".heron-workflows.json")); err == nil {
		t.Error("the old manifest stayed")
	}
}

// A generated file git tracks is warned about, and left to the person.
func TestTrackedWarning(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	// The run ignores the generated files, so they are added by force, as
	// an old repository that tracked them would have them.
	for _, args := range [][]string{{"init", "-q"}, {"add", "-f", ".agents"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--check")
	if code != 0 {
		t.Fatalf("check: exit %d", code)
	}
	if !strings.Contains(errb, "agents-tracked: .agents/AGENTS.md is generated; untrack it with git rm --cached .agents/AGENTS.md") {
		t.Errorf("no tracked warning: %q", errb)
	}
}

// The pack list is written and saved, and an empty one clears it.
func TestPackSaved(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--pack", "library", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents/context/packs/library.md")); err != nil {
		t.Errorf("the pack wasn't written: %v", err)
	}
	m, _, err := ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(m.Packs, ",") != "library" {
		t.Errorf("packs: %v", m.Packs)
	}
	if code, _, errb := runCommand(t, r, dir, "--pack", "", "--yes"); code != 0 {
		t.Fatalf("clear: exit %d %s", code, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents/context/packs/library.md")); err == nil {
		t.Error("the cleared pack stayed")
	}
	m, _, _ = ReadManifest(dir)
	if len(m.Packs) != 0 {
		t.Errorf("packs after clearing: %v", m.Packs)
	}
}

// An unknown pack id exits 2 without writing.
func TestUnknownPack(t *testing.T) {
	dir := scratch(t, planTree)
	code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "codex", "--pack", "nope", "--yes")
	if code != 2 || !strings.Contains(errb, "no node nope in the tree") {
		t.Fatalf("exit %d, err %q", code, errb)
	}
	if _, err := os.Stat(filepath.Join(dir, ".agents")); err == nil {
		t.Error("it wrote after an unknown pack")
	}
}

// The agent choice is saved and reused, and the level too.
func TestChoicesSaved(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "cursor", "--level", "strict", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	if code, _, errb := runCommand(t, r, dir, "--yes"); code != 0 {
		t.Fatalf("reuse: exit %d %s", code, errb)
	}
	m, _, err := ReadManifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(m.Agents, ",") != "cursor" || m.Level != "strict" {
		t.Errorf("manifest: agents %v level %q", m.Agents, m.Level)
	}
	if _, err := os.Stat(filepath.Join(dir, ".cursor/mcp.json")); err != nil {
		t.Errorf("the saved cursor target wasn't reused: %v", err)
	}
}

func TestClaudeSkillsLink(t *testing.T) {
	dir := scratch(t, planTree)
	if code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "claude", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	st, err := os.Lstat(filepath.Join(dir, ".claude", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode()&os.ModeSymlink == 0 {
		t.Fatal(".claude/skills isn't a symlink")
	}
	target, err := os.Readlink(filepath.Join(dir, ".claude", "skills"))
	if err != nil {
		t.Fatal(err)
	}
	if target != "../.agents/skills" {
		t.Errorf("target %q", target)
	}
}

func TestClaudeSkillsRealFolderSkipsTakenName(t *testing.T) {
	dir := scratch(t, planTree)
	if err := os.MkdirAll(filepath.Join(dir, ".claude", "skills", "add-book"), 0o755); err != nil {
		t.Fatal(err)
	}
	handwritten := filepath.Join(dir, ".claude", "skills", "add-book", "SKILL.md")
	if err := os.WriteFile(handwritten, []byte("mine\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "claude", "--yes")
	if code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	if !strings.Contains(errb, "hand-written") {
		t.Errorf("no warning: %q", errb)
	}
	st, err := os.Lstat(handwritten)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode()&os.ModeSymlink != 0 {
		t.Error("the hand-written skill was replaced by a link")
	}
}

func TestInvalidJSONRefused(t *testing.T) {
	dir := scratch(t, planTree)
	if err := os.WriteFile(filepath.Join(dir, ".mcp.json"), []byte("{\n  \"a\": }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "claude", "--yes")
	if code != 1 || !strings.Contains(errb, ".mcp.json") || !strings.Contains(errb, "byte") {
		t.Fatalf("exit %d, err %q", code, errb)
	}
}

func TestCodexTableOutsideBlockRefused(t *testing.T) {
	dir := scratch(t, planTree)
	if err := os.MkdirAll(filepath.Join(dir, ".codex"), 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := "[mcp_servers.heron]\ncommand = \"other\"\n"
	if err := os.WriteFile(filepath.Join(dir, ".codex", "config.toml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "codex", "--yes")
	if code != 1 || !strings.Contains(errb, "mcp_servers.heron") {
		t.Fatalf("exit %d, err %q", code, errb)
	}
}

func TestUnknownAgentAndLevel(t *testing.T) {
	dir := scratch(t, planTree)
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"--agent", "nope"}, "unknown agent"},
		{[]string{"--agent", "codex", "--level", "loud"}, "unknown level"},
	} {
		code, _, errb := runCommand(t, testRegistry(), dir, tc.args...)
		if code != 2 || !strings.Contains(errb, tc.want) {
			t.Errorf("%v: exit %d, err %q", tc.args, code, errb)
		}
	}
}

// The MCP entry is the spec's, whatever entry and profile the run reads.
func TestMCPEntryIsFixed(t *testing.T) {
	dir := scratch(t, planTree)
	code, _, errb := runCommand(t, testRegistry(), dir, "--agent", "claude", "--entry", "index.heron", "--profile", "dev", "--yes")
	if code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	data, err := os.ReadFile(filepath.Join(dir, ".mcp.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"args": [
        "mcp"
      ]`) {
		t.Errorf("args aren't exactly mcp:\n%s", data)
	}
	for _, unwanted := range []string{"--entry", "--profile"} {
		if strings.Contains(string(data), unwanted) {
			t.Errorf("%s is in the MCP entry:\n%s", unwanted, data)
		}
	}
}

// A dropped target's MCP entry is removed and the rest of the file stays.
func TestDroppedTargetRemoved(t *testing.T) {
	dir := scratch(t, planTree)
	r := testRegistry()
	if code, _, errb := runCommand(t, r, dir, "--agent", "claude", "--yes"); code != 0 {
		t.Fatalf("write: exit %d %s", code, errb)
	}
	cfg := filepath.Join(dir, ".mcp.json")
	if err := os.WriteFile(cfg, []byte(`{
  "mcpServers": {
    "heron": {
      "command": "heron",
      "args": [
        "mcp"
      ]
    }
  },
  "mine": true
}
`), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runCommand(t, r, dir, "--agent", "codex", "--yes"); code != 0 {
		t.Fatalf("second write: exit %d %s", code, errb)
	}
	data, err := os.ReadFile(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"heron"`) {
		t.Errorf("the dropped entry stayed:\n%s", data)
	}
	if !strings.Contains(string(data), `"mine": true`) {
		t.Errorf("the rest of the file changed:\n%s", data)
	}
}
