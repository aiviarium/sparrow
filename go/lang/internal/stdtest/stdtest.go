// Package stdtest adds Heron's standard packages to the resolver, from the
// repository's heron/std, for the tests of the language core. The core's
// std/types imports std/spec, which is Heron's for now, so without them no
// tree resolves. Import it for its side effect.
package stdtest

import (
	"os"
	"path/filepath"
	"runtime"

	"github.com/aiviarium/sparrow/go/lang/resolve"
)

func init() {
	_, file, _, _ := runtime.Caller(0)
	resolve.AddStd(os.DirFS(filepath.Join(filepath.Dir(file), "..", "..", "..", "..", "heron", "std")))
	resolve.PreludePackages = []string{resolve.PreludeName + "@1", resolve.SpecName + "@2", "std/types@2", "std/doc@1"}
}
