// Package gen is the generation framework: adapters read the resolved tree
// and return files, none with a config format of its own, and `heron
// generate <target>` runs the adapters registered for a target, through
// registry.Generator. The framework also writes the managed ignore block.
package gen

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/check"
	"github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/types"
)

// Input is what an adapter reads: the checked tree and the project
// directory files are written under.
type Input struct {
	Tree    *resolve.Tree
	Checker *types.Checker
	Dir     string
	// Options are the command's options for its targets, by name, as
	// "pack" for the agents target's context pack.
	Options map[string]string
	// Stdout and Stderr are the command's streams; nil uses the process's.
	Stdout io.Writer
	Stderr io.Writer
}

// Result is what a run wrote.
type Result struct {
	Written   []string // paths changed, relative to the directory
	Unchanged []string
}

// UnknownTarget is the error of a target no adapter is registered for.
type UnknownTarget struct {
	Target  string
	Targets []string // the targets that run when none is named
	All     []string // every target, those that run on request alone too
}

func (e *UnknownTarget) Error() string {
	return fmt.Sprintf("no adapter is registered for target %q; targets: %s", e.Target, strings.Join(e.Targets, ", "))
}

// Run runs the adapters of the targets, every target for none, writes their
// files under in.Dir, and updates the managed ignore block.
func Run(ctx context.Context, r *registry.Registry, in *Input, targets []string) (*Result, error) {
	all := len(targets) == 0
	if all {
		targets = r.Targets()
	}
	res := &Result{}
	ignored := []string{"/.heron/"}
	for _, t := range targets {
		gens := r.Generators(t)
		if len(gens) == 0 {
			return res, &UnknownTarget{Target: t, Targets: r.Targets(), All: allTargets(r)}
		}
		for _, g := range gens {
			files, err := g.Generate(ctx, in)
			if err != nil {
				return res, fmt.Errorf("%s (%s): %w", g.Path, t, err)
			}
			for _, f := range files {
				rel, err := inside(f.Path)
				if err != nil {
					return res, fmt.Errorf("%s: %w", g.Path, err)
				}
				changed, err := writeIfChanged(filepath.Join(in.Dir, rel), f.Content)
				if err != nil {
					return res, err
				}
				if changed {
					res.Written = append(res.Written, rel)
				} else {
					res.Unchanged = append(res.Unchanged, rel)
				}
				if f.Ignored && !strings.HasPrefix(rel, ".heron/") {
					ignored = append(ignored, "/"+rel)
				}
			}
		}
	}
	if all {
		changed, err := IgnoreSection{Owner: OwnerGenerate}.WriteIgnore(in.Dir, ignored)
		if err != nil {
			return res, err
		}
		if changed {
			res.Written = append(res.Written, ".gitignore")
		}
	}
	return res, nil
}

// allTargets lists every target with an adapter, sorted, those that run on
// request alone too.
func allTargets(r *registry.Registry) []string {
	seen := map[string]bool{}
	var out []string
	for _, g := range r.Generators("") {
		if !seen[g.Target] {
			seen[g.Target] = true
			out = append(out, g.Target)
		}
	}
	sort.Strings(out)
	return out
}

// inside checks that a generated path stays in the project directory.
func inside(p string) (string, error) {
	c := filepath.ToSlash(filepath.Clean(p))
	if filepath.IsAbs(p) || c == ".." || strings.HasPrefix(c, "../") || c == "." {
		return "", fmt.Errorf("generated path %q is outside the project directory", p)
	}
	return c, nil
}

func writeIfChanged(path string, content []byte) (bool, error) {
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, content) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	return true, os.WriteFile(path, content, 0o644)
}

// Register installs `generate` and the adapters of the language core: ts
// by default, and proto, sparrow, cddl, openapi and openrpc on request.
func Register(r *registry.Registry) {
	registerAPI(r)
	r.MustAddCommand(registry.Command{
		Name:    "generate",
		Summary: "Runs the generation targets, plus setup files and the managed ignore block",
		Usage:   "[--entry file] [--profile name] [targets…]",
		Run:     func(env *registry.Env, args []string) int { return command(env, args, r) },
	})
	if err := r.SetGenerator(registry.Generator{Path: "gen.ts", Target: "ts", Generate: func(ctx context.Context, in any) ([]registry.GeneratedFile, error) {
		return TS(in.(*Input))
	}}); err != nil {
		panic(err)
	}
}

func command(env *registry.Env, args []string, r *registry.Registry) int {
	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	entry := fs.String("entry", ".", "the entry point: a file, or a directory's index.heron")
	profile := fs.String("profile", "", "the profile to read the tree in, default when empty")
	fs.String("pack", "", "the stable ids of the nodes whose context packs to write; heron agents writes them")
	fs.String("level", "", "the guidance level of the projection; heron agents writes it")
	fs.String("skill", "", "the name of one skill; heron agents writes it")
	fs.String("out", "", "the folder the generated skills or workflow plans go in; heron agents writes them")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	targets := fs.Args()
	rejected := false
	for _, t := range targets {
		switch t {
		case "agents", "skills", "workflows":
			rejected = true
		}
	}
	fs.Visit(func(f *flag.Flag) {
		switch f.Name {
		case "pack", "level", "skill", "out":
			rejected = true
		}
	})
	if rejected {
		fmt.Fprintln(env.Stderr, r.Program()+" generate: agent files are written by heron agents")
		return 2
	}
	opts := map[string]string{}
	e := *entry
	if !filepath.IsAbs(e) {
		e = filepath.Join(env.Dir, e)
	}
	if st, err := os.Stat(e); err == nil && st.IsDir() {
		e = filepath.Join(e, "index.heron")
	}
	id, err := resolve.Canonical(e)
	if err != nil {
		fmt.Fprintln(env.Stderr, r.Program()+" generate:", err)
		return 2
	}
	s := check.NewSession()
	s.Resolver.Profile = *profile
	res := s.Check(id)
	if res.Diags.HasErrors() {
		var errs diag.List
		for _, d := range res.Diags {
			if d.Severity == diag.Error {
				errs = append(errs, d)
			}
		}
		cli.PrintDiags(env.Stdout, env, s, errs)
		fmt.Fprintln(env.Stderr, r.Program()+" generate: the tree doesn't check")
		return 1
	}
	ctx := context.Background()
	result, err := Run(ctx, r, &Input{Tree: res.Tree, Checker: res.Checker, Dir: env.Dir, Options: opts, Stdout: env.Stdout, Stderr: env.Stderr}, targets)
	if result != nil {
		for _, w := range result.Written {
			fmt.Fprintln(env.Stdout, "wrote", w)
		}
	}
	var unknown *UnknownTarget
	switch {
	case errors.As(err, &unknown) && r.Program() == "sparrow":
		// sparrow takes a target it doesn't have for a usage error
		// (language.commands.unknown_target), heron for a failure
		// (tools.cli.generate.unknown_target).
		fmt.Fprintf(env.Stderr, "sparrow generate: no target %q; targets: %s\n", unknown.Target, strings.Join(unknown.All, ", "))
		return 2
	case err != nil:
		fmt.Fprintln(env.Stderr, r.Program()+" generate:", err)
		return 1
	}
	return 0
}
