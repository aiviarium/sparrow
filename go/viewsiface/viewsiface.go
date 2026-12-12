// Package viewsiface defines sparrow.views v3, the interface by which a facet's
// views reach a renderer (spec: spec/sparrow/views): the interface document,
// generated from the spec's own contract by heron/generate.sh and embedded,
// the facet a hub publishes for it, the model of a view and of a navigation
// as plain Go types that encode to and decode from Sparrow values, the
// descriptions a facet's annotations give its definitions, the views and
// nodes the hub derives for a facet that authors none, and the patches that
// carry a view's changes.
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
	Version   = "3.2.0"
)

// TypeIds of the interface's types that callers name (sparrow.views.serving).
const (
	TypeView           uint64 = 64
	TypeDisplay        uint64 = 80
	TypeViewUpdate     uint64 = 122
	TypeOpenNavigation uint64 = 127
	TypeNavigation     uint64 = 128
	TypeNavNode        uint64 = 129
)

// ServiceViews is the interface's only service: MethodOpen takes an
// OpenView and yields a stream of ViewUpdate, and MethodNavigation takes an
// OpenNavigation and yields a stream of Navigation.
const (
	ServiceViews     uint64 = 0
	MethodOpen       uint64 = 0
	MethodNavigation uint64 = 1
)

// Annotation is the facet annotation that carries a facet's authored views,
// or names the facet that builds them (sparrow.views.serving.annotation), and
// NavigationAnnotation the one that carries its authored navigation
// (sparrow.views.navigation.authored).
const (
	Annotation           = "sparrow.views"
	NavigationAnnotation = "sparrow.navigation"
)

//go:embed sparrow.views.sparrow
var document []byte

var decoded = sync.OnceValue(func() *schema.Interface {
	i, err := schema.DecodeInterface(document)
	if err != nil {
		panic(err)
	}
	return i
})

// Interface returns the interface document sparrow.views 3.2.0, written in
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
// sparrow.views, version Version, implementing Interface.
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

// Implements reports whether f claims the interface: a facet that serves its
// own views (sparrow.views.serving).
func Implements(f *schema.Facet) bool { return string(f.Implements) == string(ifaceHash()) }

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
func Encode(v *View) (cbor.Raw, error) { return encode(TypeView, *v) }

// Decode decodes a value of the type View. A variant of an element that this
// version does not know decodes as an Element with its Tag and nothing else.
func Decode(raw []byte) (*View, error) {
	v, err := decode[View](TypeView, raw)
	return &v, err
}

// EncodeUpdate encodes a value of the type ViewUpdate.
func EncodeUpdate(u ViewUpdate) (cbor.Raw, error) { return encode(TypeViewUpdate, u) }

// DecodeUpdate decodes a value of the type ViewUpdate.
func DecodeUpdate(raw []byte) (ViewUpdate, error) { return decode[ViewUpdate](TypeViewUpdate, raw) }

// EncodeNavigation encodes a value of the type Navigation.
func EncodeNavigation(n Navigation) (cbor.Raw, error) { return encode(TypeNavigation, n) }

// DecodeNavigation decodes a value of the type Navigation.
func DecodeNavigation(raw []byte) (Navigation, error) {
	return decode[Navigation](TypeNavigation, raw)
}

func encode(t uint64, x any) (cbor.Raw, error) {
	return codec().Encode(schema.Named(t), valueOf(x))
}

func decode[T any](t uint64, raw []byte) (T, error) {
	x, err := codec().Decode(schema.Named(t), raw)
	if err != nil {
		var zero T
		return zero, err
	}
	return modelOf[T](x), nil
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

// DecodeOpenNavigation reads the facet of an OpenNavigation, "" for every
// facet.
func DecodeOpenNavigation(raw []byte) (string, error) {
	x, err := codec().Decode(schema.Named(TypeOpenNavigation), raw)
	if err != nil {
		return "", err
	}
	f, _ := x.(value.Struct)[0].(string)
	return f, nil
}
