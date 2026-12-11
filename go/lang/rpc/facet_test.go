package rpc_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/lang/rpc"
	"github.com/aiviarium/sparrow/go/schema"
)

const fhead = "import(\"std/schema@1\", \"std/types@3\", \"std/sparrow@3\", \"std/http@3\", \"std/jsonrpc@3\", \"std/proto@3\")\n"

func facetNamed(t *testing.T, m *rpc.Model, name string) *rpc.SparrowFacet {
	t.Helper()
	for _, f := range m.Facets {
		if f.Name == name {
			return f
		}
	}
	var have []string
	for _, f := range m.Facets {
		have = append(have, f.Name)
	}
	t.Fatalf("no facet %s, only %v", name, have)
	return nil
}

// route is a bridge route as `VERB /path`.
func route(r *bridge.Route) string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	b.WriteString(r.Verb)
	for _, s := range r.Segments {
		b.WriteString("/")
		if s.Param != "" {
			b.WriteString(":" + s.Param)
		} else {
			b.WriteString(s.Lit)
		}
	}
	return b.String()
}

// A service nothing names is a facet: named after its packages, versioned
// as the innermost one, one service of id 0 whose methods carry the flags
// their shapes need, and with no binding annotations, so the bridges serve
// it by their defaults.
func TestDefaultFacet(t *testing.T) {
	m, res := build(t, map[string]string{"index.spar": fhead + `
shop: package(version = "2.1") {
  orders: service {
    place_order(item_id: String, qty: Int): call(Order)
    cancel(id: String): notification
    watch(id: String): call(Stream(Order))
  }

  Order: type {
    id: String
    created_at: Int
  }
}
`})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	f := facetNamed(t, m, "shop.orders")
	if f.Version != "2.1.0" || !f.Camel || f.Def == nil || len(f.Services) != 1 || f.Services[0].Name != "Orders" || f.Services[0].ID != 0 {
		t.Fatalf("facet: %+v", f)
	}
	for name, want := range map[string]string{"placeOrder": "unary:", "cancel": "notification:notification", "watch": "server:output_end"} {
		me := sparrowMethod(t, m, name)
		if got := me.Shape() + ":" + strings.Join(me.FlagNames(), ","); got != want {
			t.Errorf("%s is %s, want %s", name, got, want)
		}
	}
	if sparrowField(t, sparrowType(t, f, "Order"), "createdAt") == nil {
		t.Error("a default facet is in camel case")
	}
	bf := bridge.For(f.Def)
	for _, name := range []string{"placeOrder", "cancel", "watch"} {
		me := bf.Lookup("Orders." + name)
		if me == nil || me.Default == nil || me.Route != nil {
			t.Errorf("%s: the default route alone: %+v", name, me)
		}
	}
	for k := range f.Def.Annotations {
		if strings.HasPrefix(k, "sparrow.http") || strings.HasPrefix(k, "sparrow.jsonrpc") || strings.HasPrefix(k, "sparrow.proto") {
			t.Errorf("a service with no binding has the annotation %s", k)
		}
	}
}

// The facet name is the packages outermost first, then the service, each in
// lower case with `_` written `-`, and the service left out where it is the
// innermost package's. A package without a version gives 1.0.0.
func TestDefaultFacetNames(t *testing.T) {
	for src, want := range map[string]string{
		"notes: package(version = \"1.4\") {\n  notes: service {\n    a(): call\n  }\n}\n": "notes@1.4.0",
		"x_y: service {\n  a(): call\n}\n":                                                 "x-y@1.0.0",
		"acme: package(version = \"3\") {\n  shop_front: package(version = \"1.2.3\") {\n    order_book: service {\n      a(): call\n    }\n  }\n}\n": "acme.shop-front.order-book@1.2.3",
		"acme: package(version = \"3.0\") {\n  inner: package {\n    inner: service {\n      a(): call\n    }\n  }\n}\n":                              "acme.inner@1.0.0",
		"shop: package(version = \"2.1\") {\n  orders: service {\n    a(): call\n  }\n  refunds: service {\n    a(): call\n  }\n}\n":                  "shop.orders@2.1.0 shop.refunds@2.1.0",
	} {
		m, res := build(t, map[string]string{"index.spar": fhead + src})
		if res.Diags.HasErrors() {
			t.Errorf("%q: %s", src, diags(res))
			continue
		}
		var got []string
		for _, f := range m.Facets {
			got = append(got, f.Name+"@"+f.Version)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%q: facets %v, want %s", src, got, want)
		}
	}
}

