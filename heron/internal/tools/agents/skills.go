package agents

import (
	"fmt"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

// Skill is one skill node, the tree it reads, and the package it came from.
type Skill struct {
	Node    *resolve.Node
	Tree    *resolve.Tree
	Package *resolve.Package // nil for the tree's own
}

// Source names a skill for a message: its package and node name.
func (s Skill) Source() string {
	if s.Package != nil {
		return workflows.PackageLabel(s.Package) + "." + s.Node.Name
	}
	return s.Node.Name
}

// All are the tree's skill nodes and those of each package in skills.from,
// in that order, each package once.
func All(t *resolve.Tree, c *types.Checker) []Skill {
	var out []Skill
	project.Own(t, func(n *resolve.Node) bool {
		if project.KindPath(c, n) == "agents.skill" {
			out = append(out, Skill{Node: n, Tree: t})
		}
		return true
	})
	for _, p := range workflows.FromPackages(t) {
		project.Own(p.Tree, func(n *resolve.Node) bool {
			if project.KindPath(c, n) == "agents.skill" {
				out = append(out, Skill{Node: n, Tree: p.Tree, Package: p})
			}
			return true
		})
	}
	return out
}

// Item is one generated folder: a skill's, an implicit skill's or a
// workflow's run skill.
type Item struct {
	Name string // the folder
	// Skill is the skill node of an explicit skill, Feature the feature of
	// an implicit one. A run skill has neither.
	Skill   *resolve.Node
	Feature *resolve.Node
	Tree    *resolve.Tree
	Level   Level
	// Files are the folder's files, their paths relative to the skills
	// folder.
	Files []File
}

// NoSkillError is a skill name that names no skill of the tree.
type NoSkillError struct{ Name string }

func (e *NoSkillError) Error() string { return fmt.Sprintf("no skill %q in the tree", e.Name) }

// The longest name an Agent Skills folder may have.
const maxName = 64

// skillResult is what the skills part of a run computes.
type skillResult struct {
	items []Item
	// files are the skills' files with their paths from the repository
	// root.
	files []File
	// context are the files of the agent export.
	context []File
}

// spec is one skill about to be written.
type spec struct {
	name    string
	source  string
	skill   *Skill
	feature *resolve.Node
	run     *workflows.Workflow
	level   Level
	scope   Scope
}

// skillsOut is the folder the skills are written in.
func (m *model) skillsOut() (string, error) {
	out := m.in.SkillsOut
	if out == "" {
		out = TreeOut(m.t)
	}
	clean, err := cleanFolder(strings.TrimSpace(out))
	if err != nil {
		return "", fmt.Errorf("skills.out: %w", err)
	}
	if clean == "." {
		return "", nil
	}
	return clean, nil
}

// skills computes every skill folder and the agent export, and the context
// packs the skills reference.
func (m *model) skills(only string, packs []string) (*skillResult, error) {
	out, err := m.skillsOut()
	if err != nil {
		return nil, err
	}
	specs, err := m.skillSpecs()
	if err != nil {
		return nil, err
	}
	if only != "" {
		var keep []*spec
		for _, s := range specs {
			if s.name == only && s.run == nil {
				keep = append(keep, s)
			}
		}
		if len(keep) == 0 {
			return nil, &NoSkillError{Name: only}
		}
		specs = keep
	}
	var live []*spec
	for _, s := range specs {
		dir := join(out, s.name)
		if m.taken(dir) {
			m.warn(CodeSkillTaken, "%s wasn't generated; rename the skill or move the folder", dir)
			continue
		}
		live = append(live, s)
	}
	for _, s := range live {
		if err := m.scopeOf(s); err != nil {
			return nil, err
		}
	}
	res := &skillResult{}
	ex, err := m.loadExports(live, packs)
	if err != nil {
		return nil, err
	}
	for _, s := range live {
		it, err := m.render(s, ex, out)
		if err != nil {
			return nil, err
		}
		res.items = append(res.items, it)
		for _, f := range it.Files {
			res.files = append(res.files, File{Path: join(out, f.Path), Content: f.Content})
		}
	}
	res.context = ex.context(packs)
	return res, nil
}

// skillSpecs lists the skills to write: the skill nodes, the implicit
// skills of the features, and a run skill for each workflow, refusing two
// that take one name.
func (m *model) skillSpecs() ([]*spec, error) {
	var out []*spec
	names := map[string]string{}
	add := func(name, source string) error {
		if other, ok := names[name]; ok {
			return fmt.Errorf("%s and %s both become %s; rename one", other, source, name)
		}
		names[name] = source
		return nil
	}
	for _, s := range All(m.t, m.c) {
		sk := s
		name := SkillName(s.Node)
		if err := add(name, "skill "+s.Source()); err != nil {
			return nil, err
		}
		l, err := EffectiveLevel(m.t, m.c, s.Node, m.in.Level)
		if err != nil {
			return nil, err
		}
		out = append(out, &spec{name: name, source: "skill " + s.Source(), skill: &sk, level: l})
	}
	// An implicit skill gives way to a skill node of its name.
	implicit := map[string]*resolve.Node{}
	for _, f := range m.implicitFeatures() {
		name := implicitName(docs.StableID(f))
		if _, ok := names[name]; ok {
			if _, isImplicit := implicit[name]; isImplicit {
				m.warn(CodeSkillName, "skill name %s is taken by %s; %s gets no skill",
					name, docs.StableID(implicit[name]), docs.StableID(f))
			}
			continue
		}
		implicit[name] = f
		names[name] = "feature " + docs.StableID(f)
		out = append(out, &spec{name: name, source: "feature " + docs.StableID(f), feature: f, level: m.level})
	}
	for _, w := range workflows.Workflows(m.t, m.c) {
		w := w
		plan := workflows.Build(w, m.c)
		name := "run-" + plan.Name
		source := "workflow " + w.Source()
		if err := add(name, source); err != nil {
			return nil, err
		}
		out = append(out, &spec{name: name, source: source, run: &w})
	}
	return out, nil
}

// implicitName is the folder of an implicit skill: its feature's stable id
// with `.` and `_` turned into `-`, the leading segments dropped until it
// fits an Agent Skills name.
func implicitName(id string) string {
	segs := strings.Split(id, ".")
	for len(segs) > 1 && len(clean(strings.Join(segs, "."))) > maxName {
		segs = segs[1:]
	}
	name := clean(strings.Join(segs, "."))
	if len(name) > maxName {
		name = strings.TrimRight(name[:maxName], "-")
	}
	return name
}

func clean(id string) string {
	return strings.NewReplacer(".", "-", "_", "-").Replace(id)
}

// implicitFeatures are the features that get a skill without a skill node:
// each one a project's implements names directly, and each of critical or
// high priority, in tree order. A tree without a spec node has none.
func (m *model) implicitFeatures() []*resolve.Node {
	if !m.hasSpec {
		return nil
	}
	var out []*resolve.Node
	for _, n := range m.universe() {
		if m.kind(n) != "spec.feature" {
			continue
		}
		if Priority(n) >= 2 || m.namedByProject(n) {
			out = append(out, n)
		}
	}
	return out
}

// namedByProject reports whether a project's implements names the node
// itself.
func (m *model) namedByProject(n *resolve.Node) bool {
	for _, p := range m.projects {
		if p.external {
			continue
		}
		for _, t := range p.implements {
			if t == n {
				return true
			}
		}
	}
	return false
}

// scopeOf collects a skill's scope and its gates.
func (m *model) scopeOf(s *spec) error {
	switch {
	case s.skill != nil:
		sc := m.collect(s.skill.Tree, s.skill.Node, project.HardTargets(m.c, s.skill.Node))
		sc.settle = true
		for _, ch := range s.skill.Node.Children {
			if project.KindPath(m.c, ch) == "agents.verify" {
				sc.Gates = append(sc.Gates, gate{tasks: project.ArgRefs(m.c, ch),
					text: oneLine(sc.Renderer.Prose(ch))})
			}
		}
		s.scope = sc
	case s.feature != nil:
		sc := m.collect(m.t, nil, []*resolve.Node{s.feature})
		sc.settle = true
		sc.Gates = m.featureGates(sc, s.feature)
		s.scope = sc
	}
	return nil
}

// featureGates are the check tasks that name a feature or a rule of its
// scope, in tree order, each as a gate.
func (m *model) featureGates(sc Scope, feature *resolve.Node) []gate {
	scoped := map[*resolve.Node]bool{feature: true}
	for _, n := range sc.Nodes {
		if m.kind(n) == "spec.rule" {
			scoped[n] = true
		}
	}
	var out []gate
	project.Own(m.t, func(n *resolve.Node) bool {
		if !project.IsCheckTask(m.c, n) {
			return true
		}
		for _, t := range project.ArgRefs(m.c, n) {
			if scoped[project.Origin(t)] {
				out = append(out, gate{tasks: []*resolve.Node{n}, text: m.proseLine(m.t, n)})
				break
			}
		}
		return true
	})
	return out
}

// render writes one skill's folder, checking its description and its size.
func (m *model) render(s *spec, ex *exports, out string) (Item, error) {
	if s.run != nil {
		plan := workflows.Build(*s.run, m.c)
		return Item{Name: s.name, Tree: s.run.Tree,
			Files: []File{{Path: s.name + "/SKILL.md", Content: workflows.RunSkill(*s.run, plan, m.c)}}}, nil
	}
	r := s.scope.Renderer
	md := meta{name: s.name, pack: ex.pack(m)}
	it := Item{Name: s.name, Tree: s.scope.Tree, Level: s.level}
	if s.skill != nil {
		md.description = Description(r, m.c, s.skill.Node)
		md.purpose = strings.TrimSpace(r.Prose(s.skill.Node))
		it.Skill = s.skill.Node
	} else {
		md.description = implicitDescription(r, s.feature)
		md.purpose = firstBlock(r.Prose(s.feature))
		it.Feature = s.feature
	}
	warning, err := DescriptionProblem(strings.TrimPrefix(strings.TrimPrefix(s.source, "skill "), "feature "), md.description)
	if err != nil {
		return Item{}, err
	}
	if warning != "" {
		m.warn(CodeDescription, "%s", warning)
	}
	for _, w := range ConflictWarnings(s.scope) {
		m.warn(CodeSkillConflict, "skill %s: %s", s.name, w)
	}
	it.Files = render(s.scope, s.level, md)
	for _, f := range it.Files {
		if strings.HasSuffix(f.Path, "/SKILL.md") && docs.Tokens(f.Content) > 5000 {
			m.warn(CodeSkillSize, "%s is %d approximate tokens; keep a skill under 5000",
				join(out, f.Path), docs.Tokens(f.Content))
		}
	}
	return it, nil
}

// implicitDescription is a feature's first sentence, then where it's for.
func implicitDescription(r *docs.Renderer, feature *resolve.Node) string {
	name := r.Name(feature)
	use := "Use when changing " + name + "."
	if first := r.Summary(feature); first != "" {
		return first + " " + use
	}
	return use
}

// firstBlock is the first paragraph or block of a text.
func firstBlock(text string) string {
	text = strings.TrimSpace(text)
	if i := strings.Index(text, "\n\n"); i >= 0 {
		text = text[:i]
	}
	return text
}
