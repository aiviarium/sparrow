// Command heron is the single binary of the Heron toolchain. It only wires
// the registrations of the language core and of Heron's tools together;
// every command lives in a package of its own.
package main

import (
	"os"

	langcli "github.com/aiviarium/sparrow/go/lang/cli"
	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/units"
)

func main() {
	r := registry.New()
	for _, register := range units.All {
		register(r)
	}
	os.Exit(langcli.Main(r, os.Args[1:], langcli.OSEnv()))
}
