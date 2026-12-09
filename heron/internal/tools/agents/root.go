package agents

import (
	"fmt"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// lineBudget is how many lines the root rules and the folder rules may
// have at a level, 0 for no limit.
func lineBudget(l Level) int {
	switch l {
	case Minimal:
		return 40
	case Standard:
		return 80
	case Strict:
		return 160
	}
	return 0
}

// specLine is the line that points an agent at the spec.
func specLine(entry string) string {
	if entry == "" {
		entry = "index.heron"
	}
	return "The spec is the source of truth: " + entry + ". Find and read it with the heron MCP tools (search, read, impact) or heron query; check it with heron check."
}

// rootRules writes `.agents/AGENTS.md`: the product, the spec, the project
// map, the commands and the rules of the whole repository.
func (m *model) rootRules(moved map[*proj]string) []File {
	r := m.renderer(m.t)
	var parts []string
	parts = append(parts, header(m.t, m.level.String())+"\n")
	if product := r.Summary(m.t.Root); product != "" {
		parts = append(parts, product+"\n")
	}
	if m.hasSpec {
		parts = append(parts, specLine(m.in.Entry)+"\n")
	}
	if items := m.projectMap(moved); len(items) > 0 {
		parts = append(parts, "## Projects\n\n"+strings.Join(items, "\n")+"\n")
	}
	if cmds := m.commands(); len(cmds) > 0 {
		parts = append(parts, "## Commands\n\n"+strings.Join(cmds, "\n")+"\n")
	}
	rules := m.repoRules()
	fixed := strings.Join(parts, "\n")
	text := fixed
	if len(rules) > 0 {
		text = fit(m.level, len(rules), func(keep int) string {
			return fixed + "\n" + rulesPart(rules, keep)
		})
	}
	return []File{{Path: RootRulesPath, Content: []byte(text)}}
}

// rulesPart is the `## Rules` part with the first keep of the rules, and
// the line that counts the rest.
func rulesPart(rules []string, keep int) string {
	var b strings.Builder
	b.WriteString("## Rules\n\n")
	for _, r := range rules[:keep] {
		b.WriteString(r + "\n")
	}
	if keep < len(rules) {
		b.WriteString("\n" + moreRules(len(rules)-keep) + "\n")
	}
	return b.String()
}

// moreRules is the closing line of a file that dropped rules to fit.
func moreRules(n int) string {
	return fmt.Sprintf("%d more rules apply; find them with heron query or the heron MCP tools.", n)
}

// fit is the largest text within the level's line budget: build(keep) is the
// text with the first keep of total rules, ending with the count of the
// rest when it left some out.
func fit(l Level, total int, build func(keep int) string) string {
	limit := lineBudget(l)
	full := build(total)
	if limit == 0 || strings.Count(full, "\n") <= limit {
		return full
	}
	for keep := total - 1; keep > 0; keep-- {
		if text := build(keep); strings.Count(text, "\n") <= limit {
			return text
		}
	}
	return build(0)
}

// projectMap is one item per std/impl project, in tree order.
func (m *model) projectMap(moved map[*proj]string) []string {
	var out []string
	for _, p := range m.projects {
		var facts []string
		if name := m.projectName(p); name != "" {
			facts = append(facts, name+".")
		}
		if ids := m.ids(p.implements); len(ids) > 0 {
			facts = append(facts, "Implements "+strings.Join(ids, ", ")+".")
		}
		if len(p.checks) > 0 {
			facts = append(facts, "Checks: "+runCommands(m.t, m.c, p.checks)+".")
		}
		if to, ok := moved[p]; ok {
			facts = append(facts, "Rules: "+to)
		}
		line := "- `" + p.path + "`"
		if len(facts) > 0 {
			line += ": " + strings.Join(facts, " ")
		}
		out = append(out, line)
	}
	return out
}

// ids are the stable ids of nodes, each in backticks.
func (m *model) ids(nodes []*resolve.Node) []string {
	var out []string
	for _, n := range nodes {
		out = append(out, "`"+docs.StableID(n)+"`")
	}
	return out
}

// commands are the tasks flagged command, each as the line that runs it.
func (m *model) commands() []string {
	var out []string
	project.Own(m.t, func(n *resolve.Node) bool {
		if project.KindPath(m.c, n) != "core.task" || !types.HasKindFlag(n, "command") {
			return true
		}
		line := "- `" + project.RunCommand(m.t, m.c, n) + "`"
		if text := m.proseLine(m.t, n); text != "" {
			line += ": " + text
		}
		out = append(out, line)
		return true
	})
	return out
}

// repoRules are the critical and high rules the whole repository follows,
// by priority then tree order: those no project implements, those more than
// one project implements and those the root project implements.
func (m *model) repoRules() []string {
	scope := m.scopeFor(nil)
	var rules []*resolve.Node
	for _, n := range m.universe() {
		if m.kind(n) != "spec.rule" || Priority(n) < 2 {
			continue
		}
		if impl := m.implementers[n]; len(impl) == 1 && !impl[0].root {
			continue
		}
		if len(scope.Checks[n]) > 0 && m.level < Max {
			continue
		}
		rules = append(rules, n)
	}
	m.byPriority(rules)
	var out []string
	for _, n := range rules {
		line := "- " + scope.Renderer.RuleLine(n) + " `" + docs.StableID(n) + "`"
		if tasks := scope.Checks[n]; len(tasks) > 0 {
			line += " Enforced by: " + runCommands(m.t, m.c, tasks)
		}
		out = append(out, line)
	}
	return out
}

// scopeFor is a scope over the tree's own checks and renderer holding the
// nodes, in tree order.
func (m *model) scopeFor(nodes []*resolve.Node) Scope {
	nodes = append([]*resolve.Node(nil), nodes...)
	sort.SliceStable(nodes, func(i, j int) bool { return m.before(nodes[i], nodes[j]) })
	return Scope{Nodes: nodes, Tree: m.t, Checker: m.c, Renderer: m.renderer(m.t), Checks: m.checksOf(m.t)}
}
