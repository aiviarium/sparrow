//go:build !unit1

package main

import (
	"github.com/aiviarium/sparrow/heron/internal/core/registry"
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

// 2. Development tools.
func init() {
	units = append(units,
		prose.Register,      // Vale and the spec-aware prose lints
		lsp.Register,        // `heron lsp`
		query.Register,      // `heron query`: search, read, term and impact
		mcp.Register,        // `heron mcp`: the same operations over the Model Context Protocol
		docs.Register,       // the docs renderer and `heron generate docs`
		agents.Register,     // `heron generate skills` and the skill lints
		workflows.Register,  // `heron generate workflows`
		agentsetup.Register, // `heron agents` and its `heron check` staleness hook
		func(r *registry.Registry) { server.Register(r) }, // `heron serve`: the spec browser and the agent export
	)
}
