package conformance

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/url"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/internal/parcels"
	"github.com/aiviarium/sparrow/go/internal/vectors"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// bridges.json: the example facets, the JSON form of their values and the
// HTTP, JSON-RPC and protobuf mappings of their methods, and the codes of
// their errors (sparrow.bridges).

// normalized is a JSON value written as encoding/json writes it, numbers as
// they are, so that two values of one JSON compare equal.
func normalized(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return normalizedText(t, string(b))
}

func normalizedText(t *testing.T, text string) string {
	t.Helper()
	v, err := bridge.DecodeJSON([]byte(text))
	if err != nil {
		t.Fatalf("not JSON: %q: %v", text, err)
	}
	b, _ := json.Marshal(v)
	return string(b)
}

func bridgeFacet(t *testing.T, v vectors.Vector) *schema.Facet {
	t.Helper()
	return decodeFacetField(t, vector(t, v.String("facet")), "input")
}

// protocolJSON returns the JSON form of a facet for the protocol a vector names.
func protocolJSON(f *schema.Facet, v vectors.Vector) *value.JSON {
	switch v.String("protocol") {
	case "http":
		return value.NewJSON(f, value.HTTPAnnotation)
	case "jsonrpc":
		return value.NewJSON(f, value.JSONRPCAnnotation)
	}
	return value.NewJSON(f, "")
}

func TestBridgeFacets(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := decodeFacetField(t, v, "input")
		if err := f.Validate(); err != nil {
			t.Fatal(err)
		}
		cb, _ := f.CanonicalBytes()
		if !bytes.Equal(cb, v.Hex("canonical_cbor")) {
			t.Fatalf("canonical form differs\n got %x\nwant %x", cb, v.Hex("canonical_cbor"))
		}
		if h, _ := f.Hash(); !bytes.Equal(h, v.Hex("facet_hash")) {
			t.Fatalf("facet hash %x, want %x", h, v.Hex("facet_hash"))
		}
		// The facet the tests of the bridges serve is this one.
		if f.Name == parcels.Name {
			if h, _ := parcels.Facet().Def.Hash(); !bytes.Equal(h, v.Hex("facet_hash")) {
				t.Fatalf("the parcels facet of go/internal/parcels differs from the vector: %x", h)
			}
		}
	}, "facet")
}

func TestJSONForm(t *testing.T) {
	read := func(t *testing.T, j *value.JSON, c *value.Codec, ref schema.TypeRef, text string) []byte {
		t.Helper()
		x, err := bridge.DecodeJSON([]byte(text))
		if err != nil {
			t.Fatal(err)
		}
		val, err := j.Read(ref, x)
		if err != nil {
			t.Fatalf("read %s: %v", text, err)
		}
		b, err := c.Encode(ref, val)
		if err != nil {
			t.Fatalf("encode what %s reads as: %v", text, err)
		}
		return b
	}
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		ref, err := schema.DecodeTypeRef(v.CBOR("ref"))
		if err != nil {
			t.Fatal(err)
		}
		c, err := value.New(f)
		if err != nil {
			t.Fatal(err)
		}
		j := protocolJSON(f, v)
		val, err := c.Decode(ref, v.Hex("cbor"))
		if err != nil {
			t.Fatal(err)
		}
		if got, want := normalized(t, j.Write(ref, val)), normalizedText(t, v.String("json")); got != want {
			t.Fatalf("writes %s, want %s", got, want)
		}
		texts := []string{v.String("json")}
		if v.Has("reads") {
			var more []string
			v.Into("reads", &more)
			texts = append(texts, more...)
		}
		for _, text := range texts {
			if got := read(t, j, c, ref, text); !bytes.Equal(got, v.Hex("cbor")) {
				t.Fatalf("reads %s as %x, want %x", text, got, v.Hex("cbor"))
			}
		}
	}, "json_form")

	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		ref, _ := schema.DecodeTypeRef(v.CBOR("ref"))
		x, err := bridge.DecodeJSON([]byte(v.String("json")))
		if err != nil {
			t.Fatal(err)
		}
		_, err = protocolJSON(f, v).Read(ref, x)
		var je *value.JSONError
		if !asJSONError(err, &je) || je.Path != v.String("path") {
			t.Fatalf("refused with %v, want an error at %s", err, v.String("path"))
		}
	}, "json_refused")
}

