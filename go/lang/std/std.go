// Package std embeds the standard packages of the language core, which are
// Sparrow source. They're read and checked like any other package; the
// embedded copy is the fallback a newer copy from the registry replaces.
package std

import "embed"

// FS holds every standard package as <name>/package.spar and the files it
// includes, such as doc/package.spar for std/doc. The binary contains one
// major version of each.
//
//go:embed */*.spar
var FS embed.FS
