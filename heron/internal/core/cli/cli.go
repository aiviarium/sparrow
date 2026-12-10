// Package cli registers the commands of the heron binary: the language
// core's, and those that need Heron's lints, records and runtime.
package cli

import (
	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/registry"
	// The commands that check trees need Heron's check stages, which register
	// when linked.
	_ "github.com/aiviarium/sparrow/heron/internal/core/icon"
	_ "github.com/aiviarium/sparrow/heron/internal/core/lens"
	"github.com/aiviarium/sparrow/heron/internal/core/lint"
	"github.com/aiviarium/sparrow/heron/internal/core/records"
	"github.com/aiviarium/sparrow/heron/internal/core/setup"
	_ "github.com/aiviarium/sparrow/heron/internal/core/specmodel"
)

// Register installs the commands and core lints of the heron binary.
func Register(r *registry.Registry) {
	langcli.Register(r)
	r.MustAddCommand(lintCommand(r))
	r.MustAddCommand(fixCommand(r))
	r.MustAddCommand(runCommand(r))
	r.MustAddCommand(planCommand())
	r.MustAddCommand(versionCommand())
	lint.Register(r)
	records.Register(r)
	setup.Register(r, setup.Options{})
}
