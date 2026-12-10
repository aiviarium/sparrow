// Package std embeds Heron's standard packages, which are Heron source: the
// specification, the docs site, the implementation tree, CI, agents and
// lints. The language core's own are in go/lang/std. They're read and
// checked like any other package; the embedded copy is the fallback a newer
// copy from the registry replaces.
//
// Importing this package adds them to the resolver, with std/spec in the
// prelude. The core's std/types imports std/spec, so the core's standard
// packages are complete only with these registered too.
package std

import (
	"embed"

	"github.com/aiviarium/sparrow/go/lang/resolve"
)

// FS holds every standard package as <name>/package.heron and the files it
// includes. An earlier major version kept installable beside the current
// one is <name>/v<major>/package.heron, as agents/v1/package.heron for
// std/agents@1.
//
//go:embed */*.heron */v1/*.heron site/icons
var FS embed.FS

func init() {
	resolve.AddStd(FS)
	resolve.PreludePackages = []string{resolve.PreludeName + "@1", resolve.SpecName + "@2", "std/types@2", "std/doc@1"}
}
