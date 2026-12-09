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
	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
	"github.com/aiviarium/sparrow/heron/internal/tools/server"
	"github.com/aiviarium/sparrow/heron/internal/tools/server/api"
)

func skillsServer(t *testing.T) (*httptest.Server, string) {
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
	docs.Register(r)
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

// skills_export answers the same files the target writes, and level and
// skill choose among them.
func TestSkillsExport(t *testing.T) {
	ts, dir := skillsServer(t)
	code, raw := get(t, ts.URL+"/api/v1/skills")
	var got api.GeneratedFiles
	if code != 200 || json.Unmarshal([]byte(raw), &got) != nil || len(got.Files) == 0 {
		t.Fatalf("skills_export: %d %.300q", code, raw)
	}
	id, _ := resolve.Canonical(filepath.Join(dir, "index.heron"))
	res := check.NewSession().Check(id)
	want := map[string]string{}
	items, _, err := agents.Skills(agents.Input{Tree: res.Tree, Checker: res.Checker})
	if err != nil {
		t.Fatal(err)
	}
	for _, it := range items {
		for _, f := range it.Files {
			want[f.Path] = string(f.Content)
		}
	}
	if len(got.Files) != len(want) {
		t.Errorf("got %d files, want %d", len(got.Files), len(want))
	}
	for _, f := range got.Files {
		if want[f.Path] != f.Text {
			t.Errorf("%s differs from the target's file", f.Path)
		}
	}
	code, raw = get(t, ts.URL+"/api/v1/skills?skill=change-interface")
	var one api.GeneratedFiles
	if code != 200 || json.Unmarshal([]byte(raw), &one) != nil || len(one.Files) == 0 {
		t.Fatalf("one skill: %d %.300q", code, raw)
	}
	for _, f := range one.Files {
		if !strings.HasPrefix(f.Path, "change-interface/") {
			t.Errorf("one skill returned %s", f.Path)
		}
	}
	if code, raw := get(t, ts.URL+"/api/v1/skills?skill=nope"); code != 404 || !strings.Contains(raw, "server.NO_SUCH_FILE") {
		t.Errorf("an unknown skill: %d %.200q", code, raw)
	}
	if code, raw := get(t, ts.URL+"/api/v1/skills?level=nope"); code != 500 {
		t.Errorf("an unknown level: %d %.200q", code, raw)
	}
}
