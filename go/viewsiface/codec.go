package viewsiface

import (
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/aiviarium/sparrow/go/value"
)

// The conversion of the model's types to and from Sparrow values, by their
// `sp` tags (model.go).

// member is a field of a Go type that is a member of its Sparrow type: index
// is its path through embedded structs.
type member struct {
	tag   uint64
	index []int
	req   bool
}

// shape is how a struct type maps: its members, and for a union the index
// of its Tag.
type shape struct {
	members []member
	union   bool
}

var shapes sync.Map // reflect.Type -> *shape

func shapeOf(t reflect.Type) *shape {
	if s, ok := shapes.Load(t); ok {
		return s.(*shape)
	}
	s := &shape{union: t.NumField() > 0 && t.Field(0).Name == "Tag"}
	var walk func(t reflect.Type, at []int)
	walk = func(t reflect.Type, at []int) {
		for i := range t.NumField() {
			f := t.Field(i)
			idx := append(append([]int{}, at...), i)
			if f.Anonymous {
				walk(f.Type, idx)
				continue
			}
			tag, ok := f.Tag.Lookup("sp")
			if !ok {
				continue
			}
			n, opts, _ := strings.Cut(tag, ",")
			id, err := strconv.ParseUint(n, 10, 64)
			if err != nil {
				panic("viewsiface: bad sp tag on " + t.Name() + "." + f.Name)
			}
			s.members = append(s.members, member{tag: id, index: idx, req: opts == "req"})
		}
	}
	walk(t, nil)
	shapes.Store(t, s)
	return s
}

var dynamicType = reflect.TypeFor[value.Dynamic]()

// toValue is the Sparrow value of v, nil where it is left out: req keeps a
// zero value.
func toValue(v reflect.Value, req bool) any {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil
		}
		return toValue(v.Elem(), true)
	case reflect.Slice:
		if v.IsNil() && !req {
			return nil
		}
		out := make([]any, v.Len())
		for i := range out {
			out[i] = toValue(v.Index(i), true)
		}
		return out
	case reflect.String:
		if v.String() == "" && !req {
			return nil
		}
		return v.String()
	case reflect.Bool:
		if !v.Bool() && !req {
			return nil
		}
		return v.Bool()
	case reflect.Uint64:
		if v.Uint() == 0 && !req {
			return nil
		}
		return v.Uint()
	case reflect.Int64:
		if v.Int() == 0 && !req {
			return nil
		}
		return v.Int()
	case reflect.Struct:
		if v.Type() == dynamicType {
			return v.Interface()
		}
		s := shapeOf(v.Type())
		if s.union {
			tag := v.Field(0).Uint()
			for _, m := range s.members {
				if m.tag == tag {
					return value.Union{Tag: tag, Value: toValue(v.FieldByIndex(m.index), true)}
				}
			}
			return value.Union{Tag: tag} // the codec refuses a tag the interface doesn't have
		}
		out := value.Struct{}
		for _, m := range s.members {
			if x := toValue(v.FieldByIndex(m.index), m.req); x != nil {
				out[m.tag] = x
			}
		}
		return out
	}
	panic("viewsiface: no value for " + v.Type().String())
}

// fromValue sets v from the Sparrow value x, leaving v as it is where x is
// absent or not of its shape.
func fromValue(v reflect.Value, x any) {
	if x == nil {
		return
	}
	switch v.Kind() {
	case reflect.Pointer:
		p := reflect.New(v.Type().Elem())
		fromValue(p.Elem(), x)
		v.Set(p)
	case reflect.Slice:
		xs, ok := x.([]any)
		if !ok {
			return
		}
		out := reflect.MakeSlice(v.Type(), len(xs), len(xs))
		for i, e := range xs {
			fromValue(out.Index(i), e)
		}
		v.Set(out)
	case reflect.String:
		if s, ok := x.(string); ok {
			v.SetString(s)
		}
	case reflect.Bool:
		if b, ok := x.(bool); ok {
			v.SetBool(b)
		}
	case reflect.Uint64:
		if n, ok := x.(uint64); ok {
			v.SetUint(n)
		}
	case reflect.Int64:
		if n, ok := x.(int64); ok {
			v.SetInt(n)
		}
	case reflect.Struct:
		if v.Type() == dynamicType {
			if d, ok := x.(value.Dynamic); ok {
				v.Set(reflect.ValueOf(d))
			}
			return
		}
		s := shapeOf(v.Type())
		if s.union {
			u, ok := x.(value.Union)
			if !ok {
				return
			}
			v.Field(0).SetUint(u.Tag)
			for _, m := range s.members {
				if m.tag == u.Tag {
					fromValue(v.FieldByIndex(m.index), u.Value)
				}
			}
			return
		}
		st, ok := x.(value.Struct)
		if !ok {
			return
		}
		for _, m := range s.members {
			fromValue(v.FieldByIndex(m.index), st[m.tag])
		}
	}
}

// valueOf is the Sparrow value of a model value.
func valueOf(x any) any { return toValue(reflect.ValueOf(x), true) }

// modelOf reads a model value of type T from a Sparrow value.
func modelOf[T any](x any) T {
	var out T
	fromValue(reflect.ValueOf(&out).Elem(), x)
	return out
}

// El is an element of the variant x, an element type of the model, as
// El(Text{Text: "Hello"}).
func El(x any) Element {
	var e Element
	v := reflect.ValueOf(&e).Elem()
	for _, m := range shapeOf(v.Type()).members {
		if f := v.FieldByIndex(m.index); f.Type() == reflect.TypeOf(x) {
			f.Set(reflect.ValueOf(x))
			e.Tag = m.tag
			return e
		}
	}
	panic("viewsiface: no element of " + reflect.TypeOf(x).String())
}

// Variant is a pointer to the struct e holds, nil for a variant this
// version doesn't know.
func (e *Element) Variant() any {
	v := reflect.ValueOf(e).Elem()
	for _, m := range shapeOf(v.Type()).members {
		if m.tag == e.Tag {
			return v.FieldByIndex(m.index).Addr().Interface()
		}
	}
	return nil
}

// Common is the id and condition of e, nil for a variant this version
// doesn't know.
func (e *Element) Common() *Common {
	x := e.Variant()
	if x == nil {
		return nil
	}
	return reflect.ValueOf(x).Elem().FieldByName("Common").Addr().Interface().(*Common)
}

// walk calls f with a pointer to each struct x holds, x first, each before
// the structs it holds, in the order of their fields, an embedded struct
// first, and through a union only its variant; f's false skips what that
// struct holds.
func walk(x any, f func(any) bool) { walkValue(reflect.ValueOf(x), f) }

func walkValue(v reflect.Value, f func(any) bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			walkValue(v.Elem(), f)
		}
	case reflect.Slice:
		for i := range v.Len() {
			walkValue(v.Index(i), f)
		}
	case reflect.Struct:
		if v.Type() == dynamicType || !f(v.Addr().Interface()) {
			return
		}
		s := shapeOf(v.Type())
		if s.union {
			for _, m := range s.members {
				if m.tag == v.Field(0).Uint() {
					walkValue(v.FieldByIndex(m.index), f)
				}
			}
			return
		}
		for i := range v.NumField() {
			if _, ok := v.Type().Field(i).Tag.Lookup("sp"); ok || v.Type().Field(i).Anonymous {
				walkValue(v.Field(i), f)
			}
		}
	}
}
