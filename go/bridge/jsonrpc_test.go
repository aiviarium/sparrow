package bridge

import (
	"testing"

	"github.com/aiviarium/sparrow/go/internal/parcels"
	nd "github.com/aiviarium/sparrow/go/node"
)

// A JSON-RPC name is one method's: where two methods want one, the lower
// MethodId keeps it, and the other falls back to its own name if that is
// free, or goes unserved.
func TestRPCNameClash(t *testing.T) {
	b := nd.NewFacet("acme.items", "1.0.0")
	item := b.Struct("Item", nd.Field("id", nd.String))
	rename := func(name string) nd.MethodOption {
		return nd.Annotate("sparrow.jsonrpc", parcels.Annotation(map[string]any{"name": name}))
	}
	first, second := b.Service("first"), b.Service("second")
	first.Method("get", item, item, nil)
	first.Method("find", item, item, nil)
	first.Method("alias", item, item, nil, rename("late"))
	second.Method("get", item, item, nil)                   // its own name is taken
	second.Method("search", item, item, nil, rename("get")) // get is taken: search it is
	second.Method("other", item, item, nil, rename("find")) // find is taken: other it is
	second.Method("late", item, item, nil)                  // taken by an annotation of a lower id
	r := For(&b.MustBuild().Def).RPC()
	got := map[string]string{}
	for _, m := range r.Methods {
		got[m.Name] = m.Service.Name + "." + m.Def.Name
	}
	want := map[string]string{"get": "first.get", "find": "first.find", "late": "first.alias", "search": "second.search", "other": "second.other"}
	if len(got) != len(want) {
		t.Fatalf("names %v, want %v", got, want)
	}
	for n, w := range want {
		if got[n] != w || r.Lookup(n) == nil {
			t.Errorf("name %s is %s, want %s", n, got[n], w)
		}
	}
}
