package rpc_test

import (
	"bytes"
	"encoding/hex"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// itemsTree is a facet whose views and places use every member of
// sparrow.views: the elements, the view's state, the conditions, and the
// nodes of its navigation
// (sparrow.language.apis.sparrow.descriptions.authored_views).
const itemsTree = shead + `
items: service {
  list_items(query?: String, page_token?: String, state?: ItemState): call(ItemPage)
  get_item(id: ItemId): call(Item)
  update_item(id: ItemId, title?: String, state?: ItemState, settings?: Map(String, String)): call(Item)
  delete_item(id: ItemId): call
  stats(): call(Stats)
  watch_items(): call(Stream(ItemEvent))
  watch_log(id: ItemId, after?: u64): call(Stream(ItemEvent))
}

ItemId = String

ItemState: enum {
  draft: Self
  published: Self
}

Meta: type {
  author: String
  note?: String
}

Item: type {
  id: ItemId
  title: String
  body: String
  state: ItemState
  updated_at: Timestamp
  meta?: Meta
  parent?: ItemId
}

ItemPage: type {
  items: List(Item)
  next_page_token?: String
}

Stats: type {
  count: Int
  limit: Int
}

Synced: type {}

ItemEvent: union {
  changed: Item
  removed: ItemId
  synced: Synced
  line: Line
  progress: Stats
}

Line: type {
  seq: u64
  text: String
}

acme_items: sparrow.facet("acme.items") {
  service(items) {
    list_items = method<idempotent>()
    get_item = method<idempotent>()
    update_item = method()
    delete_item = method()
    stats = method<idempotent>()
    watch_items = method<idempotent>()
    watch_log = method<idempotent>()
  }

  view("", {
    title = "Items", summary = "All the items.", icon = "boxes", width = wide, fill = true, rest = "More",
    state = [
      {name = "query", type = String, initial = ""},
      {name = "chosen", type = ItemId, many = true},
      {name = "zoom", type = Int, initial = 2},
      {name = "tab", type = String, initial = "all"},
      {name = "agree", type = Bool, initial = true},
      {name = "pick", type = ItemState},
      {name = "last", type = Item},
    ],
    actions = [
      {link = {id = "help", view = "help", label = "Help", icon = "circle-help", emphasis = quiet, menu = true, present = dialog}},
      {link = {id = "docs", url = "https://example.com/docs"}},
      {link = {id = "job", facet = "acme.jobs", view = "job", input = {set = [{to = [], from = "j_1"}]}}},
    ],
    body = [
      {text = {id = "intro", text = "Welcome.", role = heading, when = {holds = {state = {name = "agree"}}}}},
      {text = "Plain."},
      {divider = {id = "rule", label = "Items"}},
      {icon = {id = "star", name = "star", tone = positive, label = "Starred"}},
      {media = {id = "logo", url = "https://example.com/logo.png", media_type = "image/png", alt = "Logo", size = avatar}},
      {input = {id = "q", state = "query", label = "Search", help = "Words of a title.", control = text, placeholder = "find"}},
      {input = {id = "z", state = "zoom", control = slider, min = 1, max = 4, step = 1}},
      {input = {id = "p", state = "pick", control = choice, choices = [{value = "draft", label = "Draft", icon = "pencil"}, {value = "published"}]}},
      {input = {id = "o", state = "chosen", control = choice, options = {call = {method = list_items}, path = [items], key = [id], item = {title = [title]}}}},
      {stack = {id = "row", axis = horizontal, wrap = true, align = center, justify = between, density = compact, body = [{text = "a"}, {text = "b"}],
        enhancements = [{requires = ["grid"], body = [{grid = {id = "row-tiles", body = [{text = "a"}, {text = "b"}]}}]}]}},
      {grid = {id = "tiles", columns = 3, tile = narrow, density = spacious, body = []}},
      {card = {id = "card", title = "Card", summary = "A card.", icon = "square", emphasis = primary,
        actions = [{action = {id = "card-go", call = {method = stats}, label = "Go"}}], open = {view = "help"}, body = [{text = "in a card"}]}},
      {split = {id = "split", panes = [
        {id = "left", title = "Left", width = narrow, body = [{text = "l"}]},
        {body = []},
      ]}},
      {menu = {id = "more", label = "More", icon = "ellipsis", emphasis = secondary, items = [{action = {id = "more-go", call = {method = stats}, label = "Go"}}]}},
      {notice = {id = "careful", tone = caution, title = "Careful", text = "Items are public.", actions = [{link = {id = "careful-help", view = "help"}}]}},
      {tabs = {id = "tabs", state = "tab", tabs = [
        {id = "all", title = "All", summary = "Every one.", icon = "list", collapsed = true, emphasis = quiet,
          actions = [{action = {id = "all-go", call = {method = stats}, label = "Go"}}], body = []},
        {id = "none", title = "None", body = []},
      ]}},
      {section = {id = "section", title = "Section", summary = "Some.", icon = "folder", collapsed = true, emphasis = secondary,
        actions = [{action = {id = "section-go", call = {method = stats}, label = "Go"}}], body = [{text = "in a section"}]}},
      {embed = {id = "editor", web = "editor", height = 400, fallback = [{text = "Edit in a client that runs code."}]}},
      {metric = {id = "used", call = {method = stats}, path = [count], of = [limit], label = "Used"}},
      {show = {id = "stats", call = {method = stats}, display = {fields = [[count], [limit]]}}},
      {show = {id = "last-title", from = {state = {name = "last", path = [title]}}}},
      {show = {id = "feed", call = {method = watch_items}, display = {
        path = [changed], key = [changed, id], remove = [removed], latest = true, fields = [[title]],
        each = [{metric = {id = "feed-title", path = [title]}}],
      }}},
      {collection = {
        id = "all-items",
        call = {method = list_items}, path = [items], key = [id],
        item = {title = [title], subtitle = [body], summary = [body], status = [state], time = [updated_at], person = [title], image = [title], badges = [[state]]},
        columns = [[title], [state]], layout = table, group = [state], density = compact, search = true,
        sort = [{path = [title], label = "Title", descending = true}],
        open = {view = "item", input = {type = ItemId, set = [{to = [], from = {item = [id]}}]}},
        actions = [{action = {id = "delete", call = {method = delete_item, set = [{to = [id], from = {item = [id]}}]}, emphasis = danger, icon = "trash",
          undo = {method = update_item, set = [{to = [id], from = {item = [id]}}]}}}],
        commands = [{action = {id = "reload", call = {method = stats}, label = "Reload"}}],
        bulk = [{action = {id = "forget", label = "Forget the chosen", write = [{state = "chosen"}]}}],
        group_actions = [{action = {id = "publish-all", label = "Publish all", write = [{state = "pick", from = {item = []}}]}}],
        add = {id = "new", call = {method = update_item}, label = "New", fields = [
          {path = [title], label = "Title", help = "Its title.", control = multiline, placeholder = "A title", when = {holds = {state = {name = "agree"}}}},
          {path = [state], control = choice, choices = [{value = "draft", label = "Draft", icon = "pencil"}], options = {call = {method = list_items}, path = [items]}},
        ]},
        query = [query],
        filters = [{path = [state], label = "State", state = "pick"}],
        page = {token = [page_token], next = [next_page_token]},
        empty = "No items yet.",
        select = {state = "chosen", many = true},
        each = [{text = "an item"}],
        when = {not = {compare = {source = {state = {name = "zoom"}}, op = less, value = 1}}},
      }},
      {collection = {id = "log", call = {method = watch_log, set = [{to = [id], from = "item_1"}]},
        path = [line], key = [seq], layout = log, follow = {after = [after], done = [progress, count], total = [progress, limit], note = [line, text]}}},
      {collection = {id = "live", call = {method = watch_items}, path = [changed], key = [changed, id], remove = [removed], parent = [parent]}},
    ],
  })

  view("item", {
    input = ItemId,
    state = [{name = "saved", type = Bool}, {name = "step", type = Int, initial = 1}],
    body = [
      {record = {
        id = "item", call = {method = get_item, set = [{to = [id], from = {input = []}}]},
        path = [], item = {title = [title]},
        groups = [{title = "Facts", fields = [[state], [updated_at]], columns = 2}],
        actions = [
          {form = {
            id = "edit", call = {method = update_item, set = [{to = [id], from = {input = []}}]},
            load = {method = get_item, set = [{to = [id], from = {input = []}}]},
            initial = [{to = [title], from = {item = [title]}}],
            steps = [{title = "Title", summary = "Say it.", fields = [{path = [title], label = "Title"}, {path = [settings], parameters = {facet = [title], variants = "example.tasks", method = 7, input = [3]}}]}],
            present = sheet, summary = "Change the title.", submit = "Save",
            label = "Edit", icon = "pencil", emphasis = primary, menu = true,
            enabled = {all = [{holds = {input = []}}, {any = [{holds = {state = {name = "saved"}}}, {not = {holds = {state = {name = "saved"}}}}]}]},
            confirm = "Save it?", result = {fields = [[title]]}, then = {view = "item", input = {type = ItemId, set = [{to = [], from = {input = []}}]}},
            write = [{state = "saved", from = true}],
          }},
        ],
      }},
      {content = {
        id = "text", call = {method = get_item, set = [{to = [id], from = {input = []}}]}, path = [body], media_type = "text/markdown",
        actions = [{action = {id = "text-go", call = {method = stats}, label = "Go"}}],
      }},
    ],
  })

  nav("items", {kind = collection, title = "Items", icon = "boxes", summary = "All the items.", purpose = browse, group = "Work", order = 2,
    keywords = ["list", "all"], opens = keep, destination = "project",
    collection = {call = {method = list_items}, path = [items], key = [id],
      open = {view = "item", input = {type = ItemId, set = [{to = [], from = {item = [id]}}]}}}})
  nav("history", {kind = page, destination = "resource", entries = "events", for = {kind = "item"}, purpose = operate,
    open = {view = "item", input = {type = ItemId, set = [{to = [], from = {item = []}}]}},
    badge = {call = {method = get_item, set = [{to = [id], from = {item = []}}]}, path = [state]}})
  nav("history.files", {kind = set, in = {node = "history"}, collection = {call = {method = list_items}},
    files = [{facet = "acme.files", path = {item = []}, label = "Files"}]})
  nav("elsewhere", {kind = page, for = {kind = "space", facet = "acme.spaces"}, purpose = home, opens = split,
    open = {view = "item", input = {type = ItemId, set = [{to = [], from = {item = []}}]}}})
  nav("settings", {kind = area, in = {node = "main", facet = "acme.hub"}, purpose = configure})
}
`

// seen records the members of the model's structs that a value sets, as
// "Type.Member".
func seen(v reflect.Value, out map[string]bool) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			seen(v.Elem(), out)
		}
	case reflect.Slice:
		for i := range v.Len() {
			seen(v.Index(i), out)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Type().Field(i)
			switch {
			case f.Tag.Get("sp") == "" && f.Anonymous:
				seen(v.Field(i), out)
			case f.Tag.Get("sp") != "":
				if !v.Field(i).IsZero() {
					out[v.Type().Name()+"."+f.Name] = true
				}
				seen(v.Field(i), out)
			}
		}
	}
}

