// Package httphost serves a hub's facets over HTTP (sparrow.bridges.http):
//
//	POST /sparrow/call/<facet>/<method>           the default route of every method
//	GET  /sparrow/http/<facet>/v1/parcels/p_1042  the route of a `sparrow.http` annotation
//	GET  /sparrow/openapi.json                    OpenAPI 3.1 of what the caller may call
//
// Input and output are the JSON form of package value, placed as package
// bridge says, and an error is answered as application/problem+json. A call
// runs as its caller (package host), so the hub's grants decide.
package httphost

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/bridge/host"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// The paths the bridge serves.
const (
	CallPath    = "/sparrow/call/"
	FacetPath   = "/sparrow/http/"
	OpenAPIPath = "/sparrow/openapi.json"
)

// Handler is the HTTP bridge of a hub, which answers while the hub's document
// hosts `http` (sparrow.bridges.http.host.http_listeners).
type Handler struct{ host *host.Host }

// New returns the bridge over a Host.
func New(h *host.Host) *Handler { return &Handler{h} }

// Mount serves the bridge's paths on a mux.
func (b *Handler) Mount(mux *http.ServeMux) {
	for _, p := range []string{CallPath, FacetPath, OpenAPIPath} {
		mux.Handle(p, b)
	}
}

// ServeHTTP implements http.Handler.
func (b *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if !b.host.Hosts(admin.HTTP) {
		http.NotFound(w, r)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), host.Timeout)
	s, release, err := b.host.Session(ctx, w, r)
	cancel()
	if err != nil {
		fail(w, nil, err)
		return
	}
	defer release()
	st := s.PeerSchema()
	if st == nil {
		fail(w, nil, refuse(status.Unavailable, "the hub sent no schema"))
		return
	}
	if r.URL.Path == OpenAPIPath {
		b.openapi(w, r, st.Schema())
		return
	}
	t, err := find(st.Schema(), r)
	if err != nil {
		fail(w, nil, err)
		return
	}
	b.call(w, r, s, t)
}

// target is the method a request calls, and the route it calls it by.
type target struct {
	f    *schema.Facet
	bf   *bridge.Facet
	m    *bridge.Method
	r    *bridge.Route
	path map[string]string
}

// find resolves a request's path to a method
// (sparrow.bridges.http.host.default_route, annotated_routes, unknown_routes).
func find(sc *schema.Schema, r *http.Request) (*target, error) {
	segs := strings.Split(strings.Trim(r.URL.EscapedPath(), "/"), "/")[2:] // after /sparrow/call or /sparrow/http
	for i, s := range segs {
		if u, err := url.PathUnescape(s); err == nil {
			segs[i] = u
		}
	}
	var f *schema.Facet
	var method string
	var rest []string
	if strings.HasPrefix(r.URL.Path, CallPath) {
		if len(segs) < 2 {
			return nil, refuse(status.InvalidArgument, "the path is %s<facet>/<method>", CallPath)
		}
		f, method = facet(sc, strings.Join(segs[:len(segs)-1], "/")), segs[len(segs)-1]
	} else {
		// The facet's listed name is `<name>`, or `<link-id>/<name>` for an import.
		for n := 2; n >= 1 && f == nil; n-- {
			if n <= len(segs) {
				if f = facet(sc, strings.Join(segs[:n], "/")); f != nil {
					rest = segs[n:]
				}
			}
		}
		if f != nil && len(rest) >= 4 && rest[0] == "sparrow" && rest[1] == "call" && strings.Join(rest[2:len(rest)-1], "/") == f.Name {
			method = rest[len(rest)-1]
		}
	}
	if f == nil {
		return nil, refuse(status.NotFound, "no such facet (or you may not see it)")
	}
	bf := bridge.For(f)
	if method != "" {
		return findDefault(f, bf, method, r)
	}
	ms := bf.Match(r.Method, rest)
	if len(ms) == 0 {
		return nil, refuse(status.NotFound, "%s has no route %s %s", f.Name, r.Method, r.URL.Path)
	}
	m, st := bridge.Negotiate(ms, r.Header.Get("Content-Type"), r.Header.Get("Accept"))
	switch st {
	case http.StatusUnsupportedMediaType:
		return nil, &refusal{http: st, code: status.InvalidArgument, msg: "no route of it takes " + r.Header.Get("Content-Type")}
	case http.StatusNotAcceptable:
		return nil, &refusal{http: st, code: status.InvalidArgument, msg: "no route of it produces " + r.Header.Get("Accept")}
	}
	return &target{f, bf, m.Method, m.Method.Route, m.Path}, nil
}

