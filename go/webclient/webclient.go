// Package webclient holds Sparrow's web client: the page the desktop app
// shows in its window and a hub serves at /, with the @aiviarium/sparrow and
// @aiviarium/sparrow-client bundles it loads. The files are built by
// build.mjs (make web) and committed, so Go builds need no Node.
package webclient

import (
	"archive/zip"
	"embed"
	"io"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var files embed.FS

// FS returns the client's files, index.html at the root.
func FS() fs.FS {
	sub, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}

// Handler serves the client: index.html at /, the UI playground at
// /playground/, and the files under them. The bundled clients are named by
// version in the import map only through the pages, so the pages themselves
// are never cached and the rest is revalidated.
func Handler() http.Handler {
	fsys := FS()
	srv := http.FileServerFS(fsys)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		p := path.Clean("/" + r.URL.Path)
		if p == "/" || p == "/index.html" || p == "/playground" || p == "/playground/index.html" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=300")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		srv.ServeHTTP(w, r)
	})
}

// WriteZip writes the client's files as a zip archive, for serving them from
// any static web server.
func WriteZip(w io.Writer) error {
	zw := zip.NewWriter(w)
	fsys := FS()
	err := fs.WalkDir(fsys, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		f, err := fsys.Open(p)
		if err != nil {
			return err
		}
		defer f.Close()
		out, err := zw.CreateHeader(&zip.FileHeader{Name: "sparrow-web/" + strings.TrimPrefix(p, "./"), Method: zip.Deflate})
		if err != nil {
			return err
		}
		_, err = io.Copy(out, f)
		return err
	})
	if err != nil {
		return err
	}
	return zw.Close()
}
