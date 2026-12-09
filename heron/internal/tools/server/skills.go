package server

import (
	"context"
	"errors"

	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
	"github.com/aiviarium/sparrow/heron/internal/tools/server/api"
)

// SkillsExport answers skills_export: every generated skill file, or the
// ones the level and skill choose, with paths relative to the skills
// folder.
func (s *service) SkillsExport(ctx context.Context, level, skill string) (*api.GeneratedFiles, error) {
	out := &api.GeneratedFiles{Files: []api.GeneratedFile{}}
	err := s.ws.Analyze(func(a *Analysis) error {
		t, c := a.Res.Tree, a.Res.Checker
		items, _, err := agents.Skills(agents.Input{Tree: t, Checker: c, Level: level, Only: skill})
		var none *agents.NoSkillError
		if errors.As(err, &none) {
			return errNoSuchFile(skill)
		}
		if err != nil {
			return err
		}
		for _, it := range items {
			for _, f := range it.Files {
				out.Files = append(out.Files, api.GeneratedFile{Path: f.Path, Text: string(f.Content)})
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