func asJSONError(err error, target **value.JSONError) bool {
	e, ok := err.(*value.JSONError)
	*target = e
	return ok
}

var shapeNames = map[bridge.Shape]string{bridge.Unary: "unary", bridge.Notification: "notification", bridge.ServerStream: "server_stream",
	bridge.ClientStream: "client_stream", bridge.BidiStream: "bidi_stream"}

func TestHTTPRoutes(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		bf := bridge.For(f)
		var methods []struct {
			Method, Shape, Default, Route string
			Status                        int
		}
		v.Into("methods", &methods)
		if len(methods) != len(bf.Methods) {
			t.Fatalf("%d methods, the facet has %d", len(methods), len(bf.Methods))
		}
		for _, w := range methods {
			m := bf.Lookup(w.Method)
			if m == nil || shapeNames[m.Shape] != w.Shape {
				t.Fatalf("%s: %v", w.Method, m)
			}
			def, own := "", ""
			if m.Default != nil {
				def = "POST /sparrow/call/" + f.Name + "/" + w.Method
			}
			if m.Route != nil {
				own = m.Route.Verb + " /sparrow/http/" + f.Name
				for _, s := range m.Route.Segments {
					own += "/" + s.Lit
					if s.Param != "" {
						own += ":" + s.Param
					}
				}
			}
			status := 0
			if r := coalesce(m.Route, m.Default); r != nil {
				status = r.Success(m)
			}
			if def != w.Default || own != w.Route || status != w.Status {
				t.Errorf("%s: default %q, route %q, status %d; want %q, %q, %d", w.Method, def, own, status, w.Default, w.Route, w.Status)
			}
		}
	}, "http_routes")
}

func coalesce(a, b *bridge.Route) *bridge.Route {
	if a != nil {
		return a
	}
	return b
}

func TestHTTPInput(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		bf := bridge.For(f)
		var cases []struct {
			Method  string
			Request struct {
				Verb, Path string
				Query      map[string][]string
				Headers    map[string]string
				Body       *string
				BodyHex    string `json:"body_hex"`
			}
			Input json.RawMessage
		}
		v.Into("cases", &cases)
		for _, w := range cases {
			rq := w.Request
			body := []byte{}
			if rq.Body != nil {
				body = []byte(*rq.Body)
			} else if rq.BodyHex != "" {
				body, _ = hex.DecodeString(rq.BodyHex)
			}
			h := &http.Request{Method: rq.Verb, URL: &url.URL{Path: rq.Path, RawQuery: url.Values(rq.Query).Encode()}, Header: http.Header{}}
			for k, val := range rq.Headers {
				h.Header.Set(k, val)
			}
			ms := bf.Match(rq.Verb, strings.Split(strings.Trim(rq.Path, "/"), "/"))
			if len(ms) != 1 || ms[0].Method.Def.Name != w.Method {
				t.Errorf("%s %s: matches %v, want %s", rq.Verb, rq.Path, ms, w.Method)
				continue
			}
			r := ms[0].Method.Route
			q, err := r.Request(h, ms[0].Path, body)
			if err != nil {
				t.Errorf("%s: %v", w.Method, err)
				continue
			}
			in, err := r.Input(q)
			if err != nil {
				t.Errorf("%s: %v", w.Method, err)
				continue
			}
			if _, err := value.NewJSON(f, value.HTTPAnnotation).Read(ms[0].Method.Input, in); err != nil {
				t.Errorf("%s: the input does not read: %v", w.Method, err)
			}
			if got, want := normalized(t, in), normalizedText(t, string(w.Input)); got != want {
				t.Errorf("%s %s: input %s, want %s", rq.Verb, rq.Path, got, want)
			}
		}
	}, "http_input")
}

