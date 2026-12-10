// Package bridge maps a facet's schema onto the protocols a hub bridges
// (sparrow.bridges): which methods a protocol carries, the HTTP routes and
// where each part of a call's input and output travels, and the status an
// error is answered with. It reads the binding annotations of
// sparrow.bridges.annotations and counts a malformed one as absent, so the
// defaults stand in; it holds no connection and does no I/O.
//
// A facet is mapped by its definition alone, so two facets with one
// definition map alike (sparrow.bridges.annotations.same_facet_same_mapping).
//
// The mapping of the other protocols joins at two places, written for
// JSON-RPC (jsonrpc.go) and for the field and enum numbers of protobuf: it
// reads the annotation of its key with Record, which makes a bad one absent,
// and keeps what it derives on the shared Facet with Facet.Ext, where the
// HTTP mapping keeps its own.
package bridge

import (
	"math"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// Record is a binding annotation read by its member names, which are the
// camelCase of the format's (the bridge_annotations format). A getter
// answers false for an absent member and also for one of another shape,
// and then the record is not Valid: the whole annotation counts as absent
// (sparrow.bridges.annotations.malformed_annotations).
type Record struct {
	m   cbor.Map
	bad bool
}

// Annotation reads the annotation under key, which is absent when it isn't
// a map.
func Annotation(a schema.Annotations, key string) (*Record, bool) {
	raw, ok := a[key]
	if !ok {
		return nil, false
	}
	v, err := cbor.Decode(raw, cbor.Options{})
	m, isMap := v.(cbor.Map)
	if err != nil || !isMap {
		return nil, false
	}
	return &Record{m: m}, true
}

// Valid reports whether every member read so far had its shape.
func (r *Record) Valid() bool { return !r.bad }

// Fail marks the annotation malformed, for a check the shape doesn't state.
func (r *Record) Fail() { r.bad = true }

// member returns a present member that isn't null.
func (r *Record) member(name string) (any, bool) {
	v, ok := r.m.Get(name)
	return v, ok && v != nil
}

// Need marks the annotation malformed unless the member is present.
func (r *Record) Need(name string) {
	if _, ok := r.member(name); !ok {
		r.bad = true
	}
}

// Text reads a text member.
func (r *Record) Text(name string) (string, bool) {
	v, ok := r.member(name)
	if !ok {
		return "", false
	}
	s, ok := v.(string)
	r.bad = r.bad || !ok
	return s, ok
}

// Uint reads an unsigned integer member, which is also how an enum member
// is written: by its index.
func (r *Record) Uint(name string) (uint64, bool) {
	v, ok := r.member(name)
	if !ok {
		return 0, false
	}
	n, ok := v.(uint64)
	r.bad = r.bad || !ok
	return n, ok
}

// Int reads a signed integer member.
func (r *Record) Int(name string) (int64, bool) {
	v, ok := r.member(name)
	if !ok {
		return 0, false
	}
	var n int64
	switch x := v.(type) {
	case int64:
		n = x
	case uint64:
		n, ok = int64(x), x <= math.MaxInt64
	default:
		ok = false
	}
	r.bad = r.bad || !ok
	return n, ok
}

// Bool reads a boolean member.
func (r *Record) Bool(name string) (bool, bool) {
	v, ok := r.member(name)
	if !ok {
		return false, false
	}
	b, ok := v.(bool)
	r.bad = r.bad || !ok
	return b, ok
}

// Texts reads a member that is a list of texts.
func (r *Record) Texts(name string) ([]string, bool) {
	v, ok := r.member(name)
	if !ok {
		return nil, false
	}
	l, ok := v.([]any)
	out := make([]string, 0, len(l))
	for _, e := range l {
		s, isText := e.(string)
		ok = ok && isText
		out = append(out, s)
	}
	r.bad = r.bad || !ok
	return out, ok
}

// TextMap reads a member that is a map of texts to texts, with its entries
// in the order written.
func (r *Record) TextMap(name string) ([][2]string, bool) {
	v, ok := r.member(name)
	if !ok {
		return nil, false
	}
	m, ok := v.(cbor.Map)
	out := make([][2]string, 0, len(m))
	for _, p := range m {
		k, kok := p.Key.(string)
		s, sok := p.Value.(string)
		ok = ok && kok && sok
		out = append(out, [2]string{k, s})
	}
	r.bad = r.bad || !ok
	return out, ok
}
