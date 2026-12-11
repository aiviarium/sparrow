package filesiface_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/filesiface"
	"github.com/aiviarium/sparrow/go/filesiface/filestest"
)

func openDir(t *testing.T, dir string) *filesiface.Dir {
	t.Helper()
	d, err := filesiface.OpenDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	return d
}

func TestDirConformance(t *testing.T) {
	filestest.Run(t, func(t *testing.T) filesiface.Backend { return openDir(t, t.TempDir()) })
}

func TestDirLinks(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.WriteFile(filepath.Join(root, "real"), []byte("real"), 0o644))
	must(os.Mkdir(filepath.Join(root, "folder"), 0o755))
	must(os.WriteFile(filepath.Join(root, "folder", "in"), []byte("in"), 0o644))
	must(os.WriteFile(filepath.Join(outside, "secret"), []byte("secret"), 0o644))
	must(os.Symlink("real", filepath.Join(root, "alias")))
	must(os.Symlink("folder", filepath.Join(root, "folder-alias")))
	must(os.Symlink("../folder/in", filepath.Join(root, "folder", "up")))
	must(os.Symlink(filepath.Join(outside, "secret"), filepath.Join(root, "absolute")))
	must(os.Symlink("../"+filepath.Base(outside)+"/secret", filepath.Join(root, "dotdot")))
	must(os.Symlink("nothing", filepath.Join(root, "broken")))
	must(os.Symlink("loop", filepath.Join(root, "loop")))
	d := openDir(t, root)
	ctx := context.Background()

	// A link within the folder is what it names, with `link` set.
	for p, size := range map[string]int64{"/alias": 4, "/folder-alias/in": 2, "/folder/up": 2} {
		s, err := d.Stat(ctx, p)
		if err != nil || s.Dir || s.Size != uint64(size) || (p != "/folder-alias/in" && !s.Link) {
			t.Errorf("stat %s: %+v %v", p, s, err)
		}
	}
	if s, err := d.Stat(ctx, "/folder-alias"); err != nil || !s.Dir || !s.Link {
		t.Errorf("stat a link to a folder: %+v %v", s, err)
	}
	es, err := d.List(ctx, "/folder-alias")
	if err != nil || len(es) != 2 {
		t.Errorf("list through a link: %v %v", es, err)
	}
	// One that leads out is denied, one that leads nowhere is not there.
	for _, p := range []string{"/absolute", "/dotdot"} {
		_, err := d.Stat(ctx, p)
		if !errors.Is(err, filesiface.ErrDenied) {
			t.Errorf("stat %s: %v", p, err)
		}
		if _, err := d.Read(ctx, p, 0, -1); !errors.Is(err, filesiface.ErrDenied) {
			t.Errorf("read %s: %v", p, err)
		}
		_, err = d.Write(ctx, p, strings.NewReader("x"), true, true)
		if !errors.Is(err, filesiface.ErrDenied) {
			t.Errorf("write %s: %v", p, err)
		}
	}
	if b, _ := os.ReadFile(filepath.Join(outside, "secret")); string(b) != "secret" {
		t.Fatalf("a write left the folder: %q", b)
	}
	if _, err := d.Stat(ctx, "/broken"); !errors.Is(err, filesiface.ErrNotFound) {
		t.Errorf("stat a broken link: %v", err)
	}
	if _, err := d.Stat(ctx, "/loop"); !errors.Is(err, filesiface.ErrPrecondition) {
		t.Errorf("stat a link to itself: %v", err)
	}
	// A listing tells every entry, whatever its link leads to.
	es, err = d.List(ctx, "/")
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]filesiface.Entry{}
	for _, e := range es {
		names[e.Name] = e
	}
	for _, n := range []string{"absolute", "alias", "broken", "dotdot", "folder", "folder-alias", "loop", "real"} {
		if _, ok := names[n]; !ok {
			t.Errorf("the listing is missing %s: %v", n, es)
		}
	}
	if !names["alias"].Link || names["real"].Link || !names["folder-alias"].Dir {
		t.Errorf("the entries of links: %+v", names)
	}

	// A write to a link replaces what it names, and leaves the link.
	if _, err := d.Write(ctx, "/alias", strings.NewReader("new"), true, true); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "real")); string(b) != "new" {
		t.Errorf("real is %q", b)
	}
	if fi, err := os.Lstat(filepath.Join(root, "alias")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("the link was replaced: %v", err)
	}
	// A delete and a rename are of the link.
	if err := d.Rename(ctx, "/alias", "/moved", false); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Lstat(filepath.Join(root, "moved")); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Errorf("a rename of a link: %v", err)
	}
	if err := d.Delete(ctx, "/moved", false); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "real")); string(b) != "new" {
		t.Errorf("a delete of a link removed %q", b)
	}
	// What is outside a link is deleted by deleting the link only.
	if err := d.Delete(ctx, "/absolute", true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(outside, "secret")); err != nil {
		t.Errorf("a delete of a link left the folder: %v", err)
	}
}

