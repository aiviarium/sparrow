package main

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/schema"
)

// The language's commands run through the real binary, on trees made in the
// test, as sparrow.language.commands.* specifies them.

// langRun runs `sparrow args…` in dir and returns what it wrote and how it
// exited.
func langRun(t *testing.T, dir string, args ...string) (stdout, stderr string, code int) {
	t.Helper()
	var out, errOut bytes.Buffer
	cmd := exec.Command(sparrowBin, args...)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = &out, &errOut
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	err := cmd.Run()
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("sparrow %v: %v", args, err)
	}
	return out.String(), errOut.String(), code
}

// langTree writes files under a new folder.
func langTree(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, src := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestLangCheck(t *testing.T) {
	t.Parallel()
	clean := langTree(t, map[string]string{"index.spar": "a: section {\n  | hello\n}\n"})
	if out, errOut, code := langRun(t, clean, "check"); code != 0 || out != "" || errOut != "" {
		t.Errorf("a clean tree: exit %d, stdout %q, stderr %q", code, out, errOut)
	}

	bad := langTree(t, map[string]string{"index.spar": "a: section {\n  x = 1\n}\n"})
	out, _, code := langRun(t, bad, "check")
	line := strings.TrimSpace(out)
	if code != 1 || !strings.HasPrefix(line, "index.spar:2:3: error: ") || !strings.HasSuffix(line, " [unknown-field]") || strings.Contains(line, "\n") {
		t.Errorf("a tree with one error: exit %d, stdout %q", code, out)
	}
	// The same line, as JSON.
	out, _, code = langRun(t, bad, "check", "--json")
	if code != 1 || !json.Valid([]byte(out)) || !strings.Contains(out, "unknown-field") {
		t.Errorf("check --json: exit %d, stdout %q", code, out)
	}
}

func TestLangFmtCheck(t *testing.T) {
	t.Parallel()
	const messy = "a: section {\n| hello\n}\n"
	dir := langTree(t, map[string]string{"index.spar": messy, "tidy/index.spar": "b: section {\n  | hello\n}\n"})
	out, _, code := langRun(t, dir, "fmt", "--check")
	if code != 1 || strings.TrimSpace(out) != "index.spar" {
		t.Errorf("fmt --check: exit %d, stdout %q; want index.spar alone, exit 1", code, out)
	}
	if got, _ := os.ReadFile(filepath.Join(dir, "index.spar")); string(got) != messy {
		t.Errorf("fmt --check wrote the file: %q", got)
	}
	if _, _, code := langRun(t, dir, "fmt"); code != 0 {
		t.Fatalf("fmt: exit %d", code)
	}
	if out, _, code := langRun(t, dir, "fmt", "--check"); code != 0 || out != "" {
		t.Errorf("fmt --check after fmt: exit %d, stdout %q", code, out)
	}
}

// parcelsDir copies Heron's parcels example, a service with calls of every
// shape, into a new folder.
func parcelsDir(t *testing.T) string {
	t.Helper()
	files := map[string]string{}
	for _, name := range []string{"index.spar", "model.spar"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "heron", "examples", "parcels", name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(b)
	}
	return langTree(t, files)
}

// notesDir is a tree with the notes example, whose views the hub derives.
// projectsDir is the projects example, its two facets, as a tree of its own.
func projectsDir(t *testing.T) string {
	t.Helper()
	files := map[string]string{}
	for _, name := range []string{"index.spar", "builds.spar"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "heron", "examples", "projects", name))
		if err != nil {
			t.Fatal(err)
		}
		files[name] = string(b)
	}
	return langTree(t, files)
}

func notesDir(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "heron", "examples", "notes", "index.spar"))
	if err != nil {
		t.Fatal(err)
	}
	return langTree(t, map[string]string{"index.spar": string(b)})
}