// members records every member of the structs a type reaches.
func members(t reflect.Type, out map[string]bool) {
	switch t.Kind() {
	case reflect.Pointer, reflect.Slice:
		members(t.Elem(), out)
	case reflect.Struct:
		for i := range t.NumField() {
			f := t.Field(i)
			switch {
			case f.Tag.Get("sp") == "" && f.Anonymous:
				members(f.Type, out)
			case f.Tag.Get("sp") != "":
				if k := t.Name() + "." + f.Name; !out[k] {
					out[k] = true
					members(f.Type, out)
				}
			}
		}
	}
}

// Every member of a view and of a node, which the model gives, is one an
// author can write, and lands in the annotation.
func TestAuthoredEveryMember(t *testing.T) {
	m, res := build(t, map[string]string{"index.spar": itemsTree})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	ann := m.Facets[0].Def.Annotations
	got := map[string]bool{}
	observeMarkup(t, got)
	for name, raw := range viewsiface.Authored(ann) {
		v, err := viewsiface.Decode(raw)
		if err != nil {
			t.Fatalf("view %q: %v", name, err)
		}
		seen(reflect.ValueOf(v), got)
	}
	nav, err := viewsiface.DecodeNavigation(ann[viewsiface.NavigationAnnotation])
	if err != nil {
		t.Fatal(err)
	}
	seen(reflect.ValueOf(nav.Nodes), got)
	want := map[string]bool{}
	members(reflect.TypeFor[viewsiface.View](), want)
	members(reflect.TypeFor[viewsiface.NavNode](), want)
	delete(want, "NavNode.Facet") // the hub names it
	var missing []string
	for k := range want {
		if !got[k] {
			missing = append(missing, k)
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("the facet's views and nodes never set %s", strings.Join(missing, ", "))
	}
}

// thingsWith is a facet of things, with the statements of its views and its
// navigation where STMTS stands.
func thingsWith(stmts string) string {
	return strings.Replace(shead+`
things: service {
  get(id: String): call(Thing)
  list(): call(Stream(Thing))
  rename(id: String, name: String): call(Thing)
  count(parent: String): call(Int)
}

Thing: type {
  id: String
  name: String
  size?: Int
  parent?: Thing
}

Draft: type {
  name: String
}

acme_things: sparrow.facet("acme.things") {
  service(things) {
    get = method<idempotent>()
    list = method<idempotent>()
    rename = method()
    count = method<idempotent>()
  }
  STMTS
}
`, "STMTS", stmts, 1)
}

// authored is a view of the facet the tree builds, decoded from its annotation.
func authored(t *testing.T, m *rpc.Model, name string) *viewsiface.View {
	t.Helper()
	raw, ok := viewsiface.Authored(m.Facets[0].Def.Annotations)[name]
	if !ok {
		t.Fatalf("the facet authors no view %q", name)
	}
	v, err := viewsiface.Decode(raw)
	if err != nil {
		t.Fatalf("view %q: %v", name, err)
	}
	return v
}

func buildOK(t *testing.T, src string) *rpc.Model {
	t.Helper()
	m, res := build(t, map[string]string{"index.spar": src})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	return m
}

func text(s string) viewsiface.Source {
	return viewsiface.Source{Tag: viewsiface.SourceValue, Value: viewsiface.Literal{Tag: viewsiface.LiteralText, Text: s}}
}

func item(p ...uint64) viewsiface.Source {
	return viewsiface.Source{Tag: viewsiface.SourceItem, Item: append([]uint64{}, p...)}
}

func input(p ...uint64) viewsiface.Source {
	return viewsiface.Source{Tag: viewsiface.SourceInput, Input: append([]uint64{}, p...)}
}

// state is a source that reaches the part of a value of state a path follows,
// all of it where there is none.
func state(name string, p ...uint64) viewsiface.Source {
	ref := viewsiface.StateRef{Name: name}
	if len(p) > 0 {
		ref.Path = p
	}
	return viewsiface.Source{Tag: viewsiface.SourceState, State: ref}
}

// A facet writes a view with its calls, types and members by name, and each
// compiles to the ids and tags the facet gives them.
func TestAuthoredViews(t *testing.T) {
	m := buildOK(t, thingsWith(`
  view("", {
    body = [{link = {view = "thing", label = "A thing", input = {type = Thing, set = [{to = [id], from = "t_1"}]}}}],
    rest = "More",
  })

  view("thing", {
    title = "Thing",
    input = Thing,
    body = [
      {text = "A thing."},
      {text = {text = "Another.", role = caption}},
      {show = {call = {method = get, set = [{to = [id], from = {input = [id]}}]}, display = {fields = [[name], [size]]}}},
      {show = {call = {method = list}, display = {each = [
        {action = {id = "reset", call = {method = rename, set = [{to = [id], from = {item = [id]}}, {to = [name], from = "x"}]}, label = "Reset", confirm = "Sure?"}},
      ]}}},
      {form = {id = "edit", call = {method = rename}, present = inline, then = {view = "thing", input = {type = Thing, set = [{to = [id], from = {input = [id]}}]}}}},
      {action = {call = {method = rename}, then = {facet = "acme.jobs", view = "job", input = {set = [{to = [], from = {input = [id]}}]}}}},
      {section = {title = "More", body = [{link = {view = ""}}]}},
    ],
  })`))
	f := m.Facets[0]
	thing := sparrowType(t, f, "Thing").ID
	get, list, rename := sparrowMethod(t, m, "get").ID, sparrowMethod(t, m, "list").ID, sparrowMethod(t, m, "rename").ID
	if get != 0 || list != 1 || rename != 2 {
		t.Fatalf("method ids %d %d %d", get, list, rename)
	}
	// The tags of Thing: id, name, size, parent.
	rename2 := viewsiface.Call{Method: rename, Set: []viewsiface.Assign{{To: []uint64{0}, From: item(0)}, {To: []uint64{1}, From: text("x")}}}
	jobs := text("acme.jobs")
	want := map[string]*viewsiface.View{
		"": {Rest: "More", Body: []viewsiface.Element{viewsiface.El(viewsiface.ViewLink{View: "thing", Label: "A thing",
			Input: &viewsiface.ViewInput{Type: thing, Set: []viewsiface.Assign{{To: []uint64{0}, From: text("t_1")}}}})}},
		"thing": {Title: "Thing", Input: thing, Body: []viewsiface.Element{
			viewsiface.El(viewsiface.Text{Text: "A thing."}),
			viewsiface.El(viewsiface.Text{Text: "Another.", Role: viewsiface.TextCaption}),
			viewsiface.El(viewsiface.Show{
				Call:    &viewsiface.Call{Method: get, Set: []viewsiface.Assign{{To: []uint64{0}, From: input(0)}}},
				Display: &viewsiface.Display{Fields: [][]uint64{{1}, {2}}}}),
			viewsiface.El(viewsiface.Show{
				Call: &viewsiface.Call{Method: list},
				Display: &viewsiface.Display{Each: []viewsiface.Element{
					viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Common: viewsiface.Common{ID: "reset"}, Call: &rename2, Label: "Reset", Confirm: "Sure?"}})}}}),
			viewsiface.El(viewsiface.Form{Command: viewsiface.Command{Common: viewsiface.Common{ID: "edit"}, Call: &viewsiface.Call{Method: rename},
				Then: &viewsiface.ViewLink{View: "thing", Input: &viewsiface.ViewInput{Type: thing, Set: []viewsiface.Assign{{To: []uint64{0}, From: input(0)}}}}},
				Present: viewsiface.PresentInline}),
			viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Call: &viewsiface.Call{Method: rename},
				Then: &viewsiface.ViewLink{View: "job", Facet: &jobs, Input: &viewsiface.ViewInput{Set: []viewsiface.Assign{{To: []uint64{}, From: input(0)}}}}}}),
			viewsiface.El(viewsiface.Section{Title: "More", Body: []viewsiface.Element{viewsiface.El(viewsiface.ViewLink{})}}),
		}},
	}
	for n, w := range want {
		same(t, "view "+n, authored(t, m, n), w)
	}
}

