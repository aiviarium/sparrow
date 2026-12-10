package bridgeclient

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"mime"
	"net/http"
	"strings"

	"github.com/aiviarium/sparrow/go/bridge"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// maxAnswer bounds what a bridge reads of one answer or one stream item.
const maxAnswer = 16 << 20

// httpCaller calls an HTTP server (sparrow.bridges.http.client).
type httpCaller struct {
	*target
	jn   *value.JSON
	base string
}

func newHTTP(t *target) *httpCaller {
	t.hc = t.httpClient(true)
	return &httpCaller{target: t, jn: value.NewJSON(t.f, value.HTTPAnnotation), base: strings.TrimRight(*t.br.At.URL, "/")}
}

func (h *httpCaller) ended() <-chan struct{} { return nil }
func (h *httpCaller) close()                 { h.hc.CloseIdleConnections() }

// call makes one request: to the method's route, or else to
// `/sparrow/call/<facet>/<method>` (sparrow.bridges.http.client.client_requests).
func (h *httpCaller) call(ctx context.Context, m *bridge.Method, c *session.ServerCall) (any, error) {
	rt, verb := m.Route, ""
	if rt == nil {
		rt = m.Default
	}
	if rt == nil {
		return nil, unimplemented("HTTP does not carry " + m.Def.Name)
	}
	var in any
	var err error
	if m.Shape != bridge.ClientStream {
		if in, err = c.Input(); err != nil {
			return nil, err
		}
	}
	var b *bridge.Built
	if m.Shape == bridge.ClientStream {
		b = rt.Build(nil)
	} else {
		b = rt.Build(h.jn.Write(m.Input, in))
	}
	if m.Route == nil {
		b.Path = "/sparrow/call/" + h.f.Name + "/" + h.bf.CallName(m)
		verb = http.MethodPost
	} else {
		verb = rt.Verb
	}
	var body io.Reader
	contentType := "application/json"
	switch {
	case m.Shape == bridge.ClientStream:
		pr, pw := io.Pipe()
		go h.items(ctx, c, m, pw)
		body, contentType = pr, "application/x-ndjson"
	case b.HasBody:
		raw, _ := json.Marshal(b.Body)
		body = bytes.NewReader(raw)
	case b.Raw != nil:
		body, contentType = bytes.NewReader(b.Raw), b.ContentType
	}
	url := h.base + b.Path
	if q := b.Query.Encode(); q != "" {
		url += "?" + q
	}
	req, err := http.NewRequestWithContext(ctx, verb, url, body)
	if err != nil {
		return nil, err
	}
	for k, v := range b.Header {
		req.Header[k] = v
	}
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	accept := rt.Produces
	if m.Shape == bridge.ServerStream {
		accept = "text/event-stream, application/x-ndjson"
	}
	req.Header.Set("Accept", accept)
	h.present(req.Header)
	resp, err := h.hc.Do(req)
	if err != nil {
		return nil, unreachable(ctx, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, h.failure(c, m, resp)
	}
	switch m.Shape {
	case bridge.Notification:
		return nil, nil
	case bridge.ServerStream:
		return nil, h.stream(ctx, c, m, resp)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	if err != nil {
		return nil, unreachable(ctx, err)
	}
	var out any
	has := len(data) > 0 && resp.StatusCode != http.StatusNoContent
	switch {
	case has && rt.RawOut():
		out = base64.StdEncoding.EncodeToString(data)
	case has:
		if out, err = bridge.DecodeJSON(data); err != nil {
			return nil, &session.Error{Code: status.Unavailable, Message: "the server's answer is not JSON: " + err.Error()}
		}
	}
	v, err := h.jn.Read(m.Output, rt.Result(out, has, resp.Header))
	if err != nil {
		return nil, &session.Error{Code: status.Unavailable, Message: "the server's answer is not the method's output: " + err.Error()}
	}
	return v, nil
}

// items writes a client stream's items as newline-delimited JSON, to a body.
func (h *httpCaller) items(ctx context.Context, c *session.ServerCall, m *bridge.Method, w *io.PipeWriter) {
	for {
		v, err := c.Recv(ctx)
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			w.CloseWithError(err)
			return
		}
		line, _ := json.Marshal(h.jn.Write(m.Input, v))
		if _, err := w.Write(append(line, '\n')); err != nil {
			return
		}
	}
}

// stream sends the items of an answer of newline-delimited JSON or
// server-sent events (sparrow.bridges.http.client.client_responses); an error
// after the first item is the last line, or an `error` event.
func (h *httpCaller) stream(ctx context.Context, c *session.ServerCall, m *bridge.Method, resp *http.Response) error {
	sse := strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream")
	sc := bufio.NewScanner(resp.Body)
	sc.Buffer(make([]byte, 64<<10), maxAnswer)
	event := ""
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if sse {
			if e, ok := strings.CutPrefix(line, "event:"); ok {
				event = strings.TrimSpace(e)
				continue
			}
			d, ok := strings.CutPrefix(line, "data:")
			if !ok {
				continue
			}
			line = strings.TrimSpace(d)
		}
		if line == "" {
			continue
		}
		j, err := bridge.DecodeJSON([]byte(line))
		if err != nil {
			return &session.Error{Code: status.Unavailable, Message: "the server's stream is not JSON: " + err.Error()}
		}
		if p, ok := j.(map[string]any); ok && (sse && event == "error" || !sse && len(p) == 1 && p["error"] != nil) {
			if e, ok := p["error"].(map[string]any); ok {
				p = e
			}
			return h.problem(c, m, 0, p, "")
		}
		v, err := h.jn.Read(m.Output, j)
		if err != nil {
			return &session.Error{Code: status.Unavailable, Message: "the server's stream item is not the method's output: " + err.Error()}
		}
		if err := c.Send(ctx, v); err != nil {
			return err
		}
		event = ""
	}
	if err := sc.Err(); err != nil {
		return unreachable(ctx, err)
	}
	return nil
}

// failure reads the failure an answer is (sparrow.bridges.http.client.client_problems):
// its status from the `code` of a problem, its message from the `detail`,
// and else the first KiB of the body.
func (h *httpCaller) failure(c *session.ServerCall, m *bridge.Method, resp *http.Response) error {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, maxAnswer))
	var p map[string]any
	if t, _, _ := mime.ParseMediaType(resp.Header.Get("Content-Type")); strings.HasSuffix(t, "json") {
		if j, err := bridge.DecodeJSON(data); err == nil {
			p, _ = j.(map[string]any)
		}
	}
	text := strings.TrimSpace(string(data[:min(len(data), 1024)]))
	if text == "" {
		text = http.StatusText(resp.StatusCode)
	}
	return h.problem(c, m, resp.StatusCode, p, text)
}

// problem makes an Error of a problem object, or of a status and a text
// where there is no object.
func (h *httpCaller) problem(c *session.ServerCall, m *bridge.Method, st int, p map[string]any, text string) error {
	name, _ := p["code"].(string)
	if d, ok := p["detail"].(string); ok {
		text = d
	}
	code, _ := h.bf.FromFailure(m, bridge.ViaHTTP, name, st)
	// The details are a dynamic value in its JSON form, with its type's ID.
	var details *value.Dynamic
	if j, ok := p["details"]; ok {
		if v, err := h.jn.Read(schema.Named(schema.TypeDynamic), j); err == nil {
			d, _ := v.(value.Dynamic)
			details = &d
		}
	}
	return raise(c, code, text, details)
}
