package cli

import (
	"context"
	"flag"
	"fmt"

	"github.com/aiviarium/sparrow/go/lang/packages"
	"github.com/aiviarium/sparrow/go/lang/registry"
)

// RegisterInstall installs the `install` command, which a program adds
// beside Register's when it has no setup of its own to install through: heron
// installs with `heron run setup`, by the same packages.Install.
func RegisterInstall(r *registry.Registry) {
	r.MustAddCommand(registry.Command{
		Name:    "install",
		Summary: "Installs the packages the tree imports from git as heron.lock pins them, and pins the ones it doesn't",
		Usage:   "[--update]",
		Run:     func(env *registry.Env, args []string) int { return runInstall(env, args, r) },
	})
}

func runInstall(env *registry.Env, args []string, r *registry.Registry) int {
	prog := r.Program() + " install:"
	fl := flag.NewFlagSet("install", flag.ContinueOnError)
	fl.SetOutput(env.Stderr)
	update := fl.Bool("update", false, "resolve every import again to the newest version its major allows, and write the new pins")
	if err := fl.Parse(args); err != nil {
		return 2
	}
	if fl.NArg() > 0 {
		fmt.Fprintln(env.Stderr, prog, "takes no arguments, only --update")
		return 2
	}
	ids, err := Entries(env, nil)
	if err != nil {
		fmt.Fprintln(env.Stderr, prog, err)
		return 2
	}
	installed, pinned, err := packages.Install(context.Background(), env.Dir, ids[0], *update, packages.ExecGit)
	for _, name := range installed {
		fmt.Fprintf(env.Stderr, "%s installed %s from heron.lock\n", prog, name)
	}
	for _, name := range pinned {
		fmt.Fprintf(env.Stderr, "%s pinned and installed %s\n", prog, name)
	}
	if err != nil {
		fmt.Fprintln(env.Stderr, prog, err)
		return 1
	}
	return 0
}