// A sparrow.facet block that names a service takes it from the default
// facets, and a name of Sparrow's own is its to write.
func TestDefaultFacetOverride(t *testing.T) {
	const svc = "x: service {\n  a(): call\n}\n"
	m, res := build(t, map[string]string{"index.spar": fhead + svc + "y: service {\n  b(): call\n}\nf: sparrow.facet(\"acme.f\") {\n  service(x) {\n    a = method<idempotent>()\n  }\n}\n"})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	var names []string
	for _, f := range m.Facets {
		names = append(names, f.Name)
	}
	if strings.Join(names, " ") != "y acme.f" {
		t.Errorf("facets %v: x is in acme.f alone", names)
	}
	_, res = build(t, map[string]string{"index.spar": fhead + "sparrow: service {\n  a(): call\n}\n"})
	if got := diags(res); !strings.Contains(got, "sparrow would be the facet sparrow, a name of Sparrow's own") {
		t.Errorf("a reserved name: %q", got)
	}
}

const ifaceSrc = fhead + `
Names: type {
  names: List(String)
}

keys: service {
  /// Lists the keys.
  list_keys(): call(Names)
  drop_key(name: String): call
}

vault: service(implements = [keys]) {
  rotate_key(name: String): call
}
`

// A service another implements is a service interface: the lock holds its
// ids, the implementing facet carries its hash, and dropping a member of the
// released one is an error.
func TestServiceInterface(t *testing.T) {
	dir := t.TempDir()
	m, res := writeTree(t, dir, map[string]string{"index.spar": ifaceSrc})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	if len(m.Interfaces) != 1 || m.Interfaces[0].Name != "keys" || m.Interfaces[0].IfaceDef == nil {
		t.Fatalf("interfaces: %+v", m.Interfaces)
	}
	if len(m.Facets) != 1 || m.Facets[0].Name != "vault" {
		t.Fatalf("facets: %+v: the interface has none of its own", m.Facets)
	}
	vault := m.Facets[0]
	if vault.Implements != m.Interfaces[0] {
		t.Fatalf("vault implements %v", vault.Implements)
	}
	if !bytes.Equal(vault.Def.Implements, m.Interfaces[0].Hash) {
		t.Errorf("the facet lists %x, not its interface's hash %x", vault.Def.Implements, m.Interfaces[0].Hash)
	}
	lock, err := m.SparrowLockFor()
	if err != nil || !strings.Contains(string(lock), `"interface": true`) || !strings.Contains(string(lock), `"name": "keys"`) {
		t.Fatalf("lock: %v\n%s", err, lock)
	}
	if err := os.WriteFile(filepath.Join(dir, rpc.SparrowLockFile), lock, 0o644); err != nil {
		t.Fatal(err)
	}

	// Reordering the service moves no id, since the lock holds them.
	flipped := strings.Replace(ifaceSrc, "  list_keys(): call(Names)\n  drop_key(name: String): call\n", "  drop_key(name: String): call\n  list_keys(): call(Names)\n", 1)
	m2, res := writeTree(t, dir, map[string]string{"index.spar": flipped})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	if !bytes.Equal(m2.Interfaces[0].Hash, m.Interfaces[0].Hash) {
		t.Error("reordering the interface's source moved its hash")
	}
	// Doc comments are no part of an interface.
	m3, _ := writeTree(t, dir, map[string]string{"index.spar": strings.Replace(ifaceSrc, "/// Lists the keys.", "/// Lists them.", 1)})
	if !bytes.Equal(m3.Interfaces[0].Hash, m.Interfaces[0].Hash) {
		t.Error("a doc comment moved the interface's hash")
	}

	// A member added takes the next id, and the released ones keep theirs.
	added := strings.Replace(ifaceSrc, "  list_keys(): call(Names)\n", "  add_key(name: String): call\n  list_keys(): call(Names)\n", 1)
	m4, res := writeTree(t, dir, map[string]string{"index.spar": added})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	ids := map[string]uint64{}
	for _, me := range m4.Interfaces[0].IfaceDef.Services[0].Methods {
		ids[me.Name] = me.ID
	}
	if ids["listKeys"] != 0 || ids["dropKey"] != 1 || ids["addKey"] != 2 {
		t.Errorf("ids %v: the released methods keep theirs and a new one takes the next", ids)
	}

	// Dropping one is an error: facets implement the interface.
	dropped := strings.Replace(ifaceSrc, "  drop_key(name: String): call\n", "", 1)
	_, res = writeTree(t, dir, map[string]string{"index.spar": dropped})
	if got := diags(res); !strings.Contains(got, "keys lost dropKey, a method of the released keys 1.0.0, which facets implement: keep it, or raise the major version") {
		t.Errorf("a dropped method: %q", got)
	}
}

