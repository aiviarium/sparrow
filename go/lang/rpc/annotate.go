package rpc

// What a facet carries besides its wire shapes: the description annotations
// of what the tree already says about it (sparrow.views.descriptions), and
// the binding annotations its service's bindings write for the hub's
// bridges (sparrow.bridges.annotations), each only where it differs from
// the default the bridges stand in with. They are written before the
// facet's ids and hash are built, so the hash covers them. An interface
// carries none.

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/lang/ast"
	"github.com/aiviarium/sparrow/go/lang/bind"
	"github.com/aiviarium/sparrow/go/lang/jsonnames"
	"github.com/aiviarium/sparrow/go/lang/project"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/schema"
)

type rec = map[string]any

// put sets an annotation to a CBOR value, unless the tree wrote one.
func put(a *schema.Annotations, key string, v any) {
	if _, ok := (*a)[key]; ok {
		return
	}
	raw, err := cbor.Encode(v)
	if err != nil {
		return
	}
	if *a == nil {
		*a = schema.Annotations{}
	}
	(*a)[key] = raw
}

// annotate writes a facet's annotations.
func (m *Model) annotate(f *SparrowFacet) {
	m.describe(f)
	for _, svc := range f.Services {
		for _, b := range m.Bindings.OfService(svc.API) {
			if !Own(b.Node) {
				continue
			}
			switch b.Kind {
			case "http.binding":
				m.bridgeHTTP(f, svc, b)
			case "jsonrpc.binding":
				m.bridgeJSONRPC(f, svc, b)
			case "proto.service":
				m.bridgeProto(f, svc, b)
			}
		}
		m.bridgeErrors(svc)
	}
}

// describe writes `@display` as sparrow.title, `@icon` as sparrow.icon, a
// call's examples as sparrow.examples, the constraint annotations as
// sparrow.constraints, the meaning annotations as sparrow.role, sparrow.tone,
// sparrow.unit, sparrow.media_type and sparrow.effect, and a facet block's doc
// comment as the facet's own doc. A facet that implements an interface has
// the descriptions of the interface's definitions too, which the interface
// has none of (sparrow.language.apis.sparrow.service_interfaces).
func (m *Model) describe(f *SparrowFacet) {
	n := f.node
	if f.Service != nil {
		n = f.Service
	} else if f.DocKey != "" {
		// A block facet's doc comment describes the facet itself; a default
		// facet's service carries its own.
		if doc := DocOf(f.node); doc != "" {
			put(&f.Annotations, f.DocKey, unescapeDoc(doc))
		}
	}
	titled(&f.Annotations, n, true)
	m.describeDefs(f, f.Services, f.Types, f.Sigils)
	// The interface's definitions are the facets' to describe, as they are
	// shared: the first facet reads them, for all, and the interface as
	// built keeps its hash.
	if i := f.Implements; i != nil && !i.described {
		i.described = true
		m.describeDefs(f, i.Services, i.Types, i.Sigils)
	}
}

// titled writes the node's `@display` as sparrow.title and its `@icon` as
// sparrow.icon, where an icon is meant.
func titled(a *schema.Annotations, n *resolve.Node, icon bool) {
	if n == nil {
		return
	}
	if s, ok := project.AnnotationString(n, "display"); ok && s != "" {
		put(a, "sparrow.title", s)
	}
	if s, ok := project.AnnotationString(n, "icon"); ok && s != "" && icon {
		put(a, "sparrow.icon", s)
	}
}

// describeDefs writes the descriptions of services, types and sigils the
// facet reads.
func (m *Model) describeDefs(f *SparrowFacet, svcs []*SparrowService, types []*SparrowType, sigils []*SparrowSigil) {
	for _, svc := range svcs {
		titled(&svc.Annotations, svc.API, true)
		for _, me := range svc.Methods {
			titled(&me.Annotations, me.Op, true)
			m.mean(&me.Annotations, nodeSites(me.Op), me.Name, SparrowRef{})
			if ex := m.examples(f, me); len(ex) > 0 {
				put(&me.Annotations, "sparrow.examples", ex)
			}
		}
	}
	for _, t := range types {
		titled(&t.Annotations, t.Node, true)
		if t.Kind == schema.KindAlias {
			m.constrain(&t.Annotations, nodeSites(t.Node), t.Name, t.Target)
			m.mean(&t.Annotations, nodeSites(t.Node), t.Name, t.Target)
		}
		var params []param
		if t.Method != nil {
			params, _ = m.r.opSignature(t.Method.Op)
		}
		for i, x := range t.Fields {
			titled(&x.Annotations, x.Node, t.Kind == schema.KindUnion) // a union's variant has an icon, a field has none
			sites := nodeSites(x.Node)
			if x.Node == nil && i < len(params) {
				sites = paramSites(params[i])
			}
			m.constrain(&x.Annotations, sites, x.Name, x.Type)
			m.mean(&x.Annotations, sites, x.Name, x.Type)
		}
		for _, v := range t.Values {
			titled(&v.Annotations, v.Node, true)
			m.mean(&v.Annotations, nodeSites(v.Node), v.Name, SparrowRef{})
		}
	}
	for _, s := range sigils {
		titled(&s.Annotations, s.Error, false)
	}
}

