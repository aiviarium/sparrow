package jsonrpchost

import (
	"fmt"

	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
)

// obj is a JSON object.
type obj = map[string]any

// OpenRPC describes the methods an endpoint serves the caller, those of one
// facet or of every facet the caller's schema lists, as an OpenRPC 1.3
// document (sparrow.bridges.jsonrpc.host.rpc_discover). It is built from the
// schema each time, so it follows it as it changes. `sparrow generate
// openrpc` writes the same document for the facets of a tree.
func OpenRPC(sc *schema.Schema, facetName string) map[string]any {
	methods, schemas := []any{}, obj{}
	for i := range sc.Facets {
		f := &sc.Facets[i]
		bf := bridge.For(f)
		d := &doc{f: f, bf: bf, rpc: bf.RPC()}
		if (facetName != "" && f.Name != facetName) || len(d.rpc.Methods) == 0 {
			continue
		}
		for j := range f.Types {
			schemas[bridge.SchemaKey(f.Name, f.Types[j].Name)] = d.rpc.JSON.Definition(&f.Types[j], d.ref)
		}
		for _, m := range d.rpc.Methods {
			name := m.Name
			if facetName == "" {
				name = f.Name + "/" + name
			}
			methods = append(methods, d.method(name, m))
		}
	}
	title, version := bridge.Info(sc)
	return obj{"openrpc": "1.3.2", "info": obj{"title": title, "version": version}, "methods": methods,
		"components": obj{"schemas": schemas}}
}

// doc writes the parts of the document that belong to one facet.
type doc struct {
	f   *schema.Facet
	bf  *bridge.Facet
	rpc *bridge.RPC
}

func (d *doc) ref(td *schema.TypeDef) string {
	return "#/components/schemas/" + bridge.SchemaKey(d.f.Name, td.Name)
}

func (d *doc) method(name string, m *bridge.RPCMethod) obj {
	o := obj{"name": name, "summary": bridge.Title(m.Def.Annotations, m.Def.Name)}
	if s := bridge.Text(m.Def.Annotations, "sparrow.doc"); s != "" {
		o["description"] = s
	}
	o["paramStructure"], o["params"] = d.params(m)
	if m.Shape != bridge.Notification { // a method with no result is only a notification
		o["result"] = obj{"name": "result", "schema": d.rpc.JSON.Schema(m.Output, d.ref)}
	}
	var errs []any
	seen := map[int]bool{}
	for _, c := range m.Def.Errors {
		code := status.Code(c)
		if n := d.bf.RPCCode(code, 0); !seen[n] {
			seen[n] = true
			errs = append(errs, obj{"code": n, "message": bridge.NameInWords(d.bf.Status(code, 0).Name)})
		}
	}
	if errs != nil {
		o["errors"] = errs
	}
	if ex := d.examples(m); ex != nil {
		o["examples"] = ex
	}
	return o
}

// params describes the params as the method's placement reads them: the
// fields of a struct by name or by position, or the one value that is the
// whole of params.
func (d *doc) params(m *bridge.RPCMethod) (string, []any) {
	st := d.bf.Struct(m.Value)
	if st == nil {
		if m.Value.Kind == schema.RefNamed && m.Value.ID == schema.TypeUnit {
			return "by-position", []any{}
		}
		p := obj{"name": d.wholeName(m), "required": true, "schema": d.rpc.JSON.Schema(m.Value, d.ref)}
		if d.bf.IsList(m.Value) {
			p["description"] = "The array is the whole of params, not an item of it."
		}
		return "by-position", []any{p}
	}
	def := d.rpc.JSON.Definition(st, d.ref)
	props, required := def["properties"].(obj), map[any]bool{}
	for _, k := range def["required"].([]any) {
		required[k] = true
	}
	ps := []any{}
	for _, fd := range bridge.LiveFields(st) {
		key := d.rpc.JSON.FieldName(st, fd)
		ps = append(ps, obj{"name": key, "required": required[key], "schema": props[key]})
	}
	if m.ByPosition {
		return "by-position", ps
	}
	return "by-name", ps
}

// wholeName names the one param that is the whole of params.
func (d *doc) wholeName(m *bridge.RPCMethod) string {
	if m.Field != nil {
		return d.rpc.JSON.FieldName(d.bf.Struct(m.Input), m.Field)
	}
	return "input"
}

// examples writes the `sparrow.examples` of a method as example pairings,
// their values, in Sparrow's names, read and written again in the names of
// JSON-RPC. An example that doesn't read is left out.
func (d *doc) examples(m *bridge.RPCMethod) []any {
	var out []any
	for i, ex := range bridge.Examples(m.Def.Annotations) {
		in, okIn := bridge.ExampleValue(d.f, d.rpc.JSON, m.Input, false, ex.Input)
		res, okOut := bridge.ExampleValue(d.f, d.rpc.JSON, m.Output, false, ex.Output)
		if ex.Input != "" && !okIn || ex.Output != "" && !okOut {
			continue
		}
		name := ex.Name
		if name == "" {
			name = fmt.Sprintf("example%d", i+1)
		}
		p := obj{"name": name, "params": d.exampleParams(m, in)}
		if okOut && m.Shape != bridge.Notification {
			p["result"] = obj{"name": "result", "value": res}
		}
		out = append(out, p)
	}
	return out
}

// exampleParams lists the values of an example's input, the way the
// method's params are described.
func (d *doc) exampleParams(m *bridge.RPCMethod, input any) []any {
	ps, v := []any{}, m.ValueOf(input)
	if st := d.bf.Struct(m.Value); st != nil {
		o, _ := v.(map[string]any)
		for _, fd := range bridge.LiveFields(st) {
			key := d.rpc.JSON.FieldName(st, fd)
			if x, ok := o[key]; ok {
				ps = append(ps, obj{"name": key, "value": x})
			}
		}
	} else if v != nil {
		ps = append(ps, obj{"name": d.wholeName(m), "value": v})
	}
	return ps
}
