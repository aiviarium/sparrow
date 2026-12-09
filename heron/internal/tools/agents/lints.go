package agents

import (
	"fmt"

	"github.com/aiviarium/sparrow/heron/internal/core/diag"
	"github.com/aiviarium/sparrow/heron/internal/core/lint"
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// restatesCheck warns for a rule in a skill's own body that a check task
// names: the check already holds it.
func restatesCheck(in *lint.Input) {
	checks := project.Checks(in.Tree, in.Checker)
	for _, s := range All(in.Tree, in.Checker) {
		for _, ch := range s.Node.Children {
			if project.KindPath(in.Checker, ch) != "spec.rule" {
				continue
			}
			tasks := checks[ch]
			if len(tasks) == 0 {
				continue
			}
			in.Report(ch, ch.Decl, diag.Warning, fmt.Sprintf(
				"rule %s is checked by %s; the check already holds it, drop the rule from the skill",
				docs.StableID(ch), project.RunPath(in.Tree, in.Checker, tasks[0])))
		}
	}
}

// skillConflict warns for two rules of one skill's scope that generation
// drops one of, with the conflict detection generation uses.
func skillConflict(in *lint.Input) {
	m, err := newModel(Input{Tree: in.Tree, Checker: in.Checker})
	if err != nil {
		return
	}
	report := func(at *resolve.Node, name string, sc Scope) {
		for _, c := range sc.Conflicts() {
			if c.Dropped == nil {
				continue
			}
			in.Report(at, at.Decl, diag.Warning, fmt.Sprintf(
				"rules %s and %s conflict in skill %s; %s is left out of the generated skill",
				docs.StableID(c.A), docs.StableID(c.B), name, docs.StableID(c.Dropped)))
		}
	}
	for _, s := range All(in.Tree, in.Checker) {
		report(s.Node, SkillName(s.Node), m.collect(s.Tree, s.Node, project.HardTargets(in.Checker, s.Node)))
	}
	for _, f := range m.implicitFeatures() {
		report(f, implicitName(docs.StableID(f)), m.collect(in.Tree, nil, []*resolve.Node{f}))
	}
}
