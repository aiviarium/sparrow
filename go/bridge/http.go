package bridge

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"mime"
	"net/http"
	"net/url"
	"strings"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
)

// The HTTP mapping of a method (sparrow.bridges.http): a route, and where
// each part of the input and the output travels. Both come from the
// method's `sparrow.http` annotation, or the defaults; an annotation that
// is malformed, or places a value where HTTP can't carry it, leaves the
// method with its default route alone.

const jsonType = "application/json"

// Segment is one part of a route's path: literal text, or a parameter
// written `:name` for the input field `name`.
type Segment struct{ Lit, Param string }

// Place is where a part of the input travels.
type Place uint8

// The places of a Param.
const (
	InPath Place = iota
	InQuery
	InHeader
)

// Param is a field of a struct input that travels outside the body
// (sparrow.bridges.http.host.input_placement).
type Param struct {
	// Key is the field's JSON name, its key in the input's JSON object.
	Key   string
	Place Place
	// Name is the path parameter, the query parameter or the header.
	Name string
	// String is set where the text is a JSON string; the text of any other
	// value is its JSON itself (sparrow.bridges.http.host.text_values).
	String bool
	// List is set for a list, which a query parameter repeats.
	List bool
}

// BodyKind is how a body holds the input or the output.
type BodyKind uint8

const (
	// NoBody is for an input that has nothing to put there.
	NoBody BodyKind = iota
	// WholeBody holds the whole value.
	WholeBody
	// FieldBody holds the value of one field, BodyKey or OutKey.
	FieldBody
	// ObjectBody holds the fields that remain, as an object.
	ObjectBody
)

// Header is an output field that travels in a header.
type Header struct {
	Key, Name string
	// String is set where the text is a JSON string.
	String bool
}

// Route is a method's route over HTTP.
type Route struct {
	Verb string
	// Segments are the facet's base path and the route's path; the default
	// route has none.
	Segments []Segment
	// Status is the success status the route sets, 0 where the shape gives it.
	Status   int
	Produces string
	Accepts  []string
	Params   []Param
	// Struct is the input's struct where it is one, which Input always gives
	// as an object.
	Struct  *schema.TypeDef
	Body    BodyKind
	BodyKey string
	// BytesIn and BytesOut are set where the body is a `bytes` value
	// (sparrow.bridges.http.host.raw_bodies).
	BytesIn, BytesOut bool
	Out               BodyKind
	OutKey            string
	Headers           []Header
}

// defaultRoute is `POST /sparrow/call/<facet>/<method>`: the input is the
// body and the output the answer.
func defaultRoute(m *Method) *Route {
	if !m.Carried() {
		return nil
	}
	r := &Route{Verb: "POST", Produces: jsonType, Body: WholeBody, Out: WholeBody,
		Accepts: []string{jsonType, "application/x-ndjson", "text/plain"}}
	if m.Input.Kind == schema.RefNamed && m.Input.ID == schema.TypeUnit {
		r.Body = NoBody
	}
	return r
}

// Success returns the status of a success: the route's own, or 202 for a
// notification, 204 for a unit output and 200 otherwise
// (sparrow.bridges.http.host.route_status).
func (r *Route) Success(m *Method) int {
	switch {
	case r.Status != 0:
		return r.Status
	case m.Shape == Notification:
		return http.StatusAccepted
	case m.Shape != ServerStream && m.Output.Kind == schema.RefNamed && m.Output.ID == schema.TypeUnit:
		return http.StatusNoContent
	}
	return http.StatusOK
}

// RawIn reports whether a request body of this content type is the raw
// bytes of the input, not JSON (sparrow.bridges.http.host.raw_bodies).
func (r *Route) RawIn(contentType string) bool {
	t, _, _ := mime.ParseMediaType(contentType)
	return r.BytesIn && t != jsonType && contains(r.Accepts, t)
}

// RawOut reports whether the answer's body is raw bytes, of media type
// Produces.
func (r *Route) RawOut() bool { return r.BytesOut && r.Produces != jsonType }

