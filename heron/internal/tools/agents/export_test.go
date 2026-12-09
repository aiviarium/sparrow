package agents

import (
	"github.com/aiviarium/sparrow/heron/internal/core/project"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/types"
)

// ScopeOf is the scope of the skill node named name, as generation
// collects it.
func ScopeOf(t *resolve.Tree, c *types.Checker, name string) (Scope, bool) {
	m, err := newModel(Input{Tree: t, Checker: c})
	if err != nil {
		return Scope{}, false
	}
	for _, s := range All(t, c) {
		if SkillName(s.Node) == name {
			sc := m.collect(s.Tree, s.Node, project.HardTargets(c, s.Node))
			sc.settle = true
			return sc, true
		}
	}
	return Scope{}, false
}
