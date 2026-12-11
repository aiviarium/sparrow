package filesiface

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
	if i.Name != Name || i.Version != Version {
		t.Fatalf("%s %s", i.Name, i.Version)
	}
	h, _ := i.Hash()
	if !bytes.Equal(h, InterfaceHash()) || len(h) != schema.HashLen {
		t.Fatalf("interface hash %x", h)
	}
	if len(i.Types) != 14 || len(i.Sigils) != 5 || len(i.Services) != 1 || len(i.Services[0].Methods) != 8 {
		t.Fatal("shape")
	}
	for id, name := range map[uint64]string{TypeFileType: "FileType", TypeWatchInput: "WatchInput"} {
		if i.Type(id).Name != name {
			t.Errorf("type %d is %s, want %s", id, i.Type(id).Name, name)
		}
	}
	if m := i.Services[0].Methods[MethodWatch]; m.Name != "watch" || !m.OutputEnds() {
		t.Errorf("method %d is %s", MethodWatch, m.Name)
	}
	f := &schema.Facet{Implements: InterfaceHash()}
	if !Implements(f) || Implements(&schema.Facet{}) {
		t.Fatal("Implements")
	}
	i.Types[0].Name = "x"
	if Interface().Types[0].Name != "FileType" {
		t.Fatal("Interface shares state")
	}
}
