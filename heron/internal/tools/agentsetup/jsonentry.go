package agentsetup

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// jsonKind is one JSON value's kind.
type jsonKind byte

const (
	jsonObjectKind jsonKind = '{'
	jsonArrayKind  jsonKind = '['
	jsonScalarKind jsonKind = 's'
)

// jsonValue is one value of an ordered JSON tree. Objects keep their keys in
// the order the file writes them.
type jsonValue struct {
	kind   jsonKind
	obj    *jsonObject
	arr    []*jsonValue
	scalar json.RawMessage
}

type jsonObject struct {
	keys []string
	vals map[string]*jsonValue
}

func newJSONObject() *jsonValue {
	return &jsonValue{kind: jsonObjectKind, obj: &jsonObject{vals: map[string]*jsonValue{}}}
}

// get returns the object's value for key, or nil.
func (o *jsonObject) get(key string) *jsonValue { return o.vals[key] }

// set stores key's value, keeping its place when the key is already there.
func (o *jsonObject) set(key string, v *jsonValue) {
	if _, ok := o.vals[key]; !ok {
		o.keys = append(o.keys, key)
	}
	o.vals[key] = v
}

// DecodeJSON parses one JSON value, keeping every object's key order.
func DecodeJSON(data []byte) (*jsonValue, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	v, err := decodeValue(dec)
	if err != nil {
		return nil, err
	}
	if dec.More() {
		return nil, fmt.Errorf("unexpected content after the value")
	}
	var extra json.RawMessage
	if err := dec.Decode(&extra); err == nil {
		return nil, fmt.Errorf("unexpected content after the value")
	}
	return v, nil
}

func decodeValue(dec *json.Decoder) (*jsonValue, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, jsonError(err, dec)
	}
	switch t := tok.(type) {
	case json.Delim:
		switch t {
		case '{':
			v := newJSONObject()
			for dec.More() {
				keyTok, err := dec.Token()
				if err != nil {
					return nil, jsonError(err, dec)
				}
				key, ok := keyTok.(string)
				if !ok {
					return nil, fmt.Errorf("object key isn't a string at byte %d", dec.InputOffset())
				}
				val, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				v.obj.set(key, val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, jsonError(err, dec)
			}
			return v, nil
		case '[':
			v := &jsonValue{kind: jsonArrayKind}
			for dec.More() {
				val, err := decodeValue(dec)
				if err != nil {
					return nil, err
				}
				v.arr = append(v.arr, val)
			}
			if _, err := dec.Token(); err != nil {
				return nil, jsonError(err, dec)
			}
			return v, nil
		}
		return nil, fmt.Errorf("unexpected %q at byte %d", t, dec.InputOffset())
	case string, json.Number, bool, nil:
		raw, err := json.Marshal(t)
		if err != nil {
			return nil, err
		}
		return &jsonValue{kind: jsonScalarKind, scalar: raw}, nil
	}
	return nil, fmt.Errorf("unexpected value at byte %d", dec.InputOffset())
}

func jsonError(err error, dec *json.Decoder) error {
	if se, ok := err.(*json.SyntaxError); ok {
		return fmt.Errorf("%s at byte %d", se.Error(), se.Offset)
	}
	return fmt.Errorf("%s at byte %d", err, dec.InputOffset())
}

// EncodeJSON writes v with two-space indentation and a final newline.
func EncodeJSON(v *jsonValue) []byte {
	var b strings.Builder
	encodeJSON(&b, v, 0)
	b.WriteByte('\n')
	return []byte(b.String())
}

