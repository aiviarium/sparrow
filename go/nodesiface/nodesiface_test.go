package nodesiface

import (
	"bytes"
	"slices"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
)

func TestFacetConformsToInterface(t *testing.T) {
	i := Interface()
	if err := i.Validate(); err != nil {
		t.Fatal(err)
	}
	f := Facet(21)
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := schema.VerifyImplements(f, i); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(f.Implements, InterfaceHash()) {
		t.Fatal("implements is not the interface hash")
	}
}

func TestNodeStatusRoundTrip(t *testing.T) {
	for _, ids := range [][]uint64{{}, {16}, {16, 17, 300, 1 << 40}} {
		got, err := DecodeNodeStatus(EncodeNodeStatus(ids))
		if err != nil || !slices.Equal(got, ids) {
			t.Fatalf("%v: got %v, %v", ids, got, err)
		}
	}
	if _, err := DecodeNodeStatus([]byte{0x80}); err == nil {
		t.Fatal("an empty struct decoded")
	}
	if _, err := DecodeNodeStatus([]byte{0x81, 0x81, 0x61, 'x'}); err == nil {
		t.Fatal("a text id decoded")
	}
}
