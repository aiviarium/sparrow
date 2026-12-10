package std_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	langcheck "github.com/aiviarium/sparrow/go/lang/check"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	"github.com/aiviarium/sparrow/go/status"
)

// Sparrow's spec agrees with its implementation: its hub-admin interface
// hashes to the hash of the published vectors, and its StatusCode enum is
// the table go/status carries. The spec is written with Heron's packages,
// so the check runs here.
func TestSparrowSpecPort(t *testing.T) {
	root := filepath.Join("..", "..")
	id, _ := resolve.Canonical(filepath.Join(root, "spec", "sparrow", "index.heron"))
	res := langcheck.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("the Sparrow spec doesn't check: %v", res.Diags)
	}

	b, err := os.ReadFile(filepath.Join(root, "test-vectors", "admin.json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Vectors []struct{ Name, Hash string }
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	want := ""
	for _, v := range doc.Vectors {
		if v.Name == "admin/interface" {
			want = v.Hash
		}
	}
	admin := rpc.Build(res.Tree, res.Checker).SparrowInterfaceByName("sparrow.hub.admin")
	if want == "" || admin == nil || admin.HashHex() != want {
		t.Errorf("the hub-admin interface: %v, want hash %q", admin, want)
	}

	spec := map[string]uint64{}
	res.Tree.Walk(func(n *resolve.Node) {
		if n.Name != "StatusCode" || len(spec) > 0 {
			return
		}
		for _, c := range n.Children {
			var v uint64
			if c.Value != nil && json.Unmarshal([]byte(c.Value.Syntax().Text()), &v) == nil {
				spec[c.Name] = v
			}
		}
	})
	n := 0
	for c := status.Code(0); c.IsDefined(); c++ {
		n++
		if v, ok := spec[c.Name()]; !ok || v != uint64(c) {
			t.Errorf("%s: the spec has %d (%v), go/status %d", c.Name(), v, ok, c)
		}
	}
	if len(spec) != n {
		t.Fatalf("codes: the spec has %d, go/status %d", len(spec), n)
	}
}
