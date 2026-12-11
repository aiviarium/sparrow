package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/lang/registry"
	"github.com/aiviarium/sparrow/heron/internal/tools/lsp/lsptest"
)

// TestServes proves that the binary answers as `heron lsp` does: it reports a
// tree's errors and renders the preview of a node.
func TestServes(t *testing.T) {
	dir := t.TempDir()
	text := "/// An order someone places.\nOrder: type {\n  placed: Strng\n}\n"
	if err := os.WriteFile(filepath.Join(dir, "index.spar"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	cr, sw := io.Pipe()
	sr, cw := io.Pipe()
	done := make(chan int)
	go func() {
		done <- run([]string{"lsp", "--stdio"}, &registry.Env{Dir: dir, Stdin: sr, Stdout: sw, Stderr: io.Discard})
	}()
	c := lsptest.New(cr, cw)
	if err := c.Initialize(dir); err != nil {
		t.Fatal(err)
	}
	uri := lsptest.FileURI(filepath.Join(dir, "index.spar"))
	if err := c.Open(uri, text); err != nil {
		t.Fatal(err)
	}
	if err := c.Sync(); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, d := range c.Diagnostics(uri) {
		found = found || strings.Contains(d.Message, "unknown kind or type Strng")
	}
	if !found {
		t.Errorf("diagnostics: %v", c.Diagnostics(uri))
	}
	var page struct{ HTML string }
	if err := c.Call("heron/preview", map[string]any{"uri": uri, "position": lsptest.At(text, "Order", 0, 1)}, &page); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(page.HTML, "An order someone places.") {
		t.Errorf("preview: %s", page.HTML)
	}
	if err := c.Shutdown(); err != nil {
		t.Fatal(err)
	}
	if code := <-done; code != 0 {
		t.Errorf("exit code %d", code)
	}
}
