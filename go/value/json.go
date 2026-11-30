package value

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// JSON form of values, for programs and people that speak JSON (the HTTP
// gateway, the sparrow command):
//
//	unit                 null (any input is accepted)
//	bool, string         the same
//	int, uint, floats    numbers; integers also as decimal strings
//	bytes                base64 (standard, padded) string
//	timestamp            RFC 3339 string, or a number of seconds
//	uuid                 "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
//	symbol, enum         the sigil's name (a symbol without one: its text)
//	struct               object keyed by field name
//	union                object with one key, the variant's name
//	alias                the target's form
//	list                 array
//	map                  object for string keys, else an array of [key, value]
//	optional             null or the element's form
//	dynamic              {"type": id, "value": ...}, output only
//
// Byte streams have no JSON form.

// FromJSON converts a value decoded by encoding/json (preferably with
// UseNumber) to the Go representation of type t of facet f.
func FromJSON(f *schema.Facet, t schema.TypeRef, j any) (any, error) {
	return fromJSON(f, t, j, "$", 0)
}

// ToJSON converts a value of type t of facet f to a value encoding/json
// writes in the JSON form.
func ToJSON(f *schema.Facet, t schema.TypeRef, v any) any {
	return toJSON(f, t, v, 0)
}

func jerr(path, format string, a ...any) error {
	return fmt.Errorf("%s: %s", path, fmt.Sprintf(format, a...))
}