func contains(l []string, s string) bool {
	for _, e := range l {
		if e == s {
			return true
		}
	}
	return false
}

var verbs = [...]string{"GET", "POST", "PUT", "PATCH", "DELETE"}

// parseRoute reads a method's `sparrow.http`; nil where it gives no usable
// route.
func parseRoute(f *Facet, idx map[uint64]*schema.TypeDef, m *Method) *Route {
	rec, ok := Annotation(m.Def.Annotations, "sparrow.http")
	if !ok || m.Shape == ClientStream {
		return nil // a client stream stays on the default route
	}
	rec.Need("method")
	rec.Need("path")
	verb, _ := rec.Uint("method")
	path, _ := rec.Text("path")
	status, _ := rec.Uint("status")
	produces, hasProduces := rec.Text("produces")
	accepts, hasAccepts := rec.Texts("accepts")
	in, _ := rec.TextMap("in")
	out, _ := rec.TextMap("out")
	if !rec.Valid() || verb >= uint64(len(verbs)) || !strings.HasPrefix(path, "/") ||
		status != 0 && (status < 200 || status > 599) {
		return nil
	}
	r := &Route{Verb: verbs[verb], Status: int(status), Produces: jsonType, Accepts: []string{jsonType}}
	if hasProduces {
		if r.Produces, ok = mediaType(produces); !ok {
			return nil
		}
	}
	if hasAccepts {
		r.Accepts = r.Accepts[:0]
		for _, a := range accepts {
			t, ok := mediaType(a)
			if !ok {
				return nil
			}
			r.Accepts = append(r.Accepts, t)
		}
		if len(r.Accepts) == 0 {
			return nil
		}
	}
	for _, s := range strings.Split(f.BasePath+path, "/")[1:] {
		if s != "" {
			r.Segments = append(r.Segments, segment(s))
		}
	}
	jn := value.NewJSON(f.Def, value.HTTPAnnotation)
	if !r.placeInput(idx, m, jn, in) || !r.placeOutput(idx, m, jn, out) {
		return nil
	}
	return r
}

func segment(s string) Segment {
	if len(s) > 1 && s[0] == ':' {
		return Segment{Param: s[1:]}
	}
	return Segment{Lit: s}
}

// placeInput decides where each field of the input travels
// (sparrow.bridges.http.host.input_placement, whole_input, text_values).
func (r *Route) placeInput(idx map[uint64]*schema.TypeDef, m *Method, jn *value.JSON, in [][2]string) bool {
	st := structOf(idx, m.Input)
	unit := isNamed(idx, m.Input, schema.TypeUnit)
	bodyless := r.Verb == "GET" || r.Verb == "DELETE"
	switch {
	case st == nil && (len(in) > 0 || bodyless && !unit):
		return false
	case st == nil && unit:
		r.Body = NoBody
		return true
	case st == nil:
		r.Body, r.BytesIn = WholeBody, isNamed(idx, m.Input, schema.TypeBytes)
		return true
	}
	r.Struct = st
	places := map[string]string{}
	for _, e := range in {
		if liveField(st, e[0]) == nil {
			return false
		}
		places[e[0]] = e[1]
	}
	inPath := map[string]bool{}
	for _, s := range r.Segments {
		if s.Param != "" {
			inPath[s.Param] = true
			fd := liveField(st, s.Param)
			if fd == nil || fd.Optional() || fd.Type.Kind == schema.RefOptional || places[s.Param] != "" && places[s.Param] != "path" {
				return false
			}
			str, list, ok := textual(idx, fd.Type)
			if !ok || list {
				return false
			}
			r.Params = append(r.Params, Param{Key: jn.FieldName(st, fd), Place: InPath, Name: s.Param, String: str})
		}
	}
	var body []*schema.Field
	for i := range st.Fields {
		fd := &st.Fields[i]
		if fd.Removed() || inPath[fd.Name] {
			continue
		}
		place := places[fd.Name]
		if place == "" {
			place = "body"
			if bodyless {
				place = "query"
			}
		}
		p := Param{Key: jn.FieldName(st, fd)}
		switch {
		case place == "body" && !bodyless:
			body = append(body, fd)
			continue
		case place == "query":
			p.Place, p.Name = InQuery, p.Key
		case place == "header":
			p.Place, p.Name = InHeader, p.Key
		case strings.HasPrefix(place, "header:") && validToken(place[7:]):
			p.Place, p.Name = InHeader, place[7:]
		default:
			return false // another place, or "path" for a field the path doesn't name, or a body of GET
		}
		str, list, ok := textual(idx, fd.Type)
		if !ok || list && p.Place != InQuery {
			return false
		}
		p.String, p.List = str, list
		r.Params = append(r.Params, p)
	}
	raw := false
	for _, a := range r.Accepts {
		raw = raw || a != jsonType
	}
	switch {
	case len(body) == 0:
		r.Body = NoBody
	case len(body) == 1 && (structOf(idx, body[0].Type) != nil || raw && isNamed(idx, body[0].Type, schema.TypeBytes)):
		r.Body, r.BodyKey = FieldBody, jn.FieldName(st, body[0])
		r.BytesIn = isNamed(idx, body[0].Type, schema.TypeBytes)
	default:
		r.Body = ObjectBody
	}
	return true
}

