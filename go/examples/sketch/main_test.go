package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/aiviarium/sparrow/go/assets"
	"github.com/aiviarium/sparrow/go/viewsiface"
)

// TestFacet: acme.sketch serves every method of its definition, its board
// view embeds the editor its manifest lists, and the manifest names the
// module for VS Code.
func TestFacet(t *testing.T) {
	dir := t.TempDir()
	mh, err := writeAssets(dir)
	if err != nil {
		t.Fatal(err)
	}
	f, err := facet(newBoards(), mh)
	if err != nil {
		t.Fatal(err)
	}
	v, err := viewsiface.Decode(viewsiface.Authored(f.Def.Annotations)["board"])
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Body) != 1 || v.Body[0].Tag != viewsiface.ElementEmbed || v.Body[0].Embed.Web != "board" || len(v.Body[0].Embed.Fallback) != 2 {
		t.Fatalf("the board view is %+v", v.Body)
	}
	b, err := os.ReadFile(filepath.Join(dir, "sketch-manifest.cbor"))
	if err != nil {
		t.Fatal(err)
	}
	m, err := assets.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	code := viewsiface.CodeAssets(m)
	if len(code) != 2 || code[0].Name != "board" || code[1].Kind != viewsiface.ModuleKind || len(code[1].Hosts) != 1 || code[1].Hosts[0] != "vscode" {
		t.Fatalf("the code assets are %+v", code)
	}
}
