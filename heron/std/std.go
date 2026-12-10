// Package std embeds Heron's standard packages, which are Sparrow source: the
// specification, the docs site, the implementation tree, CI, agents and
// lints. The language core's own are in go/lang/std. They're read and
// checked like any other package; the embedded copy is the fallback a newer
// copy from the registry replaces.
//
// Importing this package adds them to the resolver. They're opt-in, as every
// package outside the core's prelude is: a tree imports the ones it uses.
package std

import (
	"embed"

	"github.com/aiviarium/sparrow/go/lang/resolve"
)

// FS holds every standard package as <name>/package.spar and the files it
// includes. The binary contains one major version of each.
//
//go:embed */*.spar site/icons
var FS embed.FS

func init() { resolve.AddStd(FS) }
