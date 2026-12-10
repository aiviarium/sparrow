// Package cli dispatches the subcommands of the sparrow and heron binaries and registers
// the commands of the language core: fmt, check and install.
package cli

import (
	"fmt"
	"os"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/registry"
)

// Register installs the commands of the language core.
func Register(r *registry.Registry) {
	r.MustAddCommand(fmtCommand(r))
	r.MustAddCommand(checkCommand(r))
}

// Main runs the subcommand named by args[0] and returns the exit code.
func Main(r *registry.Registry, args []string, env *registry.Env) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "-h" || args[0] == "--help" {
		if len(args) > 1 {
			if c := r.Command(args[1]); c != nil {
				fmt.Fprintf(env.Stdout, "usage: %s\n\n%s\n", strings.TrimSpace(r.Program()+" "+c.Name+" "+c.Usage), c.Summary)
				return 0
			}
		}
		usage(r, env)
		if len(args) == 0 {
			return 2
		}
		return 0
	}
	if args[0] == "--version" {
		args[0] = "version"
	}
	c := r.Command(args[0])
	if c == nil {
		fmt.Fprintf(env.Stderr, "%s: unknown command %q\n", r.Program(), args[0])
		usage(r, env)
		return 2
	}
	return c.Run(env, args[1:])
}

func usage(r *registry.Registry, env *registry.Env) {
	fmt.Fprintf(env.Stderr, "usage: %s <command> [arguments]\n", r.Program())
	fmt.Fprintln(env.Stderr)
	for _, c := range r.Commands() {
		fmt.Fprintf(env.Stderr, "  %-10s %s\n", c.Name, c.Summary)
	}
}

// OSEnv is the environment of the running process.
func OSEnv() *registry.Env {
	dir, err := os.Getwd()
	if err != nil {
		dir = "."
	}
	return &registry.Env{Dir: dir, Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}
}
