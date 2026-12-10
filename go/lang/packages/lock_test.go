package packages_test

import (
	"os"
	"path/filepath"
	"testing"

	_ "github.com/aiviarium/sparrow/go/lang/internal/stdtest"
	"github.com/aiviarium/sparrow/go/lang/packages"
	"github.com/aiviarium/sparrow/go/lang/registry"
)

func TestLockRoundTrip(t *testing.T) {
	l := &packages.Lock{
		Packages: map[string]packages.Pin{"std/spec": {Version: "1.0", Checksum: "sha256:ab"}, "acme_x": {Version: "2.1", Checksum: "sha256:cd"},
			"github.com/acme/specs/heron": {Version: "1.2.0", Checksum: "sha256:12", URL: "https://github.com/acme/specs", Path: "heron", Ref: "v1.2.0", Commit: "9a1b"}},
		Sources: map[string]packages.SourcePin{"mailer": {URL: "https://example.com/m", Ref: "v1", Commit: "3c8e"}},
		Tools:   map[string]registry.ToolPin{"vale": {Version: "v3.28.1", Checksum: "sha256:ef"}},
	}
	file := filepath.Join(t.TempDir(), packages.LockFile)
	os.WriteFile(file, []byte(l.Format()), 0o644)
	got, err := packages.ReadLock(file)
	if err != nil {
		t.Fatal(err)
	}
	if got.Format() != l.Format() {
		t.Errorf("round trip:\n%s\nvs\n%s", got.Format(), l.Format())
	}
	if g := got.Packages["github.com/acme/specs/heron"]; !g.Git() || g.Path != "heron" || g.Ref != "v1.2.0" || g.Commit != "9a1b" {
		t.Errorf("git pin: %+v", g)
	}
	if got.Packages["std/spec"].Checksum != "sha256:ab" || got.Sources["mailer"].Commit != "3c8e" || got.Tools["vale"].Version != "v3.28.1" {
		t.Errorf("read: %+v", got)
	}
	// The Example tab's lock reads too.
	ex := "packages.{\n  \"std/ci\" = { version = \"1.4.2\", checksum = \"sha256:9f2c41\" }\n}\n"
	os.WriteFile(file, []byte(ex), 0o644)
	if got, err := packages.ReadLock(file); err != nil || got.Packages["std/ci"].Version != "1.4.2" {
		t.Errorf("example lock: %+v %v", got, err)
	}
}
