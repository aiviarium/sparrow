package rpc_test

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// A facet writes a view with its calls, types and members by name
// (sparrow.language.apis.sparrow.descriptions.authored_views).
const thingsTree = shead + `
things: service {
  get(id: String): call(Thing)
  list(): call(Stream(Thing))
  rename(id: String, name: String): call(Thing)
}

Thing: type {
  id: String
  name: String
  size?: Int
}

Draft: type {
  name: String
}

acme_things: sparrow.facet("acme.things", case = camel) {
  service(things) {
    get = method<idempotent>()
    list = method<idempotent>()
    rename = method()
  }

  view("", {
    body = [{link = {view = "thing", label = "A thing", input = {type = Thing, set = [{to = [id], from = {value = {text = "t_1"}}}]}}}],
    rest = "More",
  })

  view("thing", {
    title = "Thing",
    input = Thing,
    body = [
      {text = "A thing."},
      {show = {call = {method = get, set = [{to = [id], from = {input = [id]}}]}, display = {fields = [[name], [size]]}}},
      {show = {call = {method = list}, display = {each = [
        {action = {call = {method = rename, set = [{to = [id], from = {item = [id]}}, {to = [name], from = {value = {text = "x"}}}]}, label = "Reset", confirm = "Sure?"}},
      ]}}},
      {form = {call = {method = rename}, then = {view = "thing", input = {type = Thing, set = [{to = [id], from = {item = [id]}}]}}}},
      {action = {call = {method = rename}, then = {facet = "acme.jobs", view = "job", input = {set = [{to = [], from = {item = [id]}}]}}}},
      {section = {title = "More", body = [{link = {view = ""}}]}},
    ],
  })
}
`

// An authored view lands in the facet's sparrow.views annotation as
// viewsiface reads it, with the ids the facet gives what it names.
func TestAuthoredViews(t *testing.T) {
	m, res := build(t, map[string]string{"index.spar": thingsTree})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	f := m.Facets[0]
	views := viewsiface.Authored(f.Def.Annotations)
	if len(views) != 2 {
		t.Fatalf("authored views %v", views)
	}
	thing := sparrowType(t, f, "Thing").ID
	get, list, rename := sparrowMethod(t, m, "get").ID, sparrowMethod(t, m, "list").ID, sparrowMethod(t, m, "rename").ID
	if get != 0 || list != 1 || rename != 2 {
		t.Fatalf("method ids %d %d %d", get, list, rename)
	}
	id, name, size := sparrowField(t, sparrowType(t, f, "Thing"), "id").Tag, sparrowField(t, sparrowType(t, f, "Thing"), "name").Tag, sparrowField(t, sparrowType(t, f, "Thing"), "size").Tag
	item := func(p ...uint64) viewsiface.Source { return viewsiface.Source{Tag: viewsiface.SourceItem, Path: p} }
	text := func(s string) viewsiface.Source {
		return viewsiface.Source{Tag: viewsiface.SourceValue, Value: viewsiface.Literal{Tag: viewsiface.LiteralText, Text: s}}
	}
	jobs := text("acme.jobs")
	rename2 := viewsiface.Call{Method: rename, Set: []viewsiface.Assign{{To: []uint64{id}, From: item(id)}, {To: []uint64{name}, From: text("x")}}}
	want := map[string]*viewsiface.View{
		"": {Rest: "More", Body: []viewsiface.Element{{Tag: viewsiface.ElementLink, Link: viewsiface.ViewLink{View: "thing", Label: "A thing",
			Input: &viewsiface.ViewInput{Type: thing, Set: []viewsiface.Assign{{To: []uint64{id}, From: text("t_1")}}}}}}},
		"thing": {Title: "Thing", Input: thing, Body: []viewsiface.Element{
			{Tag: viewsiface.ElementText, Text: "A thing."},
			{Tag: viewsiface.ElementShow, Show: viewsiface.Show{
				Call:    &viewsiface.Call{Method: get, Set: []viewsiface.Assign{{To: []uint64{id}, From: viewsiface.Source{Tag: viewsiface.SourceInput, Path: []uint64{id}}}}},
				Display: &viewsiface.Display{Fields: [][]uint64{{name}, {size}}}}},
			{Tag: viewsiface.ElementShow, Show: viewsiface.Show{
				Call: &viewsiface.Call{Method: list},
				Display: &viewsiface.Display{Each: []viewsiface.Element{
					{Tag: viewsiface.ElementAction, Action: viewsiface.Action{Call: rename2, Label: "Reset", Confirm: "Sure?"}}}}}},
			{Tag: viewsiface.ElementForm, Form: viewsiface.Form{Action: viewsiface.Action{Call: viewsiface.Call{Method: rename},
				Then: &viewsiface.ViewLink{View: "thing", Input: &viewsiface.ViewInput{Type: thing, Set: []viewsiface.Assign{{To: []uint64{id}, From: item(id)}}}}}}},
			{Tag: viewsiface.ElementAction, Action: viewsiface.Action{Call: viewsiface.Call{Method: rename},
				Then: &viewsiface.ViewLink{View: "job", Facet: &jobs, Input: &viewsiface.ViewInput{Set: []viewsiface.Assign{{To: []uint64{}, From: item(id)}}}}}},
			{Tag: viewsiface.ElementSection, Section: viewsiface.Section{Title: "More", Body: []viewsiface.Element{{Tag: viewsiface.ElementLink}}}},
		}},
	}
	for n, w := range want {
		got, err := viewsiface.Decode(views[n])
		if err != nil || !reflect.DeepEqual(got, w) {
			t.Errorf("view %q (%v):\ngot  %+v\nwant %+v", n, err, got, w)
		}
	}
}

