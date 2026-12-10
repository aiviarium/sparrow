package bridge

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
)

// The client side of a route (sparrow.bridges.http.client): what Route.Request
// and Route.Input read from a request, and Route.Output writes, written back.

// Built is the parts of the request that makes a call of a route.
type Built struct {
	// Path is the escaped path after the facet's root.
	Path   string
	Query  url.Values
	Header http.Header
	// Body is the JSON of the body where HasBody is set, or, for a raw body,
	// the bytes under ContentType.
	Body        any
	HasBody     bool
	Raw         []byte
	ContentType string
}

// texts is a parameter's value as the text it travels in
// (sparrow.bridges.http.host.text_values).
func (p *Param) texts(v any) []string {
	one := func(x any) string {
		if s, ok := x.(string); ok && p.String {
			return s
		}
		b, _ := json.Marshal(x)
		return string(b)
	}
	if l, ok := v.([]any); ok && p.List {
		out := make([]string, len(l))
		for i, x := range l {
			out[i] = one(x)
		}
		return out
	}
	return []string{one(v)}
}

// Build places the JSON form of a call's input, which Input would assemble
// from the request it returns.
func (r *Route) Build(in any) *Built {
	obj, _ := in.(map[string]any)
	b := &Built{Query: url.Values{}, Header: http.Header{}}
	rest := map[string]any{}
	for k, v := range obj {
		rest[k] = v
	}
	path := map[string]string{}
	for _, p := range r.Params {
		v, ok := obj[p.Key]
		if !ok || v == nil {
			continue
		}
		delete(rest, p.Key)
		t := p.texts(v)
		switch p.Place {
		case InPath:
			path[p.Name] = t[0]
		case InQuery:
			b.Query[p.Name] = t
		case InHeader:
			b.Header[http.CanonicalHeaderKey(p.Name)] = t
		}
	}
	for _, s := range r.Segments {
		if s.Param != "" {
			b.Path += "/" + url.PathEscape(path[s.Param])
		} else {
			b.Path += "/" + s.Lit
		}
	}
	switch r.Body {
	case WholeBody:
		b.Body, b.HasBody = in, true
	case FieldBody:
		b.Body, b.HasBody = rest[r.BodyKey], rest[r.BodyKey] != nil
	case ObjectBody:
		b.Body, b.HasBody = rest, len(rest) > 0
	}
	if r.BytesIn && b.HasBody {
		for _, a := range r.Accepts {
			if s, ok := b.Body.(string); ok && a != jsonType {
				b.Raw, _ = base64.StdEncoding.DecodeString(s)
				b.ContentType, b.HasBody = a, false
				break
			}
		}
	}
	return b
}

// Result assembles the JSON form of a call's output from an answer's body,
// where it had one, and headers, as Output split it.
func (r *Route) Result(body any, has bool, h http.Header) any {
	if r.Out == WholeBody {
		if !has {
			return nil
		}
		return body
	}
	obj := map[string]any{}
	if o, ok := body.(map[string]any); ok && r.Out == ObjectBody {
		for k, v := range o {
			obj[k] = v
		}
	} else if has && r.Out == FieldBody {
		obj[r.OutKey] = body
	}
	for _, hd := range r.Headers {
		t := strings.TrimSpace(h.Get(hd.Name))
		if t == "" {
			continue
		}
		if v, err := DecodeJSON([]byte(t)); err == nil && !hd.String {
			obj[hd.Key] = v
		} else {
			obj[hd.Key] = t
		}
	}
	return obj
}
