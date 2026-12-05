package directoryiface

import (
	"bytes"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
)

func TestInterface(t *testing.T) {
	i := Interface()
	if err := i.Validate(); err != nil {
		t.Fatal(err)
	}
	h, _ := i.Hash()
	if !bytes.Equal(h, InterfaceHash()) || len(h) != schema.HashLen {
		t.Fatalf("interface hash %x", h)
	}
	if len(i.Sigils) != 0 || len(i.Services) != 1 || len(i.Services[0].Methods) != 4 {
		t.Fatal("shape")
	}
	for _, m := range i.Services[0].Methods {
		if m.Flags != schema.MethodIdempotent {
			t.Errorf("method %s is not idempotent", m.Name)
		}
	}
	Types()[0].Name = "x"
	if Types()[0].Name != "DirectoryEntry" {
		t.Fatal("Types shares state")
	}
}