// placeOutput decides where each field of the output travels
// (sparrow.bridges.http.host.output_placement).
func (r *Route) placeOutput(idx map[uint64]*schema.TypeDef, m *Method, jn *value.JSON, out [][2]string) bool {
	r.Out, r.BytesOut = WholeBody, isNamed(idx, m.Output, schema.TypeBytes)
	if len(out) == 0 {
		return true
	}
	st := structOf(idx, m.Output)
	if st == nil || m.Shape == Notification || m.Shape == ServerStream {
		return false
	}
	r.Out, r.BytesOut = ObjectBody, false
	for _, e := range out {
		fd := liveField(st, e[0])
		if fd == nil {
			return false
		}
		key := jn.FieldName(st, fd)
		switch {
		case e[1] == "body" && r.Out != FieldBody:
			r.Out, r.OutKey, r.BytesOut = FieldBody, key, isNamed(idx, fd.Type, schema.TypeBytes)
		case strings.HasPrefix(e[1], "header:") && validToken(e[1][7:]):
			str, list, ok := textual(idx, fd.Type)
			if !ok || list {
				return false
			}
			r.Headers = append(r.Headers, Header{Key: key, Name: e[1][7:], String: str})
		default:
			return false
		}
	}
	return true
}

// resolve follows aliases to the type they stand for.
func resolve(idx map[uint64]*schema.TypeDef, t schema.TypeRef) schema.TypeRef {
	for i := 0; i < value.MaxDepth && t.Kind == schema.RefNamed; i++ {
		td := idx[t.ID]
		if td == nil || td.Kind != schema.KindAlias {
			break
		}
		t = td.Target
	}
	return t
}

func structOf(idx map[uint64]*schema.TypeDef, t schema.TypeRef) *schema.TypeDef {
	if t = resolve(idx, t); t.Kind == schema.RefNamed {
		if td := idx[t.ID]; td != nil && td.Kind == schema.KindStruct {
			return td
		}
	}
	return nil
}

func isNamed(idx map[uint64]*schema.TypeDef, t schema.TypeRef, id uint64) bool {
	t = resolve(idx, t)
	return t.Kind == schema.RefNamed && t.ID == id
}

func liveField(td *schema.TypeDef, name string) *schema.Field {
	for i := range td.Fields {
		if fd := &td.Fields[i]; fd.Name == name && !fd.Removed() {
			return fd
		}
	}
	return nil
}