// A facet with view_assets writes the bytes of each view, as the annotation
// would hold them, as a view asset, lists them in a manifest, and names the
// manifest in its sparrow.assets, which `generate sparrow` writes beside it
// (sparrow.language.apis.sparrow.descriptions.view_assets).
func TestViewAssets(t *testing.T) {
	views := `
  view("", {body = [{link = {view = "thing"}}]})
  view("thing", {title = "Thing", input = Thing, body = [{text = "A thing."}]})`
	inline := buildOK(t, thingsWith(views))
	m := buildOK(t, strings.Replace(thingsWith(views), `sparrow.facet("acme.things")`, `sparrow.facet("acme.things", view_assets = true)`, 1))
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
	_, res := build(t, map[string]string{"index.spar": strings.Replace(thingsWith(""), `sparrow.facet("acme.things")`, `sparrow.facet("acme.things", view_assets = true)`, 1)})
	if !strings.Contains(diags(res), "authors no view") {
		t.Fatalf("diagnostics: %s", diags(res))
	}
}

// A facet names its views provider with views_from(…), as the annotation's
// text.
func TestViewsFrom(t *testing.T) {
	m := buildOK(t, thingsWith(`views_from("acme.things.views")`))
	d := cbor.NewDecoder(m.Facets[0].Def.Annotations["sparrow.views"])
	if provider, _ := d.Text(); provider != "acme.things.views" {
		t.Fatalf("sparrow.views is %q", provider)
	}
}

