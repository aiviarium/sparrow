package filestest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"testing"
	"time"

	"github.com/aiviarium/sparrow/go/filesiface"
	"github.com/aiviarium/sparrow/go/node"
	"github.com/aiviarium/sparrow/go/schema"
	"github.com/aiviarium/sparrow/go/session"
	"github.com/aiviarium/sparrow/go/status"
	"github.com/aiviarium/sparrow/go/transport/mem"
	"github.com/aiviarium/sparrow/go/value"
)

// A tree is a backend served as a node's facet, and the session of a caller
// of it: what a client of the facet makes of its calls, whatever the backend.
type tree struct {
	t       *testing.T
	ctx     context.Context
	caller  *session.Session
	facetID uint64
}

// serve serves b as a facet to a session of its own.
func serve(t *testing.T, b filesiface.Backend) *tree {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	f, err := filesiface.Facet("acme.files", b)
	if err != nil {
		t.Fatal(err)
	}
	cc, sc := mem.Pipe(mem.Options{})
	callers := make(chan *session.Session, 1)
	go func() {
		s, err := session.NewServer(ctx, sc, session.Config{
			Schema:  &schema.Schema{Format: schema.Format, Name: "hub", Version: "1", Annotations: schema.Annotations{}},
			Handler: session.NewMux(),
		})
		if err != nil {
			t.Error(err)
		}
		callers <- s
	}()
	n := node.New(node.Options{ID: "acme"})
	if _, err := n.Add(ctx, f); err != nil {
		t.Fatal(err)
	}
	if err := n.Connect(ctx, cc, true); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(n.Close)
	caller := <-callers
	pf := caller.PeerFacet("acme.files")
	if pf == nil {
		t.Fatal("the node publishes no facet")
	}
	return &tree{t: t, ctx: ctx, caller: caller, facetID: pf.ID}
}

func (x *tree) call(method uint64, in value.Struct) (*session.ClientCall, error) {
	return x.caller.Call(x.ctx, x.facetID, method, in, nil)
}

func (x *tree) unary(method uint64, in value.Struct) (any, error) {
	cc, err := x.call(method, in)
	if err != nil {
		return nil, err
	}
	return cc.Response(x.ctx)
}

// stat is the answer of stat: the type, the size and the raw struct.
type stat struct {
	dir  bool
	size uint64
	raw  value.Struct
}

func statOf(v any) stat {
	s := v.(value.Struct)
	return stat{dir: s[0] == filesiface.SigilDirectory, size: s[1].(uint64), raw: s}
}

func (x *tree) stat(path string) (stat, error) {
	v, err := x.unary(filesiface.MethodStat, value.Struct{0: path})
	if err != nil {
		return stat{}, err
	}
	return statOf(v), nil
}

type entry struct {
	name string
	dir  bool
	size uint64
}

func (x *tree) list(path string) ([]entry, error) {
	v, err := x.unary(filesiface.MethodList, value.Struct{0: path})
	if err != nil {
		return nil, err
	}
	var out []entry
	for _, e := range v.([]any) {
		s := e.(value.Struct)
		size, _ := s[2].(uint64)
		out = append(out, entry{s[0].(string), s[1] == filesiface.SigilDirectory, size})
	}
	return out, nil
}

func (x *tree) names(path string) []string {
	x.t.Helper()
	es, err := x.list(path)
	if err != nil {
		x.t.Fatalf("list %s: %v", path, err)
	}
	out := make([]string, len(es))
	for i, e := range es {
		out[i] = e.name
	}
	return out
}

// read reads a file; offset and length are left out where they are negative.
func (x *tree) read(path string, offset, length int64) ([]byte, error) {
	in := value.Struct{0: path}
	if offset >= 0 {
		in[1] = uint64(offset)
	}
	if length >= 0 {
		in[2] = uint64(length)
	}
	cc, err := x.call(filesiface.MethodRead, in)
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(cc.Reader(0))
	if err != nil {
		return nil, err
	}
	return data, cc.Wait(x.ctx)
}

// write writes a file from r, and answers its stat.
func (x *tree) write(path string, r io.Reader, create, overwrite bool, revision ...string) (stat, error) {
	in := value.Struct{0: path, 1: value.Token(1), 2: create, 3: overwrite}
	if len(revision) != 0 {
		in[4] = revision[0]
	}
	cc, err := x.call(filesiface.MethodWrite, in)
	if err != nil {
		return stat{}, err
	}
	// A callee may fail the call before it has read the bytes: what it says
	// is the answer, not that they could not be sent.
	w := cc.Writer(x.ctx, 1)
	if _, err := io.Copy(w, r); err == nil {
		if err := w.Close(); err == nil {
			_ = cc.CloseSend(nil)
		}
	}
	v, err := cc.Response(x.ctx)
	if err != nil {
		return stat{}, err
	}
	return statOf(v), nil
}

func (x *tree) put(path, text string) error {
	_, err := x.write(path, bytes.NewReader([]byte(text)), true, true)
	return err
}

func (x *tree) mustPut(path, text string) {
	x.t.Helper()
	if err := x.put(path, text); err != nil {
		x.t.Fatalf("write %s: %v", path, err)
	}
}