// textual says whether a value can travel as text in a path, a query
// parameter or a header, whether that text is a JSON string, and whether
// the value is a list (sparrow.bridges.http.host.text_values).
func textual(idx map[uint64]*schema.TypeDef, t schema.TypeRef) (str, list, ok bool) {
	for t.Kind == schema.RefOptional {
		t = *t.Elem
	}
	if t.Kind == schema.RefList {
		str, _, ok = textual(idx, *t.Elem)
		return str, true, ok && t.Elem.Kind != schema.RefOptional
	}
	t = resolve(idx, t)
	if t.Kind != schema.RefNamed {
		return false, false, false
	}
	switch t.ID {
	case schema.TypeBool, schema.TypeInt, schema.TypeUint, schema.TypeFloat32, schema.TypeFloat64:
		return false, false, true
	case schema.TypeString, schema.TypeBytes, schema.TypeTimestamp, schema.TypeUUID, schema.TypeSymbol:
		return true, false, true
	}
	td := idx[t.ID]
	return true, false, td != nil && td.Kind == schema.KindEnum
}

func mediaType(s string) (string, bool) {
	t, _, err := mime.ParseMediaType(s)
	return t, err == nil && strings.Contains(t, "/")
}

func validToken(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("!#$%&'*+-.^_`|~", c)) {
			return false
		}
	}
	return true
}

// Match is a method whose route a request's verb and path fit.
type Match struct {
	Method *Method
	// Path holds the path parameters.
	Path map[string]string
}

// Match lists the methods whose route has the verb and fits the segments
// of the path after the facet's root, the lower MethodId first.
func (f *Facet) Match(verb string, segments []string) []Match {
	var out []Match
next:
	for _, m := range f.Routed {
		r := m.Route
		if r.Verb != verb || len(r.Segments) != len(segments) {
			continue
		}
		params := map[string]string{}
		for i, s := range r.Segments {
			switch {
			case s.Param != "" && segments[i] != "":
				params[s.Param] = segments[i]
			case s.Param == "" && s.Lit == segments[i]:
			default:
				continue next
			}
		}
		out = append(out, Match{m, params})
	}
	return out
}

// Negotiate chooses among methods that share a route the one whose
// `accepts` holds the request's content type and whose `produces` the
// request's Accept takes, the first listed winning. It answers 415 when none
// takes the content type and 406 when none produces what is accepted
// (sparrow.bridges.http.host.negotiated_routes). A missing content type is
// JSON, and a server stream, answered by its own events, is not asked what
// it produces.
func Negotiate(ms []Match, contentType, accept string) (Match, int) {
	ct := jsonType
	if t, _, err := mime.ParseMediaType(contentType); err == nil {
		ct = t
	}
	status := http.StatusUnsupportedMediaType
	for _, m := range ms {
		if !contains(m.Method.Route.Accepts, ct) {
			continue
		}
		status = http.StatusNotAcceptable
		if m.Method.Shape == ServerStream || Takes(accept, m.Method.Route.Produces) {
			return m, 0
		}
	}
	return Match{}, status
}

// Takes reports whether an Accept header takes a media type: it is absent,
// or lists the type, its `type/*` or `*/*`.
func Takes(accept, media string) bool {
	if strings.TrimSpace(accept) == "" {
		return true
	}
	for _, r := range strings.Split(accept, ",") {
		t, params, err := mime.ParseMediaType(strings.TrimSpace(r))
		if err != nil || params["q"] == "0" {
			continue
		}
		if t == "*/*" || t == media || strings.HasSuffix(t, "/*") && strings.HasPrefix(media, t[:len(t)-1]) {
			return true
		}
	}
	return false
}

// Request holds the parts of an HTTP request that carry a call's input.
type Request struct {
	// Path holds the path parameters of the matched route.
	Path   map[string]string
	Query  url.Values
	Header http.Header
	// Body is the JSON of the body decoded with UseNumber; for a raw body
	// of bytes, their base64. HasBody tells a body that is `null` from none.
	Body    any
	HasBody bool
}