// A view declares the values of state it keeps, by type; a source reaches
// one, a condition tests values, and a command writes one when it succeeds
// (sparrow.views.state).
func TestViewState(t *testing.T) {
	m := buildOK(t, thingsWith(`
  view("", {
    input = Thing,
    state = [
      {name = "q", type = String, initial = "x"},
      {name = "picked", type = String, many = true},
      {name = "n", type = Int, initial = {input = [size]}},
      {name = "last", type = Thing, initial = {input = []}},
      {name = "flag", type = Bool, initial = true},
    ],
    body = [
      {show = {id = "s", from = {state = {name = "last"}}, display = {fields = [[name]]},
        when = {all = [
          {holds = {state = {name = "last", path = [id]}}},
          {compare = {source = {state = {name = "n"}}, op = greater, value = -3}},
          {not = {holds = {input = [size]}}},
          {any = [{compare = {source = {input = [name]}, value = "x"}}, {holds = {state = {name = "flag"}}}]},
        ]}}},
      {action = {id = "remember", label = "Remember", enabled = {holds = {state = {name = "q"}}},
        write = [{state = "last", from = {input = []}}, {state = "q", from = {input = [name]}}, {state = "picked"}, {state = "flag", from = false}]}},
      {form = {id = "rename", call = {method = rename}, fields = [{path = [name], state = "q"}], write = [{state = "last", from = {item = []}}]}},
    ],
  })`))
	f := m.Facets[0]
	thing := sparrowType(t, f, "Thing").ID
	rename := sparrowMethod(t, m, "rename").ID
	got := authored(t, m, "")
	lit := func(l viewsiface.Literal) *viewsiface.Source {
		return &viewsiface.Source{Tag: viewsiface.SourceValue, Value: l}
	}
	input0 := input()
	wantState := []viewsiface.State{
		{Name: "q", Type: schema.TypeString, Initial: lit(viewsiface.Literal{Tag: viewsiface.LiteralText, Text: "x"})},
		{Name: "picked", Type: schema.TypeString, Many: true},
		{Name: "n", Type: schema.TypeInt, Initial: &viewsiface.Source{Tag: viewsiface.SourceInput, Input: []uint64{2}}},
		{Name: "last", Type: thing, Initial: &input0},
		{Name: "flag", Type: schema.TypeBool, Initial: lit(viewsiface.Literal{Tag: viewsiface.LiteralBool, Bool: true})},
	}
	same(t, "state", got.State, wantState)
	compare := func(src viewsiface.Source, op uint64, l viewsiface.Literal) viewsiface.Condition {
		return viewsiface.Condition{Tag: viewsiface.ConditionCompare, Compare: viewsiface.Comparison{Source: src, Op: viewsiface.CompareOp(op), Value: l}}
	}
	holds := func(src viewsiface.Source) viewsiface.Condition {
		return viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: src}
	}
	when := &viewsiface.Condition{Tag: viewsiface.ConditionAll, All: []viewsiface.Condition{
		holds(state("last", 0)),
		compare(state("n"), uint64(viewsiface.OpGreater), viewsiface.Literal{Tag: viewsiface.LiteralInt, Int: -3}),
		{Tag: viewsiface.ConditionNot, Not: &viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: input(2)}},
		{Tag: viewsiface.ConditionAny, Any: []viewsiface.Condition{
			compare(input(1), 0, viewsiface.Literal{Tag: viewsiface.LiteralText, Text: "x"}),
			holds(state("flag")),
		}},
	}}
	want := []viewsiface.Element{
		viewsiface.El(viewsiface.Show{Common: viewsiface.Common{ID: "s", When: when}, From: &viewsiface.Source{Tag: viewsiface.SourceState, State: viewsiface.StateRef{Name: "last"}},
			Display: &viewsiface.Display{Fields: [][]uint64{{1}}}}),
		viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Common: viewsiface.Common{ID: "remember"}, Label: "Remember",
			Enabled: &viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: state("q")},
			Write: []viewsiface.Write{{State: "last", From: &input0}, {State: "q", From: ptr(input(1))}, {State: "picked"},
				{State: "flag", From: lit(viewsiface.Literal{Tag: viewsiface.LiteralBool})}}}}),
		viewsiface.El(viewsiface.Form{Command: viewsiface.Command{Common: viewsiface.Common{ID: "rename"}, Call: &viewsiface.Call{Method: rename},
			Write: []viewsiface.Write{{State: "last", From: ptr(item())}}},
			Fields: []viewsiface.FormField{{Path: []uint64{1}, State: "q"}}}),
	}
	// The compare's op is left out where the author leaves it, which is equality.
	want[0].Show.When.All[3].Any[0].Compare.Op = 0
	same(t, "body", got.Body, want)
}

func ptr[T any](v T) *T { return &v }

// dump writes a value of the model compactly, leaving out what is unset.
func dump(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return "nil"
		}
		return "&" + dump(v.Elem())
	case reflect.Slice:
		var parts []string
		for i := range v.Len() {
			parts = append(parts, dump(v.Index(i)))
		}
		return "[" + strings.Join(parts, " ") + "]"
	case reflect.Struct:
		var parts []string
		for i := range v.NumField() {
			if f := v.Field(i); !f.IsZero() {
				parts = append(parts, v.Type().Field(i).Name+":"+dump(f))
			}
		}
		return "{" + strings.Join(parts, " ") + "}"
	}
	return fmt.Sprint(v.Interface())
}

// same reports got and want that differ, as the values of the model that
// they are.
func same(t *testing.T, what string, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\ngot  %s\nwant %s", what, dump(reflect.ValueOf(got)), dump(reflect.ValueOf(want)))
	}
}

// checkViews builds the facet with the statements and reports what its
// diagnostics don't say: a statement whose want is empty compiles.
func checkViews(t *testing.T, cases map[string]string) {
	t.Helper()
	for stmts, want := range cases {
		_, res := build(t, map[string]string{"index.spar": thingsWith(stmts)})
		got := diags(res)
		switch {
		case want == "" && res.Diags.HasErrors():
			t.Errorf("%s:\n%s", stmts, got)
		case want != "" && !strings.Contains(got, want):
			t.Errorf("%s:\ngot  %q\nwant %q", stmts, got, want)
		}
	}
}

// inView is the statement of a view `a` with an input, some state and the
// elements.
func inView(body string) string {
	return `view("a", {input = Thing,
    state = [{name = "n", type = Int}, {name = "q", type = String}, {name = "many", type = String, many = true}, {name = "last", type = Thing}],
    body = [` + body + `]})`
}

// A view that names what its facet lacks, or a facet that has views of two
// kinds, is reported at the place.
func TestViewDiagnostics(t *testing.T) {
	checkViews(t, map[string]string{
		`view("a", {body = [{show = {call = {method = fetch}}}]})`:                                                                               "acme.things has no call fetch",
		`view("a", {input = Gadget, body = []})`:                                                                                                 "acme.things has no type Gadget",
		`view("a", {body = [{show = {call = {method = get, set = [{to = [key], from = "x"}]}}}]})`:                                               "GetInput has no member key",
		`view("a", {body = [{show = {call = {method = list}, display = {fields = [[id], [nope]]}}}]})`:                                           "Thing has no member nope",
		`view("a", {body = [{show = {call = {method = list}, display = {fields = [[parent], [parent, parent]]}}}]})`:                             "", // optionals and the type's own members are followed
		`view("a", {body = [{shows = {}}]})`:                                                                                                     "an element has no member shows",
		`view("a", {body = [{text = "a", divider = {}}]})`:                                                                                       "an element is one of text, show,",
		`view("a", {body = [{text = 3}]})`:                                                                                                       "text is written as text",
		`view("a", {})`:                                                                                                                          "a view has no body",
		`view("A b", {body = []})`:                                                                                                               `"A b" isn't a view name`,
		"view(\"a\", {body = []})\n  view(\"a\", {body = []})":                                                                                   `acme.things has a view named "a" already`,
		"view(\"a\", {body = []})\n  views_from(\"acme.things.views\")":                                                                          `acme.things has view("a", …) already`,
		"views_from(\"acme.things.views\")\n  view(\"a\", {body = []})":                                                                          `acme.things has views_from("acme.things.views") already`,
		"views_from(\"a\")\n  views_from(\"b\")":                                                                                                 `acme.things has views_from("a") already`,
		`view("a", {body = [{link = {facet = "acme.jobs", view = "job", input = {type = Thing, set = []}}}]})`:                                   "leaves the input's type out",
		`view("a", {input = Thing, body = [{link = {facet = "acme.jobs", input = {set = [{to = [], from = {input = []}}]}}}]})`:                  "sets its whole input from one value of a built-in type",
		`view("a", {body = [{link = {facet = "Acme"}}]})`:                                                                                        "that isn't a facet's name",
		`view("a", {input = Thing, body = [{link = {facet = {input = [parent]}}}]})`:                                                             "a link's facet is a String",
		`view("a", {input = Thing, body = [{link = {facet = {input = [id]}, view = "x", input = {set = [{to = [], from = {input = [id]}}]}}}]})`: "",
		`view("a", {body = [{link = {url = "https://example.com"}}]})`:                                                                           "",
	})
}

