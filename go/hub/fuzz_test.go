package hub

import (
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/internal/fuzzseed"
	"github.com/aiviarium/sparrow/go/schema"
)

// FuzzDecider decides with arbitrary grants: a method is never allowed
// where its facet is not visible.
func FuzzDecider(f *testing.F) {
	for _, b := range fuzzseed.Hex("admin.json", "hub.json") {
		f.Add(b, b)
	}
	f.Add([]byte("user:alice"), []byte("acme.*"))
	f.Add([]byte("*"), []byte("hub-b/notes"))
	f.Fuzz(func(t *testing.T, p, target []byte) {
		for _, lv := range []admin.Level{admin.LevelView, admin.LevelUse, admin.LevelManage} {
			d := &decider{idx: newGrantIndex([]admin.Grant{{Principal: string(p), Target: string(target), Level: lv}})}
			a := Actor{Principal: "user:alice", Groups: []string{"group:eng"}}
			for _, name := range []string{"echo", "acme.x", "hub-b/notes"} {
				ref := FacetRef{Name: name}
				if d.Allowed(a, ref, &schema.Method{}) && !d.Visible(a, ref) {
					t.Fatal("allowed but not visible")
				}
			}
		}
	})
}
