package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/aiviarium/sparrow/go/webclient"
)

// webMain is "sparrow web export DIR|FILE.zip": the web client's files, to
// serve from any static web server next to a hub's /sparrow/ endpoints.
func webMain(args []string) {
	if len(args) != 2 || args[0] != "export" {
		fmt.Fprintln(os.Stderr, "usage: sparrow web export DIR|FILE.zip")
		os.Exit(2)
	}
	if err := exportWeb(args[1]); err != nil {
		fmt.Fprintln(os.Stderr, "sparrow web export:", err)
		os.Exit(1)
	}
}

func exportWeb(dst string) error {
	if strings.HasSuffix(dst, ".zip") {
		f, err := os.Create(dst)
		if err != nil {
			return err
		}
		if err := webclient.WriteZip(f); err != nil {
			f.Close()
			return err
		}
		return f.Close()
	}
	src := webclient.FS()
	return fs.WalkDir(src, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		out := filepath.Join(dst, filepath.FromSlash(p))
		if d.IsDir() {
			return os.MkdirAll(out, 0o755)
		}
		b, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		return os.WriteFile(out, b, 0o644)
	})
}
