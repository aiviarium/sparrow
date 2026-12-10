// Package viewsiface defines sparrow.views v1, the interface by which a facet's
// views reach a renderer (spec: spec/sparrow/views): the interface document,
// generated from the spec's own contract by heron/generate.sh and embedded,
// the facet a hub publishes for it, the model of a view as plain Go types
// that encode to and decode from Sparrow values, the descriptions a facet's
// annotations give its definitions, and the view the hub derives for a facet
// that authors none.
//
// The definitions match the vectors in test-vectors/views.json: every
// constructor returns a fresh copy that callers may modify.
package viewsiface

import (
	_ "embed"
	"sync"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
)

// FacetName is the interface's and the facet's name; Version their version.
const (
	FacetName = "sparrow.views"
	Version   = "1.1.0"
)

// TypeIds of the interface (sparrow.views.serving).
const (
	TypeView      uint64 = 64
	TypeElement   uint64 = 65
	TypeCall      uint64 = 66
	TypeAssign    uint64 = 67
	TypePath      uint64 = 68
	TypeSource    uint64 = 69
	TypeLiteral   uint64 = 70
	TypeShow      uint64 = 71
	TypeDisplay   uint64 = 72
	TypeForm      uint64 = 73
	TypeViewLink  uint64 = 74
	TypeGroup     uint64 = 75
	TypeViewInput uint64 = 76
	TypeOpenView  uint64 = 77
)

// ServiceViews is the interface's only service, and MethodOpen its only
// method: an OpenView in, a stream of View out.
const (
	ServiceViews uint64 = 0
	MethodOpen   uint64 = 0
)

// Annotation is the facet annotation that carries a facet's authored views,
// or names the facet that builds them (sparrow.views.serving.annotation).
const Annotation = "sparrow.views"

//go:embed sparrow.views.sparrow
var document []byte

var decoded = sync.OnceValue(func() *schema.Interface {
	i, err := schema.DecodeInterface(document)
	if err != nil {
		panic(err)
	}
	return i
})

// Interface returns the interface document sparrow.views 1.1.0, written in
// Sparrow in spec/sparrow/views/contract.spar. It carries no annotations.
func Interface() *schema.Interface { return decoded().Clone() }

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
// sparrow.views, version 1.1.0, implementing Interface.
func Facet(id uint64) *schema.Facet {
	i := Interface()
	return &schema.Facet{
		ID:          id,
		Name:        FacetName,
		Version:     Version,
		Types:       i.Types,
		Services:    i.Services,
		Sigils:      i.Sigils,
		Implements:  InterfaceHash(),
		Retired:     []schema.Retired{},
		Annotations: schema.Annotations{},
	}
}

// hash10 is the hash of sparrow.views 1.0.0. A facet that still claims it serves
// its own views too; they are 1.1.0's without key and remove.
const hash10 = "\x01\x08\x17\xa9\x55\x47\x5f\x12\x56\xfd\x3f\x47\x99\x96\x6c\xd2\x13\xe0\xf6\x51\xed\x87\x16\xb6\xf2\x7b\x93\x9a\x27\x2c\x3f\x6b\x5a"

// Implements reports whether f claims the interface, in this version or 1.0.0:
// a facet that serves its own views (sparrow.views.serving).
func Implements(f *schema.Facet) bool {
	h := string(f.Implements)
	return h == string(ifaceHash()) || h == hash10
}

var codec = sync.OnceValue(func() *value.Codec {
	f := Facet(schema.FirstFreeFacetID)
	if err := f.Seal(); err != nil {
		panic(err)
	}
	c, err := value.New(f)
	if err != nil {
		panic(err)
	}
	return c
})

// Encode encodes a view as a value of the type View.
func Encode(v *View) (cbor.Raw, error) {
	return codec().Encode(schema.Named(TypeView), v.value())
}

// Decode decodes a value of the type View. A variant of an element that this
// version does not know decodes as an Element with its Tag and nothing else.
func Decode(raw []byte) (*View, error) {
	x, err := codec().Decode(schema.Named(TypeView), raw)
	if err != nil {
		return nil, err
	}
	return viewOf(x.(value.Struct)), nil
}

// OpenView is the request of the method open (sparrow.views.serving).
type OpenView struct {
	Facet string // the facet whose view it is; none when empty
	View  string // the view's name; the main view when empty
}

// DecodeOpenView reads the facet and the view name of an OpenView. Its input
// is for the views a facet serves itself; the hub's views facet ignores it
// (sparrow.views.serving.hub_facet.no_input), and so does this.
func DecodeOpenView(raw []byte) (OpenView, error) {
	var r OpenView
	if err := cbor.Validate(raw, cbor.Options{}); err != nil {
		return r, err
	}
	d := cbor.NewDecoder(raw)
	n, err := d.ArrayHead()
	if err != nil {
		return r, err
	}
	for i, dst := range []*string{&r.Facet, &r.View} {
		if i >= n {
			break
		}
		if d.PeekNull() {
			err = d.Null()
		} else {
			*dst, err = d.Text()
		}
		if err != nil {
			return r, err
		}
	}
	return r, nil
}
