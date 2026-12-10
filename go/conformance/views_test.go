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

// views.derived.cases: the main view derived from a facet for a caller.
func TestDerivedViews(t *testing.T) {
	each(t, "views.json", func(t *testing.T, v vectors.Vector) {
		f := decodeFacetField(t, v, "facet")
		level, err := admin.ParseLevel(v.String("caller_level"))
		if err != nil {
			t.Fatal(err)
		}
		caller := hub.Actor{Principal: "user:ada"}
		grants := []admin.Grant{{Principal: caller.Principal, Target: f.Name, Level: level}}
		allowed := func(m *schema.Method) bool {
			_, _, ok := hub.DecideByGrants(grants, caller, f.Name, m)
			return ok
		}
		view := viewsiface.Derive(f, slices.Sorted(maps.Keys(viewsiface.Authored(f.Annotations))), allowed)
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

// annotationOf is the annotation a table row gives, as a facet holds it.
func annotationOf(key string, hex *string) schema.Annotations {
	ann := schema.Annotations{}
	if hex != nil {
		ann[key] = cbor.Raw(vectors.MustHex(*hex))
	}
	return ann
}

// views.descriptions: names in words, titles, constraints and examples.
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