// A facet with view_assets writes the bytes of each view, as the annotation
// would hold them, as a view asset, lists them in a manifest, and names the
// manifest in its sparrow.assets, which `generate sparrow` writes beside it
// (sparrow.language.apis.sparrow.descriptions.view_assets).
func TestViewAssets(t *testing.T) {
	inline, res := build(t, map[string]string{"index.spar": thingsTree})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	m, res := build(t, map[string]string{"index.spar": strings.Replace(thingsTree, `sparrow.facet("acme.things", case = camel)`, `sparrow.facet("acme.things", case = camel, view_assets = true)`, 1)})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	f := m.Facets[0]
	if _, ok := f.Def.Annotations[viewsiface.Annotation]; ok {
		t.Fatal("the facet still carries its views in the annotation")
	}
	var manifest []byte
	byHash := map[string][]byte{}
	for _, a := range f.Assets {
		h := assets.Hash(a.Content)
		if a.Path != "assets/"+hex.EncodeToString(h) {
			t.Errorf("asset %s is not named by its hash", a.Path)
		}
		byHash[string(h)] = a.Content
		manifest = a.Content // the manifest is written last
	}
	d := cbor.NewDecoder(f.Def.Annotations[assets.Annotation])
	if h, err := d.Bytes(); err != nil || !bytes.Equal(h, assets.Hash(manifest)) {
		t.Fatalf("sparrow.assets does not name the manifest: %x, %v", h, err)
	}
	mf, err := assets.Decode(manifest)
	if err != nil {
		t.Fatal(err)
	}
	// The views are the ones the annotation holds, by name; the main view's
	// entry has no name.
	want := viewsiface.Authored(inline.Facets[0].Def.Annotations)
	var got []string
	for name, e := range viewsiface.AssetViews(mf) {
		got = append(got, name)
		if e.Kind != viewsiface.AssetKind || !bytes.Equal(byHash[string(e.Hash)], want[name]) {
			t.Errorf("view %q: the asset is not the encoded view the annotation would hold", name)
		}
	}
	if len(got) != 2 || len(want) != 2 || mf.Assets[0].Name != "" || mf.Assets[1].Name != "thing" {
		t.Errorf("manifest lists %v for views %v", mf.Assets, got)
	}
	files, err := m.SparrowFiles()
	if err != nil {
		t.Fatal(err)
	}
	written := map[string]bool{}
	for _, file := range files {
		written[file.Path] = true
	}
	for _, a := range f.Assets {
		if !written[a.Path] {
			t.Errorf("generate sparrow does not write %s", a.Path)
		}
	}
}