func TestHTTPOutput(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		bf := bridge.For(bridgeFacet(t, v))
		var cases []struct {
			Method  string
			Output  json.RawMessage
			Status  int
			Headers map[string]string
			Body    json.RawMessage
		}
		v.Into("cases", &cases)
		for _, w := range cases {
			m := bf.Lookup(w.Method)
			r := coalesce(m.Route, m.Default)
			out, err := bridge.DecodeJSON(w.Output)
			if err != nil {
				t.Fatal(err)
			}
			body, has, headers := r.Output(out)
			if st := r.Success(m); st != w.Status {
				t.Errorf("%s: status %d, want %d", w.Method, st, w.Status)
			}
			for k, want := range w.Headers {
				if headers[k] != want {
					t.Errorf("%s: header %s %q, want %q", w.Method, k, headers[k], want)
				}
			}
			if string(w.Body) == "null" {
				if st := r.Success(m); has && st != http.StatusAccepted && st != http.StatusNoContent {
					t.Errorf("%s: a body with status %d", w.Method, st)
				}
			} else if !has || normalized(t, body) != normalizedText(t, string(w.Body)) {
				t.Errorf("%s: body %v, want %s", w.Method, body, w.Body)
			}
		}
	}, "http_output")
}

func TestHTTPStatuses(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		var codes []struct {
			Code   string
			Status int
		}
		v.Into("codes", &codes)
		for _, w := range codes {
			c, ok := status.ByName(w.Code)
			if !ok || bridge.CoreHTTP(c) != w.Status {
				t.Errorf("%s: %d, want %d", w.Code, bridge.CoreHTTP(c), w.Status)
			}
		}
	}, "http_status_core")

	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		bf := bridge.For(f)
		var cases []struct {
			Code    string
			Details *string
			Status  int
			Name    string
		}
		v.Into("cases", &cases)
		for _, w := range cases {
			code, ok := status.ByName(w.Code)
			if !ok {
				for _, sg := range f.Sigils {
					if sg.Name == w.Code {
						code, ok = status.Code(sg.ID), true
					}
				}
			}
			var details uint64
			if w.Details != nil {
				for _, td := range f.Types {
					if td.Name == *w.Details {
						details = td.ID
					}
				}
			}
			if st := bf.Status(code, details); !ok || st.HTTP != w.Status || st.Name != w.Name {
				t.Errorf("%s with %v: %+v, want %d %s", w.Code, w.Details, st, w.Status, w.Name)
			}
		}
	}, "http_status")
}

// rpcMethod finds a method JSON-RPC carries by the Sparrow name.
func rpcMethod(f *schema.Facet, name string) *bridge.RPCMethod {
	for _, m := range bridge.For(f).RPC().Methods {
		if m.Def.Name == name {
			return m
		}
	}
	return nil
}

func TestJSONRPCMethods(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		bf := bridge.For(f)
		var methods []struct {
			Method, Shape string
			Name          *string
			Params        string
		}
		v.Into("methods", &methods)
		if len(methods) != len(bf.Methods) {
			t.Fatalf("%d methods, the facet has %d", len(methods), len(bf.Methods))
		}
		for _, w := range methods {
			if m := bf.Lookup(w.Method); m == nil || shapeNames[m.Shape] != w.Shape {
				t.Fatalf("%s: %v", w.Method, m)
			}
			m := rpcMethod(f, w.Method)
			if w.Name == nil {
				if m != nil {
					t.Errorf("%s is carried as %s", w.Method, m.Name)
				}
				continue
			}
			if m == nil || m.Name != *w.Name || bf.RPC().Lookup(*w.Name) != m {
				t.Errorf("%s: %v, want the name %s", w.Method, m, *w.Name)
				continue
			}
			params := "by_name"
			if m.ByPosition {
				params = "by_position"
			} else if m.Field != nil {
				params = "field:" + m.Field.Name
			}
			if params != w.Params {
				t.Errorf("%s: params %s, want %s", w.Method, params, w.Params)
			}
		}
	}, "jsonrpc_methods")
}