func fromJSON(f *schema.Facet, t schema.TypeRef, j any, path string, depth int) (any, error) {
	if depth > MaxDepth {
		return nil, jerr(path, "nested too deeply")
	}
	switch t.Kind {
	case schema.RefList:
		l, ok := j.([]any)
		if !ok {
			return nil, jerr(path, "want an array")
		}
		out := make([]any, len(l))
		for i, x := range l {
			v, err := fromJSON(f, *t.Elem, x, fmt.Sprintf("%s[%d]", path, i), depth+1)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	case schema.RefMap:
		var m cbor.Map
		switch x := j.(type) {
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				kv, err := fromJSON(f, *t.Key, k, path+".<key>", depth+1)
				if err != nil {
					return nil, err
				}
				vv, err := fromJSON(f, *t.Elem, x[k], path+"."+k, depth+1)
				if err != nil {
					return nil, err
				}
				m = append(m, cbor.Pair{Key: kv, Value: vv})
			}
		case []any:
			for i, e := range x {
				p, ok := e.([]any)
				if !ok || len(p) != 2 {
					return nil, jerr(path, "entry %d: want [key, value]", i)
				}
				kv, err := fromJSON(f, *t.Key, p[0], fmt.Sprintf("%s[%d][0]", path, i), depth+1)
				if err != nil {
					return nil, err
				}
				vv, err := fromJSON(f, *t.Elem, p[1], fmt.Sprintf("%s[%d][1]", path, i), depth+1)
				if err != nil {
					return nil, err
				}
				m = append(m, cbor.Pair{Key: kv, Value: vv})
			}
		default:
			return nil, jerr(path, "want an object or an array of [key, value]")
		}
		if m == nil {
			m = cbor.Map{}
		}
		return m, nil
	case schema.RefOptional:
		if j == nil {
			return nil, nil
		}
		return fromJSON(f, *t.Elem, j, path, depth+1)
	case schema.RefStream:
		return fromJSON(f, *t.Elem, j, path, depth+1)
	case schema.RefByteStream:
		return nil, jerr(path, "a byte stream has no JSON form")
	}
	switch t.ID {
	case schema.TypeUnit:
		return nil, nil
	case schema.TypeBool:
		b, ok := j.(bool)
		if !ok {
			return nil, jerr(path, "want true or false")
		}
		return b, nil
	case schema.TypeInt:
		s, ok := numText(j)
		if !ok {
			return nil, jerr(path, "want an integer")
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, jerr(path, "want an integer, not %s", s)
		}
		return n, nil
	case schema.TypeUint:
		s, ok := numText(j)
		if !ok {
			return nil, jerr(path, "want an unsigned integer")
		}
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, jerr(path, "want an unsigned integer, not %s", s)
		}
		return n, nil
	case schema.TypeFloat32, schema.TypeFloat64:
		s, ok := numText(j)
		if !ok {
			return nil, jerr(path, "want a number")
		}
		x, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, jerr(path, "want a number, not %s", s)
		}
		return x, nil
	case schema.TypeString:
		s, ok := j.(string)
		if !ok {
			return nil, jerr(path, "want a string")
		}
		return s, nil
	case schema.TypeBytes:
		s, ok := j.(string)
		if !ok {
			return nil, jerr(path, "want a base64 string")
		}
		b, err := base64.StdEncoding.DecodeString(s)
		if err != nil {
			if b, err = base64.RawURLEncoding.DecodeString(strings.TrimRight(s, "=")); err != nil {
				return nil, jerr(path, "want a base64 string")
			}
		}
		return b, nil
	case schema.TypeTimestamp:
		if s, ok := j.(string); ok {
			if tm, err := time.Parse(time.RFC3339Nano, s); err == nil {
				return tm, nil
			}
		}
		s, ok := numText(j)
		if !ok {
			return nil, jerr(path, "want an RFC 3339 time or a number of seconds")
		}
		if n, err := strconv.ParseInt(s, 10, 64); err == nil {
			return cbor.Time{Sec: n}, nil
		}
		x, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return nil, jerr(path, "want an RFC 3339 time or a number of seconds")
		}
		return cbor.Time{Float: x, IsFloat: true}, nil
	case schema.TypeUUID:
		s, ok := j.(string)
		b, err := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
		if !ok || err != nil || len(b) != 16 {
			return nil, jerr(path, "want a UUID")
		}
		var u UUID
		copy(u[:], b)
		return u, nil
	case schema.TypeSymbol:
		s, ok := j.(string)
		if !ok {
			return nil, jerr(path, "want a symbol name")
		}
		return s, nil
	case schema.TypeDynamic:
		return nil, jerr(path, "dynamic values cannot be given as JSON")
	}
	td := f.Type(t.ID)
	if td == nil {
		return nil, jerr(path, "unknown type %d", t.ID)
	}
	switch td.Kind {
	case schema.KindAlias:
		return fromJSON(f, td.Target, j, path, depth+1)
	case schema.KindEnum:
		s, ok := j.(string)
		if !ok {
			return nil, jerr(path, "want one of %s", enumNames(f, td))
		}
		for _, id := range td.Values {
			if sg := f.Sigil(id); sg != nil && sg.Name == s {
				return id, nil
			}
		}
		return nil, jerr(path, "%q is not one of %s", s, enumNames(f, td))
	case schema.KindStruct:
		o, ok := j.(map[string]any)
		if !ok {
			return nil, jerr(path, "want an object (%s)", td.Name)
		}
		out := Struct{}
		for k, x := range o {
			fd := fieldByName(td, k)
			if fd == nil {
				return nil, jerr(path, "%s has no field %q", td.Name, k)
			}
			if x == nil && fd.Optional() {
				continue
			}
			v, err := fromJSON(f, fd.Type, x, path+"."+k, depth+1)
			if err != nil {
				return nil, err
			}
			out[fd.Tag] = v
		}
		if !td.Sparse() {
			for i := range td.Fields {
				fd := &td.Fields[i]
				if _, ok := out[fd.Tag]; !ok && !fd.Optional() && !fd.Removed() {
					if fd.Type.Kind == schema.RefNamed && fd.Type.ID == schema.TypeUnit {
						out[fd.Tag] = nil
						continue
					}
					return nil, jerr(path, "%s needs field %q", td.Name, fd.Name)
				}
			}
		}
		return out, nil
	case schema.KindUnion:
		o, ok := j.(map[string]any)
		if !ok || len(o) != 1 {
			return nil, jerr(path, "want an object with one key, the variant of %s", td.Name)
		}
		for k, x := range o {
			fd := fieldByName(td, k)
			if fd == nil {
				return nil, jerr(path, "%s has no variant %q", td.Name, k)
			}
			v, err := fromJSON(f, fd.Type, x, path+"."+k, depth+1)
			if err != nil {
				return nil, err
			}
			return Union{Tag: fd.Tag, Value: v}, nil
		}
	}
	return nil, jerr(path, "unsupported type %s", td.Name)
}

func numText(j any) (string, bool) {
	switch x := j.(type) {
	case json.Number:
		return x.String(), true
	case float64:
		if x == math.Trunc(x) && math.Abs(x) < 1<<53 {
			return strconv.FormatInt(int64(x), 10), true
		}
		return strconv.FormatFloat(x, 'g', -1, 64), true
	case string:
		s := strings.TrimSpace(x)
		return s, s != ""
	case int:
		return strconv.Itoa(x), true
	case int64:
		return strconv.FormatInt(x, 10), true
	case uint64:
		return strconv.FormatUint(x, 10), true
	}
	return "", false
}

func fieldByName(td *schema.TypeDef, name string) *schema.Field {
	for i := range td.Fields {
		if td.Fields[i].Name == name && !td.Fields[i].Removed() {
			return &td.Fields[i]
		}
	}
	return nil
}

func enumNames(f *schema.Facet, td *schema.TypeDef) string {
	var n []string
	for _, id := range td.Values {
		if sg := f.Sigil(id); sg != nil {
			n = append(n, strconv.Quote(sg.Name))
		}
	}
	return strings.Join(n, ", ")
}

func sigilName(f *schema.Facet, id uint64) string {
	if sg := f.Sigil(id); sg != nil {
		return sg.Name
	}
	return "#" + strconv.FormatUint(id, 10)
}