// view_assets on a facet with no view to write is reported.
func TestViewAssetsWithoutViews(t *testing.T) {
	_, res := build(t, map[string]string{"index.spar": shead + `
things: service {
  get(id: String): call(String)
}

acme_things: sparrow.facet("acme.things", view_assets = true) {
  service(things) {
    get = method()
  }
}
`})
	if !strings.Contains(diags(res), "authors no view") {
		t.Fatalf("diagnostics: %s", diags(res))
	}
}

// A facet names its views provider with views_from(…), as the annotation's
// text.
func TestViewsFrom(t *testing.T) {
	m, res := build(t, map[string]string{"index.spar": shead + `
things: service {
  get(id: String): call(String)
}

acme_things: sparrow.facet("acme.things") {
  service(things) {
    get = method()
  }
  views_from("acme.things.views")
}
`})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	var provider string
	d := cbor.NewDecoder(m.Facets[0].Def.Annotations["sparrow.views"])
	if provider, _ = d.Text(); provider != "acme.things.views" {
		t.Fatalf("sparrow.views is %q", provider)
	}
}

// A view that names what its facet lacks, or a facet that has views of two
// kinds, is reported at the place.
func TestViewDiagnostics(t *testing.T) {
	facet := func(stmts string) string {
		return shead + `
things: service {
  get(id: String): call(Thing)
  list(): call(Stream(Thing))
}

Thing: type {
  id: String
  parent?: Thing
}

acme_things: sparrow.facet("acme.things") {
  service(things) {
    get = method()
    list = method()
  }
  ` + stmts + `
}
`
	}
	for stmts, want := range map[string]string{
		`view("a", {body = [{show = {call = {method = fetch}}}]})`:                                                                               "acme.things has no call fetch",
		`view("a", {input = Gadget, body = []})`:                                                                                                 "acme.things has no type Gadget",
		`view("a", {body = [{show = {call = {method = get, set = [{to = [key], from = {value = {text = "x"}}}]}}}]})`:                            "GetInput has no member key",
		`view("a", {body = [{show = {call = {method = list}, display = {fields = [[id], [nope]]}}}]})`:                                           "Thing has no member nope",
		`view("a", {body = [{action = {call = {method = get, set = [{to = [id], from = {item = [id]}}]}}}]})`:                                    "the item at hand has no member id: there is no value to follow it from",
		`view("a", {body = [{action = {call = {method = get, set = [{to = [id], from = {input = [id]}}]}}}]})`:                                   "the view's input has no member id",
		`view("a", {body = [{show = {call = {method = list}, display = {fields = [[parent], [parent, parent]]}}}]})`:                             "", // optionals and the type's own members are followed
		`view("a", {body = [{shows = {}}]})`:                                                                                                     "an element has no member shows",
		`view("A b", {body = []})`:                                                                                                               `"A b" isn't a view name`,
		"view(\"a\", {body = []})\n  view(\"a\", {body = []})":                                                                                   `acme.things has a view named "a" already`,
		"view(\"a\", {body = []})\n  views_from(\"acme.things.views\")":                                                                          `acme.things has view("a", …) already`,
		"views_from(\"acme.things.views\")\n  view(\"a\", {body = []})":                                                                          `acme.things has views_from("acme.things.views") already`,
		"views_from(\"a\")\n  views_from(\"b\")":                                                                                                 `acme.things has views_from("a") already`,
		`view("a", {body = [{link = {facet = "acme.jobs", view = "job", input = {type = Thing, set = []}}}]})`:                                   "leaves the input's type out",
		`view("a", {input = Thing, body = [{link = {facet = "acme.jobs", input = {set = [{to = [], from = {input = []}}]}}}]})`:                  "sets its whole input from one value of a built-in type",
		`view("a", {body = [{link = {facet = "Acme"}}]})`:                                                                                        "isn't a facet's name",
		`view("a", {input = Thing, body = [{link = {facet = {input = [parent]}}}]})`:                                                             "a link's facet is a String",
		`view("a", {input = Thing, body = [{link = {facet = {input = [id]}, view = "x", input = {set = [{to = [], from = {input = [id]}}]}}}]})`: "",
	} {
		_, res := build(t, map[string]string{"index.spar": facet(stmts)})
		got := diags(res)
		if want == "" {
			if res.Diags.HasErrors() {
				t.Errorf("%s:\n%s", stmts, got)
			}
			continue
		}
		if !strings.Contains(got, want) {
			t.Errorf("%s:\ngot  %q\nwant %q", stmts, got, want)
		}
	}
}

