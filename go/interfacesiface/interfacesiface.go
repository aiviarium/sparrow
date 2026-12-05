// Package interfacesiface defines sparrow.interfaces v1, the interface by
// which a hub serves the interface documents it holds by their hash (specs:
// sparrow/spec/hub_facets/interfaces.heron), as schema values: the interface
// document and the facet a hub publishes for it.
//
// The definitions match the vectors in test-vectors/hubfacets.json: every
// constructor returns a fresh copy that callers may modify.
package interfacesiface

import (
	"sync"

	"github.com/aiviarium/sparrow/go/schema"
)

// FacetName is the interface's and the facet's name; Version their version.
const (
	FacetName = "sparrow.interfaces"
	Version   = "1.0.0"
)

// ServiceInterfaces is the interface's only service.
const ServiceInterfaces uint64 = 0

// MethodGet is the interface's only method: an interface hash in, the
// canonical encoding of the document out, or not_found.
const MethodGet uint64 = 0

func methods() []schema.Method {
	bytes := schema.Named(schema.TypeBytes)
	return []schema.Method{{
		ID: MethodGet, Name: "get", Input: bytes, Output: bytes, Errors: []uint64{},
		Flags: schema.MethodIdempotent, Annotations: schema.Annotations{},
	}}
}

// Interface returns the interface document sparrow.interfaces 1.0.0. It
// carries no annotations, no types and no sigils.
func Interface() *schema.Interface {
	return &schema.Interface{
		Name:    FacetName,
		Version: Version,
		Types:   []schema.TypeDef{},
		Services: []schema.Service{{
			ID: ServiceInterfaces, Name: "Interfaces", Methods: methods(), Annotations: schema.Annotations{},
		}},
		Sigils: []schema.Sigil{},
	}
}

var ifaceHash = sync.OnceValue(func() []byte {
	h, err := Interface().Hash()
	if err != nil {
		panic(err)
	}
	return h
})

// InterfaceHash returns the interface hash, the value of `implements` in
// the facet.
func InterfaceHash() []byte { return append([]byte{}, ifaceHash()...) }

// Facet returns the facet a hub publishes under the given facet ID: name
// sparrow.interfaces, version 1.0.0, implementing Interface.
func Facet(id uint64) *schema.Facet {
	return &schema.Facet{
		ID:      id,
		Name:    FacetName,
		Version: Version,
		Types:   []schema.TypeDef{},
		Services: []schema.Service{{
			ID: ServiceInterfaces, Name: "Interfaces", Methods: methods(), Annotations: schema.Annotations{},
		}},
		Sigils:      []schema.Sigil{},
		Implements:  InterfaceHash(),
		Retired:     []schema.Retired{},
		Annotations: schema.Annotations{},
	}
}
