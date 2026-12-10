package lang_test

import (
	"context"
	"errors"
	iofs "io/fs"
	"reflect"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/aiviarium/sparrow/go/lang"
	_ "github.com/aiviarium/sparrow/go/lang/internal/stdtest"
)

const kindsImport = "git+https://example.com/acme//kinds@v1"

var kinds = fstest.MapFS{"package.heron": {Data: []byte(`import("std/schema@1", "std/types@2")

kinds: package(version = "1.2.0") {
  HostType: enum {
    workstation: Self
    nest: Self
  }

  /// A label a person reads.
  label(text: String): annotation

  thing(name: String, hosts: List(HostType) = [workstation], size: Int = 1, note?: String): kind {
    accept(kind = part)
    accept(kind = type)
    accept(kind = task)
    accept(kind = drop)
  }

  part(label: String, account: HostType = nest): kind

  drop(target: Ref(part), keys: List(String), task?: Ref(task)): kind(in = [])
}
`)}}

func tree(files map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	for k, v := range files {
		m[k] = &fstest.MapFile{Data: []byte(v)}
	}
	return m
}

func checkTree(t *testing.T, files map[string]string) *lang.Tree {
	t.Helper()
	tr, err := lang.Check(context.Background(), lang.Options{
		Files: tree(files), Entry: "main.heron",
		Packages: map[string]iofs.FS{kindsImport: kinds},
		Std:      []string{"std/schema", "std/types", "std/files"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func errorsOf(tr *lang.Tree) string {
	var b strings.Builder
	for _, d := range tr.Diagnostics {
		if d.Severity == lang.Error {
			b.WriteString(d.String() + "\n")
		}
	}
	return b.String()
}

const main = `import("` + kindsImport + `", "std/files@1")
include("./more.heron")

/// The one thing.
box: thing(name = "Box", hosts = [nest, workstation]) {
  /// A part of it.
  lid: part(label = "Lid")

  gone: drop(lid, keys = ["old"], task = total)

  Config: type {
    /// How many.
    @label("Count")
    count: Int = 3
    where?: HostType
    tags: List(String) = ["a"]
  }

  /// Sums the config's count with n.
  total(n: Int, config: Map(String, Any)): task do {
    log("adding")
    return n + config.count
  }

  peek: task do {
    return read("main.heron")
  }

  spin: task do {
    let xs = [1, 2, 3, 4, 5, 6, 7, 8, 9, 10]
    for a in xs {
      for b in xs {
        for c in xs {
          for d in xs {
            for e in xs {
              for f in xs {
                for g in xs {
                  log("on")
                }
              }
            }
          }
        }
      }
    }
  }
}
`

func TestNodes(t *testing.T) {
	tr := checkTree(t, map[string]string{"main.heron": main, "more.heron": "/// Another.\nother: thing(name = \"Other\", size = 2)\n"})
	if e := errorsOf(tr); e != "" {
		t.Fatal(e)
	}
	box := tr.Node("box")
	if box == nil || box.Kind != "thing" || box.KindPackage != "example.com/acme/kinds" || box.Doc != "The one thing." {
		t.Fatalf("box: %+v", box)
	}
	want := map[string]any{"name": "Box", "hosts": []any{"nest", "workstation"}, "size": int64(1)}
	if !reflect.DeepEqual(box.Args, want) {
		t.Errorf("box's args: %#v", box.Args)
	}
	if o := tr.Node("other"); o == nil || o.Args["size"] != int64(2) || o.File != "more.heron" || o.Doc != "Another." {
		t.Errorf("other: %+v", o)
	}
	lid := tr.Node("box.lid")
	if lid == nil || lid.Args["account"] != "nest" || lid.Doc != "A part of it." {
		t.Errorf("lid: %+v", lid)
	}
	if g := tr.Node("box.gone"); g == nil || g.Args["target"] != lang.Ref("box.lid") || g.Args["task"] != lang.Ref("box.total") || !reflect.DeepEqual(g.Args["keys"], []any{"old"}) {
		t.Errorf("gone: %+v", g)
	}
	total := tr.Node("box.total")
	if total == nil || total.Kind != "task" || len(total.Params) != 2 || total.Params[0].Name != "n" || total.Params[0].Type.Name != "Int" {
		t.Fatalf("total: %+v", total)
	}
	if p := total.Params[1].Type; p.Name != "Map" || len(p.Args) != 2 || p.Args[0].Name != "String" {
		t.Errorf("config's type: %+v", p)
	}
	ms := tr.Members(context.Background(), tr.Node("box.Config"))
	if len(ms) != 3 {
		t.Fatalf("members: %+v", ms)
	}
	c := ms[0]
	if c.Name != "count" || c.Type.Name != "Int" || !c.HasDefault || c.Default != int64(3) || c.Doc != "How many." ||
		len(c.Annotations) != 1 || c.Annotations[0].Name != "label" || c.Annotations[0].Args["text"] != "Count" {
		t.Errorf("count: %+v", c)
	}
	if w := ms[1]; w.Name != "where" || !w.Optional || !reflect.DeepEqual(w.Type.Variants, []string{"workstation", "nest"}) {
		t.Errorf("where: %+v", w)
	}
	if g := ms[2]; g.Type.Name != "List" || !reflect.DeepEqual(g.Default, []any{"a"}) {
		t.Errorf("tags: %+v", g)
	}
}

func TestCall(t *testing.T) {
	tr := checkTree(t, map[string]string{"main.heron": main, "more.heron": ""})
	ctx := context.Background()
	r, err := tr.Call(ctx, "box.total", map[string]any{"n": 2, "config": map[string]any{"count": int64(5)}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Value != int64(7) || !reflect.DeepEqual(r.Output, []string{"adding"}) {
		t.Errorf("total: %+v", r)
	}
	if _, err := tr.Call(ctx, "box.peek", nil); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Errorf("a read without a grant: %v", err)
	}
	if _, err := tr.Call(ctx, "box.spin", nil); !errors.Is(err, lang.ErrSteps) {
		t.Errorf("an endless call: %v", err)
	}
	if _, err := tr.Call(ctx, "box.lid", nil); err == nil {
		t.Error("a part is not a task")
	}
}

func TestClosed(t *testing.T) {
	tr := checkTree(t, map[string]string{"main.heron": `import("git+https://example.com/acme//other@v1", "std/json@1")
include("../outside.heron")
`})
	e := errorsOf(tr)
	for _, want := range []string{"unknown package git+https://example.com/acme//other@v1", "unknown package std/json", "no such file"} {
		if !strings.Contains(e, want) {
			t.Errorf("want %q in:\n%s", want, e)
		}
	}
	_, err := lang.Check(context.Background(), lang.Options{Files: tree(map[string]string{"main.heron": ""}), Entry: "main.heron",
		Packages: map[string]iofs.FS{"std/types@2": kinds}})
	if err == nil {
		t.Error("a supplied package took a standard package's name")
	}
}

// reaching reaches the world, so a call can check what the library grants.
const reaching = `import("` + kindsImport + `", "std/files@1", "std/process@1", "std/http@1")

box: thing(name = "Box") {
  go: task do {
    return run("true")
  }
  get: task do {
    return request("http://example.com/")
  }
}

`

// TestCallWithoutGrants: starting a program and sending a request each
// fail as a missing grant does (library_no_grants).
func TestCallWithoutGrants(t *testing.T) {
	tr, err := lang.Check(context.Background(), lang.Options{
		Files: tree(map[string]string{"main.heron": reaching}), Entry: "main.heron",
		Packages: map[string]iofs.FS{kindsImport: kinds},
		Std:      []string{"std/schema", "std/types", "std/files", "std/process", "std/http"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if e := errorsOf(tr); e != "" {
		t.Fatal(e)
	}
	for name, access := range map[string]string{"box.go": "run:", "box.get": "net:"} {
		_, err := tr.Call(context.Background(), name, nil)
		if err == nil || !strings.Contains(err.Error(), "not allowed") || !strings.Contains(err.Error(), access) {
			t.Errorf("%s without a grant: %v", name, err)
		}
	}
}

// TestCallStopsWithContext: a call in a context that ended fails with the
// context's error (library_bounded).
func TestCallStopsWithContext(t *testing.T) {
	tr := checkTree(t, map[string]string{"main.heron": main, "more.heron": ""})
	cancelled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := tr.Call(cancelled, "box.spin", nil); !errors.Is(err, context.Canceled) {
		t.Errorf("a cancelled call: %v", err)
	}
	expired, stop := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer stop()
	if _, err := tr.Call(expired, "box.spin", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("an expired call: %v", err)
	}
}

// cancellingFS cancels a context the first time a file is opened, and
// counts the files opened.
type cancellingFS struct {
	fs     iofs.FS
	once   sync.Once
	cancel context.CancelFunc
	opened int
}

func (f *cancellingFS) Open(name string) (iofs.File, error) {
	f.opened++
	f.once.Do(f.cancel)
	return f.fs.Open(name)
}

// TestCheckStopsWithContext: a check in a context that ended reads no more
// files, and returns the context's error (library_bounded).
func TestCheckStopsWithContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	files := &cancellingFS{
		fs:     tree(map[string]string{"main.heron": `include("./more.heron")`, "more.heron": ""}),
		cancel: cancel,
	}
	_, err := lang.Check(ctx, lang.Options{Files: files, Entry: "main.heron"})
	if err != nil && !errors.Is(err, context.Canceled) {
		t.Fatalf("a cancelled check: %v", err)
	}
	if files.opened != 1 {
		t.Errorf("the check opened %d files after the context ended, and reads no more after it", files.opened)
	}
}