// examples lists a call's examples as sparrow.examples does, in the order
// written: the name, the arguments as JSON text, and the result as JSON text
// or the status name of the error it fails with.
func (m *Model) examples(f *SparrowFacet, me *SparrowMethod) []any {
	var out []any
	params, _ := m.r.opSignature(me.Op)
	for _, ch := range me.Op.Children {
		if project.KindPath(m.r.c, ch) != "types.example" {
			continue
		}
		e := rec{}
		if ch.Name != "" {
			e["name"] = ch.Name
		}
		args := map[string]string{}
		for _, fld := range ch.Children {
			if fld.Value == nil {
				continue
			}
			v := m.jsonOf(f, fld.Value, fld.ValueSite, 0)
			switch fld.Name {
			case "returns":
				e["output"] = v
			case "throws":
				t := project.RefTarget(m.r.c, fld.Value.Syntax(), fld.ValueSite)
				for _, x := range me.Errors {
					switch {
					case x.Node != t:
					case x.SparrowSigil != nil:
						e["error"] = x.SparrowSigil.Name
					default:
						e["error"] = x.Sparrow
					}
				}
			default:
				args[fld.Name] = v
			}
		}
		switch {
		case me.InputType != nil:
			var in []string
			for i, p := range params {
				if v, ok := args[p.name]; ok && i < len(me.InputType.Fields) {
					in = append(in, strconv.Quote(me.InputType.Fields[i].Name)+":"+v)
				}
			}
			if len(in) > 0 {
				e["input"] = "{" + strings.Join(in, ",") + "}"
			}
		case len(params) == 1 && me.Unwrap:
			if v, ok := args[params[0].name]; ok {
				e["input"] = v
			}
		}
		if len(e) > 0 {
			out = append(out, e)
		}
	}
	return out
}

// jsonOf writes an example's value as JSON text: a type's constructor as an
// object of its members in the facet's names, an enum's variant as its
// name.
func (m *Model) jsonOf(f *SparrowFacet, e ast.Expr, site resolve.Site, depth int) string {
	quote := func(s string) string { j, _ := json.Marshal(s); return string(j) }
	if e == nil || depth > 8 {
		return "null"
	}
	switch e := e.(type) {
	case ast.Literal:
		switch {
		case e.KwTrue() != nil:
			return "true"
		case e.KwFalse() != nil:
			return "false"
		case e.Number() != nil:
			return e.Number().Text
		}
		return "null"
	case ast.StringLit:
		v, _ := resolve.StringValue(e.N)
		return quote(v)
	case ast.ArrayExpr:
		var parts []string
		for _, x := range e.Exprs() {
			parts = append(parts, m.jsonOf(f, x, site, depth+1))
		}
		return "[" + strings.Join(parts, ",") + "]"
	case ast.MapExpr:
		var parts []string
		for _, en := range e.MapEntries() {
			parts = append(parts, quote(resolve.PathText(en.Path().N))+":"+m.jsonOf(f, en.Expr(), site, depth+1))
		}
		return "{" + strings.Join(parts, ",") + "}"
	case ast.CallExpr:
		var names []string
		if t := project.RefTarget(m.r.c, e.Callee().Syntax(), site); t != nil {
			for _, mem := range m.r.members(t, nil) {
				names = append(names, mem.name)
			}
		}
		var parts []string
		pos := 0
		for _, a := range e.Args().Args() {
			switch a := a.(type) {
			case ast.NamedArg:
				if a.Ident() != nil {
					parts = append(parts, quote(f.name(a.Ident().Text))+":"+m.jsonOf(f, a.Expr(), site, depth+1))
				}
			case ast.PositionalArg:
				if pos < len(names) {
					parts = append(parts, quote(f.name(names[pos]))+":"+m.jsonOf(f, a.Expr(), site, depth+1))
				}
				pos++
			}
		}
		return "{" + strings.Join(parts, ",") + "}"
	case ast.PathExpr:
		t := project.RefTarget(m.r.c, e.Path().N, site)
		switch {
		case t == nil:
			return quote(strings.TrimSpace(e.N.Text()))
		case t.Parent != nil && project.KindPath(m.r.c, t.Parent) == "types.enum":
			return quote(f.name(t.Name))
		case t.Value != nil:
			return m.jsonOf(f, t.Value, t.ValueSite, depth+1)
		}
		return quote(t.Name)
	case ast.ParenExpr:
		return m.jsonOf(f, e.Expr(), site, depth+1)
	default:
	}
	return quote(strings.TrimSpace(e.Syntax().Text()))
}

