package bridge

import (
	"sort"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// The JSON-RPC mapping of a facet (sparrow.bridges.jsonrpc): which methods
// the protocol carries and what it names them, how a method's input travels
// as params, and the code of an error. A malformed `sparrow.jsonrpc`
// counts as absent, so the method keeps its own name and its params by name.

// The codes JSON-RPC 2.0 predefines.
const (
	RPCParseError     = -32700
	RPCInvalidRequest = -32600
	RPCMethodNotFound = -32601
	RPCInvalidParams  = -32602
	RPCInternalError  = -32603
)

// RPC is the JSON-RPC mapping of a facet.
type RPC struct {
	// Methods lists the methods JSON-RPC carries, by MethodId: a unary
	// method or a notification with no byte stream
	// (sparrow.bridges.annotations.carried_method).
	Methods []*RPCMethod
	// JSON is the JSON form with this protocol's names for fields and
	// variants.
	JSON  *value.JSON
	names map[string]*RPCMethod
	f     *Facet
}

// RPCMethod is a method JSON-RPC carries.
type RPCMethod struct {
	*Method
	// Name is its JSON-RPC name (sparrow.bridges.jsonrpc.jsonrpc_name).
	Name string
	// ByPosition says its struct input's fields are params as an array, in
	// tag order, where they are an object by their JSON names otherwise.
	ByPosition bool
	// Field is the field whose value is the whole of params
	// (`field:<name>`), nil where the input is.
	Field *schema.Field
	// Value is the type of what params holds as a whole or by its members:
	// the input, or the type of Field.
	Value schema.TypeRef

	f  *Facet
	jn *value.JSON
}

type rpcKey struct{}

// RPC returns the JSON-RPC mapping of the facet, computed once.
func (f *Facet) RPC() *RPC {
	return f.Ext(rpcKey{}, func(f *Facet) any {
		r := &RPC{JSON: value.NewJSON(f.Def, value.JSONRPCAnnotation), names: map[string]*RPCMethod{}, f: f}
		ms := append([]*Method(nil), f.Methods...)
		sort.Slice(ms, func(i, j int) bool { return ms[i].Def.ID < ms[j].Def.ID })
		for _, m := range ms {
			if !m.Plain || m.Shape != Unary && m.Shape != Notification {
				continue
			}
			// A name that another method has is a bad annotation; if the
			// method's own is taken too, no name is left to serve it by.
			rm := newRPCMethod(f, r.JSON, m, true)
			if r.names[rm.Name] != nil {
				rm = newRPCMethod(f, r.JSON, m, false)
			}
			if r.names[rm.Name] == nil {
				r.names[rm.Name] = rm
				r.Methods = append(r.Methods, rm)
			}
		}
		return r
	}).(*RPC)
}

// Lookup finds a carried method by its JSON-RPC name.
func (r *RPC) Lookup(name string) *RPCMethod { return r.names[name] }

func newRPCMethod(f *Facet, jn *value.JSON, m *Method, annotated bool) *RPCMethod {
	rm := &RPCMethod{Method: m, Name: m.Def.Name, Value: m.Input, f: f, jn: jn}
	rec, ok := Annotation(m.Def.Annotations, "sparrow.jsonrpc")
	if !annotated || !ok {
		return rm
	}
	name, hasName := rec.Text("name")
	params, _ := rec.Text("params")
	_, _ = rec.Bool("notifications") // for the client side; here only its shape counts
	var field *schema.Field
	switch st := f.Struct(m.Input); {
	case params == "" || params == "by_name":
	case params == "by_position":
	case strings.HasPrefix(params, "field:") && st != nil:
		if field = liveField(st, params[len("field:"):]); field == nil {
			rec.Fail()
		}
	default:
		rec.Fail()
	}
	// `rpc.` is JSON-RPC's own: rpc.discover is the hub's.
	if hasName && (name == "" || strings.HasPrefix(name, "rpc.")) || !rec.Valid() {
		return rm
	}
	if hasName {
		rm.Name = name
	}
	rm.ByPosition, rm.Field = params == "by_position", field
	if field != nil {
		rm.Value = field.Type
	}
	return rm
}

// FromParams reads a request's params as the JSON of the method's input, in
// the names of the protocol, which RPC.JSON reads as the input's type
// (sparrow.bridges.jsonrpc.host.params_placement). params is nil where the
// request has none.
func (m *RPCMethod) FromParams(params any) (any, error) {
	st := m.f.Struct(m.Method.Input)
	if st == nil {
		return m.f.whole(m.Method.Input, params), nil
	}
	obj := map[string]any{}
	switch {
	case m.Field != nil:
		if params != nil {
			obj[m.jn.FieldName(st, m.Field)] = m.f.whole(m.Field.Type, params)
		}
	case m.ByPosition:
		l, ok := params.([]any)
		fields := LiveFields(st)
		if params != nil && !ok || len(l) > len(fields) {
			return nil, &value.JSONError{Path: "$", Msg: "want an array of at most " + strconv.Itoa(len(fields)) + " params"}
		}
		for i, v := range l {
			obj[m.jn.FieldName(st, fields[i])] = v
		}
	case params != nil:
		o, ok := params.(map[string]any)
		if !ok {
			return nil, &value.JSONError{Path: "$", Msg: "want an object"}
		}
		return o, nil
	}
	return obj, nil
}

// LiveFields lists the fields of a struct that aren't removed, in tag order.
func LiveFields(st *schema.TypeDef) []*schema.Field {
	var out []*schema.Field
	for i := range st.Fields {
		if !st.Fields[i].Removed() {
			out = append(out, &st.Fields[i])
		}
	}
	return out
}

// IsList returns whether a type is a list, through aliases.
func (f *Facet) IsList(t schema.TypeRef) bool { return resolve(f.idx, t).Kind == schema.RefList }

// ValueOf returns the part of the input's JSON that params holds as a whole
// or by its members: the input itself, or the value of Field.
func (m *RPCMethod) ValueOf(input any) any {
	if m.Field == nil {
		return input
	}
	o, _ := input.(map[string]any)
	return o[m.jn.FieldName(m.f.Struct(m.Method.Input), m.Field)]
}

// whole reads the value params holds as a whole: a struct or a list is the
// params itself, `unit` is no params or an empty array or object, and any
// other value is the params or the one item of an array.
func (f *Facet) whole(t schema.TypeRef, params any) any {
	l, isArray := params.([]any)
	switch {
	case f.Struct(t) != nil || f.IsList(t):
		return params
	case isNamed(f.idx, t, schema.TypeUnit):
		if o, ok := params.(map[string]any); isArray && len(l) == 0 || ok && len(o) == 0 {
			return nil
		}
	case isArray && len(l) == 1:
		return l[0]
	}
	return params
}

// RPCCode returns the code an Error is answered with over JSON-RPC: the
// `code` of the `sparrow.jsonrpc` of its sigil, or, for a core code, of the
// struct of its details, or else -32601 for `unimplemented` and otherwise
// the code its error status derives: -32000 less the status's part over 400
// for a 4xx, -32601 for 501 and -32603 for any other
// (sparrow.bridges.errors.hosted_jsonrpc_code). f may be nil, before the
// facet is known.
func (f *Facet) RPCCode(code status.Code, detailsType uint64) int {
	st := Status{HTTP: CoreHTTP(code)}
	if f != nil {
		var a schema.Annotations
		if code.IsCore() {
			if td := f.Def.Type(detailsType); td != nil {
				a = td.Annotations
			}
		} else if sg := f.Def.Sigil(uint64(code)); sg != nil {
			a = sg.Annotations
		}
		if r, ok := Annotation(a, "sparrow.jsonrpc"); ok {
			r.Need("code")
			if n, _ := r.Int("code"); r.Valid() {
				return int(n)
			}
		}
		st = f.Status(code, detailsType)
	}
	switch {
	case code == status.Unimplemented || st.HTTP == 501:
		return RPCMethodNotFound
	case st.HTTP >= 400 && st.HTTP <= 499:
		return -32000 - (st.HTTP - 400)
	}
	return RPCInternalError
}

// RPCError returns the error object of an Error: its code, its message and,
// as `data`, its error's id, or else the name of its status, and the JSON
// form of the details' value where it has any
// (sparrow.bridges.jsonrpc.host.jsonrpc_error_objects). detailsType is the
// type of the details, 0 for none. f may be nil, before the facet is known.
func RPCError(f *Facet, code status.Code, message string, detailsType uint64, details any) map[string]any {
	st := Status{Name: code.String()}
	if f != nil {
		st = f.Status(code, detailsType)
	}
	data := map[string]any{"id": coalesce(st.ID, st.Name)}
	if details != nil {
		data["details"] = details
	}
	return map[string]any{"code": f.RPCCode(code, detailsType), "message": message, "data": data}
}

// ToParams places the JSON form of a call's input as the params of a
// request, the inverse of FromParams: nil where there are none.
func (m *RPCMethod) ToParams(input any) any {
	st := m.f.Struct(m.Method.Input)
	if st == nil {
		switch {
		case isNamed(m.f.idx, m.Method.Input, schema.TypeUnit):
			return nil
		case m.f.IsList(m.Method.Input):
			return input
		}
		return []any{input}
	}
	obj, _ := input.(map[string]any)
	switch {
	case m.Field != nil:
		v := obj[m.jn.FieldName(st, m.Field)]
		if m.f.Struct(m.Field.Type) != nil || m.f.IsList(m.Field.Type) || v == nil {
			return v
		}
		return []any{v}
	case m.ByPosition:
		fields := LiveFields(st)
		out := make([]any, 0, len(fields))
		for _, fd := range fields {
			out = append(out, obj[m.jn.FieldName(st, fd)])
		}
		for len(out) > 0 && out[len(out)-1] == nil {
			out = out[:len(out)-1]
		}
		return out
	}
	return obj
}

// Subscription is a server stream with a `unit` input whose items are the
// notifications of a name that its server sends
// (sparrow.bridges.jsonrpc.client.server_notifications).
type Subscription struct {
	*Method
	Name string
}

// Subscriptions lists the notification streams of the facet by their
// JSON-RPC names; JSON-RPC hosts don't carry them.
func (r *RPC) Subscriptions() []Subscription {
	var out []Subscription
	for _, m := range r.f.Methods {
		if rec, ok := Annotation(m.Def.Annotations, "sparrow.jsonrpc"); ok && m.Plain && m.Shape == ServerStream && isNamed(r.f.idx, m.Input, schema.TypeUnit) {
			name, has := rec.Text("name")
			on, _ := rec.Bool("notifications")
			if !has {
				name = m.Def.Name
			}
			if on && rec.Valid() && name != "" {
				out = append(out, Subscription{m, name})
			}
		}
	}
	return out
}