func (x *tree) mustRead(path string) string {
	x.t.Helper()
	b, err := x.read(path, -1, -1)
	if err != nil {
		x.t.Fatalf("read %s: %v", path, err)
	}
	return string(b)
}

func (x *tree) mkdir(path string) error {
	_, err := x.unary(filesiface.MethodMakeDirectory, value.Struct{0: path})
	return err
}

func (x *tree) mustMkdir(path string) {
	x.t.Helper()
	if err := x.mkdir(path); err != nil {
		x.t.Fatalf("makeDirectory %s: %v", path, err)
	}
}

func (x *tree) delete(path string, recursive bool) error {
	_, err := x.unary(filesiface.MethodDelete, value.Struct{0: path, 1: recursive})
	return err
}

func (x *tree) rename(from, to string, overwrite bool) error {
	_, err := x.unary(filesiface.MethodRename, value.Struct{0: from, 1: to, 2: overwrite})
	return err
}

// code is the status an error carries, status.OK for none.
func code(err error) status.Code {
	if err == nil {
		return status.OK
	}
	if e, ok := err.(*session.Error); ok {
		return e.Code
	}
	return status.Unknown
}

// want checks the status of a call.
func want(t *testing.T, what string, err error, c status.Code) {
	t.Helper()
	if got := code(err); got != c {
		t.Errorf("%s: %v (%s), want %s", what, err, got, c)
	}
}

// A change is one FileChange of a watch.
type change struct {
	kind filesiface.ChangeKind
	path string
}

func (c change) String() string { return c.kind.String() + " " + c.path }

// A watch is a watch call that is running.
type watch struct {
	x  *tree
	cc *session.ClientCall
}

// watch starts a watch, and answers once the callee has it in place: the
// callee's headers say so, or its answer, which is an error, comes instead.
func (x *tree) watch(path string, recursive bool) (*watch, error) {
	cc, err := x.call(filesiface.MethodWatch, value.Struct{0: path, 1: recursive})
	if err != nil {
		return nil, err
	}
	if _, err := cc.Headers(x.ctx); err != nil {
		return nil, err
	}
	gone, cancel := context.WithCancel(x.ctx)
	cancel()
	switch err := cc.Wait(gone); {
	case errors.Is(err, context.Canceled):
		w := &watch{x, cc}
		x.t.Cleanup(w.stop)
		return w, nil
	case err == nil:
		return nil, errors.New("the watch ended")
	default:
		return nil, err
	}
}

func (x *tree) mustWatch(path string, recursive bool) *watch {
	x.t.Helper()
	w, err := x.watch(path, recursive)
	if err != nil {
		x.t.Fatalf("watch %s: %v", path, err)
	}
	return w
}

func (w *watch) stop() { _ = w.cc.Cancel(status.Cancelled) }

// next waits for a change; ok is false where none comes in d.
func (w *watch) next(d time.Duration) (c change, ok bool, err error) {
	ctx, cancel := context.WithTimeout(w.x.ctx, d)
	defer cancel()
	v, err := w.cc.Recv(ctx)
	switch {
	case err == nil:
	case errors.Is(err, context.DeadlineExceeded):
		return change{}, false, nil
	default:
		return change{}, false, err
	}
	s := v.(value.Struct)
	var k filesiface.ChangeKind
	switch s[0] {
	case filesiface.SigilCreated:
		k = filesiface.Created
	case filesiface.SigilChanged:
		k = filesiface.Changed
	case filesiface.SigilDeleted:
		k = filesiface.Deleted
	default:
		return change{}, false, fmt.Errorf("a change of kind %v", s[0])
	}
	return change{k, s[1].(string)}, true, nil
}

// until reads changes up to the first that is of path and one of kinds, which
// is the last of those it answers. Changes come in the order they happen, so
// what is made to happen after the others and told last says that they were
// told.
func (w *watch) until(path string, kinds ...filesiface.ChangeKind) []change {
	w.x.t.Helper()
	var got []change
	for {
		c, ok, err := w.next(30 * time.Second)
		if err != nil || !ok {
			w.x.t.Fatalf("waiting for %s %v after %v: %v", path, kinds, got, err)
		}
		got = append(got, c)
		if c.path == path {
			for _, k := range kinds {
				if c.kind == k {
					return got
				}
			}
		}
	}
}

// untilAll reads changes up to the last of those that are wanted to be told,
// in any order, and answers what it read. A path may be told as created or as
// changed where it was there before.
func (w *watch) untilAll(want ...change) []change {
	w.x.t.Helper()
	var got []change
	left := append([]change{}, want...)
	for len(left) > 0 {
		c, ok, err := w.next(30 * time.Second)
		if err != nil || !ok {
			w.x.t.Fatalf("waiting for %v after %v: %v", left, got, err)
		}
		got = append(got, c)
		for i, l := range left {
			if l == c {
				left = append(left[:i], left[i+1:]...)
				break
			}
		}
	}
	return got
}

// has reports whether changes tell kind of path.
func has(cs []change, kind filesiface.ChangeKind, path string) bool {
	for _, c := range cs {
		if c.kind == kind && c.path == path {
			return true
		}
	}
	return false
}

// count counts the changes of path.
func count(cs []change, path string) (n int) {
	for _, c := range cs {
		if c.path == path {
			n++
		}
	}
	return n
}
