package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/value"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// The shell's own tests (shell/test, run with `scripts/check shell`) read what
// the language writes for the examples: the OpenAPI document of each, which
// carries the ids a view names, the view `track` the parcels example authors,
// and the views the hub derives for the notes example, its main view and the
// view of a note, all in their JSON form. Regenerate them with
// UPDATE_SHELL_FIXTURES=1.
func TestShellFixtures(t *testing.T) {
	t.Parallel()
	views := viewsiface.Facet(schema.FirstFreeFacetID)
	codec, err := value.New(views)
	if err != nil {
		t.Fatal(err)
	}
	// generate writes the OpenAPI document and the facet of the example in dir.
	generate := func(dir, name string) (openapi []byte, f *schema.Facet) {
		t.Helper()
		if out, errOut, code := langRun(t, dir, "generate", "openapi", "sparrow"); code != 0 {
			t.Fatalf("generate: exit %d\n%s\n%s", code, out, errOut)
		}
		openapi, err := os.ReadFile(filepath.Join(dir, ".spar", "openapi", name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := os.ReadFile(filepath.Join(dir, ".spar", "sparrow", name+".sparrow"))
		if err != nil {
			t.Fatal(err)
		}
		if f, err = schema.DecodeFacet(doc); err != nil {
			t.Fatal(err)
		}
		return openapi, f
	}
	// viewJSON is a view in its JSON form, from its encoding.
	viewJSON := func(raw []byte) []byte {
		t.Helper()
		view, err := codec.Decode(schema.Named(viewsiface.TypeView), raw)
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.MarshalIndent(value.ToJSON(views, schema.Named(viewsiface.TypeView), view), "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		return append(b, '\n')
	}
	derived := func(v *viewsiface.View) []byte {
		t.Helper()
		raw, err := viewsiface.Encode(v)
		if err != nil {
			t.Fatal(err)
		}
		return viewJSON(raw)
	}
	all := func(*schema.Method) bool { return true }

	parcels, parcelsFacet := generate(parcelsDir(t), "acme.parcels")
	notes, notesFacet := generate(notesDir(t), "acme.notes")
	if got := viewsiface.ThingViews(notesFacet, all); !slices.Equal(got, []string{"note"}) {
		t.Fatalf("the views of the things of acme.notes are %q", got)
	}
	main, note := viewsiface.Derive(notesFacet, nil, all), viewsiface.DeriveThing(notesFacet, "note", all)
	for name, got := range map[string][]byte{
		"parcels.openapi.json": parcels, "parcels.track.json": viewJSON(viewsiface.Authored(parcelsFacet.Annotations)["track"]),
		"notes.openapi.json": notes, "notes.main.json": derived(main), "notes.note.json": derived(note),
	} {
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
	for path, want := range map[string]string{"/": "text/html", "/style.css": "text/css", "/view.js": "text/javascript", "/signin.js": "text/javascript", "/code.js": "text/javascript", "/app.js": "text/javascript"} {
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