func TestJSONRPCParams(t *testing.T) {
	text := func(t *testing.T, s *string) any {
		t.Helper()
		if s == nil {
			return nil
		}
		x, err := bridge.DecodeJSON([]byte(*s))
		if err != nil {
			t.Fatal(err)
		}
		return x
	}
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		var cases []struct {
			Method string
			Params *string
			Input  json.RawMessage
		}
		v.Into("cases", &cases)
		for _, w := range cases {
			m := rpcMethod(f, w.Method)
			in, err := m.FromParams(text(t, w.Params))
			if err != nil {
				t.Errorf("%s: %v", w.Method, err)
				continue
			}
			if _, err := bridge.For(f).RPC().JSON.Read(m.Input, in); err != nil {
				t.Errorf("%s: the input does not read: %v", w.Method, err)
			}
			if got, want := normalized(t, in), normalizedText(t, string(w.Input)); got != want {
				t.Errorf("%s %v: input %s, want %s", w.Method, w.Params, got, want)
			}
		}
	}, "jsonrpc_params")

	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		var cases []struct {
			Method string
			Params *string
		}
		v.Into("cases", &cases)
		for _, w := range cases {
			if in, err := rpcMethod(f, w.Method).FromParams(text(t, w.Params)); err == nil {
				t.Errorf("%s %s: read as %v", w.Method, *w.Params, in)
			}
		}
	}, "jsonrpc_params_refused")
}

func TestJSONRPCErrors(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		var codes []struct {
			Code    string
			RPCCode int `json:"rpc_code"`
		}
		v.Into("codes", &codes)
		for _, w := range codes {
			c, ok := status.ByName(w.Code)
			if got := (*bridge.Facet)(nil).RPCCode(c, 0); !ok || got != w.RPCCode {
				t.Errorf("%s: %d, want %d", w.Code, got, w.RPCCode)
			}
		}
	}, "jsonrpc_code_core")

	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		var cases []struct {
			Code        string
			Details     *string
			Message     string
			DetailsJSON *string `json:"details_json"`
			Error       json.RawMessage
		}
		v.Into("cases", &cases)
		for _, w := range cases {
			code, ok := status.ByName(w.Code)
			if !ok {
				for _, sg := range f.Sigils {
					if sg.Name == w.Code {
						code = status.Code(sg.ID)
					}
				}
			}
			var details any
			var detailsType uint64
			if w.Details != nil {
				for _, td := range f.Types {
					if td.Name == *w.Details {
						detailsType = td.ID
					}
				}
				details, _ = bridge.DecodeJSON([]byte(*w.DetailsJSON))
			}
			got := bridge.RPCError(bridge.For(f), code, w.Message, detailsType, details)
			if g, want := normalized(t, got), normalizedText(t, string(w.Error)); g != want {
				t.Errorf("%s: %s, want %s", w.Code, g, want)
			}
		}
	}, "jsonrpc_error")
}

// sigilCode finds the code of a facet's error sigil, or a core code, by name.
func sigilCode(f *schema.Facet, name string) (status.Code, bool) {
	if c, ok := status.ByName(name); ok {
		return c, true
	}
	for _, sg := range f.Sigils {
		if sg.Name == name {
			return status.Code(sg.ID), true
		}
	}
	return 0, false
}

// typeID finds the ID of a facet's type by name, 0 for none.
func typeID(f *schema.Facet, name *string) uint64 {
	if name != nil {
		for _, td := range f.Types {
			if td.Name == *name {
				return td.ID
			}
		}
	}
	return 0
}

func TestProtoPackages(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		var cases []struct{ Listed, Version, Package string }
		v.Into("cases", &cases)
		for _, w := range cases {
			if got := bridge.DerivedPackage(w.Listed, w.Version); got != w.Package {
				t.Errorf("%s %s: %s, want %s", w.Listed, w.Version, got, w.Package)
			}
		}
	}, "proto_package")
}

