package viewsiface

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/assets"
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
}

// every is a view with every element, source and literal the model has.
func every() *View {
	item := Display{Path: []uint64{0}, Fields: [][]uint64{{0}, {1, 2}}, Latest: true, Key: []uint64{0, 1}, Remove: []uint64{2}, Each: []Element{
		{Tag: ElementAction, Action: Action{Call: Call{Method: 1, Set: []Assign{{To: []uint64{0}, From: Source{Tag: SourceItem, Path: []uint64{0}}}}}, Label: "Cancel", Confirm: "Sure?"}},
	}}
	link := ViewLink{View: "parcel", Label: "Open", Icon: "package", Input: &ViewInput{Type: 6, Set: []Assign{{To: []uint64{}, From: Source{Tag: SourceItem, Path: []uint64{0}}}}}}
	things := Collection{Call: &Call{Method: 0}, Path: []uint64{0}, Key: []uint64{0, 1}, Remove: []uint64{1}, Item: &Item{Title: []uint64{1}, Badges: [][]uint64{{2}, {3}}},
		Columns: [][]uint64{{1}, {2}}, Layout: LayoutTable, Parent: []uint64{4}, Group: []uint64{5}, Open: &link, Query: []uint64{0}, Page: &Paging{Token: []uint64{1}, Next: []uint64{2}}, Empty: "None",
		Actions: []Element{{Tag: ElementAction, Action: Action{Call: Call{Method: 1}, Intent: IntentDestructive, Icon: "trash"}}},
		Add:     &Form{Action: Action{Call: Call{Method: 2}}, Fields: []FormField{{Path: []uint64{0}, Label: "Name", Help: "Its name", Control: ControlMultiline}}}}
	jobs := Source{Tag: SourceValue, Value: Literal{Tag: LiteralText, Text: "acme.jobs"}}
	return &View{Title: "Parcels", Summary: "All of them", Icon: "package", Input: 6, Rest: "More",
		Actions: []Element{{Tag: ElementLink, Link: ViewLink{View: "new"}}},
		Body: []Element{
			{Tag: ElementText, Text: ""},
			{Tag: ElementShow, Show: Show{Call: &Call{Method: 0}, Display: &item}},
			{Tag: ElementShow, Show: Show{Display: &Display{Path: []uint64{}, Key: []uint64{}}}},
			{Tag: ElementForm, Form: Form{Action: Action{Call: Call{Method: 2, Set: []Assign{
				{To: []uint64{}, From: Source{Tag: SourceInput, Path: []uint64{}}},
				{To: []uint64{1}, From: Source{Tag: SourceValue, Value: Literal{Tag: LiteralBool, Bool: true}}},
				{To: []uint64{2}, From: Source{Tag: SourceValue, Value: Literal{Tag: LiteralInt, Int: -3}}},
				{To: []uint64{3}, From: Source{Tag: SourceValue, Value: Literal{Tag: LiteralText, Text: "IN_TRANSIT"}}},
			}}, Result: &Display{}, Then: &link, Intent: IntentPrimary},
				Fields: []FormField{{Path: []uint64{3}, Options: &things}}, Load: &Call{Method: 1}, Initial: []Assign{{To: []uint64{1}, From: Source{Tag: SourceItem, Path: []uint64{1}}}}}},
			{Tag: ElementLink, Link: ViewLink{}},
			{Tag: ElementLink, Link: ViewLink{View: "job", Facet: &jobs, Input: &ViewInput{Set: []Assign{{To: []uint64{}, From: Source{Tag: SourceInput, Path: []uint64{0}}}}}}},
			{Tag: ElementForm, Form: Form{Action: Action{Call: Call{Method: 6}}, Fields: []FormField{{Path: []uint64{0}, Control: ControlHex}}}},
			{Tag: ElementSection, Section: Section{Title: "More", Summary: "Others", Icon: "plus", Collapsed: true, Body: []Element{{Tag: ElementText, Text: "x"}}}},
			{Tag: ElementCollection, Collection: things},
			{Tag: ElementRecord, Record: Record{Call: &Call{Method: 1}, Path: []uint64{0}, Item: &Item{Title: []uint64{0}}, Groups: []FieldGroup{{Title: "More", Fields: [][]uint64{{1}, {2}}}},
				Actions: []Element{{Tag: ElementAction, Action: Action{Call: Call{Method: 3}}}}}},
			{Tag: ElementContent, Content: Content{Call: &Call{Method: 4}, Path: []uint64{1}, MediaType: "text/markdown", Actions: []Element{{Tag: ElementLink, Link: ViewLink{View: "x"}}}}},
			{Tag: ElementMetric, Metric: Metric{Call: &Call{Method: 5}, Path: []uint64{0}, Label: "Count", Of: []uint64{1}}},
			{Tag: ElementNotice, Notice: Notice{Tone: ToneCaution, Title: "Careful", Text: "It *is*."}},
			{Tag: ElementTabs, Tabs: []Section{{Title: "One", Body: []Element{}}, {Title: "Two", Body: []Element{}}}},
			{Tag: ElementEmbed, Embed: Embed{Web: "board", Height: 480, Fallback: []Element{{Tag: ElementText, Text: "Open it in a client that runs code."}}}},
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
	want := every()
	for i := range want.Body {
		if !reflect.DeepEqual(got.Body[i], want.Body[i]) {
			t.Errorf("element %d: decoded\n%+v\nwant\n%+v", i, got.Body[i], want.Body[i])
		}
	}
	if !reflect.DeepEqual(got.Actions, want.Actions) || got.Title != want.Title || got.Summary != want.Summary || got.Icon != want.Icon || got.Input != want.Input || got.Rest != want.Rest {
		t.Fatalf("decoded\n%+v\nwant\n%+v", got, want)
	}
	if again, _ := Encode(got); string(again) != string(raw) {
		t.Fatal("the encoding is not stable")
	}
}

// A renderer skips an element it doesn't know (sparrow.views.model.references.unknown_elements):
// it decodes with its tag, and it can't be encoded.
func TestUnknownElement(t *testing.T) {
	raw := []byte{0x86, 0xf6, 0xf6, 0xf6, 0xf6, 0xf6, 0x81, 0x82, 0x18, 0x63, 0x61, 'x'} // [null, null, null, null, null, [[99, "x"]]]
	v, err := Decode(raw)
	if err != nil || len(v.Body) != 1 || v.Body[0].Tag != 99 {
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

// TestCodeAssets: a manifest's code assets are its web assets of the media
// type and a name, the first of each name, and its modules with the hosts
// their meta lists (sparrow.views.code).
func TestCodeAssets(t *testing.T) {
	meta := cbor.AppendText(cbor.AppendMapHead(nil, 2), "acme")
	meta = cbor.AppendText(meta, "x")
	meta = cbor.AppendText(meta, "hosts")
	meta = cbor.AppendText(cbor.AppendArrayHead(meta, 1), "vscode")
	web := func(name, media string) assets.Entry {
		return assets.Entry{Hash: []byte{1}, Kind: WebKind, MediaType: media, Size: 1, Name: name}
	}
	m := &assets.Manifest{Assets: []assets.Entry{
		web("board", WebMediaType), web("board", WebMediaType), web("", WebMediaType), web("plain", "text/plain"),
		{Hash: []byte{1}, Kind: ModuleKind, MediaType: ModuleMedia, Size: 1, Meta: meta},
		{Hash: []byte{1}, Kind: ModuleKind, MediaType: ModuleMedia, Size: 1},
	}}
	got := CodeAssets(m)
	if len(got) != 3 || got[0].Name != "board" || got[1].Kind != ModuleKind || !slices.Equal(got[1].Hosts, []string{"vscode"}) || got[2].Hosts != nil {
		t.Fatalf("CodeAssets = %+v", got)
	}
}
