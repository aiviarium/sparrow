// Package filestest is the conformance suite of sparrow.files backends: the
// rules of the spec (spec/sparrow/files), checked through a facet that
// serves the backend over a session, as a client of the facet calls it, so
// that the answers, the error codes and the streams are the wire's.
//
//	func TestMyBackend(t *testing.T) {
//		filestest.Run(t, func(t *testing.T) filesiface.Backend { return newEmptyBackend(t) })
//	}
package filestest

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"math/rand/v2"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/cbor"
	"github.com/aiviarium/sparrow/go/filesiface"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/value"
)

// Run runs the suite. newBackend makes a backend with nothing in it, with
// what it keeps removed when the test ends; the suite makes whatever else it
// needs through the calls of the interface.
func Run(t *testing.T, newBackend func(t *testing.T) filesiface.Backend) {
	for _, c := range []struct {
		name string
		run  func(*testing.T, *tree)
	}{
		{"paths", paths},
		{"top_folder", topFolder},
		{"missing", missing},
		{"taken", taken},
		{"wrong_type", wrongType},
		{"no_folders_made", noFoldersMade},
		{"stats", stats},
		{"reads", reads},
		{"writes", writes},
		{"large", large},
		{"renames", renames},
		{"deletes", deletes},
		{"names", names},
		{"watches", watches},
		{"watch_folders", watchFolders},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			c.run(t, serve(t, newBackend(t)))
		})
	}
}

// sparrow.files.serving.paths
func paths(t *testing.T, x *tree) {
	for _, p := range []string{"", "a", "/a/", "/a//b", "/./a", "/a/..", "/../a", "/a\x00b"} {
		q := fmt.Sprintf("%q", p)
		_, err := x.stat(p)
		want(t, "stat "+q, err, status.InvalidArgument)
		_, err = x.list(p)
		want(t, "list "+q, err, status.InvalidArgument)
		_, err = x.read(p, -1, -1)
		want(t, "read "+q, err, status.InvalidArgument)
		want(t, "write "+q, x.put(p, "x"), status.InvalidArgument)
		want(t, "makeDirectory "+q, x.mkdir(p), status.InvalidArgument)
		want(t, "delete "+q, x.delete(p, true), status.InvalidArgument)
		want(t, "rename from "+q, x.rename(p, "/ok", true), status.InvalidArgument)
		want(t, "rename to "+q, x.rename("/ok", p, true), status.InvalidArgument)
		_, err = x.watch(p, true)
		want(t, "watch "+q, err, status.InvalidArgument)
	}
}

// sparrow.files.serving.top_folder
func topFolder(t *testing.T, x *tree) {
	s, err := x.stat("/")
	if err != nil || !s.dir {
		t.Fatalf("stat /: %+v %v", s, err)
	}
	if es, err := x.list("/"); err != nil || len(es) != 0 {
		t.Fatalf("list /: %v %v", es, err)
	}
	want(t, "delete /", x.delete("/", false), status.FailedPrecondition)
	want(t, "delete / recursive", x.delete("/", true), status.FailedPrecondition)
	x.mustPut("/f", "1")
	want(t, "rename from /", x.rename("/", "/g", true), status.FailedPrecondition)
	want(t, "rename to /", x.rename("/f", "/", true), status.FailedPrecondition)
	want(t, "makeDirectory /", x.mkdir("/"), status.AlreadyExists)
	want(t, "write /", x.put("/", "x"), status.FailedPrecondition)
	if got := x.mustRead("/f"); got != "1" {
		t.Fatalf("/f is %q", got)
	}
}

// sparrow.files.serving.missing
func missing(t *testing.T, x *tree) {
	for _, p := range []string{"/nope", "/no/such/deep"} {
		_, err := x.stat(p)
		want(t, "stat "+p, err, status.NotFound)
		_, err = x.list(p)
		want(t, "list "+p, err, status.NotFound)
		_, err = x.read(p, -1, -1)
		want(t, "read "+p, err, status.NotFound)
		want(t, "delete "+p, x.delete(p, false), status.NotFound)
		want(t, "delete recursive "+p, x.delete(p, true), status.NotFound)
		want(t, "rename from "+p, x.rename(p, "/else", true), status.NotFound)
		_, err = x.watch(p, false)
		want(t, "watch "+p, err, status.NotFound)
	}
	_, err := x.write("/nope", strings.NewReader("x"), false, true)
	want(t, "write without create", err, status.NotFound)
	if got := x.names("/"); len(got) != 0 {
		t.Fatalf("the top folder holds %v", got)
	}
}