// The facet of a watch: a stream of events, first the things there are, then
// a marker, then each change.
const watchTree = shead + `
things: service {
  get(id: String): call(Thing)
  watch(): call(Stream(Event))
  forget(id: String): call
}

Thing: type {
  id: String
  name: String
  state: String
}

Synced: type {}

Event: union {
  changed: Thing
  removed: String
  synced: Synced
}

acme_things: sparrow.facet("acme.things", case = camel) {
  service(things) {
    get = method<idempotent>()
    watch = method<idempotent>()
    forget = method()
  }

  view("", {
    body = [{show = {call = {method = watch}, display = DISPLAY}}],
  })
}
`

func watchView(display string) string { return strings.Replace(watchTree, "DISPLAY", display, 1) }

// A display of a stream reads its path, key and remove from each item, so an
// event's variants are followed by name and each compiles to its tag
// (sparrow.language.apis.sparrow.descriptions.watch_keys).
func TestWatchDisplay(t *testing.T) {
	forget := func(m *rpc.Model) viewsiface.Element {
		call := viewsiface.Call{Method: sparrowMethod(t, m, "forget").ID, Set: []viewsiface.Assign{{To: []uint64{0}, From: viewsiface.Source{Tag: viewsiface.SourceItem, Path: []uint64{0, 0}}}}}
		return viewsiface.Element{Tag: viewsiface.ElementAction, Action: viewsiface.Action{Call: call, Label: "Forget"}}
	}
	for display, want := range map[string]func(m *rpc.Model) *viewsiface.Display{
		// An event is the item: its variants are followed by name.
		`{key = [changed, id], remove = [removed], fields = [[changed, name], [changed, state]], each = [{action = {call = {method = forget, set = [{to = [id], from = {item = [changed, id]}}]}, label = "Forget"}}]}`: func(m *rpc.Model) *viewsiface.Display {
			return &viewsiface.Display{Key: []uint64{0, 0}, Remove: []uint64{1}, Fields: [][]uint64{{0, 1}, {0, 2}}, Each: []viewsiface.Element{forget(m)}}
		},
		// A path starts at an item too, and the fields and the elements after it at the part it reaches.
		`{path = [changed], key = [changed, id], remove = [removed], fields = [[name]], latest = true}`: func(*rpc.Model) *viewsiface.Display {
			return &viewsiface.Display{Path: []uint64{0}, Key: []uint64{0, 0}, Remove: []uint64{1}, Fields: [][]uint64{{1}}, Latest: true}
		},
	} {
		m, res := build(t, map[string]string{"index.spar": watchView(display)})
		if res.Diags.HasErrors() {
			t.Fatalf("%s:\n%s", display, diags(res))
		}
		view, err := viewsiface.Decode(viewsiface.Authored(m.Facets[0].Def.Annotations)[""])
		if err != nil {
			t.Fatal(err)
		}
		if got := view.Body[0].Show.Display; !reflect.DeepEqual(got, want(m)) {
			t.Errorf("%s:\ngot  %+v\nwant %+v", display, got, want(m))
		}
	}
}