// A stack's enhancements stand over a body of core elements, which a nested
// stack's own enhancements don't count against, and each requires elements
// (sparrow.views.model.enhancements.baseline_given).
func TestViewEnhancements(t *testing.T) {
	tiles := `[{requires = ["grid"], body = [{grid = {body = [{text = "x"}]}}]}]`
	checkViews(t, map[string]string{
		inView(`{stack = {body = [{text = "x"}, {stack = {body = [{text = "y"}], enhancements = ` + tiles + `}}], enhancements = ` + tiles + `}}`): "",
		inView(`{stack = {body = [{grid = {body = []}}]}}`):                                                                                        "", // no enhancements, no baseline asked
		inView(`{stack = {body = [], enhancements = ` + tiles + `}}`):                                                                              "a stack with enhancements has a body",
		inView(`{stack = {body = [{show = {display = {each = [{metric = {}}]}}}], enhancements = ` + tiles + `}}`):                                 "of text, show, input, action, form, link and stack only",
		inView(`{stack = {body = [{text = "x"}], enhancements = [{requires = ["widget"], body = [{text = "y"}]}]}}`):                               `requires "widget", which is no element`,
		inView(`{stack = {body = [{text = "x"}], enhancements = [{requires = [], body = []}]}}`):                                                   "an enhancement of a stack has a body",
		inView(`{stack = {body = [{text = {id = "t", text = "x"}}], enhancements = [{requires = [], body = [{text = {id = "t", text = "y"}}]}]}}`): `two elements of the view have the id "t"`,
	})
}

// What a view reads at hand: the item, the input, and what a call yields
// (sparrow.views.model.item_at_hand).
func TestViewItemAtHand(t *testing.T) {
	checkViews(t, map[string]string{
		// No input, no item.
		`view("a", {body = [{action = {call = {method = get, set = [{to = [id], from = {item = [id]}}]}}}]})`:  "there is no item at hand",
		`view("a", {body = [{action = {call = {method = get, set = [{to = [id], from = {input = [id]}}]}}}]})`: "the view has no input",
		`view("a", {body = [{text = {text = "x", when = {holds = {item = []}}}}]})`:                            "there is no item at hand",
		`view("a", {body = [{show = {}}]})`:       "a show with no call or source shows the item at hand",
		`view("a", {body = [{record = {}}]})`:     "a record with no call draws the item at hand",
		`view("a", {body = [{collection = {}}]})`: "a collection with no call draws the item at hand",
		// A path follows the type at hand.
		inView(`{action = {call = {method = get, set = [{to = [id], from = {input = [nope]}}]}}}`): "Thing has no member nope",
		// The elements of a display and of a collection see each thing.
		inView(`{show = {call = {method = list}, display = {each = [{action = {call = {method = get, set = [{to = [id], from = {item = [id]}}]}}}]}}}`):                                                                "",
		inView(`{show = {call = {method = list}, display = {each = [{action = {call = {method = get, set = [{to = [id], from = {item = [nope]}}]}}}]}}}`):                                                              "Thing has no member nope",
		inView(`{show = {call = {method = list}, display = {each = [{metric = {path = [size]}}]}}}`):                                                                                                                   "",
		inView(`{collection = {call = {method = list}, actions = [{action = {call = {method = get, set = [{to = [id], from = {item = [id]}}]}, undo = {method = get, set = [{to = [id], from = {item = [id]}}]}}}]}}`): "",
		// A group's actions see the value the group is by.
		inView(`{collection = {call = {method = list}, group = [name], group_actions = [{action = {call = {method = get, set = [{to = [id], from = {item = []}}]}}}]}}`):   "",
		inView(`{collection = {call = {method = list}, group = [name], group_actions = [{action = {call = {method = get, set = [{to = [id], from = {item = [id]}}]}}}]}}`): "string has no member id",
		// What follows a call sees its result: a command's write, its then and its result.
		inView(`{action = {call = {method = rename}, write = [{state = "last", from = {item = []}}]}}`):                                         "",
		inView(`{action = {call = {method = rename}, write = [{state = "last", from = {item = [nope]}}]}}`):                                     "Thing has no member nope",
		inView(`{action = {call = {method = rename}, then = {view = "a", input = {type = Thing, set = [{to = [id], from = {item = [id]}}]}}}}`): "",
		inView(`{action = {call = {method = rename}, result = {fields = [[name], [nope]]}}}`):                                                   "Thing has no member nope",
		`view("a", {body = [{action = {then = {view = "a", input = {type = Thing, set = [{to = [id], from = {item = [id]}}]}}}}]})`:             "there is no item at hand",
		// An action with no call acts on the item at hand, and its undo sees it too.
		inView(`{collection = {call = {method = list}, actions = [{action = {write = [{state = "q", from = {item = [name]}}]}}]}}`):                                   "",
		`view("a", {body = [{action = {call = {method = get, set = [{to = [id], from = "x"}]}, undo = {method = get, set = [{to = [id], from = {item = [id]}}]}}}]})`: "there is no item at hand",
		// A form's initial values come from what its load gives.
		inView(`{form = {call = {method = rename}, load = {method = get, set = [{to = [id], from = {input = [id]}}]}, initial = [{to = [name], from = {item = [name]}}]}}`): "",
		inView(`{form = {call = {method = rename}, fields = [{path = [name], parameters = {facet = [name], method = 1, input = []}}]}}`):                                    "parameters needs a map keyed by strings",
		inView(`{form = {call = {method = rename}, load = {method = get, set = [{to = [id], from = {input = [id]}}]}, initial = [{to = [name], from = {item = [nope]}}]}}`): "Thing has no member nope",
		inView(`{form = {label = "x"}}`): "a form has a call",
		inView(`{form = {call = {method = rename}, fields = [{path = [id], label = "Id"}, {path = [nope]}]}}`): "RenameInput has no member nope",
	})
}

