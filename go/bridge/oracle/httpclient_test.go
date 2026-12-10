package oracle

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/admin"
	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// seen is what a server saw of a request.
type seen struct{ Method, Path, Query, Auth, Type, Body string }

// itemsServer is an HTTP API of items written with net/http alone, the routes
// of the `sparrow.http` bindings of `acme.shapes`. It answers as the servers
// we don't write do: its records leave out an empty list and map, an item that
// isn't there is a 404 with a line of text, and it knows nothing of Sparrow.
type itemsServer struct {
	*httptest.Server
	mu  sync.Mutex
	req seen
}

func (s *itemsServer) last() seen {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.req
}

func newItemsServer(t *testing.T, f *schema.Facet) *itemsServer {
	t.Helper()
	s := &itemsServer{}
	rec := func(id string, count any, whole bool) map[string]any {
		r := recordJSON(f, id, count, false)
		if !whole {
			delete(r, "tags")
			delete(r, "scores")
			delete(r, "grid")
		}
		return r
	}
	reply := func(w http.ResponseWriter, code int, v any) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		_ = json.NewEncoder(w).Encode(v)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", func(w http.ResponseWriter, r *http.Request) {
		reply(w, 200, []any{rec(r.URL.Query().Get("owner"), 3, true), rec("sparse", 0, false)})
	})
	mux.HandleFunc("PUT /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name  string `json:"name"`
			Count uint64 `json:"count"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		reply(w, 200, rec(r.PathValue("id")+"/"+in.Name, in.Count, true))
	})
	mux.HandleFunc("POST /items/raw", func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		reply(w, 201, "stored "+strconv.Itoa(len(b))+" bytes")
	})
	mux.HandleFunc("DELETE /items/{id}", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) })
	mux.HandleFunc("GET /items/{id}/description", func(w http.ResponseWriter, r *http.Request) {
		switch r.PathValue("id") {
		case "gone":
			http.Error(w, "no such item", 404)
		case "taken":
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(409)
			_, _ = io.WriteString(w, `{"type": "about:blank", "title": "Conflict", "status": 409, "detail": "the item is taken"}`)
		case "slow":
			http.Error(w, "slow down", 429)
		case "boom":
			reply(w, 500, map[string]bool{"oops": true})
		case "down":
			http.Error(w, "closed for the night", 503)
		default:
			w.Header().Set("ETag", `"v1"`)
			reply(w, 200, map[string]any{"summary": "item " + r.PathValue("id"), "count": 3})
		}
	})
	s.Server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytesReader(b))
		s.mu.Lock()
		s.req = seen{r.Method, r.URL.EscapedPath(), r.URL.RawQuery, r.Header.Get("Authorization"), r.Header.Get("Content-Type"), string(b)}
		s.mu.Unlock()
		mux.ServeHTTP(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

// The HTTP client bridge calling a server it has no source for, by the
// binding the facet carries (sparrow.bridges.http.client).
func TestHTTPClientBridgeCallsAServer(t *testing.T) {
	f := vectorFacet(t, "shapes")
	srv := newItemsServer(t, f)
	b := bridge(t, f, admin.Bridge{Protocol: admin.HTTP, At: admin.Endpoint{URL: &srv.URL}, Pin: pin(srv.Server)}, "s3cret", nil)
	const auth = "Bearer s3cret"

	t.Run("a query, and records the server writes short", func(t *testing.T) {
		since := time.Date(2025, 12, 1, 8, 0, 0, 0, time.UTC)
		got, err := b.call("find", value.Struct{0: "ada & é=1", 1: []any{"a", "b"}, 2: uint64(5), 3: since})
		if err != nil {
			t.Fatal(err)
		}
		sparse := record(f, "sparse")
		sparse[3], sparse[5], sparse[6], sparse[7] = uint64(0), []any{}, cbor.Map{}, cbor.Map{}
		if want := []any{record(f, "ada & é=1"), sparse}; !reflect.DeepEqual(got, want) {
			t.Errorf("got %v\nwant %v", got, want)
		}
		if want := (seen{"GET", "/items", "limit=5&owner=ada+%26+%C3%A9%3D1&since=2025-12-01T08%3A00%3A00Z&tags=a&tags=b", auth, "", ""}); srv.last() != want {
			t.Errorf("the server saw %+v, want %+v", srv.last(), want)
		}
	})
	t.Run("a path and a JSON body", func(t *testing.T) {
		got, err := b.call("replace", value.Struct{0: "a/b c", 1: "n", 2: uint64(4)})
		if err != nil {
			t.Fatal(err)
		}
		want := record(f, "a/b c/n")
		want[3] = uint64(4)
		if !reflect.DeepEqual(got, want) {
			t.Errorf("got %v\nwant %v", got, want)
		}
		saw := srv.last()
		saw.Body = canonicalJSON(t, saw.Body)
		if want := (seen{"PUT", "/items/a%2Fb%20c", "", auth, "application/json", `{"count":4,"name":"n"}`}); saw != want {
			t.Errorf("the server saw %+v, want %+v", saw, want)
		}
	})
	t.Run("raw bytes, and a status other than 200", func(t *testing.T) {
		got, err := b.call("store", []byte{1, 2, 3, 0xff, 0})
		if err != nil || got != "stored 5 bytes" {
			t.Fatalf("got %v, %v", got, err)
		}
		if want := (seen{"POST", "/items/raw", "", auth, "application/octet-stream", "\x01\x02\x03\xff\x00"}); srv.last() != want {
			t.Errorf("the server saw %+v, want %+v", srv.last(), want)
		}
	})
	t.Run("a header in the answer", func(t *testing.T) {
		got, err := b.call("describe", value.Struct{0: "i1"})
		if want := (value.Struct{0: `"v1"`, 1: "item i1", 2: uint64(3)}); err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("got %v, %v; want %v", got, err, want)
		}
	})
	t.Run("no content", func(t *testing.T) {
		if got, err := b.call("remove", value.Struct{0: "i1", 1: true}); err != nil || got != nil {
			t.Fatalf("got %v, %v", got, err)
		}
		if want := (seen{"DELETE", "/items/i1", "force=true", auth, "", ""}); srv.last() != want {
			t.Errorf("the server saw %+v, want %+v", srv.last(), want)
		}
	})
	for _, c := range []struct {
		id      string
		code    status.Code
		message string
	}{
		// The message is the body as text, as the server wrote it, with the line ending its writers add.
		{"gone", status.NotFound, "no such item\n"},
		{"taken", status.AlreadyExists, "the item is taken"},
		{"slow", status.ResourceExhausted, "slow down\n"},
		{"boom", status.Internal, "{\"oops\":true}\n"},
		{"down", status.Unavailable, "closed for the night\n"},
	} {
		t.Run("a failure: "+c.id, func(t *testing.T) {
			_, err := b.call("describe", value.Struct{0: c.id})
			if code, msg := failed(t, err); code != c.code || msg != c.message {
				t.Errorf("got %d %q, want %d %q", code, msg, c.code, c.message)
			}
		})
	}
}