// A binding of one protocol is written once for a service.
func TestBridgedTwice(t *testing.T) {
	_, res := build(t, map[string]string{"index.spar": fhead + `
x: service {
  a(): call
}

x_one: http.binding(x) {
  a = get("/a")
}

x_two: http.binding(x) {
  a = get("/b")
}

x_rpc: jsonrpc.binding(x) {}
x_grpc: proto.service(x, "a.v1") {}
`})
	got := diags(res)
	if !strings.Contains(got, "x has a http binding already, x_one: a facet carries one mapping for each protocol") || strings.Count(got, "carries one mapping") != 1 {
		t.Errorf("two http bindings:\n%s", got)
	}
}

// A binding places what its call declares and adds nothing.
func TestUndeclaredMember(t *testing.T) {
	for src, want := range map[string]string{
		"x: service {\n  a(id: String): call\n}\nx_http: http.binding(x) {\n  a = get(\"/a/:id\", tenant = header(\"Tenant\"))\n}\n":      "a has no parameter tenant: a binding places what its call declares and adds nothing",
		"x: service {\n  a(): call(T)\n}\nT: type {\n  b: String\n}\nx_grpc: proto.service(x, \"a.v1\") {\n  field(T.c, 1)\n}\n":          "T has no member c",
		"x: service {\n  a(): call(T)\n}\nT: type {\n  b: String\n}\nx_rpc: jsonrpc.binding(x) {\n  a = method(\"a\", p = params())\n}\n": "has no parameter p",
	} {
		_, res := build(t, map[string]string{"index.spar": fhead + src})
		if got := diags(res); !strings.Contains(got, want) {
			t.Errorf("%q:\ngot  %q\nwant %q", src, got, want)
		}
	}
}

// parcels: the facet a service's bindings write, as the hub's bridges read
// it from the file generated for it, serves the routes and the names the
// bindings gave.
func TestParcelsBridged(t *testing.T) {
	m, _ := parcels(t)
	files, err := m.SparrowFiles()
	if err != nil {
		t.Fatal(err)
	}
	var def *schema.Facet
	for _, f := range files {
		if f.Path == "acme.parcels.sparrow" {
			if def, err = schema.DecodeFacet(f.Content); err != nil {
				t.Fatal(err)
			}
		}
	}
	if def == nil {
		t.Fatal("no file for acme.parcels")
	}
	bf := bridge.For(def)
	if bf.BasePath != "/v1" {
		t.Errorf("base path %q", bf.BasePath)
	}
	routes := map[string]string{}
	for _, me := range bf.Methods {
		routes[me.Def.Name] = route(me.Route)
	}
	for name, want := range map[string]string{
		"getParcel":   "GET/v1/parcels/:id",
		"createLabel": "POST/v1/parcels",
		"watchParcel": "GET/v1/parcels/:id/events",
		"uploadScans": "",
		"navigate":    "",
	} {
		if routes[name] != want {
			t.Errorf("%s: route %q, want %q", name, routes[name], want)
		}
	}
	if me := bf.Lookup("getParcel"); me == nil || len(me.Route.Params) != 2 || me.Route.Params[1].Place != bridge.InHeader || me.Route.Params[1].Name != "Tenant" {
		t.Errorf("getParcel places the tenant in a header: %+v", me.Route)
	}
	names := map[string]string{}
	for _, me := range bf.Methods {
		if r, ok := bridge.Annotation(me.Def.Annotations, "sparrow.jsonrpc"); ok {
			names[me.Def.Name], _ = r.Text("name")
		}
	}
	if len(names) != 1 || names["getParcel"] != "parcels.get" {
		t.Errorf("JSON-RPC names %v: the others keep their Sparrow names", names)
	}
}

