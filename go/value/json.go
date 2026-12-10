package value

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// The JSON form of values (sparrow.bridges.json), for the bridges, the
// views and the sparrow command:
//
//	unit                 null
//	bool, string         the same
//	int, uint            numbers; also read from a string of decimal digits
//	float32, float64     numbers, or "NaN", "Infinity", "-Infinity"; also read from a decimal string
//	bytes                base64 with padding; also read from base64url, padded or not
//	timestamp            RFC 3339 in UTC with Z; also read from any RFC 3339 time or a number of seconds
//	uuid                 its 36 characters in lower case
//	symbol               its sigil's name, or its text
//	dynamic              {"type": <TypeId>, "value": <the value's JSON form by that type>}
//	enum                 its value's name, the sigil's after the enum's name and a dot; also read from the whole sigil name
//	struct               object of fields by JSON name, absent optional fields left out; an absent list or map reads as empty
//	union                object with one member, the variant's JSON name
//	alias                the target's form
//	list                 array
//	map<string, V>       object
//	any other map        array of [key, value]
//	optional             null or the element's form
//
// A byte stream has no JSON form.

// JSON converts the values of one facet's types to and from the JSON form,
// naming fields and variants for one protocol. It is safe for concurrent
// use.
type JSON struct {
	f *schema.Facet
	// names holds, by type ID and tag, the JSON names that differ from the
	// Sparrow names; nil when none does.
	names map[uint64]map[uint64]string
}

// Annotations that name a field or variant in the JSON form of a protocol
// (sparrow.bridges.json.json_name).
const (
	HTTPAnnotation    = "sparrow.http"
	JSONRPCAnnotation = "sparrow.jsonrpc"
)

type namesKey struct{ annotation string }

// NewJSON returns the JSON form of f's values with the names the annotation
// gives, HTTPAnnotation or JSONRPCAnnotation, and the Sparrow names for
// "".
func NewJSON(f *schema.Facet, annotation string) *JSON {
	j := &JSON{f: f}
	if annotation != "" {
		v, _ := f.Derived(namesKey{annotation}, func(d *schema.Facet) (any, error) { return jsonNames(d, annotation), nil })
		j.names, _ = v.(map[uint64]map[uint64]string)
	}
	return j
}

// jsonNames reads the name annotations. Names that clash within a type are
// counted as absent (sparrow.bridges.annotations.malformed_annotations).
func jsonNames(f *schema.Facet, key string) map[uint64]map[uint64]string {
	var out map[uint64]map[uint64]string
	for i := range f.Types {
		td := &f.Types[i]
		var m map[uint64]string
		seen := map[string]bool{}
		clash := false
		for k := range td.Fields {
			fd := &td.Fields[k]
			if fd.Removed() {
				continue
			}
			name := fd.Name
			if n, ok := annotatedName(fd.Annotations, key); ok {
				if m == nil {
					m = map[uint64]string{}
				}
				m[fd.Tag], name = n, n
			}
			clash = clash || seen[name]
			seen[name] = true
		}
		if m != nil && !clash {
			if out == nil {
				out = map[uint64]map[uint64]string{}
			}
			out[td.ID] = m
		}
	}
	return out
}

// annotationMap decodes a binding or description annotation that is a map;
// absent or of another shape, it is nil.
func annotationMap(a schema.Annotations, key string) cbor.Map {
	raw, ok := a[key]
	if !ok {
		return nil
	}
	v, err := cbor.Decode(raw, cbor.Options{})
	if err != nil {
		return nil
	}
	m, _ := v.(cbor.Map)
	return m
}

// annotatedName reads the JsonName of an annotation: a map with the text
// member name.
func annotatedName(a schema.Annotations, key string) (string, bool) {
	n, _ := annotationMap(a, key).Get("name")
	s, _ := n.(string)
	return s, s != ""
}

// FieldName returns the JSON name of a field or variant of td.
func (j *JSON) FieldName(td *schema.TypeDef, fd *schema.Field) string {
	if n, ok := j.names[td.ID][fd.Tag]; ok {
		return n
	}
	return fd.Name
}

