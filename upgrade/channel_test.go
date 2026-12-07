package upgrade

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// ask is a request of some server: the channel moves it as JSON and judges nothing of it.
type ask struct {
	ID      string `json:"id"`
	Version string `json:"version,omitempty"`
}

func TestTheRequestChannel(t *testing.T) {
	root := t.TempDir()
	l := Layout{Dir: filepath.Join(root, "upgrade"), RequestDir: filepath.Join(root, "upgrade", "request")}
	if err := os.MkdirAll(l.RequestDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if s, err := l.State(); s != nil || err != nil {
		t.Fatalf("before any upgrade: %v %v", s, err)
	}
	if err := l.Ask(ask{ID: "r1", Version: "v1.1.0"}); err != nil {
		t.Fatal(err)
	}
	if err := l.Ask(ask{ID: "r2"}); !errors.Is(err, ErrAsked) {
		t.Fatalf("a second request: %v", err)
	}
	var r ask
	if err := l.Take(&r); err != nil || r.ID != "r1" || r.Version != "v1.1.0" {
		t.Fatalf("%+v %v", r, err)
	}
	if _, err := os.Stat(l.RequestFile()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the request stays, so the unit would start again")
	}
	l.Withdraw()
	if err := l.Ask(ask{ID: "r3"}); err != nil {
		t.Fatal(err)
	}
	l.Withdraw()
	if err := l.Take(&r); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a withdrawn request: %v", err)
	}
}

// The directory is the server account's: what the unit takes from it is small, regular and JSON, and whatever it
// is, it goes.
func TestTakingARequestTrustsNothingInTheDirectory(t *testing.T) {
	l := Layout{RequestDir: t.TempDir()}
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte(`{"id":"x"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	for name, put := range map[string]func() error{
		"a link":      func() error { return os.Symlink(secret, l.RequestFile()) },
		"a directory": func() error { return os.Mkdir(l.RequestFile(), 0o755) },
		"a big file": func() error {
			return os.WriteFile(l.RequestFile(), []byte(`{"id":"`+strings.Repeat("x", 5000)+`"}`), 0o640)
		},
		"not JSON":      func() error { return os.WriteFile(l.RequestFile(), []byte("reboot"), 0o640) },
		"a number":      func() error { return os.WriteFile(l.RequestFile(), []byte("7"), 0o640) },
		"a wrong field": func() error { return os.WriteFile(l.RequestFile(), []byte(`{"id":7}`), 0o640) },
	} {
		t.Run(name, func(t *testing.T) {
			if err := put(); err != nil {
				t.Fatal(err)
			}
			var r ask
			if err := l.Take(&r); err == nil {
				t.Fatalf("took %+v", r)
			}
			if _, err := os.Lstat(l.RequestFile()); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("a request that is refused stays, so the unit would start again")
			}
		})
	}
}

func TestVersionsThatNameAReleaseAreTheOnlyOnes(t *testing.T) {
	for _, s := range []string{"v0.9.1", "0.9.1", "0.9.1-rc.1", "10.20.30"} {
		if !ValidVersion(s) {
			t.Errorf("%q is a version", s)
		}
	}
	for _, s := range []string{"", "latest", "1.2", "../../etc", "v1.2.3; reboot", "$(reboot)", "1.2.3/4"} {
		if ValidVersion(s) {
			t.Errorf("%q is not a version", s)
		}
	}
}

func TestTheStateAndTheLogAreWhatTheServerReads(t *testing.T) {
	l := Layout{Dir: filepath.Join(t.TempDir(), "upgrade")}
	if err := (Layout{}).WriteState(State{ID: "x"}); err != nil {
		t.Fatalf("without a directory nothing is written: %v", err)
	}
	var seen []string
	j, err := OpenJournal(l, State{ID: "a1", From: "1.0.0", To: "1.1.0"}, func(level, text string) { seen = append(seen, level+" "+text) })
	if err != nil {
		t.Fatal(err)
	}
	j.Set(Running, "")
	j.Logf("info", "fetching %s", "x")
	st := j.Fail(Failed, "it went %s", "wrong")
	j.Close()
	if st.State != Failed || st.Message != "it went wrong" || st.At.IsZero() {
		t.Fatalf("%+v", st)
	}
	got, err := l.State()
	if err != nil || got == nil || *got != st || !got.Ended() {
		t.Fatalf("%+v %v", got, err)
	}
	if left, _ := filepath.Glob(filepath.Join(l.Dir, "*.tmp")); len(left) > 0 {
		t.Fatalf("left over: %v", left)
	}
	lines, next, err := l.Lines(0)
	if err != nil || len(lines) != 2 || lines[0].Text != "fetching x" || lines[1].Level != "error" || next == 0 {
		t.Fatalf("%+v %d %v", lines, next, err)
	}
	if strings.Join(seen, "|") != "info fetching x|error it went wrong" {
		t.Fatalf("what the caller is told: %v", seen)
	}
	// A line that is only partly written is left for the next time.
	f, err := os.OpenFile(l.LogFile(), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(`{"level":"info","te`)
	f.Close()
	if more, same, _ := l.Lines(next); len(more) != 0 || same != next {
		t.Fatalf("a partly written line: %v %d", more, same)
	}
}