func TestProtoMethods(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		bf := bridge.For(f)
		p := bf.Proto(f.Name, false)
		if p.Package != v.String("package") {
			t.Errorf("package %s, want %s", p.Package, v.String("package"))
		}
		var methods []struct {
			Method, Path, Request, Response string
			ConnectGET                      bool `json:"connect_get"`
			Metadata                        map[string]string
			TimeoutMs                       uint64 `json:"timeout_ms"`
		}
		v.Into("methods", &methods)
		if len(methods) != len(bf.Methods) {
			t.Fatalf("%d methods, the facet has %d", len(methods), len(bf.Methods))
		}
		carried := 0
		for _, w := range methods {
			m := bf.Lookup(w.Method)
			if m == nil {
				t.Fatalf("no method %s", w.Method)
			}
			pm := p.Method(m)
			if w.Path == "" {
				if pm != nil {
					t.Errorf("%s is carried as %s", w.Method, pm.Path)
				}
				continue
			}
			carried++
			if pm == nil {
				t.Errorf("%s is not carried", w.Method)
				continue
			}
			meta := map[string]string{}
			for _, mt := range pm.Meta {
				meta[mt.Name] = mt.Field.Name
			}
			if pm.Path != w.Path || p.Lookup(w.Path) != pm || string(pm.Req.FullName()) != w.Request || string(pm.Resp.FullName()) != w.Response ||
				pm.NoSideEffects != w.ConnectGET || pm.TimeoutMs != w.TimeoutMs || !reflect.DeepEqual(meta, w.Metadata) {
				t.Errorf("%s: %s %s %s get %v timeout %d metadata %v; want %+v", w.Method, pm.Path, pm.Req.FullName(), pm.Resp.FullName(), pm.NoSideEffects, pm.TimeoutMs, meta, w)
			}
		}
		if len(p.Methods) != carried {
			t.Errorf("%d methods are carried, want %d", len(p.Methods), carried)
		}
	}, "proto_methods")
}

// protoKind writes the type of a field or of a map's key or value: a scalar
// by its name, or a message or an enum by its full name.
func protoKind(fd protoreflect.FieldDescriptor) string {
	switch {
	case fd.Message() != nil:
		return string(fd.Message().FullName())
	case fd.Enum() != nil:
		return string(fd.Enum().FullName())
	}
	return fd.Kind().String()
}

func protoType(fd protoreflect.FieldDescriptor) string {
	switch {
	case fd.IsMap():
		return "map<" + protoKind(fd.MapKey()) + ", " + protoKind(fd.MapValue()) + ">"
	case fd.IsList():
		return "repeated " + protoKind(fd)
	case fd.HasOptionalKeyword():
		return "optional " + protoKind(fd)
	}
	return protoKind(fd)
}

func TestProtoMessages(t *testing.T) {
	type field struct {
		Name, Type, Oneof string
		Number            int
	}
	type message struct {
		Name     string
		Fields   []field
		Reserved []int
	}
	type enum struct {
		Name   string
		Values []struct {
			Name   string
			Number int
		}
		Reserved []int
	}
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		file := bridge.For(f).Proto(f.Name, false).File
		var messages []message
		var enums []enum
		v.Into("messages", &messages)
		v.Into("enums", &enums)
		got := map[string]message{}
		for i := 0; i < file.Messages().Len(); i++ {
			md := file.Messages().Get(i)
			m := message{Name: string(md.FullName())}
			for j := 0; j < md.Fields().Len(); j++ {
				fd := md.Fields().Get(j)
				x := field{Name: string(fd.Name()), Number: int(fd.Number()), Type: protoType(fd)}
				if o := fd.ContainingOneof(); o != nil && !o.IsSynthetic() {
					x.Oneof = string(o.Name())
				}
				m.Fields = append(m.Fields, x)
			}
			for j := 0; j < md.ReservedRanges().Len(); j++ {
				r := md.ReservedRanges().Get(j)
				for n := r[0]; n < r[1]; n++ {
					m.Reserved = append(m.Reserved, int(n))
				}
			}
			got[m.Name] = m
		}
		for _, w := range messages {
			g, ok := got[w.Name]
			delete(got, w.Name)
			if !ok {
				t.Errorf("no message %s", w.Name)
			} else if !reflect.DeepEqual(g.Fields, w.Fields) || !equalNumbers(g.Reserved, w.Reserved) {
				t.Errorf("%s: %+v, want %+v", w.Name, g, w)
			}
		}
		for name := range got {
			if !strings.HasSuffix(name, "Entry") { // the entries of maps, nested in their messages
				t.Errorf("message %s is not in the vector", name)
			}
		}
		if file.Enums().Len() != len(enums) {
			t.Errorf("%d enums, want %d", file.Enums().Len(), len(enums))
		}
		for _, w := range enums {
			ed := file.Enums().ByName(protoreflect.Name(w.Name[strings.LastIndexByte(w.Name, '.')+1:]))
			if ed == nil || string(ed.FullName()) != w.Name {
				t.Errorf("no enum %s", w.Name)
				continue
			}
			var res []int
			for j := 0; j < ed.ReservedRanges().Len(); j++ {
				r := ed.ReservedRanges().Get(j)
				for n := r[0]; n <= r[1]; n++ {
					res = append(res, int(n))
				}
			}
			if ed.Values().Len() != len(w.Values) || !equalNumbers(res, w.Reserved) {
				t.Errorf("%s: %d values, reserved %v; want %d, %v", w.Name, ed.Values().Len(), res, len(w.Values), w.Reserved)
				continue
			}
			for j, x := range w.Values {
				if ev := ed.Values().Get(j); string(ev.Name()) != x.Name || int(ev.Number()) != x.Number {
					t.Errorf("%s value %d: %s = %d, want %s = %d", w.Name, j, ev.Name(), ev.Number(), x.Name, x.Number)
				}
			}
		}
	}, "proto_messages")
}

