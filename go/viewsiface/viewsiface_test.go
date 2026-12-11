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
	"github.com/aiviarium/sparrow/go/value"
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

// every is a view with every element, source, literal and condition the
// model has.
func every() *View {
	item := func(p ...uint64) Source { return Source{Tag: SourceItem, Item: p} }
	text := func(s string) Literal { return Literal{Tag: LiteralText, Text: s} }
	shown := &Condition{Tag: ConditionAll, All: []Condition{
		{Tag: ConditionHolds, Holds: Source{Tag: SourceState, State: StateRef{Name: "picked"}}},
		{Tag: ConditionNot, Not: &Condition{Tag: ConditionCompare, Compare: Comparison{Source: item(3), Op: OpLess, Value: Literal{Tag: LiteralInt, Int: -3}}}},
		{Tag: ConditionAny, Any: []Condition{}},
	}}
	display := Display{Path: []uint64{0}, Fields: [][]uint64{{0}, {1, 2}}, Latest: true, Key: []uint64{0, 1}, Remove: []uint64{2}, Each: []Element{
		El(Action{Command: Command{Call: &Call{Method: 1, Set: []Assign{{To: []uint64{0}, From: item(0)}}}, Label: "Cancel", Confirm: "Sure?"}}),
	}}
	link := ViewLink{Common: Common{ID: "open"}, View: "parcel", Label: "Open", Icon: "package", Emphasis: EmphasisQuiet, Menu: true, Present: PresentSheet,
		Input: &ViewInput{Type: 6, Set: []Assign{{To: []uint64{}, From: item(0)}}}}
	field := FormField{Path: []uint64{0}, Label: "Name", Help: "Its name", Control: ControlSlider, Placeholder: "n", State: "name", When: shown,
		Choices: []Choice{{Value: text("a"), Label: "A", Icon: "a-large-small"}}}
	things := Collection{Common: Common{ID: "things", When: shown}, Call: &Call{Method: 0}, Path: []uint64{0}, Key: []uint64{0, 1}, Remove: []uint64{1},
		Item: &Item{Title: []uint64{1}, Badges: [][]uint64{{2}, {3}}}, Columns: [][]uint64{{1}, {2}}, Layout: LayoutTable, Parent: []uint64{4}, Group: []uint64{5},
		Open: &link, Query: []uint64{0}, Page: &Paging{Token: []uint64{1}, Next: []uint64{2}}, Empty: "None", Select: &Selection{State: "picked", Many: true},
		Sort: []Sort{{Path: []uint64{1}, Label: "Name", Descending: true}}, Search: true, Density: DensityCompact,
		Actions:      []Element{El(Action{Command: Command{Call: &Call{Method: 1}, Emphasis: EmphasisDanger, Icon: "trash"}, Undo: &Call{Method: 2}})},
		Commands:     []Element{El(Divider{Label: "x"})},
		Bulk:         []Element{El(Action{Command: Command{Call: &Call{Method: 1}}})},
		GroupActions: []Element{},
		Each:         []Element{El(Text{Text: "each"})},
		Add:          &Form{Command: Command{Call: &Call{Method: 2}}, Fields: []FormField{field}, Steps: []Step{{Title: "One", Fields: []FormField{field}}}, Summary: "s", Submit: "Go"}}
	return &View{Title: "Parcels", Summary: "All of them", Icon: "package", Input: 6, Rest: "More", Width: WidthWide, Fill: true,
		State:   []State{{Name: "picked", Type: 6, Many: true, Initial: &Source{Tag: SourceValue, Value: text("p")}}},
		Actions: []Element{El(ViewLink{View: "new", URL: &Source{Tag: SourceInput, Input: []uint64{}}})},
		Body: []Element{
			El(Text{Text: "", Role: TextCaption}),
			El(Show{Call: &Call{Method: 0}, Display: &display}),
			El(Show{From: &Source{Tag: SourceState, State: StateRef{Name: "picked", Path: []uint64{1}}}, Display: &Display{Path: []uint64{}, Key: []uint64{}}}),
			El(Form{Command: Command{Call: &Call{Method: 2, Set: []Assign{
				{To: []uint64{1}, From: Source{Tag: SourceValue, Value: Literal{Tag: LiteralBool, Bool: true}}},
				{To: []uint64{2}, From: Source{Tag: SourceValue, Value: Literal{Tag: LiteralInt}}},
			}}, Result: &Display{}, Then: &link, Emphasis: EmphasisPrimary, Enabled: shown,
				Write: []Write{{State: "picked", From: &Source{Tag: SourceItem, Item: []uint64{}}}, {State: "picked"}}},
				Fields: []FormField{{Path: []uint64{3}, Options: &things}}, Load: &Call{Method: 1}, Initial: []Assign{{To: []uint64{1}, From: item(1)}}, Present: PresentDialog}),
			El(ViewLink{}),
			El(Section{Title: "More", Summary: "Others", Icon: "plus", Collapsed: true, Emphasis: EmphasisDanger, Actions: []Element{}, Body: []Element{El(Text{Text: "x"})}}),
			El(things),
			El(Record{Call: &Call{Method: 1}, Path: []uint64{0}, Item: &Item{Title: []uint64{0}}, Groups: []FieldGroup{{Title: "More", Fields: [][]uint64{{1}, {2}}, Columns: 2}},
				Actions: []Element{El(Action{Command: Command{Call: &Call{Method: 3}}})}}),
			El(Content{Call: &Call{Method: 4}, Path: []uint64{1}, MediaType: "text/markdown", Actions: []Element{El(ViewLink{View: "x"})}}),
			El(Metric{Call: &Call{Method: 5}, Path: []uint64{0}, Label: "Count", Of: []uint64{1}}),
			El(Notice{Tone: ToneCaution, Title: "Careful", Text: "It *is*.", Actions: []Element{}}),
			El(Tabs{Tabs: []Section{{Title: "One", Body: []Element{}}, {Title: "Two", Body: []Element{}}}, State: "tab"}),
			El(Embed{Web: "board", Height: 480, Fallback: []Element{El(Text{Text: "Open it in a client that runs code."})}}),
			El(Stack{Axis: AxisHorizontal, Wrap: true, Align: AlignCenter, Justify: JustifyBetween, Density: DensitySpacious, Body: []Element{}}),
			El(Grid{Columns: 3, Tile: WidthNarrow, Density: DensityRegular, Body: []Element{El(Metric{Label: "x"})}}),
			El(Card{Title: "c", Summary: "s", Icon: "box", Emphasis: EmphasisSecondary, Open: &link, Actions: []Element{}, Body: []Element{}}),
			El(Split{Panes: []Pane{{Title: "List", Width: WidthNarrow, Body: []Element{}}, {Common: Common{ID: "detail"}, Body: []Element{}}}}),
			El(Divider{}),
			El(Input{State: "picked", Label: "Pick", Help: "h", Control: ControlChoice, Options: &things, Choices: []Choice{}, Placeholder: "p",
				Min: &Literal{Tag: LiteralInt, Int: 1}, Max: &Literal{Tag: LiteralInt, Int: 9}, Step: &Literal{Tag: LiteralInt, Int: 2}}),
			El(Media{URL: item(7), MediaType: "image/png", Alt: "a parcel", Size: SizeBanner}),
			El(Icon{Name: "truck", Tone: TonePositive, Label: "On its way"}),
			El(Menu{Label: "More", Icon: "ellipsis", Emphasis: EmphasisQuiet, Items: []Element{El(Action{Command: Command{Call: &Call{Method: 1}}})}}),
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
	if len(got.Body) != int(ElementMenu)+1 {
		t.Fatalf("%d elements", len(got.Body))
	}
	for i := range want.Body {
		if !reflect.DeepEqual(got.Body[i], want.Body[i]) {
			t.Errorf("element %d: decoded\n%+v\nwant\n%+v", i, got.Body[i], want.Body[i])
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("decoded\n%+v\nwant\n%+v", got, want)
	}
	if again, _ := Encode(got); string(again) != string(raw) {
		t.Fatal("the encoding is not stable")
	}
}

// A view's stream yields views and patches, and the navigation stream
// navigations, each a value of its type.
func TestUpdatesAndNavigation(t *testing.T) {
	u := ViewUpdate{Tag: UpdatePatch, Patch: []Patch{
		{Tag: PatchInsert, Insert: Insert{Into: "list", Before: "b", Elements: []Element{El(Text{Text: "new"})}}},
		{Tag: PatchReplace, Replace: El(Text{Common: Common{ID: "a"}, Text: "x"})},
		{Tag: PatchRemove, Remove: "b"},
		{Tag: PatchSet, Set: SetState{Name: "picked", Value: &value.Dynamic{Type: schema.TypeString, Value: "n_7"}}},
		{Tag: PatchSet, Set: SetState{Name: "picked"}},
	}}
	raw, err := EncodeUpdate(u)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := DecodeUpdate(raw); err != nil || !reflect.DeepEqual(got, u) {
		t.Fatalf("decoded %+v %v", got, err)
	}
	n := Navigation{Nodes: []NavNode{{ID: "main", Facet: "acme.notes", Kind: NodeArea, Title: "Notes", Icon: "notebook", Summary: "s",
		Purpose: PurposeBrowse, Group: "Work", Order: -1, Open: &ViewLink{}, Opens: OpensKeep, Keywords: []string{"memo"}},
		{ID: "history", Kind: NodePage, In: &NodeRef{Node: "main", Facet: "acme.notes"}, For: &ThingKind{Kind: "note", Facet: "acme.notes"},
			Collection: &Collection{Call: &Call{Method: 0}}, Badge: &Badge{Call: Call{Method: 1}, Path: []uint64{0}},
			Files: []FileRoot{{Facet: &Source{Tag: SourceValue, Value: Literal{Tag: LiteralText, Text: "acme.files"}}, Path: &Source{Tag: SourceItem, Item: []uint64{}}, Label: "Files"}}},
	}}
	raw, err = EncodeNavigation(n)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := DecodeNavigation(raw); err != nil || !reflect.DeepEqual(got, n) {
		t.Fatalf("decoded %+v %v", got, err)
	}
}

// A renderer skips an element it doesn't know (sparrow.views.model.references.unknown_elements):
// it decodes with its tag, and it can't be encoded.
func TestUnknownElement(t *testing.T) {
	raw := []byte{0x87, 0xf6, 0xf6, 0xf6, 0xf6, 0xf6, 0xf6, 0x81, 0x82, 0x18, 0x63, 0x61, 'x'} // [null, null, null, null, null, null, [[99, "x"]]]
	v, err := Decode(raw)
	if err != nil || len(v.Body) != 1 || v.Body[0].Tag != 99 {
		t.Fatalf("%+v %v", v, err)
	}
	if _, err := Encode(v); err == nil {
		t.Fatal("encoded an element of a variant the interface doesn't have")
	}
}

func TestAuthored(t *testing.T) {
	ok, err := AuthoredAnnotation(map[string]*View{"": {Title: "Main"}, "parcel.detail": {Input: 6, Body: []Element{El(Text{Text: "x"})}}})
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
