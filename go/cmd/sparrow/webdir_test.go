package main

import (
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The hub serves webDir at / and the hosted protocols beside it.
func TestHubServesWebDir(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>client</p>"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "app.js"), []byte("1"), 0o644); err != nil {
		t.Fatal(err)
	}
	data := t.TempDir()
	seedHosting(t, data, 60, false)
	cfg := &Config{WebSocket: "127.0.0.1:0", WebSocketPlain: true, DataDir: data, Anonymous: true, Enroll: true, WebDir: dir, WebIsolated: true}
	cfg.Web.Enabled = true
	cfg.Bootstrap = []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	ready := make(chan Addrs, 1)
	done := make(chan error, 1)
	go func() { done <- Run(ctx, cfg, newLogger("error"), func(a Addrs) { ready <- a }) }()
	var a Addrs
	select {
	case a = <-ready:
	case err := <-done:
		t.Fatal(err)
	}
	get := func(path string) (*http.Response, []byte) {
		resp, err := http.Get(a.Web + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp, b
	}
	resp, page := get("/")
	if resp.StatusCode != 200 || string(page) != "<p>client</p>" || resp.Header.Get("Cache-Control") != "no-cache" {
		t.Fatalf("/: %d %q %q", resp.StatusCode, page, resp.Header.Get("Cache-Control"))
	}
	for _, path := range []string{"/", "/app.js"} {
		resp, _ = get(path)
		if resp.Header.Get("Cross-Origin-Opener-Policy") != "same-origin" || resp.Header.Get("Cross-Origin-Embedder-Policy") != "require-corp" {
			t.Fatalf("%s: missing isolation headers", path)
		}
	}
	if resp, _ := get("/app.js"); resp.StatusCode != 200 || resp.Header.Get("Cache-Control") != "public, max-age=300" {
		t.Fatalf("app.js: %d %q", resp.StatusCode, resp.Header.Get("Cache-Control"))
	}
	if resp, _ := get("/missing.js"); resp.StatusCode != 404 {
		t.Fatalf("missing.js: %d", resp.StatusCode)
	}
	r, err := http.Post(a.Web+"/sparrow/call/sparrow.hub.admin/get", "application/json", strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusNotFound {
		t.Fatalf("anonymous admin call over HTTP: %d", r.StatusCode)
	}
	req, _ := http.NewRequest(http.MethodPost, a.Web+"/sparrow/call/sparrow.hub.enroll/list", nil)
	req.Header.Set("Authorization", "Bearer adm")
	if r, err = http.DefaultClient.Do(req); err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if r.StatusCode != 200 || strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("enroll list over HTTP: %d %s", r.StatusCode, b)
	}
}
