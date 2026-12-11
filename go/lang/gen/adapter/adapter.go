// Package adapter holds what a generation adapter reads, apart from the
// framework that runs adapters: a package that registers an adapter needs only
// this, not the generators the framework ships with and what they read.
package adapter

import (
	"io"

	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/types"
)

// Input is what an adapter reads: the checked tree and the project
// directory files are written under.
type Input struct {
	Tree    *resolve.Tree
	Checker *types.Checker
	Dir     string
	// Options are the command's options for its targets, by name, as
	// "pack" for the agents target's context pack.
	Options map[string]string
	// Stdout and Stderr are the command's streams; nil uses the process's.
	Stdout io.Writer
	Stderr io.Writer
}
