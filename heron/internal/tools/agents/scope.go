// Package agents is the deterministic agent projection of a tree: the
// files coding agents read, computed in memory from the checked tree, the
// guidance level, the std/impl projects and the check tasks alone. It writes
// nothing and reads nothing else, so the same inputs give the same bytes.
package agents

import (
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
	"github.com/aiviarium/sparrow/heron/internal/tools/prose"
)

// Scope is what one skill, folder or feature collects: the rules, goals,
// qualities and guidance it holds in tree order, its references and the
// gates that prove it.
type Scope struct {
	// Skill is the skill node of an explicit skill, nil otherwise.
	Skill    *resolve.Node
	Nodes    []*resolve.Node
	Refs     []*resolve.Node
	Tree     *resolve.Tree
	Checker  *types.Checker
	Renderer *docs.Renderer
	// Checks maps each rule a check task of the tree names to those tasks.
	Checks map[*resolve.Node][]*resolve.Node
	// Gates are the check tasks and verify nodes that say the work is done.
	Gates []gate
	// settle drops the lower priority rule of two that conflict.
	settle bool
}

// File is one generated file. In an Item its path is relative to the skills
// folder, in an Output it is relative to the repository root.
type File struct {
	Path    string
	Content []byte
}

// Priority is a node's priority: critical 3, high 2, normal 1, low 0. The
// flags are std/core's, so a qualified `<core.critical>` reads the same as
// `<critical>`: only the flag's last name decides.
func Priority(n *resolve.Node) int {
	for _, f := range project.KindFlags(n) {
		if i := strings.LastIndexByte(f, '.'); i >= 0 {
			f = f[i+1:]
		}
		switch f {
		case "critical":
			return 3
		case "high":
			return 2
		case "low":
			return 0
		}
	}
	return 1
}

// SkillName is a skill node's generated name: its name with `_` turned
// into `-`.
func SkillName(n *resolve.Node) string { return strings.ReplaceAll(n.Name, "_", "-") }

// The Agent Skills description limits: over MaxDescription is an error,
// over WarnDescription a warning.
const (
	MaxDescription  = 1024
	WarnDescription = 500
)

// DescriptionProblem checks a generated description's length: an error over
// the Agent Skills limit, naming the skill, else a warning over the length
// that keeps it lean.
func DescriptionProblem(source, description string) (warning string, err error) {
	n := utf8.RuneCountInString(description)
	switch {
	case n > MaxDescription:
		return "", fmt.Errorf("skill %s: its description is %d characters, over the %d Agent Skills limit; shorten its purpose or triggers",
			source, n, MaxDescription)
	case n > WarnDescription:
		return fmt.Sprintf("skill %s: its description is %d characters; keep it under %d", source, n, WarnDescription), nil
	}
	return "", nil
}

// Description is a skill's generated description: the first paragraph of
// its purpose, then its triggers.
func Description(r *docs.Renderer, c *types.Checker, n *resolve.Node) string {
	var triggers []string
	for _, ch := range n.Children {
		if project.KindPath(c, ch) == "agents.trigger" {
			if text := firstParagraph(r, ch); text != "" {
				triggers = append(triggers, text)
			}
		}
	}
	description := firstParagraph(r, n)
	if description != "" {
		description += " "
	}
	return description + "Use when " + strings.Join(triggers, "; ") + "."
}

func firstParagraph(r *docs.Renderer, n *resolve.Node) string {
	text := strings.TrimSpace(r.Prose(n))
	if i := strings.Index(text, "\n\n"); i >= 0 {
		text = text[:i]
	}
	return oneLine(text)
}

func oneLine(text string) string { return strings.Join(strings.Fields(text), " ") }

