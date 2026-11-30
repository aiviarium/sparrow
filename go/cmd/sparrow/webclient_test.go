package main

import (
	"archive/zip"
	"bytes"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// The hub serves the web client at /, its files as a zip, and the gateway.
func TestHubServesWebClient(t *testing.T) {
	t.Parallel()
	cfg := &Config{WebSocket: "127.0.0.1:0", WebSocketPlain: true, DataDir: t.TempDir(), Anonymous: true, Enroll: true}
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
	if resp.StatusCode != 200 || !bytes.Contains(page, []byte("browser-host.js")) {
		t.Fatalf("/: %d %.200s", resp.StatusCode, page)
	}
	if resp, _ := get("/vendor/sparrow-client/index.js"); resp.StatusCode != 200 {
		t.Fatalf("vendor bundle: %d", resp.StatusCode)
	}
	resp, z := get("/sparrow/webapp.zip")
	zr, err := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if resp.StatusCode != 200 || err != nil {
		t.Fatalf("webapp.zip: %d %v", resp.StatusCode, err)
	}
	found := false
	for _, f := range zr.File {
		found = found || f.Name == "sparrow-web/index.html"
	}
	if !found {
		t.Fatal("webapp.zip has no index.html")
	}
	r, err := http.Post(a.Web+"/sparrow/call/sparrow.hub.admin/get", "application/json", strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if r.StatusCode != http.StatusNotFound {
		t.Fatalf("anonymous admin call through the gateway: %d", r.StatusCode)
	}
	req, _ := http.NewRequest(http.MethodPost, a.Web+"/sparrow/call/sparrow.hub.enroll/list", nil)
	req.Header.Set("Authorization", "Bearer adm")
	if r, err = http.DefaultClient.Do(req); err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if r.StatusCode != 200 || strings.TrimSpace(string(b)) != "[]" {
		t.Fatalf("enroll list through the gateway: %d %s", r.StatusCode, b)
	}
}
