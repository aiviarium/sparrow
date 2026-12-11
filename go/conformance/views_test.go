package conformance

import (
	"bytes"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// sameJSON fails unless got, written as JSON, is the JSON value want.
func sameJSON(t *testing.T, got any, want json.RawMessage) {
	t.Helper()
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var g, w any
	if json.Unmarshal(b, &g) != nil || json.Unmarshal(want, &w) != nil || !reflect.DeepEqual(g, w) {
		t.Fatalf("got %s\nwant %s", b, want)
	}
}

// callerOf is what a vector's caller may call of a facet.
func callerOf(t *testing.T, f *schema.Facet, level string) func(*schema.Method) bool {
	t.Helper()
	l, err := admin.ParseLevel(level)
	if err != nil {
		t.Fatal(err)
	}
	caller := hub.Actor{Principal: "user:ada"}
	grants := []admin.Grant{{Principal: caller.Principal, Target: f.Name, Level: l}}
	return func(m *schema.Method) bool {
		_, _, ok := hub.DecideByGrants(grants, caller, f.Name, m)
		return ok
	}
}

// views.derived: the view derived from a facet for a caller, the main view or
// a thing's by its name, and the names of the things' views.
func TestDerivedViews(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		f := decodeFacetField(t, v, "facet")
		allowed := callerOf(t, f, v.String("caller_level"))
		var view *viewsiface.View
		if name := v.String("view_name"); name == "" {
			view = viewsiface.Derive(f, slices.Sorted(maps.Keys(viewsiface.Authored(f.Annotations))), allowed)
		} else if view = viewsiface.DeriveThing(f, name, allowed); view == nil {
			t.Fatalf("no view %q", name)
		}
		var things []string
		v.Into("thing_views", &things)
		if got := viewsiface.ThingViews(f, allowed); !slices.Equal(got, things) {
			t.Errorf("the views of the things: %q, want %q", got, things)
		}
		raw, err := viewsiface.Encode(view)
		if err != nil {
			t.Fatal(err)
		}
		if want := v.Hex("view_cbor"); !bytes.Equal(raw, want) || !bytes.Equal(raw, v.CBOR("view")) {
			t.Fatalf("view %x\nwant %x", raw, want)
		}

		// The vector's JSON form is what the library writes for the view.
		views := viewsiface.Facet(22)
		codec, err := value.New(views)
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := codec.Decode(schema.Named(viewsiface.TypeView), raw)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, value.ToJSON(views, schema.Named(viewsiface.TypeView), decoded), v.Fields["view_json"])
	}, "derived_view")
}

// views.serving.hub_facet.which_view: a name that is no thing's view has no
// derived view.
func TestNoDerivedViews(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var cases []struct {
			Facet     json.RawMessage `json:"facet"`
			ViewNames []string        `json:"view_names"`
		}
		v.Into("cases", &cases)
		for _, c := range cases {
			raw, err := vectors.TJSONToCBOR(c.Facet)
			if err != nil {
				t.Fatal(err)
			}
			f, err := schema.DecodeFacet(raw)
			if err != nil {
				t.Fatal(err)
			}
			allowed := callerOf(t, f, v.String("caller_level"))
			for _, name := range c.ViewNames {
				if got := viewsiface.DeriveThing(f, name, allowed); got != nil {
					t.Errorf("%s: a view %q", f.Name, name)
				}
			}
		}
	}, "no_derived_view")
}

// views.rendering.watched: the display a watch is replayed through is a Display
// of the interface, and the library writes its JSON form as the vector does.
func TestWatchedDisplays(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		views := viewsiface.Facet(22)
		codec, err := value.New(views)
		if err != nil {
			t.Fatal(err)
		}
		display, err := codec.Decode(schema.Named(viewsiface.TypeDisplay), v.Hex("display_cbor"))
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, value.ToJSON(views, schema.Named(viewsiface.TypeDisplay), display), v.Fields["display_json"])
	}, "keyed_stream")
}

