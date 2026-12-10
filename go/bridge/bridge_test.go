package bridge

import (
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/aiviarium/sparrow/go/internal/parcels"
	nd "github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
)

type mm = map[string]any

func parcelsFacet(t *testing.T) *Facet {
	t.Helper()
	return For(&parcels.Facet().Def)
}

// The routes the example's annotations give, and the defaults where it has none.
func TestParcelsRoutes(t *testing.T) {
	f := parcelsFacet(t)
	for _, tc := range []struct {
		method     string
		shape      Shape
		route      string // "" where there is only the default route
		defaultToo bool
	}{
		{"getParcel", Unary, "GET /v1/parcels/:id", true},
		{"parcels.createLabel", Unary, "POST /v1/parcels", true},
		{"watchParcel", ServerStream, "GET /v1/parcels/:id/events", true},
		{"uploadScans", ClientStream, "", true},
		{"navigate", BidiStream, "", false},
		{"acknowledge", Notification, "", true},
		{"labelImage", Unary, "GET /v1/labels/:id/image", true},
	} {
		m := f.Lookup(tc.method)
		if m == nil {
			t.Fatalf("%s: not found", tc.method)
		}
		if m.Shape != tc.shape || (m.Default != nil) != tc.defaultToo {
			t.Errorf("%s: shape %d, default route %v", tc.method, m.Shape, m.Default)
		}
		if got := describe(m.Route); got != tc.route {
			t.Errorf("%s: route %q, want %q", tc.method, got, tc.route)
		}
	}
	if f.Lookup("nowhere") != nil || f.Lookup("parcels.nowhere") != nil {
		t.Error("a method that isn't there was found")
	}
}

func describe(r *Route) string {
	if r == nil {
		return ""
	}
	s := r.Verb + " "
	for _, g := range r.Segments {
		s += "/" + g.Lit
		if g.Param != "" {
			s += ":" + g.Param
		}
	}
	return s
}

// A request's parts become the JSON of the input, and the output's parts
// the body and the headers (sparrow.bridges.http.host.input_placement).
func TestPlacement(t *testing.T) {
	f := parcelsFacet(t)
	get := f.Lookup("getParcel").Route
	in, err := get.Input(&Request{Path: map[string]string{"id": "p_1042"}, Header: http.Header{"Tenant": {"acme"}}})
	if err != nil || !reflect.DeepEqual(in, mm{"id": "p_1042", "tenant": "acme"}) {
		t.Fatalf("get: %v, %v", in, err)
	}
	create := f.Lookup("createLabel").Route
	body := mm{"address": mm{"street": "1 Main St", "city": "Springfield"}}
	in, err = create.Input(&Request{Body: body, HasBody: true})
	if err != nil || !reflect.DeepEqual(in, mm{"request": body}) {
		t.Fatalf("a sole struct field is the body itself: %v, %v", in, err)
	}
	if got := f.Lookup("labelImage").Route; !got.RawOut() || got.Produces != "image/png" {
		t.Fatalf("raw bytes out: %+v", got)
	}
	if body, has, h := get.Output(mm{"id": "p_1042"}); !has || !reflect.DeepEqual(body, mm{"id": "p_1042"}) || len(h) != 0 {
		t.Fatalf("whole output: %v %v %v", body, has, h)
	}
}

