package viewsiface

import (
	"reflect"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
)

// machines is a facet acme.machines that lists machines a page at a time by a
// cursor of bytes, makes, gets and deletes one, the delete for managers only,
// and probes a host.
func machines() *schema.Facet {
	named, opt := schema.Named, schema.FieldOptional
	field := func(tag uint64, name string, t schema.TypeRef, flags uint64) schema.Field {
		return schema.Field{Tag: tag, Name: name, Type: t, Flags: flags}
	}
	strct := func(id uint64, name string, fs ...schema.Field) schema.TypeDef {
		return schema.TypeDef{Kind: schema.KindStruct, ID: id, Name: name, Fields: fs}
	}
	const (
		machineID = 64 + iota
		machine
		cursor
		list
		page
		key
		create
	)
	return &schema.Facet{Name: "acme.machines", Version: "1.0.0",
		Types: []schema.TypeDef{
			{Kind: schema.KindAlias, ID: machineID, Name: "MachineId", Target: named(schema.TypeString)},
			strct(machine, "Machine", field(0, "id", named(machineID), 0), field(1, "name", named(schema.TypeString), 0)),
			{Kind: schema.KindAlias, ID: cursor, Name: "Cursor", Target: named(schema.TypeBytes)},
			strct(list, "ListMachines", field(0, "after", named(cursor), opt)),
			strct(page, "MachinePage", field(0, "machines", schema.List(named(machine)), 0), field(1, "next", named(cursor), opt)),
			strct(key, "MachineKey", field(0, "id", named(machineID), 0)),
			strct(create, "CreateMachine", field(0, "name", named(schema.TypeString), 0)),
		},
		Services: []schema.Service{{ID: 0, Name: "Machines", Methods: []schema.Method{
			{ID: 0, Name: "listMachines", Input: named(list), Output: named(page), Flags: schema.MethodIdempotent},
			{ID: 1, Name: "getMachine", Input: named(key), Output: named(machine), Flags: schema.MethodIdempotent},
			{ID: 2, Name: "createMachine", Input: named(create), Output: named(machine)},
			{ID: 3, Name: "deleteMachine", Input: named(key), Output: named(schema.TypeUnit), Annotations: schema.Annotations{"sparrow.level": []byte{0x66, 'm', 'a', 'n', 'a', 'g', 'e'}}},
			{ID: 4, Name: "probeHost", Input: named(create), Output: named(schema.TypeUnit)},
		}}},
	}
}

func useOnly(m *schema.Method) bool { return m.Annotations["sparrow.level"] == nil }

// An authored view is served for the caller as a derived one is: without the
// commands it may not use, paging where its call pages, and with the rest of
// the facet's methods, which it names nowhere, in a section of its own
// (sparrow.views.serving.authored_served).
func TestServed(t *testing.T) {
	item := Source{Tag: SourceItem, Item: []uint64{0}}
	del := El(Action{Command: Command{Call: &Call{Method: 3, Set: []Assign{{To: []uint64{0}, From: item}}}}})
	undone := El(Action{Command: Command{Call: &Call{Method: 4}}, Undo: &Call{Method: 3}})
	authored := func() *View {
		return &View{Title: "Machines", Rest: "More",
			Actions: []Element{del},
			Body: []Element{
				El(Collection{Call: &Call{Method: 0}, Path: []uint64{0}, Actions: []Element{del}}),
				El(Section{Title: "Danger", Body: []Element{del}}),
				El(Split{Panes: []Pane{{Body: []Element{del}}, {Body: []Element{}}}}),
				El(Card{Title: "Gone", Body: []Element{El(Menu{Label: "m", Items: []Element{del}})}}),
				El(Input{State: "s", Options: &Collection{Call: &Call{Method: 3}}}),
				undone,
				{Tag: 99}, // a variant of a later version
			}}
	}
	got := Served(machines(), authored(), useOnly)
	opens := &ViewLink{View: "machine", Input: &ViewInput{Type: 64, Set: []Assign{{To: []uint64{}, From: item}}}}
	want := &View{Title: "Machines", Rest: "More", Actions: []Element{},
		Body: []Element{
			El(Collection{Call: &Call{Method: 0}, Path: []uint64{0}, Actions: []Element{},
				Page: &Paging{Token: []uint64{0}, Next: []uint64{1}}}),
			El(Split{Panes: []Pane{{Body: []Element{}}}}),
			El(Input{State: "s"}),
			El(Action{Command: Command{Call: &Call{Method: 4}}}),
			// The rest: the getter opens a machine by its key, as no method the
			// view leaves lists one; the maker is a command, and the probe too.
			El(Section{Title: "More", Collapsed: true,
				Actions: []Element{
					El(Form{Command: Command{Common: Common{ID: "create-machine"}, Call: &Call{Method: 2}}}),
				},
				Body: []Element{
					El(Form{Command: Command{Common: Common{ID: "get-machine"}, Call: &Call{Method: 1}, Then: opens}, Present: PresentInline}),
				}}),
		}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("served\n%+v\nwant\n%+v", got, want)
	}
	if _, err := Encode(got); err != nil {
		t.Fatal(err)
	}

	// A manager keeps the delete, and the rest holds what the view names
	// nowhere only: no section where that is nothing.
	v := authored()
	v.Body = append(v.Body, El(Form{Command: Command{Call: &Call{Method: 2}}, Load: &Call{Method: 1}}))
	got = Served(machines(), v, func(*schema.Method) bool { return true })
	if n := len(got.Body); n != 7 || got.Body[1].Tag != ElementSection || len(got.Actions) != 1 || len(got.Body[0].Collection.Actions) != 1 || got.Body[5].Action.Undo == nil {
		var tags []uint64
		for _, e := range got.Body {
			tags = append(tags, e.Tag)
		}
		t.Fatalf("served to a manager: body %v, %d actions", tags, len(got.Actions))
	}
}