// sparrow.files.serving.taken
func taken(t *testing.T, x *tree) {
	x.mustPut("/a", "A")
	x.mustPut("/b", "B")
	x.mustMkdir("/d")
	_, err := x.write("/a", strings.NewReader("new"), true, false)
	want(t, "write with create, without overwrite", err, status.AlreadyExists)
	_, err = x.write("/a", strings.NewReader("new"), false, false)
	want(t, "write with neither", err, status.AlreadyExists)
	want(t, "makeDirectory over a file", x.mkdir("/a"), status.AlreadyExists)
	want(t, "makeDirectory over a folder", x.mkdir("/d"), status.AlreadyExists)
	want(t, "rename over a file", x.rename("/a", "/b", false), status.AlreadyExists)
	want(t, "rename over a folder", x.rename("/a", "/d", false), status.AlreadyExists)
	if x.mustRead("/a") != "A" || x.mustRead("/b") != "B" {
		t.Fatal("a refused call changed a file")
	}
}

// sparrow.files.serving.wrong_type
func wrongType(t *testing.T, x *tree) {
	x.mustPut("/file", "F")
	x.mustMkdir("/d")
	x.mustPut("/d/in", "I")
	_, err := x.list("/file")
	want(t, "list a file", err, status.FailedPrecondition)
	_, err = x.read("/d", -1, -1)
	want(t, "read a folder", err, status.FailedPrecondition)
	_, err = x.write("/d", strings.NewReader("x"), true, true)
	want(t, "write a folder", err, status.FailedPrecondition)
	want(t, "delete a folder with files", x.delete("/d", false), status.FailedPrecondition)
	// A file where a folder should be.
	_, err = x.stat("/file/x")
	want(t, "stat below a file", err, status.FailedPrecondition)
	_, err = x.list("/file/x")
	want(t, "list below a file", err, status.FailedPrecondition)
	_, err = x.read("/file/x", -1, -1)
	want(t, "read below a file", err, status.FailedPrecondition)
	want(t, "write below a file", x.put("/file/x", "x"), status.FailedPrecondition)
	want(t, "makeDirectory below a file", x.mkdir("/file/x"), status.FailedPrecondition)
	want(t, "delete below a file", x.delete("/file/x", true), status.FailedPrecondition)
	want(t, "rename from below a file", x.rename("/file/x", "/y", true), status.FailedPrecondition)
	want(t, "rename to below a file", x.rename("/d/in", "/file/x", true), status.FailedPrecondition)
	_, err = x.watch("/file/x", false)
	want(t, "watch below a file", err, status.FailedPrecondition)
	if x.mustRead("/d/in") != "I" || x.mustRead("/file") != "F" {
		t.Fatal("a refused call changed a file")
	}
}

// sparrow.files.serving.no_folders_made
func noFoldersMade(t *testing.T, x *tree) {
	x.mustPut("/f", "F")
	want(t, "write", x.put("/nodir/a.txt", "x"), status.FailedPrecondition)
	want(t, "makeDirectory", x.mkdir("/nodir/sub"), status.FailedPrecondition)
	want(t, "rename", x.rename("/f", "/nodir/f", true), status.FailedPrecondition)
	_, err := x.write("/nodir/a.txt", strings.NewReader("x"), false, true)
	want(t, "write without create", err, status.FailedPrecondition)
	_, err = x.stat("/nodir")
	want(t, "stat", err, status.NotFound)
	if got := x.names("/"); len(got) != 1 || got[0] != "f" {
		t.Fatalf("the top folder holds %v", got)
	}
}