// What a bad annotation costs is its route, never the method
// (sparrow.bridges.annotations.malformed_annotations).
func TestMalformedRoutes(t *testing.T) {
	for _, tc := range []struct {
		name string
		http mm
	}{
		{"no path", mm{"method": uint64(0)}},
		{"path that is not absolute", mm{"method": uint64(0), "path": "items/:id"}},
		{"method past the enum", mm{"method": uint64(9), "path": "/items/:id"}},
		{"status as text", mm{"method": uint64(0), "path": "/items/:id", "status": "ok"}},
		{"path parameter that isn't a field", mm{"method": uint64(0), "path": "/items/:nope"}},
		{"path parameter that is a struct", mm{"method": uint64(0), "path": "/items/:obj"}},
		{"path parameter that is a list", mm{"method": uint64(0), "path": "/items/:tags"}},
		{"input field that isn't there", mm{"method": uint64(0), "path": "/items/:id", "in": mm{"nope": "query"}}},
		{"unknown place", mm{"method": uint64(0), "path": "/items/:id", "in": mm{"n": "cookie"}}},
		{"place path outside the path", mm{"method": uint64(0), "path": "/items/:id", "in": mm{"n": "path"}}},
		{"a struct in the query", mm{"method": uint64(0), "path": "/items/:id", "in": mm{"obj": "query"}}},
		{"a list in a header", mm{"method": uint64(0), "path": "/items/:id", "in": mm{"tags": "header:Tags"}}},
		{"a body on GET", mm{"method": uint64(0), "path": "/items/:id", "in": mm{"n": "body"}}},
		{"output placement of a unary struct's missing field", mm{"method": uint64(1), "path": "/items", "out": mm{"nope": "body"}}},
		{"two bodies out", mm{"method": uint64(1), "path": "/items", "out": mm{"id": "body", "n": "body"}}},
		{"media type that isn't one", mm{"method": uint64(1), "path": "/items", "produces": "json"}},
		{"accepts as text", mm{"method": uint64(1), "path": "/items", "accepts": "application/json"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := nd.NewFacet("acme.items", "1.0.0")
			addr := b.Struct("Addr", nd.Field("street", nd.String))
			item := b.Struct("Item", nd.Field("id", nd.String), nd.OptionalField("n", nd.Int),
				nd.OptionalField("tags", nd.List(nd.String)), nd.OptionalField("obj", addr))
			b.Service("items").Method("get", item, item, nil, nd.Annotate("sparrow.http", parcels.Annotation(tc.http)))
			m := For(&b.MustBuild().Def).Lookup("get")
			if m.Route != nil || m.Default == nil {
				t.Fatalf("route %v, default %v", m.Route, m.Default)
			}
		})
	}
}

// A GET or DELETE route takes only a struct or unit input, and puts the
// fields the path doesn't name in the query
// (sparrow.bridges.http.host.whole_input).
func TestQueryAndWholeInput(t *testing.T) {
	b := nd.NewFacet("acme.items", "1.0.0")
	filter := b.Struct("Filter", nd.Field("id", nd.String), nd.OptionalField("limit", nd.Uint),
		nd.OptionalField("tags", nd.List(nd.String)), nd.OptionalField("on", nd.Bool))
	svc := b.Service("items")
	svc.Method("find", filter, nd.Unit, nil, nd.Annotate("sparrow.http", parcels.Annotation(mm{"method": uint64(4), "path": "/items/:id"})))
	svc.Method("count", nd.Uint, nd.Unit, nil, nd.Annotate("sparrow.http", parcels.Annotation(mm{"method": uint64(0), "path": "/count"})))
	svc.Method("ping", nd.Unit, nd.Unit, nil, nd.Annotate("sparrow.http", parcels.Annotation(mm{"method": uint64(0), "path": "/ping"})))
	f := For(&b.MustBuild().Def)
	if f.Lookup("count").Route != nil || f.Lookup("ping").Route == nil {
		t.Fatal("GET of a number without a body, or of unit")
	}
	find := f.Lookup("find").Route
	in, err := find.Input(&Request{Path: map[string]string{"id": "a b"},
		Query: url.Values{"limit": {"20"}, "tags": {"x", "y"}, "on": {"true"}}})
	want := mm{"id": "a b", "limit": json.Number("20"), "tags": []any{"x", "y"}, "on": true}
	if err != nil || !reflect.DeepEqual(in, want) {
		t.Fatalf("%#v, %v", in, err)
	}
	if got := find.Success(f.Lookup("find")); got != http.StatusNoContent {
		t.Fatalf("unit output: %d", got)
	}
}