func encodeJSON(b *strings.Builder, v *jsonValue, depth int) {
	indent := strings.Repeat("  ", depth+1)
	closeIndent := strings.Repeat("  ", depth)
	switch v.kind {
	case jsonObjectKind:
		if len(v.obj.keys) == 0 {
			b.WriteString("{}")
			return
		}
		b.WriteString("{\n")
		for i, key := range v.obj.keys {
			b.WriteString(indent)
			b.WriteString(quoteJSON(key))
			b.WriteString(": ")
			encodeJSON(b, v.obj.vals[key], depth+1)
			if i < len(v.obj.keys)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString(closeIndent)
		b.WriteString("}")
	case jsonArrayKind:
		if len(v.arr) == 0 {
			b.WriteString("[]")
			return
		}
		b.WriteString("[\n")
		for i, item := range v.arr {
			b.WriteString(indent)
			encodeJSON(b, item, depth+1)
			if i < len(v.arr)-1 {
				b.WriteByte(',')
			}
			b.WriteByte('\n')
		}
		b.WriteString(closeIndent)
		b.WriteString("]")
	default:
		b.Write(v.scalar)
	}
}

func quoteJSON(s string) string {
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.Encode(s)
	return strings.TrimSuffix(b.String(), "\n")
}

// Lookup returns the value at path in an ordered JSON object tree.
func Lookup(root *jsonValue, path ...string) *jsonValue {
	v := root
	for _, key := range path {
		if v == nil || v.kind != jsonObjectKind {
			return nil
		}
		v = v.obj.get(key)
	}
	return v
}

// SetEntry sets path's value in data, keeping every other key, the existing
// key order and 2-space indentation. An empty data makes a new object.
func SetEntry(data []byte, path []string, entry *jsonValue) ([]byte, error) {
	var root *jsonValue
	if len(bytes.TrimSpace(data)) == 0 {
		root = newJSONObject()
	} else {
		v, err := DecodeJSON(data)
		if err != nil {
			return nil, err
		}
		root = v
	}
	if root.kind != jsonObjectKind {
		return nil, fmt.Errorf("the top-level value isn't an object")
	}
	obj := root
	for i, key := range path {
		next := obj.obj.get(key)
		if next == nil {
			next = newJSONObject()
			obj.obj.set(key, next)
		}
		if i == len(path)-1 {
			obj.obj.set(key, entry)
			break
		}
		if next.kind != jsonObjectKind {
			return nil, fmt.Errorf("%q isn't an object", strings.Join(path[:i+1], "."))
		}
		obj = next
	}
	return EncodeJSON(root), nil
}

// RemoveEntry deletes path's value from data, keeping every other key, the
// existing key order and 2-space indentation. An empty or missing path
// changes nothing.
func RemoveEntry(data []byte, path ...string) ([]byte, error) {
	if len(bytes.TrimSpace(data)) == 0 || len(path) == 0 {
		return data, nil
	}
	root, err := DecodeJSON(data)
	if err != nil {
		return nil, err
	}
	if root.kind != jsonObjectKind {
		return nil, fmt.Errorf("the top-level value isn't an object")
	}
	obj := root
	for i, key := range path {
		if i == len(path)-1 {
			removeKey(obj, key)
			break
		}
		next := obj.obj.get(key)
		if next == nil {
			return data, nil
		}
		if next.kind != jsonObjectKind {
			return nil, fmt.Errorf("%q isn't an object", strings.Join(path[:i+1], "."))
		}
		obj = next
	}
	return EncodeJSON(root), nil
}

// removeKey deletes key from an object, keeping the order of the rest.
func removeKey(o *jsonValue, key string) {
	if _, ok := o.obj.vals[key]; !ok {
		return
	}
	delete(o.obj.vals, key)
	for i, k := range o.obj.keys {
		if k == key {
			o.obj.keys = append(o.obj.keys[:i], o.obj.keys[i+1:]...)
			break
		}
	}
}

// CanonicalJSON writes v with its object keys sorted and no spacing, for a
// stable hash.
func CanonicalJSON(v *jsonValue) []byte {
	var b strings.Builder
	canonicalJSON(&b, v)
	return []byte(b.String())
}

func canonicalJSON(b *strings.Builder, v *jsonValue) {
	switch v.kind {
	case jsonObjectKind:
		keys := append([]string(nil), v.obj.keys...)
		sort.Strings(keys)
		b.WriteByte('{')
		for i, key := range keys {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(quoteJSON(key))
			b.WriteByte(':')
			canonicalJSON(b, v.obj.get(key))
		}
		b.WriteByte('}')
	case jsonArrayKind:
		b.WriteByte('[')
		for i, item := range v.arr {
			if i > 0 {
				b.WriteByte(',')
			}
			canonicalJSON(b, item)
		}
		b.WriteByte(']')
	default:
		b.Write(v.scalar)
	}
}

// StringValue makes a JSON string value.
func StringValue(s string) *jsonValue {
	raw, _ := json.Marshal(s)
	return &jsonValue{kind: jsonScalarKind, scalar: raw}
}

// ArrayValue makes a JSON array of strings.
func ArrayValue(items []string) *jsonValue {
	v := &jsonValue{kind: jsonArrayKind}
	for _, item := range items {
		v.arr = append(v.arr, StringValue(item))
	}
	return v
}

// ObjectValue makes a JSON object from keys and values in order.
func ObjectValue(pairs ...any) *jsonValue {
	v := newJSONObject()
	for i := 0; i+1 < len(pairs); i += 2 {
		v.obj.set(pairs[i].(string), pairs[i+1].(*jsonValue))
	}
	return v
}
