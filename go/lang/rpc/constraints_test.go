package rpc_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

const constrained = shead + `
notes: service {
  create_note(
    @length(min = 1, max = 80) title: String,
    @items(max = 3) tags: List(String),
  ): call(Note)
}

Note: type {
  id: String
  @min(0) @max(100.5) score: Int
  @format(email) owner: String
  @format(host) server: String
  @format(multiline) notes: String
  slug: Slug
}

@pattern("[a-z]+") Slug = String
`

// The constraint annotations of std/types are written as sparrow.constraints,
// as the descriptions read them, and the JSON Schema of the bridges carries
// them as keywords (sparrow.language.apis.sparrow.descriptions.description_annotations).
func TestConstraintsReachTheJSONSchema(t *testing.T) {
	m, res := build(t, map[string]string{"index.spar": constrained})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	f := m.Facets[0].Def
	j := value.NewJSON(f, "")
	ref := func(td *schema.TypeDef) string { return td.Name }
	schemaOf := func(name string) map[string]any {
		for i := range f.Types {
			if f.Types[i].Name == name {
				// Through JSON text, so numbers compare as the document has them
				// and keys come in order.
				b, _ := json.Marshal(j.Definition(&f.Types[i], ref))
				var out map[string]any
				_ = json.Unmarshal(b, &out)
				return out
			}
		}
		t.Fatalf("no type %s", name)
		return nil
	}
	prop := func(typ, name string) map[string]any {
		return schemaOf(typ)["properties"].(map[string]any)[name].(map[string]any)
	}
	for _, tc := range []struct {
		got  map[string]any
		want string
	}{
		{prop("CreateNoteInput", "title"), `{"maxLength":80,"minLength":1,"type":"string"}`},
		{prop("CreateNoteInput", "tags"), `{"items":{"type":"string"},"maxItems":3,"type":"array"}`},
		{prop("Note", "score"), `{"maximum":100.5,"minimum":0,"type":"integer"}`},
		{prop("Note", "owner"), `{"format":"email","type":"string"}`},
		{prop("Note", "server"), `{"format":"hostname","type":"string"}`},
		{prop("Note", "notes"), `{"format":"multiline","type":"string"}`},
		{schemaOf("Slug"), `{"pattern":"[a-z]+","type":"string"}`},
	} {
		got, _ := json.Marshal(tc.got)
		if string(got) != tc.want {
			t.Errorf("got  %s\nwant %s", got, tc.want)
		}
	}

	// The annotation reads back the way a renderer reads it.
	var note *schema.TypeDef
	for i := range f.Types {
		if f.Types[i].Name == "Note" {
			note = &f.Types[i]
		}
	}
	c := viewsiface.ConstraintsOf(note.Fields[2].Annotations)
	if c == nil || c.Format == nil || *c.Format != "email" {
		t.Fatalf("ConstraintsOf: %+v", c)
	}
}

// A constraint on a type it doesn't bound, with no bound, or whose minimum is
// above its maximum is reported at the annotation
// (sparrow.language.data.types.constraints.constraint_types).
func TestMisplacedConstraints(t *testing.T) {
	for member, want := range map[string]string{
		"@items(max = 3) title: String":           "@items bounds a list or set, and title is a string",
		"@min(1) title: String":                   "@min bounds a number, and title is a string",
		"@length(max = 3) count: Int":             "@length bounds a String, and count is a int",
		"@length() title: String":                 "@length has no bound",
		"@length(min = 5, max = 2) title: String": "@length has a minimum above its maximum",
		"@min(5) @max(2) count: Int":              "@min is above @max on count",
		"@pattern(\"(\") title: String":           "@pattern holds no I-Regexp",
		"@format(phone) title: String":            "@format is email, uri, date, time, password, multiline, host or hex",
		"@format(email) data: Bytes":              "@format on Bytes is password, multiline or hex",
	} {
		src := shead + "x: service {\n  a(t: T): call\n}\nT: type {\n  " + member + "\n}\n"
		_, res := build(t, map[string]string{"index.spar": src})
		if got := diags(res); !strings.Contains(got, want) {
			t.Errorf("%s:\ngot  %q\nwant %q", member, got, want)
		}
	}
}