// Request reads the parts of an HTTP request that carry a call's input:
// the body as JSON, or as the raw bytes of a body that is one
// (sparrow.bridges.http.host.raw_bodies). path holds the path parameters of
// the matched route.
func (r *Route) Request(h *http.Request, path map[string]string, body []byte) (*Request, error) {
	q := &Request{Path: path, Query: h.URL.Query(), Header: h.Header}
	switch {
	case r.RawIn(h.Header.Get("Content-Type")):
		q.Body, q.HasBody = base64.StdEncoding.EncodeToString(body), true
	case len(bytes.TrimSpace(body)) > 0:
		var err error
		if q.Body, err = DecodeJSON(body); err != nil {
			return nil, &value.JSONError{Path: "$", Msg: "the body is not JSON: " + err.Error()}
		}
		q.HasBody = true
	}
	return q, nil
}

// DecodeJSON decodes one JSON value, with numbers kept as written.
func DecodeJSON(b []byte) (any, error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var v any
	if err := d.Decode(&v); err != nil {
		return nil, err
	}
	if d.More() {
		return nil, errors.New("more than one JSON value")
	}
	return v, nil
}

// Input assembles the JSON form of a call's input from a request, to be
// read with the method's types (sparrow.bridges.http.host.input_placement).
// A value that is no object where one is due is refused.
func (r *Route) Input(q *Request) (any, error) {
	if r.Body == WholeBody {
		if !q.HasBody && r.Struct != nil {
			return map[string]any{}, nil // a struct with nothing to put in it
		}
		return q.Body, nil
	}
	if r.Struct == nil {
		return nil, nil
	}
	obj := map[string]any{}
	switch {
	case r.Body == FieldBody && q.HasBody:
		obj[r.BodyKey] = q.Body
	case r.Body == ObjectBody && q.HasBody:
		o, ok := q.Body.(map[string]any)
		if !ok {
			return nil, &value.JSONError{Path: "$", Msg: "want an object"}
		}
		obj = o
	}
	for _, p := range r.Params {
		var texts []string
		switch p.Place {
		case InPath:
			if s, ok := q.Path[p.Name]; ok {
				texts = []string{s}
			}
		case InQuery:
			texts = q.Query[p.Name]
		case InHeader:
			texts = q.Header.Values(p.Name)
		}
		switch {
		case len(texts) == 0:
		case p.List:
			l := make([]any, len(texts))
			for i, s := range texts {
				l[i] = p.json(s)
			}
			obj[p.Key] = l
		default:
			obj[p.Key] = p.json(texts[0])
		}
	}
	return obj, nil
}

// json reads a text as the JSON a Param's value has. Text that isn't JSON
// where a literal is due stays text, for the reader of the value to refuse.
func (p *Param) json(s string) any {
	if p.String {
		return s
	}
	d := json.NewDecoder(strings.NewReader(s))
	d.UseNumber()
	var v any
	if d.Decode(&v) != nil || d.More() {
		return s
	}
	return v
}

// Output splits the JSON form of a call's output into the body and the
// headers (sparrow.bridges.http.host.output_placement); has is false where
// there is no body.
func (r *Route) Output(out any) (body any, has bool, headers map[string]string) {
	obj, _ := out.(map[string]any)
	if r.Out == WholeBody {
		return out, true, nil
	}
	headers = map[string]string{}
	for _, h := range r.Headers {
		switch v := obj[h.Key].(type) {
		case nil:
		case string:
			headers[h.Name] = v
		default:
			b, _ := json.Marshal(v)
			headers[h.Name] = string(b)
		}
	}
	if r.Out == FieldBody {
		body, has = obj[r.OutKey]
		return body, has, headers
	}
	rest := map[string]any{}
	for k, v := range obj {
		if !r.inHeader(k) {
			rest[k] = v
		}
	}
	return rest, len(rest) > 0, headers
}

func (r *Route) inHeader(key string) bool {
	for _, h := range r.Headers {
		if h.Key == key {
			return true
		}
	}
	return false
}
