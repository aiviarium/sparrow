package agents

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/gen/adapter"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/lint"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
)

// Target is the `heron generate skills` generation target's name.
const Target = "skills"

// Manifest is the file listing what the skills target wrote in the skills
// folder.
const Manifest = ".heron-skills.json"

// The generation input's options.
const (
	LevelKey = "skills.level"
	SkillKey = "skills.skill"
	OutKey   = "skills.out"
)

// Register installs the `skills` generation target and the skill lints.
func Register(r *registry.Registry) {
	if err := r.SetGenerator(registry.Generator{Path: "skills.generate", Target: Target, OnRequest: true,
		Generate: func(ctx context.Context, in any) ([]registry.GeneratedFile, error) {
			return generate(in.(*adapter.Input))
		}}); err != nil {
		panic(err)
	}
	RegisterLints(r)
}

// RegisterLints installs the skill lints alone, for a program that checks
// trees and generates nothing.
func RegisterLints(r *registry.Registry) {
	r.MustAddLint(registry.Lint{Name: "skill-restates-check",
		Summary: "a rule in a skill's own body that a check task already holds",
		Run:     func(in any) { restatesCheck(in.(*lint.Input)) }})
	r.MustAddLint(registry.Lint{Name: "skill-conflict",
		Summary: "two rules of a skill's scope that generation drops one of",
		Run:     func(in any) { skillConflict(in.(*lint.Input)) }})
}

func generate(gi *adapter.Input) ([]registry.GeneratedFile, error) {
	out := strings.TrimSpace(gi.Options[OutKey])
	old, _ := os.ReadFile(filepath.Join(gi.Dir, filepath.FromSlash(skillsDir(gi, out)), Manifest))
	listed := func(name string) bool {
		for _, line := range strings.Split(string(old), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), name+"/") {
				return true
			}
		}
		return false
	}
	items, warnings, err := Skills(Input{Tree: gi.Tree, Checker: gi.Checker, Level: gi.Options[LevelKey],
		Only: gi.Options[SkillKey], SkillsOut: out,
		Taken: func(p string) bool {
			_, err := os.Stat(filepath.Join(gi.Dir, filepath.FromSlash(p)))
			return err == nil && !listed(filepath.Base(p))
		}})
	if err != nil {
		return nil, err
	}
	for _, w := range warnings {
		fmt.Fprintln(stream(gi.Stderr, os.Stderr), "heron generate skills: "+w.Message)
	}
	if len(items) == 0 {
		fmt.Fprintln(stream(gi.Stdout, os.Stdout), "no skills in the tree")
		return nil, nil
	}
	dir := skillsDir(gi, out)
	outAbs := filepath.Join(gi.Dir, filepath.FromSlash(dir))
	var files []registry.GeneratedFile
	for _, it := range items {
		for _, f := range it.Files {
			files = append(files, registry.GeneratedFile{Path: filepath.ToSlash(filepath.Join(dir, f.Path)), Content: f.Content})
		}
	}
	manifest, err := docs.RemoveStale(outAbs, dir, Manifest, files)
	if err != nil {
		return nil, err
	}
	prune(outAbs)
	files = append(files, registry.GeneratedFile{Path: filepath.ToSlash(filepath.Join(dir, Manifest)), Content: manifest})
	return files, nil
}

// skillsDir is the folder the skills target writes in: the option, else the
// tree's.
func skillsDir(gi *adapter.Input, out string) string {
	if out == "" {
		out = TreeOut(gi.Tree)
	}
	return strings.TrimSuffix(filepath.ToSlash(filepath.Clean(out)), "/")
}

// stream is w, or def when the command left it unset.
func stream(w io.Writer, def *os.File) io.Writer {
	if w != nil {
		return w
	}
	return def
}

// prune removes the folders generation left empty, below out.
func prune(out string) {
	var dirs []string
	filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err == nil && d.IsDir() && p != out {
			dirs = append(dirs, p)
		}
		return nil
	})
	sort.Slice(dirs, func(i, j int) bool { return len(dirs[i]) > len(dirs[j]) })
	for _, d := range dirs {
		if ents, err := os.ReadDir(d); err == nil && len(ents) == 0 {
			os.Remove(d)
		}
	}
}