// A key and a remove that can't work are reported where they are written.
func TestWatchDisplayDiagnostics(t *testing.T) {
	for display, want := range map[string]string{
		`{key = [changed, name], remove = [changed, nope]}`: "Thing has no member nope",
		`{remove = [removed]}`:                              "a display with a remove has a key",
		`{key = [changed, id], remove = [changed]}`:         "remove reaches a Thing, and key a string",
		`{key = [changed, id], remove = [removed]}`:         "",
	} {
		_, res := build(t, map[string]string{"index.spar": watchView(display)})
		got := diags(res)
		if (want == "") == res.Diags.HasErrors() || !strings.Contains(got, want) {
			t.Errorf("%s:\ngot  %q\nwant %q", display, got, want)
		}
	}
	// A key means something for a stream alone.
	src := strings.Replace(watchView("{}"), "call = {method = watch}, display = {}", "call = {method = get}, display = {key = [id]}", 1)
	_, res := build(t, map[string]string{"index.spar": src})
	if got := diags(res); !strings.Contains(got, "key and remove are for the items of a stream") {
		t.Errorf("a key on a unary call: %s", got)
	}
}

// The facet of the things views: a thing with a key, its list, its page and
// its commands.
const notesTree = shead + `
notes: service {
  list_notes(query?: String, page_token?: String, state?: NoteState): call(NotePage)
  get_note(id: NoteId): call(Note)
  update_note(id: NoteId, title?: String): call(Note)
  delete_note(id: NoteId): call
  stats(): call(Stats)
}

NoteId = String

NoteState: enum {
  draft: Self
  published: Self
}

Note: type {
  id: NoteId
  title: String
  body: String
  state: NoteState
  updated_at: Timestamp
}

NotePage: type {
  notes: List(Note)
  next_page_token?: String
}

Stats: type {
  count: Int
  limit: Int
}

acme_notes: sparrow.facet("acme.notes", case = camel) {
  service(notes) {
    list_notes = method<idempotent>()
    get_note = method<idempotent>()
    update_note = method()
    delete_note = method()
    stats = method<idempotent>()
  }

  view("", {
    title = "Notes",
    summary = "All notes.",
    icon = "notebook",
    actions = [{link = {view = "help", icon = "circle-help"}}],
    body = [
      {collection = {
        call = {method = list_notes},
        path = [notes],
        item = {title = [title], status = [state], time = [updated_at], badges = [[state]]},
        columns = [[title], [state]],
        layout = table,
        open = {view = "note", input = {type = NoteId, set = [{to = [], from = {item = [id]}}]}},
        actions = [{action = {call = {method = delete_note, set = [{to = [id], from = {item = [id]}}]}, intent = destructive, icon = "trash"}}],
        add = {call = {method = update_note}, label = "New"},
        query = [query],
        filters = [{path = [state], label = "State"}],
        page = {token = [page_token], next = [next_page_token]},
        empty = "No notes yet.",
      }},
      {metric = {call = {method = stats}, path = [count], of = [limit], label = "Used"}},
      {notice = {tone = caution, title = "Careful", text = "Notes are public."}},
      {tabs = {tabs = [{title = "A", body = [{text = "a"}]}, {title = "B", summary = "More", collapsed = true, body = []}]}},
    ],
  })

  view("note", {
    input = NoteId,
    body = [
      {record = {
        call = {method = get_note, set = [{to = [id], from = {input = []}}]},
        groups = [{title = "Facts", fields = [[state], [updated_at]]}],
        actions = [{form = {
          call = {method = update_note, set = [{to = [id], from = {input = []}}]},
          load = {method = get_note, set = [{to = [id], from = {input = []}}]},
          initial = [{to = [title], from = {item = [title]}}],
          fields = [{path = [title], label = "Title", help = "Its title", control = multiline}],
          intent = primary,
        }}],
      }},
      {content = {call = {method = get_note, set = [{to = [id], from = {input = []}}]}, path = [body], media_type = "text/markdown"}},
      {embed = {web = "editor", height = 400, fallback = [{text = "Edit it in a client that runs code."}]}},
    ],
  })
}
`