// collect is a scope: for an explicit skill, its own child rules, goals and
// guidance; each reference that is a rule, goal, quality or guidance; for
// each reference that is a feature, part or section, every rule, guidance
// and goal inside it, nested features too, and every rule whose references
// name it; and the goals and qualities the collected rules and features
// reference. An implicit skill collects as a skill that references its
// feature alone. The result is deduplicated by stable id, in tree order.
func (m *model) collect(t *resolve.Tree, skill *resolve.Node, refs []*resolve.Node) Scope {
	c := m.c
	scope := Scope{Skill: skill, Tree: t, Checker: c, Renderer: m.renderer(t), Checks: m.checksOf(t)}
	seen := map[string]bool{}
	var nodes []*resolve.Node
	add := func(n *resolve.Node) {
		if n == nil {
			return
		}
		// A reference to a package's node names a mounted copy of it; the
		// scope holds the declaration, as the check map does.
		n = project.Origin(n)
		id := docs.StableID(n)
		if seen[id] {
			return
		}
		seen[id] = true
		nodes = append(nodes, n)
	}
	k := func(n *resolve.Node) string { return project.KindPath(c, n) }
	// Its own child rules, goals and guidance.
	if skill != nil {
		for _, ch := range skill.Children {
			switch k(ch) {
			case "spec.rule", "spec.goal", "spec.guidance":
				add(ch)
			}
		}
	}
	// Its references, by priority then tree order.
	refs = append([]*resolve.Node(nil), refs...)
	m.byPriority(refs)
	scope.Refs = refs
	var containers []*resolve.Node
	for _, r := range refs {
		switch k(r) {
		case "spec.rule", "spec.goal", "spec.quality", "spec.guidance":
			add(r)
		case "spec.feature", "spec.part", "doc.section":
			containers = append(containers, r)
		}
	}
	// Everything inside each referenced container, and every rule that
	// references it.
	var served []*resolve.Node
	var walk func(n *resolve.Node)
	walk = func(n *resolve.Node) {
		// AllChildren follows a mounted node to its package's subtree.
		for _, ch := range n.AllChildren() {
			switch k(ch) {
			case "spec.rule", "spec.goal", "spec.guidance":
				add(ch)
			case "spec.feature":
				served = append(served, project.Served(c, ch)...)
			}
			walk(ch)
		}
	}
	container := map[*resolve.Node]bool{}
	for _, n := range containers {
		container[n] = true
		if k(n) == "spec.feature" {
			served = append(served, project.Served(c, n)...)
		}
		walk(n)
	}
	project.Own(t, func(n *resolve.Node) bool {
		if k(n) != "spec.rule" {
			return true
		}
		for _, target := range project.HardTargets(c, n) {
			if container[target] {
				add(n)
				break
			}
		}
		return true
	})
	// The goals and qualities the collected rules and features reference.
	for _, n := range nodes {
		if k(n) == "spec.rule" {
			served = append(served, project.Served(c, n)...)
		}
	}
	for _, n := range served {
		add(n)
	}
	sort.SliceStable(nodes, func(i, j int) bool { return m.before(nodes[i], nodes[j]) })
	scope.Nodes = nodes
	return scope
}

// nodeLevel is the first guidance level that includes a node of the scope.
func nodeLevel(scope Scope, n *resolve.Node) int {
	kind := project.KindPath(scope.Checker, n)
	if kind == "spec.guidance" {
		if Priority(n) >= 1 {
			return int(Standard)
		}
		return int(Max)
	}
	if kind == "spec.rule" {
		if len(scope.Checks[n]) > 0 {
			return int(Max)
		}
	}
	switch Priority(n) {
	case 3, 2:
		return int(Minimal)
	case 1:
		return int(Standard)
	}
	return int(Max)
}

// rules are the scope's rules in tree order.
func (s Scope) rules() []*resolve.Node {
	var out []*resolve.Node
	for _, n := range s.Nodes {
		if project.KindPath(s.Checker, n) == "spec.rule" {
			out = append(out, n)
		}
	}
	return out
}

// Conflict is a pair of conflicting rules of one scope, and the rule
// generation leaves out, nil when it keeps both.
type Conflict struct {
	A, B    *resolve.Node
	Dropped *resolve.Node
}

// Conflicts are the conflicting rule pairs of the scope, in tree order: the
// higher priority one of a pair stays and the other is dropped, and at equal
// priority both stay.
func (s Scope) Conflicts() []Conflict {
	rules := s.rules()
	stay := map[*resolve.Node]bool{}
	for _, n := range rules {
		stay[n] = true
	}
	var out []Conflict
	for i := 0; i < len(rules); i++ {
		for j := i + 1; j < len(rules); j++ {
			a, b := rules[i], rules[j]
			if !stay[a] || !stay[b] {
				continue
			}
			if !prose.Opposite(prose.Strength(s.Checker, a), prose.Strength(s.Checker, b)) {
				continue
			}
			if prose.NormalizeRule(s.Checker, a) != prose.NormalizeRule(s.Checker, b) {
				continue
			}
			switch {
			case Priority(a) > Priority(b):
				stay[b] = false
				out = append(out, Conflict{A: a, B: b, Dropped: b})
			case Priority(b) > Priority(a):
				stay[a] = false
				out = append(out, Conflict{A: a, B: b, Dropped: a})
			default:
				out = append(out, Conflict{A: a, B: b})
			}
		}
	}
	return out
}

// kept resolves the conflicts of the scope: a dropped rule stays out, and
// an equal pair stays with a warning naming both.
func (s Scope) kept() (map[*resolve.Node]bool, []string) {
	stay := map[*resolve.Node]bool{}
	for _, n := range s.rules() {
		stay[n] = true
	}
	var warnings []string
	for _, c := range s.Conflicts() {
		if c.Dropped != nil {
			stay[c.Dropped] = false
			continue
		}
		warnings = append(warnings, fmt.Sprintf("rules %s and %s have the same text with opposite strengths and equal priority; keeping both",
			docs.StableID(c.A), docs.StableID(c.B)))
	}
	return stay, warnings
}

// ConflictWarnings are the conflicts of one scope that generation can't
// settle by priority.
func ConflictWarnings(scope Scope) []string {
	_, warnings := scope.kept()
	return warnings
}