// ---- bindings ----------------------------------------------------------------

// bridgeHTTP writes an http.binding: the base path, the routes its entries
// give, and the JSON names it sets.
func (m *Model) bridgeHTTP(f *SparrowFacet, svc *SparrowService, b *bind.Binding) {
	if p := b.Args.String(-1, "base_path"); p != "" {
		put(&f.Annotations, "sparrow.http", rec{"basePath": p})
	}
	verbs := map[string]uint64{"GET": 0, "POST": 1, "PUT": 2, "PATCH": 3, "DELETE": 4}
	for _, me := range svc.Methods {
		r := bind.HTTPRoute(m.r.c, b.Entry(me.Op))
		if r == nil {
			continue
		}
		verb, ok := verbs[r.Method]
		if !ok {
			continue
		}
		var path []string
		for _, s := range strings.Split(r.Path, "/") {
			if strings.HasPrefix(s, ":") {
				s = ":" + f.name(s[1:])
			}
			path = append(path, s)
		}
		a := rec{"method": verb, "path": strings.Join(path, "/")}
		if r.Entry.Args.Named["status"] != nil {
			a["status"] = uint64(r.Status)
		}
		if r.OwnProduces && len(r.Produces) > 0 {
			a["produces"] = r.Produces[0]
		}
		if r.OwnAccepts && len(r.Accepts) > 0 {
			a["accepts"] = r.Accepts
		}
		in, out := rec{}, rec{}
		if me.InputType != nil {
			for i, p := range r.Params {
				switch {
				case i >= len(me.InputType.Fields):
				case p.In == "header":
					in[me.InputType.Fields[i].Name] = "header:" + p.Header
				case p.Placed && (p.In == "query" || p.In == "body"):
					in[me.InputType.Fields[i].Name] = p.In
				}
			}
		}
		for _, x := range r.Returns {
			switch x.In {
			case "header":
				out[f.name(x.Member)] = "header:" + x.Header
			case "body":
				out[f.name(x.Member)] = "body"
			}
		}
		if len(in) > 0 {
			a["in"] = in
		}
		if len(out) > 0 {
			a["out"] = out
		}
		put(&me.Annotations, "sparrow.http", a)
	}
	m.jsonKeys(f, "sparrow.http", b)
}

// bridgeJSONRPC writes a jsonrpc.binding: each method's name and params,
// and the JSON names it sets.
func (m *Model) bridgeJSONRPC(f *SparrowFacet, svc *SparrowService, b *bind.Binding) {
	for _, me := range svc.Methods {
		jm := m.jsonOps[me.Op]
		if jm == nil || jm.API.Binding != b {
			continue
		}
		a := rec{}
		if jm.Name != me.Name {
			a["name"] = jm.Name
		}
		switch {
		case jm.Whole != nil && me.InputType != nil && len(me.InputType.Fields) == 1:
			a["params"] = "field:" + me.InputType.Fields[0].Name
		case jm.ByPosition:
			a["params"] = "by_position"
		}
		if len(a) > 0 {
			put(&me.Annotations, "sparrow.jsonrpc", a)
		}
	}
	m.jsonKeys(f, "sparrow.jsonrpc", b)
}

// jsonKeys writes the names a binding's json statements and case give the
// members of the facet's types and the parameters of its inputs, where they
// differ from the facet's own.
func (m *Model) jsonKeys(f *SparrowFacet, key string, b *bind.Binding) {
	names := jsonnames.Read(b.Stmts)
	for _, t := range f.Types {
		var params []param
		if t.Method != nil {
			params, _ = m.r.opSignature(t.Method.Op)
		}
		for i, x := range t.Fields {
			name := ""
			switch {
			case x.Node != nil:
				name = names.Member(x.Node)
			case i < len(params):
				name = names.Param(params[i].syn)
			}
			if name != "" && name != x.Name && !x.Removed {
				put(&x.Annotations, key, rec{"name": name})
			}
		}
	}
}