// What a binding gives a call it has no entry for: every call of the
// service is a gRPC method of its name in upper camel case with its fields
// numbered by tag plus one, a notification none, and `only` leaves out the
// calls without an entry.
func TestBindingDefaults(t *testing.T) {
	m, res := build(t, map[string]string{"index.spar": fhead + `
x: service {
  get_item(id: String): call(Item)
  poke(): notification
  list_items(): call(Stream(Item))
}

Item: type {
  id: String
  name: String
}

x_grpc: proto.service(x, "a.v1") {}

y: service {
  a(): call
  b(): call
}

y_grpc: proto.service<only>(y, "b.v1") {
  a = method()
}
`})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	var got []string
	for _, s := range m.Services {
		var ms []string
		for _, me := range s.Methods {
			ms = append(ms, me.Name)
		}
		got = append(got, s.Name+":"+strings.Join(ms, ","))
	}
	if strings.Join(got, " ") != "XService:GetItem,ListItems YService:A" {
		t.Errorf("services %v", got)
	}
	item := message(t, m, "a.v1", "Item")
	if field(t, item, "id").Number != 1 || field(t, item, "name").Number != 2 {
		t.Errorf("numbers: %+v %+v", field(t, item, "id"), field(t, item, "name"))
	}
}

// A facet block describes itself, also where it implements an interface: its
// `@display`, `@icon` and doc comment are its own sparrow.title, sparrow.icon
// and sparrow.doc, an annotation its body writes stands, and the interface's hash
// doesn't move.
func TestFacetDescriptions(t *testing.T) {
	const tree = `import("std/types@3", "std/sparrow@3")

things: service {
  list(): call(List(String))
}

things_v1: sparrow.interface("acme.things", version = "1.0.0", case = camel) {
  service(things, id = 0, name = "Things") {
    list = method<idempotent>(0)
  }
}

%s
acme_things: sparrow.facet("acme.things", implements = things_v1) {
%s
}
`
	const described = "/// Things, kept \\<safe>.\n@display(\"Things\")\n@icon(\"box\")"
	facet := func(head, body string) (*rpc.SparrowFacet, *rpc.SparrowFacet) {
		t.Helper()
		m, res := build(t, map[string]string{"index.spar": fmt.Sprintf(tree, head, body)})
		if res.Diags.HasErrors() {
			t.Fatal(diags(res))
		}
		return m.SparrowInterfaceByName("acme.things"), m.SparrowFacetByName("acme.things")
	}

	plainIface, plain := facet("", "")
	for _, k := range []string{"sparrow.title", "sparrow.icon", "sparrow.doc"} {
		if _, ok := plain.Def.Annotations[k]; ok {
			t.Errorf("a facet with nothing written has %s", k)
		}
	}

	iface, f := facet(described, "")
	for k, want := range map[string]string{"sparrow.title": "Things", "sparrow.icon": "box", "sparrow.doc": "Things, kept <safe>."} {
		if got := ann(f.Def.Annotations, k); got != want {
			t.Errorf("%s is %v, want %q", k, got, want)
		}
	}
	if !bytes.Equal(iface.Hash, plainIface.Hash) {
		t.Error("the facet's descriptions moved its interface's hash")
	}
	if !bytes.Equal(f.Def.Implements, iface.Hash) {
		t.Errorf("the facet lists %x, not its interface's hash %x", f.Def.Implements, iface.Hash)
	}
	if bytes.Equal(f.Hash, plain.Hash) {
		t.Error("the facet's own hash covers what it says about itself")
	}

	_, own := facet(described, `  annotation("sparrow.doc", "Written in the body.")`)
	if got := ann(own.Def.Annotations, "sparrow.doc"); got != "Written in the body." {
		t.Errorf("sparrow.doc is %v: what the body writes stands", got)
	}

	// Its ids and releases are its interface's, so sparrow.lock has no entry for it.
	m, _ := build(t, map[string]string{"index.spar": fmt.Sprintf(tree, described, "")})
	if lock, err := m.SparrowLockFor(); err != nil || lock != nil {
		t.Errorf("sparrow.lock of a tree whose facet implements an interface: %s %v", lock, err)
	}
}

