package rpc_test

import (
	"path/filepath"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/check"
	"github.com/aiviarium/sparrow/go/lang/fixtures"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	"github.com/aiviarium/sparrow/go/status"
)

// Sparrow's spec, spec/sparrow beside spec/heron: its hub-admin interface
// hashes to the hash of Sparrow's vectors in this repository, and its
// StatusCode enum is the table go/status and std/sparrow carry.
func TestSparrowSpecPort(t *testing.T) {
	dir, err := fixtures.SpecDir(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	entry := filepath.Join(dir, "..", "sparrow", "index.heron")
	id, _ := resolve.Canonical(entry)
	res := check.NewSession().Check(id)
	if res.Diags.HasErrors() {
		t.Fatalf("the Sparrow spec doesn't check:\n%s", diags(res))
	}
	m := rpc.Build(res.Tree, res.Checker)

	wantIface, _ := adminHashes(t)
	admin := m.SparrowInterfaceByName("sparrow.hub.admin")
	if admin == nil || admin.HashHex() != wantIface {
		t.Errorf("the hub-admin interface: %v, want hash %s", admin, wantIface)
	}

	spec := codeEnum(res.Tree, "", "StatusCode")
	_, sres := build(t, map[string]string{"index.heron": shead})
	std := codeEnum(sres.Tree, "std/sparrow", "Code")
	n := 0
	for c := status.Code(0); c.IsDefined(); c++ {
		n++
		if v, ok := spec[c.Name()]; !ok || v != uint64(c) {
			t.Errorf("%s: the spec has %d (%v), go/status %d", c.Name(), v, ok, c)
		}
		if std[c.Name()] != spec[c.Name()] {
			t.Errorf("%s: std/sparrow has %d, the spec %d", c.Name(), std[c.Name()], spec[c.Name()])
		}
	}
	if len(spec) != n || len(std) != n {
		t.Fatalf("codes: the spec has %d, std/sparrow %d, go/status %d", len(spec), len(std), n)
	}
}