// A view of things compiles every element of the 2.1 model, with its calls, types
// and members by name.
func TestAuthoredThingViews(t *testing.T) {
	m, res := build(t, map[string]string{"index.spar": notesTree})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	f := m.Facets[0]
	views := viewsiface.Authored(f.Def.Annotations)
	id := sparrowType(t, f, "NoteId").ID
	list, get, update, del, stats := sparrowMethod(t, m, "listNotes").ID, sparrowMethod(t, m, "getNote").ID, sparrowMethod(t, m, "updateNote").ID,
		sparrowMethod(t, m, "deleteNote").ID, sparrowMethod(t, m, "stats").ID
	// The tags of Note: id, title, body, state, updatedAt.
	fromItem := func(to []uint64, path ...uint64) viewsiface.Assign {
		return viewsiface.Assign{To: to, From: viewsiface.Source{Tag: viewsiface.SourceItem, Path: path}}
	}
	fromInput := func(to ...uint64) viewsiface.Assign {
		return viewsiface.Assign{To: to, From: viewsiface.Source{Tag: viewsiface.SourceInput, Path: []uint64{}}}
	}
	getNote := viewsiface.Call{Method: get, Set: []viewsiface.Assign{fromInput(0)}}
	want := map[string]*viewsiface.View{
		"": {Title: "Notes", Summary: "All notes.", Icon: "notebook",
			Actions: []viewsiface.Element{{Tag: viewsiface.ElementLink, Link: viewsiface.ViewLink{View: "help", Icon: "circle-help"}}},
			Body: []viewsiface.Element{
				{Tag: viewsiface.ElementCollection, Collection: viewsiface.Collection{
					Call: &viewsiface.Call{Method: list}, Path: []uint64{0},
					Item:    &viewsiface.Item{Title: []uint64{1}, Status: []uint64{3}, Time: []uint64{4}, Badges: [][]uint64{{3}}},
					Columns: [][]uint64{{1}, {3}}, Layout: viewsiface.LayoutTable,
					Open: &viewsiface.ViewLink{View: "note", Input: &viewsiface.ViewInput{Type: id, Set: []viewsiface.Assign{fromItem([]uint64{}, 0)}}},
					Actions: []viewsiface.Element{{Tag: viewsiface.ElementAction, Action: viewsiface.Action{
						Call: viewsiface.Call{Method: del, Set: []viewsiface.Assign{fromItem([]uint64{0}, 0)}}, Icon: "trash", Intent: viewsiface.IntentDestructive}}},
					Add:   &viewsiface.Form{Action: viewsiface.Action{Call: viewsiface.Call{Method: update}, Label: "New"}},
					Query: []uint64{0}, Filters: []viewsiface.FormField{{Path: []uint64{2}, Label: "State"}}, Page: &viewsiface.Paging{Token: []uint64{1}, Next: []uint64{1}}, Empty: "No notes yet."}},
				{Tag: viewsiface.ElementMetric, Metric: viewsiface.Metric{Call: &viewsiface.Call{Method: stats}, Path: []uint64{0}, Of: []uint64{1}, Label: "Used"}},
				{Tag: viewsiface.ElementNotice, Notice: viewsiface.Notice{Tone: viewsiface.ToneCaution, Title: "Careful", Text: "Notes are public."}},
				{Tag: viewsiface.ElementTabs, Tabs: []viewsiface.Section{
					{Title: "A", Body: []viewsiface.Element{{Tag: viewsiface.ElementText, Text: "a"}}},
					{Title: "B", Summary: "More", Collapsed: true, Body: []viewsiface.Element{}}}},
			}},
		"note": {Input: id, Body: []viewsiface.Element{
			{Tag: viewsiface.ElementRecord, Record: viewsiface.Record{Call: &getNote,
				Groups: []viewsiface.FieldGroup{{Title: "Facts", Fields: [][]uint64{{3}, {4}}}},
				Actions: []viewsiface.Element{{Tag: viewsiface.ElementForm, Form: viewsiface.Form{
					Action:  viewsiface.Action{Call: viewsiface.Call{Method: update, Set: []viewsiface.Assign{fromInput(0)}}, Intent: viewsiface.IntentPrimary},
					Fields:  []viewsiface.FormField{{Path: []uint64{1}, Label: "Title", Help: "Its title", Control: viewsiface.ControlMultiline}},
					Load:    &getNote,
					Initial: []viewsiface.Assign{fromItem([]uint64{1}, 1)}}}}}},
			{Tag: viewsiface.ElementContent, Content: viewsiface.Content{Call: &getNote, Path: []uint64{2}, MediaType: "text/markdown"}},
			{Tag: viewsiface.ElementEmbed, Embed: viewsiface.Embed{Web: "editor", Height: 400, Fallback: []viewsiface.Element{{Tag: viewsiface.ElementText, Text: "Edit it in a client that runs code."}}}},
		}},
	}
	for n, w := range want {
		got, err := viewsiface.Decode(views[n])
		if err != nil || !reflect.DeepEqual(got, w) {
			t.Errorf("view %q (%v):\ngot  %+v\nwant %+v", n, err, got, w)
		}
	}
}