// sparrow.files.serving.stats
func stats(t *testing.T, x *tree) {
	before := time.Now().Add(-time.Hour)
	got, err := x.write("/a.txt", strings.NewReader("hello"), true, false)
	if err != nil {
		t.Fatal(err)
	}
	s, err := x.stat("/a.txt")
	if err != nil || s.dir || s.size != 5 {
		t.Fatalf("stat: %+v %v", s, err)
	}
	if got.dir || got.size != 5 {
		t.Fatalf("what write answers: %+v", got)
	}
	if m, ok := s.raw[2].(cbor.Time); !ok || m.Seconds() < float64(before.Unix()) || m.Seconds() > float64(time.Now().Add(time.Hour).Unix()) {
		t.Fatalf("modified is %v", s.raw[2])
	}
	x.mustMkdir("/dir")
	if s, err := x.stat("/dir"); err != nil || !s.dir || s.size != 0 {
		t.Fatalf("stat a folder: %+v %v", s, err)
	}
	// The entries, by name in the order of their UTF-8.
	all := []string{"b", "a", "B", "é", "a b", "_x", "z", "Z", "ab"}
	sizes := map[string]uint64{"a.txt": 5, "dir": 0, "sub": 0}
	for i, n := range all {
		x.mustPut("/"+n, strings.Repeat("x", i+1))
		sizes[n] = uint64(i + 1)
	}
	x.mustMkdir("/sub")
	var sorted []string
	for n := range sizes {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)
	es, err := x.list("/")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range es {
		names = append(names, e.name)
		if e.dir != (e.name == "dir" || e.name == "sub") || e.size != sizes[e.name] {
			t.Errorf("entry %+v", e)
		}
	}
	if fmt.Sprint(names) != fmt.Sprint(sorted) {
		t.Fatalf("the entries are %q, want %q", names, sorted)
	}
}

// sparrow.files.serving.reads
func reads(t *testing.T, x *tree) {
	x.mustPut("/f", "0123456789")
	x.mustPut("/empty", "")
	for _, c := range []struct {
		offset, length int64
		want           string
	}{
		{-1, -1, "0123456789"}, {3, -1, "3456789"}, {-1, 4, "0123"}, {3, 4, "3456"}, {0, 0, ""}, {5, 0, ""},
		{9, 1, "9"}, {9, 100, "9"}, {8, 100, "89"}, {10, -1, ""}, {11, -1, ""}, {100, 5, ""}, {1 << 62, -1, ""}, {-1, 1 << 62, "0123456789"},
	} {
		got, err := x.read("/f", c.offset, c.length)
		if err != nil || string(got) != c.want {
			t.Errorf("read offset %d length %d: %q %v, want %q", c.offset, c.length, got, err, c.want)
		}
	}
	if got, err := x.read("/empty", -1, -1); err != nil || len(got) != 0 {
		t.Errorf("read an empty file: %q %v", got, err)
	}
	if s, err := x.stat("/empty"); err != nil || s.dir || s.size != 0 {
		t.Errorf("stat an empty file: %+v %v", s, err)
	}
}