// views.serving.hub_facet.view_patch: what the hub sends for a view that
// changed from the one it sent last.
func TestViewPatches(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		old, err := viewsiface.Decode(v.Hex("old_cbor"))
		if err != nil {
			t.Fatal(err)
		}
		next, err := viewsiface.Decode(v.Hex("new_cbor"))
		if err != nil {
			t.Fatal(err)
		}
		u, changed := viewsiface.Changes(old, next)
		if !v.Has("update_cbor") || v.Fields["update_cbor"] == nil || string(v.Fields["update_cbor"]) == "null" {
			if changed {
				t.Fatalf("a change %+v, want none", u)
			}
			return
		}
		raw, err := viewsiface.EncodeUpdate(u)
		if err != nil || !changed || !bytes.Equal(raw, v.Hex("update_cbor")) {
			t.Fatalf("update %x (%v), want %s", raw, err, v.String("update_cbor"))
		}
	}, "view_patch")
}

// views.navigation: the navigation merged from the facets a vector lists,
// each authoring none.
func TestNavigations(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var facets []json.RawMessage
		v.Into("facets", &facets)
		var fs []viewsiface.NavFacet
		for _, x := range facets {
			raw, err := vectors.TJSONToCBOR(x)
			if err != nil {
				t.Fatal(err)
			}
			f, err := schema.DecodeFacet(raw)
			if err != nil {
				t.Fatal(err)
			}
			fs = append(fs, viewsiface.NavFacet{Facet: f, Allowed: callerOf(t, f, v.String("caller_level"))})
		}
		raw, err := viewsiface.EncodeNavigation(viewsiface.Merge(fs))
		if err != nil || !bytes.Equal(raw, v.Hex("navigation_cbor")) {
			t.Fatalf("navigation %x (%v)\nwant %s", raw, err, v.String("navigation_cbor"))
		}
	}, "navigation")
}

// annotationOf is the annotation a table row gives, as a facet holds it.
func annotationOf(key string, hex *string) schema.Annotations {
	ann := schema.Annotations{}
	if hex != nil {
		ann[key] = cbor.Raw(vectors.MustHex(*hex))
	}
	return ann
}

// views.descriptions: names in words, titles, constraints, examples and references.
func TestViewDescriptions(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct{ Name, Words string }
		v.Into("entries", &rows)
		for _, r := range rows {
			if got := viewsiface.NameInWords(r.Name); got != r.Words {
				t.Errorf("%q in words: %q, want %q", r.Name, got, r.Words)
			}
		}
	}, "name_in_words")

	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct {
			Name       string  `json:"name"`
			Annotation *string `json:"annotation_cbor"`
			Title      string  `json:"title"`
			Note       string  `json:"note"`
		}
		v.Into("entries", &rows)
		for _, r := range rows {
			if got := viewsiface.Title(annotationOf(viewsiface.AnnotationTitle, r.Annotation), r.Name); got != r.Title {
				t.Errorf("%s (%s): title %q, want %q", r.Name, r.Note, got, r.Title)
			}
		}
	}, "title_table")

	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct {
			Annotation  string          `json:"annotation_cbor"`
			Constraints json.RawMessage `json:"constraints"`
			Note        string          `json:"note"`
		}
		v.Into("entries", &rows)
		for _, r := range rows {
			t.Run(r.Note, func(t *testing.T) {
				sameJSON(t, viewsiface.ConstraintsOf(annotationOf(viewsiface.AnnotationConstraints, &r.Annotation)), r.Constraints)
			})
		}
	}, "constraints_table")

	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct {
			Annotation string          `json:"annotation_cbor"`
			Examples   json.RawMessage `json:"examples"`
			Note       string          `json:"note"`
		}
		v.Into("entries", &rows)
		for _, r := range rows {
			t.Run(r.Note, func(t *testing.T) {
				sameJSON(t, viewsiface.Examples(annotationOf(viewsiface.AnnotationExamples, &r.Annotation)), r.Examples)
			})
		}
	}, "examples_table")

	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct {
			Annotation string          `json:"annotation_cbor"`
			Refs       json.RawMessage `json:"refs"`
			Note       string          `json:"note"`
		}
		v.Into("entries", &rows)
		for _, r := range rows {
			t.Run(r.Note, func(t *testing.T) {
				sameJSON(t, viewsiface.RefsOf(annotationOf(viewsiface.AnnotationRef, &r.Annotation)), r.Refs)
			})
		}
	}, "ref_table")
}

