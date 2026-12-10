package viewsiface

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
)

func TestFacetImplementsInterface(t *testing.T) {
	f := Facet(20)
	if err := f.Validate(); err != nil {
		t.Fatal(err)
	}
	if err := schema.VerifyImplements(f, Interface()); err != nil {
		t.Fatal(err)
	}
	if !Implements(f) || Implements(&schema.Facet{}) {
		t.Fatal("Implements")
	}
	// A facet that claims 1.0.0 (the hash its vectors gave) still serves its own views.
	if !Implements(&schema.Facet{Implements: []byte(hash10)}) {
		t.Fatal("Implements misses sparrow.views 1.0.0")
	}
}

// every is a view with every element, source and literal the model has.
func every() *View {
	item := Display{Path: []uint64{0}, Fields: [][]uint64{{0}, {1, 2}}, Latest: true, Key: []uint64{0, 1}, Remove: []uint64{2}, Each: []Element{
		{Tag: ElementAction, Form: Form{Call: Call{Method: 1, Set: []Assign{{To: []uint64{0}, From: Source{Tag: SourceItem, Path: []uint64{0}}}}}, Label: "Cancel", Confirm: "Sure?"}},
	}}
	return &View{Title: "Parcels", Input: 6, Body: []Element{
		{Tag: ElementText, Text: ""},
		{Tag: ElementShow, Show: Show{Call: &Call{Method: 0}, Display: &item}},
		{Tag: ElementShow, Show: Show{Display: &Display{Path: []uint64{}, Key: []uint64{}}}},
		{Tag: ElementForm, Form: Form{Call: Call{Method: 2, Set: []Assign{
			{To: []uint64{}, From: Source{Tag: SourceInput, Path: []uint64{}}},
			{To: []uint64{1}, From: Source{Tag: SourceValue, Value: Literal{Tag: LiteralBool, Bool: true}}},
			{To: []uint64{2}, From: Source{Tag: SourceValue, Value: Literal{Tag: LiteralInt, Int: -3}}},
			{To: []uint64{3}, From: Source{Tag: SourceValue, Value: Literal{Tag: LiteralText, Text: "IN_TRANSIT"}}},
		}}, Result: &Display{}, Then: &ViewLink{View: "parcel", Label: "Open", Input: &ViewInput{Type: 6, Set: []Assign{{To: []uint64{}, From: Source{Tag: SourceItem, Path: []uint64{0}}}}}}}},
		{Tag: ElementLink, Link: ViewLink{}},
		{Tag: ElementGroup, Group: Group{Title: "More", Body: []Element{{Tag: ElementText, Text: "x"}}}},
	}}
}

func TestViewRoundTrip(t *testing.T) {
	raw, err := Encode(every())
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(raw)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, every()) {
		t.Fatalf("decoded\n%+v\nwant\n%+v", got, every())
	}
	if again, _ := Encode(got); string(again) != string(raw) {
		t.Fatal("the encoding is not stable")
	}
}

// A renderer skips an element it doesn't know (sparrow.views.model.references.unknown_elements):
// it decodes with its tag, and it can't be encoded.
func TestUnknownElement(t *testing.T) {
	raw := []byte{0x83, 0xf6, 0xf6, 0x81, 0x82, 0x09, 0x61, 'x'} // [null, null, [[9, "x"]]]
	v, err := Decode(raw)
	if err != nil || len(v.Body) != 1 || v.Body[0].Tag != 9 {
		t.Fatalf("%+v %v", v, err)
	}
	if _, err := Encode(v); err == nil {
		t.Fatal("encoded an element of a variant the interface doesn't have")
	}
}

func TestAuthored(t *testing.T) {
	ok, err := AuthoredAnnotation(map[string]*View{"": {Title: "Main"}, "parcel.detail": {Input: 6, Body: []Element{{Tag: ElementText, Text: "x"}}}})
	if err != nil {
		t.Fatal(err)
	}
	good, _ := Encode(&View{})
	badView := cbor.AppendText(cbor.AppendMapHead(nil, 1), "a")
	badView = append(badView, 0xf6) // not a View
	for _, c := range []struct {
		name string
		raw  cbor.Raw
		want []string
	}{
		{"views by name", ok, []string{"", "parcel.detail"}},
		{"no views", cbor.AppendMapHead(nil, 0), []string{}},
		{"a provider's name", cbor.AppendText(nil, "acme.docs.views"), nil},
		{"absent", nil, nil},
		{"a value that is no view", badView, nil},
		{"a name outside the grammar", append(cbor.AppendText(cbor.AppendMapHead(nil, 1), "Main"), good...), nil},
		{"over 64 KiB", cbor.AppendText(nil, strings.Repeat("x", maxAuthored)), nil},
	} {
		var ann schema.Annotations
		if c.raw != nil {
			ann = schema.Annotations{Annotation: c.raw}
		}
		got := Authored(ann)
		if (got == nil) != (c.want == nil) || !slices.Equal(slices.Sorted(maps.Keys(got)), c.want) && c.want != nil {
			t.Errorf("%s: authored %v, want %v", c.name, slices.Sorted(maps.Keys(got)), c.want)
		}
	}
	if got := Authored(schema.Annotations{Annotation: ok}); string(got["parcel.detail"]) == "" {
		t.Error("an authored view keeps its encoding")
	}
}
