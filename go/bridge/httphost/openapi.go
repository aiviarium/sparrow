package httphost

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

const jsonType = "application/json"

// obj is a JSON object.
type obj = map[string]any

// openapi answers GET /sparrow/openapi.json: the document is built from the
// caller's schema on every request, so it follows the schema as it changes
// (sparrow.bridges.http.openapi).
func (b *Handler) openapi(w http.ResponseWriter, r *http.Request, sc *schema.Schema) {
	if r.Method != http.MethodGet {
		fail(w, nil, &refusal{http: http.StatusMethodNotAllowed, code: status.Unimplemented, msg: "read the document with GET", allow: "GET"})
		return
	}
	w.Header().Set("Cache-Control", "private, no-cache")
	w.Header().Set("Content-Type", "application/json")
	// The hub's views facet names the views of a facet's assets too, where
	// their manifest can be got: a few seconds at most, so that an asset
	// source that is down never holds the document back.
	ctx, cancel := context.WithTimeout(r.Context(), assetWait)
	defer cancel()
	views := func(f *schema.Facet) []string {
		files, _ := b.host.ViewAssets(ctx, f)
		return slices.Collect(maps.Keys(files))
	}
	code := func(f *schema.Facet) []viewsiface.Code {
		c, _ := b.host.CodeAssets(ctx, f)
		return c
	}
	_ = json.NewEncoder(w).Encode(OpenAPI(sc, b.host.Anonymous(), views, code))
}

// assetWait is how long a document waits for the manifests of view assets.
const assetWait = 5 * time.Second

// OpenAPI describes every route the bridge serves for the facets of a
// schema as an OpenAPI 3.1 document
// (sparrow.bridges.http.openapi.openapi_document), for a hub that lets
// anonymous callers in or not. assetViews gives the names of a facet's view
// assets, and is nil where there are none to read, as for `sparrow generate
// openapi`, which writes the same document for the facets of a tree.
func OpenAPI(sc *schema.Schema, anonymous bool, assetViews func(*schema.Facet) []string, code func(*schema.Facet) []viewsiface.Code) map[string]any {
	paths := obj{}
	schemas := obj{"Problem": problemSchema}
	tags := []any{}
	ifaces := interfaceNames(sc.Annotations["sparrow.interfaces"])
	for i := range sc.Facets {
		d := newFacetDoc(&sc.Facets[i])
		tag := obj{"name": d.f.Name}
		if s := bridge.Text(d.f.Annotations, "sparrow.doc"); s != "" {
			tag["description"] = s
		}
		// What a renderer needs of the facet to list it and find its views
		// (sparrow.bridges.http.openapi.openapi_facet and openapi_view_names).
		tag["x-sparrow-version"] = d.f.Version
		tag["x-sparrow-title"] = d.title()
		if s := bridge.Text(d.f.Annotations, "sparrow.icon"); s != "" {
			tag["x-sparrow-icon"] = s
		}
		if s := ifaces[string(d.f.Implements)]; s != "" {
			tag["x-sparrow-interface"] = s
		}
		if viewsiface.Implements(d.f) {
			tag["x-sparrow-own-views"] = true
		} else {
			if s := bridge.Text(d.f.Annotations, viewsiface.Annotation); s != "" {
				tag["x-sparrow-views-provider"] = s
			}
			if names := viewNames(d.f, assetViews); len(names) > 0 {
				tag["x-sparrow-views"] = names
			}
		}
		if unlisted(d.f, assetViews) {
			tag["x-sparrow-unlisted"] = true
		}
		if code != nil {
			if c := codeEntries(code(d.f)); len(c) > 0 {
				tag["x-sparrow-code"] = c
			}
		}
		tags = append(tags, tag)
		for j := range d.f.Types {
			td := &d.f.Types[j]
			schemas[d.key(td.Name)] = d.definition(td)
		}
		for _, m := range d.bf.Methods {
			if m.Default == nil {
				continue
			}
			op := d.operation(m, m.Default, d.f.Name+"/"+d.callName(m))
			op["x-sparrow-method"] = m.Def.ID
			op["x-sparrow-service"] = m.Service.Name
			if m.Def.Flags&schema.MethodIdempotent != 0 {
				op["x-sparrow-idempotent"] = true
			}
			op["x-sparrow-effect"] = string(viewsiface.EffectOf(m.Def))
			if s := viewsiface.Icon(m.Def.Annotations); s != "" {
				op["x-sparrow-icon"] = s
			}
			d.add(paths, "/sparrow/call/"+d.f.Name+"/"+d.callName(m), "post", op)
			if m.Route != nil {
				var p strings.Builder
				for _, s := range m.Route.Segments {
					p.WriteString("/" + s.Lit)
					if s.Param != "" {
						p.WriteString("{" + s.Param + "}")
					}
				}
				d.add(paths, "/sparrow/http/"+d.f.Name+p.String(), strings.ToLower(m.Route.Verb), d.operation(m, m.Route, d.f.Name+"/"+d.callName(m)+"/http"))
			}
		}
	}
	security := []any{obj{"bearer": []any{}}}
	if anonymous {
		security = append(security, obj{})
	}
	title, version := bridge.Info(sc)
	return obj{
		"openapi":    "3.1.0",
		"info":       obj{"title": title, "version": version},
		"security":   security,
		"tags":       tags,
		"paths":      paths,
		"components": obj{"schemas": schemas, "securitySchemes": obj{"bearer": obj{"type": "http", "scheme": "bearer"}}},
	}
}

