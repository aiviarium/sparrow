package webclient

import (
	"io/fs"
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
