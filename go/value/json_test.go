package value

import (
	"bytes"
	"encoding/json"
	"testing"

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
