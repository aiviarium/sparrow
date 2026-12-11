package rpc_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

const meant = shead + `
notes: service {
  @effect(delete)
  clear(): call
  get(id: NoteId): call(Note)
  outcome(): call(Outcome)
}

NoteId = String

Level: enum {
  @icon("check") @tone(positive) ok: Self
  @tone(critical) failed: Self
  plain: Self
}

Outcome: union {
  @tone(caution) @icon("triangle-alert") warned: String
  done: Done
  @ref(facet = "acme.jobs", view = "job") job: String
}

Done: type {}

@icon("notebook") Note: type {
  id: NoteId
  @role(title) heading: String
  name: String
  @unit("By") size: Int
  @media_type("text/markdown") text: String
  @role(status) level: Level
  age: Seconds
  @ref(facet = "acme.users", view = "user") owner: String
  job: JobId
  watchers: List(Member)
}

@ref(facet = "acme.users", view = "user", prefix = "user:")
@ref(facet = "acme.groups", view = "group", prefix = "group:")
Member = String

@role(parent) @unit("s") Seconds = Int

@ref(facet = "acme.jobs", view = "job")
JobId = Uuid
`

// The meaning annotations are written as the annotations the descriptions read,
// and a field's role is read as the descriptions say
// (sparrow.language.data.types.meanings, sparrow.views.descriptions).
func TestMeaningsAreWritten(t *testing.T) {
	m, res := build(t, map[string]string{"index.spar": meant})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	f := m.Facets[0].Def
	idx := f.TypeIndex()
	note := idx[sparrowType(t, m.Facets[0], "Note").ID]
	field := func(name string) schema.Field {
		for _, x := range note.Fields {
			if x.Name == name {
				return x
			}
		}
		t.Fatalf("no field %s", name)
		return schema.Field{}
	}
	if got := viewsiface.IconName(note.Annotations); got != "notebook" {
		t.Errorf("the icon of Note: %q", got)
	}
	if got, want := viewsiface.Unit(field("size").Annotations), "By"; got != want {
		t.Errorf("unit %q, want %q", got, want)
	}
	if got, want := viewsiface.MediaType(field("text").Annotations), "text/markdown"; got != want {
		t.Errorf("media type %q, want %q", got, want)
	}
	// heading has the role title by its annotation, so name, which the table gives it, has none.
	roles := viewsiface.Roles(idx, note)
	for name, want := range map[string]viewsiface.Role{"id": viewsiface.RoleID, "heading": viewsiface.RoleTitle, "level": "status"} {
		if got := roles[field(name).Tag]; got != want {
			t.Errorf("role of %s: %q, want %q", name, got, want)
		}
	}
	if _, ok := roles[field("name").Tag]; ok {
		t.Error("name takes the role title the heading has already")
	}
	var clear *schema.Method
	for i := range f.Services[0].Methods {
		if f.Services[0].Methods[i].Name == "clear" {
			clear = &f.Services[0].Methods[i]
		}
	}
	if got := viewsiface.EffectOf(clear); got != viewsiface.EffectDelete {
		t.Errorf("effect %q", got)
	}
	outcome := idx[sparrowType(t, m.Facets[0], "Outcome").ID]
	// Tones and icons of the values of an enum and of a union's variants.
	level := idx[sparrowType(t, m.Facets[0], "Level").ID]
	got := map[string]string{}
	for _, id := range level.Values {
		sg := f.Sigil(id)
		got[sg.Name] = viewsiface.ToneName(sg.Annotations) + "/" + viewsiface.IconName(sg.Annotations)
	}
	want := map[string]string{"Level.ok": "positive/check", "Level.failed": "critical/", "Level.plain": "/"}
	for k, w := range want {
		if got[k] != w {
			t.Errorf("%s: %q, want %q", k, got[k], w)
		}
	}
	if v := outcome.Fields[0]; viewsiface.ToneName(v.Annotations) != "caution" || viewsiface.IconName(v.Annotations) != "triangle-alert" {
		t.Errorf("the variant warned: %v", v.Annotations)
	}
	// A key of another facet's thing carries its reference, on a field, a variant or its alias, and
	// several refs, each with its prefix, in the order they are written.
	if got := viewsiface.RefsOf(field("owner").Annotations); len(got) != 1 || got[0] != (viewsiface.Ref{Facet: "acme.users", View: "user"}) {
		t.Errorf("the ref of owner: %+v", got)
	}
	if got := viewsiface.RefsOf(idx[sparrowType(t, m.Facets[0], "JobId").ID].Annotations); len(got) != 1 || got[0].Facet != "acme.jobs" {
		t.Errorf("the ref of JobId: %+v", got)
	}
	if got := viewsiface.RefsOf(outcome.Fields[2].Annotations); len(got) != 1 || got[0].View != "job" {
		t.Errorf("the ref of the variant job: %+v", got)
	}
	want2 := []viewsiface.Ref{{Facet: "acme.users", View: "user", Prefix: "user:"}, {Facet: "acme.groups", View: "group", Prefix: "group:"}}
	if got := viewsiface.RefsOf(idx[sparrowType(t, m.Facets[0], "Member").ID].Annotations); !slices.Equal(got, want2) {
		t.Errorf("the refs of Member: %+v", got)
	}
	// An alias carries its role, which a field of it takes.
	if got := viewsiface.Unit(idx[sparrowType(t, m.Facets[0], "Seconds").ID].Annotations); got != "s" {
		t.Errorf("unit of Seconds: %q", got)
	}
}