// What a view says of its state is checked: its names, its types, where it is
// read and where it is written (sparrow.language.apis.sparrow.descriptions.view_checks).
func TestViewStateDiagnostics(t *testing.T) {
	checkViews(t, map[string]string{
		`view("a", {state = [{name = "x", type = String}, {name = "x", type = Int}], body = []})`:                                          "the view declares the state x twice",
		`view("a", {state = [{name = "X", type = String}], body = []})`:                                                                    `"X" isn't the name of a value of state`,
		`view("a", {state = [{name = "x", type = Gadget}], body = []})`:                                                                    "acme.things has no type Gadget, and it is no built-in type",
		`view("a", {state = [{name = "x"}], body = []})`:                                                                                   "a state has no type",
		`view("a", {state = [{type = String}], body = []})`:                                                                                "a state has no name",
		`view("a", {state = [{name = "x", type = Thing, many = true}, {name = "z", type = Uuid}, {name = "w", type = Float}], body = []})`: "",
		// A state a view reads or writes is one it declares.
		`view("a", {body = [{input = {state = "nope"}}]})`:                                        "the view declares no state nope",
		`view("a", {body = [{action = {write = [{state = "nope"}]}}]})`:                           "the view declares no state nope",
		`view("a", {body = [{show = {from = {state = {name = "nope"}}}}]})`:                       "the view declares no state nope",
		`view("a", {body = [{text = {text = "x", when = {holds = {state = {name = "nope"}}}}}]})`: "the view declares no state nope",
		inView(`{collection = {call = {method = list}, select = {state = "nope"}}}`):              "the view declares no state nope",
		inView(`{form = {call = {method = rename}, fields = [{path = [name], state = "nope"}]}}`): "the view declares no state nope",
		inView(`{tabs = {state = "nope", tabs = []}}`):                                            "the view declares no state nope",
		// A state starts as a literal or a part of the view's input.
		`view("a", {state = [{name = "a", type = String}, {name = "b", type = String, initial = {state = {name = "a"}}}], body = []})`: "the initial value of a state is a literal or a part of the view's input",
		`view("a", {state = [{name = "b", type = String, initial = {item = []}}], body = []})`:                                         "the initial value of a state is a literal or a part of the view's input",
		`view("a", {input = Thing, state = [{name = "n", type = Int, initial = {input = [name]}}], body = []})`:                        "its initial value is a",
		`view("a", {input = Thing, state = [{name = "n", type = Int, initial = {input = [size]}}], body = []})`:                        "",
		// A value is written into a state of its own type.
		inView(`{action = {write = [{state = "n", from = {input = [name]}}]}}`):                                        "the value written is a",
		inView(`{action = {write = [{state = "q", from = {input = [name]}}, {state = "last", from = {input = []}}]}}`): "",
		inView(`{action = {write = [{state = "many", from = {input = [name]}}]}}`):                                     "the state many holds",
		inView(`{form = {call = {method = rename}, fields = [{path = [name], state = "n"}]}}`):                         "the entry is a",
		inView(`{form = {call = {method = rename}, fields = [{path = [name], state = "q"}]}}`):                         "",
		inView(`{collection = {call = {method = list}, select = {state = "n"}}}`):                                      "a select chooses the key of an entry",
		inView(`{collection = {call = {method = list}, select = {state = "q"}}}`):                                      "",
		inView(`{collection = {call = {method = list}, select = {state = "q", many = true}}}`):                         "a select with many chooses several keys",
		inView(`{collection = {call = {method = list}, select = {state = "many"}}}`):                                   "a select chooses one key, and the state many holds a list",
		inView(`{collection = {call = {method = list}, select = {state = "many", many = true}}}`):                      "",
		inView(`{tabs = {state = "n", tabs = []}}`):                                                                    "the id of the section shown by tabs",
		inView(`{tabs = {state = "q", tabs = []}}`):                                                                    "",
		// An element has one id, written in the grammar, and its enums and
		// literals are what the contract gives.
		inView(`{text = {id = "a", text = "x"}}, {divider = {id = "a"}}`):                                     `two elements of the view have the id "a"`,
		inView(`{text = {id = "a b", text = "x"}}`):                                                           `"a b" isn't an element id`,
		inView(`{notice = {tone = info}}`):                                                                    "a notice has no text",
		inView(`{notice = {tone = fine, text = "x"}}`):                                                        "tone is one of neutral, info, positive, caution, critical",
		inView(`{action = {emphasis = loud}}`):                                                                "emphasis is one of primary, secondary, quiet, danger",
		inView(`{action = {emphasis = danger, menu = maybe}}`):                                                "menu is true or false",
		inView(`{text = {text = "x", when = {compare = {source = {input = [name]}, value = {text = "x"}}}}}`): "a literal is true or false, a whole number or text",
		inView(`{text = {text = "x", when = {holds = {input = []}, not = {holds = {input = []}}}}}`):          "a condition is one of holds, compare, not, all, any",
		inView(`{text = {text = "x", when = {all = {holds = {input = []}}}}}`):                                "all is written as a list",
		inView(`{stack = {axis = vertical, bodys = []}}`):                                                     "a stack has no member bodys",
		inView(`{stack = {axis = vertical}}`):                                                                 "a stack has no body",
	})
}

func TestFollowLog(t *testing.T) {
	for _, tc := range []struct{ old, new, want string }{
		{"layout = log, follow", "layout = list, follow", "follow needs a read-only stream"},
		{"watch_log", "apply_log", "follow needs a read-only stream"},
		{"key = [seq]", "key = [text]", "follow needs an unsigned integer entry key"},
		{"after = [after]", "after = [id]", "after needs an optional unsigned integer"},
		{"after?: u64", "after: u64", "after needs an optional unsigned integer"},
		{`from = "item_1"}]},` + "\n        path = [line]", `from = "item_1"}, {to = [after], from = 1}]}, path = [line]`, "after names a field the call already sets"},
		{"note = [line, text]", "note = [line, seq]", "a follow note is text"},
		{"done = [progress, count]", "done = [line, text]", "a follow done is a number"},
	} {
		_, res := build(t, map[string]string{"index.spar": strings.ReplaceAll(itemsTree, tc.old, tc.new)})
		if got := diags(res); !strings.Contains(got, tc.want) {
			t.Errorf("%s: want %q, got %s", tc.new, tc.want, got)
		}
	}
}

