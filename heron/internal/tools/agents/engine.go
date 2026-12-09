package agents

import (
	"fmt"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

// Input is everything a projection reads. Tree and Checker come from the
// checked entry point; the std/impl projects and the check tasks are read
// from the tree.
type Input struct {
	Tree    *resolve.Tree
	Checker *types.Checker
	// Entry is the entry point's path as the spec line names it, or
	// index.heron when empty.
	Entry string
	// Level is the guidance level of every output, as the command line
	// names it. When empty, a skill's own level, then the tree's
	// skills.level, then standard apply.
	Level string
	// Packs are the stable ids of the nodes whose context packs are
	// written to .agents/context/packs.
	Packs []string
	// Only limits Skills to the skill of that name.
	Only string
	// SkillsOut is the folder the skills are written in, inside the
	// repository. When empty, the tree's skills.out, else .agents/skills.
	SkillsOut string
	// Taken reports whether a path, relative to the repository root with
	// `/` separators, holds something `heron agents` didn't write. The
	// projection leaves such a path alone. It is the only thing the
	// projection asks of the repository, and nil means nothing is taken.
	Taken func(path string) bool
}

// Warning is something the projection did that its reader should know,
// under a code such as agents-folder-taken.
type Warning struct {
	Code    string
	Message string
}

// The warning codes.
const (
	CodeFolderTaken   = "agents-folder-taken"
	CodeSkillTaken    = "agents-skill-taken"
	CodePlanTaken     = "agents-plan-taken"
	CodeSkillName     = "skill-name-taken"
	CodeDescription   = "skill-description"
	CodeSkillSize     = "skill-size"
	CodeSkillConflict = "skill-conflict"
)

// Output is a projection: every file it writes, sorted by path, and its
// warnings in the order they arose.
type Output struct {
	Files    []File
	Warnings []Warning
	// HasSpec reports whether the tree has spec nodes: its own, or those a
	// project implements.
	HasSpec bool
}

// The paths of the projection.
const (
	RootRulesPath   = ".agents/AGENTS.md"
	ProjectsDir     = ".agents/projects"
	ContextDir      = ".agents/context"
	DefaultSkillsAt = ".agents/skills"
)

// Project computes the whole projection of a tree: the root rules, the
// folder rules of each std/impl project, the skills, the workflow plans and
// the agent export. It writes nothing. The same input gives the same files,
// byte for byte, whatever order a list in it is written in.
func Project(in Input) (*Output, error) {
	m, err := newModel(in)
	if err != nil {
		return nil, err
	}
	out := &Output{}
	skills, err := m.skills(in.Only, in.Packs)
	if err != nil {
		return nil, err
	}
	folders, moved := m.folderRules()
	out.Files = append(out.Files, skills.files...)
	out.Files = append(out.Files, m.rootRules(moved)...)
	out.Files = append(out.Files, folders...)
	plans, err := m.plans()
	if err != nil {
		return nil, err
	}
	out.Files = append(out.Files, plans...)
	out.Files = append(out.Files, skills.context...)
	return m.finish(out)
}

// Skills computes the skill folders alone, each file relative to the skills
// folder: the explicit skills, the implicit skills of the features, and the
// run skill of each workflow.
func Skills(in Input) ([]Item, []Warning, error) {
	m, err := newModel(in)
	if err != nil {
		return nil, nil, err
	}
	s, err := m.skills(in.Only, in.Packs)
	if err != nil {
		return nil, nil, err
	}
	return s.items, m.warnings, nil
}

// finish sorts the files and refuses two files at one path.
func (m *model) finish(out *Output) (*Output, error) {
	sort.SliceStable(out.Files, func(i, j int) bool { return out.Files[i].Path < out.Files[j].Path })
	for i := 1; i < len(out.Files); i++ {
		if out.Files[i].Path == out.Files[i-1].Path {
			return nil, fmt.Errorf("two outputs write %s; give the projects different paths", out.Files[i].Path)
		}
	}
	out.Warnings = m.warnings
	out.HasSpec = m.hasSpec
	return out, nil
}

// taken reports whether a path holds something the projection didn't write.
func (m *model) taken(p string) bool { return m.in.Taken != nil && m.in.Taken(p) }

// join is a slash path from folder and name, leaving out a folder of ".".
func join(parts ...string) string {
	var keep []string
	for _, p := range parts {
		p = strings.Trim(p, "/")
		if p != "" && p != "." {
			keep = append(keep, p)
		}
	}
	return strings.Join(keep, "/")
}

// plans are the workflow plans, in the workflows folder, those a hand-written
// file stands at left alone.
func (m *model) plans() ([]File, error) {
	plans, err := workflows.Plans(m.t, m.c)
	if err != nil {
		return nil, err
	}
	dir, err := cleanFolder(strings.TrimSpace(workflows.TreeOut(m.t)))
	if err != nil {
		return nil, fmt.Errorf("skills.workflows: %w", err)
	}
	var out []File
	for _, p := range plans {
		at := join(dir, p.Path)
		if m.taken(at) {
			m.warn(CodePlanTaken, "%s wasn't generated; rename the workflow or move the file", at)
			continue
		}
		out = append(out, File{Path: at, Content: p.Content})
	}
	return out, nil
}
