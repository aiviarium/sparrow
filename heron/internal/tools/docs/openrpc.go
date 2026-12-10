package docs

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/aiviarium/sparrow/go/lang/jsonnames"
	"github.com/aiviarium/sparrow/go/lang/resolve"
	"github.com/aiviarium/sparrow/go/lang/types"
)

// OpenRPC writes an OpenRPC 1.3 document for each api with JSON-RPC
// methods, by its path: each method by its wire name, with its params,
// its result unless it's a notification, its errors and its examples, and
// every type the methods name a JSON Schema in the components. It's an
// extra for outside tooling; the docs stay the reference.
func OpenRPC(tree *resolve.Tree, c *types.Checker) map[string][]byte {
	s := New(tree, c, Options{})
	out := map[string][]byte{}
	for _, j := range s.rpc().JSONAPIs {
		b, _ := json.MarshalIndent(s.openRPC(j.API), "", "  ")
		out[j.API.Path()+".json"] = append(b, '\n')
	}
	return out
}

func (s *Site) openRPC(api *resolve.Node) *omap {
	j := s.rpc().JSONAPIOf(api)
	s.jsonNames = j.Names
	defer func() { s.jsonNames = jsonnames.Names{} }()
	doc := &omap{}
	doc.set("openrpc", "1.3.2")
	info := &omap{}
	info.set("title", displayName(s, api))
	info.set("version", "0.0.0")
	if d := plainText(s.proseHTML(api)); d != "" {
		info.set("description", d)
	}
	doc.set("info", info)
	if len(j.Servers) > 0 {
		var servers []any
		for i, u := range j.Servers {
			sv := &omap{}
			sv.set("name", "server"+strconv.Itoa(i+1))
			sv.set("url", u)
			servers = append(servers, sv)
		}
		doc.set("servers", servers)
	}
	var named []*resolve.Node
	seen := map[*resolve.Node]bool{}
	ref := func(n *resolve.Node) {
		if !seen[n] {
			seen[n] = true
			named = append(named, n)
		}
	}
	var methods []any
	for _, jm := range j.Methods {
		o := s.readOp(jm.Op)
		me := &omap{}
		me.set("name", jm.Name)
		if d := firstSentence(plainText(s.proseHTML(jm.Op))); d != "" {
			me.set("summary", d)
		}
		if d := plainText(s.proseHTML(jm.Op)); d != "" {
			me.set("description", d)
		}
		if jm.ByPosition {
			me.set("paramStructure", "by-position")
		} else {
			me.set("paramStructure", "by-name")
		}
		params := []any{}
		if jm.Whole != nil {
			// The record's fields are the params, by name.
			for _, p := range o.params {
				if p.name != jm.Whole.Name || p.typ.decl == nil {
					continue
				}
				for _, mem := range s.members(p.typ.decl, s.envFor(p.typ)) {
					cd := &omap{}
					cd.set("name", j.Names.Member(mem.node))
					cd.set("required", !mem.optional && !mem.typ.optional && mem.def == nil)
					cd.set("schema", s.schemaOf(mem.typ, ref))
					params = append(params, cd)
				}
			}
		} else {
			for i, p := range o.params {
				cd := &omap{}
				cd.set("name", jm.Params[i].Wire)
				cd.set("required", !p.optional)
				if p.doc != nil {
					cd.set("description", plainText(s.renderText([]resolve.Site{{File: p.site.File, N: p.doc, Scope: p.site.Scope}})))
				}
				cd.set("schema", s.schemaOf(p.typ, ref))
				params = append(params, cd)
			}
		}
		me.set("params", params)
		if !jm.Notification {
			res := &omap{}
			res.set("name", "result")
			if jm.NullResult {
				res.set("schema", map[string]any{"type": "null"})
			} else {
				res.set("schema", s.schemaOf(o.returns, ref))
			}
			me.set("result", res)
		}
		var errs []any
		for _, e := range jm.Errors {
			code, err := strconv.Atoi(e.JSONRPC)
			if err != nil {
				continue
			}
			eo := &omap{}
			eo.set("code", code)
			msg := e.Message
			if msg == "" {
				msg = e.Node.Name
			}
			eo.set("message", msg)
			errs = append(errs, eo)
		}
		if len(errs) > 0 {
			me.set("errors", errs)
		}
		var exs []any
		for i := range o.examples {
			ex := &o.examples[i]
			eo := &omap{}
			eo.set("name", ex.node.Name)
			var ps []any
			for _, p := range o.params {
				v, ok := ex.values[p.name]
				if !ok {
					continue
				}
				v = s.wireValue(p.typ, v, j.Names)
				if jm.Whole != nil {
					if mm, ok := v.(*omap); ok {
						for _, k := range mm.keys {
							pp := &omap{}
							pp.set("name", k)
							pp.set("value", mm.vals[k])
							ps = append(ps, pp)
						}
					}
					continue
				}
				pp := &omap{}
				pp.set("name", j.Names.Param(p.syn))
				pp.set("value", v)
				ps = append(ps, pp)
			}
			if ps == nil {
				ps = []any{}
			}
			eo.set("params", ps)
			if ex.hasRet {
				r := &omap{}
				r.set("name", "result")
				r.set("value", s.wireValue(o.returns, ex.returns, j.Names))
				eo.set("result", r)
			} else if ex.throws != nil {
				continue // OpenRPC pairs a result, not an error
			}
			exs = append(exs, eo)
		}
		if len(exs) > 0 {
			me.set("examples", exs)
		}
		methods = append(methods, me)
	}
	doc.set("methods", methods)
	schemas := &omap{}
	for i := 0; i < len(named); i++ {
		t := named[i]
		schemas.set(t.Name, s.typeSchema(t, ref))
	}
	comp := &omap{}
	comp.set("schemas", schemas)
	doc.set("components", comp)
	return doc
}