// A stack's enhancements are filtered as its body is, and never served without
// a portable baseline (sparrow.views.serving.authored_served.served_enhancements).
func TestServedEnhancements(t *testing.T) {
	get := El(Show{Call: &Call{Method: 1}})
	del := El(Action{Command: Command{Call: &Call{Method: 3}}})
	tile := El(Grid{Body: []Element{El(Metric{Call: &Call{Method: 1}})}})
	enhanced := func(body ...Element) *View {
		return &View{Body: []Element{El(Stack{Body: body, Enhancements: []Enhancement{
			{Requires: []string{"grid"}, Body: []Element{El(Grid{Body: []Element{del}})}}, // cut to nothing
			{Requires: []string{"card"}, Body: []Element{{Tag: 99}}},                      // a later variant
			{Requires: []string{"grid", "metric"}, Body: []Element{tile}},
		}})}}
	}
	got := Served(machines(), enhanced(get, del), useOnly).Body[0].Stack
	if want := []Enhancement{{Requires: []string{"grid", "metric"}, Body: []Element{tile}}}; !reflect.DeepEqual(got.Enhancements, want) || len(got.Body) != 1 {
		t.Fatalf("served %+v", got)
	}
	if _, err := Encode(&View{Body: []Element{El(got)}}); err != nil {
		t.Fatal(err)
	}

	// A body cut to nothing leaves out the stack; one that isn't core keeps
	// only the body.
	if got := Served(machines(), enhanced(del), useOnly).Body; len(got) != 0 {
		t.Fatalf("served %+v", got)
	}
	if got := Served(machines(), enhanced(get, tile), useOnly).Body[0].Stack; got.Enhancements != nil {
		t.Fatalf("served %+v", got)
	}
}

func TestPortable(t *testing.T) {
	text := El(Text{Text: "t"})
	nested := El(Stack{Body: []Element{text}, Enhancements: []Enhancement{{Body: []Element{El(Divider{})}}}})
	for _, c := range []struct {
		body []Element
		want bool
	}{
		{nil, false},
		{[]Element{text, nested}, true},
		{[]Element{El(Show{Display: &Display{Each: []Element{El(Metric{})}}})}, false},
		{[]Element{El(Stack{Enhancements: []Enhancement{{Body: []Element{text}}}})}, false},
	} {
		if got := Portable(&Stack{Body: c.body}); got != c.want {
			t.Errorf("Portable(%+v) = %v", c.body, got)
		}
	}
	if !Capability("grid") || !Capability("metric") || Capability("tag") || Capability("Grid") || Capability("widget") {
		t.Error("capabilities")
	}
}

// A collection whose list is in a struct of its own pages as one whose list
// is at the top (sparrow.views.serving.authored_served.authored_pages).
func TestServedNestedPage(t *testing.T) {
	f := machines()
	const found = 99
	f.Types = append(f.Types, schema.TypeDef{Kind: schema.KindStruct, ID: found, Name: "Found", Fields: []schema.Field{
		{Tag: 0, Name: "total", Type: schema.Named(schema.TypeUint)},
		{Tag: 1, Name: "page", Type: schema.Named(68)},
	}})
	f.Services[0].Methods[0].Output = schema.Named(found)
	v := &View{Title: "Machines", Body: []Element{
		El(Collection{Call: &Call{Method: 0}, Path: []uint64{1, 0}}),
	}}
	got := Served(f, v, useOnly).Body[0].Collection.Page
	if want := (&Paging{Token: []uint64{0}, Next: []uint64{1, 1}}); !reflect.DeepEqual(got, want) {
		t.Fatalf("page %+v, want %+v", got, want)
	}
}

func TestReactiveReads(t *testing.T) {
	read := func(name string) Source { return Source{Tag: SourceRead, Read: StateRef{Name: name}} }
	size := Source{Tag: SourceCompute, Compute: &Expression{Op: "size", Args: []Source{read("rows")}}}
	v := &View{Reads: []Read{
		{Name: "detail", Call: Call{Method: 1, Set: []Assign{{To: []uint64{0}, From: read("rows")}}}},
		{Name: "rows", Call: Call{Method: 0}},
		{Name: "unsafe", Call: Call{Method: 2}},
		{Name: "missing", Call: Call{Method: 100}},
	}, Body: []Element{El(Stack{Body: []Element{
		El(Text{Parts: []Source{size}}), El(Text{Parts: []Source{read("detail")}}), El(Text{Text: "Still here"}),
	}})}}
	encoded, err := Encode(v)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Decode(encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, v) {
		t.Fatal("reactive view changed in transit")
	}
	full := Served(machines(), got, useOnly)
	if len(full.Reads) != 2 || len(full.Body[0].Stack.Body) != 3 {
		t.Fatal("unsafe or unknown read survived, or a valid read was lost")
	}
	limited := Served(machines(), v, func(m *schema.Method) bool { return m.ID != 0 })
	if len(limited.Reads) != 0 || len(limited.Body) != 1 || len(limited.Body[0].Stack.Body) != 1 || limited.Body[0].Stack.Body[0].Text.Text != "Still here" {
		t.Fatal("denied read leaked or independent content was lost")
	}
}
