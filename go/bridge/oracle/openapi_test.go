package oracle

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers/legacy"
)

// The hosted HTTP bridge against kin-openapi, a widely used OpenAPI library:
// the document it serves loads and is valid, and each request and response of
// the bridge conforms to it (sparrow.bridges.http.openapi.openapi_document).
func TestHostedHTTPConformsToItsDocument(t *testing.T) {
	env := shapes(t, admin.HTTP)
	do := func(method, path, contentType, body string) (*http.Request, *http.Response, []byte) {
		t.Helper()
		req, err := http.NewRequest(method, env.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer alice")
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		resp, err := env.Client.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return req, resp, b
	}

	_, resp, raw := do("GET", "/sparrow/openapi.json", "", "")
	if resp.StatusCode != 200 {
		t.Fatalf("the document: %d %s", resp.StatusCode, raw)
	}
	doc, err := openapi3.NewLoader().LoadFromData(raw)
	if err != nil {
		t.Fatalf("the document doesn't load: %v", err)
	}
	if err := doc.Validate(context.Background()); err != nil {
		t.Fatalf("the document isn't valid: %v", err)
	}
	router, err := legacy.NewRouter(doc)
	if err != nil {
		t.Fatal(err)
	}

	const items = "/sparrow/http/acme.shapes/items"
	for _, c := range []struct {
		name, method, path, contentType, body string
		status                                int // 400 where the document refuses the request
	}{
		{"a query", "GET", items + "?owner=ada&tags=a&tags=b&limit=5&since=2025-12-01T08:00:00Z", "", "", 200},
		{"a body and a path", "PUT", items + "/i1", "application/json", `{"name": "n", "count": 4}`, 200},
		{"raw bytes", "POST", items + "/raw", "application/octet-stream", "hello", 201},
		{"a header out", "GET", items + "/i1/description", "", "", 200},
		{"no content", "DELETE", items + "/i1?force=true", "", "", 204},
		{"an error", "GET", items + "/missing/description", "", "", 404},
		{"the default route", "POST", "/sparrow/call/acme.shapes/search", "application/json", `{"filter": {"owner": "ada"}, "page": 2}`, 200},
		{"an absent list is empty", "POST", "/sparrow/call/acme.shapes/matrix", "application/json", `{}`, 204},
		{"a uint below zero", "PUT", items + "/i1", "application/json", `{"name": "n", "count": -1}`, 400},
		{"a field that is absent", "PUT", items + "/i1", "application/json", `{"name": "n"}`, 400},
		{"a member the struct doesn't have", "PUT", items + "/i1", "application/json", `{"name": "n", "count": 1, "colour": "red"}`, 400},
		{"a query value of another type", "GET", items + "?limit=-1", "", "", 400},
	} {
		t.Run(c.name, func(t *testing.T) {
			req, resp, body := do(c.method, c.path, c.contentType, c.body)
			if resp.StatusCode != c.status {
				t.Fatalf("status %d, want %d: %s", resp.StatusCode, c.status, body)
			}
			// What was sent, as the document describes the route, and what came back.
			vreq, _ := http.NewRequest(c.method, req.URL.String(), strings.NewReader(c.body))
			vreq.Header = req.Header
			route, params, err := router.FindRoute(vreq)
			if err != nil {
				t.Fatalf("the document has no route: %v", err)
			}
			in := &openapi3filter.RequestValidationInput{Request: vreq, PathParams: params, Route: route,
				Options: &openapi3filter.Options{AuthenticationFunc: openapi3filter.NoopAuthenticationFunc}}
			err = openapi3filter.ValidateRequest(context.Background(), in)
			if (err == nil) != (c.status != 400) {
				t.Errorf("the request is valid by the document: %v; the bridge answered %d", err, c.status)
			}
			out := &openapi3filter.ResponseValidationInput{RequestValidationInput: in, Status: resp.StatusCode, Header: resp.Header,
				Body: io.NopCloser(bytes.NewReader(body)), Options: &openapi3filter.Options{IncludeResponseStatus: true}}
			if err := openapi3filter.ValidateResponse(context.Background(), out); err != nil {
				t.Errorf("the response doesn't conform: %v\n%s", err, body)
			}
		})
	}
}