func equalNumbers(a, b []int) bool {
	sort.Ints(a)
	sort.Ints(b)
	return len(a) == len(b) && (len(a) == 0 || reflect.DeepEqual(a, b))
}

func TestGRPCErrors(t *testing.T) {
	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		var codes []struct {
			Code     string
			GRPCCode string `json:"grpc_code"`
			Number   uint32
		}
		v.Into("codes", &codes)
		for _, w := range codes {
			c, ok := status.ByName(w.Code)
			got := (*bridge.Facet)(nil).GRPCCode(c, 0)
			if !ok || got != w.Number || bridge.GRPCName(got) != w.GRPCCode {
				t.Errorf("%s: %s (%d), want %s (%d)", w.Code, bridge.GRPCName(got), got, w.GRPCCode, w.Number)
			}
		}
	}, "grpc_code_core")

	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		bf := bridge.For(f)
		var cases []struct {
			Code     string
			Details  *string
			GRPCCode string `json:"grpc_code"`
			Reason   string
		}
		v.Into("cases", &cases)
		for _, w := range cases {
			code, ok := sigilCode(f, w.Code)
			details := typeID(f, w.Details)
			if got := bridge.GRPCName(bf.GRPCCode(code, details)); !ok || got != w.GRPCCode || bf.Status(code, details).Name != w.Reason {
				t.Errorf("%s: %s with the reason %s, want %s with %s", w.Code, got, bf.Status(code, details).Name, w.GRPCCode, w.Reason)
			}
		}
	}, "grpc_error")

	each(t, "bridges.json", func(t *testing.T, v vectors.Vector) {
		f := bridgeFacet(t, v)
		bf := bridge.For(f)
		var cases []struct {
			Method, Via, Name string
			Number            int
			Code              string
			Details           *string
		}
		v.Into("cases", &cases)
		vias := map[string]bridge.Via{"http": bridge.ViaHTTP, "jsonrpc": bridge.ViaJSONRPC, "grpc": bridge.ViaGRPC}
		for _, w := range cases {
			code, details := bf.FromFailure(bf.Lookup(w.Method), vias[w.Via], w.Name, w.Number)
			want, ok := sigilCode(f, w.Code)
			if !ok || code != want || details != typeID(f, w.Details) {
				t.Errorf("%s over %s: %s %q number %d: %v with details %d, want %s with %v", w.Method, w.Via, w.Name, w.Name, w.Number, code, details, w.Code, w.Details)
			}
		}
	}, "from_failure")
}