// views.serving.annotation: the views a facet authors.
func TestAuthoredViews(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct {
			Annotation string   `json:"annotation_cbor"`
			Names      []string `json:"names"`
			Note       string   `json:"note"`
		}
		v.Into("entries", &rows)
		for _, r := range rows {
			got := slices.Sorted(maps.Keys(viewsiface.Authored(annotationOf(viewsiface.Annotation, &r.Annotation))))
			if !equalStrings(got, r.Names) {
				t.Errorf("%s: %q, want %q", r.Note, got, r.Names)
			}
		}
	}, "authored_views")
}

// text is a description annotation of text, as a facet holds it.
func text(t *testing.T, key, s string) schema.Annotations {
	t.Helper()
	b, err := cbor.Encode(s)
	if err != nil {
		t.Fatal(err)
	}
	return schema.Annotations{key: b}
}

// views.descriptions.roles: the roles of a struct's fields.
func TestFieldRoles(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct {
			Note   string `json:"note"`
			Fields []struct {
				Name       string  `json:"name"`
				Type       string  `json:"type"`
				Annotation *string `json:"annotation"`
			} `json:"fields"`
			Roles []*string `json:"roles"`
		}
		v.Into("entries", &rows)
		types := map[string]schema.TypeRef{"string": schema.Named(schema.TypeString), "uint": schema.Named(schema.TypeUint),
			"timestamp": schema.Named(schema.TypeTimestamp), "bool": schema.Named(schema.TypeBool), "tags": schema.List(schema.Named(schema.TypeString))}
		for _, r := range rows {
			td := &schema.TypeDef{Kind: schema.KindStruct}
			for i, f := range r.Fields {
				ann := schema.Annotations{}
				if f.Annotation != nil {
					ann = text(t, viewsiface.AnnotationRole, *f.Annotation)
				}
				td.Fields = append(td.Fields, schema.Field{Tag: uint64(i), Name: f.Name, Type: types[f.Type], Annotations: ann})
			}
			roles := viewsiface.Roles(map[uint64]*schema.TypeDef{}, td)
			for i, want := range r.Roles {
				got, ok := roles[uint64(i)]
				if (want == nil) == ok || (want != nil && string(got) != *want) {
					t.Errorf("%s: field %s has the role %q, want %v", r.Note, r.Fields[i].Name, got, want)
				}
			}
		}
	}, "role_table")
}

// views.descriptions.effects.effect: the effect of a method.
func TestMethodEffects(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct {
			Name       string  `json:"name"`
			Annotation *string `json:"annotation_cbor"`
			Effect     string  `json:"effect"`
		}
		v.Into("entries", &rows)
		for _, r := range rows {
			m := &schema.Method{Name: r.Name, Annotations: annotationOf(viewsiface.AnnotationEffect, r.Annotation)}
			if got := viewsiface.EffectOf(m); string(got) != r.Effect {
				t.Errorf("%s (%v): effect %q, want %q", r.Name, r.Annotation, got, r.Effect)
			}
		}
	}, "effect_table")
}

// views.descriptions: the tone, unit and media type of an annotation.
func TestMeanings(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		var rows []struct {
			Key        string  `json:"key"`
			Annotation string  `json:"annotation_cbor"`
			Value      *string `json:"value"`
			Note       string  `json:"note"`
		}
		v.Into("entries", &rows)
		read := map[string]func(schema.Annotations) string{viewsiface.AnnotationTone: viewsiface.ToneName,
			viewsiface.AnnotationUnit: viewsiface.Unit, viewsiface.AnnotationMediaType: viewsiface.MediaType}
		for _, r := range rows {
			want := ""
			if r.Value != nil {
				want = *r.Value
			}
			if got := read[r.Key](annotationOf(r.Key, &r.Annotation)); got != want {
				t.Errorf("%s: %q, want %q", r.Note, got, want)
			}
		}
	}, "meaning_table")
}