// EnumName returns the JSON name of an enum value: its sigil's name after
// the enum's name and a dot.
func EnumName(td *schema.TypeDef, sg *schema.Sigil) string {
	return strings.TrimPrefix(sg.Name, td.Name+".")
}

// FromJSON reads a value of type t of facet f from JSON decoded by
// encoding/json, preferably with UseNumber, naming fields as Sparrow does.
func FromJSON(f *schema.Facet, t schema.TypeRef, j any) (any, error) {
	return NewJSON(f, "").Read(t, j)
}

// ToJSON writes a value of type t of facet f as a value encoding/json
// writes, naming fields as Sparrow does.
func ToJSON(f *schema.Facet, t schema.TypeRef, v any) any {
	return NewJSON(f, "").Write(t, v)
}

// JSONError is a JSON value that does not have its type's form
// (sparrow.bridges.json.json_reading): Path leads to it, as `$.parcel.id`.
type JSONError struct {
	Path, Msg string
}

func (e *JSONError) Error() string { return e.Path + ": " + e.Msg }

func jerr(path, format string, a ...any) error {
	return &JSONError{Path: path, Msg: fmt.Sprintf(format, a...)}
}

// Read converts JSON to the Go representation of type t.
func (j *JSON) Read(t schema.TypeRef, v any) (any, error) { return j.read(t, v, "$", 0) }

// resolve follows aliases to the type they stand for.
func (j *JSON) resolve(t schema.TypeRef) schema.TypeRef {
	for i := 0; i <= MaxDepth && t.Kind == schema.RefNamed && t.ID >= schema.FirstFreeTypeID; i++ {
		td := j.f.Type(t.ID)
		if td == nil || td.Kind != schema.KindAlias {
			break
		}
		t = td.Target
	}
	return t
}

// collection reports whether t is a list or a map, which JSON reads as empty
// where a struct's field is absent.
func collection(t schema.TypeRef) bool { return t.Kind == schema.RefList || t.Kind == schema.RefMap }

func isString(t schema.TypeRef) bool { return t.Kind == schema.RefNamed && t.ID == schema.TypeString }