func refTo(p string) map[string]any { return map[string]any{"$ref": p} }

// schemaOf is the JSON Schema of a type as written; a declared type is a
// reference to its component, which ref records.
func (s *Site) schemaOf(x texpr, ref func(*resolve.Node)) any {
	switch x.name {
	case "String":
		return map[string]any{"type": "string"}
	case "Int":
		return map[string]any{"type": "integer"}
	case "Float", "Number":
		return map[string]any{"type": "number"}
	case "Bool":
		return map[string]any{"type": "boolean"}
	case "Timestamp":
		return map[string]any{"type": "string", "format": "date-time"}
	case "Duration":
		return map[string]any{"type": "string"}
	case "Any":
		return map[string]any{}
	case "List", "Set", "Stream":
		if len(x.args) == 1 {
			return map[string]any{"type": "array", "items": s.schemaOf(x.args[0], ref)}
		}
	case "Map":
		if len(x.args) == 2 {
			return map[string]any{"type": "object", "additionalProperties": s.schemaOf(x.args[1], ref)}
		}
	}
	if len(x.union) > 0 {
		var one []any
		for _, u := range x.union {
			one = append(one, s.schemaOf(u, ref))
		}
		return map[string]any{"oneOf": one}
	}
	if t := x.decl; t != nil && s.own(t) && s.isTypeDecl(t) {
		ref(t)
		return refTo("#/components/schemas/" + t.Name)
	}
	return map[string]any{}
}

// typeSchema is a declared type's component: an enum's values, or a
// record's fields with their docs, its optional fields not required.
func (s *Site) typeSchema(t *resolve.Node, ref func(*resolve.Node)) *omap {
	out := &omap{}
	if d := plainText(s.proseHTML(t)); d != "" {
		out.set("description", d)
	}
	if s.kindPath(t) == "types.enum" {
		var vals []string
		for _, v := range t.Children {
			if v.Name != "" {
				vals = append(vals, v.Name)
			}
		}
		out.set("type", "string")
		out.set("enum", vals)
		return out
	}
	if s.kindPath(t) == "types.union" && !s.Checker.UnionTagged(t) {
		// An untagged union's values are one of its variants, told apart by
		// their shape alone; its body names are labels only.
		var one []any
		for _, m := range s.members(t, nil) {
			one = append(one, s.schemaOf(m.typ, ref))
		}
		out.set("oneOf", one)
		return out
	}
	out.set("type", "object")
	props := &omap{}
	var required []string
	for _, m := range s.members(t, nil) {
		sc := s.schemaOf(m.typ, ref)
		if m.node != nil {
			if d := plainText(s.proseHTML(m.node)); d != "" {
				if mm, ok := sc.(map[string]any); ok {
					c := map[string]any{"description": d}
					for k, v := range mm {
						c[k] = v
					}
					sc = c
				}
			}
		}
		props.set(s.jsonNames.Member(m.node), sc)
		if !m.optional && !m.typ.optional && m.def == nil {
			required = append(required, m.name)
		}
	}
	out.set("properties", props)
	if len(required) > 0 {
		out.set("required", required)
	}
	return out
}

// plainText is rendered HTML as text, its tags dropped and its entities
// read.
func plainText(h string) string {
	var b strings.Builder
	depth := 0
	for _, r := range h {
		switch {
		case r == '<':
			depth++
		case r == '>' && depth > 0:
			depth--
		case depth == 0:
			b.WriteRune(r)
		}
	}
	r := strings.NewReplacer("&amp;", "&", "&lt;", "<", "&gt;", ">", "&#34;", `"`, "&#39;", "'", "&quot;", `"`)
	return strings.Join(strings.Fields(r.Replace(b.String())), " ")
}
