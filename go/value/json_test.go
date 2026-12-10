package value

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

func TestJSONRoundTrip(t *testing.T) {
	f := &schema.Facet{Name: "t", Version: "1.0.0",
		Sigils: []schema.Sigil{{ID: 64, Name: "red"}, {ID: 65, Name: "blue"}},
		Types: []schema.TypeDef{
			{Kind: schema.KindEnum, ID: 64, Name: "Color", Values: []uint64{64, 65}},
			{Kind: schema.KindStruct, ID: 65, Name: "Item", Fields: []schema.Field{
				{Tag: 0, Name: "name", Type: schema.Named(schema.TypeString)},
				{Tag: 1, Name: "n", Type: schema.Named(schema.TypeUint)},
				{Tag: 2, Name: "color", Type: schema.Named(64)},
				{Tag: 3, Name: "data", Type: schema.Named(schema.TypeBytes), Flags: schema.FieldOptional},
				{Tag: 4, Name: "tags", Type: schema.MapOf(schema.Named(schema.TypeString), schema.Named(schema.TypeInt)), Flags: schema.FieldOptional},
			}},
		}}
	in := `{"name":"a","n":18446744073709551615,"color":"blue","data":"AQI=","tags":{"x":-3}}`
	d := json.NewDecoder(bytes.NewReader([]byte(in)))
	d.UseNumber()
	var j any
	if err := d.Decode(&j); err != nil {
		t.Fatal(err)
	}
	v, err := FromJSON(f, schema.Named(65), j)
	if err != nil {
		t.Fatal(err)
	}
	c, err := New(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := c.Encode(schema.Named(65), v)
	if err != nil {
		t.Fatal(err)
	}
	back, err := c.Decode(schema.Named(65), b)
	if err != nil {
		t.Fatal(err)
	}
	out, _ := json.Marshal(ToJSON(f, schema.Named(65), back))
	var a, z any
	_ = json.Unmarshal([]byte(in), &a)
	_ = json.Unmarshal(out, &z)
	if ja, _ := json.Marshal(a); !bytes.Equal(ja, mustJSON(z)) {
		t.Fatalf("round trip:\n in %s\nout %s", in, out)
	}
	if _, err := FromJSON(f, schema.Named(65), map[string]any{"name": "a"}); err == nil {
		t.Fatal("a missing field was accepted")
	}
}

func mustJSON(v any) []byte { b, _ := json.Marshal(v); return b }

// parcelFacet has a type of each shape the JSON form distinguishes.
func parcelFacet(t *testing.T) *schema.Facet {
	t.Helper()
	name := func(n string) schema.Annotations {
		b, err := cbor.Encode(cbor.Map{{Key: "name", Value: n}})
		if err != nil {
			t.Fatal(err)
		}
		return schema.Annotations{"sparrow.http": b}
	}
	text := func(v string) cbor.Raw { b, _ := cbor.Encode(v); return b }
	cons, _ := cbor.Encode(cbor.Map{{Key: "min", Value: "0.5"}, {Key: "maxLength", Value: uint64(8)}, {Key: "format", Value: "email"}})
	f := &schema.Facet{Name: "acme.parcels", Version: "1.0.0",
		Sigils: []schema.Sigil{{ID: 64, Name: "Status.in_transit"}, {ID: 65, Name: "Status.delivered"}},
		Types: []schema.TypeDef{
			{Kind: schema.KindEnum, ID: 64, Name: "Status", Values: []uint64{64, 65}},
			{Kind: schema.KindStruct, ID: 65, Name: "Parcel",
				Annotations: schema.Annotations{"sparrow.doc": text("A parcel.")},
				Fields: []schema.Field{
					{Tag: 0, Name: "id", Type: schema.Named(schema.TypeUUID)},
					{Tag: 1, Name: "weight_grams", Type: schema.Named(schema.TypeUint), Annotations: name("weightGrams")},
					{Tag: 2, Name: "status", Type: schema.Named(64)},
					{Tag: 3, Name: "note", Type: schema.Named(schema.TypeString), Flags: schema.FieldOptional,
						Annotations: schema.Annotations{"sparrow.constraints": cons}},
					{Tag: 4, Name: "stops", Type: schema.MapOf(schema.Named(schema.TypeUint), schema.Named(schema.TypeString)), Flags: schema.FieldOptional},
					{Tag: 5, Name: "old", Type: schema.Named(schema.TypeString), Flags: schema.FieldRemoved},
					{Tag: 6, Name: "at", Type: schema.Named(schema.TypeTimestamp), Flags: schema.FieldOptional | schema.FieldDeprecated},
					{Tag: 7, Name: "extra", Type: schema.Named(schema.TypeDynamic), Flags: schema.FieldOptional},
				}},
			{Kind: schema.KindUnion, ID: 66, Name: "Event", Fields: []schema.Field{
				{Tag: 0, Name: "lost", Type: schema.Named(schema.TypeUnit)},
				{Tag: 1, Name: "moved", Type: schema.Named(65)},
			}},
		}}
	if err := f.Seal(); err != nil {
		t.Fatal(err)
	}
	return f
}

func decodeJSON(t *testing.T, s string) any {
	t.Helper()
	d := json.NewDecoder(bytes.NewReader([]byte(s)))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

// The forms the table reads besides the ones it writes
// (sparrow.bridges.json.json_form), and the form written back.
func TestJSONReadsAndWrites(t *testing.T) {
	f := parcelFacet(t)
	parcel := schema.Named(65)
	id := "01234567-89ab-cdef-0123-456789abcdef"
	for _, tc := range []struct{ name, in, out string }{
		{"written form", `{"id":"` + id + `","weight_grams":7,"status":"in_transit"}`,
			`{"id":"` + id + `","weight_grams":7,"status":"in_transit"}`},
		{"digit string, whole sigil name, upper-case uuid", `{"id":"01234567-89AB-CDEF-0123-456789ABCDEF","weight_grams":"18446744073709551615","status":"Status.delivered"}`,
			`{"id":"` + id + `","weight_grams":18446744073709551615,"status":"delivered"}`},
		{"timestamp with an offset", `{"id":"` + id + `","weight_grams":1,"status":"delivered","at":"2026-12-01T10:00:00.500+02:00"}`,
			`{"id":"` + id + `","weight_grams":1,"status":"delivered","at":"2026-12-01T08:00:00.5Z"}`},
		{"timestamp in seconds", `{"id":"` + id + `","weight_grams":1,"status":"delivered","at":1764576000}`,
			`{"id":"` + id + `","weight_grams":1,"status":"delivered","at":"2025-12-01T08:00:00Z"}`},
		{"pairs for a map with other keys, in key order", `{"id":"` + id + `","weight_grams":1,"status":"delivered","stops":[[2,"b"],[1,"a"]]}`,
			`{"id":"` + id + `","weight_grams":1,"status":"delivered","stops":[[1,"a"],[2,"b"]]}`},
		{"dynamic by type id, null for an absent optional", `{"id":"` + id + `","weight_grams":1,"status":"delivered","note":null,"extra":{"type":66,"value":{"lost":null}}}`,
			`{"id":"` + id + `","weight_grams":1,"status":"delivered","extra":{"type":66,"value":{"lost":null}}}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j := NewJSON(f, "")
			v, err := j.Read(parcel, decodeJSON(t, tc.in))
			if err != nil {
				t.Fatal(err)
			}
			c, err := New(f)
			if err != nil {
				t.Fatal(err)
			}
			b, err := c.Encode(parcel, v) // the read value is one the codec takes
			if err != nil {
				t.Fatal(err)
			}
			if v, err = c.Decode(parcel, b); err != nil {
				t.Fatal(err)
			}
			if got := string(mustJSON(j.Write(parcel, v))); got != canon(t, tc.out) {
				t.Fatalf("written\n got %s\nwant %s", got, canon(t, tc.out))
			}
		})
	}
}

func canon(t *testing.T, s string) string {
	t.Helper()
	b, err := json.Marshal(decodeJSON(t, s))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// A bad value is refused with the path to it
// (sparrow.bridges.json.json_reading).
func TestJSONRefusals(t *testing.T) {
	f := parcelFacet(t)
	id := `"01234567-89ab-cdef-0123-456789abcdef"`
	for _, tc := range []struct {
		name, typ, in, path string
	}{
		{"unknown member", "Parcel", `{"id":` + id + `,"weight_grams":1,"status":"delivered","colour":1}`, "$"},
		{"missing required field", "Parcel", `{"id":` + id + `,"status":"delivered"}`, "$"},
		{"other form", "Parcel", `{"id":` + id + `,"weight_grams":1.5,"status":"delivered"}`, "$.weight_grams"},
		{"negative uint", "Parcel", `{"id":` + id + `,"weight_grams":-1,"status":"delivered"}`, "$.weight_grams"},
		{"unknown enum name", "Parcel", `{"id":` + id + `,"weight_grams":1,"status":"lost"}`, "$.status"},
		{"short uuid", "Parcel", `{"id":"0123","weight_grams":1,"status":"delivered"}`, "$.id"},
		{"inside a map's pairs", "Parcel", `{"id":` + id + `,"weight_grams":1,"status":"delivered","stops":[[1,2]]}`, "$.stops[0][1]"},
		{"union with two members", "Event", `{"lost":null,"moved":{}}`, "$"},
		{"union with no members", "Event", `{}`, "$"},
		{"unknown variant", "Event", `{"gone":null}`, "$"},
		{"inside a variant", "Event", `{"moved":{"id":1}}`, "$.moved.id"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var ref schema.TypeRef
			for i := range f.Types {
				if f.Types[i].Name == tc.typ {
					ref = schema.Named(f.Types[i].ID)
				}
			}
			_, err := NewJSON(f, "").Read(ref, decodeJSON(t, tc.in))
			var je *JSONError
			if !errors.As(err, &je) || je.Path != tc.path {
				t.Fatalf("got %v, want a JSONError at %s", err, tc.path)
			}
		})
	}
}

// A field's JSON name is the one its annotation for the protocol gives
// (sparrow.bridges.json.json_name), and Sparrow's otherwise.
func TestJSONNames(t *testing.T) {
	f := parcelFacet(t)
	in := `{"id":"01234567-89ab-cdef-0123-456789abcdef","weightGrams":3,"status":"delivered"}`
	v, err := NewJSON(f, HTTPAnnotation).Read(schema.Named(65), decodeJSON(t, in))
	if err != nil {
		t.Fatal(err)
	}
	if got := string(mustJSON(NewJSON(f, HTTPAnnotation).Write(schema.Named(65), v))); got != canon(t, in) {
		t.Fatalf("http names: %s", got)
	}
	if _, err := NewJSON(f, JSONRPCAnnotation).Read(schema.Named(65), decodeJSON(t, in)); err == nil {
		t.Fatal("a name of another protocol was read")
	}
	if got := mustJSON(NewJSON(f, "").Write(schema.Named(65), v)); !bytes.Contains(got, []byte(`"weight_grams":3`)) {
		t.Fatalf("sparrow names: %s", got)
	}
}

// A struct leaves out tombstones and tags its schema doesn't know
// (sparrow.bridges.json.json_writing).
func TestJSONWriteLeavesOutWhatTheSchemaDoesNotKnow(t *testing.T) {
	f := parcelFacet(t)
	got := NewJSON(f, "").Write(schema.Named(65), Struct{1: uint64(2), 5: "gone", 99: "unknown"})
	if s := string(mustJSON(got)); s != `{"weight_grams":2}` {
		t.Fatal(s)
	}
	if got := NewJSON(f, "").Write(schema.Named(66), Union{Tag: 9}); got != nil {
		t.Fatalf("unknown variant: %v", got)
	}
}

func TestJSONSchema(t *testing.T) {
	f := parcelFacet(t)
	ref := func(td *schema.TypeDef) string { return "#/$defs/" + td.Name }
	j := NewJSON(f, HTTPAnnotation)
	got := string(mustJSON(j.Definition(f.Type(65), ref)))
	want := canon(t, `{
	  "type":"object","additionalProperties":false,"description":"A parcel.",
	  "required":["id","weightGrams","status"],
	  "properties":{
	    "id":{"type":"string","format":"uuid"},
	    "weightGrams":{"type":"integer","minimum":0},
	    "status":{"$ref":"#/$defs/Status"},
	    "note":{"type":"string","minimum":0.5,"maxLength":8,"format":"email"},
	    "stops":{"type":"array","items":{"type":"array","prefixItems":[{"type":"integer","minimum":0},{"type":"string"}],"minItems":2,"maxItems":2}},
	    "at":{"type":"string","format":"date-time","deprecated":true},
	    "extra":{"type":"object","required":["type","value"],"additionalProperties":false,"properties":{"type":{"type":"integer","minimum":0},"value":{}}}
	  }}`)
	if got != want {
		t.Fatalf("struct:\n got %s\nwant %s", got, want)
	}
	if got, want := string(mustJSON(j.Definition(f.Type(64), ref))), `{"enum":["in_transit","delivered"],"type":"string"}`; got != want {
		t.Fatalf("enum: %s", got)
	}
	got = string(mustJSON(j.Definition(f.Type(66), ref)))
	want = canon(t, `{"oneOf":[
	  {"type":"object","properties":{"lost":{"type":"null"}},"required":["lost"],"additionalProperties":false},
	  {"type":"object","properties":{"moved":{"$ref":"#/$defs/Parcel"}},"required":["moved"],"additionalProperties":false}]}`)
	if got != want {
		t.Fatalf("union:\n got %s\nwant %s", got, want)
	}
	opt := j.Schema(schema.Optional(schema.List(schema.Named(schema.TypeBytes))), ref)
	if got, want := string(mustJSON(opt)), `{"anyOf":[{"items":{"contentEncoding":"base64","type":"string"},"type":"array"},{"type":"null"}]}`; got != want {
		t.Fatalf("optional: %s", got)
	}
}

// A list or a map that is absent reads as empty, through an alias too, and the
// schema of the type doesn't require it (sparrow.bridges.json.json_absent_collection).
func TestJSONAbsentCollections(t *testing.T) {
	f := &schema.Facet{Name: "t", Version: "1.0.0", Types: []schema.TypeDef{
		{Kind: schema.KindAlias, ID: 64, Name: "Ids", Target: schema.List(schema.Named(schema.TypeString))},
		{Kind: schema.KindStruct, ID: 65, Name: "Watch", Fields: []schema.Field{
			{Tag: 0, Name: "ids", Type: schema.Named(64)},
			{Tag: 1, Name: "scores", Type: schema.MapOf(schema.Named(schema.TypeString), schema.Named(schema.TypeUint))},
			{Tag: 2, Name: "grid", Type: schema.MapOf(schema.Named(schema.TypeUint), schema.Named(schema.TypeString))},
			{Tag: 3, Name: "name", Type: schema.Named(schema.TypeString)},
		}},
	}}
	if err := f.Seal(); err != nil {
		t.Fatal(err)
	}
	j := NewJSON(f, "")
	got, err := j.Read(schema.Named(65), decodeJSON(t, `{"name":"a"}`))
	if err != nil {
		t.Fatal(err)
	}
	if out := string(mustJSON(j.Write(schema.Named(65), got))); out != `{"grid":[],"ids":[],"name":"a","scores":{}}` {
		t.Fatalf("read as %s", out)
	}
	c, err := New(f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Encode(schema.Named(65), got); err != nil {
		t.Fatalf("the empty collections don't encode: %v", err)
	}
	if _, err := j.Read(schema.Named(65), decodeJSON(t, `{"ids":["a"]}`)); err == nil || !strings.Contains(err.Error(), `needs "name"`) {
		t.Fatalf("an absent string field: %v", err)
	}
	ref := func(td *schema.TypeDef) string { return "#/$defs/" + td.Name }
	if got, want := string(mustJSON(j.Definition(f.Type(65), ref)["required"])), `["name"]`; got != want {
		t.Fatalf("required: %s", got)
	}
}