// problemSchema is the application/problem+json of an error
// (sparrow.bridges.http.host.problems).
var problemSchema = obj{
	"type": "object", "required": []any{"type", "status", "title", "detail", "code"},
	"properties": obj{
		"type": obj{"type": "string"}, "status": obj{"type": "integer"}, "title": obj{"type": "string"},
		"detail": obj{"type": "string"}, "code": obj{"type": "string"},
		"details": obj{"type": "object", "required": []any{"type", "value"},
			"properties": obj{"type": obj{"type": "integer", "minimum": 0}, "value": obj{}}},
	},
}

// facetDoc writes the parts of the document that belong to one facet.
type facetDoc struct {
	f     *schema.Facet
	bf    *bridge.Facet
	jn    *value.JSON
	types map[uint64]*schema.TypeDef
}

func newFacetDoc(f *schema.Facet) *facetDoc {
	return &facetDoc{f, bridge.For(f), value.NewJSON(f, value.HTTPAnnotation), f.TypeIndex()}
}

// title is the facet's title: its `sparrow.title`, or else its listed name
// as it is (sparrow.views.descriptions.title).
func (d *facetDoc) title() string {
	if s := bridge.Text(d.f.Annotations, "sparrow.title"); s != "" {
		return s
	}
	return d.f.Name
}

// unlisted reports whether a renderer leaves a facet out of the facets to
// open: a facet a client works through
// (sparrow.views.rendering.finding.client_facet).
func unlisted(f *schema.Facet, assetViews func(*schema.Facet) []string) bool {
	switch f.Name {
	case "sparrow.views", "sparrow.interfaces", "sparrow.nodes":
		return true
	}
	if viewsiface.Implements(f) || len(viewsiface.Authored(f.Annotations)) > 0 || bridge.Text(f.Annotations, viewsiface.Annotation) != "" || assetViews != nil && len(assetViews(f)) > 0 {
		return false
	}
	return len(viewsiface.Derive(f, nil, func(*schema.Method) bool { return true }).Body) == 0
}

// viewNames is the names of the views the hub's views facet serves for a
// facet other than its main view, from its annotation and its view assets
// in one namespace and those it derives for the facet's things, in ascending
// order (sparrow.bridges.http.openapi.openapi_view_names).
func viewNames(f *schema.Facet, assetViews func(*schema.Facet) []string) []any {
	seen := map[string]bool{}
	for n := range viewsiface.Authored(f.Annotations) {
		seen[n] = true
	}
	if assetViews != nil {
		for _, n := range assetViews(f) {
			seen[n] = true
		}
	}
	// The document is of the routes the caller is served, so every method
	// in it is one the derived views may draw.
	for _, n := range viewsiface.ThingViews(f, func(*schema.Method) bool { return true }) {
		seen[n] = true
	}
	delete(seen, "")
	names := []any{}
	for _, n := range slices.Sorted(maps.Keys(seen)) {
		names = append(names, n)
	}
	return names
}