// The paths of a collection, of its items and of what a view does with them
// compile to the tags of the facet's types.
func TestAuthoredCollection(t *testing.T) {
	m := buildOK(t, itemsTree)
	f := m.Facets[0]
	itemID := sparrowType(t, f, "ItemId").ID
	list, get, update, del, stats := sparrowMethod(t, m, "list_items").ID, sparrowMethod(t, m, "get_item").ID, sparrowMethod(t, m, "update_item").ID,
		sparrowMethod(t, m, "delete_item").ID, sparrowMethod(t, m, "stats").ID
	// The tags of Item: id, title, body, state, updated_at, meta, parent; of
	// ItemPage: items, next_page_token; of ListItemsInput: query, page_token, state.
	byID := func(v *viewsiface.View, id string) viewsiface.Element {
		for _, e := range v.Body {
			if e.Tag == viewsiface.ElementCollection && e.Collection.ID == id {
				return e
			}
		}
		t.Fatalf("no collection %q", id)
		return viewsiface.Element{}
	}
	forItem := func(method uint64) *viewsiface.Call {
		return &viewsiface.Call{Method: method, Set: []viewsiface.Assign{{To: []uint64{0}, From: item(0)}}}
	}
	command := func(id, label string, write ...viewsiface.Write) viewsiface.Element {
		return viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Common: viewsiface.Common{ID: id}, Label: label, Write: write}})
	}
	want := viewsiface.El(viewsiface.Collection{
		Common: viewsiface.Common{ID: "all-items", When: &viewsiface.Condition{Tag: viewsiface.ConditionNot, Not: &viewsiface.Condition{Tag: viewsiface.ConditionCompare,
			Compare: viewsiface.Comparison{Source: state("zoom"), Op: viewsiface.OpLess, Value: viewsiface.Literal{Tag: viewsiface.LiteralInt, Int: 1}}}}},
		Call: &viewsiface.Call{Method: list}, Path: []uint64{0}, Key: []uint64{0},
		Item:    &viewsiface.Item{Title: []uint64{1}, Subtitle: []uint64{2}, Summary: []uint64{2}, Status: []uint64{3}, Time: []uint64{4}, Person: []uint64{1}, Image: []uint64{1}, Badges: [][]uint64{{3}}},
		Columns: [][]uint64{{1}, {3}}, Layout: viewsiface.LayoutTable, Group: []uint64{3}, Density: viewsiface.DensityCompact, Search: true,
		Sort: []viewsiface.Sort{{Path: []uint64{1}, Label: "Title", Descending: true}},
		Open: &viewsiface.ViewLink{View: "item", Input: &viewsiface.ViewInput{Type: itemID, Set: []viewsiface.Assign{{To: []uint64{}, From: item(0)}}}},
		Actions: []viewsiface.Element{viewsiface.El(viewsiface.Action{
			Command: viewsiface.Command{Common: viewsiface.Common{ID: "delete"}, Call: forItem(del), Icon: "trash", Emphasis: viewsiface.EmphasisDanger}, Undo: forItem(update)})},
		Commands:     []viewsiface.Element{viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Common: viewsiface.Common{ID: "reload"}, Call: &viewsiface.Call{Method: stats}, Label: "Reload"}})},
		Bulk:         []viewsiface.Element{command("forget", "Forget the chosen", viewsiface.Write{State: "chosen"})},
		GroupActions: []viewsiface.Element{command("publish-all", "Publish all", viewsiface.Write{State: "pick", From: ptr(item())})},
		Add: &viewsiface.Form{Command: viewsiface.Command{Common: viewsiface.Common{ID: "new"}, Call: &viewsiface.Call{Method: update}, Label: "New"}, Fields: []viewsiface.FormField{
			{Path: []uint64{1}, Label: "Title", Help: "Its title.", Control: viewsiface.ControlMultiline, Placeholder: "A title",
				When: &viewsiface.Condition{Tag: viewsiface.ConditionHolds, Holds: state("agree")}},
			{Path: []uint64{2}, Control: viewsiface.ControlChoice, Choices: []viewsiface.Choice{{Value: viewsiface.Literal{Tag: viewsiface.LiteralText, Text: "draft"}, Label: "Draft", Icon: "pencil"}},
				Options: &viewsiface.Collection{Call: &viewsiface.Call{Method: list}, Path: []uint64{0}}},
		}},
		Query: []uint64{0}, Filters: []viewsiface.FormField{{Path: []uint64{2}, Label: "State", State: "pick"}},
		Page: &viewsiface.Paging{Token: []uint64{1}, Next: []uint64{1}}, Empty: "No items yet.",
		Select: &viewsiface.Selection{State: "chosen", Many: true}, Each: []viewsiface.Element{viewsiface.El(viewsiface.Text{Text: "an item"})},
	})
	same(t, "collection", byID(authored(t, m, ""), "all-items"), want)
	// A stream is kept by a key, an entry's removal is the key of the entry
	// to drop, and a thing stands under its parent.
	live := viewsiface.El(viewsiface.Collection{Common: viewsiface.Common{ID: "live"}, Call: &viewsiface.Call{Method: sparrowMethod(t, m, "watch_items").ID},
		Path: []uint64{0}, Key: []uint64{0}, Remove: []uint64{1}, Parent: []uint64{6}})
	same(t, "live collection", byID(authored(t, m, ""), "live"), live)
	log := byID(authored(t, m, ""), "log").Collection
	same(t, "log key", log.Key, []uint64{0})
	same(t, "follow", log.Follow, &viewsiface.Follow{After: []uint64{1}, Done: []uint64{4, 0}, Total: []uint64{4, 1}, Note: []uint64{3, 1}})
	// A record shows one thing: its paths start at what its call gives.
	rec := authored(t, m, "item").Body[0]
	wantRec := viewsiface.El(viewsiface.Record{Common: viewsiface.Common{ID: "item"}, Call: &viewsiface.Call{Method: get, Set: []viewsiface.Assign{{To: []uint64{0}, From: input()}}},
		Path: []uint64{}, Item: &viewsiface.Item{Title: []uint64{1}}, Groups: []viewsiface.FieldGroup{{Title: "Facts", Fields: [][]uint64{{3}, {4}}, Columns: 2}},
		Actions: rec.Record.Actions})
	same(t, "record", rec, wantRec)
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

