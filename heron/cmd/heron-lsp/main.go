// Command heron-lsp is the heron binary with only `heron lsp`, and the same
// lints and prose providers, small enough to ship inside an editor extension
// as a WebAssembly module (GOOS=wasip1 GOARCH=wasm).
package main

import (
	"os"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/lint"
	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
	"github.com/aiviarium/sparrow/heron/internal/tools/lsp"
	"github.com/aiviarium/sparrow/heron/internal/tools/prose"
)

// languageUnits are the units of internal/units that the language server needs: those
// that register lints and prose providers, and the docs the preview renders,
// in their forms that leave out what only `heron generate` and `heron dev`
// use, which would bring the generators, a bundler and a web server into the
// module. TestChecksAsTheBinaryDoes keeps it in step with the binary's.
var languageUnits = []func(*registry.Registry){lint.Register, prose.Register, docs.RegisterRender, agents.RegisterLints, lsp.Register}

func main() {
	env := langcli.OSEnv()
	env.Stdin = stdin()
	os.Exit(run(os.Args[1:], env))
}

func run(args []string, env *registry.Env) int {
	r := registry.New()
	for _, register := range languageUnits {
		register(r)
	}
	return langcli.Main(r, args, env)
}