// codeEntries is the code assets of a facet as a renderer finds them, each
// with its hash as base64url (sparrow.bridges.http.openapi.openapi_code).
func codeEntries(cs []viewsiface.Code) []any {
	out := []any{}
	for _, c := range cs {
		e := obj{"kind": c.Kind, "hash": base64.RawURLEncoding.EncodeToString(c.Hash), "mediaType": c.MediaType, "size": c.Size}
		if c.Name != "" {
			e["name"] = c.Name
		}
		if c.Hosts != nil {
			e["hosts"] = c.Hosts
		}
		out = append(out, e)
	}
	return out
}

// key is a type's name among the document's schemas: `<facet>.<Type>`, the
// facet's `/` written `_`.
func (d *facetDoc) key(name string) string { return bridge.SchemaKey(d.f.Name, name) }

func (d *facetDoc) ref(td *schema.TypeDef) string { return "#/components/schemas/" + d.key(td.Name) }

// definition is the JSON Schema of a type with the ids a view names it by:
// its TypeId, and for a struct or a union the tag of each field or variant
// under its JSON name (sparrow.bridges.http.openapi.openapi_ids), for an
// enum the titles of its values (openapi_enum_titles), and what a renderer
// draws it by (openapi_semantics).
func (d *facetDoc) definition(td *schema.TypeDef) obj {
	out := d.jn.Definition(td, d.ref)
	out["x-sparrow-type"] = td.ID
	d.semantics(td, out)
	if td.Kind == schema.KindEnum {
		titles := obj{}
		for _, id := range td.Values {
			if sg := d.f.Sigil(id); sg != nil {
				if s := bridge.Text(sg.Annotations, "sparrow.title"); s != "" {
					titles[value.EnumName(td, sg)] = s
				}
			}
		}
		if len(titles) > 0 {
			out["x-sparrow-titles"] = titles
		}
	}
	if td.Kind == schema.KindStruct || td.Kind == schema.KindUnion {
		tags := obj{}
		for i := range td.Fields {
			if fd := &td.Fields[i]; !fd.Removed() {
				tags[d.jn.FieldName(td, fd)] = fd.Tag
			}
		}
		out["x-sparrow-tags"] = tags
	}
	return out
}

// ref writes a reference to another facet's thing as x-sparrow-ref: an
// object, or an array of them for several refs
// (sparrow.views.descriptions.references.hub_refs).
func ref(to obj, rs []viewsiface.Ref) {
	out := []any{}
	for _, r := range rs {
		x := obj{"facet": r.Facet, "view": r.View}
		if r.Prefix != "" {
			x["prefix"] = r.Prefix
		}
		out = append(out, x)
	}
	switch len(out) {
	case 0:
	case 1:
		to["x-sparrow-ref"] = out[0]
	default:
		to["x-sparrow-ref"] = out
	}
}