acme_things: sparrow.facet("acme.things") {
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
		call := viewsiface.Call{Method: sparrowMethod(t, m, "forget").ID, Set: []viewsiface.Assign{{To: []uint64{0}, From: item(0, 0)}}}
		return viewsiface.El(viewsiface.Action{Command: viewsiface.Command{Call: &call, Label: "Forget"}})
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
		m := buildOK(t, watchView(display))
		same(t, display, authored(t, m, "").Body[0].Show.Display, want(m))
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

// A facet writes its places with nav(…), in the order written, in its
// sparrow.navigation annotation, with the thing at hand of each
// (sparrow.language.apis.sparrow.descriptions.authored_navigation).
func TestAuthoredNavigation(t *testing.T) {
	m := buildOK(t, thingsWith(`
  nav("things", {kind = collection, title = "Things", purpose = browse,
    collection = {call = {method = list}, open = {view = "history", input = {type = Thing, set = [{to = [id], from = {item = [id]}}]}}}})
  nav("history", {kind = page, for = {kind = "thing"}, title = "History",
    open = {view = "history", input = {type = Thing, set = [{to = [id], from = {item = []}}]}},
    badge = {call = {method = count, set = [{to = [parent], from = {item = []}}]}}})
  nav("history.later", {kind = page, in = {node = "history"},
    open = {view = "history", input = {type = Thing, set = [{to = [id], from = {item = []}}]}}})
  nav("hosts", {kind = page, for = {kind = "space", facet = "acme.spaces"},
    open = {view = "history", input = {type = Thing, set = [{to = [id], from = {item = []}}]}}})
  nav("settings", {kind = area, in = {node = "main", facet = "acme.hub"}})`))
	f := m.Facets[0]
	thing := sparrowType(t, f, "Thing").ID
	list, count := sparrowMethod(t, m, "list").ID, sparrowMethod(t, m, "count").ID
	history := &viewsiface.ViewLink{View: "history", Input: &viewsiface.ViewInput{Type: thing, Set: []viewsiface.Assign{{To: []uint64{0}, From: item()}}}}
	nav, err := viewsiface.DecodeNavigation(f.Def.Annotations[viewsiface.NavigationAnnotation])
	if err != nil {
		t.Fatal(err)
	}
	same(t, "nodes", nav.Nodes, []viewsiface.NavNode{
		{ID: "things", Kind: viewsiface.NodeCollection, Title: "Things", Purpose: viewsiface.PurposeBrowse, Collection: &viewsiface.Collection{Call: &viewsiface.Call{Method: list},
			Open: &viewsiface.ViewLink{View: "history", Input: &viewsiface.ViewInput{Type: thing, Set: []viewsiface.Assign{{To: []uint64{0}, From: item(0)}}}}}},
		{ID: "history", Kind: viewsiface.NodePage, Title: "History", For: &viewsiface.ThingKind{Kind: "thing"}, Open: history,
			Badge: &viewsiface.Badge{Call: viewsiface.Call{Method: count, Set: []viewsiface.Assign{{To: []uint64{0}, From: item()}}}}},
		{ID: "history.later", Kind: viewsiface.NodePage, In: &viewsiface.NodeRef{Node: "history"}, Open: history},
		{ID: "hosts", Kind: viewsiface.NodePage, For: &viewsiface.ThingKind{Kind: "space", Facet: "acme.spaces"}, Open: history},
		{ID: "settings", Kind: viewsiface.NodeArea, In: &viewsiface.NodeRef{Node: "main", Facet: "acme.hub"}},
	})
	// The hub reads the nodes back as the facet's own.
	if got := viewsiface.AuthoredNodes(f.Def.Annotations); len(got) != 5 {
		t.Errorf("the hub reads %d nodes", len(got))
	}
}

// A facet that names its views provider writes its places beside, and a facet
// with no nav(…) writes none.
func TestNavigationBesideViewsFrom(t *testing.T) {
	m := buildOK(t, thingsWith("views_from(\"acme.things.views\")\n  nav(\"a\", {kind = page})"))
	ann := m.Facets[0].Def.Annotations
	if _, ok := ann[viewsiface.NavigationAnnotation]; !ok || len(ann[viewsiface.Annotation]) == 0 {
		t.Errorf("annotations %v", ann)
	}
	if _, ok := buildOK(t, thingsWith(`view("", {body = []})`)).Facets[0].Def.Annotations[viewsiface.NavigationAnnotation]; ok {
		t.Error("a facet with no nav(…) has a sparrow.navigation")
	}
}

// What a node names wrongly is reported at its place.
func TestNavigationDiagnostics(t *testing.T) {
	open := `open = {view = "x", input = {type = Thing, set = [{to = [id], from = {item = ITEM}}]}}`
	at := func(item string) string { return strings.Replace(open, "ITEM", item, 1) }
	checkViews(t, map[string]string{
		"nav(\"a\", {kind = page})\n  nav(\"a\", {kind = page})":             `two nodes of acme.things have the id "a"`,
		`nav("A_b", {kind = page})`:                                          `"A_b" isn't a node id`,
		`nav("a.b-c.1", {kind = page})`:                                      "",
		`nav("", {kind = page})`:                                             "a nav node has no id",
		`nav("a", 3)`:                                                        "a nav node is written as a map",
		`nav("a", {})`:                                                       "a nav node has no kind",
		`nav("a", {kind = tab})`:                                             "kind is one of page, area, collection, set",
		`nav("a", {kind = page, nope = 1})`:                                  "a nav node has no member nope",
		`nav("a", {id = "b", kind = page})`:                                  "a node has no id of its own to write",
		`nav("a", {facet = "acme.x", kind = page})`:                          "a node has no facet of its own to write",
		`nav("a", {kind = page, in = {node = "a"}, for = {kind = "thing"}})`: "a node stands in a node or for a kind of thing, not both",
		`nav("a", {kind = page, in = {node = "nope"}})`:                      `has no node "nope" for the node "a" to stand in`,
		`nav("a", {kind = page, in = {node = "nope", facet = "acme.x"}})`:    "",
		`nav("a", {kind = page, in = {}})`:                                   "a node ref has no node",
		`nav("a", {kind = page, for = {kind = "gadget"}})`:                   `has no thing of the kind "gadget"`,
		`nav("a", {kind = page, for = {kind = "gadget", facet = "acme.x"}})`: "",
		`nav("a", {kind = page, for = {kind = "thing"}})`:                    "",
		// A kind and a collection go together.
		`nav("a", {kind = collection})`:                                                   "a node of this kind holds a collection",
		`nav("a", {kind = set})`:                                                          "a node of this kind holds a collection",
		`nav("a", {kind = page, collection = {call = {method = list}}})`:                  "only a node of kind collection or set holds a collection",
		`nav("a", {kind = set, collection = {call = {method = list}}})`:                   "",
		`nav("a", {kind = collection, collection = {call = {method = nope}}})`:            "acme.things has no call nope",
		`nav("a", {kind = collection, collection = {call = {method = list}, empty = 1}})`: "empty is written as text",
		// A node's calls and links read the thing at hand: none outside a
		// thing, the key under one, in the nodes below it, and nothing
		// known of another facet's.
		`nav("a", {kind = page, ` + at(`[]`) + `})`:                                                                                                      "there is no item at hand",
		`nav("a", {kind = page, for = {kind = "thing"}, ` + at(`[]`) + `})`:                                                                              "",
		`nav("a", {kind = page, for = {kind = "thing"}, ` + at(`[nope]`) + `})`:                                                                          "string has no member nope",
		`nav("a", {kind = page, for = {kind = "gadget", facet = "acme.x"}, ` + at(`[]`) + `})`:                                                           "",
		`nav("a", {kind = page, for = {kind = "gadget", facet = "acme.x"}, ` + at(`[id]`) + `})`:                                                         "is of another facet",
		`nav("a", {kind = page, in = {node = "p", facet = "acme.x"}, ` + at(`[]`) + `})`:                                                                 "",
		"nav(\"p\", {kind = page, for = {kind = \"thing\"}})\n  nav(\"a\", {kind = page, in = {node = \"p\"}, " + at(`[]`) + "})":                        "",
		"nav(\"p\", {kind = page, for = {kind = \"thing\"}})\n  nav(\"a\", {kind = page, in = {node = \"p\"}, " + at(`[nope]`) + "})":                    "string has no member nope",
		"nav(\"a\", {kind = page, in = {node = \"p\"}, " + at(`[]`) + "})\n  nav(\"p\", {kind = page, for = {kind = \"thing\"}})":                        "",
		`nav("a", {kind = page, for = {kind = "thing"}, badge = {path = [x]}})`:                                                                          "a badge has no call",
		`nav("a", {kind = page, for = {kind = "thing"}, badge = {call = {method = nope}}})`:                                                              "acme.things has no call nope",
		`nav("a", {kind = page, for = {kind = "thing"}, badge = {call = {method = count, set = [{to = [parent], from = {item = []}}]}, path = [nope]}})`: "int has no member nope",
		`nav("a", {kind = page, files = [{facet = "acme.files", path = {item = []}}]})`:                                                                  "there is no item at hand",
		`nav("a", {kind = collection, collection = {call = {method = list}}, files = [{path = {item = [id]}}]})`:                                         "",
		`nav("a", {kind = collection, collection = {call = {method = list}}, files = [{path = {item = [nope]}}]})`:                                       "has no member nope",
		`nav("a", {kind = page, files = [{facet = "acme.files", label = "Files"}]})`:                                                                     "",
		`nav("a", {kind = page, open = {view = "x", input = {type = Thing, set = [{to = [id], from = {state = {name = "s"}}}]}}})`:                       "the view declares no state s",
	})
}
