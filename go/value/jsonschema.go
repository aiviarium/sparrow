package value

import (
	"encoding/json"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

// JSON Schema (2020-12) of the JSON form, for OpenAPI 3.1 and OpenRPC
// (sparrow.bridges.json.json_schema).

// Schema returns the JSON Schema of the JSON form of values of type t, with
// each named type a $ref to ref(its definition)
// (sparrow.bridges.json.json_schema.schema_by_type). A stream is described by
// its element, and a byte stream, which has no JSON form, by nil.
func (j *JSON) Schema(t schema.TypeRef, ref func(*schema.TypeDef) string) map[string]any {
	return schemer{j, ref}.typ(t)
}

// Definition returns the JSON Schema a named type's $ref points to.
func (j *JSON) Definition(td *schema.TypeDef, ref func(*schema.TypeDef) string) map[string]any {
	return schemer{j, ref}.definition(td)
}

type schemer struct {
	j   *JSON
	ref func(*schema.TypeDef) string
}

type obj = map[string]any

func (s schemer) typ(t schema.TypeRef) obj {
	switch t.Kind {
	case schema.RefList:
		return obj{"type": "array", "items": s.typ(*t.Elem)}
	case schema.RefMap:
		if isString(s.j.resolve(*t.Key)) {
			return obj{"type": "object", "additionalProperties": s.typ(*t.Elem)}
		}
		pair := obj{"type": "array", "prefixItems": []any{s.typ(*t.Key), s.typ(*t.Elem)}, "minItems": 2, "maxItems": 2}
		return obj{"type": "array", "items": pair}
	case schema.RefOptional:
		return obj{"anyOf": []any{s.typ(*t.Elem), obj{"type": "null"}}}
	case schema.RefStream:
		return s.typ(*t.Elem)
	case schema.RefByteStream:
		return nil
	}
	switch t.ID {
	case schema.TypeUnit:
		return obj{"type": "null"}
	case schema.TypeBool:
		return obj{"type": "boolean"}
	case schema.TypeInt:
		return obj{"type": "integer"}
	case schema.TypeUint:
		return obj{"type": "integer", "minimum": 0}
	case schema.TypeFloat32, schema.TypeFloat64:
		return obj{"type": "number"}
	case schema.TypeString, schema.TypeSymbol:
		return obj{"type": "string"}
	case schema.TypeBytes:
		return obj{"type": "string", "contentEncoding": "base64"}
	case schema.TypeTimestamp:
		return obj{"type": "string", "format": "date-time"}
	case schema.TypeUUID:
		return obj{"type": "string", "format": "uuid"}
	case schema.TypeDynamic:
		return obj{"type": "object", "required": []any{"type", "value"}, "additionalProperties": false,
			"properties": obj{"type": obj{"type": "integer", "minimum": 0}, "value": obj{}}}
	}
	if td := s.j.f.Type(t.ID); td != nil {
		return obj{"$ref": s.ref(td)}
	}
	return obj{}
}

func (s schemer) definition(td *schema.TypeDef) obj {
	out := obj{}
	switch td.Kind {
	case schema.KindAlias:
		if t := s.typ(td.Target); t != nil {
			out = t
		}
		constrain(out, td.Annotations)
		mediaType(out, td.Annotations)
	case schema.KindEnum:
		names := []any{}
		for _, id := range td.Values {
			if sg := s.j.f.Sigil(id); sg != nil {
				names = append(names, EnumName(td, sg))
			}
		}
		out = obj{"type": "string", "enum": names}
	case schema.KindStruct:
		props, required := obj{}, []any{}
		for i := range td.Fields {
			fd := &td.Fields[i]
			if fd.Removed() {
				continue
			}
			props[s.j.FieldName(td, fd)] = s.member(fd)
			if !td.Sparse() && !fd.Optional() && !nullable(fd.Type) && !collection(s.j.resolve(fd.Type)) {
				required = append(required, s.j.FieldName(td, fd))
			}
		}
		out = obj{"type": "object", "properties": props, "required": required, "additionalProperties": false}
	case schema.KindUnion:
		variants := []any{}
		for i := range td.Fields {
			if fd := &td.Fields[i]; !fd.Removed() {
				n := s.j.FieldName(td, fd)
				v := obj{"type": "object", "properties": obj{n: s.member(fd)}, "required": []any{n}, "additionalProperties": false}
				describe(v, fd.Annotations)
				variants = append(variants, v)
			}
		}
		out = obj{"oneOf": variants}
	}
	describe(out, td.Annotations)
	return out
}

// member returns the schema of a field's or variant's value with its
// description and constraints.
func (s schemer) member(fd *schema.Field) obj {
	out := s.typ(fd.Type)
	if out == nil {
		out = obj{}
	}
	describe(out, fd.Annotations)
	constrain(out, fd.Annotations)
	mediaType(out, fd.Annotations)
	if fd.Flags&schema.FieldDeprecated != 0 {
		out["deprecated"] = true
	}
	return out
}

// describe writes sparrow.title and sparrow.doc as title and description
// (sparrow.bridges.json.json_schema.schema_descriptions), and a string's
// sparrow.media_type as contentMediaType. A description that isn't text is
// ignored.
func describe(out obj, a schema.Annotations) {
	for key, name := range map[string]string{"sparrow.title": "title", "sparrow.doc": "description"} {
		if raw, ok := a[key]; ok {
			if v, err := cbor.Decode(raw, cbor.Options{}); err == nil {
				if s, ok := v.(string); ok {
					out[name] = s
				}
			}
		}
	}
}

// constraintFormats are the formats a constraint may name, by the name JSON
// Schema gives them.
// mediaType writes sparrow.media_type as contentMediaType.
func mediaType(out obj, a schema.Annotations) {
	if raw, ok := a["sparrow.media_type"]; ok {
		if v, err := cbor.Decode(raw, cbor.Options{}); err == nil {
			if s, ok := v.(string); ok {
				out["contentMediaType"] = s
			}
		}
	}
}

var constraintFormats = map[string]string{"email": "email", "uri": "uri", "date": "date", "time": "time", "password": "password", "multiline": "multiline", "host": "hostname"}

// constrain writes sparrow.constraints as JSON Schema keywords. A bound
// that isn't of its shape is ignored.
func constrain(out obj, a schema.Annotations) {
	m := annotationMap(a, "sparrow.constraints")
	for _, p := range m {
		k, _ := p.Key.(string)
		switch k {
		case "min", "max":
			if n, ok := bound(p.Value); ok {
				out[map[string]string{"min": "minimum", "max": "maximum"}[k]] = n
			}
		case "minLength", "maxLength", "minItems", "maxItems":
			if n, ok := p.Value.(uint64); ok {
				out[k] = n
			}
		case "pattern":
			if s, ok := p.Value.(string); ok {
				out[k] = s
			}
		case "format":
			if f, ok := p.Value.(string); ok && constraintFormats[f] != "" {
				out[k] = constraintFormats[f]
			}
		}
	}
}

// bound reads a min or max: an integer, or the text of a decimal number,
// which is written as that number.
func bound(v any) (any, bool) {
	switch x := v.(type) {
	case uint64, int64:
		return x, true
	case string:
		if decimalForm.MatchString(x) {
			return json.Number(x), true
		}
	}
	return nil, false
}
