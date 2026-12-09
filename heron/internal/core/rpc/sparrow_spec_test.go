package rpc_test

import (
	"path/filepath"
	"testing"

	"github.com/aiviarium/sparrow/heron/internal/core/check"
	"github.com/aiviarium/sparrow/heron/internal/core/fixtures"
	"github.com/aiviarium/sparrow/heron/internal/core/resolve"
	"github.com/aiviarium/sparrow/heron/internal/core/rpc"
	schema "github.com/aiviarium/sparrow/heron/internal/core/rpc/sparrowschema"
)

// Sparrow's spec, spec/sparrow beside spec/heron: its hub-admin interface
// hashes to the hash of Sparrow's vectors in this repository, and its
// StatusCode enum is the table sparrowschema and std/sparrow carry.
func TestSparrowSpecPort(t *testing.T) {
	dir, err := fixtures.SpecDir(filepath.Join("..", "..", ".."))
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
	if len(spec) != len(schema.StatusCodes) || len(std) != len(spec) {
		t.Fatalf("codes: the spec has %d, std/sparrow %d, sparrowschema %d", len(spec), len(std), len(schema.StatusCodes))
	}
	for _, c := range schema.StatusCodes {
		if v, ok := spec[c.Name]; !ok || v != c.Code {
			t.Errorf("%s: the spec has %d (%v), sparrowschema %d", c.Name, v, ok, c.Code)
		}
		if std[c.Name] != spec[c.Name] {
			t.Errorf("%s: std/sparrow has %d, the spec %d", c.Name, std[c.Name], spec[c.Name])
		}
	}
}