// A facet that implements an interface carries the descriptions of every type,
// field, variant and value of the tree, which the interface, whose hash is the
// contract, does not: titles, docs, constraints and the meanings.
// (sparrow.language.apis.sparrow.descriptions.description_annotations and
// service_interfaces.)
func TestImplementingFacetCarriesDescriptions(t *testing.T) {
	const tree = `import("std/types@3", "std/sparrow@3")

things: service {
  /// Finds a thing.
  @display("Find")
  get(id: ThingId): call(Thing)
}

ThingId = String

/// Whether a thing is there.
ThingState: enum {
  /// Not there yet.
  @tone(info)
  @display("Waiting")
  pending: Self
  @tone(critical)
  gone: Self
}

/// A thing.
@icon("box")
Thing: type {
  /// Its key.
  id: ThingId
  /// What it's called.
  @length(max = 40)
  name: String
  @unit("By") size: Int
  state: ThingState
}

things_v1: sparrow.interface("acme.things", version = "1.0.0", case = camel) {
  service(things, id = 0, name = "Things") {
    get = method<idempotent>(0)
  }
  ThingId = alias(64)
  Thing = struct(65)
  ThingState = enum(66, sigils = [64, 65])
}

acme_things: sparrow.facet("acme.things", implements = things_v1) {
}

acme_things_too: sparrow.facet("acme.things-too", implements = things_v1, doc_key = "doc") {
}
`
	m, res := build(t, map[string]string{"index.spar": tree})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	iface, f := m.SparrowInterfaceByName("acme.things"), m.SparrowFacetByName("acme.things")
	typ := func(td []schema.TypeDef, name string) *schema.TypeDef {
		t.Helper()
		for i := range td {
			if td[i].Name == name {
				return &td[i]
			}
		}
		t.Fatalf("no type %s", name)
		return nil
	}
	state, thing := typ(f.Def.Types, "ThingState"), typ(f.Def.Types, "Thing")
	sigils := map[string]schema.Annotations{}
	for _, s := range f.Def.Sigils {
		sigils[s.Name] = s.Annotations
	}
	want := map[string]any{"info": ann(sigils["ThingState.pending"], "sparrow.tone"), "critical": ann(sigils["ThingState.gone"], "sparrow.tone"),
		"Waiting": ann(sigils["ThingState.pending"], "sparrow.title"), "Not there yet.": ann(sigils["ThingState.pending"], "sparrow.doc"),
		"Whether a thing is there.": ann(state.Annotations, "sparrow.doc"), "A thing.": ann(thing.Annotations, "sparrow.doc"),
		"box": ann(thing.Annotations, "sparrow.icon"), "Its key.": ann(thing.Fields[0].Annotations, "sparrow.doc"),
		"By":   ann(thing.Fields[2].Annotations, "sparrow.unit"),
		"Find": ann(f.Def.Services[0].Methods[0].Annotations, "sparrow.title"), "Finds a thing.": ann(f.Def.Services[0].Methods[0].Annotations, "sparrow.doc")}
	for w, got := range want {
		if got != w {
			t.Errorf("the facet carries %v, want %q", got, w)
		}
	}
	if ann(thing.Fields[1].Annotations, "sparrow.constraints") == nil {
		t.Error("the facet carries no constraints of a field")
	}

	// The interface keeps no description, and its hash is as it was without any.
	for _, td := range iface.IfaceDef.Types {
		for k := range td.Annotations {
			t.Errorf("the interface's type %s carries %s", td.Name, k)
		}
		for _, x := range td.Fields {
			for k := range x.Annotations {
				t.Errorf("the interface's field %s.%s carries %s", td.Name, x.Name, k)
			}
		}
	}
	for _, s := range iface.IfaceDef.Sigils {
		for k := range s.Annotations {
			t.Errorf("the interface's sigil %s carries %s", s.Name, k)
		}
	}
	for _, svc := range iface.IfaceDef.Services {
		for _, me := range svc.Methods {
			for k := range me.Annotations {
				t.Errorf("the interface's method %s carries %s", me.Name, k)
			}
		}
	}
	// A second facet of the interface carries them as well, under its doc key.
	if too := m.SparrowFacetByName("acme.things-too"); too == nil || too.Def == nil {
		t.Error("the second facet isn't built")
	} else {
		sig := map[string]schema.Annotations{}
		for _, s := range too.Def.Sigils {
			sig[s.Name] = s.Annotations
		}
		if got := ann(sig["ThingState.pending"], "sparrow.tone"); got != "info" {
			t.Errorf("the second facet carries the tone %v", got)
		}
		if got := ann(sig["ThingState.pending"], "doc"); got != "Not there yet." {
			t.Errorf("the second facet carries the doc %v under its own key", got)
		}
		if got := ann(sig["ThingState.pending"], "sparrow.doc"); got != nil {
			t.Errorf("the second facet carries the doc %v under the first's key", got)
		}
	}
	if err := f.Def.Validate(); err != nil {
		t.Error(err)
	}
	if !bytes.Equal(f.Def.Implements, iface.Hash) {
		t.Error("the facet doesn't list its interface's hash")
	}
	// The same tree without a facet carries the same interface.
	m2, res := build(t, map[string]string{"index.spar": strings.Replace(tree, "@tone(info)", "", 1)})
	if res.Diags.HasErrors() {
		t.Fatal(diags(res))
	}
	if !bytes.Equal(m2.SparrowInterfaceByName("acme.things").Hash, iface.Hash) {
		t.Error("a tone moved the interface's hash")
	}
}