func findDefault(f *schema.Facet, bf *bridge.Facet, method string, r *http.Request) (*target, error) {
	if r.Method != http.MethodPost {
		return nil, &refusal{http: http.StatusMethodNotAllowed, code: status.Unimplemented, msg: "call a method with POST", allow: "POST"}
	}
	m := bf.Lookup(method)
	if ct := r.Header.Get("Content-Type"); ct != "" && (m == nil || m.Upload == nil) {
		t, _, _ := mime.ParseMediaType(ct)
		if t != "application/json" && t != "application/x-ndjson" && t != "text/plain" {
			return nil, &refusal{http: http.StatusUnsupportedMediaType, code: status.InvalidArgument, msg: "send application/json, not " + ct}
		}
	}
	switch {
	case m == nil:
		return nil, refuse(status.NotFound, "%s has no method %q", f.Name, method)
	case m.Default == nil:
		return nil, refuse(status.Unimplemented, "HTTP does not carry %s.%s", f.Name, method)
	}
	return &target{f, bf, m, m.Default, nil}, nil
}

func facet(sc *schema.Schema, name string) *schema.Facet {
	for i := range sc.Facets {
		if sc.Facets[i].Name == name {
			return &sc.Facets[i]
		}
	}
	return nil
}

// call reads the input, makes the call and answers it.
func (b *Handler) call(w http.ResponseWriter, r *http.Request, s *session.Session, t *target) {
	jn := value.NewJSON(t.f, value.HTTPAnnotation)
	if t.m.Upload != nil {
		in, err := uploadInput(t, jn, r.URL.Query().Get("input"))
		if err != nil {
			fail(w, t, err)
			return
		}
		bytesCall(w, r, s, t, jn, in)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, host.MaxBody))
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			err = refuse(status.MessageTooLarge, "the request body is over %d bytes", host.MaxBody)
		}
		fail(w, t, err)
		return
	}
	in, items, err := input(t, jn, r, body)
	if err != nil {
		fail(w, t, err)
		return
	}
	if t.m.Download != nil {
		bytesCall(w, r, s, t, jn, in)
		return
	}
	ctx := r.Context()
	if t.m.Shape != bridge.ServerStream {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, host.Timeout)
		defer cancel()
	}
	m := t.m
	if m.Shape == bridge.Notification {
		if err := s.Notify(ctx, t.f.ID, m.Def.ID, in); err != nil {
			fail(w, t, err)
			return
		}
		w.WriteHeader(t.r.Success(m))
		return
	}
	cc, err := s.Call(ctx, t.f.ID, m.Def.ID, in, nil)
	if err != nil {
		fail(w, t, err)
		return
	}
	defer func() {
		if !cc.Done() {
			_ = cc.Cancel(status.Cancelled)
		}
	}()
	if m.Shape == bridge.ClientStream {
		for _, it := range items {
			if err = cc.Send(ctx, it); err != nil {
				fail(w, t, err)
				return
			}
		}
		if err = cc.CloseSend(nil); err != nil {
			fail(w, t, err)
			return
		}
	}
	if m.Shape == bridge.ServerStream {
		stream(ctx, w, r, cc, t, jn)
		return
	}
	out, err := cc.Response(ctx)
	if err != nil {
		fail(w, t, err)
		return
	}
	answer(w, t, jn.Write(m.Output, out))
}

