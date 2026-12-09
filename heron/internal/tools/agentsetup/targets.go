// Package agentsetup sets a repository up for coding agents: the AGENTS.md
// and CLAUDE.md blocks, the generated skills with the folder or rules each
// agent reads, the MCP entry for `heron mcp`, and the manifest `heron check`
// uses to report files edited by hand or left stale.
package agentsetup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// The MCP configuration formats the targets use.
const (
	FormatMCPServers = "mcpServers" // {"mcpServers": {"heron": {...}}}
	FormatOpencode   = "opencode"   // {"mcp": {"servers": {"heron": {...}}}}
	FormatTOML       = "toml"       // [mcp_servers.heron]
)

// Paths every target shares.
const (
	// SkillsOut is the folder the generated skills are written in.
	SkillsOut = ".agents/skills"
	// ManifestPath is the file recording what `heron agents` wrote.
	ManifestPath = ".agents/heron.json"
	// SkillsManifest is the old generated skills' own manifest, beside the
	// skills. It is read once to clean up its files, then deleted.
	SkillsManifest = ".heron-skills.json"
	// WorkflowManifest is the old generated workflow plans' manifest.
	WorkflowManifest = ".heron-workflows.json"
	// AgentsFile is the instruction file every target reads or loads.
	AgentsFile = "AGENTS.md"
)

// Target is one agent and its conventions.
type Target struct {
	Name string
	// Instructions is the file holding the managed block the agent reads.
	Instructions string
	// ClaudeFirst marks CLAUDE.md, whose block goes first so @AGENTS.md
	// loads before the file's own text.
	ClaudeFirst bool
	// SkillsDir is where the agent reads skills.
	SkillsDir string
	// LinkSkills marks a SkillsDir that `heron agents` links to SkillsOut.
	LinkSkills bool
	// RulesDir, when set, holds one generated rule per skill instead of a
	// skills folder the agent reads directly.
	RulesDir string
	// MCPPath and MCPFormat are the MCP configuration file and its shape.
	MCPPath   string
	MCPFormat string
}

// Targets is every agent `heron agents` knows, as the spec's table lists
// them.
var Targets = []Target{
	{Name: "claude", Instructions: "CLAUDE.md", ClaudeFirst: true,
		SkillsDir: ".claude/skills", LinkSkills: true,
		MCPPath: ".mcp.json", MCPFormat: FormatMCPServers},
	{Name: "codex", Instructions: AgentsFile, SkillsDir: SkillsOut,
		MCPPath: ".codex/config.toml", MCPFormat: FormatTOML},
	{Name: "cursor", Instructions: AgentsFile, SkillsDir: SkillsOut,
		RulesDir: ".cursor/rules",
		MCPPath:  ".cursor/mcp.json", MCPFormat: FormatMCPServers},
	{Name: "opencode", Instructions: AgentsFile, SkillsDir: SkillsOut,
		MCPPath: "opencode.json", MCPFormat: FormatOpencode},
}

// DefaultAgents are the targets chosen when none is given and none is
// detected.
var DefaultAgents = []string{"claude", "codex"}

// TargetByName returns the target named name, or nil.
func TargetByName(name string) *Target {
	for i := range Targets {
		if Targets[i].Name == name {
			return &Targets[i]
		}
	}
	return nil
}

// ParseAgents reads a comma-separated list of target names, in order and
// without duplicates.
func ParseAgents(list string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, name := range strings.Split(list, ",") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if TargetByName(name) == nil {
			return nil, fmt.Errorf("unknown agent %q; agents: %s", name, strings.Join(AgentNames(), ", "))
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		out = append(out, name)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no agent named; agents: %s", strings.Join(AgentNames(), ", "))
	}
	return out, nil
}

// AgentNames are the target names, in table order.
func AgentNames() []string {
	out := make([]string, len(Targets))
	for i, t := range Targets {
		out[i] = t.Name
	}
	return out
}

// Detect returns the targets whose files or folders exist in dir, in table
// order.
func Detect(dir string) []string {
	var out []string
	for _, t := range Targets {
		switch t.Name {
		case "claude":
			if exists(filepath.Join(dir, ".claude")) {
				out = append(out, t.Name)
			}
		case "codex":
			if exists(filepath.Join(dir, ".codex")) {
				out = append(out, t.Name)
			}
		case "cursor":
			if exists(filepath.Join(dir, ".cursor")) {
				out = append(out, t.Name)
			}
		case "opencode":
			if exists(filepath.Join(dir, "opencode.json")) || exists(filepath.Join(dir, ".opencode")) {
				out = append(out, t.Name)
			}
		}
	}
	return out
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