// bridgeProto writes a proto.service: the facet's package, the service's and
// its methods' names, idempotency, timeouts and metadata, and the numbers
// and reserved numbers of the messages.
func (m *Model) bridgeProto(f *SparrowFacet, svc *SparrowService, b *bind.Binding) {
	var ps *Service
	for _, s := range m.Services {
		if s.Binding == b {
			ps = s
		}
	}
	if ps == nil {
		return
	}
	if ps.Package != derivedPackage(f.Name, f.Version) {
		put(&f.Annotations, "sparrow.proto", rec{"package": ps.Package})
	}
	if ps.Name != serviceMessageName(svc.Name) {
		put(&svc.Annotations, "sparrow.proto", rec{"name": ps.Name})
	}
	for _, me := range svc.Methods {
		var pm *Method
		for _, x := range ps.Methods {
			if x.Op == me.Op {
				pm = x
			}
		}
		if pm == nil {
			continue
		}
		a := rec{}
		if pm.Name != Pascal(me.Name) {
			a["name"] = pm.Name
		}
		switch pm.Idempotency {
		case "NO_SIDE_EFFECTS":
			a["idempotency"] = uint64(0)
		case "IDEMPOTENT":
			a["idempotency"] = uint64(1)
		}
		if d, err := time.ParseDuration(pm.Timeout); err == nil {
			a["timeoutMs"] = uint64(d.Milliseconds())
		}
		md := rec{}
		for _, x := range pm.Metadata {
			md[f.name(x.Param)] = x.Name
		}
		if len(md) > 0 {
			a["metadata"] = md
		}
		if len(a) > 0 {
			put(&me.Annotations, "sparrow.proto", a)
		}
		if me.InputType != nil {
			params, _ := m.r.opSignature(me.Op)
			for i, p := range params {
				for _, rf := range pm.Request.Fields {
					if rf.Name == p.name && rf.Number != i+1 && i < len(me.InputType.Fields) {
						put(&me.InputType.Fields[i].Annotations, "sparrow.proto", rec{"number": uint64(rf.Number)})
					}
				}
			}
		}
	}
	pkg := m.Packages[ps.Package]
	for _, t := range f.Types {
		if pkg == nil || t.Node == nil {
			continue
		}
		for _, msg := range pkg.Messages {
			if msg.Node != t.Node || msg.Method != nil || msg.Name != t.Name {
				continue
			}
			tomb := map[int]bool{}
			for _, x := range t.Fields {
				if x.Removed {
					tomb[int(x.Tag)+1] = true
				}
				for _, mf := range msg.Fields {
					if x.Node != nil && mf.Node == x.Node && mf.Number != int(x.Tag)+1 {
						put(&x.Annotations, "sparrow.proto", rec{"number": uint64(mf.Number)})
					}
				}
			}
			var res []any
			for _, n := range msg.Reserved {
				if !tomb[n] {
					res = append(res, uint64(n))
				}
			}
			if len(res) > 0 {
				put(&t.Annotations, "sparrow.proto", rec{"reserved": res})
			}
		}
		for _, e := range pkg.Enums {
			if e.Node != t.Node {
				continue
			}
			for i, v := range t.Values {
				for _, ev := range e.Values {
					if v.Node != nil && ev.Variant == v.Node.Name && ev.Number != i+1 {
						put(&v.Annotations, "sparrow.proto", rec{"number": uint64(ev.Number)})
					}
				}
			}
		}
	}
}

// serviceMessageName is a gRPC service's default name: its name in upper
// camel case, followed by Service unless it ends in it.
func serviceMessageName(name string) string {
	n := Pascal(name)
	if !strings.HasSuffix(n, "Service") {
		n += "Service"
	}
	return n
}

// derivedPackage is a facet's protobuf package where its binding names none
// (sparrow.bridges.grpc.derived_package): its name with `-` written `_` and
// `_` put before a segment that starts with a digit, then `.v` and its major
// version.
func derivedPackage(name, version string) string {
	segs := strings.Split(strings.ReplaceAll(name, "-", "_"), ".")
	for i, s := range segs {
		if s != "" && s[0] >= '0' && s[0] <= '9' {
			segs[i] = "_" + s
		}
	}
	return strings.Join(segs, ".") + ".v" + schema.Major(version)
}

// bridgeErrors writes what an error is on every protocol: its status and id
// as sparrow.error, and the codes the bindings set for it, on its sigil, or
// on the struct of its details.
func (m *Model) bridgeErrors(svc *SparrowService) {
	for _, me := range svc.Methods {
		for _, x := range me.Errors {
			var targets []*schema.Annotations
			name := ""
			if x.SparrowSigil != nil {
				targets, name = append(targets, &x.SparrowSigil.Annotations), x.SparrowSigil.Name
			}
			if x.SparrowDetails != nil {
				if d := x.SparrowDetails.Named(); d != nil && d.Node == x.Node {
					targets, name = append(targets, &d.Annotations), d.Name
				}
			}
			for _, a := range targets {
				if n, err := strconv.ParseUint(x.Status, 10, 64); err == nil {
					info := rec{"status": n}
					if x.ID != name {
						info["id"] = x.ID
					}
					put(a, "sparrow.error", info)
				}
				if n, err := strconv.Atoi(x.JSONRPC); err == nil && x.JSONRPCExplicit {
					put(a, "sparrow.jsonrpc", rec{"code": int64(n)})
				}
				if x.GRPCExplicit {
					put(a, "sparrow.proto", rec{"code": x.GRPC})
				}
			}
		}
	}
}
