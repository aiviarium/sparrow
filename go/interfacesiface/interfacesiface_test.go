package interfacesiface

import (
	"bytes"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
)

func TestFacetConformsToInterface(t *testing.T) {
	i := Interface()
	if err := i.Validate(); err != nil {
		t.Fatal(err)
	}
	f := Facet(20)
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
