package agents

import (
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
)

// folderPlan is one project's folder rules before they are laid out.
type folderPlan struct {
	p     *proj
	name  string
	scope Scope
	d     doc
	// narrowed are the subtrees a project's paths narrow to a file pattern.
	narrowed []narrowed
}

// narrowed is the nodes of a subtree a file pattern narrows.
type narrowed struct {
	title string
	nodes []*resolve.Node
}

// folderRules writes the folder rules of each project that implements
// something, to its folder or, where a hand-written file stands there, to
// .agents/projects. It returns the projects whose rules moved, with the
// path they moved to.
func (m *model) folderRules() ([]File, map[*proj]string) {
	var out []File
	moved := map[*proj]string{}
	for _, p := range m.projects {
		if p.root || p.external || len(p.implements) == 0 {
			continue
		}
		f := m.planFolder(p)
		to := join(p.path, "AGENTS.md")
		if m.taken(to) {
			to = join(ProjectsDir, p.node.Path()+".md")
			moved[p] = to
			m.warn(CodeFolderTaken, "%s wasn't written by heron agents; the folder rules are in %s",
				join(p.path, "AGENTS.md"), to)
		}
		out = append(out, File{Path: to, Content: []byte(f.text(m))})
	}
	return out, moved
}

// planFolder collects what a project's folder rules hold.
func (m *model) planFolder(p *proj) *folderPlan {
	f := &folderPlan{p: p, name: m.projectName(p)}
	if f.name == "" {
		f.name = p.path
	}
	// The nodes of each narrowed subtree stand apart under their own
	// heading.
	apart := map[*resolve.Node]bool{}
	var secs []narrowed
	for _, r := range p.paths {
		if r.Target == nil || !m.within(p, r.Target) {
			continue
		}
		sec := narrowed{title: m.renderer(m.t).Name(r.Target) + " (" + r.Pattern + ")"}
		for _, n := range m.subtree(r.Target) {
			if !apart[n] {
				apart[n] = true
				sec.nodes = append(sec.nodes, n)
			}
		}
		secs = append(secs, sec)
	}
	seen := map[*resolve.Node]bool{}
	var nodes []*resolve.Node
	for _, root := range p.implements {
		for _, n := range m.subtree(root) {
			if seen[n] || apart[n] || !holds(m.kind(n)) {
				continue
			}
			seen[n] = true
			nodes = append(nodes, n)
		}
	}
	f.scope = m.scopeFor(nodes)
	f.d = buildDoc(f.scope, m.level, false)
	f.d.gates = m.taskGates(p.checks)
	for _, s := range secs {
		var kept []*resolve.Node
		for _, n := range s.nodes {
			if holds(m.kind(n)) {
				kept = append(kept, n)
			}
		}
		sc := m.scopeFor(kept)
		goals, rules, guidance := sc.atLevel(m.level, false)
		n := narrowed{title: s.title}
		n.nodes = append(append(append(n.nodes, goals...), rules...), guidance...)
		f.narrowed = append(f.narrowed, n)
	}
	return f
}

// holds reports whether a folder's rules hold nodes of a kind.
func holds(kind string) bool {
	switch kind {
	case "spec.goal", "spec.quality", "spec.rule", "spec.guidance":
		return true
	}
	return false
}

// within reports whether a node stands in a subtree the project
// implements.
func (m *model) within(p *proj, n *resolve.Node) bool {
	for _, impl := range m.implementers[n] {
		if impl == p {
			return true
		}
	}
	return false
}

// taskGates are tasks as gates, each with the first line of its text.
func (m *model) taskGates(tasks []*resolve.Node) []gate {
	var out []gate
	for _, t := range tasks {
		out = append(out, gate{tasks: []*resolve.Node{t}, text: m.proseLine(m.t, t)})
	}
	return out
}

// text lays the folder rules out, within the level's line budget.
func (f *folderPlan) text(m *model) string {
	rules := len(f.d.rules)
	for _, n := range f.narrowed {
		for _, x := range n.nodes {
			if m.kind(x) == "spec.rule" {
				rules++
			}
		}
	}
	if rules == 0 {
		return f.lay(m, rules, rules)
	}
	return fit(m.level, rules, func(keep int) string { return f.lay(m, rules, keep) })
}

// lay writes the folder rules with the first keep of their rules.
func (f *folderPlan) lay(m *model, total, keep int) string {
	var b strings.Builder
	b.WriteString(header(m.t, m.level.String()) + "\n\n")
	b.WriteString("# " + f.name + "\n\n")
	b.WriteString("Rules for " + f.p.path + ". Read " + RootRulesPath + " for the whole repository.\n")
	left := keep
	take := func(nodes []*resolve.Node) []*resolve.Node {
		var out []*resolve.Node
		for _, n := range nodes {
			if m.kind(n) == "spec.rule" {
				if left == 0 {
					continue
				}
				left--
			}
			out = append(out, n)
		}
		return out
	}
	d := f.d
	d.rules = take(d.rules)
	writeGoals(&b, f.scope, d.goals, "Goals")
	writeRules(&b, f.scope, d.rules, d, "Rules")
	writeGuidance(&b, f.scope, d.guidance)
	writeGates(&b, f.scope, d.gates, "Gates")
	for _, n := range f.narrowed {
		nodes := take(n.nodes)
		if len(nodes) == 0 {
			continue
		}
		head(&b, n.title)
		for _, x := range nodes {
			switch m.kind(x) {
			case "spec.rule":
				b.WriteString("\n" + ruleEntry(f.scope, x, d) + "\n")
			case "spec.guidance":
				b.WriteString("\n" + guidanceEntry(f.scope.Renderer, x) + "\n")
			default:
				b.WriteString("\n" + entry(f.scope.Renderer, x) + "\n")
			}
		}
	}
	if keep < total {
		b.WriteString("\n" + moreRules(total-keep) + "\n")
	}
	return b.String()
}
