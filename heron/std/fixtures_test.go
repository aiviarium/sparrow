package std_test

import (
	"os"
	"path/filepath"
	"testing"

	langcheck "github.com/aiviarium/sparrow/go/lang/check"
	"github.com/aiviarium/sparrow/go/lang/diag"
)

// Every Sparrow code block of the spec's examples, Heron's and Sparrow's,
// checks clean against all the standard packages, except blocks that show
// an error and the pending ones, which must still fail so the list can't go
// stale. The core's own test leaves out those that need Heron's packages.
func TestFixturesCheckClean(t *testing.T) {
	clean := 0
	runs := langcheck.CheckFixtures(t, filepath.Join("..", "..", "go"), false)
	for _, r := range runs {
		switch {
		case len(r.Errs) == 0 && r.Pending != "":
			t.Errorf("%s checks clean now: remove it from fixtures/pending.txt", r.Block.Key())
		case len(r.Errs) == 0:
			clean++
		case r.Pending == "":
			for _, d := range r.Errs {
				t.Errorf("%s: %s", r.Block.Key(), diag.Format(d, r.Session.Pos))
			}
		default:
			if os.Getenv("HERON_PENDING") != "" {
				for _, d := range r.Errs {
					t.Logf("pending %s: %s", r.Block.Key(), diag.Format(d, r.Session.Pos))
				}
			}
		}
	}
	t.Logf("%d of %d Sparrow examples check clean", clean, len(runs))
}