// Methods that share a route are told apart by the request
// (sparrow.bridges.http.host.negotiated_routes).
func TestNegotiation(t *testing.T) {
	b := nd.NewFacet("acme.items", "1.0.0")
	item := b.Struct("Item", nd.Field("id", nd.String))
	svc := b.Service("items")
	route := func(accepts, produces string) nd.MethodOption {
		return nd.Annotate("sparrow.http", parcels.Annotation(mm{"method": uint64(1), "path": "/items",
			"accepts": []any{accepts}, "produces": produces}))
	}
	svc.Method("addJSON", item, item, nil, route("application/json", "application/json"))
	svc.Method("addCSV", item, item, nil, route("text/csv", "text/csv"))
	f := For(&b.MustBuild().Def)
	ms := f.Match("POST", []string{"items"})
	if len(ms) != 2 || ms[0].Method.Def.Name != "addJSON" {
		t.Fatalf("candidates: %v", ms)
	}
	for _, tc := range []struct {
		contentType, accept string
		want                string
		status              int
	}{
		{"application/json", "", "addJSON", 0},
		{"", "*/*", "addJSON", 0},
		{"text/csv; charset=utf-8", "text/csv", "addCSV", 0},
		{"text/csv", "text/*;q=0.5", "addCSV", 0},
		{"application/xml", "", "", 415},
		{"application/json", "text/csv", "", 406},
	} {
		got, status := Negotiate(ms, tc.contentType, tc.accept)
		if status != tc.status || status == 0 && got.Method.Def.Name != tc.want {
			t.Errorf("%q accepting %q: %v, %d; want %s, %d", tc.contentType, tc.accept, got.Method, status, tc.want, tc.status)
		}
	}
	if len(f.Match("GET", []string{"items"})) != 0 || len(f.Match("POST", []string{"items", "x"})) != 0 {
		t.Fatal("matched another verb or path")
	}
}

// An error's status is its sigil's, or its details' for a core code
// (sparrow.bridges.errors.error_status).
func TestStatus(t *testing.T) {
	pf := parcels.Facet()
	f := For(&pf.Def)
	var invalid, notFoundType uint64
	for _, sg := range pf.Def.Sigils {
		if sg.Name == "InvalidAddress" {
			invalid = sg.ID
		}
	}
	for _, td := range pf.Def.Types {
		if td.Name == "ParcelNotFound" {
			notFoundType = td.ID
		}
	}
	for _, tc := range []struct {
		name    string
		code    status.Code
		details uint64
		want    Status
	}{
		{"core code with an annotated struct", status.NotFound, notFoundType, Status{404, "not_found", "parcels.ParcelNotFound"}},
		{"core code with other details", status.NotFound, schema.TypeString, Status{404, "not_found", ""}},
		{"core code by its table", status.ResourceExhausted, 0, Status{429, "resource_exhausted", ""}},
		{"annotated sigil", status.Code(invalid), 0, Status{422, "InvalidAddress", "InvalidAddress"}},
		{"sigil the facet lacks", status.Code(999), 0, Status{500, "status(999)", ""}},
		{"core code with the status of its table", status.MessageTooLarge, 0, Status{413, "message_too_large", ""}},
		{"cancelled", status.Cancelled, 0, Status{499, "cancelled", ""}},
	} {
		if got := f.Status(tc.code, tc.details); got != tc.want {
			t.Errorf("%s: %+v, want %+v", tc.name, got, tc.want)
		}
	}
}

// Another protocol's mapping reads its annotation with Record and keeps
// what it derives on the shared Facet, once.
func TestExtension(t *testing.T) {
	f := parcelsFacet(t)
	calls := 0
	names := func(f *Facet) any {
		calls++
		out := map[string]*Method{}
		for _, m := range f.Methods {
			name := m.Def.Name
			if r, ok := Annotation(m.Def.Annotations, "sparrow.jsonrpc"); ok {
				if n, _ := r.Text("name"); r.Valid() && n != "" {
					name = n
				}
			}
			out[name] = m
		}
		return out
	}
	byName := f.Ext("jsonrpc", names).(map[string]*Method)
	if byName["parcels.get"] != f.Lookup("getParcel") || byName["navigate"] == nil || byName["getParcel"] != nil {
		t.Fatalf("names: %v", byName)
	}
	f.Ext("jsonrpc", names)
	if calls != 1 {
		t.Fatalf("derived %d times", calls)
	}
}
