package agents

import (
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

// meta is what a generated skill says about itself outside its scope.
type meta struct {
	name        string
	description string
	// purpose is the paragraph under the header, without a heading.
	purpose string
	// pack returns the context pack of a referenced feature, part or
	// section, and whether there is one.
	pack func(ref *resolve.Node) ([]byte, bool)
}

// render writes a skill's files at level: its SKILL.md, a context pack of
// each referenced feature, part or section, and an escalation file for each
// level above the one it's written at. Paths are relative to the skills
// folder.
func render(scope Scope, level Level, md meta) []File {
	out := []File{{Path: md.name + "/SKILL.md", Content: renderSkill(scope, level, md)}}
	seen := map[string]bool{}
	for _, ref := range scope.Refs {
		switch project.KindPath(scope.Checker, ref) {
		case "spec.feature", "spec.part", "doc.section":
			id := docs.StableID(ref)
			if seen[id] {
				continue
			}
			seen[id] = true
			if content, ok := md.pack(ref); ok {
				out = append(out, File{Path: md.name + "/references/" + id + ".md", Content: content})
			}
		}
	}
	for l := level + 1; l <= Max; l++ {
		out = append(out, File{Path: md.name + "/references/" + l.String() + ".md", Content: renderEscalation(scope, level, l)})
	}
	return out
}

// renderSkill writes SKILL.md.
func renderSkill(scope Scope, level Level, md meta) []byte {
	var b strings.Builder
	b.WriteString("---\n")
	b.WriteString("name: " + md.name + "\n")
	b.WriteString("description: \"" + yamlEscape(md.description) + "\"\n")
	b.WriteString("---\n\n")
	b.WriteString(header(scope.Tree, level.String()) + "\n\n")
	if md.purpose != "" {
		b.WriteString(md.purpose + "\n")
	}
	d := buildDoc(scope, level, true)
	writeDoc(&b, scope, d, int(level), true)
	if level < Max {
		b.WriteString("\nStuck, or this task failed before: read references/" + (level + 1).String() + ".md.\n")
	}
	return []byte(b.String())
}

// renderEscalation writes references/<at>.md: only what at adds over the
// level below it.
func renderEscalation(scope Scope, level, at Level) []byte {
	var b strings.Builder
	b.WriteString(header(scope.Tree, at.String()) + "\n\n")
	b.WriteString("Additional guidance at the " + at.String() + " level.\n")
	below, above := buildDoc(scope, at-1, true), buildDoc(scope, at, true)
	writeDiff(&b, scope, below, above, int(at))
	return []byte(b.String())
}

// gate is one thing that proves the work is done: the check tasks to run
// and what passing them proves.
type gate struct {
	tasks []*resolve.Node
	text  string
}

// doc is one level's content of a scope, before it's laid out.
type doc struct {
	goals     []*resolve.Node
	rules     []*resolve.Node
	guidance  []*resolve.Node
	terms     []*resolve.Node
	procedure *resolve.Node
	gates     []gate
	refs      []*resolve.Node
	rationale bool
	examples  bool
}

// buildDoc is what one level holds, with the conflicts of the scope
// already resolved.
func buildDoc(scope Scope, level Level, terms bool) doc {
	d := doc{rationale: level >= Strict, examples: level >= Max, refs: scope.Refs}
	d.goals, d.rules, d.guidance = scope.atLevel(level, scope.settle)
	if level >= Strict && scope.Skill != nil {
		for _, ch := range scope.Skill.Children {
			if project.KindPath(scope.Checker, ch) == "agents.procedure" {
				d.procedure = ch
				break
			}
		}
	}
	if level >= Standard {
		d.gates = scope.Gates
	}
	if terms {
		d.terms = scope.terms(d)
	}
	return d
}

// atLevel are the goals and qualities, the rules and the guidance the level
// holds, each by priority then tree order, and with the conflicts of the
// scope resolved when asked.
func (s Scope) atLevel(level Level, conflicts bool) (goals, rules, guidance []*resolve.Node) {
	stay := map[*resolve.Node]bool{}
	for _, n := range s.rules() {
		stay[n] = true
	}
	if conflicts {
		stay, _ = s.kept()
	}
	for _, n := range s.Nodes {
		if int(level) < nodeLevel(s, n) {
			continue
		}
		switch project.KindPath(s.Checker, n) {
		case "spec.goal", "spec.quality":
			goals = append(goals, n)
		case "spec.rule":
			if stay[n] {
				rules = append(rules, n)
			}
		case "spec.guidance":
			guidance = append(guidance, n)
		}
	}
	sortPriority(goals)
	sortPriority(rules)
	sortPriority(guidance)
	return goals, rules, guidance
}

// sortPriority orders nodes by priority, from critical to low, keeping the
// tree order they come in.
func sortPriority(nodes []*resolve.Node) {
	sort.SliceStable(nodes, func(i, j int) bool { return Priority(nodes[i]) > Priority(nodes[j]) })
}

// terms are the terms linked anywhere the skill renders: its purpose (the
// skill node's own text, or the feature's for an implicit skill, whose
// reference holds it), its goals, rules and guidance, its procedure and its
// references.
func (s Scope) terms(d doc) []*resolve.Node {
	var nodes []*resolve.Node
	if s.Skill != nil {
		nodes = append(nodes, s.Skill)
	}
	nodes = append(nodes, d.goals...)
	nodes = append(nodes, d.rules...)
	nodes = append(nodes, d.guidance...)
	if d.procedure != nil {
		nodes = append(nodes, d.procedure)
	}
	nodes = append(nodes, d.refs...)
	return s.Renderer.Terms(nodes...)
}

// head writes a section heading, with a blank line before it.
func head(b *strings.Builder, title string) {
	if b.Len() > 0 && !strings.HasSuffix(b.String(), "\n\n") {
		b.WriteString("\n")
	}
	b.WriteString("## " + title + "\n")
}

// writeGoals, writeRules, writeGuidance and writeTerms write one section
// each, as a skill and a folder both lay it out.
func writeGoals(b *strings.Builder, scope Scope, nodes []*resolve.Node, title string) {
	if len(nodes) == 0 {
		return
	}
	head(b, title)
	for _, n := range nodes {
		b.WriteString("\n" + entry(scope.Renderer, n) + "\n")
	}
}

func writeRules(b *strings.Builder, scope Scope, nodes []*resolve.Node, d doc, title string) {
	if len(nodes) == 0 {
		return
	}
	head(b, title)
	for _, n := range nodes {
		b.WriteString("\n" + ruleEntry(scope, n, d) + "\n")
	}
}

func writeGuidance(b *strings.Builder, scope Scope, nodes []*resolve.Node) {
	if len(nodes) == 0 {
		return
	}
	head(b, "Guidance")
	for _, n := range nodes {
		b.WriteString("\n" + guidanceEntry(scope.Renderer, n) + "\n")
	}
}

func writeTerms(b *strings.Builder, scope Scope, nodes []*resolve.Node) {
	if len(nodes) == 0 {
		return
	}
	head(b, "Terms")
	for _, n := range nodes {
		b.WriteString("\n" + entry(scope.Renderer, n) + "\n")
	}
}

func writeGates(b *strings.Builder, scope Scope, gates []gate, title string) {
	if len(gates) == 0 {
		return
	}
	head(b, title)
	for _, g := range gates {
		b.WriteString("\n" + gateEntry(scope, g) + "\n")
	}
}

// rulesTitle is the heading of a skill's rules.
func rulesTitle(level int) string {
	if level >= int(Strict) {
		return "Rules, in order (a higher one wins)"
	}
	return "Rules"
}

// gatesTitle is the heading of a skill's gates.
func gatesTitle(level int) string {
	if level >= int(Strict) {
		return "Gates"
	}
	return "Done when"
}

// writeDoc lays out a whole SKILL.md's sections after its purpose.
func writeDoc(b *strings.Builder, scope Scope, d doc, level int, skill bool) {
	writeGoals(b, scope, d.goals, "Goals")
	writeRules(b, scope, d.rules, d, rulesTitle(level))
	writeGuidance(b, scope, d.guidance)
	writeTerms(b, scope, d.terms)
	if d.procedure != nil {
		head(b, "Procedure")
		if text := strings.TrimSpace(scope.Renderer.Prose(d.procedure)); text != "" {
			b.WriteString("\n" + text + "\n")
		}
	}
	writeGates(b, scope, d.gates, gatesTitle(level))
	if len(d.refs) > 0 {
		head(b, "References")
		for _, n := range d.refs {
			b.WriteString("\n" + refEntry(scope, n) + "\n")
		}
	}
}

// has reports whether nodes holds n.
func has(nodes []*resolve.Node, n *resolve.Node) bool {
	for _, x := range nodes {
		if x == n {
			return true
		}
	}
	return false
}

// without are the nodes of above that below doesn't hold.
func without(above, below []*resolve.Node) []*resolve.Node {
	var out []*resolve.Node
	for _, n := range above {
		if !has(below, n) {
			out = append(out, n)
		}
	}
	return out
}

// writeDiff writes what above adds over below.
func writeDiff(b *strings.Builder, scope Scope, below, above doc, level int) {
	goals := without(above.goals, below.goals)
	guidance := without(above.guidance, below.guidance)
	rules := without(above.rules, below.rules)
	writeGoals(b, scope, goals, "Goals")
	writeRules(b, scope, rules, above, rulesTitle(level))
	// Rules the lower level already had can gain a rationale or examples.
	if above.rationale && !below.rationale || above.examples && !below.examples {
		var extras []string
		for _, n := range above.rules {
			if !has(below.rules, n) {
				continue
			}
			if above.rationale && !below.rationale {
				if r := project.Rationale(scope.Checker, n); r != nil {
					extras = append(extras, "- `"+docs.StableID(n)+"` Rationale: "+oneLine(scope.Renderer.Prose(r)))
				}
			}
			if above.examples && !below.examples {
				for _, ex := range n.Children {
					if project.KindPath(scope.Checker, ex) == "spec.example" {
						extras = append(extras, "- `"+docs.StableID(n)+"` Example: "+oneLine(scope.Renderer.Prose(ex)))
					}
				}
			}
		}
		if len(extras) > 0 && len(rules) == 0 {
			head(b, "Rules")
		}
		for _, e := range extras {
			b.WriteString("\n" + e + "\n")
		}
	}
	writeGuidance(b, scope, guidance)
	writeTerms(b, scope, without(above.terms, below.terms))
	if above.procedure != nil && below.procedure == nil {
		head(b, "Procedure")
		if text := strings.TrimSpace(scope.Renderer.Prose(above.procedure)); text != "" {
			b.WriteString("\n" + text + "\n")
		}
	}
	if len(above.gates) > 0 && len(below.gates) == 0 {
		writeGates(b, scope, above.gates, gatesTitle(level))
	}
}

// entry is a goal, quality or guidance as one line.
func entry(r *docs.Renderer, n *resolve.Node) string {
	id := docs.StableID(n)
	text := oneLine(r.Prose(n))
	summary := ""
	if r != nil {
		summary = oneLine(r.Summary(n))
	}
	if summary == "" {
		summary = text
	}
	name := ""
	if r != nil {
		name = r.Name(n)
	}
	if name == "" || name == id {
		return "- `" + id + "`: " + summary
	}
	return "- **" + name + "** (`" + id + "`): " + summary
}

// guidanceEntry is a guidance as one line.
func guidanceEntry(r *docs.Renderer, n *resolve.Node) string {
	if n.Name == "" {
		return "- " + oneLine(r.Prose(n))
	}
	return entry(r, n)
}

// ruleEntry is a rule's line, with its rationale and examples when the
// level includes them.
func ruleEntry(scope Scope, n *resolve.Node, d doc) string {
	line := ""
	if scope.Renderer != nil {
		line = scope.Renderer.RuleLine(n)
	}
	if line == "" {
		for _, ch := range n.Children {
			if project.KindPath(scope.Checker, ch) == "spec.must" {
				line = oneLine(scope.Renderer.Prose(ch))
				break
			}
		}
	}
	out := "- " + line + " `" + docs.StableID(n) + "`"
	if d.rationale {
		if r := project.Rationale(scope.Checker, n); r != nil {
			out += "\n  Rationale: " + oneLine(scope.Renderer.Prose(r))
		}
	}
	if d.examples {
		if tasks := scope.Checks[n]; len(tasks) > 0 {
			out += "\n  Enforced by: " + runCommands(scope.Tree, scope.Checker, tasks)
		}
		for _, ex := range n.Children {
			if project.KindPath(scope.Checker, ex) == "spec.example" {
				out += "\n  Example: " + oneLine(scope.Renderer.Prose(ex))
			}
		}
	}
	return out
}

// gateEntry is one gate: the commands of the tasks it names, then what
// passing proves.
func gateEntry(scope Scope, g gate) string {
	if len(g.tasks) == 0 {
		return "- " + g.text
	}
	cmds := runCommands(scope.Tree, scope.Checker, g.tasks)
	if g.text == "" {
		return "- " + cmds
	}
	return "- " + cmds + ": " + g.text
}

// runCommands are the commands running the tasks, each in backticks,
// joined by a comma.
func runCommands(t *resolve.Tree, c *types.Checker, tasks []*resolve.Node) string {
	var cmds []string
	for _, task := range tasks {
		cmds = append(cmds, "`"+project.RunCommand(t, c, task)+"`")
	}
	return strings.Join(cmds, ", ")
}

// refEntry is one reference line: a context pack for a container, or the
// node's id.
func refEntry(scope Scope, n *resolve.Node) string {
	id := docs.StableID(n)
	kind := project.KindPath(scope.Checker, n)
	switch kind {
	case "spec.feature", "spec.part", "doc.section":
		name := scope.Renderer.Name(n)
		if name == "" {
			name = id
		}
		return "- [" + name + "](references/" + id + ".md)"
	}
	return "- `" + id + "`"
}

// header is the generated header of a file written at a level, or of a file
// with none when level is empty.
func header(t *resolve.Tree, level string) string { return workflows.Header(t, level) }

// yamlEscape quotes a description for a double-quoted YAML scalar.
func yamlEscape(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	return strings.ReplaceAll(s, `"`, `\"`)
}