// bytesCall makes the call of a byte method (sparrow.bridges.http.host.byte_routes):
// an upload's byte stream is the request body and the rest of its input the
// query parameter input, and a download's bytes are the response body, each
// as it arrives, with no limit of time but the request's own.
func bytesCall(w http.ResponseWriter, r *http.Request, s *session.Session, t *target, jn *value.JSON, in any) {
	m := t.m
	ctx := r.Context()
	cc, err := s.Call(ctx, t.f.ID, m.Def.ID, in, nil)
	if err != nil {
		fail(w, t, err)
		return
	}
	defer func() {
		if !cc.Done() {
			_ = cc.Cancel(status.Cancelled)
		}
	}()
	if m.Upload != nil {
		tok := uint64(0)
		if len(m.Upload) > 0 {
			tok = uploadToken
		}
		up := cc.Writer(ctx, tok)
		if _, err := io.Copy(up, r.Body); err != nil {
			fail(w, t, refuse(status.Cancelled, "the upload broke off: %v", err))
			return
		}
		if err := up.Close(); err != nil {
			fail(w, t, err)
			return
		}
	}
	if m.Download == nil {
		out, err := cc.Response(ctx)
		if err != nil {
			fail(w, t, err)
			return
		}
		answer(w, t, jn.Write(m.Output, out))
		return
	}
	tok := uint64(0)
	if len(m.Download) > 0 {
		out, err := cc.Response(ctx)
		if err != nil {
			fail(w, t, err)
			return
		}
		st := t.bf.Struct(m.Def.Output)
		rest, _ := jn.Write(m.Output, out).(map[string]any)
		delete(rest, jn.FieldName(st, st.Field(m.Download[0])))
		w.Header().Set("Sparrow-Output", asciiJSON(rest))
		o, _ := out.(value.Struct)
		b, ok := o[m.Download[0]].(value.Token)
		if !ok {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		tok = uint64(b)
	}
	// The response begins with the first bytes or the end, so an error before
	// them is an answer of its own; one after them cuts the body short.
	down := cc.Reader(tok)
	buf := make([]byte, 32<<10)
	n, err := down.ReadContext(ctx, buf)
	if err != nil && err != io.EOF {
		fail(w, t, err)
		return
	}
	w.Header().Set("Content-Type", downloadType(m))
	w.WriteHeader(http.StatusOK)
	for n > 0 {
		if _, werr := w.Write(buf[:n]); werr != nil || err != nil {
			return
		}
		if f, ok := w.(http.Flusher); ok {
			f.Flush()
		}
		n, err = down.ReadContext(ctx, buf)
		if err != nil && err != io.EOF {
			panic(http.ErrAbortHandler) // the stream failed: the client sees the body cut short
		}
	}
}

// asciiJSON is v in JSON with every character beyond ASCII escaped, as a
// header carries it (sparrow.bridges.http.host.byte_routes).
func asciiJSON(v any) string {
	raw, _ := json.Marshal(v)
	var b strings.Builder
	for _, c := range string(raw) {
		if c < utf8.RuneSelf {
			b.WriteRune(c)
			continue
		}
		for _, u := range utf16.Encode([]rune{c}) {
			fmt.Fprintf(&b, `\u%04x`, u)
		}
	}
	return b.String()
}

// uploadToken is the byte token of an upload's field, the one token its call
// opens (sparrow.rpc.byte_streams.referenced_bytes).
const uploadToken = 1

// uploadInput is the input of an upload: none for one that is the byte
// stream itself; else the query parameter input, the JSON form of the input
// without the byte stream's field, with that field the call's byte token.
func uploadInput(t *target, jn *value.JSON, q string) (any, error) {
	m := t.m
	if len(m.Upload) == 0 {
		return nil, nil
	}
	if q == "" {
		q = "{}"
	}
	var j any
	if err := json.Unmarshal([]byte(q), &j); err != nil {
		return nil, refuse(status.InvalidArgument, "the query parameter input is no JSON: %v", err)
	}
	st := t.bf.Struct(m.Def.Input)
	obj, ok := j.(map[string]any)
	if !ok {
		return nil, refuse(status.InvalidArgument, "the query parameter input is a JSON object of the input's fields but the byte stream")
	}
	in := value.Struct{}
	for i := range st.Fields {
		fd := &st.Fields[i]
		if fd.Removed() || fd.Tag == m.Upload[0] {
			continue
		}
		x, has := obj[jn.FieldName(st, fd)]
		if !has {
			continue // the call's own check refuses a required field left out
		}
		v, err := jn.Read(fd.Type, x)
		if err != nil {
			return nil, refuse(status.InvalidArgument, "%s: %v", fd.Name, err)
		}
		in[fd.Tag] = v
	}
	in[m.Upload[0]] = value.Token(uploadToken)
	return in, nil
}

// input assembles the call's input from the request
// (sparrow.bridges.http.host.input_placement, whole_input, stream_input).
func input(t *target, jn *value.JSON, r *http.Request, body []byte) (in any, items []any, err error) {
	m := t.m
	if m.Shape == bridge.ClientStream {
		j, err := streamItems(body)
		if err != nil {
			return nil, nil, refuse(status.InvalidArgument, "the input stream: %v", err)
		}
		for _, it := range j {
			v, err := jn.Read(m.Input, it)
			if err != nil {
				return nil, nil, refuse(status.InvalidArgument, "%v", err)
			}
			items = append(items, v)
		}
		return nil, items, nil
	}
	q, err := t.r.Request(r, t.path, body)
	if err == nil {
		var j any
		if j, err = t.r.Input(q); err == nil {
			in, err = jn.Read(m.Input, j)
		}
	}
	if err != nil {
		return nil, nil, refuse(status.InvalidArgument, "%v", err)
	}
	return in, nil, nil
}

// answer writes a success: the headers and the body the route's `out` places
// (sparrow.bridges.http.host.output_placement, raw_bodies, route_status).
func answer(w http.ResponseWriter, t *target, out any) {
	body, has, headers := t.r.Output(out)
	for k, v := range headers {
		w.Header().Set(k, v)
	}
	st := t.r.Success(t.m)
	if !has || st == http.StatusNoContent || st == http.StatusResetContent || st == http.StatusNotModified || st < 200 {
		w.WriteHeader(st)
		return
	}
	w.Header().Set("Content-Type", t.r.Produces)
	w.WriteHeader(st)
	if t.r.RawOut() {
		raw, _ := base64.StdEncoding.DecodeString(fmt.Sprint(body))
		_, _ = w.Write(raw)
		return
	}
	_ = json.NewEncoder(w).Encode(body)
}

// stream answers a server stream as server-sent events where the request's
// Accept names them, and as newline-delimited JSON otherwise
// (sparrow.bridges.http.host.stream_output, stream_error). The response
// begins with the first item or the end, so an error before it is an answer
// of its own.
func stream(ctx context.Context, w http.ResponseWriter, r *http.Request, cc *session.ClientCall, t *target, jn *value.JSON) {
	sse := names(r.Header.Get("Accept"), "text/event-stream")
	enc := json.NewEncoder(w)
	fl, _ := w.(http.Flusher)
	begun := false
	begin := func() {
		if !begun {
			begun = true
			w.Header().Set("Content-Type", map[bool]string{true: "text/event-stream", false: "application/x-ndjson"}[sse])
			w.WriteHeader(t.r.Success(t.m))
		}
	}
	for {
		v, err := cc.Recv(ctx)
		if errors.Is(err, io.EOF) {
			begin()
			return
		}
		if err != nil {
			if !begun {
				fail(w, t, err)
				return
			}
			_, p := problem(t, err)
			if sse {
				_, _ = io.WriteString(w, "event: error\ndata: ")
				_ = enc.Encode(p)
				_, _ = io.WriteString(w, "\n")
			} else {
				_ = enc.Encode(map[string]any{"error": p})
			}
			if fl != nil {
				fl.Flush()
			}
			return
		}
		begin()
		item := jn.Write(t.m.Output, v)
		if sse {
			_, _ = io.WriteString(w, "data: ")
			_ = enc.Encode(item)
			_, _ = io.WriteString(w, "\n")
		} else {
			_ = enc.Encode(item)
		}
		if fl != nil {
			fl.Flush()
		}
	}
}

// names reports whether an Accept header lists a media type by name, not by
// a wildcard.
func names(accept, media string) bool {
	for _, r := range strings.Split(accept, ",") {
		if t, params, err := mime.ParseMediaType(strings.TrimSpace(r)); err == nil && t == media && params["q"] != "0" {
			return true
		}
	}
	return false
}

// streamItems reads a JSON array or newline-delimited JSON.
func streamItems(b []byte) ([]any, error) {
	t := bytes.TrimSpace(b)
	if len(t) == 0 {
		return nil, nil
	}
	if t[0] == '[' {
		v, err := bridge.DecodeJSON(t)
		if err != nil {
			return nil, err
		}
		return v.([]any), nil
	}
	var out []any
	sc := bufio.NewScanner(bytes.NewReader(t))
	sc.Buffer(make([]byte, 64<<10), len(t)+1)
	for sc.Scan() {
		line := bytes.TrimSpace(sc.Bytes())
		if len(line) == 0 {
			continue
		}
		v, err := bridge.DecodeJSON(line)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, sc.Err()
}
