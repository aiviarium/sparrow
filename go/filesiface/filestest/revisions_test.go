package filestest

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/aiviarium/sparrow/go/filesiface"
	"github.com/aiviarium/sparrow/go/status"
)

// A backend that accepts just one checked replacement.
type checked struct {
	filesiface.Backend
}

func (b checked) Replace(ctx context.Context, path, revision string, data io.Reader) (filesiface.Stat, error) {
	if revision != "one" {
		return filesiface.Stat{}, filesiface.ErrConflict
	}
	st, err := b.Write(ctx, path, data, false, true)
	st.Revision = "two"
	return st, err
}

func TestCheckedWrites(t *testing.T) {
	dir, err := filesiface.OpenDir(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer dir.Close()
	x := serve(t, checked{dir})
	x.mustPut("/note", "old")
	_, err = x.write("/note", strings.NewReader("stale"), true, true, "old")
	want(t, "stale revision", err, status.Aborted)
	_, err = serve(t, dir).write("/note", strings.NewReader("unchecked"), true, true, "one")
	want(t, "unsupported revision", err, status.Unimplemented)
	if x.mustRead("/note") != "old" {
		t.Fatal("failed writes replaced the file")
	}
	st, err := x.write("/note", strings.NewReader("new"), true, true, "one")
	if err != nil || st.raw[7] != "two" || x.mustRead("/note") != "new" {
		t.Fatalf("checked write: %+v %v", st, err)
	}
}
