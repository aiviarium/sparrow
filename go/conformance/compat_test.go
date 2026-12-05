package conformance

import (
	"encoding/hex"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/compat"
	"github.com/aiviarium/sparrow/go/hub"
	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/schema"
)

// compat.json: the release manifest, the check, its messages and the
// finding of facets by name and range (specs: sparrow/spec/compat.heron).

func TestCompatAnnotationName(t *testing.T) {
	if compat.InterfacesAnnotation != hub.InterfacesAnnotation {
		t.Fatalf("compat reads %q, the hub writes %q", compat.InterfacesAnnotation, hub.InterfacesAnnotation)
	}
}

func problemsOf(t *testing.T, v vectors.Vector, k string) []compat.Problem {
	t.Helper()
	ps := []compat.Problem{}
	v.Into(k, &ps)
	return ps
}

func mapOf(v vectors.Vector, k string) map[string]string {
	m := map[string]string{}
	v.Into(k, &m)
	return m
}

func TestCompatManifest(t *testing.T) {
	each(t, "compat.json", func(t *testing.T, v vectors.Vector) {
		m, err := compat.ParseManifest([]byte(v.String("input")))
		if !v.Bool("expected_valid") {
			var me *compat.ManifestError
			if err == nil {
				t.Fatalf("accepted %s", v.String("input"))
			}
			if !asManifestError(err, &me) || me.Field != v.String("error_field") {
				t.Fatalf("error %v, want field %q", err, v.String("error_field"))
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		want, _ := json.Marshal(v.Fields["manifest"])
		got, _ := json.Marshal(m)
		var a, b any
		_ = json.Unmarshal(want, &a)
		_ = json.Unmarshal(got, &b)
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("manifest %s, want %s", got, want)
		}
	}, "manifest")
}

func asManifestError(err error, out **compat.ManifestError) bool {
	me, ok := err.(*compat.ManifestError)
	*out = me
	return ok
}

func TestCompatCheck(t *testing.T) {
	each(t, "compat.json", func(t *testing.T, v vectors.Vector) {
		got := compat.Check(mapOf(v, "requires"), mapOf(v, "provides"))
		if got == nil {
			got = []compat.Problem{}
		}
		if want := problemsOf(t, v, "problems"); !reflect.DeepEqual(got, want) {
			t.Fatalf("problems\n got %+v\nwant %+v", got, want)
		}
	}, "check")
}

func TestCompatMessages(t *testing.T) {
	each(t, "compat.json", func(t *testing.T, v vectors.Vector) {
		self := compat.Self{Name: v.String("component"), Version: v.String("version")}
		p := compat.Problem{Contract: v.String("contract"), Kind: compat.Kind(v.String("kind")), Have: v.String("have"), Want: v.String("want")}
		p.Severity = compat.SeverityOf(p.Kind)
		if got := compat.Message(self, p, v.String("provider")); got != v.String("message") {
			t.Fatalf("message %q, want %q", got, v.String("message"))
		}
	}, "message")
	each(t, "compat.json", func(t *testing.T, v vectors.Vector) {
		var versions, offered []uint64
		v.Into("versions", &versions)
		v.Into("offered", &offered)
		self := compat.Self{Name: v.String("component"), Version: v.String("version")}
		if got := compat.ProtocolMessage(self, versions, offered); got != v.String("message") {
			t.Fatalf("message %q, want %q", got, v.String("message"))
		}
	}, "protocol-message")
	each(t, "compat.json", func(t *testing.T, v vectors.Vector) {
		self := compat.Self{Name: v.String("component"), Version: v.String("version")}
		if got := compat.HostAPIMessage(self, v.String("min"), v.String("have")); got != v.String("message") {
			t.Fatalf("message %q, want %q", got, v.String("message"))
		}
	}, "host-api-message")
}

// annotated returns a schema whose sparrow.interfaces annotation is the
// vector's CBOR.
func annotated(t *testing.T, v vectors.Vector, facets []schema.Facet) *schema.Schema {
	t.Helper()
	s := &schema.Schema{Format: 2, Name: "test", Version: "1.0.0", Facets: facets, Annotations: schema.Annotations{}}
	if v.Has("annotation_cbor") {
		raw := vectors.MustHex(v.String("annotation_cbor"))
		if _, err := cbor.Canonical(raw, cbor.Options{}); err != nil {
			t.Fatalf("annotation is not canonical CBOR: %v", err)
		}
		s.Annotations[compat.InterfacesAnnotation] = cbor.Raw(raw)
	}
	return s
}

func TestCompatProvides(t *testing.T) {
	each(t, "compat.json", func(t *testing.T, v vectors.Vector) {
		s := annotated(t, v, nil)
		got := compat.ProvidesFromSchema(s)
		if want := mapOf(v, "provides"); !reflect.DeepEqual(got, want) {
			t.Fatalf("provides %v, want %v", got, want)
		}
	}, "provides")
}

func TestCompatFacets(t *testing.T) {
	each(t, "compat.json", func(t *testing.T, v vectors.Vector) {
		var fs []struct {
			ID         uint64 `json:"id"`
			Implements string `json:"implements"`
		}
		v.Into("facets", &fs)
		var facets []schema.Facet
		for _, f := range fs {
			h, _ := hex.DecodeString(f.Implements)
			facets = append(facets, schema.Facet{ID: f.ID, Name: "acme.anything", Version: "1.0.0", Implements: h})
		}
		var kn []struct{ Hash, Name, Version string }
		v.Into("known", &kn)
		var known []compat.KnownDocument
		for _, k := range kn {
			h, _ := hex.DecodeString(k.Hash)
			known = append(known, compat.KnownDocument{Hash: h, Name: k.Name, Version: k.Version})
		}
		res, err := compat.FacetsImplementing(annotated(t, v, facets), v.String("wants"), v.String("range"), known)
		if err != nil {
			t.Fatal(err)
		}
		ids := []int{}
		for _, m := range res.Matches {
			ids = append(ids, int(m.ID))
		}
		var want []int
		v.Into("matches", &want)
		if want == nil {
			want = []int{}
		}
		if !reflect.DeepEqual(ids, want) {
			t.Fatalf("matches %v, want %v", ids, want)
		}
		gotP := res.Problems
		if gotP == nil {
			gotP = []compat.Problem{}
		}
		if wp := problemsOf(t, v, "problems"); !reflect.DeepEqual(gotP, wp) {
			t.Fatalf("problems\n got %+v\nwant %+v", gotP, wp)
		}
	}, "facets")
}