func toJSON(f *schema.Facet, t schema.TypeRef, v any, depth int) any {
	if depth > MaxDepth {
		return nil
	}
	switch t.Kind {
	case schema.RefList:
		l, _ := v.([]any)
		out := make([]any, len(l))
		for i, x := range l {
			out[i] = toJSON(f, *t.Elem, x, depth+1)
		}
		return out
	case schema.RefMap:
		m, _ := v.(cbor.Map)
		strKeys := t.Key.Kind == schema.RefNamed && t.Key.ID == schema.TypeString
		if strKeys {
			out := make(map[string]any, len(m))
			for _, p := range m {
				k, _ := p.Key.(string)
				out[k] = toJSON(f, *t.Elem, p.Value, depth+1)
			}
			return out
		}
		out := make([]any, 0, len(m))
		for _, p := range m {
			out = append(out, []any{toJSON(f, *t.Key, p.Key, depth+1), toJSON(f, *t.Elem, p.Value, depth+1)})
		}
		return out
	case schema.RefOptional:
		if v == nil {
			return nil
		}
		return toJSON(f, *t.Elem, v, depth+1)
	case schema.RefStream:
		return toJSON(f, *t.Elem, v, depth+1)
	case schema.RefByteStream:
		return nil
	}
	switch t.ID {
	case schema.TypeUnit:
		return nil
	case schema.TypeBytes:
		b, _ := v.([]byte)
		return base64.StdEncoding.EncodeToString(b)
	case schema.TypeTimestamp:
		switch x := v.(type) {
		case cbor.Time:
			return x.Time().UTC().Format(time.RFC3339Nano)
		case time.Time:
			return x.UTC().Format(time.RFC3339Nano)
		}
		return v
	case schema.TypeUUID:
		var b []byte
		switch x := v.(type) {
		case UUID:
			b = x[:]
		case []byte:
			b = x
		}
		if len(b) != 16 {
			return nil
		}
		h := hex.EncodeToString(b)
		return h[:8] + "-" + h[8:12] + "-" + h[12:16] + "-" + h[16:20] + "-" + h[20:]
	case schema.TypeSymbol:
		switch x := v.(type) {
		case Symbol:
			if x.HasSigil {
				return sigilName(f, x.Sigil)
			}
			return x.Text
		}
		return v
	case schema.TypeDynamic:
		if d, ok := v.(Dynamic); ok {
			return map[string]any{"type": d.Type, "value": plain(d.Value, depth+1)}
		}
		return plain(v, depth+1)
	}
	if t.ID < schema.FirstFreeTypeID {
		return plain(v, depth+1)
	}
	td := f.Type(t.ID)
	if td == nil {
		return plain(v, depth+1)
	}
	switch td.Kind {
	case schema.KindAlias:
		return toJSON(f, td.Target, v, depth+1)
	case schema.KindEnum:
		if id, ok := v.(uint64); ok {
			return sigilName(f, id)
		}
	case schema.KindStruct:
		s, _ := v.(Struct)
		out := make(map[string]any, len(s))
		for tag, x := range s {
			if fd := td.Field(tag); fd != nil {
				out[fd.Name] = toJSON(f, fd.Type, x, depth+1)
			} else {
				out["#"+strconv.FormatUint(tag, 10)] = plain(x, depth+1)
			}
		}
		return out
	case schema.KindUnion:
		if u, ok := v.(Union); ok {
			if fd := td.Field(u.Tag); fd != nil {
				return map[string]any{fd.Name: toJSON(f, fd.Type, u.Value, depth+1)}
			}
			return map[string]any{"#" + strconv.FormatUint(u.Tag, 10): plain(u.Value, depth+1)}
		}
	}
	return plain(v, depth+1)
}

// plain converts an untyped value to something encoding/json can write.
func plain(v any, depth int) any {
	if depth > MaxDepth {
		return nil
	}
	switch x := v.(type) {
	case []byte:
		return base64.StdEncoding.EncodeToString(x)
	case cbor.Raw:
		return hex.EncodeToString(x)
	case cbor.Time:
		return x.Time().UTC().Format(time.RFC3339Nano)
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			out[i] = plain(e, depth+1)
		}
		return out
	case cbor.Map:
		out := make([]any, 0, len(x))
		for _, p := range x {
			out = append(out, []any{plain(p.Key, depth+1), plain(p.Value, depth+1)})
		}
		return out
	case Struct:
		out := make(map[string]any, len(x))
		for k, e := range x {
			out[strconv.FormatUint(k, 10)] = plain(e, depth+1)
		}
		return out
	case Union:
		return map[string]any{strconv.FormatUint(x.Tag, 10): plain(x.Value, depth+1)}
	case Symbol:
		if x.HasSigil {
			return "#" + strconv.FormatUint(x.Sigil, 10)
		}
		return x.Text
	}
	return v
}
