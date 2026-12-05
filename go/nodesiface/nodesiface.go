// Package nodesiface defines sparrow.nodes v1, the interface by which a hub
// tells a session which facets of its schema are offline (specs:
// sparrow/spec/hub_facets/nodes.heron), as schema values: the interface
// document and the facet a hub publishes for it, and the encoding of its
// one value.
//
// The definitions match the vectors in test-vectors/hubfacets.json: every
// constructor returns a fresh copy that callers may modify.
package nodesiface

import (
	"errors"
	"sync"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// FacetName is the interface's and the facet's name; Version their version.
const (
	FacetName = "sparrow.nodes"
	Version   = "1.0.0"
)

// TypeNodeStatus is the interface's only type, a struct with the one field
// 0: offline, a list of facet IDs.
const TypeNodeStatus uint64 = 64

// ServiceNodes is the interface's only service.
const ServiceNodes uint64 = 0

// MethodWatch is the interface's only method: a unit in, a stream of
// NodeStatus out.
const MethodWatch uint64 = 0

func types() []schema.TypeDef {
	return []schema.TypeDef{{
		Kind: schema.KindStruct, ID: TypeNodeStatus, Name: "NodeStatus", Annotations: schema.Annotations{},
		Fields: []schema.Field{{Tag: 0, Name: "offline", Type: schema.List(schema.Named(schema.TypeUint)), Annotations: schema.Annotations{}}},
	}}
}

func services() []schema.Service {
	return []schema.Service{{
		ID: ServiceNodes, Name: "Nodes", Annotations: schema.Annotations{},
		Methods: []schema.Method{{
			ID: MethodWatch, Name: "watch", Input: schema.Named(schema.TypeUnit),
			Output: schema.Stream(schema.Named(TypeNodeStatus)), Errors: []uint64{},
			Flags: schema.MethodOutputEnd, Annotations: schema.Annotations{},
		}},
	}}
}

// Interface returns the interface document sparrow.nodes 1.0.0. It carries
// no annotations and no sigils.
func Interface() *schema.Interface {
	return &schema.Interface{
		Name:     FacetName,
		Version:  Version,
		Types:    types(),
		Services: services(),
		Sigils:   []schema.Sigil{},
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
// sparrow.nodes, version 1.0.0, implementing Interface.
func Facet(id uint64) *schema.Facet {
	return &schema.Facet{
		ID:          id,
		Name:        FacetName,
		Version:     Version,
		Types:       types(),
		Services:    services(),
		Sigils:      []schema.Sigil{},
		Implements:  InterfaceHash(),
		Retired:     []schema.Retired{},
		Annotations: schema.Annotations{},
	}
}

// EncodeNodeStatus encodes a NodeStatus: a positional struct holding the
// list of offline facet IDs, as given.
func EncodeNodeStatus(offline []uint64) cbor.Raw {
	b := cbor.AppendArrayHead(nil, 1)
	b = cbor.AppendArrayHead(b, len(offline))
	for _, id := range offline {
		b = cbor.AppendUint(b, id)
	}
	return b
}

// DecodeNodeStatus decodes the offline facet IDs of a NodeStatus.
func DecodeNodeStatus(raw cbor.Raw) ([]uint64, error) {
	d := cbor.NewDecoder(raw)
	n, err := d.ArrayHead()
	if err != nil {
		return nil, err
	}
	if n < 1 {
		return nil, errors.New("nodesiface: a NodeStatus has the field offline")
	}
	cnt, err := d.ArrayHead()
	if err != nil {
		return nil, err
	}
	out := make([]uint64, 0, cnt)
	for i := 0; i < cnt; i++ {
		id, err := d.Uint()
		if err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, nil
}
