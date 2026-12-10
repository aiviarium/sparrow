package rpc_test

import (
	"bytes"
	"encoding/hex"
	"reflect"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/cbor"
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
      {group = {title = "More", body = [{link = {view = ""}}]}},
    ],
  })
}
`

// An authored view lands in the facet's sparrow.views annotation as
// viewsiface reads it, with the ids the facet gives what it names.
func TestAuthoredViews(t *testing.T) {
	m, res := build(t, map[string]string{"index.heron": thingsTree})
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
	rename2 := viewsiface.Call{Method: rename, Set: []viewsiface.Assign{{To: []uint64{id}, From: item(id)}, {To: []uint64{name}, From: text("x")}}}
	want := map[string]*viewsiface.View{
		"": {Body: []viewsiface.Element{{Tag: viewsiface.ElementLink, Link: viewsiface.ViewLink{View: "thing", Label: "A thing",
			Input: &viewsiface.ViewInput{Type: thing, Set: []viewsiface.Assign{{To: []uint64{id}, From: text("t_1")}}}}}}},
		"thing": {Title: "Thing", Input: thing, Body: []viewsiface.Element{
			{Tag: viewsiface.ElementText, Text: "A thing."},
			{Tag: viewsiface.ElementShow, Show: viewsiface.Show{
				Call:    &viewsiface.Call{Method: get, Set: []viewsiface.Assign{{To: []uint64{id}, From: viewsiface.Source{Tag: viewsiface.SourceInput, Path: []uint64{id}}}}},
				Display: &viewsiface.Display{Fields: [][]uint64{{name}, {size}}}}},
			{Tag: viewsiface.ElementShow, Show: viewsiface.Show{
				Call: &viewsiface.Call{Method: list},
				Display: &viewsiface.Display{Each: []viewsiface.Element{
					{Tag: viewsiface.ElementAction, Form: viewsiface.Form{Call: rename2, Label: "Reset", Confirm: "Sure?"}}}}}},
			{Tag: viewsiface.ElementForm, Form: viewsiface.Form{Call: viewsiface.Call{Method: rename},
				Then: &viewsiface.ViewLink{View: "thing", Input: &viewsiface.ViewInput{Type: thing, Set: []viewsiface.Assign{{To: []uint64{id}, From: item(id)}}}}}},
			{Tag: viewsiface.ElementGroup, Group: viewsiface.Group{Title: "More", Body: []viewsiface.Element{{Tag: viewsiface.ElementLink}}}},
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
	inline, res := build(t, map[string]string{"index.heron": thingsTree})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	m, res := build(t, map[string]string{"index.heron": strings.Replace(thingsTree, `sparrow.facet("acme.things", case = camel)`, `sparrow.facet("acme.things", case = camel, view_assets = true)`, 1)})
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
	_, res := build(t, map[string]string{"index.heron": shead + `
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
	m, res := build(t, map[string]string{"index.heron": shead + `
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
		`view("a", {body = [{show = {call = {method = fetch}}}]})`:                                                    "acme.things has no call fetch",
		`view("a", {input = Gadget, body = []})`:                                                                      "acme.things has no type Gadget",
		`view("a", {body = [{show = {call = {method = get, set = [{to = [key], from = {value = {text = "x"}}}]}}}]})`: "GetInput has no member key",
		`view("a", {body = [{show = {call = {method = list}, display = {fields = [[id], [nope]]}}}]})`:                "Thing has no member nope",
		`view("a", {body = [{action = {call = {method = get, set = [{to = [id], from = {item = [id]}}]}}}]})`:         "the item at hand has no member id: there is no value to follow it from",
		`view("a", {body = [{action = {call = {method = get, set = [{to = [id], from = {input = [id]}}]}}}]})`:        "the view's input has no member id",
		`view("a", {body = [{show = {call = {method = list}, display = {fields = [[parent], [parent, parent]]}}}]})`:  "", // optionals and the type's own members are followed
		`view("a", {body = [{shows = {}}]})`:                                                                          "an element has no member shows",
		`view("A b", {body = []})`:                                                                                    `"A b" isn't a view name`,
		"view(\"a\", {body = []})\n  view(\"a\", {body = []})":                                                        `acme.things has a view named "a" already`,
		"view(\"a\", {body = []})\n  views_from(\"acme.things.views\")":                                               `acme.things has view("a", …) already`,
		"views_from(\"acme.things.views\")\n  view(\"a\", {body = []})":                                               `acme.things has views_from("acme.things.views") already`,
		"views_from(\"a\")\n  views_from(\"b\")":                                                                      `acme.things has views_from("a") already`,
	} {
		_, res := build(t, map[string]string{"index.heron": facet(stmts)})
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
