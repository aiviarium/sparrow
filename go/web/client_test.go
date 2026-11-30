package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// A front that sends the hub's origin to another port with a 302 must not turn the connect POST into a GET.
func TestConnectFollowsRedirectWithPost(t *testing.T) {
	hub := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.Header.Get("Authorization") != "Bearer t" {
			http.Error(w, "POST only", http.StatusMethodNotAllowed)
			return
		}
		var req ConnectRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Client == nil || req.Client.Name != "test" {
			http.Error(w, "bad body", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(ConnectResponse{Ticket: "ticket"})
	}))
	defer hub.Close()
	front := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, hub.URL+r.URL.Path, http.StatusFound)
	}))
	defer front.Close()

	c := &Client{Base: front.URL, Authorize: func(r *http.Request) { r.Header.Set("Authorization", "Bearer t") }}
	resp, err := c.Connect(context.Background(), ClientInfo{Name: "test", Version: "1"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Ticket != "ticket" {
		t.Fatalf("ticket %q", resp.Ticket)
	}
}

func TestRedirectTargetStaysOnHost(t *testing.T) {
	for _, tc := range []struct{ from, to, want string }{
		{"https://hub.example.com/sparrow/connect", "https://hub.example.com:7443/sparrow/connect", "https://hub.example.com:7443/sparrow/connect"},
		{"https://hub.example.com/sparrow/connect", "/x", "https://hub.example.com/x"},
		{"https://hub.example.com/sparrow/connect", "https://evil.example.net/sparrow/connect", ""},
		{"https://hub.example.com/sparrow/connect", "http://hub.example.com/sparrow/connect", ""},
	} {
		u, _ := url.Parse(tc.from)
		resp := &http.Response{StatusCode: http.StatusFound, Header: http.Header{"Location": {tc.to}}}
		if got := redirectTarget(&http.Request{URL: u}, resp); got != tc.want {
			t.Errorf("%s -> %s: got %q, want %q", tc.from, tc.to, got, tc.want)
		}
	}
}
