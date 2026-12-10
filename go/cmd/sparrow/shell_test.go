package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// The shell's own tests (shell/test, run with `scripts/check shell`) read what
// the language writes for the parcels example: the OpenAPI document, which
// carries the ids a view names, and the view `track` the example authors, in
// its JSON form. Regenerate them with UPDATE_SHELL_FIXTURES=1.
func TestShellFixtures(t *testing.T) {
	t.Parallel()
	dir := parcelsDir(t)
	if out, errOut, code := langRun(t, dir, "generate", "openapi", "sparrow"); code != 0 {
		t.Fatalf("generate: exit %d\n%s\n%s", code, out, errOut)
	}
	openapi, err := os.ReadFile(filepath.Join(dir, ".heron", "openapi", "acme.parcels.json"))
	if err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile(filepath.Join(dir, ".heron", "sparrow", "acme.parcels.sparrow"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := schema.DecodeFacet(doc)
	if err != nil {
		t.Fatal(err)
	}
	views := viewsiface.Facet(schema.FirstFreeFacetID)
	codec, err := value.New(views)
	if err != nil {
		t.Fatal(err)
	}
	view, err := codec.Decode(schema.Named(viewsiface.TypeView), viewsiface.Authored(f.Annotations)["track"])
	if err != nil {
		t.Fatal(err)
	}
	track, err := json.MarshalIndent(value.ToJSON(views, schema.Named(viewsiface.TypeView), view), "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string][]byte{"parcels.openapi.json": openapi, "parcels.track.json": append(track, '\n')} {
		path := filepath.Join("shell", "test", name)
		if os.Getenv("UPDATE_SHELL_FIXTURES") != "" {
			if err := os.WriteFile(path, got, 0o644); err != nil {
				t.Fatal(err)
			}
		} else if want, err := os.ReadFile(path); err != nil || !bytes.Equal(want, got) {
			t.Errorf("%s is out of date: UPDATE_SHELL_FIXTURES=1 go test -run TestShellFixtures ./cmd/sparrow", path)
		}
	}
}

// The hub serves the shell at / where no webDir is set.
func TestHubServesTheShell(t *testing.T) {
	t.Parallel()
	cfg := &Config{Listen: []ListenConfig{{Addr: "127.0.0.1:0"}}, Web: WebConfig{Enabled: true}, SelfSigned: true, DataDir: t.TempDir(),
		Bootstrap: []BootstrapAdmin{{Principal: "user:admin", Credential: "adm"}}}
	a := runHub(t, cfg)
	hash, _ := hex.DecodeString(a.CertHash)
	c := &http.Client{Transport: &http.Transport{TLSClientConfig: clientTLS(hash)}}
	for path, want := range map[string]string{"/": "text/html", "/style.css": "text/css", "/view.js": "text/javascript", "/signin.js": "text/javascript", "/app.js": "text/javascript"} {
		r, err := c.Get(a.Web + path)
		if err != nil {
			t.Fatal(err)
		}
		r.Body.Close()
		if r.StatusCode != 200 || !strings.HasPrefix(r.Header.Get("Content-Type"), want) {
			t.Errorf("%s: %d %s", path, r.StatusCode, r.Header.Get("Content-Type"))
		}
	}
}
