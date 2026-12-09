package workflows

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/aiviarium/sparrow/heron/internal/core/gen"
	"github.com/aiviarium/sparrow/heron/internal/core/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// Target is the generation target's name.
const Target = "workflows"

// Manifest is the file listing what the target wrote in the workflows
// folder.
const Manifest = ".heron-workflows.json"

// OutKey is the generation input's option naming the folder, shared with
// the skills target.
const OutKey = "skills.out"

// Register installs the `workflows` generation target.
func Register(r *registry.Registry) {
	if err := r.SetGenerator(registry.Generator{Path: "workflows.generate", Target: Target, OnRequest: true,
		Generate: func(ctx context.Context, in any) ([]registry.GeneratedFile, error) {
			return Generate(in.(*gen.Input))
		}}); err != nil {
		panic(err)
	}
}

// TreeOut is the tree's `skills.workflows`, or `.agents/workflows`.
func TreeOut(t *resolve.Tree) string {
	n := t.Root.Child("skills")
	if n != nil {
		if out := n.Child("workflows"); out != nil && out.Value != nil {
			if s, ok := resolve.StringValue(out.Value.Syntax()); ok && strings.TrimSpace(s) != "" {
				return strings.TrimSpace(s)
			}
		}
	}
	return ".agents/workflows"
}

// Source names a workflow for a message: its package and node name.
func (w Workflow) Source() string {
	if w.Package != nil {
		return PackageLabel(w.Package) + "." + w.Node.Name
	}
	return w.Node.Name
}

// Generate writes one plan per workflow and the manifest.
func Generate(gi *gen.Input) ([]registry.GeneratedFile, error) {
	wfs := Workflows(gi.Tree, gi.Checker)
	if len(wfs) == 0 {
		fmt.Fprintln(stream(gi.Stdout, os.Stdout), "no workflows in the tree")
		return nil, nil
	}
	out := strings.TrimSpace(gi.Options[OutKey])
	if out == "" {
		out = TreeOut(gi.Tree)
	}
	out = strings.TrimSuffix(filepath.ToSlash(filepath.Clean(out)), "/")
	outAbs := filepath.Join(gi.Dir, filepath.FromSlash(out))
	old, _ := os.ReadFile(filepath.Join(outAbs, Manifest))
	listed := func(name string) bool {
		for _, line := range strings.Split(string(old), "\n") {
			if strings.TrimSpace(line) == name {
				return true
			}
		}
		return false
	}
	plans, err := Plans(gi.Tree, gi.Checker)
	if err != nil {
		return nil, err
	}
	var files []registry.GeneratedFile
	for _, p := range plans {
		if _, err := os.Stat(filepath.Join(outAbs, p.Path)); err == nil && !listed(p.Path) {
			display := filepath.ToSlash(filepath.Join(out, p.Path))
			if out == "." || out == "" {
				display = p.Path
			}
			return nil, fmt.Errorf("%s exists and wasn't generated; rename the workflow or move the file", display)
		}
		files = append(files, registry.GeneratedFile{Path: filepath.ToSlash(filepath.Join(out, p.Path)), Content: p.Content})
	}
	manifest, err := docs.RemoveStale(outAbs, out, Manifest, files)
	if err != nil {
		return nil, err
	}
	manifestPath := filepath.ToSlash(filepath.Join(out, Manifest))
	if out == "." || out == "" {
		manifestPath = Manifest
	}
	files = append(files, registry.GeneratedFile{Path: manifestPath, Content: manifest})
	return files, nil
}

// stream is w, or def when the command left it unset.
func stream(w io.Writer, def *os.File) io.Writer {
	if w != nil {
		return w
	}
	return def
}
