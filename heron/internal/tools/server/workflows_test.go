package server_test

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/core/check"
	"github.com/aiviarium/sparrow/heron/internal/core/cli"
	"github.com/aiviarium/sparrow/heron/internal/core/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/tools/server"
	"github.com/aiviarium/sparrow/heron/internal/tools/server/api"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

func workflowsServer(t *testing.T) (*httptest.Server, string) {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "skills")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src, err := os.ReadFile("../../../examples/skills/index.heron")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "index.heron"), src, 0o644); err != nil {
		t.Fatal(err)
	}
	r := registry.New()
	cli.Register(r)
	s := &server.Shell{}
	w, err := server.OpenWorkspace(dir, r)
	if err != nil {
		t.Fatal(err)
	}
	h, err := s.Handler(w)
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	return ts, dir
}

// workflows_export answers the same plans the target writes, and workflow
// chooses among them.
func TestWorkflowsExport(t *testing.T) {
	ts, dir := workflowsServer(t)
	code, raw := get(t, ts.URL+"/api/v1/workflows")
	var got api.GeneratedFiles
	if code != 200 || json.Unmarshal([]byte(raw), &got) != nil || len(got.Files) == 0 {
		t.Fatalf("workflows_export: %d %.300q", code, raw)
	}
	id, _ := resolve.Canonical(filepath.Join(dir, "index.heron"))
	res := check.NewSession().Check(id)
	want := map[string]string{}
	for _, w := range workflows.Workflows(res.Tree, res.Checker) {
		plan, err := workflows.MarshalPlan(workflows.Build(w, res.Checker))
		if err != nil {
			t.Fatal(err)
		}
		want[workflows.Name(w.Node)+".json"] = string(plan)
	}
	if len(got.Files) != len(want) {
		t.Errorf("got %d files, want %d", len(got.Files), len(want))
	}
	for _, f := range got.Files {
		if want[f.Path] != f.Text {
			t.Errorf("%s differs from the target's file", f.Path)
		}
	}
	code, raw = get(t, ts.URL+"/api/v1/workflows?workflow=review-then-fix")
	var one api.GeneratedFiles
	if code != 200 || json.Unmarshal([]byte(raw), &one) != nil || len(one.Files) != 1 || one.Files[0].Path != "review-then-fix.json" {
		t.Fatalf("one workflow: %d %.300q", code, raw)
	}
	if code, raw := get(t, ts.URL+"/api/v1/workflows?workflow=nope"); code != 404 || !strings.Contains(raw, "server.NO_SUCH_FILE") {
		t.Errorf("an unknown workflow: %d %.200q", code, raw)
	}
}
