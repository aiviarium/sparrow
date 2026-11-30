package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"runtime"
	"strings"
	"testing"
)

// sparrow app install checks the asset against SHA256SUMS.
func TestAppInstallChecksSum(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("the macOS asset is a zip")
	}
	bin := []byte("#!/bin/sh\necho sparrow-desktop\n")
	sum := sha256.Sum256(bin)
	good := hex.EncodeToString(sum[:]) + "  " + appAsset() + "\n"
	sums := good
	mux := http.NewServeMux()
	var base string
	mux.HandleFunc("/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"tag_name": "v9.9.9", "assets": []map[string]any{
			{"name": appAsset(), "browser_download_url": base + "/asset"},
			{"name": "SHA256SUMS", "browser_download_url": base + "/sums"},
		}})
	})
	mux.HandleFunc("/asset", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(bin) })
	mux.HandleFunc("/sums", func(w http.ResponseWriter, r *http.Request) { _, _ = io.WriteString(w, sums) })
	srv := httptest.NewServer(mux)
	defer srv.Close()
	base = srv.URL
	old := releasesAPIURL
	releasesAPIURL = srv.URL + "/releases"
	defer func() { releasesAPIURL = old }()
	dir := t.TempDir()
	t.Setenv("SPARROW_APP_DIR", dir)
	t.Setenv("XDG_DATA_HOME", t.TempDir())

	sums = strings.Repeat("0", 64) + "  " + appAsset() + "\n"
	if _, err := installApp(context.Background(), "latest", io.Discard); err == nil || !strings.Contains(err.Error(), "does not match") {
		t.Fatalf("a bad checksum was accepted: %v", err)
	}
	sums = good
	v, err := installApp(context.Background(), "latest", io.Discard)
	if err != nil || v != "v9.9.9" {
		t.Fatal(v, err)
	}
	got, err := os.ReadFile(appBinary(dir))
	if err != nil || string(got) != string(bin) {
		t.Fatalf("installed %q %v", got, err)
	}
	if installedVersion(dir) != "v9.9.9" {
		t.Fatal(fmt.Sprintf("version %q", installedVersion(dir)))
	}
}
