package cli

import (
	"encoding/json"
	"flag"
	"fmt"

	"github.com/aiviarium/sparrow/go/lang/check"
	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/diag"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/lint"
)

func lintCommand(r *registry.Registry) registry.Command {
	return registry.Command{
		Name:    "lint",
		Summary: "Runs the core lints and those packages add",
		Usage:   "[--json] [--fix] [entry points…]",
		Run:     func(env *registry.Env, args []string) int { return runLint(env, args, r) },
	}
}

func runLint(env *registry.Env, args []string, r *registry.Registry) int {
	fs := flag.NewFlagSet("lint", flag.ContinueOnError)
	fs.SetOutput(env.Stderr)
	asJSON := fs.Bool("json", false, "print the findings as JSON")
	fix := fs.Bool("fix", false, "apply each finding's first fix that isn't a suggestion and print the rest")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	ids, err := langcli.Entries(env, fs.Args())
	if err != nil {
		fmt.Fprintln(env.Stderr, "heron lint:", err)
		return 2
	}
	s := check.NewSession()
	var all diag.List
	for _, id := range ids {
		res := s.Check(id)
		all = append(all, res.Diags...)
		all = append(all, lint.Run(r, res)...)
	}
	all = all.Sort()
	if *fix {
		rest, n, err := applyFixes(all)
		if err != nil {
			fmt.Fprintln(env.Stderr, "heron lint:", err)
			return 1
		}
		fmt.Fprintf(env.Stderr, "heron lint: applied %d fixes\n", n)
		all = rest
	}
	if *asJSON {
		out := []langcli.JSONDiag{}
		for _, d := range all {
			out = append(out, langcli.EncodeDiag(env, s, d))
		}
		enc := json.NewEncoder(env.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(out)
	} else {
		langcli.PrintDiags(env.Stdout, env, s, all)
	}
	if len(all) > 0 {
		return 1
	}
	return 0
}
