package webclient

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Go leaves vendor directories out of module zips, so a program that gets
// this package as a module would embed a page without its scripts.
func TestNoVendorDirectory(t *testing.T) {
	err := fs.WalkDir(FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() == "vendor" {
			t.Errorf("%s: module zips drop vendor directories", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fs.Stat(FS(), "lib/sparrow-client/index.js"); err != nil {
		t.Fatal(err)
	}
	b, _ := fs.ReadFile(FS(), "index.html")
	if strings.Contains(string(b), "/vendor/") {
		t.Fatal("index.html still points at /vendor/")
	}
}

// The playground is a page of its own with the same import map as the client.
func TestPlayground(t *testing.T) {
	rec := httptest.NewRecorder()
	Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/playground/", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /playground/: %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{"mountPlayground", "/lib/sparrow-client/runtime/solid-js.js"} {
		if !strings.Contains(body, want) {
			t.Errorf("/playground/ lacks %q", want)
		}
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-cache" {
		t.Errorf("Cache-Control %q, want no-cache", got)
	}
}
