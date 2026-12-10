package check

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/diag"
)

func repoRoot() string { return filepath.Join("..", "..") }

// Every Sparrow code block of Sparrow's language examples checks clean
// against the core's standard packages, except the blocks that need
// Heron's, which Heron's tests check, those that show an error and the
// pending ones, which must still fail so the list can't go stale.
func TestFixturesCheckClean(t *testing.T) {
	clean := 0
	runs := CheckFixtures(t, repoRoot(), true)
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