func (j *JSON) read(t schema.TypeRef, x any, path string, depth int) (any, error) {
	if depth > MaxDepth {
		return nil, jerr(path, "nested too deeply")
	}
	switch t.Kind {
	case schema.RefList:
		l, ok := x.([]any)
		if !ok {
			return nil, jerr(path, "want an array")
		}
		out := make([]any, len(l))
		for i, e := range l {
			v, err := j.read(*t.Elem, e, fmt.Sprintf("%s[%d]", path, i), depth+1)
			if err != nil {
				return nil, err
			}
			out[i] = v
		}
		return out, nil
	case schema.RefMap:
		return j.readMap(t, x, path, depth)
	case schema.RefOptional:
		if x == nil {
			return nil, nil
		}
		return j.read(*t.Elem, x, path, depth+1)
	case schema.RefStream:
		return j.read(*t.Elem, x, path, depth+1)
	case schema.RefByteStream:
		return nil, jerr(path, "a byte stream has no JSON form")
	}
	switch t.ID {
	case schema.TypeUnit:
		if x != nil {
			return nil, jerr(path, "want null")
		}
		return nil, nil
	case schema.TypeBool:
		b, ok := x.(bool)
		if !ok {
			return nil, jerr(path, "want true or false")
		}
		return b, nil
	case schema.TypeInt:
		s, ok := integerText(x, true)
		if !ok {
			return nil, jerr(path, "want an integer")
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return nil, jerr(path, "want an integer of 64 bits, not %s", s)
		}
		return n, nil
	case schema.TypeUint:
		s, ok := integerText(x, false)
		if !ok {
			return nil, jerr(path, "want an unsigned integer")
		}
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return nil, jerr(path, "want an unsigned integer of 64 bits, not %s", s)
		}
		return n, nil
	case schema.TypeFloat32, schema.TypeFloat64:
		return readFloat(x, path)
	case schema.TypeString:
		s, ok := x.(string)
		if !ok {
			return nil, jerr(path, "want a string")
		}
		return s, nil
	case schema.TypeBytes:
		s, ok := x.(string)
		if !ok {
			return nil, jerr(path, "want a base64 string")
		}
		for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
			if b, err := enc.DecodeString(s); err == nil {
				return b, nil
			}
		}
		return nil, jerr(path, "want a base64 string")
	case schema.TypeTimestamp:
		return readTimestamp(x, path)
	case schema.TypeUUID:
		s, ok := x.(string)
		var u UUID
		if !ok || !uuidText.MatchString(s) {
			return nil, jerr(path, "want a UUID of 36 characters")
		}
		b, _ := hex.DecodeString(strings.ReplaceAll(s, "-", ""))
		copy(u[:], b)
		return u, nil
	case schema.TypeSymbol:
		s, ok := x.(string)
		if !ok {
			return nil, jerr(path, "want a symbol name")
		}
		return s, nil
	case schema.TypeDynamic:
		return j.readDynamic(x, path, depth)
	}
	td := j.f.Type(t.ID)
	if td == nil {
		return nil, jerr(path, "unknown type %d", t.ID)
	}
	switch td.Kind {
	case schema.KindAlias:
		return j.read(td.Target, x, path, depth+1)
	case schema.KindEnum:
		s, ok := x.(string)
		if !ok {
			return nil, jerr(path, "want one of %s", j.enumNames(td))
		}
		for _, id := range td.Values {
			if sg := j.f.Sigil(id); sg != nil && (sg.Name == s || EnumName(td, sg) == s) {
				return id, nil
			}
		}
		return nil, jerr(path, "%q is not one of %s", s, j.enumNames(td))
	case schema.KindStruct:
		return j.readStruct(td, x, path, depth)
	case schema.KindUnion:
		o, ok := x.(map[string]any)
		if !ok || len(o) != 1 {
			return nil, jerr(path, "want an object with one member, a variant of %s", td.Name)
		}
		for k, e := range o {
			fd := j.fieldByName(td, k)
			if fd == nil {
				return nil, jerr(path, "%s has no variant %q", td.Name, k)
			}
			v, err := j.read(fd.Type, e, path+"."+k, depth+1)
			if err != nil {
				return nil, err
			}
			return Union{Tag: fd.Tag, Value: v}, nil
		}
	}
	return nil, jerr(path, "unsupported type %s", td.Name)
}

func (j *JSON) readMap(t schema.TypeRef, x any, path string, depth int) (any, error) {
	var m cbor.Map
	if isString(j.resolve(*t.Key)) {
		o, ok := x.(map[string]any)
		if !ok {
			return nil, jerr(path, "want an object")
		}
		keys := make([]string, 0, len(o))
		for k := range o {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			v, err := j.read(*t.Elem, o[k], path+"."+k, depth+1)
			if err != nil {
				return nil, err
			}
			m = append(m, cbor.Pair{Key: k, Value: v})
		}
	} else {
		l, ok := x.([]any)
		if !ok {
			return nil, jerr(path, "want an array of [key, value] arrays")
		}
		for i, e := range l {
			p, ok := e.([]any)
			if !ok || len(p) != 2 {
				return nil, jerr(fmt.Sprintf("%s[%d]", path, i), "want [key, value]")
			}
			k, err := j.read(*t.Key, p[0], fmt.Sprintf("%s[%d][0]", path, i), depth+1)
			if err != nil {
				return nil, err
			}
			v, err := j.read(*t.Elem, p[1], fmt.Sprintf("%s[%d][1]", path, i), depth+1)
			if err != nil {
				return nil, err
			}
			m = append(m, cbor.Pair{Key: k, Value: v})
		}
	}
	if m == nil {
		m = cbor.Map{}
	}
	return m, nil
}