// semantics writes the roles, units, tones and icons of a type's schema
// (sparrow.bridges.http.openapi.openapi_semantics): a struct's fields their
// roles and units, a union's variants their units, and an enum's values and a
// union's variants their tones and icons, under their names in the JSON form.
func (d *facetDoc) semantics(td *schema.TypeDef, out obj) {
	if s := viewsiface.Icon(td.Annotations); s != "" {
		out["x-sparrow-icon"] = s
	}
	unit := func(to obj, a schema.Annotations) {
		if s := viewsiface.Unit(a); s != "" {
			to["x-sparrow-unit"] = s
		}
	}
	tones, icons := obj{}, obj{}
	meaning := func(name string, a schema.Annotations) {
		if s := viewsiface.ToneName(a); s != "" {
			tones[name] = s
		}
		if s := viewsiface.Icon(a); s != "" {
			icons[name] = s
		}
	}
	switch td.Kind {
	case schema.KindAlias:
		unit(out, td.Annotations)
		ref(out, viewsiface.RefsOf(td.Annotations))
	case schema.KindEnum:
		for _, id := range td.Values {
			if sg := d.f.Sigil(id); sg != nil {
				meaning(value.EnumName(td, sg), sg.Annotations)
			}
		}
	case schema.KindStruct:
		roles := viewsiface.Roles(d.types, td)
		props := out["properties"].(obj)
		for i := range td.Fields {
			if fd := &td.Fields[i]; !fd.Removed() {
				p := props[d.jn.FieldName(td, fd)].(obj)
				unit(p, fd.Annotations)
				if r := roles[fd.Tag]; r != "" {
					p["x-sparrow-role"] = string(r)
				}
				ref(p, viewsiface.FieldRefs(d.types, fd))
			}
		}
	case schema.KindUnion:
		variants := out["oneOf"].([]any)
		k := 0
		for i := range td.Fields {
			if fd := &td.Fields[i]; !fd.Removed() {
				n := d.jn.FieldName(td, fd)
				p := variants[k].(obj)["properties"].(obj)[n].(obj)
				unit(p, fd.Annotations)
				ref(p, viewsiface.FieldRefs(d.types, fd))
				meaning(n, fd.Annotations)
				k++
			}
		}
	}
	if len(tones) > 0 {
		out["x-sparrow-tones"] = tones
	}
	if len(icons) > 0 {
		out["x-sparrow-icons"] = icons
	}
}

// callName is the method's name on its default route.
func (d *facetDoc) callName(m *bridge.Method) string {
	if d.bf.Lookup(m.Def.Name) == m {
		return m.Def.Name
	}
	return m.Service.Name + "." + m.Def.Name
}

// add puts an operation on a path; of methods that share a route, the one
// with the lower MethodId, which comes first, keeps it.
func (d *facetDoc) add(paths obj, path, verb string, op obj) {
	item, _ := paths[path].(obj)
	if item == nil {
		item = obj{}
		paths[path] = item
	}
	if _, taken := item[verb]; !taken {
		item[verb] = op
	}
}

