// Command heron is the single binary of the Heron toolchain. It only wires
// the registrations of the language core and of Heron's tools together;
// every command lives in a package of its own.
package main

import (
	"os"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/gen"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/core/cli"
	"github.com/aiviarium/sparrow/heron/internal/tools/agents"
	"github.com/aiviarium/sparrow/heron/internal/tools/agentsetup"
	"github.com/aiviarium/sparrow/heron/internal/tools/docs"
	"github.com/aiviarium/sparrow/heron/internal/tools/lsp"
	"github.com/aiviarium/sparrow/heron/internal/tools/mcp"
	"github.com/aiviarium/sparrow/heron/internal/tools/prose"
	"github.com/aiviarium/sparrow/heron/internal/tools/query"
	"github.com/aiviarium/sparrow/heron/internal/tools/server"
	"github.com/aiviarium/sparrow/heron/internal/tools/workflows"
)

// units holds each installed unit's registrations, in unit order.
var units = []func(*registry.Registry){
	cli.Register,        // the language core's commands and Heron's
	gen.Register,        // generation targets and `heron generate`
	prose.Register,      // Vale and the spec-aware prose lints
	lsp.Register,        // `heron lsp`
	query.Register,      // `heron query`: search, read, term and impact
	mcp.Register,        // `heron mcp`: the same operations over the Model Context Protocol
	docs.Register,       // the docs renderer and `heron generate docs`
	agents.Register,     // `heron generate skills` and the skill lints
	workflows.Register,  // `heron generate workflows`
	agentsetup.Register, // `heron agents` and its `heron check` staleness hook
	func(r *registry.Registry) { server.Register(r) }, // `heron serve`: the spec browser and the agent export
}

func main() {
	r := registry.New()
	for _, register := range units {
		register(r)
	}
	os.Exit(langcli.Main(r, os.Args[1:], langcli.OSEnv()))
}