func (j *JSON) readStruct(td *schema.TypeDef, x any, path string, depth int) (any, error) {
	o, ok := x.(map[string]any)
	if !ok {
		return nil, jerr(path, "want an object (%s)", td.Name)
	}
	keys := make([]string, 0, len(o))
	for k := range o {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := Struct{}
	for _, k := range keys {
		fd := j.fieldByName(td, k)
		if fd == nil {
			return nil, jerr(path, "%s has no member %q", td.Name, k)
		}
		if o[k] == nil && fd.Optional() {
			continue
		}
		v, err := j.read(fd.Type, o[k], path+"."+k, depth+1)
		if err != nil {
			return nil, err
		}
		out[fd.Tag] = v
	}
	if !td.Sparse() {
		for i := range td.Fields {
			fd := &td.Fields[i]
			if _, ok := out[fd.Tag]; ok || fd.Optional() || nullable(fd.Type) || fd.Removed() {
				continue
			}
			switch j.resolve(fd.Type).Kind {
			case schema.RefList:
				out[fd.Tag] = []any{}
			case schema.RefMap:
				out[fd.Tag] = cbor.Map{}
			default:
				return nil, jerr(path, "%s needs %q", td.Name, j.FieldName(td, fd))
			}
		}
	}
	return out, nil
}

func (j *JSON) readDynamic(x any, path string, depth int) (any, error) {
	o, ok := x.(map[string]any)
	if !ok || len(o) != 2 {
		return nil, jerr(path, `want {"type": <TypeId>, "value": <value>}`)
	}
	s, ok := integerText(o["type"], false)
	id, err := strconv.ParseUint(s, 10, 64)
	if _, has := o["value"]; !ok || err != nil || !has {
		return nil, jerr(path, `want {"type": <TypeId>, "value": <value>}`)
	}
	if id > schema.MaxBuiltinType && j.f.Type(id) == nil {
		return nil, jerr(path+".type", "type %d is not defined", id)
	}
	v, err := j.read(schema.Named(id), o["value"], path+".value", depth+1)
	if err != nil {
		return nil, err
	}
	return Dynamic{Type: id, Value: v}, nil
}

var (
	uuidText    = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	integerForm = regexp.MustCompile(`^-?[0-9]+$`)
	decimalForm = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?([eE][+-]?[0-9]+)?$`)
)

// integerText returns the digits of a JSON integer: a number, or a string
// of decimal digits, with a sign only where signed.
func integerText(x any, signed bool) (string, bool) {
	var s string
	switch n := x.(type) {
	case json.Number:
		s = n.String()
	case float64:
		if n != math.Trunc(n) || math.Abs(n) >= 1<<53 {
			return "", false
		}
		s = strconv.FormatInt(int64(n), 10)
	case string:
		s = n
	case int:
		s = strconv.Itoa(n)
	case int64:
		s = strconv.FormatInt(n, 10)
	case uint64:
		s = strconv.FormatUint(n, 10)
	default:
		return "", false
	}
	if !integerForm.MatchString(s) || !signed && s[0] == '-' {
		return "", false
	}
	return s, true
}

func readFloat(x any, path string) (any, error) {
	var s string
	switch n := x.(type) {
	case json.Number:
		s = n.String()
	case float64:
		return n, nil
	case int:
		return float64(n), nil
	case int64:
		return float64(n), nil
	case uint64:
		return float64(n), nil
	case string:
		switch n {
		case "NaN":
			return math.NaN(), nil
		case "Infinity":
			return math.Inf(1), nil
		case "-Infinity":
			return math.Inf(-1), nil
		}
		s = n
	default:
		return nil, jerr(path, "want a number")
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil || !decimalForm.MatchString(s) {
		return nil, jerr(path, "want a number, not %q", s)
	}
	return f, nil
}

func readTimestamp(x any, path string) (any, error) {
	if s, ok := x.(string); ok {
		tm, err := time.Parse(time.RFC3339Nano, s)
		if err != nil {
			return nil, jerr(path, "want an RFC 3339 time or a number of seconds")
		}
		return cbor.FromTime(tm), nil
	}
	if n, ok := x.(json.Number); ok {
		if sec, err := strconv.ParseInt(n.String(), 10, 64); err == nil {
			return cbor.Time{Sec: sec}, nil
		}
		if f, err := strconv.ParseFloat(n.String(), 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
			return cbor.Time{Float: f, IsFloat: true}, nil
		}
	}
	return nil, jerr(path, "want an RFC 3339 time or a number of seconds")
}

// fieldByName finds a live field or variant by its JSON name.
func (j *JSON) fieldByName(td *schema.TypeDef, name string) *schema.Field {
	for i := range td.Fields {
		if fd := &td.Fields[i]; !fd.Removed() && j.FieldName(td, fd) == name {
			return fd
		}
	}
	return nil
}

func (j *JSON) enumNames(td *schema.TypeDef) string {
	var n []string
	for _, id := range td.Values {
		if sg := j.f.Sigil(id); sg != nil {
			n = append(n, strconv.Quote(EnumName(td, sg)))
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

// Write converts a value of type t to what encoding/json writes in the JSON
// form, leaving out tombstones and what the schema doesn't know.
func (j *JSON) Write(t schema.TypeRef, v any) any { return j.write(t, v, 0) }

func (j *JSON) write(t schema.TypeRef, v any, depth int) any {
	if depth > MaxDepth {
		return nil
	}
	switch t.Kind {
	case schema.RefList:
		l, _ := v.([]any)
		out := make([]any, len(l))
		for i, x := range l {
			out[i] = j.write(*t.Elem, x, depth+1)
		}
		return out
	case schema.RefMap:
		m, _ := v.(cbor.Map)
		if isString(j.resolve(*t.Key)) {
			out := make(map[string]any, len(m))
			for _, p := range m {
				k, _ := p.Key.(string)
				out[k] = j.write(*t.Elem, p.Value, depth+1)
			}
			return out
		}
		out := make([]any, 0, len(m))
		for _, p := range m {
			out = append(out, []any{j.write(*t.Key, p.Key, depth+1), j.write(*t.Elem, p.Value, depth+1)})
		}
		return out
	case schema.RefOptional:
		if v == nil {
			return nil
		}
		return j.write(*t.Elem, v, depth+1)
	case schema.RefStream:
		return j.write(*t.Elem, v, depth+1)
	case schema.RefByteStream:
		return nil
	}
	switch t.ID {
	case schema.TypeUnit:
		return nil
	case schema.TypeBool, schema.TypeInt, schema.TypeUint, schema.TypeString:
		return v
	case schema.TypeFloat32, schema.TypeFloat64:
		return writeFloat(v, t.ID == schema.TypeFloat32)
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
		if x, ok := v.(Symbol); ok {
			if x.HasSigil {
				return sigilName(j.f, x.Sigil)
			}
			return x.Text
		}
		return v
	case schema.TypeDynamic:
		d, ok := v.(Dynamic)
		if !ok {
			return nil
		}
		return map[string]any{"type": d.Type, "value": j.write(schema.Named(d.Type), d.Value, depth+1)}
	}
	td := j.f.Type(t.ID)
	if td == nil {
		return nil
	}
	switch td.Kind {
	case schema.KindAlias:
		return j.write(td.Target, v, depth+1)
	case schema.KindEnum:
		if id, ok := v.(uint64); ok {
			if sg := j.f.Sigil(id); sg != nil {
				return EnumName(td, sg)
			}
			return sigilName(j.f, id)
		}
	case schema.KindStruct:
		s, _ := v.(Struct)
		out := make(map[string]any, len(s))
		for i := range td.Fields {
			fd := &td.Fields[i]
			x, ok := s[fd.Tag]
			switch {
			case fd.Removed():
			case ok && !(x == nil && fd.Optional()):
				out[j.FieldName(td, fd)] = j.write(fd.Type, x, depth+1)
			case !ok && !fd.Optional() && nullable(fd.Type):
				out[j.FieldName(td, fd)] = nil // a value that is null, not an optional field that is absent
			}
		}
		return out
	case schema.KindUnion:
		if u, ok := v.(Union); ok {
			if fd := td.Field(u.Tag); fd != nil && !fd.Removed() {
				return map[string]any{j.FieldName(td, fd): j.write(fd.Type, u.Value, depth+1)}
			}
		}
	}
	return nil
}

func writeFloat(v any, narrow bool) any {
	var f float64
	switch x := v.(type) {
	case float64:
		f = x
	case float32:
		f = float64(x)
	default:
		return v
	}
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case narrow:
		return json.Number(strconv.FormatFloat(f, 'g', -1, 32))
	}
	return f
}