// operation describes one route of a method.
func (d *facetDoc) operation(m *bridge.Method, r *bridge.Route, id string) obj {
	op := obj{"operationId": id, "tags": []any{d.f.Name}, "summary": bridge.Title(m.Def.Annotations, m.Def.Name)}
	if s := bridge.Text(m.Def.Annotations, "sparrow.doc"); s != "" {
		op["description"] = s
	}
	examples := d.examples(m, r)
	var params []any
	var inProps, outProps obj
	if r.Struct != nil {
		inProps, _ = d.jn.Definition(r.Struct, d.ref)["properties"].(obj)
	}
	for _, p := range r.Params {
		in := [...]string{"path", "query", "header"}[p.Place]
		params = append(params, obj{"name": p.Name, "in": in, "required": p.Place == bridge.InPath, "schema": inProps[p.Key]})
	}
	content := obj{}
	if m.Upload != nil { // sparrow.bridges.http.openapi.openapi_bytes
		content["application/octet-stream"] = obj{}
		op["x-sparrow-upload"] = ""
		if st := d.bf.Struct(m.Def.Input); st != nil && len(m.Upload) == 1 {
			op["x-sparrow-upload"] = d.jn.FieldName(st, st.Field(m.Upload[0]))
			op["x-sparrow-input"] = d.jn.Schema(m.Def.Input, d.ref)
		}
		if rest := d.uploadRest(m); rest != nil {
			params = append(params, obj{"name": "input", "in": "query", "required": false, "content": obj{jsonType: obj{"schema": rest}}})
		}
	} else {
		for _, media := range r.Accepts {
			if body := d.requestBody(m, r, media, inProps); body != nil {
				content[media] = body
			}
		}
	}
	if params != nil {
		op["parameters"] = params
	}
	if m.Default == r && m.Shape == bridge.ClientStream {
		content["application/x-ndjson"] = obj{"schema": d.jn.Schema(m.Input, d.ref)}
	}
	if len(content) > 0 && r.Body != bridge.NoBody {
		if c, ok := content[jsonType].(obj); ok && len(examples["input"]) > 0 {
			c["examples"] = examples["input"]
		}
		op["requestBody"] = obj{"required": true, "content": content}
	}

	responses := obj{}
	success := obj{"description": "Success"}
	switch {
	case m.Shape == bridge.Notification:
		success["description"] = "Accepted"
	case m.Shape == bridge.ServerStream:
		item := d.jn.Schema(m.Output, d.ref)
		success["description"] = "A stream of items: newline-delimited JSON, or server-sent events where Accept names them"
		success["content"] = obj{"application/x-ndjson": obj{"schema": item}, "text/event-stream": obj{"schema": obj{"type": "string"}}}
	case m.Download != nil: // sparrow.bridges.http.openapi.openapi_bytes
		success["content"] = obj{downloadType(m): obj{}}
		op["x-sparrow-download"] = ""
		if st := d.bf.Struct(m.Def.Output); st != nil && len(m.Download) == 1 {
			op["x-sparrow-download"] = d.jn.FieldName(st, st.Field(m.Download[0]))
			op["x-sparrow-output"] = d.jn.Schema(m.Def.Output, d.ref)
			success["headers"] = obj{"Sparrow-Output": obj{"content": obj{jsonType: obj{"schema": d.without(m.Def.Output, m.Download)}}}}
		}
	case r.Out == bridge.WholeBody && m.Output.Kind == schema.RefNamed && m.Output.ID == schema.TypeUnit:
	default:
		if st := d.bf.Struct(m.Output); st != nil && r.Out != bridge.WholeBody {
			outProps, _ = d.jn.Definition(st, d.ref)["properties"].(obj)
		}
		if s := d.responseBody(m, r, outProps); s != nil {
			c := obj{"schema": s}
			if len(examples["output"]) > 0 && m.Default == r {
				c["examples"] = examples["output"]
			}
			success["content"] = obj{r.Produces: c}
		}
		if len(r.Headers) > 0 {
			headers := obj{}
			for _, h := range r.Headers {
				headers[h.Name] = obj{"schema": outProps[h.Key]}
			}
			success["headers"] = headers
		}
	}
	responses[strconv.Itoa(r.Success(m))] = success

	problem := obj{"application/problem+json": obj{"schema": obj{"$ref": "#/components/schemas/Problem"}}}
	byStatus := map[int][]string{}
	for _, code := range m.Def.Errors {
		st := d.bf.Status(status.Code(code), 0)
		byStatus[st.HTTP] = append(byStatus[st.HTTP], st.Name)
	}
	for st, names := range byStatus {
		if _, taken := responses[strconv.Itoa(st)]; !taken {
			responses[strconv.Itoa(st)] = obj{"description": strings.Join(names, ", "), "content": problem}
		}
	}
	responses["default"] = obj{"description": "An error", "content": problem}
	op["responses"] = responses
	return op
}

// uploadRest is the schema of an upload's input without its byte stream,
// which the query parameter input carries, or nil where there is none.
func (d *facetDoc) uploadRest(m *bridge.Method) obj {
	rest := d.without(m.Def.Input, m.Upload)
	if p, _ := rest["properties"].(obj); len(p) == 0 {
		return nil
	}
	return rest
}

// without is the schema of a struct without the field of a byte method's
// path, nil for the empty path.
func (d *facetDoc) without(t schema.TypeRef, path []uint64) obj {
	st := d.bf.Struct(t)
	if st == nil || len(path) == 0 {
		return nil
	}
	def := d.jn.Definition(st, d.ref)
	props, _ := def["properties"].(obj)
	name := d.jn.FieldName(st, st.Field(path[0]))
	rest := obj{}
	for k, v := range def {
		rest[k] = v
	}
	p := obj{}
	for k, v := range props {
		if k != name {
			p[k] = v
		}
	}
	rest["properties"] = p
	if req, ok := def["required"].([]any); ok {
		rest["required"] = slices.DeleteFunc(slices.Clone(req), func(x any) bool { return x == name })
	}
	return rest
}

// downloadType is the media type of a download's bytes: its method's
// sparrow.media_type, or else application/octet-stream
// (sparrow.bridges.http.host.byte_routes).
func downloadType(m *bridge.Method) string {
	if s := viewsiface.MediaType(m.Def.Annotations); s != "" {
		return s
	}
	return "application/octet-stream"
}