// sparrow.files.serving.writes
func writes(t *testing.T, x *tree) {
	got, err := x.write("/f", strings.NewReader("a long first content"), true, false)
	if err != nil || got.size != 20 {
		t.Fatalf("create: %+v %v", got, err)
	}
	// A replacement is the whole file, whichever of the options names it.
	for i, o := range []struct{ create, overwrite bool }{{true, true}, {false, true}} {
		text := fmt.Sprintf("short %d", i)
		got, err := x.write("/f", strings.NewReader(text), o.create, o.overwrite)
		if err != nil || got.size != uint64(len(text)) {
			t.Fatalf("replace %+v: %+v %v", o, got, err)
		}
		if x.mustRead("/f") != text {
			t.Fatalf("replace %+v left %q", o, x.mustRead("/f"))
		}
	}
	if _, err := x.write("/g", strings.NewReader("new"), true, true); err != nil || x.mustRead("/g") != "new" {
		t.Fatalf("create with overwrite: %v", err)
	}
	if got, err := x.write("/f", strings.NewReader(""), false, true); err != nil || got.size != 0 || x.mustRead("/f") != "" {
		t.Fatalf("an empty replacement: %+v %v", got, err)
	}
	x.mustPut("/f", "keep me")

	// A write that ends before its stream does leaves the file as it was, and
	// nothing else.
	cc, err := x.call(filesiface.MethodWrite, value.Struct{0: "/f", 1: value.Token(1), 2: true, 3: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cc.Writer(x.ctx, 1).Write(bytes.Repeat([]byte("x"), 1<<20)); err != nil {
		t.Fatal(err)
	}
	if err := cc.Cancel(status.Cancelled); err != nil {
		t.Fatal(err)
	}
	_ = cc.Wait(x.ctx)
	if got := x.mustRead("/f"); got != "keep me" {
		t.Fatalf("a cancelled write left %d bytes", len(got))
	}
	eventually(t, "the folder holds only its files", func() bool { return fmt.Sprint(x.names("/")) == "[f g]" })
	// One whose caller's stream is cut short does the same for a file that is not there yet.
	cc, err = x.call(filesiface.MethodWrite, value.Struct{0: "/new", 1: value.Token(1), 2: true, 3: false})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = cc.Writer(x.ctx, 1).Write([]byte("half"))
	_ = cc.Cancel(status.Cancelled)
	_ = cc.Wait(x.ctx)
	eventually(t, "no half written file", func() bool { return fmt.Sprint(x.names("/")) == "[f g]" })
}

// sparrow.files.serving.writes, reads: files of any size travel as bytes.
func large(t *testing.T, x *tree) {
	data := make([]byte, 24<<20+123)
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < len(data); i += 8 {
		v := r.Uint64()
		for j := 0; j < 8 && i+j < len(data); j++ {
			data[i+j] = byte(v >> (8 * j))
		}
	}
	got, err := x.write("/big.bin", bytes.NewReader(data), true, false)
	if err != nil || got.size != uint64(len(data)) {
		t.Fatalf("write: %+v %v", got, err)
	}
	back, err := x.read("/big.bin", -1, -1)
	if err != nil || sha256.Sum256(back) != sha256.Sum256(data) {
		t.Fatalf("read back %d bytes: %v", len(back), err)
	}
	part, err := x.read("/big.bin", 5<<20+7, 3<<20)
	if err != nil || !bytes.Equal(part, data[5<<20+7:8<<20+7]) {
		t.Fatalf("read a part: %d bytes %v", len(part), err)
	}
	// And a folder of many files.
	for i := range 1500 {
		x.mustPut(fmt.Sprintf("/f%04d", i), "x")
	}
	es, err := x.list("/")
	if err != nil || len(es) != 1501 {
		t.Fatalf("list: %d entries, %v", len(es), err)
	}
}

// sparrow.files.serving.renames
func renames(t *testing.T, x *tree) {
	x.mustPut("/a", "A")
	x.mustMkdir("/d")
	x.mustMkdir("/d/sub")
	x.mustPut("/d/sub/in", "IN")
	if err := x.rename("/a", "/b", false); err != nil {
		t.Fatal(err)
	}
	if _, err := x.stat("/a"); code(err) != status.NotFound || x.mustRead("/b") != "A" {
		t.Fatalf("a file renamed: %v", err)
	}
	if err := x.rename("/d", "/e", false); err != nil {
		t.Fatal(err)
	}
	if _, err := x.stat("/d"); code(err) != status.NotFound || x.mustRead("/e/sub/in") != "IN" {
		t.Fatalf("a folder renamed: %v", err)
	}
	// Over what is there.
	x.mustPut("/c", "C")
	if err := x.rename("/b", "/c", true); err != nil || x.mustRead("/c") != "A" {
		t.Fatalf("a file over a file: %v", err)
	}
	if _, err := x.stat("/b"); code(err) != status.NotFound {
		t.Fatalf("the file renamed over another is still there: %v", err)
	}
	x.mustMkdir("/empty")
	if err := x.rename("/e", "/empty", true); err != nil || x.mustRead("/empty/sub/in") != "IN" {
		t.Fatalf("a folder over an empty folder: %v", err)
	}
	x.mustMkdir("/full")
	x.mustPut("/full/x", "X")
	x.mustMkdir("/other")
	want(t, "a folder over a folder with files", x.rename("/other", "/full", true), status.FailedPrecondition)
	want(t, "a file over a folder", x.rename("/c", "/other", true), status.FailedPrecondition)
	want(t, "a folder over a file", x.rename("/other", "/c", true), status.FailedPrecondition)
	want(t, "a folder into itself", x.rename("/empty", "/empty/in", false), status.FailedPrecondition)
	want(t, "a file onto itself without overwrite", x.rename("/c", "/c", false), status.AlreadyExists)
	if err := x.rename("/c", "/c", true); err != nil || x.mustRead("/c") != "A" {
		t.Fatalf("a file onto itself: %v", err)
	}
	if x.mustRead("/full/x") != "X" {
		t.Fatal("a refused rename changed a folder")
	}
}

// sparrow.files.serving.missing, wrong_type: deleting
func deletes(t *testing.T, x *tree) {
	x.mustPut("/f", "F")
	x.mustMkdir("/empty")
	x.mustMkdir("/d")
	x.mustMkdir("/d/sub")
	x.mustPut("/d/sub/in", "IN")
	x.mustPut("/d/top", "T")
	if err := x.delete("/f", false); err != nil {
		t.Fatal(err)
	}
	if err := x.delete("/empty", false); err != nil {
		t.Fatal(err)
	}
	want(t, "delete a folder with files", x.delete("/d", false), status.FailedPrecondition)
	if x.mustRead("/d/sub/in") != "IN" {
		t.Fatal("a refused delete removed files")
	}
	if err := x.delete("/d", true); err != nil {
		t.Fatal(err)
	}
	if got := x.names("/"); len(got) != 0 {
		t.Fatalf("the top folder holds %v", got)
	}
	x.mustPut("/f", "again")
	if x.mustRead("/f") != "again" {
		t.Fatal("a file deleted can be made again")
	}
}

// sparrow.files.path: what names are.
func names(t *testing.T, x *tree) {
	odd := []string{"ünï cödé", "文件 name.txt", "100%.txt", "a#b?c", `q"uote'`, "with space ", " lead", "dots.in.name.", "..hidden", "emoji 🦜", strings.Repeat("n", 200)}
	for _, n := range odd {
		x.mustPut("/"+n, n)
	}
	x.mustMkdir("/folder ünï")
	x.mustPut("/folder ünï/文件", "in")
	got := x.names("/")
	want := append(append([]string{}, odd...), "folder ünï")
	sort.Strings(want)
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("the entries are %q, want %q", got, want)
	}
	for _, n := range odd {
		if x.mustRead("/"+n) != n {
			t.Errorf("%q reads %q", n, x.mustRead("/"+n))
		}
	}
	if x.mustRead("/folder ünï/文件") != "in" {
		t.Error("a file in a folder with a name of its own")
	}
}

// eventually waits for cond, which a change in the background makes hold: a
// cancelled call is told to its callee after the caller's own end.
func eventually(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for end := time.Now().Add(15 * time.Second); !cond(); {
		if time.Now().After(end) {
			t.Fatalf("timed out waiting for %s", what)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// sparrow.files.serving.watches
func watches(t *testing.T, x *tree) {
	x.mustMkdir("/w")
	x.mustPut("/w/a", "1")
	x.mustMkdir("/w/sub")
	w := x.mustWatch("/w", false)

	// A file made, changed and deleted.
	x.mustPut("/w/b", "x")
	w.until("/w/b", filesiface.Created, filesiface.Changed)
	x.mustPut("/w/b", "xx")
	w.until("/w/b", filesiface.Created, filesiface.Changed)
	if err := x.delete("/w/b", false); err != nil {
		t.Fatal(err)
	}
	w.until("/w/b", filesiface.Deleted)

	// A rename is a path gone and a path there.
	if err := x.rename("/w/a", "/w/c", false); err != nil {
		t.Fatal(err)
	}
	w.untilAll(change{filesiface.Deleted, "/w/a"}, change{filesiface.Created, "/w/c"})

	// Not what is below a folder, not what is above or beside it, and nothing
	// that did not happen.
	x.mustPut("/w/sub/deep", "d")
	x.mustPut("/outside", "o")
	x.mustPut("/w/marker", "m")
	for _, c := range w.until("/w/marker", filesiface.Created, filesiface.Changed) {
		if c.path != "/w/marker" && c.path != "/w/sub" && c.path != "/w" {
			t.Errorf("a watch of /w tells %v", c)
		}
	}

	// The call stays open until its caller ends it.
	if c, ok, err := w.next(300 * time.Millisecond); ok || err != nil {
		t.Fatalf("a quiet watch tells %v, %v", c, err)
	}
	w.stop()
	for {
		if _, ok, err := w.next(15 * time.Second); err != nil {
			break
		} else if !ok {
			t.Fatal("a watch that is cancelled goes on")
		}
	}

	// A file is watched where it is, and its folder's others are not.
	f := x.mustWatch("/w/c", false)
	x.mustPut("/w/other", "x")
	x.mustPut("/w/c", "changed")
	for _, c := range f.until("/w/c", filesiface.Created, filesiface.Changed) {
		if c.path != "/w/c" {
			t.Errorf("a watch of a file tells %v", c)
		}
	}
	if err := x.delete("/w/c", false); err != nil {
		t.Fatal(err)
	}
	f.until("/w/c", filesiface.Deleted)

	// A recursive watch tells what is anywhere below.
	r := x.mustWatch("/w", true)
	x.mustPut("/w/sub/deeper", "x")
	r.until("/w/sub/deeper", filesiface.Created, filesiface.Changed)
	x.mustPut("/w/sub/deeper", "xx")
	r.until("/w/sub/deeper", filesiface.Created, filesiface.Changed)
	if err := x.delete("/w/sub/deeper", false); err != nil {
		t.Fatal(err)
	}
	r.until("/w/sub/deeper", filesiface.Deleted)
	// Folders below that are made while it runs are watched as they are made.
	x.mustMkdir("/w/new")
	r.until("/w/new", filesiface.Created)
	x.mustPut("/w/new/in", "x")
	r.until("/w/new/in", filesiface.Created, filesiface.Changed)

	// A watch of the top folder.
	top := x.mustWatch("/", false)
	x.mustPut("/top", "x")
	top.until("/top", filesiface.Created, filesiface.Changed)
}

// sparrow.files.serving.watch_folders
func watchFolders(t *testing.T, x *tree) {
	x.mustMkdir("/w")
	x.mustMkdir("/w/old")
	x.mustMkdir("/w/old/inner")
	x.mustPut("/w/old/inner/f", "x")
	x.mustPut("/w/old/g", "x")
	r := x.mustWatch("/w", true)

	// A folder that goes away, with what is in it, is told once, as itself.
	if err := x.delete("/w/old", true); err != nil {
		t.Fatal(err)
	}
	x.mustPut("/w/marker", "m")
	got := r.until("/w/marker", filesiface.Created, filesiface.Changed)
	if n := count(got, "/w/old"); n != 1 || !has(got, filesiface.Deleted, "/w/old") {
		t.Errorf("a folder that goes away is told %d times: %v", n, got)
	}

	// A folder that appears is told as itself and, with what it holds, below
	// it, that was there by then.
	x.mustMkdir("/stage")
	x.mustMkdir("/stage/d")
	x.mustPut("/stage/d/one", "1")
	x.mustMkdir("/stage/d/two")
	x.mustPut("/stage/d/two/three", "3")
	if err := x.rename("/stage/d", "/w/moved", false); err != nil {
		t.Fatal(err)
	}
	r.untilAll(change{filesiface.Created, "/w/moved"}, change{filesiface.Created, "/w/moved/one"},
		change{filesiface.Created, "/w/moved/two"}, change{filesiface.Created, "/w/moved/two/three"})
	// And what is made in it is watched.
	x.mustPut("/w/moved/two/four", "4")
	r.until("/w/moved/two/four", filesiface.Created, filesiface.Changed)
}
