package main

import (
	"os"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/gen"
	"github.com/aiviarium/sparrow/go/lang/registry"
)

// The language's commands, check, fmt, generate and install, are the
// language core's (go/lang), the same code `heron` runs. These adapters give
// each its program's name for the messages it writes and its exit status.

// langCommand returns the main of the language command with a name.
func langCommand(name string) func(args []string) {
	return func(args []string) {
		r := registry.New()
		r.SetProgram("sparrow")
		langcli.Register(r)
		langcli.RegisterInstall(r)
		gen.Register(r)
		os.Exit(r.Command(name).Run(langcli.OSEnv(), args))
	}
}
