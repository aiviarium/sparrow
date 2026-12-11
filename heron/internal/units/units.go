// Package units lists the units the heron binary installs, so that the
// binary and the tests that compare it with a leaner program read one list.
package units

import (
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

// All holds each installed unit's registrations, in unit order.
var All = []func(*registry.Registry){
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