// What a view of things names wrongly is reported at its place.
func TestThingViewDiagnostics(t *testing.T) {
	for stmt, want := range map[string]string{
		`{action = {call = {method = delete_note}, intent = loud}}`:                                                       "an intent is one of normal, primary, destructive",
		`{notice = {text = "x"}}`:                                                                                         "a notice has a tone and a text",
		`{notice = {tone = fine, text = "x"}}`:                                                                            "a tone is one of neutral, info, positive, caution, critical",
		`{collection = {call = {method = list_notes}, layout = fancy}}`:                                                   "a layout is one of list, table, grid, tree, timeline, board, log",
		`{collection = {}}`:                                                                                               "a collection with no call draws the item at hand, and this place has none",
		`{collection = {call = {method = list_notes}, path = [notes], item = {title = [nope]}}}`:                          "Note has no member nope",
		`{collection = {call = {method = list_notes}, remove = [notes]}}`:                                                 "remove is for the items of a stream",
		`{collection = {call = {method = list_notes}, query = [nope]}}`:                                                   "ListNotesInput has no member nope",
		`{collection = {call = {method = list_notes}, page = {token = [page_token]}}}`:                                    "a page has a token and a next",
		`{collection = {call = {method = list_notes}, filters = [{path = [nope]}]}}`:                                      "ListNotesInput has no member nope",
		`{form = {call = {method = update_note}, fields = [{label = "x"}]}}`:                                              "a field has a path",
		`{form = {call = {method = update_note}, fields = [{path = [title], control = knob}]}}`:                           "a control is one of text, multiline",
		`{form = {call = {method = update_note}, load = {method = get_note, set = [{to = [id], from = {item = [id]}}]}}}`: "the item at hand has no member id: there is no value to follow it from",
		`{record = {}}`:                      "a record with no call draws the item at hand, and this place has none",
		`{tabs = {}}`:                        "tabs has a list of sections",
		`{group = {title = "x", body = []}}`: "an element has no member group",
		`{content = {call = {method = stats}, path = [nope]}}`: "Stats has no member nope",
	} {
		src := strings.Replace(notesTree, `view("", {`, "view(\"\", {body = [STMT]})\n  view(\"other\", {", 1)
		src = strings.Replace(src, "STMT", stmt, 1)
		_, res := build(t, map[string]string{"index.spar": src})
		if got := diags(res); !strings.Contains(got, want) {
			t.Errorf("%s:\ngot  %q\nwant %q", stmt, got, want)
		}
	}
}