func TestDirWrites(t *testing.T) {
	root := t.TempDir()
	d := openDir(t, root)
	ctx := context.Background()
	if _, err := d.Write(ctx, "/script.sh", strings.NewReader("#!/bin/sh\n"), true, false); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(filepath.Join(root, "script.sh"), 0o750); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write(ctx, "/script.sh", strings.NewReader("#!/bin/sh\necho\n"), false, true); err != nil {
		t.Fatal(err)
	}
	fi, err := os.Stat(filepath.Join(root, "script.sh"))
	if err != nil || fi.Mode().Perm() != 0o750 {
		t.Fatalf("a replaced file has %v: %v", fi.Mode(), err)
	}

	// A write that fails leaves the file and no other.
	broken := io.MultiReader(strings.NewReader("half"), errReader{errors.New("the stream broke")})
	if _, err := d.Write(ctx, "/script.sh", broken, false, true); err == nil {
		t.Fatal("a write from a broken stream succeeded")
	}
	if _, err := d.Write(ctx, "/fresh", broken, true, false); err == nil {
		t.Fatal("a write from a broken stream succeeded")
	}
	left, _ := filepath.Glob(filepath.Join(root, "*"))
	hidden, _ := filepath.Glob(filepath.Join(root, ".*"))
	if len(left) != 1 || len(hidden) != 0 {
		t.Fatalf("the folder holds %v %v", left, hidden)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "script.sh")); string(b) != "#!/bin/sh\necho\n" {
		t.Fatalf("the file is %q", b)
	}

	// A file of a folder that may not be written is denied, not made.
	if os.Geteuid() != 0 {
		if err := os.Mkdir(filepath.Join(root, "ro"), 0o555); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(filepath.Join(root, "ro"), 0o755) })
		if _, err := d.Write(ctx, "/ro/x", strings.NewReader("x"), true, true); !errors.Is(err, filesiface.ErrDenied) {
			t.Errorf("write in a read-only folder: %v", err)
		}
		if err := os.WriteFile(filepath.Join(root, "locked"), []byte("l"), 0o000); err != nil {
			t.Fatal(err)
		}
		if _, err := d.Read(ctx, "/locked", 0, -1); !errors.Is(err, filesiface.ErrDenied) {
			t.Errorf("read of a file that may not be read: %v", err)
		}
	}
}

type errReader struct{ err error }

func (e errReader) Read([]byte) (int, error) { return 0, e.err }

func TestDirSpecialFiles(t *testing.T) {
	root := t.TempDir()
	d := openDir(t, root)
	ctx := context.Background()
	// Names that are not text are left out of listings; a file of any other
	// kind is not read.
	if err := os.WriteFile(filepath.Join(root, "ok"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "bad\xffname"), []byte("x"), 0o644); err != nil {
		t.Skip("the file system takes no such name")
	}
	es, err := d.List(ctx, "/")
	if err != nil || len(es) != 1 || es[0].Name != "ok" {
		t.Fatalf("list: %v %v", es, err)
	}
}

func TestDirWatchSkipsTempFiles(t *testing.T) {
	root := t.TempDir()
	d := openDir(t, root)
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	feed, err := d.Watch(ctx, "/", false)
	if err != nil {
		if errors.Is(err, filesiface.ErrExhausted) {
			t.Skip(err)
		}
		t.Fatal(err)
	}
	if _, err := d.Write(ctx, "/a", bytes.NewReader(bytes.Repeat([]byte("x"), 1<<20)), true, true); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Write(ctx, "/marker", strings.NewReader("m"), true, true); err != nil {
		t.Fatal(err)
	}
	for {
		c, err := feed.Next(ctx)
		if err != nil {
			t.Fatal(err)
		}
		if strings.HasSuffix(c.Path, filesiface.TempSuffix) {
			t.Fatalf("a write tells of its temporary file: %v", c)
		}
		if c.Path == "/marker" {
			return
		}
	}
}

func TestDirOpenMissing(t *testing.T) {
	if _, err := filesiface.OpenDir(filepath.Join(t.TempDir(), "nothing")); err == nil {
		t.Fatal("opened a folder that is not there")
	}
}