// requestBody is the schema of a request body of one media type, nil where
// the route takes nothing there.
func (d *facetDoc) requestBody(m *bridge.Method, r *bridge.Route, media string, props obj) obj {
	if media != jsonType && !r.BytesIn {
		return nil
	}
	if media != jsonType {
		return obj{"schema": obj{"type": "string", "format": "binary"}}
	}
	switch r.Body {
	case bridge.WholeBody:
		if m.Shape == bridge.ClientStream {
			return obj{"schema": obj{"type": "array", "items": d.jn.Schema(m.Input, d.ref)}}
		}
		return obj{"schema": d.jn.Schema(m.Input, d.ref)}
	case bridge.FieldBody:
		return obj{"schema": props[r.BodyKey]}
	case bridge.ObjectBody:
		keys := map[string]bool{}
		for _, p := range r.Params {
			keys[p.Key] = true
		}
		return obj{"schema": without(d.jn.Definition(r.Struct, d.ref), keys)}
	}
	return nil
}

// responseBody is the schema of a success's body, nil where it has none.
func (d *facetDoc) responseBody(m *bridge.Method, r *bridge.Route, props obj) obj {
	if r.RawOut() {
		return obj{"type": "string", "format": "binary"}
	}
	switch r.Out {
	case bridge.FieldBody:
		s, _ := props[r.OutKey].(obj)
		return s
	case bridge.ObjectBody:
		keys := map[string]bool{}
		for _, h := range r.Headers {
			keys[h.Key] = true
		}
		return without(d.jn.Definition(d.bf.Struct(m.Output), d.ref), keys)
	}
	return d.jn.Schema(m.Output, d.ref)
}

// without returns an object's schema without some properties.
func without(def obj, keys map[string]bool) obj {
	props, required := obj{}, []any{}
	for k, v := range def["properties"].(obj) {
		if !keys[k] {
			props[k] = v
		}
	}
	for _, k := range def["required"].([]any) {
		if !keys[k.(string)] {
			required = append(required, k)
		}
	}
	out := obj{}
	for k, v := range def {
		out[k] = v
	}
	out["properties"], out["required"] = props, required
	return out
}

// examples writes the `sparrow.examples` of a method as the OpenAPI examples
// of its default route, whose body is the whole input and output: their
// values, in Sparrow's names, are read and written again in the HTTP names.
// An example that doesn't read is left out.
func (d *facetDoc) examples(m *bridge.Method, r *bridge.Route) map[string]obj {
	out := map[string]obj{"input": {}, "output": {}}
	if m.Default != r {
		return out
	}
	convert := func(t schema.TypeRef, stream bool, text string) (any, bool) {
		return bridge.ExampleValue(d.f, d.jn, t, stream, text)
	}
	for i, ex := range bridge.Examples(m.Def.Annotations) {
		name := ex.Name
		if name == "" {
			name = fmt.Sprintf("example%d", i+1)
		}
		if v, ok := convert(m.Input, m.Shape == bridge.ClientStream, ex.Input); ok {
			out["input"][name] = obj{"value": v}
		}
		if v, ok := convert(m.Output, m.Shape == bridge.ServerStream, ex.Output); ok {
			out["output"][name] = obj{"value": v}
		}
	}
	return out
}

// interfaceNames reads a schema's sparrow.interfaces, a map from an interface
// hash to its [name, version], as the name of each by its hash; none where it
// is malformed.
func interfaceNames(raw cbor.Raw) map[string]string {
	out := map[string]string{}
	if raw == nil {
		return out
	}
	d := cbor.NewDecoder(raw)
	n, err := d.MapHead()
	for i := 0; err == nil && i < n; i++ {
		var h []byte
		var name string
		if h, err = d.Bytes(); err != nil {
			break
		}
		if _, err = d.ArrayHead(); err != nil {
			break
		}
		if name, err = d.Text(); err == nil {
			err = d.Skip()
		}
		out[string(h)] = name
	}
	if err != nil {
		return map[string]string{}
	}
	return out
}
