package server

import (
	"context"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/tools/server/api"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

// WorkflowsExport answers workflows_export: every workflow plan, or the one
// the workflow chooses, with paths relative to the workflows folder.
func (s *service) WorkflowsExport(ctx context.Context, workflow string) (*api.GeneratedFiles, error) {
	out := &api.GeneratedFiles{Files: []api.GeneratedFile{}}
	err := s.ws.Analyze(func(a *Analysis) error {
		t, c := a.Res.Tree, a.Res.Checker
		if workflow != "" && workflows.Find(t, c, workflow) == nil {
			return errNoSuchFile(workflow)
		}
		plans, err := workflows.Plans(t, c)
		if err != nil {
			return err
		}
		for _, p := range plans {
			if workflow != "" && strings.TrimSuffix(p.Path, ".json") != workflow {
				continue
			}
			out.Files = append(out.Files, api.GeneratedFile{Path: p.Path, Text: string(p.Content)})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