// A meaning on what can't carry it is reported at the annotation
// (sparrow.language.data.types.meanings.meaning_checked).
func TestMisplacedMeanings(t *testing.T) {
	for member, want := range map[string]string{
		"@role(created) name: String":                                         "@role(created) is the role of a timestamp, and name is a string",
		"@role(id) flag: Bool":                                                "@role(id) is the role of a string, an integer or a uuid, and flag is a bool",
		"@role(ruler) name: String":                                           "ruler",
		"@unit(\"By\") name: String":                                          "@unit(\"By\") is the unit of a number, and name is a string",
		"@media_type(\"markdown\") a: String":                                 "@media_type(\"markdown\") holds no media type of the form type/subtype",
		"@role(tag) tags: List(String)":                                       "",
		"@role(progress) done: Int":                                           "",
		"@media_type(\"image/png\") a: Bytes":                                 "",
		"@ref(facet = \"acme.jobs\", view = \"job\") at: Timestamp":           "is on a key, a String, an integer or a Uuid, or a list of one, and at is a timestamp",
		"@ref(facet = \"Acme\", view = \"job\") a: String":                    "names no facet",
		"@ref(facet = \"acme.jobs\", view = \"Job\") a: String":               "names no view",
		"@ref(facet = \"acme.jobs\", view = \"job\") a: List(Uuid)":           "",
		"@ref(facet = \"acme.jobs\", view = \"job\", prefix = \"j:\") a: Int": "has a prefix, which is for a String",
		"@ref(facet = \"acme.jobs\", view = \"job\") @ref(facet = \"acme.users\", view = \"user\") a: String": "follows a @ref with no prefix",
	} {
		src := shead + "x: service {\n  a(t: T): call\n}\nT: type {\n  " + member + "\n}\n"
		_, res := build(t, map[string]string{"index.spar": src})
		got := diags(res)
		if want == "" {
			if res.Diags.HasErrors() {
				t.Errorf("%s:\n%s", member, got)
			}
			continue
		}
		if !strings.Contains(got, want) {
			t.Errorf("%s:\ngot  %q\nwant %q", member, got, want)
		}
	}
	for src, want := range map[string]string{
		"@effect(explode)\n  a(): call": "explode",
	} {
		_, res := build(t, map[string]string{"index.spar": shead + "x: service {\n  " + src + "\n}\n"})
		if got := diags(res); !strings.Contains(got, want) {
			t.Errorf("%s:\ngot %q", src, got)
		}
	}
	for src, want := range map[string]string{"@tone(loud) a: Self": "loud", "@tone(\"loud\") a: Self": "not a value of Tone"} {
		_, res := build(t, map[string]string{"index.spar": shead + "L: enum {\n  " + src + "\n}\n"})
		if got := diags(res); !strings.Contains(got, want) {
			t.Errorf("%s: %q", src, got)
		}
	}
}