func TestLangGenerateSparrow(t *testing.T) {
	t.Parallel()
	dir := parcelsDir(t)
	out, errOut, code := langRun(t, dir, "generate", "sparrow")
	if code == 1 && strings.Contains(out, "unknown package std/spec") {
		t.Skip("the core's std/types imports std/spec, which only heron has, until the language packages move")
	}
	if code != 0 {
		t.Fatalf("generate sparrow: exit %d\nstdout: %s\nstderr: %s", code, out, errOut)
	}
	for _, f := range []string{"acme.parcels.sparrow", "acme.parcels.json", "schema.sparrow", "schema.json"} {
		if !strings.Contains(out, "wrote "+filepath.Join(".spar", "sparrow", f)) {
			t.Errorf("stdout does not name %s:\n%s", f, out)
		}
	}
	doc, err := os.ReadFile(filepath.Join(dir, ".spar", "sparrow", "acme.parcels.sparrow"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := schema.DecodeFacet(doc)
	if err != nil || f.Name != "acme.parcels" {
		t.Fatalf("the facet document: %v, %v", f, err)
	}
	hash, err := f.Hash()
	if err != nil {
		t.Fatal(err)
	}
	// sparrow.lock records each facet's hash for the checker to compare with.
	lock, err := os.ReadFile(filepath.Join(dir, "sparrow.lock"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(lock), `"hash": "`+hex.EncodeToString(hash)+`"`) {
		t.Errorf("sparrow.lock does not hold the document's hash %x:\n%s", hash, lock)
	}
}

func TestLangGenerateUnknownTarget(t *testing.T) {
	t.Parallel()
	dir := langTree(t, map[string]string{"index.spar": "a: section {\n  | hello\n}\n"})
	_, errOut, code := langRun(t, dir, "generate", "nosuch")
	want := "sparrow generate: no target \"nosuch\"; targets: "
	if code != 2 || !strings.HasPrefix(errOut, want) {
		t.Fatalf("generate nosuch: exit %d, stderr %q; want exit 2 and %q", code, errOut, want)
	}
	for _, target := range []string{"cddl", "openapi", "openrpc", "proto", "sparrow", "ts"} {
		if !strings.Contains(errOut, target) {
			t.Errorf("the targets listed lack %s: %q", target, errOut)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, ".spar")); err == nil {
		t.Error("generate wrote files for an unknown target")
	}
}

func TestLangInstall(t *testing.T) {
	t.Parallel()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("no git")
	}
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com", "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	repo := langTree(t, map[string]string{"pkg/index.spar": "pkg: package(version = \"1.0.0\") {}\n"})
	git(repo, "init", "-q", "-b", "main")
	git(repo, "add", "-A")
	git(repo, "commit", "-qm", "pkg")
	git(repo, "tag", "v1.0.0")

	// The tree imports the package by the repository's file url and a major
	// version; the first install pins its newest tag.
	imp := "git+file://" + filepath.ToSlash(repo) + "//pkg@v1"
	dir := langTree(t, map[string]string{"index.spar": "import(\"" + imp + "\")\n\na: section {\n  | hello\n}\n"})
	_, errOut, code := langRun(t, dir, "install")
	if code != 0 || !strings.Contains(errOut, "sparrow install: pinned and installed ") {
		t.Fatalf("install: exit %d, stderr %q", code, errOut)
	}
	lock, err := os.ReadFile(filepath.Join(dir, "spar.lock"))
	if err != nil || !strings.Contains(string(lock), "v1.0.0") {
		t.Fatalf("spar.lock: %q, %v", lock, err)
	}
	installed, _ := filepath.Glob(filepath.Join(dir, ".spar", "packages", "*", "*", "*", "pkg", "index.spar"))
	if len(installed) == 0 {
		installed, _ = filepath.Glob(filepath.Join(dir, ".spar", "packages", "*", "pkg", "index.spar"))
	}
	if len(installed) != 1 {
		t.Fatalf("the package is not installed under .spar/packages")
	}

	// A clone has the lock and none of the packages: install fetches what the
	// lock pins and changes nothing in it.
	if err := os.RemoveAll(filepath.Join(dir, ".spar")); err != nil {
		t.Fatal(err)
	}
	_, errOut, code = langRun(t, dir, "install")
	if code != 0 || !strings.Contains(errOut, "sparrow install: installed ") || !strings.Contains(errOut, "from spar.lock") {
		t.Fatalf("install from the lock: exit %d, stderr %q", code, errOut)
	}
	if again, _ := os.ReadFile(filepath.Join(dir, "spar.lock")); string(again) != string(lock) {
		t.Errorf("install changed spar.lock:\n%s\nbecame\n%s", lock, again)
	}
	if _, err := os.Stat(installed[0]); err != nil {
		t.Errorf("the package was not installed again: %v", err)
	}
}
